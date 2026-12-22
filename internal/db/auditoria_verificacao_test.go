package db

import (
	"context"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// removerAuditoriaDeTeste apaga as linhas de uma entidade de TESTE da
// auditoria_crud. Só é possível desligando o trigger de DELETE, como um
// superusuário faria; o banco de produção não passa por aqui.
func removerAuditoriaDeTeste(t *testing.T, client *Client, tipo, id string) {
	t.Helper()
	conn := client.DB()
	if _, err := conn.Exec(`ALTER TABLE auditoria_crud DISABLE TRIGGER auditoria_crud_bloquear_delete`); err != nil {
		t.Logf("não foi possível limpar a auditoria de teste: %v", err)
		return
	}
	defer func() { _, _ = conn.Exec(`ALTER TABLE auditoria_crud ENABLE TRIGGER auditoria_crud_bloquear_delete`) }()
	_, _ = conn.Exec(`DELETE FROM auditoria_crud WHERE entidade_tipo=$1 AND entidade_id=$2`, tipo, id)
}

func gravaCadeiaDeTeste(t *testing.T, client *Client, tipo, id string, n int) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < n; i++ {
		i := i
		if err := client.ComAuditoria(ctx, AuditContext{UserID: "u", UserType: "admin"}, func(tx *sqlx.Tx, aud *Auditor) error {
			return aud.Registrar(ctx, EntradaAuditoria{EntidadeTipo: tipo, EntidadeID: id, Acao: "A", Depois: map[string]any{"i": i}})
		}); err != nil {
			t.Fatal(err)
		}
	}
}

// ── Os nomes novos das colunas (migration 147) ───────────────────────────────

func TestAuditoriaCrudColunasContaEExecutor(t *testing.T) {
	client := clienteAuditoriaParaTeste(t)
	existem := func(coluna string) bool {
		return contaLinhas(t, client, `SELECT COUNT(*) FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = 'auditoria_crud' AND column_name = $1`, coluna) == 1
	}
	for _, novo := range []string{"conta_id", "conta_tipo", "executor_id", "executor_tipo"} {
		if !existem(novo) {
			t.Errorf("coluna %s não existe", novo)
		}
	}
	for _, antigo := range []string{"ator_id", "ator_tipo", "em_nome_de_id", "em_nome_de_tipo"} {
		if existem(antigo) {
			t.Errorf("coluna antiga %s ainda existe", antigo)
		}
	}
	if contaLinhas(t, client, `SELECT COUNT(*) FROM pg_indexes WHERE indexname = 'idx_auditoria_crud_conta'`) != 1 {
		t.Error("índice idx_auditoria_crud_conta não existe")
	}
}

// O renome não pode mexer em dado nem em hash: uma cadeia gravada antes
// continua válida, e a migration pode rodar de novo sem erro.
func TestMigration147IdempotenteEMantemAsCadeiasValidas(t *testing.T) {
	client := clienteAuditoriaParaTeste(t)
	ctx := context.Background()
	id := uuid.NewString()
	t.Cleanup(func() { removerAuditoriaDeTeste(t, client, "TesteMigracao147", id) })
	gravaCadeiaDeTeste(t, client, "TesteMigracao147", id, 3)

	bruto, err := os.ReadFile("migrations/147_auditoria_crud_conta_executor.sql") // o helper já fez chdir para a raiz
	if err != nil {
		t.Fatalf("ler a migration: %v", err)
	}
	if _, err := client.DB().Exec(string(bruto)); err != nil {
		t.Fatalf("rodar a migration 147 de novo: %v", err)
	}
	// A 147 redefine a função de hash de 16 argumentos; a 161 (envoltório da
	// regra 22) a substitui pela de 17. As migrations rodam em sequência, então
	// a reaplicação também (e a 161 tem de ser idempotente).
	brutoEnvoltorio, err := os.ReadFile("migrations/161_envoltorio_regra22_vinculos_conta_academia.sql")
	if err != nil {
		t.Fatalf("ler a migration 161: %v", err)
	}
	if _, err := client.DB().Exec(string(brutoEnvoltorio)); err != nil {
		t.Fatalf("rodar a migration 161 de novo: %v", err)
	}
	ok, msg, err := client.VerificarCadeiaAuditoria(ctx, "TesteMigracao147", id)
	if err != nil || !ok {
		t.Fatalf("cadeia deveria seguir válida: ok=%v msg=%q err=%v", ok, msg, err)
	}
	gravaCadeiaDeTeste(t, client, "TesteMigracao147", id, 1) // continua a cadeia
	ok, msg, err = client.VerificarCadeiaAuditoria(ctx, "TesteMigracao147", id)
	if err != nil || !ok {
		t.Fatalf("cadeia com a linha nova deveria ser válida: ok=%v msg=%q err=%v", ok, msg, err)
	}
}

// ── Verificação global ───────────────────────────────────────────────────────

func TestVerificarTodasCadeiasAcusaSoAAdulterada(t *testing.T) {
	client := clienteAuditoriaParaTeste(t)
	ctx := context.Background()
	boa, ruim := uuid.NewString(), uuid.NewString()
	t.Cleanup(func() {
		removerAuditoriaDeTeste(t, client, "TesteGlobalBoa", boa)
		removerAuditoriaDeTeste(t, client, "TesteGlobalRuim", ruim)
	})
	gravaCadeiaDeTeste(t, client, "TesteGlobalBoa", boa, 3)
	gravaCadeiaDeTeste(t, client, "TesteGlobalRuim", ruim, 3)

	// Antes da adulteração nenhuma das duas aparece como quebrada.
	res, err := client.VerificarTodasCadeiasAuditoria(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.Cadeias < 2 {
		t.Fatalf("Cadeias = %d, queria pelo menos as 2 de teste", res.Cadeias)
	}
	for _, q := range res.Quebradas {
		if q.EntidadeID == boa || q.EntidadeID == ruim {
			t.Fatalf("cadeia íntegra acusada como quebrada: %+v", q)
		}
	}

	conn := client.DB()
	if _, err := conn.Exec(`ALTER TABLE auditoria_crud DISABLE TRIGGER auditoria_crud_bloquear_update`); err != nil {
		t.Skipf("sem permissão para desligar o trigger neste banco: %v", err)
	}
	defer func() { _, _ = conn.Exec(`ALTER TABLE auditoria_crud ENABLE TRIGGER auditoria_crud_bloquear_update`) }()
	if _, err := conn.Exec(`UPDATE auditoria_crud SET depois='{"i": 99}' WHERE entidade_id=$1 AND sequencia=2`, ruim); err != nil {
		t.Fatal(err)
	}

	res, err = client.VerificarTodasCadeiasAuditoria(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var achouRuim bool
	for _, q := range res.Quebradas {
		switch q.EntidadeID {
		case boa:
			t.Fatalf("cadeia íntegra acusada como quebrada: %+v", q)
		case ruim:
			achouRuim = true
			if q.Sequencia == nil || *q.Sequencia != 2 || !strings.Contains(q.Mensagem, "sequência 2") || q.EntidadeTipo != "TesteGlobalRuim" {
				t.Fatalf("quebra mal descrita: %+v", q)
			}
		}
	}
	if !achouRuim {
		t.Fatal("a cadeia adulterada não foi acusada pela verificação global")
	}
	if res.Integra() {
		t.Fatal("Integra() deveria ser false com cadeia quebrada")
	}
}

// ── O verificador: no máximo uma vez por intervalo, sem temporizador ─────────

func esperaResultado(t *testing.T, ch <-chan ResultadoVerificacaoAuditoria) ResultadoVerificacaoAuditoria {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(10 * time.Second):
		t.Fatal("a verificação não terminou a tempo")
		return ResultadoVerificacaoAuditoria{}
	}
}

func TestVerificadorRodaUmaVezPorIntervalo(t *testing.T) {
	client := clienteAuditoriaParaTeste(t)
	agora := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	v := NovoVerificadorAuditoria(client, 24*time.Hour)
	v.agora = func() time.Time { return agora }
	v.Alerta = nil
	var chamadas atomic.Int32
	ch := make(chan ResultadoVerificacaoAuditoria, 4)
	v.OnResultado = func(r ResultadoVerificacaoAuditoria) { chamadas.Add(1); ch <- r }

	v.Notificar()
	r := esperaResultado(t, ch)
	if r.Erro != "" || r.VerificadoEm.IsZero() {
		t.Fatalf("primeira verificação falhou: %+v", r)
	}
	if _, ok := v.Ultimo(); !ok {
		t.Fatal("Ultimo() deveria ter o resultado")
	}

	// Dentro do intervalo: nada roda, por mais que notifiquem.
	for i := 0; i < 5; i++ {
		v.Notificar()
	}
	agora = agora.Add(23 * time.Hour)
	v.Notificar()
	time.Sleep(300 * time.Millisecond)
	if n := chamadas.Load(); n != 1 {
		t.Fatalf("verificações = %d, queria 1 dentro do intervalo", n)
	}

	// Passou o intervalo: roda de novo.
	agora = agora.Add(2 * time.Hour)
	v.Notificar()
	esperaResultado(t, ch)
	if n := chamadas.Load(); n != 2 {
		t.Fatalf("verificações = %d, queria 2 depois do intervalo", n)
	}
}

func TestVerificadorDesligadoNaoFazNada(t *testing.T) {
	client := clienteAuditoriaParaTeste(t)
	v := NovoVerificadorAuditoria(client, 0)
	var chamadas atomic.Int32
	v.OnResultado = func(ResultadoVerificacaoAuditoria) { chamadas.Add(1) }
	v.Notificar()
	time.Sleep(200 * time.Millisecond)
	if chamadas.Load() != 0 {
		t.Fatal("intervalo 0 deveria desligar a verificação automática")
	}
	var nilV *VerificadorAuditoria
	nilV.Notificar() // não pode entrar em pânico
	// VerificarAgora continua disponível mesmo desligado.
	if r := v.VerificarAgora(context.Background()); r.Erro != "" {
		t.Fatalf("VerificarAgora: %+v", r)
	}
}

func TestVerificadorAlertaQuandoHaCadeiaQuebrada(t *testing.T) {
	client := clienteAuditoriaParaTeste(t)
	ctx := context.Background()
	id := uuid.NewString()
	t.Cleanup(func() { removerAuditoriaDeTeste(t, client, "TesteAlerta", id) })
	gravaCadeiaDeTeste(t, client, "TesteAlerta", id, 2)

	conn := client.DB()
	if _, err := conn.Exec(`ALTER TABLE auditoria_crud DISABLE TRIGGER auditoria_crud_bloquear_update`); err != nil {
		t.Skipf("sem permissão para desligar o trigger neste banco: %v", err)
	}
	defer func() { _, _ = conn.Exec(`ALTER TABLE auditoria_crud ENABLE TRIGGER auditoria_crud_bloquear_update`) }()
	if _, err := conn.Exec(`UPDATE auditoria_crud SET motivo='alterado' WHERE entidade_id=$1 AND sequencia=1`, id); err != nil {
		t.Fatal(err)
	}

	v := NovoVerificadorAuditoria(client, time.Hour)
	var alertado ResultadoVerificacaoAuditoria
	v.Alerta = func(r ResultadoVerificacaoAuditoria) { alertado = r }
	r := v.VerificarAgora(ctx)
	if r.Integra() || len(alertado.Quebradas) == 0 {
		t.Fatalf("o alerta deveria ter recebido a quebra: %+v / %+v", r, alertado)
	}
	var achou bool
	for _, q := range alertado.Quebradas {
		if q.EntidadeID == id {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("a cadeia adulterada não está no alerta: %+v", alertado.Quebradas)
	}
}

// Falha da própria verificação (banco fora do ar) vira Erro, nunca "íntegro".
func TestVerificadorComBancoForaDoArNaoAfirmaIntegridade(t *testing.T) {
	client := clienteAuditoriaParaTeste(t)
	v := NovoVerificadorAuditoria(client, time.Hour)
	var alertado ResultadoVerificacaoAuditoria
	v.Alerta = func(r ResultadoVerificacaoAuditoria) { alertado = r }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := v.VerificarAgora(ctx)
	if r.Erro == "" || r.Integra() || alertado.Erro == "" {
		t.Fatalf("com contexto cancelado deveria haver Erro e não 'íntegro': %+v", r)
	}
}

// O gancho dispara depois de um commit auditado — e não quando a transação
// volta atrás.
func TestGanchoDeEscritaAuditadaDisparaSoNoCommit(t *testing.T) {
	client := clienteAuditoriaParaTeste(t)
	ctx := context.Background()
	var disparos atomic.Int32
	SetAuditoriaWriteHook(func() { disparos.Add(1) })
	t.Cleanup(func() { SetAuditoriaWriteHook(nil) })

	id := uuid.NewString()
	t.Cleanup(func() { removerAuditoriaDeTeste(t, client, "TesteGancho", id) })
	gravaCadeiaDeTeste(t, client, "TesteGancho", id, 1)
	if disparos.Load() != 1 {
		t.Fatalf("disparos = %d depois de um commit, queria 1", disparos.Load())
	}
	_ = client.ComAuditoria(ctx, AuditContext{UserID: "u", UserType: "admin"}, func(tx *sqlx.Tx, aud *Auditor) error {
		if err := aud.Registrar(ctx, EntradaAuditoria{EntidadeTipo: "TesteGancho", EntidadeID: id, Acao: "A"}); err != nil {
			return err
		}
		return context.Canceled // força o rollback
	})
	if disparos.Load() != 1 {
		t.Fatalf("disparos = %d depois de rollback, queria continuar 1", disparos.Load())
	}
}

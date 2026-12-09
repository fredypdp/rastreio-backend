package db

import (
	"testing"

	"spuri/internal/domain/aggregates"

	"github.com/google/uuid"
)

// 2B-4, grupo 1 — o Admin é gravado em projection_admins, auditado em
// auditoria_crud na mesma transação, e nunca entra no ledger.

func linhaAdminNaTabela(t *testing.T, client *Client, id uuid.UUID) (status, role string, acoes int, existe bool) {
	t.Helper()
	var n int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM projection_admins WHERE id = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		return "", "", 0, false
	}
	if err := client.DB().QueryRow(`SELECT status, role, total_acoes_realizadas FROM projection_admins WHERE id = $1`, id).Scan(&status, &role, &acoes); err != nil {
		t.Fatal(err)
	}
	return status, role, acoes, true
}

func acoesAuditadas(t *testing.T, client *Client, tipo string, id uuid.UUID) []string {
	t.Helper()
	rows, err := client.DB().Query(`SELECT acao FROM auditoria_crud WHERE entidade_tipo = $1 AND entidade_id = $2 ORDER BY id`, tipo, id.String())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}

func TestAdminCicloDeVidaGravaTabelaEAuditoriaSemLedger(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema", IP: "127.0.0.1"}
	quem := uuid.New()

	adm := novoAdminDeTeste(t)
	if err := repo.SaveWithAudit(adm, audit); err != nil {
		t.Fatal(err)
	}
	if st, role, _, ok := linhaAdminNaTabela(t, client, adm.ID); !ok || st != "ativo" || role != "adm" {
		t.Fatalf("a criação deveria gravar a linha ativa: ok=%v status=%q role=%q", ok, st, role)
	}

	carregar := func() *aggregates.Admin {
		t.Helper()
		agg, err := repo.Load(adm.ID, "Admin")
		if err != nil {
			t.Fatal(err)
		}
		return agg.(*aggregates.Admin)
	}
	salvar := func(a *aggregates.Admin) {
		t.Helper()
		if err := repo.SaveWithAudit(a, audit); err != nil {
			t.Fatal(err)
		}
	}

	a := carregar()
	if err := a.Desativar(quem, "afastado"); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	if st, _, _, _ := linhaAdminNaTabela(t, client, adm.ID); st != "inativo" {
		t.Fatalf("status = %q, queria inativo", st)
	}

	a = carregar()
	if err := a.Ativar(quem); err != nil {
		t.Fatal(err)
	}
	salvar(a)

	a = carregar()
	if err := a.AtualizarRole("gerente", quem, "fpp"); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	if _, role, _, _ := linhaAdminNaTabela(t, client, adm.ID); role != "gerente" {
		t.Fatalf("role = %q, queria gerente", role)
	}

	// Ação administrativa: vira auditoria e incrementa o contador. Um segredo
	// nos detalhes nunca chega à auditoria (nem derruba a gravação).
	a = carregar()
	if err := a.RegistrarAcao("exportar", map[string]interface{}{"alvo": "x", "senha_hash": "$2a$10$segredo"}); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	a = carregar()
	if err := a.RegistrarAcao("exportar", nil); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	if _, _, n, _ := linhaAdminNaTabela(t, client, adm.ID); n != 2 {
		t.Fatalf("total_acoes_realizadas = %d, queria 2", n)
	}
	var vazou int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE entidade_id = $1 AND depois::text LIKE '%segredo%'`, adm.ID.String()).Scan(&vazou); err != nil {
		t.Fatal(err)
	}
	if vazou != 0 {
		t.Fatal("o segredo dos detalhes vazou para a auditoria")
	}

	a = carregar()
	if err := a.Deletar("saiu da empresa", quem); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	if st, _, _, _ := linhaAdminNaTabela(t, client, adm.ID); st != "deletado" {
		t.Fatalf("status = %q, queria deletado", st)
	}
	// Estado terminal: o agregado recarregado recusa qualquer novo comando.
	a = carregar()
	if err := a.Ativar(quem); err == nil {
		t.Fatal("admin deletado não pode ser reativado")
	}

	// O ledger não recebeu nada.
	if n := contarEventosDoAgregado(t, client, adm.ID); n != 0 {
		t.Fatalf("o Admin não pode gravar evento no ledger: %d", n)
	}
	// A auditoria tem uma linha por comando, na ordem.
	esperado := []string{"AdminCriado", "AdminDesativado", "AdminAtivado", "AdminRoleAtualizado",
		"AcaoAdminRegistrada", "AcaoAdminRegistrada", "AdminDeletado"}
	got := acoesAuditadas(t, client, "Admin", adm.ID)
	if len(got) != len(esperado) {
		t.Fatalf("auditoria = %v, queria %v", got, esperado)
	}
	for i := range esperado {
		if got[i] != esperado[i] {
			t.Fatalf("auditoria = %v, queria %v", got, esperado)
		}
	}
	// O motivo da deleção e o estado antes/depois ficam gravados.
	var motivo, antesStatus, depoisStatus string
	if err := client.DB().QueryRow(`SELECT motivo, antes->>'status', depois->>'status' FROM auditoria_crud WHERE entidade_id = $1 AND acao = 'AdminDeletado'`, adm.ID.String()).Scan(&motivo, &antesStatus, &depoisStatus); err != nil {
		t.Fatal(err)
	}
	if motivo != "saiu da empresa" || antesStatus != "ativo" || depoisStatus != "deletado" {
		t.Fatalf("auditoria da deleção: motivo=%q antes=%q depois=%q", motivo, antesStatus, depoisStatus)
	}
}

func TestAdminLoadDeIdInexistenteFalha(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	if _, err := repo.Load(uuid.New(), "Admin"); err == nil {
		t.Fatal("Load de admin inexistente deveria falhar")
	}
}

func TestAdminEmailDuplicadoNaoGravaNemAudita(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema"}

	// idx_bootstrap_fpp_unique: só um admin sem criador por perfil.
	um := novoAdminDeTeste(t)
	outro := aggregates.NewAdmin()
	if err := outro.Criar("Outro Admin", "outro-"+uuid.NewString()[:8]+"@example.test", ptrStr("923111222"), hashDeTeste(), "gerente", nil); err != nil {
		t.Fatal(err)
	}
	for _, a := range []*aggregates.Admin{um, outro} {
		if err := repo.SaveWithAudit(a, audit); err != nil {
			t.Fatal(err)
		}
	}
	agg, err := repo.Load(outro.ID, "Admin")
	if err != nil {
		t.Fatal(err)
	}
	a := agg.(*aggregates.Admin)
	novo := um.Email
	if err := a.AtualizarDados(nil, &novo, nil, uuid.New()); err != nil {
		t.Fatal(err)
	}
	before := len(acoesAuditadas(t, client, "Admin", outro.ID))
	if err := repo.SaveWithAudit(a, audit); err == nil {
		t.Fatal("e-mail de outro admin deveria ser recusado")
	}
	if after := len(acoesAuditadas(t, client, "Admin", outro.ID)); after != before {
		t.Fatalf("a falha deixou auditoria para trás: %d -> %d", before, after)
	}
	var email string
	if err := client.DB().QueryRow(`SELECT email FROM projection_admins WHERE id = $1`, outro.ID).Scan(&email); err != nil {
		t.Fatal(err)
	}
	if email != outro.Email {
		t.Fatalf("e-mail mudou apesar da recusa: %q", email)
	}
}

// Falha numa credencial pendente desfaz também a linha do Admin (mesma transação).
func TestAdminFalhaDeCredencialDesfazALinha(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema"}
	adm := novoAdminDeTeste(t)
	if _, err := client.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash) VALUES ('admin', $1, 'x')`, adm.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(adm, audit); err == nil {
		t.Fatal("a gravação deveria falhar")
	}
	if _, _, _, ok := linhaAdminNaTabela(t, client, adm.ID); ok {
		t.Fatal("a linha do Admin ficou na tabela apesar da falha na credencial")
	}
	if n := len(acoesAuditadas(t, client, "Admin", adm.ID)); n != 0 {
		t.Fatalf("a auditoria ficou (%d linhas) apesar da falha", n)
	}
}

func ptrStr(s string) *string { return &s }

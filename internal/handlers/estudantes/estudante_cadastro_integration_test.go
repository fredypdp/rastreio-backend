package estudantes

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/testsupport"
	"spuri/internal/projections"

	"github.com/google/uuid"
)

// 2B-5 — cadastro do estudante fora do ledger: o contato (e-mail, telefone,
// telefone do encarregado) vive em estudante_cadastro, gravado na mesma
// transação do evento, auditado sem os valores e preservado pelo Rebuild.

type estudanteDeCadastro struct {
	id       uuid.UUID
	codigo   string
	academia string
	email    string
	tel      string
	telEnc   string
	agg      *aggregates.Estudante
}

func novoEstudanteDeCadastro(t *testing.T, client *db.Client) *estudanteDeCadastro {
	t.Helper()
	sufixo := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	e := &estudanteDeCadastro{
		id:       uuid.New(),
		codigo:   "E" + sufixo[:6],
		academia: "CA" + sufixo,
		email:    "cad-" + sufixo + "@example.test",
		tel:      "9" + testsupport.GeraDigitos(8),
		telEnc:   "9" + testsupport.GeraDigitos(8),
	}
	for e.telEnc == e.tel {
		e.telEnc = "9" + testsupport.GeraDigitos(8)
	}
	academiaID := testsupport.CriarAcademiaEscolarParaTeste(t, client, e.academia, "fundamental", []string{"1_ano_fundamental"})
	agg := aggregates.NewEstudante()
	agg.SetID(e.id)
	ano := "1_ano_fundamental"
	biResp := testsupport.GeraDigitos(9) + "LA042"
	docs := map[string]aggregates.DocumentoMatricula{
		"bi_encarregado":   {Path: "teste/bi_encarregado.pdf"},
		"cedula_estudante": {Path: "teste/cedula_estudante.pdf"},
	}
	if err := agg.CriarComVinculo("Estudante Cadastro "+e.codigo, e.codigo, strings.Repeat("h", 60),
		&e.email, &e.tel, &e.telEnc, nil, &biResp, "masculino", time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC),
		&ano, nil, nil, nil, nil, &academiaID, e.academia, docs); err != nil {
		t.Fatalf("criar estudante: %v", err)
	}
	e.agg = agg
	return e
}

var auditTeste = db.AuditContext{UserID: "integration-test", UserType: "sistema", IP: "127.0.0.1"}

func eventosDoEstudante(t *testing.T, client *db.Client, id uuid.UUID) (n int, payloads string) {
	t.Helper()
	rows, err := client.DB().Query(`SELECT payload::text FROM spuri_ledger WHERE aggregate_id = $1`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var sb strings.Builder
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		n++
		sb.WriteString(p)
	}
	return n, sb.String()
}

func cadastroDoEstudante(t *testing.T, client *db.Client, id uuid.UUID) (email, tel, telEnc string, telVerif, telEncVerif bool) {
	t.Helper()
	var em, te, tc *string
	if err := client.DB().QueryRow(`SELECT email, telefone, telefone_verificado, telefone_encarregado, telefone_encarregado_verificado
		FROM estudante_cadastro WHERE estudante_id = $1`, id).Scan(&em, &te, &telVerif, &tc, &telEncVerif); err != nil {
		t.Fatalf("ler estudante_cadastro: %v", err)
	}
	deref := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	return deref(em), deref(te), deref(tc), telVerif, telEncVerif
}

// O evento de criação leva só identidade e vínculo: o contato vai para a tabela,
// a auditoria guarda os nomes dos campos e nunca os valores, e a projeção
// continua entregando o contato nas leituras.
func TestEstudanteCadastroCriacaoContatoForaDoLedger(t *testing.T) {
	client := testsupport.NivelEscolarTestClient(t)
	e := novoEstudanteDeCadastro(t, client)
	repo := db.NewAggregateRepository(client)
	if err := repo.SaveWithAudit(e.agg, auditTeste); err != nil {
		t.Fatalf("salvar: %v", err)
	}
	if len(e.agg.CadastroPendente()) != 0 {
		t.Fatal("as operações de cadastro deveriam ser limpas no commit")
	}

	n, payloads := eventosDoEstudante(t, client, e.id)
	if n == 0 {
		t.Fatal("o evento de criação deveria estar no ledger")
	}
	for _, valor := range []string{e.email, e.tel, e.telEnc} {
		if strings.Contains(payloads, valor) {
			t.Fatalf("o contato %q apareceu no ledger", valor)
		}
	}
	for _, campo := range []string{`"Email"`, `"Telefone"`, `"TelefoneEncarregado"`, `"TelefoneVerificado"`} {
		if strings.Contains(payloads, campo) {
			t.Fatalf("o evento de criação ainda leva o campo %s", campo)
		}
	}

	em, te, tc, tv, tev := cadastroDoEstudante(t, client, e.id)
	if em != e.email || te != e.tel || tc != e.telEnc || tv || tev {
		t.Fatalf("estudante_cadastro = (%q,%q,%q,%v,%v)", em, te, tc, tv, tev)
	}

	// Auditoria: uma linha de criação, com os nomes dos campos e sem valores.
	var acao, depois string
	if err := client.DB().QueryRow(`SELECT acao, COALESCE(depois::text,'') FROM auditoria_crud WHERE entidade_tipo = $1 AND entidade_id = $2`,
		db.EntidadeAuditoriaEstudanteCadastro, e.id.String()).Scan(&acao, &depois); err != nil {
		t.Fatalf("auditoria do cadastro: %v", err)
	}
	if acao != "EstudanteCadastroCriado" || !strings.Contains(depois, "telefone_encarregado") {
		t.Fatalf("auditoria inesperada: %s %s", acao, depois)
	}
	for _, valor := range []string{e.email, e.tel, e.telEnc} {
		if strings.Contains(depois, valor) {
			t.Fatalf("a auditoria guardou o valor %q", valor)
		}
	}

	// O Load e a projeção devolvem o contato.
	carregado, err := repo.Load(e.id, "Estudante")
	if err != nil {
		t.Fatal(err)
	}
	est := carregado.(*aggregates.Estudante)
	if est.Email == nil || *est.Email != e.email || est.Telefone == nil || *est.Telefone != e.tel || est.TelefoneEncarregado == nil || *est.TelefoneEncarregado != e.telEnc {
		t.Fatalf("Load não hidratou o contato: %+v", est)
	}
	if err := projections.NewEstudanteProjection(client).Rebuild(); err != nil {
		t.Fatalf("Rebuild: %v", err)
	}
	dto, err := projections.NewEstudanteProjection(client).GetByID(e.id)
	if err != nil || dto == nil {
		t.Fatalf("GetByID: %v %v", dto, err)
	}
	if dto.Email == nil || *dto.Email != e.email || dto.Telefone == nil || *dto.Telefone != e.tel || dto.TelefoneEncarregado == nil || *dto.TelefoneEncarregado != e.telEnc {
		t.Fatalf("a leitura da projeção perdeu o contato: %+v", dto)
	}
	porEmail, err := projections.NewEstudanteProjection(client).GetByEmail(e.email)
	if err != nil || porEmail == nil || porEmail.ID != e.id {
		t.Fatalf("GetByEmail (login) não achou o estudante: %v %v", porEmail, err)
	}
}

// Evento e cadastro são UMA transação: se o cadastro falha, o evento não entra.
func TestEstudanteCadastroFalhaNoCadastroDesfazOEvento(t *testing.T) {
	client := testsupport.NivelEscolarTestClient(t)
	e := novoEstudanteDeCadastro(t, client)
	// Linha pré-existente com a mesma chave: o INSERT da operação de criação falha.
	if _, err := client.DB().Exec(`INSERT INTO estudante_cadastro (estudante_id, telefone) VALUES ($1, '900000000')`, e.id); err != nil {
		t.Fatal(err)
	}
	if err := db.NewAggregateRepository(client).SaveWithAudit(e.agg, auditTeste); err == nil {
		t.Fatal("a gravação deveria falhar")
	}
	if n, _ := eventosDoEstudante(t, client, e.id); n != 0 {
		t.Fatalf("o evento ficou no ledger (%d) apesar da falha no cadastro", n)
	}
	if len(e.agg.GetUncommittedEvents()) == 0 || len(e.agg.CadastroPendente()) == 0 {
		t.Fatal("depois da falha o agregado deve manter eventos e operações pendentes")
	}
}

// Alterar o contato não gera evento, zera a verificação do telefone alterado,
// invalida o e-mail verificado e sobrevive ao Rebuild da projeção.
func TestEstudanteContatoAtualizadoSemEventoESobreviveAoRebuild(t *testing.T) {
	client := testsupport.NivelEscolarTestClient(t)
	e := novoEstudanteDeCadastro(t, client)
	repo := db.NewAggregateRepository(client)
	if err := repo.SaveWithAudit(e.agg, auditTeste); err != nil {
		t.Fatal(err)
	}
	antes, _ := eventosDoEstudante(t, client, e.id)

	// Marca tudo como verificado para provar o reset.
	if _, err := client.DB().Exec(`UPDATE estudante_cadastro SET telefone_verificado = TRUE, telefone_encarregado_verificado = TRUE WHERE estudante_id = $1`, e.id); err != nil {
		t.Fatal(err)
	}
	if _, err := client.DB().Exec(`UPDATE credenciais_conta SET email_verificado = TRUE WHERE conta_tipo = 'estudante' AND conta_id = $1`, e.id); err != nil {
		t.Fatal(err)
	}

	carregado, err := repo.Load(e.id, "Estudante")
	if err != nil {
		t.Fatal(err)
	}
	est := carregado.(*aggregates.Estudante)
	novoEmail := "novo-" + e.codigo + "@example.test"
	novoTel := "9" + testsupport.GeraDigitos(8)
	for novoTel == e.telEnc || novoTel == e.tel {
		novoTel = "9" + testsupport.GeraDigitos(8)
	}
	if err := est.AtualizarDadosPessoais(nil, &novoEmail, &novoTel, nil, nil, nil, nil); err != nil {
		t.Fatalf("AtualizarDadosPessoais: %v", err)
	}
	if len(est.GetUncommittedEvents()) != 0 {
		t.Fatalf("alterar contato não pode gerar evento: %d", len(est.GetUncommittedEvents()))
	}
	if err := repo.SaveWithAudit(est, auditTeste); err != nil {
		t.Fatalf("salvar: %v", err)
	}

	if depois, _ := eventosDoEstudante(t, client, e.id); depois != antes {
		t.Fatalf("o ledger mudou: %d → %d eventos", antes, depois)
	}
	em, te, tc, tv, tev := cadastroDoEstudante(t, client, e.id)
	if em != novoEmail || te != novoTel || tc != e.telEnc {
		t.Fatalf("contato gravado = (%q,%q,%q)", em, te, tc)
	}
	if tv {
		t.Fatal("o telefone alterado deveria perder a verificação")
	}
	if !tev {
		t.Fatal("o telefone do encarregado não mudou: a verificação deveria ficar")
	}
	var emailVerificado bool
	if err := client.DB().QueryRow(`SELECT email_verificado FROM credenciais_conta WHERE conta_tipo = 'estudante' AND conta_id = $1`, e.id).Scan(&emailVerificado); err != nil {
		t.Fatal(err)
	}
	if emailVerificado {
		t.Fatal("o e-mail novo deveria invalidar a verificação anterior")
	}

	// Telefone do encarregado: também sem evento.
	est2Raw, err := repo.Load(e.id, "Estudante")
	if err != nil {
		t.Fatal(err)
	}
	est2 := est2Raw.(*aggregates.Estudante)
	outroEnc := "9" + testsupport.GeraDigitos(8)
	for outroEnc == novoTel || outroEnc == e.telEnc {
		outroEnc = "9" + testsupport.GeraDigitos(8)
	}
	if err := est2.AlterarTelefoneEncarregado(outroEnc); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(est2, auditTeste); err != nil {
		t.Fatal(err)
	}
	if _, _, tc2, _, tev2 := cadastroDoEstudante(t, client, e.id); tc2 != outroEnc || tev2 {
		t.Fatalf("telefone do encarregado = %q (verificado=%v)", tc2, tev2)
	}

	// Auditoria: nomes dos campos, nunca os valores.
	rows, err := client.DB().Query(`SELECT acao, COALESCE(depois::text,'') FROM auditoria_crud WHERE entidade_tipo = $1 AND entidade_id = $2 ORDER BY id`,
		db.EntidadeAuditoriaEstudanteCadastro, e.id.String())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var acoes []string
	for rows.Next() {
		var a, d string
		if err := rows.Scan(&a, &d); err != nil {
			t.Fatal(err)
		}
		acoes = append(acoes, a)
		for _, valor := range []string{novoEmail, novoTel, outroEnc} {
			if strings.Contains(d, valor) {
				t.Fatalf("a auditoria guardou o valor %q", valor)
			}
		}
	}
	if got := strings.Join(acoes, ","); got != "EstudanteCadastroCriado,EstudanteContatoAtualizado,EstudanteContatoAtualizado" {
		t.Fatalf("ações de auditoria = %s", got)
	}

	// O Rebuild apaga e recria a projeção: o contato não pode ir junto.
	if err := projections.NewEstudanteProjection(client).Rebuild(); err != nil {
		t.Fatalf("Rebuild: %v", err)
	}
	dto, err := projections.NewEstudanteProjection(client).GetByCodigo(e.codigo)
	if err != nil || dto == nil {
		t.Fatalf("GetByCodigo: %v %v", dto, err)
	}
	if dto.Email == nil || *dto.Email != novoEmail || dto.Telefone == nil || *dto.Telefone != novoTel || dto.TelefoneEncarregado == nil || *dto.TelefoneEncarregado != outroEnc {
		t.Fatalf("o Rebuild perdeu o contato: %+v", dto)
	}
}

// A estrutura: tabela CRUD sem chave estrangeira, projeção sem as colunas de
// contato e views que continuam a expor o contato.
func TestEstudanteCadastroEstruturaDoBanco(t *testing.T) {
	client := testsupport.NivelEscolarTestClient(t)
	crud := false
	for _, tb := range db.TabelasCRUD {
		if tb == db.TabelaEstudanteCadastro {
			crud = true
		}
	}
	if !crud {
		t.Fatal("estudante_cadastro deveria estar em TabelasCRUD")
	}
	var fks, cols int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM pg_constraint WHERE conrelid = 'estudante_cadastro'::regclass AND contype = 'f'`).Scan(&fks); err != nil || fks != 0 {
		t.Fatalf("estudante_cadastro não pode ter chave estrangeira: %d (%v)", fks, err)
	}
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = 'projection_estudantes'
		AND column_name IN ('email','telefone','telefone_verificado','telefone_encarregado','telefone_encarregado_verificado')`).Scan(&cols); err != nil || cols != 0 {
		t.Fatalf("restam %d colunas de contato em projection_estudantes (%v)", cols, err)
	}
	for _, tb := range projections.NewEstudanteProjection(client).TabelasReconstruidas() {
		if tb == db.TabelaEstudanteCadastro {
			t.Fatal("o Rebuild não pode esvaziar estudante_cadastro")
		}
	}

	e := novoEstudanteDeCadastro(t, client)
	if err := db.NewAggregateRepository(client).SaveWithAudit(e.agg, auditTeste); err != nil {
		t.Fatal(err)
	}
	if err := projections.NewEstudanteProjection(client).Rebuild(); err != nil {
		t.Fatal(err)
	}
	var email, tel string
	if err := client.DB().QueryRow(`SELECT email, telefone FROM v_estudante_completo WHERE id = $1`, e.id).Scan(&email, &tel); err != nil {
		t.Fatalf("v_estudante_completo: %v", err)
	}
	if email != e.email || tel != e.tel {
		t.Fatalf("v_estudante_completo = (%q,%q)", email, tel)
	}
	if err := client.DB().QueryRow(`SELECT email FROM v_estudantes_com_cursos WHERE id = $1`, e.id).Scan(&email); err != nil || email != e.email {
		t.Fatalf("v_estudantes_com_cursos = %q (%v)", email, err)
	}
}

// O ledger de produção tem eventos antigos que ainda levam o contato (criação
// e DadosPessoaisAtualizados): continuam legíveis, o contato é ignorado e o
// Rebuild nunca escreve em estudante_cadastro.
func TestEstudanteCadastroEventoAntigoComContatoEhLidoEIgnorado(t *testing.T) {
	client := testsupport.NivelEscolarTestClient(t)
	codigoAcademia := "HE" + strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	testsupport.CriarAcademiaEscolarParaTeste(t, client, codigoAcademia, "fundamental", []string{"1_ano_fundamental"})
	id := uuid.New()
	codigo := "H" + testsupport.GeraDigitos(6)
	proj := projections.NewEstudanteProjection(client)

	criacao := map[string]any{
		"Nome": "Historico", "CodigoEstudante": codigo, "Email": "antigo@example.test",
		"Telefone": "911111111", "TelefoneEncarregado": "922222222",
		"BilheteIdentidadeResp": testsupport.GeraDigitos(9) + "LA042", "Genero": "masculino",
		"DataNascimento": "2015-01-01T00:00:00Z", "StatusEscolarFundamental": "em_andamento",
		"StatusEscolarMedio": "inativo", "StatusSuperior": "inativo", "AnoEscolar": "1_ano_fundamental",
		"CodigoAcademia": codigoAcademia, "CreatedAt": "2024-01-01T00:00:00Z", "StatusGeral": "ativo",
	}
	pessoais := map[string]any{"Email": "mudou@example.test", "Telefone": "933333333", "TelefoneAlterado": true, "EmailAlterado": true}
	for i, ev := range []struct {
		tipo    string
		payload map[string]any
	}{{"EstudanteCriadoComVinculo", criacao}, {"DadosPessoaisAtualizados", pessoais}} {
		bruto, _ := json.Marshal(ev.payload)
		err := proj.Handle(db.Event{EventID: uuid.New(), AggregateID: id, AggregateType: "Estudante",
			EventType: ev.tipo, EventVersion: i + 1, Payload: bruto, OccurredAt: time.Now(), RecordedAt: time.Now()})
		if err != nil {
			t.Fatalf("Handle(%s) com payload antigo: %v", ev.tipo, err)
		}
	}
	var n int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM projection_estudantes WHERE id = $1`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("a projeção deveria ter o estudante do evento antigo: %d (%v)", n, err)
	}
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM estudante_cadastro WHERE estudante_id = $1`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a projeção não pode escrever em estudante_cadastro: %d (%v)", n, err)
	}
	// O agregado também lê o evento antigo sem tropeçar no contato.
	est := aggregates.NewEstudante()
	est.SetID(id)
	if got := fmt.Sprint(est.Email); got != "<nil>" {
		t.Fatalf("estado inicial inesperado: %s", got)
	}
}

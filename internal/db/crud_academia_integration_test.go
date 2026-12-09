package db

import (
	"fmt"
	"testing"
	"time"

	"spuri/internal/domain/aggregates"

	"github.com/google/uuid"
)

// 2B-4, grupo 3 — a academia é gravada em projection_academias, auditada em
// auditoria_crud na mesma transação, e nunca entra no ledger. O ano letivo
// (prova) tem agregado próprio e continua no ledger.

func nifDeTeste() string {
	return fmt.Sprintf("9%09d", time.Now().UnixNano()%1000000000)
}

func novaAcademiaDeTeste(t *testing.T, codigo string) *aggregates.Academia {
	t.Helper()
	a := aggregates.NewAcademia()
	a.SetID(uuid.New())
	nivelEscolar := "fundamental"
	if err := a.Criar("escola", "private", "Academia Teste", nifDeTeste(), codigo, "hash", "LUA", "Rua Teste",
		nil, nil, nil, &nivelEscolar, nil, []string{"7_ano_fundamental"}, nil); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAcademiaCicloDeVidaGravaTabelaEAuditoriaSemLedger(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema", IP: "127.0.0.1"}
	quem := uuid.New()

	ac := novaAcademiaDeTeste(t, "ACAD"+uuid.NewString()[:6])
	if err := repo.SaveWithAudit(ac, audit); err != nil {
		t.Fatal(err)
	}
	status := func() string {
		var s string
		if err := client.DB().QueryRow(`SELECT status FROM projection_academias WHERE id = $1`, ac.ID).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := status(); s != "inativo" {
		t.Fatalf("a academia nasce inativa, status = %q", s)
	}
	carregar := func() *aggregates.Academia {
		t.Helper()
		agg, err := repo.Load(ac.ID, "Academia")
		if err != nil {
			t.Fatal(err)
		}
		return agg.(*aggregates.Academia)
	}
	salvar := func(a *aggregates.Academia) {
		t.Helper()
		if err := repo.SaveWithAudit(a, audit); err != nil {
			t.Fatal(err)
		}
	}

	a := carregar()
	if a.Nome != "Academia Teste" || a.NivelEscolar == nil || *a.NivelEscolar != "fundamental" || len(a.AnosAcademicos) != 1 {
		t.Fatalf("estado recarregado da tabela incorreto: %+v", a)
	}
	if err := a.AtivarComAutor(quem); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	if s := status(); s != "ativo" {
		t.Fatalf("status = %q, queria ativo", s)
	}

	a = carregar()
	novoNome := "Academia Renomeada"
	if err := a.AtualizarDados(&novoNome, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	var nome string
	if err := client.DB().QueryRow(`SELECT nome FROM projection_academias WHERE id = $1`, ac.ID).Scan(&nome); err != nil || nome != novoNome {
		t.Fatalf("nome = %q (%v)", nome, err)
	}

	a = carregar()
	if err := a.AtualizarCursos([]string{"curso-a"}); err != nil {
		t.Fatal(err)
	}
	salvar(a)

	a = carregar()
	docs := aggregates.DocumentosObrigatorios{Declaracao: []string{"bi"}}
	if err := a.AtualizarDocumentosObrigatorios(docs); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	a = carregar()
	if len(a.DocumentosObrigatorios.Declaracao) != 1 || a.DocumentosObrigatorios.CertificadoEnsinoMedio == nil {
		t.Fatalf("documentos obrigatórios (com listas vazias normalizadas): %+v", a.DocumentosObrigatorios)
	}

	if err := a.Desativar("inadimplência", quem); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	var motivo string
	if err := client.DB().QueryRow(`SELECT motivo_desativacao FROM projection_academias WHERE id = $1`, ac.ID).Scan(&motivo); err != nil || motivo != "inadimplência" {
		t.Fatalf("motivo_desativacao = %q (%v)", motivo, err)
	}

	a = carregar()
	if err := a.Deletar("encerrou", quem); err != nil {
		t.Fatal(err)
	}
	salvar(a)
	if s := status(); s != "deletado" {
		t.Fatalf("status = %q, queria deletado (exclusão lógica: a linha fica)", s)
	}
	a = carregar()
	if err := a.AtivarComAutor(quem); err == nil {
		t.Fatal("academia deletada não pode ser reativada")
	}

	if n := contagemDe(t, client, `SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1`, ac.ID); n != 0 {
		t.Fatalf("a academia não pode gravar evento no ledger: %d", n)
	}
	got := acoesAuditadas(t, client, "Academia", ac.ID)
	esperado := []string{"AcademiaCriada", "AcademiaAtivada", "AcademiaDadosAtualizados", "CursosAtualizados",
		"AcademiaDocumentosObrigatoriosAtualizados", "AcademiaDesativada", "AcademiaDeletada"}
	if fmt.Sprint(got) != fmt.Sprint(esperado) {
		t.Fatalf("auditoria = %v, queria %v", got, esperado)
	}
	// A academia é dona da própria auditoria.
	if n := contagemDe(t, client, `SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo = 'Academia' AND entidade_id = $1 AND academia_id = $2`, ac.ID.String(), ac.ID.String()); n != len(esperado) {
		t.Fatalf("a auditoria deveria apontar a academia dona (%d linhas), tem %d", len(esperado), n)
	}
}

// O código da academia é único: a segunda criação com o mesmo código falha e
// não deixa linha, auditoria nem ledger (tudo na mesma transação).
func TestAcademiaCodigoDuplicadoNaoGravaNemAudita(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema"}

	codigo := "DUP" + uuid.NewString()[:6]
	um := novaAcademiaDeTeste(t, codigo)
	if err := repo.SaveWithAudit(um, audit); err != nil {
		t.Fatal(err)
	}
	outro := novaAcademiaDeTeste(t, codigo)
	if err := repo.SaveWithAudit(outro, audit); err == nil {
		t.Fatal("código de academia repetido deveria ser recusado")
	}
	if n := contagemDe(t, client, `SELECT COUNT(*) FROM projection_academias WHERE id = $1`, outro.ID); n != 0 {
		t.Fatal("a academia recusada deixou linha na tabela")
	}
	if n := len(acoesAuditadas(t, client, "Academia", outro.ID)); n != 0 {
		t.Fatalf("a academia recusada deixou %d linha(s) de auditoria", n)
	}
}

// total_estudantes: criar um estudante vinculado soma 1, agora pelo repositório
// (o estudante segue em event sourcing).
func TestEstudanteCriadoComVinculoSomaTotalEstudantesDaAcademia(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema"}
	ac := novaAcademiaDeTeste(t, "ACT"+uuid.NewString()[:6])
	if err := repo.SaveWithAudit(ac, audit); err != nil {
		t.Fatal(err)
	}

	tx, err := client.DB().Beginx()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ev := &aggregates.EstudanteCriadoComVinculoEvent{
		BaseEvent:      aggregates.BaseEvent{EventType: "EstudanteCriadoComVinculo", AggregateID: uuid.New()},
		CodigoAcademia: ac.CodigoAcademia,
	}
	if err := repo.efeitosEmTabelaDoEventoTx(repo.ctx, tx, audit, ev); err != nil {
		t.Fatal(err)
	}
	var total int
	if err := tx.QueryRow(`SELECT total_estudantes FROM projection_academias WHERE id = $1`, ac.ID).Scan(&total); err != nil || total != 1 {
		t.Fatalf("total_estudantes = %d (%v), queria 1", total, err)
	}
}

package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"spuri/internal/avaliacaosuperior"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/cadastros"
	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/testsupport"
	"spuri/internal/middleware"
	"spuri/internal/projections"
)

// Plano 2, Parte 2 — recálculo da avaliação final (PostgreSQL real, router real, projeções reais).

type recalcFixture struct {
	client      *db.Client
	repository  *db.AggregateRepository
	router      *gin.Engine
	academia    *aggregates.Academia
	codigoAluno string
	materiaID   uuid.UUID
	professorID uuid.UUID
	tokenProf   string
	turma6      string
	turma7      string
	projecoes   []projections.Projection
	worker      *apoio.RecalculoWorker
}

func eventosApos(t *testing.T, client *db.Client, depois int64) []db.Event {
	t.Helper()
	rows, err := client.DB().Query(`SELECT id, event_id, aggregate_id, aggregate_type, event_type, event_version, payload, metadata, occurred_at, recorded_at, ledger_hash, previous_hash FROM spuri_ledger WHERE id > $1 ORDER BY id ASC LIMIT 500`, depois)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []db.Event
	for rows.Next() {
		var ev db.Event
		var prev sql.NullString
		if err := rows.Scan(&ev.ID, &ev.EventID, &ev.AggregateID, &ev.AggregateType, &ev.EventType, &ev.EventVersion, &ev.Payload, &ev.Metadata, &ev.OccurredAt, &ev.RecordedAt, &ev.LedgerHash, &prev); err != nil {
			t.Fatal(err)
		}
		out = append(out, ev)
	}
	return out
}

// processar faz o papel do Projection Manager: entrega ao handler de cada projeção os eventos novos do ledger.
func (fx *recalcFixture) processar(t *testing.T) {
	t.Helper()
	for _, p := range fx.projecoes {
		for {
			ultimo, err := p.GetLastProcessedEventID()
			if err != nil {
				t.Fatal(err)
			}
			evs := eventosApos(t, fx.client, ultimo)
			if len(evs) == 0 {
				break
			}
			for _, ev := range evs {
				if err := p.Handle(ev); err != nil {
					t.Fatalf("projeção %s, evento %d (%s): %v", p.Name(), ev.ID, ev.EventType, err)
				}
				if err := p.UpdateCheckpoint(ev.ID); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

// recalcular roda a fila do worker de ponta a ponta (espera as projeções, recalcula, e as projeções absorvem o evento).
func (fx *recalcFixture) recalcular(t *testing.T) int {
	t.Helper()
	fx.processar(t)
	n, err := fx.worker.ProcessarPendentes(true)
	if err != nil {
		t.Fatalf("worker de recálculo: %v", err)
	}
	fx.processar(t)
	return n
}

// prepararBaseRecalculo conecta, migra, liga as projeções reais e cria a academia ativa com ano letivo.
func prepararBaseRecalculo(t *testing.T, anos []string) (*recalcFixture, db.AuditContext, int64) {
	t.Helper()
	if os.Getenv("SPURI_RUN_DB_INTEGRITY_TESTS") != "1" {
		t.Skip("set SPURI_RUN_DB_INTEGRITY_TESTS=1 with an isolated PostgreSQL database to run")
	}
	previousDir, _ := os.Getwd()
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previousDir) })
	client, err := db.NewClient(db.DefaultConfig())
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	if err := client.RunMigrations(); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	oldDBClient, oldRepository, oldProjManager := dbClient, repository, projManager
	dbClient = client
	repository = db.NewAggregateRepository(client)
	projManager = projections.NewManager(client)
	t.Cleanup(func() { dbClient, repository, projManager = oldDBClient, oldRepository, oldProjManager })

	projecoes := []projections.Projection{
		projections.NewEstudanteProjection(client), projections.NewNotasProjection(client), projections.NewFaltasProjection(client),
		projections.NewAvaliacaoFinalProjection(client), projections.NewTurmasProjection(client),
	}
	// Só interessam os eventos deste teste: os checkpoints partem do fim do ledger atual.
	var max int64
	if err := client.DB().QueryRow(`SELECT COALESCE(MAX(id), 0) FROM spuri_ledger`).Scan(&max); err != nil {
		t.Fatal(err)
	}
	for _, p := range projecoes {
		if err := p.UpdateCheckpoint(max); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range projecoes {
		projManager.RegisterProjection(p.Name(), p)
	}

	sequence := time.Now().UnixNano()
	academia := aggregates.NewAcademia()
	nivel := "fundamental"
	nif := fmt.Sprintf("%010d", sequence%10_000_000_000)
	codigo := fmt.Sprintf("R%06d", sequence%1_000_000)
	if err := academia.Criar("escolar", "private", "Academia recálculo", nif, codigo, "hash", "LUA", "Endereço de integração", nil, nil, nil, &nivel, nil, anos, nil); err != nil {
		t.Fatal(err)
	}
	auditAdmin := db.AuditContext{UserID: uuid.NewString(), UserType: "admin", IP: "127.0.0.1"}
	if err := repository.SaveWithAudit(academia, auditAdmin); err != nil {
		t.Fatal(err)
	}
	if err := academia.AtivarComAutor(uuid.New()); err != nil {
		t.Fatal(err)
	}
	if err := repository.SaveWithAudit(academia, auditAdmin); err != nil {
		t.Fatal(err)
	}
	testsupport.DefinirAnoLetivoParaTeste(t, client, academia.ID, academia.CodigoAcademia, "2025_2026", "escolar", academia.ID)
	if err := repository.SaveWithAudit(academia, db.AuditContext{UserID: academia.ID.String(), UserType: "academia", IP: "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	auditAcademia := db.AuditContext{UserID: academia.ID.String(), UserType: "academia", IP: "127.0.0.1"}
	fx := &recalcFixture{client: client, repository: repository, router: setupRouter(), academia: academia, projecoes: projecoes, worker: apoio.NewRecalculoWorker(client, repository)}
	return fx, auditAcademia, sequence
}

func setupRecalculoIntegration(t *testing.T) *recalcFixture {
	t.Helper()
	fx, auditAcademia, sequence := prepararBaseRecalculo(t, []string{"6_ano_fundamental", "7_ano_fundamental"})
	client, academia := fx.client, fx.academia

	materia, err := cadastros.NovaMateria("Matemática recálculo", "fundamental", []string{"6_ano_fundamental"}, academia.CodigoAcademia, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := cadastros.NovoMateriasRepo(client).Criar(context.Background(), auditAcademia, materia); err != nil {
		t.Fatal(err)
	}

	ano := "6_ano_fundamental"
	codigoAluno := fmt.Sprintf("%07d", sequence%10_000_000)
	tel := fmt.Sprintf("9%08d", sequence%100_000_000)
	bi := fmt.Sprintf("BI%09d", sequence%1_000_000_000)
	estudante := aggregates.NewEstudante()
	if err := estudante.CriarComVinculoComDocumentosOpcionais("Aluno recálculo", codigoAluno, "hash", nil, nil, &tel, nil, &bi, "masculino", time.Date(2013, 1, 1, 0, 0, 0, 0, time.UTC), &ano, nil, nil, nil, nil, &academia.ID, academia.CodigoAcademia); err != nil {
		t.Fatal(err)
	}
	if err := repository.SaveWithAudit(estudante, auditAcademia); err != nil {
		t.Fatal(err)
	}

	turma6, err := cadastros.NovaTurma("R6A", academia.CodigoAcademia, "6_ano_fundamental", nil, "manha", nil)
	if err != nil {
		t.Fatal(err)
	}
	turma7, err := cadastros.NovaTurma("R7A", academia.CodigoAcademia, "7_ano_fundamental", nil, "manha", nil)
	if err != nil {
		t.Fatal(err)
	}
	turmasRepo := cadastros.NovoTurmasRepo(client)
	for _, tm := range []*cadastros.Turma{turma6, turma7} {
		if err := turmasRepo.Criar(context.Background(), auditAcademia, tm); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := client.DB().Exec(`UPDATE projection_turmas SET estudantes = jsonb_build_array($1::text) WHERE codigo_turma = $2 AND codigo_academia = $3`, codigoAluno, turma6.CodigoTurma, academia.CodigoAcademia); err != nil {
		t.Fatal(err)
	}
	professorID := criarContaProfessorDireta(t, client, academia, sequence, 1)
	vincularProfessorDireto(t, client, professorID, academia.CodigoAcademia, turma6.CodigoTurma, materia.ID)
	tokenProf, err := middleware.GenerateToken(professorID, "professor")
	if err != nil {
		t.Fatal(err)
	}
	fx.codigoAluno, fx.materiaID, fx.professorID, fx.tokenProf = codigoAluno, materia.ID, professorID, tokenProf
	fx.turma6, fx.turma7 = turma6.CodigoTurma, turma7.CodigoTurma
	fx.processar(t)
	return fx
}

// ── helpers de cenário ──────────────────────────────────────────────────────────────────────────

func (fx *recalcFixture) lancar(t *testing.T, categoria, periodo string, valor float64) {
	t.Helper()
	corpo := fmt.Sprintf(`{"codigo_estudante":"%s","periodo":"%s","materia_disciplinar_id":"%s","tipo":"escolar","categoria":"%s","nota":%v}`, fx.codigoAluno, periodo, fx.materiaID, categoria, valor)
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPost, "/professor/notas", corpo); w.Code != http.StatusCreated {
		t.Fatalf("lançar %s/%s=%v: %d %s", categoria, periodo, valor, w.Code, w.Body.String())
	}
	fx.processar(t)
}

func (fx *recalcFixture) notaID(t *testing.T, categoria, periodo string) string {
	t.Helper()
	var id string
	if err := fx.client.DB().QueryRow(`SELECT id::text FROM projection_notas WHERE codigo_estudante=$1 AND categoria=$2 AND periodo=$3`, fx.codigoAluno, categoria, periodo).Scan(&id); err != nil {
		t.Fatalf("nota %s/%s: %v", categoria, periodo, err)
	}
	return id
}

func (fx *recalcFixture) corrigir(t *testing.T, categoria, periodo string, valor float64) {
	t.Helper()
	corpo := fmt.Sprintf(`{"nota":%v,"motivo":"revisão do professor"}`, valor)
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPatch, "/professor/notas/"+fx.notaID(t, categoria, periodo), corpo); w.Code != http.StatusOK {
		t.Fatalf("corrigir %s/%s=%v: %d %s", categoria, periodo, valor, w.Code, w.Body.String())
	}
	fx.processar(t)
}

func (fx *recalcFixture) remover(t *testing.T, categoria, periodo string) {
	t.Helper()
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodDelete, "/professor/notas/"+fx.notaID(t, categoria, periodo), `{"motivo":"lançada por engano"}`); w.Code != http.StatusOK {
		t.Fatalf("remover %s/%s: %d %s", categoria, periodo, w.Code, w.Body.String())
	}
	fx.processar(t)
}

type linhaAvaliacao struct {
	Type     string
	Aprovado bool
	Nota     float64
	Anterior sql.NullFloat64
	Recalc   bool
}

func (fx *recalcFixture) avaliacoes(t *testing.T) []linhaAvaliacao {
	t.Helper()
	rows, err := fx.client.DB().Query(`SELECT type, aprovado, COALESCE(nota_final,0)::float8, nota_final_anterior::float8, recalculada_em IS NOT NULL FROM projection_avaliacao_final WHERE codigo_estudante=$1 ORDER BY registered_at, id`, fx.codigoAluno)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []linhaAvaliacao
	for rows.Next() {
		var l linhaAvaliacao
		if err := rows.Scan(&l.Type, &l.Aprovado, &l.Nota, &l.Anterior, &l.Recalc); err != nil {
			t.Fatal(err)
		}
		out = append(out, l)
	}
	return out
}

func (fx *recalcFixture) anoEscolar(t *testing.T) string {
	t.Helper()
	var ano sql.NullString
	if err := fx.client.DB().QueryRow(`SELECT ano_escolar_fundamental FROM projection_estudantes WHERE codigo_estudante=$1`, fx.codigoAluno).Scan(&ano); err != nil {
		t.Fatal(err)
	}
	return ano.String
}

func (fx *recalcFixture) estaNaTurma(t *testing.T, codigoTurma string) bool {
	t.Helper()
	var n int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_turmas WHERE codigo_turma=$1 AND codigo_academia=$2 AND COALESCE(estudantes::jsonb,'[]'::jsonb) @> jsonb_build_array($3::text)`, codigoTurma, fx.academia.CodigoAcademia, fx.codigoAluno).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func (fx *recalcFixture) eventos(t *testing.T, tipo string) int {
	t.Helper()
	var n int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE event_type=$1 AND payload->>'codigo_estudante'=$2`, tipo, fx.codigoAluno).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// notasDoAno lança as notas do ano; o exame final (despertadora) dispara a avaliação "normal".
func (fx *recalcFixture) notasDoAno(t *testing.T, v float64) {
	for _, p := range []string{"1_trimestre", "2_trimestre", "3_trimestre"} {
		fx.lancar(t, "nota_professor", p, v)
		fx.lancar(t, "prova_trimestral", p, v)
	}
	fx.lancar(t, "exame_final", "3_trimestre", v)
}

func (fx *recalcFixture) exigirCadeia(t *testing.T, esperado ...linhaAvaliacao) {
	t.Helper()
	got := fx.avaliacoes(t)
	if len(got) != len(esperado) {
		t.Fatalf("cadeia de avaliações: esperava %d, veio %+v", len(esperado), got)
	}
	for i := range esperado {
		if got[i].Type != esperado[i].Type || got[i].Aprovado != esperado[i].Aprovado {
			t.Fatalf("avaliação %d: esperava %s aprovado=%v, veio %+v (cadeia %+v)", i, esperado[i].Type, esperado[i].Aprovado, got[i], got)
		}
	}
}

// agregado recarrega o estudante do ledger (replay de todos os eventos), que é o estado que decide as
// próximas escritas.
func (fx *recalcFixture) agregado(t *testing.T) *aggregates.Estudante {
	t.Helper()
	var id uuid.UUID
	if err := fx.client.DB().QueryRow(`SELECT id FROM projection_estudantes WHERE codigo_estudante=$1`, fx.codigoAluno).Scan(&id); err != nil {
		t.Fatal(err)
	}
	agg, err := fx.repository.Load(id, "Estudante")
	if err != nil {
		t.Fatalf("recarregar o estudante do ledger: %v", err)
	}
	return agg.(*aggregates.Estudante)
}

func (fx *recalcFixture) exigirNivel(t *testing.T, ano, turmaEsperada, turmaAusente string) {
	t.Helper()
	if a := fx.agregado(t); a.AnoEscolar == nil || *a.AnoEscolar != ano {
		t.Fatalf("o agregado (replay do ledger) está em %v, esperava %q", a.AnoEscolar, ano)
	}
	if got := fx.anoEscolar(t); got != ano {
		t.Fatalf("ano do estudante = %q, esperava %q", got, ano)
	}
	if !fx.estaNaTurma(t, turmaEsperada) {
		t.Fatalf("o estudante deveria estar na turma %s", turmaEsperada)
	}
	if fx.estaNaTurma(t, turmaAusente) {
		t.Fatalf("o estudante não deveria estar na turma %s", turmaAusente)
	}
}

// Aprovado → corrigir notas → reprovado (volta ao 6º ano e à turma de origem) → exame de recurso aprova →
// corrigir de novo → aprovado direto (o recurso é anulado) → reprovado com recurso reprovado → remover a nota
// do recurso (volta a aguardar o recurso).
func TestRecalculoRefazAAvaliacaoFinalDesdeOPrimeiroCalculo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRecalculoIntegration(t)

	// 1) Primeiro cálculo: aprovado, vai para o 7º ano e para a turma do 7º.
	fx.notasDoAno(t, 8)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: true})
	fx.exigirNivel(t, "7_ano_fundamental", fx.turma7, fx.turma6)

	// 2) O professor corrige notas e o resultado vira reprovado: tudo volta ao estado anterior à progressão.
	fx.corrigir(t, "nota_professor", "2_trimestre", 1)
	fx.corrigir(t, "prova_trimestral", "2_trimestre", 1)
	fx.corrigir(t, "nota_professor", "3_trimestre", 1)
	fx.corrigir(t, "exame_final", "3_trimestre", 1)
	if n := fx.recalcular(t); n != 1 {
		t.Fatalf("a fila deveria ter 1 estudante (as 4 correções se juntam), processou %d", n)
	}
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false})
	fx.exigirNivel(t, "6_ano_fundamental", fx.turma6, fx.turma7)
	if a := fx.avaliacoes(t)[0]; !a.Recalc || !a.Anterior.Valid || a.Anterior.Float64 != 8 {
		t.Fatalf("a avaliação deveria guardar o resultado anterior (8) e a marca de recálculo: %+v", a)
	}
	if dtos, err := projections.NewAvaliacaoFinalProjection(fx.client).GetByEstudante(fx.codigoAluno); err != nil || len(dtos) != 1 ||
		dtos[0].RecalculadaEm == nil || dtos[0].NotaFinalAnterior == nil || *dtos[0].NotaFinalAnterior != 8 || dtos[0].AprovadoAnterior == nil || !*dtos[0].AprovadoAnterior ||
		dtos[0].MotivoRecalculo == nil || !strings.Contains(*dtos[0].MotivoRecalculo, "antes: normal aprovado (8.00); agora: normal reprovado (3.33)") {
		t.Fatalf("a API de avaliações deve expor o resultado anterior e o motivo do recálculo: %+v err=%v", dtos, err)
	}
	if fx.eventos(t, "AvaliacaoFinalRecalculada") != 1 || fx.eventos(t, "AvaliacaoFinalEscolar") != 1 {
		t.Fatal("o evento original deve continuar no ledger e o recálculo deve ser um evento novo")
	}

	// 3) O exame de recurso (9) aprova: vai para o 7º ano.
	fx.lancar(t, "exame_recurso", "3_trimestre", 9)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false}, linhaAvaliacao{Type: "exame_recurso", Aprovado: true})
	fx.exigirNivel(t, "7_ano_fundamental", fx.turma7, fx.turma6)

	// 4) Corrige para o normal passar sem recurso: aprovado direto, o recurso some, vai para o 7º ano.
	fx.corrigir(t, "nota_professor", "2_trimestre", 9)
	fx.corrigir(t, "prova_trimestral", "2_trimestre", 9)
	fx.corrigir(t, "nota_professor", "3_trimestre", 9)
	fx.corrigir(t, "exame_final", "3_trimestre", 9)
	fx.recalcular(t)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: true})
	fx.exigirNivel(t, "7_ano_fundamental", fx.turma7, fx.turma6)

	// 5) Volta a reprovar e o exame de recurso (nota 2) reprova também: continua no 6º ano.
	fx.corrigir(t, "nota_professor", "2_trimestre", 1)
	fx.corrigir(t, "prova_trimestral", "2_trimestre", 1)
	fx.corrigir(t, "nota_professor", "3_trimestre", 1)
	fx.corrigir(t, "exame_final", "3_trimestre", 1)
	fx.corrigir(t, "exame_recurso", "3_trimestre", 2)
	fx.recalcular(t)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false}, linhaAvaliacao{Type: "exame_recurso", Aprovado: false})
	fx.exigirNivel(t, "6_ano_fundamental", fx.turma6, fx.turma7)

	// 6) Remover a nota do recurso (dispara o recálculo): o estudante volta a aguardar o recurso.
	fx.remover(t, "exame_recurso", "3_trimestre")
	fx.recalcular(t)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false})
	fx.exigirNivel(t, "6_ano_fundamental", fx.turma6, fx.turma7)

	// 7) Nada mudou: recalcular de novo não grava evento nenhum (idempotente).
	antes := fx.eventos(t, "AvaliacaoFinalRecalculada")
	if _, err := fx.client.DB().Exec(`INSERT INTO recalculo_avaliacao_final_pendente (codigo_estudante, codigo_academia, ano_lectivo, gatilho, criado_por, ledger_ref) VALUES ($1,$2,'2025_2026','teste',$3,0)`, fx.codigoAluno, fx.academia.CodigoAcademia, fx.professorID); err != nil {
		t.Fatal(err)
	}
	fx.recalcular(t)
	if depois := fx.eventos(t, "AvaliacaoFinalRecalculada"); depois != antes {
		t.Fatalf("recálculo sem mudança não pode gravar evento: %d -> %d", antes, depois)
	}

	// 8) Reconstruir as projeções do zero a partir do ledger dá o mesmo resultado.
	for _, p := range []projections.Projection{projections.NewEstudanteProjection(fx.client), projections.NewNotasProjection(fx.client), projections.NewAvaliacaoFinalProjection(fx.client)} {
		if err := p.Rebuild(); err != nil {
			t.Fatalf("rebuild %s: %v", p.Name(), err)
		}
	}
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false})
	if got := fx.anoEscolar(t); got != "6_ano_fundamental" {
		t.Fatalf("depois do rebuild o estudante deveria estar no 6º ano, está em %q", got)
	}
}

// Faltas acima do limite zeram a nota do professor no cálculo: corrigir e remover uma falta muda e desfaz o
// resultado, e a nota registrada nunca é alterada. (Depois de aprovado o estudante muda de ano e a rota não
// aceita falta nova daquele ano; corrigir e remover continuam valendo.)
func TestRecalculoPorFaltasCorrigidasERemovidas(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRecalculoIntegration(t)
	if _, err := fx.client.DB().Exec(`
		INSERT INTO projection_faltas_configuracao (codigo_academia, limite_faltas_por_periodo, reprovacao_por_faltas, version)
		VALUES ($1, 2, TRUE, 1)
		ON CONFLICT (codigo_academia) DO UPDATE SET limite_faltas_por_periodo = 2, reprovacao_por_faltas = TRUE`, fx.academia.CodigoAcademia); err != nil {
		t.Fatal(err)
	}
	// Duas faltas no 1º trimestre (no limite) e notas 5,5 durante o ano: o primeiro cálculo aprova.
	for _, dia := range []string{"2026-02-10", "2026-02-11"} {
		corpo := fmt.Sprintf(`{"codigo_estudante":"%s","data":"%s","periodo":"1_trimestre","materia_disciplinar_id":"%s","quantidade":1}`, fx.codigoAluno, dia, fx.materiaID)
		if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPost, "/professor/faltas", corpo); w.Code != http.StatusCreated {
			t.Fatalf("lançar falta %s: %d %s", dia, w.Code, w.Body.String())
		}
	}
	fx.processar(t)
	fx.notasDoAno(t, 5.5)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: true})
	fx.exigirNivel(t, "7_ano_fundamental", fx.turma7, fx.turma6)
	fotoAntes := fx.fotoNotas(t)

	var faltaID string
	if err := fx.client.DB().QueryRow(`SELECT id::text FROM projection_faltas WHERE codigo_estudante=$1 AND data='2026-02-11'`, fx.codigoAluno).Scan(&faltaID); err != nil {
		t.Fatal(err)
	}
	// Corrigir a falta para 2 aulas: 3 no total, acima do limite: a nota do professor do 1º trimestre vale 0 e reprova.
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPatch, "/professor/faltas/"+faltaID, `{"quantidade":2,"motivo":"foram duas aulas"}`); w.Code != http.StatusOK {
		t.Fatalf("corrigir falta: %d %s", w.Code, w.Body.String())
	}
	fx.recalcular(t)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false})
	fx.exigirNivel(t, "6_ano_fundamental", fx.turma6, fx.turma7)

	// Remover essa falta: 1 no total, dentro do limite: aprova de novo.
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodDelete, "/professor/faltas/"+faltaID, `{"motivo":"o aluno estava presente"}`); w.Code != http.StatusOK {
		t.Fatalf("remover falta: %d %s", w.Code, w.Body.String())
	}
	fx.processar(t)
	fx.recalcular(t)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: true})
	fx.exigirNivel(t, "7_ano_fundamental", fx.turma7, fx.turma6)

	if depois := fx.fotoNotas(t); depois != fotoAntes {
		t.Fatalf("as notas registradas não podem mudar com o recálculo por faltas:\nantes:  %s\ndepois: %s", fotoAntes, depois)
	}
}

func (fx *recalcFixture) fotoNotas(t *testing.T) string {
	t.Helper()
	rows, err := fx.client.DB().Query(`SELECT id::text||'|'||nota::text||'|'||version::text||'|'||COALESCE(valor_anterior::text,'') FROM projection_notas WHERE codigo_estudante=$1 ORDER BY id`, fx.codigoAluno)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := ""
	for rows.Next() {
		var l string
		_ = rows.Scan(&l)
		out += l + "\n"
	}
	return out
}

type superiorFixture struct {
	fx       *recalcFixture
	turma    string
	lancar   func(categoria string, nota float64)
	semestre func() int
}

// prepararSuperior cria uma academia superior com curso, cadeira, estudante e
// professor. mecanismo nulo = instituição ainda sem avaliação final no código.
func prepararSuperior(t *testing.T, mecanismo *avaliacaosuperior.Mecanismo) *superiorFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	fx, auditAcademia, sequence := prepararBaseRecalculo(t, []string{"1_ano_fundamental"}) // academia criada como escolar e convertida em superior logo abaixo
	client, academia := fx.client, fx.academia
	if _, err := client.DB().Exec(`UPDATE projection_academias SET nivel = 'superior', nivel_escolar = NULL WHERE id = $1`, academia.ID); err != nil {
		t.Fatal(err)
	}

	curso, err := cadastros.NovoCurso("Curso superior recálculo", "superior", "", []string{"1_ano_superior"}, []string{"1_semestre", "2_semestre"}, academia.CodigoAcademia)
	if err != nil {
		t.Fatal(err)
	}
	if err := cadastros.NovoCursosRepo(client).Criar(context.Background(), auditAcademia, curso); err != nil {
		t.Fatal(err)
	}
	cursoID := curso.ID
	materia, err := cadastros.NovaMateria("Cálculo recálculo", "superior", []string{"1_ano_superior"}, academia.CodigoAcademia, &cursoID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := materia.DefinirPeriodo("1_semestre"); err != nil {
		t.Fatal(err)
	}
	if err := cadastros.NovoMateriasRepo(client).Criar(context.Background(), auditAcademia, materia); err != nil {
		t.Fatal(err)
	}
	anoSup := "1_ano_superior"
	codigoAluno := fmt.Sprintf("%07d", sequence%10_000_000)
	tel := fmt.Sprintf("9%08d", sequence%100_000_000)
	bi := fmt.Sprintf("BI%09d", sequence%1_000_000_000)
	est := aggregates.NewEstudante()
	if err := est.CriarComVinculoComDocumentosOpcionais("Aluno superior recálculo", codigoAluno, "hash", nil, &tel, nil, &bi, nil, "feminino", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), nil, nil, &anoSup, nil, &cursoID, &academia.ID, academia.CodigoAcademia); err != nil {
		t.Fatal(err)
	}
	if err := repository.SaveWithAudit(est, auditAcademia); err != nil {
		t.Fatal(err)
	}
	turma, err := cadastros.NovaTurma("S1A", academia.CodigoAcademia, "1_ano_superior", &cursoID, "manha", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := cadastros.NovoTurmasRepo(client).Criar(context.Background(), auditAcademia, turma); err != nil {
		t.Fatal(err)
	}
	if _, err := client.DB().Exec(`UPDATE projection_turmas SET estudantes = jsonb_build_array($1::text) WHERE codigo_turma=$2 AND codigo_academia=$3`, codigoAluno, turma.CodigoTurma, academia.CodigoAcademia); err != nil {
		t.Fatal(err)
	}
	professorID := criarContaProfessorDireta(t, client, academia, sequence, 1)
	vincularProfessorDireto(t, client, professorID, academia.CodigoAcademia, turma.CodigoTurma, materia.ID)
	tokenProf, err := middleware.GenerateToken(professorID, "professor")
	if err != nil {
		t.Fatal(err)
	}
	if mecanismo != nil {
		t.Cleanup(avaliacaosuperior.Registrar(academia.CodigoAcademia, *mecanismo))
	}
	fx.codigoAluno, fx.materiaID, fx.professorID, fx.tokenProf = codigoAluno, materia.ID, professorID, tokenProf
	fx.processar(t)
	if _, err := client.DB().Exec(`UPDATE projection_estudantes SET semestre_atual = 1 WHERE codigo_estudante = $1`, codigoAluno); err != nil {
		t.Fatal(err)
	}

	lancar := func(cat string, v float64) {
		corpo := fmt.Sprintf(`{"codigo_estudante":"%s","periodo":"1_semestre","materia_disciplinar_id":"%s","tipo":"superior","categoria":"%s","nota":%v}`, codigoAluno, materia.ID, cat, v)
		if w := requestCorrecao(fx.router, tokenProf, http.MethodPost, "/professor/notas", corpo); w.Code != http.StatusCreated {
			t.Fatalf("lançar %s=%v: %d %s", cat, v, w.Code, w.Body.String())
		}
		fx.processar(t)
	}
	semestre := func() int {
		var s sql.NullInt64
		if err := client.DB().QueryRow(`SELECT semestre_atual FROM projection_estudantes WHERE codigo_estudante=$1`, codigoAluno).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return int(s.Int64)
	}

	return &superiorFixture{fx: fx, turma: turma.CodigoTurma, lancar: lancar, semestre: semestre}
}

var regraNormalTeste = avaliacaosuperior.Regra{
	Type: "normal", Nome: "Avaliação final", NotaMinimaAprovacao: 10,
	CategoriasEnvolvidas: []string{"pp1", "pp2"}, Formula: "(([pp1]+[pp2])/2)", NotaDespertadora: "pp2",
}

// Ensino superior: o mesmo recálculo, com semestre em vez de ano e sem mexer em turmas.
func TestRecalculoNoEnsinoSuperior(t *testing.T) {
	sup := prepararSuperior(t, &avaliacaosuperior.Mecanismo{Regras: []avaliacaosuperior.Regra{regraNormalTeste}})
	fx, lancar, semestre := sup.fx, sup.lancar, sup.semestre

	// Primeiro cálculo: (14+16)/2 = 15 ≥ 10 → aprovado, passa para o 2º semestre.
	lancar("pp1", 14)
	lancar("pp2", 16)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: true})
	if got := semestre(); got != 2 {
		t.Fatalf("depois de aprovado o estudante deveria estar no 2º semestre, está no %d", got)
	}

	// Corrige a pp2 para 2: (14+2)/2 = 8 < 10 → reprovado, volta ao 1º semestre (e não toca em turmas).
	fx.corrigir(t, "pp2", "1_semestre", 2)
	tokenAcademia, err := middleware.GenerateToken(fx.academia.ID, "academia")
	if err != nil {
		t.Fatal(err)
	}
	consulta := func(query string) string {
		t.Helper()
		w := requestCorrecao(fx.router, tokenAcademia, http.MethodGet, "/avaliacoes-estudante/"+fx.codigoAluno+query, "")
		if w.Code != http.StatusOK {
			t.Fatalf("GET avaliacoes-estudante: %d %s", w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	if body := consulta(""); !strings.Contains(body, `"recalculo_pendente":true`) {
		t.Fatalf("com a correção por processar há recálculo pendente: %s", body)
	}
	if body := consulta("?so_recalculadas=true"); !strings.Contains(body, `"total":0`) {
		t.Fatalf("ainda nada foi recalculado: %s", body)
	}
	fx.recalcular(t)
	if body := consulta("?so_recalculadas=true"); !strings.Contains(body, `"total":1`) || !strings.Contains(body, `"recalculo_pendente":false`) || !strings.Contains(body, "antes: normal aprovado") {
		t.Fatalf("depois do recálculo: %s", body)
	}
	if w := requestCorrecao(fx.router, tokenAcademia, http.MethodGet, "/reprovacoes?so_recalculadas=true", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), fx.codigoAluno) {
		t.Fatalf("filtro nas listas: %d %s", w.Code, w.Body.String())
	}
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false})
	if got := semestre(); got != 1 {
		t.Fatalf("depois do recálculo o estudante deveria voltar ao 1º semestre, está no %d", got)
	}
	if a := fx.agregado(t); a.SemestreAtual == nil || *a.SemestreAtual != 1 {
		t.Fatalf("o agregado (replay do ledger) deveria estar no 1º semestre: %v", a.SemestreAtual)
	}
	if !fx.estaNaTurma(t, sup.turma) {
		t.Fatal("no superior o recálculo não mexe em turmas")
	}
	if fx.eventos(t, "AvaliacaoFinalSuperior") != 1 || fx.eventos(t, "AvaliacaoFinalRecalculada") != 1 {
		t.Fatal("o evento original fica no ledger e o recálculo é um evento novo")
	}

	// Corrige de volta: aprovado de novo, 2º semestre.
	fx.corrigir(t, "pp2", "1_semestre", 18)
	fx.recalcular(t)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: true})
	if got := semestre(); got != 2 {
		t.Fatalf("aprovado de novo: esperava o 2º semestre, está no %d", got)
	}
}

// Sem mecanismo no código a avaliação final não é calculada (nunca um padrão
// silencioso), as categorias são só as quatro fixas e há aviso para todos.
func TestSuperiorSemMecanismo(t *testing.T) {
	sup := prepararSuperior(t, nil)
	fx := sup.fx
	sup.lancar("pp1", 14)
	sup.lancar("pp2", 16)
	fx.exigirCadeia(t)
	if got := sup.semestre(); got != 1 {
		t.Fatalf("sem mecanismo o estudante não progride: semestre %d", got)
	}

	codigo := fx.academia.CodigoAcademia
	tokenAcademia, err := middleware.GenerateToken(fx.academia.ID, "academia")
	if err != nil {
		t.Fatal(err)
	}
	ler := func(token, caminho string) string {
		t.Helper()
		w := requestCorrecao(fx.router, token, http.MethodGet, caminho, "")
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", caminho, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	for _, caminho := range []string{"/academia/categorias-nota", "/professor/categorias-nota"} {
		token := tokenAcademia
		if strings.HasPrefix(caminho, "/professor") {
			token = fx.tokenProf
		}
		body := ler(token, caminho)
		if !strings.Contains(body, `"total":4`) || !strings.Contains(body, `"exame_recurso"`) {
			t.Fatalf("%s devia devolver as quatro fixas: %s", caminho, body)
		}
	}
	body := ler(tokenAcademia, "/academia/avaliacao-final/disponibilidade")
	if !strings.Contains(body, `"disponivel":false`) || !strings.Contains(body, "Avaliação final indisponível no momento.") {
		t.Fatalf("disponibilidade: %s", body)
	}
	for _, rota := range [][2]string{{http.MethodPost, "/academia/categorias-nota"}, {http.MethodPost, "/academia/avaliacao-final/regras"}, {http.MethodGet, "/academia/avaliacao-final/regras"}} {
		if w := requestCorrecao(fx.router, tokenAcademia, rota[0], rota[1], "{}"); w.Code != http.StatusNotFound {
			t.Fatalf("%s %s devia ter sido removida: %d", rota[0], rota[1], w.Code)
		}
	}

	admins := &turmaVinculoFixture{client: fx.client, repository: fx.repository}
	criador := criarAdminCriador(t, admins)
	adminID, _ := criarAdminParaTeste(t, admins, criador, "gerente", "SenhaDeTeste#123")
	lista := ler(tokenDe(t, adminID, "admin"), "/dominis/avaliacao-final/sem-mecanismo")
	if !strings.Contains(lista, codigo) {
		t.Fatalf("a academia devia estar na lista dos admins: %s", lista)
	}
	remover := avaliacaosuperior.Registrar(codigo, avaliacaosuperior.Mecanismo{Regras: []avaliacaosuperior.Regra{regraNormalTeste}})
	defer remover()
	if lista := ler(tokenDe(t, adminID, "admin"), "/dominis/avaliacao-final/sem-mecanismo"); strings.Contains(lista, codigo) {
		t.Fatalf("com mecanismo publicado o aviso some: %s", lista)
	}
	if body := ler(tokenAcademia, "/academia/avaliacao-final/disponibilidade"); !strings.Contains(body, `"disponivel":true`) {
		t.Fatalf("disponibilidade com mecanismo: %s", body)
	}
}

// Reprovação com avaliação seguinte no mecanismo não é definitiva até ao fim da
// cadeia.
func TestSuperiorReprovacaoSoEDefinitivaNoFimDaCadeia(t *testing.T) {
	sup := prepararSuperior(t, &avaliacaosuperior.Mecanismo{Regras: []avaliacaosuperior.Regra{regraNormalTeste, {
		Type: "exame_recurso", Nome: "Exame de recurso", NotaMinimaAprovacao: 10,
		CategoriasEnvolvidas: []string{"exame_recurso"}, Formula: "[exame_recurso]",
		NotaDespertadora: "exame_recurso", AplicaSeReprovadoEmType: "normal",
	}}})
	fx := sup.fx
	tokenAcademia, err := middleware.GenerateToken(fx.academia.ID, "academia")
	if err != nil {
		t.Fatal(err)
	}
	reprovacoes := func() string {
		t.Helper()
		w := requestCorrecao(fx.router, tokenAcademia, http.MethodGet, "/reprovacoes", "")
		if w.Code != http.StatusOK {
			t.Fatalf("GET /reprovacoes: %d %s", w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	sup.lancar("pp1", 5)
	sup.lancar("pp2", 5)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false})
	if body := reprovacoes(); strings.Contains(body, fx.codigoAluno) {
		t.Fatalf("com recurso pendente a reprovação não é definitiva: %s", body)
	}
	sup.lancar("exame_recurso", 4)
	fx.exigirCadeia(t, linhaAvaliacao{Type: "normal", Aprovado: false}, linhaAvaliacao{Type: "exame_recurso", Aprovado: false})
	if body := reprovacoes(); !strings.Contains(body, fx.codigoAluno) || !strings.Contains(body, `"exame_recurso"`) {
		t.Fatalf("no fim da cadeia a reprovação aparece: %s", body)
	}
}

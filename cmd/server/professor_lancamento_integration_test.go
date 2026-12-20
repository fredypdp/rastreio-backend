package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/notas"
	"spuri/internal/projections"
)

// chamarComoJob monta o contexto como o worker de lotes (cmd/server/main.go, initJobs): só o
// id e o tipo da conta que criou o lote, sem codigo_academia e sem identidade efetiva.
func chamarComoJob(t *testing.T, fx *registrosCorrecaoFixture, tipo string, id uuid.UUID, corpo, recurso string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(corpo))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("user_id", id)
	c.Set("user_type", tipo)
	c.Set("dbClient", fx.client)
	c.Set("repository", fx.repository)
	c.Set("projManager", projManager)
	switch recurso {
	case "notas":
		notas.RegistrarNota(c)
	default:
		t.Fatalf("recurso de job desconhecido: %s", recurso)
	}
	return rec
}

// Plano 2, Parte 2 — notas e faltas só por professores (router, PostgreSQL e ledger reais).

func reconstruirNotasEFaltas(t *testing.T, fx *registrosCorrecaoFixture) {
	t.Helper()
	if err := projections.NewNotasProjection(fx.client).Rebuild(); err != nil {
		t.Fatalf("rebuild notas: %v", err)
	}
	if err := projections.NewFaltasProjection(fx.client).Rebuild(); err != nil {
		t.Fatalf("rebuild faltas: %v", err)
	}
}

func contarEventos(t *testing.T, fx *registrosCorrecaoFixture, tipo string) int {
	t.Helper()
	var n int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE event_type = $1`, tipo).Scan(&n); err != nil {
		t.Fatalf("contar eventos %s: %v", tipo, err)
	}
	return n
}

func corpoNota(fx *registrosCorrecaoFixture, categoria, periodo string, nota float64) string {
	return fmt.Sprintf(`{"codigo_estudante":"%s","periodo":"%s","materia_disciplinar_id":"%s","tipo":"escolar","categoria":"%s","nota":%v}`,
		fx.codigoAluno, periodo, fx.materiaID, categoria, nota)
}

func notaIDPorCategoria(t *testing.T, fx *registrosCorrecaoFixture, categoria, periodo string) (uuid.UUID, sql.NullString) {
	t.Helper()
	var id uuid.UUID
	var registradoPor sql.NullString
	err := fx.client.DB().QueryRow(`SELECT id, registrado_por::text FROM projection_notas WHERE codigo_estudante=$1 AND categoria=$2 AND periodo=$3`,
		fx.codigoAluno, categoria, periodo).Scan(&id, &registradoPor)
	if err != nil {
		t.Fatalf("nota %s/%s não encontrada na projeção: %v", categoria, periodo, err)
	}
	return id, registradoPor
}

func TestProfessorLancaCorrigeERemoveNota(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRegistrosCorrecaoIntegration(t)

	// Lançar: o autor gravado é o professor.
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPost, "/professor/notas", corpoNota(fx, "prova_trimestral", "1_trimestre", 7)); w.Code != http.StatusCreated {
		t.Fatalf("lançar nota: %d %s", w.Code, w.Body.String())
	}
	reconstruirNotasEFaltas(t, fx)
	id, autor := notaIDPorCategoria(t, fx, "prova_trimestral", "1_trimestre")
	if autor.String != fx.professorID.String() {
		t.Fatalf("registrado_por = %q, esperava o professor %s", autor.String, fx.professorID)
	}

	// Corrigir: corrigido_por é o professor; valor_anterior guarda o 7.
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPatch, "/professor/notas/"+id.String(), `{"nota":8.5,"motivo":"revisão da prova"}`); w.Code != http.StatusOK {
		t.Fatalf("corrigir nota: %d %s", w.Code, w.Body.String())
	}
	reconstruirNotasEFaltas(t, fx)
	var nota, anterior float64
	var corrigidoPor string
	if err := fx.client.DB().QueryRow(`SELECT nota::float8, valor_anterior::float8, corrigido_por::text FROM projection_notas WHERE id=$1`, id).Scan(&nota, &anterior, &corrigidoPor); err != nil {
		t.Fatal(err)
	}
	if nota != 8.5 || anterior != 7 || corrigidoPor != fx.professorID.String() {
		t.Fatalf("depois de corrigir: nota=%v anterior=%v corrigido_por=%s", nota, anterior, corrigidoPor)
	}

	// Remover exige motivo.
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodDelete, "/professor/notas/"+id.String(), `{}`); w.Code != http.StatusBadRequest {
		t.Fatalf("remover sem motivo deveria ser 400, veio %d %s", w.Code, w.Body.String())
	}
	registradas, removidas := contarEventos(t, fx, "NotasRegistradas"), contarEventos(t, fx, "NotaRemovida")
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodDelete, "/professor/notas/"+id.String(), `{"motivo":"lançada na turma errada"}`); w.Code != http.StatusOK {
		t.Fatalf("remover nota: %d %s", w.Code, w.Body.String())
	}
	// O evento original continua no ledger; a remoção é um evento novo.
	if got := contarEventos(t, fx, "NotasRegistradas"); got != registradas {
		t.Fatalf("a remoção não pode apagar NotasRegistradas: %d -> %d", registradas, got)
	}
	if got := contarEventos(t, fx, "NotaRemovida"); got != removidas+1 {
		t.Fatalf("NotaRemovida: %d -> %d, esperava +1", removidas, got)
	}
	// Sai da projeção e continua fora depois de reconstruir tudo do ledger.
	for i := 0; i < 2; i++ {
		var n int
		if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_notas WHERE id=$1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			// ainda não reconstruí: o evento processa pela projeção ao vivo ou no rebuild
			reconstruirNotasEFaltas(t, fx)
			continue
		}
		if n != 0 {
			t.Fatalf("a nota removida não deveria aparecer na projeção (rebuild)")
		}
	}
	var visiveis int
	_ = fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_notas WHERE id=$1`, id).Scan(&visiveis)
	if visiveis != 0 {
		t.Fatalf("a nota removida ainda aparece na projeção")
	}
	// Remover de novo: a nota já não existe.
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodDelete, "/professor/notas/"+id.String(), `{"motivo":"de novo"}`); w.Code != http.StatusNotFound {
		t.Fatalf("remover nota já removida: %d %s", w.Code, w.Body.String())
	}
	// A chave fica livre: dá para lançar de novo.
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPost, "/professor/notas", corpoNota(fx, "prova_trimestral", "1_trimestre", 6)); w.Code != http.StatusCreated {
		t.Fatalf("lançar de novo depois de remover: %d %s", w.Code, w.Body.String())
	}
}

func TestProfessorLancaCorrigeERemoveFalta(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRegistrosCorrecaoIntegration(t)

	if w := registrarFaltaCorrecaoComo(t, fx, fx.tokenProf, fx.codigoAluno, "2_trimestre", fx.materiaID, "2026-03-02"); w.Code != http.StatusCreated {
		t.Fatalf("lançar falta: %d %s", w.Code, w.Body.String())
	}
	reconstruirNotasEFaltas(t, fx)
	var id, autor string
	if err := fx.client.DB().QueryRow(`SELECT id::text, registrado_por::text FROM projection_faltas WHERE codigo_estudante=$1 AND periodo='2_trimestre'`, fx.codigoAluno).Scan(&id, &autor); err != nil {
		t.Fatal(err)
	}
	if autor != fx.professorID.String() {
		t.Fatalf("registrado_por = %s, esperava o professor", autor)
	}
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPatch, "/professor/faltas/"+id, `{"quantidade":2,"motivo":"duas aulas"}`); w.Code != http.StatusOK {
		t.Fatalf("corrigir falta: %d %s", w.Code, w.Body.String())
	}
	registradas := contarEventos(t, fx, "FaltasRegistradas")
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodDelete, "/professor/faltas/"+id, `{"motivo":"aluno estava presente"}`); w.Code != http.StatusOK {
		t.Fatalf("remover falta: %d %s", w.Code, w.Body.String())
	}
	if got := contarEventos(t, fx, "FaltasRegistradas"); got != registradas {
		t.Fatalf("a remoção não pode apagar FaltasRegistradas: %d -> %d", registradas, got)
	}
	if contarEventos(t, fx, "FaltaRemovida") < 1 {
		t.Fatal("faltou o evento FaltaRemovida no ledger")
	}
	reconstruirNotasEFaltas(t, fx)
	var n int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_faltas WHERE id::text=$1`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a falta removida não deveria aparecer (n=%d, err=%v)", n, err)
	}
	if w := registrarFaltaCorrecaoComo(t, fx, fx.tokenProf, fx.codigoAluno, "2_trimestre", fx.materiaID, "2026-03-02"); w.Code != http.StatusCreated {
		t.Fatalf("lançar a mesma falta depois de remover: %d %s", w.Code, w.Body.String())
	}
}

func registrarFaltaCorrecaoComo(t *testing.T, fx *registrosCorrecaoFixture, token, codigo, periodo string, materia uuid.UUID, data string) *httptest.ResponseRecorder {
	t.Helper()
	body := fmt.Sprintf(`{"codigo_estudante":"%s","data":"%s","periodo":"%s","materia_disciplinar_id":"%s","quantidade":1}`, codigo, data, periodo, materia)
	return requestCorrecao(fx.router, token, http.MethodPost, "/professor/faltas", body)
}

// Só o professor VINCULADO escreve: sem vínculo, de outra academia, academia e secretário não.
func TestProfessorSoLancaOndeTemVinculo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRegistrosCorrecaoIntegration(t)
	corpo := corpoNota(fx, "prova_trimestral", "1_trimestre", 7)

	for nome, token := range map[string]string{"professor sem vínculo": fx.tokenProfSemVinc, "professor de outra academia": fx.tokenProfOutra} {
		if w := requestCorrecao(fx.router, token, http.MethodPost, "/professor/notas", corpo); w.Code != http.StatusForbidden {
			t.Errorf("%s: lançar nota deveria ser 403, veio %d %s", nome, w.Code, w.Body.String())
		}
		if w := registrarFaltaCorrecaoComo(t, fx, token, fx.codigoAluno, "1_trimestre", fx.materiaID, "2026-03-03"); w.Code != http.StatusForbidden {
			t.Errorf("%s: lançar falta deveria ser 403, veio %d %s", nome, w.Code, w.Body.String())
		}
		if w := requestCorrecao(fx.router, token, http.MethodPatch, "/professor/notas/"+fx.notaID.String(), `{"nota":7,"motivo":"x"}`); w.Code != http.StatusForbidden {
			t.Errorf("%s: corrigir nota deveria ser 403, veio %d %s", nome, w.Code, w.Body.String())
		}
		if w := requestCorrecao(fx.router, token, http.MethodPatch, "/professor/faltas/"+fx.faltaID, `{"quantidade":1,"motivo":"x"}`); w.Code != http.StatusForbidden {
			t.Errorf("%s: corrigir falta deveria ser 403, veio %d %s", nome, w.Code, w.Body.String())
		}
		if w := requestCorrecao(fx.router, token, http.MethodDelete, "/professor/notas/"+fx.notaID.String(), `{"motivo":"x"}`); w.Code != http.StatusForbidden {
			t.Errorf("%s: remover nota deveria ser 403, veio %d %s", nome, w.Code, w.Body.String())
		}
		if w := requestCorrecao(fx.router, token, http.MethodDelete, "/professor/faltas/"+fx.faltaID, `{"motivo":"x"}`); w.Code != http.StatusForbidden {
			t.Errorf("%s: remover falta deveria ser 403, veio %d %s", nome, w.Code, w.Body.String())
		}
	}

	// Vínculo removido: o professor perde o direito de lançar naquela matéria (turma + matéria).
	if _, err := fx.client.DB().Exec(`UPDATE projection_professor_vinculos SET removido_em = NOW() WHERE professor_id=$1 AND materia_id=$2`, fx.professorID, fx.materiaID); err != nil {
		t.Fatal(err)
	}
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPost, "/professor/notas", corpo); w.Code != http.StatusForbidden {
		t.Errorf("vínculo removido: esperava 403, veio %d %s", w.Code, w.Body.String())
	}
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPatch, "/professor/notas/"+fx.notaID.String(), `{"nota":7,"motivo":"x"}`); w.Code != http.StatusForbidden {
		t.Errorf("vínculo removido: corrigir deveria ser 403, veio %d %s", w.Code, w.Body.String())
	}

	// Academia e secretário: o token da academia não entra na rota do professor, e as rotas antigas não existem mais.
	if w := requestCorrecao(fx.router, fx.token, http.MethodPost, "/professor/notas", corpo); w.Code != http.StatusForbidden {
		t.Errorf("academia em /professor/notas: esperava 403, veio %d", w.Code)
	}
	for _, rota := range []struct{ metodo, caminho string }{
		{http.MethodPost, "/academia/notas-aluno"}, {http.MethodPost, "/academia/notas-aluno/async"},
		{http.MethodPost, "/academia/faltas-aluno"}, {http.MethodPost, "/academia/faltas-aluno/async"},
		{http.MethodPatch, "/academia/notas-aluno/" + fx.notaID.String()}, {http.MethodPatch, "/academia/faltas-aluno/" + fx.faltaID},
		{http.MethodPut, "/academia/faltas-aluno/" + fx.faltaID + "/desvincular-sumario"},
	} {
		if w := requestCorrecao(fx.router, fx.token, rota.metodo, rota.caminho, `{}`); w.Code != http.StatusNotFound {
			t.Errorf("%s %s: a rota da academia não deveria existir (404), veio %d", rota.metodo, rota.caminho, w.Code)
		}
	}
	// Nada foi gravado pelas tentativas recusadas.
	reconstruirNotasEFaltas(t, fx)
	var n int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_notas WHERE codigo_estudante=$1 AND categoria='prova_trimestral'`, fx.codigoAluno).Scan(&n); err != nil || n != 0 {
		t.Fatalf("tentativas recusadas não podem gravar nota (n=%d err=%v)", n, err)
	}
}

// O lote (job) do professor roda com o tipo e o id da conta que o criou, sem codigo_academia no contexto.
func TestProfessorLoteUsaAContaDoDono(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRegistrosCorrecaoIntegration(t)
	ok := corpoNota(fx, "prova_trimestral", "2_trimestre", 9)

	rec := chamarComoJob(t, fx, "professor", fx.professorID, ok, "notas")
	if rec.Code != http.StatusCreated {
		t.Fatalf("item de lote do professor: %d %s", rec.Code, rec.Body.String())
	}
	// O mesmo item, vindo de um job de academia, é recusado.
	rec = chamarComoJob(t, fx, "academia", fx.academia.ID, corpoNota(fx, "prova_trimestral", "3_trimestre", 9), "notas")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("item de lote da academia deveria ser 403, veio %d %s", rec.Code, rec.Body.String())
	}
	reconstruirNotasEFaltas(t, fx)
	_, autor := notaIDPorCategoria(t, fx, "prova_trimestral", "2_trimestre")
	if autor.String != fx.professorID.String() {
		t.Fatalf("autor do item de lote = %q", autor.String)
	}
	var n int
	_ = fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_notas WHERE codigo_estudante=$1 AND periodo='3_trimestre' AND categoria='prova_trimestral'`, fx.codigoAluno).Scan(&n)
	if n != 0 {
		t.Fatal("o item de lote da academia não pode gravar")
	}
}

// Só consulta para a academia continua funcionando e mostra quem lançou.
func TestAcademiaConsultaNotasQueOProfessorLancou(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRegistrosCorrecaoIntegration(t)
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPost, "/professor/notas", corpoNota(fx, "prova_trimestral", "1_trimestre", 7)); w.Code != http.StatusCreated {
		t.Fatalf("lançar: %d %s", w.Code, w.Body.String())
	}
	reconstruirNotasEFaltas(t, fx)
	w := requestCorrecao(fx.router, fx.token, http.MethodGet, "/notas", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /notas da academia: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), fx.professorID.String()) {
		t.Fatalf("a consulta da academia deveria mostrar o professor como autor: %s", w.Body.String())
	}
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
}

// GET /professor/turmas usava array_length numa coluna JSONB e falhava com 500.
func TestProfessorListaAsSuasTurmasComTotalDeEstudantes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRegistrosCorrecaoIntegration(t)
	w := requestCorrecao(fx.router, fx.tokenProf, http.MethodGet, "/professor/turmas", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /professor/turmas: %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data []struct {
			Codigo string `json:"codigo_turma"`
			Total  int    `json:"total_estudantes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 1 || resp.Data[0].Total != 2 {
		t.Fatalf("esperava 1 turma com 2 estudantes, veio %s", w.Body.String())
	}
}

// Ano letivo corrente da academia do fixture (é o que o lançamento pela rota grava).
const anoLetivoTeste = "2025_2026"

// ── Plano 2, Parte 2: o zero por faltas é SÓ leitura ────────────────────────────────────────────

type fotoNotas struct {
	Linhas        string
	Registradas   int
	Corrigidas    int
	TotalNotasRow int
}

// fotografarNotas junta tudo o que não pode mudar: cada linha de projection_notas (nota, version,
// event_id, valor_anterior) e a contagem de eventos NotasRegistradas/NotaCorrigida no ledger.
func fotografarNotas(t *testing.T, fx *registrosCorrecaoFixture) fotoNotas {
	t.Helper()
	rows, err := fx.client.DB().Query(`SELECT id::text, nota::text, version::text, COALESCE(event_id::text,''), COALESCE(valor_anterior::text,'') FROM projection_notas WHERE codigo_estudante=$1 ORDER BY id`, fx.codigoAluno)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var sb strings.Builder
	n := 0
	for rows.Next() {
		var a, b, c, d, e string
		if err := rows.Scan(&a, &b, &c, &d, &e); err != nil {
			t.Fatal(err)
		}
		sb.WriteString(strings.Join([]string{a, b, c, d, e}, "|") + "\n")
		n++
	}
	return fotoNotas{Linhas: sb.String(), Registradas: contarEventos(t, fx, "NotasRegistradas"), Corrigidas: contarEventos(t, fx, "NotaCorrigida"), TotalNotasRow: n}
}

func calcularComoAvaliacaoFinal(t *testing.T, fx *registrosCorrecaoFixture) ([]aggregates.ResultadoMateriaAvaliacaoFinal, float64) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Set("dbClient", fx.client)
	regra := apoio.RegraAvaliacaoFinalDTO{
		ID: uuid.New(), CodigoAcademia: fx.academia.CodigoAcademia, Type: "normal", Nome: "teste",
		NotaMinimaAprovacao:  5,
		CategoriasEnvolvidas: []string{"nota_professor", "prova_trimestral"},
		Formula:              "(((([nota_professor,1_trimestre]+[prova_trimestral,1_trimestre])/2)+(([nota_professor,2_trimestre]+[prova_trimestral,2_trimestre])/2)+(([nota_professor,3_trimestre]+[prova_trimestral,3_trimestre])/2))/3)",
	}
	materia := projections.MateriaDTO{ID: fx.materiaID, CodigoAcademia: fx.academia.CodigoAcademia, Type: "escolar"}
	res, nota, _, _, _, err := apoio.CalcularResultadoMateriasAvaliacaoFinal(c, fx.codigoAluno, fx.academia.CodigoAcademia, anoLetivoTeste, "fundamental", "1_ano_fundamental", regra, []projections.MateriaDTO{materia}, nil)
	if err != nil {
		t.Fatalf("calcular avaliação final: %v", err)
	}
	return res, nota
}

func definirLimiteFaltas(t *testing.T, fx *registrosCorrecaoFixture, limite int) {
	t.Helper()
	if _, err := fx.client.DB().Exec(`
		INSERT INTO projection_faltas_configuracao (codigo_academia, limite_faltas_por_periodo, reprovacao_por_faltas, version)
		VALUES ($1, $2, TRUE, 1)
		ON CONFLICT (codigo_academia) DO UPDATE SET limite_faltas_por_periodo = $2, reprovacao_por_faltas = TRUE`,
		fx.academia.CodigoAcademia, limite); err != nil {
		t.Fatal(err)
	}
}

func totalFaltas2Trimestre(t *testing.T, fx *registrosCorrecaoFixture) int {
	t.Helper()
	var n int
	if err := fx.client.DB().QueryRow(`SELECT COALESCE(SUM(quantidade),0) FROM projection_faltas WHERE codigo_estudante=$1 AND materia_disciplinar_id=$2 AND periodo='2_trimestre'`, fx.codigoAluno, fx.materiaID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestZeroPorFaltasNaoAlteraANotaRegistrada(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRegistrosCorrecaoIntegration(t)

	// As notas do ano entram direto pelo agregado (sem disparar avaliação automática).
	for _, item := range []struct{ periodo, categoria string }{
		{"1_trimestre", "nota_professor"}, {"1_trimestre", "prova_trimestral"}, {"2_trimestre", "nota_professor"}, {"2_trimestre", "prova_trimestral"},
		{"3_trimestre", "nota_professor"}, {"3_trimestre", "prova_trimestral"},
	} {
		if err := fx.estudante.RegistrarNota(fx.academia.CodigoAcademia, anoLetivoTeste, "1_ano_fundamental", item.periodo, fx.materiaID, aggregates.TipoEscolar, item.categoria, 10, nil, []string{"nota_professor", "prova_trimestral"}, aggregates.PeriodosEscolar, fx.academia.ID, 10); err != nil {
			t.Fatalf("registrar nota %s/%s: %v", item.periodo, item.categoria, err)
		}
	}
	if err := fx.repository.SaveWithAudit(fx.estudante, db.AuditContext{UserID: fx.academia.ID.String(), UserType: "academia", IP: "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	// Faltas do 2º trimestre pelo professor (duas aulas em dias diferentes).
	for _, dia := range []string{"2026-04-01", "2026-04-02", "2026-04-03"} {
		if w := registrarFaltaCorrecaoComo(t, fx, fx.tokenProf, fx.codigoAluno, "2_trimestre", fx.materiaID, dia); w.Code != http.StatusCreated {
			t.Fatalf("lançar falta %s: %d %s", dia, w.Code, w.Body.String())
		}
	}
	reconstruirNotasEFaltas(t, fx)
	total := totalFaltas2Trimestre(t, fx)
	if total < 3 {
		t.Fatalf("total de faltas do 2º trimestre = %d", total)
	}

	antes := fotografarNotas(t, fx)

	// Limite abaixo do total: o cálculo zera a nota do professor do 2º trimestre, só na leitura.
	definirLimiteFaltas(t, fx, total-1)
	resExcedido, notaExcedido := calcularComoAvaliacaoFinal(t, fx)
	if len(resExcedido[0].NotasZeradasPorFaltas) != 1 || resExcedido[0].NotasZeradasPorFaltas[0].Periodo != "2_trimestre" {
		t.Fatalf("esperava 1 nota zerada (2_trimestre), veio %+v", resExcedido[0].NotasZeradasPorFaltas)
	}
	if depois := fotografarNotas(t, fx); depois != antes {
		t.Fatalf("o cálculo alterou notas ou o ledger:\nantes:  %+v\ndepois: %+v", antes, depois)
	}

	// Limite no total (ou acima): o cálculo volta a usar a nota original.
	definirLimiteFaltas(t, fx, total)
	resNormal, notaNormal := calcularComoAvaliacaoFinal(t, fx)
	if len(resNormal[0].NotasZeradasPorFaltas) != 0 {
		t.Fatalf("sem excesso não deveria zerar nada: %+v", resNormal[0].NotasZeradasPorFaltas)
	}
	if !(notaExcedido < notaNormal) {
		t.Fatalf("a nota final com excesso (%v) deveria ser menor que sem excesso (%v)", notaExcedido, notaNormal)
	}
	if depois := fotografarNotas(t, fx); depois != antes {
		t.Fatal("subir o limite não pode alterar notas nem o ledger")
	}

	// Faltas adicionadas, alteradas e removidas: as notas registradas continuam idênticas.
	definirLimiteFaltas(t, fx, total)
	w := registrarFaltaCorrecaoComo(t, fx, fx.tokenProf, fx.codigoAluno, "2_trimestre", fx.materiaID, "2026-04-04") // adiciona: passa do limite
	if w.Code != http.StatusCreated {
		t.Fatalf("falta extra: %d %s", w.Code, w.Body.String())
	}
	reconstruirNotasEFaltas(t, fx)
	if r, _ := calcularComoAvaliacaoFinal(t, fx); len(r[0].NotasZeradasPorFaltas) != 1 {
		t.Fatalf("depois de adicionar a falta deveria zerar, veio %+v", r[0].NotasZeradasPorFaltas)
	}
	var faltaID string
	if err := fx.client.DB().QueryRow(`SELECT id::text FROM projection_faltas WHERE codigo_estudante=$1 AND periodo='2_trimestre' AND data='2026-04-04'`, fx.codigoAluno).Scan(&faltaID); err != nil {
		t.Fatal(err)
	}
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodPatch, "/professor/faltas/"+faltaID, `{"quantidade":2,"motivo":"duas aulas"}`); w.Code != http.StatusOK {
		t.Fatalf("alterar falta: %d %s", w.Code, w.Body.String())
	}
	reconstruirNotasEFaltas(t, fx)
	if r, _ := calcularComoAvaliacaoFinal(t, fx); len(r[0].NotasZeradasPorFaltas) != 1 {
		t.Fatalf("depois de alterar a falta deveria zerar, veio %+v", r[0].NotasZeradasPorFaltas)
	}
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodDelete, "/professor/faltas/"+faltaID, `{"motivo":"engano"}`); w.Code != http.StatusOK {
		t.Fatalf("remover falta: %d %s", w.Code, w.Body.String())
	}
	reconstruirNotasEFaltas(t, fx)
	if r, _ := calcularComoAvaliacaoFinal(t, fx); len(r[0].NotasZeradasPorFaltas) != 0 {
		t.Fatalf("depois de remover a falta não deveria zerar, veio %+v", r[0].NotasZeradasPorFaltas)
	}
	if depois := fotografarNotas(t, fx); depois != antes {
		t.Fatalf("faltas adicionadas/alteradas/removidas alteraram as notas ou o ledger de notas:\nantes:  %+v\ndepois: %+v", antes, depois)
	}
}

// O professor monta sozinho o lançamento: vínculos (com tipo e período da matéria) e categorias de nota.
func TestProfessorConsultaVinculosECategoriasParaLancar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupRegistrosCorrecaoIntegration(t)
	w := requestCorrecao(fx.router, fx.tokenProf, http.MethodGet, "/professor/vinculos", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"materia_tipo"`) || !strings.Contains(w.Body.String(), `"materia_periodo"`) {
		t.Fatalf("GET /professor/vinculos: %d %s", w.Code, w.Body.String())
	}
	w = requestCorrecao(fx.router, fx.tokenProf, http.MethodGet, "/professor/categorias-nota", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "nota_professor") {
		t.Fatalf("GET /professor/categorias-nota: %d %s", w.Code, w.Body.String())
	}
	if w := requestCorrecao(fx.router, fx.token, http.MethodGet, "/professor/categorias-nota", ""); w.Code != http.StatusForbidden {
		t.Fatalf("a academia não usa a rota do professor: %d", w.Code)
	}
	// Sumários (para o modelo de planilha de faltas): só de matéria a que ele tem vínculo.
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodGet, "/professor/sumarios?materia_id="+fx.materiaID.String(), ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"sumarios"`) {
		t.Fatalf("GET /professor/sumarios com vínculo: %d %s", w.Code, w.Body.String())
	}
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodGet, "/professor/sumarios?materia_id="+uuid.NewString(), ""); w.Code != http.StatusForbidden {
		t.Fatalf("sumários de matéria sem vínculo deveriam ser 403: %d", w.Code)
	}
	if w := requestCorrecao(fx.router, fx.tokenProf, http.MethodGet, "/professor/sumarios", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("materia_id é obrigatório: %d", w.Code)
	}
	if w := requestCorrecao(fx.router, fx.tokenProfSemVinc, http.MethodGet, "/professor/sumarios?materia_id="+fx.materiaID.String(), ""); w.Code != http.StatusForbidden {
		t.Fatalf("professor sem vínculo não lista sumários: %d", w.Code)
	}
}

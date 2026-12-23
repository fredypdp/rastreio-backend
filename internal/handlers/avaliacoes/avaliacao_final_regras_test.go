package avaliacoes

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"spuri/internal/handlers/apoio"
)

func TestValidarFormulaAvaliacaoExtraiCategorias(t *testing.T) {
	_, categorias, err := validarFormulaAvaliacao("([nota_escola,1_trimestre]+[nota_exame,3_trimestre])/2", nil)
	if err != nil {
		t.Fatalf("validarFormulaAvaliacao() unexpected error = %v", err)
	}
	want := []string{"nota_escola", "nota_exame"}
	if !mesmasCategorias(categorias, want) {
		t.Fatalf("categorias = %v, want %v", categorias, want)
	}
}

func TestValidarFormulaAvaliacaoRejeitaCategoriasInformadasDiferentesDaFormula(t *testing.T) {
	_, _, err := validarFormulaAvaliacao("[nota_escola,1_trimestre]", []string{"nota_escola", "nota_exame"})
	if err == nil {
		t.Fatal("validarFormulaAvaliacao() should reject extra categorias_envolvidas")
	}
}

func TestMesmosAnosAcademicosIgnoraOrdem(t *testing.T) {
	if !mesmosAnosAcademicos([]string{"2_ano_fundamental", "1_ano_fundamental"}, []string{"1_ano_fundamental", "2_ano_fundamental"}) {
		t.Fatal("mesmosAnosAcademicos() should ignore order")
	}
}

func ptrInt(v int) *int { return &v }

func TestMotivoProgressaoFundamentalSemOferta(t *testing.T) {
	proximo := "6_ano_fundamental"
	motivo := apoio.MotivoProgressaoFundamentalSemOferta(true, &proximo, []string{"1_ano_fundamental", "5_ano_fundamental"})
	if motivo == nil || *motivo != apoio.MotivoAcademiaSemOfertaProximoAnoFundamental {
		t.Fatalf("motivoProgressaoFundamentalSemOferta() = %v, want motivo sem oferta", motivo)
	}
}

func TestMotivoProgressaoFundamentalSemOfertaIgnoraQuandoOfertadoOuFinalizado(t *testing.T) {
	proximo := "6_ano_fundamental"
	if motivo := apoio.MotivoProgressaoFundamentalSemOferta(true, &proximo, []string{"6_ano_fundamental"}); motivo != nil {
		t.Fatalf("motivo ofertado = %v, want nil", *motivo)
	}
	if motivo := apoio.MotivoProgressaoFundamentalSemOferta(true, nil, []string{"9_ano_fundamental"}); motivo != nil {
		t.Fatalf("motivo ciclo finalizado = %v, want nil", *motivo)
	}
	if motivo := apoio.MotivoProgressaoFundamentalSemOferta(false, &proximo, nil); motivo != nil {
		t.Fatalf("motivo reprovação = %v, want nil", *motivo)
	}
}

func TestCalcularProximoAnoFundamentalDiferenciaPromocaoFinalizacaoEReprovacao(t *testing.T) {
	proximo, err := apoio.CalcularProximoAnoFundamental("8_ano_fundamental", true)
	if err != nil {
		t.Fatalf("calcularProximoAnoFundamental() unexpected error = %v", err)
	}
	if proximo == nil || *proximo != "9_ano_fundamental" {
		t.Fatalf("proximo 8º aprovado = %v, want 9_ano_fundamental", proximo)
	}

	finalizado, err := apoio.CalcularProximoAnoFundamental("9_ano_fundamental", true)
	if err != nil {
		t.Fatalf("calcularProximoAnoFundamental() unexpected error = %v", err)
	}
	if finalizado != nil {
		t.Fatalf("proximo 9º aprovado = %v, want nil para finalização real", *finalizado)
	}

	reprovado, err := apoio.CalcularProximoAnoFundamental("5_ano_fundamental", false)
	if err != nil {
		t.Fatalf("calcularProximoAnoFundamental() unexpected error = %v", err)
	}
	if reprovado != nil {
		t.Fatalf("proximo reprovado = %v, want nil", *reprovado)
	}
}

func TestMotivoProgressaoFundamentalSemOfertaAcademiaMistaNaoUsaAnoMedio(t *testing.T) {
	proximo := "6_ano_fundamental"
	motivo := apoio.MotivoProgressaoFundamentalSemOferta(true, &proximo, []string{
		"1_ano_fundamental",
		"2_ano_fundamental",
		"3_ano_fundamental",
		"4_ano_fundamental",
		"5_ano_fundamental",
		"1_ano_medio",
	})
	if motivo == nil || *motivo != apoio.MotivoAcademiaSemOfertaProximoAnoFundamental {
		t.Fatalf("motivo academia mista sem 6º fundamental = %v, want motivo sem oferta", motivo)
	}
}

func TestParseFiltrosAvaliacaoFinalUsaNivelERejeitaTipoEnsino(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest("GET", "/avaliacoes?nivel=medio", nil)
	filtros, err := parseFiltrosAvaliacaoFinal(ctx)
	if err != nil {
		t.Fatalf("parseFiltrosAvaliacaoFinal() unexpected error = %v", err)
	}
	if filtros.Nivel == nil || *filtros.Nivel != "medio" {
		t.Fatalf("nivel filter = %#v, want medio", filtros.Nivel)
	}

	ctx, _ = gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest("GET", "/avaliacoes?tipo_ensino=medio", nil)
	if _, err := parseFiltrosAvaliacaoFinal(ctx); err == nil || !strings.Contains(err.Error(), "tipo_ensino") {
		t.Fatalf("legacy tipo_ensino filter should be rejected, err=%v", err)
	}
}

func TestRegraAvaliacaoFinalDTONaoExpoeMateriasChave(t *testing.T) {
	body, err := json.Marshal(apoio.RegraAvaliacaoFinalDTO{Nivel: "medio", Type: "exame", Nome: "Exame", Formula: "[nota_exame]", NotaMinimaAprovacao: 10})
	if err != nil {
		t.Fatalf("json.Marshal() unexpected error = %v", err)
	}
	if strings.Contains(string(body), "materias_chave") {
		t.Fatalf("regraAvaliacaoFinalDTO expôs materias_chave: %s", string(body))
	}
}

func TestRegraAvaliacaoFinalDTOExpoeNotaDespertadoraNaRaiz(t *testing.T) {
	nota := "nota_exame"
	body, err := json.Marshal(apoio.RegraAvaliacaoFinalDTO{Nivel: "fundamental", Type: "exame", Nome: "Exame", Formula: "[nota_exame,3_trimestre]", NotaMinimaAprovacao: 10, NotaDespertadora: &nota})
	if err != nil {
		t.Fatalf("json.Marshal() unexpected error = %v", err)
	}
	if !strings.Contains(string(body), `"nota_despertadora":"nota_exame"`) {
		t.Fatalf("regraAvaliacaoFinalDTO não expôs nota_despertadora da raiz: %s", string(body))
	}
}

func TestRegraAvaliacaoFinalEscolarFixaPAPExigeCursoTecnico(t *testing.T) {
	cursoID := uuid.New().String()
	if regra := apoio.RegraAvaliacaoFinalEscolarFixa("ACA001", "medio", "4_ano_medio", "normal", &cursoID, "regular"); regra != nil {
		t.Fatalf("4_ano_medio regular não deve expor regra PAP: %#v", regra)
	}
	regra := apoio.RegraAvaliacaoFinalEscolarFixa("ACA001", "medio", "4_ano_medio", "normal", &cursoID, "tecnico")
	if regra == nil {
		t.Fatal("4_ano_medio técnico deve expor regra PAP")
	}
	if regra.NotaDespertadora == nil || *regra.NotaDespertadora != apoio.CategoriaNotaPAP {
		t.Fatalf("nota despertadora = %v, want %s", regra.NotaDespertadora, apoio.CategoriaNotaPAP)
	}
	if regra.Formula != "[nota_pap,3_trimestre]" || regra.NotaMinimaAprovacao != 10 {
		t.Fatalf("regra PAP inesperada: formula=%s minima=%.2f", regra.Formula, regra.NotaMinimaAprovacao)
	}
}

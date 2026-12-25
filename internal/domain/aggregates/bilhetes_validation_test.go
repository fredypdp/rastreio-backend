package aggregates

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestEstudanteCriarComVinculoRejeitaBilheteEPassaporteJuntos(t *testing.T) {
	bi, passaporte, tel := "001LA001", "N1234567", "923000000"
	err := NewEstudante().CriarComVinculo("Aluno Teste", "ABC1234", strings.Repeat("a", 60), nil, &tel, nil,
		&bi, &passaporte, "masculino", time.Now().AddDate(-10, 0, 0), nil, nil, nil, nil, nil, nil, "ACA2026")
	if err == nil || !strings.Contains(err.Error(), "nunca os dois") {
		t.Fatalf("esperava recusa de BI + passaporte, recebeu %v", err)
	}
}

func TestEstudanteAtualizarDadosPessoaisRejeitaEdicaoDePassaporte(t *testing.T) {
	passaporte, tel := "N1234567", "923000000"
	estudante := NewEstudante()
	estudante.Telefone = &tel
	err := estudante.AtualizarDadosPessoais(nil, nil, nil, nil, nil, &passaporte, nil)
	if err == nil || !strings.Contains(err.Error(), "passaporte não pode ser alterado") {
		t.Fatalf("esperava erro de campo imutável, recebeu %v", err)
	}
}

func TestEstudanteCriarComVinculoAceitaPrimeiroFundamentalSemComprovativoAcademico(t *testing.T) {
	bi := "001LA002"
	tel := "923000000"
	telResp := "924000000"
	anoFundamental := "1_ano_fundamental"

	estudante := NewEstudante()
	err := estudante.CriarComVinculo(
		"Aluno Teste",
		"ABC1235",
		strings.Repeat("a", 60),
		nil,
		&tel,
		&telResp,
		&bi,
		nil,
		"masculino",
		time.Now().AddDate(-10, 0, 0),
		&anoFundamental,
		nil,
		nil,
		nil,
		nil,
		nil,
		"ACA2026",
		map[string]DocumentoMatricula{
			"bi_estudante":                  {Path: "bi-estudante.pdf"},
			"certificado_6_ano_fundamental": {},
		},
	)
	if err != nil {
		t.Fatalf("não esperava erro de comprovativo acadêmico no 1_ano_fundamental, recebeu %v", err)
	}
}

func TestEstudanteCriarComVinculoAceitaDocumentoEscolarComDownloadURL(t *testing.T) {
	bi := "001LA004"
	tel := "923000000"
	telResp := "924000000"
	anoFundamental := "1_ano_fundamental"

	estudante := NewEstudante()
	err := estudante.CriarComVinculo(
		"Aluno Teste",
		"ABC1236",
		strings.Repeat("a", 60),
		nil,
		&tel,
		&telResp,
		&bi,
		nil,
		"feminino",
		time.Now().AddDate(-10, 0, 0),
		&anoFundamental,
		nil,
		nil,
		nil,
		nil,
		nil,
		"ACA2026",
		map[string]DocumentoMatricula{
			"bi_estudante": {FileURL: "https://example.com/bi-estudante.pdf"},
			"declaracao":   {Path: "declaracao.pdf", AnoAcademico: "9_ano_fundamental"},
		},
	)
	if err != nil {
		t.Fatalf("não esperava erro com documentos válidos, recebeu %v", err)
	}
}

func TestValidarDocumentosMatriculaRegrasAcademicasPorAno(t *testing.T) {
	bi := "001LA010"
	docsIdentificacao := map[string]DocumentoMatricula{
		"bi_estudante": {Path: "bi-estudante.pdf"},
	}

	anoPrimeiroFundamental := "1_ano_fundamental"
	if err := ValidarDocumentosMatricula(&bi, nil, &anoPrimeiroFundamental, nil, nil, docsIdentificacao); err != nil {
		t.Fatalf("1_ano_fundamental não deve exigir declaração/certificado: %v", err)
	}

	anoSetimo := "7_ano_fundamental"
	if err := ValidarDocumentosMatricula(&bi, nil, &anoSetimo, nil, nil, docsIdentificacao); err == nil || !strings.Contains(err.Error(), "certificado da 6ª Classe") {
		t.Fatalf("7_ano_fundamental deve exigir certificado da 6ª Classe ou declaração, recebeu %v", err)
	}
	docsSetimo := map[string]DocumentoMatricula{
		"bi_estudante":                  {Path: "bi-estudante.pdf"},
		"certificado_6_ano_fundamental": {Path: "certificado.pdf"},
	}
	if err := ValidarDocumentosMatricula(&bi, nil, &anoSetimo, nil, nil, docsSetimo); err != nil {
		t.Fatalf("7_ano_fundamental deve aceitar certificado da 6ª Classe: %v", err)
	}

	anoMedio := "1_ano_medio"
	docsDeclaracao := map[string]DocumentoMatricula{
		"bi_estudante": {Path: "bi-estudante.pdf"},
		"declaracao":   {Path: "declaracao.pdf", AnoAcademico: "9_ano_fundamental"},
	}
	if err := ValidarDocumentosMatricula(&bi, nil, nil, &anoMedio, nil, docsDeclaracao); err != nil {
		t.Fatalf("1_ano_medio deve aceitar declaração alternativa: %v", err)
	}
}

func TestValidarDocumentosMatriculaDeclaracaoAnoAnteriorObrigatorio(t *testing.T) {
	bi := "001LA040"
	anoSegundo := "2_ano_fundamental"
	base := map[string]DocumentoMatricula{
		"bi_estudante": {Path: "bi-estudante.pdf"},
	}

	docsValidos := map[string]DocumentoMatricula{
		"bi_estudante": {Path: "bi-estudante.pdf"},
		"declaracao":   {Path: "declaracao.pdf", AnoAcademico: "1_ano_fundamental"},
	}
	if err := ValidarDocumentosMatricula(&bi, nil, &anoSegundo, nil, nil, docsValidos); err != nil {
		t.Fatalf("2_ano_fundamental deve aceitar declaração do 1_ano_fundamental: %v", err)
	}
	if err := ValidarDocumentosMatricula(&bi, nil, &anoSegundo, nil, nil, base); err == nil || !strings.Contains(err.Error(), "1_ano_fundamental") {
		t.Fatalf("2_ano_fundamental deve exigir declaração do ano anterior, recebeu %v", err)
	}

	for nome, anoDeclaracao := range map[string]string{
		"mesmo ano":             "2_ano_fundamental",
		"posterior":             "3_ano_fundamental",
		"anterior não imediato": "9_ano_fundamental",
		"sem ano":               "",
	} {
		docs := map[string]DocumentoMatricula{
			"bi_estudante": {Path: "bi-estudante.pdf"},
			"declaracao":   {Path: "declaracao.pdf", AnoAcademico: anoDeclaracao},
		}
		if err := ValidarDocumentosMatricula(&bi, nil, &anoSegundo, nil, nil, docs); err == nil || !strings.Contains(err.Error(), "1_ano_fundamental") {
			t.Fatalf("declaração com %s deve ser rejeitada e informar ano esperado, recebeu %v", nome, err)
		}
	}
}

func TestValidarDocumentosMatriculaCertificadoComDeclaracaoAlternativaAnoAnterior(t *testing.T) {
	bi := "001LA050"
	anoSetimo := "7_ano_fundamental"
	docsDeclaracao := map[string]DocumentoMatricula{
		"bi_estudante": {Path: "bi-estudante.pdf"},
		"declaracao":   {Path: "declaracao.pdf", AnoAcademico: "6_ano_fundamental"},
	}
	if err := ValidarDocumentosMatricula(&bi, nil, &anoSetimo, nil, nil, docsDeclaracao); err != nil {
		t.Fatalf("7_ano_fundamental deve aceitar declaração alternativa do 6_ano_fundamental: %v", err)
	}
	docsIncorretos := map[string]DocumentoMatricula{
		"bi_estudante": {Path: "bi-estudante.pdf"},
		"declaracao":   {Path: "declaracao.pdf", AnoAcademico: "5_ano_fundamental"},
	}
	if err := ValidarDocumentosMatricula(&bi, nil, &anoSetimo, nil, nil, docsIncorretos); err == nil || !strings.Contains(err.Error(), "6_ano_fundamental") {
		t.Fatalf("7_ano_fundamental deve rejeitar declaração alternativa de ano incorreto, recebeu %v", err)
	}
}

func TestValidarDocumentosMatriculaSuperiorExigeBIEstudanteENaoEncarregado(t *testing.T) {
	bi := "001LA020"
	anoSuperior := "1_ano_superior"
	docs := map[string]DocumentoMatricula{
		"bi_estudante":             {Path: "bi-estudante.pdf"},
		"certificado_ensino_medio": {Path: "certificado-medio.pdf"},
	}
	if err := ValidarDocumentosMatricula(&bi, nil, nil, nil, &anoSuperior, docs); err != nil {
		t.Fatalf("ensino superior deve aceitar BI do estudante sem BI do encarregado: %v", err)
	}
	if err := ValidarDocumentosMatricula(nil, nil, nil, nil, &anoSuperior, docs); err == nil || !strings.Contains(err.Error(), "bilhete_identidade (ou passaporte) é obrigatório") {
		t.Fatalf("ensino superior deve rejeitar ausência do campo BI do estudante, recebeu %v", err)
	}
	if err := ValidarDocumentosMatricula(&bi, nil, nil, nil, &anoSuperior, map[string]DocumentoMatricula{"certificado_ensino_medio": {Path: "certificado.pdf"}}); err == nil || !strings.Contains(err.Error(), "bi_estudante") {
		t.Fatalf("ensino superior deve rejeitar ausência do documento BI do estudante, recebeu %v", err)
	}
	// Parte 9: o passaporte cumpre a exigência do BI no superior.
	passaporte := "N1234567"
	docsPass := map[string]DocumentoMatricula{"passaporte_estudante": {Path: "p.pdf"}, "certificado_ensino_medio": {Path: "c.pdf"}}
	if err := ValidarDocumentosMatricula(nil, &passaporte, nil, nil, &anoSuperior, docsPass); err != nil {
		t.Fatalf("ensino superior deve aceitar passaporte no lugar do BI: %v", err)
	}
}

func TestValidarDocumentosMatriculaNumeroEDocumentoAndamJuntos(t *testing.T) {
	bi, passaporte, ano := "001LA030", "N1234567", "1_ano_fundamental"
	casos := map[string]struct {
		bi, pass *string
		docs     map[string]DocumentoMatricula
		erro     string
	}{
		"BI sem PDF":                     {&bi, nil, map[string]DocumentoMatricula{}, "bi_estudante"},
		"PDF de BI sem número":           {nil, nil, map[string]DocumentoMatricula{"bi_estudante": {Path: "x"}, "cedula_estudante": {Path: "c"}}, "sem o número"},
		"passaporte sem PDF":             {nil, &passaporte, map[string]DocumentoMatricula{}, "passaporte_estudante"},
		"PDF de passaporte sem número":   {&bi, nil, map[string]DocumentoMatricula{"bi_estudante": {Path: "x"}, "passaporte_estudante": {Path: "p"}}, "sem o número"},
		"BI e passaporte":                {&bi, &passaporte, map[string]DocumentoMatricula{}, "nunca os dois"},
		"sem identificação e sem cédula": {nil, nil, map[string]DocumentoMatricula{}, "cedula_estudante"},
	}
	for nome, caso := range casos {
		if err := ValidarDocumentosMatricula(caso.bi, caso.pass, &ano, nil, nil, caso.docs); err == nil || !strings.Contains(err.Error(), caso.erro) {
			t.Errorf("%s: erro %v, esperava conter %q", nome, err, caso.erro)
		}
	}
	// Passaporte com PDF dispensa a cédula.
	if err := ValidarDocumentosMatricula(nil, &passaporte, &ano, nil, nil, map[string]DocumentoMatricula{"passaporte_estudante": {Path: "p"}}); err != nil {
		t.Fatalf("passaporte deve dispensar a cédula: %v", err)
	}
}

func TestDocumentosMatriculaFaltantesSegueNivelEAnoAtual(t *testing.T) {
	bi := "001LA060"
	anoSetimo := "7_ano_fundamental"

	faltantes := DocumentosMatriculaFaltantes(&bi, nil, &anoSetimo, nil, nil, map[string]DocumentoMatricula{})
	esperados := []string{"bi_estudante", "certificado_6_ano_fundamental ou declaracao_6_ano_fundamental"}
	if len(faltantes) != len(esperados) {
		t.Fatalf("faltantes = %v, esperados %v", faltantes, esperados)
	}
	for i := range esperados {
		if faltantes[i] != esperados[i] {
			t.Fatalf("faltantes = %v, esperados %v", faltantes, esperados)
		}
	}
}

func TestCompletarDocumentosPendentesNaoAtivaComDocumentosIncompletos(t *testing.T) {
	bi := "001LA070"
	anoSegundo := "2_ano_fundamental"
	academiaID := uuid.New()
	telefoneResp := "923000000"
	estudante := NewEstudante()
	if err := estudante.CriarComVinculoPendenteDocumentos("Aluno", "EST070", "hash", nil, nil, &telefoneResp, &bi, nil, "masculino", time.Now().AddDate(-10, 0, 0), &anoSegundo, nil, nil, nil, nil, &academiaID, "ACA", map[string]DocumentoMatricula{}); err != nil {
		t.Fatalf("criar pendente: %v", err)
	}

	err := estudante.CompletarDocumentosPendentes(map[string]DocumentoMatricula{
		"bi_estudante": {Path: "bi.pdf"},
	}, academiaID)
	if err == nil || !strings.Contains(err.Error(), "declaracao_1_ano_fundamental") {
		t.Fatalf("esperava erro com documento faltante do ano anterior, recebeu %v", err)
	}
	if estudante.Status != "pendente_documentos" {
		t.Fatalf("status deve permanecer pendente_documentos, recebeu %s", estudante.Status)
	}
}

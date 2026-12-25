package main

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/middleware"
	"spuri/internal/projections"
)

// Plano de Atualizações 2, Partes 9 e 15: documento (BI ou passaporte) na conta
// do encarregado, passaporte do estudante e página de encarregados.

func chamarMultipart(t *testing.T, fx *turmaVinculoFixture, metodo, caminho, token string, campos map[string]string, arquivos ...string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	corpo := &bytes.Buffer{}
	w := multipart.NewWriter(corpo)
	for k, v := range campos {
		_ = w.WriteField(k, v)
	}
	for _, f := range arquivos {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, f, f+".pdf"))
		h.Set("Content-Type", "application/pdf")
		parte, err := w.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = parte.Write([]byte("%PDF-1.4\n%%EOF"))
	}
	_ = w.Close()
	req := httptest.NewRequest(metodo, caminho, corpo)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	var m map[string]any
	if strings.Contains(rec.Header().Get("Content-Type"), "json") {
		m = decodeMap(t, rec.Body.Bytes())
	}
	return rec, m
}

func passaporteDeTeste() string { return "P" + geraDigitosTurmaVinculo(7) }

func TestParte9PassaporteDoEstudanteEDoEncarregado(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	prepararSMS(t, fx, true)

	// Padrão: a academia aceita passaporte.
	rec, r := chamarJSON(fx, http.MethodGet, "/academia/configuracao/passaporte", fx.token, nil)
	if rec.Code != http.StatusOK || r["aceita_passaporte"] != true {
		t.Fatalf("padrão deveria ser aceitar passaporte: %d %v", rec.Code, r)
	}

	passAluno, passEnc := passaporteDeTeste(), passaporteDeTeste()
	campos := camposCadastro("Aluno Passaporte")
	delete(campos, "encarregado_bilhete_identidade")
	campos["encarregado_passaporte"], campos["passaporte"] = passEnc, strings.ToLower(passAluno)
	rec, r = chamarMultipart(t, fx, http.MethodPost, "/academia/estudante/register", fx.token, campos, "passaporte_estudante", "passaporte_encarregado")
	if rec.Code != http.StatusCreated {
		t.Fatalf("cadastro com passaporte: %d %s", rec.Code, rec.Body.String())
	}
	estID := dataMap(r)["id"].(string)
	aplicarEventosEstudante(t, fx, estID, 0)

	var passaporte, documentos string
	if err := fx.client.DB().QueryRow(`SELECT passaporte, documentos::text FROM projection_estudantes WHERE id = $1::uuid`, estID).Scan(&passaporte, &documentos); err != nil {
		t.Fatal(err)
	}
	if passaporte != passAluno || !strings.Contains(documentos, "passaporte_estudante") || strings.Contains(documentos, "_encarregado") {
		t.Fatalf("estudante: passaporte=%q documentos=%s", passaporte, documentos)
	}
	var tipo, numero, caminho string
	if err := fx.client.DB().QueryRow(`SELECT c.documento_tipo, c.documento_numero, c.documento_arquivo->>'path' FROM projection_encarregado_educandos x
		JOIN projection_contas_pessoa c ON c.id = x.encarregado_id WHERE x.estudante_id = $1::uuid`, estID).Scan(&tipo, &numero, &caminho); err != nil {
		t.Fatal(err)
	}
	if tipo != "passaporte" || numero != passEnc || !strings.HasPrefix(caminho, "encarregados/") {
		t.Fatalf("documento na conta: %s %s %s", tipo, numero, caminho)
	}
	// A troca do documento é auditada.
	var auditadas int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE acao = 'EncarregadoDocumentoDefinido'`).Scan(&auditadas); err != nil || auditadas == 0 {
		t.Fatalf("a definição do documento deveria estar auditada: %d (%v)", auditadas, err)
	}

	// Número sem documento, documento sem número e BI junto de passaporte são recusados.
	for nome, caso := range map[string]struct {
		ajuste   func(map[string]string)
		arquivos []string
	}{
		"sem PDF do passaporte":  {func(c map[string]string) { c["passaporte"] = passaporteDeTeste() }, []string{"bi_encarregado", "cedula_estudante"}},
		"PDF sem número":         {func(map[string]string) {}, []string{"bi_encarregado", "cedula_estudante", "passaporte_estudante"}},
		"BI e passaporte":        {func(c map[string]string) { c["encarregado_passaporte"] = passaporteDeTeste() }, []string{"bi_encarregado", "cedula_estudante"}},
		"formato de passaporte":  {func(c map[string]string) { c["passaporte"] = "ABC" }, []string{"bi_encarregado", "passaporte_estudante"}},
		"encarregado sem número": {func(c map[string]string) { delete(c, "encarregado_bilhete_identidade") }, []string{"cedula_estudante"}},
	} {
		c := camposCadastro("Aluno Recusado")
		caso.ajuste(c)
		if rec, _ := chamarMultipart(t, fx, http.MethodPost, "/academia/estudante/register", fx.token, c, caso.arquivos...); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: esperava 400, recebi %d %s", nome, rec.Code, rec.Body.String())
		}
	}

	// Desativar recusa cadastros NOVOS com passaporte, sem invalidar os feitos.
	if rec, r := chamarJSON(fx, http.MethodPut, "/academia/configuracao/passaporte", fx.token, map[string]any{"aceita_passaporte": false}); rec.Code != http.StatusOK {
		t.Fatalf("desativar passaporte: %d %v", rec.Code, r)
	}
	novo := camposCadastro("Aluno Depois")
	novo["passaporte"] = passaporteDeTeste()
	rec, _ = chamarMultipart(t, fx, http.MethodPost, "/academia/estudante/register", fx.token, novo, "bi_encarregado", "passaporte_estudante")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "não aceita passaporte") {
		t.Fatalf("cadastro com passaporte desativado: %d %s", rec.Code, rec.Body.String())
	}
	// Irmão que reutiliza o encarregado já cadastrado com passaporte continua a passar.
	var telEnc string
	if err := fx.client.DB().QueryRow(`SELECT telefone FROM projection_contas_pessoa WHERE documento_numero = $1`, passEnc).Scan(&telEnc); err != nil {
		t.Fatal(err)
	}
	irmao := camposCadastro("Aluno Irmao Passaporte")
	delete(irmao, "encarregado_bilhete_identidade")
	irmao["telefone_encarregado"], irmao["encarregado_telefone"], irmao["encarregado_passaporte"] = telEnc, telEnc, passEnc
	if rec, _ := chamarMultipart(t, fx, http.MethodPost, "/academia/estudante/register", fx.token, irmao, "cedula_estudante"); rec.Code != http.StatusCreated {
		t.Fatalf("irmão de encarregado já cadastrado: %d %s", rec.Code, rec.Body.String())
	}
}

func TestParte9e15DocumentoNaContaEPaginaDeEncarregados(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	tel := novoTelefone()
	ctx, parar := context.WithCancel(context.Background())
	initJobs(ctx) // o cadastro em lote é o único caminho "sem PDFs"
	defer func() { parar(); jobStore, jobNotifier, jobWorker = nil, nil, nil }()
	fx.router = setupRouter()

	// Cadastro sem PDFs (pendente): o número fica na conta, incompleto.
	rec, r := chamarJSON(fx, http.MethodPost, "/academia/estudante/register/async", fx.token, map[string]any{"com_arquivo": false, "estudantes": []map[string]any{{
		"codigo_temporario": "tmp-1", "nome": "Aluno Pendente", "genero": "masculino", "data_nascimento": "2014-01-01",
		"ano_escolar_fundamental": "1_ano_fundamental", "telefone_encarregado": tel,
		"encarregado": map[string]any{"nome": "Responsável Pendente", "genero": "feminino", "data_nascimento": "1980-01-01", "telefone": tel, "bilhete_identidade": "BI" + tel},
	}}})
	if rec.Code != http.StatusAccepted {
		t.Fatalf("lote sem arquivos: %d %v", rec.Code, r)
	}
	var estID, estCodigo, codEnc string
	for fim := time.Now().Add(15 * time.Second); estID == "" && time.Now().Before(fim); time.Sleep(100 * time.Millisecond) {
		_ = fx.client.DB().QueryRow(`SELECT e.aggregate_id::text, c.codigo, x.codigo_estudante FROM spuri_ledger e
			JOIN projection_encarregado_educandos x ON x.estudante_id = e.aggregate_id
			JOIN projection_contas_pessoa c ON c.id = x.encarregado_id
			WHERE c.documento_numero = $1`, "BI"+tel).Scan(&estID, &codEnc, &estCodigo)
	}
	if estID == "" {
		t.Fatal("o lote não cadastrou o estudante pendente")
	}
	var completo bool
	if err := fx.client.DB().QueryRow(`SELECT documento_arquivo IS NOT NULL FROM projection_contas_pessoa WHERE codigo = $1`, codEnc).Scan(&completo); err != nil || completo {
		t.Fatalf("sem PDF o documento da conta fica incompleto: %v (%v)", completo, err)
	}
	ultimo := aplicarEventosEstudante(t, fx, estID, 0)

	// Completar só a cédula não basta: falta o documento na conta.
	rec, r = chamarMultipart(t, fx, http.MethodPost, "/academia/estudante/"+estCodigo+"/documentos", fx.token, nil, "cedula_estudante")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "documento_encarregado") {
		t.Fatalf("sem documento do encarregado não ativa: %d %s", rec.Code, rec.Body.String())
	}
	rec, _ = chamarMultipart(t, fx, http.MethodPost, "/academia/estudante/"+estCodigo+"/documentos", fx.token,
		map[string]string{"encarregado_bilhete_identidade": "BI" + tel}, "cedula_estudante", "bi_encarregado")
	if rec.Code != http.StatusOK {
		t.Fatalf("completar documentos: %d %s", rec.Code, rec.Body.String())
	}
	aplicarEventosEstudante(t, fx, estID, ultimo)
	// Os períodos de vínculo (regra 21) vêm da sua própria projeção.
	if err := projections.NewEstudanteVinculosProjection(fx.client).Rebuild(); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := fx.client.DB().QueryRow(`SELECT status FROM projection_estudantes WHERE id = $1::uuid`, estID).Scan(&status); err != nil || status != "ativo" {
		t.Fatalf("deveria estar ativo: %q (%v)", status, err)
	}

	// Página: lista, detalhe, busca e download só para a academia do educando.
	rec, r = chamarJSON(fx, http.MethodGet, "/academia/encarregados?busca=BI"+tel, fx.token, nil)
	if rec.Code != http.StatusOK || r["total"].(float64) != 1 {
		t.Fatalf("busca por documento: %d %v", rec.Code, r)
	}
	item := r["data"].([]any)[0].(map[string]any)
	if item["codigo"] != codEnc || item["vinculo"] != "atual" || item["documento"].(map[string]any)["completo"] != true || item["total_educandos"].(float64) != 1 {
		t.Fatalf("linha da lista: %v", item)
	}
	rec, r = chamarJSON(fx, http.MethodGet, "/academia/encarregados/"+codEnc, fx.token, nil)
	if rec.Code != http.StatusOK || r["data"].(map[string]any)["telefone"] != tel || len(r["data"].(map[string]any)["educandos"].([]any)) != 1 {
		t.Fatalf("detalhe: %d %v", rec.Code, r)
	}
	if rec, _ := chamarJSON(fx, http.MethodGet, "/academia/encarregados/"+codEnc+"/documento", fx.token, nil); rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "%PDF") {
		t.Fatalf("download pela academia do educando: %d", rec.Code)
	}

	outra, err := middleware.GenerateToken(fx.outraAcademia.ID, "academia")
	if err != nil {
		t.Fatal(err)
	}
	if rec, r := chamarJSON(fx, http.MethodGet, "/academia/encarregados", outra, nil); rec.Code != http.StatusOK || r["total"].(float64) != 0 {
		t.Fatalf("outra academia não lista o encarregado: %d %v", rec.Code, r)
	}
	for _, caminho := range []string{"/academia/encarregados/" + codEnc, "/academia/encarregados/" + codEnc + "/documento"} {
		if rec, _ := chamarJSON(fx, http.MethodGet, caminho, outra, nil); rec.Code != http.StatusNotFound {
			t.Errorf("outra academia em %s: esperava 404, recebi %d", caminho, rec.Code)
		}
	}

	// Só o próprio encarregado altera o documento: a academia do educando não tem
	// rota para isso, e um cadastro com outro número é recusado sem sobrescrever.
	troca := map[string]string{"tipo": "bi", "numero": "OUTRO" + tel}
	if rec, _ := chamarMultipart(t, fx, http.MethodPut, "/academia/encarregados/"+codEnc+"/documento", fx.token, troca, "documento"); rec.Code != http.StatusNotFound {
		t.Fatalf("a academia não pode ter rota para alterar o documento: %d", rec.Code)
	}
	var idEnc string
	if err := fx.client.DB().QueryRow(`SELECT id::text FROM projection_contas_pessoa WHERE codigo = $1`, codEnc).Scan(&idEnc); err != nil {
		t.Fatal(err)
	}
	// Conta nova: simula a troca da senha temporária já feita.
	if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET deve_alterar_senha = FALSE WHERE conta_id = $1::uuid`, idEnc); err != nil {
		t.Fatal(err)
	}
	tokenEnc, err := middleware.GenerateToken(uuid.MustParse(idEnc), "encarregado")
	if err != nil {
		t.Fatal(err)
	}
	if rec, _ := chamarMultipart(t, fx, http.MethodPut, "/encarregado/documento-identificacao", tokenEnc, troca, "documento"); rec.Code != http.StatusOK {
		t.Fatalf("o próprio encarregado altera o documento: %d %s", rec.Code, rec.Body.String())
	}
	var novoNumero string
	if err := fx.client.DB().QueryRow(`SELECT documento_numero FROM projection_contas_pessoa WHERE codigo = $1`, codEnc).Scan(&novoNumero); err != nil || novoNumero != "OUTRO"+tel {
		t.Fatalf("documento depois da troca: %q (%v)", novoNumero, err)
	}

	// Secretário: sem a permissão encarregados.ver não vê a página.
	_, _, semPerm := criarSecretario(t, fx, sms, []string{"estudantes.ver"})
	if rec, _ := chamarJSON(fx, http.MethodGet, "/academia/encarregados", semPerm, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("secretário sem encarregados.ver: %d", rec.Code)
	}
	_, _, comPerm := criarSecretario(t, fx, sms, []string{"encarregados.ver"})
	if rec, _ := chamarJSON(fx, http.MethodGet, "/academia/encarregados", comPerm, nil); rec.Code != http.StatusOK {
		t.Fatalf("secretário com encarregados.ver: %d", rec.Code)
	}

	// Vínculo encerrado: a academia deixa de ver contato e documento atuais.
	for _, q := range []string{
		`UPDATE projection_estudante_vinculos SET desvinculado_em = now() WHERE estudante_id = $1::uuid`,
		`UPDATE projection_estudantes SET status = 'inativo' WHERE id = $1::uuid`,
	} {
		if _, err := fx.client.DB().Exec(q, estID); err != nil {
			t.Fatal(err)
		}
	}
	if rec, r := chamarJSON(fx, http.MethodGet, "/academia/encarregados", fx.token, nil); rec.Code != http.StatusOK || r["total"].(float64) != 0 {
		t.Fatalf("sai da vista atual: %d %v", rec.Code, r)
	}
	rec, r = chamarJSON(fx, http.MethodGet, "/academia/encarregados?vinculo=anteriores", fx.token, nil)
	if rec.Code != http.StatusOK || r["total"].(float64) != 1 || strings.Contains(rec.Body.String(), tel) {
		t.Fatalf("anteriores, sem contato: %d %s", rec.Code, rec.Body.String())
	}
	if rec, r := chamarJSON(fx, http.MethodGet, "/academia/encarregados?vinculo=anteriores&busca="+tel, fx.token, nil); r["total"].(float64) != 0 {
		t.Fatalf("o telefone atual não serve de busca para quem saiu: %d %v", rec.Code, r)
	}
	rec, _ = chamarJSON(fx, http.MethodGet, "/academia/encarregados/"+codEnc, fx.token, nil)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), tel) || !strings.Contains(rec.Body.String(), `"anterior"`) {
		t.Fatalf("detalhe anterior: %d %s", rec.Code, rec.Body.String())
	}
	if rec, _ := chamarJSON(fx, http.MethodGet, "/academia/encarregados/"+codEnc+"/documento", fx.token, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("documento depois do fim do vínculo: %d", rec.Code)
	}
}

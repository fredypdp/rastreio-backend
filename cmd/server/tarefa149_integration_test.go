package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/handlers/apoio"
)

// Tarefa 149 — encarregado mais velho, cadastro de academia por solicitação e documento NIF.
// Router real, PostgreSQL real; o e-mail de credenciais é capturado (nada é enviado).

func TestEncarregadoDeveSerMaisVelhoQueOEstudante(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	prepararSMS(t, fx, true)

	// Encarregado adulto (a regra dos 18 anos já existia) mas da mesma data ou mais novo do
	// que o estudante: recusado pela regra nova.
	for nome, nasc := range map[string]string{"mesma data": "2000-01-01", "mais novo": "2001-03-03"} {
		c := camposCadastro("Aluno " + strings.ReplaceAll(nome, " ", ""))
		c["data_nascimento"] = "2000-01-01"
		c["encarregado_data_nascimento"] = nasc
		rec := postCadastro(t, fx, c)
		if rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("encarregado %s deve ser recusado: %d %s", nome, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "mais velho") {
			t.Errorf("a mensagem deve explicar a regra: %s", rec.Body.String())
		}
	}
	// Recusar não deixa encarregado para trás.
	var n int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_contas_pessoa WHERE tipo = 'encarregado' AND (nome LIKE 'Encarregado de Aluno mesma%' OR nome LIKE 'Encarregado de Aluno mais%')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("o encarregado recusado não pode ser criado: %d (%v)", n, err)
	}

	// Mais velho: passa. Depois, trocar por um encarregado mais novo é recusado.
	c := camposCadastro("Aluno Regular")
	c["data_nascimento"] = "2000-01-01"
	rec := postCadastro(t, fx, c)
	if rec.Code != http.StatusCreated {
		t.Fatalf("encarregado mais velho: %d %s", rec.Code, rec.Body.String())
	}
	resp := decodeMap(t, rec.Body.Bytes())
	aplicarEventosEstudante(t, fx, dataMap(resp)["id"].(string), 0)
	codEst := codigoEstudante(resp)
	novo := func(nasc string) map[string]any {
		return map[string]any{"encarregado": map[string]any{"nome": "Novo Encarregado", "genero": "masculino", "data_nascimento": nasc, "telefone": novoTelefone(), "relacao": "pai"}}
	}
	if code, r := statusDe(t, fx, http.MethodPut, "/academia/estudante/"+codEst+"/encarregado", fx.token, novo("2001-06-06")); (code != http.StatusBadRequest && code != http.StatusUnprocessableEntity) || !strings.Contains(strings.ToLower(r["message"].(string)), "mais velho") {
		t.Fatalf("trocar por encarregado mais novo deve ser recusado pela regra nova: %d %v", code, r)
	}
	if code, r := statusDe(t, fx, http.MethodPut, "/academia/estudante/"+codEst+"/encarregado", fx.token, novo("1979-02-02")); code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("trocar por encarregado mais velho: %d %v", code, r)
	}
}

// ── Cadastro de academia por solicitação ────────────────────────────────────

func capturarEmailCredenciais(t *testing.T) *[]map[string]string {
	t.Helper()
	var enviados []map[string]string
	anterior := apoio.EnviarEmailCredenciais
	apoio.EnviarEmailCredenciais = func(_ *gin.Context, email, nome, ident, senha string) error {
		enviados = append(enviados, map[string]string{"email": email, "nome": nome, "codigo": ident, "senha": senha})
		return nil
	}
	t.Cleanup(func() { apoio.EnviarEmailCredenciais = anterior })
	return &enviados
}

func pedidoAcademia(email string) map[string]any {
	return map[string]any{
		"nivel": "superior", "type": "private", "nome": "Instituto Superior de Teste", "nif": "5417000001",
		"provincia": "Luanda", "endereco": "Rua das Flores, 10", "email": email,
	}
}

func chamarPublico(fx *turmaVinculoFixture, metodo, caminho string, corpo map[string]any) (*httptest.ResponseRecorder, map[string]any) {
	rec, resp := chamarJSON(fx, metodo, caminho, "", corpo)
	return rec, resp
}

func TestSolicitacaoCadastroAcademiaAprovaEReprova(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	t.Setenv("ENV", "production") // sem isto o envio de credenciais não chama o provedor
	enviados := capturarEmailCredenciais(t)
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	tokenFPP := tokenDe(t, fppID, "admin")
	gerenteID, _ := criarAdminParaTeste(t, fx, raiz, "gerente", "SenhaGer#12345")
	tokenGerente := tokenDe(t, gerenteID, "admin")

	email := "inst." + uuid.NewString()[:8] + "@teste.local"
	// Pedido público (rota oculta): NÃO cria conta e não aceita senha.
	corpo := pedidoAcademia(email)
	corpo["senha"] = "EscolhidaPelaAcademia#1"
	rec, resp := chamarPublico(fx, http.MethodPost, "/academia/cadastro", corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("solicitação: %d %s", rec.Code, rec.Body.String())
	}
	solicitacao := dataMap(resp)["id"].(string)
	if dataMap(resp)["status"] != "pendente" {
		t.Fatalf("status inicial: %v", resp)
	}
	var contas int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_academias WHERE email = $1`, email).Scan(&contas); err != nil || contas != 0 {
		t.Fatalf("a solicitação não pode criar conta: %d (%v)", contas, err)
	}
	if len(*enviados) != 0 {
		t.Fatalf("nenhuma credencial antes da aprovação")
	}
	// Mesmo e-mail enquanto pendente: 409. Dados inválidos e e-mail ausente: 400.
	if rec, _ := chamarPublico(fx, http.MethodPost, "/academia/cadastro", pedidoAcademia(strings.ToUpper(email))); rec.Code != http.StatusConflict {
		t.Fatalf("e-mail com solicitação pendente: %d %s", rec.Code, rec.Body.String())
	}
	semEmail := pedidoAcademia("")
	delete(semEmail, "email")
	if rec, _ := chamarPublico(fx, http.MethodPost, "/academia/cadastro", semEmail); rec.Code != http.StatusBadRequest {
		t.Fatalf("e-mail é obrigatório: %d", rec.Code)
	}
	if rec, _ := chamarPublico(fx, http.MethodPost, "/academia/cadastro", map[string]any{"nivel": "x"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("dados inválidos: %d", rec.Code)
	}

	// Só o FPP decide; o gerente e a academia não.
	for nome, tk := range map[string]string{"gerente": tokenGerente, "academia": fx.token} {
		if code, _ := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+solicitacao+"/aprovar", tk, map[string]any{}); code != http.StatusForbidden && code != http.StatusUnauthorized {
			t.Fatalf("%s não pode aprovar: %d", nome, code)
		}
	}
	_, lista := statusDe(t, fx, http.MethodGet, "/dominis/solicitacoes-cadastro-academia?status=pendente", tokenFPP, nil)
	if itens, _ := lista["data"].([]any); len(itens) < 1 {
		t.Fatalf("a lista do FPP deve trazer a solicitação: %v", lista)
	}

	// Aprovar: cria a academia ATIVA, com senha gerada, enviada por e-mail.
	code, aprov := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+solicitacao+"/aprovar", tokenFPP, map[string]any{})
	if code != http.StatusOK {
		t.Fatalf("aprovar: %d %v", code, aprov)
	}
	codigo := aprov["codigo_academia"].(string)
	var status string
	if err := fx.client.DB().QueryRow(`SELECT status FROM projection_academias WHERE codigo_academia = $1`, codigo).Scan(&status); err != nil || status != "ativo" {
		t.Fatalf("aprovar = ativar: %q (%v)", status, err)
	}
	if len(*enviados) != 1 || (*enviados)[0]["email"] != email || (*enviados)[0]["codigo"] != codigo || (*enviados)[0]["senha"] == "" {
		t.Fatalf("credenciais temporárias por e-mail: %v", *enviados)
	}
	if aprov["documento_nif_status"] != "pendente" {
		t.Fatalf("sem PDF a anexação do NIF fica pendente: %v", aprov)
	}
	// A senha enviada por e-mail é a que vale (e não a que o pedido tentou escolher).
	if rr, _ := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": (*enviados)[0]["senha"]}); rr.Code != http.StatusOK {
		t.Fatalf("login com a senha temporária: %d %s", rr.Code, rr.Body.String())
	}
	if rr, _ := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": "EscolhidaPelaAcademia#1"}); rr.Code == http.StatusOK {
		t.Fatalf("a senha do pedido não pode valer")
	}
	// Aprovar de novo: 409 e nada de segunda academia.
	if code, _ := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+solicitacao+"/aprovar", tokenFPP, map[string]any{}); code != http.StatusConflict {
		t.Fatalf("segunda aprovação: %d", code)
	}
	var total int
	_ = fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_academias WHERE email = $1`, email).Scan(&total)
	if total != 1 || len(*enviados) != 1 {
		t.Fatalf("aprovar duas vezes não cria nem envia de novo: %d academias, %d e-mails", total, len(*enviados))
	}
	// O estado do documento NIF aparece na ficha da academia.
	_, ficha := statusDe(t, fx, http.MethodGet, "/consultar-academia/"+codigo, tokenFPP, nil)
	if ficha["documento_nif_status"] != "pendente" || !strings.Contains(strings.ToLower(ficha["documento_nif_rotulo"].(string)), "documento nif pendente") {
		t.Fatalf("ficha da academia: %v", ficha)
	}

	// Reprovar exige motivo e registra; reprovada já não aprova.
	email2 := "inst2." + uuid.NewString()[:8] + "@teste.local"
	rec, resp = chamarPublico(fx, http.MethodPost, "/academia/cadastro", pedidoAcademia(email2))
	if rec.Code != http.StatusCreated {
		t.Fatalf("2ª solicitação: %d %s", rec.Code, rec.Body.String())
	}
	s2 := dataMap(resp)["id"].(string)
	if code, _ := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+s2+"/reprovar", tokenFPP, map[string]any{"motivo": ""}); code != http.StatusBadRequest {
		t.Fatalf("reprovar exige motivo: %d", code)
	}
	if code, r := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+s2+"/reprovar", tokenFPP, map[string]any{"motivo": "NIF não confere com o documento"}); code != http.StatusOK {
		t.Fatalf("reprovar: %d %v", code, r)
	}
	if code, _ := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+s2+"/aprovar", tokenFPP, map[string]any{}); code != http.StatusConflict {
		t.Fatalf("solicitação reprovada não aprova: %d", code)
	}
	var motivo string
	_ = fx.client.DB().QueryRow(`SELECT COALESCE(motivo_reprovacao,'') FROM solicitacoes_cadastro_academia WHERE id = $1`, s2).Scan(&motivo)
	if !strings.Contains(motivo, "NIF não confere") {
		t.Fatalf("motivo guardado: %q", motivo)
	}
	// Reprovada libera o e-mail para uma nova solicitação.
	if rec, _ := chamarPublico(fx, http.MethodPost, "/academia/cadastro", pedidoAcademia(email2)); rec.Code != http.StatusCreated {
		t.Fatalf("nova solicitação após reprovar: %d %s", rec.Code, rec.Body.String())
	}
}

func TestCadastroDeAcademiaPeloFPPNaoTemSenhaEEnviaPorEmail(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	t.Setenv("ENV", "production") // sem isto o envio de credenciais não chama o provedor
	enviados := capturarEmailCredenciais(t)
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	tokenFPP := tokenDe(t, fppID, "admin")

	// Sem e-mail: recusado (as credenciais vão por e-mail).
	sem := pedidoAcademia("")
	delete(sem, "email")
	if code, _ := statusDe(t, fx, http.MethodPost, "/dominis/academia/cadastro", tokenFPP, sem); code != http.StatusBadRequest {
		t.Fatalf("e-mail obrigatório: %d", code)
	}
	email := "fpp." + uuid.NewString()[:8] + "@teste.local"
	corpo := pedidoAcademia(email)
	corpo["senha"] = "NaoDeveValer#1"
	code, resp := statusDe(t, fx, http.MethodPost, "/dominis/academia/cadastro", tokenFPP, corpo)
	if code != http.StatusCreated {
		t.Fatalf("cadastro pelo FPP: %d %v", code, resp)
	}
	codigo := resp["codigo_academia"].(string)
	if len(*enviados) != 1 || (*enviados)[0]["email"] != email || (*enviados)[0]["codigo"] != codigo {
		t.Fatalf("credenciais por e-mail: %v", *enviados)
	}
	if resp["documento_nif_status"] != "pendente" {
		t.Fatalf("sem PDF a anexação do NIF fica pendente: %v", resp)
	}
	if rr, _ := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": "NaoDeveValer#1"}); rr.Code == http.StatusOK {
		t.Fatalf("a senha do pedido não pode valer")
	}

	// O reenvio também segue por e-mail (a academia tem e-mail; telefone é opcional), com senha nova.
	if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET sessoes_validas_desde = now() - interval '1 hour' WHERE conta_tipo = 'academia' AND conta_id::text = $1`, dataMap(resp)["id"]); err != nil {
		t.Fatal(err)
	}
	code, r := statusDe(t, fx, http.MethodPost, "/dominis/academias/"+codigo+"/credenciais/reenviar", tokenFPP, map[string]any{})
	if code != http.StatusOK || len(*enviados) != 2 || (*enviados)[1]["email"] != email || (*enviados)[1]["senha"] == (*enviados)[0]["senha"] {
		t.Fatalf("reenvio por e-mail: %d %v (%d e-mails)", code, r, len(*enviados))
	}
}

func TestDocumentoNIFDaAcademiaPendenteDepoisAnexado(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	t.Setenv("ENV", "production")
	enviados := capturarEmailCredenciais(t)
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	tokenFPP := tokenDe(t, fppID, "admin")

	code, resp := statusDe(t, fx, http.MethodPost, "/dominis/academia/cadastro", tokenFPP, pedidoAcademia("nif."+uuid.NewString()[:8]+"@teste.local"))
	if code != http.StatusCreated || resp["documento_nif_status"] != "pendente" {
		t.Fatalf("cadastro sem PDF: %d %v", code, resp)
	}
	codigo := resp["codigo_academia"].(string)
	if code, r := statusDe(t, fx, http.MethodPut, "/dominis/academia/"+codigo+"/ativar", tokenFPP, map[string]any{}); code != http.StatusOK {
		t.Fatalf("ativar a academia: %d %v", code, r)
	}
	tokenAcademia := entrarTrocandoSenha(t, fx, codigo, (*enviados)[0]["senha"])

	// Anexar o PDF depois (pela própria academia) tira o estado pendente.
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="alvara"; filename="nif.pdf"`)
	h.Set("Content-Type", "application/pdf")
	part, _ := w.CreatePart(h)
	_, _ = part.Write(pdfV1)
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, "/documentos/academias/"+codigo+"/alvara/upload", body)
	req.Header.Set("Authorization", "Bearer "+tokenAcademia)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload do PDF do NIF: %d %s", rec.Code, rec.Body.String())
	}
	_, ficha := statusDe(t, fx, http.MethodGet, "/consultar-academia/"+codigo, tokenFPP, nil)
	if ficha["documento_nif_status"] != "anexado" || ficha["documento_nif_rotulo"] != "" {
		t.Fatalf("depois de anexar: %v", ficha)
	}
}

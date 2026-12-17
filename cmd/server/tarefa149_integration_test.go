package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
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
		// Cadastro independente: quem pede escolhe a senha (Tarefa 150). O cadastro feito por
		// administrador ignora este campo.
		"senha": senhaDaAcademiaNoPedido,
	}
}

const senhaDaAcademiaNoPedido = "SenhaEscolhida#2026"

func chamarPublico(fx *turmaVinculoFixture, metodo, caminho string, corpo map[string]any) (*httptest.ResponseRecorder, map[string]any) {
	rec, resp := chamarJSON(fx, metodo, caminho, "", corpo)
	return rec, resp
}

func contarHashNaSolicitacao(t *testing.T, fx *turmaVinculoFixture, id string) (guardado bool, hash string) {
	t.Helper()
	var h *string
	if err := fx.client.DB().QueryRow(`SELECT senha_hash FROM solicitacoes_cadastro_academia WHERE id = $1`, id).Scan(&h); err != nil {
		t.Fatalf("ler senha_hash da solicitação: %v", err)
	}
	if h == nil {
		return false, ""
	}
	return true, *h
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
	// Pedido público: quem pede ESCOLHE a senha; o pedido não cria conta.
	rec, resp := chamarPublico(fx, http.MethodPost, "/academia/cadastro", pedidoAcademia(email))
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
	// A senha fica só como hash bcrypt (nunca em texto) e nunca sai na API.
	guardado, hash := contarHashNaSolicitacao(t, fx, solicitacao)
	if !guardado || hash == senhaDaAcademiaNoPedido || !strings.HasPrefix(hash, "$2") {
		t.Fatalf("a senha deve ficar como hash bcrypt: %q", hash)
	}
	// Senha ausente ou fraca: 400. E-mail igual com solicitação pendente: 409. Sem e-mail: 400.
	semSenha := pedidoAcademia("sem.senha." + uuid.NewString()[:8] + "@teste.local")
	delete(semSenha, "senha")
	if rec, _ := chamarPublico(fx, http.MethodPost, "/academia/cadastro", semSenha); rec.Code != http.StatusBadRequest {
		t.Fatalf("senha é obrigatória: %d %s", rec.Code, rec.Body.String())
	}
	fraca := pedidoAcademia("fraca." + uuid.NewString()[:8] + "@teste.local")
	fraca["senha"] = "123"
	if rec, _ := chamarPublico(fx, http.MethodPost, "/academia/cadastro", fraca); rec.Code != http.StatusBadRequest {
		t.Fatalf("senha fraca: %d %s", rec.Code, rec.Body.String())
	}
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
	recLista := httptest.NewRecorder()
	reqLista := httptest.NewRequest(http.MethodGet, "/dominis/solicitacoes-cadastro-academia?status=pendente", nil)
	reqLista.Header.Set("Authorization", "Bearer "+tokenFPP)
	fx.router.ServeHTTP(recLista, reqLista)
	if recLista.Code != http.StatusOK || !strings.Contains(recLista.Body.String(), solicitacao) {
		t.Fatalf("a lista do FPP deve trazer a solicitação: %d %s", recLista.Code, recLista.Body.String())
	}
	if corpo := recLista.Body.String(); strings.Contains(corpo, "senha") || strings.Contains(corpo, hash) {
		t.Fatalf("a lista nunca pode expor a senha nem o hash: %s", corpo)
	}

	// Aprovar: cria a academia ATIVA com a senha que o solicitante escolheu. Nada de credencial
	// temporária e nenhuma troca obrigatória.
	code, aprov := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+solicitacao+"/aprovar", tokenFPP, map[string]any{})
	if code != http.StatusOK {
		t.Fatalf("aprovar: %d %v", code, aprov)
	}
	codigo := aprov["codigo_academia"].(string)
	var status string
	if err := fx.client.DB().QueryRow(`SELECT status FROM projection_academias WHERE codigo_academia = $1`, codigo).Scan(&status); err != nil || status != "ativo" {
		t.Fatalf("aprovar = ativar: %q (%v)", status, err)
	}
	if len(*enviados) != 0 || aprov["credenciais"] != nil || aprov["senha_definida_pela_academia"] != true {
		t.Fatalf("com senha própria não há credencial temporária: %v (%d e-mails)", aprov, len(*enviados))
	}
	rr, login := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": senhaDaAcademiaNoPedido})
	if rr.Code != http.StatusOK || login["deve_alterar_senha"] == true {
		t.Fatalf("login com a senha escolhida, sem troca obrigatória: %d %v", rr.Code, login)
	}
	if rr, _ := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": senhaDaAcademiaNoPedido + "x"}); rr.Code == http.StatusOK {
		t.Fatalf("senha errada não entra")
	}
	// O hash sai da solicitação depois da decisão.
	if guardado, _ := contarHashNaSolicitacao(t, fx, solicitacao); guardado {
		t.Fatalf("depois de aprovada a solicitação não guarda mais o hash")
	}
	// Aprovar de novo: 409 e nada de segunda academia.
	if code, _ := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+solicitacao+"/aprovar", tokenFPP, map[string]any{}); code != http.StatusConflict {
		t.Fatalf("segunda aprovação: %d", code)
	}
	var total int
	_ = fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_academias WHERE email = $1`, email).Scan(&total)
	if total != 1 {
		t.Fatalf("aprovar duas vezes não cria segunda academia: %d", total)
	}
	// O estado do documento NIF aparece na ficha da academia.
	_, ficha := statusDe(t, fx, http.MethodGet, "/consultar-academia/"+codigo, tokenFPP, nil)
	if ficha["documento_nif_status"] != "pendente" || !strings.Contains(strings.ToLower(ficha["documento_nif_rotulo"].(string)), "documento nif pendente") {
		t.Fatalf("ficha da academia: %v", ficha)
	}

	// Reprovar exige motivo, registra e APAGA o hash; reprovada já não aprova.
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
	if guardado, _ := contarHashNaSolicitacao(t, fx, s2); guardado {
		t.Fatalf("depois de reprovada a solicitação não guarda mais o hash")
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

// Solicitação criada pela Tarefa 149 (sem senha): a aprovação gera a temporária e a envia por e-mail.
func TestSolicitacaoAntigaSemSenhaAprovaComSenhaTemporaria(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	t.Setenv("ENV", "production")
	enviados := capturarEmailCredenciais(t)
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	tokenFPP := tokenDe(t, fppID, "admin")

	email := "antiga." + uuid.NewString()[:8] + "@teste.local"
	id := uuid.NewString()
	if _, err := fx.client.DB().Exec(`INSERT INTO solicitacoes_cadastro_academia (id, nivel, tipo, nome, nif, provincia, endereco, email)
		VALUES ($1,'superior','private','Instituto Antigo','5417000002','Luanda','Rua A, 1',$2)`, id, email); err != nil {
		t.Fatal(err)
	}
	code, aprov := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+id+"/aprovar", tokenFPP, map[string]any{})
	if code != http.StatusOK || aprov["senha_definida_pela_academia"] != false {
		t.Fatalf("aprovar solicitação antiga: %d %v", code, aprov)
	}
	codigo := aprov["codigo_academia"].(string)
	if len(*enviados) != 1 || (*enviados)[0]["email"] != email || (*enviados)[0]["codigo"] != codigo || (*enviados)[0]["senha"] == "" {
		t.Fatalf("credenciais temporárias por e-mail: %v", *enviados)
	}
	rr, login := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": (*enviados)[0]["senha"]})
	if rr.Code != http.StatusOK || login["deve_alterar_senha"] != true {
		t.Fatalf("a temporária exige troca no primeiro acesso: %d %v", rr.Code, login)
	}
}

func postSolicitacaoComPDF(t *testing.T, fx *turmaVinculoFixture, email string, pdf []byte) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	for k, v := range map[string]string{"nivel": "superior", "type": "private", "nome": "Instituto Com PDF", "nif": "5417000003",
		"provincia": "Luanda", "endereco": "Rua B, 2", "email": email, "senha": senhaDaAcademiaNoPedido} {
		_ = w.WriteField(k, v)
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="alvara"; filename="nif.pdf"`)
	h.Set("Content-Type", "application/pdf")
	part, _ := w.CreatePart(h)
	_, _ = part.Write(pdf)
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, "/academia/cadastro", body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	return rec, decodeMap(t, rec.Body.Bytes())
}

// O PDF do NIF enviado no pedido (multipart, com a senha pelo formulário) segue a academia na
// aprovação, e a reprovação o apaga.
func TestSolicitacaoCadastroComPDFMultipartAprovaEMoveReprovaApaga(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	t.Setenv("ENV", "production")
	capturarEmailCredenciais(t)
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	tokenFPP := tokenDe(t, fppID, "admin")

	rec, resp := postSolicitacaoComPDF(t, fx, "pdf."+uuid.NewString()[:8]+"@teste.local", pdfV1)
	if rec.Code != http.StatusCreated {
		t.Fatalf("solicitação multipart com PDF: %d %s", rec.Code, rec.Body.String())
	}
	id := dataMap(resp)["id"].(string)
	if d := getBytes(fx, "/dominis/solicitacoes-cadastro-academia/"+id+"/alvara", tokenFPP); d.Code != http.StatusOK || !bytes.Equal(d.Body.Bytes(), pdfV1) {
		t.Fatalf("o FPP baixa o PDF da solicitação: %d", d.Code)
	}
	code, aprov := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+id+"/aprovar", tokenFPP, map[string]any{})
	if code != http.StatusOK || aprov["documento_nif_status"] != "anexado" {
		t.Fatalf("aprovar com PDF: %d %v", code, aprov)
	}
	codigo := aprov["codigo_academia"].(string)
	if rr, _ := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": senhaDaAcademiaNoPedido}); rr.Code != http.StatusOK {
		t.Fatalf("a senha do formulário multipart vale: %d", rr.Code)
	}
	// O PDF foi para a academia (o arquivo saiu da pasta de solicitações).
	if d := getBytes(fx, "/documentos/academias/"+codigo+"/alvara/download", tokenFPP); d.Code != http.StatusOK || !bytes.Equal(d.Body.Bytes(), pdfV1) {
		t.Fatalf("o PDF agora é da academia: %d", d.Code)
	}
	if d := getBytes(fx, "/dominis/solicitacoes-cadastro-academia/"+id+"/alvara", tokenFPP); d.Code != http.StatusNotFound {
		t.Fatalf("o PDF saiu da solicitação: %d", d.Code)
	}
	_, ficha := statusDe(t, fx, http.MethodGet, "/consultar-academia/"+codigo, tokenFPP, nil)
	if ficha["documento_nif_status"] != "anexado" {
		t.Fatalf("ficha: %v", ficha)
	}

	// Reprovar apaga o PDF guardado.
	rec, resp = postSolicitacaoComPDF(t, fx, "pdf2."+uuid.NewString()[:8]+"@teste.local", pdfV2)
	if rec.Code != http.StatusCreated {
		t.Fatalf("2ª solicitação com PDF: %d %s", rec.Code, rec.Body.String())
	}
	id2 := dataMap(resp)["id"].(string)
	if code, r := statusDe(t, fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+id2+"/reprovar", tokenFPP, map[string]any{"motivo": "documento ilegível"}); code != http.StatusOK {
		t.Fatalf("reprovar: %d %v", code, r)
	}
	if d := getBytes(fx, "/dominis/solicitacoes-cadastro-academia/"+id2+"/alvara", tokenFPP); d.Code != http.StatusNotFound {
		t.Fatalf("reprovada: o PDF é apagado: %d", d.Code)
	}
}

// Quatro aprovações ao mesmo tempo da MESMA solicitação criam uma academia só.
func TestSolicitacaoCadastroAprovacoesSimultaneasCriamUmaAcademia(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	t.Setenv("ENV", "production")
	enviados := capturarEmailCredenciais(t)
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	tokenFPP := tokenDe(t, fppID, "admin")

	email := "paralelo." + uuid.NewString()[:8] + "@teste.local"
	rec, resp := postSolicitacaoComPDF(t, fx, email, pdfV1)
	if rec.Code != http.StatusCreated {
		t.Fatalf("solicitação: %d %s", rec.Code, rec.Body.String())
	}
	id := dataMap(resp)["id"].(string)
	codigos := make(chan int, 4)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, _ := chamarJSON(fx, http.MethodPut, "/dominis/solicitacoes-cadastro-academia/"+id+"/aprovar", tokenFPP, map[string]any{})
			if r.Code != http.StatusOK && r.Code != http.StatusConflict {
				t.Logf("resposta inesperada: %d %s", r.Code, r.Body.String())
			}
			codigos <- r.Code
		}()
	}
	wg.Wait()
	close(codigos)
	ok, conflito, outros := 0, 0, 0
	for c := range codigos {
		switch c {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
			conflito++
		default:
			outros++
		}
	}
	var total int
	_ = fx.client.DB().QueryRow(`SELECT COUNT(*) FROM projection_academias WHERE email = $1`, email).Scan(&total)
	if total != 1 || ok != 1 || outros != 0 {
		t.Fatalf("aprovações simultâneas: %d academia(s), %d x 200, %d x 409, %d outros", total, ok, conflito, outros)
	}
	if len(*enviados) != 0 {
		t.Fatalf("senha própria: nenhum e-mail de credenciais: %d", len(*enviados))
	}
	var codigo string
	_ = fx.client.DB().QueryRow(`SELECT codigo_academia FROM projection_academias WHERE email = $1`, email).Scan(&codigo)
	if d := getBytes(fx, "/documentos/academias/"+codigo+"/alvara/download", tokenFPP); d.Code != http.StatusOK || !bytes.Equal(d.Body.Bytes(), pdfV1) {
		t.Fatalf("o PDF acompanha a única academia criada: %d", d.Code)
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

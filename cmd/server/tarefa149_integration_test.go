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
	if rec, r := trocarComDocumento(t, fx, codEst, "2001-06-06", novoTelefone()); (rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity) || !strings.Contains(strings.ToLower(r["message"].(string)), "mais velho") {
		t.Fatalf("trocar por encarregado mais novo deve ser recusado pela regra nova: %d %v", rec.Code, r)
	}
	if rec, r := trocarComDocumento(t, fx, codEst, "1979-02-02", novoTelefone()); rec.Code != http.StatusOK {
		t.Fatalf("trocar por encarregado mais velho: %d %v", rec.Code, r)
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
	// Parte 27: a ficha não tem mais documento nem estado do documento.
	_, ficha := statusDe(t, fx, http.MethodGet, "/consultar-academia/"+codigo, tokenFPP, nil)
	for _, campo := range []string{"documentos", "documento_nif_status", "documento_nif_rotulo"} {
		if _, tem := ficha[campo]; tem {
			t.Fatalf("a ficha não devia ter %q: %v", campo, ficha)
		}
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

// Parte 27: o cadastro de academia (FPP e independente) não recebe documento; o
// nif continua obrigatório e validado; as rotas do alvará não existem.
func TestParte27CadastroDeAcademiaSemDocumento(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	tokenFPP := tokenDe(t, fppID, "admin")

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	for k, v := range map[string]string{"nivel": "superior", "type": "private", "nome": "Instituto Com PDF", "nif": "5417000003",
		"provincia": "Luanda", "endereco": "Rua B, 2", "email": "pdf." + uuid.NewString()[:8] + "@teste.local", "senha": senhaDaAcademiaNoPedido} {
		_ = w.WriteField(k, v)
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="alvara"; filename="nif.pdf"`)
	h.Set("Content-Type", "application/pdf")
	part, _ := w.CreatePart(h)
	_, _ = part.Write([]byte("%PDF-1.4\n%%EOF"))
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, "/academia/cadastro", body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "foi removido") {
		t.Fatalf("documento no cadastro deve ser recusado: %d %s", rec.Code, rec.Body.String())
	}

	for _, nif := range []string{"", "123"} {
		pedido := pedidoAcademia("nif." + uuid.NewString()[:8] + "@teste.local")
		pedido["nif"] = nif
		if code, resp := statusDe(t, fx, http.MethodPost, "/dominis/academia/cadastro", tokenFPP, pedido); code != http.StatusBadRequest {
			t.Errorf("nif %q deveria ser recusado: %d %v", nif, code, resp)
		}
	}
	for _, rota := range []string{"/documentos/academias/ACA001/alvara/download", "/academia/documentos/academia/alvara/download",
		"/dominis/solicitacoes-cadastro-academia/" + uuid.NewString() + "/alvara"} {
		if d := getBytes(fx, rota, tokenFPP); d.Code != http.StatusNotFound {
			t.Errorf("%s: a rota do alvará não deveria existir: %d", rota, d.Code)
		}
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
	rec, resp := chamarPublico(fx, http.MethodPost, "/academia/cadastro", pedidoAcademia(email))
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
	if _, tem := resp["documento_nif_status"]; tem {
		t.Fatalf("a resposta não devia falar de documento: %v", resp)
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

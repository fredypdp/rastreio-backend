package main

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"

	"spuri/internal/modulos"
)

// Tarefa 148 — demonstração com cadastro de estudantes (credenciais pendentes)
// e guia de avaliação final do ensino superior. Router real, PostgreSQL real.

func itensDe(resp map[string]any) []any {
	l, _ := dataMap(resp)["itens"].([]any)
	return l
}

func numero(v any) int {
	f, _ := v.(float64)
	return int(f)
}

func TestDemonstracaoCadastroDeixaCredenciaisPendentesESoPagoEnvia(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	if code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil); code != http.StatusCreated {
		t.Fatalf("demonstração: %d %v", code, resp)
	}

	rec := postCadastro(t, fx, camposCadastro("Aluno Pendente"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("cadastro na demonstração: %d %s", rec.Code, rec.Body.String())
	}
	resp := decodeMap(t, rec.Body.Bytes())
	d := dataMap(resp)
	cred, _ := d["credenciais"].(map[string]any)
	if cred["enviada"] == true || cred["motivo"] != "demonstracao_credenciais_pendentes" {
		t.Fatalf("estudante: credenciais devem ficar pendentes: %v", cred)
	}
	enc, _ := d["encarregado"].(map[string]any)
	credEnc, _ := enc["credenciais"].(map[string]any)
	if enc["conta_nova"] != true || credEnc["motivo"] != "demonstracao_credenciais_pendentes" {
		t.Fatalf("encarregado novo: credenciais devem ficar pendentes: %v", enc)
	}
	if sms.total() != 0 {
		t.Fatalf("a demonstração não pode enviar SMS: %d enviados", sms.total())
	}
	idEst := d["id"].(string)
	codEst := codigoEstudante(resp)
	aplicarEventosEstudante(t, fx, idEst, 0)

	// A página de credenciais mostra o caso (sem o módulo pago) e não deixa enviar.
	code, lista := statusDe(t, fx, http.MethodGet, "/academia/credenciais-pendentes", fx.token, nil)
	info := dataMap(lista)
	if code != http.StatusOK || numero(info["total"]) != 2 || info["em_demonstracao"] != true || info["pode_enviar"] != false {
		t.Fatalf("lista na demonstração: %d %v", code, lista)
	}
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/credenciais-pendentes/enviar", fx.token, map[string]any{})
	if code != http.StatusForbidden || dadosDoErro(resp)["recurso"] != modulos.RecursoEnvioCredenciais {
		t.Fatalf("enviar na demonstração deve ser recusado: %d %v", code, resp)
	}
	if sms.total() != 0 {
		t.Fatal("recusa não pode enviar SMS")
	}

	// Gestão paga: a falha do provedor mantém as pendências; o novo envio funciona.
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 5)
	sms.falhar = errors.New("provedor fora do ar")
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/credenciais-pendentes/enviar", fx.token, map[string]any{})
	r := dataMap(resp)
	if code != http.StatusOK || numero(r["enviadas"]) != 0 || numero(r["falhas"]) != 2 {
		t.Fatalf("falha de SMS: %d %v", code, resp)
	}
	if _, lista = statusDe(t, fx, http.MethodGet, "/academia/credenciais-pendentes", fx.token, nil); numero(dataMap(lista)["total"]) != 2 {
		t.Fatalf("falha de envio não pode fechar as pendências: %v", lista)
	}
	sms.falhar = nil
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/credenciais-pendentes/enviar", fx.token, map[string]any{})
	r = dataMap(resp)
	if code != http.StatusOK || numero(r["enviadas"]) != 2 || numero(r["falhas"]) != 0 {
		t.Fatalf("envio: %d %v", code, resp)
	}
	if sms.total() != 2 {
		t.Fatalf("esperava 2 SMS, recebi %d", sms.total())
	}
	// No nível escolar os dois SMS vão para o telefone do encarregado, o dele primeiro.
	if sms.itens[0].Destinatario != sms.itens[1].Destinatario {
		t.Fatalf("estudante escolar: o SMS vai para o telefone do encarregado: %v", sms.itens)
	}
	if !strings.Contains(sms.itens[1].Conteudo, "Usuario: "+codEst) {
		t.Fatalf("o último SMS é o do estudante: %q", sms.itens[1].Conteudo)
	}
	// A senha do SMS é a que vale.
	m := reSenhaNoSMS.FindStringSubmatch(sms.itens[1].Conteudo)
	if m == nil {
		t.Fatalf("SMS sem senha: %q", sms.itens[1].Conteudo)
	}
	if rr, _ := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codEst, "senha": m[1]}); rr.Code != http.StatusOK {
		t.Fatalf("login com a senha do SMS: %d %s", rr.Code, rr.Body.String())
	}

	// Repetir não duplica nada (regra 8).
	if _, lista = statusDe(t, fx, http.MethodGet, "/academia/credenciais-pendentes", fx.token, nil); numero(dataMap(lista)["total"]) != 0 {
		t.Fatalf("depois do envio não resta pendência: %v", lista)
	}
	_, resp = statusDe(t, fx, http.MethodPost, "/academia/credenciais-pendentes/enviar", fx.token, map[string]any{})
	if numero(dataMap(resp)["enviadas"]) != 0 || sms.total() != 2 {
		t.Fatalf("repetir o envio não pode enviar de novo: %v (%d SMS)", resp, sms.total())
	}
}

func TestCredenciaisPendentesDoisEnviosAoMesmoTempoNaoDuplicamSMS(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil)
	for _, nome := range []string{"Aluno Paralelo Um", "Aluno Paralelo Dois"} {
		rec := postCadastro(t, fx, camposCadastro(nome))
		if rec.Code != http.StatusCreated {
			t.Fatalf("cadastro: %d %s", rec.Code, rec.Body.String())
		}
		aplicarEventosEstudante(t, fx, dataMap(decodeMap(t, rec.Body.Bytes()))["id"].(string), 0)
	}
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 5)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			chamarJSON(fx, http.MethodPost, "/academia/credenciais-pendentes/enviar", fx.token, map[string]any{})
		}()
	}
	wg.Wait()
	// 2 estudantes + 2 encarregados novos = 4 contas: cada uma recebe UM SMS, nunca mais.
	if sms.total() != 4 {
		t.Fatalf("envios simultâneos não podem duplicar SMS: esperava 4, recebi %d", sms.total())
	}
}

// A projeção de estudantes é assíncrona: um estudante que ainda não chegou a ela não
// pode ter a pendência fechada (ficaria sem credencial para sempre).
func TestCredenciaisPendentesContaAindaForaDaProjecaoContinuaPendente(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil)
	if rec := postCadastro(t, fx, camposCadastro("Aluno Sem Projecao")); rec.Code != http.StatusCreated {
		t.Fatalf("cadastro: %d %s", rec.Code, rec.Body.String())
	}
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 5)
	_, resp := statusDe(t, fx, http.MethodPost, "/academia/credenciais-pendentes/enviar", fx.token, map[string]any{})
	if numero(dataMap(resp)["falhas"]) != 1 { // o encarregado (CRUD, imediato) sai; o estudante espera a projeção
		t.Fatalf("esperava 1 falha (estudante fora da projeção): %v", resp)
	}
	_, lista := statusDe(t, fx, http.MethodGet, "/academia/credenciais-pendentes", fx.token, nil)
	if numero(dataMap(lista)["total"]) != 1 {
		t.Fatalf("a pendência do estudante deve continuar aberta: %v (SMS: %d)", lista, sms.total())
	}
}

func TestCredenciaisPendentesNaoVazamEntreAcademias(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	prepararSMS(t, fx, true)
	statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil)
	if rec := postCadastro(t, fx, camposCadastro("Aluno Isolado")); rec.Code != http.StatusCreated {
		t.Fatalf("cadastro: %d %s", rec.Code, rec.Body.String())
	}
	tokenOutra := tokenDe(t, fx.outraAcademia.ID.String(), "academia")
	// A outra academia nunca usou a Gestão (Parte 14): a consulta é recusada pelo módulo oculto.
	// Se algum dia passar, tem de vir vazia: as pendências alheias nunca aparecem.
	code, lista := statusDe(t, fx, http.MethodGet, "/academia/credenciais-pendentes", tokenOutra, nil)
	if code == http.StatusOK && numero(dataMap(lista)["total"]) != 0 {
		t.Fatalf("outra academia não vê pendências alheias: %v", lista)
	}
	if code != http.StatusOK && code != http.StatusForbidden {
		t.Fatalf("esperava 200 vazio ou 403 do módulo oculto: %d %v", code, lista)
	}
}

// ── Guia de avaliação final ────────────────────────────────────────────────

func postGuia(t *testing.T, fx *turmaVinculoFixture, token, nomeArquivo, contentType string, conteudo []byte) *httptest.ResponseRecorder {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="guia"; filename="`+nomeArquivo+`"`)
	h.Set("Content-Type", contentType)
	part, err := w.CreatePart(h)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(conteudo)
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, "/academia/avaliacao-final/guia", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	return rec
}

func getBytes(fx *turmaVinculoFixture, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	return rec
}

var pdfV1 = []byte("%PDF-1.4\n% guia versao 1\n%%EOF")
var pdfV2 = []byte("%PDF-1.4\n% guia versao 2 (revista)\n%%EOF")

func TestGuiaAvaliacaoFinalSuperiorSubstituiDownloadEAdmin(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)

	// Escola não tem guia.
	if rec := postGuia(t, fx, fx.token, "guia.pdf", "application/pdf", pdfV1); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("escola não envia guia: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := fx.client.DB().Exec(`UPDATE projection_academias SET nivel = 'superior', nivel_escolar = NULL WHERE id = $1`, fx.academia.ID); err != nil {
		t.Fatal(err)
	}
	// Só PDF.
	if rec := postGuia(t, fx, fx.token, "guia.pdf", "application/pdf", []byte("isto não é pdf")); rec.Code == http.StatusCreated {
		t.Fatalf("arquivo sem assinatura PDF foi aceito")
	}
	if rec := postGuia(t, fx, fx.token, "guia.txt", "text/plain", pdfV1); rec.Code == http.StatusCreated {
		t.Fatalf("não-PDF foi aceito")
	}

	// O passo do guia de configuração acompanha o envio.
	_, st := statusDe(t, fx, http.MethodGet, "/academia/configuracao-status", fx.token, nil)
	passo := func() map[string]any {
		s, _ := dataMap(st)["steps"].(map[string]any)
		g, _ := s["guia-avaliacao-final"].(map[string]any)
		return g
	}
	if passo()["completed"] != false {
		t.Fatalf("antes do envio o passo está pendente: %v", st)
	}

	rec := postGuia(t, fx, fx.token, "Guia ISP.pdf", "application/pdf", pdfV1)
	if rec.Code != http.StatusCreated || numero(dataMap(decodeMap(t, rec.Body.Bytes()))["versao"]) != 1 {
		t.Fatalf("primeiro envio: %d %s", rec.Code, rec.Body.String())
	}
	if rec := postGuia(t, fx, fx.token, "igual.pdf", "application/pdf", pdfV1); rec.Code != http.StatusConflict {
		t.Fatalf("o mesmo arquivo não vira versão nova: %d %s", rec.Code, rec.Body.String())
	}
	// Tarefa 149: um envio novo SUBSTITUI o arquivo (200, contador de envios 2) e fica só um.
	rec = postGuia(t, fx, fx.token, "Guia ISP revisto.pdf", "application/pdf", pdfV2)
	if rec.Code != http.StatusOK || numero(dataMap(decodeMap(t, rec.Body.Bytes()))["versao"]) != 2 {
		t.Fatalf("substituição: %d %s", rec.Code, rec.Body.String())
	}
	var linhas int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM guias_avaliacao_final WHERE codigo_academia = $1`, fx.academia.CodigoAcademia).Scan(&linhas); err != nil || linhas != 1 {
		t.Fatalf("a academia deve ter um guia só: %d (%v)", linhas, err)
	}
	var enviadosNaAuditoria int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo = 'GuiaAvaliacaoFinal' AND acao IN ('GuiaAvaliacaoFinalEnviado','GuiaAvaliacaoFinalSubstituido') AND academia_id = $1`, fx.academia.ID).Scan(&enviadosNaAuditoria); err != nil || enviadosNaAuditoria != 2 {
		t.Fatalf("cada envio fica na auditoria: %d (%v)", enviadosNaAuditoria, err)
	}
	_, st = statusDe(t, fx, http.MethodGet, "/academia/configuracao-status", fx.token, nil)
	if passo()["completed"] != true || numero(passo()["versao"]) != 2 {
		t.Fatalf("depois do envio o passo está concluído: %v", st)
	}

	_, info := statusDe(t, fx, http.MethodGet, "/academia/avaliacao-final/guia", fx.token, nil)
	di := dataMap(info)
	atual, _ := di["atual"].(map[string]any)
	if di["aplicavel"] != true || numero(atual["versao"]) != 2 || len(di["versoes"].([]any)) != 1 {
		t.Fatalf("metadados: %v", info)
	}
	if _, vazou := atual["caminho_storage"]; vazou {
		t.Fatal("o caminho do storage não pode sair na API")
	}

	// Download: só existe o guia atual; o envio antigo foi substituído.
	if d := getBytes(fx, "/academia/avaliacao-final/guia/download", fx.token); d.Code != http.StatusOK || !bytes.Equal(d.Body.Bytes(), pdfV2) {
		t.Fatalf("download atual: %d", d.Code)
	}
	if d := getBytes(fx, "/academia/avaliacao-final/guia/download?versao=1", fx.token); d.Code != http.StatusNotFound {
		t.Fatalf("o envio antigo foi substituído e não pode ser baixado: %d", d.Code)
	}

	// Qualquer administrador baixa, e a lista identifica a academia.
	criador := criarAdminCriador(t, fx)
	idAdm, _ := criarAdminParaTeste(t, fx, criador, "gerente", "Senha#Admin123")
	tokenAdm := tokenDe(t, idAdm, "admin")
	_, lista := statusDe(t, fx, http.MethodGet, "/dominis/avaliacao-final/guias?codigo_academia="+fx.academia.CodigoAcademia, tokenAdm, nil)
	itens, _ := lista["data"].([]any)
	if len(itens) != 1 {
		t.Fatalf("lista do admin: %v", lista)
	}
	linha := itens[0].(map[string]any)
	if linha["codigo_academia"] != fx.academia.CodigoAcademia || linha["nome_academia"] == "" || numero(linha["versao"]) != 2 || numero(linha["total_versoes"]) != 1 {
		t.Fatalf("linha identifica a academia e a versão: %v", linha)
	}
	if d := getBytes(fx, "/dominis/avaliacao-final/guias/"+fx.academia.CodigoAcademia+"/download", tokenAdm); d.Code != http.StatusOK || !bytes.Equal(d.Body.Bytes(), pdfV2) {
		t.Fatalf("admin baixa: %d", d.Code)
	}
	// Academia não usa a rota de admin e não vê o guia de outra.
	if d := getBytes(fx, "/dominis/avaliacao-final/guias", fx.token); d.Code == http.StatusOK {
		t.Fatalf("a academia não acessa a lista de administradores: %d", d.Code)
	}
	tokenOutra := tokenDe(t, fx.outraAcademia.ID.String(), "academia")
	_, outra := statusDe(t, fx, http.MethodGet, "/academia/avaliacao-final/guia", tokenOutra, nil)
	if dataMap(outra)["atual"] != nil {
		t.Fatalf("outra academia não vê o guia: %v", outra)
	}
	if d := getBytes(fx, "/academia/avaliacao-final/guia/download", tokenOutra); d.Code != http.StatusNotFound {
		t.Fatalf("outra academia não baixa o guia: %d", d.Code)
	}
}

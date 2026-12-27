package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"spuri/internal/finance"
	"spuri/internal/handlers/apoio"
	"spuri/internal/modulos"
)

// Contratação paga (Parte 10) pela API, com o financeiro real e o provedor
// simulado no transporte HTTP.

type provedorSimuladoAPI struct {
	mu     sync.Mutex
	status string
}

func (p *provedorSimuladoAPI) definir(s string) { p.mu.Lock(); p.status = s; p.mu.Unlock() }

func (p *provedorSimuladoAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	p.mu.Lock()
	status := p.status
	p.mu.Unlock()
	body := ""
	switch {
	case strings.Contains(req.URL.Path, "/oauth2/token"):
		body = `{"access_token":"test-token","expires_in":3600}`
	case req.Method == http.MethodGet:
		id := strings.TrimPrefix(req.URL.EscapedPath(), "/v2.0/charges/")
		if id == req.URL.EscapedPath() || id == "" {
			id = req.URL.Query().Get("merchantTransactionId")
		}
		body = fmt.Sprintf(`{"payment":{"id":%q,"status":%q,"transactionEvents":[{"responseStatus":{"successful":true,"status":%q,"source":"GPO"}}]}}`, id, status, status)
	case strings.HasSuffix(req.URL.Path, "/qr-codes"):
		body = fmt.Sprintf(`{"id":"qr-%s","responseStatus":{"successful":true,"status":"Pending","source":"GPO"},"qrCodeArr":"base64-qr"}`, uuid.NewString())
	default:
		body = fmt.Sprintf(`{"id":"ch-%s","responseStatus":{"successful":true,"status":"Pending","source":"REF"}}`, uuid.NewString())
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func comProvedorDoSpuri(t *testing.T, fx *turmaVinculoFixture) *provedorSimuladoAPI {
	t.Helper()
	t.Setenv("APPYPAY_RESOURCE", "integration-resource")
	t.Setenv("JWT_SECRET", "test-only-secret-material-at-least-32")
	prov := &provedorSimuladoAPI{status: "Pending"}
	svc := finance.NewService(fx.client)
	svc.SetHTTPClient(&http.Client{Transport: prov})
	if _, _, err := svc.ConfigureCredential(context.Background(), nil, finance.CredentialInput{ContextoTipo: finance.ContextoSpuri, Provedor: finance.ProvedorAppyPay,
		Credenciais: map[string]string{"client_id": "integration-client", "client_secret": "integration-secret", "gpo_method": "GPO_INTEGRATION", "ref_method": "REF_INTEGRATION"}},
		"integration-test", "sistema", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	anterior := apoio.FinanceiroService
	apoio.FinanceiroService = svc
	t.Cleanup(func() { apoio.FinanceiroService = anterior })
	return prov
}

func dadosDe(resp map[string]any) map[string]any {
	d, _ := resp["data"].(map[string]any)
	return d
}

func TestModulosPagamentoRotasSoDaAcademiaEIsentasDoBloqueio(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	comProvedorDoSpuri(t, fx)
	sms := prepararSMS(t, fx, true)
	_, _, tokenSec := criarSecretario(t, fx, sms, []string{"turmas.gerir", "turmas.ver"})
	rotas := []struct{ metodo, caminho string }{
		{http.MethodGet, "/academia/modulos/pagamento"},
		{http.MethodPost, "/academia/modulos/contratacoes"},
		{http.MethodPost, "/academia/modulos/excedente"},
		{http.MethodGet, "/academia/modulos/pedidos"},
		{http.MethodGet, "/academia/modulos/pedidos/" + uuid.NewString()},
		{http.MethodPost, "/academia/modulos/pedidos/" + uuid.NewString() + "/cancelar"},
	}
	for _, r := range rotas {
		// O secretário nunca paga o Spuri.
		if code, resp := statusDe(t, fx, r.metodo, r.caminho, tokenSec, map[string]any{}); code != http.StatusForbidden {
			t.Errorf("%s %s com secretário = %d %v, queria 403", r.metodo, r.caminho, code, resp)
		}
		// A academia sem nenhum módulo ativo chega à rota (nunca é barrada pelo bloqueio).
		code, resp := statusDe(t, fx, r.metodo, r.caminho, fx.token, map[string]any{})
		if code == http.StatusForbidden && codigoDeErro(resp) == modulos.CodigoModuloInativo {
			t.Errorf("%s %s foi barrada pelo bloqueio por módulo: %d %v", r.metodo, r.caminho, code, resp)
		}
		if code == http.StatusUnauthorized {
			t.Errorf("%s %s recusou a academia: %d", r.metodo, r.caminho, code)
		}
	}
	// Sem token: 401.
	if code, _ := statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", "", map[string]any{}); code != http.StatusUnauthorized {
		t.Errorf("sem token = %d", code)
	}
}

func TestModulosContratacaoPelaAPIDoPedidoAoPagamento(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	prov := comProvedorDoSpuri(t, fx)

	code, resp := statusDe(t, fx, http.MethodGet, "/academia/modulos/pagamento", fx.token, nil)
	d := dadosDe(resp)
	if code != http.StatusOK || d["configurado"] != true || len(d["metodos"].([]any)) == 0 {
		t.Fatalf("métodos de pagamento: %d %v", code, resp)
	}

	corpo := map[string]any{"modulo": modulos.GestaoAcademica, "plano": modulos.PlanoAnual, "limite": 500, "metodo": "REF"}
	// Validações: nada é criado.
	for nome, mutar := range map[string]func(map[string]any){
		"método inválido":  func(m map[string]any) { m["metodo"] = "CARTAO" },
		"GPO sem telefone": func(m map[string]any) { m["metodo"] = "GPO" },
		"limite zero":      func(m map[string]any) { m["limite"] = 0 },
		"demonstração":     func(m map[string]any) { m["plano"] = modulos.PlanoDemonstracao },
	} {
		c := map[string]any{}
		for k, v := range corpo {
			c[k] = v
		}
		mutar(c)
		if code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, c); code != http.StatusBadRequest {
			t.Errorf("%s = %d %v, queria 400", nome, code, resp)
		}
	}
	if code, _ := statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, map[string]any{"modulo": "inexistente", "plano": "anual", "limite": 5, "metodo": "REF"}); code != http.StatusNotFound {
		t.Errorf("módulo inexistente = %d", code)
	}

	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, corpo)
	ped := dadosDe(resp)
	if code != http.StatusCreated || ped["estado"] != modulos.EstadoPedidoAguardando || ped["valor"] != float64(360000) || ped["pagamento"] == nil {
		t.Fatalf("contratar: %d %v", code, resp)
	}
	id := ped["id"].(string)
	// O módulo só ativa com o pagamento.
	if code, resp = statusDe(t, fx, http.MethodGet, "/academia/modulos", fx.token, nil); code != http.StatusOK {
		t.Fatalf("minha assinatura: %d", code)
	}
	if ativo, _ := modulos.ParaCliente(fx.client).ModuloAtivo(context.Background(), fx.academia.CodigoAcademia, modulos.GestaoAcademica); ativo {
		t.Fatal("o módulo ativou antes do pagamento")
	}
	// Mesmo pedido: 200 reaproveitado. Outro pedido: 409 com o aberto.
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, corpo)
	if code != http.StatusOK || resp["reaproveitado"] != true || dadosDe(resp)["id"] != id {
		t.Fatalf("repetir: %d %v", code, resp)
	}
	outro := map[string]any{"modulo": modulos.GestaoAcademica, "plano": modulos.PlanoSemestral, "limite": 500, "metodo": "REF"}
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, outro)
	if code != http.StatusConflict || codigoDeErro(resp) != "pedido_pendente" {
		t.Fatalf("pedido diferente: %d %v", code, resp)
	}
	if aberto, _ := resp["data"].(map[string]any); aberto["id"] != id {
		t.Fatalf("o 409 tem de trazer o pedido aberto: %v", resp)
	}
	// Lista e detalhe.
	code, resp = statusDe(t, fx, http.MethodGet, "/academia/modulos/pedidos", fx.token, nil)
	if itens, _ := resp["data"].([]any); code != http.StatusOK || len(itens) != 1 || resp["total"] != float64(1) {
		t.Fatalf("lista: %d %v", code, resp)
	}
	// Pedido de outra academia ou id inválido: 404.
	if code, _ = statusDe(t, fx, http.MethodGet, "/academia/modulos/pedidos/"+uuid.NewString(), fx.token, nil); code != http.StatusNotFound {
		t.Fatalf("pedido inexistente: %d", code)
	}
	if code, _ = statusDe(t, fx, http.MethodGet, "/academia/modulos/pedidos/nao-e-uuid", fx.token, nil); code != http.StatusNotFound {
		t.Fatalf("id inválido: %d", code)
	}
	// Cancelar e criar outro.
	if code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/pedidos/"+id+"/cancelar", fx.token, map[string]any{"motivo": "plano errado"}); code != http.StatusOK || dadosDe(resp)["estado"] != modulos.EstadoPedidoCancelado {
		t.Fatalf("cancelar: %d %v", code, resp)
	}
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, outro)
	if code != http.StatusCreated {
		t.Fatalf("pedido novo depois de cancelar: %d %v", code, resp)
	}
	id2 := dadosDe(resp)["id"].(string)

	// Pagamento confirmado: a consulta aplica e o módulo ativa.
	prov.definir("Success")
	code, resp = statusDe(t, fx, http.MethodGet, "/academia/modulos/pedidos/"+id2+"?atualizar=true", fx.token, nil)
	if code != http.StatusOK || dadosDe(resp)["estado"] != modulos.EstadoPedidoPago {
		t.Fatalf("pagamento: %d %v", code, resp)
	}
	if ativo, _ := modulos.ParaCliente(fx.client).ModuloAtivo(context.Background(), fx.academia.CodigoAcademia, modulos.GestaoAcademica); !ativo {
		t.Fatal("o módulo não ativou depois do pagamento")
	}
	// Pedido pago não se cancela.
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/pedidos/"+id2+"/cancelar", fx.token, map[string]any{})
	if code != http.StatusConflict || codigoDeErro(resp) != "pedido_ja_pago" {
		t.Fatalf("cancelar pago: %d %v", code, resp)
	}
	// Excedente: a Gestão paga em curso permite comprar; o limite só sobe com o pagamento.
	prov.definir("Pending")
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/excedente", fx.token, map[string]any{"quantidade": 0, "metodo": "REF"})
	if code != http.StatusBadRequest {
		t.Fatalf("excedente 0: %d %v", code, resp)
	}
	// Até 1.000 estudantes a Gestão não cobra: o limite sobe na hora, sem pedido
	// (limite_atual obrigatório).
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/excedente", fx.token, map[string]any{"quantidade": 100, "limite_atual": 500, "metodo": "REF"})
	if code != http.StatusOK || resp["sem_pagamento"] != true {
		t.Fatalf("aumento sem cobrança: %d %v", code, resp)
	}
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/excedente", fx.token, map[string]any{"quantidade": 600, "metodo": "REF"})
	ex := dadosDe(resp)
	if code != http.StatusCreated || ex["tipo"] != modulos.PedidoExcedente || ex["quantidade"] != float64(600) {
		t.Fatalf("excedente: %d %v", code, resp)
	}
	est, _ := modulos.ParaCliente(fx.client).Estado(context.Background(), fx.academia.CodigoAcademia, modulos.GestaoAcademica)
	if est.Limite != 600 {
		t.Fatalf("o limite subiu antes do pagamento: %+v", est)
	}
	prov.definir("Success")
	if code, resp = statusDe(t, fx, http.MethodGet, "/academia/modulos/pedidos/"+ex["id"].(string)+"?atualizar=true", fx.token, nil); code != http.StatusOK || dadosDe(resp)["estado"] != modulos.EstadoPedidoPago {
		t.Fatalf("pagar excedente: %d %v", code, resp)
	}
	modulos.ParaCliente(fx.client).InvalidarTudo()
	if est, _ = modulos.ParaCliente(fx.client).Estado(context.Background(), fx.academia.CodigoAcademia, modulos.GestaoAcademica); est.Limite != 1200 {
		t.Fatalf("limite depois do excedente pago = %d, queria 1200", est.Limite)
	}
}

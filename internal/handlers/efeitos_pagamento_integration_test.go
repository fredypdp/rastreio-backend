package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"spuri/internal/db"
	"spuri/internal/finance"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/testsupport"
	"spuri/internal/modulos"
)

// O job de reconciliação confirma pagamentos FORA de uma requisição HTTP. Este
// teste prova que o adaptador dos efeitos (contexto Gin sintético) roda sem
// erro nesse contexto e que repetir é inofensivo (os efeitos são repetidos pelo
// job até darem certo). Uma cobrança avulsa não tem obrigação associada, então
// o adaptador não deve produzir nenhum efeito de negócio.
func TestIntegrationEfeitosPagamentoDoJobRodamForaDeUmaRequisicaoSemEfeitoIndevido(t *testing.T) {
	gin.SetMode(gin.TestMode)
	client := testsupport.IntegrationFinanceClient(t)
	t.Setenv("ENV", "test")
	t.Setenv("APPYPAY_RESOURCE", "integration-resource")
	t.Setenv("JWT_SECRET", "test-only-secret-material-at-least-32")

	academia := "EJ" + strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	seedAcademiaParaMatriculaWebhook(t, client, academia)

	service := finance.NewService(client)
	service.SetHTTPClient(&http.Client{Transport: handlerAppyPayMockTransport{}})
	if _, _, err := service.ConfigureCredential(context.Background(), nil, finance.CredentialInput{
		ContextoTipo:   finance.ContextoAcademia,
		CodigoAcademia: academia,
		Provedor:       finance.ProvedorAppyPay, Credenciais: map[string]string{"client_id": "integration-client", "client_secret": "integration-secret", "gpo_method": "GPO_INTEGRATION", "ref_method": "REF_INTEGRATION"},
	}, "integration-test", "sistema", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	charge := novaCobrancaAvulsaREF(t, service, academia, 750)
	previousService := apoio.FinanceiroService
	apoio.FinanceiroService = service
	t.Cleanup(func() { apoio.FinanceiroService = previousService })

	var ledgerAntes int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_type <> 'Financeiro'`).Scan(&ledgerAntes); err != nil {
		t.Fatal(err)
	}

	efeitos := NovosEfeitosPagamento(client, db.NewAggregateRepository(client))
	confirmada := finance.CobrancaConfirmada{
		ID:                    charge.ID,
		ProviderChargeID:      charge.ProviderChargeID,
		MerchantTransactionID: charge.MerchantTransactionID,
		Provedor:              finance.ProvedorAppyPay,
	}
	for _, tentativa := range []string{"primeira", "repetida (idempotente)"} {
		if err := efeitos(context.Background(), confirmada); err != nil {
			t.Fatalf("efeitos, %s: %v", tentativa, err)
		}
	}

	var ledgerDepois int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_type <> 'Financeiro'`).Scan(&ledgerDepois); err != nil {
		t.Fatal(err)
	}
	if ledgerDepois != ledgerAntes {
		t.Fatalf("os efeitos de uma cobrança avulsa gravaram %d evento(s) fora do Financeiro", ledgerDepois-ledgerAntes)
	}
}

// Parte 10: o pagamento confirmado de uma cobrança do Spuri (pedido de módulos)
// ativa o módulo pelo mesmo gancho do webhook, da consulta e do job de
// reconciliação, e repetir é inofensivo.
type provedorSimuladoModulos struct {
	mu     sync.Mutex
	status string
}

func (p *provedorSimuladoModulos) definir(s string) { p.mu.Lock(); p.status = s; p.mu.Unlock() }

func (p *provedorSimuladoModulos) RoundTrip(req *http.Request) (*http.Response, error) {
	p.mu.Lock()
	status := p.status
	p.mu.Unlock()
	var body string
	switch {
	case strings.Contains(req.URL.Path, "/oauth2/token"):
		body = `{"access_token":"test-token","expires_in":3600}`
	case req.Method == http.MethodGet:
		id := strings.TrimPrefix(req.URL.EscapedPath(), "/v2.0/charges/")
		if id == req.URL.EscapedPath() || id == "" {
			id = req.URL.Query().Get("merchantTransactionId")
		}
		body = fmt.Sprintf(`{"payment":{"id":%q,"status":%q,"transactionEvents":[{"responseStatus":{"successful":true,"status":%q,"source":"GPO"}}]}}`, id, status, status)
	default:
		body = fmt.Sprintf(`{"id":"ch-%s","responseStatus":{"successful":true,"status":"Pending","source":"REF"}}`, uuid.NewString())
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func TestIntegrationEfeitosPagamentoAtivamOModuloDoPedidoUmaVezSo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	client := testsupport.IntegrationFinanceClient(t)
	t.Setenv("ENV", "test")
	t.Setenv("APPYPAY_RESOURCE", "integration-resource")
	t.Setenv("JWT_SECRET", "test-only-secret-material-at-least-32")
	ctx := context.Background()

	prov := &provedorSimuladoModulos{status: "Pending"}
	service := finance.NewService(client)
	service.SetHTTPClient(&http.Client{Transport: prov})
	if _, _, err := service.ConfigureCredential(ctx, nil, finance.CredentialInput{ContextoTipo: finance.ContextoSpuri, Provedor: finance.ProvedorAppyPay,
		Credenciais: map[string]string{"client_id": "integration-client", "client_secret": "integration-secret", "gpo_method": "GPO_INTEGRATION", "ref_method": "REF_INTEGRATION"}},
		"integration-test", "sistema", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	previous := apoio.FinanceiroService
	apoio.FinanceiroService = service
	t.Cleanup(func() { apoio.FinanceiroService = previous })

	academiaID := uuid.New()
	codigo := "EM" + strings.ToUpper(strings.ReplaceAll(academiaID.String(), "-", ""))[:8]
	svc := modulos.ParaCliente(client)
	if err := svc.GarantirPrecosIniciais(ctx); err != nil {
		t.Fatal(err)
	}
	// Parte 39 e 41: a Gestão Acadêmica paga vem primeiro e dá o limite.
	precosGestao, err := svc.PrecosVigentes(ctx)
	if err == nil && len(precosGestao) == 0 {
		if err = svc.GarantirPrecosIniciais(ctx); err == nil {
			precosGestao, err = svc.PrecosVigentes(ctx)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	cotGestao, err := modulos.CotarPlano(modulos.GestaoAcademica, modulos.PlanoAnual, 200, precosGestao)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Ativar(ctx, modulos.EntradaAtivacao{CodigoAcademia: codigo, Modulo: modulos.GestaoAcademica, Plano: modulos.PlanoAnual,
		Origem: modulos.OrigemPlataforma, Chave: uuid.NewString(), Cotacao: cotGestao, AutorID: "teste", AutorTipo: "sistema", IP: "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	view, _, err := svc.CriarContratacao(ctx, service, modulos.EntradaContratacao{AcademiaID: academiaID, CodigoAcademia: codigo,
		Modulo: modulos.Financas, Plano: modulos.PlanoSemestral, Metodo: "REF", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	cobranca := view.Pagamento.CobrancaID
	efeitos := NovosEfeitosPagamento(client, db.NewAggregateRepository(client))

	// Enquanto não está paga, o efeito não ativa nada.
	if err := efeitos(ctx, finance.CobrancaConfirmada{ID: cobranca}); err != nil {
		t.Fatal(err)
	}
	if ativo, _ := svc.ModuloAtivo(ctx, codigo, modulos.Financas); ativo {
		t.Fatal("o módulo ativou sem pagamento")
	}

	// O provedor confirma: o núcleo grava o Success e o gancho ativa o módulo.
	prov.definir("Success")
	if _, err := service.ConsultarCobrancaDeModulo(ctx, cobranca, codigo, "teste", "sistema", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	for _, tentativa := range []string{"primeira", "repetida (webhook + reconciliação)", "terceira"} {
		if err := efeitos(ctx, finance.CobrancaConfirmada{ID: cobranca}); err != nil {
			t.Fatalf("efeitos, %s: %v", tentativa, err)
		}
	}
	if ativo, _ := svc.ModuloAtivo(ctx, codigo, modulos.Financas); !ativo {
		t.Fatal("o pagamento confirmado não ativou o módulo")
	}
	ps, err := svc.PeriodosDaAcademia(ctx, codigo)
	soFinancas := ps[:0]
	for _, p := range ps {
		if p.Modulo == modulos.Financas {
			soFinancas = append(soFinancas, p)
		}
	}
	ps = soFinancas
	if err != nil || len(ps) != 1 || ps[0].Modulo != modulos.Financas || ps[0].LimiteContratado != 200 || ps[0].CobrancaID == nil || *ps[0].CobrancaID != cobranca {
		t.Fatalf("períodos = %+v %v", ps, err)
	}
	got, err := svc.ObterPedido(ctx, service, codigo, view.ID, false, "127.0.0.1")
	if err != nil || got.Estado != modulos.EstadoPedidoPago || got.AplicadoEm == nil {
		t.Fatalf("pedido depois do efeito = %+v %v", got, err)
	}
}

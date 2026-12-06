package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"spuri/internal/db"
	"spuri/internal/finance"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/testsupport"
)

// handlerStatusTransport simula a AppyPay com um status de consulta mutável
// (GET /charges/{id}) e um provider id único por cobrança criada.
type handlerStatusTransport struct{ status *string }

func (t handlerStatusTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body := `{"id":"provider-charge-ext-` + uuid.NewString() + `","status":"Pending"}`
	switch {
	case strings.Contains(req.URL.Path, "/oauth2/token"):
		body = `{"access_token":"test-token","expires_in":3600}`
	case req.Method == http.MethodGet:
		providerID := strings.TrimPrefix(req.URL.EscapedPath(), "/v2.0/charges/")
		body = `{"payment":{"id":"` + providerID + `","status":"` + *t.status + `","transactionEvents":[{"responseStatus":{"successful":true,"status":"` + *t.status + `","source":"REF"}}]}}`
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

type pagamentoExternoHandlerFixture struct {
	client         *db.Client
	router         *gin.Engine
	academia       string
	chargeID       string
	providerStatus *string
}

func newPagamentoExternoHandlerRouter(client *db.Client, userType, academia string) *gin.Engine {
	repository := db.NewAggregateRepository(client)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("dbClient", client)
		c.Set("repository", repository)
		c.Set("user_id", uuid.New())
		c.Set("user_type", userType)
		c.Set("codigo_academia", academia)
	})
	router.POST("/financeiro/appypay/cobrancas/:id/pago-externamente", RegistrarPagamentoExternoCobranca)
	router.POST("/financeiro/appypay/cobrancas/:id/cancelar", CancelarCobranca)
	router.POST("/financeiro/mensalidades/obrigacoes/pago-externamente", RegistrarPagamentoExternoMensalidades)
	return router
}

// newCobrancaPendenteFixture cria uma academia com credencial do provedor e uma
// cobrança REF avulsa aguardando pagamento.
func newCobrancaPendenteFixture(t *testing.T) *pagamentoExternoHandlerFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	client := testsupport.IntegrationFinanceClient(t)
	t.Setenv("ENV", "test")
	t.Setenv("APPYPAY_RESOURCE", "integration-resource")
	t.Setenv("JWT_SECRET", "test-only-secret-material-at-least-32")

	academia := "PE" + strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	seedAcademiaParaMatriculaWebhook(t, client, academia)

	status := "Pending"
	service := finance.NewService(client)
	service.SetHTTPClient(&http.Client{Transport: handlerStatusTransport{status: &status}})
	if _, _, err := service.ConfigureCredential(context.Background(), nil, finance.CredentialInput{
		ContextoTipo: finance.ContextoAcademia, CodigoAcademia: academia, Provedor: finance.ProvedorAppyPay, Credenciais: map[string]string{"client_id": "integration-client", "client_secret": "integration-secret", "gpo_method": "GPO_INTEGRATION", "ref_method": "REF_INTEGRATION"},
	}, "integration-test", "sistema", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	charge := novaCobrancaAvulsaREF(t, service, academia, 750)
	previous := apoio.FinanceiroService
	apoio.FinanceiroService = service
	t.Cleanup(func() { apoio.FinanceiroService = previous })

	return &pagamentoExternoHandlerFixture{
		client: client, router: newPagamentoExternoHandlerRouter(client, "academia", academia), academia: academia,
		chargeID: charge.ID.String(), providerStatus: &status,
	}
}

func (f *pagamentoExternoHandlerFixture) post(path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	f.router.ServeHTTP(rec, req)
	return rec
}

func (f *pagamentoExternoHandlerFixture) statusCobranca(t *testing.T) string {
	t.Helper()
	var status string
	if err := f.client.DB().QueryRow(`SELECT payload->>'status' FROM financeiro_cobrancas WHERE id=$1`, f.chargeID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

func (f *pagamentoExternoHandlerFixture) eventos(t *testing.T, evento string) int {
	t.Helper()
	var n int
	if err := f.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id=$1 AND event_type=$2`, f.chargeID, evento).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// O pagamento marcado como externo confirma a cobrança pelo MESMO pipeline do
// webhook, exatamente uma vez.
func TestIntegrationPagamentoExternoConfirmaCobrancaComoWebhook(t *testing.T) {
	f := newCobrancaPendenteFixture(t)

	rec := f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/pago-externamente", `{"referencia_externa":"DEP-123","motivo":"depósito no balcão"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out["status"] != "Success" {
		t.Fatalf("resposta inesperada: %s (%v)", rec.Body.String(), err)
	}
	if got := f.statusCobranca(t); got != "Success" {
		t.Fatalf("status da cobrança = %q, queria Success", got)
	}
	if n := f.eventos(t, "CobrancaPagamentoExternoRegistrado"); n != 1 {
		t.Fatalf("esperava 1 evento de pagamento externo, obteve %d", n)
	}

	// repetir é idempotente: 200, ja_registrado, sem segundo evento
	rec = f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/pago-externamente", `{"motivo":"pago no balcão"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ja_registrado":true`) {
		t.Fatalf("repetição: status = %d: %s", rec.Code, rec.Body.String())
	}
	if n := f.eventos(t, "CobrancaPagamentoExternoRegistrado"); n != 1 {
		t.Fatalf("a repetição gravou outro evento: %d", n)
	}
	// uma cobrança paga fora da plataforma não pode ser cancelada
	rec = f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/cancelar", `{"motivo":"pago no balcão"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("cancelar cobrança paga: status = %d, queria 409: %s", rec.Code, rec.Body.String())
	}
}

// Se a AppyPay já confirmou o pagamento (aguardando confirmação local), o
// endpoint responde 409 — mas ainda reflete o pagamento na cobrança, como o webhook faria.
func TestIntegrationPagamentoExternoComProvedorJaPagoRespondeConflitoEReflitePagamento(t *testing.T) {
	f := newCobrancaPendenteFixture(t)
	*f.providerStatus = "Success"

	rec := f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/pago-externamente", `{"motivo":"pago no balcão"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, queria 409: %s", rec.Code, rec.Body.String())
	}
	if n := f.eventos(t, "CobrancaPagamentoExternoRegistrado"); n != 0 {
		t.Fatalf("não deveria existir evento de pagamento externo: %d", n)
	}
	if got := f.statusCobranca(t); got != "Success" {
		t.Fatalf("o pagamento já confirmado no provedor deveria ter sido refletido na cobrança, status = %q", got)
	}
}

// Cancelar uma cobrança cujo pagamento já está no provedor devolve 409 e
// reflete o pagamento na cobrança.
func TestIntegrationCancelarCobrancaComPagamentoNoProvedorReflitePagamento(t *testing.T) {
	f := newCobrancaPendenteFixture(t)
	*f.providerStatus = "Success"

	rec := f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/cancelar", `{"motivo":"teste"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, queria 409: %s", rec.Code, rec.Body.String())
	}
	if got := f.statusCobranca(t); got != "Success" {
		t.Fatalf("o pagamento descoberto no cancelamento deveria ter sido refletido na cobrança, status = %q", got)
	}
}

func TestIntegrationPagamentoExternoSoAcademiaDona(t *testing.T) {
	f := newCobrancaPendenteFixture(t)
	for _, role := range []string{"admin", "estudante", "gerente"} {
		router := newPagamentoExternoHandlerRouter(f.client, role, f.academia)
		for _, path := range []string{
			"/financeiro/appypay/cobrancas/" + f.chargeID + "/pago-externamente",
			"/financeiro/mensalidades/obrigacoes/pago-externamente",
		} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(`{"codigo_estudante":"X","meses":[{"ano_letivo":"2025_2026","mes":9}],"motivo":"pago no balcão"}`))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s em %s: status = %d, queria 403: %s", role, path, rec.Code, rec.Body.String())
			}
		}
	}
	if n := f.eventos(t, "CobrancaPagamentoExternoRegistrado"); n != 0 {
		t.Fatalf("nada deveria ter sido gravado: %d", n)
	}
}

func TestIntegrationPagamentoExternoMensalidadesExigeVinculoDoEstudante(t *testing.T) {
	f := newCobrancaPendenteFixture(t)
	rec := f.post("/financeiro/mensalidades/obrigacoes/pago-externamente", `{"codigo_estudante":"EST-INEXISTENTE","meses":[{"ano_letivo":"2025_2026","mes":9}],"motivo":"pago no balcão"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, queria 403: %s", rec.Code, rec.Body.String())
	}
}

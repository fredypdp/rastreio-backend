package finance

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"spuri/internal/db"
	"spuri/internal/projections"
)

// Plano 2, Parte 34 — toda cobrança por referência devolve, guarda e nunca
// perde a entidade e a referência.

// appyPayComReferencia responde como a AppyPay: o bloco vem em responseStatus
// na criação e a consulta devolve "reference": null.
type appyPayComReferencia struct {
	appyPayMockTransport
	criacao string // corpo da resposta a POST /charges
}

func (m *appyPayComReferencia) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, "/charges") {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(m.criacao)), Request: req}, nil
	}
	return m.appyPayMockTransport.RoundTrip(req)
}

func criacaoComReferencia() string {
	return `{"id":"appy-` + uuid.NewString() + `","responseStatus":{"successful":true,"status":"Pending","code":101,"source":"REF","reference":{"entity":"00348","referenceNumber":"123456789","dueDate":"2027-01-01T15:00:00"}}}`
}

func servicoAppyPay(t *testing.T, client *db.Client, transporte http.RoundTripper) (*Service, string) {
	t.Helper()
	provedorEnv(t)
	s := NewService(client)
	s.SetHTTPClient(&http.Client{Transport: transporte})
	academia := "REF" + uuid.NewString()[:8]
	configureIntegrationCredential(t, s, ContextoAcademia, academia)
	return s, academia
}

func cobrarPorReferencia(t *testing.T, s *Service, academia, metodo string, async bool) (ChargeResult, ChargeRequest) {
	t.Helper()
	in := ChargeRequest{ContextoTipo: ContextoAcademia, CodigoAcademia: academia, Amount: 1500, Description: "Teste referência", PaymentMethod: metodo, MerchantTransactionID: integrationMerchant("RF"), Async: async}
	r, err := s.CreateCharge(context.Background(), in, "teste", "sistema", "127.0.0.1")
	if err != nil {
		t.Fatalf("CreateCharge: %v", err)
	}
	return r, in
}

// conferirReferencia verifica o bloco no detalhe, na repetição do pedido e no
// histórico, depois de qualquer operação que substitua a resposta do provedor.
func conferirReferencia(t *testing.T, s *Service, academia string, in ChargeRequest, id uuid.UUID, entidade, numero string) {
	t.Helper()
	ctx := context.Background()
	confere := func(onde string, r ChargeResult) {
		t.Helper()
		if r.Referencia == nil || r.Referencia.Entidade != entidade || r.Referencia.Numero != numero || r.ReferenciaSituacao != "" || r.Valor != in.Amount {
			t.Fatalf("%s: referencia = %+v situacao = %q", onde, r.Referencia, r.ReferenciaSituacao)
		}
	}
	detalhe, err := s.ConsultCharge(ctx, ContextoAcademia, academia, id.String(), "teste", "sistema", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	confere("detalhe", detalhe)
	repetido, err := s.CreateCharge(ctx, in, "teste", "sistema", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	confere("repetição do pedido", repetido)
	lista, err := s.ListCobrancas(ctx, ContextoAcademia, academia, nil, nil, nil, nil, "", "", nil, 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range lista.Cobrancas {
		if c.ID == id {
			if c.Referencia == nil || c.Referencia.Entidade != entidade || c.Referencia.Numero != numero {
				t.Fatalf("histórico: referencia = %+v", c.Referencia)
			}
			// Pedidos de módulos leem a cobrança por outro caminho.
			row, err := s.loadChargeByID(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			row.Contexto, row.Academia = ContextoSpuri, ""
			row.Payload["academia_pagadora"], row.Payload["modulo_pedido_id"] = academia, uuid.NewString()
			estado, err := estadoDeCobrancaDeModulo(row)
			if err != nil || estado.Referencia == nil || estado.Referencia.Numero != numero {
				t.Fatalf("módulos: %+v %v", estado.Referencia, err)
			}
			return
		}
	}
	t.Fatal("cobrança fora do histórico")
}

func TestIntegrationReferenciaPayPaySobreviveAConsultaECancelamento(t *testing.T) {
	ambientePayPay(t)
	client := integrationClient(t)
	servidor := novoPayPayServidorFalso(t)
	s := NewService(client)
	s.SetHTTPClient(&http.Client{Transport: servidor})
	academia := "RFP" + uuid.NewString()[:8]
	configurarPayPay(t, s, academia)

	charge, in := cobrarPorReferencia(t, s, academia, "REF", false)
	if charge.Referencia == nil || charge.Referencia.Entidade != "00123" || charge.Referencia.Numero == "" {
		t.Fatalf("criação: referencia = %+v", charge.Referencia)
	}
	numero := charge.Referencia.Numero
	conferirReferencia(t, s, academia, in, charge.ID, "00123", numero)

	cancelada, err := s.CancelCharge(context.Background(), ContextoAcademia, academia, charge.ID.String(), "teste", "teste", "academia", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if cancelada.Referencia == nil || cancelada.Referencia.Numero != numero {
		t.Fatalf("cancelamento apagou a referência: %+v", cancelada.Referencia)
	}
}

func TestIntegrationReferenciaAppyPaySobreviveAConsulta(t *testing.T) {
	client := integrationClient(t)
	mock := &appyPayComReferencia{appyPayMockTransport: appyPayMockTransport{status: "Pending"}, criacao: criacaoComReferencia()}
	s, academia := servicoAppyPay(t, client, mock)

	charge, in := cobrarPorReferencia(t, s, academia, "REF", false)
	if charge.Referencia == nil || charge.Referencia.ValidoAte != "2027-01-01T15:00:00" {
		t.Fatalf("criação: referencia = %+v", charge.Referencia)
	}
	conferirReferencia(t, s, academia, in, charge.ID, "00348", "123456789")
	// O response bruto continua a ser o da consulta; o bloco é campo próprio.
	var response, validade string
	if err := client.DB().QueryRow(`SELECT payload->>'response', payload->'referencia'->>'valido_ate' FROM financeiro_cobrancas WHERE id=$1`, charge.ID).Scan(&response, &validade); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(response, "123456789") || validade != "2027-01-01T15:00:00" {
		t.Fatalf("response = %s; valido_ate = %q", response, validade)
	}
}

// Envio assíncrono: a resposta vem sem nada; a referência chega por webhook (só
// com um id que ainda não conhecemos e o identificador do comerciante) e o
// aviso de pagamento, com o mesmo id, ainda tem de ser aceite.
func TestIntegrationReferenciaAssincronaChegaPorWebhookEDepoisEPaga(t *testing.T) {
	client := integrationClient(t)
	mock := &appyPayComReferencia{appyPayMockTransport: appyPayMockTransport{status: "Pending"}, criacao: `{}`}
	s, academia := servicoAppyPay(t, client, mock)
	ctx := context.Background()

	charge, in := cobrarPorReferencia(t, s, academia, "REF", true)
	if charge.Referencia != nil || charge.ReferenciaSituacao != "a_gerar" {
		t.Fatalf("assíncrona sem resposta: %+v %q", charge.Referencia, charge.ReferenciaSituacao)
	}

	idProvedor := "appy-" + uuid.NewString()
	owner := WebhookOwner{ContextoTipo: ContextoAcademia, CodigoAcademia: academia}
	aviso := func(status string, code float64) bool {
		t.Helper()
		_, confirmado, err := s.AcceptWebhook(ctx, ProvedorAppyPay, "REF", idProvedor, owner, map[string]any{
			"id": idProvedor, "merchantTransactionId": in.MerchantTransactionID,
			"reference":      map[string]any{"entity": "00348", "referenceNumber": "987654321"},
			"responseStatus": map[string]any{"status": status, "code": code, "successful": true},
		})
		if err != nil {
			t.Fatal(err)
		}
		return confirmado
	}
	if aviso("Pending", 101) {
		t.Fatal("o aviso de referência gerada não pode quitar")
	}
	conferirReferencia(t, s, academia, in, charge.ID, "00348", "987654321")

	mock.status = "Success"
	if !aviso("Success", 100) {
		t.Fatal("o aviso de pagamento foi descartado como repetição do aviso da referência")
	}
	if estado := estadoDaCobranca(t, s, charge.ID); estado != "Success" {
		t.Fatalf("estado = %s", estado)
	}
}

func TestIntegrationReferenciaSemBlocoEIndisponivelEGPONaoTemBloco(t *testing.T) {
	client := integrationClient(t)
	mock := &appyPayComReferencia{appyPayMockTransport: appyPayMockTransport{status: "Pending"}, criacao: `{"id":"appy-` + uuid.NewString() + `","responseStatus":{"status":"Pending","code":101,"reference":null}}`}
	s, academia := servicoAppyPay(t, client, mock)
	ref, _ := cobrarPorReferencia(t, s, academia, "REF", false)
	if ref.Referencia != nil || ref.ReferenciaSituacao != "indisponivel" {
		t.Fatalf("sem bloco: %+v %q", ref.Referencia, ref.ReferenciaSituacao)
	}
	mock.criacao = criacaoComReferencia()
	gpo, err := s.CreateCharge(context.Background(), ChargeRequest{ContextoTipo: ContextoAcademia, CodigoAcademia: academia, Amount: 10, Description: "GPO", PaymentMethod: "GPO", PaymentInfo: map[string]any{"phoneNumber": "923456789"}, MerchantTransactionID: integrationMerchant("GP")}, "teste", "sistema", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if gpo.Referencia != nil || gpo.ReferenciaSituacao != "" {
		t.Fatalf("GPO não tem referência: %+v %q", gpo.Referencia, gpo.ReferenciaSituacao)
	}
}

// Cobranças criadas antes da Parte 34: a projeção perdeu a resposta original,
// o ledger não. A migração 162 e o rebuild recuperam o bloco.
func TestIntegrationReferenciaAntigaERecuperadaDoLedger(t *testing.T) {
	ambientePayPay(t)
	client := integrationClient(t)
	s := NewService(client)
	s.SetHTTPClient(&http.Client{Transport: novoPayPayServidorFalso(t)})
	paypay := "RFL" + uuid.NewString()[:8]
	configurarPayPay(t, s, paypay)
	antigaPayPay, _ := cobrarPorReferencia(t, s, paypay, "REF", false)

	mock := &appyPayComReferencia{appyPayMockTransport: appyPayMockTransport{status: "Pending"}, criacao: criacaoComReferencia()}
	sa, appypay := servicoAppyPay(t, client, mock)
	antigaAppyPay, _ := cobrarPorReferencia(t, sa, appypay, "REF", false)

	esperado := map[uuid.UUID]string{antigaPayPay.ID: antigaPayPay.Referencia.Numero, antigaAppyPay.ID: "123456789"}
	estragar := func() {
		t.Helper()
		for id := range esperado {
			if _, err := client.DB().Exec(`UPDATE financeiro_cobrancas SET payload = (payload - 'referencia') || '{"response":{}}'::jsonb WHERE id=$1`, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	conferir := func(como string) {
		t.Helper()
		for id, numero := range esperado {
			var lido string
			if err := client.DB().QueryRow(`SELECT COALESCE(payload->'referencia'->>'numero','') FROM financeiro_cobrancas WHERE id=$1`, id).Scan(&lido); err != nil {
				t.Fatalf("%s: %v", como, err)
			}
			if lido != numero {
				t.Fatalf("%s: numero = %q, esperado %q", como, lido, numero)
			}
		}
	}
	sql, err := os.ReadFile("migrations/162_referencia_de_pagamento.sql")
	if err != nil {
		t.Fatal(err)
	}
	estragar()
	for i := 0; i < 2; i++ { // idempotente
		if _, err = client.DB().Exec(string(sql)); err != nil {
			t.Fatal(err)
		}
	}
	conferir("migração 162")

	estragar()
	if err = projections.NewFinanceiroProjection(client).Rebuild(); err != nil {
		t.Fatal(err)
	}
	conferir("rebuild")
}

// A projeção sozinha: um evento antigo (sem o bloco) ganha-o a partir da
// resposta, e um evento posterior sem referência nenhuma não o apaga.
func TestIntegrationReferenciaProjecaoDerivaENuncaApaga(t *testing.T) {
	client := integrationClient(t)
	p := projections.NewFinanceiroProjection(client)
	id := uuid.New()
	merchant := integrationMerchant("PJ")
	aplicar := func(evento, payload string) string {
		t.Helper()
		err := p.Handle(db.Event{EventID: uuid.New(), AggregateID: id, AggregateType: "Financeiro", EventType: evento, OccurredAt: time.Now(), Payload: []byte(payload)})
		if err != nil {
			t.Fatal(err)
		}
		var numero string
		if err = client.DB().QueryRow(`SELECT COALESCE(payload->'referencia'->>'numero','') FROM financeiro_cobrancas WHERE id=$1`, id).Scan(&numero); err != nil {
			t.Fatal(err)
		}
		return numero
	}
	base := `"merchant_transaction_id":"` + merchant + `","contexto_tipo":"academia","codigo_academia":"PJTESTE","provedor":"PAYPAY","payment_method":"REF","status":"aguardando_pagamento"`
	if n := aplicar("CobrancaCriada", `{`+base+`,"response":{"entity_id":"00123","reference_id":555}}`); n != "555" {
		t.Fatalf("evento antigo: numero = %q", n)
	}
	if n := aplicar("CobrancaConsultada", `{`+base+`,"response":{"status":"WAIT_BUYER_PAY"}}`); n != "555" {
		t.Fatalf("evento sem referência apagou o bloco: numero = %q", n)
	}
}

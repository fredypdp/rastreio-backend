package finance

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

func TestComChavesExtrasJuntaOrdenaESemDuplicar(t *testing.T) {
	if got := comChavesExtras([]string{"b"}, nil); !reflect.DeepEqual(got, []string{"b"}) {
		t.Fatalf("sem extras muda as chaves: %v", got)
	}
	got := comChavesExtras([]string{"b", "a"}, []string{"c", "a", " ", "c"})
	if !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("chaves = %v", got)
	}
}

// Os metadados do pedido de módulos nunca entram pelo JSON público: só o código
// do Spuri os preenche (json:"-").
func TestMetadadosDeModuloNaoVemDoJSONDeEntrada(t *testing.T) {
	var cr ChargeRequest
	if err := json.Unmarshal([]byte(`{"contexto_tipo":"spuri","amount":10,"academia_pagadora":"X","modulo_pedido_id":"Y","AcademiaPagadora":"X","PedidoModuloID":"Y","ChavesReserva":["k"]}`), &cr); err != nil {
		t.Fatal(err)
	}
	if cr.AcademiaPagadora != "" || cr.PedidoModuloID != "" || cr.ChavesReserva != nil {
		t.Fatalf("o JSON de entrada preencheu metadados internos: %+v", cr)
	}
	var qr QRCodeRequest
	if err := json.Unmarshal([]byte(`{"AcademiaPagadora":"X","PedidoModuloID":"Y","ChavesReserva":["k"]}`), &qr); err != nil {
		t.Fatal(err)
	}
	if qr.AcademiaPagadora != "" || qr.PedidoModuloID != "" || qr.ChavesReserva != nil {
		t.Fatalf("o JSON de entrada preencheu metadados internos do QR: %+v", qr)
	}
}

func TestPayloadsLevamOPedidoEAAcademiaPagadoraSoQuandoPreenchidos(t *testing.T) {
	id := uuid.New()
	com := chargePayload(id, ChargeRequest{ContextoTipo: ContextoSpuri, Amount: 5, AcademiaPagadora: "ACAD1", PedidoModuloID: "ped-1"}, "", "Pending", nil)
	if com["academia_pagadora"] != "ACAD1" || com["modulo_pedido_id"] != "ped-1" {
		t.Fatalf("payload sem metadados: %v", com)
	}
	sem := chargePayload(id, ChargeRequest{ContextoTipo: ContextoAcademia, CodigoAcademia: "A", Amount: 5}, "", "Pending", nil)
	if _, ok := sem["academia_pagadora"]; ok {
		t.Fatalf("cobrança comum ganhou academia_pagadora: %v", sem)
	}
	if _, ok := sem["modulo_pedido_id"]; ok {
		t.Fatalf("cobrança comum ganhou modulo_pedido_id: %v", sem)
	}
	qr := qrCodePayload(id, QRCodeRequest{ContextoTipo: ContextoSpuri, Amount: 5, AcademiaPagadora: "ACAD1", PedidoModuloID: "ped-1"}, "SINGLE", "", "Pending", nil)
	if qr["academia_pagadora"] != "ACAD1" || qr["modulo_pedido_id"] != "ped-1" {
		t.Fatalf("payload do QR sem metadados: %v", qr)
	}
}

func linhaDeModulo(status string, extra map[string]any) chargeRow {
	payload := map[string]any{"amount": 100.0, "payment_method": "REF", "academia_pagadora": "ACAD1", "modulo_pedido_id": "ped-1"}
	for k, v := range extra {
		payload[k] = v
	}
	return chargeRow{ID: uuid.New(), Contexto: ContextoSpuri, Status: status, Payload: payload}
}

func TestEstadoDeCobrancaDeModuloSoAceitaCobrancaDeModulosDoSpuri(t *testing.T) {
	if _, err := estadoDeCobrancaDeModulo(chargeRow{Contexto: ContextoAcademia, Academia: "A", Payload: map[string]any{"academia_pagadora": "A", "modulo_pedido_id": "p"}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cobrança de academia = %v", err)
	}
	if _, err := estadoDeCobrancaDeModulo(chargeRow{Contexto: ContextoSpuri, Payload: map[string]any{"amount": 1.0}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cobrança avulsa do Spuri (sem pedido) = %v", err)
	}
	st, err := estadoDeCobrancaDeModulo(linhaDeModulo("Pending", nil))
	if err != nil || st.AcademiaPagadora != "ACAD1" || st.PedidoID != "ped-1" || st.Valor != 100 || st.Metodo != "REF" {
		t.Fatalf("estado = %+v %v", st, err)
	}
	qr, _ := estadoDeCobrancaDeModulo(linhaDeModulo("Pending", map[string]any{"qr_code_type": "SINGLE", "payment_method": "GPO"}))
	if qr.Metodo != MetodoGPOQR {
		t.Fatalf("método do QR = %q", qr.Metodo)
	}
}

func TestEstadoDeCobrancaDeModuloPagaTerminalCanceladaExpirada(t *testing.T) {
	casos := []struct {
		status                              string
		extra                               map[string]any
		paga, terminal, cancelada, expirada bool
	}{
		{"Pending", nil, false, false, false, false},
		{"aguardando_pagamento", nil, false, false, false, false},
		{"Success", nil, true, false, false, false},
		// Valor divergente: o provedor diz Success mas a cobrança não quita.
		{"Success", map[string]any{"pagamento_divergente": true}, false, false, false, false},
		{"Failed", nil, false, true, false, false},
		{"Expired", nil, false, true, false, true},
		{"cancelada", nil, false, true, true, false},
		{"Cancelled", nil, false, true, true, false},
	}
	for _, c := range casos {
		st, err := estadoDeCobrancaDeModulo(linhaDeModulo(c.status, c.extra))
		if err != nil {
			t.Fatal(err)
		}
		if st.Paga() != c.paga || st.Terminal() != c.terminal || st.Cancelada() != c.cancelada || st.Expirada() != c.expirada {
			t.Errorf("%s %v: paga=%v terminal=%v cancelada=%v expirada=%v", c.status, c.extra, st.Paga(), st.Terminal(), st.Cancelada(), st.Expirada())
		}
	}
}

package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Parte 23: rotas de saldo da GoSMS, contra um provedor simulado.
func TestGoSMSCreditosECarregamentos(t *testing.T) {
	corpo := map[string]string{
		"/v1/credits":   `{"available_sms":10,"postpaid":false,"novo":"x"}`,
		"/v1/recharges": `[{"forma_desconhecida":{"a":1}},{}]`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Token segredo" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(corpo[r.URL.Path]))
	}))
	defer srv.Close()
	cli := NewComunicacaoGoSMSClient("segredo")
	cli.DefinirBaseURLParaTeste(srv.URL)
	ctx := context.Background()

	c, err := cli.Creditos(ctx)
	if err != nil || c.Disponivel == nil || *c.Disponivel != 10 || c.Postpaid {
		t.Fatalf("créditos: %+v %v", c, err)
	}
	itens, err := cli.Carregamentos(ctx)
	if err != nil || len(itens) != 2 {
		t.Fatalf("carregamentos: %v %v", itens, err)
	}
	corpo["/v1/credits"] = `{"postpaid":true}`
	if c, err = cli.Creditos(ctx); err != nil || !c.Postpaid {
		t.Fatalf("pós-paga: %+v %v", c, err)
	}
	corpo["/v1/credits"] = `{}`
	if _, err = cli.Creditos(ctx); err == nil {
		t.Fatal("sem available_sms não há leitura")
	}
	outro := NewComunicacaoGoSMSClient("errado")
	outro.DefinirBaseURLParaTeste(srv.URL)
	if _, err = outro.Creditos(ctx); err == nil {
		t.Fatal("401 tem de ser erro")
	}
}

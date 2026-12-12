package handlers

import (
	"context"
	"errors"
	"testing"

	"spuri/internal/facturacao"
)

// O recibo nasce do MESMO pipeline que confirma o pagamento (aplicarEfeitosPagamento),
// uma só vez, e nunca derruba o pagamento.

func comFacturacao(t *testing.T, f *pagamentoExternoHandlerFixture, moduloAtivo func(context.Context, string) (bool, error)) *facturacao.Servico {
	t.Helper()
	s := facturacao.NovoServico(f.client, nil) // sem credenciais: nada vai ao Ulemo
	s.ModuloAtivo = moduloAtivo
	anterior := facturacao.Padrao
	facturacao.Padrao = s
	t.Cleanup(func() { facturacao.Padrao = anterior })
	return s
}

func (f *pagamentoExternoHandlerFixture) documentos(t *testing.T) (n int, tipo, estado, emissor string) {
	t.Helper()
	rows, err := f.client.DB().Query(`SELECT tipo, estado, emissor_tipo FROM facturacao_documentos WHERE cobranca_id = $1`, f.chargeID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		n++
		if err := rows.Scan(&tipo, &estado, &emissor); err != nil {
			t.Fatal(err)
		}
	}
	return n, tipo, estado, emissor
}

func TestIntegrationPagamentoConfirmadoRegistraOReciboUmaSoVez(t *testing.T) {
	f := newCobrancaPendenteFixture(t)
	comFacturacao(t, f, func(context.Context, string) (bool, error) { return true, nil })

	if n, _, _, _ := f.documentos(t); n != 0 {
		t.Fatal("antes de pagar não há documento")
	}
	rec := f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/pago-externamente", `{"motivo":"depósito no balcão","forma_pagamento":"dinheiro"}`)
	if rec.Code != 200 {
		t.Fatalf("pagamento: %d %s", rec.Code, rec.Body.String())
	}
	n, tipo, estado, emissor := f.documentos(t)
	if n != 1 || tipo != "FR" || estado != "sem_credenciais" || emissor != "academia" {
		t.Fatalf("esperava 1 FR da academia à espera de credenciais, recebi n=%d %s %s %s", n, tipo, estado, emissor)
	}
	// O pagamento manual em dinheiro vai como valor entregue em dinheiro.
	var pedido string
	_ = f.client.DB().QueryRow(`SELECT pedido::text FROM facturacao_documentos WHERE cobranca_id = $1`, f.chargeID).Scan(&pedido)
	if want := `"valorEntregueDinheiro": 750`; !contem(pedido, want) {
		t.Fatalf("pagamento em dinheiro: %s", pedido)
	}
	// Repetir a confirmação (webhook + consulta + reconciliação) não duplica.
	f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/pago-externamente", `{"motivo":"de novo"}`)
	if n, _, _, _ := f.documentos(t); n != 1 {
		t.Fatalf("um recibo por cobrança, há %d", n)
	}
}

func TestIntegrationFalhaOuModuloInativoDaFacturacaoNaoDesfazOPagamento(t *testing.T) {
	for nome, ativo := range map[string]func(context.Context, string) (bool, error){
		"módulo inativo":    func(context.Context, string) (bool, error) { return false, nil },
		"erro ao consultar": func(context.Context, string) (bool, error) { return false, errors.New("banco indisponível") },
	} {
		t.Run(nome, func(t *testing.T) {
			f := newCobrancaPendenteFixture(t)
			comFacturacao(t, f, ativo)
			rec := f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/pago-externamente", `{"motivo":"pago"}`)
			if rec.Code != 200 || f.statusCobranca(t) != "Success" {
				t.Fatalf("o pagamento tem de passar: %d %s", rec.Code, rec.Body.String())
			}
			if n, _, _, _ := f.documentos(t); n != 0 {
				t.Fatalf("sem recibo: %d", n)
			}
		})
	}
}

func TestIntegrationSemServicoDeFacturacaoOPagamentoSegue(t *testing.T) {
	f := newCobrancaPendenteFixture(t)
	anterior := facturacao.Padrao
	facturacao.Padrao = nil
	t.Cleanup(func() { facturacao.Padrao = anterior })
	rec := f.post("/financeiro/appypay/cobrancas/"+f.chargeID+"/pago-externamente", `{"motivo":"pago"}`)
	if rec.Code != 200 || f.statusCobranca(t) != "Success" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func contem(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

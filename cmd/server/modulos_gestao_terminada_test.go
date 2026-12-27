package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"spuri/internal/modulos"
)

// Plano 2, Parte 39: depois de a Gestão Acadêmica terminar, Finanças e Serviços
// já pagos continuam a passar o bloqueio por módulo (cobrar, receber, gerir
// serviços); o cadastro de estudante é recusado.
func TestModulosDepoisDaGestaoTerminarOsPagosContinuamEOCadastroEhRecusado(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	gestao := ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoAnual, 100)
	ativarParaTeste(t, fx, modulos.Financas, modulos.PlanoAnual, 100)
	ativarParaTeste(t, fx, modulos.Servicos, modulos.PlanoAnual, 100)
	if err := svcModulos(fx).CancelarPeriodo(context.Background(), gestao.Periodo.ID, uuid.New(), "teste", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	for _, rota := range []struct{ metodo, caminho string }{
		{http.MethodPost, "/financeiro/cobrancas"},
		{http.MethodPost, "/financeiro/mensalidades/pagamento"},
		{http.MethodPost, "/academia/servicos-extras"},
	} {
		code, resp := statusDe(t, fx, rota.metodo, rota.caminho, fx.token, map[string]any{})
		if codigoDeErro(resp) == modulos.CodigoModuloInativo || codigoDeErro(resp) == "gestao_academica_obrigatoria" {
			t.Fatalf("%s %s barrado por módulo depois de a Gestão terminar: %d %v", rota.metodo, rota.caminho, code, resp)
		}
	}
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/estudante/register", fx.token, map[string]any{})
	if code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo || dadosDoErro(resp)["modulo"] != modulos.GestaoAcademica {
		t.Fatalf("o cadastro de estudante devia ser recusado: %d %v", code, resp)
	}
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, map[string]any{"modulo": modulos.Facturacao, "plano": modulos.PlanoMensal, "metodo": "REF"})
	if code != http.StatusConflict || codigoDeErro(resp) != "gestao_academica_obrigatoria" {
		t.Fatalf("contratar sem Gestão: %d %v", code, resp)
	}
}

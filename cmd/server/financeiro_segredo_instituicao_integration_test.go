package main

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"spuri/internal/finance"
	"spuri/internal/handlers/apoio"
)

// O administrador fpp consulta as credenciais de uma instituição (mascaradas),
// mas o segredo de webhook em claro é só de quem é dono do contexto.
func TestSegredoDeWebhookDaInstituicaoNaoEMostradoAoFPP(t *testing.T) {
	t.Setenv("APPYPAY_RESOURCE", "integration-resource")
	fx := setupTurmaVinculoIntegration(t)
	anterior := apoio.FinanceiroService
	apoio.FinanceiroService = finance.NewService(fx.client)
	t.Cleanup(func() { apoio.FinanceiroService = anterior })
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	fpp := tokenDe(t, fppID, "admin")

	configurar := func(token string, contexto map[string]any) string {
		t.Helper()
		corpo := map[string]any{"provedor": finance.ProvedorAppyPay, "credenciais": map[string]any{
			"client_id": "cliente-" + uuid.NewString()[:8], "client_secret": "segredo-" + uuid.NewString()[:8], "gpo_method": "GPO_" + uuid.NewString(), "ref_method": "REF_" + uuid.NewString(),
		}}
		for k, v := range contexto {
			corpo[k] = v
		}
		code, resp := statusDe(t, fx, http.MethodPost, "/financeiro/credenciais", token, corpo)
		if code != http.StatusCreated {
			t.Fatalf("configurar credenciais: %d %v", code, resp)
		}
		id, _ := resp["id"].(string)
		return "/financeiro/credenciais/" + id + "/webhook-secret"
	}

	daInstituicao := configurar(fx.token, map[string]any{})
	if code, resp := statusDe(t, fx, http.MethodGet, daInstituicao, fx.token, nil); code != http.StatusOK || resp["webhook_secret"] == "" {
		t.Fatalf("a instituição lê o próprio segredo: %d %v", code, resp)
	}
	code, resp := statusDe(t, fx, http.MethodGet, daInstituicao, fpp, nil)
	if code != http.StatusForbidden {
		t.Fatalf("o FPP não lê o segredo de uma instituição: %d %v", code, resp)
	}
	if _, vazou := resp["webhook_secret"]; vazou {
		t.Fatalf("o segredo não pode vir na resposta: %v", resp)
	}

	doSpuri := configurar(fpp, map[string]any{"contexto_tipo": finance.ContextoSpuri})
	// O contexto do Spuri é um só para toda a base de testes: não se deixam credenciais para trás.
	t.Cleanup(func() {
		statusDe(t, fx, http.MethodDelete, "/financeiro/credenciais", fpp, map[string]any{"contexto_tipo": finance.ContextoSpuri, "provedor": finance.ProvedorAppyPay})
	})
	if code, resp := statusDe(t, fx, http.MethodGet, doSpuri, fpp, nil); code != http.StatusOK || resp["webhook_secret"] == "" {
		t.Fatalf("o FPP lê o segredo do Spuri: %d %v", code, resp)
	}
}

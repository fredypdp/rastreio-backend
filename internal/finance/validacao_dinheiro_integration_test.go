package finance

import (
	"context"
	"math"
	"testing"
)

// Parte 8 / Garantia 4: nenhum valor monetário inválido pode chegar ao ledger.

func contarEventosLedger(t *testing.T, s *Service) int {
	t.Helper()
	var n int
	if err := s.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestIntegrationMensalidadeRecusaValorInvalidoSemGravarNoLedger(t *testing.T) {
	client := integrationClient(t)
	service := NewService(client)
	academia := mensalidadeCodigo()
	seedMensalidadeAcademia(t, client, academia, "private", "fundamental", "2026_2027")
	base := MensalidadeConfiguracaoInput{CodigoAcademia: academia, Nivel: NivelFundamental, AnoAcademico: "6_ano_fundamental", MesFimCobranca: 6, MetodosPagamento: []string{}, ModoVigencia: ModoVigenciaAPartirDaAtualizacao}

	for nome, valor := range map[string]float64{
		"tres casas decimais": 15.999,
		"acima do teto":       1e12,
		"muito acima do teto": 1e300,
		"infinito":            math.Inf(1),
		"nao e numero":        math.NaN(),
		"zero":                0,
		"negativo":            -5,
	} {
		in := base
		in.Valor = valor
		antes := contarEventosLedger(t, service)
		if _, err := service.ConfigureMensalidade(context.Background(), in, "ator", "admin", "127.0.0.1"); err == nil {
			t.Fatalf("%s: valor %v foi aceito", nome, valor)
		}
		if depois := contarEventosLedger(t, service); depois != antes {
			t.Fatalf("%s: valor recusado gravou %d evento(s) no ledger", nome, depois-antes)
		}
	}
	for _, valor := range []float64{19.99, 0.10} {
		in := base
		in.Valor = valor
		view, err := service.ConfigureMensalidade(context.Background(), in, "ator", "admin", "127.0.0.1")
		if err != nil {
			t.Fatalf("valor %v deveria ser aceito: %v", valor, err)
		}
		if view.Valor != valor {
			t.Fatalf("valor %v foi gravado como %v", valor, view.Valor)
		}
	}
}

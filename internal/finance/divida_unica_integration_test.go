package finance

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Parte 8 / Garantia 3: uma dívida (estudante + item + período) nunca tem
// duas cobranças abertas, mesmo com pedidos simultâneos.

func TestIntegrationCriacoesSimultaneasGeramUmaSoCobranca(t *testing.T) {
	t.Setenv("APPYPAY_RESOURCE", "integration-resource")
	client := integrationClient(t)
	service := NewService(client)
	ctx := context.Background()

	academia := mensalidadeCodigo()
	seedMensalidadeAcademia(t, client, academia, "private", "fundamental", "2025_2026")
	seedMensalidadeConfiguracao(t, client, academia, NivelFundamental, "6_ano_fundamental", nil, 1000, 7, time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC))
	if _, err := client.DB().Exec(`UPDATE financeiro_mensalidade_configuracoes SET metodos_pagamento='{GPO}' WHERE codigo_academia=$1`, academia); err != nil {
		t.Fatal(err)
	}
	configureIntegrationCredential(t, service, ContextoAcademia, academia)
	service.SetHTTPClient(&http.Client{Transport: &appyPayMockTransport{status: "Pending"}})

	for rodada := 0; rodada < 6; rodada++ {
		estudante := "EST-CONC-" + uuid.NewString()[:8]
		seedMensalidadeTurma(t, client, academia, "T-CONC-"+uuid.NewString()[:4], "2025_2026", estudante, nil)
		pendentes, err := service.ListMensalidades(ctx, estudante, &academia)
		if err != nil || len(pendentes) == 0 {
			t.Fatalf("sem mensalidade pendente: %v", err)
		}
		meses := []MensalidadeSelecaoMes{{AnoLetivo: pendentes[0].AnoLetivo, Mes: pendentes[0].Mes}}

		const pedidos = 12
		inicio := make(chan struct{})
		var wg sync.WaitGroup
		var mu sync.Mutex
		sucessos := 0
		for i := 0; i < pedidos; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-inicio
				_, err := service.IniciarPagamentoMensalidades(ctx, MensalidadePagamentoInput{
					CodigoEstudante: estudante, CodigoAcademia: academia, Meses: meses,
					MetodoPagamento: "GPO", Telefone: "923000000",
				}, estudante, "estudante", "127.0.0.1")
				if err == nil {
					mu.Lock()
					sucessos++
					mu.Unlock()
				}
			}()
		}
		close(inicio)
		wg.Wait()

		var cobrancas int
		if err := client.DB().QueryRow(`SELECT COUNT(DISTINCT charge_id) FROM financeiro_mensalidade_cobrancas WHERE codigo_estudante=$1 AND codigo_academia=$2 AND ano_letivo=$3 AND mes=$4`,
			estudante, academia, meses[0].AnoLetivo, meses[0].Mes).Scan(&cobrancas); err != nil {
			t.Fatal(err)
		}
		if cobrancas != 1 || sucessos != 1 {
			t.Fatalf("rodada %d: %d pedidos simultâneos geraram %d cobrança(s) e %d sucesso(s); esperava 1 e 1", rodada, pedidos, cobrancas, sucessos)
		}
	}
}

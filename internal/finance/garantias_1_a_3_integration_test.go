package finance

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Parte 8 / Garantias 1, 2 e 3: o estudante paga o que deve e a academia sabe;
// o valor certo; nunca cobrar o que já foi pago. Cada teste vale para os dois
// provedores (AppyPay e PayPay). O encarregado paga com a identidade efetiva do
// estudante (Parte 4), então o serviço recebe o mesmo estudante nos dois casos
// e a consulta de mensalidades é a mesma.

func (c *cenarioTroca) provedorPaga(t *testing.T, provedor, merchant string) {
	t.Helper()
	if provedor == ProvedorAppyPay {
		c.appy.status = "Success"
		return
	}
	c.servidor.definirEstado(merchant, "TRADE_FINISHED")
}

func (c *cenarioTroca) provedorVoltaAPendente(t *testing.T, provedor, merchant string) {
	t.Helper()
	if provedor == ProvedorAppyPay {
		c.appy.status = "Pending"
		return
	}
	c.servidor.definirEstado(merchant, "WAIT_BUYER_PAY")
}

func (c *cenarioTroca) eventosPaga(t *testing.T) int {
	t.Helper()
	var n int
	if err := c.service.client.DB().QueryRow(`SELECT COUNT(*) FROM financeiro_mensalidade_obrigacoes_eventos WHERE codigo_estudante=$1 AND codigo_academia=$2 AND tipo='paga'`, c.estudante, c.academia).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Garantia 1: só o provedor confirma; confirmação repetida não duplica; o
// "pago" aparece para a academia e para o estudante/encarregado e não volta a
// pendente quando o provedor volta a dizer "pendente" ou "falhou".
func TestIntegrationG1ProvedorConfirmaUmaVezEPagoNaoVoltaAPendente(t *testing.T) {
	for _, provedor := range []string{ProvedorAppyPay, ProvedorPayPay} {
		t.Run(provedor, func(t *testing.T) {
			c := novoCenarioTroca(t)
			ctx := context.Background()
			c.trocarPara(t, provedor)
			cobranca, err := c.pagar("REF")
			if err != nil {
				t.Fatal(err)
			}
			// Antes de o provedor confirmar, nada está pago, por mais que se consulte.
			if r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, cobranca.Charge.ID.String(), "u", "academia", "ip"); err != nil || r.Status == "Success" {
				t.Fatalf("sem pagamento no provedor: %+v %v", r, err)
			}
			if c.estadoMensalidade(t) != EstadoPendente || c.eventosPaga(t) != 0 {
				t.Fatal("a mensalidade tem de continuar pendente")
			}

			c.provedorPaga(t, provedor, cobranca.Charge.MerchantTransactionID)
			for i := 0; i < 3; i++ { // consultas repetidas não duplicam o pagamento
				if r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, cobranca.Charge.ID.String(), "u", "academia", "ip"); err != nil || r.Status != "Success" {
					t.Fatalf("consulta %d: %+v %v", i, r, err)
				}
			}
			if c.estadoMensalidade(t) != EstadoPago || c.eventosPaga(t) != 1 {
				t.Fatalf("estado=%s eventos 'paga'=%d (queria pago e 1)", c.estadoMensalidade(t), c.eventosPaga(t))
			}

			// O provedor "volta atrás" (estado pendente): o pago não regride.
			c.provedorVoltaAPendente(t, provedor, cobranca.Charge.MerchantTransactionID)
			if _, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, cobranca.Charge.ID.String(), "u", "academia", "ip"); err != nil {
				t.Fatal(err)
			}
			if c.estadoMensalidade(t) != EstadoPago || c.eventosPaga(t) != 1 {
				t.Fatalf("o pago voltou atrás: estado=%s eventos=%d", c.estadoMensalidade(t), c.eventosPaga(t))
			}
			if estado := estadoDaCobranca(t, c.service, cobranca.Charge.ID); estado != "Success" {
				t.Fatalf("a cobrança paga ficou %s", estado)
			}

			// Academia (listagem de cobranças) e estudante/encarregado (mensalidades) veem "pago".
			lista, err := c.service.ListCobrancas(ctx, ContextoAcademia, c.academia, nil, nil, nil, nil, "", "", nil, 100, 0)
			if err != nil {
				t.Fatal(err)
			}
			visto := false
			for _, r := range lista.Cobrancas {
				if r.ID == cobranca.Charge.ID {
					visto = r.Status == "Success"
				}
			}
			if !visto {
				t.Fatal("a academia devia ver a cobrança como paga")
			}
			mensalidades, err := c.service.ListMensalidades(ctx, c.estudante, &c.academia)
			if err != nil || mensalidadePorMes(t, mensalidades, c.academia, c.mes.AnoLetivo, c.mes.Mes).Estado != EstadoPago {
				t.Fatalf("o estudante (e o encarregado, que paga como ele) devia ver o mês pago: %v", err)
			}
		})
	}
}

// Garantia 1 (AppyPay): webhook de sucesso só vale se a consulta ao vivo
// concordar; o mesmo evento repetido é ignorado; webhook de cobrança que o
// sistema não conhece fica registado e não é aplicado a nenhuma dívida.
func TestIntegrationG1WebhookExigeConfirmacaoAoVivoERepeticaoNaoDuplica(t *testing.T) {
	ctx := context.Background()
	corpoDe := func(id string) map[string]any {
		return map[string]any{"id": id, "responseStatus": map[string]any{"status": "Success", "code": float64(100)}}
	}

	// 1. O webhook diz Success, mas o provedor ainda diz Pending: não quita.
	t.Run("webhook sem confirmacao ao vivo", func(t *testing.T) {
		c := novoCenarioTroca(t)
		c.trocarPara(t, ProvedorAppyPay)
		cobranca, err := c.pagar("REF")
		if err != nil {
			t.Fatal(err)
		}
		owner := WebhookOwner{CredentialID: uuid.New(), ContextoTipo: ContextoAcademia, CodigoAcademia: c.academia}
		id := cobranca.Charge.ProviderChargeID
		if _, confirmado, err := c.service.AcceptWebhook(ctx, ProvedorAppyPay, "REF", id, owner, corpoDe(id)); err != nil || confirmado {
			t.Fatalf("webhook sem confirmação ao vivo: confirmado=%t err=%v", confirmado, err)
		}
		if c.estadoMensalidade(t) != EstadoPendente || c.eventosPaga(t) != 0 {
			t.Fatal("webhook sozinho não pode quitar a dívida")
		}
	})

	// 2 e 3. Com confirmação ao vivo quita uma vez; o mesmo evento repetido é
	// ignorado; cobrança desconhecida fica registada e não paga nenhuma dívida.
	t.Run("webhook com confirmacao ao vivo", func(t *testing.T) {
		c := novoCenarioTroca(t)
		c.trocarPara(t, ProvedorAppyPay)
		cobranca, err := c.pagar("REF")
		if err != nil {
			t.Fatal(err)
		}
		owner := WebhookOwner{CredentialID: uuid.New(), ContextoTipo: ContextoAcademia, CodigoAcademia: c.academia}
		id := cobranca.Charge.ProviderChargeID
		c.appy.status = "Success"
		if _, confirmado, err := c.service.AcceptWebhook(ctx, ProvedorAppyPay, "REF", id, owner, corpoDe(id)); err != nil || !confirmado {
			t.Fatalf("webhook com confirmação ao vivo: confirmado=%t err=%v", confirmado, err)
		}
		if c.estadoMensalidade(t) != EstadoPago || c.eventosPaga(t) != 1 {
			t.Fatalf("estado=%s eventos=%d", c.estadoMensalidade(t), c.eventosPaga(t))
		}
		if aceito, _, err := c.service.AcceptWebhook(ctx, ProvedorAppyPay, "REF", id, owner, corpoDe(id)); err != nil || aceito {
			t.Fatalf("evento repetido: aceito=%t err=%v", aceito, err)
		}
		if c.eventosPaga(t) != 1 {
			t.Fatalf("eventos 'paga' = %d", c.eventosPaga(t))
		}
		antes := c.eventosPaga(t)
		desconhecida := "provider-charge-que-nao-existe-" + uuid.NewString()
		aceito, confirmado, err := c.service.AcceptWebhook(ctx, ProvedorAppyPay, "REF", desconhecida, owner, corpoDe(desconhecida))
		if err != nil || !aceito || confirmado {
			t.Fatalf("webhook desconhecido: aceito=%t confirmado=%t err=%v", aceito, confirmado, err)
		}
		var registos int
		_ = c.service.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE event_type='WebhookProvedorRecebido' AND payload->>'cobranca'=$1`, desconhecida).Scan(&registos)
		if registos != 1 || c.eventosPaga(t) != antes {
			t.Fatalf("registos=%d eventos 'paga' %d→%d", registos, antes, c.eventosPaga(t))
		}
	})
}

// Garantia 2: o cliente não consegue definir o valor, e o valor cobrado fica
// congelado na cobrança mesmo que o preço mude depois.
func TestIntegrationG2ValorSaiDaConfiguracaoECongelaNaCobranca(t *testing.T) {
	// O pedido de pagamento não tem campo de valor: não há como o cliente o definir.
	tipo := reflect.TypeOf(MensalidadePagamentoInput{})
	for i := 0; i < tipo.NumField(); i++ {
		nome := strings.ToLower(strings.Split(tipo.Field(i).Tag.Get("json"), ",")[0])
		if strings.Contains(nome, "valor") || strings.Contains(nome, "amount") || strings.Contains(nome, "preco") {
			t.Fatalf("MensalidadePagamentoInput tem o campo monetário %q: o valor só pode vir do servidor", nome)
		}
	}
	var in MensalidadePagamentoInput
	if err := json.Unmarshal([]byte(`{"codigo_academia":"A","metodo_pagamento":"REF","valor":1,"amount":1,"preco":1}`), &in); err != nil {
		t.Fatal(err)
	}

	for _, provedor := range []string{ProvedorAppyPay, ProvedorPayPay} {
		t.Run(provedor, func(t *testing.T) {
			c := novoCenarioTroca(t) // configuração: 1500 por mês
			ctx := context.Background()
			c.trocarPara(t, provedor)
			cobranca, err := c.pagar("REF")
			if err != nil {
				t.Fatal(err)
			}
			valorNaCobranca := func() float64 {
				var v float64
				if err := c.service.client.DB().QueryRow(`SELECT (payload->>'amount')::numeric FROM financeiro_cobrancas WHERE id=$1`, cobranca.Charge.ID).Scan(&v); err != nil {
					t.Fatal(err)
				}
				return v
			}
			if v := valorNaCobranca(); v != 1500 {
				t.Fatalf("valor da cobrança = %v, queria 1500 (o da configuração)", v)
			}
			// A academia muda o preço depois de a cobrança existir.
			seedMensalidadeConfiguracao(t, c.service.client, c.academia, NivelFundamental, "6_ano_fundamental", nil, 2000, 7, time.Now().Add(-time.Hour))
			c.provedorPaga(t, provedor, cobranca.Charge.MerchantTransactionID)
			if r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, cobranca.Charge.ID.String(), "u", "academia", "ip"); err != nil || r.Status != "Success" {
				t.Fatalf("consulta: %+v %v", r, err)
			}
			if v := valorNaCobranca(); v != 1500 {
				t.Fatalf("o valor da cobrança mudou para %v: tem de ficar congelado em 1500", v)
			}
			if c.estadoMensalidade(t) != EstadoPago {
				t.Fatal("a cobrança congelada em 1500 quita o mês")
			}
		})
	}
}

// Garantia 2: um teste por combinação de nível (escola sem curso; escola com
// curso; superior): a cobrança sai com o valor configurado para aquele nível,
// ano e curso, e não com o de outro.
func TestIntegrationG2ValorPorNivelAnoECurso(t *testing.T) {
	casos := []struct {
		nome, nivelAcademia, nivelCfg, ano string
		comCurso                           bool
		valor                              float64
	}{
		{"fundamental", "fundamental", NivelFundamental, "6_ano_fundamental", false, 1500},
		{"medio com curso", "medio", NivelMedio, "1_ano_medio", true, 2750.5},
		{"superior com curso", "superior", NivelSuperior, "1_ano_superior", true, 19999.99},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			t.Setenv("APPYPAY_RESOURCE", "integration-resource")
			client := integrationClient(t)
			service := NewService(client)
			ctx := context.Background()
			academia := mensalidadeCodigo()
			estudante := "EST-NIV-" + uuid.NewString()[:8]
			seedMensalidadeAcademia(t, client, academia, "private", caso.nivelAcademia, "2025_2026")
			var curso *uuid.UUID
			if caso.comCurso {
				c := seedMensalidadeCurso(t, client, academia)
				if caso.nivelCfg == NivelSuperior { // o curso do helper nasce "medio"
					if _, err := client.DB().Exec(`UPDATE projection_cursos SET type='superior', anos_academicos='["1_ano_superior"]'::jsonb, modelo=NULL WHERE id=$1`, c); err != nil {
						t.Fatal(err)
					}
				}
				curso = &c
			}
			cursoID := any(nil)
			if curso != nil {
				cursoID = *curso
			}
			if _, err := client.DB().Exec(`INSERT INTO projection_turmas (id,codigo_turma,codigo_academia,nivel,curso_id,turno,estudantes,historico_estudantes_ano_letivo,status,created_at)
				VALUES ($1,$2,$3,$4,$5,'manha','[]'::jsonb,$6::jsonb,'ativo',CURRENT_TIMESTAMP)`,
				uuid.New(), "T-NIV-"+uuid.NewString()[:4], academia, caso.ano, cursoID, `{"2025_2026":["`+estudante+`"]}`); err != nil {
				t.Fatal(err)
			}
			// Outro ano/curso com valor diferente: não pode ser usado.
			seedMensalidadeConfiguracao(t, client, academia, caso.nivelCfg, caso.ano, curso, caso.valor, 7, time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC))
			seedMensalidadeConfiguracao(t, client, academia, caso.nivelCfg, "9_ano_fundamental", nil, 1, 7, time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC))
			if _, err := client.DB().Exec(`UPDATE financeiro_mensalidade_configuracoes SET metodos_pagamento='{GPO}' WHERE codigo_academia=$1`, academia); err != nil {
				t.Fatal(err)
			}
			configureIntegrationCredential(t, service, ContextoAcademia, academia)
			service.SetHTTPClient(&http.Client{Transport: &appyPayMockTransport{status: "Pending"}})

			pendentes, err := service.ListMensalidades(ctx, estudante, &academia)
			if err != nil || len(pendentes) == 0 {
				t.Fatalf("mensalidades: %v %v", pendentes, err)
			}
			if pendentes[0].Valor != caso.valor {
				t.Fatalf("valor da mensalidade = %v, queria %v", pendentes[0].Valor, caso.valor)
			}
			out, err := service.IniciarPagamentoMensalidades(ctx, MensalidadePagamentoInput{CodigoEstudante: estudante, CodigoAcademia: academia,
				Meses: []MensalidadeSelecaoMes{{AnoLetivo: pendentes[0].AnoLetivo, Mes: pendentes[0].Mes}}, MetodoPagamento: "GPO", Telefone: "923000000"}, estudante, "estudante", "ip")
			if err != nil {
				t.Fatal(err)
			}
			var v float64
			if err = client.DB().QueryRow(`SELECT (payload->>'amount')::numeric FROM financeiro_cobrancas WHERE id=$1`, out.Charge.ID).Scan(&v); err != nil || v != caso.valor {
				t.Fatalf("valor da cobrança = %v (%v), queria %v", v, err, caso.valor)
			}
		})
	}
}

// Garantia 3: pagar uma dívida já paga é recusado (mensalidade e serviço), em
// qualquer provedor.
func TestIntegrationG3DividaPagaERecusadaParaMensalidadeEServico(t *testing.T) {
	for _, provedor := range []string{ProvedorAppyPay, ProvedorPayPay} {
		t.Run(provedor, func(t *testing.T) {
			c := novoCenarioTroca(t)
			ctx := context.Background()
			c.trocarPara(t, provedor)
			cobranca, err := c.pagar("REF")
			if err != nil {
				t.Fatal(err)
			}
			c.provedorPaga(t, provedor, cobranca.Charge.MerchantTransactionID)
			if _, err = c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, cobranca.Charge.ID.String(), "u", "academia", "ip"); err != nil {
				t.Fatal(err)
			}
			if _, err = c.pagar("REF"); err == nil || !strings.Contains(err.Error(), "não está pendente") {
				t.Fatalf("pagar um mês já pago devia ser recusado: %v", err)
			}
			// Serviço: mês já pago (evento 'paga' da obrigação).
			solicitacao := uuid.NewString()
			if _, err = c.service.client.DB().Exec(`INSERT INTO financeiro_servico_extra_obrigacoes_eventos (event_id, solicitacao_id, tipo_lancamento, ano, mes, tipo) VALUES ($1,$2,'mensalidade',2026,3,'paga')`, uuid.New(), solicitacao); err != nil {
				t.Fatal(err)
			}
			if _, err = c.pagarServico("REF", solicitacao, 3); err == nil {
				t.Fatal("pagar um mês de serviço já pago devia ser recusado")
			}
			// Um mês diferente do mesmo serviço continua pagável.
			if _, err = c.pagarServico("REF", solicitacao, 4); err != nil {
				t.Fatalf("outro mês do serviço: %v", err)
			}
		})
	}
}

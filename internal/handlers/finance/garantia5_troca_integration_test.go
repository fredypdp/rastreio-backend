package finance

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Parte 8 / Garantia 5: cobrança pendente × pagamento em andamento.
//
//   - cobrança pendente (dívida sem pagamento) é SUBSTITUÍDA na troca de
//     provedor, qualquer que seja o provedor, e o estudante é avisado;
//   - pagamento em andamento nunca é substituído: a cobrança nova espera;
//   - pagamento tardio da referência substituída quita a dívida;
//   - duas cobranças pagas: a segunda é duplicidade.

func (c *cenarioTroca) trocarPara(t *testing.T, provedor string) {
	t.Helper()
	if _, err := c.service.DefinirProvedor(context.Background(), ContextoAcademia, c.academia, provedor, "u", "academia", "ip"); err != nil {
		t.Fatal(err)
	}
}

func (c *cenarioTroca) abertas(t *testing.T) []string {
	t.Helper()
	ids, err := c.service.idsAbertosMensalidade(context.Background(), c.estudante, c.academia, c.mes.AnoLetivo, c.mes.Mes)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func (c *cenarioTroca) estadoMensalidade(t *testing.T) string {
	t.Helper()
	estado, _, err := c.service.estadoObrigacao(context.Background(), c.estudante, c.academia, c.mes.AnoLetivo, c.mes.Mes)
	if err != nil {
		t.Fatal(err)
	}
	return estado
}

// AppyPay → PayPay: a referência da AppyPay não se fecha no provedor, mas a
// cobrança pendente é substituída e o estudante é avisado.
func TestIntegrationTrocaAppyPayParaPayPaySubstituiACobrancaPendenteEAvisa(t *testing.T) {
	for _, metodo := range []string{"REF", "GPO"} {
		t.Run(metodo, func(t *testing.T) {
			c := novoCenarioTroca(t)
			c.trocarPara(t, ProvedorAppyPay)
			antiga, err := c.pagar(metodo)
			if err != nil || antiga.Charge.Provedor != ProvedorAppyPay {
				t.Fatalf("cobrança AppyPay: %+v %v", antiga.Charge, err)
			}
			if antiga.Charge.AvisoSubstituicao != "" || len(antiga.Charge.Substituidas) != 0 {
				t.Fatal("a primeira cobrança não substitui nada")
			}
			c.trocarPara(t, ProvedorPayPay)
			nova, err := c.pagar(metodo)
			if err != nil {
				t.Fatalf("a cobrança pendente da AppyPay devia ser substituída: %v", err)
			}
			if nova.Charge.Provedor != ProvedorPayPay {
				t.Fatalf("a nova devia nascer no PayPay: %+v", nova.Charge)
			}
			// Aviso ao estudante: não pagar pela referência antiga.
			if len(nova.Charge.Substituidas) != 1 || nova.Charge.Substituidas[0].ID != antiga.Charge.ID.String() ||
				nova.Charge.Substituidas[0].Provedor != ProvedorAppyPay || !nova.Charge.Substituidas[0].ReferenciaPodePagar || nova.Charge.Substituidas[0].FechadaNoProvedor {
				t.Fatalf("cobranças substituídas = %+v", nova.Charge.Substituidas)
			}
			if !strings.Contains(nova.Charge.AvisoSubstituicao, "Não pague pela referência antiga") {
				t.Fatalf("aviso = %q", nova.Charge.AvisoSubstituicao)
			}
			// Cancelada só no Spuri (a AppyPay não fecha) e marcada como substituída.
			if estado := estadoDaCobranca(t, c.service, antiga.Charge.ID); estado != "cancelada" {
				t.Fatalf("a antiga ficou %s", estado)
			}
			row, _ := c.service.loadChargeByID(context.Background(), antiga.Charge.ID)
			if !cobrancaSubstituidaPagavel(row) || row.Payload["motivo"] != motivoSubstituicao {
				t.Fatalf("payload da substituída = %+v", row.Payload)
			}
			if n := len(c.servidor.chamadasDe("trade_close")); n != 0 {
				t.Fatalf("o PayPay não tem nada a fechar: %d chamadas", n)
			}
			if abertas := c.abertas(t); len(abertas) != 1 || abertas[0] != nova.Charge.ID.String() {
				t.Fatalf("abertas = %v", abertas)
			}
		})
	}
}

// PayPay → AppyPay: a cobrança pendente do PayPay é fechada lá e substituída;
// a referência antiga já não pode ser paga, e o aviso diz isso.
func TestIntegrationTrocaPayPayParaAppyPaySubstituiEAvisaQueAAntigaJaNaoPaga(t *testing.T) {
	c := novoCenarioTroca(t)
	antiga, err := c.pagar("REF")
	if err != nil || antiga.Charge.Provedor != ProvedorPayPay {
		t.Fatalf("cobrança PayPay: %+v %v", antiga.Charge, err)
	}
	c.trocarPara(t, ProvedorAppyPay)
	nova, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	if len(nova.Charge.Substituidas) != 1 || !nova.Charge.Substituidas[0].FechadaNoProvedor || nova.Charge.Substituidas[0].ReferenciaPodePagar {
		t.Fatalf("substituídas = %+v", nova.Charge.Substituidas)
	}
	if !strings.Contains(nova.Charge.AvisoSubstituicao, "já não pode ser paga") {
		t.Fatalf("aviso = %q", nova.Charge.AvisoSubstituicao)
	}
	if n := len(c.servidor.chamadasDe("trade_close")); n != 1 {
		t.Fatalf("trade_close = %d, queria 1", n)
	}
	row, _ := c.service.loadChargeByID(context.Background(), antiga.Charge.ID)
	if cobrancaSubstituidaPagavel(row) || !cobrancaSubstituida(row.Payload) {
		t.Fatalf("a antiga foi fechada no provedor: %+v", row.Payload)
	}
}

// Pagamento em andamento (o provedor já confirmou, o Spuri ainda não aplicou):
// nada é substituído e a cobrança nova é recusada.
func TestIntegrationTrocaComPagamentoEmAndamentoRecusaACobrancaNova(t *testing.T) {
	c := novoCenarioTroca(t)
	c.trocarPara(t, ProvedorAppyPay)
	antiga, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	c.appy.status = "Success" // o estudante pagou; o Spuri ainda não sabe
	c.trocarPara(t, ProvedorPayPay)
	_, err = c.pagar("REF")
	if !errors.Is(err, ErrPagamentoEmAndamento) || !errors.Is(err, ErrPagamentoExistente) {
		t.Fatalf("esperava ErrPagamentoEmAndamento, veio %v", err)
	}
	if !strings.Contains(err.Error(), "pagamento em andamento") {
		t.Fatalf("mensagem = %q", err.Error())
	}
	if len(c.servidor.chamadasDe("instant_trade")) != 0 {
		t.Fatal("nenhuma cobrança nova devia ter chegado ao PayPay")
	}
	// O pagamento descoberto foi reconciliado: a dívida está paga e a antiga NÃO foi cancelada.
	if estado := estadoDaCobranca(t, c.service, antiga.Charge.ID); estado == "cancelada" {
		t.Fatal("uma cobrança com pagamento em andamento nunca é substituída")
	}
	if c.estadoMensalidade(t) != EstadoPago {
		t.Fatalf("a mensalidade devia ficar paga: %s", c.estadoMensalidade(t))
	}
}

// Pagamento tardio: o estudante paga a referência antiga depois de ela ter sido
// substituída. A dívida é quitada e a cobrança nova, ainda aberta, é cancelada.
func TestIntegrationPagamentoTardioDaReferenciaSubstituidaQuitaADivida(t *testing.T) {
	c := novoCenarioTroca(t)
	ctx := context.Background()
	c.trocarPara(t, ProvedorAppyPay)
	antiga, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	c.trocarPara(t, ProvedorPayPay)
	nova, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	if c.estadoMensalidade(t) != EstadoPendente {
		t.Fatal("antes do pagamento a mensalidade está pendente")
	}
	c.appy.status = "Success"
	r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, antiga.Charge.ID.String(), "u", "academia", "ip")
	if err != nil || r.Status != "Success" {
		t.Fatalf("consulta da antiga: %+v %v", r, err)
	}
	if c.estadoMensalidade(t) != EstadoPago {
		t.Fatalf("o pagamento tardio devia quitar a mensalidade: %s", c.estadoMensalidade(t))
	}
	row, _ := c.service.loadChargeByID(ctx, antiga.Charge.ID)
	if row.Status != "Success" || row.Payload["pago_apos_substituicao"] != true {
		t.Fatalf("a substituída devia ficar paga: %+v", row.Payload)
	}
	// A nova (ainda aberta) foi cancelada e fechada no PayPay.
	if estado := estadoDaCobranca(t, c.service, nova.Charge.ID); estado != "cancelada" {
		t.Fatalf("a nova devia ser cancelada: %s", estado)
	}
	if n := len(c.servidor.chamadasDe("trade_close")); n != 1 {
		t.Fatalf("trade_close = %d, queria 1", n)
	}
	if abertas := c.abertas(t); len(abertas) != 0 {
		t.Fatalf("já não há cobrança aberta: %v", abertas)
	}
	var pagas int
	_ = c.service.client.DB().QueryRow(`SELECT COUNT(*) FROM financeiro_mensalidade_obrigacoes_eventos WHERE codigo_estudante=$1 AND codigo_academia=$2 AND tipo='paga'`, c.estudante, c.academia).Scan(&pagas)
	if pagas != 1 {
		t.Fatalf("eventos 'paga' = %d, queria 1", pagas)
	}
}

// Webhook da AppyPay a chegar à referência substituída: mesmo resultado.
func TestIntegrationWebhookTardioDaReferenciaSubstituidaQuitaADivida(t *testing.T) {
	c := novoCenarioTroca(t)
	ctx := context.Background()
	c.trocarPara(t, ProvedorAppyPay)
	antiga, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	c.trocarPara(t, ProvedorPayPay)
	nova, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	c.appy.status = "Success"
	aceito, confirmado, err := c.service.AcceptWebhook(ctx, ProvedorAppyPay, "REF", antiga.Charge.ProviderChargeID, WebhookOwner{CredentialID: uuid.New(), ContextoTipo: ContextoAcademia, CodigoAcademia: c.academia},
		map[string]any{"id": antiga.Charge.ProviderChargeID, "responseStatus": map[string]any{"status": "Success", "code": float64(100)}})
	if err != nil || !aceito || !confirmado {
		t.Fatalf("webhook = aceito %t confirmado %t err %v", aceito, confirmado, err)
	}
	if c.estadoMensalidade(t) != EstadoPago {
		t.Fatalf("mensalidade = %s", c.estadoMensalidade(t))
	}
	if estado := estadoDaCobranca(t, c.service, nova.Charge.ID); estado != "cancelada" {
		t.Fatalf("a nova devia ser cancelada: %s", estado)
	}
}

// A nova já foi paga e só depois chega o pagamento da antiga: a antiga é
// duplicidade e não abate nenhuma outra dívida.
func TestIntegrationPagamentoTardioDaSubstituidaDepoisDaNovaPagaEDuplicidade(t *testing.T) {
	c := novoCenarioTroca(t)
	ctx := context.Background()
	c.trocarPara(t, ProvedorAppyPay)
	antiga, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	c.trocarPara(t, ProvedorPayPay)
	nova, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	c.servidor.definirEstado(nova.Charge.MerchantTransactionID, "TRADE_FINISHED")
	if r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, nova.Charge.ID.String(), "u", "academia", "ip"); err != nil || r.Status != "Success" {
		t.Fatalf("nova: %+v %v", r, err)
	}
	c.appy.status = "Success"
	if r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, antiga.Charge.ID.String(), "u", "academia", "ip"); err != nil || r.Status != "Success" {
		t.Fatalf("antiga: %+v %v", r, err)
	}
	row, _ := c.service.loadChargeByID(ctx, antiga.Charge.ID)
	if dup, _ := row.Payload["pago_em_duplicidade"].(bool); !dup {
		t.Fatalf("a antiga devia ficar em duplicidade: %+v", row.Payload)
	}
	var pagas int
	_ = c.service.client.DB().QueryRow(`SELECT COUNT(*) FROM financeiro_mensalidade_obrigacoes_eventos WHERE codigo_estudante=$1 AND codigo_academia=$2 AND tipo='paga'`, c.estudante, c.academia).Scan(&pagas)
	if pagas != 1 {
		t.Fatalf("eventos 'paga' = %d, queria 1", pagas)
	}
}

// Cobrança cancelada por outro motivo (não substituída) continua a gerar
// conflito para análise manual: o pagamento tardio não é aplicado.
func TestIntegrationPagamentoTardioDeCobrancaCanceladaManualmenteContinuaConflito(t *testing.T) {
	c := novoCenarioTroca(t)
	ctx := context.Background()
	c.trocarPara(t, ProvedorAppyPay)
	antiga, err := c.pagar("REF")
	if err != nil {
		t.Fatal(err)
	}
	row, _ := c.service.loadChargeByID(ctx, antiga.Charge.ID)
	if _, err = c.service.cancelarCobranca(ctx, row, "cancelada pela academia", "u", "academia", "ip"); err != nil {
		t.Fatal(err)
	}
	c.appy.status = "Success"
	if _, err = c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, antiga.Charge.ID.String(), "u", "academia", "ip"); err != nil {
		t.Fatal(err)
	}
	if c.estadoMensalidade(t) != EstadoPendente {
		t.Fatalf("pagamento em cobrança cancelada manualmente não quita a dívida: %s", c.estadoMensalidade(t))
	}
	var conflitos int
	_ = c.service.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id=$1 AND event_type='CobrancaConflitoPosCancelamento'`, antiga.Charge.ID).Scan(&conflitos)
	if conflitos != 1 {
		t.Fatalf("conflitos = %d, queria 1", conflitos)
	}
}

// A regra única: pagamentoEmAndamento decide, para todos os chamadores
// (cancelar, anular, reativar, meses removidos, troca de provedor).
func TestIntegrationPagamentoEmAndamentoRegraUnica(t *testing.T) {
	for _, provedor := range []string{ProvedorAppyPay, ProvedorPayPay} {
		t.Run(provedor, func(t *testing.T) {
			c := novoCenarioTroca(t)
			ctx := context.Background()
			c.trocarPara(t, provedor)
			cobranca, err := c.pagar("REF")
			if err != nil {
				t.Fatal(err)
			}
			row, _ := c.service.loadChargeByID(ctx, cobranca.Charge.ID)

			// Cobrança pendente (dívida sem pagamento): nada a proteger.
			if andamento, err := c.service.pagamentoEmAndamento(ctx, row, "u", "academia", "ip"); err != nil || andamento {
				t.Fatalf("cobrança pendente: andamento=%t err=%v", andamento, err)
			}
			if err := c.service.garantirCobrancasSemPagamento(ctx, []string{row.ID.String()}, "u", "academia", "ip"); err != nil {
				t.Fatalf("garantir em cobrança pendente: %v", err)
			}

			// O provedor confirma o pagamento e o Spuri ainda não sabe.
			if provedor == ProvedorAppyPay {
				c.appy.status = "Success"
			} else {
				c.servidor.definirEstado(row.Merchant, "TRADE_FINISHED")
			}
			err = c.service.garantirCobrancasSemPagamento(ctx, []string{row.ID.String()}, "u", "academia", "ip")
			if !errors.Is(err, ErrPagamentoExistente) {
				t.Fatalf("pagamento em andamento tem de bloquear: %v", err)
			}
			// E o pagamento descoberto foi reconciliado: dívida paga.
			if c.estadoMensalidade(t) != EstadoPago {
				t.Fatalf("a mensalidade devia ficar paga: %s", c.estadoMensalidade(t))
			}
		})
	}
}

func (c *cenarioTroca) pagarServico(metodo, solicitacao string, mes int) (QRCodeResult, error) {
	return c.service.IniciarPagamentoServicoExtraObrigacao(context.Background(),
		ServicoExtraObrigacaoPagamentoInput{SolicitacaoID: solicitacao, TipoLancamento: "mensalidade", Ano: 2026, Mes: mes, MetodoPagamento: metodo, Telefone: "923456789"},
		c.academia, 5000, []string{"REF", "GPO"}, "ip")
}

// Serviço extra (transporte, atividade): a mesma regra da propina, nos dois
// sentidos da troca, e o pagamento tardio da referência substituída.
func TestIntegrationTrocaServicoExtraSubstituiEAvisaEPagamentoTardioCancelaANova(t *testing.T) {
	c := novoCenarioTroca(t)
	ctx := context.Background()
	solicitacao := uuid.NewString()

	// AppyPay → PayPay.
	c.trocarPara(t, ProvedorAppyPay)
	antiga, err := c.pagarServico("REF", solicitacao, 3)
	if err != nil || antiga.Provedor != ProvedorAppyPay {
		t.Fatalf("cobrança AppyPay: %+v %v", antiga.ChargeResult, err)
	}
	c.trocarPara(t, ProvedorPayPay)
	nova, err := c.pagarServico("REF", solicitacao, 3)
	if err != nil {
		t.Fatalf("a cobrança pendente da AppyPay devia ser substituída: %v", err)
	}
	if nova.Provedor != ProvedorPayPay || len(nova.Substituidas) != 1 || !nova.Substituidas[0].ReferenciaPodePagar ||
		!strings.Contains(nova.AvisoSubstituicao, "Não pague pela referência antiga") {
		t.Fatalf("substituição/aviso: %+v", nova.ChargeResult)
	}
	if estado := estadoDaCobranca(t, c.service, antiga.ID); estado != "cancelada" {
		t.Fatalf("a antiga ficou %s", estado)
	}
	// Outro mês do mesmo serviço não é tocado: a dívida é por (serviço, mês).
	if _, err = c.pagarServico("REF", solicitacao, 4); err != nil {
		t.Fatalf("outro mês do mesmo serviço: %v", err)
	}

	// Pagamento tardio da referência antiga: quita e cancela a nova.
	c.appy.status = "Success"
	if r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, antiga.ID.String(), "u", "academia", "ip"); err != nil || r.Status != "Success" {
		t.Fatalf("consulta da antiga: %+v %v", r, err)
	}
	if estado := estadoDaCobranca(t, c.service, nova.ID); estado != "cancelada" {
		t.Fatalf("a nova devia ser cancelada: %s", estado)
	}

	// Pagamento em andamento no PayPay: troca para a AppyPay é recusada.
	outra := uuid.NewString()
	c.appy.status = "Pending"
	c.trocarPara(t, ProvedorPayPay)
	pp, err := c.pagarServico("REF", outra, 5)
	if err != nil {
		t.Fatal(err)
	}
	c.servidor.definirEstado(pp.MerchantTransactionID, "TRADE_FINISHED")
	c.trocarPara(t, ProvedorAppyPay)
	if _, err = c.pagarServico("REF", outra, 5); !errors.Is(err, ErrPagamentoEmAndamento) {
		t.Fatalf("pagamento em andamento no PayPay: %v", err)
	}
}

// A regra vale para TODOS os provedores, nos dois sentidos. PayPay → AppyPay:
// a antiga (PayPay, fechada lá) é paga numa corrida; a dívida é quitada e a
// nova (AppyPay, que não se fecha) é cancelada no Spuri mas continua
// substituída: se for paga depois, é duplicidade (a academia devolve o valor),
// não um conflito sem dono.
func TestIntegrationPagamentoTardioPayPayParaAppyPayENovaPagaDepoisEDuplicidade(t *testing.T) {
	c := novoCenarioTroca(t)
	ctx := context.Background()
	antiga, err := c.pagar("REF") // PayPay
	if err != nil || antiga.Charge.Provedor != ProvedorPayPay {
		t.Fatalf("antiga: %+v %v", antiga.Charge, err)
	}
	c.trocarPara(t, ProvedorAppyPay)
	nova, err := c.pagar("REF")
	if err != nil || nova.Charge.Provedor != ProvedorAppyPay {
		t.Fatalf("nova: %+v %v", nova.Charge, err)
	}
	// A antiga foi fechada no PayPay, mas o pagador pagou na corrida.
	c.servidor.definirEstado(antiga.Charge.MerchantTransactionID, "TRADE_FINISHED")
	if r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, antiga.Charge.ID.String(), "u", "academia", "ip"); err != nil || r.Status != "Success" {
		t.Fatalf("antiga paga na corrida: %+v %v", r, err)
	}
	if c.estadoMensalidade(t) != EstadoPago {
		t.Fatalf("a dívida devia ficar paga: %s", c.estadoMensalidade(t))
	}
	rowNova, _ := c.service.loadChargeByID(ctx, nova.Charge.ID)
	if rowNova.Status != "cancelada" || !cobrancaSubstituidaPagavel(rowNova) {
		t.Fatalf("a nova devia ficar cancelada e substituída (referência ainda paga na AppyPay): %s %+v", rowNova.Status, rowNova.Payload)
	}
	// O estudante paga mesmo assim a referência da AppyPay.
	c.appy.status = "Success"
	if r, err := c.service.ConsultCharge(ctx, ContextoAcademia, c.academia, nova.Charge.ID.String(), "u", "academia", "ip"); err != nil || r.Status != "Success" {
		t.Fatalf("nova paga depois: %+v %v", r, err)
	}
	rowNova, _ = c.service.loadChargeByID(ctx, nova.Charge.ID)
	if dup, _ := rowNova.Payload["pago_em_duplicidade"].(bool); !dup {
		t.Fatalf("o segundo pagamento devia ficar em duplicidade: %+v", rowNova.Payload)
	}
	var pagas int
	_ = c.service.client.DB().QueryRow(`SELECT COUNT(*) FROM financeiro_mensalidade_obrigacoes_eventos WHERE codigo_estudante=$1 AND codigo_academia=$2 AND tipo='paga'`, c.estudante, c.academia).Scan(&pagas)
	if pagas != 1 {
		t.Fatalf("eventos 'paga' = %d, queria 1", pagas)
	}
	var conflitos int
	_ = c.service.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id=$1 AND event_type='CobrancaConflitoPosCancelamento'`, nova.Charge.ID).Scan(&conflitos)
	if conflitos != 0 {
		t.Fatalf("não devia haver conflito, só duplicidade: %d", conflitos)
	}
}

// Meses removidos do prazo de um serviço (Parte 7) usam a mesma regra única:
// a cobrança pendente do mês removido é cancelada; a que tem pagamento em
// andamento nunca é tocada. Vale para os dois provedores.
func TestIntegrationMesesRemovidosSoCancelamCobrancaPendente(t *testing.T) {
	for _, provedor := range []string{ProvedorAppyPay, ProvedorPayPay} {
		t.Run(provedor, func(t *testing.T) {
			c := novoCenarioTroca(t)
			ctx := context.Background()
			c.trocarPara(t, provedor)
			solicitacao := uuid.NewString()

			// Mês 4: cobrança pendente (sem pagamento) → é cancelada.
			pendente, err := c.pagarServico("REF", solicitacao, 4)
			if err != nil {
				t.Fatal(err)
			}
			n, err := c.service.CancelarCobrancasServicoMesesRemovidos(ctx, []string{solicitacao}, []int{4}, "u", "academia", "ip")
			if err != nil || n != 1 {
				t.Fatalf("mês removido com cobrança pendente: n=%d err=%v", n, err)
			}
			if estado := estadoDaCobranca(t, c.service, pendente.ID); estado != "cancelada" {
				t.Fatalf("a cobrança pendente devia ser cancelada: %s", estado)
			}

			// Mês 3: o provedor já confirmou o pagamento (ainda não aplicado) → não se toca.
			emAndamento, err := c.pagarServico("REF", solicitacao, 3)
			if err != nil {
				t.Fatal(err)
			}
			c.provedorPaga(t, provedor, emAndamento.MerchantTransactionID)
			n, err = c.service.CancelarCobrancasServicoMesesRemovidos(ctx, []string{solicitacao}, []int{3}, "u", "academia", "ip")
			if err != nil || n != 0 {
				t.Fatalf("mês removido com pagamento em andamento: n=%d err=%v", n, err)
			}
			if estado := estadoDaCobranca(t, c.service, emAndamento.ID); estado == "cancelada" {
				t.Fatal("uma cobrança com pagamento em andamento nunca é cancelada")
			}
		})
	}
}

// Webhook assinado do PayPay chegando a uma cobrança substituída (o pagador
// pagou na corrida, antes de o PayPay a fechar): mesmo resultado da consulta.
// PayPay → AppyPay: a antiga é do PayPay, a nova da AppyPay.
func TestIntegrationWebhookPayPayDaReferenciaSubstituidaQuitaADividaERepeticaoNaoDuplica(t *testing.T) {
	c := novoCenarioTroca(t)
	_, plataforma, _ := paypayChaves(t)
	antiga, err := c.pagar("REF") // PayPay
	if err != nil || antiga.Charge.Provedor != ProvedorPayPay {
		t.Fatalf("antiga: %+v %v", antiga.Charge, err)
	}
	c.trocarPara(t, ProvedorAppyPay)
	nova, err := c.pagar("REF")
	if err != nil || nova.Charge.Provedor != ProvedorAppyPay {
		t.Fatalf("nova: %+v %v", nova.Charge, err)
	}
	c.servidor.definirEstado(antiga.Charge.MerchantTransactionID, "TRADE_FINISHED")
	aviso := paypayNotificacao(t, plataforma, camposNotificacao(antiga.Charge.MerchantTransactionID, "TRADE_FINISHED", "N-"+uuid.NewString()[:8]))
	aceito, confirmado, err := enviarNotificacaoPayPay(t, c.service, aviso)
	if err != nil || !aceito || !confirmado {
		t.Fatalf("webhook: aceito=%t confirmado=%t err=%v", aceito, confirmado, err)
	}
	if c.estadoMensalidade(t) != EstadoPago || c.eventosPaga(t) != 1 {
		t.Fatalf("estado=%s eventos 'paga'=%d", c.estadoMensalidade(t), c.eventosPaga(t))
	}
	if estado := estadoDaCobranca(t, c.service, nova.Charge.ID); estado != "cancelada" {
		t.Fatalf("a nova (AppyPay) devia ser cancelada: %s", estado)
	}
	// A mesma notificação outra vez: ignorada, nada duplica.
	if aceito, _, err := enviarNotificacaoPayPay(t, c.service, aviso); err != nil || aceito {
		t.Fatalf("repetida: aceito=%t err=%v", aceito, err)
	}
	if c.eventosPaga(t) != 1 {
		t.Fatalf("eventos 'paga' = %d", c.eventosPaga(t))
	}
}

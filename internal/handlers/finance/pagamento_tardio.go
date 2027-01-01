package finance

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Pagamento tardio de uma cobrança substituída (Parte 8, Garantia 5).
//
// A troca de provedor cancela, no Spuri, a cobrança pendente do provedor
// anterior. A AppyPay não sabe fechar uma referência: ela continua válida no
// banco e o estudante pode pagá-la depois de a cobrança nova existir. Esse
// pagamento é da MESMA dívida, então é aplicado a ela (em vez de ficar só como
// conflito para análise manual):
//
//   - a cobrança substituída passa a Success (dinheiro recebido) e os efeitos de
//     sempre correm (mensalidade paga, serviço extra pago, etc.);
//   - a cobrança nova, se ainda aberta, é cancelada: a dívida está quitada;
//   - se a cobrança nova já tinha sido paga, a deteção de duplicidade da Parte 6
//     marca a segunda como "pago em duplicidade" e ela não é aplicada a nada.
//
// Continuam a ser conflito (CobrancaConflitoPosCancelamento, análise manual):
// pagamento de valor diferente do cobrado, dívida anulada pela academia e
// cobranças canceladas por outro motivo que não a substituição.

const motivoDividaQuitadaPorSubstituida = "dívida quitada pelo pagamento da referência anterior"

// pagamentoTardioAplicavel decide se um Success chegado a uma cobrança
// cancelada deve ser aplicado à dívida.
func (s *Service) pagamentoTardioAplicavel(ctx context.Context, row chargeRow, valorProvedor *float64) bool {
	if !strings.EqualFold(row.Status, "cancelada") || !cobrancaSubstituida(row.Payload) {
		return false
	}
	if divergenciaDeValor(row.Payload, valorProvedor) != nil {
		return false
	}
	return !s.dividaAnulada(ctx, row.Payload)
}

// marcarPagamentoTardio prepara o payload da cobrança substituída para Success.
func marcarPagamentoTardio(payload map[string]any) {
	payload["status"] = "Success"
	payload["pago_apos_substituicao"] = true
	payload["pago_apos_substituicao_em"] = time.Now().UTC().Format(time.RFC3339)
	delete(payload, "provider_status")
	limparDivergencia(payload)
}

// dividaAnulada é true quando a academia anulou o lançamento a que a cobrança
// se refere: um pagamento tardio não o reativa.
func (s *Service) dividaAnulada(ctx context.Context, payload map[string]any) bool {
	if inscricao, _ := payload["codigo_inscricao_servico"].(string); strings.TrimSpace(inscricao) != "" {
		tipo, _ := payload["tipo_lancamento_servico_extra"].(string)
		if tipo == "taxa_inscricao" || tipo == "" {
			return false
		}
		estado, err := s.estadoObrigacaoServicoExtra(ctx, inscricao, tipo, numeroDoPayload(payload["ano_referencia"]), numeroDoPayload(payload["mes_referencia"]))
		return err == nil && estado == EstadoAnulado
	}
	estudante, _ := payload["codigo_estudante"].(string)
	academia, _ := payload["codigo_academia"].(string)
	for _, m := range mensalidadesDoPayload(payload) {
		estado, _, err := s.estadoObrigacao(ctx, estudante, academia, m.AnoLetivo, m.Mes)
		if err == nil && estado == EstadoAnulado {
			return true
		}
	}
	return false
}

// concluirPagamentoTardio roda depois de gravar o Success da cobrança
// substituída: cancela as outras cobranças abertas da mesma dívida. Se alguma
// delas tem pagamento em andamento, a regra única reconcilia-a e a deteção de
// duplicidade decide qual das duas quita.
func (s *Service) concluirPagamentoTardio(ctx context.Context, id string, actorID, actorType, ip string) {
	row, err := s.loadCharge(ctx, id)
	if err != nil {
		return
	}
	if dup, _ := row.Payload["pago_em_duplicidade"].(bool); dup {
		return // a dívida já estava quitada por outra cobrança
	}
	outras, err := s.cobrancasAbertasDaMesmaDivida(ctx, row)
	if err != nil {
		return
	}
	for _, otherID := range outras {
		if otherID == row.ID.String() {
			continue
		}
		other, err := s.loadCharge(ctx, otherID)
		if err != nil {
			continue
		}
		// A cobrança nova também é marcada como substituída, para QUALQUER
		// provedor: se o provedor dela não sabe fechar (AppyPay) e o pagador
		// a pagar depois, o pagamento entra pelo mesmo caminho e a deteção de
		// duplicidade o marca "pago em duplicidade" (a academia devolve o
		// valor), em vez de cair num conflito sem dono.
		fechavel := s.provedorPermiteFechar(other.Provedor)
		marcas := map[string]any{
			"substituida":              true,
			"substituida_em":           time.Now().UTC().Format(time.RFC3339),
			"referencia_pode_ser_paga": !fechavel,
		}
		if _, err = s.cancelarCobrancaComMarcas(ctx, other, motivoDividaQuitadaPorSubstituida, marcas, actorID, actorType, ip); err != nil && !errors.Is(err, ErrPagamentoExistente) {
			continue // melhor esforço: a duplicidade cobre o caso de ela vir a ser paga
		}
	}
}

// cobrancasAbertasDaMesmaDivida devolve as cobranças abertas (sem pagamento)
// de todas as dívidas que a cobrança row quita.
func (s *Service) cobrancasAbertasDaMesmaDivida(ctx context.Context, row chargeRow) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	add := func(ids []string, err error) error {
		if err != nil {
			return err
		}
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
		return nil
	}
	if inscricao, _ := row.Payload["codigo_inscricao_servico"].(string); strings.TrimSpace(inscricao) != "" {
		tipo, _ := row.Payload["tipo_lancamento_servico_extra"].(string)
		if tipo == "taxa_inscricao" {
			return out, add(s.idsAbertosTaxaInscricao(ctx, inscricao))
		}
		err := add(s.idsAbertosServicoExtraObrigacao(ctx, inscricao, tipo, numeroDoPayload(row.Payload["ano_referencia"]), numeroDoPayload(row.Payload["mes_referencia"])))
		return out, err
	}
	estudante, _ := row.Payload["codigo_estudante"].(string)
	for _, m := range mensalidadesDoPayload(row.Payload) {
		if err := add(s.idsAbertosMensalidade(ctx, estudante, row.Academia, m.AnoLetivo, m.Mes)); err != nil {
			return nil, err
		}
	}
	return out, nil
}

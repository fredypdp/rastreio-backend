package finance

import (
	"context"
	"fmt"
	"strings"
)

// Vocabulário (Parte 8, Garantia 5). Duas coisas diferentes, dois nomes:
//
//   - cobrança pendente: a dívida ainda NÃO foi paga. Nada a proteger; a
//     cobrança pode ser cancelada ou substituída por outra (troca de provedor).
//   - pagamento em andamento: o pagador já pagou (ou o provedor já confirmou)
//     e a confirmação ainda não foi aplicada à dívida. Isto SIM é protegido:
//     nenhuma cobrança é cancelada, anulada, reativada ou substituída por cima
//     de um pagamento em andamento.
//
// pagamentoEmAndamento é a ÚNICA regra que decide a segunda situação. É usada
// por cancelar, anular, reativar, remover meses de serviço e troca de provedor.

// ErrPagamentoEmAndamento é devolvido quando uma cobrança nova (ou a troca de
// provedor) esbarra num pagamento em andamento. Também satisfaz
// errors.Is(err, ErrPagamentoExistente), para os efeitos de confirmação que os
// handlers já executam nesse caso.
var ErrPagamentoEmAndamento error = erroPagamentoEmAndamento{}

type erroPagamentoEmAndamento struct{}

func (erroPagamentoEmAndamento) Error() string {
	return "há um pagamento em andamento para esta dívida; aguarde a confirmação antes de gerar outra referência"
}

func (erroPagamentoEmAndamento) Is(alvo error) bool { return alvo == ErrPagamentoExistente }

// pagamentoEmAndamento devolve true quando a cobrança já tem pagamento: sinal
// local (Success, pagamento externo, Success observado depois de um
// cancelamento) ou Success ao vivo no provedor que a emitiu. Quando descobre o
// pagamento, reconcilia os efeitos (mensalidade e serviço extra) antes de
// devolver. Cobrança terminal sem pagamento: false. Falha de comunicação com o
// provedor bloqueia: sem consulta não se sabe se o pagador já pagou.
func (s *Service) pagamentoEmAndamento(ctx context.Context, row chargeRow, actorID, actorType, ip string) (bool, error) {
	if payloadIndicaPagamento(row.Payload) {
		s.reconciliarPagamentoDescoberto(ctx, row.ID, actorID, actorType, ip)
		return true, nil
	}
	if isTerminalChargeStatus(row.Status) && !cobrancaSubstituidaPagavel(row) {
		return false, nil
	}
	live, verificada, err := s.statusAoVivoSeDisponivel(ctx, row)
	if err != nil {
		return false, err
	}
	if verificada && isSuccessfulChargeStatus(live) {
		if _, err = s.consultCharge(ctx, row, actorID, actorType, ip); err != nil {
			return false, err
		}
		s.reconciliarPagamentoDescoberto(ctx, row.ID, actorID, actorType, ip)
		return true, nil
	}
	return false, nil
}

// ---- Cobrança substituída ---------------------------------------------------

// Uma cobrança substituída (troca de provedor) foi cancelada no Spuri para dar
// lugar a uma nova. Se o provedor que a emitiu não sabe fechá-la (AppyPay), a
// referência continua válida no banco: um pagamento tardio é um pagamento da
// MESMA dívida e é aplicado a ela (ver pagamento_tardio.go).

// cobrancaSubstituida é true para uma cobrança cancelada por substituição.
func cobrancaSubstituida(payload map[string]any) bool {
	v, _ := payload["substituida"].(bool)
	return v
}

// cobrancaSubstituidaPagavel é true para uma cobrança substituída cuja
// referência ainda pode ser paga no provedor (não pôde ser fechada lá).
func cobrancaSubstituidaPagavel(row chargeRow) bool {
	if !strings.EqualFold(row.Status, "cancelada") || !cobrancaSubstituida(row.Payload) {
		return false
	}
	v, _ := row.Payload["referencia_pode_ser_paga"].(bool)
	return v
}

// CobrancaSubstituida descreve a referência anterior que a cobrança nova
// substituiu. Vai na resposta da geração para o pagador ser avisado.
type CobrancaSubstituida struct {
	ID                    string `json:"id"`
	Provedor              string `json:"provedor"`
	Metodo                string `json:"metodo,omitempty"`
	MerchantTransactionID string `json:"merchant_transaction_id,omitempty"`
	FechadaNoProvedor     bool   `json:"fechada_no_provedor"`
	ReferenciaPodePagar   bool   `json:"referencia_pode_ser_paga"`
}

// avisoSubstituicao é o texto que o pagador vê quando uma nova referência
// substitui outra: não pagar pela antiga.
func avisoSubstituicao(substituidas []CobrancaSubstituida) string {
	if len(substituidas) == 0 {
		return ""
	}
	pagaveis := 0
	for _, c := range substituidas {
		if c.ReferenciaPodePagar {
			pagaveis++
		}
	}
	if pagaveis == 0 {
		return "A referência anterior foi substituída por esta e já não pode ser paga. Use apenas a nova referência."
	}
	if pagaveis == 1 {
		return "Esta nova referência substitui a anterior. Não pague pela referência antiga: use apenas a nova. Se já pagou pela antiga, aguarde a confirmação; o pagamento será reconhecido e não precisa pagar de novo."
	}
	return fmt.Sprintf("Esta nova referência substitui %d referências anteriores. Não pague por nenhuma das antigas: use apenas a nova. Se já pagou por alguma, aguarde a confirmação; o pagamento será reconhecido e não precisa pagar de novo.", pagaveis)
}

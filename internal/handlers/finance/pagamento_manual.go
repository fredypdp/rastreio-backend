package finance

import (
	"context"
	"errors"
	"time"

	"spuri/internal/domain/aggregates"
)

// Pagamento manual (Parte 11): toda cobrança pode ser marcada como paga fora do
// sistema, nas duas direções (estudante → academia e academia → Spuri). Este
// arquivo reúne o que as duas direções têm em comum: os dados da marcação e a
// sua validação. Os efeitos (mensalidade paga, módulo ativado) correm pelo
// mesmo gancho idempotente de um pagamento confirmado pelo provedor.

const (
	// OrigemManual identifica, no payload da cobrança, o pagamento marcado à mão.
	OrigemManual = "manual"
)

// ErrCobrancaNaoMarcavel: a cobrança não está em aberto (cancelada ou anulada).
var ErrCobrancaNaoMarcavel = errors.New("só cobranças em aberto (pendentes, expiradas ou que falharam) podem ser marcadas como pagas manualmente")

// luanda é o fuso das datas do plano (UTC+1, sem horário de verão). Não usa
// time.LoadLocation para não depender do banco de fusos da imagem.
var luanda = time.FixedZone("WAT", 3600)

// marcarPagamentoManual grava no payload os sinais de pagamento fora do
// sistema. Mantém as chaves históricas (pagamento_externo*) e acrescenta as da
// Parte 11. Nunca grava dados secretos.
func marcarPagamentoManual(payload map[string]any, d DadosPagamentoManual, actorID string, agora time.Time) {
	payload["pagamento_externo"] = true
	payload["pagamento_externo_em"] = agora.UTC().Format(time.RFC3339)
	payload["pagamento_externo_por"] = actorID
	payload["pagamento_externo_observacao"] = d.Motivo
	payload["pagamento_manual_motivo"] = d.Motivo
	payload["pagamento_manual_data"] = d.DataPagamento
	payload["origem_pagamento"] = OrigemManual
	if d.ReferenciaExterna != "" {
		payload["pagamento_externo_referencia"] = d.ReferenciaExterna
	}
	if d.FormaPagamento != "" {
		payload["pagamento_manual_forma"] = d.FormaPagamento
	}
	if d.AtorReal.ID != "" {
		payload["pagamento_manual_ator_id"] = d.AtorReal.ID
		payload["pagamento_manual_ator_tipo"] = d.AtorReal.Tipo
	}
}

// pagamentoManualDoPayload diz se o payload carrega uma marcação manual e por quem.
func pagamentoManualDoPayload(payload map[string]any) (manual bool, por string) {
	externo, _ := payload["pagamento_externo"].(bool)
	por, _ = payload["pagamento_externo_por"].(string)
	return externo, por
}

// sinalizarPagamentoPosManual marca como "pago em duplicidade" uma cobrança
// paga manualmente cujo provedor também confirma Success depois. A cobrança
// continua paga (uma só vez); o aviso é para o FPP tratar a devolução. É
// idempotente e nunca aplica efeitos de novo.
func (s *Service) sinalizarPagamentoPosManual(ctx context.Context, row chargeRow, actorID, actorType, ip string) error {
	if !cobrancaPagaExternamente(row) {
		return nil
	}
	if dup, _ := row.Payload["pago_em_duplicidade"].(bool); dup {
		return nil
	}
	if row.Provedor == "" || row.Provedor == ProvedorExterno || row.ProviderID == "" {
		return nil
	}
	live, verificada, err := s.statusAoVivoSeDisponivel(ctx, row)
	if err != nil || !verificada || !isSuccessfulChargeStatus(live) {
		return err
	}
	payload := copiarPayload(row.Payload)
	payload["pago_em_duplicidade"] = true
	payload["duplicidade_motivo"] = "pago_fora_e_no_provedor"
	payload["pago_no_provedor_em"] = time.Now().UTC().Format(time.RFC3339)
	return s.record(ctx, row.ID, aggregates.CobrancaConsultada, payload, actorID, actorType, ip)
}

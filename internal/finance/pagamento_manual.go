package finance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"spuri/internal/domain/aggregates"
)

// Pagamento manual (Parte 11): toda cobrança pode ser marcada como paga fora do
// sistema, nas duas direções (estudante → academia e academia → Spuri). Este
// arquivo reúne o que as duas direções têm em comum: os dados da marcação e a
// sua validação. Os efeitos (mensalidade paga, módulo ativado) correm pelo
// mesmo gancho idempotente de um pagamento confirmado pelo provedor.

const (
	FormaPagamentoDinheiro      = "dinheiro"
	FormaPagamentoDeposito      = "deposito"
	FormaPagamentoTransferencia = "transferencia"
	FormaPagamentoOutro         = "outro"

	// MaxMotivoPagamentoManual é o tamanho máximo do motivo (em caracteres).
	MaxMotivoPagamentoManual = 300

	// OrigemManual identifica, no payload da cobrança, o pagamento marcado à mão.
	OrigemManual = "manual"

	// janelaDataPagamentoManual: quantos dias para trás a data do pagamento pode ir.
	janelaDataPagamentoManual = 366
)

var (
	ErrMotivoPagamentoManual  = fmt.Errorf("o motivo é obrigatório e deve ter no máximo %d caracteres", MaxMotivoPagamentoManual)
	ErrFormaPagamentoInvalida = errors.New("forma_pagamento deve ser dinheiro, deposito, transferencia ou outro")
	ErrDataPagamentoInvalida  = errors.New("data_pagamento deve ter o formato AAAA-MM-DD")
	ErrDataPagamentoFutura    = errors.New("data_pagamento não pode ser futura")
	ErrDataPagamentoAntiga    = errors.New("data_pagamento está demasiado no passado")
	// ErrValorPagamentoManual: só se aceita pagamento total (parcial está fora do escopo).
	ErrValorPagamentoManual = errors.New("o valor informado não é igual ao valor cobrado: só se aceita o pagamento total")
	// ErrCobrancaNaoMarcavel: a cobrança não está em aberto (cancelada ou anulada).
	ErrCobrancaNaoMarcavel = errors.New("só cobranças em aberto (pendentes, expiradas ou que falharam) podem ser marcadas como pagas manualmente")
)

// luanda é o fuso das datas do plano (UTC+1, sem horário de verão). Não usa
// time.LoadLocation para não depender do banco de fusos da imagem.
var luanda = time.FixedZone("WAT", 3600)

// AtorManual é quem realmente agiu, quando a identidade foi substituída (o
// secretário age como a academia). Vazio quando o usuário age em nome próprio.
type AtorManual struct {
	ID   string
	Tipo string
}

// DadosPagamentoManual são os dados de uma marcação manual.
type DadosPagamentoManual struct {
	// Motivo é obrigatório.
	Motivo string `json:"motivo"`
	// FormaPagamento é opcional: dinheiro, deposito, transferencia ou outro.
	FormaPagamento string `json:"forma_pagamento,omitempty"`
	// ReferenciaExterna é o número do comprovativo (opcional).
	ReferenciaExterna string `json:"referencia_externa,omitempty"`
	// DataPagamento (AAAA-MM-DD, fuso de Luanda), opcional; vazio = hoje.
	DataPagamento string `json:"data_pagamento,omitempty"`
	// Valor é opcional e serve só de conferência: tem de ser igual ao cobrado.
	Valor *float64 `json:"valor,omitempty"`
	// AtorReal é preenchido pelo servidor, nunca lido do corpo.
	AtorReal AtorManual `json:"-"`
}

// Normalizar limpa e valida os dados (relógio injetado para os testes). Depois
// de chamar, DataPagamento está sempre preenchida.
func (d *DadosPagamentoManual) Normalizar(agora time.Time) error {
	d.Motivo = strings.TrimSpace(d.Motivo)
	if d.Motivo == "" || utf8.RuneCountInString(d.Motivo) > MaxMotivoPagamentoManual {
		return ErrMotivoPagamentoManual
	}
	d.ReferenciaExterna = strings.TrimSpace(d.ReferenciaExterna)
	if utf8.RuneCountInString(d.ReferenciaExterna) > maxReferenciaPagamentoExterno {
		return fmt.Errorf("referencia_externa deve ter no máximo %d caracteres", maxReferenciaPagamentoExterno)
	}
	d.FormaPagamento = strings.ToLower(strings.TrimSpace(d.FormaPagamento))
	switch d.FormaPagamento {
	case "", FormaPagamentoDinheiro, FormaPagamentoDeposito, FormaPagamentoTransferencia, FormaPagamentoOutro:
	default:
		return ErrFormaPagamentoInvalida
	}
	hoje := agora.In(luanda).Format("2006-01-02")
	d.DataPagamento = strings.TrimSpace(d.DataPagamento)
	if d.DataPagamento == "" {
		d.DataPagamento = hoje
		return nil
	}
	dia, err := time.ParseInLocation("2006-01-02", d.DataPagamento, luanda)
	if err != nil {
		return ErrDataPagamentoInvalida
	}
	if d.DataPagamento > hoje {
		return ErrDataPagamentoFutura
	}
	if dia.Before(agora.In(luanda).AddDate(0, 0, -janelaDataPagamentoManual)) {
		return ErrDataPagamentoAntiga
	}
	return nil
}

// ConferirValor recusa uma marcação cujo valor informado não é o cobrado.
func (d DadosPagamentoManual) ConferirValor(cobrado float64) error {
	if d.Valor == nil {
		return nil
	}
	if !amountsEqual(roundAmount(*d.Valor), roundAmount(cobrado)) {
		return ErrValorPagamentoManual
	}
	return nil
}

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

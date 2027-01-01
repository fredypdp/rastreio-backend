package modulos

// Contrato entre os módulos e o financeiro (Plano 1, Parte 2).
//
// O financeiro (internal/handlers/finance) é um só pacote, com serviço e HTTP,
// e importa este pacote: o HTTP aplica o efeito do pagamento de um módulo e usa
// middleware, apoio e notificacoes, que também importam modulos. Por isso
// modulos não pode importar o financeiro (seria um ciclo). O que os dois lados
// trocam está declarado aqui, junto da interface Financeiro que o usa; o pacote
// finance expõe os mesmos nomes como aliases (finance/contrato_modulos.go),
// portanto continua a haver uma só definição de cada tipo, erro e regra.

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"spuri/internal/utils"
)

const (
	FormaPagamentoDinheiro      = "dinheiro"
	FormaPagamentoDeposito      = "deposito"
	FormaPagamentoTransferencia = "transferencia"
	FormaPagamentoOutro         = "outro"

	// MaxMotivoPagamentoManual é o tamanho máximo do motivo (em caracteres).
	MaxMotivoPagamentoManual = 300
	// MaxReferenciaPagamentoExterno é o tamanho máximo do número do comprovativo.
	MaxReferenciaPagamentoExterno = 100

	// janelaDataPagamentoManual: quantos dias para trás a data do pagamento pode ir.
	janelaDataPagamentoManual = 366

	// toleranciaValor: meio cêntimo, a mesma comparação de dinheiro do financeiro.
	toleranciaValor = 0.005
)

var (
	// ErrCobrancaNaoEncontrada é o finance.ErrNotFound.
	ErrCobrancaNaoEncontrada = errors.New("recurso financeiro não encontrado")
	// ErrMetodoIndisponivel: o provedor ativo do contexto não suporta o método
	// de pagamento pedido.
	ErrMetodoIndisponivel = errors.New("método de pagamento indisponível no provedor do contexto")
	// ErrPagamentoExistente é devolvido quando uma cobrança/obrigação já foi paga
	// (dentro ou fora da plataforma) ou tem um pagamento já confirmado pelo
	// provedor, ainda aguardando confirmação local. Nesses casos ela não pode ser
	// cancelada, anulada nem reativada. O handler mapeia este erro para HTTP 409.
	ErrPagamentoExistente = errors.New("esta cobrança já foi paga ou tem um pagamento em andamento (aguardando confirmação), por isso não pode ser cancelada, anulada nem reativada")

	ErrMotivoPagamentoManual  = fmt.Errorf("o motivo é obrigatório e deve ter no máximo %d caracteres", MaxMotivoPagamentoManual)
	ErrFormaPagamentoInvalida = errors.New("forma_pagamento deve ser dinheiro, deposito, transferencia ou outro")
	ErrDataPagamentoInvalida  = errors.New("data_pagamento deve ter o formato AAAA-MM-DD")
	ErrDataPagamentoFutura    = errors.New("data_pagamento não pode ser futura")
	ErrDataPagamentoAntiga    = errors.New("data_pagamento está demasiado no passado")
	// ErrValorPagamentoManual: só se aceita pagamento total (parcial está fora do escopo).
	ErrValorPagamentoManual = errors.New("o valor informado não é igual ao valor cobrado: só se aceita o pagamento total")
)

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
	if utf8.RuneCountInString(d.ReferenciaExterna) > MaxReferenciaPagamentoExterno {
		return fmt.Errorf("referencia_externa deve ter no máximo %d caracteres", MaxReferenciaPagamentoExterno)
	}
	d.FormaPagamento = strings.ToLower(strings.TrimSpace(d.FormaPagamento))
	switch d.FormaPagamento {
	case "", FormaPagamentoDinheiro, FormaPagamentoDeposito, FormaPagamentoTransferencia, FormaPagamentoOutro:
	default:
		return ErrFormaPagamentoInvalida
	}
	hoje := agora.In(luandaTZ).Format("2006-01-02")
	d.DataPagamento = strings.TrimSpace(d.DataPagamento)
	if d.DataPagamento == "" {
		d.DataPagamento = hoje
		return nil
	}
	dia, err := time.ParseInLocation("2006-01-02", d.DataPagamento, luandaTZ)
	if err != nil {
		return ErrDataPagamentoInvalida
	}
	if d.DataPagamento > hoje {
		return ErrDataPagamentoFutura
	}
	if dia.Before(agora.In(luandaTZ).AddDate(0, 0, -janelaDataPagamentoManual)) {
		return ErrDataPagamentoAntiga
	}
	return nil
}

// ConferirValor recusa uma marcação cujo valor informado não é o cobrado.
func (d DadosPagamentoManual) ConferirValor(cobrado float64) error {
	if d.Valor == nil {
		return nil
	}
	if math.Abs(arredondar(*d.Valor)-arredondar(cobrado)) > toleranciaValor {
		return ErrValorPagamentoManual
	}
	return nil
}

// CobrancaModuloInput é o pedido de cobrança de um pedido de módulos.
type CobrancaModuloInput struct {
	CodigoAcademia string
	PedidoID       uuid.UUID
	// Metodo é REF, GPO ou GPO_QR, já normalizado pelo chamador.
	Metodo string
	// Telefone só é usado no GPO.
	Telefone  string
	Valor     float64
	Descricao string
	// Merchant é o merchantTransactionId; vazio gera um novo.
	Merchant string
	// ChaveReserva garante uma única cobrança aberta por academia e módulo
	// (ver finance/divida_reserva.go).
	ChaveReserva string
}

// CobrancaManualModuloInput são os dados da cobrança já paga fora do sistema
// (atribuição manual de um módulo).
type CobrancaManualModuloInput struct {
	// ID, quando informado, torna a criação idempotente: repetir a chamada
	// devolve a cobrança já criada em vez de criar outra.
	ID             uuid.UUID
	CodigoAcademia string
	PedidoID       uuid.UUID
	Valor          float64
	Descricao      string
}

// CobrancaModuloEstado é o que este pacote precisa saber de uma cobrança de
// módulos, lido do payload (a verdade do ledger), sem reexpor o payload.
type CobrancaModuloEstado struct {
	ID                    uuid.UUID
	Status                string
	Valor                 float64
	Provedor              string
	ProviderChargeID      string
	MerchantTransactionID string
	Metodo                string
	AcademiaPagadora      string
	PedidoID              string
	// PagamentoDivergente: o provedor confirmou um valor diferente do cobrado;
	// a cobrança não é quitada.
	PagamentoDivergente bool
	// Response é a resposta do provedor já sem segredos (referência, entidade,
	// qrCodeArr, ...), o que a academia precisa para pagar.
	Response map[string]any
	// Referencia/ReferenciaSituacao: ver finance.ChargeResult (Parte 34).
	Referencia         *utils.ReferenciaPagamento
	ReferenciaSituacao string
	// MensagemProvedor explica ao humano porque uma cobrança falhou.
	MensagemProvedor string
	// PagamentoManual: a cobrança foi marcada paga fora do sistema (Parte 11).
	// MarcadoPor é o id de quem marcou (o administrador FPP).
	PagamentoManual bool
	MarcadoPor      string
	// PagoEmDuplicidade: marcada manualmente e confirmada também no provedor.
	PagoEmDuplicidade bool
}

// Paga diz se o pagamento está confirmado e pode ser aplicado: Success, valor
// conferido e nunca uma cobrança cancelada.
func (e CobrancaModuloEstado) Paga() bool {
	return CobrancaBemSucedida(e.Status) && !e.PagamentoDivergente
}

// Terminal diz se a cobrança terminou SEM pagamento (falhou, expirou ou foi
// cancelada). Success nunca é terminal aqui, nem com valor divergente: dinheiro
// recebido nunca encerra o pedido.
func (e CobrancaModuloEstado) Terminal() bool {
	return !CobrancaBemSucedida(e.Status) && CobrancaEmEstadoTerminal(e.Status)
}

// Cancelada diz se foi cancelada (por nós ou pelo provedor).
func (e CobrancaModuloEstado) Cancelada() bool {
	return strings.EqualFold(e.Status, "cancelada") || strings.EqualFold(e.Status, "Cancelled") || strings.EqualFold(e.Status, "Canceled")
}

// Expirada diz se o prazo de pagamento terminou.
func (e CobrancaModuloEstado) Expirada() bool {
	return strings.EqualFold(e.Status, "Expired") || strings.EqualFold(e.Status, "expirada")
}

// MetodosSpuri descreve o que o provedor ativo do Spuri aceita.
type MetodosSpuri struct {
	Configurado bool
	Provedor    string
	Metodos     []string
}

// CobrancaBemSucedida reporta se o status da cobrança é o de paga.
func CobrancaBemSucedida(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), "Success")
}

// CobrancaEmEstadoTerminal reporta se uma cobrança real chegou a um estado do
// qual nunca mais sai sozinha (não há mais nada que a AppyPay ou o Spuri
// vão fazer para resolvê-la). Cobre os dois estados locais ("cancelada" —
// cancelamento feito pelo Spuri; "falhada" — a própria chamada HTTP para a
// AppyPay falhou, sem chegar a existir uma cobrança do lado do provedor) e
// os quatro estados terminais documentados pela própria AppyPay e devolvidos
// verbatim (ver docs/Parceiros e integrações/AppyPay Documentação.md):
// Success (paga), Failed (recusada pelo processador), Cancelled (cancelada
// do lado da AppyPay) e Expired (referência REF expirou sem pagamento).
//
// Antes desta correção só "cancelada"/"falhada"/Success eram reconhecidos:
// uma cobrança devolvida pela AppyPay como Failed/Cancelled/Expired não era
// terminal aos olhos desta função, o que tinha dois efeitos colaterais
// reais — (1) CancelCharge não bloqueava uma segunda tentativa de
// cancelamento sobre uma cobrança já resolvida, podendo sobrescrever um
// status Failed genuíno com "cancelada", perdendo a razão real da falha; e
// (2) o SQL equivalente (chargeAbertaStatusExcluidos, mensalidade.go)
// tratava essa cobrança como "em aberto" para sempre. Precisa ficar
// manualmente sincronizada com chargeAbertaStatusExcluidos.
func CobrancaEmEstadoTerminal(status string) bool {
	trimmed := strings.TrimSpace(status)
	switch {
	case strings.EqualFold(trimmed, "cancelada"),
		strings.EqualFold(trimmed, "falhada"),
		strings.EqualFold(trimmed, "Failed"),
		strings.EqualFold(trimmed, "Cancelled"),
		strings.EqualFold(trimmed, "Expired"):
		return true
	default:
		return CobrancaBemSucedida(trimmed)
	}
}

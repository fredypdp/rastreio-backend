package finance

import "spuri/internal/modulos"

// Nomes do contrato com os módulos, declarados em spuri/internal/modulos (ver
// modulos/contrato_financeiro.go para o porquê). São aliases: o tipo, o erro e a
// regra são os mesmos dos dois lados.
type (
	AtorManual                = modulos.AtorManual
	DadosPagamentoManual      = modulos.DadosPagamentoManual
	CobrancaModuloInput       = modulos.CobrancaModuloInput
	CobrancaManualModuloInput = modulos.CobrancaManualModuloInput
	CobrancaModuloEstado      = modulos.CobrancaModuloEstado
	MetodosSpuri              = modulos.MetodosSpuri
)

const (
	FormaPagamentoDinheiro      = modulos.FormaPagamentoDinheiro
	FormaPagamentoDeposito      = modulos.FormaPagamentoDeposito
	FormaPagamentoTransferencia = modulos.FormaPagamentoTransferencia
	FormaPagamentoOutro         = modulos.FormaPagamentoOutro
	MaxMotivoPagamentoManual    = modulos.MaxMotivoPagamentoManual
)

var (
	ErrMetodoIndisponivel     = modulos.ErrMetodoIndisponivel
	ErrPagamentoExistente     = modulos.ErrPagamentoExistente
	ErrMotivoPagamentoManual  = modulos.ErrMotivoPagamentoManual
	ErrFormaPagamentoInvalida = modulos.ErrFormaPagamentoInvalida
	ErrDataPagamentoInvalida  = modulos.ErrDataPagamentoInvalida
	ErrDataPagamentoFutura    = modulos.ErrDataPagamentoFutura
	ErrDataPagamentoAntiga    = modulos.ErrDataPagamentoAntiga
	ErrValorPagamentoManual   = modulos.ErrValorPagamentoManual
)

// Garantia em tempo de compilação: o serviço financeiro cumpre o que os módulos
// esperam dele.
var _ modulos.Financeiro = (*Service)(nil)

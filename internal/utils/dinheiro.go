package utils

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Validador único de valor monetário (Parte 8 do Plano de Atualizações 1,
// Garantia 4).
//
// Toda entrada de dinheiro do sistema passa por ValidarValorMonetario: valor
// finito, maior que zero, com no máximo 2 casas decimais e dentro do limite
// do NUMERIC(14,2) usado no banco. Entrada inválida é RECUSADA com erro claro;
// nunca é arredondada em silêncio.
//
// A convenção de tipo continua a da Tarefa 26: float64 no Go (o contrato da
// AppyPay define amount como number<double>), NUMERIC(14,2) no banco.

// MaxValorMonetario é o maior valor que cabe em NUMERIC(14,2).
const MaxValorMonetario = 999999999999.99

// Códigos de ErroValorMonetario.
const (
	ValorInvalido      = "valor_invalido"
	ValorNaoPositivo   = "valor_nao_positivo"
	ValorAcimaDoTeto   = "valor_acima_do_teto"
	ValorCasasDecimais = "valor_casas_decimais"
)

// ErroValorMonetario descreve por que um valor foi recusado.
type ErroValorMonetario struct {
	Campo  string
	Codigo string
}

func (e *ErroValorMonetario) Error() string {
	switch e.Codigo {
	case ValorInvalido:
		return fmt.Sprintf("%s deve ser um número válido", e.Campo)
	case ValorNaoPositivo:
		return fmt.Sprintf("%s deve ser maior que zero", e.Campo)
	case ValorAcimaDoTeto:
		return fmt.Sprintf("%s excede o valor máximo permitido (%.2f)", e.Campo, MaxValorMonetario)
	default:
		return fmt.Sprintf("%s aceita no máximo 2 casas decimais", e.Campo)
	}
}

// ValidarValorMonetario aplica a regra única. Devolve *ErroValorMonetario.
func ValidarValorMonetario(campo string, v float64) error {
	switch {
	case math.IsNaN(v) || math.IsInf(v, 0):
		return &ErroValorMonetario{Campo: campo, Codigo: ValorInvalido}
	case v <= 0:
		return &ErroValorMonetario{Campo: campo, Codigo: ValorNaoPositivo}
	case v > MaxValorMonetario:
		return &ErroValorMonetario{Campo: campo, Codigo: ValorAcimaDoTeto}
	case CasasDecimais(v) > 2:
		return &ErroValorMonetario{Campo: campo, Codigo: ValorCasasDecimais}
	}
	return nil
}

// CasasDecimais conta as casas decimais de v pela representação decimal mais
// curta que identifica o número (a mesma que o JSON leu). Evita o erro de
// ponto flutuante de v*100 perto do teto.
func CasasDecimais(v float64) int {
	s := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
	i := strings.IndexByte(s, '.')
	if i < 0 {
		return 0
	}
	return len(s) - i - 1
}

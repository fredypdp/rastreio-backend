package utils

import (
	"errors"
	"math"
	"testing"
)

func TestValidarValorMonetario(t *testing.T) {
	aceitos := []float64{0.10, 0.01, 19.99, 15, 1000, MaxValorMonetario, 1234.5}
	for _, v := range aceitos {
		if err := ValidarValorMonetario("valor", v); err != nil {
			t.Errorf("%v deveria ser aceito: %v", v, err)
		}
	}
	recusados := map[float64]string{
		15.999:           ValorCasasDecimais,
		0.001:            ValorCasasDecimais,
		0:                ValorNaoPositivo,
		-1:               ValorNaoPositivo,
		1e12:             ValorAcimaDoTeto,
		1e300:            ValorAcimaDoTeto,
		math.NaN():       ValorInvalido,
		math.Inf(1):      ValorInvalido,
		math.Inf(-1):     ValorInvalido,
		999999999999.995: ValorAcimaDoTeto,
	}
	for v, codigo := range recusados {
		err := ValidarValorMonetario("valor", v)
		var e *ErroValorMonetario
		if !errors.As(err, &e) || e.Codigo != codigo {
			t.Errorf("%v: esperava %s, veio %v", v, codigo, err)
		}
	}
}

func TestCasasDecimaisNaoErraPertoDoTeto(t *testing.T) {
	if n := CasasDecimais(MaxValorMonetario); n != 2 {
		t.Fatalf("o teto tem 2 casas, veio %d", n)
	}
	a, b := 0.1, 0.2
	if n := CasasDecimais(a + b); n <= 2 {
		t.Fatalf("0.1+0.2 não é um valor de 2 casas, veio %d", n)
	}
}

package modulos_test

import (
	"context"
	"errors"
	. "spuri/internal/modulos"
	"testing"
	"time"

	"github.com/google/uuid"
)

func excedente(id uuid.UUID, codigo string, quantidade int) EntradaExcedente {
	return EntradaExcedente{AcademiaID: id, CodigoAcademia: codigo, Quantidade: quantidade, Metodo: "REF", IP: "127.0.0.1"}
}

// coberturaHoje é a cobertura de cada período do módulo na data de hoje (ou no
// início do período, se ainda não começou), como a tela a mostra.
func coberturaHoje(t *testing.T, s *Servico, codigo, modulo string) []int {
	t.Helper()
	ps, err := s.PeriodosPagos(context.Background(), codigo)
	if err != nil {
		t.Fatal(err)
	}
	out := []int{}
	for _, p := range DoModulo(ps, modulo) {
		out = append(out, p.LimiteEm(MaisTarde(s.Agora(), p.Inicio)))
	}
	return out
}

func iguais(a []int, b ...int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func valoresPorModulo(c CotacaoExcedente, modulo string) []float64 {
	out := []float64{}
	for _, l := range c.Linhas {
		if l.Modulo == modulo {
			out = append(out, l.Valor)
		}
	}
	return out
}

// A1: o excedente vale também para a renovação já paga para o mês seguinte.
func TestParte41ExcedenteCobreARenovacaoJaPaga(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoMensal, 1500)
	ativarGestao(t, s, cod, PlanoMensal, 1500)
	cot, err := s.CotarExcedenteDaAcademia(ctx, cod, 200)
	if err != nil || cot.Total != 12000 || len(cot.Linhas) != 2 || cot.Linhas[0].Valor != 6000 || cot.Linhas[1].Valor != 6000 ||
		cot.Linhas[1].PeriodoInicio == nil || !cot.Linhas[1].PeriodoInicio.After(time.Now()) {
		t.Fatalf("%+v %v", cot, err)
	}
	v, _, err := s.CriarExcedente(ctx, fin, excedente(id, cod, 200))
	if err != nil || v.Valor != 12000 {
		t.Fatalf("%+v %v", v, err)
	}
	pagarPedido(t, s, fin, prov, cod, v.ID)
	pagarPedido(t, s, fin, prov, cod, v.ID)
	if got := limitesDe(t, s, cod, GestaoAcademica); !iguais(got, 1700, 1700) {
		t.Fatalf("Gestão: %v", got)
	}
}

// A1: renovação comprada com limite menor também sobe, e cada período de cada
// complementar leva a sua linha.
func TestParte41ExcedenteRenovacaoMenorEComplementaresPorPeriodo(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarPago(t, s, cod, Financas, PlanoMensal, 1500)
	ativarGestao(t, s, cod, PlanoMensal, 1500)
	ativarPago(t, s, cod, Financas, PlanoMensal, 1200)
	ativarGestao(t, s, cod, PlanoMensal, 1200)
	cot, err := s.CotarExcedenteDaAcademia(ctx, cod, 200)
	if err != nil {
		t.Fatal(err)
	}
	g, f := valoresPorModulo(cot, GestaoAcademica), valoresPorModulo(cot, Financas)
	// Gestão: 200 × 30 e 500 × 30. Finanças: 200 × 15 e 500 × 15.
	if len(g) != 2 || g[0] != 6000 || g[1] != 15000 || len(f) != 2 || f[0] != 3000 || f[1] != 7500 {
		t.Fatalf("Gestão %v, Finanças %v (%+v)", g, f, cot.Linhas)
	}
	v, _, err := s.CriarExcedente(ctx, fin, excedente(id, cod, 200))
	if err != nil {
		t.Fatal(err)
	}
	pagarPedido(t, s, fin, prov, cod, v.ID)
	for _, m := range []string{GestaoAcademica, Financas} {
		if got := limitesDe(t, s, cod, m); !iguais(got, 1700, 1700) {
			t.Fatalf("%s: %v", m, got)
		}
	}
}

// finGestaoComTresMeses fixa o relógio e deixa a academia com Finanças anual de
// 1.000 e uma Gestão de 1.000 a que faltam 90 dias (a renovação começa então).
func finGestaoComTresMeses(t *testing.T, s *Servico, codigo string) {
	t.Helper()
	agora := time.Now().UTC().Truncate(time.Second)
	s.DefinirRelogio(func() time.Time { return agora })
	ativarPago(t, s, codigo, Financas, PlanoAnual, 1000)
	s.DefinirRelogio(func() time.Time { return agora.AddDate(0, 0, -90) })
	ativarGestao(t, s, codigo, PlanoSemestral, 1000)
	s.DefinirRelogio(func() time.Time { return agora })
}

// A2: a diferença paga por uma renovação futura só cobre a partir dela; expandir
// antes cobra o intervalo em falta, sem cobrar duas vezes.
func TestParte41CoberturaComDataDeInicio(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	finGestaoComTresMeses(t, s, cod)
	v, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, GestaoAcademica, PlanoMensal, 1500))
	if err != nil {
		t.Fatal(err)
	}
	// Gestão 30 × 1.500 = 45.000; Finanças 500 × 15 × 9 = 67.500.
	if v.Valor != 112500 {
		t.Fatalf("renovação: %v (%s)", v.Valor, v.Cotacao)
	}
	pagarPedido(t, s, fin, prov, cod, v.ID)
	if got := coberturaHoje(t, s, cod, Financas); !iguais(got, 1000) {
		t.Fatalf("Finanças antes da renovação: %v", got)
	}
	ps, err := s.PeriodosDaAcademia(ctx, cod)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.Modulo == Financas && (p.Limite != 1000 || len(p.Acrescimos) != 1 || p.Acrescimos[0].Desde == nil) {
			t.Fatalf("período de Finanças: %+v", p)
		}
	}

	cot, err := s.CotarExcedenteDaAcademia(ctx, cod, 500)
	if err != nil {
		t.Fatal(err)
	}
	if f := valoresPorModulo(cot, Financas); len(f) != 1 || f[0] != 22500 || cot.Total != 45000+22500 {
		t.Fatalf("expansão: %+v", cot)
	}
	e, _, err := s.CriarExcedente(ctx, fin, excedente(id, cod, 500))
	if err != nil {
		t.Fatal(err)
	}
	pagarPedido(t, s, fin, prov, cod, e.ID)
	confere := func(quando string) {
		t.Helper()
		if got := coberturaHoje(t, s, cod, Financas); !iguais(got, 1500) {
			t.Fatalf("%s, hoje: %v", quando, got)
		}
		if got := limitesDe(t, s, cod, Financas); !iguais(got, 1500) {
			t.Fatalf("%s, no fim: %v (acréscimos sobrepostos)", quando, got)
		}
	}
	confere("depois do pagamento")
	// A reconstrução a partir do ledger repõe os intervalos.
	if err := s.Proj().Rebuild(); err != nil {
		t.Fatal(err)
	}
	confere("depois do replay")
}

// A2: subir acima da renovação já paga divide a cobrança em dois intervalos.
func TestParte41ExcedenteAcimaDaRenovacaoDivideOsIntervalos(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	finGestaoComTresMeses(t, s, cod)
	v, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, GestaoAcademica, PlanoMensal, 1500))
	if err != nil {
		t.Fatal(err)
	}
	pagarPedido(t, s, fin, prov, cod, v.ID)
	cot, err := s.CotarExcedenteDaAcademia(ctx, cod, 700)
	if err != nil {
		t.Fatal(err)
	}
	g, f := valoresPorModulo(cot, GestaoAcademica), valoresPorModulo(cot, Financas)
	// Gestão: 700 × 30 × 3 e 200 × 30 × 1. Finanças: 700 × 15 × 3 e 200 × 15 × 9.
	if len(g) != 2 || g[0] != 63000 || g[1] != 6000 || len(f) != 2 || f[0] != 31500 || f[1] != 27000 {
		t.Fatalf("Gestão %v, Finanças %v (%+v)", g, f, cot.Linhas)
	}
	e, _, err := s.CriarExcedente(ctx, fin, excedente(id, cod, 700))
	if err != nil {
		t.Fatal(err)
	}
	pago := pagarPedido(t, s, fin, prov, cod, e.ID)
	if got := coberturaHoje(t, s, cod, Financas); !iguais(got, 1700) {
		t.Fatalf("hoje: %v (%s)", got, pago.Resultado)
	}
	if got := limitesDe(t, s, cod, Financas); !iguais(got, 1700) {
		t.Fatalf("no fim: %v", got)
	}
	// Um novo excedente só cobra os novos estudantes.
	depois, err := s.CotarExcedenteDaAcademia(ctx, cod, 100)
	if err != nil {
		t.Fatal(err)
	}
	if f := valoresPorModulo(depois, Financas); len(f) != 1 || f[0] != 100*15*12 {
		t.Fatalf("segunda expansão: %+v", depois.Linhas)
	}
}

// A1: renovação da Gestão por pagar e excedente não coexistem, nos dois sentidos.
func TestParte41RenovacaoPorPagarEExcedenteNaoCoexistem(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoMensal, 1500)
	if _, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, GestaoAcademica, PlanoMensal, 1500)); err != nil {
		t.Fatal(err)
	}
	var pendente *ErrPedidoPendente
	if _, _, err := s.CriarExcedente(ctx, fin, excedente(id, cod, 200)); !errors.As(err, &pendente) {
		t.Fatalf("excedente com renovação por pagar: %v", err)
	}

	id2, cod2 := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod2, PlanoMensal, 1500)
	if _, _, err := s.CriarExcedente(ctx, fin, excedente(id2, cod2, 200)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.CriarContratacao(ctx, fin, contratar(id2, cod2, GestaoAcademica, PlanoMensal, 1500)); !errors.As(err, &pendente) {
		t.Fatalf("renovação com excedente por pagar: %v", err)
	}
}

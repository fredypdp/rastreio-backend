package modulos

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func iniciais() Precos {
	p := Precos{}
	for k, v := range PrecosIniciais {
		p[k] = v
	}
	return p
}

// Um teste por preço do catálogo: o valor inicial e o efeito dele no cálculo.
func TestPrecoGestaoFixoAte1000(t *testing.T) {
	if PrecosIniciais[ChaveGestaoFixoAte1000] != 30000 {
		t.Fatalf("valor inicial = %v", PrecosIniciais[ChaveGestaoFixoAte1000])
	}
	for _, n := range []int{1, 500, 1000} {
		c, err := CotarPlano(GestaoAcademica, PlanoMensal, n, iniciais())
		if err != nil || c.ValorMensal != 30000 || c.Total != 30000 {
			t.Fatalf("N=%d: %+v %v", n, c, err)
		}
	}
	p := iniciais()
	p[ChaveGestaoFixoAte1000] = 31000.5
	c, _ := CotarPlano(GestaoAcademica, PlanoSemestral, 10, p)
	if c.Total != 186003 {
		t.Fatalf("preço alterado deve valer na contratação nova: %v", c.Total)
	}
}

func TestPrecoGestaoPorEstudante(t *testing.T) {
	if PrecosIniciais[ChaveGestaoPorEstudante] != 30 {
		t.Fatal("valor inicial")
	}
	c, err := CotarPlano(GestaoAcademica, PlanoMensal, 1001, iniciais())
	if err != nil || c.ValorMensal != 30030 {
		t.Fatalf("acima de 1.000 vale 30 × N: %+v %v", c, err)
	}
	p := iniciais()
	p[ChaveGestaoPorEstudante] = 40
	if c, _ := CotarPlano(GestaoAcademica, PlanoMensal, 1200, p); c.ValorMensal != 48000 {
		t.Fatalf("%+v", c)
	}
}

func TestPrecoFinancasPorEstudante(t *testing.T) {
	if PrecosIniciais[ChaveFinancasPorEstudante] != 15 {
		t.Fatal("valor inicial")
	}
	c, _ := CotarPlano(Financas, PlanoMensal, 500, iniciais())
	if c.ValorMensal != 7500 {
		t.Fatalf("%+v", c)
	}
	p := iniciais()
	p[ChaveFinancasPorEstudante] = 20
	if c, _ := CotarPlano(Financas, PlanoMensal, 500, p); c.ValorMensal != 10000 {
		t.Fatalf("%+v", c)
	}
}

func TestPrecoServicosPorEstudante(t *testing.T) {
	if PrecosIniciais[ChaveServicosPorEstudante] != 15 {
		t.Fatal("valor inicial")
	}
	c, _ := CotarPlano(Servicos, PlanoAnual, 100, iniciais())
	if c.ValorMensal != 1500 || c.Total != 18000 {
		t.Fatalf("%+v", c)
	}
	p := iniciais()
	p[ChaveServicosPorEstudante] = 16
	if c, _ := CotarPlano(Servicos, PlanoMensal, 100, p); c.Total != 1600 {
		t.Fatalf("%+v", c)
	}
}

// Parte 47: 10 Kz × limite × meses, nos quatro prazos do Ulemo.
func TestPrecoFacturacaoPorEstudanteNosQuatroPrazos(t *testing.T) {
	if PrecosIniciais[ChaveFacturacaoPorEstudante] != 10 {
		t.Fatal("valor inicial")
	}
	for _, c := range []struct {
		plano  string
		limite int
		total  float64
	}{{PlanoMensal, 300, 3000}, {PlanoTrimestral, 300, 9000}, {PlanoSemestral, 300, 18000}, {PlanoAnual, 300, 36000},
		{PlanoMensal, 3000, 30000}, {PlanoAnual, 3000, 360000}} {
		cot, err := CotarPlano(Facturacao, c.plano, c.limite, iniciais())
		if err != nil || cot.Total != c.total || cot.TotalAPagar != c.total || cot.PrecoFixo != nil || cot.Limite != c.limite {
			t.Fatalf("%s %d: %+v %v", c.plano, c.limite, cot, err)
		}
	}
	if m, _ := BuscarModulo(Facturacao); !m.CobraPorEstudante || m.TemDemonstracao() {
		t.Fatalf("catálogo: %+v", m)
	}
}

func TestPrecosPacotesSMS(t *testing.T) {
	esperado := map[string]struct {
		chave       string
		qtd         int
		porSMS      float64
		totalPacote float64
	}{
		"basico":  {ChaveSMSBasico, 1000, 8.80, 8800},
		"start":   {ChaveSMSStart, 10000, 8.80, 88000},
		"pro":     {ChaveSMSPro, 30000, 7.98, 239400},
		"pro_max": {ChaveSMSProMax, 50000, 7.98, 399000},
		"ultra":   {ChaveSMSUltra, 500000, 7.80, 3900000},
	}
	if len(PacotesSMS) != len(esperado) {
		t.Fatalf("pacotes = %d", len(PacotesSMS))
	}
	for _, p := range PacotesSMS {
		e := esperado[p.ID]
		if p.ChavePreco != e.chave || p.Quantidade != e.qtd || PrecosIniciais[p.ChavePreco] != e.porSMS {
			t.Fatalf("pacote %s fora do catálogo: %+v", p.ID, p)
		}
		if got := arredondar(float64(p.Quantidade) * PrecosIniciais[p.ChavePreco]); got != e.totalPacote {
			t.Fatalf("pacote %s: total %v, esperado %v", p.ID, got, e.totalPacote)
		}
	}
}

func TestTodaChaveDePrecoTemDescricaoEModulo(t *testing.T) {
	if len(PrecosIniciais) != 10 {
		t.Fatalf("o catálogo tem 10 preços editáveis, tem %d", len(PrecosIniciais))
	}
	for _, k := range ChavesDePreco() {
		if m, d, ok := DescricaoChave(k); !ok || m == "" || d == "" {
			t.Fatalf("chave %s sem descrição", k)
		}
	}
}

func TestCotarPlanoRecusaDemonstracaoLimiteEPrecoAusente(t *testing.T) {
	if _, err := CotarPlano(GestaoAcademica, PlanoDemonstracao, 10, iniciais()); !errors.Is(err, ErrPlanoGratuito) {
		t.Fatalf("demonstração não tem preço: %v", err)
	}
	if _, err := CotarPlano(GestaoAcademica, PlanoMensal, 0, iniciais()); !errors.Is(err, ErrLimiteInvalido) {
		t.Fatalf("limite 0: %v", err)
	}
	if _, err := CotarPlano(Financas, PlanoTrimestral, 10, iniciais()); !errors.Is(err, ErrPlanoDesconhecido) {
		t.Fatalf("Finanças não tem trimestral: %v", err)
	}
	if _, err := CotarPlano("outro", PlanoMensal, 10, iniciais()); !errors.Is(err, ErrModuloDesconhecido) {
		t.Fatal("módulo desconhecido")
	}
	if _, err := CotarPlano(Financas, PlanoMensal, 10, Precos{}); !errors.Is(err, ErrPrecoAusente) {
		t.Fatalf("sem preço vigente: %v", err)
	}
	if _, err := CotarPlano(Comunicacao, PlanoMensal, 10, iniciais()); err == nil {
		t.Fatal("Comunicação não se contrata por prazo")
	}
}

func TestMesesRestantesArredondaParaCima(t *testing.T) {
	ag := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	casos := []struct {
		dias  int
		meses int
	}{{0, 0}, {1, 1}, {30, 1}, {31, 2}, {60, 2}, {61, 3}, {175, 6}, {305, 11}, {360, 12}}
	for _, c := range casos {
		if got := MesesRestantes(ag, ag.Add(time.Duration(c.dias)*24*time.Hour)); got != c.meses {
			t.Fatalf("%d dias → %d meses, esperado %d", c.dias, got, c.meses)
		}
	}
	if MesesRestantes(ag, ag.Add(time.Hour)) != 1 {
		t.Fatal("dia parcial conta como dia inteiro")
	}
	if MesesRestantes(ag, ag.Add(-time.Hour)) != 0 {
		t.Fatal("período acabado não tem meses")
	}
}

// pago monta um período pago que começou há 1 dia e acaba daqui a "dias".
func pago(modulo string, limite, dias int, unit float64, agora time.Time) PeriodoEmCurso {
	return PeriodoEmCurso{ID: uuid.New(), Modulo: modulo, Plano: PlanoAnual, Origem: OrigemPlataforma,
		Inicio: agora.Add(-24 * time.Hour), Fim: agora.Add(time.Duration(dias) * 24 * time.Hour), Limite: limite, PrecoUnitario: unit}
}

// Decisão de 2026-12-27: na Gestão Acadêmica o excedente só cobra o que passar
// de 1.000; os outros módulos pagam cada estudante que ainda não cobrem.
func TestExcedenteDaGestaoSoCobraAcimaDeMil(t *testing.T) {
	agora := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct{ atual, quantidade, cobrada int }{
		{600, 200, 0}, {600, 400, 0}, {600, 600, 200}, {1000, 1, 1}, {1500, 200, 200},
	} {
		cot, err := CotarExcedente(c.quantidade, []PeriodoEmCurso{pago(GestaoAcademica, c.atual, 30, 30, agora)}, agora)
		if err != nil || len(cot.Linhas) != 1 || cot.Linhas[0].Quantidade != c.quantidade || cot.Linhas[0].QuantidadeCobrada != c.cobrada ||
			cot.Total != float64(c.cobrada*30) || cot.RequerPagamento != (c.cobrada > 0) || cot.LimiteAtual != c.atual || cot.LimiteNovo != c.atual+c.quantidade {
			t.Fatalf("%d+%d: %+v %v", c.atual, c.quantidade, cot, err)
		}
	}
	// Abaixo de 1.000 a Gestão não cobra, mas Finanças paga a diferença.
	cot, err := CotarExcedente(200, []PeriodoEmCurso{pago(GestaoAcademica, 600, 30, 30, agora), pago(Financas, 600, 30, 15, agora)}, agora)
	if err != nil || len(cot.Linhas) != 2 || cot.Linhas[0].Valor != 0 || cot.Linhas[1].Valor != 3000 || cot.Total != 3000 {
		t.Fatalf("600 → 800 com Finanças: %+v %v", cot, err)
	}
}

// Parte 41: o caso da tabela (3.000 / 4.000 / 2.000) e a expansão de 4.000.
func TestExcedenteCadaComplementarPagaSoOQueFaltaCobrir(t *testing.T) {
	agora := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	ps := []PeriodoEmCurso{pago(GestaoAcademica, 3000, 360, 30, agora), pago(Financas, 4000, 360, 15, agora), pago(Servicos, 2000, 30, 15, agora)}
	cot, err := CotarExcedente(4000, ps, agora)
	if err != nil || len(cot.Linhas) != 3 {
		t.Fatalf("%+v %v", cot, err)
	}
	porModulo := map[string]LinhaExcedente{}
	for _, l := range cot.Linhas {
		porModulo[l.Modulo] = l
	}
	if porModulo[GestaoAcademica].Valor != 1440000 || porModulo[Financas].Quantidade != 3000 || porModulo[Financas].Valor != 540000 ||
		porModulo[Servicos].Quantidade != 5000 || porModulo[Servicos].Valor != 75000 {
		t.Fatalf("linhas: %+v", cot.Linhas)
	}
	// Exemplo do pagamento unificado: todos com 3.000, mais 1.000.
	ps = []PeriodoEmCurso{pago(GestaoAcademica, 3000, 360, 30, agora), pago(Financas, 3000, 360, 15, agora), pago(Servicos, 3000, 30, 15, agora)}
	if cot, err = CotarExcedente(1000, ps, agora); err != nil || cot.Total != 555000 {
		t.Fatalf("555.000: %+v %v", cot, err)
	}
}

func TestExcedenteModuloTerminadoEFacturacaoDePrecoFixoNaoPagam(t *testing.T) {
	agora := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	terminado := pago(Financas, 1200, 30, 15, agora)
	terminado.Fim = agora.Add(-time.Hour)
	antiga := pago(Facturacao, 0, 300, 0, agora) // preço fixo, sem limite
	cot, err := CotarExcedente(100, []PeriodoEmCurso{pago(GestaoAcademica, 1200, 305, 30, agora), terminado, antiga}, agora)
	if err != nil || len(cot.Linhas) != 1 || cot.Total != 33000 {
		t.Fatalf("%+v %v", cot, err)
	}
}

// Parte 41, regra 5: renovação da Gestão com limite maior cobra a diferença a
// partir do início do novo período; com limite menor não devolve nada.
func TestDiferencaDeCoberturaNaRenovacao(t *testing.T) {
	agora := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	financas := pago(Financas, 1000, 360, 15, agora)
	inicio := agora.Add(60 * 24 * time.Hour)
	nova := PeriodoEmCurso{Modulo: GestaoAcademica, Inicio: inicio, Fim: inicio.Add(360 * 24 * time.Hour), Limite: 1500}
	l := DiferencasDeCobertura([]PeriodoEmCurso{nova}, []PeriodoEmCurso{financas}, agora)
	// Faltam 300 dias de Finanças a partir do início do novo período: 10 meses.
	if len(l) != 1 || l[0].Quantidade != 500 || l[0].MesesRestantes != 10 || l[0].Valor != 75000 || l[0].PeriodoID != financas.ID.String() {
		t.Fatalf("%+v", l)
	}
	nova.Limite = 800
	if l = DiferencasDeCobertura([]PeriodoEmCurso{nova}, []PeriodoEmCurso{financas}, agora); len(l) != 0 {
		t.Fatalf("limite menor não gera linha: %+v", l)
	}
	nova.Limite, nova.Inicio = 1500, financas.Fim
	if l = DiferencasDeCobertura([]PeriodoEmCurso{nova}, []PeriodoEmCurso{financas}, agora); len(l) != 0 {
		t.Fatalf("período que acaba antes não paga: %+v", l)
	}
}

func TestExcedenteUsaPrecoCongeladoENuncaOPrecoNovo(t *testing.T) {
	agora := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	c, err := CotarExcedente(10, []PeriodoEmCurso{pago(GestaoAcademica, 1000, 10, 30, agora)}, agora)
	if err != nil || c.Total != 300 {
		t.Fatalf("30 × 10 × 1 mês: %+v %v", c, err)
	}
}

func TestExcedenteSemGestaoPagaEmCursoNaoExiste(t *testing.T) {
	agora := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	demo := pago(GestaoAcademica, 0, 10, 0, agora)
	demo.Origem = OrigemDemonstracao
	acabada := pago(GestaoAcademica, 500, 10, 30, agora)
	acabada.Fim = agora.Add(-time.Hour)
	futura := pago(GestaoAcademica, 500, 40, 30, agora)
	futura.Inicio = agora.Add(time.Hour)
	casos := map[string][]PeriodoEmCurso{
		"sem períodos":              nil,
		"só Finanças":               {pago(Financas, 100, 10, 15, agora)},
		"Gestão só em demonstração": {demo},
		"Gestão já terminada":       {acabada},
		"Gestão só para depois":     {futura},
	}
	for nome, ps := range casos {
		if _, err := CotarExcedente(5, ps, agora); !errors.Is(err, ErrSemGestaoEmCurso) {
			t.Fatalf("%s: %v", nome, err)
		}
	}
	if _, err := CotarExcedente(0, nil, agora); !errors.Is(err, ErrQuantidadeInvalida) {
		t.Fatal("quantidade 0")
	}
}

func TestCatalogoDemonstracaoSoGestaoEFinancas(t *testing.T) {
	for _, m := range Catalogo {
		esperado := m.ID == GestaoAcademica || m.ID == Financas
		if m.TemDemonstracao() != esperado {
			t.Fatalf("%s: demonstração = %v", m.ID, m.TemDemonstracao())
		}
	}
	m, _ := BuscarModulo(GestaoAcademica)
	d, _ := m.BuscarPlano(PlanoDemonstracao)
	if d.Dias != 15 || !d.Gratuito || !d.Exclui(RecursoEnvioCredenciais) || d.Exclui(RecursoCadastroEstudantes) || d.Exclui(RecursoCadastroEncarregado) {
		t.Fatalf("demonstração: %+v", d)
	}
	a, _ := m.BuscarPlano(PlanoAnual)
	if a.Dias != 360 || a.Exclui(RecursoEnvioCredenciais) {
		t.Fatalf("anual: %+v", a)
	}
}

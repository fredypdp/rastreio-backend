package modulos

import (
	"errors"
	"testing"
	"time"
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

func testFacturacao(t *testing.T, chave, plano string, inicial, total float64, alterado float64) {
	t.Helper()
	if PrecosIniciais[chave] != inicial {
		t.Fatalf("%s valor inicial = %v", chave, PrecosIniciais[chave])
	}
	c, err := CotarPlano(Facturacao, plano, 0, iniciais())
	if err != nil || c.Total != total || c.PrecoFixo == nil || *c.PrecoFixo != total {
		t.Fatalf("%s: %+v %v", plano, c, err)
	}
	p := iniciais()
	p[chave] = alterado
	if c, _ := CotarPlano(Facturacao, plano, 0, p); c.Total != alterado {
		t.Fatalf("%s alterado: %+v", plano, c)
	}
}

func TestPrecoFacturacaoMensal(t *testing.T) {
	testFacturacao(t, ChaveFacturacaoMensal, PlanoMensal, 5000, 5000, 5500)
}
func TestPrecoFacturacaoTrimestral(t *testing.T) {
	testFacturacao(t, ChaveFacturacaoTrimestral, PlanoTrimestral, 10000, 10000, 11000)
}
func TestPrecoFacturacaoSemestral(t *testing.T) {
	testFacturacao(t, ChaveFacturacaoSemestral, PlanoSemestral, 19000, 19000, 20000)
}
func TestPrecoFacturacaoAnual(t *testing.T) {
	testFacturacao(t, ChaveFacturacaoAnual, PlanoAnual, 35000, 35000, 36000)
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
	if len(PrecosIniciais) != 13 {
		t.Fatalf("o catálogo tem 13 preços editáveis, tem %d", len(PrecosIniciais))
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

// Exemplo 1 do plano: Gestão e Finanças anuais em janeiro, N = 500; em junho, E = 100.
func TestExemploPlano1ContratacaoEExcedente(t *testing.T) {
	p := iniciais()
	g, _ := CotarPlano(GestaoAcademica, PlanoAnual, 500, p)
	f, _ := CotarPlano(Financas, PlanoAnual, 500, p)
	if g.Total != 360000 || f.Total != 90000 {
		t.Fatalf("contratação: gestão %v, finanças %v", g.Total, f.Total)
	}
	inicio := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	fim := inicio.Add(360 * 24 * time.Hour)
	agora := fim.Add(-175 * 24 * time.Hour) // faltam 6 meses
	c, err := CotarExcedente(100, []PeriodoEmCurso{
		{Modulo: GestaoAcademica, Plano: PlanoAnual, Origem: OrigemPlataforma, Fim: fim, PrecoUnitario: *g.PrecoUnitario},
		{Modulo: Financas, Plano: PlanoAnual, Origem: OrigemPlataforma, Fim: fim, PrecoUnitario: *f.PrecoUnitario},
	}, agora)
	if err != nil || len(c.Linhas) != 2 {
		t.Fatalf("%+v %v", c, err)
	}
	if c.Linhas[0].Modulo != GestaoAcademica || c.Linhas[0].Valor != 18000 || c.Linhas[1].Valor != 9000 || c.Total != 27000 {
		t.Fatalf("excedente: %+v", c)
	}
}

// Exemplo 2: Gestão anual e Finanças mensal, N = 1.200; em fevereiro, E = 100.
func TestExemploPlano2FinancasJaTerminadaNaoPaga(t *testing.T) {
	p := iniciais()
	g, _ := CotarPlano(GestaoAcademica, PlanoAnual, 1200, p)
	f, _ := CotarPlano(Financas, PlanoMensal, 1200, p)
	if g.Total != 432000 || f.Total != 18000 {
		t.Fatalf("contratação: gestão %v, finanças %v", g.Total, f.Total)
	}
	inicio := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	agora := inicio.Add(55 * 24 * time.Hour) // fevereiro: faltam 305 dias → 11 meses
	c, err := CotarExcedente(100, []PeriodoEmCurso{
		{Modulo: GestaoAcademica, Plano: PlanoAnual, Origem: OrigemPlataforma, Fim: inicio.Add(360 * 24 * time.Hour), PrecoUnitario: 30},
		{Modulo: Financas, Plano: PlanoMensal, Origem: OrigemPlataforma, Fim: inicio.Add(30 * 24 * time.Hour), PrecoUnitario: 15},
	}, agora)
	if err != nil || len(c.Linhas) != 1 || c.Linhas[0].Modulo != GestaoAcademica || c.Linhas[0].Valor != 33000 || c.Total != 33000 {
		t.Fatalf("Finanças já terminou e não paga: %+v %v", c, err)
	}
}

func TestExcedenteUsaPrecoCongeladoENuncaOPrecoNovo(t *testing.T) {
	agora := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	c, err := CotarExcedente(10, []PeriodoEmCurso{{Modulo: GestaoAcademica, Plano: PlanoMensal, Origem: OrigemPlataforma, Fim: agora.Add(10 * 24 * time.Hour), PrecoUnitario: 30}}, agora)
	if err != nil || c.Total != 300 {
		t.Fatalf("30 × 10 × 1 mês: %+v %v", c, err)
	}
}

func TestExcedenteSemGestaoPagaEmCursoNaoExiste(t *testing.T) {
	agora := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	fim := agora.Add(10 * 24 * time.Hour)
	casos := map[string][]PeriodoEmCurso{
		"sem períodos":              nil,
		"só Finanças":               {{Modulo: Financas, Plano: PlanoMensal, Origem: OrigemPlataforma, Fim: fim, PrecoUnitario: 15}},
		"Gestão só em demonstração": {{Modulo: GestaoAcademica, Plano: PlanoDemonstracao, Origem: OrigemDemonstracao, Fim: fim}},
		"Gestão já terminada":       {{Modulo: GestaoAcademica, Plano: PlanoMensal, Origem: OrigemPlataforma, Fim: agora.Add(-time.Hour), PrecoUnitario: 30}},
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

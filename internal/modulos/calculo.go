package modulos

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
)

// Precos são os preços vigentes (chave → valor), lidos do banco.
type Precos map[string]float64

// arredondar é a regra monetária única do módulo financeiro (meio centavo para
// longe do zero), a mesma de finance.roundAmount.
func arredondar(v float64) float64 { return math.Round(v*100) / 100 }

var (
	ErrModuloDesconhecido = errors.New("módulo desconhecido")
	ErrPlanoDesconhecido  = errors.New("plano desconhecido para este módulo")
	ErrPlanoGratuito      = errors.New("a demonstração não tem preço nem é contratada")
	ErrLimiteInvalido     = errors.New("o limite de estudantes deve ser um número inteiro maior que zero")
	ErrPrecoAusente       = errors.New("preço vigente não encontrado")
	ErrSemGestaoEmCurso   = errors.New("a Gestão Acadêmica não tem período pago em curso: contrate um plano novo")
	ErrQuantidadeInvalida = errors.New("a quantidade deve ser um número inteiro maior que zero")
	ErrSemModuloCobravel  = errors.New("nenhum módulo com período pago em curso cobra por estudante")
)

func preco(p Precos, chave string) (float64, error) {
	v, ok := p[chave]
	if !ok || v <= 0 {
		return 0, fmt.Errorf("%w: %s", ErrPrecoAusente, chave)
	}
	return v, nil
}

// Cotacao é o preço calculado de um plano. PrecoFixo e PrecoUnitario são os
// preços vigentes NA CONTRATAÇÃO: o período e a cobrança os congelam.
type Cotacao struct {
	Modulo        string   `json:"modulo"`
	Plano         string   `json:"plano"`
	Meses         int      `json:"meses"`
	Dias          int      `json:"dias"`
	Limite        int      `json:"limite,omitempty"`
	ValorMensal   float64  `json:"valor_mensal"`
	Total         float64  `json:"total"`
	PrecoFixo     *float64 `json:"preco_fixo,omitempty"`
	PrecoUnitario *float64 `json:"preco_unitario,omitempty"`
	// Diferencas são as linhas de cobertura cobradas no mesmo pedido (Parte 41).
	// Total é o deste plano; TotalAPagar soma as diferenças.
	Diferencas  []LinhaExcedente `json:"diferencas,omitempty"`
	TotalAPagar float64          `json:"total_a_pagar"`
	// SMS é a quantidade do pacote (só no módulo Comunicação).
	SMS int `json:"sms,omitempty"`
}

// ValorMensal é o valor de um mês do módulo para o limite N.
//   - Gestão Acadêmica: preço fixo se N ≤ 1.000; senão unitário × N.
//   - Finanças, Facturação e Serviços: unitário × N.
func ValorMensal(m Modulo, limite int, p Precos) (valor float64, fixo, unitario *float64, err error) {
	if !m.CobraPorEstudante {
		return 0, nil, nil, fmt.Errorf("o módulo %s não cobra por limite de estudantes", m.ID)
	}
	if limite <= 0 {
		return 0, nil, nil, ErrLimiteInvalido
	}
	u, err := preco(p, m.ChaveUnitario)
	if err != nil {
		return 0, nil, nil, err
	}
	unitario = &u
	if m.Tipo == PrecoPorLimite {
		f, err := preco(p, m.ChaveFixo)
		if err != nil {
			return 0, nil, nil, err
		}
		fixo = &f
		if limite <= LimiteCorteGestao {
			return arredondar(f), fixo, unitario, nil
		}
	}
	return arredondar(u * float64(limite)), fixo, unitario, nil
}

// CotarPlano calcula o total de um plano pago para um limite de estudantes. É a
// conta pura; a cotação de uma academia é CotarContratacao.
func CotarPlano(moduloID, planoID string, limite int, p Precos) (Cotacao, error) {
	m, ok := BuscarModulo(moduloID)
	if !ok {
		return Cotacao{}, ErrModuloDesconhecido
	}
	pl, ok := m.BuscarPlano(planoID)
	if !ok {
		return Cotacao{}, fmt.Errorf("%w: %s", ErrPlanoDesconhecido, planoID)
	}
	if pl.Gratuito {
		return Cotacao{}, ErrPlanoGratuito
	}
	c := Cotacao{Modulo: m.ID, Plano: pl.ID, Meses: pl.Meses, Dias: pl.Dias}
	switch m.Tipo {
	case PrecoPorLimite, PrecoPorEstudante:
		mensal, fixo, unit, err := ValorMensal(m, limite, p)
		if err != nil {
			return Cotacao{}, err
		}
		c.Limite, c.ValorMensal, c.PrecoFixo, c.PrecoUnitario = limite, mensal, fixo, unit
		c.Total = arredondar(mensal * float64(pl.Meses))
	default:
		return Cotacao{}, fmt.Errorf("o módulo %s não se contrata por plano de prazo", m.ID)
	}
	c.TotalAPagar = c.Total
	return c, nil
}

// MesesRestantes são os meses comerciais que faltam: dias restantes ÷ 30,
// arredondando para cima. Um dia parcial conta como dia inteiro.
func MesesRestantes(agora, fim time.Time) int {
	if !fim.After(agora) {
		return 0
	}
	dias := int(math.Ceil(fim.Sub(agora).Hours() / 24))
	return int(math.Ceil(float64(dias) / DiasPorMes))
}

// PeriodoEmCurso é um período PAGO ainda não terminado (em curso ou já
// renovado para depois), como o excedente e a cobertura o veem.
type PeriodoEmCurso struct {
	ID            uuid.UUID // zero = período que o próprio pedido vai criar
	Modulo        string
	Plano         string
	Origem        string
	Inicio        time.Time
	Fim           time.Time
	Limite        int     // vale o período inteiro
	PrecoUnitario float64 // congelado no período (nunca o preço novo)
	// Acrescimos são os aumentos já pagos que só valem num intervalo.
	Acrescimos []Acrescimo
}

// Acrescimo é um aumento de cobertura pago para um intervalo do período: Desde
// nil = desde o início; Ate nil = até ao fim.
type Acrescimo struct {
	Quantidade int        `db:"quantidade" json:"quantidade"`
	Desde      *time.Time `db:"vale_desde" json:"vale_desde,omitempty"`
	Ate        *time.Time `db:"vale_ate" json:"vale_ate,omitempty"`
}

// ValeEm diz se o acréscimo conta no instante t.
func (a Acrescimo) ValeEm(t time.Time) bool {
	return (a.Desde == nil || !a.Desde.After(t)) && (a.Ate == nil || a.Ate.After(t))
}

// LimiteEm é a cobertura do período no instante t.
func (p PeriodoEmCurso) LimiteEm(t time.Time) int {
	n := p.Limite
	for _, a := range p.Acrescimos {
		if a.ValeEm(t) {
			n += a.Quantidade
		}
	}
	return n
}

// LinhaExcedente é a parcela de um período na cobrança única. Quantidade é o que
// o limite do período ganha; QuantidadeCobrada é o que se paga (na Gestão
// Acadêmica, só o que passa de 1.000).
type LinhaExcedente struct {
	Modulo            string  `json:"modulo"`
	Plano             string  `json:"plano"`
	PrecoUnitario     float64 `json:"preco_unitario"`
	Quantidade        int     `json:"quantidade"`
	QuantidadeCobrada int     `json:"quantidade_cobrada"`
	MesesRestantes    int     `json:"meses_restantes"`
	Valor             float64 `json:"valor"`
	PeriodoID         string  `json:"periodo_id,omitempty"`
	PeriodoNovo       bool    `json:"periodo_novo,omitempty"`
	// PeriodoInicio e PeriodoFim identificam na tela o período da linha.
	PeriodoInicio *time.Time `json:"periodo_inicio,omitempty"`
	PeriodoFim    *time.Time `json:"periodo_fim,omitempty"`
	// ValeDesde e ValeAte limitam o acréscimo a um intervalo do período
	// (ausentes = período inteiro).
	ValeDesde *time.Time `json:"vale_desde,omitempty"`
	ValeAte   *time.Time `json:"vale_ate,omitempty"`
}

// CotacaoExcedente é a cobrança única do excedente.
type CotacaoExcedente struct {
	Quantidade      int              `json:"quantidade"`
	LimiteAtual     int              `json:"limite_atual"`
	LimiteNovo      int              `json:"limite_novo"`
	Linhas          []LinhaExcedente `json:"linhas"`
	Total           float64          `json:"total"`
	RequerPagamento bool             `json:"requer_pagamento"`
}

// CotarExcedente aumenta o limite da Gestão Acadêmica paga em curso em
// quantidade estudantes, com os preços congelados:
//   - cada período de Gestão já pago (o em curso e as renovações) fica com o
//     maior entre o limite dele e o novo limite, e paga
//     máx(0, novo − máx(limite dele, 1.000)) pelos meses dele que faltam;
//   - os primeiros 1.000 são o valor fixo;
//   - cada período complementar paga só o que falta cobrir (Parte 41).
//
// Sem Gestão Acadêmica paga em curso não há excedente.
func CotarExcedente(quantidade int, periodos []PeriodoEmCurso, agora time.Time) (CotacaoExcedente, error) {
	if quantidade <= 0 {
		return CotacaoExcedente{}, ErrQuantidadeInvalida
	}
	gestoes := []PeriodoEmCurso{}
	var atual *PeriodoEmCurso
	for _, p := range periodos {
		if p.Modulo == GestaoAcademica && p.Origem != OrigemDemonstracao && p.Fim.After(agora) {
			gestoes = append(gestoes, p)
		}
	}
	sort.SliceStable(gestoes, func(i, j int) bool { return gestoes[i].Inicio.Before(gestoes[j].Inicio) })
	for i := range gestoes {
		if !gestoes[i].Inicio.After(agora) {
			atual = &gestoes[i]
			break
		}
	}
	if atual == nil {
		return CotacaoExcedente{}, ErrSemGestaoEmCurso
	}
	c := CotacaoExcedente{Quantidade: quantidade, LimiteAtual: atual.Limite, LimiteNovo: atual.Limite + quantidade}
	janelas := make([]PeriodoEmCurso, 0, len(gestoes))
	for _, g := range gestoes {
		acrescimo := c.LimiteNovo - g.Limite
		janela := g
		if acrescimo > 0 {
			janela.Limite = c.LimiteNovo
			cobrada := max(0, c.LimiteNovo-max(g.Limite, LimiteCorteGestao))
			meses := MesesRestantes(maisTarde(g.Inicio, agora), g.Fim)
			linha := LinhaExcedente{Modulo: GestaoAcademica, Plano: g.Plano, PrecoUnitario: g.PrecoUnitario, Quantidade: acrescimo,
				QuantidadeCobrada: cobrada, MesesRestantes: meses, Valor: arredondar(g.PrecoUnitario * float64(cobrada) * float64(meses))}
			if g.ID != uuid.Nil {
				inicio, fim := g.Inicio, g.Fim
				linha.PeriodoID, linha.PeriodoInicio, linha.PeriodoFim = g.ID.String(), &inicio, &fim
			}
			c.Linhas = append(c.Linhas, linha)
		}
		janelas = append(janelas, janela)
	}
	c.Linhas = append(c.Linhas, DiferencasDeCobertura(janelas, periodos, agora)...)
	for _, l := range c.Linhas {
		c.Total = arredondar(c.Total + l.Valor)
	}
	c.RequerPagamento = c.Total > 0
	return c, nil
}

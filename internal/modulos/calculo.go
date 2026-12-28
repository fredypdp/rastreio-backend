package modulos

import (
	"errors"
	"fmt"
	"math"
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
	Limite        int
	PrecoUnitario float64 // congelado no período (nunca o preço novo)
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
// quantidade estudantes, com os preços congelados e os meses que faltam:
//   - Gestão Acadêmica: paga só o que passar de 1.000 (os primeiros 1.000 são o
//     valor fixo): máx(0, novo − máx(atual, 1.000));
//   - cada período complementar paga só o que falta cobrir (Parte 41).
//
// Sem Gestão Acadêmica paga em curso não há excedente.
func CotarExcedente(quantidade int, periodos []PeriodoEmCurso, agora time.Time) (CotacaoExcedente, error) {
	if quantidade <= 0 {
		return CotacaoExcedente{}, ErrQuantidadeInvalida
	}
	var gestao *PeriodoEmCurso
	for i, p := range periodos {
		if p.Modulo == GestaoAcademica && p.Origem != OrigemDemonstracao && !p.Inicio.After(agora) && p.Fim.After(agora) {
			gestao = &periodos[i]
			break
		}
	}
	if gestao == nil {
		return CotacaoExcedente{}, ErrSemGestaoEmCurso
	}
	c := CotacaoExcedente{Quantidade: quantidade, LimiteAtual: gestao.Limite, LimiteNovo: gestao.Limite + quantidade}
	cobrada := c.LimiteNovo - max(gestao.Limite, LimiteCorteGestao)
	if cobrada < 0 {
		cobrada = 0
	}
	meses := MesesRestantes(agora, gestao.Fim)
	linha := LinhaExcedente{Modulo: GestaoAcademica, Plano: gestao.Plano, PrecoUnitario: gestao.PrecoUnitario, Quantidade: quantidade,
		QuantidadeCobrada: cobrada, MesesRestantes: meses, Valor: arredondar(gestao.PrecoUnitario * float64(cobrada) * float64(meses))}
	if gestao.ID != uuid.Nil {
		linha.PeriodoID = gestao.ID.String()
	}
	janela := *gestao
	janela.Limite = c.LimiteNovo
	c.Linhas = append([]LinhaExcedente{linha}, DiferencasDeCobertura([]PeriodoEmCurso{janela}, periodos, agora)...)
	for _, l := range c.Linhas {
		c.Total = arredondar(c.Total + l.Valor)
	}
	c.RequerPagamento = c.Total > 0
	return c, nil
}

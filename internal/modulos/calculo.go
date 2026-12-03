package modulos

import (
	"errors"
	"fmt"
	"math"
	"time"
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
	ErrSemGestaoEmCurso   = errors.New("a Gestão Académica não tem período pago em curso: contrate um plano novo")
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
}

// ValorMensal é o valor de um mês do módulo para o limite N.
//   - Gestão Académica: preço fixo se N ≤ 1.000; senão unitário × N.
//   - Finanças e Serviços: unitário × N.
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

// CotarPlano calcula o total de um plano pago. Nos módulos por estudante o
// limite é obrigatório; na Facturação o limite é ignorado (preço fixo).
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
	case PrecoFixoPorPlano:
		v, err := preco(p, pl.ChavePreco)
		if err != nil {
			return Cotacao{}, err
		}
		c.PrecoFixo = &v
		c.Total = arredondar(v)
		c.ValorMensal = arredondar(v / float64(pl.Meses))
	default:
		return Cotacao{}, fmt.Errorf("o módulo %s não se contrata por plano de prazo", m.ID)
	}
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

// PeriodoEmCurso é o que o excedente precisa saber do período de cada módulo.
type PeriodoEmCurso struct {
	Modulo        string
	Plano         string
	Origem        string
	Fim           time.Time
	PrecoUnitario float64 // congelado no período (nunca o preço novo)
}

// LinhaExcedente é a parcela de um módulo na cobrança única do excedente.
type LinhaExcedente struct {
	Modulo         string  `json:"modulo"`
	Plano          string  `json:"plano"`
	PrecoUnitario  float64 `json:"preco_unitario"`
	Quantidade     int     `json:"quantidade"`
	MesesRestantes int     `json:"meses_restantes"`
	Valor          float64 `json:"valor"`
}

// CotacaoExcedente é a cobrança única do excedente (uma linha por módulo).
type CotacaoExcedente struct {
	Quantidade int              `json:"quantidade"`
	Linhas     []LinhaExcedente `json:"linhas"`
	Total      float64          `json:"total"`
}

// CotarExcedente calcula, por módulo que cobra por estudante e tem período
// PAGO em curso, preço unitário congelado × E × meses que faltam. Módulo cujo
// período já terminou não cobra. Sem Gestão Académica paga em curso não há
// excedente; a demonstração não tem preço e não entra.
func CotarExcedente(quantidade int, periodos []PeriodoEmCurso, agora time.Time) (CotacaoExcedente, error) {
	if quantidade <= 0 {
		return CotacaoExcedente{}, ErrQuantidadeInvalida
	}
	c := CotacaoExcedente{Quantidade: quantidade}
	temGestao := false
	for _, m := range Catalogo {
		if !m.CobraPorEstudante {
			continue
		}
		for _, p := range periodos {
			if p.Modulo != m.ID || p.Origem == OrigemDemonstracao || !p.Fim.After(agora) {
				continue
			}
			meses := MesesRestantes(agora, p.Fim)
			l := LinhaExcedente{Modulo: m.ID, Plano: p.Plano, PrecoUnitario: p.PrecoUnitario, Quantidade: quantidade,
				MesesRestantes: meses, Valor: arredondar(p.PrecoUnitario * float64(quantidade) * float64(meses))}
			c.Linhas = append(c.Linhas, l)
			c.Total = arredondar(c.Total + l.Valor)
			if m.ID == GestaoAcademica {
				temGestao = true
			}
			break
		}
	}
	if !temGestao {
		return CotacaoExcedente{}, ErrSemGestaoEmCurso
	}
	return c, nil
}

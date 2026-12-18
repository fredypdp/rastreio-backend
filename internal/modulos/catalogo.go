// Package modulos implementa os módulos vendidos à academia (Parte 9 do Plano
// de Atualizações 1): catálogo no código, preços editáveis pelo FPP, preço por
// limite de estudantes, excedente, demonstração gratuita, períodos de
// assinatura e o bloqueio por módulo.
//
// O catálogo (módulos, recursos, planos e prazos) é definido AQUI, no código.
// O banco guarda só os PREÇOS (tabela modulos_precos), que o administrador FPP
// pode alterar; os valores iniciais vêm deste arquivo.
package modulos

import "sort"

// Identificadores estáveis dos módulos.
const (
	GestaoAcademica = "gestao_academica"
	Financas        = "financas"
	Facturacao      = "facturacao"
	Comunicacao     = "comunicacao"
	Servicos        = "servicos"
)

// Identificadores estáveis dos planos.
const (
	PlanoMensal       = "mensal"
	PlanoTrimestral   = "trimestral"
	PlanoSemestral    = "semestral"
	PlanoAnual        = "anual"
	PlanoDemonstracao = "demonstracao"
)

// Recursos que um plano pode excluir (as rotas os declaram).
const (
	RecursoCadastroEstudantes  = "cadastro_estudantes"
	RecursoCadastroEncarregado = "cadastro_encarregado"
	// RecursoEnvioCredenciais é o envio (e o reenvio) das credenciais de estudantes
	// e encarregados por SMS. Emite SMS por conta do Spuri, por isso a
	// demonstração o deixa de fora (Tarefa 148): o cadastro é permitido e as
	// credenciais ficam pendentes até o módulo ser pago.
	RecursoEnvioCredenciais = "envio_credenciais_estudantes"
)

// LimiteEstudantesDemonstracao é o limite de estudantes ativos durante a
// demonstração gratuita de Gestão Académica (a demonstração não tem limite
// contratado; sem este teto o cadastro seria sempre recusado). (a confirmar)
const LimiteEstudantesDemonstracao = 500

// Origem do período de assinatura.
const (
	OrigemPlataforma    = "plataforma"
	OrigemManual        = "manual"
	OrigemDemonstracao  = "demonstracao"
	DiasPorMes          = 30 // mês comercial
	DiasDemonstracao    = 15 // dias corridos, não mês comercial
	LimiteCorteGestao   = 1000
	CodigoModuloInativo = "modulo_inativo"
	CodigoRecursoIndisp = "recurso_indisponivel"
)

// Situação de um módulo para a academia (Parte 14 do Plano de Atualizações 2). Vai no estado
// (`situacao`) para o front esconder o que a academia nunca usou:
//
//   - ativo: há período vigente; tudo funciona;
//   - consulta: sem período vigente, mas a academia JÁ TEVE período do módulo (qualquer origem,
//     inclusive demonstração e cancelado); consulta passa, ação é recusada;
//   - oculto: a academia NUNCA teve período do módulo; nem a consulta passa.
//
// "Já teve período" é o marcador de uso: toda ação de módulo exige o módulo ativo, logo qualquer
// dado gravado nele nasceu com um período, e os períodos nunca são apagados (só cancelados).
const (
	SituacaoAtivo    = "ativo"
	SituacaoConsulta = "consulta"
	SituacaoOculto   = "oculto"
)

// Chaves dos preços editáveis (modulos_precos.chave).
const (
	ChaveGestaoFixoAte1000    = "gestao_academica.fixo_ate_1000"
	ChaveGestaoPorEstudante   = "gestao_academica.por_estudante"
	ChaveFinancasPorEstudante = "financas.por_estudante"
	ChaveServicosPorEstudante = "servicos.por_estudante"
	ChaveFacturacaoMensal     = "facturacao.mensal"
	ChaveFacturacaoTrimestral = "facturacao.trimestral"
	ChaveFacturacaoSemestral  = "facturacao.semestral"
	ChaveFacturacaoAnual      = "facturacao.anual"
	ChaveSMSBasico            = "comunicacao.sms.basico"
	ChaveSMSStart             = "comunicacao.sms.start"
	ChaveSMSPro               = "comunicacao.sms.pro"
	ChaveSMSProMax            = "comunicacao.sms.pro_max"
	ChaveSMSUltra             = "comunicacao.sms.ultra"
)

// TipoPreco diz como o preço do módulo é calculado.
type TipoPreco string

const (
	PrecoPorLimite    TipoPreco = "por_limite"    // Gestão: fixo até o corte, senão unitário × limite
	PrecoPorEstudante TipoPreco = "por_estudante" // unitário × limite
	PrecoFixoPorPlano TipoPreco = "fixo_por_plano"
	PrecoPacotes      TipoPreco = "pacotes"
)

// Plano é um prazo vendido (ou a demonstração).
type Plano struct {
	ID                string   `json:"id"`
	Nome              string   `json:"nome"`
	Meses             int      `json:"meses,omitempty"`
	Dias              int      `json:"dias"`
	Gratuito          bool     `json:"gratuito"`
	RecursosExcluidos []string `json:"recursos_excluidos"`
	// ChavePreco é o preço fixo do plano (Facturação); vazio nos demais.
	ChavePreco string `json:"-"`
}

// Modulo é um conjunto de recursos vendido à academia.
type Modulo struct {
	ID     string    `json:"id"`
	Nome   string    `json:"nome"`
	Tipo   TipoPreco `json:"tipo_preco"`
	Planos []Plano   `json:"planos"`
	// ChaveUnitario é o preço por estudante (e o do excedente); vazio nos demais.
	ChaveUnitario string `json:"-"`
	// ChaveFixo é o preço fixo até LimiteCorteGestao (só Gestão Académica).
	ChaveFixo string `json:"-"`
	// CobraPorEstudante: o módulo tem limite e entra no excedente.
	CobraPorEstudante bool `json:"cobra_por_estudante"`
}

// Pacote de SMS do módulo Comunicação (a quantidade é do código; o preço por
// SMS é editável).
type Pacote struct {
	ID         string `json:"id"`
	Nome       string `json:"nome"`
	Quantidade int    `json:"quantidade"`
	ChavePreco string `json:"-"`
}

func planosPrazo(meses ...int) []Plano {
	nomes := map[int][2]string{1: {PlanoMensal, "Mensal"}, 3: {PlanoTrimestral, "Trimestral"}, 6: {PlanoSemestral, "Semestral"}, 12: {PlanoAnual, "Anual"}}
	out := make([]Plano, 0, len(meses))
	for _, m := range meses {
		n := nomes[m]
		out = append(out, Plano{ID: n[0], Nome: n[1], Meses: m, Dias: m * DiasPorMes, RecursosExcluidos: []string{}})
	}
	return out
}

func demonstracao() Plano {
	return Plano{ID: PlanoDemonstracao, Nome: "Demonstração gratuita", Dias: DiasDemonstracao, Gratuito: true,
		RecursosExcluidos: []string{RecursoEnvioCredenciais}}
}

func facturacaoPlanos() []Plano {
	p := planosPrazo(1, 3, 6, 12)
	chaves := map[string]string{PlanoMensal: ChaveFacturacaoMensal, PlanoTrimestral: ChaveFacturacaoTrimestral, PlanoSemestral: ChaveFacturacaoSemestral, PlanoAnual: ChaveFacturacaoAnual}
	for i := range p {
		p[i].ChavePreco = chaves[p[i].ID]
	}
	return p
}

// Catalogo é a lista oficial de módulos (ordem de exibição).
var Catalogo = []Modulo{
	{ID: GestaoAcademica, Nome: "Gestão Académica", Tipo: PrecoPorLimite, CobraPorEstudante: true,
		ChaveFixo: ChaveGestaoFixoAte1000, ChaveUnitario: ChaveGestaoPorEstudante,
		Planos: append(planosPrazo(1, 6, 12), demonstracao())},
	{ID: Financas, Nome: "Finanças", Tipo: PrecoPorEstudante, CobraPorEstudante: true, ChaveUnitario: ChaveFinancasPorEstudante,
		Planos: append(planosPrazo(1, 6, 12), demonstracao())},
	{ID: Facturacao, Nome: "Facturação", Tipo: PrecoFixoPorPlano, Planos: facturacaoPlanos()},
	{ID: Comunicacao, Nome: "Comunicação", Tipo: PrecoPacotes},
	{ID: Servicos, Nome: "Serviços", Tipo: PrecoPorEstudante, CobraPorEstudante: true, ChaveUnitario: ChaveServicosPorEstudante,
		Planos: planosPrazo(1, 6, 12)},
}

// PacotesSMS são os pacotes do módulo Comunicação.
var PacotesSMS = []Pacote{
	{ID: "basico", Nome: "SMS Básico", Quantidade: 1000, ChavePreco: ChaveSMSBasico},
	{ID: "start", Nome: "SMS Start", Quantidade: 10000, ChavePreco: ChaveSMSStart},
	{ID: "pro", Nome: "SMS Pro", Quantidade: 30000, ChavePreco: ChaveSMSPro},
	{ID: "pro_max", Nome: "SMS Pro Max", Quantidade: 50000, ChavePreco: ChaveSMSProMax},
	{ID: "ultra", Nome: "SMS Ultra", Quantidade: 500000, ChavePreco: ChaveSMSUltra},
}

// PrecosIniciais são os valores do catálogo, carregados no banco na primeira
// vez; depois disso o banco é a fonte dos preços vigentes.
var PrecosIniciais = map[string]float64{
	ChaveGestaoFixoAte1000:    30000,
	ChaveGestaoPorEstudante:   30,
	ChaveFinancasPorEstudante: 15,
	ChaveServicosPorEstudante: 15,
	ChaveFacturacaoMensal:     5000,
	ChaveFacturacaoTrimestral: 10000,
	ChaveFacturacaoSemestral:  19000,
	ChaveFacturacaoAnual:      35000,
	ChaveSMSBasico:            8.80,
	ChaveSMSStart:             8.80,
	ChaveSMSPro:               7.98,
	ChaveSMSProMax:            7.98,
	ChaveSMSUltra:             7.80,
}

// DescricaoChave descreve cada preço editável (módulo e plano, para telas e e-mails).
func DescricaoChave(chave string) (modulo, descricao string, ok bool) {
	switch chave {
	case ChaveGestaoFixoAte1000:
		return GestaoAcademica, "Gestão Académica: valor mensal fixo até 1.000 estudantes", true
	case ChaveGestaoPorEstudante:
		return GestaoAcademica, "Gestão Académica: valor mensal por estudante (acima de 1.000 e no excedente)", true
	case ChaveFinancasPorEstudante:
		return Financas, "Finanças: valor mensal por estudante", true
	case ChaveServicosPorEstudante:
		return Servicos, "Serviços: valor mensal por estudante", true
	case ChaveFacturacaoMensal:
		return Facturacao, "Facturação: plano mensal", true
	case ChaveFacturacaoTrimestral:
		return Facturacao, "Facturação: plano trimestral", true
	case ChaveFacturacaoSemestral:
		return Facturacao, "Facturação: plano semestral", true
	case ChaveFacturacaoAnual:
		return Facturacao, "Facturação: plano anual", true
	}
	for _, p := range PacotesSMS {
		if p.ChavePreco == chave {
			return Comunicacao, p.Nome + ": preço por SMS", true
		}
	}
	return "", "", false
}

// ChavesDePreco devolve todas as chaves editáveis, em ordem estável.
func ChavesDePreco() []string {
	out := make([]string, 0, len(PrecosIniciais))
	for k := range PrecosIniciais {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// BuscarModulo devolve o módulo do catálogo.
func BuscarModulo(id string) (Modulo, bool) {
	for _, m := range Catalogo {
		if m.ID == id {
			return m, true
		}
	}
	return Modulo{}, false
}

// BuscarPlano devolve o plano do módulo.
func (m Modulo) BuscarPlano(id string) (Plano, bool) {
	for _, p := range m.Planos {
		if p.ID == id {
			return p, true
		}
	}
	return Plano{}, false
}

// Exclui diz se o plano deixa o recurso de fora.
func (p Plano) Exclui(recurso string) bool {
	for _, r := range p.RecursosExcluidos {
		if r == recurso {
			return true
		}
	}
	return false
}

// TemDemonstracao: Gestão Académica e Finanças.
func (m Modulo) TemDemonstracao() bool {
	_, ok := m.BuscarPlano(PlanoDemonstracao)
	return ok
}

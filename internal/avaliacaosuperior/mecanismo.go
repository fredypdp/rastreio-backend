// Package avaliacaosuperior guarda a avaliação final do ensino superior, que é
// fixa no código: cada academia superior tem o seu mecanismo, ligado a ela pelo
// codigo_academia. Nada aqui é configurável pela academia nem pelo admin.
//
// Academia superior sem mecanismo registrado tem o recurso desabilitado: a
// avaliação final não é calculada. Não existe mecanismo padrão.
//
// Para integrar uma instituição, crie um ficheiro neste pacote
// (mecanismo_<codigo>.go) com um init() que chama Registrar, a partir da guia
// de avaliação que ela enviou, com testes dos cálculos da guia.
package avaliacaosuperior

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Categoria é uma categoria de nota do ensino superior.
type Categoria struct {
	Codigo    string
	Nome      string
	Descricao string
}

// Regra é um passo da cadeia de avaliação de um mecanismo. A regra raiz tem
// AplicaSeReprovadoEmType vazio; as seguintes correm só para as cadeiras
// reprovadas no passo indicado.
type Regra struct {
	Type                string
	Nome                string
	NotaMinimaAprovacao float64
	// CategoriasEnvolvidas são exatamente as categorias usadas na Formula.
	CategoriasEnvolvidas []string
	// Formula usa referências [categoria] sem período: o período é o semestre da cadeira.
	Formula                 string
	AplicaSeReprovadoEmType string
	// NotaDespertadora é a categoria cujo lançamento dispara o cálculo desta regra.
	NotaDespertadora        string
	LimiteMateriasPendentes int
}

// Mecanismo é o que cada instituição tem no código.
type Mecanismo struct {
	// CategoriasAdicionais são as provas de recuperação e outras além da base fixa.
	CategoriasAdicionais []Categoria
	Regras               []Regra
}

// Dependencia indica que reprovar em Type ainda não é definitivo na academia,
// porque o mecanismo tem uma avaliação seguinte.
type Dependencia struct {
	CodigoAcademia string
	Type           string
}

var categoriasBase = []Categoria{
	{Codigo: "pp1", Nome: "Prova Parcelar 1"},
	{Codigo: "pp2", Nome: "Prova Parcelar 2"},
	{Codigo: "exame_final", Nome: "Exame Final"},
	{Codigo: "exame_recurso", Nome: "Exame de Recurso"},
}

var (
	mu         sync.RWMutex
	mecanismos = map[string]Mecanismo{}
)

// CategoriasBase devolve as quatro categorias fixas, válidas em todos os semestres.
func CategoriasBase() []Categoria {
	return append([]Categoria(nil), categoriasBase...)
}

// Registrar liga um mecanismo a uma academia. Entra em pânico se o mecanismo for
// inválido ou já existir um para a academia: é erro de programação e tem de
// aparecer no arranque e nos testes. A função devolvida desfaz o registro (testes).
func Registrar(codigoAcademia string, m Mecanismo) (remover func()) {
	codigo := strings.TrimSpace(codigoAcademia)
	if codigo == "" {
		panic("avaliacaosuperior: codigo_academia vazio")
	}
	if err := Validar(m); err != nil {
		panic(fmt.Sprintf("avaliacaosuperior: mecanismo de %s inválido: %v", codigo, err))
	}
	mu.Lock()
	defer mu.Unlock()
	if _, existe := mecanismos[codigo]; existe {
		panic("avaliacaosuperior: mecanismo já registrado para " + codigo)
	}
	mecanismos[codigo] = m
	return func() {
		mu.Lock()
		defer mu.Unlock()
		delete(mecanismos, codigo)
	}
}

// Obter devolve o mecanismo da academia.
func Obter(codigoAcademia string) (Mecanismo, bool) {
	mu.RLock()
	defer mu.RUnlock()
	m, ok := mecanismos[strings.TrimSpace(codigoAcademia)]
	return m, ok
}

// Registrados devolve os códigos das academias com mecanismo, ordenados.
func Registrados() []string {
	mu.RLock()
	defer mu.RUnlock()
	codigos := make([]string, 0, len(mecanismos))
	for codigo := range mecanismos {
		codigos = append(codigos, codigo)
	}
	sort.Strings(codigos)
	return codigos
}

// Categorias devolve a base fixa mais as adicionais do mecanismo da academia.
func Categorias(codigoAcademia string) []Categoria {
	categorias := CategoriasBase()
	if m, ok := Obter(codigoAcademia); ok {
		categorias = append(categorias, m.CategoriasAdicionais...)
	}
	return categorias
}

// Dependencias lista, para todos os mecanismos, os passos cuja reprovação tem
// uma avaliação seguinte.
func Dependencias() []Dependencia {
	var deps []Dependencia
	for _, codigo := range Registrados() {
		m, ok := Obter(codigo)
		if !ok {
			continue
		}
		for _, r := range m.Regras {
			if r.AplicaSeReprovadoEmType != "" {
				deps = append(deps, Dependencia{CodigoAcademia: codigo, Type: r.AplicaSeReprovadoEmType})
			}
		}
	}
	return deps
}

// Validar confere a estrutura do mecanismo: uma única raiz, types únicos,
// cadeia sem ciclos e categorias conhecidas. A sintaxe das fórmulas é conferida
// pelos testes do pacote de avaliações, que tem o interpretador.
func Validar(m Mecanismo) error {
	categorias := map[string]bool{}
	for _, c := range append(CategoriasBase(), m.CategoriasAdicionais...) {
		if strings.TrimSpace(c.Codigo) == "" || strings.TrimSpace(c.Nome) == "" {
			return fmt.Errorf("categoria sem código ou nome")
		}
		if categorias[c.Codigo] {
			return fmt.Errorf("categoria duplicada: %s", c.Codigo)
		}
		categorias[c.Codigo] = true
	}
	regras := map[string]Regra{}
	raizes := 0
	for _, r := range m.Regras {
		if strings.TrimSpace(r.Type) == "" || strings.TrimSpace(r.Formula) == "" {
			return fmt.Errorf("regra sem type ou formula")
		}
		if _, existe := regras[r.Type]; existe {
			return fmt.Errorf("type duplicado: %s", r.Type)
		}
		if r.NotaMinimaAprovacao <= 0 {
			return fmt.Errorf("regra %s sem nota mínima", r.Type)
		}
		if !categorias[r.NotaDespertadora] {
			return fmt.Errorf("regra %s com nota_despertadora desconhecida: %q", r.Type, r.NotaDespertadora)
		}
		for _, c := range r.CategoriasEnvolvidas {
			if !categorias[c] {
				return fmt.Errorf("regra %s usa categoria desconhecida: %s", r.Type, c)
			}
		}
		if r.AplicaSeReprovadoEmType == "" {
			raizes++
		}
		regras[r.Type] = r
	}
	if raizes != 1 {
		return fmt.Errorf("o mecanismo tem de ter exatamente uma regra raiz (tem %d)", raizes)
	}
	for _, r := range m.Regras {
		atual := r
		for passos := 0; atual.AplicaSeReprovadoEmType != ""; passos++ {
			anterior, ok := regras[atual.AplicaSeReprovadoEmType]
			if !ok {
				return fmt.Errorf("regra %s depende de type inexistente: %s", atual.Type, atual.AplicaSeReprovadoEmType)
			}
			if passos > len(regras) {
				return fmt.Errorf("cadeia com ciclo em %s", r.Type)
			}
			atual = anterior
		}
	}
	return nil
}

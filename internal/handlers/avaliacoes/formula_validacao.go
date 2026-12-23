package avaliacoes

// Validação das fórmulas de avaliação final. Desde que a avaliação do superior é
// fixa no código, serve para conferir os mecanismos das academias nos testes.

import (
	"fmt"
	"strings"

	"spuri/internal/handlers/apoio"
	"spuri/internal/utils"
)

func mesmosAnosAcademicos(a, b []string) bool {
	ma := map[string]bool{}
	for _, v := range a {
		v = strings.TrimSpace(v)
		if v != "" {
			ma[v] = true
		}
	}
	mb := map[string]bool{}
	for _, v := range b {
		v = strings.TrimSpace(v)
		if v != "" {
			mb[v] = true
		}
	}
	if len(ma) != len(mb) {
		return false
	}
	for v := range ma {
		if !mb[v] {
			return false
		}
	}
	return true
}

func validarFormulaAvaliacaoPorNivel(nivel, formula string, categorias []string) (string, []string, error) {
	ast, normalized, err := apoio.ParseFormulaAvaliacao(formula)
	if err != nil {
		return "", nil, err
	}
	if err := validarPeriodosFormulaPorNivel(nivel, ast); err != nil {
		return "", nil, err
	}
	extraidas := categoriasFormula(ast)
	if len(categorias) == 0 {
		allowed := map[string]bool{}
		for _, c := range extraidas {
			allowed[c] = true
		}
		if err := validarASTFormula(ast, allowed); err != nil {
			return "", nil, err
		}
		return normalized, extraidas, nil
	}
	allowed := map[string]bool{}
	for _, c := range categorias {
		allowed[strings.TrimSpace(c)] = true
	}
	if err := validarASTFormula(ast, allowed); err != nil {
		return "", nil, err
	}
	if !mesmasCategorias(categorias, extraidas) {
		return "", nil, fmt.Errorf("categorias_envolvidas deve corresponder exatamente às categorias referenciadas na formula")
	}
	return normalized, extraidas, nil
}

func validarPeriodosFormulaPorNivel(nivel string, n *apoio.FormulaAST) error {
	if n == nil {
		return nil
	}
	if n.Kind == apoio.FormulaASTReference {
		if nivel == "superior" && n.Periodo != "" {
			return fmt.Errorf("formula de nivel superior deve referenciar apenas [categoria]; o periodo é inferido pela matéria avaliada")
		}
		if nivel != "superior" && n.Periodo == "" {
			return fmt.Errorf("formula de nivel %s deve informar periodo em cada referência, no formato [categoria,periodo]", nivel)
		}
	}
	if err := validarPeriodosFormulaPorNivel(nivel, n.Left); err != nil {
		return err
	}
	return validarPeriodosFormulaPorNivel(nivel, n.Right)
}

func validarFormulaAvaliacao(formula string, categorias []string) (string, []string, error) {
	ast, normalized, err := apoio.ParseFormulaAvaliacao(formula)
	if err != nil {
		return "", nil, err
	}
	if err := validarPeriodosFormulaPorNivel("fundamental", ast); err != nil {
		return "", nil, err
	}
	extraidas := categoriasFormula(ast)
	if len(categorias) == 0 {
		allowed := map[string]bool{}
		for _, c := range extraidas {
			allowed[c] = true
		}
		if err := validarASTFormula(ast, allowed); err != nil {
			return "", nil, err
		}
		return normalized, extraidas, nil
	}
	allowed := map[string]bool{}
	for _, c := range categorias {
		allowed[strings.TrimSpace(c)] = true
	}
	if err := validarASTFormula(ast, allowed); err != nil {
		return "", nil, err
	}
	if !mesmasCategorias(categorias, extraidas) {
		return "", nil, fmt.Errorf("categorias_envolvidas deve corresponder exatamente às categorias referenciadas na formula")
	}
	return normalized, extraidas, nil
}

func categoriasFormula(ast *apoio.FormulaAST) []string {
	vistos := map[string]bool{}
	var out []string
	var walk func(*apoio.FormulaAST)
	walk = func(n *apoio.FormulaAST) {
		if n == nil {
			return
		}
		if n.Kind == apoio.FormulaASTReference {
			if !vistos[n.Categoria] {
				vistos[n.Categoria] = true
				out = append(out, n.Categoria)
			}
			return
		}
		walk(n.Left)
		walk(n.Right)
	}
	walk(ast)
	return out
}

func mesmasCategorias(a, b []string) bool { return mesmosAnosAcademicos(a, b) }

func validarASTFormula(n *apoio.FormulaAST, cats map[string]bool) error {
	switch n.Kind {
	case apoio.FormulaASTNumber:
		if n.Value < 0 {
			return fmt.Errorf("constantes negativas não são permitidas")
		}
	case apoio.FormulaASTReference:
		if !cats[n.Categoria] {
			return fmt.Errorf("categoria %s não está em categorias_envolvidas", n.Categoria)
		}
		if n.Periodo != "" {
			if err := utils.ValidatePeriodo(n.Periodo); err != nil {
				return fmt.Errorf("periodo inválido na formula: %s", n.Periodo)
			}
		}
	case apoio.FormulaASTBinary:
		if n.Op == '/' && n.Right.Kind == apoio.FormulaASTNumber && n.Right.Value == 0 {
			return fmt.Errorf("divisão por zero não permitida")
		}
		if err := validarASTFormula(n.Left, cats); err != nil {
			return err
		}
		if err := validarASTFormula(n.Right, cats); err != nil {
			return err
		}
	}
	return nil
}

func formulaContemPeriodo(n *apoio.FormulaAST, periodoAtual string) bool {
	if n == nil {
		return false
	}
	if n.Kind == apoio.FormulaASTReference {
		return n.Periodo == periodoAtual
	}
	return formulaContemPeriodo(n.Left, periodoAtual) || formulaContemPeriodo(n.Right, periodoAtual)
}

func validarFormulaSuperiorContemPeriodo(formula string, periodoAtual string) error {
	ast, _, err := apoio.ParseFormulaAvaliacao(formula)
	if err != nil {
		return err
	}
	if !formulaContemPeriodo(ast, periodoAtual) {
		return fmt.Errorf("formula superior deve incluir o periodo atual %s", periodoAtual)
	}
	return nil
}

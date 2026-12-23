package avaliacoes

import (
	"testing"

	"spuri/internal/avaliacaosuperior"
)

// Guarda: toda fórmula de mecanismo registrado no código tem de ser interpretável
// e declarar exatamente as categorias que usa.
func TestMecanismosSuperioresTemFormulasValidas(t *testing.T) {
	for _, codigo := range avaliacaosuperior.Registrados() {
		m, _ := avaliacaosuperior.Obter(codigo)
		for _, r := range m.Regras {
			if _, _, err := validarFormulaAvaliacaoPorNivel("superior", r.Formula, r.CategoriasEnvolvidas); err != nil {
				t.Errorf("%s/%s: %v", codigo, r.Type, err)
			}
		}
	}
}

package termos

import "testing"

func TestAplicarPorNivel(t *testing.T) {
	casos := []struct{ nivel, entrada, quer string }{
		{"escola", "matéria não pertence a esta academia", "disciplina não pertence a esta academia"},
		{"escolar", "Materia nao pertence a esta academia", "Disciplina nao pertence a esta academia"},
		{"superior", "Atualize o curso antes de criar materias superiores", "Atualize o curso antes de criar cadeiras superiores"},
		{"superior", "Matérias do curso", "Cadeiras do curso"},
		{"superior", "a matéria disciplinar já está ativa", "a cadeira já está ativa"},
		{"escolar", "Matéria Disciplinar", "Disciplina"},
		{"escolar", "matérias disciplinares ativas", "disciplinas ativas"},
		{"", "matéria inválida", "disciplina/cadeira inválida"},
		{"", "Matérias", "Disciplinas/Cadeiras"},
		{"escolar", "a nota da matéria 'Matemática' (matéria 2)", "a nota da disciplina 'Matemática' (disciplina 2)"},
	}
	for _, c := range casos {
		if got := Aplicar(c.nivel, c.entrada); got != c.quer {
			t.Errorf("Aplicar(%q, %q) = %q; esperava %q", c.nivel, c.entrada, got, c.quer)
		}
	}
}

// O glossário é só de exibição: identificadores, rotas e palavras parecidas ficam.
func TestAplicarNaoMexeEmIdentificadores(t *testing.T) {
	intactos := []string{
		"materia_id é obrigatório",
		"materias_aplicaveis deve informar ano_academico",
		"defina-o no POST /academia/materia",
		"GET /academia/materias",
		"MateriaDisciplinar",
		"material de apoio",
		"materialização",
		"curso.materia.nome",
		"sem nenhum dos termos",
	}
	for _, in := range intactos {
		if got := Aplicar("superior", in); got != in {
			t.Errorf("não devia mudar: %q virou %q", in, got)
		}
	}
}

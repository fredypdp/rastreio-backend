package avaliacaosuperior

import "testing"

func exemplo() Mecanismo {
	return Mecanismo{Regras: []Regra{
		{Type: "normal", NotaMinimaAprovacao: 10, CategoriasEnvolvidas: []string{"pp1", "pp2"}, Formula: "(([pp1]+[pp2])/2)", NotaDespertadora: "pp2"},
		{Type: "exame_recurso", NotaMinimaAprovacao: 10, CategoriasEnvolvidas: []string{"exame_recurso"}, Formula: "[exame_recurso]", NotaDespertadora: "exame_recurso", AplicaSeReprovadoEmType: "normal"},
	}}
}

func TestAcademiaSemMecanismoNaoTemPadraoSilencioso(t *testing.T) {
	if _, ok := Obter("NAO-EXISTE"); ok {
		t.Fatal("academia sem mecanismo não pode receber um padrão")
	}
	if got := Categorias("NAO-EXISTE"); len(got) != 4 || got[0].Codigo != "pp1" || got[3].Codigo != "exame_recurso" {
		t.Fatalf("categorias base inesperadas: %+v", got)
	}
}

func TestRegistrarAcrescentaCategoriasEDependencias(t *testing.T) {
	m := exemplo()
	m.CategoriasAdicionais = []Categoria{{Codigo: "recuperacao_1", Nome: "Recuperação 1"}}
	remover := Registrar("SUP-1", m)
	defer remover()
	if got := Categorias("SUP-1"); len(got) != 5 || got[4].Codigo != "recuperacao_1" {
		t.Fatalf("categorias: %+v", got)
	}
	deps := Dependencias()
	if len(deps) != 1 || deps[0] != (Dependencia{CodigoAcademia: "SUP-1", Type: "normal"}) {
		t.Fatalf("dependências: %+v", deps)
	}
	remover()
	if _, ok := Obter("SUP-1"); ok {
		t.Fatal("remover não desfez o registro")
	}
}

func TestValidarRejeitaMecanismosInvalidos(t *testing.T) {
	casos := map[string]func(*Mecanismo){
		"duas raizes":            func(m *Mecanismo) { m.Regras[1].AplicaSeReprovadoEmType = "" },
		"sem raiz":               func(m *Mecanismo) { m.Regras[0].AplicaSeReprovadoEmType = "exame_recurso" },
		"dependencia inexiste":   func(m *Mecanismo) { m.Regras[1].AplicaSeReprovadoEmType = "outra" },
		"type duplicado":         func(m *Mecanismo) { m.Regras[1].Type = "normal" },
		"categoria desconhecida": func(m *Mecanismo) { m.Regras[0].CategoriasEnvolvidas = []string{"pp3"} },
		"sem nota despertadora":  func(m *Mecanismo) { m.Regras[0].NotaDespertadora = "" },
		"categoria repetida":     func(m *Mecanismo) { m.CategoriasAdicionais = []Categoria{{Codigo: "pp1", Nome: "x"}} },
		"sem regras":             func(m *Mecanismo) { m.Regras = nil },
	}
	if err := Validar(exemplo()); err != nil {
		t.Fatalf("exemplo devia ser válido: %v", err)
	}
	for nome, estragar := range casos {
		m := exemplo()
		estragar(&m)
		if Validar(m) == nil {
			t.Errorf("%s: devia ser rejeitado", nome)
		}
	}
}

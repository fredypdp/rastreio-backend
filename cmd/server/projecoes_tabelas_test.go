package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"spuri/internal/db"
	"spuri/internal/projections"
)

// Regra 18 (Parte 2B, entrega 2B-0): toda projeção declara as tabelas que o
// seu Rebuild apaga; nenhuma projeção reconstruível toca tabela CRUD, salvo a
// projeção de efeito declarada. Estes testes não precisam de banco: leem a
// lista REAL de produção (registrarProjecoes) e o código-fonte de cada Rebuild.

func projecoesRegistradasParaTeste(t *testing.T) map[string]projections.Projection {
	t.Helper()
	pm := projections.NewManager(nil)
	registrarProjecoes(pm, nil)
	regs := pm.RegisteredProjections()
	if len(regs) < 10 {
		t.Fatalf("só %d projeções registradas: a lista de produção não foi lida", len(regs))
	}
	return regs
}

func conjunto(ss []string) map[string]bool {
	m := make(map[string]bool, len(ss))
	for _, s := range ss {
		m[s] = true
	}
	return m
}

func ordenado(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestTodaProjecaoRegistradaDeclaraSuasTabelas(t *testing.T) {
	for nome, p := range projecoesRegistradasParaTeste(t) {
		if _, ok := p.(projections.DeclaraTabelas); !ok {
			t.Errorf("projeção %q (%T) não declara TabelasReconstruidas (regra 18)", nome, p)
		}
	}
}

// Nenhuma projeção reconstruível declara tabela CRUD; só a projeção de efeito
// mexe nelas, e a lista de projeções de efeito é fechada.
func TestNenhumaProjecaoReconstruivelDeclaraTabelaCRUD(t *testing.T) {
	crud := conjunto(db.TabelasCRUD)
	efeitosPermitidos := map[string]bool{"turmas": true}

	vistas := map[string]string{}
	for nome, p := range projecoesRegistradasParaTeste(t) {
		d, ok := p.(projections.DeclaraTabelas)
		if !ok {
			continue // o teste acima já acusa
		}
		for _, tabela := range d.TabelasReconstruidas() {
			if crud[tabela] {
				t.Errorf("projeção %q reconstrói a tabela CRUD %q: o Rebuild apagaria o registro oficial (regra 18)", nome, tabela)
			}
			if outra, dup := vistas[tabela]; dup {
				t.Errorf("a tabela %q é reconstruída por duas projeções: %q e %q", tabela, outra, nome)
			}
			vistas[tabela] = nome
		}
		if ef, ok := p.(projections.ProjecaoDeEfeito); ok {
			if !efeitosPermitidos[nome] {
				t.Errorf("projeção %q se declara de efeito, mas a lista fechada é %v (regra 18: a exceção é só a avaliação final em turmas)", nome, ordenado(efeitosPermitidos))
			}
			if len(ef.TabelasReconstruidas()) != 0 {
				t.Errorf("projeção de efeito %q não pode reconstruir tabelas: %v", nome, ef.TabelasReconstruidas())
			}
			for _, tabela := range ef.TabelasCRUDAfetadas() {
				if !crud[tabela] {
					t.Errorf("projeção de efeito %q declara %q, que não é tabela CRUD", nome, tabela)
				}
			}
		} else if efeitosPermitidos[nome] {
			t.Errorf("projeção %q deveria ser a de efeito (ProjecaoDeEfeito)", nome)
		}
	}
}

var (
	reTruncate = regexp.MustCompile(`(?is)TRUNCATE\s+(?:TABLE\s+)?([a-z0-9_,\s]+?)(?:\s+CASCADE|\s+RESTART\s+IDENTITY|\s*;|\s*$)`)
	reDelete   = regexp.MustCompile(`(?is)DELETE\s+FROM\s+([a-z0-9_]+)\s*(?:;|$)`)
)

// tabelasApagadasNoFonte devolve, por tipo (receiver), as tabelas que algum
// método do tipo esvazia: TRUNCATE ou DELETE FROM sem WHERE, em qualquer string
// literal dentro do método. DELETE com WHERE (remoção por linha no Handle) não
// conta: não é reconstrução.
func tabelasApagadasNoFonte(t *testing.T, dir string) map[string]map[string]bool {
	t.Helper()
	out := map[string]map[string]bool{}
	fset := token.NewFileSet()
	arquivos, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	if len(arquivos) == 0 {
		t.Fatalf("sem fontes em %s", dir)
	}
	for _, arq := range arquivos {
		if strings.HasSuffix(arq, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, arq, nil, 0)
		if err != nil {
			t.Fatalf("ler %s: %v", arq, err)
		}
		for _, d := range af.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Body == nil || len(fn.Recv.List) == 0 {
				continue
			}
			var tipo string
			switch r := fn.Recv.List[0].Type.(type) {
			case *ast.StarExpr:
				if id, ok := r.X.(*ast.Ident); ok {
					tipo = id.Name
				}
			case *ast.Ident:
				tipo = r.Name
			}
			if tipo == "" {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				sql, err := strconv.Unquote(lit.Value)
				if err != nil {
					return true
				}
				adicionar := func(tabela string) {
					tabela = strings.TrimSpace(tabela)
					if tabela == "" {
						return
					}
					if out[tipo] == nil {
						out[tipo] = map[string]bool{}
					}
					out[tipo][tabela] = true
				}
				for _, m := range reTruncate.FindAllStringSubmatch(sql, -1) {
					for _, tabela := range strings.Split(m[1], ",") {
						adicionar(strings.Fields(tabela + " ")[0])
					}
				}
				for _, m := range reDelete.FindAllStringSubmatch(sql, -1) {
					adicionar(m[1])
				}
				return true
			})
		}
	}
	return out
}

// A declaração tem de bater com o código: o que o Rebuild apaga é o que a
// projeção declara. Uma projeção nova (ou uma tabela nova num Rebuild antigo)
// que não atualize a declaração falha aqui.
func TestDeclaracaoDeTabelasBateComOCodigoDoRebuild(t *testing.T) {
	fonte := tabelasApagadasNoFonte(t, "../../internal/projections")
	for nome, p := range projecoesRegistradasParaTeste(t) {
		d, ok := p.(projections.DeclaraTabelas)
		if !ok {
			continue
		}
		tipo := reflect.TypeOf(p).Elem().Name()
		declaradas := conjunto(d.TabelasReconstruidas())
		noCodigo := fonte[tipo]
		if noCodigo == nil {
			noCodigo = map[string]bool{}
		}
		if !reflect.DeepEqual(ordenado(declaradas), ordenado(noCodigo)) {
			t.Errorf("projeção %q (%s): o código esvazia %v mas a declaração diz %v",
				nome, tipo, ordenado(noCodigo), ordenado(declaradas))
		}
	}
}

// Nenhum Rebuild do código esvazia tabela CRUD, mesmo que a declaração minta.
func TestNenhumRebuildEsvaziaTabelaCRUDNoCodigo(t *testing.T) {
	crud := conjunto(db.TabelasCRUD)
	for tipo, tabelas := range tabelasApagadasNoFonte(t, "../../internal/projections") {
		for tabela := range tabelas {
			if crud[tabela] {
				t.Errorf("%s esvazia a tabela CRUD %s", tipo, tabela)
			}
		}
	}
}

var _ = os.Getenv

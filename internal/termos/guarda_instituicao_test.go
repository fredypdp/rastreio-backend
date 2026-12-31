package termos

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Nos textos que o utilizador lê usa-se "instituição"; "academia" é o termo técnico (tipo de conta,
// campos, rotas, agregado do ledger). O guarda olha só as FRASES (literais com espaço) fora dos logs.
// "academia" colada a um identificador ou entre aspas (um valor aceite por um campo) não conta.
var academiaEmTexto = regexp.MustCompile(`(?i)(^|[^\w/\-.=?&#@'])academias?($|[^\w\-='])`)

// Texto que não chega ao utilizador: comandos, apoio de testes, armazenamento e projeções (erros
// operacionais), registos de depuração e SQL.
var (
	pastasInternas = []string{"cmd/migrar-credenciais/", "internal/handlers/testsupport/", "internal/db/", "internal/projections/"}
	ehSQL          = regexp.MustCompile(`\b(SELECT|INSERT INTO|DELETE FROM|CREATE |ALTER |FROM |JOIN |WHERE )\b`)
)

func ehLog(f ast.Expr) bool {
	s, ok := f.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && (x.Name == "log" || x.Name == "slog" || s.Sel.Name == "Debugf")
}

func TestGuardaNenhumaFraseDizAcademia(t *testing.T) {
	raiz := filepath.Join("..", "..")
	fset := token.NewFileSet()
	var achados []string
	err := filepath.WalkDir(raiz, func(caminho string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "node_modules" || n == "docs" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(caminho, ".go") || strings.HasSuffix(caminho, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(raiz, caminho)
		for _, p := range pastasInternas {
			if strings.HasPrefix(filepath.ToSlash(rel), p) {
				return nil
			}
		}
		f, err := parser.ParseFile(fset, caminho, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && ehLog(c.Fun) {
				return false
			}
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil || !strings.ContainsAny(strings.TrimSpace(s), " \n") || ehSQL.MatchString(s) {
				return true
			}
			// A única frase em que "academia" é o próprio valor que o campo aceita.
			if strings.Contains(s, "valores aceitos são academia") {
				return true
			}
			if academiaEmTexto.MatchString(s) {
				achados = append(achados, fset.Position(lit.Pos()).String()+": "+strings.TrimSpace(s))
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(achados) > 0 {
		t.Fatalf("texto para o utilizador com \"academia\" (escreva \"instituição\"):\n  %s", strings.Join(achados, "\n  "))
	}
}

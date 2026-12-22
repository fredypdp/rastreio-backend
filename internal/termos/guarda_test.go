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

// Teste-guarda da Parte 12: os termos antigos não voltam em texto que o sistema
// escreve por conta própria (e-mails, SMS, PDFs, guias, mensagens).
//
//   - "plataforma de gestão" é "sistema de gestão" em todo texto visível;
//   - "matéria disciplinar" nunca aparece escrito: o texto passa pelo glossário
//     (Disciplina ou Cadeira, pelo nível da academia), e "matéria" sozinha só
//     pode estar num texto que passa pelos responders de erro ou por termos.Para.
//
// Exceções (identificadores, rotas, comentários) não entram: o guarda olha só
// literais de texto com espaço, em arquivos que não são de teste.
var proibidos = regexp.MustCompile(`(?i)plataforma\s+de\s+gest|mat[eé]rias?\s+disciplinar`)

func TestGuardaNenhumTextoUsaOsTermosAntigos(t *testing.T) {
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
		f, err := parser.ParseFile(fset, caminho, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			if proibidos.MatchString(s) {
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
		t.Fatalf("termos antigos em texto do sistema (use \"sistema de gestão\" e o glossário Disciplina/Cadeira):\n  %s", strings.Join(achados, "\n  "))
	}
}

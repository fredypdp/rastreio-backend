package services

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Plano 2, Parte 48: nenhuma senha vai por e-mail. Guarda de código: nenhuma
// função que envia e-mail recebe uma senha.
func TestNenhumaFuncaoDeEmailRecebeSenha(t *testing.T) {
	ficheiros, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	proibido := regexp.MustCompile(`(?i)senha|password`)
	// "password reset" é o envio do LINK de recuperação (leva um token, não senha).
	remetentes := 0
	fs := token.NewFileSet()
	for _, f := range ficheiros {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		arvore, err := parser.ParseFile(fs, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range arvore.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			envia := false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					if id, ok := c.Fun.(*ast.Ident); ok && strings.HasPrefix(id.Name, "sendBrevoEmail") {
						envia = true
					}
				}
				return true
			})
			if !envia || strings.HasPrefix(fn.Name.Name, "sendBrevoEmail") {
				continue
			}
			remetentes++
			for _, campo := range fn.Type.Params.List {
				// Um bool como senhaPropria não transporta a senha.
				if id, ok := campo.Type.(*ast.Ident); ok && id.Name == "bool" {
					continue
				}
				for _, nome := range campo.Names {
					if proibido.MatchString(nome.Name) {
						t.Errorf("%s: %s envia e-mail e recebe %q: senha não vai por e-mail (Parte 48)", f, fn.Name.Name, nome.Name)
					}
				}
			}
		}
	}
	if remetentes < 5 {
		t.Fatalf("o guarda só encontrou %d funções que enviam e-mail: deixou de funcionar", remetentes)
	}
}

func TestEmailDeAtivacaoLevaNomeCodigoELinkSemAncora(t *testing.T) {
	var corpo struct {
		Subject string `json:"subject"`
		Texto   string `json:"textContent"`
		HTML    string `json:"htmlContent"`
	}
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &corpo)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"messageId":"x"}`))
	}))
	defer servidor.Close()
	anterior := BrevoAPIURL
	BrevoAPIURL = servidor.URL
	defer func() { BrevoAPIURL = anterior }()
	t.Setenv("BREVO_API_KEY", "xkeysib-teste")
	t.Setenv("EMAIL_FROM", "spuri@example.com")
	t.Setenv("FRONTEND_URL", "https://painel.exemplo.co.ao/")

	if err := NewEmailService(nil).EnviarLinkDeAtivacao("ana@example.com", "Ana <b>", "AB123456", "CHAVE_abc-123", false); err != nil {
		t.Fatal(err)
	}
	const link = "https://painel.exemplo.co.ao/ativar-conta#CHAVE_abc-123"
	for nome, parte := range map[string]string{"texto": corpo.Texto, "html": corpo.HTML} {
		for _, quer := range []string{link, "AB123456", "72 horas"} {
			if !strings.Contains(parte, quer) {
				t.Errorf("%s sem %q", nome, quer)
			}
		}
		if regexp.MustCompile(`(?i)senha tempor`).MatchString(parte) {
			t.Errorf("%s fala de senha temporária", nome)
		}
	}
	// O Brevo reescreve <a href>: a chave não pode estar num link clicável.
	if regexp.MustCompile(`(?i)href="[^"]*CHAVE_abc-123`).MatchString(corpo.HTML) {
		t.Error("o link de ativação não pode ir num <a href>")
	}
	if strings.Contains(corpo.HTML, "Ana <b>") {
		t.Error("o nome não foi escapado")
	}
}

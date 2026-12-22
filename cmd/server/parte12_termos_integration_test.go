package main

import (
	"net/http"
	"strings"
	"testing"

	"spuri/internal/middleware"
)

// Plano de Atualizações 2, Parte 12 — o termo vem do nível da academia:
// "Disciplina" (escolar) ou "Cadeira" (superior), em todo texto que a API
// devolve. Rotas e campos (materia) não mudam.
func TestParte12GlossarioPorNivelDaAcademia(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	// A academia escolar é a do fixture; a outra passa a ser de ensino superior
	// (a constraint exige nivel_escolar nulo nesse caso).
	if _, err := fx.client.DB().Exec(`UPDATE projection_academias SET nivel = 'superior', nivel_escolar = NULL WHERE codigo_academia = $1`, fx.outraAcademia.CodigoAcademia); err != nil {
		t.Fatal(err)
	}
	registrarResolvedorDeTermos(fx.client) // limpa o cache do nível
	tokB, _ := middleware.GenerateToken(fx.outraAcademia.ID, "academia")

	mensagem := func(token, metodo, caminho string) string {
		t.Helper()
		rec, resp := chamarJSON(fx, metodo, caminho, token, nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s: esperava 400, veio %d %s", metodo, caminho, rec.Code, rec.Body.String())
		}
		m, _ := resp["message"].(string)
		return m
	}
	// Erro de validação com "materia" no texto: a rota segue /academia/materia.
	if m := mensagem(fx.token, http.MethodPut, "/academia/materia/nao-e-uuid/ativar"); !strings.Contains(m, "disciplina") || strings.Contains(strings.ToLower(m), "mat") {
		t.Fatalf("academia escolar deveria ler \"disciplina\": %q", m)
	}
	if m := mensagem(tokB, http.MethodPut, "/academia/materia/nao-e-uuid/ativar"); !strings.Contains(m, "cadeira") || strings.Contains(strings.ToLower(m), "mat") {
		t.Fatalf("academia superior deveria ler \"cadeira\": %q", m)
	}

	// O secretário trabalha em nome da academia: o mesmo termo dela.
	_, _, tokSecB := criarSecretario(t, comToken(fx, tokB), sms, []string{"materias.gerir"})
	if m := mensagem(tokSecB, http.MethodPut, "/academia/materia/nao-e-uuid/ativar"); !strings.Contains(m, "cadeira") {
		t.Fatalf("o secretário da academia superior deveria ler \"cadeira\": %q", m)
	}

	// O catálogo de permissões também segue o nível.
	rotulo := func(token string) string {
		t.Helper()
		rec, resp := chamarJSON(fx, http.MethodGet, "/academia/permissoes", token, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("permissões: %d %s", rec.Code, rec.Body.String())
		}
		itens, _ := resp["data"].([]any)
		for _, it := range itens {
			if p, _ := it.(map[string]any); p["chave"] == "materias.gerir" {
				return p["rotulo"].(string) + " | " + p["grupo"].(string)
			}
		}
		t.Fatalf("materias.gerir não está no catálogo")
		return ""
	}
	if r := rotulo(fx.token); r != "Gerir disciplinas | Disciplinas" {
		t.Fatalf("catálogo da academia escolar: %q", r)
	}
	if r := rotulo(tokB); r != "Gerir cadeiras | Cadeiras" {
		t.Fatalf("catálogo da academia superior: %q", r)
	}
}

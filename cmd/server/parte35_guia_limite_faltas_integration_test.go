package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

// Plano 2, Parte 35: o Guia de Configuração ganha o passo opcional do limite de
// faltas, concluído quando há limite definido; os outros passos não mudam com ele.
func TestConfiguracaoStatusPassoOpcionalDoLimiteDeFaltas(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fx := setupTurmaVinculoIntegration(t)
	passos := func() (map[string]any, string) {
		t.Helper()
		code, st := statusDe(t, fx, http.MethodGet, "/academia/configuracao-status", fx.token, nil)
		if code != http.StatusOK {
			t.Fatalf("configuracao-status: %d %v", code, st)
		}
		s, _ := dataMap(st)["steps"].(map[string]any)
		passo, _ := s["limite-faltas"].(map[string]any)
		delete(s, "limite-faltas")
		if passo == nil || passo["opcional"] != true {
			t.Fatalf("passo limite-faltas em falta ou sem selo opcional: %v", st)
		}
		ano, _ := s["ano-letivo"].(map[string]any)
		if ano == nil {
			t.Fatalf("passos obrigatórios em falta: %v", st)
		}
		bruto, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		return passo, string(bruto)
	}

	passo, antes := passos()
	if passo["completed"] != false {
		t.Fatalf("sem limite o passo está por fazer: %v", passo)
	}
	code, body := statusDe(t, fx, http.MethodPut, "/academia/faltas/configuracao", fx.token, map[string]any{"limite_faltas_por_periodo": 900})
	if code != http.StatusOK {
		t.Fatalf("definir limite acima de 500: %d %v", code, body)
	}
	passo, depois := passos()
	if passo["completed"] != true {
		t.Fatalf("com limite o passo está concluído: %v", passo)
	}
	if antes != depois {
		t.Fatalf("o passo opcional não pode mudar os outros: %s != %s", antes, depois)
	}
}

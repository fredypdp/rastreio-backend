package modulos_test

import (
	"context"
	"encoding/json"
	"testing"
)

// Parte 29-3: uma academia sem nenhum período de módulo recebia
// `"periodos": null` (slice nil do Go) e a página de assinatura quebrava com
// "Cannot read properties of null (reading 'length')". O serviço passa a
// devolver sempre uma lista, e a lista vazia serializa como [].
func TestPeriodosDaAcademiaSemPeriodoSerializaComoListaVazia(t *testing.T) {
	s, c := ambiente(t)
	_, cod := novaAcademia(t, c, "ativo")

	ps, err := s.PeriodosDaAcademia(context.Background(), cod)
	if err != nil {
		t.Fatal(err)
	}
	if ps == nil {
		t.Fatal("PeriodosDaAcademia devolveu nil: o JSON sairia como null")
	}
	b, err := json.Marshal(map[string]any{"periodos": ps})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"periodos":[]}` {
		t.Fatalf("esperava {\"periodos\":[]}, veio %s", b)
	}
}

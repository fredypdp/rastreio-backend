package projections

import (
	"reflect"
	"testing"
)

func TestAvaliacoesAnuladasNoMotivo(t *testing.T) {
	casos := []struct {
		motivo string
		want   []string
	}{
		{MontarMotivoRecalculo("nota_corrigida, falta_lancada", []string{"normal reprovado (8.00)", "exame_recurso aprovado (11.00)"}, []string{"normal aprovado (12.00)"}), []string{"exame_recurso"}},
		{MontarMotivoRecalculo("nota_corrigida", []string{"normal aprovado (15.00)"}, []string{"normal reprovado (8.00)"}), nil},
		{MontarMotivoRecalculo("nota_lancada", []string{"normal reprovado (8.00)"}, []string{"normal reprovado (8.00)", "exame_recurso aprovado (10.00)"}), nil},
		{"Recálculo automático (nota_corrigida): normal aprovado (14.00) → normal reprovado (8.00)", nil},
		{"", nil},
	}
	for _, c := range casos {
		if got := AvaliacoesAnuladasNoMotivo(c.motivo); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v want %v", c.motivo, got, c.want)
		}
	}
}

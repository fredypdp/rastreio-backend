package apoio

import (
	"encoding/json"
	"strings"
	"testing"
)

// Nenhum detalhe interno (ambiente, provedor, configuração) sai na resposta.
func TestResultadoCredenciaisNaoExpoeMotivoInterno(t *testing.T) {
	for _, interno := range []string{MotivoAmbienteNaoProducao, motivoProvedorNaoConfigurado, MotivoCanalEmailIndisponivel, "qualquer_coisa_nova"} {
		b, err := json.Marshal(ResultadoCredenciais{Canal: "email", Motivo: interno})
		if err != nil || !strings.Contains(string(b), `"motivo":"falha_envio"`) || strings.Contains(string(b), interno) {
			t.Errorf("%s: %s (%v)", interno, b, err)
		}
	}
	for _, publico := range []string{motivoEmFila, motivoTelefoneInvalido, MotivoFalhaEnvio, MotivoDemonstracaoCredenciaisPendentes, MotivoContaAindaNaoDisponivel} {
		b, _ := json.Marshal(ResultadoCredenciais{Canal: "sms", Motivo: publico})
		if !strings.Contains(string(b), `"motivo":"`+publico+`"`) {
			t.Errorf("%s deveria passar: %s", publico, b)
		}
	}
}

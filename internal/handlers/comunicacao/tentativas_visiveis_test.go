package comunicacao

import (
	"testing"

	"spuri/internal/notificacoes"
)

func TestTentativasVisiveisEscondemOErroDoProvedor(t *testing.T) {
	original := []notificacoes.Tentativa{{Provedor: "GOSMS", ErroCodigo: "401", ErroMensagem: "chave inválida"}}
	academia := tentativasVisiveis("academia", original)
	if academia[0].ErroMensagem != "" || academia[0].ErroCodigo != "" || academia[0].Provedor != "GOSMS" {
		t.Fatalf("a academia não pode receber o erro do provedor: %+v", academia[0])
	}
	if tentativasVisiveis("admin", original)[0].ErroMensagem == "" || original[0].ErroMensagem == "" {
		t.Fatal("o administrador continua a ver o erro, e o original não muda")
	}
}

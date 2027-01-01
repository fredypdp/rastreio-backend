package main

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"spuri/internal/handlers/apoio"
)

// senhaDeAtivacao é a senha que os helpers definem pelo link (Parte 48).
const senhaDeAtivacao = "SenhaDaAtivacao#1"

type envioAtivacao struct {
	email, nome, codigo, chave string
	reenvio                    bool
}

// capturarAtivacao troca o envio do link por uma captura, até o fim do teste.
func capturarAtivacao(t *testing.T) *[]envioAtivacao {
	t.Helper()
	enviados := &[]envioAtivacao{}
	anterior := apoio.EnviarEmailAtivacao
	apoio.EnviarEmailAtivacao = func(_ *gin.Context, email, nome, ident, chave string, reenvio bool) error {
		*enviados = append(*enviados, envioAtivacao{email, nome, ident, chave, reenvio})
		return nil
	}
	t.Cleanup(func() { apoio.EnviarEmailAtivacao = anterior })
	return enviados
}

// ativarConta define a senha pelo link, como a página /ativar-conta faz.
func ativarConta(t *testing.T, fx *turmaVinculoFixture, chave, senha string) {
	t.Helper()
	rec, _ := chamarJSON(fx, http.MethodPost, "/ativar-conta", "", map[string]any{"chave": chave, "nova_senha": senha})
	if rec.Code != http.StatusOK {
		t.Fatalf("ativar conta: %d %s", rec.Code, rec.Body.String())
	}
}

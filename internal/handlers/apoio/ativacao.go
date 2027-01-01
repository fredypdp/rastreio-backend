package apoio

// Link de ativação no lugar da senha por e-mail (Plano 2, Parte 48). Todo envio
// de acesso por e-mail passa por aqui.

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"spuri/internal/db"
	"spuri/internal/services"
)

// ContaAAtivar é a conta que vai receber o link.
type ContaAAtivar struct {
	Tipo  string // aggregates.CredConta*
	ID    uuid.UUID
	Email string
	Nome  string
	// Identificador é o que a pessoa escreve para entrar (código, ou e-mail).
	Identificador string
}

// EnviarEmailAtivacao é o envio do link. É uma variável para os testes
// capturarem a chave sem enviar nada.
var EnviarEmailAtivacao = func(c *gin.Context, email, nome, identificador, chave string, reenvio bool) error {
	return GetEmailService(c).EnviarLinkDeAtivacao(email, nome, identificador, chave, reenvio)
}

// PrepararAtivacao troca a senha da conta por uma que ninguém conhece e cria o
// link (o anterior deixa de valer).
func PrepararAtivacao(c *gin.Context, audit db.AuditContext, conta ContaAAtivar) (string, error) {
	senha, err := services.GerarSenhaInacessivel()
	if err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("ativação: %w", err)
	}
	return GetDbClient(c).PrepararAtivacao(c.Request.Context(), audit, conta.Tipo, conta.ID, conta.Email, string(hash))
}

// EnviarAtivacaoEmail cria o link e envia-o. Mesmas regras do SMS: só envia com
// ENV=production, a falha nunca desfaz a criação e o link nunca vai para o log
// em produção.
func EnviarAtivacaoEmail(c *gin.Context, audit db.AuditContext, conta ContaAAtivar, reenvio bool) ResultadoCredenciais {
	chave, err := PrepararAtivacao(c, audit, conta)
	if err != nil {
		log.Printf("[credenciais] link de ativação não criado para %s %s: %v", conta.Tipo, conta.ID, err)
		return ResultadoCredenciais{Canal: "email", Motivo: MotivoFalhaEnvio}
	}
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("ENV")), "production") {
		services.LogAtivacaoDev(conta.Identificador, GetEmailService(c).LinkDeAtivacao(chave))
		return naoEnviada("email", MotivoAmbienteNaoProducao)
	}
	return EntregarAtivacao(c, conta, chave, reenvio)
}

// EntregarAtivacao envia um link já criado, sem o filtro de ambiente (usado nos
// e-mails de administrador, que sempre saíram em qualquer ambiente).
func EntregarAtivacao(c *gin.Context, conta ContaAAtivar, chave string, reenvio bool) ResultadoCredenciais {
	err := EnviarEmailAtivacao(c, conta.Email, conta.Nome, conta.Identificador, chave, reenvio)
	switch {
	case errors.Is(err, services.ErrEmailNaoConfigurado):
		services.LogAtivacaoDev(conta.Identificador, GetEmailService(c).LinkDeAtivacao(chave))
		return naoEnviada("email", MotivoCanalEmailIndisponivel)
	case err != nil:
		log.Printf("[credenciais] e-mail de ativação não enviado: falha de envio")
		return ResultadoCredenciais{Canal: "email", Motivo: MotivoFalhaEnvio}
	}
	return ResultadoCredenciais{Canal: "email", Enviada: true}
}

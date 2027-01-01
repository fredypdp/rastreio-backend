package autenticacao

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"spuri/internal/db"
	"spuri/internal/handlers/apoio"
	"spuri/internal/utils"
)

// AtivarConta — POST /ativar-conta (Plano 2, Parte 48). Pública e sem sessão:
// a chave do link é a prova. Só define a senha; não devolve token nem diz de
// quem é a conta.
func AtivarConta(c *gin.Context) {
	var req struct {
		Chave     string `json:"chave" binding:"required"`
		NovaSenha string `json:"nova_senha" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Chave) == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("chave e nova_senha são obrigatórias"))
		return
	}
	// Antes de gastar a chave: uma senha fraca não queima o link.
	if err := utils.ValidateSenha(req.NovaSenha); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	client := apoio.GetDbClient(c)
	aberta, err := client.ChaveAtivacaoEmAberto(c.Request.Context(), req.Chave)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if !aberta {
		utils.RespondWithValidationError(c, db.ErrChaveAtivacaoInvalida)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NovaSenha), bcrypt.DefaultCost)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	audit := db.AuditContext{UserID: "sistema", UserType: "sistema", IP: c.ClientIP()}
	conta, err := client.AtivarConta(c.Request.Context(), audit, req.Chave, string(hash))
	if errors.Is(err, db.ErrChaveAtivacaoInvalida) {
		utils.RespondWithValidationError(c, db.ErrChaveAtivacaoInvalida)
		return
	}
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	// Como na redefinição: nenhum link de recuperação anterior continua válido.
	if err := apoio.GetEmailService(c).InvalidarTokensPendentes(conta.ID, conta.Tipo, "recuperacao_senha"); err != nil {
		log.Printf("[WARN] AtivarConta: %v", err)
	}
	avisarSenhaAlterada(c, conta.Tipo, conta.ID)
	c.JSON(http.StatusOK, gin.H{"message": "Senha definida. Já pode entrar."})
}

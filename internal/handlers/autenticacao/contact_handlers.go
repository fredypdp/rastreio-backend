package autenticacao

// E-mail e telefone da própria conta. Plano 1, Parte 22: quando o contacto
// atual está VERIFICADO, a troca só vale depois de o código enviado a ele ser
// informado. Sem contacto verificado (nada a provar, e exigir o código poderia
// prender a conta a um endereço escrito errado) a troca é direta. Em ambos os
// casos o contacto antigo é avisado.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/notificacoes"
	"spuri/internal/services"
	"spuri/internal/utils"
)

func AtualizarMeuEmail(c *gin.Context) { atualizarMeuContato(c, "email") }

func AtualizarMeuTelefone(c *gin.Context) { atualizarMeuContato(c, "telefone") }

func atualizarMeuContato(c *gin.Context, campo string) {
	userID, _ := middleware.GetUserID(c)
	userType, _ := middleware.GetUserType(c)
	var raw map[string]json.RawMessage
	if err := c.ShouldBindJSON(&raw); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
		return
	}
	v, ok := raw[campo]
	if !ok || len(raw) != 1 {
		utils.RespondWithValidationError(c, fmt.Errorf("forneça somente o campo %s", campo))
		return
	}
	var valor string
	if err := json.Unmarshal(v, &valor); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("%s deve ser uma string", campo))
		return
	}
	valor = strings.TrimSpace(valor)
	if campo == "email" {
		if err := utils.ValidateEmail(valor); err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
	} else {
		if err := utils.ValidatePhoneStrictNational(valor); err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
	}
	if campo == "email" && emailEmUsoPorOutro(c, valor, userID.String()) {
		utils.RespondWithConflictError(c, "email já cadastrado no sistema")
		return
	}
	if !ehContaPessoa(userType) && userType != "estudante" && userType != "academia" && userType != "admin" {
		utils.RespondWithForbiddenError(c, "tipo de usuário não suportado")
		return
	}

	antes, err := notificacoes.Para(apoio.GetDbClient(c)).CarregarConta(c.Request.Context(), userType, userID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	antigo, verificado, mudou := antes.Email, antes.EmailVerificado, !strings.EqualFold(antes.Email, valor)
	if campo == "telefone" {
		antigo, verificado, mudou = antes.Telefone, antes.TelefoneVerificado, antes.Telefone != valor
	}
	if antigo != "" && verificado && mudou {
		pedirConfirmacaoDaTroca(c, antes, campo, valor, antigo)
		return
	}

	if !aplicarContato(c, userID, userType, campo, valor, true) {
		return
	}
	if antigo != "" && mudou {
		apoio.Notificar(c, func(ctx context.Context, s *notificacoes.Servico) error {
			return s.AvisarContatoAlterado(ctx, campo, antes)
		})
	}
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("%s atualizado com sucesso", campo)})
}

// aplicarContato aplica a troca pelo agregado. Com gravar=false só valida as
// regras (ex.: e-mail não muda com o 2FA ativo). Devolve false se já respondeu.
func aplicarContato(c *gin.Context, userID uuid.UUID, userType, campo, valor string, gravar bool) bool {
	var email, telefone *string
	if campo == "email" {
		email = &valor
	} else {
		telefone = &valor
	}
	repo := apoio.GetRepository(c)
	audit := db.AuditContext{UserID: userID.String(), UserType: userType, IP: c.ClientIP()}

	// Parte 4: secretário, professor e encarregado usam o caminho genérico.
	if ehContaPessoa(userType) {
		conta, err := carregarContaPessoa(c, userType, userID)
		if err == nil {
			err = conta.AtualizarDados(nil, nil, nil, email, telefone)
		}
		if err == nil && gravar {
			err = repo.SaveWithAudit(conta, audit)
		}
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return false
		}
		return true
	}

	aggType := map[string]string{"estudante": "Estudante", "academia": "Academia", "admin": "Admin"}[userType]
	agg, err := repo.Load(userID, aggType)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return false
	}
	switch a := agg.(type) {
	case *aggregates.Estudante:
		err = a.AtualizarDadosPessoais(nil, email, telefone, nil, nil, nil, nil)
	case *aggregates.Academia:
		err = a.AtualizarDados(nil, nil, nil, nil, nil, telefone, email, nil, nil, nil, nil)
	case *aggregates.Admin:
		err = a.AtualizarDados(nil, email, telefone, userID)
	}
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return false
	}
	if gravar {
		if err := repo.SaveWithAudit(agg, audit); err != nil {
			utils.RespondWithInternalError(c, err)
			return false
		}
	}
	return true
}

// pedirConfirmacaoDaTroca envia o código ao contacto antigo e responde 202.
func pedirConfirmacaoDaTroca(c *gin.Context, antes notificacoes.Conta, campo, novo, antigo string) {
	if !aplicarContato(c, antes.ID, antes.Tipo, campo, novo, false) {
		return
	}
	client := apoio.GetDbClient(c)
	finalidade, canal := services.DoisFatoresFinalidadeTrocaEmail, notificacoes.CanalEmail
	sender := doisFatoresSenderFactory(c)
	if campo == "telefone" {
		finalidade, canal = services.DoisFatoresFinalidadeTrocaTelefone, notificacoes.CanalSMS
		sender = remetenteSMS(client, notificacoes.EvTelefoneAlterado, antes.ID, antes.Tipo)
	}
	d, err := services.NewDoisFatoresService(client.DB(), sender).Criar(c.Request.Context(), antes.ID, antes.Tipo, finalidade, antigo, antes.Nome, nil)
	if err != nil {
		responderErroDeCodigo(c, err, canal)
		return
	}
	if _, err := client.DB().ExecContext(c.Request.Context(), `
		INSERT INTO contato_alteracoes_pendentes (desafio_id, user_id, user_type, campo, novo_valor, contato_antigo)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (user_id, user_type, campo) DO UPDATE SET desafio_id = $1, novo_valor = $5, contato_antigo = $6, created_at = now()`,
		d.ID, antes.ID, antes.Tipo, campo, novo, antigo); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	destino := apoio.MaskEmail(antigo)
	if campo == "telefone" {
		destino = mascararTelefone(antigo)
	}
	c.JSON(http.StatusAccepted, gin.H{
		"confirmacao_necessaria": true, "desafio_id": d.ID, "campo": campo, "canal": canal,
		"destino_mascarado": destino, "expira_em_segundos": d.ExpiraEmSegundos, "reenvio_em_segundos": d.ReenvioEmSegundos,
		"message": fmt.Sprintf("Para concluir a troca, informe o código enviado para %s.", destino),
	})
}

// ConfirmarTrocaContato — POST /me/contato/confirmar {desafio_id, codigo}
func ConfirmarTrocaContato(c *gin.Context) {
	userID, userType, ok := usuarioAutenticado(c)
	if !ok {
		return
	}
	var req struct {
		DesafioID string `json:"desafio_id" binding:"required"`
		Codigo    string `json:"codigo" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("desafio_id e codigo são obrigatórios"))
		return
	}
	client := apoio.GetDbClient(c)
	desafioID, err := uuid.Parse(strings.TrimSpace(req.DesafioID))
	var campo, novo, antigo string
	if err == nil {
		err = client.DB().QueryRowContext(c.Request.Context(), `SELECT campo, novo_valor, contato_antigo
			FROM contato_alteracoes_pendentes WHERE desafio_id = $1 AND user_id = $2 AND user_type = $3`,
			desafioID, userID, userType).Scan(&campo, &novo, &antigo)
	}
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, services.ErrDoisFatoresDesafioInvalido.Error(), nil)
		return
	}
	finalidade, canal := services.DoisFatoresFinalidadeTrocaEmail, notificacoes.CanalEmail
	if campo == "telefone" {
		finalidade, canal = services.DoisFatoresFinalidadeTrocaTelefone, notificacoes.CanalSMS
	}
	if _, err := services.NewDoisFatoresService(client.DB(), doisFatoresSenderFactory(c)).
		Verificar(c.Request.Context(), desafioID, req.Codigo, finalidade, &services.UsuarioDoisFatores{ID: userID, Tipo: userType}); err != nil {
		responderErroDeCodigo(c, err, canal)
		return
	}

	antes, err := notificacoes.Para(client).CarregarConta(c.Request.Context(), userType, userID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	atual := antes.Email
	if campo == "telefone" {
		atual = antes.Telefone
	}
	// O código provou o contacto antigo: se ele já não é o atual, o pedido caducou.
	if !strings.EqualFold(atual, antigo) {
		utils.RespondWithConflictError(c, "o contacto mudou desde o pedido; peça a troca novamente")
		return
	}
	if campo == "email" && emailEmUsoPorOutro(c, novo, userID.String()) {
		utils.RespondWithConflictError(c, "email já cadastrado no sistema")
		return
	}
	if !aplicarContato(c, userID, userType, campo, novo, true) {
		return
	}
	if _, err := client.DB().ExecContext(c.Request.Context(), `DELETE FROM contato_alteracoes_pendentes WHERE desafio_id = $1`, desafioID); err != nil && !errors.Is(err, sql.ErrNoRows) {
		utils.RespondWithInternalError(c, err)
		return
	}
	apoio.Notificar(c, func(ctx context.Context, s *notificacoes.Servico) error {
		return s.AvisarContatoAlterado(ctx, campo, antes)
	})
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("%s atualizado com sucesso", campo)})
}

func emailEmUsoPorOutro(c *gin.Context, email, self string) bool {
	// Inclui as contas de secretário, professor e encarregado (Parte 4).
	return apoio.EmailEmUso(c, email, self)
}

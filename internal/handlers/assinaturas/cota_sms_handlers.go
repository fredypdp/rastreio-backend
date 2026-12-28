package assinaturas

// Cota de SMS (Plano 1, Parte 23).

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/cotasms"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/services"
	"spuri/internal/utils"
)

// responderCota devolve saldo, extrato e pacotes de um dono.
func responderCota(c *gin.Context, svc *modulos.Servico, dono string) {
	ctx, base := c.Request.Context(), apoio.GetDbClient(c).DB()
	if err := svc.GarantirPrecosIniciais(ctx); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	limite, _ := strconv.Atoi(c.Query("limit"))
	if limite <= 0 || limite > 100 {
		limite = 20
	}
	offset, _ := strconv.Atoi(c.Query("offset"))
	offset = max(offset, 0)
	cota, err := cotasms.Saldo(ctx, base, dono)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	extrato, total, err := cotasms.Extrato(ctx, base, dono, limite, offset)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	pacotes, err := svc.PacotesComPreco(ctx)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"cota": cota, "extrato": extrato, "total": total, "pacotes": pacotes}})
}

// CotaSMSDaAcademia — GET /academia/comunicacao/cota.
func CotaSMSDaAcademia(c *gin.Context) {
	svc := servico(c)
	if svc == nil {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	codigo, ok := codigoDaAcademia(c, svc)
	if !ok {
		return
	}
	responderCota(c, svc, codigo)
}

// CotaSMSDoSpuri — GET /admin/comunicacao/cota-spuri (só FPP).
func CotaSMSDoSpuri(c *gin.Context) {
	svc := servico(c)
	if svc == nil {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	responderCota(c, svc, cotasms.DonoSpuri)
}

func responderErroPacoteSpuri(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, modulos.ErrPlanoDesconhecido), errors.Is(err, modulos.ErrMotivoDoPacote):
		utils.RespondWithValidationError(c, err)
	case errors.Is(err, modulos.ErrSolicitacaoSpuriNula):
		utils.RespondWithNotFoundError(c, "registo de pacote")
	default:
		utils.RespondWithInternalError(c, err)
	}
	return true
}

// SolicitarPacoteDoSpuri — POST /admin/comunicacao/cota-spuri/solicitacoes
// (só FPP). Corpo: {pacote, motivo, referencia_externa?}. Envia o código por
// e-mail; a cota não muda até confirmar.
func SolicitarPacoteDoSpuri(c *gin.Context) {
	svc := servico(c)
	adminID, ok := middleware.GetUserID(c)
	if svc == nil || !ok {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	var req struct {
		Pacote     string `json:"pacote"`
		Motivo     string `json:"motivo"`
		Referencia string `json:"referencia_externa"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("envie {pacote, motivo}"))
		return
	}
	ctx := c.Request.Context()
	if err := svc.GarantirPrecosIniciais(ctx); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	sol, err := svc.PrepararPacoteSpuri(ctx, req.Pacote, req.Motivo, req.Referencia)
	if responderErroPacoteSpuri(c, err) {
		return
	}
	admin, err := carregarAdmin(c, adminID)
	if err != nil {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	if !admin.EmailVerificado || admin.Email == "" {
		utils.RespondWithError(c, http.StatusForbidden, "verifique o seu e-mail antes de registar um pacote: o código de confirmação é enviado para ele", nil)
		return
	}
	d, err := doisFatores(c).Criar(ctx, adminID, "admin", services.DoisFatoresFinalidadePagamentoManual, admin.Email, admin.Nome, nil)
	if err != nil {
		apoio.ResponderErroDoisFatores(c, err, http.StatusBadRequest)
		return
	}
	sol.AdminID, sol.DesafioID = adminID, d.ID
	if responderErroPacoteSpuri(c, svc.GravarSolicitacaoSpuri(ctx, sol)) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Enviámos um código de 6 dígitos para %s.", apoio.MaskEmail(d.EmailDestino)), "data": gin.H{
		"solicitacao_id": sol.ID, "previa": sol, "email_mascarado": apoio.MaskEmail(d.EmailDestino),
		"expira_em_segundos": d.ExpiraEmSegundos, "reenvio_em_segundos": d.ReenvioEmSegundos,
	}})
}

// ConfirmarPacoteDoSpuri — POST /admin/comunicacao/cota-spuri/solicitacoes/:id/confirmar.
func ConfirmarPacoteDoSpuri(c *gin.Context) {
	svc := servico(c)
	adminID, ok := middleware.GetUserID(c)
	if svc == nil || !ok {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithNotFoundError(c, "registo de pacote")
		return
	}
	var req struct {
		Codigo string `json:"codigo"`
	}
	if err = c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("envie {codigo}"))
		return
	}
	ctx := c.Request.Context()
	sol, err := svc.SolicitacaoSpuriDoAdmin(ctx, adminID, id)
	if responderErroPacoteSpuri(c, err) {
		return
	}
	if sol.ConcluidaEm.Valid {
		c.JSON(http.StatusOK, gin.H{"message": "pacote já registado", "ja_confirmada": true, "data": sol})
		return
	}
	if _, err = doisFatores(c).Verificar(ctx, sol.DesafioID, req.Codigo, services.DoisFatoresFinalidadePagamentoManual, &services.UsuarioDoisFatores{ID: adminID, Tipo: "admin"}); err != nil {
		apoio.ResponderErroDoisFatores(c, err, http.StatusBadRequest)
		return
	}
	if responderErroPacoteSpuri(c, svc.ConfirmarPacoteSpuri(ctx, apoio.AuditoriaDaRequisicao(c, adminID, "admin"), sol)) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "pacote registado na cota do Spuri", "data": sol})
}

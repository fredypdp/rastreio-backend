package apoio

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/services"
	"spuri/internal/utils"
)

// ResponderErroDoisFatores traduz os erros do serviço de duas etapas. statusCodigo
// é o status usado para código inválido/expirado/usado: 401 no login (a
// autenticação falhou) e 400 nos fluxos de ativação/desativação/confirmação (a
// sessão continua válida). Compartilhado por autenticação e por quem confirma
// uma ação por código (ex.: alteração de preço de módulo, Parte 9).
func ResponderErroDoisFatores(c *gin.Context, err error, statusCodigo int) {
	var ag *services.ErrDoisFatoresAguardar
	var lim *services.ErrDoisFatoresLimiteEnvios
	var inc *services.ErrDoisFatoresCodigoIncorreto

	switch {
	case errors.As(err, &ag):
		c.Header("Retry-After", strconv.Itoa(ag.Segundos))
		data := gin.H{"retry_after_segundos": ag.Segundos}
		if ag.DesafioID != uuid.Nil {
			data["desafio_id"] = ag.DesafioID
			data["expira_em_segundos"] = ag.ExpiraEmSegundos
		}
		utils.RespondWithErrorData(c, http.StatusTooManyRequests, ag.Error(), err, data)
	case errors.As(err, &lim):
		c.Header("Retry-After", strconv.Itoa(lim.Segundos))
		utils.RespondWithErrorData(c, http.StatusTooManyRequests, lim.Error(), err, gin.H{"retry_after_segundos": lim.Segundos})
	case errors.As(err, &inc):
		utils.RespondWithErrorData(c, statusCodigo, inc.Error(), err, gin.H{"tentativas_restantes": inc.Restantes})
	case errors.Is(err, services.ErrDoisFatoresFormatoCodigo):
		utils.RespondWithError(c, http.StatusBadRequest, err.Error(), err)
	case errors.Is(err, services.ErrDoisFatoresEnvioFalhou):
		utils.RespondWithError(c, http.StatusServiceUnavailable, err.Error(), err)
	case errors.Is(err, services.ErrDoisFatoresSessaoExpirada):
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error(), err)
	case errors.Is(err, services.ErrDoisFatoresDesafioInvalido),
		errors.Is(err, services.ErrDoisFatoresCodigoUsado),
		errors.Is(err, services.ErrDoisFatoresCodigoSubstituido),
		errors.Is(err, services.ErrDoisFatoresCodigoExpirado),
		errors.Is(err, services.ErrDoisFatoresTentativasExcedidas):
		utils.RespondWithError(c, statusCodigo, err.Error(), err)
	default:
		utils.RespondWithInternalError(c, err)
	}
}

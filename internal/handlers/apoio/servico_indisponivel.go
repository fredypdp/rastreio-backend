package apoio

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"spuri/internal/utils"
)

// MensagemArquivosIndisponiveis é o que o cliente lê quando o armazenamento de
// arquivos falha. A causa (configuração, credenciais, rede) fica só no log.
const MensagemArquivosIndisponiveis = "não foi possível aceder aos arquivos neste momento; tente novamente mais tarde"

// ResponderArquivosIndisponiveis nunca devolve o erro cru ao cliente.
func ResponderArquivosIndisponiveis(c *gin.Context, causa error) {
	utils.RespondWithError(c, http.StatusServiceUnavailable, MensagemArquivosIndisponiveis, causa)
}

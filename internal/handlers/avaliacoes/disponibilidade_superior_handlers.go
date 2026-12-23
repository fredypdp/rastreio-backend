package avaliacoes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"spuri/internal/avaliacaosuperior"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/utils"
)

// MensagemAvaliacaoIndisponivel é o texto que a academia vê: genérico, sem
// detalhes de como o sistema funciona.
const MensagemAvaliacaoIndisponivel = "Avaliação final indisponível no momento."

// DisponibilidadeAvaliacaoFinal — GET /academia/avaliacao-final/disponibilidade.
// No escolar a avaliação é sempre disponível; no superior depende de a
// instituição ter o seu mecanismo.
func DisponibilidadeAvaliacaoFinal(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	academia, err := apoio.GetAcademiaProjection(c).GetByID(userID)
	if err != nil || academia == nil {
		utils.RespondWithNotFoundError(c, "academia")
		return
	}
	disponivel := true
	if academia.Nivel == "superior" {
		_, disponivel = avaliacaosuperior.Obter(academia.CodigoAcademia)
	}
	resposta := gin.H{"disponivel": disponivel}
	if !disponivel {
		resposta["mensagem"] = MensagemAvaliacaoIndisponivel
	}
	c.JSON(http.StatusOK, resposta)
}

// ListarAcademiasSemMecanismoAdmin — GET /dominis/avaliacao-final/sem-mecanismo.
// Academias de ensino superior (não eliminadas) sem mecanismo no código. É
// calculado a cada pedido: o aviso some sozinho quando o mecanismo é publicado.
func ListarAcademiasSemMecanismoAdmin(c *gin.Context) {
	rows, err := apoio.GetDbClient(c).DB().Query(`
		SELECT codigo_academia, nome, status
		  FROM projection_academias
		 WHERE nivel = 'superior' AND status <> 'deletado'
		 ORDER BY nome, codigo_academia`)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	defer rows.Close()
	type item struct {
		CodigoAcademia string `json:"codigo_academia"`
		Nome           string `json:"nome"`
		Status         string `json:"status"`
	}
	itens := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.CodigoAcademia, &it.Nome, &it.Status); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if _, ok := avaliacaosuperior.Obter(it.CodigoAcademia); !ok {
			itens = append(itens, it)
		}
	}
	if err := rows.Err(); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": itens, "total": len(itens)})
}

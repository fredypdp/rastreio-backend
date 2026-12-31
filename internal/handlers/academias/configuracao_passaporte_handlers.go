package academias

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/utils"
)

// Plano de Atualizações 2, Parte 9 — a academia ativa ou desativa a aceitação do
// passaporte (padrão: ativa). Desativar não invalida cadastros já feitos; só
// recusa novos e edições que passem a usar passaporte.

// GetConfiguracaoPassaporte — GET /academia/configuracao/passaporte
func GetConfiguracaoPassaporte(c *gin.Context) {
	academiaID, _ := middleware.GetUserID(c)
	academia, err := apoio.GetAcademiaProjection(c).GetByID(academiaID)
	if err != nil || academia == nil {
		utils.RespondWithForbiddenError(c, "instituição inválida")
		return
	}
	aceita, err := apoio.AcademiaAceitaPassaporte(c.Request.Context(), apoio.GetDbClient(c), academia.CodigoAcademia)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"aceita_passaporte": aceita})
}

// AtualizarConfiguracaoPassaporte — PUT /academia/configuracao/passaporte {"aceita_passaporte": bool}
func AtualizarConfiguracaoPassaporte(c *gin.Context) {
	academiaID, _ := middleware.GetUserID(c)
	academia, err := apoio.GetAcademiaProjection(c).GetByID(academiaID)
	if err != nil || academia == nil {
		utils.RespondWithForbiddenError(c, "instituição inválida")
		return
	}
	var req struct {
		AceitaPassaporte *bool `json:"aceita_passaporte"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.AceitaPassaporte == nil {
		utils.RespondWithValidationError(c, fmt.Errorf("aceita_passaporte (true ou false) é obrigatório"))
		return
	}
	client := apoio.GetDbClient(c)
	anterior, err := apoio.AcademiaAceitaPassaporte(c.Request.Context(), client, academia.CodigoAcademia)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	audit := apoio.AuditoriaDaRequisicao(c, academiaID, "academia")
	err = client.ComAuditoria(c.Request.Context(), audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if _, err := tx.ExecContext(c.Request.Context(), `
			INSERT INTO academia_config_documentos (codigo_academia, aceita_passaporte, atualizado_por)
			VALUES ($1, $2, $3)
			ON CONFLICT (codigo_academia) DO UPDATE
			SET aceita_passaporte = EXCLUDED.aceita_passaporte, atualizado_por = EXCLUDED.atualizado_por, atualizado_em = CURRENT_TIMESTAMP`,
			academia.CodigoAcademia, *req.AceitaPassaporte, academiaID); err != nil {
			return err
		}
		return aud.Registrar(c.Request.Context(), db.EntradaAuditoria{
			EntidadeTipo: "AcademiaConfigDocumentos", EntidadeID: academia.CodigoAcademia,
			AcademiaID: academiaID.String(), CodigoAcademia: academia.CodigoAcademia,
			Acao:  "AcademiaPassaporteConfigurado",
			Antes: map[string]bool{"aceita_passaporte": anterior}, Depois: map[string]bool{"aceita_passaporte": *req.AceitaPassaporte},
		})
	})
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "configuração atualizada com sucesso", "aceita_passaporte": *req.AceitaPassaporte})
}

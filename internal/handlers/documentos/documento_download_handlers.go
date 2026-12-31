package documentos

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/utils"
)

func estudanteDocumentoProprioDownloadURL(campo string) string {
	return fmt.Sprintf("/estudante/documentos/%s/download", campo)
}

func academiaEstudanteDocumentoDownloadURL(codigoEstudante, campo string) string {
	return fmt.Sprintf("/academia/documentos/estudantes/%s/%s/download", codigoEstudante, campo)
}

// ListarMeusDocumentosEstudante returns the authenticated student's own
// document metadata without requiring the student to know/use the generic
// administrative lookup routes.
func ListarMeusDocumentosEstudante(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithForbiddenError(c, "estudante não autenticado")
		return
	}

	estudante, err := apoio.GetEstudanteProjection(c).GetByID(userID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if estudante == nil {
		utils.RespondWithNotFoundError(c, "estudante")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"codigo_estudante": estudante.CodigoEstudante,
		"documentos":       documentosComDownloadEstudanteProprio(estudante.Documentos),
	})
}

// ListarDocumentosAcademia returns the authenticated academy's document
// inventory: its own formal document, documents of students linked to it, and
// documents attached to its enrollment requests.
func ListarDocumentosAcademia(c *gin.Context) {
	userType, _ := middleware.GetUserType(c)
	if userType != "academia" && userType != "admin" {
		utils.RespondWithForbiddenError(c, "apenas instituições e administradores podem consultar documentos da instituição")
		return
	}

	codigoAcademia := strings.TrimSpace(c.Query("codigo_academia"))
	if userType == "academia" {
		userID, _ := middleware.GetUserID(c)
		academia, err := apoio.GetAcademiaProjection(c).GetByID(userID)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if academia == nil {
			utils.RespondWithNotFoundError(c, "academia")
			return
		}
		codigoAcademia = academia.CodigoAcademia
	} else if codigoAcademia == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("codigo_academia é obrigatório para administradores"))
		return
	}

	academia, err := apoio.GetAcademiaProjection(c).GetByCodigo(codigoAcademia)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if academia == nil {
		utils.RespondWithNotFoundError(c, "academia")
		return
	}

	estudantes, err := apoio.GetEstudanteProjection(c).GetByAcademia(codigoAcademia)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}

	estudantesDocs := make([]gin.H, 0, len(estudantes))
	for _, estudante := range estudantes {
		estudantesDocs = append(estudantesDocs, gin.H{
			"codigo_estudante": estudante.CodigoEstudante,
			"nome":             estudante.Nome,
			"status":           estudante.Status,
			"documentos":       documentosComDownloadEstudanteAcademia(estudante.CodigoEstudante, estudante.Documentos),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"codigo_academia": academia.CodigoAcademia,
		"documentos": gin.H{
			"academia": gin.H{
				"codigo_academia": academia.CodigoAcademia,
				"nome":            academia.Nome,
			},
			"estudantes":       estudantesDocs,
			"total_estudantes": len(estudantesDocs),
		},
	})
}

// DownloadMeuDocumentoEstudante streams a document from the authenticated
// student's own scope.
func DownloadMeuDocumentoEstudante(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithForbiddenError(c, "estudante não autenticado")
		return
	}
	estudante, err := apoio.GetEstudanteProjection(c).GetByID(userID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if estudante == nil {
		utils.RespondWithNotFoundError(c, "estudante")
		return
	}
	streamDocumentoEstudante(c, estudante.CodigoEstudante, strings.TrimSpace(c.Param("campo")))
}

func DownloadDocumentoEstudanteAcademia(c *gin.Context) {
	streamDocumentoEstudante(c, strings.TrimSpace(c.Param("codigo")), strings.TrimSpace(c.Param("campo")))
}

func DownloadDocumentoSolicitacaoEdicaoEstudante(c *gin.Context) {
	streamDocumentoSolicitacaoEdicao(c, strings.TrimSpace(c.Param("codigo")), false)
}

func DownloadDocumentoSolicitacaoEdicaoAcademia(c *gin.Context) {
	streamDocumentoSolicitacaoEdicao(c, strings.TrimSpace(c.Param("codigo")), true)
}

// DownloadDocumentoEstudante streams a student document from the configured
// storage provider. The route is intentionally backend-owned so the front end
// does not need direct Mega credentials, links, or internal node IDs.
func DownloadDocumentoEstudante(c *gin.Context) {
	streamDocumentoEstudante(c, strings.TrimSpace(c.Param("codigo")), strings.TrimSpace(c.Param("campo")))
}

func streamDocumentoEstudante(c *gin.Context, codigoEstudante, campo string) {
	estudante, err := apoio.GetEstudanteProjection(c).GetByCodigo(codigoEstudante)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if estudante == nil {
		utils.RespondWithNotFoundError(c, "estudante")
		return
	}
	if !canAccessEstudanteDocument(c, estudante.ID.String(), estudante.CodigoAcademia) {
		utils.RespondWithForbiddenError(c, "sem permissão para baixar documento deste estudante")
		return
	}
	doc, ok := documentoEstudantePorCampoEscopo(estudante.Documentos, campo, strings.TrimSpace(c.Query("nivel")), strings.TrimSpace(c.Query("ano_academico")))
	if !ok || strings.TrimSpace(doc.Path) == "" {
		utils.RespondWithNotFoundError(c, "documento")
		return
	}
	apoio.StreamDocumento(c, campo, doc)
}

func streamDocumentoSolicitacaoEdicao(c *gin.Context, codigoSolicitacao string, academiaURL bool) {
	sol, err := apoio.GetSolicitacaoEdicaoDadoEstudanteProjection(c).GetByCodigo(codigoSolicitacao)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		utils.RespondWithInternalError(c, err)
		return
	}
	if err != nil || sol == nil {
		utils.RespondWithNotFoundError(c, "solicitação")
		return
	}
	if !canAccessSolicitacaoEdicaoDocument(c, sol.CodigoEstudante, sol.CodigoAcademia) {
		utils.RespondWithForbiddenError(c, "sem permissão para baixar documento desta solicitação")
		return
	}
	doc := apoio.DocumentoSolicitacaoEdicao(sol, academiaURL)
	if strings.TrimSpace(doc.Path) == "" {
		utils.RespondWithNotFoundError(c, "documento")
		return
	}
	apoio.StreamDocumento(c, "documento_"+sol.Campo, doc)
}

func canAccessEstudanteDocument(c *gin.Context, estudanteID string, codigoAcademia *string) bool {
	userType, _ := middleware.GetUserType(c)
	userID, _ := middleware.GetUserID(c)
	switch userType {
	case "admin":
		return true
	case "estudante":
		return userID.String() == estudanteID
	case "academia":
		if codigoAcademia == nil {
			return false
		}
		academia, _ := apoio.GetAcademiaProjection(c).GetByID(userID)
		return academia != nil && academia.CodigoAcademia == *codigoAcademia
	default:
		return false
	}
}

func canAccessSolicitacaoEdicaoDocument(c *gin.Context, codigoEstudante, codigoAcademia string) bool {
	userType, _ := middleware.GetUserType(c)
	userID, _ := middleware.GetUserID(c)
	switch userType {
	case "admin":
		return true
	case "estudante":
		estudante, _ := apoio.GetEstudanteProjection(c).GetByID(userID)
		return estudante != nil && estudante.CodigoEstudante == codigoEstudante
	case "academia":
		academia, _ := apoio.GetAcademiaProjection(c).GetByID(userID)
		return academia != nil && academia.CodigoAcademia == codigoAcademia
	default:
		return false
	}
}

func documentoEstudantePorCampoEscopo(documentos map[string]aggregates.DocumentoMatricula, campo, nivel, anoAcademico string) (aggregates.DocumentoMatricula, bool) {
	campo = strings.TrimSpace(campo)
	nivel = strings.TrimSpace(nivel)
	anoAcademico = strings.TrimSpace(anoAcademico)
	if campo == "" {
		return aggregates.DocumentoMatricula{}, false
	}
	if doc, ok := documentos[campo]; ok && documentoCorrespondeEscopo(doc, nivel, anoAcademico) {
		return doc, true
	}
	if nivel != "" && anoAcademico != "" {
		chaveEscopo := nivel + "." + anoAcademico + "." + campo
		if doc, ok := documentos[chaveEscopo]; ok {
			return doc, true
		}
	}
	for chave, doc := range documentos {
		if !documentoCorrespondeEscopo(doc, nivel, anoAcademico) {
			continue
		}
		if doc.Tipo == campo || strings.HasSuffix(chave, "."+campo) {
			return doc, true
		}
	}
	return aggregates.DocumentoMatricula{}, false
}

func documentoCorrespondeEscopo(doc aggregates.DocumentoMatricula, nivel, anoAcademico string) bool {
	if nivel != "" && doc.Nivel != nivel {
		return false
	}
	if anoAcademico != "" && doc.AnoAcademico != anoAcademico {
		return false
	}
	return true
}

func documentosComDownloadEstudanteProprio(documentos map[string]aggregates.DocumentoMatricula) map[string]aggregates.DocumentoMatricula {
	return apoio.DocumentosComDownload(documentos, func(campo string) string {
		return estudanteDocumentoProprioDownloadURL(campo)
	})
}

func documentosComDownloadEstudanteAcademia(codigoEstudante string, documentos map[string]aggregates.DocumentoMatricula) map[string]aggregates.DocumentoMatricula {
	return apoio.DocumentosComDownload(documentos, func(campo string) string {
		return academiaEstudanteDocumentoDownloadURL(codigoEstudante, campo)
	})
}

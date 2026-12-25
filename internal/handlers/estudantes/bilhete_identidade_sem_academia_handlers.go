package estudantes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/utils"
)

// AtualizarDocumentoSemAcademiaHandler é a via de autoatualização do documento
// de identificação (BI ou passaporte) do próprio estudante — só quando ele NÃO
// está vinculado a nenhuma academia (Status != "ativo" e != "pendente_documentos";
// NUNCA CodigoAcademia == nil, que continua preenchido depois de desvinculado).
// Vinculado, o único caminho é a solicitação com aprovação da academia.
//
// PUT /estudante/bilhete-identidade aceita JSON {"bilhete_identidade": "..."}
// (quando o estudante não usa passaporte) ou multipart; PUT /estudante/passaporte
// é sempre multipart. Multipart: campo com o número + "documento" (PDF).
func AtualizarDocumentoSemAcademiaHandler(campo string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := middleware.GetUserID(c)
		est, err := apoio.GetEstudanteProjection(c).GetByID(userID)
		if err != nil || est == nil {
			utils.RespondWithNotFoundError(c, "estudante")
			return
		}
		if est.Status == "ativo" || est.Status == "pendente_documentos" {
			utils.RespondWithValidationError(c, fmt.Errorf("você está vinculado a uma academia; use POST /estudante/solicitacoes-edicao/%s para solicitar a alteração com aprovação da academia", map[string]string{aggregates.CampoEdicaoBI: "bilhete-identidade", aggregates.CampoEdicaoPassaporte: "passaporte"}[campo]))
			return
		}

		var novo string
		var pdf *apoio.UploadedPDF
		if strings.HasPrefix(strings.ToLower(c.GetHeader("Content-Type")), "multipart/form-data") {
			if err := c.Request.ParseMultipartForm(apoio.MaxPDFUploadBytes + 1024); err != nil {
				utils.RespondWithValidationError(c, fmt.Errorf("multipart/form-data inválido"))
				return
			}
			novo = strings.TrimSpace(c.PostForm(campo))
			fh, err := c.FormFile("documento")
			if err != nil {
				utils.RespondWithValidationError(c, fmt.Errorf("documento PDF é obrigatório"))
				return
			}
			lido, err := apoio.ReadAndValidatePDF("documento", fh)
			if err != nil {
				utils.RespondWithValidationError(c, err)
				return
			}
			pdf = &lido
		} else {
			if campo == aggregates.CampoEdicaoPassaporte {
				utils.RespondWithValidationError(c, fmt.Errorf("envie multipart/form-data com passaporte e documento (PDF)"))
				return
			}
			var raw map[string]json.RawMessage
			if err := json.NewDecoder(c.Request.Body).Decode(&raw); err != nil {
				utils.RespondWithValidationError(c, fmt.Errorf("body inválido: envie um JSON com o campo bilhete_identidade"))
				return
			}
			if len(raw) != 1 {
				utils.RespondWithValidationError(c, fmt.Errorf("forneça somente o campo bilhete_identidade"))
				return
			}
			valor, ok := raw[campo]
			if !ok {
				utils.RespondWithValidationError(c, fmt.Errorf("campo bilhete_identidade é obrigatório"))
				return
			}
			if err := json.Unmarshal(valor, &novo); err != nil {
				utils.RespondWithValidationError(c, fmt.Errorf("bilhete_identidade deve ser uma string"))
				return
			}
			novo = strings.TrimSpace(novo)
		}

		// Mesma validação da solicitação (formato, unicidade, diferente do atual).
		_, validado, verr := validarValorSolicitadoEdicao(c, est, campo, novo)
		if verr != nil {
			return
		}

		repository := apoio.GetRepository(c)
		agg, err := repository.Load(est.ID, "Estudante")
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		estudante := agg.(*aggregates.Estudante)

		var doc *aggregates.DocumentoMatricula
		var antigos []aggregates.DocumentoMatricula
		if pdf != nil {
			if est.CodigoAcademia == nil {
				utils.RespondWithConflictError(c, "estudante sem histórico de academia: não há onde guardar o documento")
				return
			}
			provider, err := apoio.StorageDaRequisicao(c)
			if err != nil {
				utils.RespondWithError(c, http.StatusServiceUnavailable, err.Error(), err)
				return
			}
			tipoArquivo := aggregates.CampoArquivoBIEstudante
			if campo == aggregates.CampoEdicaoPassaporte {
				tipoArquivo = aggregates.CampoArquivoPassaporteEstudante
			}
			_, novoDoc := apoio.DocumentoMatriculaNormalizado(tipoArquivo, "", apoio.EstudanteDocumentoDownloadURL(est.CodigoEstudante, tipoArquivo), "", "")
			dir := fmt.Sprintf("%s/estudantes/%s/documentos/identificacao/%s", *est.CodigoAcademia, est.CodigoEstudante, tipoArquivo)
			if err := provider.EnsureDir(dir); err != nil {
				utils.RespondWithInternalError(c, err)
				return
			}
			stored, err := provider.Upload(fmt.Sprintf("%s/%s.pdf", dir, novoDoc.DocumentoID), bytes.NewReader(pdf.Data), pdf.Size)
			if err != nil {
				utils.RespondWithInternalError(c, err)
				return
			}
			novoDoc.Path, novoDoc.FileURL = stored.Path, stored.FileURL
			doc = &novoDoc
			for _, k := range []string{aggregates.CampoArquivoBIEstudante, aggregates.CampoArquivoPassaporteEstudante} {
				if d, ok := estudante.Documentos[k]; ok {
					antigos = append(antigos, d)
				}
			}
		}

		if campo == aggregates.CampoEdicaoPassaporte {
			err = estudante.AlterarPassaporteSemAcademia(validado, doc)
		} else {
			err = estudante.AlterarBilheteIdentidadeSemAcademia(validado, doc)
		}
		if err != nil {
			limparDocumentoOrfao(c, doc, "-", "erro de validação")
			utils.RespondWithValidationError(c, err)
			return
		}
		if err := repository.SaveWithAudit(estudante, db.AuditContext{UserID: userID.String(), UserType: "estudante", IP: c.ClientIP()}); err != nil {
			limparDocumentoOrfao(c, doc, "-", "erro ao salvar")
			utils.RespondWithInternalError(c, err)
			return
		}
		if doc != nil {
			removerDocumentosSubstituidos(c, antigos, doc.Path, est.CodigoEstudante)
		}
		c.JSON(http.StatusOK, gin.H{"message": "documento de identificação atualizado com sucesso", campo: validado})
	}
}

// Handlers das duas rotas de autoatualização.
var (
	AtualizarBilheteIdentidadeSemAcademia = AtualizarDocumentoSemAcademiaHandler(aggregates.CampoEdicaoBI)
	AtualizarPassaporteSemAcademia        = AtualizarDocumentoSemAcademiaHandler(aggregates.CampoEdicaoPassaporte)
)

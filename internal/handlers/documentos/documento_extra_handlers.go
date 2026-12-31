package documentos

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"spuri/internal/cadastros"
	"spuri/internal/db"
	"spuri/internal/handlers/apoio"
	"spuri/internal/utils"
)

type documentoExtraPayload struct {
	Rotulo         string   `json:"rotulo"`
	Tipo           string   `json:"tipo"`
	Obrigatorio    bool     `json:"obrigatorio"`
	AnosAcademicos []string `json:"anos_academicos"`
}

func bindDocumentoExtraPayload(c *gin.Context, r *documentoExtraPayload) error {
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(r); err != nil {
		return fmt.Errorf("dados invalidos")
	}
	return nil
}

func documentoExtraToJSON(doc *cadastros.DocumentoExtra) gin.H {
	return gin.H{
		"id":              doc.ID,
		"codigo_academia": doc.CodigoAcademia,
		"rotulo":          doc.Rotulo,
		"tipo":            doc.Tipo,
		"obrigatorio":     doc.Obrigatorio,
		"anos_academicos": doc.AnosAcademicos,
		"ativo":           doc.Ativo,
		"created_at":      doc.CreatedAt,
		"updated_at":      doc.UpdatedAt,
	}
}

// auditoriaDocumentoExtra monta o contexto de auditoria: a conta é a academia e,
// quando um secretário age em nome dela, o executor é o secretário.
func auditoriaDocumentoExtra(c *gin.Context, academiaID uuid.UUID) db.AuditContext {
	return db.AuditContext{UserID: academiaID.String(), UserType: "academia", IP: c.ClientIP(), Ator: apoio.AtorDaRequisicao(c)}
}

// responderErroDocumentoExtra traduz o erro do repositório: violação de regra
// vira erro de validação; documento inexistente, 404; documento de outra
// academia, 403; o resto é falha interna.
func responderErroDocumentoExtra(c *gin.Context, err error) {
	if regra, ok := cadastros.EhErroRegra(err); ok {
		utils.RespondWithValidationError(c, regra.Err)
		return
	}
	switch {
	case errors.Is(err, cadastros.ErrNaoEncontrado):
		utils.RespondWithNotFoundError(c, "documento extra")
	case errors.Is(err, cadastros.ErrOutraAcademia):
		utils.RespondWithForbiddenError(c, "documento extra não pertence a esta instituição")
	default:
		utils.RespondWithInternalError(c, err)
	}
}

func CriarDocumentoExtra(c *gin.Context) {
	var r documentoExtraPayload
	if err := bindDocumentoExtraPayload(c, &r); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	codigo, id, ok := apoio.Academy(c)
	if !ok {
		return
	}
	doc, err := cadastros.NovoDocumentoExtra(codigo, r.Rotulo, r.Tipo, r.Obrigatorio, r.AnosAcademicos, id)
	if err != nil {
		responderErroDocumentoExtra(c, err)
		return
	}
	// A unicidade do rótulo (entre os ativos) é garantida pelo índice único
	// ux_documentos_extra_rotulo_ativo dentro da transação: não há mais
	// pré-checagem separada, que não protegia duas gravações simultâneas.
	if err := cadastros.NovoDocumentosExtraRepo(apoio.GetDbClient(c)).Criar(c.Request.Context(), auditoriaDocumentoExtra(c, id), doc); err != nil {
		responderErroDocumentoExtra(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "documento extra criado com sucesso", "data": documentoExtraToJSON(doc)})
}

// alterarDocumentoExtra faz o que é comum a atualizar, desativar e reativar:
// valida o id, identifica a academia e delega ao repositório, que carrega com
// bloqueio de linha, confere a academia, aplica a regra e audita.
func alterarDocumentoExtra(c *gin.Context, acao string, fn func(*cadastros.DocumentoExtra) error) (*cadastros.DocumentoExtra, bool) {
	docID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("ID de documento extra inválido"))
		return nil, false
	}
	codigo, id, ok := apoio.Academy(c)
	if !ok {
		return nil, false
	}
	doc, err := cadastros.NovoDocumentosExtraRepo(apoio.GetDbClient(c)).Alterar(c.Request.Context(), auditoriaDocumentoExtra(c, id), docID, codigo, acao, fn)
	if err != nil {
		responderErroDocumentoExtra(c, err)
		return nil, false
	}
	return doc, true
}

func AtualizarDocumentoExtra(c *gin.Context) {
	var r documentoExtraPayload
	if err := bindDocumentoExtraPayload(c, &r); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	doc, ok := alterarDocumentoExtra(c, "DocumentoExtraAtualizado", func(d *cadastros.DocumentoExtra) error {
		return d.Atualizar(r.Rotulo, r.Tipo, r.Obrigatorio, r.AnosAcademicos)
	})
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "documento extra atualizado com sucesso", "data": documentoExtraToJSON(doc)})
}

func toggleDocumentoExtra(c *gin.Context, ativar bool) {
	acao, fn := "DocumentoExtraDesativado", (*cadastros.DocumentoExtra).Desativar
	if ativar {
		acao, fn = "DocumentoExtraReativado", (*cadastros.DocumentoExtra).Reativar
	}
	doc, ok := alterarDocumentoExtra(c, acao, fn)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": documentoExtraToJSON(doc)})
}

func DesativarDocumentoExtra(c *gin.Context) { toggleDocumentoExtra(c, false) }

func ReativarDocumentoExtra(c *gin.Context) { toggleDocumentoExtra(c, true) }

func ListarDocumentosExtraAcademia(c *gin.Context) {
	codigo, _, ok := apoio.Academy(c)
	if !ok {
		return
	}
	ativosOnly := c.Query("ativos") == "true"
	docs, err := apoio.GetDocumentosExtraProjection(c).GetByAcademia(codigo, ativosOnly)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"documentos_extra": docs, "total": len(docs)})
}

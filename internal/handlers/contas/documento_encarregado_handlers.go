package contas

import (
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
	"spuri/internal/projections"
	"spuri/internal/utils"
)

// Plano de Atualizações 2, Parte 9 — o documento (BI ou passaporte) e o PDF são
// da conta do encarregado. Aqui ficam a troca (por ele ou pela academia) e o
// download. O arquivo anterior não é apagado (histórico); a troca é auditada.

func encarregadoPorCodigo(c *gin.Context) (*projections.ContaDTO, bool) {
	conta, err := apoio.GetContasProjection(c).GetEncarregadoPorCodigo(strings.ToUpper(strings.TrimSpace(c.Param("codigo"))))
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	if conta == nil {
		utils.RespondWithNotFoundError(c, "encarregado")
		return nil, false
	}
	return conta, true
}

// exigirEducandoAtual: só a academia que tem AGORA um educando do encarregado
// lê ou altera o documento dele (regra 21).
func exigirEducandoAtual(c *gin.Context, encarregadoID uuid.UUID, codigoAcademia string) bool {
	nivel, _, err := apoio.AcessoDaAcademiaAoEncarregado(c.Request.Context(), apoio.GetDbClient(c).DB(), encarregadoID, codigoAcademia)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return false
	}
	switch nivel {
	case apoio.SemAcesso:
		utils.RespondWithNotFoundError(c, "encarregado")
		return false
	case apoio.AcessoAnterior:
		utils.RespondWithForbiddenError(c, "o vínculo com este encarregado terminou: o documento atual já não é visível para a instituição")
		return false
	}
	return true
}

func academiasAtuaisDoEncarregado(c *gin.Context, encarregadoID uuid.UUID) ([]struct {
	ID     uuid.UUID `db:"id"`
	Codigo string    `db:"codigo_academia"`
}, error) {
	var lista []struct {
		ID     uuid.UUID `db:"id"`
		Codigo string    `db:"codigo_academia"`
	}
	err := apoio.GetDbClient(c).DB().Select(&lista, `
		SELECT DISTINCT a.id, a.codigo_academia FROM projection_encarregado_educandos x
		  JOIN projection_estudantes e ON e.id = x.estudante_id AND e.status IN ('ativo','pendente_documentos')
		  JOIN projection_academias a ON a.codigo_academia = e.codigo_academia
		 WHERE x.encarregado_id = $1 AND x.desvinculado_em IS NULL`, encarregadoID)
	return lista, err
}

// trocarDocumento valida o multipart (tipo, numero, documento), grava o PDF e o
// comando. academias = quem tem de aceitar o passaporte.
func trocarDocumento(c *gin.Context, conta *projections.ContaDTO, codigosQueDecidem []string, ator uuid.UUID, audit db.AuditContext) bool {
	if err := c.Request.ParseMultipartForm(apoio.MaxPDFUploadBytes + 1024); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("envie multipart/form-data com tipo, numero e documento (PDF)"))
		return false
	}
	tipo := strings.TrimSpace(c.PostForm("tipo"))
	numero, err := aggregates.NormalizarNumeroDocumento(tipo, c.PostForm("numero"))
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return false
	}
	fh, err := c.FormFile("documento")
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("o documento em PDF é obrigatório junto do número"))
		return false
	}
	pdf, err := apoio.ReadAndValidatePDF("documento", fh)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return false
	}
	// Passar a usar passaporte exige que ele seja aceito; quem já o usa atualiza.
	if tipo == aggregates.TipoDocumentoPassaporte && (conta.Documento == nil || conta.Documento.Tipo != tipo) {
		for _, codigo := range codigosQueDecidem {
			aceita, err := apoio.AcademiaAceitaPassaporte(c.Request.Context(), apoio.GetDbClient(c), codigo)
			if err != nil {
				utils.RespondWithInternalError(c, err)
				return false
			}
			if !aceita {
				utils.RespondWithValidationError(c, errors.New(apoio.MensagemPassaporteDesativado))
				return false
			}
		}
	}
	doAluno, err := apoio.GetEstudanteProjection(c).DocumentoPrincipalDeEstudanteEscolar(tipo, numero)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return false
	}
	if doAluno {
		utils.RespondWithValidationError(c, fmt.Errorf("o documento do encarregado não pode ser o documento principal de um estudante escolar"))
		return false
	}
	agg, err := apoio.GetRepository(c).Load(conta.ID, aggregates.AggregateEncarregado)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return false
	}
	enc := agg.(*aggregates.Encarregado)
	provider, err := apoio.StorageDaRequisicao(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusServiceUnavailable, err.Error(), err)
		return false
	}
	doc, err := apoio.ArmazenarDocumentoEncarregado(provider, conta.Codigo, tipo, pdf)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return false
	}
	if err := enc.DefinirDocumento(tipo, numero, doc, &ator); err != nil {
		_ = provider.Delete(doc.Path)
		utils.RespondWithValidationError(c, err)
		return false
	}
	if err := apoio.GetRepository(c).SaveWithAudit(enc, audit); err != nil {
		_ = provider.Delete(doc.Path)
		if errors.Is(err, db.ErrDocumentoEncarregadoEmUso) {
			utils.RespondWithConflictError(c, db.ErrDocumentoEncarregadoEmUso.Error())
			return false
		}
		utils.RespondWithInternalError(c, err)
		return false
	}
	return true
}

// DefinirDocumentoEncarregadoAcademia — PUT /academia/encarregados/:codigo/documento
func DefinirDocumentoEncarregadoAcademia(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	conta, ok := encarregadoPorCodigo(c)
	if !ok || !exigirEducandoAtual(c, conta.ID, ac.Codigo) {
		return
	}
	audit := apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")
	if !trocarDocumento(c, conta, []string{ac.Codigo}, atorProfessores(c, ac), audit) {
		return
	}
	ativados := apoio.AtivarPendentesDoEncarregado(c, conta.ID, ac.ID, ac.Codigo, audit)
	c.JSON(http.StatusOK, gin.H{"message": "documento do encarregado atualizado com sucesso", "data": gin.H{"estudantes_ativados": ativados}})
}

// DefinirMeuDocumento — PUT /encarregado/documento-identificacao
func DefinirMeuDocumento(c *gin.Context) {
	conta, ok := minhaContaDeEncarregado(c)
	if !ok {
		return
	}
	academias, err := academiasAtuaisDoEncarregado(c, conta.ID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	codigos := make([]string, 0, len(academias))
	for _, a := range academias {
		codigos = append(codigos, a.Codigo)
	}
	audit := apoio.AuditoriaDaRequisicao(c, conta.ID, "encarregado")
	if !trocarDocumento(c, conta, codigos, conta.ID, audit) {
		return
	}
	ativados := 0
	for _, a := range academias {
		ativados += apoio.AtivarPendentesDoEncarregado(c, conta.ID, a.ID, a.Codigo, audit)
	}
	c.JSON(http.StatusOK, gin.H{"message": "documento atualizado com sucesso", "data": gin.H{"estudantes_ativados": ativados}})
}

func minhaContaDeEncarregado(c *gin.Context) (*projections.ContaDTO, bool) {
	id, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithUnauthorizedError(c)
		return nil, false
	}
	conta, err := apoio.GetContasProjection(c).GetByID(id, aggregates.TipoContaEncarregado)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	if conta == nil {
		utils.RespondWithNotFoundError(c, "encarregado")
		return nil, false
	}
	return conta, true
}

func enviarDocumento(c *gin.Context, conta *projections.ContaDTO) {
	if !conta.Documento.Completo() {
		utils.RespondWithNotFoundError(c, "documento")
		return
	}
	apoio.StreamDocumento(c, "documento_"+conta.Codigo, *conta.Documento.Arquivo)
}

// BaixarDocumentoEncarregadoAcademia — GET /academia/encarregados/:codigo/documento
func BaixarDocumentoEncarregadoAcademia(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	conta, ok := encarregadoPorCodigo(c)
	if !ok || !exigirEducandoAtual(c, conta.ID, ac.Codigo) {
		return
	}
	enviarDocumento(c, conta)
}

// BaixarDocumentoEncarregadoAdmin — GET /dominis/encarregados/:codigo/documento
func BaixarDocumentoEncarregadoAdmin(c *gin.Context) {
	if conta, ok := encarregadoPorCodigo(c); ok {
		enviarDocumento(c, conta)
	}
}

// BaixarMeuDocumento — GET /encarregado/documento-identificacao
func BaixarMeuDocumento(c *gin.Context) {
	if conta, ok := minhaContaDeEncarregado(c); ok {
		enviarDocumento(c, conta)
	}
}

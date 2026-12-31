// Package facturacao expõe a Facturação (Parte 12): configuração e credenciais
// Ulemo, listagem e PDF dos documentos, factura, nota de crédito, reemissão e o
// recibo de cada pagamento. A regra vive em internal/facturacao; aqui só há a
// tradução HTTP e a decisão de QUEM pode ver ou fazer o quê.
package facturacao

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/db"
	fact "spuri/internal/facturacao"
	"spuri/internal/handlers/apoio"
	"spuri/internal/utils"
)

// resolvedor diz em nome de quem (escopo) e com que auditoria o pedido age.
type resolvedor func(c *gin.Context) (fact.Escopo, db.AuditContext, *db.AtorAuditoria, bool)

// Grupo reúne os handlers de um emissor (a academia ou o Spuri/FPP).
type Grupo struct{ resolve resolvedor }

// NovoGrupoAcademia: o escopo é a academia da sessão (a conta efetiva: o
// secretário age como a academia, e o ator real fica na auditoria).
func NovoGrupoAcademia() *Grupo {
	return &Grupo{resolve: func(c *gin.Context) (fact.Escopo, db.AuditContext, *db.AtorAuditoria, bool) {
		id, tipo, codigo, ok := apoio.FinanceActor(c)
		if !ok {
			utils.RespondWithUnauthorizedError(c)
			return fact.Escopo{}, db.AuditContext{}, nil, false
		}
		if tipo != "academia" || codigo == "" {
			utils.RespondWithForbiddenError(c, "apenas a instituição acede à facturação")
			return fact.Escopo{}, db.AuditContext{}, nil, false
		}
		return fact.Escopo{Tipo: fact.EmissorAcademia, Codigo: codigo}, apoio.AuditoriaDaRequisicao(c, id, "academia"), apoio.AtorDaRequisicao(c), true
	}}
}

// NovoGrupoAdmin: o escopo é o Spuri; só o administrador FPP chega aqui (a rota
// exige o papel).
func NovoGrupoAdmin() *Grupo {
	return &Grupo{resolve: func(c *gin.Context) (fact.Escopo, db.AuditContext, *db.AtorAuditoria, bool) {
		id, tipo, _, ok := apoio.FinanceActor(c)
		if !ok {
			utils.RespondWithUnauthorizedError(c)
			return fact.Escopo{}, db.AuditContext{}, nil, false
		}
		if tipo != "admin" || apoio.VerificarPermissaoAdmin(c, "fpp") != nil {
			utils.RespondWithForbiddenError(c, "sem permissão de facturação do Spuri")
			return fact.Escopo{}, db.AuditContext{}, nil, false
		}
		return fact.Escopo{Tipo: fact.EmissorSpuri}, apoio.AuditoriaDaRequisicao(c, id, "admin"), nil, true
	}}
}

func servico(c *gin.Context) *fact.Servico {
	if fact.Padrao == nil {
		utils.RespondWithServiceUnavailable(c, errors.New("facturação indisponível"))
		return nil
	}
	return fact.Padrao
}

func responderErro(c *gin.Context, err error) {
	switch {
	case errors.Is(err, fact.ErrNaoEncontrado), errors.Is(err, sql.ErrNoRows):
		utils.RespondWithNotFoundError(c, "documento de facturação")
	case errors.Is(err, fact.ErrSemCredenciais), errors.Is(err, fact.ErrEstadoInvalido), errors.Is(err, fact.ErrModuloInativo):
		utils.RespondWithConflictError(c, err.Error())
	case errors.Is(err, fact.ErrCredenciaisInvalidas):
		utils.RespondWithError(c, http.StatusUnprocessableEntity, err.Error(), err)
	case errors.Is(err, fact.ErrUlemoIndisponivel):
		utils.RespondWithServiceUnavailable(c, err)
	case errors.Is(err, fact.ErrConfiguracaoInvalida), errors.Is(err, fact.ErrCobrancaInvalida),
		errors.Is(err, fact.ErrNotaCreditoInvalida), errors.Is(err, fact.ErrValorNotaCredito):
		utils.RespondWithValidationError(c, err)
	default:
		utils.RespondWithInternalError(c, err)
	}
}

func parseID(c *gin.Context, nome string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(nome))
	if err != nil {
		utils.RespondWithValidationError(c, errors.New("identificador inválido"))
		return uuid.Nil, false
	}
	return id, true
}

// ─── Emissor: configuração e credenciais ───────────────────────────────────

func (g *Grupo) ObterConfiguracao(c *gin.Context) {
	esc, _, _, ok := g.resolve(c)
	if !ok {
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	e, err := s.ObterEmissor(c.Request.Context(), esc)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"emissor": e})
}

func (g *Grupo) SalvarConfiguracao(c *gin.Context) {
	esc, audit, ator, ok := g.resolve(c)
	if !ok {
		return
	}
	var in fact.ConfigInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	e, err := s.SalvarConfiguracao(c.Request.Context(), esc, in, audit, ator)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"emissor": e})
}

func (g *Grupo) SalvarCredenciais(c *gin.Context) {
	esc, audit, ator, ok := g.resolve(c)
	if !ok {
		return
	}
	var in fact.CredenciaisInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	e, err := s.SalvarCredenciais(c.Request.Context(), esc, in, audit, ator)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"emissor": e})
}

func (g *Grupo) RemoverCredenciais(c *gin.Context) {
	esc, audit, ator, ok := g.resolve(c)
	if !ok {
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	e, err := s.RemoverCredenciais(c.Request.Context(), esc, audit, ator)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"emissor": e})
}

// ─── Documentos ────────────────────────────────────────────────────────────

func (g *Grupo) ListarDocumentos(c *gin.Context) {
	esc, _, _, ok := g.resolve(c)
	if !ok {
		return
	}
	f := fact.FiltroDocumentos{Tipo: c.Query("tipo"), Estado: c.Query("estado"), BackupEstado: c.Query("backup_estado")}
	if esc.Tipo == fact.EmissorSpuri {
		f.CodigoAcademia = strings.TrimSpace(c.Query("codigo_academia"))
	}
	if v := c.Query("cobranca_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			utils.RespondWithValidationError(c, errors.New("cobranca_id inválido"))
			return
		}
		f.CobrancaID = &id
	}
	f.Limite, _ = strconv.Atoi(c.Query("limite"))
	f.Deslocamento, _ = strconv.Atoi(c.Query("deslocamento"))
	s := servico(c)
	if s == nil {
		return
	}
	lista, err := s.Listar(c.Request.Context(), esc, f)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, lista)
}

func (g *Grupo) ObterDocumento(c *gin.Context) {
	esc, _, _, ok := g.resolve(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	d, err := s.ObterDocumento(c.Request.Context(), esc, id)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"documento": d})
}

func (g *Grupo) PDFDoDocumento(c *gin.Context) {
	esc, _, _, ok := g.resolve(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	pdf, nome, err := s.PDFDoDocumento(c.Request.Context(), esc, id)
	if err != nil {
		responderErro(c, err)
		return
	}
	enviarPDF(c, pdf, nome)
}

func (g *Grupo) EmitirFactura(c *gin.Context) {
	esc, audit, ator, ok := g.resolve(c)
	if !ok {
		return
	}
	var in struct {
		CobrancaID     string `json:"cobranca_id" binding:"required"`
		DataVencimento string `json:"data_vencimento"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	cobranca, err := uuid.Parse(in.CobrancaID)
	if err != nil {
		utils.RespondWithValidationError(c, errors.New("cobranca_id inválido"))
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	d, err := s.EmitirFactura(c.Request.Context(), esc, cobranca, in.DataVencimento, audit, ator)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"documento": d})
}

func (g *Grupo) ReemitirDocumento(c *gin.Context) {
	esc, audit, ator, ok := g.resolve(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	d, err := s.ReemitirDocumento(c.Request.Context(), esc, id, audit, ator)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"documento": d})
}

func (g *Grupo) EmitirNotaCredito(c *gin.Context) {
	esc, audit, ator, ok := g.resolve(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var in struct {
		Valor  float64 `json:"valor" binding:"required"`
		Motivo string  `json:"motivo" binding:"required"`
		Causa  string  `json:"causa" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	d, err := s.EmitirNotaCredito(c.Request.Context(), esc, id, in.Valor, in.Motivo, in.Causa, audit, ator)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"documento": d})
}

func enviarPDF(c *gin.Context, pdf []byte, nome string) {
	c.Header("Content-Disposition", `attachment; filename="`+nome+`"`)
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "application/pdf", pdf)
}

// ─── Recibo de um pagamento (estudante, encarregado, academia, FPP) ────────

// leitor identifica quem consulta o recibo e decide o que lhe pertence.
func leitor(c *gin.Context) (fact.Leitor, bool) {
	id, tipo, codigo, ok := apoio.FinanceActor(c)
	if !ok {
		utils.RespondWithUnauthorizedError(c)
		return fact.Leitor{}, false
	}
	switch tipo {
	case "estudante":
		var cod string
		err := apoio.GetDBClient(c).DB().QueryRowContext(c.Request.Context(), `SELECT codigo_estudante FROM projection_estudantes WHERE id = $1`, id).Scan(&cod)
		if err != nil {
			utils.RespondWithForbiddenError(c, "sem permissão para consultar recibos")
			return fact.Leitor{}, false
		}
		return fact.Leitor{Tipo: "estudante", CodigoEstudante: cod}, true
	case "academia":
		return fact.Leitor{Tipo: "academia", CodigoAcademia: codigo}, true
	case "admin":
		if apoio.VerificarPermissaoAdmin(c, "fpp") != nil {
			utils.RespondWithForbiddenError(c, "sem permissão financeira FPP")
			return fact.Leitor{}, false
		}
		return fact.Leitor{Tipo: "admin"}, true
	}
	utils.RespondWithForbiddenError(c, "sem permissão para consultar recibos")
	return fact.Leitor{}, false
}

// ReciboDaCobranca: GET /facturacao/recibos/cobranca/:cobranca_id
func ReciboDaCobranca(c *gin.Context) {
	l, ok := leitor(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "cobranca_id")
	if !ok {
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	r, err := s.ReciboDaCobranca(c.Request.Context(), id, l)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"recibo": r})
}

// RecibosEmLote: GET /facturacao/recibos?cobranca_ids=a,b,c (até 50)
func RecibosEmLote(c *gin.Context) {
	l, ok := leitor(c)
	if !ok {
		return
	}
	var ids []uuid.UUID
	for _, p := range strings.Split(c.Query("cobranca_ids"), ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := uuid.Parse(p)
		if err != nil {
			utils.RespondWithValidationError(c, errors.New("cobranca_ids inválido"))
			return
		}
		ids = append(ids, id)
	}
	s := servico(c)
	if s == nil {
		return
	}
	m, err := s.RecibosDasCobrancas(c.Request.Context(), ids, l)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"recibos": m})
}

// PDFDoRecibo: GET /facturacao/recibos/cobranca/:cobranca_id/pdf
func PDFDoRecibo(c *gin.Context) {
	l, ok := leitor(c)
	if !ok {
		return
	}
	id, ok := parseID(c, "cobranca_id")
	if !ok {
		return
	}
	s := servico(c)
	if s == nil {
		return
	}
	pdf, nome, err := s.PDFDaCobranca(c.Request.Context(), id, l)
	if err != nil {
		responderErro(c, err)
		return
	}
	enviarPDF(c, pdf, nome)
}

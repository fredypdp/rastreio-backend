package avaliacoes

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/projections"
	"spuri/internal/utils"
)

// ============================================================================
// POST /academia/avaliacao-final
// ============================================================================

func ListarAvaliacoes(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	userType, _ := middleware.GetUserType(c)
	avaliacaoProj := apoio.GetAvaliacaoFinalProjection(c)
	filtros, err := parseFiltrosAvaliacaoFinal(c)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}

	switch userType {
	case "estudante":
		estudanteProj := apoio.GetEstudanteProjection(c)
		estudante, err := estudanteProj.GetByID(userID)
		if err != nil || estudante == nil {
			utils.RespondWithNotFoundError(c, "estudante")
			return
		}
		avaliacoes, err := avaliacaoProj.GetByEstudante(estudante.CodigoEstudante)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		avaliacoes = filtrarAvaliacoesMemoria(avaliacoes, filtros)
		avaliacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, avaliacoes)
		c.JSON(http.StatusOK, gin.H{"avaliacoes": avaliacoes, "total": len(avaliacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})

	case "academia":
		academiaProj := apoio.GetAcademiaProjection(c)
		academiaDTO, err := academiaProj.GetByID(userID)
		if err != nil || academiaDTO == nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if filtros.CodigoAcademia != nil && *filtros.CodigoAcademia != academiaDTO.CodigoAcademia {
			utils.RespondWithForbiddenError(c, "instituição só pode consultar os próprios dados")
			return
		}
		filtros.CodigoAcademia = &academiaDTO.CodigoAcademia
		avaliacoes, err := avaliacaoProj.ListByFilters(filtros.CodigoAcademia, nil, filtros.toProjectionFilters())
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		avaliacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, avaliacoes)
		c.JSON(http.StatusOK, gin.H{"avaliacoes": avaliacoes, "total": len(avaliacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})

	default: // admin
		if filtros.CodigoTurma != nil && filtros.CodigoAcademia == nil {
			utils.RespondWithValidationError(c, fmt.Errorf("filtro codigo_turma exige codigo_academia para consultas admin"))
			return
		}
		avaliacoes, err := avaliacaoProj.ListByFilters(filtros.CodigoAcademia, nil, filtros.toProjectionFilters())
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		avaliacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, avaliacoes)
		c.JSON(http.StatusOK, gin.H{"avaliacoes": avaliacoes, "total": len(avaliacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})
	}
}

// ============================================================================
// GET /avaliacoes-estudante/:codigo
// Apenas academia e admin (middleware.RequireAcademiaOuAdmin aplicado na rota).
// Academia → verifica se o estudante pertence à academia antes de retornar.
// Admin    → acesso irrestrito.
// ============================================================================

func GetAvaliacoesFinaisEstudante(c *gin.Context) {
	codigoEstudante := c.Param("codigo")
	userID, _ := middleware.GetUserID(c)
	userType, _ := middleware.GetUserType(c)

	estudanteProj := apoio.GetEstudanteProjection(c)
	estudante, err := estudanteProj.GetByCodigo(codigoEstudante)
	if err != nil || estudante == nil {
		utils.RespondWithNotFoundError(c, "estudante")
		return
	}

	// SEC-12/13 handler defense in depth: bloquear estudante deletado
	if estudante.Status == "deletado" {
		utils.RespondWithError(c, http.StatusUnauthorized, "conta indisponível. Entre em contato com a sua instituição ou com o suporte.", nil)
		return
	}

	// Pendência de recálculo: a academia só sabe das suas.
	academiaDoRecalculo := ""
	if userType == "academia" {
		academiaProj := apoio.GetAcademiaProjection(c)
		academiaDTO, _ := academiaProj.GetByID(userID)
		if academiaDTO == nil {
			utils.RespondWithForbiddenError(c, "instituição não encontrada")
			return
		}
		// SEC-12 handler defense in depth: bloquear se academia inativa
		if academiaDTO.Status != "ativo" {
			utils.RespondWithError(c, http.StatusUnauthorized, "instituição inativa. Entre em contato com o administrador.", nil)
			return
		}
		// SEC-15: forced filtering via vinculos projection (isola mesmo se codigo_academia mudou ou estudante inativo)
		temAcesso, _, err := apoio.AcessoAcademiaAoEstudante(c, academiaDTO.CodigoAcademia, estudante)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if temAcesso == apoio.SemAcesso {
			utils.RespondWithForbiddenError(c, "Estudante não possui vínculo com esta instituição")
			return
		}
		academiaDoRecalculo = academiaDTO.CodigoAcademia
	}

	avaliacaoProj := apoio.GetAvaliacaoFinalProjection(c)
	avaliacoes, err := avaliacaoProj.GetByEstudante(codigoEstudante)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	filtros, err := parseFiltrosAvaliacaoFinal(c)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	if filtros.SoRecalculadas {
		avaliacoes = filtrarAvaliacoesMemoria(avaliacoes, filtrosAvaliacaoFinal{SoRecalculadas: true})
	}
	pendente, err := avaliacaoProj.RecalculoPendente(codigoEstudante, academiaDoRecalculo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}

	avaliacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, avaliacoes)
	c.JSON(http.StatusOK, gin.H{
		"codigo_estudante":   codigoEstudante,
		"nome":               estudante.Nome,
		"avaliacoes":         avaliacoes,
		"recalculo_pendente": pendente,
		"total":              len(avaliacoes),
		"total_geral":        totalGeral,
		"limit":              limit,
		"offset":             offset,
	})
}

// ============================================================================
// GET /aprovacoes
// Estudante → suas próprias aprovações
// Academia  → aprovações dos estudantes da academia
// Admin     → todas as aprovações do sistema
// ============================================================================

func ListarAprovacoes(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	userType, _ := middleware.GetUserType(c)
	avaliacaoProj := apoio.GetAvaliacaoFinalProjection(c)
	filtros, err := parseFiltrosAvaliacaoFinal(c)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	aprovado := true

	switch userType {
	case "estudante":
		estudanteProj := apoio.GetEstudanteProjection(c)
		estudante, err := estudanteProj.GetByID(userID)
		if err != nil || estudante == nil {
			utils.RespondWithNotFoundError(c, "estudante")
			return
		}
		aprovacoes, err := avaliacaoProj.GetAprovacoesByEstudante(estudante.CodigoEstudante)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		aprovacoes = filtrarAvaliacoesMemoria(aprovacoes, filtros)
		aprovacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, aprovacoes)
		c.JSON(http.StatusOK, gin.H{"aprovacoes": aprovacoes, "total": len(aprovacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})

	case "academia":
		academiaProj := apoio.GetAcademiaProjection(c)
		academiaDTO, err := academiaProj.GetByID(userID)
		if err != nil || academiaDTO == nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if filtros.CodigoAcademia != nil && *filtros.CodigoAcademia != academiaDTO.CodigoAcademia {
			utils.RespondWithForbiddenError(c, "instituição só pode consultar os próprios dados")
			return
		}
		filtros.CodigoAcademia = &academiaDTO.CodigoAcademia
		aprovacoes, err := avaliacaoProj.ListByFilters(filtros.CodigoAcademia, &aprovado, filtros.toProjectionFilters())
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		aprovacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, aprovacoes)
		c.JSON(http.StatusOK, gin.H{"aprovacoes": aprovacoes, "total": len(aprovacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})

	default: // admin
		if filtros.CodigoTurma != nil && filtros.CodigoAcademia == nil {
			utils.RespondWithValidationError(c, fmt.Errorf("filtro codigo_turma exige codigo_academia para consultas admin"))
			return
		}
		aprovacoes, err := avaliacaoProj.ListByFilters(filtros.CodigoAcademia, &aprovado, filtros.toProjectionFilters())
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		aprovacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, aprovacoes)
		c.JSON(http.StatusOK, gin.H{"aprovacoes": aprovacoes, "total": len(aprovacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})
	}
}

// ============================================================================
// GET /reprovacoes
// ============================================================================

func ListarReprovacoes(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	userType, _ := middleware.GetUserType(c)
	avaliacaoProj := apoio.GetAvaliacaoFinalProjection(c)
	filtros, err := parseFiltrosAvaliacaoFinal(c)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	aprovado := false

	switch userType {
	case "estudante":
		estudanteProj := apoio.GetEstudanteProjection(c)
		estudante, err := estudanteProj.GetByID(userID)
		if err != nil || estudante == nil {
			utils.RespondWithNotFoundError(c, "estudante")
			return
		}
		reprovacoes, err := avaliacaoProj.GetReprovacoesByEstudante(estudante.CodigoEstudante)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		reprovacoes = filtrarAvaliacoesMemoria(reprovacoes, filtros)
		reprovacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, reprovacoes)
		c.JSON(http.StatusOK, gin.H{"reprovacoes": reprovacoes, "total": len(reprovacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})

	case "academia":
		academiaProj := apoio.GetAcademiaProjection(c)
		academiaDTO, err := academiaProj.GetByID(userID)
		if err != nil || academiaDTO == nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if filtros.CodigoAcademia != nil && *filtros.CodigoAcademia != academiaDTO.CodigoAcademia {
			utils.RespondWithForbiddenError(c, "instituição só pode consultar os próprios dados")
			return
		}
		filtros.CodigoAcademia = &academiaDTO.CodigoAcademia
		reprovacoes, err := avaliacaoProj.ListByFilters(filtros.CodigoAcademia, &aprovado, filtros.toProjectionFilters())
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		reprovacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, reprovacoes)
		c.JSON(http.StatusOK, gin.H{"reprovacoes": reprovacoes, "total": len(reprovacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})

	default: // admin
		if filtros.CodigoTurma != nil && filtros.CodigoAcademia == nil {
			utils.RespondWithValidationError(c, fmt.Errorf("filtro codigo_turma exige codigo_academia para consultas admin"))
			return
		}
		reprovacoes, err := avaliacaoProj.ListByFilters(filtros.CodigoAcademia, &aprovado, filtros.toProjectionFilters())
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		reprovacoes, totalGeral, limit, offset := apoio.PaginarAvaliacoesFinais(c, reprovacoes)
		c.JSON(http.StatusOK, gin.H{"reprovacoes": reprovacoes, "total": len(reprovacoes), "total_geral": totalGeral, "limit": limit, "offset": offset})
	}
}

type filtrosAvaliacaoFinal struct {
	Nivel             *string
	AnoLectivo        *string
	AnoAcademicoAtual *string
	CodigoTurma       *string
	CodigoAcademia    *string
	Type              *string
	SoRecalculadas    bool
}

func parseFiltrosAvaliacaoFinal(c *gin.Context) (filtrosAvaliacaoFinal, error) {
	parse := func(name string) *string {
		value := strings.TrimSpace(c.Query(name))
		if value == "" {
			return nil
		}
		return &value
	}
	f := filtrosAvaliacaoFinal{
		Nivel:             parse("nivel"),
		AnoLectivo:        parse("ano_letivo"),
		AnoAcademicoAtual: parse("ano_academico_atual"),
		CodigoTurma:       parse("codigo_turma"),
		CodigoAcademia:    parse("codigo_academia"),
		Type:              parse("type"),
		SoRecalculadas:    c.Query("so_recalculadas") == "true",
	}
	if parse("tipo_ensino") != nil {
		return f, fmt.Errorf("campo legado tipo_ensino não é aceito; use nivel")
	}
	if f.Nivel != nil {
		switch *f.Nivel {
		case "fundamental", "medio", "superior":
		default:
			return f, fmt.Errorf("nivel deve ser: fundamental, medio ou superior")
		}
	}
	return f, nil
}

func (f filtrosAvaliacaoFinal) toProjectionFilters() projections.AvaliacaoFinalFilters {
	return projections.AvaliacaoFinalFilters{
		TipoEnsino:        f.Nivel,
		AnoLectivo:        f.AnoLectivo,
		AnoAcademicoAtual: f.AnoAcademicoAtual,
		CodigoTurma:       f.CodigoTurma,
		Type:              f.Type,
		SoRecalculadas:    f.SoRecalculadas,
	}
}

func filtrarAvaliacoesMemoria(in []projections.AvaliacaoFinalDTO, f filtrosAvaliacaoFinal) []projections.AvaliacaoFinalDTO {
	out := make([]projections.AvaliacaoFinalDTO, 0, len(in))
	for _, a := range in {
		if f.Nivel != nil && a.TipoEnsino != *f.Nivel {
			continue
		}
		if f.AnoLectivo != nil && a.AnoLectivo != *f.AnoLectivo {
			continue
		}
		if f.AnoAcademicoAtual != nil && a.AnoAcademicoAtual != *f.AnoAcademicoAtual {
			continue
		}
		if f.Type != nil && a.Type != *f.Type {
			continue
		}
		if f.SoRecalculadas && a.RecalculadaEm == nil {
			continue
		}
		out = append(out, a)
	}
	return out
}

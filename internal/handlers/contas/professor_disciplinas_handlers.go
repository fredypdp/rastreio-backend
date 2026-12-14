package contas

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/utils"
)

// Tarefa 149 — disciplinas do professor.
//
// O que o professor PODE lecionar é a disciplina: matéria + ano acadêmico (o curso vem da
// matéria). Ela é definida no cadastro e aqui. O vínculo com a TURMA é outra coisa e é feito
// na gestão de turma (turma_professores_handlers.go): só quem tem a disciplina pode ser
// escolhido para a turma.

// AtribuirDisciplinaProfessor — POST /academia/professores/:id/disciplinas
func AtribuirDisciplinaProfessor(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	dto, ok := contaDaAcademia(c, ac, aggregates.TipoContaProfessor)
	if !ok {
		return
	}
	var req pedidoDisciplina
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
		return
	}
	req.AnoAcademico = strings.TrimSpace(req.AnoAcademico)
	if err := validarDisciplina(c, ac, req); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	prof, ok := carregarProfessor(c, dto.ID)
	if !ok {
		return
	}
	por := atorProfessores(c, ac)
	id, err := prof.AtribuirDisciplina(req.MateriaID, req.AnoAcademico, &por)
	if err != nil {
		if prof.TemDisciplina(req.MateriaID, req.AnoAcademico) {
			utils.RespondWithConflictError(c, err.Error())
			return
		}
		utils.RespondWithValidationError(c, err)
		return
	}
	if err := apoio.GetRepository(c).SaveWithAudit(prof, apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "disciplina atribuída com sucesso", "data": gin.H{
		"id": id, "professor_id": dto.ID, "materia_id": req.MateriaID, "ano_academico": req.AnoAcademico,
	}})
}

// RemoverDisciplinaProfessor — DELETE /academia/professores/:id/disciplinas/:disciplina_id
// Recusa (409) enquanto o professor ainda leciona a matéria naquele ano em alguma turma:
// primeiro se troca o professor da turma na gestão de turma.
func RemoverDisciplinaProfessor(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	dto, ok := contaDaAcademia(c, ac, aggregates.TipoContaProfessor)
	if !ok {
		return
	}
	did, err := uuid.Parse(c.Param("disciplina_id"))
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("disciplina_id inválido"))
		return
	}
	prof, ok := carregarProfessor(c, dto.ID)
	if !ok {
		return
	}
	disc, existe := prof.Disciplinas[did]
	if !existe {
		utils.RespondWithNotFoundError(c, "disciplina")
		return
	}
	turmas, err := apoio.GetContasProjection(c).VinculosAtivosDaDisciplina(dto.ID, disc.MateriaID, disc.AnoAcademico)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if len(turmas) > 0 {
		utils.RespondWithConflictError(c, fmt.Errorf("o professor ainda leciona esta matéria nas turmas %s: troque o professor dessas turmas na gestão de turma antes de retirar a disciplina", strings.Join(turmas, ", ")).Error())
		return
	}
	por := atorProfessores(c, ac)
	if err := prof.RemoverDisciplina(did, &por, "removida_pela_academia"); err != nil {
		utils.RespondWithNotFoundError(c, "disciplina")
		return
	}
	if err := apoio.GetRepository(c).SaveWithAudit(prof, apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "disciplina removida com sucesso"})
}

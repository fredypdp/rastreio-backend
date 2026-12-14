package contas

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/projections"
	"spuri/internal/utils"
)

// Tarefa 149 — professores da turma (gestão de turma).
//
// O vínculo professor ↔ turma deixou o cadastro do professor: é definido aqui, por matéria da
// turma. Quem pode ser escolhido é o professor ATIVO que tem a disciplina (a matéria no ano
// acadêmico da turma). Um professor por turma+matéria. A futura gestão de horários usa o
// mesmo ponto.
//
//	GET /academia/turma/:codigo/professores
//	PUT /academia/turma/:codigo/professores/:materia_id   { "professor_id": "<uuid>" | null }

// turmaDaAcademia carrega a turma pelo código e verifica se serve para ter professores.
func turmaParaProfessores(c *gin.Context, ac *academiaCtx) (*projections.TurmaDTO, bool) {
	codigo := strings.TrimSpace(c.Param("codigo"))
	turma, err := apoio.GetTurmasProjection(c).GetByCodigoTurma(codigo, ac.Codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	if turma == nil {
		utils.RespondWithNotFoundError(c, "turma")
		return nil, false
	}
	if turma.TipoAgrupamento == "grupo" {
		utils.RespondWithValidationError(c, fmt.Errorf("grupos do 4º ano médio não têm professores por matéria"))
		return nil, false
	}
	return turma, true
}

// materiaDaTurma diz se a matéria pertence à turma: mesmo nível, oferecida no ano acadêmico
// da turma e, quando ambas têm curso, do mesmo curso.
func materiaDaTurma(m projections.MateriaDTO, t *projections.TurmaDTO) bool {
	if m.Status != "ativo" {
		return false
	}
	nivelTurma := aggregates.NivelDoAnoAcademico(t.Nivel)
	if nivelTurma == "escopo_desconhecido" {
		nivelTurma = t.Nivel // turmas antigas guardam só o nível ("superior")
	}
	if m.Type != nivelTurma {
		return false
	}
	oferece := false
	for _, ano := range m.AnosAcademicos {
		if ano == t.Nivel {
			oferece = true
		}
	}
	if !oferece && !(len(m.AnosAcademicos) == 0 && t.Nivel == "superior") {
		return false
	}
	if m.CursoID != nil && t.CursoID != nil && *m.CursoID != *t.CursoID {
		return false
	}
	return true
}

// ListarProfessoresDaTurma — GET /academia/turma/:codigo/professores
func ListarProfessoresDaTurma(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	turma, ok := turmaParaProfessores(c, ac)
	if !ok {
		return
	}
	materias, err := apoio.GetMateriasProjection(c).GetActiveByAcademia(ac.Codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	proj := apoio.GetContasProjection(c)
	saida := []gin.H{}
	for _, m := range materias {
		if !materiaDaTurma(m, turma) {
			continue
		}
		candidatos, err := proj.ProfessoresHabilitados(ac.Codigo, m.ID, turma.Nivel)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		var atual gin.H
		v, err := proj.VinculoDaTurmaMateria(ac.Codigo, turma.CodigoTurma, m.ID)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if v != nil {
			if p, err := proj.GetByID(v.ProfessorID, aggregates.TipoContaProfessor); err == nil && p != nil {
				atual = gin.H{"id": p.ID, "codigo": p.Codigo, "nome": p.Nome, "vinculo_id": v.ID}
			}
		}
		saida = append(saida, gin.H{"materia_id": m.ID, "materia": m.Nome, "professor": atual, "candidatos": candidatos})
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"turma":    gin.H{"codigo_turma": turma.CodigoTurma, "nivel": turma.Nivel, "curso_id": turma.CursoID, "status": turma.Status},
		"materias": saida,
	}})
}

type pedidoProfessorDaTurma struct {
	// ProfessorID nulo (ou ausente) tira o professor da matéria nesta turma.
	ProfessorID *uuid.UUID `json:"professor_id"`
}

// DefinirProfessorDaTurma — PUT /academia/turma/:codigo/professores/:materia_id
func DefinirProfessorDaTurma(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	turma, ok := turmaParaProfessores(c, ac)
	if !ok {
		return
	}
	materiaID, err := uuid.Parse(c.Param("materia_id"))
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("materia_id inválido"))
		return
	}
	var req pedidoProfessorDaTurma
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
		return
	}
	materia, err := apoio.GetMateriasProjection(c).GetByID(materiaID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if materia == nil || materia.CodigoAcademia != ac.Codigo || !materiaDaTurma(*materia, turma) {
		utils.RespondWithValidationError(c, fmt.Errorf("esta matéria não pertence a esta turma (nível, ano acadêmico ou curso diferentes, ou matéria inativa)"))
		return
	}
	proj := apoio.GetContasProjection(c)
	atual, err := proj.VinculoDaTurmaMateria(ac.Codigo, turma.CodigoTurma, materiaID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	por := atorProfessores(c, ac)
	repo := apoio.GetRepository(c)
	audit := apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")

	// Tirar o professor.
	if req.ProfessorID == nil || *req.ProfessorID == uuid.Nil {
		if atual == nil {
			c.JSON(http.StatusOK, gin.H{"message": "a matéria já está sem professor nesta turma", "data": gin.H{"professor": nil}})
			return
		}
		origem, ok := carregarProfessor(c, atual.ProfessorID)
		if !ok {
			return
		}
		if err := origem.RemoverVinculo(atual.ID, &por, "removido_na_gestao_de_turma"); err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
		if err := repo.SaveWithAudit(origem, audit); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "professor retirado da turma nesta matéria", "data": gin.H{"professor": nil}})
		return
	}

	// Escolher o professor: só em turma ativa.
	if turma.Status != "ativo" {
		utils.RespondWithValidationError(c, fmt.Errorf("a turma '%s' está %s", turma.CodigoTurma, turma.Status))
		return
	}
	destino, err := proj.GetByID(*req.ProfessorID, aggregates.TipoContaProfessor)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if destino == nil || destino.Status != aggregates.StatusContaAtivo || destino.CodigoAcademia == nil || *destino.CodigoAcademia != ac.Codigo {
		utils.RespondWithNotFoundError(c, "professor ativo")
		return
	}
	tem, err := proj.ProfessorTemDisciplina(destino.ID, materiaID, turma.Nivel)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if !tem {
		utils.RespondWithValidationError(c, fmt.Errorf("o professor '%s' não tem a disciplina '%s' no ano acadêmico '%s': atribua-a no cadastro do professor", destino.Nome, materia.Nome, turma.Nivel))
		return
	}
	if atual != nil && atual.ProfessorID == destino.ID {
		c.JSON(http.StatusOK, gin.H{"message": "o professor já está nesta matéria da turma", "data": gin.H{"professor_id": destino.ID, "vinculo_id": atual.ID}})
		return
	}
	novo, ok := carregarProfessor(c, destino.ID)
	if !ok {
		return
	}
	if atual != nil {
		// Troca: o vínculo sai do professor atual e entra no novo, nessa ordem (a projeção
		// nunca vê dois professores no mesmo par). Se a segunda gravação falhar, o vínculo
		// volta ao professor de origem.
		origem, ok := carregarProfessor(c, atual.ProfessorID)
		if !ok {
			return
		}
		if err := origem.RemoverVinculo(atual.ID, &por, "reatribuido"); err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
		novoID, err := novo.AtribuirVinculo(turma.CodigoTurma, materiaID, &por)
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
		if err := repo.SaveWithAudit(origem, audit); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if err := repo.SaveWithAudit(novo, audit); err != nil {
			if volta, ok := recarregarSilencioso(c, atual.ProfessorID); ok {
				if _, e := volta.AtribuirVinculo(turma.CodigoTurma, materiaID, &por); e == nil {
					_ = repo.SaveWithAudit(volta, audit)
				}
			}
			utils.RespondWithInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "professor da turma trocado com sucesso", "data": gin.H{"professor_id": destino.ID, "vinculo_id": novoID}})
		return
	}
	novoID, err := novo.AtribuirVinculo(turma.CodigoTurma, materiaID, &por)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	if err := repo.SaveWithAudit(novo, audit); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "professor atribuído à turma com sucesso", "data": gin.H{"professor_id": destino.ID, "vinculo_id": novoID}})
}

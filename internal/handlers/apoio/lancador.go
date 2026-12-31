package apoio

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/middleware"
	"spuri/internal/projections"
	"spuri/internal/utils"
)

// Plano 2, Parte 2 — notas e faltas só por professores.
//
// Lancador é quem escreve uma nota ou uma falta: sempre um professor, sempre em
// nome da academia em que ele leciona. A academia e o secretário só consultam.
// O mesmo tipo serve às rotas diretas (/professor/...) e aos lotes assíncronos
// (o worker monta o contexto com o tipo e o id da conta que criou o lote).
type Lancador struct {
	// Academia é a academia em que o professor leciona (sempre ativa).
	Academia *projections.AcademiaDTO
	// AutorID é o id da conta do professor: vai para registrado_por / corrigido_por.
	AutorID uuid.UUID
	// Auditoria é o contexto de auditoria: a conta que agiu é o próprio professor.
	Auditoria db.AuditContext
}

// ProfessorComoLancador resolve o professor da requisição. Responde o erro e
// devolve false quando a conta não é de professor, não tem academia ou a
// academia não está ativa.
func ProfessorComoLancador(c *gin.Context) (*Lancador, bool) {
	tipo, _ := middleware.GetUserType(c)
	if tipo != "professor" {
		// Mesma resposta do middleware de perfil: só professor lança.
		utils.RespondWithForbiddenError(c, "apenas professores lançam notas e faltas")
		return nil, false
	}
	id, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithUnauthorizedError(c)
		return nil, false
	}
	codigo := ""
	if v, existe := c.Get("codigo_academia"); existe {
		codigo, _ = v.(string)
	}
	if strings.TrimSpace(codigo) == "" {
		// Lote assíncrono: o worker só leva o id e o tipo; a academia vem da conta.
		var cod sql.NullString
		err := GetDbClient(c).DB().QueryRow(
			`SELECT codigo_academia FROM projection_contas_pessoa WHERE id = $1 AND tipo = 'professor'`, id,
		).Scan(&cod)
		if err != nil && err != sql.ErrNoRows {
			utils.RespondWithInternalError(c, err)
			return nil, false
		}
		codigo = cod.String
	}
	if strings.TrimSpace(codigo) == "" {
		utils.RespondWithForbiddenError(c, "professor sem instituição")
		return nil, false
	}
	academia, err := GetAcademiaProjection(c).GetByCodigo(codigo)
	if err != nil || academia == nil {
		utils.RespondWithNotFoundError(c, "academia")
		return nil, false
	}
	if academia.Status != "ativo" {
		utils.RespondWithForbiddenError(c, "instituição inativa. Entre em contato com o administrador.")
		return nil, false
	}
	return &Lancador{
		Academia:  academia,
		AutorID:   id,
		Auditoria: db.AuditContext{UserID: id.String(), UserType: "professor", IP: c.ClientIP()},
	}, true
}

// ProfessorLecionaAoEstudante diz se o professor tem vínculo ATIVO com uma turma
// da academia que contém o estudante e com a matéria informada (turma + matéria).
// É a única autorização para lançar ou corrigir: o vínculo atual manda, não o
// autor original (se o professor sai, o novo vínculo passa a poder corrigir).
//
// O estudante conta se está HOJE na turma ou se esteve nela durante o ano letivo do registro (a turma
// guarda o histórico do ano letivo): quando a avaliação final aprova o estudante, ele sai da turma de
// origem, e o professor dessa turma precisa continuar podendo corrigir as notas e faltas daquele ano.
func ProfessorLecionaAoEstudante(c *gin.Context, l *Lancador, codigoEstudante string, materiaID uuid.UUID, anoLectivo string) (bool, error) {
	var ok bool
	err := GetDbClient(c).DB().QueryRow(`
		SELECT EXISTS (
			SELECT 1
			  FROM projection_professor_vinculos v
			  JOIN projection_turmas t
			    ON t.codigo_academia = v.codigo_academia AND t.codigo_turma = v.codigo_turma
			 WHERE v.professor_id = $1
			   AND v.codigo_academia = $2
			   AND v.materia_id = $3
			   AND v.removido_em IS NULL
			   AND (
			        COALESCE(t.estudantes, '[]'::jsonb) @> jsonb_build_array($4::text)
			     OR ($5 <> '' AND COALESCE(t.historico_estudantes_ano_letivo -> $5, '[]'::jsonb) @> jsonb_build_array($4::text))
			   )
		)`, l.AutorID, l.Academia.CodigoAcademia, materiaID, strings.TrimSpace(codigoEstudante), strings.TrimSpace(anoLectivo)).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("verificar vínculo do professor: %w", err)
	}
	return ok, nil
}

// ProfessorTemVinculoComMateria diz se o professor tem vínculo ATIVO com a matéria em alguma turma da academia.
func ProfessorTemVinculoComMateria(c *gin.Context, l *Lancador, materiaID uuid.UUID) (bool, error) {
	var ok bool
	err := GetDbClient(c).DB().QueryRow(`
		SELECT EXISTS (SELECT 1 FROM projection_professor_vinculos v
		                WHERE v.professor_id = $1 AND v.codigo_academia = $2 AND v.materia_id = $3 AND v.removido_em IS NULL)`,
		l.AutorID, l.Academia.CodigoAcademia, materiaID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("verificar vínculo do professor com a matéria: %w", err)
	}
	return ok, nil
}

// MarcarRecalculo põe o estudante na fila de recálculo da avaliação final (Plano 2, Parte 2). A nota
// ou a falta já foram gravadas: uma falha aqui só é registrada em log, e o recálculo seguinte
// (ou o do próximo lançamento) refaz o cálculo completo.
func (l *Lancador) MarcarRecalculo(c *gin.Context, codigoEstudante, gatilho string) {
	if err := EnfileirarRecalculoAvaliacaoFinal(c, codigoEstudante, l.Academia.CodigoAcademia, gatilho, l.AutorID, "professor"); err != nil {
		log.Printf("[recalculo-avf] não foi possível enfileirar estudante=%s gatilho=%s: %v", codigoEstudante, gatilho, err)
	}
}

// MensagemProfessorNaoLeciona é a resposta única (403) quando o vínculo não existe:
// não diz se a turma, a matéria ou o estudante é que falharam.
const MensagemProfessorNaoLeciona = "você não leciona esta matéria a este estudante"

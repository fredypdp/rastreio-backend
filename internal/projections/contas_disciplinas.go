package projections

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// Tarefa 149 — disciplinas do professor (matéria + ano acadêmico).

// DisciplinaProfessorDTO é uma disciplina ativa do professor.
type DisciplinaProfessorDTO struct {
	ID           uuid.UUID `json:"id"`
	ProfessorID  uuid.UUID `json:"professor_id"`
	MateriaID    uuid.UUID `json:"materia_id"`
	AnoAcademico string    `json:"ano_academico"`
	AtribuidoEm  time.Time `json:"atribuido_em"`
}

// DisciplinasDoProfessor lista as disciplinas ATIVAS do professor.
func (p *ContasProjection) DisciplinasDoProfessor(professorID uuid.UUID) ([]DisciplinaProfessorDTO, error) {
	rows, err := p.client.DB().Query(`SELECT id, professor_id, materia_id, ano_academico, atribuido_em
		FROM projection_professor_disciplinas WHERE professor_id = $1 AND removido_em IS NULL
		ORDER BY ano_academico, atribuido_em`, professorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saida := []DisciplinaProfessorDTO{}
	for rows.Next() {
		var d DisciplinaProfessorDTO
		if err := rows.Scan(&d.ID, &d.ProfessorID, &d.MateriaID, &d.AnoAcademico, &d.AtribuidoEm); err != nil {
			return nil, err
		}
		saida = append(saida, d)
	}
	return saida, rows.Err()
}

// ProfessorTemDisciplina diz se o professor tem a matéria naquele ano acadêmico.
func (p *ContasProjection) ProfessorTemDisciplina(professorID, materiaID uuid.UUID, anoAcademico string) (bool, error) {
	var existe bool
	err := p.client.DB().QueryRow(`SELECT EXISTS (SELECT 1 FROM projection_professor_disciplinas
		WHERE professor_id = $1 AND materia_id = $2 AND ano_academico = $3 AND removido_em IS NULL)`,
		professorID, materiaID, anoAcademico).Scan(&existe)
	return existe, err
}

// ProfessorHabilitadoDTO é um professor ATIVO que tem a disciplina pedida.
type ProfessorHabilitadoDTO struct {
	ID     uuid.UUID `json:"id"`
	Codigo string    `json:"codigo"`
	Nome   string    `json:"nome"`
}

// ProfessoresHabilitados lista os professores ativos da academia que podem lecionar a
// matéria naquele ano acadêmico (candidatos à turma), por nome.
func (p *ContasProjection) ProfessoresHabilitados(codigoAcademia string, materiaID uuid.UUID, anoAcademico string) ([]ProfessorHabilitadoDTO, error) {
	rows, err := p.client.DB().Query(`SELECT c.id, c.codigo, c.nome
		FROM projection_contas_pessoa c
		JOIN projection_professor_disciplinas d ON d.professor_id = c.id AND d.removido_em IS NULL
		WHERE c.tipo = 'professor' AND c.status = 'ativo' AND c.codigo_academia = $1
		  AND d.materia_id = $2 AND d.ano_academico = $3
		ORDER BY c.nome`, codigoAcademia, materiaID, anoAcademico)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saida := []ProfessorHabilitadoDTO{}
	for rows.Next() {
		var h ProfessorHabilitadoDTO
		if err := rows.Scan(&h.ID, &h.Codigo, &h.Nome); err != nil {
			return nil, err
		}
		saida = append(saida, h)
	}
	return saida, rows.Err()
}

// VinculosAtivosDaDisciplina lista os vínculos de turma ATIVOS do professor que dependem da
// disciplina (mesma matéria, em turmas do mesmo ano acadêmico). Impede retirar a disciplina
// enquanto o professor ainda leciona a matéria naquele ano.
func (p *ContasProjection) VinculosAtivosDaDisciplina(professorID, materiaID uuid.UUID, anoAcademico string) ([]string, error) {
	rows, err := p.client.DB().Query(`SELECT v.codigo_turma
		FROM projection_professor_vinculos v
		JOIN projection_turmas t ON t.codigo_turma = v.codigo_turma AND t.codigo_academia = v.codigo_academia
		WHERE v.professor_id = $1 AND v.materia_id = $2 AND v.removido_em IS NULL AND t.nivel = $3
		ORDER BY v.codigo_turma`, professorID, materiaID, anoAcademico)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	turmas := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		turmas = append(turmas, t)
	}
	return turmas, rows.Err()
}

// VinculoDaTurmaMateria devolve o vínculo ativo da turma+matéria (nil se não há professor).
func (p *ContasProjection) VinculoDaTurmaMateria(codigoAcademia, codigoTurma string, materiaID uuid.UUID) (*VinculoProfessorDTO, error) {
	var v VinculoProfessorDTO
	err := p.client.DB().QueryRow(`SELECT id, professor_id, codigo_academia, codigo_turma, materia_id, atribuido_em
		FROM projection_professor_vinculos
		WHERE codigo_academia = $1 AND codigo_turma = $2 AND materia_id = $3 AND removido_em IS NULL`,
		codigoAcademia, codigoTurma, materiaID).
		Scan(&v.ID, &v.ProfessorID, &v.CodigoAcademia, &v.CodigoTurma, &v.MateriaID, &v.AtribuidoEm)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

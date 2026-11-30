package projections

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"spuri/internal/db"
)

// DocumentoExtraProjection LÊ os documentos extra (projection_documentos_extra).
// Desde a Tarefa 139 (Parte 2B, entrega 2B-1) a tabela é de registro, gravada
// por internal/cadastros com auditoria: esta estrutura não tem mais Handle nem
// Rebuild e não está registrada no gestor de projeções. O nome "projection_" da
// tabela é histórico.
type DocumentoExtraProjection struct{ client *db.Client }

func NewDocumentoExtraProjection(c *db.Client) *DocumentoExtraProjection {
	return &DocumentoExtraProjection{c}
}

type DocumentoExtraDTO struct {
	ID             uuid.UUID `json:"id"`
	CodigoAcademia string    `json:"codigo_academia"`
	Rotulo         string    `json:"rotulo"`
	Tipo           string    `json:"tipo"`
	Obrigatorio    bool      `json:"obrigatorio"`
	AnosAcademicos []string  `json:"anos_academicos"`
	Ativo          bool      `json:"ativo"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (p *DocumentoExtraProjection) scan(row interface{ Scan(...interface{}) error }) (*DocumentoExtraDTO, error) {
	var d DocumentoExtraDTO
	var anosJSON []byte
	err := row.Scan(&d.ID, &d.CodigoAcademia, &d.Rotulo, &d.Tipo, &d.Obrigatorio, &anosJSON, &d.Ativo, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if len(anosJSON) > 0 {
		if err := json.Unmarshal(anosJSON, &d.AnosAcademicos); err != nil {
			return nil, fmt.Errorf("decodificar anos_academicos: %w", err)
		}
	}
	return &d, nil
}

const documentoExtraCols = `id,codigo_academia,rotulo,tipo,obrigatorio,anos_academicos,ativo,created_at,updated_at`

func (p *DocumentoExtraProjection) GetByID(id uuid.UUID) (*DocumentoExtraDTO, error) {
	d, err := p.scan(p.client.DB().QueryRow(`SELECT `+documentoExtraCols+` FROM projection_documentos_extra WHERE id=$1`, id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return d, err
}
func (p *DocumentoExtraProjection) GetByAcademia(codigo string, ativosOnly bool) ([]DocumentoExtraDTO, error) {
	q := `SELECT ` + documentoExtraCols + ` FROM projection_documentos_extra WHERE codigo_academia=$1`
	if ativosOnly {
		q += ` AND ativo=true`
	}
	q += ` ORDER BY rotulo`
	rows, err := p.client.DB().Query(q, codigo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DocumentoExtraDTO{}
	for rows.Next() {
		d, err := p.scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listar documentos extra: %w", err)
	}
	return out, nil
}

// GetAtivosPorAnoAcademico retorna as definições ATIVAS desta academia cujo
// anos_academicos CONTÉM o ano_academico informado — usado no cadastro
// direto e na solicitação de matrícula para saber quais documentos extra
// validar/exigir para o ano específico do estudante. Uma mesma definição
// pode aparecer para mais de um ano_academico distinto (ex.: uma definição
// com anos_academicos=["9_ano_fundamental","1_ano_medio"] aparece tanto na
// consulta para "9_ano_fundamental" quanto para "1_ano_medio").
//
// O operador @> (containment) usa o índice GIN idx_documentos_extra_anos_academicos
// — ver migration 127_documentos_extra_anos_academicos.sql.
func (p *DocumentoExtraProjection) GetAtivosPorAnoAcademico(codigo, anoAcademico string) ([]DocumentoExtraDTO, error) {
	anoJSON, err := json.Marshal([]string{anoAcademico})
	if err != nil {
		return nil, err
	}
	rows, err := p.client.DB().Query(
		`SELECT `+documentoExtraCols+` FROM projection_documentos_extra WHERE codigo_academia=$1 AND anos_academicos @> $2::jsonb AND ativo=true ORDER BY rotulo`,
		codigo, anoJSON)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DocumentoExtraDTO{}
	for rows.Next() {
		d, err := p.scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listar documentos extra por ano acadêmico: %w", err)
	}
	return out, nil
}

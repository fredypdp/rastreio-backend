package projections

import (
	"database/sql"
	"encoding/json"
	"spuri/internal/db"
	"time"

	"github.com/google/uuid"
)

// CategoriasNotaProjection LÊ as categorias de nota (projection_categorias_nota).
// Desde a Tarefa 139 (Parte 2B, entrega 2B-1) a tabela é de registro, gravada
// por internal/cadastros com auditoria: esta estrutura não tem mais Handle nem
// Rebuild e não está registrada no gestor de projeções.
type CategoriasNotaProjection struct {
	client *db.Client
}

func NewCategoriasNotaProjection(client *db.Client) *CategoriasNotaProjection {
	return &CategoriasNotaProjection{client: client}
}

// ============================================================================
// Queries de leitura
// ============================================================================

// CategoriaNotaDTO representa uma categoria de nota cadastrada por uma academia.
type CategoriaNotaDTO struct {
	ID             uuid.UUID  `json:"id"`
	CodigoAcademia string     `json:"codigo_academia"`
	Codigo         string     `json:"codigo"`
	Nome           string     `json:"nome"`
	Descricao      *string    `json:"descricao,omitempty"`
	AnosAcademicos []string   `json:"anos_academicos"`
	AdicionadoPor  *uuid.UUID `json:"adicionado_por,omitempty"`
	Status         string     `json:"-"`
	CreatedAt      time.Time  `json:"created_at"`
	Version        int        `json:"version"`
}

// ListarPorAcademia retorna todas as categorias ativas de uma academia.
// Usado por ListarCategoriasNota e carregarCategoriasAdicionais.
func (p *CategoriasNotaProjection) ListarPorAcademia(codigoAcademia string) ([]CategoriaNotaDTO, error) {
	rows, err := p.client.DB().Query(`
		SELECT id, codigo_academia, codigo, nome, descricao, COALESCE(anos_academicos, '[]'::jsonb), adicionado_por,
			status, created_at, version
		FROM projection_categorias_nota
		WHERE codigo_academia = $1 AND status = 'ativo'
		ORDER BY created_at ASC
	`, codigoAcademia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []CategoriaNotaDTO
	for rows.Next() {
		var c CategoriaNotaDTO
		var adicionadoPor sql.NullString
		var anosJSON []byte
		if err := rows.Scan(
			&c.ID, &c.CodigoAcademia, &c.Codigo, &c.Nome, &c.Descricao, &anosJSON, &adicionadoPor,
			&c.Status, &c.CreatedAt, &c.Version,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(anosJSON, &c.AnosAcademicos)
		if adicionadoPor.Valid {
			uid, _ := uuid.Parse(adicionadoPor.String)
			c.AdicionadoPor = &uid
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

// GetCodigosByAcademia retorna apenas os códigos das categorias ativas de uma academia.
// Usado por CriarCategoriaNotaSuperior para verificar duplicatas antes de
// emitir o evento — sem expor o DTO completo ao aggregate.
func (p *CategoriasNotaProjection) GetCodigosByAcademia(codigoAcademia string) ([]string, error) {
	rows, err := p.client.DB().Query(`
		SELECT codigo FROM projection_categorias_nota
		WHERE codigo_academia = $1 AND status = 'ativo'
		ORDER BY codigo ASC
	`, codigoAcademia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var codigos []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		codigos = append(codigos, n)
	}
	return codigos, rows.Err()
}

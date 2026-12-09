package projections

import (
	"context"
	"database/sql"
	"encoding/json"
	"spuri/internal/db"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// Academias — consultas (2B-4, grupo 3)
// ============================================================================
//
// projection_academias deixou de ser projeção: é o registro oficial das
// academias (db.TabelasCRUD), gravado direto pelo repositório com auditoria
// (db/crud_academia.go). Esta struct ficou só com as consultas; não há mais
// Handle, Rebuild nem checkpoint. O ano letivo vem da tabela própria
// projection_anos_letivos_academia (AnoLetivoAcademiaProjection), juntada aqui.

type AcademiaProjection struct {
	client *db.Client
	ctx    context.Context
}

func NewAcademiaProjection(client *db.Client) *AcademiaProjection {
	return &AcademiaProjection{client: client, ctx: context.Background()}
}

// AcademiaDTO representa a visão de leitura de uma academia.
// joinAnoLetivoAcademia junta o ano letivo da academia (tabela própria). As
// colunas saem com apelido para não colidirem com as de projection_academias.
const joinAnoLetivoAcademia = `
		LEFT JOIN LATERAL (
			SELECT a.ano_letivo AS al_ano, a.tipo_ano_letivo AS al_tipo,
			       a.ano_letivo_ativado_em AS al_em, a.anos_letivos_lista AS al_lista
			  FROM projection_anos_letivos_academia a
			 WHERE a.academia_id = projection_academias.id
		) al ON TRUE`

type AcademiaDTO struct {
	ID                     uuid.UUID           `json:"id"`
	Nivel                  string              `json:"nivel"`
	Type                   string              `json:"type"`
	Nome                   string              `json:"nome"`
	CodigoAcademia         string              `json:"codigo_academia"`
	NIF                    string              `json:"nif"`
	SenhaHash              string              `json:"-"` // credenciais_conta (2B-2), via JoinCredenciaisAcademia
	Provincia              string              `json:"provincia"`
	Endereco               string              `json:"endereco"`
	Telefone               *string             `json:"telefone,omitempty"`
	TelefoneVerificado     bool                `json:"telefone_verificado"`
	Email                  *string             `json:"email,omitempty"`
	Website                *string             `json:"website,omitempty"`
	NivelEscolar           *string             `json:"nivel_escolar,omitempty"`
	AnosAcademicos         []string            `json:"anos_academicos,omitempty"`
	Status                 string              `json:"status"`
	MotivoDesativacao      *string             `json:"motivo_desativacao,omitempty"`
	Cursos                 []string            `json:"cursos"`
	EmailVerificado        bool                `json:"email_verificado"`
	CreatedAt              time.Time           `json:"created_at"`
	UpdatedAt              time.Time           `json:"updated_at"`
	TotalEstudantes        int                 `json:"total_estudantes"`
	Version                int                 `json:"version"`
	AnoLetivo              *string             `json:"ano_letivo,omitempty"`
	TipoAnoLetivo          *string             `json:"tipo_ano_letivo,omitempty"`
	AnoLetivoAtivadoEm     *time.Time          `json:"ano_letivo_ativado_em,omitempty"`
	DocumentosObrigatorios map[string][]string `json:"-"`
	AnosLetivosLista       []struct {
		AnoLetivo   string    `json:"ano_letivo"`
		Tipo        string    `json:"tipo"`
		DefinidoPor uuid.UUID `json:"definido_por"`
		DefinidoEm  time.Time `json:"definido_em"`
	} `json:"anos_letivos_lista"`
}

func (p *AcademiaProjection) GetByID(id uuid.UUID) (*AcademiaDTO, error) {
	row := p.client.DB().QueryRow(`
		SELECT id, nivel, nome, nif, codigo_academia, COALESCE(senha_hash, ''),
			type,
			provincia, endereco, telefone, telefone_verificado, email, website,
			nivel_escolar, anos_academicos, status, motivo_desativacao, cursos, COALESCE(email_verificado, FALSE),
			created_at, updated_at, total_estudantes, version,
			al.al_ano, al.al_tipo, al.al_em, COALESCE(al.al_lista, '[]'::jsonb), documentos_obrigatorios
		FROM projection_academias`+db.JoinCredenciaisAcademia("projection_academias.id")+joinAnoLetivoAcademia+`
		WHERE projection_academias.id = $1
	`, id)
	return scanAcademia(row)
}

func (p *AcademiaProjection) GetByCodigo(codigo string) (*AcademiaDTO, error) {
	row := p.client.DB().QueryRow(`
		SELECT id, nivel, nome, nif, codigo_academia, COALESCE(senha_hash, ''),
			type,
			provincia, endereco, telefone, telefone_verificado, email, website,
			nivel_escolar, anos_academicos, status, motivo_desativacao, cursos, COALESCE(email_verificado, FALSE),
			created_at, updated_at, total_estudantes, version,
			al.al_ano, al.al_tipo, al.al_em, COALESCE(al.al_lista, '[]'::jsonb), documentos_obrigatorios
		FROM projection_academias`+db.JoinCredenciaisAcademia("projection_academias.id")+joinAnoLetivoAcademia+`
		WHERE projection_academias.codigo_academia = $1
	`, codigo)
	return scanAcademia(row)
}

func (p *AcademiaProjection) GetByNIF(nif string) (*AcademiaDTO, error) {
	row := p.client.DB().QueryRow(`
		SELECT id, nivel, nome, nif, codigo_academia, COALESCE(senha_hash, ''),
			type,
			provincia, endereco, telefone, telefone_verificado, email, website,
			nivel_escolar, anos_academicos, status, motivo_desativacao, cursos, COALESCE(email_verificado, FALSE),
			created_at, updated_at, total_estudantes, version,
			al.al_ano, al.al_tipo, al.al_em, COALESCE(al.al_lista, '[]'::jsonb), documentos_obrigatorios
		FROM projection_academias`+db.JoinCredenciaisAcademia("projection_academias.id")+joinAnoLetivoAcademia+`
		WHERE projection_academias.nif = $1 AND projection_academias.status <> 'deletado'
	`, nif)
	return scanAcademia(row)
}

func (p *AcademiaProjection) GetByEmail(email string) (*AcademiaDTO, error) {
	row := p.client.DB().QueryRow(`
		SELECT id, nivel, nome, nif, codigo_academia, COALESCE(senha_hash, ''),
			type,
			provincia, endereco, telefone, telefone_verificado, email, website,
			nivel_escolar, anos_academicos, status, motivo_desativacao, cursos, COALESCE(email_verificado, FALSE),
			created_at, updated_at, total_estudantes, version,
			al.al_ano, al.al_tipo, al.al_em, COALESCE(al.al_lista, '[]'::jsonb), documentos_obrigatorios
		FROM projection_academias`+db.JoinCredenciaisAcademia("projection_academias.id")+joinAnoLetivoAcademia+`
		WHERE projection_academias.email = $1 AND projection_academias.status <> 'deletado'
	`, email)
	return scanAcademia(row)
}

// GetByCodigoOrEmail tenta encontrar a academia por código primeiro,
// depois por email — usado no login onde o usuário pode informar qualquer um.
func (p *AcademiaProjection) GetByCodigoOrEmail(codigoOrEmail string) (*AcademiaDTO, error) {
	academia, err := p.GetByCodigo(codigoOrEmail)
	if err != nil {
		return nil, err
	}
	if academia != nil {
		return academia, nil
	}
	return p.GetByEmail(codigoOrEmail)
}

func scanAcademia(row interface{ Scan(...interface{}) error }) (*AcademiaDTO, error) {
	var a AcademiaDTO
	var cursosJSON, anosJSON []byte
	var anosLetivosListaJSON []byte
	var documentosObrigatoriosJSON []byte
	var motivoDesativacao sql.NullString
	var anoLetivo, tipoAnoLetivo sql.NullString
	var anoLetivoAtivadoEm sql.NullTime

	err := row.Scan(
		&a.ID, &a.Nivel, &a.Nome, &a.NIF, &a.CodigoAcademia, &a.SenhaHash,
		&a.Type,
		&a.Provincia, &a.Endereco, &a.Telefone, &a.TelefoneVerificado, &a.Email, &a.Website,
		&a.NivelEscolar, &anosJSON, &a.Status, &motivoDesativacao, &cursosJSON, &a.EmailVerificado,
		&a.CreatedAt, &a.UpdatedAt, &a.TotalEstudantes, &a.Version,
		&anoLetivo, &tipoAnoLetivo, &anoLetivoAtivadoEm, &anosLetivosListaJSON, &documentosObrigatoriosJSON,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if cursosJSON != nil {
		json.Unmarshal(cursosJSON, &a.Cursos)
	}
	if anosJSON != nil {
		json.Unmarshal(anosJSON, &a.AnosAcademicos)
	}
	if motivoDesativacao.Valid {
		a.MotivoDesativacao = &motivoDesativacao.String
	}
	if anoLetivo.Valid {
		a.AnoLetivo = &anoLetivo.String
	}
	if tipoAnoLetivo.Valid {
		a.TipoAnoLetivo = &tipoAnoLetivo.String
	}
	if anoLetivoAtivadoEm.Valid {
		a.AnoLetivoAtivadoEm = &anoLetivoAtivadoEm.Time
	}
	if len(anosLetivosListaJSON) > 0 {
		_ = json.Unmarshal(anosLetivosListaJSON, &a.AnosLetivosLista)
	}
	a.DocumentosObrigatorios = defaultDocumentosObrigatoriosMap()
	if len(documentosObrigatoriosJSON) > 0 {
		_ = json.Unmarshal(documentosObrigatoriosJSON, &a.DocumentosObrigatorios)
	}
	normalizeDocumentosObrigatoriosMap(a.DocumentosObrigatorios)
	return &a, nil
}

func defaultDocumentosObrigatoriosMap() map[string][]string {
	return map[string][]string{
		"declaracao":                    {},
		"certificado_6_ano_fundamental": {},
		"certificado_9_ano_fundamental": {},
		"certificado_ensino_medio":      {},
	}
}

func normalizeDocumentosObrigatoriosMap(docs map[string][]string) {
	defaults := defaultDocumentosObrigatoriosMap()
	for key, value := range defaults {
		if docs[key] == nil {
			docs[key] = value
		}
	}
}

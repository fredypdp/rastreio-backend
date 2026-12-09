package projections

import (
	"database/sql"
	"fmt"
	"spuri/internal/db"
	"time"

	"github.com/google/uuid"
)

type AdminProjection struct {
	client *db.Client
}

func NewAdminProjection(client *db.Client) *AdminProjection {
	return &AdminProjection{client: client}
}

// 2B-4, grupo 1: projection_admins deixou de ser projeção. É o registro oficial
// dos administradores (db.TabelasCRUD), gravado direto pelo repositório com
// auditoria (db/crud_admin.go). Esta struct ficou só com as consultas; não há
// mais Handle, Rebuild nem checkpoint de eventos de Admin.

type AdminDTO struct {
	ID                   uuid.UUID  `json:"id"`
	Nome                 string     `json:"nome"`
	Email                string     `json:"email"`
	SenhaHash            string     `json:"-"`
	Role                 string     `json:"role"`
	Status               string     `json:"status"`
	EmailVerificado      bool       `json:"email_verificado"`
	Telefone             *string    `json:"telefone,omitempty"`
	TelefoneVerificado   bool       `json:"telefone_verificado"`
	CreatedBy            *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	Version              int        `json:"version"`
	TotalAcoesRealizadas int        `json:"total_acoes_realizadas"`
}

func (p *AdminProjection) GetByID(id uuid.UUID) (*AdminDTO, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("UUID inválido")
	}
	row := p.client.DB().QueryRow(`
		SELECT id, nome, email, COALESCE(senha_hash, ''), role, status, COALESCE(email_verificado, FALSE), telefone, telefone_verificado,
			created_by, created_at, updated_at, version, total_acoes_realizadas
		FROM projection_admins`+db.JoinCredenciaisAdmin("projection_admins.id")+`WHERE id = $1
	`, id)
	return scanAdmin(row)
}

func (p *AdminProjection) GetByEmail(email string) (*AdminDTO, error) {
	row := p.client.DB().QueryRow(`
		SELECT id, nome, email, COALESCE(senha_hash, ''), role, status, COALESCE(email_verificado, FALSE), telefone, telefone_verificado,
			created_by, created_at, updated_at, version, total_acoes_realizadas
		FROM projection_admins`+db.JoinCredenciaisAdmin("projection_admins.id")+`WHERE email = $1 AND status <> 'deletado'
	`, email)
	return scanAdmin(row)
}

// GetByEmailForLogin é um alias de GetByEmail — usado no fluxo de autenticação.
func (p *AdminProjection) GetByEmailForLogin(email string) (*AdminDTO, error) {
	return p.GetByEmail(email)
}

func (p *AdminProjection) GetAll() ([]AdminDTO, error) {
	rows, err := p.client.DB().Query(`
		SELECT id, nome, email, COALESCE(senha_hash, ''), role, status, COALESCE(email_verificado, FALSE), telefone, telefone_verificado,
			created_by, created_at, updated_at, version, total_acoes_realizadas
		FROM projection_admins` + db.JoinCredenciaisAdmin("projection_admins.id") + `
		WHERE status <> 'deletado'
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []AdminDTO
	for rows.Next() {
		var dto AdminDTO
		var createdBy sql.NullString
		if err := rows.Scan(
			&dto.ID, &dto.Nome, &dto.Email, &dto.SenhaHash, &dto.Role, &dto.Status,
			&dto.EmailVerificado, &dto.Telefone, &dto.TelefoneVerificado, &createdBy, &dto.CreatedAt, &dto.UpdatedAt,
			&dto.Version, &dto.TotalAcoesRealizadas,
		); err != nil {
			continue
		}
		if createdBy.Valid {
			cid, _ := uuid.Parse(createdBy.String)
			dto.CreatedBy = &cid
		}
		result = append(result, dto)
	}
	return result, rows.Err()
}

// GetAdminsParaNotificarNovaAcademia retorna os administradores que devem
// ser avisados por email sempre que uma academia se autocadastra via
// POST /academia/cadastro (RegisterAcademiaPublica) e fica pendente de
// análise/ativação.
//
// Critério — o mesmo exigido para efetivamente ativar uma academia via
// PUT /dominis/academia/:codigo/ativar (middleware.RequireAdm()):
//   - role 'adm' ou 'fpp' (RequireAdm() exige nível >= 2 na hierarquia
//     fpp=3, adm=2, gerente=1 — ver internal/middleware/admin_auth_middleware.go).
//     'gerente' nunca é retornado: não tem permissão para ativar.
//   - status = 'ativo': um admin 'inativo' não consegue autenticar nem agir
//     no painel mesmo que receba o email (RequireAdminRole bloqueia com
//     "administrador inativo") — notificá-lo não teria utilidade.
//   - email_verificado = TRUE: RequireAdminRole bloqueia toda rota /dominis
//     para admin sem email verificado — de nada adianta avisar quem ainda
//     não confirmou o próprio email, e essa é exatamente a exigência já
//     pedida para este aviso.
func (p *AdminProjection) GetAdminsParaNotificarNovaAcademia() ([]AdminDTO, error) {
	rows, err := p.client.DB().Query(`
		SELECT id, nome, email, COALESCE(senha_hash, ''), role, status, COALESCE(email_verificado, FALSE), telefone, telefone_verificado,
			created_by, created_at, updated_at, version, total_acoes_realizadas
		FROM projection_admins` + db.JoinCredenciaisAdmin("projection_admins.id") + `
		WHERE status = 'ativo' AND COALESCE(email_verificado, FALSE) = TRUE AND role IN ('adm', 'fpp')
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []AdminDTO
	for rows.Next() {
		var dto AdminDTO
		var createdBy sql.NullString
		if err := rows.Scan(
			&dto.ID, &dto.Nome, &dto.Email, &dto.SenhaHash, &dto.Role, &dto.Status,
			&dto.EmailVerificado, &dto.Telefone, &dto.TelefoneVerificado, &createdBy, &dto.CreatedAt, &dto.UpdatedAt,
			&dto.Version, &dto.TotalAcoesRealizadas,
		); err != nil {
			continue
		}
		if createdBy.Valid {
			cid, _ := uuid.Parse(createdBy.String)
			dto.CreatedBy = &cid
		}
		result = append(result, dto)
	}
	return result, rows.Err()
}

func scanAdmin(row *sql.Row) (*AdminDTO, error) {
	var dto AdminDTO
	var createdBy sql.NullString
	err := row.Scan(
		&dto.ID, &dto.Nome, &dto.Email, &dto.SenhaHash, &dto.Role, &dto.Status,
		&dto.EmailVerificado, &dto.Telefone, &dto.TelefoneVerificado, &createdBy, &dto.CreatedAt, &dto.UpdatedAt,
		&dto.Version, &dto.TotalAcoesRealizadas,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if createdBy.Valid {
		cid, _ := uuid.Parse(createdBy.String)
		dto.CreatedBy = &cid
	}
	return &dto, nil
}

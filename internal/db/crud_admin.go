package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/domain/aggregates"
)

// Armazenamento em tabela do agregado Admin (2B-4, grupo 1). O registro
// oficial é projection_admins (o nome é histórico: já não é projeção).
// Os efeitos abaixo são os mesmos UPDATE/INSERT que a antiga projeção fazia a
// cada evento, agora na transação do comando, com a auditoria.

const tipoAgregadoAdmin = "Admin"

// ErrEmailAdminDuplicado: o e-mail novo já pertence a outro administrador.
var ErrEmailAdminDuplicado = errors.New("e-mail já pertence a outro administrador")

type armazenamentoAdmin struct{}

func init() { registrarArmazenamentoCRUD(tipoAgregadoAdmin, armazenamentoAdmin{}) }

type linhaAdmin struct {
	ID                   uuid.UUID      `db:"id"`
	Nome                 string         `db:"nome"`
	Email                string         `db:"email"`
	Role                 string         `db:"role"`
	Status               string         `db:"status"`
	Telefone             sql.NullString `db:"telefone"`
	TelefoneVerificado   bool           `db:"telefone_verificado"`
	CreatedBy            sql.NullString `db:"created_by"`
	CreatedAt            sql.NullTime   `db:"created_at"`
	Version              int            `db:"version"`
	TotalAcoesRealizadas int            `db:"total_acoes_realizadas"`
	DeletedAt            sql.NullTime   `db:"deleted_at"`
	DeletadoPor          sql.NullString `db:"deletado_por"`
}

const colunasAdmin = `id, nome, email, role, COALESCE(status, 'ativo') AS status, telefone,
	COALESCE(telefone_verificado, FALSE) AS telefone_verificado, created_by::text AS created_by,
	created_at, version, COALESCE(total_acoes_realizadas, 0) AS total_acoes_realizadas,
	deleted_at, deletado_por::text AS deletado_por`

func (armazenamentoAdmin) lerLinha(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (*linhaAdmin, error) {
	var l linhaAdmin
	err := sqlx.GetContext(ctx, q, &l, `SELECT `+colunasAdmin+` FROM projection_admins WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (s armazenamentoAdmin) Carregar(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (aggregates.Aggregate, error) {
	l, err := s.lerLinha(ctx, q, id)
	if err != nil || l == nil {
		return nil, err
	}
	a := aggregates.NewAdmin()
	a.ID = l.ID
	a.Version = l.Version
	a.Nome, a.Email, a.Role, a.Status = l.Nome, l.Email, l.Role, l.Status
	if l.Telefone.Valid {
		t := l.Telefone.String
		a.Telefone = &t
	}
	a.TelefoneVerificado = l.TelefoneVerificado
	if l.CreatedBy.Valid {
		if cid, err := uuid.Parse(l.CreatedBy.String); err == nil {
			a.CreatedBy = &cid
		}
	}
	if l.CreatedAt.Valid {
		a.CreatedAt = l.CreatedAt.Time
	}
	a.TotalAcoesRealizadas = l.TotalAcoesRealizadas
	if l.DeletedAt.Valid {
		a.DeletedAt = l.DeletedAt.Time
	}
	if l.DeletadoPor.Valid {
		if did, err := uuid.Parse(l.DeletadoPor.String); err == nil {
			a.DeletadoPor = did
		}
	}
	return a, nil
}

func (s armazenamentoAdmin) Snapshot(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (map[string]any, error) {
	l, err := s.lerLinha(ctx, q, id)
	if err != nil || l == nil {
		return nil, err
	}
	m := map[string]any{
		"nome": l.Nome, "email": l.Email, "role": l.Role, "status": l.Status,
		"telefone_verificado": l.TelefoneVerificado, "total_acoes_realizadas": l.TotalAcoesRealizadas,
	}
	if l.Telefone.Valid {
		m["telefone"] = l.Telefone.String
	}
	if l.CreatedBy.Valid {
		m["created_by"] = l.CreatedBy.String
	}
	if l.DeletadoPor.Valid {
		m["deletado_por"] = l.DeletadoPor.String
	}
	return m, nil
}

func (armazenamentoAdmin) AcademiaDaEntidade(aggregates.Aggregate) string { return "" }

func (armazenamentoAdmin) Efeito(ctx context.Context, tx *sqlx.Tx, agg aggregates.Aggregate, ev aggregates.DomainEvent) error {
	id := agg.GetID()
	exigeLinha := func(res sql.Result, err error) error {
		if err != nil {
			return err
		}
		n, rerr := res.RowsAffected()
		if rerr != nil {
			return rerr
		}
		if n == 0 {
			return ErrAgregadoCRUDSemLinha
		}
		return nil
	}

	switch e := ev.(type) {
	case *aggregates.AdminCriadoEvent:
		var createdBy any
		if e.CreatedBy != nil {
			createdBy = e.CreatedBy.String()
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO projection_admins (id, nome, email, telefone, role, status, created_by, created_at, updated_at, version)
			VALUES ($1, $2, $3, $4, $5, 'ativo', $6, $7, CURRENT_TIMESTAMP, 1)`,
			id, e.Nome, e.Email, e.Telefone, e.Role, createdBy, e.CreatedAt)
		return err

	case *aggregates.AdminAtivadoEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE projection_admins SET status = 'ativo', version = version + 1 WHERE id = $1`, id))

	case *aggregates.AdminDesativadoEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE projection_admins SET status = 'inativo', version = version + 1 WHERE id = $1`, id))

	case *aggregates.AdminDeletadoEvent:
		// Estado terminal: o WHERE torna o comando seguro contra repetição.
		return exigeLinha(tx.ExecContext(ctx, `
			UPDATE projection_admins
			   SET status = 'deletado', deleted_at = $1, deletado_por = $2, version = version + 1
			 WHERE id = $3 AND status <> 'deletado'`, e.DeletedAt, e.DeletadoPor, id))

	case *aggregates.AcaoAdminRegistradaEvent:
		return exigeLinha(tx.ExecContext(ctx, `
			UPDATE projection_admins SET total_acoes_realizadas = total_acoes_realizadas + 1, version = version + 1
			 WHERE id = $1`, id))

	case *aggregates.AdminRoleAtualizadoEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE projection_admins SET role = $1, version = version + 1 WHERE id = $2`, e.NovoRole, id))

	case *aggregates.AdminDadosAtualizadosEvent:
		if e.Email != nil {
			var outro string
			err := tx.GetContext(ctx, &outro, `SELECT id::text FROM projection_admins WHERE email = $1 AND id <> $2 AND status <> 'deletado'`, *e.Email, id)
			if err == nil {
				return ErrEmailAdminDuplicado
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("verificar unicidade do e-mail: %w", err)
			}
		}
		if err := exigeLinha(tx.ExecContext(ctx, `
			UPDATE projection_admins
			   SET nome = COALESCE($1, nome),
			       email = COALESCE($2, email),
			       telefone = COALESCE($3, telefone),
			       telefone_verificado = CASE WHEN $4 THEN FALSE ELSE telefone_verificado END,
			       version = version + 1
			 WHERE id = $5`, e.Nome, e.Email, e.Telefone, e.TelefoneAlterado, id)); err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("comando %T não é tratado pelo armazenamento de Admin", ev)
}

package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/domain/aggregates"
	"spuri/internal/utils"
)

// Armazenamento em tabela do agregado Academia (2B-4, grupo 3). Registro
// oficial: projection_academias (o nome é histórico: já não é projeção). Os
// efeitos são os mesmos UPDATE/INSERT da antiga projeção, agora na transação do
// comando, com a auditoria. O ano letivo NÃO vem para cá: tem agregado próprio
// (AnoLetivoAcademia, event sourcing) e tabela de projeção própria.

const tipoAgregadoAcademia = "Academia"

var (
	// ErrAcademiaNIFInvalido: o NIF do comando não passa na validação.
	ErrAcademiaNIFInvalido = errors.New("nif inválido")
	// ErrAcademiaTipoInvalido: o type do comando não é public/private.
	ErrAcademiaTipoInvalido = errors.New("type inválido: use public ou private")
)

type armazenamentoAcademia struct{}

func init() { registrarArmazenamentoCRUD(tipoAgregadoAcademia, armazenamentoAcademia{}) }

type linhaAcademia struct {
	ID                 uuid.UUID      `db:"id"`
	Nivel              string         `db:"nivel"`
	Type               string         `db:"type"`
	Nome               string         `db:"nome"`
	NIF                string         `db:"nif"`
	CodigoAcademia     string         `db:"codigo_academia"`
	Provincia          string         `db:"provincia"`
	Endereco           string         `db:"endereco"`
	Telefone           sql.NullString `db:"telefone"`
	TelefoneVerificado bool           `db:"telefone_verificado"`
	Email              sql.NullString `db:"email"`
	Website            sql.NullString `db:"website"`
	NivelEscolar       sql.NullString `db:"nivel_escolar"`
	AnosAcademicos     []byte         `db:"anos_academicos"`
	Status             string         `db:"status"`
	MotivoDesativacao  sql.NullString `db:"motivo_desativacao"`
	Cursos             []byte         `db:"cursos"`
	Documentos         []byte         `db:"documentos_obrigatorios"`
	CreatedAt          time.Time      `db:"created_at"`
	Version            int            `db:"version"`
	DeletadoPor        sql.NullString `db:"deletado_por"`
}

const colunasAcademia = `id, nivel, type, nome, nif, codigo_academia, provincia, endereco, telefone,
	COALESCE(telefone_verificado, FALSE) AS telefone_verificado, email, website, nivel_escolar,
	anos_academicos, COALESCE(status, 'inativo') AS status, motivo_desativacao, COALESCE(cursos, '[]'::jsonb) AS cursos,
	documentos_obrigatorios, created_at, version, deletado_por::text AS deletado_por`

func (armazenamentoAcademia) lerLinha(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (*linhaAcademia, error) {
	var l linhaAcademia
	err := sqlx.GetContext(ctx, q, &l, `SELECT `+colunasAcademia+` FROM projection_academias WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func strPtr(n sql.NullString) *string {
	if !n.Valid {
		return nil
	}
	v := n.String
	return &v
}

func (s armazenamentoAcademia) Carregar(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (aggregates.Aggregate, error) {
	l, err := s.lerLinha(ctx, q, id)
	if err != nil || l == nil {
		return nil, err
	}
	a := aggregates.NewAcademia()
	a.ID, a.Version = l.ID, l.Version
	a.Nivel, a.Type, a.Nome, a.NIF, a.CodigoAcademia = l.Nivel, l.Type, l.Nome, l.NIF, l.CodigoAcademia
	a.Provincia, a.Endereco = l.Provincia, l.Endereco
	a.Telefone, a.TelefoneVerificado = strPtr(l.Telefone), l.TelefoneVerificado
	a.Email, a.Website, a.NivelEscolar = strPtr(l.Email), strPtr(l.Website), strPtr(l.NivelEscolar)
	a.Status, a.CreatedAt = l.Status, l.CreatedAt
	if len(l.AnosAcademicos) > 0 {
		_ = json.Unmarshal(l.AnosAcademicos, &a.AnosAcademicos)
	}
	if a.AnosAcademicos == nil {
		a.AnosAcademicos = []string{}
	}
	if len(l.Cursos) > 0 {
		_ = json.Unmarshal(l.Cursos, &a.Cursos)
	}
	if a.Cursos == nil {
		a.Cursos = []string{}
	}
	if len(l.Documentos) > 0 {
		_ = json.Unmarshal(l.Documentos, &a.DocumentosObrigatorios)
	}
	a.DocumentosObrigatorios = normalizarDocumentosAcademia(a.DocumentosObrigatorios)
	if l.DeletadoPor.Valid {
		if u, err := uuid.Parse(l.DeletadoPor.String); err == nil {
			a.DeletadoPor = u
		}
	}
	return a, nil
}

func normalizarDocumentosAcademia(d aggregates.DocumentosObrigatorios) aggregates.DocumentosObrigatorios {
	if d.Declaracao == nil {
		d.Declaracao = []string{}
	}
	if d.Certificado6AnoFundamental == nil {
		d.Certificado6AnoFundamental = []string{}
	}
	if d.Certificado9AnoFundamental == nil {
		d.Certificado9AnoFundamental = []string{}
	}
	if d.CertificadoEnsinoMedio == nil {
		d.CertificadoEnsinoMedio = []string{}
	}
	return d
}

func (s armazenamentoAcademia) Snapshot(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (map[string]any, error) {
	l, err := s.lerLinha(ctx, q, id)
	if err != nil || l == nil {
		return nil, err
	}
	m := map[string]any{
		"nivel": l.Nivel, "type": l.Type, "nome": l.Nome, "nif": l.NIF, "codigo_academia": l.CodigoAcademia,
		"provincia": l.Provincia, "endereco": l.Endereco, "telefone_verificado": l.TelefoneVerificado, "status": l.Status,
	}
	for k, v := range map[string]sql.NullString{"telefone": l.Telefone, "email": l.Email, "website": l.Website,
		"nivel_escolar": l.NivelEscolar, "motivo_desativacao": l.MotivoDesativacao, "deletado_por": l.DeletadoPor} {
		if v.Valid {
			m[k] = v.String
		}
	}
	if len(l.AnosAcademicos) > 0 {
		var anos []string
		if json.Unmarshal(l.AnosAcademicos, &anos) == nil {
			m["anos_academicos"] = anos
		}
	}
	if len(l.Cursos) > 0 {
		var cursos []string
		if json.Unmarshal(l.Cursos, &cursos) == nil {
			m["cursos"] = cursos
		}
	}
	return m, nil
}

func (armazenamentoAcademia) AcademiaDaEntidade(agg aggregates.Aggregate) string {
	return agg.GetID().String()
}

// normalizarNivelAcademia converte o apelido "escolar" para o valor gravado.
func normalizarNivelAcademia(nivel string) string {
	nivel = strings.TrimSpace(strings.ToLower(nivel))
	if nivel == "escolar" {
		return "escola"
	}
	return nivel
}

func jsonOuNulo(v []string) any {
	if len(v) == 0 {
		return nil
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func (s armazenamentoAcademia) Efeito(ctx context.Context, tx *sqlx.Tx, agg aggregates.Aggregate, ev aggregates.DomainEvent) error {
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
	case *aggregates.AcademiaCriadaEvent:
		tipo := strings.TrimSpace(strings.ToLower(e.Type))
		if tipo != "public" && tipo != "private" {
			return ErrAcademiaTipoInvalido
		}
		cursos, _ := json.Marshal(e.Cursos)
		if e.Cursos == nil {
			cursos = []byte("[]")
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO projection_academias (
				id, nivel, type, nome, nif, codigo_academia, provincia, endereco, telefone,
				telefone_verificado, email, website, nivel_escolar, anos_academicos, cursos, status,
				total_estudantes, created_at, updated_at, version
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,FALSE,$10,$11,$12,$13,$14,'inativo',0,$15,CURRENT_TIMESTAMP,1)`,
			id, normalizarNivelAcademia(e.Nivel), tipo, e.Nome, e.NIF, e.CodigoAcademia, e.Provincia, e.Endereco,
			e.Telefone, e.Email, e.Website, e.NivelEscolar, jsonOuNulo(e.AnosAcademicos), string(cursos), e.CreatedAt)
		return err

	case *aggregates.AcademiaAtivadaEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE projection_academias SET status = 'ativo', version = version + 1, updated_at = CURRENT_TIMESTAMP
			WHERE id = $1 AND status <> 'deletado'`, id))

	case *aggregates.AcademiaDesativadaEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE projection_academias SET status = 'inativo', motivo_desativacao = $1, version = version + 1, updated_at = CURRENT_TIMESTAMP
			WHERE id = $2 AND status <> 'deletado'`, e.Motivo, id))

	case *aggregates.AcademiaDeletadaEvent:
		// Estado terminal e exclusão sempre lógica (regra 20): a linha fica.
		return exigeLinha(tx.ExecContext(ctx, `
			UPDATE projection_academias
			   SET status = 'deletado', motivo_desativacao = $1, deleted_at = $2, deletado_por = $3,
			       version = version + 1, updated_at = CURRENT_TIMESTAMP
			 WHERE id = $4 AND status <> 'deletado'`, e.Motivo, e.DeletedAt, e.DeletadoPor, id))

	case *aggregates.CursosAtualizadosEvent:
		cursos, _ := json.Marshal(e.NovoCursos)
		if e.NovoCursos == nil {
			cursos = []byte("[]")
		}
		return exigeLinha(tx.ExecContext(ctx, `UPDATE projection_academias SET cursos = $1, version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, string(cursos), id))

	case *aggregates.AcademiaNIFAlteradoPorSolicitacaoEvent:
		if e.NIF == nil {
			return nil
		}
		if err := utils.ValidateNIF(*e.NIF); err != nil {
			return fmt.Errorf("%w: %v", ErrAcademiaNIFInvalido, err)
		}
		return exigeLinha(tx.ExecContext(ctx, `UPDATE projection_academias SET nif = $1, version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, *e.NIF, id))

	case *aggregates.AcademiaDadosAtualizadosEvent:
		return s.dadosAtualizados(ctx, tx, id, e)

	case *aggregates.AcademiaDocumentosObrigatoriosAtualizadosEvent:
		raw, err := json.Marshal(normalizarDocumentosAcademia(e.DocumentosObrigatorios))
		if err != nil {
			return err
		}
		return exigeLinha(tx.ExecContext(ctx, `UPDATE projection_academias SET documentos_obrigatorios = $1, version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, string(raw), id))
	}
	return fmt.Errorf("comando %T não é tratado pelo armazenamento de Academia", ev)
}

func (armazenamentoAcademia) dadosAtualizados(ctx context.Context, tx *sqlx.Tx, id uuid.UUID, e *aggregates.AcademiaDadosAtualizadosEvent) error {
	arg := 1
	set := []string{"updated_at = CURRENT_TIMESTAMP", "version = version + 1"}
	args := []any{}
	add := func(coluna string, v any) {
		set = append(set, fmt.Sprintf("%s = $%d", coluna, arg))
		args = append(args, v)
		arg++
	}
	if e.Nome != nil {
		add("nome", *e.Nome)
	}
	if e.NIF != nil {
		if err := utils.ValidateNIF(*e.NIF); err != nil {
			return fmt.Errorf("%w: %v", ErrAcademiaNIFInvalido, err)
		}
		add("nif", *e.NIF)
	}
	if e.Type != nil {
		t := strings.TrimSpace(strings.ToLower(*e.Type))
		if t != "public" && t != "private" {
			return ErrAcademiaTipoInvalido
		}
		add("type", t)
	}
	if e.Provincia != nil {
		add("provincia", *e.Provincia)
	}
	if e.Endereco != nil {
		add("endereco", *e.Endereco)
	}
	if e.Telefone != nil {
		add("telefone", *e.Telefone)
	}
	if e.TelefoneAlterado {
		set = append(set, "telefone_verificado = FALSE")
	}
	if e.Email != nil {
		add("email", *e.Email)
	}
	if e.Website != nil {
		add("website", *e.Website)
	}
	if e.NivelEscolar != nil {
		add("nivel_escolar", *e.NivelEscolar)
	}
	if e.AnosAcademicos != nil {
		if len(e.AnosAcademicos) == 0 {
			set = append(set, "anos_academicos = NULL")
		} else {
			b, _ := json.Marshal(e.AnosAcademicos)
			add("anos_academicos", string(b))
		}
	}
	if e.Cursos != nil {
		b, _ := json.Marshal(e.Cursos)
		add("cursos", string(b))
	}
	args = append(args, id)
	res, err := tx.ExecContext(ctx, "UPDATE projection_academias SET "+strings.Join(set, ", ")+fmt.Sprintf(" WHERE id = $%d", arg), args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrAgregadoCRUDSemLinha
	}
	return nil
}

// contarEstudanteCriadoNaAcademiaTx: criar um estudante vinculado a uma academia
// soma 1 em total_estudantes. Antes era um efeito da projeção de academias sobre
// o evento EstudanteCriadoComVinculo; agora o repositório faz o mesmo, na
// transação que grava o evento (o estudante continua em event sourcing).
func contarEstudanteCriadoNaAcademiaTx(ctx context.Context, tx *sqlx.Tx, ev aggregates.DomainEvent) error {
	bruto, err := ev.ToJSON()
	if err != nil {
		return err
	}
	var p struct {
		CodigoAcademia string `json:"CodigoAcademia"`
	}
	if err := json.Unmarshal(bruto, &p); err != nil {
		return fmt.Errorf("EstudanteCriadoComVinculo: payload ilegível: %w", err)
	}
	codigo := strings.TrimSpace(p.CodigoAcademia)
	if codigo == "" {
		return nil
	}
	_, err = tx.ExecContext(ctx, `UPDATE projection_academias SET total_estudantes = total_estudantes + 1, updated_at = CURRENT_TIMESTAMP WHERE codigo_academia = $1`, codigo)
	return err
}

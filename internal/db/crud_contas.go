package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"spuri/internal/domain/aggregates"
)

// Armazenamento em tabela das contas de pessoa (2B-4, grupo 2): secretário,
// professor e encarregado. Registro oficial: projection_contas_pessoa (dados e
// permissões), projection_professor_vinculos e projection_encarregado_educandos
// (os nomes são históricos: já não são projeções). Os efeitos são os mesmos
// UPDATE/INSERT da antiga projeção, agora na transação do comando, com a
// auditoria.

const (
	tabelaContasPessoa     = "projection_contas_pessoa"
	tabelaProfVinculos     = "projection_professor_vinculos"
	tabelaProfDisciplinas  = "projection_professor_disciplinas"
	tabelaEncarEducandos   = "projection_encarregado_educandos"
	motivoVinculoContaFora = "conta_eliminada"
)

// Tabelas do grupo 2 (db.TabelasCRUD).
const (
	TabelaContasPessoa      = tabelaContasPessoa
	TabelaProfessorVinculos = tabelaProfVinculos
	// Tarefa 149: disciplinas (matéria + ano acadêmico) que o professor pode lecionar.
	TabelaProfessorDisciplinas = tabelaProfDisciplinas
	TabelaEncarregadoEducand   = tabelaEncarEducandos
)

var (
	// ErrEmailContaEmUso: o e-mail novo já pertence a outra conta de pessoa.
	ErrEmailContaEmUso = errors.New("e-mail já pertence a outra conta")
	// ErrDocumentoEncarregadoEmUso: o BI/passaporte já é de outro encarregado.
	ErrDocumentoEncarregadoEmUso = errors.New("este documento de identificação já pertence a outro encarregado")
	// ErrContaTipoDiferente: o id existe, mas é de outro tipo de conta.
	errContaTipoDiferente = errors.New("a conta é de outro tipo")
)

type armazenamentoConta struct {
	aggType string // Secretario | Professor | Encarregado
	tipo    string // secretario | professor | encarregado
}

func init() {
	registrarArmazenamentoCRUD(aggregates.AggregateSecretario, armazenamentoConta{aggregates.AggregateSecretario, aggregates.TipoContaSecretario})
	registrarArmazenamentoCRUD(aggregates.AggregateProfessor, armazenamentoConta{aggregates.AggregateProfessor, aggregates.TipoContaProfessor})
	registrarArmazenamentoCRUD(aggregates.AggregateEncarregado, armazenamentoConta{aggregates.AggregateEncarregado, aggregates.TipoContaEncarregado})
}

type linhaConta struct {
	ID             uuid.UUID      `db:"id"`
	Codigo         string         `db:"codigo"`
	Nome           string         `db:"nome"`
	Genero         string         `db:"genero"`
	DataNascimento time.Time      `db:"data_nascimento"`
	Email          sql.NullString `db:"email"`
	Telefone       string         `db:"telefone"`
	Status         string         `db:"status"`
	AcademiaID     sql.NullString `db:"academia_id"`
	CodigoAcademia sql.NullString `db:"codigo_academia"`
	Permissoes     pq.StringArray `db:"permissoes"`
	CriadoPor      sql.NullString `db:"criado_por"`
	CreatedAt      time.Time      `db:"created_at"`
	Version        int            `db:"version"`
	DeletadoPor    sql.NullString `db:"deletado_por"`
	// Parte 9: documento de identificação do encarregado.
	DocumentoTipo    sql.NullString `db:"documento_tipo"`
	DocumentoNumero  sql.NullString `db:"documento_numero"`
	DocumentoArquivo []byte         `db:"documento_arquivo"`
}

func (l *linhaConta) documento() (*aggregates.DocumentoIdentificacao, error) {
	if !l.DocumentoTipo.Valid {
		return nil, nil
	}
	d := &aggregates.DocumentoIdentificacao{Tipo: l.DocumentoTipo.String, Numero: l.DocumentoNumero.String}
	if len(l.DocumentoArquivo) > 0 {
		var a aggregates.DocumentoMatricula
		if err := json.Unmarshal(l.DocumentoArquivo, &a); err != nil {
			return nil, fmt.Errorf("documento do encarregado: %w", err)
		}
		d.Arquivo = &a
	}
	return d, nil
}

const colunasConta2B4 = `id, codigo, nome, genero, data_nascimento, email, telefone, status,
	academia_id::text AS academia_id, codigo_academia, permissoes, criado_por::text AS criado_por,
	created_at, version, deletado_por::text AS deletado_por, documento_tipo, documento_numero, documento_arquivo`

func (s armazenamentoConta) lerLinha(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (*linhaConta, error) {
	var l linhaConta
	err := sqlx.GetContext(ctx, q, &l, `SELECT `+colunasConta2B4+` FROM `+tabelaContasPessoa+` WHERE id = $1 AND tipo = $2`, id, s.tipo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func comum(agg aggregates.Aggregate) *aggregates.ContaPessoa {
	switch a := agg.(type) {
	case *aggregates.Secretario:
		return &a.ContaPessoa
	case *aggregates.Professor:
		return &a.ContaPessoa
	case *aggregates.Encarregado:
		return &a.ContaPessoa
	}
	return nil
}

func (s armazenamentoConta) Carregar(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (aggregates.Aggregate, error) {
	l, err := s.lerLinha(ctx, q, id)
	if err != nil || l == nil {
		return nil, err
	}
	var agg aggregates.Aggregate
	switch s.aggType {
	case aggregates.AggregateSecretario:
		agg = aggregates.NewSecretario()
	case aggregates.AggregateProfessor:
		agg = aggregates.NewProfessor()
	default:
		agg = aggregates.NewEncarregado()
	}
	c := comum(agg)
	c.ID, c.Version, c.Tipo = l.ID, l.Version, s.tipo
	c.Codigo, c.Nome, c.Genero, c.DataNascimento = l.Codigo, l.Nome, l.Genero, l.DataNascimento
	if l.Email.Valid {
		e := l.Email.String
		c.Email = &e
	}
	c.Telefone, c.Status, c.CreatedAt = l.Telefone, l.Status, l.CreatedAt
	if l.AcademiaID.Valid {
		if u, err := uuid.Parse(l.AcademiaID.String); err == nil {
			c.AcademiaID = &u
		}
	}
	if l.CodigoAcademia.Valid {
		c.CodigoAcademia = l.CodigoAcademia.String
	}
	if l.CriadoPor.Valid {
		if u, err := uuid.Parse(l.CriadoPor.String); err == nil {
			c.CriadoPor = &u
		}
	}

	switch a := agg.(type) {
	case *aggregates.Secretario:
		a.Permissoes = append([]string{}, l.Permissoes...)
	case *aggregates.Professor:
		var vs []struct {
			ID          uuid.UUID `db:"id"`
			CodigoTurma string    `db:"codigo_turma"`
			MateriaID   uuid.UUID `db:"materia_id"`
		}
		if err := sqlx.SelectContext(ctx, q, &vs, `SELECT id, codigo_turma, materia_id FROM `+tabelaProfVinculos+` WHERE professor_id = $1 AND removido_em IS NULL`, id); err != nil {
			return nil, err
		}
		for _, v := range vs {
			a.Vinculos[v.ID] = aggregates.VinculoProfessor{VinculoID: v.ID, CodigoTurma: v.CodigoTurma, MateriaID: v.MateriaID}
		}
		var ds []struct {
			ID           uuid.UUID `db:"id"`
			MateriaID    uuid.UUID `db:"materia_id"`
			AnoAcademico string    `db:"ano_academico"`
		}
		if err := sqlx.SelectContext(ctx, q, &ds, `SELECT id, materia_id, ano_academico FROM `+tabelaProfDisciplinas+` WHERE professor_id = $1 AND removido_em IS NULL`, id); err != nil {
			return nil, err
		}
		for _, d := range ds {
			a.Disciplinas[d.ID] = aggregates.DisciplinaProfessor{DisciplinaID: d.ID, MateriaID: d.MateriaID, AnoAcademico: d.AnoAcademico}
		}
	case *aggregates.Encarregado:
		doc, err := l.documento()
		if err != nil {
			return nil, err
		}
		a.Documento = doc
		var es []struct {
			EstudanteID     uuid.UUID      `db:"estudante_id"`
			CodigoEstudante string         `db:"codigo_estudante"`
			Relacao         sql.NullString `db:"relacao"`
			RelacaoOutro    sql.NullString `db:"relacao_outro"`
		}
		if err := sqlx.SelectContext(ctx, q, &es, `SELECT estudante_id, codigo_estudante, relacao, relacao_outro FROM `+tabelaEncarEducandos+` WHERE encarregado_id = $1 AND desvinculado_em IS NULL`, id); err != nil {
			return nil, err
		}
		for _, e := range es {
			ed := aggregates.Educando{EstudanteID: e.EstudanteID, CodigoEstudante: e.CodigoEstudante}
			if e.Relacao.Valid {
				r := e.Relacao.String
				ed.Relacao = &r
			}
			if e.RelacaoOutro.Valid {
				r := e.RelacaoOutro.String
				ed.RelacaoOutro = &r
			}
			a.Educandos[e.EstudanteID] = ed
		}
	}
	return agg, nil
}

func (s armazenamentoConta) Snapshot(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (map[string]any, error) {
	l, err := s.lerLinha(ctx, q, id)
	if err != nil || l == nil {
		return nil, err
	}
	m := map[string]any{
		"codigo_conta": l.Codigo, "nome": l.Nome, "genero": l.Genero, "telefone": l.Telefone, "status": l.Status,
		"data_nascimento": l.DataNascimento.Format("2006-01-02"),
	}
	if l.Email.Valid {
		m["email"] = l.Email.String
	}
	if l.AcademiaID.Valid {
		m["academia_id"] = l.AcademiaID.String
	}
	if l.CodigoAcademia.Valid {
		m["codigo_academia"] = l.CodigoAcademia.String
	}
	if len(l.Permissoes) > 0 {
		m["permissoes"] = []string(l.Permissoes)
	}
	if l.CriadoPor.Valid {
		m["criado_por"] = l.CriadoPor.String
	}
	if l.DeletadoPor.Valid {
		m["deletado_por"] = l.DeletadoPor.String
	}
	if doc, err := l.documento(); err != nil {
		return nil, err
	} else if doc != nil {
		m["documento_tipo"], m["documento_numero"] = doc.Tipo, doc.Numero
		if doc.Arquivo != nil {
			m["documento_path"] = doc.Arquivo.Path
		}
	}
	return m, nil
}

func (armazenamentoConta) AcademiaDaEntidade(agg aggregates.Aggregate) string {
	if c := comum(agg); c != nil && c.AcademiaID != nil {
		return c.AcademiaID.String()
	}
	return ""
}

func ptrUUIDParaSQL(u *uuid.UUID) any {
	if u == nil {
		return nil
	}
	return u.String()
}

func (s armazenamentoConta) Efeito(ctx context.Context, tx *sqlx.Tx, agg aggregates.Aggregate, ev aggregates.DomainEvent) error {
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
	case *aggregates.ContaPessoaCriadaEvent:
		perms := e.Permissoes
		if perms == nil {
			perms = []string{}
		}
		var codAcademia any
		if e.CodigoAcademia != "" {
			codAcademia = e.CodigoAcademia
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO `+tabelaContasPessoa+`
				(id, tipo, codigo, nome, genero, data_nascimento, email, telefone, status,
				 academia_id, codigo_academia, permissoes, criado_por, created_at, updated_at, version)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'ativo',$9,$10,$11,$12,$13,CURRENT_TIMESTAMP,1)`,
			id, e.Tipo, e.Codigo, e.Nome, e.Genero, e.DataNascimento, e.Email, e.Telefone,
			ptrUUIDParaSQL(e.AcademiaID), codAcademia, pq.Array(perms), ptrUUIDParaSQL(e.CriadoPor), e.CreatedAt)
		if err != nil {
			return err
		}
		// Regra 21: abre o período de vínculo do professor ou secretário.
		return abrirVinculoContaTx(ctx, tx, id, e.Tipo, e.CodigoAcademia, e.CreatedAt)

	case *aggregates.ContaPessoaDadosAtualizadosEvent:
		if e.Email != nil {
			var outro int
			err := tx.GetContext(ctx, &outro, `SELECT 1 FROM `+tabelaContasPessoa+` WHERE LOWER(email) = LOWER($1) AND id <> $2 AND status <> 'deletado'`, *e.Email, id)
			if err == nil {
				return ErrEmailContaEmUso
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("verificar unicidade do e-mail: %w", err)
			}
		}
		return exigeLinha(tx.ExecContext(ctx, `
			UPDATE `+tabelaContasPessoa+`
			   SET nome = COALESCE($1, nome),
			       genero = COALESCE($2, genero),
			       data_nascimento = COALESCE($3, data_nascimento),
			       email = COALESCE($4, email),
			       telefone = COALESCE($5, telefone),
			       telefone_verificado = CASE WHEN $6 THEN FALSE ELSE telefone_verificado END,
			       version = version + 1, updated_at = CURRENT_TIMESTAMP
			 WHERE id = $7`, e.Nome, e.Genero, e.DataNascimento, e.Email, e.Telefone, e.TelefoneAlterado, id))

	case *aggregates.ContaPessoaAtivadaEvent:
		if err := exigeLinha(tx.ExecContext(ctx, `UPDATE `+tabelaContasPessoa+` SET status = 'ativo', version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND status <> 'deletado'`, id)); err != nil {
			return err
		}
		// Regra 21: reativar abre um novo período.
		return reabrirVinculoContaTx(ctx, tx, id, time.Now())

	case *aggregates.ContaPessoaDesativadaEvent:
		if err := exigeLinha(tx.ExecContext(ctx, `UPDATE `+tabelaContasPessoa+` SET status = 'inativo', version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND status <> 'deletado'`, id)); err != nil {
			return err
		}
		// Regra 21: o período de vínculo termina.
		return fecharVinculoContaTx(ctx, tx, id, time.Now(), MotivoVinculoContaDesativada)

	case *aggregates.ContaPessoaDeletadaEvent:
		if err := exigeLinha(tx.ExecContext(ctx, `
			UPDATE `+tabelaContasPessoa+` SET status = 'deletado', deleted_at = $1, deletado_por = $2,
				version = version + 1, updated_at = CURRENT_TIMESTAMP
			 WHERE id = $3 AND status <> 'deletado'`, e.DeletedAt, ptrUUIDParaSQL(e.DeletadoPor), id)); err != nil {
			return err
		}
		// Regra 21: o período de vínculo termina com a eliminação.
		if err := fecharVinculoContaTx(ctx, tx, id, e.DeletedAt, MotivoVinculoContaEliminada); err != nil {
			return err
		}
		// Eliminar o professor encerra os vínculos; eliminar o encarregado, os educandos.
		if _, err := tx.ExecContext(ctx, `UPDATE `+tabelaProfVinculos+` SET removido_em = $1, motivo_remocao = $2
			WHERE professor_id = $3 AND removido_em IS NULL`, e.DeletedAt, motivoVinculoContaFora, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE `+tabelaProfDisciplinas+` SET removido_em = $1, motivo_remocao = $2
			WHERE professor_id = $3 AND removido_em IS NULL`, e.DeletedAt, motivoVinculoContaFora, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE `+tabelaEncarEducandos+` SET desvinculado_em = $1, motivo_desvinculo = $2
			WHERE encarregado_id = $3 AND desvinculado_em IS NULL`, e.DeletedAt, motivoVinculoContaFora, id)
		return err

	case *aggregates.EncarregadoDocumentoDefinidoEvent:
		arquivo, err := json.Marshal(e.Documento.Arquivo)
		if err != nil {
			return err
		}
		var outro int
		err = tx.GetContext(ctx, &outro, `SELECT 1 FROM `+tabelaContasPessoa+`
			WHERE tipo = 'encarregado' AND status <> 'deletado' AND id <> $1
			  AND documento_tipo = $2 AND lower(btrim(documento_numero)) = lower(btrim($3))`,
			id, e.Documento.Tipo, e.Documento.Numero)
		if err == nil {
			return ErrDocumentoEncarregadoEmUso
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("verificar unicidade do documento: %w", err)
		}
		if err := exigeLinha(tx.ExecContext(ctx, `UPDATE `+tabelaContasPessoa+`
			SET documento_tipo = $1, documento_numero = $2, documento_arquivo = $3, version = version + 1, updated_at = CURRENT_TIMESTAMP
			WHERE id = $4 AND tipo = 'encarregado' AND status <> 'deletado'`,
			e.Documento.Tipo, e.Documento.Numero, arquivoParaSQL(e.Documento.Arquivo, arquivo), id)); err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Constraint == "uq_encarregado_documento" {
				return ErrDocumentoEncarregadoEmUso
			}
			return err
		}
		// Os conflitos de migração desta conta ficam resolvidos por quem definiu o documento.
		_, err = tx.ExecContext(ctx, `UPDATE encarregado_documentos_a_resolver SET resolvido_em = CURRENT_TIMESTAMP
			WHERE encarregado_id = $1 AND resolvido_em IS NULL`, id)
		return err

	case *aggregates.SecretarioPermissoesDefinidasEvent:
		perms := e.Permissoes
		if perms == nil {
			perms = []string{}
		}
		return exigeLinha(tx.ExecContext(ctx, `UPDATE `+tabelaContasPessoa+` SET permissoes = $1, version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, pq.Array(perms), id))

	case *aggregates.ProfessorVinculoAtribuidoEvent:
		var codAcademia sql.NullString
		if err := tx.GetContext(ctx, &codAcademia, `SELECT codigo_academia FROM `+tabelaContasPessoa+` WHERE id = $1`, id); err != nil {
			return fmt.Errorf("professor %s não encontrado: %w", id, err)
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO `+tabelaProfVinculos+` (id, professor_id, codigo_academia, codigo_turma, materia_id, atribuido_por, atribuido_em)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			e.VinculoID, id, codAcademia.String, e.CodigoTurma, e.MateriaID, ptrUUIDParaSQL(e.AtribuidoPor), e.AtribuidoEm)
		return err

	case *aggregates.ProfessorVinculoRemovidoEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE `+tabelaProfVinculos+` SET removido_em = $1, removido_por = $2, motivo_remocao = $3
			WHERE id = $4 AND professor_id = $5 AND removido_em IS NULL`, e.RemovidoEm, ptrUUIDParaSQL(e.RemovidoPor), e.Motivo, e.VinculoID, id))

	case *aggregates.ProfessorDisciplinaAtribuidaEvent:
		var codAcademia sql.NullString
		if err := tx.GetContext(ctx, &codAcademia, `SELECT codigo_academia FROM `+tabelaContasPessoa+` WHERE id = $1`, id); err != nil {
			return fmt.Errorf("professor %s não encontrado: %w", id, err)
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO `+tabelaProfDisciplinas+` (id, professor_id, codigo_academia, materia_id, ano_academico, atribuido_por, atribuido_em)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			e.DisciplinaID, id, codAcademia.String, e.MateriaID, e.AnoAcademico, ptrUUIDParaSQL(e.AtribuidoPor), e.AtribuidoEm)
		return err

	case *aggregates.ProfessorDisciplinaRemovidaEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE `+tabelaProfDisciplinas+` SET removido_em = $1, removido_por = $2, motivo_remocao = $3
			WHERE id = $4 AND professor_id = $5 AND removido_em IS NULL`, e.RemovidoEm, ptrUUIDParaSQL(e.RemovidoPor), e.Motivo, e.DisciplinaID, id))

	case *aggregates.EncarregadoEducandoVinculadoEvent:
		_, err := tx.ExecContext(ctx, `
			INSERT INTO `+tabelaEncarEducandos+`
				(encarregado_id, estudante_id, codigo_estudante, relacao, relacao_outro, vinculado_em, vinculado_por)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			id, e.EstudanteID, e.CodigoEstudante, e.Relacao, e.RelacaoOutro, e.VinculadoEm, ptrUUIDParaSQL(e.VinculadoPor))
		return err

	case *aggregates.EncarregadoEducandoDesvinculadoEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE `+tabelaEncarEducandos+`
			SET desvinculado_em = $1, desvinculado_por = $2, motivo_desvinculo = $3
			WHERE encarregado_id = $4 AND estudante_id = $5 AND desvinculado_em IS NULL`,
			e.DesvinculadoEm, ptrUUIDParaSQL(e.DesvinculadoPor), e.Motivo, id, e.EstudanteID))

	case *aggregates.EncarregadoRelacaoAtualizadaEvent:
		return exigeLinha(tx.ExecContext(ctx, `UPDATE `+tabelaEncarEducandos+` SET relacao = $1, relacao_outro = $2
			WHERE encarregado_id = $3 AND estudante_id = $4 AND desvinculado_em IS NULL`, e.Relacao, e.RelacaoOutro, id, e.EstudanteID))
	}
	return fmt.Errorf("comando %T não é tratado pelo armazenamento de %s", ev, s.aggType)
}

// arquivoParaSQL grava NULL (e não o JSON "null") quando não há arquivo.
func arquivoParaSQL(a *aggregates.DocumentoMatricula, serializado []byte) any {
	if a == nil {
		return nil
	}
	return string(serializado)
}

// encerrarVinculosDoEstudanteTx: a exclusão da conta de um estudante (que
// continua em event sourcing) encerra o vínculo dele com o encarregado. Antes
// era um efeito da projeção sobre o evento EstudanteDeletado; agora o
// repositório faz o mesmo, na transação que grava o evento, e audita.
func encerrarVinculosDoEstudanteTx(ctx context.Context, tx *sqlx.Tx, aud *Auditor, estudanteID uuid.UUID, quando time.Time) error {
	var encarregado sql.NullString
	err := tx.GetContext(ctx, &encarregado, `
		UPDATE `+tabelaEncarEducandos+`
		   SET desvinculado_em = $1, motivo_desvinculo = 'conta_do_estudante_excluida'
		 WHERE estudante_id = $2 AND desvinculado_em IS NULL
		RETURNING encarregado_id::text`, quando, estudanteID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // o estudante não tinha encarregado vinculado
	}
	if err != nil {
		return fmt.Errorf("encerrar vínculo do encarregado: %w", err)
	}
	return aud.Registrar(ctx, EntradaAuditoria{
		EntidadeTipo: aggregates.AggregateEncarregado,
		EntidadeID:   encarregado.String,
		Acao:         "EncarregadoEducandoDesvinculado",
		Motivo:       aggregates.MotivoDesvinculoContaExcluida,
		Depois:       map[string]any{"estudante_id": estudanteID.String(), "motivo_desvinculo": "conta_do_estudante_excluida"},
	})
}

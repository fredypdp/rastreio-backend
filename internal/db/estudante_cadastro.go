package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"spuri/internal/domain/aggregates"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// Plano de Atualizações 1, Parte 2B, entrega 2B-5 — cadastro do estudante fora
// do ledger.
//
// `estudante_cadastro` (migration 155) guarda o contato do estudante (e-mail,
// telefone, telefone do encarregado e as verificações dos telefones). É uma
// tabela CRUD (db.TabelasCRUD): nunca é reconstruída pelo ledger e cada
// alteração é auditada em auditoria_crud, só com os NOMES dos campos (são dados
// pessoais; os valores não vão para a auditoria).
//
// Quem escreve nela é o repositório de agregados: os comandos de contato do
// agregado Estudante registram aggregates.CadastroOp, e Save, SaveWithAudit e
// SaveManyWithAudit as gravam na MESMA transação dos eventos
// (persistirCadastroTx). O Load faz o caminho inverso e preenche o estado
// transitório do agregado (hidratarCadastro).

// TabelaEstudanteCadastro é o nome da tabela.
const TabelaEstudanteCadastro = "estudante_cadastro"

// EntidadeAuditoriaEstudanteCadastro é o entidade_tipo das linhas de auditoria.
const EntidadeAuditoriaEstudanteCadastro = "EstudanteCadastro"

type linhaCadastroEstudante struct {
	Email                         sql.NullString `db:"email"`
	Telefone                      sql.NullString `db:"telefone"`
	TelefoneVerificado            bool           `db:"telefone_verificado"`
	TelefoneEncarregado           sql.NullString `db:"telefone_encarregado"`
	TelefoneEncarregadoVerificado bool           `db:"telefone_encarregado_verificado"`
}

func ptrNullString(n sql.NullString) *string {
	if !n.Valid {
		return nil
	}
	v := n.String
	return &v
}

// ObterCadastroEstudante lê o cadastro de um estudante. Devolve (zero, false,
// nil) quando não há linha.
func ObterCadastroEstudante(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (aggregates.EstadoCadastroEstudante, bool, error) {
	var l linhaCadastroEstudante
	err := sqlx.GetContext(ctx, q, &l, `
		SELECT email, telefone, telefone_verificado, telefone_encarregado, telefone_encarregado_verificado
		  FROM estudante_cadastro WHERE estudante_id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return aggregates.EstadoCadastroEstudante{}, false, nil
	}
	if err != nil {
		return aggregates.EstadoCadastroEstudante{}, false, fmt.Errorf("erro ao ler o cadastro do estudante: %w", err)
	}
	return aggregates.EstadoCadastroEstudante{
		Email:                         ptrNullString(l.Email),
		Telefone:                      ptrNullString(l.Telefone),
		TelefoneVerificado:            l.TelefoneVerificado,
		TelefoneEncarregado:           ptrNullString(l.TelefoneEncarregado),
		TelefoneEncarregadoVerificado: l.TelefoneEncarregadoVerificado,
	}, true, nil
}

// hidratarCadastro preenche o estado transitório de contato de um Estudante
// carregado do ledger. Agregados que não são Estudante passam direto. Estudante
// sem linha em estudante_cadastro fica com o contato vazio (teste que monta o
// agregado só com eventos).
func (r *AggregateRepository) hidratarCadastro(agg aggregates.Aggregate, id uuid.UUID) error {
	ca, ok := agg.(aggregates.CadastroEstudanteCarregavel)
	if !ok {
		return nil
	}
	estado, achou, err := ObterCadastroEstudante(r.ctx, r.eventStore.client.db, id)
	if err != nil {
		return err
	}
	if achou {
		ca.CarregarCadastro(estado)
	}
	return nil
}

// cadastroPendente devolve as operações de cadastro pendentes do agregado.
func cadastroPendente(agg aggregates.Aggregate) []aggregates.CadastroOp {
	if ca, ok := agg.(aggregates.CadastroEstudanteCarregavel); ok {
		return ca.CadastroPendente()
	}
	return nil
}

func limparCadastroPendente(agg aggregates.Aggregate) {
	if ca, ok := agg.(aggregates.CadastroEstudanteCarregavel); ok {
		ca.LimparCadastroPendente()
	}
}

// persistirCadastroTx grava, na transação em curso, as operações de cadastro
// pendentes do agregado e a auditoria de cada uma.
func (r *AggregateRepository) persistirCadastroTx(ctx context.Context, tx *sqlx.Tx, agg aggregates.Aggregate, audit AuditContext) error {
	ops := cadastroPendente(agg)
	if len(ops) == 0 {
		return nil
	}
	if audit.UserID == "" {
		// Gravação sem contexto de auditoria (Save): o ator é o próprio sistema.
		audit = AuditContext{UserID: agg.GetID().String(), UserType: "sistema"}
	}
	aud := NovoAuditor(tx, audit, r.ator)
	for _, op := range ops {
		if err := aplicarCadastroOp(ctx, tx, aud, agg.GetID(), op); err != nil {
			return err
		}
	}
	return nil
}

func aplicarCadastroOp(ctx context.Context, tx *sqlx.Tx, aud *Auditor, id uuid.UUID, op aggregates.CadastroOp) error {
	entrada := EntradaAuditoria{EntidadeTipo: EntidadeAuditoriaEstudanteCadastro, EntidadeID: id.String()}

	switch op.Tipo {
	case aggregates.CadOpCriar:
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO estudante_cadastro (estudante_id, email, telefone, telefone_encarregado)
			VALUES ($1, $2, $3, $4)`, id, op.Email, op.Telefone, op.TelefoneEncarregado); err != nil {
			return fmt.Errorf("cadastro do estudante: criar: %w", err)
		}
		entrada.Acao = "EstudanteCadastroCriado"
		entrada.Depois = map[string]any{"campos": camposContato(op)}

	case aggregates.CadOpContato:
		// Só os campos informados mudam. A verificação do telefone alterado deixa
		// de valer. Se a linha não existir (estudante legado), cria-a.
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO estudante_cadastro (estudante_id, email, telefone, telefone_encarregado)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (estudante_id) DO UPDATE SET
				email = COALESCE($2, estudante_cadastro.email),
				telefone = COALESCE($3, estudante_cadastro.telefone),
				telefone_verificado = CASE WHEN $5 THEN FALSE ELSE estudante_cadastro.telefone_verificado END,
				telefone_encarregado = COALESCE($4, estudante_cadastro.telefone_encarregado),
				telefone_encarregado_verificado = CASE WHEN $6 THEN FALSE ELSE estudante_cadastro.telefone_encarregado_verificado END,
				updated_at = CURRENT_TIMESTAMP`,
			id, op.Email, op.Telefone, op.TelefoneEncarregado, op.TelefoneAlterado, op.TelefoneEncAlterado); err != nil {
			return fmt.Errorf("cadastro do estudante: contato: %w", err)
		}
		entrada.Acao = "EstudanteContatoAtualizado"
		entrada.Depois = map[string]any{"campos": camposContato(op)}

	default:
		return fmt.Errorf("cadastro do estudante: operação desconhecida %q", op.Tipo)
	}
	return aud.Registrar(ctx, entrada)
}

// camposContato lista os NOMES dos campos de contato presentes na operação.
func camposContato(op aggregates.CadastroOp) []string {
	campos := []string{}
	if op.Email != nil {
		campos = append(campos, "email")
	}
	if op.Telefone != nil {
		campos = append(campos, "telefone")
	}
	if op.TelefoneEncarregado != nil {
		campos = append(campos, "telefone_encarregado")
	}
	return campos
}

// JoinCadastroEstudante devolve um `LEFT JOIN LATERAL` que expõe, sem prefixo, as
// colunas de contato (email, telefone, telefone_verificado, telefone_encarregado,
// telefone_encarregado_verificado) do estudante cujo id é estudanteIDExpr. O
// alias é `cad`. As colunas vêm NULL para estudante sem linha; quem lê usa
// COALESCE. A projeção do estudante já não tem essas colunas (2B-5).
//
// O argumento é SEMPRE texto fixo do código, nunca entrada do usuário.
func JoinCadastroEstudante(estudanteIDExpr string) string {
	return ` LEFT JOIN LATERAL (
		SELECT email, telefone, telefone_verificado, telefone_encarregado, telefone_encarregado_verificado
		  FROM estudante_cadastro
		 WHERE estudante_id = ` + estudanteIDExpr + `
	) cad ON TRUE `
}

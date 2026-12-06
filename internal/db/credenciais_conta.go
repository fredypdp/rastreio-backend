package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"spuri/internal/domain/aggregates"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// Plano de Atualizações 1, Parte 2B, entrega 2B-2 — credenciais fora do ledger.
//
// `credenciais_conta` (migration 153) guarda hash de senha, flag de senha
// temporária, invalidação de sessões, 2FA e e-mail verificado das contas
// (estudante, academia, admin, secretário, professor e encarregado). É uma
// tabela CRUD (db.TabelasCRUD): nunca é reconstruída pelo ledger e cada
// alteração é auditada em auditoria_crud, SEM o hash.
//
// Quem escreve nela é o repositório de agregados: os comandos de credencial dos
// agregados de conta registram aggregates.CredencialOp, e SaveWithAudit,
// SaveManyWithAudit e Save as gravam na MESMA transação dos eventos
// (persistirCredenciaisTx). O Load faz o caminho inverso e preenche o estado
// transitório do agregado (hidratarCredenciais).

// ErrCredenciaisNaoEncontradas é devolvido quando a conta não tem linha em
// credenciais_conta (nunca criada, ou id errado).
var ErrCredenciaisNaoEncontradas = errors.New("credenciais da conta não encontradas")

// EntidadeAuditoriaCredenciais é o entidade_tipo das linhas de auditoria.
const EntidadeAuditoriaCredenciais = "CredenciaisConta"

type linhaCredenciais struct {
	SenhaHash           string       `db:"senha_hash"`
	DeveAlterarSenha    bool         `db:"deve_alterar_senha"`
	SessoesValidasDesde sql.NullTime `db:"sessoes_validas_desde"`
	DoisFatoresAtivo    bool         `db:"dois_fatores_ativo"`
	EmailVerificado     bool         `db:"email_verificado"`
}

func (l linhaCredenciais) estado() aggregates.EstadoCredenciais {
	e := aggregates.EstadoCredenciais{
		SenhaHash:        l.SenhaHash,
		DeveAlterarSenha: l.DeveAlterarSenha,
		DoisFatoresAtivo: l.DoisFatoresAtivo,
		EmailVerificado:  l.EmailVerificado,
	}
	if l.SessoesValidasDesde.Valid {
		t := l.SessoesValidasDesde.Time
		e.SessoesValidasDesde = &t
	}
	return e
}

func obterCredenciais(ctx context.Context, q sqlx.QueryerContext, tipo string, id uuid.UUID) (aggregates.EstadoCredenciais, error) {
	var l linhaCredenciais
	err := sqlx.GetContext(ctx, q, &l, `
		SELECT senha_hash, deve_alterar_senha, sessoes_validas_desde, dois_fatores_ativo, email_verificado
		  FROM credenciais_conta WHERE conta_tipo = $1 AND conta_id = $2`, tipo, id)
	if errors.Is(err, sql.ErrNoRows) {
		return aggregates.EstadoCredenciais{}, ErrCredenciaisNaoEncontradas
	}
	if err != nil {
		return aggregates.EstadoCredenciais{}, fmt.Errorf("erro ao ler credenciais: %w", err)
	}
	return l.estado(), nil
}

// hidratarCredenciais preenche o estado transitório de credencial de um
// agregado de conta carregado do ledger. Agregados sem credencial (curso,
// turma...) passam direto. Conta sem linha em credenciais_conta fica com o
// estado zerado (conta legada ainda não migrada, ou teste que monta o agregado
// só com eventos).
func (r *AggregateRepository) hidratarCredenciais(agg aggregates.Aggregate, id uuid.UUID) error {
	ca, ok := agg.(aggregates.CredenciaisCarregaveis)
	if !ok {
		return nil
	}
	tipo := ca.TipoConta()
	if tipo == "" {
		return nil
	}
	estado, err := obterCredenciais(r.ctx, r.eventStore.client.db, tipo, id)
	if errors.Is(err, ErrCredenciaisNaoEncontradas) {
		return nil
	}
	if err != nil {
		return err
	}
	ca.CarregarCredenciais(estado)
	return nil
}

// credenciaisPendentes devolve as operações de credencial pendentes do agregado.
func credenciaisPendentes(agg aggregates.Aggregate) []aggregates.CredencialOp {
	if ca, ok := agg.(aggregates.CredenciaisCarregaveis); ok {
		return ca.CredenciaisPendentes()
	}
	return nil
}

func limparCredenciaisPendentes(agg aggregates.Aggregate) {
	if ca, ok := agg.(aggregates.CredenciaisCarregaveis); ok {
		ca.LimparCredenciaisPendentes()
	}
}

// persistirCredenciaisTx grava, na transação em curso, as operações de credencial
// pendentes do agregado e a auditoria de cada uma. A auditoria nunca leva o hash.
func (r *AggregateRepository) persistirCredenciaisTx(ctx context.Context, tx *sqlx.Tx, agg aggregates.Aggregate, audit AuditContext) error {
	ops := credenciaisPendentes(agg)
	if len(ops) == 0 {
		return nil
	}
	ca := agg.(aggregates.CredenciaisCarregaveis)
	tipo := ca.TipoConta()
	if tipo == "" {
		return errors.New("credenciais: tipo da conta não definido")
	}
	if audit.UserID == "" {
		// Gravação sem contexto de auditoria (Save): o ator é o próprio sistema.
		audit = AuditContext{UserID: agg.GetID().String(), UserType: "sistema"}
	}
	aud := NovoAuditor(tx, audit, r.ator)
	for _, op := range ops {
		if err := aplicarCredencialOp(ctx, tx, aud, tipo, agg.GetID(), op); err != nil {
			return err
		}
	}
	return nil
}

func aplicarCredencialOp(ctx context.Context, tx *sqlx.Tx, aud *Auditor, tipo string, id uuid.UUID, op aggregates.CredencialOp) error {
	em := op.Em
	if em.IsZero() {
		em = time.Now().UTC()
	}
	entrada := EntradaAuditoria{EntidadeTipo: EntidadeAuditoriaCredenciais, EntidadeID: id.String()}
	if tipo == aggregates.CredContaAcademia {
		entrada.AcademiaID = id.String()
	}

	var res sql.Result
	var err error
	switch op.Tipo {
	case aggregates.CredOpCriar:
		if op.SenhaHash == "" {
			return errors.New("credenciais: hash vazio na criação")
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash, deve_alterar_senha)
			VALUES ($1, $2, $3, FALSE)`, tipo, id, op.SenhaHash)
		if err != nil {
			return fmt.Errorf("credenciais: criar: %w", err)
		}
		entrada.Acao = "CredenciaisCriadas"
		entrada.Depois = map[string]any{"conta_tipo": tipo}

	case aggregates.CredOpSenha:
		if op.SenhaHash == "" {
			return errors.New("credenciais: hash vazio na troca de senha")
		}
		// Mesma semântica que a projeção tinha (SEC-04, Tarefa 127):
		//   credenciais_reenviadas              → liga a flag e derruba sessões;
		//   reset_senha, troca_senha_temporaria → desliga a flag e derruba sessões;
		//   alteracao_usuario (e legado vazio)  → desliga a flag, sessões intactas.
		var deve bool
		var derrubaSessoes bool
		switch op.Motivo {
		case aggregates.MotivoSenhaCredenciaisReenviadas:
			deve, derrubaSessoes = true, true
		case aggregates.MotivoSenhaResetSenha, aggregates.MotivoSenhaTrocaTemporaria:
			deve, derrubaSessoes = false, true
		default:
			deve, derrubaSessoes = false, false
		}
		res, err = tx.ExecContext(ctx, `
			UPDATE credenciais_conta
			   SET senha_hash = $3,
			       deve_alterar_senha = $4,
			       sessoes_validas_desde = CASE WHEN $5 THEN $6::timestamptz ELSE sessoes_validas_desde END,
			       senha_alterada_em = $6::timestamptz,
			       updated_at = CURRENT_TIMESTAMP
			 WHERE conta_tipo = $1 AND conta_id = $2`,
			tipo, id, op.SenhaHash, deve, derrubaSessoes, em)
		entrada.Acao = "SenhaAlterada"
		depois := map[string]any{"deve_alterar_senha": deve, "sessoes_invalidadas": derrubaSessoes}
		if op.AlteradoPor != "" {
			depois["alterado_por"] = op.AlteradoPor
		}
		entrada.Depois = depois
		entrada.Motivo = op.Motivo

	case aggregates.CredOpSenhaTemporaria:
		res, err = tx.ExecContext(ctx, `
			UPDATE credenciais_conta SET deve_alterar_senha = TRUE, updated_at = CURRENT_TIMESTAMP
			 WHERE conta_tipo = $1 AND conta_id = $2`, tipo, id)
		entrada.Acao = "SenhaTemporariaDefinida"
		entrada.Depois = map[string]any{"deve_alterar_senha": true}

	case aggregates.CredOpEmailVerificado:
		res, err = tx.ExecContext(ctx, `
			UPDATE credenciais_conta SET email_verificado = TRUE, updated_at = CURRENT_TIMESTAMP
			 WHERE conta_tipo = $1 AND conta_id = $2`, tipo, id)
		entrada.Acao = "EmailVerificado"
		entrada.Depois = map[string]any{"email_verificado": true}

	case aggregates.CredOpEmailInvalidado:
		// Sem e-mail verificado não há 2FA por e-mail.
		res, err = tx.ExecContext(ctx, `
			UPDATE credenciais_conta
			   SET email_verificado = FALSE, dois_fatores_ativo = FALSE, updated_at = CURRENT_TIMESTAMP
			 WHERE conta_tipo = $1 AND conta_id = $2`, tipo, id)
		entrada.Acao = "EmailInvalidado"
		entrada.Depois = map[string]any{"email_verificado": false, "dois_fatores_ativo": false}

	case aggregates.CredOpDoisFatores:
		res, err = tx.ExecContext(ctx, `
			UPDATE credenciais_conta SET dois_fatores_ativo = $3, updated_at = CURRENT_TIMESTAMP
			 WHERE conta_tipo = $1 AND conta_id = $2`, tipo, id, op.Ativo)
		if op.Ativo {
			entrada.Acao = "DoisFatoresAtivados"
		} else {
			entrada.Acao = "DoisFatoresDesativados"
		}
		entrada.Depois = map[string]any{"dois_fatores_ativo": op.Ativo, "metodo": aggregates.MetodoDoisFatoresEmail}

	default:
		return fmt.Errorf("credenciais: operação desconhecida %q", op.Tipo)
	}

	if err != nil {
		return fmt.Errorf("credenciais: %s: %w", op.Tipo, err)
	}
	if res != nil {
		n, rerr := res.RowsAffected()
		if rerr != nil {
			return fmt.Errorf("credenciais: %s: %w", op.Tipo, rerr)
		}
		if n == 0 {
			return fmt.Errorf("credenciais: %s: %w", op.Tipo, ErrCredenciaisNaoEncontradas)
		}
	}
	return aud.Registrar(ctx, entrada)
}

// JoinCredenciais devolve um `LEFT JOIN LATERAL` que expõe, sem prefixo, as
// colunas de credencial (senha_hash, deve_alterar_senha, sessoes_validas_desde,
// dois_fatores_ativo, email_verificado) da conta cujo id é contaIDExpr.
//
// tipoExpr é uma expressão SQL: um literal ('academia') ou uma coluna
// (projection_contas_pessoa.tipo). As colunas vêm NULL para conta sem linha em
// credenciais_conta; quem lê usa COALESCE. A tabela de projeção já não tem
// essas colunas (2B-2), então os nomes não ficam ambíguos com `created_at` etc.
// porque o JOIN só expõe as cinco colunas de credencial.
//
// Os dois argumentos são SEMPRE texto fixo do código, nunca entrada do usuário.
func JoinCredenciais(tipoExpr, contaIDExpr string) string {
	return ` LEFT JOIN LATERAL (
		SELECT senha_hash, deve_alterar_senha, sessoes_validas_desde, dois_fatores_ativo, email_verificado
		  FROM credenciais_conta
		 WHERE conta_tipo = ` + tipoExpr + ` AND conta_id = ` + contaIDExpr + `
	) cred ON TRUE `
}

// Atalhos para os tipos fixos.
func JoinCredenciaisAcademia(contaIDExpr string) string {
	return JoinCredenciais(`'`+aggregates.CredContaAcademia+`'`, contaIDExpr)
}
func JoinCredenciaisAdmin(contaIDExpr string) string {
	return JoinCredenciais(`'`+aggregates.CredContaAdmin+`'`, contaIDExpr)
}
func JoinCredenciaisEstudante(contaIDExpr string) string {
	return JoinCredenciais(`'`+aggregates.CredContaEstudante+`'`, contaIDExpr)
}

package db

// Chaves de ativação de conta (Plano 2, Parte 48; migration 172).

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"spuri/internal/domain/aggregates"
)

// TabelaChavesAtivacao é a tabela CRUD dos links de ativação.
const TabelaChavesAtivacao = "chaves_ativacao"

// ValidadeChaveAtivacao é quanto tempo o link vale.
const ValidadeChaveAtivacao = 72 * time.Hour

// ErrChaveAtivacaoInvalida cobre chave desconhecida, usada, invalidada ou
// expirada: quem pergunta não distingue os casos.
var ErrChaveAtivacaoInvalida = errors.New("link de ativação inválido, já usado ou expirado")

// ContaAtivada identifica a conta cuja senha acabou de ser definida pelo link.
type ContaAtivada struct {
	Tipo  string
	ID    uuid.UUID
	Email string
}

func hashChaveAtivacao(chave string) string {
	soma := sha256.Sum256([]byte(strings.TrimSpace(chave)))
	return hex.EncodeToString(soma[:])
}

const chaveEmAberto = `usada_em IS NULL AND invalidada_em IS NULL AND expira_em > CURRENT_TIMESTAMP`

// PrepararAtivacao deixa a conta com uma senha que ninguém conhece
// (senhaHashInacessivel), invalida o link anterior e devolve a chave nova, tudo
// na mesma transação. Não derruba sessões: quem REDEFINE o acesso de uma conta
// que já existia troca a senha com o motivo de reenvio antes de chamar isto. A chave só existe no retorno: o banco
// guarda o hash.
func (c *Client) PrepararAtivacao(ctx context.Context, audit AuditContext, tipo string, contaID uuid.UUID, email, senhaHashInacessivel string) (string, error) {
	email = strings.TrimSpace(email)
	if email == "" || senhaHashInacessivel == "" {
		return "", errors.New("ativação: e-mail e hash são obrigatórios")
	}
	aleatorio := make([]byte, 32)
	if _, err := rand.Read(aleatorio); err != nil {
		return "", fmt.Errorf("ativação: gerar chave: %w", err)
	}
	chave := base64.RawURLEncoding.EncodeToString(aleatorio)

	err := c.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *Auditor) error {
		// Primeiro a credencial: a trava da linha põe dois reenvios em fila.
		// Não mexe em sessoes_validas_desde nem em senha_alterada_em: criar o
		// link não é uma redefinição (senão o intervalo entre reenvios
		// bloquearia o primeiro, logo a seguir ao cadastro).
		res, err := tx.ExecContext(ctx, `UPDATE credenciais_conta
			   SET senha_hash = $3, deve_alterar_senha = TRUE, updated_at = CURRENT_TIMESTAMP
			 WHERE conta_tipo = $1 AND conta_id = $2`, tipo, contaID, senhaHashInacessivel)
		if err != nil {
			return fmt.Errorf("ativação: trocar a senha: %w", err)
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return fmt.Errorf("ativação: conta %s %s sem credenciais", tipo, contaID)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE chaves_ativacao
			   SET invalidada_em = CURRENT_TIMESTAMP, invalidada_motivo = 'novo_envio'
			 WHERE conta_tipo = $1 AND conta_id = $2 AND usada_em IS NULL AND invalidada_em IS NULL`, tipo, contaID); err != nil {
			return fmt.Errorf("ativação: invalidar link anterior: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO chaves_ativacao (chave_hash, conta_tipo, conta_id, email, expira_em)
			VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP + $5 * INTERVAL '1 second')`,
			hashChaveAtivacao(chave), tipo, contaID, email, int(ValidadeChaveAtivacao.Seconds())); err != nil {
			return fmt.Errorf("ativação: gravar chave: %w", err)
		}
		return aud.Registrar(ctx, EntradaAuditoria{
			EntidadeTipo: EntidadeAuditoriaCredenciais, EntidadeID: contaID.String(),
			Acao: "LinkDeAtivacaoEmitido", Depois: map[string]any{"conta_tipo": tipo},
		})
	})
	if err != nil {
		return "", err
	}
	return chave, nil
}

// ChaveAtivacaoEmAberto diz se vale a pena continuar (evita o custo do bcrypt
// com chaves inventadas). Não consome: a decisão é de AtivarConta.
func (c *Client) ChaveAtivacaoEmAberto(ctx context.Context, chave string) (bool, error) {
	var existe bool
	err := c.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM chaves_ativacao WHERE chave_hash = $1 AND `+chaveEmAberto+`)`,
		hashChaveAtivacao(chave)).Scan(&existe)
	return existe, err
}

// AtivarConta consome a chave, grava a senha escolhida e marca o e-mail como
// verificado, numa só transação: se algo falhar, a chave continua por usar.
func (c *Client) AtivarConta(ctx context.Context, audit AuditContext, chave, senhaHash string) (ContaAtivada, error) {
	var conta ContaAtivada
	hash := hashChaveAtivacao(chave)
	err := c.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *Auditor) error {
		err := tx.QueryRowContext(ctx, `SELECT conta_tipo, conta_id, email FROM chaves_ativacao WHERE chave_hash = $1 AND `+chaveEmAberto,
			hash).Scan(&conta.Tipo, &conta.ID, &conta.Email)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrChaveAtivacaoInvalida
		}
		if err != nil {
			return err
		}
		// Ordem das travas: conta, credencial, chave (a mesma de quem desativa).
		var consulta string
		args := []any{conta.ID}
		switch conta.Tipo {
		case aggregates.CredContaAdmin:
			consulta = `SELECT COALESCE(email, ''), status = 'ativo' FROM projection_admins WHERE id = $1 FOR SHARE`
		case aggregates.CredContaAcademia:
			// Uma instituição pode ser criada antes de ser ativada.
			consulta = `SELECT COALESCE(email, ''), status <> 'deletado' FROM projection_academias WHERE id = $1 FOR SHARE`
		default:
			consulta = `SELECT COALESCE(email, ''), status = 'ativo' FROM projection_contas_pessoa WHERE id = $1 AND tipo = $2 FOR SHARE`
			args = append(args, conta.Tipo)
		}
		var emailAtual string
		var podeAtivar bool
		if err := tx.QueryRowContext(ctx, consulta, args...).Scan(&emailAtual, &podeAtivar); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrChaveAtivacaoInvalida
			}
			return err
		}
		if !podeAtivar || !strings.EqualFold(strings.TrimSpace(emailAtual), conta.Email) {
			return ErrChaveAtivacaoInvalida
		}
		if _, err := tx.ExecContext(ctx, `SELECT 1 FROM credenciais_conta WHERE conta_tipo = $1 AND conta_id = $2 FOR UPDATE`, conta.Tipo, conta.ID); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE chaves_ativacao SET usada_em = CURRENT_TIMESTAMP WHERE chave_hash = $1 AND `+chaveEmAberto, hash)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return ErrChaveAtivacaoInvalida
		}
		for _, op := range []aggregates.CredencialOp{
			{Tipo: aggregates.CredOpSenha, SenhaHash: senhaHash, Motivo: aggregates.MotivoSenhaResetSenha},
			{Tipo: aggregates.CredOpEmailVerificado},
		} {
			if err := aplicarCredencialOp(ctx, tx, aud, conta.Tipo, conta.ID, op); err != nil {
				return err
			}
		}
		return aud.Registrar(ctx, EntradaAuditoria{
			EntidadeTipo: EntidadeAuditoriaCredenciais, EntidadeID: conta.ID.String(),
			Acao: "ContaAtivada", Depois: map[string]any{"conta_tipo": conta.Tipo},
		})
	})
	if err != nil {
		return ContaAtivada{}, err
	}
	return conta, nil
}

package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"spuri/internal/utils"
)

// ============================================================================
// Auditoria do que fica em CRUD (Parte 2B, entregas 2B-1 e 2B-0)
// ============================================================================
//
// O que vai para CRUD deixa de passar pelo ledger. Em troca, TODA alteração
// feita por um handler em CRUD grava, NA MESMA transação, uma linha em
// auditoria_crud (migration 142): quem, quando, o quê, antes e depois, motivo.
// A alteração e a auditoria entram juntas ou saem juntas — nunca uma sem a
// outra.
//
// Uso típico (handler em CRUD):
//
//	err := client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *Auditor) error {
//	    // 1) a alteração na tabela de registro
//	    if _, err := tx.ExecContext(ctx, `UPDATE cursos SET nome=$1 WHERE id=$2`, novo, id); err != nil {
//	        return err
//	    }
//	    // 2) a auditoria, na MESMA transação
//	    return aud.Registrar(ctx, EntradaAuditoria{
//	        EntidadeTipo: "Curso", EntidadeID: id, AcademiaID: academiaID,
//	        Acao: "CursoDadosAtualizados", Antes: antes, Depois: depois,
//	    })
//	})
//
// REGRAS
//   - fn pode ser executada de novo (retentativa em falha de serialização):
//     não faça nela efeitos fora do banco (e-mail, SMS, arquivo).
//   - Senha: o hash bcrypt fica só na tabela da conta. A auditoria diz quem
//     alterou e quando, SEM o hash; o código de verificação nunca entra. Chaves
//     proibidas em Antes/Depois fazem Registrar falhar (e a transação inteira
//     voltar atrás) — ver ChavesProibidasAuditoria.
//   - Ação administrativa: enquanto o admin estiver no ledger (até a 2B-4),
//     continua usando AcaoAdminRegistrada; depois vira uma ação desta auditoria.
//
// QUEM É QUEM (renomeado na migration 147, Tarefa 138)
//   - conta_id/conta_tipo  = AuditContext.UserID/UserType: a CONTA dona da
//     ação (a academia, mesmo quando um secretário agiu em nome dela).
//   - executor_id/executor_tipo = AuditContext.Ator (AtorAuditoria): quem
//     EXECUTOU de fato. Vazio = a própria conta. É o mesmo "ator" que o ledger
//     grava em metadata.ator_id/ator_tipo.

// ChavesProibidasAuditoria são as chaves que nunca podem aparecer em
// Antes/Depois, em qualquer nível, sem diferenciar maiúsculas de minúsculas.
// A mesma lista existe na migration 142 (auditoria_crud_chave_proibida); um
// teste garante que as duas não divergem.
var ChavesProibidasAuditoria = []string{
	"senha", "senha_hash", "password", "password_hash", "hash_senha",
	"codigo", "codigo_verificacao", "codigo_2fa",
	"token", "segredo", "secret",
}

// ErrAuditoriaChaveProibida é devolvido quando Antes/Depois traz uma chave de
// ChavesProibidasAuditoria.
var ErrAuditoriaChaveProibida = errors.New("auditoria: chave proibida em antes/depois")

// EntradaAuditoria descreve uma alteração a auditar.
type EntradaAuditoria struct {
	EntidadeTipo string // ex.: "Curso" — obrigatório
	EntidadeID   string // id da entidade alterada — obrigatório
	AcademiaID   string // academia dona do dado (vazio = não se aplica)
	// CodigoAcademia (regra 22, opcional) é o código da academia quando quem
	// chama já o sabe. Evita a consulta que o envoltório faria por AcademiaID
	// (e que, numa transação serializável, pode criar um conflito falso quando
	// a academia acabou de ser gravada em outra transação).
	CodigoAcademia string
	Acao           string // ex.: "CursoDadosAtualizados" — obrigatório
	Antes          any    // estado anterior (nil em criação); serializado em JSON
	Depois         any    // estado novo (nil em eliminação); serializado em JSON
	Motivo         string // opcional (ex.: motivo de desativação)
	// Partes (regra 22, opcional) são as pessoas envolvidas além de quem agiu e
	// da própria entidade, por papel (PapelEstudante, PapelEncarregado,
	// PapelProfessor, PapelSecretario). Nunca segredo nem hash.
	Partes map[string]string
}

// Auditor grava auditoria dentro de uma transação já aberta. É criado por
// ComAuditoria; o código de domínio só o recebe.
type Auditor struct {
	tx       *sqlx.Tx
	audit    AuditContext
	executor *AtorAuditoria
}

// NovoAuditor cria um Auditor sobre uma transação existente, para handlers que
// já controlam a própria transação. A transação continua sendo de quem a abriu.
// executor é quem realmente agiu quando a ação é em nome de outra conta (nil =
// a própria conta).
func NovoAuditor(tx *sqlx.Tx, audit AuditContext, executor *AtorAuditoria) *Auditor {
	return &Auditor{tx: tx, audit: audit, executor: executor}
}

// Registrar grava uma linha de auditoria na transação do Auditor. Se falhar, o
// chamador deve devolver o erro para que a transação toda seja desfeita.
func (a *Auditor) Registrar(ctx context.Context, e EntradaAuditoria) error {
	if a == nil || a.tx == nil {
		return errors.New("auditoria: sem transação")
	}
	if strings.TrimSpace(e.EntidadeTipo) == "" || strings.TrimSpace(e.EntidadeID) == "" || strings.TrimSpace(e.Acao) == "" {
		return errors.New("auditoria: entidade_tipo, entidade_id e acao são obrigatórios")
	}

	antes, err := serializarAuditoria(e.Antes)
	if err != nil {
		return fmt.Errorf("auditoria: antes: %w", err)
	}
	depois, err := serializarAuditoria(e.Depois)
	if err != nil {
		return fmt.Errorf("auditoria: depois: %w", err)
	}

	var academia any
	if strings.TrimSpace(e.AcademiaID) != "" {
		academia = e.AcademiaID
	}
	var executorID, executorTipo string
	if a.executor != nil {
		executorID, executorTipo = a.executor.ID, a.executor.Tipo
	}

	// Regra 22: o envoltório entra na mesma linha (e no hash).
	env, err := a.envoltorioDaAuditoria(ctx, e)
	if err != nil {
		return fmt.Errorf("auditoria: envoltório: %w", err)
	}
	envoltorio, err := jsonEnvoltorio(env)
	if err != nil {
		return fmt.Errorf("auditoria: envoltório: %w", err)
	}

	_, err = a.tx.ExecContext(ctx, `
		INSERT INTO auditoria_crud
			(entidade_tipo, entidade_id, academia_id, acao,
			 conta_id, conta_tipo, executor_id, executor_tipo, ip,
			 antes, depois, motivo, envoltorio, sequencia, hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, 0, '')`,
		e.EntidadeTipo, e.EntidadeID, academia, e.Acao,
		a.audit.UserID, a.audit.UserType, executorID, executorTipo, a.audit.IP,
		antes, depois, e.Motivo, envoltorio,
	)
	if err != nil {
		return fmt.Errorf("auditoria: gravar: %w", err)
	}
	return nil
}

// serializarAuditoria converte o valor em JSON e recusa chaves proibidas. nil
// vira NULL no banco.
func serializarAuditoria(valor any) (any, error) {
	if valor == nil {
		return nil, nil
	}
	bruto, err := json.Marshal(valor)
	if err != nil {
		return nil, err
	}
	if string(bruto) == "null" {
		return nil, nil
	}
	var arvore any
	if err := json.Unmarshal(bruto, &arvore); err != nil {
		return nil, err
	}
	if chave := chaveProibida(arvore); chave != "" {
		return nil, fmt.Errorf("%w: %q", ErrAuditoriaChaveProibida, chave)
	}
	return string(bruto), nil
}

func chaveProibida(no any) string {
	switch v := no.(type) {
	case map[string]any:
		for k, filho := range v {
			for _, proibida := range ChavesProibidasAuditoria {
				if strings.EqualFold(k, proibida) {
					return k
				}
			}
			if achou := chaveProibida(filho); achou != "" {
				return achou
			}
		}
	case []any:
		for _, filho := range v {
			if achou := chaveProibida(filho); achou != "" {
				return achou
			}
		}
	}
	return ""
}

// ComAuditoria executa fn dentro de UMA transação serializable. A alteração
// feita por fn e a auditoria registrada por fn entram juntas no commit; se fn
// ou o commit falhar, nada fica (nem a alteração, nem a auditoria).
//
// Falhas de serialização/versão são repetidas, com o mesmo backoff limitado de
// SaveWithAudit; por isso fn tem de ser repetível (sem efeitos fora do banco).
func (c *Client) ComAuditoria(ctx context.Context, audit AuditContext, fn func(tx *sqlx.Tx, aud *Auditor) error) error {
	return c.ComAuditoriaComAtor(ctx, audit, nil, fn)
}

// ComAuditoriaComAtor é ComAuditoria para ações feitas "em nome de" outra
// conta: o ator (quem realmente agiu) vai para executor_id/executor_tipo.
func (c *Client) ComAuditoriaComAtor(ctx context.Context, audit AuditContext, ator *AtorAuditoria, fn func(tx *sqlx.Tx, aud *Auditor) error) error {
	if fn == nil {
		return errors.New("auditoria: fn é obrigatória")
	}
	const maxAttempts = 10
	var err error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		err = c.comAuditoriaUmaVez(ctx, audit, ator, fn)
		if err == nil || !(utils.IsSerializationFailure(err) || utils.IsAggregateVersionConflict(err)) {
			return err
		}
		backoff := time.Duration(15*(attempt+1)) * time.Millisecond
		jitter := time.Duration(rand.Intn(15*(attempt+1)+1)) * time.Millisecond
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff + jitter):
		}
	}
	return err
}

func (c *Client) comAuditoriaUmaVez(ctx context.Context, audit AuditContext, ator *AtorAuditoria, fn func(tx *sqlx.Tx, aud *Auditor) error) error {
	if ator == nil {
		ator = audit.Ator
	}
	tx, err := c.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação: %w", err)
	}
	defer tx.Rollback()

	if err := fn(tx, NovoAuditor(tx, audit, ator)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("erro ao confirmar transação: %w", err)
	}
	// Banco acordado e auditoria nova: oportunidade de verificar as cadeias
	// (no máximo uma vez por intervalo; ver auditoria_verificacao.go).
	notifyAuditoriaWritten()
	return nil
}

// LinhaAuditoria é uma linha lida de auditoria_crud.
type LinhaAuditoria struct {
	AuditID      string          `db:"audit_id" json:"audit_id"`
	EntidadeTipo string          `db:"entidade_tipo" json:"entidade_tipo"`
	EntidadeID   string          `db:"entidade_id" json:"entidade_id"`
	AcademiaID   sql.NullString  `db:"academia_id" json:"-"`
	Acao         string          `db:"acao" json:"acao"`
	ContaID      string          `db:"conta_id" json:"conta_id"`
	ContaTipo    string          `db:"conta_tipo" json:"conta_tipo"`
	ExecutorID   string          `db:"executor_id" json:"executor_id,omitempty"`
	ExecutorTipo string          `db:"executor_tipo" json:"executor_tipo,omitempty"`
	IP           string          `db:"ip" json:"ip,omitempty"`
	Antes        json.RawMessage `db:"antes" json:"antes,omitempty"`
	Depois       json.RawMessage `db:"depois" json:"depois,omitempty"`
	Motivo       string          `db:"motivo" json:"motivo,omitempty"`
	OcorridoEm   time.Time       `db:"ocorrido_em" json:"ocorrido_em"`
	Sequencia    int             `db:"sequencia" json:"sequencia"`
}

// ListarAuditoria devolve a auditoria de uma entidade, da mais recente para a
// mais antiga. limit/offset passam por ValidateLimit/ValidateOffset.
func (c *Client) ListarAuditoria(ctx context.Context, entidadeTipo, entidadeID string, limit, offset int) ([]LinhaAuditoria, error) {
	var linhas []LinhaAuditoria
	err := c.db.SelectContext(ctx, &linhas, `
		SELECT audit_id::text AS audit_id, entidade_tipo, entidade_id, academia_id::text AS academia_id,
		       acao, conta_id, conta_tipo, executor_id, executor_tipo, ip,
		       COALESCE(antes, 'null'::jsonb) AS antes, COALESCE(depois, 'null'::jsonb) AS depois,
		       motivo, ocorrido_em, sequencia
		FROM auditoria_crud
		WHERE entidade_tipo = $1 AND entidade_id = $2
		ORDER BY sequencia DESC
		LIMIT $3 OFFSET $4`,
		entidadeTipo, entidadeID, ValidateLimit(limit), ValidateOffset(offset))
	if err != nil {
		return nil, fmt.Errorf("auditoria: listar: %w", err)
	}
	return linhas, nil
}

// VerificarCadeiaAuditoria confere a sequência, os hashes e o encadeamento da
// auditoria de uma entidade (verificar_cadeia_auditoria_crud, migration 142).
func (c *Client) VerificarCadeiaAuditoria(ctx context.Context, entidadeTipo, entidadeID string) (valida bool, mensagem string, err error) {
	var linha struct {
		IsValid bool   `db:"is_valid"`
		Message string `db:"message"`
	}
	err = c.db.GetContext(ctx, &linha,
		`SELECT is_valid, message FROM verificar_cadeia_auditoria_crud($1, $2)`,
		entidadeTipo, entidadeID)
	if err != nil {
		return false, "", fmt.Errorf("auditoria: verificar cadeia: %w", err)
	}
	return linha.IsValid, linha.Message, nil
}

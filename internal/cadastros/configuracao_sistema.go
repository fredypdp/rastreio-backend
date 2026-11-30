package cadastros

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
)

// Configurações do sistema em CRUD (Tarefa 139, Parte 2B, entrega 2B-1; eram o
// agregado ConfiguracaoSistema, com os eventos ConfiguracaoSistemaDefinida e
// ConfiguracaoSistemaRemovida). A tabela de registro é
// projection_configuracao_sistema (uma linha por chave); o valor cifrado de um
// segredo continua no cofre configuracao_sistema_segredos.
//
// A GRANDE MELHORIA: antes, o cofre e o evento eram gravados em passos
// separados, com uma restauração "no braço" se o segundo falhasse. Agora o
// valor (ou o cifrado do cofre), a linha da configuração e a auditoria entram
// na MESMA transação: ou tudo, ou nada.
//
// O valor de um segredo NUNCA entra na auditoria: o antes/depois só diz que é
// segredo (e_segredo) e se tem valor definido.

const EntidadeConfiguracaoSistema = "ConfiguracaoSistema"

// ErrConfiguracaoSemValor: tentativa de remover o que não está gravado.
var ErrConfiguracaoSemValor = fmt.Errorf("não há valor gravado no banco para esta configuração")

// ConfiguracaoSistemaRepo grava as configurações do sistema, com auditoria na
// mesma transação.
type ConfiguracaoSistemaRepo struct{ client *db.Client }

func NovoConfiguracaoSistemaRepo(client *db.Client) *ConfiguracaoSistemaRepo {
	return &ConfiguracaoSistemaRepo{client: client}
}

// estadoConfiguracao é o que a auditoria registra: o valor só aparece quando a
// configuração NÃO é segredo.
type estadoConfiguracao struct {
	definida bool
	valor    *string
	segredo  bool
	version  int
}

func (e estadoConfiguracao) snapshot() map[string]any {
	m := map[string]any{"definida": e.definida, "e_segredo": e.segredo, "version": e.version}
	if !e.segredo && e.valor != nil {
		m["valor"] = *e.valor
	}
	return m
}

func carregarEstadoConfiguracaoTx(ctx context.Context, tx *sqlx.Tx, chave string) (*estadoConfiguracao, error) {
	var (
		e     estadoConfiguracao
		valor sql.NullString
	)
	err := tx.QueryRowxContext(ctx, `
		SELECT definida, valor, segredo, version
		FROM projection_configuracao_sistema WHERE chave = $1 FOR UPDATE`, chave).Scan(&e.definida, &valor, &e.segredo, &e.version)
	if isNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("carregar configuração do sistema: %w", err)
	}
	if valor.Valid {
		e.valor = &valor.String
	}
	return &e, nil
}

// Definir grava o valor da chave e audita ("ConfiguracaoSistemaDefinida").
//   - Configuração comum: valor é o texto já validado (obrigatório) e cifrado
//     deve vir vazio.
//   - Segredo: valor deve vir vazio e cifrado traz o texto já cifrado, que vai
//     para o cofre NA MESMA transação.
func (r *ConfiguracaoSistemaRepo) Definir(ctx context.Context, audit db.AuditContext, chave, tipo string, segredo bool,
	valor, cifrado string, definidoPor uuid.UUID) error {
	chave = strings.TrimSpace(chave)
	switch {
	case chave == "":
		return regra("chave é obrigatória")
	case definidoPor == uuid.Nil:
		return regra("definido_por é obrigatório")
	case segredo && valor != "":
		return regra("o valor de um segredo não pode entrar na tabela de configuração")
	case segredo && cifrado == "":
		return regra("o valor cifrado do segredo é obrigatório")
	case !segredo && cifrado != "":
		return regra("só segredo usa o cofre")
	case !segredo && valor == "":
		return regra("valor é obrigatório")
	}
	return r.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		anterior, err := carregarEstadoConfiguracaoTx(ctx, tx, chave)
		if err != nil {
			return err
		}
		var antes map[string]any
		if anterior != nil {
			antes = anterior.snapshot()
		}
		var valorGravado any
		if !segredo {
			valorGravado = valor
		}
		var version int
		if err := tx.QueryRowxContext(ctx, `
			INSERT INTO projection_configuracao_sistema
				(chave, tipo, segredo, definida, valor, atualizado_por, atualizado_em, version)
			VALUES ($1, $2, $3, true, $4, $5, CURRENT_TIMESTAMP, 1)
			ON CONFLICT (chave) DO UPDATE SET
				tipo = EXCLUDED.tipo, segredo = EXCLUDED.segredo, definida = true,
				valor = EXCLUDED.valor, atualizado_por = EXCLUDED.atualizado_por,
				atualizado_em = CURRENT_TIMESTAMP,
				version = projection_configuracao_sistema.version + 1
			RETURNING version`,
			chave, tipo, segredo, valorGravado, definidoPor).Scan(&version); err != nil {
			return fmt.Errorf("gravar configuração do sistema: %w", err)
		}
		if segredo {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO configuracao_sistema_segredos (chave, cifrado, atualizado_em) VALUES ($1, $2, CURRENT_TIMESTAMP)
				ON CONFLICT (chave) DO UPDATE SET cifrado = EXCLUDED.cifrado, atualizado_em = CURRENT_TIMESTAMP`,
				chave, cifrado); err != nil {
				return fmt.Errorf("gravar o segredo no cofre: %w", err)
			}
		}
		depois := estadoConfiguracao{definida: true, segredo: segredo, version: version}
		if !segredo {
			depois.valor = &valor
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeConfiguracaoSistema, EntidadeID: chave,
			Acao: "ConfiguracaoSistemaDefinida", Antes: antes, Depois: depois.snapshot(),
		})
	})
}

// Remover tira o valor do banco (a chave volta a ser lida do ambiente) e
// audita ("ConfiguracaoSistemaRemovida"). A linha fica com definida = false
// para guardar quem e quando; o segredo sai do cofre na mesma transação.
func (r *ConfiguracaoSistemaRepo) Remover(ctx context.Context, audit db.AuditContext, chave string, removidoPor uuid.UUID) error {
	chave = strings.TrimSpace(chave)
	if chave == "" {
		return regra("chave é obrigatória")
	}
	if removidoPor == uuid.Nil {
		return regra("removido_por é obrigatório")
	}
	return r.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		anterior, err := carregarEstadoConfiguracaoTx(ctx, tx, chave)
		if err != nil {
			return err
		}
		if anterior == nil || !anterior.definida {
			return ErrConfiguracaoSemValor
		}
		var version int
		if err := tx.QueryRowxContext(ctx, `
			UPDATE projection_configuracao_sistema
			SET definida = false, valor = NULL, atualizado_por = $2, atualizado_em = CURRENT_TIMESTAMP, version = version + 1
			WHERE chave = $1 RETURNING version`, chave, removidoPor).Scan(&version); err != nil {
			return fmt.Errorf("remover configuração do sistema: %w", err)
		}
		if anterior.segredo {
			if _, err := tx.ExecContext(ctx, `DELETE FROM configuracao_sistema_segredos WHERE chave = $1`, chave); err != nil {
				return fmt.Errorf("limpar o segredo do cofre: %w", err)
			}
		}
		depois := estadoConfiguracao{definida: false, segredo: anterior.segredo, version: version}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeConfiguracaoSistema, EntidadeID: chave,
			Acao: "ConfiguracaoSistemaRemovida", Antes: anterior.snapshot(), Depois: depois.snapshot(),
		})
	})
}

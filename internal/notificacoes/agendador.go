package notificacoes

// Executor de tarefas agendadas (Parte 21, reaproveitado na Parte 27). A
// reivindicação, o trabalho e a conclusão vão na MESMA transação: a tarefa corre
// uma única vez, mesmo com várias instâncias ou reinício a meio. O trabalho só
// pode mexer no banco (enviar é com a fila).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"
	"spuri/internal/db"
)

// Executor corre uma tarefa dentro da transação que a reivindicou.
type Executor func(ctx context.Context, tx *sqlx.Tx, chave string, parametros json.RawMessage) error

var executores = map[string]Executor{TipoTarefaResumo: executarResumo, cotasms.TipoTarefaAviso: executarAvisoCota}

// RegistrarExecutor liga um tipo de tarefa ao seu trabalho (chamar no arranque).
func RegistrarExecutor(tipo string, e Executor) { executores[tipo] = e }

const maxTentativasTarefa = 5

// Agendar cria a tarefa; repetir a mesma chave não cria outra.
func Agendar(ctx context.Context, ext sqlx.ExtContext, chave, tipo string, parametros any, quando time.Time) error {
	b, err := json.Marshal(parametros)
	if err != nil {
		return err
	}
	_, err = ext.ExecContext(ctx, `INSERT INTO notificacoes_tarefas (chave, tipo, parametros, executar_em)
		VALUES ($1, $2, $3::jsonb, $4) ON CONFLICT (chave) DO NOTHING`, chave, tipo, string(b), quando)
	return err
}

// ExecutarTarefasDevidas corre as tarefas vencidas e devolve quantas concluiu.
func (s *Servico) ExecutarTarefasDevidas(ctx context.Context) (int, error) {
	feitas := 0
	for ctx.Err() == nil {
		chave, err := s.executarUma(ctx)
		if chave == "" {
			if errors.Is(err, sql.ErrNoRows) {
				return feitas, nil
			}
			return feitas, err
		}
		if err != nil {
			if _, e2 := s.dbx().ExecContext(ctx, `UPDATE notificacoes_tarefas
				SET tentativas = tentativas + 1, ultimo_erro = $2, executar_em = now() + INTERVAL '5 minutes',
				    estado = CASE WHEN tentativas + 1 >= $3 THEN 'falhou' ELSE 'pendente' END
				WHERE chave = $1 AND estado = 'pendente'`, chave, err.Error(), maxTentativasTarefa); e2 != nil {
				return feitas, e2
			}
			continue
		}
		feitas++
	}
	return feitas, ctx.Err()
}

func (s *Servico) executarUma(ctx context.Context) (string, error) {
	tx, err := s.dbx().BeginTxx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	var chave, tipo string
	var parametros []byte
	if err := tx.QueryRowContext(ctx, `SELECT chave, tipo, parametros FROM notificacoes_tarefas
		WHERE estado = 'pendente' AND executar_em <= now() ORDER BY executar_em FOR UPDATE SKIP LOCKED LIMIT 1`).
		Scan(&chave, &tipo, &parametros); err != nil {
		return "", err
	}
	exec, ok := executores[tipo]
	if tipo == db.TipoTarefaFacto {
		exec, ok = s.executarFacto, true
	}
	if !ok {
		return chave, fmt.Errorf("tipo de tarefa sem executor: %s", tipo)
	}
	if err := exec(ctx, tx, chave, parametros); err != nil {
		return chave, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE notificacoes_tarefas SET estado = 'concluida', concluida_em = now() WHERE chave = $1`, chave); err != nil {
		return chave, err
	}
	return chave, tx.Commit()
}

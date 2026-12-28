package db

// Caixa de saída das notificações (Plano 1, Partes 24 e 25): o evento e a
// tarefa que o anuncia são gravados na MESMA transação. Uma queda não perde o
// aviso e a reconstrução das projeções não o repete (não passa por AppendTx).

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

// TipoTarefaFacto é a tarefa em notificacoes_tarefas criada por cada facto.
const TipoTarefaFacto = "facto"

var factosNotificaveis map[string]time.Duration

// RegistrarFactosNotificaveis diz que tipos de evento geram tarefa e com que
// atraso (o necessário para as projeções de que o aviso depende). Chamado num
// init() do núcleo de notificações.
func RegistrarFactosNotificaveis(tipos map[string]time.Duration) { factosNotificaveis = tipos }

func agendarFactoTx(ctx context.Context, tx *sqlx.Tx, event *Event) error {
	atraso, ok := factosNotificaveis[event.EventType]
	if !ok {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO notificacoes_tarefas (chave, tipo, parametros, executar_em)
		VALUES ($1, $2, jsonb_build_object('evento_id', $3::text), now() + make_interval(secs => $4))
		ON CONFLICT (chave) DO NOTHING`,
		TipoTarefaFacto+":"+event.EventID.String(), TipoTarefaFacto, event.EventID.String(), atraso.Seconds())
	return err
}

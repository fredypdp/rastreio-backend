package notificacoes

// Parte 27 — SMS automático escrito pelo FPP e pago pelo Spuri. Não gasta cota
// de academia nem depende de módulo; tem teto diário próprio. O saldo do Spuri
// no provedor é exigido no envio, como em todo SMS (Parte 23).

import (
	"context"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"

	"spuri/internal/sysconfig"
)

const (
	// ChaveTetoSpuriAutomatico é a configuração do sistema (Parte 3) do teto.
	ChaveTetoSpuriAutomatico = "SMS_SPURI_AUTOMATICO_TETO_DIARIO"
	TetoSpuriAutomatico      = 500
)

func tetoSpuri() int {
	v, _ := sysconfig.Valor(ChaveTetoSpuriAutomatico)
	if n, err := strconv.Atoi(v); err == nil && n >= 0 {
		return n
	}
	return TetoSpuriAutomatico
}

// EnfileirarSpuri grava na fila os SMS de uma ocorrência de regra do Spuri e
// devolve as chaves. Tudo ou nada: acima do teto diário nada entra.
func EnfileirarSpuri(ctx context.Context, tx *sqlx.Tx, ocorrencia string, destinos []MensagemCampanha) ([]string, error) {
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('sms-spuri-automatico', 0))`); err != nil {
		return nil, err
	}
	hoje := time.Now().In(fusoLuanda)
	inicio := time.Date(hoje.Year(), hoje.Month(), hoje.Day(), 0, 0, 0, 0, fusoLuanda)
	var usados int
	if err := tx.GetContext(ctx, &usados, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
		WHERE evento = $1 AND canal = 'sms' AND status IN ('pendente','enviando','enviada') AND created_at >= $2`,
		int(EvMensagemSpuri), inicio); err != nil {
		return nil, err
	}
	if usados+len(destinos) > tetoSpuri() {
		return nil, ErrTetoDiario
	}
	chaves := make([]string, 0, len(destinos))
	for _, d := range destinos {
		m := Mensagem{Evento: EvMensagemSpuri, Canal: CanalSMS, Destinatario: d.Destinatario, Texto: d.Texto,
			UsuarioID: d.UsuarioID, UsuarioTipo: d.UsuarioTipo, Pagador: PagadorSpuri, Ocorrencia: ocorrencia + "|" + d.Texto}
		if err := enfileirar(ctx, tx, m); err != nil {
			return nil, err
		}
		chaves = append(chaves, Chave(m.Evento, m.Canal, m.Destinatario, m.Ocorrencia))
	}
	return chaves, nil
}

// EnfileirarNaTx grava uma mensagem na fila dentro da transação de quem chama
// (é o que um executor de tarefas pode fazer).
func EnfileirarNaTx(ctx context.Context, tx *sqlx.Tx, m Mensagem) error {
	return enfileirar(ctx, tx, m)
}

package notificacoes

// Parte 26 — SMS manual da academia (individual e coletivo). Quem escolhe os
// destinatários é o handler; aqui fica o que não pode falhar: teto diário, cota,
// fila e nunca enviar duas vezes, tudo ou nada na mesma transação.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ErrTetoDiario: o envio passaria o teto diário de SMS da academia.
var ErrTetoDiario = errors.New("o envio ultrapassa o limite diário de SMS da instituição")

// MensagemCampanha é um SMS já resolvido: telefone nacional e texto final.
type MensagemCampanha struct {
	Destinatario, Texto, UsuarioTipo string
	UsuarioID                        uuid.UUID
}

// UsoDiario devolve o teto de SMS por dia e quantos a academia já usou hoje.
func UsoDiario(ctx context.Context, q sqlx.QueryerContext, codigoAcademia string) (teto, usados int, err error) {
	teto = TetoDiarioPadrao
	var tetos []int
	if err = sqlx.SelectContext(ctx, q, &tetos, `SELECT l.teto_diario FROM notificacoes_limites_academia l
		JOIN projection_academias a ON a.id = l.academia_id WHERE a.codigo_academia = $1`, codigoAcademia); err != nil {
		return 0, 0, err
	}
	if len(tetos) == 1 {
		teto = tetos[0]
	}
	hoje := time.Now().In(fusoLuanda)
	inicio := time.Date(hoje.Year(), hoje.Month(), hoje.Day(), 0, 0, 0, 0, fusoLuanda)
	err = sqlx.GetContext(ctx, q, &usados, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
		WHERE codigo_academia = $1 AND pagador = 'academia' AND canal = 'sms' AND evento IS NOT NULL
		  AND status IN ('pendente','enviando','enviada') AND created_at >= $2`, codigoAcademia, inicio)
	return teto, usados, err
}

func mensagemDaCampanha(codigoAcademia, envioID string, c MensagemCampanha) Mensagem {
	h := sha256.Sum256([]byte(c.Texto))
	return Mensagem{Evento: EvComunicado, Canal: CanalSMS, Destinatario: c.Destinatario, Texto: c.Texto,
		UsuarioID: c.UsuarioID, UsuarioTipo: c.UsuarioTipo, CodigoAcademia: codigoAcademia, Pagador: PagadorAcademia,
		Ocorrencia: "campanha|" + envioID + "|" + hex.EncodeToString(h[:])}
}

// ChavesDaCampanha devolve as chaves das mensagens de um envio, para seguir o
// estado delas depois.
func ChavesDaCampanha(codigoAcademia, envioID string, mensagens []MensagemCampanha) []string {
	chaves := make([]string, len(mensagens))
	for i, c := range mensagens {
		m := mensagemDaCampanha(codigoAcademia, envioID, c)
		chaves[i] = Chave(m.Evento, m.Canal, m.Destinatario, m.Ocorrencia)
	}
	return chaves
}

// EnfileirarCampanha grava na fila os SMS de um envio, descontando a cota. Tudo
// ou nada: sem cota ou acima do teto, nada entra. Repetir o mesmo envioID não
// envia nem desconta outra vez. Depois do commit, chame Acordar.
func EnfileirarCampanha(ctx context.Context, tx *sqlx.Tx, codigoAcademia, envioID string, mensagens []MensagemCampanha) (int, error) {
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "sms-academia|"+codigoAcademia); err != nil {
		return 0, err
	}
	novas, chaves := []Mensagem{}, []string{}
	for _, c := range mensagens {
		m := mensagemDaCampanha(codigoAcademia, envioID, c)
		chave := Chave(m.Evento, m.Canal, m.Destinatario, m.Ocorrencia)
		var repetida bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM projection_mensagens_comunicacao WHERE chave_idempotencia = $1)`, chave).Scan(&repetida); err != nil {
			return 0, err
		}
		if !repetida {
			novas, chaves = append(novas, m), append(chaves, chave)
		}
	}
	if len(novas) == 0 {
		return 0, nil
	}
	teto, usados, err := UsoDiario(ctx, tx, codigoAcademia)
	if err != nil {
		return 0, err
	}
	if usados+len(novas) > teto {
		return 0, ErrTetoDiario
	}
	for i, m := range novas {
		if Cota == nil {
			return 0, ErrSemCotaSMS
		}
		ok, err := Cota.Consumir(ctx, tx, codigoAcademia, chaves[i])
		if err != nil {
			return 0, err
		}
		if !ok {
			return 0, ErrSemCotaSMS
		}
		if err := enfileirar(ctx, tx, m); err != nil {
			return 0, err
		}
	}
	return len(novas), nil
}

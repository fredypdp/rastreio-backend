// Package cotasms guarda a cota de SMS (Plano 1, Parte 23): quantas mensagens
// cada academia, e o próprio Spuri, ainda podem enviar. Só mexe no banco; os
// avisos de cota baixa ou esgotada ficam como tarefa que o núcleo de
// notificações executa, na mesma transação do consumo.
package cotasms

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// DonoSpuri é a cota do próprio Spuri.
const DonoSpuri = "spuri"

// TipoTarefaAviso é a tarefa agendada do aviso de cota (evento 14).
const TipoTarefaAviso = "cota_sms"

const (
	MovCredito   = "credito"
	MovConsumo   = "consumo"
	MovDevolucao = "devolucao"
	MovExcedente = "excedente"
)

// Cota é o estado de um dono. Existe=false: nunca comprou pacote.
type Cota struct {
	Saldo  int64 `json:"saldo" db:"saldo"`
	Base   int64 `json:"total_do_ciclo" db:"base_alerta"`
	Existe bool  `json:"comprou" db:"-"`
}

// Movimento é uma linha do extrato.
type Movimento struct {
	ID         uuid.UUID `json:"id" db:"id"`
	Tipo       string    `json:"tipo" db:"tipo"`
	Quantidade int       `json:"quantidade" db:"quantidade"`
	SaldoApos  int64     `json:"saldo_apos" db:"saldo_apos"`
	Pacote     *string   `json:"pacote,omitempty" db:"pacote"`
	Valor      *float64  `json:"valor,omitempty" db:"valor"`
	Motivo     *string   `json:"motivo,omitempty" db:"motivo"`
	CriadoEm   time.Time `json:"criado_em" db:"criado_em"`
}

// Aviso são os parâmetros da tarefa do evento 14.
type Aviso struct {
	Dono   string `json:"dono"`
	Saldo  int64  `json:"saldo"`
	Zerada bool   `json:"zerada"`
}

// Saldo lê a cota.
func Saldo(ctx context.Context, q sqlx.QueryerContext, dono string) (Cota, error) {
	var c Cota
	err := sqlx.GetContext(ctx, q, &c, `SELECT saldo, base_alerta FROM sms_cotas WHERE dono = $1`, dono)
	if errors.Is(err, sql.ErrNoRows) {
		return Cota{}, nil
	}
	c.Existe = err == nil
	return c, err
}

// Extrato devolve os movimentos, do mais recente ao mais antigo.
func Extrato(ctx context.Context, q sqlx.QueryerContext, dono string, limit, offset int) ([]Movimento, int, error) {
	var total int
	if err := sqlx.GetContext(ctx, q, &total, `SELECT COUNT(*) FROM sms_cota_movimentos WHERE dono = $1`, dono); err != nil {
		return nil, 0, err
	}
	out := []Movimento{}
	err := sqlx.SelectContext(ctx, q, &out, `SELECT id, tipo, quantidade, saldo_apos, pacote, valor::float8 AS valor, motivo, criado_em
		FROM sms_cota_movimentos WHERE dono = $1 ORDER BY criado_em DESC, id LIMIT $2 OFFSET $3`, dono, limit, offset)
	return out, total, err
}

type linha struct {
	Saldo int64 `db:"saldo"`
	Base  int64 `db:"base_alerta"`
	Baixo bool  `db:"alerta_baixo"`
	Zero  bool  `db:"alerta_zero"`
}

// travar cria a linha se faltar e devolve-a travada até ao fim da transação.
func travar(ctx context.Context, tx *sqlx.Tx, dono string) (linha, error) {
	var l linha
	if _, err := tx.ExecContext(ctx, `INSERT INTO sms_cotas (dono) VALUES ($1) ON CONFLICT (dono) DO NOTHING`, dono); err != nil {
		return l, err
	}
	err := tx.GetContext(ctx, &l, `SELECT saldo, base_alerta, alerta_baixo, alerta_zero FROM sms_cotas WHERE dono = $1 FOR UPDATE`, dono)
	return l, err
}

func movimentar(ctx context.Context, tx *sqlx.Tx, dono, tipo string, n int, saldo int64, ref string) (uuid.UUID, error) {
	id := uuid.New()
	_, err := tx.ExecContext(ctx, `INSERT INTO sms_cota_movimentos (id, dono, tipo, quantidade, saldo_apos, referencia)
		VALUES ($1,$2,$3,$4,$5,$6)`, id, dono, tipo, n, saldo, ref)
	return id, err
}

// gravar atualiza o saldo depois de um consumo e, ao cruzar os 10% ou o zero,
// cria a tarefa do aviso (uma vez por cruzamento).
func gravar(ctx context.Context, tx *sqlx.Tx, dono string, l linha, novo int64, movimento uuid.UUID) error {
	aviso := Aviso{Dono: dono, Saldo: novo}
	avisar := false
	switch {
	case novo == 0 && !l.Zero:
		l.Zero, l.Baixo, aviso.Zerada, avisar = true, true, true, true
	case novo > 0 && novo*10 <= l.Base && !l.Baixo:
		l.Baixo, avisar = true, true
	}
	if _, err := tx.ExecContext(ctx, `UPDATE sms_cotas SET saldo = $2, alerta_baixo = $3, alerta_zero = $4, atualizado_em = now()
		WHERE dono = $1`, dono, novo, l.Baixo, l.Zero); err != nil {
		return err
	}
	if !avisar {
		return nil
	}
	params, err := json.Marshal(aviso)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO notificacoes_tarefas (chave, tipo, parametros, executar_em)
		VALUES ($1, $2, $3::jsonb, now()) ON CONFLICT (chave) DO NOTHING`,
		"cota_sms:"+movimento.String(), TipoTarefaAviso, string(params))
	return err
}

// Consumir retira n da cota. Devolve false, sem mexer, se o saldo não chega.
func Consumir(ctx context.Context, tx *sqlx.Tx, dono string, n int, ref string) (bool, error) {
	if n <= 0 {
		return true, nil
	}
	l, err := travar(ctx, tx, dono)
	if err != nil || l.Saldo < int64(n) {
		return false, err
	}
	novo := l.Saldo - int64(n)
	id, err := movimentar(ctx, tx, dono, MovConsumo, n, novo, ref)
	if err != nil {
		return false, err
	}
	return true, gravar(ctx, tx, dono, l, novo, id)
}

// ConsumirSemBloqueio regista um SMS que JÁ saiu e não podia ser recusado
// (segurança e credenciais do Spuri): retira o que houver e anota o resto como
// excedente.
func ConsumirSemBloqueio(ctx context.Context, tx *sqlx.Tx, dono string, n int, ref string) error {
	if n <= 0 {
		return nil
	}
	l, err := travar(ctx, tx, dono)
	if err != nil {
		return err
	}
	do := int(min(l.Saldo, int64(n)))
	novo := l.Saldo - int64(do)
	var id uuid.UUID
	if do > 0 {
		if id, err = movimentar(ctx, tx, dono, MovConsumo, do, novo, ref); err != nil {
			return err
		}
	}
	if resto := n - do; resto > 0 {
		if _, err = movimentar(ctx, tx, dono, MovExcedente, resto, novo, ref); err != nil {
			return err
		}
	}
	if do == 0 {
		return nil
	}
	return gravar(ctx, tx, dono, l, novo, id)
}

// Devolver repõe a cota de uma mensagem que não saiu (uma vez por mensagem).
// Só devolve o que essa mensagem consumiu.
func Devolver(ctx context.Context, tx *sqlx.Tx, dono, ref string) error {
	var n int
	if err := tx.GetContext(ctx, &n, `SELECT COALESCE(SUM(quantidade), 0) FROM sms_cota_movimentos
		WHERE dono = $1 AND referencia = $2 AND tipo = 'consumo'`, dono, ref); err != nil || n == 0 {
		return err
	}
	l, err := travar(ctx, tx, dono)
	if err != nil {
		return err
	}
	var feito bool
	if err = tx.GetContext(ctx, &feito, `SELECT EXISTS(SELECT 1 FROM sms_cota_movimentos WHERE referencia = $1 AND tipo = 'devolucao')`, ref); err != nil || feito {
		return err
	}
	novo := l.Saldo + int64(n)
	if _, err = movimentar(ctx, tx, dono, MovDevolucao, n, novo, ref); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE sms_cotas SET saldo = $2::bigint, alerta_zero = FALSE, alerta_baixo = alerta_baixo AND $2::bigint * 10 <= base_alerta,
		atualizado_em = now() WHERE dono = $1`, dono, novo)
	return err
}

// Credito é a entrada de um pacote pago.
type Credito struct {
	Dono       string
	Quantidade int
	Referencia string // id da cobrança ou do registo do Spuri
	Pacote     string
	Valor      float64
	Motivo     string
	CriadoPor  string
}

// Creditar soma o pacote à cota. Devolve false se a referência já tinha
// creditado.
func Creditar(ctx context.Context, tx *sqlx.Tx, c Credito) (bool, error) {
	if c.Dono == "" || c.Quantidade <= 0 || c.Referencia == "" {
		return false, errors.New("cotasms: crédito incompleto")
	}
	l, err := travar(ctx, tx, c.Dono)
	if err != nil {
		return false, err
	}
	var feito bool
	if err = tx.GetContext(ctx, &feito, `SELECT EXISTS(SELECT 1 FROM sms_cota_movimentos WHERE referencia = $1 AND tipo = 'credito')`, c.Referencia); err != nil || feito {
		return false, err
	}
	novo := l.Saldo + int64(c.Quantidade)
	base := l.Base + int64(c.Quantidade)
	if l.Saldo == 0 {
		base = int64(c.Quantidade)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO sms_cota_movimentos (id, dono, tipo, quantidade, saldo_apos, referencia, pacote, valor, motivo, criado_por)
		VALUES ($1,$2,'credito',$3,$4,$5,NULLIF($6,''),NULLIF($7::numeric,0),NULLIF($8,''),NULLIF($9,''))`,
		uuid.New(), c.Dono, c.Quantidade, novo, c.Referencia, c.Pacote, c.Valor, c.Motivo, c.CriadoPor); err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE sms_cotas SET saldo = $2, base_alerta = $3, alerta_baixo = FALSE, alerta_zero = FALSE, atualizado_em = now()
		WHERE dono = $1`, c.Dono, novo, base)
	return err == nil, err
}

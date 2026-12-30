package cotasms

// Saldo de SMS no provedor (Parte 23). A conta no provedor é uma só:
//
//	no provedor = última leitura − enviados depois dela − envios em curso
//	do Spuri    = no provedor − SMS das academias ainda por usar
//
// Toda a mensagem reserva uma unidade antes de sair, sob trava de linha: dois
// envios ao mesmo tempo não gastam o mesmo saldo. Sem leitura não se envia.

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ResumoProvedor é o que o FPP vê (e o que decide um envio).
type ResumoProvedor struct {
	TemLeitura    bool       `json:"tem_leitura"`
	SaldoProvedor int64      `json:"saldo_provedor"`
	Reservado     int64      `json:"reservado_academias"`
	Disponivel    int64      `json:"disponivel_spuri"`
	Postpaid      bool       `json:"postpaid"`
	LidoEm        *time.Time `json:"lido_em,omitempty"`
}

type estadoProvedor struct {
	Disponivel      *int64     `db:"disponivel"`
	Postpaid        bool       `db:"postpaid"`
	LidoEm          *time.Time `db:"lido_em"`
	TotalEnviados   int64      `db:"total_enviados"`
	Marca           int64      `db:"marca_leitura"`
	Base            int64      `db:"base_alerta"`
	AlertaBaixo     bool       `db:"alerta_baixo"`
	AlertaZero      bool       `db:"alerta_zero"`
	AlertaCobertura bool       `db:"alerta_cobertura"`
	AlertaPostpaid  bool       `db:"alerta_postpaid"`
}

const colunasProvedor = `disponivel, postpaid, lido_em, total_enviados, marca_leitura, base_alerta,
	alerta_baixo, alerta_zero, alerta_cobertura, alerta_postpaid`

func travarProvedor(ctx context.Context, tx *sqlx.Tx) (estadoProvedor, error) {
	var e estadoProvedor
	if _, err := tx.ExecContext(ctx, `INSERT INTO sms_saldo_provedor (id) VALUES (1) ON CONFLICT (id) DO NOTHING`); err != nil {
		return e, err
	}
	err := tx.GetContext(ctx, &e, `SELECT `+colunasProvedor+` FROM sms_saldo_provedor WHERE id = 1 FOR UPDATE`)
	return e, err
}

// resumir calcula o resumo a partir do estado já lido.
func resumir(ctx context.Context, q sqlx.QueryerContext, e estadoProvedor) (ResumoProvedor, error) {
	r := ResumoProvedor{Postpaid: e.Postpaid, LidoEm: e.LidoEm}
	// Por usar: o saldo comprado pelas academias mais o que já foi descontado
	// delas e ainda espera na fila.
	if err := sqlx.GetContext(ctx, q, &r.Reservado, `SELECT
		COALESCE((SELECT SUM(saldo) FROM sms_cotas WHERE dono <> $1), 0) +
		(SELECT COUNT(*) FROM projection_mensagens_comunicacao WHERE canal = 'sms' AND pagador = 'academia' AND status = 'pendente')`,
		DonoSpuri); err != nil {
		return r, err
	}
	if e.Disponivel == nil {
		return r, nil
	}
	var emCurso int64
	if err := sqlx.GetContext(ctx, q, &emCurso, `SELECT COUNT(*) FROM sms_reservas`); err != nil {
		return r, err
	}
	r.TemLeitura = true
	r.SaldoProvedor = max(0, *e.Disponivel-(e.TotalEnviados-e.Marca)-emCurso)
	r.Disponivel = r.SaldoProvedor - r.Reservado
	return r, nil
}

// Resumo lê o saldo sem travar.
func Resumo(ctx context.Context, q sqlx.QueryerContext) (ResumoProvedor, []json.RawMessage, error) {
	var linha struct {
		estadoProvedor
		Carregamentos []byte `db:"carregamentos"`
	}
	carregamentos := []json.RawMessage{}
	if err := sqlx.GetContext(ctx, q, &linha, `SELECT `+colunasProvedor+`, carregamentos FROM sms_saldo_provedor WHERE id = 1`); err != nil {
		return ResumoProvedor{}, carregamentos, err
	}
	if len(linha.Carregamentos) > 0 {
		if err := json.Unmarshal(linha.Carregamentos, &carregamentos); err != nil {
			return ResumoProvedor{}, carregamentos, err
		}
	}
	r, err := resumir(ctx, q, linha.estadoProvedor)
	return r, carregamentos, err
}

// MarcaDeEnvios é o contador a anotar ANTES de consultar o provedor.
func MarcaDeEnvios(ctx context.Context, q sqlx.QueryerContext) (int64, error) {
	var n int64
	err := sqlx.GetContext(ctx, q, &n, `SELECT total_enviados FROM sms_saldo_provedor WHERE id = 1`)
	return n, err
}

// GuardarLeitura grava o que o provedor respondeu. iniciada é o instante do
// pedido: uma resposta mais antiga do que a guardada é ignorada. Um saldo acima
// do esperado é um carregamento: a base dos 10% recomeça.
func GuardarLeitura(ctx context.Context, tx *sqlx.Tx, marca int64, iniciada time.Time, disponivel int64, postpaid bool) error {
	e, err := travarProvedor(ctx, tx)
	if err != nil || (e.LidoEm != nil && e.LidoEm.After(iniciada)) {
		return err
	}
	carregou := e.Disponivel == nil || disponivel > *e.Disponivel-(marca-e.Marca)
	// Reservas antigas são de um processo que caiu: a leitura já as reflete.
	if _, err = tx.ExecContext(ctx, `DELETE FROM sms_reservas WHERE criada_em < now() - INTERVAL '5 minutes'`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE sms_saldo_provedor SET disponivel = $1, postpaid = $2, lido_em = $3, marca_leitura = $4,
		alerta_postpaid = alerta_postpaid AND $2 WHERE id = 1`, max(0, disponivel), postpaid, iniciada, marca); err != nil {
		return err
	}
	if e, err = travarProvedor(ctx, tx); err != nil {
		return err
	}
	if carregou {
		r, err := resumir(ctx, tx, e)
		if err != nil {
			return err
		}
		e.Base = max(0, r.Disponivel)
		// Um carregamento que não repõe o disponível do Spuri não repete o aviso.
		if e.Base > 0 {
			e.AlertaBaixo, e.AlertaZero = false, false
		}
		if _, err = tx.ExecContext(ctx, `UPDATE sms_saldo_provedor SET base_alerta = $1, alerta_baixo = $2, alerta_zero = $3 WHERE id = 1`,
			e.Base, e.AlertaBaixo, e.AlertaZero); err != nil {
			return err
		}
	}
	return avaliarAlertas(ctx, tx, e)
}

// GuardarCarregamentos guarda o histórico tal como o provedor o devolve (a forma
// dos itens não está confirmada).
func GuardarCarregamentos(ctx context.Context, q sqlx.ExecerContext, itens []json.RawMessage) error {
	if itens == nil {
		itens = []json.RawMessage{}
	}
	b, err := json.Marshal(itens)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `UPDATE sms_saldo_provedor SET carregamentos = $1::jsonb WHERE id = 1`, string(b))
	return err
}

// AvaliarAlertas confere os avisos ao FPP depois de uma mudança fora do envio
// (por exemplo, uma academia comprou um pacote).
func AvaliarAlertas(ctx context.Context, tx *sqlx.Tx) error {
	e, err := travarProvedor(ctx, tx)
	if err != nil {
		return err
	}
	return avaliarAlertas(ctx, tx, e)
}

func avaliarAlertas(ctx context.Context, tx *sqlx.Tx, e estadoProvedor) error {
	r, err := resumir(ctx, tx, e)
	if err != nil || !r.TemLeitura {
		return err
	}
	var avisos []Aviso
	disponivel := max(0, r.Disponivel)
	if e.Postpaid {
		if !e.AlertaPostpaid {
			e.AlertaPostpaid = true
			avisos = append(avisos, Aviso{Dono: DonoSpuri, Postpaid: true})
		}
	} else {
		switch {
		case disponivel == 0 && !e.AlertaZero:
			e.AlertaZero, e.AlertaBaixo = true, true
			avisos = append(avisos, Aviso{Dono: DonoSpuri, Zerada: true})
		case disponivel > 0 && disponivel*10 <= e.Base && !e.AlertaBaixo:
			e.AlertaBaixo = true
			avisos = append(avisos, Aviso{Dono: DonoSpuri, Saldo: disponivel})
		}
		descoberto := r.Reservado > r.SaldoProvedor
		if descoberto && !e.AlertaCobertura {
			avisos = append(avisos, Aviso{Dono: DonoSpuri, Saldo: r.SaldoProvedor, Academias: r.Reservado, Cobertura: true})
		}
		e.AlertaCobertura = descoberto
	}
	if _, err = tx.ExecContext(ctx, `UPDATE sms_saldo_provedor SET alerta_baixo = $1, alerta_zero = $2, alerta_cobertura = $3, alerta_postpaid = $4
		WHERE id = 1`, e.AlertaBaixo, e.AlertaZero, e.AlertaCobertura, e.AlertaPostpaid); err != nil {
		return err
	}
	for _, a := range avisos {
		if err = agendarAviso(ctx, tx, uuid.NewString(), a); err != nil {
			return err
		}
	}
	return nil
}

func agendarAviso(ctx context.Context, tx *sqlx.Tx, chave string, a Aviso) error {
	params, err := json.Marshal(a)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO notificacoes_tarefas (chave, tipo, parametros, executar_em)
		VALUES ($1, $2, $3::jsonb, now()) ON CONFLICT (chave) DO NOTHING`, "cota_sms:"+chave, TipoTarefaAviso, string(params))
	if err != nil {
		return fmt.Errorf("cotasms: aviso: %w", err)
	}
	return nil
}

// Reservar ocupa uma unidade do saldo para um envio de dono (DonoSpuri ou o
// código da academia). ok=false: não há saldo, ou não há leitura, ou a conta
// no provedor passou a pós-paga; nesse caso a mensagem não sai.
func Reservar(ctx context.Context, tx *sqlx.Tx, dono string) (id uuid.UUID, ok bool, err error) {
	e, err := travarProvedor(ctx, tx)
	if err != nil {
		return uuid.Nil, false, err
	}
	r, err := resumir(ctx, tx, e)
	if err != nil || !r.TemLeitura || e.Postpaid {
		return uuid.Nil, false, err
	}
	// A academia usa o que comprou (já descontado da cota dela); o Spuri só o
	// que as academias não têm por usar.
	livre := r.SaldoProvedor
	if dono == DonoSpuri {
		livre = r.Disponivel
	}
	if livre < 1 {
		return uuid.Nil, false, avaliarAlertas(ctx, tx, e)
	}
	id = uuid.New()
	if _, err = tx.ExecContext(ctx, `INSERT INTO sms_reservas (id, dono) VALUES ($1, $2)`, id, dono); err != nil {
		return uuid.Nil, false, err
	}
	return id, true, avaliarAlertas(ctx, tx, e)
}

// Encerrar fecha a reserva: saiu=true conta o SMS como gasto.
func Encerrar(ctx context.Context, tx *sqlx.Tx, id uuid.UUID, saiu bool) error {
	if _, err := travarProvedor(ctx, tx); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sms_reservas WHERE id = $1`, id); err != nil || !saiu {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE sms_saldo_provedor SET total_enviados = total_enviados + 1 WHERE id = 1`)
	return err
}

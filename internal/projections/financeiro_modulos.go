package projections

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"spuri/internal/db"
)

// Parte 9 — períodos de assinatura por módulo.
//
// Os eventos ModuloPeriodoAtivado, ModuloExcedenteAplicado e
// ModuloPeriodoCancelado são do agregado "Financeiro" e são tratados pela
// FinanceiroProjection (mesmo ledger, mesma reconstrução). Todos os efeitos
// são IDEMPOTENTES: aplicar o mesmo evento duas vezes (ApplyNow e depois o
// gestor assíncrono, ou um replay) deixa o mesmo estado.

type moduloPeriodoAtivadoPayload struct {
	CodigoAcademia   string   `json:"codigo_academia"`
	Modulo           string   `json:"modulo"`
	Plano            string   `json:"plano"`
	Origem           string   `json:"origem"`
	Inicio           string   `json:"inicio"`
	Fim              string   `json:"fim"`
	LimiteContratado int      `json:"limite_contratado"`
	PrecoFixo        *float64 `json:"preco_fixo"`
	PrecoUnitario    *float64 `json:"preco_unitario"`
	Valor            float64  `json:"valor"`
	CobrancaID       string   `json:"cobranca_id"`
}

func (p *FinanceiroProjection) moduloPeriodoAtivado(e db.Event) error {
	var in moduloPeriodoAtivadoPayload
	if err := json.Unmarshal(e.Payload, &in); err != nil {
		return err
	}
	inicio, err1 := time.Parse(time.RFC3339Nano, in.Inicio)
	fim, err2 := time.Parse(time.RFC3339Nano, in.Fim)
	if in.CodigoAcademia == "" || in.Modulo == "" || in.Plano == "" || in.Origem == "" || err1 != nil || err2 != nil || !fim.After(inicio) {
		return fmt.Errorf("evento ModuloPeriodoAtivado inválido")
	}
	var cobranca any
	if id, err := uuid.Parse(in.CobrancaID); err == nil {
		cobranca = id
	}
	_, err := p.client.DB().Exec(`
		INSERT INTO modulos_periodos
			(id, codigo_academia, modulo, plano, origem, inicio, fim, limite_contratado, limite,
			 preco_fixo, preco_unitario, valor, cobranca_id, created_at, last_event_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$8,$9,$10,$11,$12,$13,$14)
		ON CONFLICT (id) DO NOTHING`,
		e.AggregateID, in.CodigoAcademia, in.Modulo, in.Plano, in.Origem, inicio, fim, in.LimiteContratado,
		in.PrecoFixo, in.PrecoUnitario, in.Valor, cobranca, e.OccurredAt, e.EventID)
	return err
}

func (p *FinanceiroProjection) moduloExcedenteAplicado(e db.Event) error {
	var in struct {
		PeriodoID      string  `json:"periodo_id"`
		CodigoAcademia string  `json:"codigo_academia"`
		Modulo         string  `json:"modulo"`
		Quantidade     int     `json:"quantidade"`
		MesesRestantes int     `json:"meses_restantes"`
		Valor          float64 `json:"valor"`
		CobrancaID     string  `json:"cobranca_id"`
		ValeDesde      string  `json:"vale_desde"`
		ValeAte        string  `json:"vale_ate"`
	}
	if err := json.Unmarshal(e.Payload, &in); err != nil {
		return err
	}
	periodo, err := uuid.Parse(in.PeriodoID)
	if err != nil || in.Quantidade <= 0 || in.CodigoAcademia == "" || in.Modulo == "" {
		return fmt.Errorf("evento ModuloExcedenteAplicado inválido")
	}
	var cobranca any
	if id, err := uuid.Parse(in.CobrancaID); err == nil {
		cobranca = id
	}
	// Parte 41: intervalo em que o acréscimo vale (vazio = período inteiro).
	instante := func(v string) (any, error) {
		if v == "" {
			return nil, nil
		}
		return time.Parse(time.RFC3339Nano, v)
	}
	desde, errDesde := instante(in.ValeDesde)
	ate, errAte := instante(in.ValeAte)
	if errDesde != nil || errAte != nil {
		return fmt.Errorf("evento ModuloExcedenteAplicado inválido: intervalo")
	}
	tx, err := p.client.BeginTx(context.Background())
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`
		INSERT INTO modulos_excedentes (id, periodo_id, codigo_academia, modulo, quantidade, meses_restantes, valor, cobranca_id, aplicado_em, last_event_id,
			vale_desde, vale_ate)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT (id) DO NOTHING`,
		e.AggregateID, periodo, in.CodigoAcademia, in.Modulo, in.Quantidade, in.MesesRestantes, in.Valor, cobranca, e.OccurredAt, e.EventID,
		desde, ate); err != nil {
		return err
	}
	// O limite é RECALCULADO (contratado + soma dos excedentes sem intervalo),
	// nunca somado às cegas: reaplicar o evento não aumenta o limite duas
	// vezes. Os acréscimos com intervalo somam-se na leitura, pela data.
	if _, err = tx.Exec(`
		UPDATE modulos_periodos
		SET limite = limite_contratado + COALESCE((SELECT SUM(quantidade) FROM modulos_excedentes
			WHERE periodo_id = $1 AND vale_desde IS NULL AND vale_ate IS NULL), 0)
		WHERE id = $1`, periodo); err != nil {
		return err
	}
	return tx.Commit()
}

func (p *FinanceiroProjection) moduloPeriodoCancelado(e db.Event) error {
	var in struct {
		PeriodoID    string `json:"periodo_id"`
		CanceladoPor string `json:"cancelado_por"`
	}
	if err := json.Unmarshal(e.Payload, &in); err != nil {
		return err
	}
	periodo, err := uuid.Parse(in.PeriodoID)
	if err != nil {
		return fmt.Errorf("evento ModuloPeriodoCancelado inválido")
	}
	var por any
	if id, err := uuid.Parse(in.CanceladoPor); err == nil {
		por = id
	}
	_, err = p.client.DB().Exec(`UPDATE modulos_periodos SET cancelado_em = $2, cancelado_por = $3 WHERE id = $1 AND cancelado_em IS NULL`,
		periodo, e.OccurredAt, por)
	return err
}

package projections

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
)

// AnoLetivoAcademiaProjection (Parte 2B, entrega 2B-4) projeta o ano letivo das
// academias em duas tabelas reconstruíveis:
//
//   - projection_anos_letivos_academia: o ano letivo ativo de cada academia e o
//     histórico dos anos definidos (antes eram colunas de projection_academias);
//   - projection_anos_letivos_academia_finalizacoes: os anos finalizados.
//
// Consome DOIS tipos de agregado: o novo "AnoLetivoAcademia" e o antigo
// "Academia", onde os eventos de ano letivo antigos ficaram congelados. Nos
// eventos antigos o ID da academia é o próprio AggregateID; nos novos vem no
// payload (AcademiaID) e, na falta dele, pelo código da academia.
type AnoLetivoAcademiaProjection struct{ client *db.Client }

func NewAnoLetivoAcademiaProjection(c *db.Client) *AnoLetivoAcademiaProjection {
	return &AnoLetivoAcademiaProjection{c}
}

func (p *AnoLetivoAcademiaProjection) Name() string { return "anos_letivos_academia" }

func (p *AnoLetivoAcademiaProjection) GetLastProcessedEventID() (int64, error) {
	var v int64
	err := p.client.DB().QueryRow(`SELECT last_processed_event_id FROM projection_checkpoints WHERE projection_name = $1`, p.Name()).Scan(&v)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return v, err
}

func (p *AnoLetivoAcademiaProjection) UpdateCheckpoint(eventID int64) error {
	eventID = int64(db.ValidateOffset(int(eventID)))
	_, err := p.client.DB().Exec(`
		INSERT INTO projection_checkpoints (projection_name, last_processed_event_id, last_processed_at, events_processed)
		VALUES ($1, $2, CURRENT_TIMESTAMP, 1)
		ON CONFLICT (projection_name) DO UPDATE SET
			last_processed_event_id = $2,
			last_processed_at = CURRENT_TIMESTAMP,
			events_processed = projection_checkpoints.events_processed + 1`, p.Name(), eventID)
	return err
}

func (p *AnoLetivoAcademiaProjection) Handle(event db.Event) error {
	if event.AggregateType != aggregates.AggregateAnoLetivoAcademia && event.AggregateType != "Academia" {
		return nil
	}
	switch event.EventType {
	case "AnoLetivoAcademiaDefinido":
		return p.handleDefinido(event)
	case "AnoLetivoAcademiaFinalizado":
		return p.handleFinalizado(event)
	}
	return nil
}

func (p *AnoLetivoAcademiaProjection) Rebuild() error {
	if _, err := p.client.DB().Exec(`TRUNCATE TABLE projection_anos_letivos_academia, projection_anos_letivos_academia_finalizacoes`); err != nil {
		return fmt.Errorf("falha ao limpar as tabelas do ano letivo: %w", err)
	}
	rows, err := p.client.DB().Query(`
		SELECT id, event_id, aggregate_id, aggregate_type, event_type,
		       event_version, payload, metadata, occurred_at, recorded_at, ledger_hash, previous_hash
		  FROM spuri_ledger
		 WHERE event_type IN ('AnoLetivoAcademiaDefinido', 'AnoLetivoAcademiaFinalizado')
		   AND aggregate_type IN ('AnoLetivoAcademia', 'Academia')
		 ORDER BY id ASC`)
	if err != nil {
		return fmt.Errorf("erro ao buscar eventos para rebuild: %w", err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var event db.Event
		var prev sql.NullString
		if err := rows.Scan(&event.ID, &event.EventID, &event.AggregateID, &event.AggregateType, &event.EventType,
			&event.EventVersion, &event.Payload, &event.Metadata, &event.OccurredAt, &event.RecordedAt,
			&event.LedgerHash, &prev); err != nil {
			return fmt.Errorf("erro ao escanear evento %d: %w", n, err)
		}
		if prev.Valid {
			event.PreviousHash = &prev.String
		}
		if err := p.Handle(event); err != nil {
			return fmt.Errorf("erro ao processar evento %d (type=%s): %w", event.ID, event.EventType, err)
		}
		n++
	}
	return rows.Err()
}

// academiaDoEvento descobre o ID da academia dona do evento.
func (p *AnoLetivoAcademiaProjection) academiaDoEvento(event db.Event, doPayload uuid.UUID, codigo string) (uuid.UUID, error) {
	if doPayload != uuid.Nil {
		return doPayload, nil
	}
	if event.AggregateType == "Academia" {
		return event.AggregateID, nil // evento antigo: o fluxo era o da própria academia
	}
	var id uuid.UUID
	err := p.client.DB().QueryRow(`SELECT id FROM projection_academias WHERE codigo_academia = $1`, strings.TrimSpace(codigo)).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("academia %q do evento %s não encontrada: %w", codigo, event.EventType, err)
	}
	return id, nil
}

func (p *AnoLetivoAcademiaProjection) handleDefinido(event db.Event) error {
	var payload aggregates.AnoLetivoAcademiaDefinidoEvent
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("handleDefinido: parse error: %w", err)
	}
	if payload.AnoLetivo == "" {
		return fmt.Errorf("handleDefinido: AnoLetivo ausente no payload")
	}
	payload.Tipo = strings.ToLower(strings.TrimSpace(payload.Tipo))
	if payload.Tipo != "escolar" && payload.Tipo != "superior" {
		return fmt.Errorf("handleDefinido: Tipo inválido %q; esperado 'escolar' ou 'superior'", payload.Tipo)
	}
	for i := range payload.AnosLetivoLista {
		t := strings.ToLower(strings.TrimSpace(payload.AnosLetivoLista[i].Tipo))
		if t != "escolar" && t != "superior" {
			return fmt.Errorf("handleDefinido: Tipo inválido no histórico %q; esperado 'escolar' ou 'superior'", payload.AnosLetivoLista[i].Tipo)
		}
		payload.AnosLetivoLista[i].Tipo = t
	}
	lista, err := json.Marshal(payload.AnosLetivoLista)
	if err != nil {
		return fmt.Errorf("handleDefinido: erro ao serializar AnosLetivoLista: %w", err)
	}
	academiaID, err := p.academiaDoEvento(event, payload.AcademiaID, payload.CodigoAcademia)
	if err != nil {
		return err
	}
	codigo := strings.TrimSpace(payload.CodigoAcademia)
	if codigo == "" {
		// Evento antigo sem o código: vem da academia.
		_ = p.client.DB().QueryRow(`SELECT codigo_academia FROM projection_academias WHERE id = $1`, academiaID).Scan(&codigo)
	}
	var definidoEm any = payload.DefinidoEm
	if payload.DefinidoEm.IsZero() {
		definidoEm = time.Now()
	}
	_, err = p.client.DB().Exec(`
		INSERT INTO projection_anos_letivos_academia
			(academia_id, codigo_academia, ano_letivo, tipo_ano_letivo, ano_letivo_ativado_em,
			 ano_letivo_ativado_por, anos_letivos_lista, updated_at, version, last_event_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP, $8, $9)
		ON CONFLICT (academia_id) DO UPDATE SET
			codigo_academia        = EXCLUDED.codigo_academia,
			ano_letivo             = EXCLUDED.ano_letivo,
			tipo_ano_letivo        = EXCLUDED.tipo_ano_letivo,
			ano_letivo_ativado_em  = EXCLUDED.ano_letivo_ativado_em,
			ano_letivo_ativado_por = EXCLUDED.ano_letivo_ativado_por,
			anos_letivos_lista     = EXCLUDED.anos_letivos_lista,
			updated_at             = CURRENT_TIMESTAMP,
			version                = EXCLUDED.version,
			last_event_id          = EXCLUDED.last_event_id`,
		academiaID, codigo, payload.AnoLetivo, payload.Tipo, definidoEm, nullUUID(payload.DefinidoPor), lista,
		event.EventVersion, event.EventID)
	return err
}

func nullUUID(u uuid.UUID) any {
	if u == uuid.Nil {
		return nil
	}
	return u
}

func (p *AnoLetivoAcademiaProjection) handleFinalizado(event db.Event) error {
	var payload aggregates.AnoLetivoAcademiaFinalizadoEvent
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("handleFinalizado: parse error: %w", err)
	}
	if payload.AnoLetivo == "" || payload.Tipo == "" {
		return fmt.Errorf("handleFinalizado: AnoLetivo/Tipo ausentes no payload")
	}
	academiaID, err := p.academiaDoEvento(event, payload.AcademiaID, payload.CodigoAcademia)
	if err != nil {
		return err
	}
	_, err = p.client.DB().Exec(`
		INSERT INTO projection_anos_letivos_academia_finalizacoes (
			academia_id, codigo_academia, type, ano_letivo,
			finalizado, finalizado_por, finalizado_em, observacao
		)
		VALUES ($1, $2, $3, $4, TRUE, $5, $6, NULLIF($7, ''))
		ON CONFLICT (academia_id, type, ano_letivo) DO UPDATE SET
			finalizado = TRUE,
			finalizado_por = EXCLUDED.finalizado_por,
			finalizado_em = EXCLUDED.finalizado_em,
			observacao = EXCLUDED.observacao`,
		academiaID, payload.CodigoAcademia, payload.Tipo, payload.AnoLetivo,
		payload.FinalizadoPor, payload.FinalizadoEm, payload.Observacao)
	return err
}

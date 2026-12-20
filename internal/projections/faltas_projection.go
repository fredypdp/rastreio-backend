package projections

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"spuri/internal/db"
	"spuri/internal/utils"
	"strings"
	"time"

	"github.com/google/uuid"
)

type FaltasProjection struct {
	client *db.Client
}

func NewFaltasProjection(client *db.Client) *FaltasProjection {
	return &FaltasProjection{client: client}
}

func (p *FaltasProjection) Name() string { return "faltas" }

func (p *FaltasProjection) GetLastProcessedEventID() (int64, error) {
	var lastID int64
	err := p.client.DB().QueryRow(
		`SELECT last_processed_event_id FROM projection_checkpoints WHERE projection_name = $1`,
		p.Name(),
	).Scan(&lastID)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return lastID, err
}

func (p *FaltasProjection) UpdateCheckpoint(eventID int64) error {
	eventID = int64(db.ValidateOffset(int(eventID)))
	_, err := p.client.DB().Exec(`
		INSERT INTO projection_checkpoints (projection_name, last_processed_event_id, last_processed_at, events_processed)
		VALUES ($1, $2, CURRENT_TIMESTAMP, 1)
		ON CONFLICT (projection_name) DO UPDATE SET
			last_processed_event_id = $2,
			last_processed_at       = CURRENT_TIMESTAMP,
			events_processed        = projection_checkpoints.events_processed + 1
	`, p.Name(), eventID)
	return err
}

// ============================================================================
// Handle
// ============================================================================

func (p *FaltasProjection) Handle(event db.Event) error {
	handlers := map[string]func(db.Event) error{
		"FaltasRegistradas": p.handleFaltasRegistradas,
		"FaltaCorrigida":    p.handleFaltaCorrigida,
		"FaltaRemovida":     p.handleFaltaRemovida,
	}
	if handler, ok := handlers[event.EventType]; ok {
		utils.Debugf("[DEBUG] [faltas] Processando %s: %s", event.EventType, event.EventID)
		return handler(event)
	}
	return nil
}

// ============================================================================
// Rebuild
// ============================================================================

func (p *FaltasProjection) Rebuild() error {
	utils.Debugf("[DEBUG] [faltas] Rebuild iniciado")
	if err := p.clear(); err != nil {
		return fmt.Errorf("falha ao limpar: %w", err)
	}
	rows, err := p.client.DB().Query(`
		SELECT id, event_id, aggregate_id, aggregate_type, event_type,
			event_version, payload, metadata, occurred_at, recorded_at,
			ledger_hash, previous_hash
		FROM spuri_ledger
		WHERE event_type IN ('FaltasRegistradas', 'FaltaCorrigida', 'FaltaRemovida')
		ORDER BY id ASC
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var event db.Event
		var prevHash sql.NullString
		if err := rows.Scan(
			&event.ID, &event.EventID, &event.AggregateID, &event.AggregateType,
			&event.EventType, &event.EventVersion, &event.Payload, &event.Metadata,
			&event.OccurredAt, &event.RecordedAt, &event.LedgerHash, &prevHash,
		); err != nil {
			return err
		}
		if prevHash.Valid {
			event.PreviousHash = &prevHash.String
		}
		if err := p.Handle(event); err != nil {
			return fmt.Errorf("erro no evento %d: %w", event.ID, err)
		}
		count++
	}
	utils.Debugf("[DEBUG] [faltas] Rebuild concluído: %d eventos", count)
	return rows.Err()
}

func (p *FaltasProjection) clear() error {
	_, err := p.client.DB().Exec(`TRUNCATE TABLE projection_faltas CASCADE`)
	return err
}

// ============================================================================
// Handlers de evento
// ============================================================================

func (p *FaltasProjection) handleFaltasRegistradas(event db.Event) error {
	tx, err := p.client.DB().Begin()
	if err != nil {
		return fmt.Errorf("handleFaltasRegistradas: begin tx: %w", err)
	}
	defer tx.Rollback()
	if err := p.handleFaltasRegistradasTx(tx, event); err != nil {
		return err
	}
	return tx.Commit()
}

// ============================================================================
// Handlers transacionais (usados no Rebuild e em handlers não-Tx)
// ============================================================================

func (p *FaltasProjection) handleFaltasRegistradasTx(tx *sql.Tx, event db.Event) error {
	var payload struct {
		CodigoEstudante      string     `json:"CodigoEstudante"`
		CodigoAcademia       string     `json:"CodigoAcademia"`
		AnoLectivo           string     `json:"AnoLectivo"`
		AnoAcademico         string     `json:"AnoAcademico"`
		Periodo              string     `json:"Periodo"`
		Data                 time.Time  `json:"Data"`
		MateriaDisciplinarID string     `json:"MateriaDisciplinarID"`
		Quantidade           int        `json:"Quantidade"`
		Observacao           *string    `json:"Observacao"`
		RegisteredAt         time.Time  `json:"RegisteredAt"`
		RegistradoPor        string     `json:"RegistradoPor"`
		SumarioID            *uuid.UUID `json:"SumarioID"`
		SumarioTitulo        *string    `json:"SumarioTitulo"`
	}
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("parse error FaltasRegistradas: %w", err)
	}

	faltaID := uuid.NewSHA1(uuid.NameSpaceOID, []byte("spuri:falta:"+payload.CodigoEstudante+":"+payload.CodigoAcademia+":"+payload.Data.UTC().Format("2006-01-02")+":"+payload.MateriaDisciplinarID+":"+payload.Periodo))
	_, err := tx.Exec(`
		INSERT INTO projection_faltas (
			id, codigo_estudante, codigo_academia, ano_lectivo, ano_academico,
			periodo, data, materia_disciplinar_id, quantidade, observacao,
			registered_at, registrado_por, sumario_id, sumario_titulo, event_id, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		ON CONFLICT ON CONSTRAINT uq_falta_unica DO NOTHING
	`,
		faltaID, payload.CodigoEstudante, payload.CodigoAcademia, payload.AnoLectivo, payload.AnoAcademico,
		payload.Periodo, payload.Data.UTC(), payload.MateriaDisciplinarID, payload.Quantidade, payload.Observacao,
		payload.RegisteredAt.UTC(), payload.RegistradoPor, payload.SumarioID, payload.SumarioTitulo, event.EventID, event.EventVersion,
	)
	if err != nil {
		return fmt.Errorf("handleFaltasRegistradasTx: exec error: %w", err)
	}
	return nil
}

func (p *FaltasProjection) handleFaltaCorrigida(event db.Event) error {
	var payload struct {
		FaltaAnteriorID   string     `json:"FaltaAnteriorID"`
		NovaQuantidade    int        `json:"NovaQuantidade"`
		NovaObservacao    *string    `json:"NovaObservacao"`
		Motivo            string     `json:"Motivo"`
		CorrigidoPor      string     `json:"CorrigidoPor"`
		CorrigidoEm       time.Time  `json:"CorrigidoEm"`
		SumarioAlterado   bool       `json:"SumarioAlterado"`
		NovoSumarioID     *uuid.UUID `json:"NovoSumarioID"`
		NovoSumarioTitulo *string    `json:"NovoSumarioTitulo"`
	}
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("handleFaltaCorrigida: parse error: %w", err)
	}
	sets := []string{"quantidade=$2", "observacao=$3", "valor_anterior=quantidade", "motivo_correcao=$4", "corrigido_por=$5", "corrigido_em=$6", "event_id=$7", "version=$8"}
	args := []interface{}{payload.FaltaAnteriorID, payload.NovaQuantidade, payload.NovaObservacao, payload.Motivo, payload.CorrigidoPor, payload.CorrigidoEm, event.EventID, event.EventVersion}
	if payload.SumarioAlterado {
		args = append(args, payload.NovoSumarioID)
		sets = append(sets, fmt.Sprintf("sumario_id=$%d", len(args)))
		args = append(args, payload.NovoSumarioTitulo)
		sets = append(sets, fmt.Sprintf("sumario_titulo=$%d", len(args)))
	}
	result, err := p.client.DB().Exec("UPDATE projection_faltas SET "+strings.Join(sets, ", ")+" WHERE id=$1", args...)
	if err != nil {
		return fmt.Errorf("handleFaltaCorrigida: exec error: %w", err)
	}
	if rows, _ := result.RowsAffected(); rows != 1 {
		return fmt.Errorf("handleFaltaCorrigida: falta original %s não encontrada", payload.FaltaAnteriorID)
	}
	return nil
}

// handleFaltaRemovida tira a falta da projeção (Plano 2, Parte 2).
func (p *FaltasProjection) handleFaltaRemovida(event db.Event) error {
	var payload struct {
		FaltaID string `json:"FaltaID"`
	}
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("handleFaltaRemovida: parse error: %w", err)
	}
	result, err := p.client.DB().Exec(`DELETE FROM projection_faltas WHERE id=$1`, payload.FaltaID)
	if err != nil {
		return fmt.Errorf("handleFaltaRemovida: exec error: %w", err)
	}
	if rows, _ := result.RowsAffected(); rows != 1 {
		return fmt.Errorf("handleFaltaRemovida: falta %s não encontrada", payload.FaltaID)
	}
	return nil
}

// ============================================================================
// Queries de leitura
// ============================================================================

type FaltaDTO struct {
	ID                   string     `json:"id"`
	CodigoEstudante      string     `json:"codigo_estudante"`
	CodigoAcademia       string     `json:"codigo_academia"`
	AnoLectivo           string     `json:"ano_lectivo"`
	AnoAcademico         string     `json:"ano_academico"`
	Periodo              string     `json:"periodo"`
	Data                 utils.Date `json:"data"`
	MateriaDisciplinarID string     `json:"materia_disciplinar_id"`
	MateriaNome          *string    `json:"materia_nome,omitempty"`
	Quantidade           int        `json:"quantidade"`
	Observacao           *string    `json:"observacao,omitempty"`
	RegistradoPor        *string    `json:"registrado_por,omitempty"`
	ValorAnterior        *int       `json:"valor_anterior,omitempty"`
	MotivoCorrecao       *string    `json:"motivo_correcao,omitempty"`
	CorrigidoPor         *string    `json:"corrigido_por,omitempty"`
	CorrigidoEm          *time.Time `json:"corrigido_em,omitempty"`
	RegisteredAt         string     `json:"registered_at"`
	EventID              string     `json:"event_id"`
	SumarioID            *string    `json:"sumario_id,omitempty"`
	SumarioTitulo        *string    `json:"sumario_titulo,omitempty"`
	Version              int        `json:"version"`
}

func (p *FaltasProjection) GetByID(id string) (*FaltaDTO, error) {
	rows, err := p.client.DB().Query(`
		SELECT f.id, f.codigo_estudante, f.codigo_academia, f.ano_lectivo, f.ano_academico,
			COALESCE(f.periodo, ''), f.data, f.materia_disciplinar_id, m.nome, f.quantidade, f.observacao, f.registrado_por, f.valor_anterior, f.motivo_correcao, f.corrigido_por, f.corrigido_em, f.sumario_id, f.sumario_titulo,
			f.registered_at, f.event_id, f.version
		FROM projection_faltas f
		LEFT JOIN projection_materias m ON m.id = f.materia_disciplinar_id::uuid
		WHERE f.id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	faltas, err := scanFaltas(rows)
	if err != nil || len(faltas) == 0 {
		return nil, err
	}
	return &faltas[0], nil
}

func (p *FaltasProjection) GetByEstudante(codigoEstudante string) ([]FaltaDTO, error) {
	rows, err := p.client.DB().Query(`
		SELECT f.id, f.codigo_estudante, f.codigo_academia, f.ano_lectivo, f.ano_academico,
			COALESCE(f.periodo, ''), f.data, f.materia_disciplinar_id, m.nome, f.quantidade, f.observacao, f.registrado_por, f.valor_anterior, f.motivo_correcao, f.corrigido_por, f.corrigido_em, f.sumario_id, f.sumario_titulo,
			f.registered_at, f.event_id, f.version
		FROM projection_faltas f
		LEFT JOIN projection_materias m ON m.id = f.materia_disciplinar_id::uuid
		WHERE f.codigo_estudante = $1
		ORDER BY f.data DESC
	`, codigoEstudante)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFaltas(rows)
}

func (p *FaltasProjection) GetByAcademia(codigoAcademia string) ([]FaltaDTO, error) {
	rows, err := p.client.DB().Query(`
		SELECT f.id, f.codigo_estudante, f.codigo_academia, f.ano_lectivo, f.ano_academico,
			COALESCE(f.periodo, ''), f.data, f.materia_disciplinar_id, m.nome, f.quantidade, f.observacao, f.registrado_por, f.valor_anterior, f.motivo_correcao, f.corrigido_por, f.corrigido_em, f.sumario_id, f.sumario_titulo,
			f.registered_at, f.event_id, f.version
		FROM projection_faltas f
		LEFT JOIN projection_materias m ON m.id = f.materia_disciplinar_id::uuid
		WHERE f.codigo_academia = $1
		ORDER BY f.data DESC
	`, codigoAcademia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFaltas(rows)
}

func (p *FaltasProjection) GetByPeriodo(codigoEstudante, anoLectivo string, dataInicio, dataFim time.Time) ([]FaltaDTO, error) {
	rows, err := p.client.DB().Query(`
		SELECT f.id, f.codigo_estudante, f.codigo_academia, f.ano_lectivo, f.ano_academico,
			COALESCE(f.periodo, ''), f.data, f.materia_disciplinar_id, m.nome, f.quantidade, f.observacao, f.registrado_por, f.valor_anterior, f.motivo_correcao, f.corrigido_por, f.corrigido_em, f.sumario_id, f.sumario_titulo,
			f.registered_at, f.event_id, f.version
		FROM projection_faltas f
		LEFT JOIN projection_materias m ON m.id = f.materia_disciplinar_id::uuid
		WHERE f.codigo_estudante = $1
			AND f.ano_lectivo = $2
			AND f.data BETWEEN $3 AND $4
		ORDER BY f.data DESC
	`, codigoEstudante, anoLectivo, dataInicio.Format("2006-01-02"), dataFim.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFaltas(rows)
}

func (p *FaltasProjection) GetAll() ([]FaltaDTO, error) {
	rows, err := p.client.DB().Query(`
		SELECT f.id, f.codigo_estudante, f.codigo_academia, f.ano_lectivo, f.ano_academico,
			COALESCE(f.periodo, ''), f.data, f.materia_disciplinar_id, m.nome, f.quantidade, f.observacao, f.registrado_por, f.valor_anterior, f.motivo_correcao, f.corrigido_por, f.corrigido_em, f.sumario_id, f.sumario_titulo,
			f.registered_at, f.event_id, f.version
		FROM projection_faltas f
		LEFT JOIN projection_materias m ON m.id = f.materia_disciplinar_id::uuid
		ORDER BY f.data DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFaltas(rows)
}

func scanFaltas(rows *sql.Rows) ([]FaltaDTO, error) {
	var faltas []FaltaDTO
	for rows.Next() {
		var f FaltaDTO
		if err := rows.Scan(
			&f.ID, &f.CodigoEstudante, &f.CodigoAcademia, &f.AnoLectivo, &f.AnoAcademico,
			&f.Periodo, &f.Data, &f.MateriaDisciplinarID, &f.MateriaNome, &f.Quantidade, &f.Observacao, &f.RegistradoPor, &f.ValorAnterior, &f.MotivoCorrecao, &f.CorrigidoPor, &f.CorrigidoEm, &f.SumarioID, &f.SumarioTitulo,
			&f.RegisteredAt, &f.EventID, &f.Version,
		); err != nil {
			continue
		}
		faltas = append(faltas, f)
	}
	return faltas, rows.Err()
}

// SomarPorPeriodo devolve o total de faltas (soma de quantidade) do estudante em
// uma matéria, agrupado por período, dentro de um ano letivo. Faltas sem período
// (registros antigos) não entram na soma.
func (p *FaltasProjection) SomarPorPeriodo(codigoEstudante, codigoAcademia, anoLectivo string, materiaID uuid.UUID) (map[string]int, error) {
	rows, err := p.client.DB().Query(`
		SELECT periodo, COALESCE(SUM(quantidade), 0)
		FROM projection_faltas
		WHERE codigo_estudante = $1 AND codigo_academia = $2 AND ano_lectivo = $3
		  AND materia_disciplinar_id = $4 AND periodo IS NOT NULL
		GROUP BY periodo
	`, codigoEstudante, codigoAcademia, anoLectivo, materiaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	totais := map[string]int{}
	for rows.Next() {
		var periodo string
		var total int
		if err := rows.Scan(&periodo, &total); err != nil {
			return nil, err
		}
		totais[periodo] = total
	}
	return totais, rows.Err()
}

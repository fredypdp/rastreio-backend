// =============================================================================
// PATCH para internal/projections/manager.go
// Substituir o método processProjection e processEventWithRetry existentes
// pelo código abaixo.
//
// PROBLEMA RAIZ identificado nos logs:
//   22:57:21 ✓ Estudantes: 21 criados, 0 erros
//   22:57:21 · Aguardando 10s...
//   22:58:08 ! Nenhum estudante disponível após espera, saltando
//
// O Manager tem polling de 1s, então em 47s ele tentou ~47 vezes.
// O método processEventWithRetry tenta 3x com backoff, depois PARA e retorna erro.
// Quando há erro, processProjection também retorna erro e para de processar
// o RESTANTE dos eventos — o checkpoint não avança e TODOS os eventos seguintes
// ficam travados até o próximo ciclo de polling (1s depois, começa tudo de novo).
//
// O problema: cada ciclo de 1s recomeça do mesmo lastID (checkpoint travado),
// retenta o mesmo evento 3x, falha de novo, e assim por diante infinitamente.
// Os estudantes NUNCA são projetados.
//
// A causa: FK violation em projection_estudantes porque codigo_academia não
// existe ainda em projection_academias quando o evento é processado.
// A correção na EstudanteProjection faz o handler retornar um erro "temporário"
// que o Manager deve tratar com retry gradual, SEM travar os demais eventos.
// =============================================================================

package projections

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"log"
	"sort"
	"spuri/internal/db"
	"strings"
	"sync"
	"time"
)

const (
	ledgerIntegrityListTimeout         = 30 * time.Second
	ledgerIntegrityPerAggregateTimeout = 60 * time.Second
	ledgerIntegrityMaxRetries          = 8
	ledgerIntegrityRetryBackoff        = 2 * time.Second
	ledgerIntegrityStartupGracePeriod  = 90 * time.Second
	ledgerIntegrityStartupPollInterval = 2 * time.Second
)

var ErrLedgerIntegrityCheckUnavailable = errors.New("verificação de integridade indisponível")

// Projection define a interface que toda projeção deve implementar.
type Projection interface {
	Name() string
	Handle(event db.Event) error
	Rebuild() error
	GetLastProcessedEventID() (int64, error)
	UpdateCheckpoint(eventID int64) error
}

// TransactionalProjection é uma interface opcional que projeções não-idempotentes
// devem implementar para garantir atomicidade real entre Handle e checkpoint.
type TransactionalProjection interface {
	Projection
	HandleTx(tx *sql.Tx, event db.Event) error
}

// Manager gerencia o ciclo de vida e o processamento de projeções.
type Manager struct {
	client       *db.Client
	eventStore   *db.EventStore
	projections  map[string]Projection
	ctx          context.Context
	cancel       context.CancelFunc
	pollInterval time.Duration
	batchSize    int
	mu           sync.Mutex
	rebuildMu    sync.Mutex
	rebuilding   string
	wakeCh       chan struct{}
}

func NewManager(client *db.Client) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{
		client:       client,
		eventStore:   db.NewEventStore(client),
		projections:  make(map[string]Projection),
		ctx:          ctx,
		cancel:       cancel,
		pollInterval: 1 * time.Second,
		batchSize:    100,
		wakeCh:       make(chan struct{}, 1),
	}
}

func (m *Manager) RegisterProjection(name string, projection Projection) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.projections[name] = projection
	log.Printf("[DEBUG] Projeção registrada: %s", name)
}

// UnregisterProjection tira uma projeção do gestor. Existe para os testes que
// simulam o ledger sem uma entidade já convertida para CRUD (portão da 2B-4).
func (m *Manager) UnregisterProjection(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.projections, name)
}

// Wake sinaliza ao Manager que há uma escrita nova no ledger para processar
// imediatamente, sem esperar o próximo ciclo de backoff. É seguro chamar de
// qualquer goroutine. Se já houver um sinal pendente (Manager ainda não
// consumiu o anterior), a chamada é descartada — não há necessidade de
// empilhar sinais, pois o próximo ciclo já processa tudo que estiver pendente
// no ledger, não apenas o evento que motivou a chamada.
func (m *Manager) Wake() {
	select {
	case m.wakeCh <- struct{}{}:
	default:
	}
}

func (m *Manager) StartProcessing() {
	log.Println("[DEBUG] Iniciando processamento de projeções")

	currentInterval := m.pollInterval
	// maxInterval agora é uma rede de segurança, não o mecanismo principal de
	// detecção de eventos novos — isso é papel do wakeCh, acionado por
	// db.SetLedgerWriteHook após cada escrita confirmada no ledger. O NeonDB
	// free tier suspende o compute após 5 minutos fixos de inatividade (não
	// configurável nesse plano); 20 minutos dá margem de 4× para garantir uma
	// janela real e completa de inatividade entre um ciclo e outro.
	maxInterval := 20 * time.Minute

	for {
		select {
		case <-m.ctx.Done():
			log.Println("[DEBUG] Parando processamento")
			return
		default:
		}

		processed, err := m.processNewEvents()
		if err != nil {
			log.Printf("[ERROR] Erro ao processar eventos: %v", err)
		}

		previousInterval := currentInterval
		if processed {
			// Ainda há trabalho sendo drenado (ex.: backlog maior que
			// batchSize) — manter o piso rápido para não atrasar o
			// processamento de eventos reais em volume.
			currentInterval = m.pollInterval
		} else {
			// Não há mais nada novo para processar. Pular diretamente para
			// o teto em vez de uma rampa gradual: a responsividade a uma
			// PRÓXIMA escrita real continua garantida por wakeCh (ver
			// Manager.Wake, acionado por db.SetLedgerWriteHook), que não é
			// afetado por este valor. Este poll por timer é só a rede de
			// segurança para o caso (hoje sem ocorrência conhecida) de uma
			// escrita não passar por esse caminho — não precisa de uma
			// rampa gradual para cumprir esse papel.
			currentInterval = maxInterval
		}
		if currentInterval != previousInterval {
			log.Printf("[DEBUG] Projection Manager backoff: processados=%t próximo_intervalo=%s", processed, currentInterval)
		}

		timer := time.NewTimer(currentInterval)
		select {
		case <-m.ctx.Done():
			timer.Stop()
			log.Println("[DEBUG] Parando processamento")
			return
		case <-timer.C:
		case <-m.wakeCh:
			timer.Stop()
			currentInterval = m.pollInterval
			log.Println("[DEBUG] Projection Manager acordado por escrita no ledger")
		}
	}
}

func (m *Manager) Stop() {
	log.Println("[DEBUG] Parando manager")
	m.cancel()
}

func (m *Manager) processNewEvents() (bool, error) {
	m.mu.Lock()
	snapshot := make(map[string]Projection, len(m.projections))
	for name, p := range m.projections {
		snapshot[name] = p
	}
	m.mu.Unlock()

	processedAny := false
	var firstErr error
	for name, projection := range snapshot {
		processed, err := m.processProjection(name, projection)
		if err != nil {
			log.Printf("[ERROR] Erro ao processar projeção %s: %v", name, err)
			if firstErr == nil {
				firstErr = err
			}
		}
		if processed {
			processedAny = true
		}
	}
	return processedAny, firstErr
}

// processProjection processa novos eventos para uma projeção.
//
// FIX MANAGER-01: o comportamento anterior parava de processar todos os eventos
// assim que um evento falhava definitivamente (após 3 retries). Isso travava o
// checkpoint e impedia que qualquer evento subsequente fosse processado.
//
// Novo comportamento:
//   - Se um evento falha após os retries, o checkpoint PARA nesse evento (não avança).
//   - O próximo ciclo de polling (1s) voltará a tentar o mesmo evento.
//   - Isso é correto para erros TEMPORÁRIOS (ex: academia ainda não projetada).
//   - Para erros PERMANENTES (ex: payload corrompido), o evento ficará travado.
//     Nesse caso, o operador deve intervir manualmente ou fazer rebuild.
//
// A diferença com o comportamento anterior: antes, o erro também travava o checkpoint,
// MAS o log dizia "falha permanente" sugerindo que era fatal. Agora é explícito
// que é retry automático, e o log ajuda a distinguir o tipo de erro.
func (m *Manager) processProjection(name string, projection Projection) (bool, error) {
	lastID, err := projection.GetLastProcessedEventID()
	if err != nil {
		return false, fmt.Errorf("erro ao obter checkpoint de %s: %w", name, err)
	}

	events, err := m.getNewEvents(lastID)
	if err != nil {
		return false, fmt.Errorf("erro ao buscar eventos para %s: %w", name, err)
	}

	if len(events) == 0 {
		return false, nil
	}

	txProjection, isTransactional := projection.(TransactionalProjection)

	for _, event := range events {
		if isTransactional {
			if err := m.processEventTransactional(name, txProjection, event); err != nil {
				// FIX MANAGER-01: log claro de que vai retentar no próximo ciclo
				log.Printf("[WARN] [%s] evento %d falhou, será retentado no próximo ciclo: %v",
					name, event.ID, err)
				m.logProjectionError(name, err.Error())
				// Parar aqui — o checkpoint não avançou para este evento,
				// então o próximo ciclo de polling vai retentar a partir deste ponto.
				// Importante: não retornar erro para não afetar outras projeções.
				return true, nil
			}
		} else {
			if err := m.processEventWithRetry(name, projection, event); err != nil {
				// FIX MANAGER-01: mesmo comportamento para projeções não-transacionais.
				// O evento falhou após retries — parar aqui e aguardar próximo ciclo.
				log.Printf("[WARN] [%s] evento %d falhou após retries, aguardando próximo ciclo: %v",
					name, event.ID, err)
				m.logProjectionError(name, err.Error())
				// Checkpoint NÃO avança — o mesmo evento será retentado na próxima rodada.
				return true, nil
			}
			// Só avança checkpoint se o evento foi processado com sucesso.
			if err := m.commitCheckpoint(projection, event.ID); err != nil {
				log.Printf("[WARN] %s: erro ao gravar checkpoint para evento %d: %v", name, event.ID, err)
			}
		}
	}

	return true, nil
}

func (m *Manager) processEventTransactional(name string, projection TransactionalProjection, event db.Event) error {
	tx, err := m.client.DB().Begin()
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação: %w", err)
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if err = projection.HandleTx(tx, event); err != nil {
		return fmt.Errorf("HandleTx falhou: %w", err)
	}

	if _, err = tx.Exec(`
		INSERT INTO projection_checkpoints (projection_name, last_processed_event_id, last_processed_at, events_processed)
		VALUES ($1, $2, CURRENT_TIMESTAMP, 1)
		ON CONFLICT (projection_name) DO UPDATE SET
			last_processed_event_id = $2,
			last_processed_at       = CURRENT_TIMESTAMP,
			events_processed        = projection_checkpoints.events_processed + 1
	`, projection.Name(), event.ID); err != nil {
		return fmt.Errorf("erro ao gravar checkpoint transacional: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("erro ao commitar transação: %w", err)
	}

	committed = true
	return nil
}

// processEventWithRetry tenta processar um evento até maxRetries vezes.
// Usa backoff exponencial entre tentativas.
// Retorna nil se bem-sucedido, erro se todas as tentativas falharam.
func (m *Manager) processEventWithRetry(name string, projection Projection, event db.Event) error {
	maxRetries := 3
	backoff := 500 * time.Millisecond

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := projection.Handle(event)
		if err == nil {
			if attempt > 1 {
				log.Printf("[INFO] [%s] evento %d processado com sucesso na tentativa %d", name, event.ID, attempt)
			}
			return nil
		}
		log.Printf("[WARN] %s: tentativa %d/%d falhou para evento %d: %v",
			name, attempt, maxRetries, event.ID, err)
		if attempt < maxRetries {
			time.Sleep(backoff)
			backoff *= 2
		}
	}
	return fmt.Errorf("falha após %d tentativas no evento %d", maxRetries, event.ID)
}

func (m *Manager) commitCheckpoint(projection Projection, eventID int64) error {
	return projection.UpdateCheckpoint(eventID)
}

// ============================================================================
// Rebuild
// ============================================================================

// defaultRebuildOrder lista todas as projeções reconstruíveis conhecidas em
// ordem explícita de dependência. Manter esta lista completa evita que novas
// projeções registradas caiam silenciosamente no fallback alfabético do rebuild
// geral, onde poderiam executar antes das projeções das quais dependem.
var defaultRebuildOrder = []string{
	// 2B-4: admins, academias e contas deixaram de ser projeções (tabelas CRUD).
	"anos_letivos_academia",
	"estudantes",
	"estudante_vinculos",
	"turmas",
	"solicitacoes_edicao_dados_estudante",
	"notas",
	"faltas",
	"avaliacao_final",
}

func orderedRebuildProjectionNames(projections map[string]Projection) []string {
	ordered := make([]string, 0, len(projections))
	seen := make(map[string]bool, len(projections))

	for _, name := range defaultRebuildOrder {
		if _, ok := projections[name]; !ok {
			continue
		}
		ordered = append(ordered, name)
		seen[name] = true
	}

	remaining := make([]string, 0)
	for name := range projections {
		if !seen[name] {
			remaining = append(remaining, name)
		}
	}
	sort.Strings(remaining)
	ordered = append(ordered, remaining...)

	return ordered
}

func (m *Manager) RebuildProjection(name string) error {
	if err := m.beginRebuild("projection:" + name); err != nil {
		return err
	}
	defer m.endRebuild()

	m.mu.Lock()
	projection, ok := m.projections[name]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("projeção não encontrada: %s", name)
	}

	return m.executeRebuild(name, projection, true)
}

func (m *Manager) RebuildAllProjections() error {
	if err := m.beginRebuild("all_projections"); err != nil {
		return err
	}
	defer m.endRebuild()

	m.mu.Lock()
	snapshot := make(map[string]Projection, len(m.projections))
	for name, projection := range m.projections {
		snapshot[name] = projection
	}
	m.mu.Unlock()

	log.Printf("[SECURITY] RebuildAll: verificando integridade do ledger antes de iniciar")
	if err := m.verifyFullLedgerIntegrity(); err != nil {
		if errors.Is(err, ErrLedgerIntegrityCheckUnavailable) {
			return fmt.Errorf("rebuild abortado: verificação de integridade indisponível: %w", err)
		}
		return fmt.Errorf("rebuild abortado: integridade do ledger comprometida: %w", err)
	}
	log.Printf("[SECURITY] RebuildAll: ledger íntegro — iniciando reconstrução")

	for _, name := range orderedRebuildProjectionNames(snapshot) {
		projection := snapshot[name]
		log.Printf("[DEBUG] RebuildAll: reconstruindo %s", name)
		if err := m.executeRebuild(name, projection, false); err != nil {
			return fmt.Errorf("falha ao reconstruir %s: %w", name, err)
		}
	}

	return nil
}

func (m *Manager) executeRebuild(name string, projection Projection, verifyIntegrity bool) error {
	log.Printf("[DEBUG] Reconstruindo projeção: %s", name)

	// Guarda da regra 17: nenhuma tabela CRUD pode ser atingida pelo TRUNCATE ...
	// CASCADE de uma reconstrução. Confere o banco real a cada reconstrução, não
	// só nos testes, para que uma migration futura que esqueça a regra não
	// apague dados em silêncio.
	if err := m.client.VerificarTabelasCRUDProtegidas(m.ctx); err != nil {
		return fmt.Errorf("projeção %s: %w", name, err)
	}

	if err := m.markRebuildStart(name); err != nil {
		log.Printf("[WARN] %s: erro ao marcar início de rebuild: %v", name, err)
	}

	fail := func(cause error, format string, args ...interface{}) error {
		if resetErr := m.markRebuildFailed(name); resetErr != nil {
			log.Printf("[WARN] %s: erro ao resetar is_rebuilding após falha: %v", name, resetErr)
		}
		return fmt.Errorf(format+": %w", append(args, cause)...)
	}

	if verifyIntegrity {
		log.Printf("[SECURITY] %s: verificando integridade do ledger antes do rebuild", name)
		if err := m.verifyFullLedgerIntegrity(); err != nil {
			if errors.Is(err, ErrLedgerIntegrityCheckUnavailable) {
				return fail(err, "%s: rebuild abortado por indisponibilidade na verificação de integridade", name)
			}
			return fail(err, "%s: rebuild abortado por integridade comprometida", name)
		}
		log.Printf("[SECURITY] %s: ledger íntegro — prosseguindo com rebuild", name)
	}

	if err := projection.Rebuild(); err != nil {
		return fail(err, "erro no rebuild de %s", name)
	}

	if err := m.markRebuildComplete(name); err != nil {
		log.Printf("[WARN] %s: erro ao marcar fim de rebuild: %v", name, err)
	}

	log.Printf("[DEBUG] Projeção %s reconstruída com sucesso", name)
	return nil
}

func (m *Manager) beginRebuild(target string) error {
	m.rebuildMu.Lock()
	defer m.rebuildMu.Unlock()

	if m.rebuilding != "" {
		return fmt.Errorf("rebuild já em andamento: %s", m.rebuilding)
	}

	m.rebuilding = target
	log.Printf("[DEBUG] Rebuild lock adquirido para: %s", target)
	return nil
}

func (m *Manager) endRebuild() {
	m.rebuildMu.Lock()
	defer m.rebuildMu.Unlock()

	if m.rebuilding == "" {
		return
	}

	log.Printf("[DEBUG] Rebuild lock liberado para: %s", m.rebuilding)
	m.rebuilding = ""
}

func (m *Manager) verifyFullLedgerIntegrity() error {
	if err := m.waitForDatabaseReadiness(); err != nil {
		return fmt.Errorf("%w: %v", ErrLedgerIntegrityCheckUnavailable, err)
	}

	listCtx, cancel := context.WithTimeout(context.Background(), ledgerIntegrityListTimeout)
	defer cancel()

	aggregateIDs, err := m.eventStore.GetDistinctAggregateIDs(listCtx)
	if err != nil {
		return fmt.Errorf("erro ao listar aggregates para verificação: %w", err)
	}

	if len(aggregateIDs) == 0 {
		log.Printf("[SECURITY] Ledger vazio — nenhuma verificação necessária")
		return nil
	}

	log.Printf("[SECURITY] Verificando integridade de %d aggregate(s)", len(aggregateIDs))

	for _, aggID := range aggregateIDs {
		valid, err := m.verifyAggregateIntegrityWithRetry(aggID)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				err = fmt.Errorf(
					"timeout de %s ao verificar integridade via SQL",
					ledgerIntegrityPerAggregateTimeout,
				)
			}
			log.Printf("[SECURITY] ALERTA: aggregate %s comprometido: %v", aggID, err)
			return fmt.Errorf("aggregate %s: %w", aggID, err)
		}
		if !valid {
			return fmt.Errorf("aggregate %s: integridade inválida sem detalhes", aggID)
		}
	}

	log.Printf("[SECURITY] Verificação concluída: %d aggregate(s) íntegros", len(aggregateIDs))
	return nil
}

func (m *Manager) waitForDatabaseReadiness() error {
	deadline := time.Now().Add(ledgerIntegrityStartupGracePeriod)
	var lastErr error

	for {
		pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := m.client.DB().PingContext(pingCtx)
		pingCancel()
		if err == nil {
			return nil
		}

		lastErr = err
		if !isTemporaryDBConnectivityError(err) {
			return err
		}

		if time.Now().After(deadline) {
			return fmt.Errorf(
				"banco indisponível após %s de espera (%w)",
				ledgerIntegrityStartupGracePeriod,
				lastErr,
			)
		}

		log.Printf(
			"[WARN] Verificação de integridade aguardando banco ficar pronto: %v",
			err,
		)
		time.Sleep(ledgerIntegrityStartupPollInterval)
	}
}

func (m *Manager) verifyAggregateIntegrityWithRetry(aggID uuid.UUID) (bool, error) {
	var lastErr error

	for attempt := 1; attempt <= ledgerIntegrityMaxRetries; attempt++ {
		aggregateCtx, aggregateCancel := context.WithTimeout(context.Background(), ledgerIntegrityPerAggregateTimeout)
		valid, err := m.eventStore.VerifyLedgerIntegrity(aggregateCtx, aggID)
		aggregateCancel()
		if err == nil {
			return valid, nil
		}

		lastErr = err
		if !isTemporaryDBConnectivityError(err) || attempt == ledgerIntegrityMaxRetries {
			break
		}

		log.Printf(
			"[WARN] aggregate %s: falha temporária de conectividade na verificação de integridade (tentativa %d/%d): %v",
			aggID.String(), attempt, ledgerIntegrityMaxRetries, err,
		)
		time.Sleep(time.Duration(attempt) * ledgerIntegrityRetryBackoff)
	}

	if isTemporaryDBConnectivityError(lastErr) {
		return false, fmt.Errorf("%w: %v", ErrLedgerIntegrityCheckUnavailable, lastErr)
	}

	return false, lastErr
}

func isTemporaryDBConnectivityError(err error) bool {
	if err == nil {
		return false
	}

	msg := strings.ToLower(err.Error())
	signatures := []string{
		"connection refused",
		"connection reset",
		"broken pipe",
		"no such host",
		"network is unreachable",
		"i/o timeout",
		"connection timed out",
		"driver: bad connection",
		"invalid connection",
		"the database system is starting up",
	}

	for _, signature := range signatures {
		if strings.Contains(msg, signature) {
			return true
		}
	}

	return false
}

// ============================================================================
// Checkpoint helpers
// ============================================================================

func (m *Manager) markRebuildStart(name string) error {
	_, err := m.client.DB().Exec(`
		INSERT INTO projection_checkpoints
			(projection_name, last_processed_event_id, last_processed_at, events_processed, is_rebuilding, rebuild_started_at)
		VALUES ($1, 0, CURRENT_TIMESTAMP, 0, TRUE, CURRENT_TIMESTAMP)
		ON CONFLICT (projection_name) DO UPDATE SET
			last_processed_event_id = 0,
			last_processed_at       = CURRENT_TIMESTAMP,
			events_processed        = 0,
			is_rebuilding           = TRUE,
			rebuild_started_at      = CURRENT_TIMESTAMP
	`, name)
	return err
}

func (m *Manager) markRebuildComplete(name string) error {
	var maxID int64
	err := m.client.DB().QueryRow(`SELECT COALESCE(MAX(id), 0) FROM spuri_ledger`).Scan(&maxID)
	if err != nil {
		return err
	}

	_, err = m.client.DB().Exec(`
		INSERT INTO projection_checkpoints
			(projection_name, last_processed_event_id, last_processed_at, is_rebuilding)
		VALUES ($1, $2, CURRENT_TIMESTAMP, FALSE)
		ON CONFLICT (projection_name) DO UPDATE SET
			last_processed_event_id = $2,
			last_processed_at       = CURRENT_TIMESTAMP,
			is_rebuilding           = FALSE
	`, name, maxID)
	return err
}

func (m *Manager) markRebuildFailed(name string) error {
	_, err := m.client.DB().Exec(`
		INSERT INTO projection_checkpoints
			(projection_name, last_processed_event_id, last_processed_at, is_rebuilding)
		VALUES ($1, 0, CURRENT_TIMESTAMP, FALSE)
		ON CONFLICT (projection_name) DO UPDATE SET
			is_rebuilding     = FALSE,
			last_processed_at = CURRENT_TIMESTAMP
	`, name)
	return err
}

func (m *Manager) logProjectionError(name string, errMsg string) {
	_, err := m.client.DB().Exec(`
		INSERT INTO projection_errors (projection_name, error_message, occurred_at)
		VALUES ($1, $2, CURRENT_TIMESTAMP)
		ON CONFLICT DO NOTHING
	`, name, errMsg)
	if err != nil {
		log.Printf("[WARN] Erro ao registrar falha de projeção %s: %v", name, err)
	}
}

// ============================================================================
// Event fetch
// ============================================================================

func (m *Manager) getNewEvents(fromID int64) ([]db.Event, error) {
	if fromID < 0 {
		fromID = 0
	}
	limit := db.ValidateLimit(m.batchSize)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, err := m.client.DB().QueryContext(ctx, `
		SELECT id, event_id, aggregate_id, aggregate_type, event_type,
			event_version, payload, metadata, occurred_at, recorded_at,
			ledger_hash, previous_hash
		FROM spuri_ledger
		WHERE id > $1
		ORDER BY id ASC
		LIMIT $2`,
		fromID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("erro na query: %w", err)
	}
	defer rows.Close()

	var events []db.Event
	for rows.Next() {
		var event db.Event
		var prevHash sql.NullString
		if err := rows.Scan(
			&event.ID, &event.EventID, &event.AggregateID, &event.AggregateType,
			&event.EventType, &event.EventVersion, &event.Payload, &event.Metadata,
			&event.OccurredAt, &event.RecordedAt, &event.LedgerHash, &prevHash,
		); err != nil {
			return nil, fmt.Errorf("erro ao scan: %w", err)
		}
		if prevHash.Valid {
			event.PreviousHash = &prevHash.String
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

// ============================================================================
// Status / introspection
// ============================================================================

func (m *Manager) IsProjectionRegistered(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.projections[name]
	return ok
}

func (m *Manager) GetProjectionStatus(name string) (map[string]interface{}, error) {
	m.mu.Lock()
	projection, ok := m.projections[name]
	m.mu.Unlock()

	if !ok {
		return nil, fmt.Errorf("projeção não encontrada: %s", name)
	}

	lastID, err := projection.GetLastProcessedEventID()
	if err != nil {
		return nil, fmt.Errorf("erro ao obter checkpoint: %w", err)
	}

	var maxID int64
	_ = m.client.DB().QueryRow(`SELECT COALESCE(MAX(id), 0) FROM spuri_ledger`).Scan(&maxID)

	_, isTransactional := projection.(TransactionalProjection)

	return map[string]interface{}{
		"name":              name,
		"last_processed_id": lastID,
		"ledger_max_id":     maxID,
		"lag":               maxID - lastID,
		"transactional":     isTransactional,
	}, nil
}

// RegisteredProjections devolve uma cópia das projeções registradas, por nome.
// Usado pelos testes da regra 18 (tabelas declaradas por projeção).
func (m *Manager) RegisteredProjections() map[string]Projection {
	m.mu.Lock()
	defer m.mu.Unlock()
	copia := make(map[string]Projection, len(m.projections))
	for nome, p := range m.projections {
		copia[nome] = p
	}
	return copia
}

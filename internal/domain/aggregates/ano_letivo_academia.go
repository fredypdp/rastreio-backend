package aggregates

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// AnoLetivoAcademia — Parte 2B, entrega 2B-4
// ============================================================================
//
// O ano letivo de uma academia é PROVA de um fato e condiciona a validade das
// notas e das faltas (e finalizar fecha as contas do ano): por isso continua em
// event sourcing, mesmo depois de a academia sair do ledger. Antes ele vivia
// dentro do agregado Academia; agora tem agregado próprio.
//
//   - Tipo de agregado: "AnoLetivoAcademia".
//   - ID determinístico, derivado do ID da academia (AnoLetivoAcademiaID): cada
//     academia tem exatamente um fluxo de eventos de ano letivo, sem precisar de
//     tabela para achar o ID.
//   - Mesmos nomes de evento e mesmo conteúdo de antes (inclui o CodigoAcademia
//     do momento) mais AcademiaID, para a projeção não depender de busca.
//   - Os eventos antigos ficam congelados dentro dos fluxos do agregado
//     "Academia" (não há academias em produção: nada se migra) e a projeção do
//     ano letivo consome os dois tipos de agregado.

// AggregateAnoLetivoAcademia é o tipo de agregado do ano letivo da academia.
const AggregateAnoLetivoAcademia = "AnoLetivoAcademia"

var reAnoLetivo = regexp.MustCompile(`^\d{4}_\d{4}$`)

// AnoLetivoAcademiaID deriva, do ID da academia, o ID do agregado do ano letivo.
func AnoLetivoAcademiaID(academiaID uuid.UUID) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("spuri:ano-letivo-academia:"+academiaID.String()))
}

// AnoLetivoAcademia guarda o ano letivo ativo da academia e o histórico dos
// anos já definidos. nil em AnoLetivo = sem ano letivo configurado (qualquer
// registro é bloqueado nesse estado).
type AnoLetivoAcademia struct {
	BaseAggregate

	AcademiaID     uuid.UUID
	CodigoAcademia string

	AnoLetivo       *string
	Tipo            *string // "escolar" ou "superior"
	AtivadoEm       *time.Time
	AtivadoPor      *uuid.UUID
	AnosLetivoLista []AnoLetivoHistoricoItem
}

// NewAnoLetivoAcademia cria o agregado vazio. O ID real entra por SetID.
func NewAnoLetivoAcademia() *AnoLetivoAcademia {
	return &AnoLetivoAcademia{
		BaseAggregate: BaseAggregate{
			ID:                uuid.Nil,
			Version:           0,
			UncommittedEvents: []DomainEvent{},
		},
		AnosLetivoLista: []AnoLetivoHistoricoItem{},
	}
}

// NovoAnoLetivoDaAcademia cria o agregado, já com o ID derivado da academia.
func NovoAnoLetivoDaAcademia(academiaID uuid.UUID, codigoAcademia string) *AnoLetivoAcademia {
	a := NewAnoLetivoAcademia()
	a.ID = AnoLetivoAcademiaID(academiaID)
	a.AcademiaID = academiaID
	a.CodigoAcademia = codigoAcademia
	return a
}

func (a *AnoLetivoAcademia) GetType() string { return AggregateAnoLetivoAcademia }

func (a *AnoLetivoAcademia) Apply(event DomainEvent) error {
	switch event.GetEventType() {
	case "AnoLetivoAcademiaDefinido":
		return a.applyDefinido(event)
	case "AnoLetivoAcademiaFinalizado":
		return a.applyFinalizado(event)
	default:
		return fmt.Errorf("tipo de evento desconhecido: %s", event.GetEventType())
	}
}

func validarAnoETipoLetivo(anoLetivo, tipo string) (string, error) {
	if !reAnoLetivo.MatchString(anoLetivo) {
		return "", fmt.Errorf("formato inválido: use YYYY_YYYY (ex: 2025_2026)")
	}
	var anoInicio, anoFim int
	fmt.Sscanf(anoLetivo[:4], "%d", &anoInicio)
	fmt.Sscanf(anoLetivo[5:], "%d", &anoFim)
	if anoFim != anoInicio+1 {
		return "", fmt.Errorf("ano letivo deve ser de um ano para o seguinte (ex: 2025_2026)")
	}
	tipo = strings.TrimSpace(strings.ToLower(tipo))
	if tipo != "escolar" && tipo != "superior" {
		return "", fmt.Errorf("tipo deve ser 'escolar' ou 'superior'")
	}
	return tipo, nil
}

// Definir registra a definição (ou atualização) do ano letivo ativo.
func (a *AnoLetivoAcademia) Definir(anoLetivo, tipo string, definidoPor uuid.UUID) error {
	tipo, err := validarAnoETipoLetivo(anoLetivo, tipo)
	if err != nil {
		return err
	}
	now := time.Now()

	lista := make([]AnoLetivoHistoricoItem, len(a.AnosLetivoLista))
	copy(lista, a.AnosLetivoLista)
	if !containsAnoLetivoHistorico(lista, anoLetivo) {
		lista = append(lista, AnoLetivoHistoricoItem{AnoLetivo: anoLetivo, Tipo: tipo, DefinidoPor: definidoPor, DefinidoEm: now})
	}

	event := &AnoLetivoAcademiaDefinidoEvent{
		BaseEvent:       BaseEvent{EventType: "AnoLetivoAcademiaDefinido", AggregateID: a.ID},
		AcademiaID:      a.AcademiaID,
		CodigoAcademia:  a.CodigoAcademia,
		AnoLetivo:       anoLetivo,
		Tipo:            tipo,
		DefinidoPor:     definidoPor,
		DefinidoEm:      now,
		AnosLetivoLista: lista,
	}
	a.RaiseEvent(event)
	return a.Apply(event)
}

// Finalizar registra, de forma auditável, que a academia declarou o
// encerramento de um ano letivo por tipo.
func (a *AnoLetivoAcademia) Finalizar(anoLetivo, tipo string, finalizadoPor uuid.UUID, observacao string) error {
	tipo, err := validarAnoETipoLetivo(anoLetivo, tipo)
	if err != nil {
		return err
	}
	event := &AnoLetivoAcademiaFinalizadoEvent{
		BaseEvent:      BaseEvent{EventType: "AnoLetivoAcademiaFinalizado", AggregateID: a.ID},
		AcademiaID:     a.AcademiaID,
		CodigoAcademia: a.CodigoAcademia,
		AnoLetivo:      anoLetivo,
		Tipo:           tipo,
		FinalizadoPor:  finalizadoPor,
		FinalizadoEm:   time.Now(),
		Observacao:     strings.TrimSpace(observacao),
	}
	a.RaiseEvent(event)
	return a.Apply(event)
}

func (a *AnoLetivoAcademia) applyDefinido(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyDefinido: marshal error: %w", err)
	}
	var ev AnoLetivoAcademiaDefinidoEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyDefinido: unmarshal error: %w", err)
	}
	agora := ev.DefinidoEm
	a.AnoLetivo = &ev.AnoLetivo
	a.Tipo = &ev.Tipo
	a.AtivadoEm = &agora
	a.AtivadoPor = &ev.DefinidoPor
	a.AnosLetivoLista = ev.AnosLetivoLista
	if ev.AcademiaID != uuid.Nil {
		a.AcademiaID = ev.AcademiaID
	}
	if ev.CodigoAcademia != "" {
		a.CodigoAcademia = ev.CodigoAcademia
	}
	return nil
}

func (a *AnoLetivoAcademia) applyFinalizado(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyFinalizado: marshal error: %w", err)
	}
	var ev AnoLetivoAcademiaFinalizadoEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyFinalizado: unmarshal error: %w", err)
	}
	if ev.AnoLetivo == "" || ev.Tipo == "" {
		return fmt.Errorf("applyFinalizado: AnoLetivo/Tipo ausentes no payload")
	}
	if ev.AcademiaID != uuid.Nil {
		a.AcademiaID = ev.AcademiaID
	}
	if ev.CodigoAcademia != "" {
		a.CodigoAcademia = ev.CodigoAcademia
	}
	return nil
}

// AnoLetivoAcademiaDefinidoEvent registra a definição ou atualização do ano
// letivo ativo de uma academia específica. AcademiaID é novo (2B-4); nos eventos
// antigos, gravados dentro do fluxo da Academia, o ID da academia é o próprio
// AggregateID.
type AnoLetivoAcademiaDefinidoEvent struct {
	BaseEvent
	AcademiaID      uuid.UUID
	CodigoAcademia  string
	AnoLetivo       string // ex: "2025_2026"
	Tipo            string // "escolar" ou "superior"
	DefinidoPor     uuid.UUID
	DefinidoEm      time.Time
	AnosLetivoLista []AnoLetivoHistoricoItem
}

func (e *AnoLetivoAcademiaDefinidoEvent) GetPayload() interface{} { return e }
func (e *AnoLetivoAcademiaDefinidoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

// AnoLetivoAcademiaFinalizadoEvent registra a declaração de encerramento de um
// ano letivo feita pela própria academia.
type AnoLetivoAcademiaFinalizadoEvent struct {
	BaseEvent
	AcademiaID     uuid.UUID
	CodigoAcademia string
	AnoLetivo      string
	Tipo           string
	FinalizadoPor  uuid.UUID
	FinalizadoEm   time.Time
	Observacao     string
}

func (e *AnoLetivoAcademiaFinalizadoEvent) GetPayload() interface{} { return e }
func (e *AnoLetivoAcademiaFinalizadoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

// AnoLetivoHistoricoItem é um item da lista de anos letivos já definidos.
type AnoLetivoHistoricoItem struct {
	AnoLetivo   string    `json:"ano_letivo"`
	Tipo        string    `json:"tipo"`
	DefinidoPor uuid.UUID `json:"definido_por"`
	DefinidoEm  time.Time `json:"definido_em"`
}

func containsAnoLetivoHistorico(lista []AnoLetivoHistoricoItem, anoLetivo string) bool {
	for _, item := range lista {
		if item.AnoLetivo == anoLetivo {
			return true
		}
	}
	return false
}

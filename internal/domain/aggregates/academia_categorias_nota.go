package aggregates

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// Categorias de nota: LEGADO de replay (Tarefa 139, Parte 2B, entrega 2B-1)
// ============================================================================
//
// As categorias de nota passaram a CRUD (internal/cadastros, tabela
// projection_categorias_nota, com auditoria em auditoria_crud). O agregado
// Academia NÃO tem mais comandos para criar ou remover categorias, e os eventos
// CategoriaNotaAdicionada/CategoriaNotaRemovida saíram da whitelist: nada novo
// é gravado. Os applies e os structs abaixo ficam SÓ para o replay de streams
// antigos de Academia que já os contenham — o ledger é imutável, e um tipo de
// evento desconhecido faria o carregamento da academia inteira falhar.

// ============================================================================
// Apply handler
// ============================================================================

func (a *Academia) applyCategoriaNotaAdicionada(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyCategoriaNotaAdicionada: marshal error: %w", err)
	}
	var ev CategoriaNotaAdicionadaEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyCategoriaNotaAdicionada: unmarshal error: %w", err)
	}
	if ev.Codigo == "" {
		return fmt.Errorf("applyCategoriaNotaAdicionada: Codigo vazio no payload")
	}
	a.CategoriasNota = append(a.CategoriasNota, ev.Codigo)
	return nil
}

func (a *Academia) applyCategoriaNotaRemovida(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyCategoriaNotaRemovida: marshal error: %w", err)
	}
	var ev CategoriaNotaRemovidaEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyCategoriaNotaRemovida: unmarshal error: %w", err)
	}
	if ev.Codigo == "" {
		return fmt.Errorf("applyCategoriaNotaRemovida: Codigo vazio no payload")
	}

	if len(a.CategoriasNota) == 0 {
		return nil
	}
	nova := make([]string, 0, len(a.CategoriasNota))
	for _, c := range a.CategoriasNota {
		if c != ev.Codigo {
			nova = append(nova, c)
		}
	}
	a.CategoriasNota = nova
	return nil
}

// ============================================================================
// Evento
// ============================================================================

// CategoriaNotaAdicionadaEvent — emitido ao adicionar uma categoria de nota.
// EventType: "CategoriaNotaAdicionada" (canônico — não alterar).
type CategoriaNotaAdicionadaEvent struct {
	BaseEvent
	CodigoAcademia string
	Codigo         string
	Nome           string
	Descricao      *string
	AnosAcademicos []string
	AdicionadoPor  uuid.UUID
	CreatedAt      time.Time
}

func (e *CategoriaNotaAdicionadaEvent) GetPayload() interface{} { return e }
func (e *CategoriaNotaAdicionadaEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type CategoriaNotaRemovidaEvent struct {
	BaseEvent
	CodigoAcademia string
	Codigo         string
	RemovidoPor    uuid.UUID
	CreatedAt      time.Time
}

func (e *CategoriaNotaRemovidaEvent) GetPayload() interface{} { return e }
func (e *CategoriaNotaRemovidaEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

package aggregates

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"spuri/internal/utils"

	"github.com/google/uuid"
)

// Plano de Atualizações 2, Parte 9 — documento de identificação. Cada pessoa tem
// BI OU passaporte, nunca os dois no mesmo papel. O passaporte é o único
// documento equivalente ao BI. O do estudante é estado do ledger; o do
// encarregado pertence à CONTA dele (tabela), uma vez só.
const (
	TipoDocumentoBI         = "bi"
	TipoDocumentoPassaporte = "passaporte"

	// Campos de arquivo no multipart e chaves em Documentos.
	CampoArquivoBIEstudante           = "bi_estudante"
	CampoArquivoPassaporteEstudante   = "passaporte_estudante"
	CampoArquivoBIEncarregado         = "bi_encarregado"
	CampoArquivoPassaporteEncarregado = "passaporte_encarregado"
)

// DocumentoIdentificacao é o documento da conta do encarregado.
type DocumentoIdentificacao struct {
	Tipo    string              `json:"tipo"`
	Numero  string              `json:"numero"`
	Arquivo *DocumentoMatricula `json:"arquivo,omitempty"`
}

// Completo diz se há número E arquivo.
func (d *DocumentoIdentificacao) Completo() bool {
	return d != nil && strings.TrimSpace(d.Numero) != "" && d.Arquivo != nil && d.Arquivo.TemReferenciaArquivo()
}

// NormalizarNumeroDocumento valida e normaliza o número conforme o tipo.
func NormalizarNumeroDocumento(tipo, numero string) (string, error) {
	n := strings.TrimSpace(numero)
	switch tipo {
	case TipoDocumentoBI:
		// O servidor nunca impôs um formato ao BI: só o que cabe na coluna.
		if n == "" || len(n) > 50 {
			return "", fmt.Errorf("número do bilhete de identidade é obrigatório (até 50 caracteres)")
		}
	case TipoDocumentoPassaporte:
		n = utils.NormalizarPassaporte(n)
		if err := utils.ValidatePassaporte(n); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("tipo de documento inválido: use bi ou passaporte")
	}
	return n, nil
}

// EncarregadoDocumentoDefinidoEvent é um comando CRUD (vira linha de auditoria;
// nunca vai para o ledger).
type EncarregadoDocumentoDefinidoEvent struct {
	BaseEvent
	Documento   DocumentoIdentificacao
	DefinidoPor *uuid.UUID
	DefinidoEm  time.Time
}

func (e *EncarregadoDocumentoDefinidoEvent) GetPayload() interface{} { return e }
func (e *EncarregadoDocumentoDefinidoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

// DefinirDocumento grava ou substitui o documento do encarregado. Número sem
// arquivo (ou o contrário) é recusado.
func (e *Encarregado) DefinirDocumento(tipo, numero string, arquivo DocumentoMatricula, por *uuid.UUID) error {
	if e.Status == StatusContaDeletado {
		return fmt.Errorf("conta indisponível")
	}
	n, err := NormalizarNumeroDocumento(tipo, numero)
	if err != nil {
		return err
	}
	if !arquivo.TemReferenciaArquivo() {
		return fmt.Errorf("o documento em PDF é obrigatório junto do número")
	}
	return e.levantarDocumento(DocumentoIdentificacao{Tipo: tipo, Numero: n, Arquivo: &arquivo}, por)
}

// RegistrarNumeroSemArquivo é exclusivo do cadastro "pendente de documentos"
// (lote sem PDFs): guarda o número para o encarregado ser achado por ele; o
// documento fica incompleto até o PDF ser enviado.
func (e *Encarregado) RegistrarNumeroSemArquivo(tipo, numero string, por *uuid.UUID) error {
	if e.Documento != nil {
		return fmt.Errorf("o encarregado já tem documento")
	}
	n, err := NormalizarNumeroDocumento(tipo, numero)
	if err != nil {
		return err
	}
	return e.levantarDocumento(DocumentoIdentificacao{Tipo: tipo, Numero: n}, por)
}

func (e *Encarregado) levantarDocumento(doc DocumentoIdentificacao, por *uuid.UUID) error {
	ev := &EncarregadoDocumentoDefinidoEvent{
		BaseEvent: BaseEvent{EventType: "EncarregadoDocumentoDefinido", AggregateID: e.ID},
		Documento: doc, DefinidoPor: por, DefinidoEm: time.Now(),
	}
	e.RaiseEvent(ev)
	return e.Apply(ev)
}

package projections

// Remetentes de comunicação: CRUD desde a Parte 21 (regra 17). Aqui ficam só as
// consultas; a tabela mantém o nome histórico e nunca é reconstruída.

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"spuri/internal/db"
)

type RemetenteComunicacaoProjection struct{ client *db.Client }

func NewRemetenteComunicacaoProjection(c *db.Client) *RemetenteComunicacaoProjection {
	return &RemetenteComunicacaoProjection{c}
}

// RemetenteComunicacaoDTO é a representação PÚBLICA (usada nas respostas
// HTTP de "listar remetentes"). Nunca inclui o token de API — apenas o
// indicador booleano TokenConfigurado.
type RemetenteComunicacaoDTO struct {
	ID                 uuid.UUID `json:"id"`
	Provedor           string    `json:"provedor"`
	Identificador      string    `json:"identificador"`
	TokenConfigurado   bool      `json:"token_configurado"`
	ConfiguradoPor     uuid.UUID `json:"configurado_por"`
	ConfiguradoPorTipo string    `json:"configurado_por_tipo"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// RemetenteComunicacaoCredenciais é a representação INTERNA usada apenas
// pelo fluxo de envio de mensagem (comunicacao_handlers.go), para decifrar
// o token e chamar o provedor. Nunca é serializada numa resposta HTTP.
type RemetenteComunicacaoCredenciais struct {
	Identificador   string
	TokenAPICifrado string
}

const remetenteComunicacaoCols = `id,provedor,identificador,configurado_por,configurado_por_tipo,created_at,updated_at`

func (p *RemetenteComunicacaoProjection) scan(row interface{ Scan(...interface{}) error }) (*RemetenteComunicacaoDTO, error) {
	var d RemetenteComunicacaoDTO
	if err := row.Scan(&d.ID, &d.Provedor, &d.Identificador, &d.ConfiguradoPor, &d.ConfiguradoPorTipo, &d.CreatedAt, &d.UpdatedAt); err != nil {
		return nil, err
	}
	d.TokenConfigurado = true
	return &d, nil
}

// GetByProvedor devolve a representação pública (sem token) do remetente
// configurado para o provedor, ou nil se ainda não houver nenhum.
func (p *RemetenteComunicacaoProjection) GetByProvedor(provedor string) (*RemetenteComunicacaoDTO, error) {
	d, err := p.scan(p.client.DB().QueryRow(`SELECT `+remetenteComunicacaoCols+` FROM projection_remetentes_comunicacao WHERE provedor=$1`, provedor))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return d, err
}

// GetCredenciaisByProvedor devolve o identificador e o token AINDA
// CIFRADO do remetente configurado para o provedor, ou nil se ainda não
// houver nenhum. Uso exclusivo do fluxo de envio — nunca expor em resposta
// HTTP.
func (p *RemetenteComunicacaoProjection) GetCredenciaisByProvedor(provedor string) (*RemetenteComunicacaoCredenciais, error) {
	var c RemetenteComunicacaoCredenciais
	err := p.client.DB().QueryRow(`SELECT identificador, token_api_cifrado FROM projection_remetentes_comunicacao WHERE provedor=$1`, provedor).Scan(&c.Identificador, &c.TokenAPICifrado)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// List devolve todos os remetentes configurados (no máximo dois: um por
// provedor), ordenados por provedor.
func (p *RemetenteComunicacaoProjection) List() ([]RemetenteComunicacaoDTO, error) {
	rows, err := p.client.DB().Query(`SELECT ` + remetenteComunicacaoCols + ` FROM projection_remetentes_comunicacao ORDER BY provedor`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RemetenteComunicacaoDTO{}
	for rows.Next() {
		d, err := p.scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listar remetentes de comunicação: %w", err)
	}
	return out, nil
}

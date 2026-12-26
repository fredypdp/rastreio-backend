package projections

// Histórico de comunicação: CRUD desde a Parte 21 (regra 17). Aqui ficam só as
// consultas; a tabela mantém o nome histórico e nunca é reconstruída.

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"spuri/internal/db"
)

type MensagemComunicacaoProjection struct{ client *db.Client }

func NewMensagemComunicacaoProjection(c *db.Client) *MensagemComunicacaoProjection {
	return &MensagemComunicacaoProjection{c}
}

type MensagemComunicacaoDTO struct {
	ID                 uuid.UUID            `json:"id"`
	Canal              string               `json:"canal"`
	Evento             *int                 `json:"evento,omitempty"`
	Destinatario       string               `json:"destinatario"`
	Assunto            string               `json:"assunto,omitempty"`
	Conteudo           string               `json:"conteudo"`
	ProvedorTentado1   string               `json:"provedor_tentado_1"`
	ProvedorTentado2   string               `json:"provedor_tentado_2,omitempty"`
	ProvedorUtilizado  string               `json:"provedor_utilizado,omitempty"`
	Status             string               `json:"status"`
	MensagemExternaID  string               `json:"mensagem_externa_id,omitempty"`
	DetalhesTentativas []tentativaHistorico `json:"detalhes_tentativas"`
	EnviadoPor         uuid.UUID            `json:"enviado_por"`
	EnviadoPorTipo     string               `json:"enviado_por_tipo"`
	CodigoAcademia     string               `json:"codigo_academia,omitempty"`
	Pagador            string               `json:"pagador"`
	Segmentos          int                  `json:"segmentos"`
	Custo              *string              `json:"custo"`
	CreatedAt          time.Time            `json:"created_at"`
}

type tentativaHistorico struct {
	Provedor          string `json:"provedor"`
	Sucesso           bool   `json:"sucesso"`
	MensagemExternaID string `json:"mensagem_externa_id,omitempty"`
	ErroCodigo        string `json:"erro_codigo,omitempty"`
	ErroMensagem      string `json:"erro_mensagem,omitempty"`
}

const mensagemComunicacaoCols = `id,canal,evento,destinatario,coalesce(assunto,''),conteudo,coalesce(provedor_tentado_1,''),coalesce(provedor_tentado_2,''),coalesce(provedor_utilizado,''),status,coalesce(mensagem_externa_id,''),detalhes_tentativas,enviado_por,enviado_por_tipo,coalesce(codigo_academia,''),pagador,segmentos,custo::text,created_at`

func (p *MensagemComunicacaoProjection) scan(row interface{ Scan(...interface{}) error }) (*MensagemComunicacaoDTO, error) {
	var d MensagemComunicacaoDTO
	var detalhesRaw []byte
	if err := row.Scan(&d.ID, &d.Canal, &d.Evento, &d.Destinatario, &d.Assunto, &d.Conteudo, &d.ProvedorTentado1, &d.ProvedorTentado2,
		&d.ProvedorUtilizado, &d.Status, &d.MensagemExternaID, &detalhesRaw, &d.EnviadoPor, &d.EnviadoPorTipo, &d.CodigoAcademia,
		&d.Pagador, &d.Segmentos, &d.Custo, &d.CreatedAt); err != nil {
		return nil, err
	}
	if len(detalhesRaw) > 0 {
		if err := json.Unmarshal(detalhesRaw, &d.DetalhesTentativas); err != nil {
			return nil, err
		}
	}
	return &d, nil
}

// MensagemComunicacaoListFiltro controla a listagem. CodigoAcademia restringe à
// academia (vazio só é usado por administradores).
type MensagemComunicacaoListFiltro struct {
	CodigoAcademia string
	Canal          string
	Limit          int
	Offset         int
}

// List devolve as mensagens mais recentes primeiro.
func (p *MensagemComunicacaoProjection) List(filtro MensagemComunicacaoListFiltro) ([]MensagemComunicacaoDTO, int, error) {
	condicoes := []string{}
	args := []interface{}{}
	if filtro.CodigoAcademia != "" {
		args = append(args, filtro.CodigoAcademia)
		condicoes = append(condicoes, fmt.Sprintf("codigo_academia = $%d", len(args)))
	}
	if filtro.Canal != "" {
		args = append(args, filtro.Canal)
		condicoes = append(condicoes, fmt.Sprintf("canal = $%d", len(args)))
	}
	where := ""
	if len(condicoes) > 0 {
		where = "WHERE " + strings.Join(condicoes, " AND ")
	}
	var total int
	if err := p.client.DB().QueryRow("SELECT COUNT(*) FROM projection_mensagens_comunicacao "+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("contar mensagens de comunicação: %w", err)
	}
	args = append(args, filtro.Limit, filtro.Offset)
	query := fmt.Sprintf(`SELECT %s FROM projection_mensagens_comunicacao %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		mensagemComunicacaoCols, where, len(args)-1, len(args))
	rows, err := p.client.DB().Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listar mensagens de comunicação: %w", err)
	}
	defer rows.Close()
	out := []MensagemComunicacaoDTO{}
	for rows.Next() {
		d, err := p.scan(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("listar mensagens de comunicação: %w", err)
	}
	return out, total, nil
}

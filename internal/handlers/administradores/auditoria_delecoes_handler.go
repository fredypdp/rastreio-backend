package administradores

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"spuri/internal/handlers/apoio"
	"spuri/internal/utils"
)

// deletionEventTypes — os 3 tipos de evento que representam uma deleção
// lógica no sistema (Tarefa 73). Mantido em um único lugar para evitar
// divergência entre este handler e internal/db/safe_queries.go.
var deletionEventTypes = map[string]string{
	"academia":      "AcademiaDeletada",
	"administrador": "AdminDeletado",
	"estudante":     "EstudanteDeletado",
}

// deletionPayload — campos comuns aos 3 eventos de deleção (ver
// AcademiaDeletadaEvent/AdminDeletadoEvent/EstudanteDeletadoEvent). Academia
// também grava CodigoAcademia no payload; os outros dois não guardam o
// identificador legível no payload — por isso o enriquecimento abaixo
// consulta a projeção correspondente (que sobrevive à deleção lógica).
type deletionPayload struct {
	CodigoAcademia string    `json:"CodigoAcademia"`
	Motivo         string    `json:"Motivo"`
	DeletadoPor    uuid.UUID `json:"DeletadoPor"`
	DeletedAt      time.Time `json:"DeletedAt"`
}

// ListarAuditoriaDelecoes — Tarefa 73/2. Endpoint dedicado de auditoria: lista
// as deleções lógicas (Academia/Administrador/Estudante) diretamente do
// spuri_ledger, mais recentes primeiro. Este é o único lugar pensado para
// consultar entidades deletadas — as listagens gerais (ListarTodasAcademias,
// ListarEstudantes, ListarTodosAdmins) agora excluem status='deletado'.
//
// GET /dominis/auditoria/delecoes?tipo=academia|administrador|estudante&limit=&offset=
// tipo é opcional; sem ele, traz os 3 tipos juntos, ordenados por data.
func ListarAuditoriaDelecoes(c *gin.Context) {
	limit, offset := apoio.GetPaginationParams(c)

	var eventTypes []string
	if tipo := c.Query("tipo"); tipo != "" {
		et, ok := deletionEventTypes[tipo]
		if !ok {
			utils.RespondWithValidationError(c, fmt.Errorf("tipo inválido: valores aceitos são academia, administrador ou estudante"))
			return
		}
		eventTypes = []string{et}
	} else {
		eventTypes = []string{
			deletionEventTypes["academia"],
			deletionEventTypes["administrador"],
			deletionEventTypes["estudante"],
		}
	}

	repository := apoio.GetRepository(c)
	// Mesmas ações, duas fontes (2B-4): o ledger guarda as deleções antigas e as
	// de quem ainda é event sourcing (estudante); o que já saiu do ledger
	// (administrador, depois academia) grava a deleção em auditoria_crud.
	events, err := repository.GetEventsByTypes(eventTypes, limit+offset, 0)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	doCRUD, err := delecoesDaAuditoriaCRUD(c, eventTypes, limit+offset)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}

	var todas []delecaoRegistrada
	for _, event := range events {
		var payload deletionPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			// Não deixa um evento malformado quebrar a listagem inteira.
			continue
		}
		todas = append(todas, delecaoRegistrada{
			EventID: event.EventID.String(), EntidadeID: event.AggregateID, Tipo: event.EventType,
			Codigo: payload.CodigoAcademia, Motivo: payload.Motivo, DeletadoPor: payload.DeletadoPor, DeletadoEm: payload.DeletedAt,
		})
	}
	todas = append(todas, doCRUD...)
	sort.SliceStable(todas, func(i, j int) bool { return todas[i].DeletadoEm.After(todas[j].DeletadoEm) })
	if offset >= len(todas) {
		todas = nil
	} else {
		todas = todas[offset:]
	}
	if len(todas) > limit {
		todas = todas[:limit]
	}

	academiaProj := apoio.GetAcademiaProjection(c)
	adminProj := apoio.GetAdminProjection(c)
	estudanteProj := apoio.GetEstudanteProjection(c)

	resultado := make([]gin.H, 0, len(todas))
	for _, d := range todas {
		payload := deletionPayload{CodigoAcademia: d.Codigo, Motivo: d.Motivo, DeletadoPor: d.DeletadoPor, DeletedAt: d.DeletadoEm}
		event := struct {
			EventID     string
			AggregateID uuid.UUID
			EventType   string
		}{d.EventID, d.EntidadeID, d.Tipo}

		item := gin.H{
			"event_id":     event.EventID,
			"entidade_id":  event.AggregateID,
			"motivo":       payload.Motivo,
			"deletado_por": payload.DeletadoPor,
			"deletado_em":  payload.DeletedAt,
		}

		switch event.EventType {
		case "AcademiaDeletada":
			item["tipo_entidade"] = "academia"
			item["identificador"] = payload.CodigoAcademia
			if aca, err := academiaProj.GetByID(event.AggregateID); err == nil && aca != nil {
				item["nome"] = aca.Nome
			}
			if executor, err := adminProj.GetByID(payload.DeletadoPor); err == nil && executor != nil {
				item["deletado_por_nome"] = executor.Nome
				item["deletado_por_email"] = executor.Email
			}

		case "AdminDeletado":
			item["tipo_entidade"] = "administrador"
			if adm, err := adminProj.GetByID(event.AggregateID); err == nil && adm != nil {
				item["identificador"] = adm.Email
				item["nome"] = adm.Nome
				item["role"] = adm.Role
			}
			if executor, err := adminProj.GetByID(payload.DeletadoPor); err == nil && executor != nil {
				item["deletado_por_nome"] = executor.Nome
				item["deletado_por_email"] = executor.Email
			}

		case "EstudanteDeletado":
			item["tipo_entidade"] = "estudante"
			if est, err := estudanteProj.GetByID(event.AggregateID); err == nil && est != nil {
				item["identificador"] = est.CodigoEstudante
				item["nome"] = est.Nome
			}
			// Tarefa 98: até então, estudante era sempre autodeleção
			// (deletado_por == entidade_id). Agora a academia que cadastrou
			// o estudante também pode deletar a conta dele enquanto
			// vinculado — nesse caso deletado_por é o ID da academia, não
			// do próprio estudante.
			if payload.DeletadoPor == event.AggregateID {
				item["deletado_por_tipo"] = "estudante"
			} else if executor, err := academiaProj.GetByID(payload.DeletadoPor); err == nil && executor != nil {
				item["deletado_por_tipo"] = "academia"
				item["deletado_por_nome"] = executor.Nome
				item["deletado_por_codigo_academia"] = executor.CodigoAcademia
			}
		}

		resultado = append(resultado, item)
	}

	c.JSON(http.StatusOK, gin.H{
		"delecoes": resultado,
		"total":    len(resultado),
		"limit":    limit,
		"offset":   offset,
	})
}

// delecaoRegistrada é uma deleção lógica vinda de qualquer das duas fontes.
type delecaoRegistrada struct {
	EventID     string
	EntidadeID  uuid.UUID
	Tipo        string // nome do evento/ação: AcademiaDeletada, AdminDeletado, EstudanteDeletado
	Codigo      string
	Motivo      string
	DeletadoPor uuid.UUID
	DeletadoEm  time.Time
}

// delecoesDaAuditoriaCRUD lê, em auditoria_crud, as deleções dos agregados que
// já saíram do ledger. O id da linha de auditoria faz o papel do event_id.
func delecoesDaAuditoriaCRUD(c *gin.Context, acoes []string, limite int) ([]delecaoRegistrada, error) {
	client := apoio.GetDBClient(c)
	if client == nil {
		return nil, nil
	}
	linhas, err := client.DB().QueryContext(c.Request.Context(), `
		SELECT audit_id::text, entidade_id, acao, motivo, ocorrido_em,
		       COALESCE(depois->'comando'->>'DeletadoPor', depois->>'deletado_por', ''),
		       COALESCE(depois->'comando'->>'DeletedAt', ''),
		       COALESCE(depois->'comando'->>'CodigoAcademia', depois->>'codigo_academia', '')
		  FROM auditoria_crud
		 WHERE acao = ANY($1)
		 ORDER BY id DESC
		 LIMIT $2`, pq.Array(acoes), limite)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	var out []delecaoRegistrada
	for linhas.Next() {
		var d delecaoRegistrada
		var entidade, por, quando string
		var ocorrido time.Time
		if err := linhas.Scan(&d.EventID, &entidade, &d.Tipo, &d.Motivo, &ocorrido, &por, &quando, &d.Codigo); err != nil {
			return nil, err
		}
		id, err := uuid.Parse(entidade)
		if err != nil {
			continue
		}
		d.EntidadeID = id
		d.DeletadoPor, _ = uuid.Parse(por)
		d.DeletadoEm = ocorrido
		if t, err := time.Parse(time.RFC3339Nano, quando); err == nil {
			d.DeletadoEm = t
		}
		out = append(out, d)
	}
	return out, linhas.Err()
}

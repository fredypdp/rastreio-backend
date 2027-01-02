package comunicacao

// Parte 27 — SMS agendado pela academia. O público (filtros ou pessoas e a
// citação) é guardado e só resolvido no envio; a prévia é indicativa.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/handlers/apoio"
	"spuri/internal/notificacoes"
	"spuri/internal/utils"
)

const (
	tipoTarefaAgendado = "sms_agendado"
	// Passada a tolerância sem o sistema conseguir enviar, o SMS expira.
	toleranciaEnvio = time.Hour
)

// publicoSMS é o que se guarda para resolver no momento do envio.
type publicoSMS struct {
	Filtros  filtrosCampanha `json:"filtros"`
	Usuarios []usuarioRef    `json:"usuarios,omitempty"`
	Citado   *usuarioRef     `json:"citado,omitempty"`
}

func (p publicoSMS) campanha(texto string) campanhaRequest {
	return campanhaRequest{Texto: texto, Usuarios: p.Usuarios, Filtros: p.Filtros, Citado: p.Citado}
}

type agendamentoRequest struct {
	Texto      string `json:"texto"`
	ExecutarEm string `json:"executar_em"` // AAAA-MM-DDTHH:MM, hora de Luanda
	publicoSMS
}

type agendamentoLinha struct {
	ID         uuid.UUID       `db:"id" json:"id"`
	ExecutarEm time.Time       `db:"executar_em" json:"executar_em"`
	Texto      string          `db:"texto" json:"texto"`
	Publico    json.RawMessage `db:"publico" json:"publico"`
	Estado     string          `db:"estado" json:"estado"`
	Motivo     *string         `db:"motivo" json:"motivo"`
	TotalSMS   int             `db:"total_sms" json:"total_sms"`
	Ignorados  int             `db:"ignorados" json:"ignorados"`
	CriadoEm   time.Time       `db:"criado_em" json:"criado_em"`
}

// estadoDoEnvio traduz "enviando" pelo estado das mensagens na fila: enquanto
// houver pendentes continua; depois é enviado se alguma saiu, falhou se nenhuma.
func estadoDoEnvio(tabela string) string {
	return `CASE WHEN ` + tabela + `.estado <> 'enviando' THEN ` + tabela + `.estado
		WHEN EXISTS (SELECT 1 FROM projection_mensagens_comunicacao m WHERE m.chave_idempotencia IN
			(SELECT jsonb_array_elements_text(` + tabela + `.chaves)) AND m.status IN ('pendente','enviando')) THEN 'enviando'
		WHEN EXISTS (SELECT 1 FROM projection_mensagens_comunicacao m WHERE m.chave_idempotencia IN
			(SELECT jsonb_array_elements_text(` + tabela + `.chaves)) AND m.status = 'enviada') THEN 'enviado'
		ELSE 'falhou' END`
}

func chaveTarefaAgendado(id uuid.UUID, versao int) string {
	return fmt.Sprintf("sms-agendado|%s|%d", id, versao)
}

// academiaDaSessao devolve a academia de quem pede (a conta ou um secretário).
func academiaDaSessao(c *gin.Context) (uuid.UUID, string, bool) {
	userID, userType, codigo, ok := comunicacaoActor(c)
	if !ok {
		return uuid.Nil, "", false
	}
	if userType != "academia" {
		utils.RespondWithForbiddenError(c, "esta operação é da instituição")
		return uuid.Nil, "", false
	}
	return userID, codigo, true
}

// autorDaSessao é quem realmente agiu: recebe o aviso se o envio expirar.
func autorDaSessao(c *gin.Context, userID uuid.UUID) (string, uuid.UUID) {
	if ator := apoio.AtorDaRequisicao(c); ator != nil {
		if id, err := uuid.Parse(ator.ID); err == nil {
			return ator.Tipo, id
		}
	}
	return "academia", userID
}

// lerAgendamento valida o pedido e confere já o público (de fora, disciplina
// inexistente...). O resultado da resolução serve só de indicação.
func lerAgendamento(c *gin.Context, codigo string) (req agendamentoRequest, quando time.Time, pub publico, ok bool) {
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	quando, err := time.ParseInLocation("2006-01-02T15:04", req.ExecutarEm, notificacoes.FusoLuanda())
	if err != nil {
		utils.RespondWithValidationError(c, errors.New("executar_em deve ser AAAA-MM-DDTHH:MM (hora de Luanda)"))
		return
	}
	if !quando.After(time.Now()) {
		utils.RespondWithValidationError(c, errors.New("a data e a hora do envio têm de estar no futuro"))
		return
	}
	campanha := req.campanha(req.Texto)
	if err := campanha.validar(); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	req.Texto = campanha.Texto
	client := apoio.GetDbClient(c)
	pub, err = resolvedor{ctx: c.Request.Context(), dbx: client.DB(), client: client, codigo: codigo}.resolver(campanha)
	if err != nil {
		responderErroDePublico(c, err)
		return
	}
	ok = true
	return
}

func responderErroDePublico(c *gin.Context, err error) {
	var entrada erroCampanha
	if errors.As(err, &entrada) {
		utils.RespondWithValidationError(c, err)
		return
	}
	utils.RespondWithInternalError(c, err)
}

var errNaoAlteravel = errors.New("só se altera ou cancela um SMS agendado antes da hora do envio")

func responderAgendamento(c *gin.Context, err error, sucesso func()) {
	switch {
	case errors.Is(err, errNaoAlteravel):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "agendamento_nao_alteravel"})
	case err != nil:
		utils.RespondWithInternalError(c, err)
	default:
		sucesso()
	}
}

func auditarAgendamento(ctx context.Context, aud *db.Auditor, codigo, id, acao string, depois any) error {
	return aud.Registrar(ctx, db.EntradaAuditoria{
		EntidadeTipo: "SMSAgendado", EntidadeID: id, CodigoAcademia: codigo, Acao: acao, Depois: depois,
	})
}

// CriarSMSAgendado — POST /academia/comunicacao/sms/agendamentos
func CriarSMSAgendado(c *gin.Context) { gravarAgendamento(c, uuid.Nil) }

// AtualizarSMSAgendado — PUT /academia/comunicacao/sms/agendamentos/:id
func AtualizarSMSAgendado(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithValidationError(c, errors.New("id inválido"))
		return
	}
	gravarAgendamento(c, id)
}

func gravarAgendamento(c *gin.Context, id uuid.UUID) {
	userID, codigo, ok := academiaDaSessao(c)
	if !ok {
		return
	}
	req, quando, pub, ok := lerAgendamento(c, codigo)
	if !ok {
		return
	}
	novo := id == uuid.Nil
	if novo {
		id = uuid.New()
	}
	publicoJSON, err := json.Marshal(req.publicoSMS)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	autorTipo, autorID := autorDaSessao(c, userID)
	client := apoio.GetDbClient(c)
	ctx := c.Request.Context()
	err = client.ComAuditoriaComAtor(ctx, apoio.AuditoriaDaRequisicao(c, userID, "academia"), apoio.AtorDaRequisicao(c), func(tx *sqlx.Tx, aud *db.Auditor) error {
		versao := 1
		if novo {
			if _, err := tx.ExecContext(ctx, `INSERT INTO sms_agendamentos (id, codigo_academia, executar_em, texto, publico, autor_tipo, autor_id)
				VALUES ($1,$2,$3,$4,$5::jsonb,$6,$7)`, id, codigo, quando, req.Texto, string(publicoJSON), autorTipo, autorID); err != nil {
				return err
			}
		} else {
			// A condição na própria alteração ganha a corrida contra o envio.
			var versoes []int
			if err := tx.SelectContext(ctx, &versoes, `UPDATE sms_agendamentos SET executar_em = $3, texto = $4, publico = $5::jsonb,
				autor_tipo = $6, autor_id = $7, versao = versao + 1, atualizado_em = now()
				WHERE id = $1 AND codigo_academia = $2 AND estado = 'agendado' AND executar_em > now() RETURNING versao`,
				id, codigo, quando, req.Texto, string(publicoJSON), autorTipo, autorID); err != nil {
				return err
			}
			if len(versoes) == 0 {
				return errNaoAlteravel
			}
			versao = versoes[0]
		}
		if err := notificacoes.Agendar(ctx, tx, chaveTarefaAgendado(id, versao), tipoTarefaAgendado, map[string]any{"id": id, "versao": versao}, quando); err != nil {
			return err
		}
		acao := "SMSAgendadoAlterado"
		if novo {
			acao = "SMSAgendadoCriado"
		}
		return auditarAgendamento(ctx, aud, codigo, id.String(), acao, map[string]any{"texto": req.Texto, "executar_em": quando, "publico": req.publicoSMS})
	})
	responderAgendamento(c, err, func() {
		notificacoes.Para(client).Acordar()
		status := http.StatusOK
		if novo {
			status = http.StatusCreated
		}
		c.JSON(status, gin.H{"data": gin.H{"id": id, "executar_em": quando, "destinatarios_agora": len(pub.Destinatarios)}})
	})
}

// CancelarSMSAgendado — DELETE /academia/comunicacao/sms/agendamentos/:id
func CancelarSMSAgendado(c *gin.Context) {
	userID, codigo, ok := academiaDaSessao(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithValidationError(c, errors.New("id inválido"))
		return
	}
	client := apoio.GetDbClient(c)
	ctx := c.Request.Context()
	err = client.ComAuditoriaComAtor(ctx, apoio.AuditoriaDaRequisicao(c, userID, "academia"), apoio.AtorDaRequisicao(c), func(tx *sqlx.Tx, aud *db.Auditor) error {
		res, err := tx.ExecContext(ctx, `UPDATE sms_agendamentos SET estado = 'cancelado', versao = versao + 1, atualizado_em = now()
			WHERE id = $1 AND codigo_academia = $2 AND estado = 'agendado' AND executar_em > now()`, id, codigo)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return errNaoAlteravel
		}
		return auditarAgendamento(ctx, aud, codigo, id.String(), "SMSAgendadoCancelado", nil)
	})
	responderAgendamento(c, err, func() { c.JSON(http.StatusOK, gin.H{"data": gin.H{"id": id, "estado": "cancelado"}}) })
}

// ListarSMSAgendados — GET /academia/comunicacao/sms/agendamentos
func ListarSMSAgendados(c *gin.Context) {
	_, codigo, ok := academiaDaSessao(c)
	if !ok {
		return
	}
	linhas := []agendamentoLinha{}
	// Uma tarefa esgotada também conta como falhada.
	if err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &linhas, `SELECT a.id, a.executar_em, a.texto, a.publico,
		CASE WHEN a.estado = 'agendado' AND t.estado = 'falhou' THEN 'falhou' ELSE `+estadoDoEnvio("a")+` END AS estado,
		a.motivo, a.total_sms, a.ignorados, a.criado_em
		FROM sms_agendamentos a
		LEFT JOIN notificacoes_tarefas t ON t.chave = 'sms-agendado|' || a.id::text || '|' || a.versao::text
		WHERE a.codigo_academia = $1 ORDER BY a.executar_em DESC, a.id LIMIT 200`, codigo); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": linhas})
}

package comunicacao

// Configuração de SMS por evento da academia (Plano 1, Parte 21). Só a conta da
// academia, com o módulo Comunicação (a porta de módulos aplica-o à rota).

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"
	"spuri/internal/db"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/notificacoes"
	"spuri/internal/utils"
)

func academiaDaConfiguracao(c *gin.Context) (id uuid.UUID, codigo string, escolar, ok bool) {
	userID, existe := middleware.GetUserID(c)
	if tipo, _ := middleware.GetUserType(c); !existe || tipo != "academia" {
		utils.RespondWithForbiddenError(c, "apenas a conta da instituição gere as notificações")
		return uuid.Nil, "", false, false
	}
	a, err := apoio.GetAcademiaProjection(c).GetByID(userID)
	if err != nil || a == nil {
		utils.RespondWithNotFoundError(c, "academia")
		return uuid.Nil, "", false, false
	}
	return userID, a.CodigoAcademia, a.Nivel == "escola", true
}

func responderConfiguracao(c *gin.Context, id uuid.UUID, codigo string, escolar bool) {
	cfg, err := notificacoes.LerConfig(c.Request.Context(), apoio.GetDbClient(c).DB(), id, escolar)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	cota, err := cotasms.Saldo(c.Request.Context(), apoio.GetDbClient(c).DB(), codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"eventos": cfg.Eventos, "teto_diario": cfg.TetoDiario, "limite_por_destinatario": cfg.LimitePorDestinatario,
		"destinatarios_permitidos": notificacoes.DestinatariosPermitidos(escolar),
		"cota_disponivel":          cota.Saldo > 0,
	})
}

// ObterConfiguracaoNotificacoes — GET /academia/notificacoes/configuracao
func ObterConfiguracaoNotificacoes(c *gin.Context) {
	id, codigo, escolar, ok := academiaDaConfiguracao(c)
	if !ok {
		return
	}
	responderConfiguracao(c, id, codigo, escolar)
}

// AtualizarConfiguracaoNotificacoes — PUT /academia/notificacoes/configuracao
func AtualizarConfiguracaoNotificacoes(c *gin.Context) {
	id, codigo, escolar, ok := academiaDaConfiguracao(c)
	if !ok {
		return
	}
	var req notificacoes.ConfigAcademia
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
		return
	}
	if err := notificacoes.ValidarConfig(req, escolar); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	ctx := c.Request.Context()
	audit := apoio.AuditoriaDaRequisicao(c, id, "academia")
	audit.Ator = apoio.AtorDaRequisicao(c)
	err := apoio.GetDbClient(c).ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		antes, err := notificacoes.LerConfig(ctx, tx, id, escolar)
		if err != nil {
			return err
		}
		if err := notificacoes.GravarConfig(ctx, tx, id, req); err != nil {
			return err
		}
		depois, err := notificacoes.LerConfig(ctx, tx, id, escolar)
		if err != nil {
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: "ConfiguracaoNotificacoes", EntidadeID: id.String(), AcademiaID: id.String(), CodigoAcademia: codigo,
			Acao: "ConfiguracaoNotificacoesAtualizada", Antes: resumoConfig(antes), Depois: resumoConfig(depois),
		})
	})
	if err != nil {
		if errors.Is(err, notificacoes.ErrConfigInvalida) {
			utils.RespondWithValidationError(c, err)
			return
		}
		utils.RespondWithInternalError(c, err)
		return
	}
	responderConfiguracao(c, id, codigo, escolar)
}

func resumoConfig(cfg notificacoes.ConfigAcademia) map[string]any {
	ativos := []map[string]any{}
	for _, e := range cfg.Eventos {
		if e.Ativo {
			ativos = append(ativos, map[string]any{"evento": e.Evento, "destinatario": e.Destinatario, "modo": e.Modo})
		}
	}
	return map[string]any{"eventos_ativos": ativos, "teto_diario": cfg.TetoDiario, "limite_por_destinatario": cfg.LimitePorDestinatario}
}

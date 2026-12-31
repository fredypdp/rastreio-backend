package comunicacao

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"spuri/internal/db"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/notificacoes"
	"spuri/internal/projections"
	"spuri/internal/services"
	"spuri/internal/utils"
)

// ── Helpers específicos deste módulo ──────────────────────────────────

// comunicacaoActor identifica quem está a chamar a rota: um admin (sem
// codigo_academia) ou uma academia autenticada (com o seu codigo_academia).
// Usado pelas rotas de duplo acesso (enviar mensagem, listar mensagens).
func comunicacaoActor(c *gin.Context) (userID uuid.UUID, userType string, codigoAcademia string, ok bool) {
	id, exists := middleware.GetUserID(c)
	if !exists {
		utils.RespondWithUnauthorizedError(c)
		return uuid.Nil, "", "", false
	}
	t, exists := middleware.GetUserType(c)
	if !exists {
		utils.RespondWithUnauthorizedError(c)
		return uuid.Nil, "", "", false
	}
	if t == "academia" {
		academia, err := apoio.GetAcademiaProjection(c).GetByID(id)
		if err != nil || academia == nil {
			utils.RespondWithForbiddenError(c, "instituição não encontrada")
			return uuid.Nil, "", "", false
		}
		return id, "academia", academia.CodigoAcademia, true
	}
	return id, "admin", "", true
}

// ── 1. Cadastrar remetente (rota única — FPP admin, GOSMS ou ZIETT) ────

type criarRemetenteComunicacaoRequest struct {
	Provedor      string `json:"provedor" binding:"required"`
	Identificador string `json:"identificador" binding:"required"`
	TokenAPI      string `json:"token_api" binding:"required"`
}

// CriarRemetenteComunicacao cadastra (primeira vez) ou substitui
// (chamadas seguintes) as credenciais de envio de um provedor. Remetente é
// sempre global — não pertence a nenhuma academia — e existe no máximo um
// por provedor. Não chama nenhuma API do GoSMS/Ziett: apenas grava, no
// nosso próprio banco, o identificador (nome do Sender ID no GoSMS, ou
// UUID do remitter_id no Ziett) e o token de API, cifrado.
func CriarRemetenteComunicacao(c *gin.Context) {
	if err := apoio.VerificarPermissaoAdmin(c, "fpp"); err != nil {
		utils.RespondWithForbiddenError(c, "apenas administradores FPP podem cadastrar remetentes de comunicação")
		return
	}
	userID, exists := middleware.GetUserID(c)
	if !exists {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	var req criarRemetenteComunicacaoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}

	provedor := strings.ToUpper(strings.TrimSpace(req.Provedor))
	if provedor != notificacoes.ProvedorGoSMS && provedor != notificacoes.ProvedorZiett {
		utils.RespondWithValidationError(c, fmt.Errorf("provedor inválido: use GOSMS ou ZIETT"))
		return
	}
	identificador := strings.TrimSpace(req.Identificador)
	if identificador == "" || len(identificador) > 100 || strings.TrimSpace(req.TokenAPI) == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("identificador (até 100 caracteres) e token_api são obrigatórios"))
		return
	}
	tokenCifrado, err := services.EncryptComunicacaoSegredo(req.TokenAPI)
	if err != nil {
		utils.RespondWithInternalError(c, fmt.Errorf("falha ao cifrar o token de API: %w", err))
		return
	}

	client := apoio.GetDbClient(c)
	audit := apoio.AuditoriaDaRequisicao(c, userID, "admin")
	var eraNovo bool
	err = client.ComAuditoria(c.Request.Context(), audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		var antes string
		errAnt := tx.GetContext(c.Request.Context(), &antes, `SELECT identificador FROM projection_remetentes_comunicacao WHERE provedor = $1 FOR UPDATE`, provedor)
		if errAnt != nil && !errors.Is(errAnt, sql.ErrNoRows) {
			return errAnt
		}
		eraNovo = errors.Is(errAnt, sql.ErrNoRows)
		var id string
		if err := tx.GetContext(c.Request.Context(), &id, `
			INSERT INTO projection_remetentes_comunicacao (id, provedor, identificador, token_api_cifrado, configurado_por, configurado_por_tipo, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,'admin',now(),now())
			ON CONFLICT (provedor) DO UPDATE SET identificador = $3, token_api_cifrado = $4, configurado_por = $5,
			       updated_at = now(), version = projection_remetentes_comunicacao.version + 1
			RETURNING id::text`, uuid.New(), provedor, identificador, tokenCifrado, userID); err != nil {
			return err
		}
		entrada := db.EntradaAuditoria{EntidadeTipo: "RemetenteComunicacao", EntidadeID: id, Acao: "RemetenteComunicacaoConfigurado",
			Depois: map[string]any{"provedor": provedor, "identificador": identificador}}
		if !eraNovo {
			entrada.Antes = map[string]any{"identificador": antes}
		}
		return aud.Registrar(c.Request.Context(), entrada)
	})
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	dto, err := apoio.GetRemetentesComunicacaoProjection(c).GetByProvedor(provedor)
	if err != nil || dto == nil {
		utils.RespondWithInternalError(c, fmt.Errorf("remetente gravado não encontrado: %v", err))
		return
	}

	status := http.StatusOK
	if eraNovo {
		status = http.StatusCreated
	}
	c.JSON(status, dto)
}

// ── 3. Listar remetentes (rota única — apenas administradores) ─────────

// ListarRemetentesComunicacao devolve os remetentes globais configurados
// (no máximo dois: um por provedor). Nunca inclui o token de API — apenas
// o indicador booleano token_configurado.
func ListarRemetentesComunicacao(c *gin.Context) {
	if err := apoio.VerificarPermissaoAdmin(c, "gerente"); err != nil {
		utils.RespondWithForbiddenError(c, "apenas administradores podem listar remetentes de comunicação")
		return
	}
	lista, err := apoio.GetRemetentesComunicacaoProjection(c).List()
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"remetentes": lista})
}

// ── 2. Enviar mensagem (rota única — administradores e academias) ──────

type enviarMensagemComunicacaoRequest struct {
	Destinatario string `json:"destinatario" binding:"required"`
	Conteudo     string `json:"conteudo" binding:"required"`
}

// EnviarMensagemComunicacao envia UMA mensagem para UM destinatário.
// Tenta primeiro o provedor definido como padrão (ver
// DefinirProvedorPadraoComunicacao); se esse provedor não tiver remetente
// configurado ou a tentativa de envio falhar, tenta automaticamente o
// outro provedor. A mensagem é sempre registada (sucesso ou falha) em
// projection_mensagens_comunicacao, com o detalhe de cada tentativa.
func EnviarMensagemComunicacao(c *gin.Context) {
	userID, userType, codigoAcademia, ok := comunicacaoActor(c)
	if !ok {
		return
	}

	var req enviarMensagemComunicacaoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	audit := apoio.AuditoriaDaRequisicao(c, userID, userType)
	audit.Ator = apoio.AtorDaRequisicao(c)
	msg, err := apoio.EnviarSMSComunicacao(c.Request.Context(), c, apoio.AtorComunicacao{ID: userID, Tipo: userType, CodigoAcademia: codigoAcademia}, req.Destinatario, req.Conteudo, audit)
	if err != nil {
		var entrada apoio.ErroEntradaComunicacao
		if errors.Is(err, notificacoes.ErrSemCotaSMS) {
			utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "cota_sms_insuficiente"})
			return
		}
		// Sem saldo no provedor: só o administrador sabe porquê.
		if errors.Is(err, notificacoes.ErrSemSaldoSMS) {
			if userType == "admin" {
				utils.RespondWithErrorData(c, http.StatusConflict, "o SMS não foi enviado: o saldo de SMS do Spuri não chega", err, gin.H{"code": "saldo_sms_insuficiente"})
				return
			}
			utils.RespondWithError(c, http.StatusServiceUnavailable, "o SMS não foi enviado: o envio está indisponível neste momento", err)
			return
		}
		// A configuração do provedor é assunto da administração: os outros perfis
		// não recebem esse detalhe.
		if errors.Is(err, apoio.ErrProvedorPadraoNaoConfigurado) && userType != "admin" {
			utils.RespondWithError(c, http.StatusServiceUnavailable, "o envio de SMS está indisponível neste momento", err)
			return
		}
		if errors.Is(err, apoio.ErrProvedorPadraoNaoConfigurado) || errors.As(err, &entrada) {
			utils.RespondWithValidationError(c, err)
			return
		}
		utils.RespondWithInternalError(c, err)
		return
	}
	status := msg.Status

	resposta := gin.H{
		"id":                  msg.ID,
		"destinatario":        msg.Destinatario,
		"status":              msg.Status,
		"provedor_utilizado":  msg.ProvedorUtilizado,
		"mensagem_externa_id": msg.MensagemExternaID,
		"detalhes_tentativas": tentativasVisiveis(userType, msg.DetalhesTentativas),
		"created_at":          msg.CreatedAt,
	}
	if status == notificacoes.StatusFalhou {
		utils.RespondWithErrorData(c, http.StatusBadGateway, "não foi possível enviar a mensagem; tente novamente mais tarde", fmt.Errorf("todas as tentativas de envio falharam"), resposta)
		return
	}
	c.JSON(http.StatusCreated, resposta)
}

// ── 3. Listar mensagens (rota única — administradores e academias) ─────

// ListarMensagensComunicacao devolve o histórico de mensagens enviadas.
// Uma academia só vê as mensagens que ela própria enviou. Um administrador
// vê todas, com filtro opcional por codigo_academia (?codigo_academia=).
func ListarMensagensComunicacao(c *gin.Context) {
	_, userType, codigoAcademia, ok := comunicacaoActor(c)
	if !ok {
		return
	}
	filtro := projections.MensagemComunicacaoListFiltro{}
	if userType == "academia" {
		filtro.CodigoAcademia = codigoAcademia
	} else {
		filtro.CodigoAcademia = strings.TrimSpace(c.Query("codigo_academia"))
	}
	filtro.Canal = strings.TrimSpace(c.Query("canal"))
	if filtro.Canal != "" && filtro.Canal != notificacoes.CanalSMS && filtro.Canal != notificacoes.CanalEmail {
		utils.RespondWithValidationError(c, fmt.Errorf("canal deve ser 'sms' ou 'email'"))
		return
	}
	filtro.Limit, filtro.Offset = apoio.GetPaginationParams(c)

	lista, total, err := apoio.GetMensagensComunicacaoProjection(c).List(filtro)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if userType != "admin" {
		for i := range lista {
			for j := range lista[i].DetalhesTentativas {
				lista[i].DetalhesTentativas[j].ErroCodigo, lista[i].DetalhesTentativas[j].ErroMensagem = "", ""
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"mensagens": lista, "total": total, "limit": filtro.Limit, "offset": filtro.Offset})
}

// tentativasVisiveis: o texto e o código de erro do provedor são detalhe técnico
// e só o administrador os recebe.
func tentativasVisiveis(userType string, tentativas []notificacoes.Tentativa) []notificacoes.Tentativa {
	if userType == "admin" {
		return tentativas
	}
	saida := make([]notificacoes.Tentativa, len(tentativas))
	for i, x := range tentativas {
		x.ErroCodigo, x.ErroMensagem = "", ""
		saida[i] = x
	}
	return saida
}

// ── 2.1 Provedor padrão (FPP admin) ─────────────────────────────────────

type definirProvedorPadraoComunicacaoRequest struct {
	ProvedorPadrao string `json:"provedor_padrao" binding:"required"`
}

// DefinirProvedorPadraoComunicacao define qual provedor (GOSMS ou ZIETT)
// o sistema tenta primeiro ao enviar uma mensagem. É uma configuração
// única e global — não existe um provedor padrão por academia.
func DefinirProvedorPadraoComunicacao(c *gin.Context) {
	if err := apoio.VerificarPermissaoAdmin(c, "fpp"); err != nil {
		utils.RespondWithForbiddenError(c, "apenas administradores FPP podem definir o provedor padrão")
		return
	}
	var req definirProvedorPadraoComunicacaoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	provedor := strings.ToUpper(strings.TrimSpace(req.ProvedorPadrao))
	if provedor == notificacoes.ProvedorZiett {
		utils.RespondWithValidationError(c, fmt.Errorf("a Ziett não tem consulta de saldo, por isso não pode ser o provedor padrão"))
		return
	}
	if provedor != notificacoes.ProvedorGoSMS {
		utils.RespondWithValidationError(c, fmt.Errorf("provedor_padrao deve ser GOSMS"))
		return
	}
	userID, exists := middleware.GetUserID(c)
	if !exists {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	if _, err := apoio.GetDbClient(c).DB().Exec(`UPDATE projection_comunicacao_config SET provedor_padrao = $1, atualizado_por = $2, atualizado_em = now() WHERE id = 1`, provedor, userID); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"provedor_padrao": provedor})
}

// ConsultarProvedorPadraoComunicacao devolve o provedor padrão atual
// (ou null, se nenhum admin FPP o tiver definido ainda).
func ConsultarProvedorPadraoComunicacao(c *gin.Context) {
	if err := apoio.VerificarPermissaoAdmin(c, "fpp"); err != nil {
		utils.RespondWithForbiddenError(c, "apenas administradores FPP podem consultar o provedor padrão")
		return
	}
	var provedorPadrao sql.NullString
	var atualizadoEm sql.NullTime
	if err := apoio.GetDbClient(c).DB().QueryRow(`SELECT provedor_padrao, atualizado_em FROM projection_comunicacao_config WHERE id = 1`).Scan(&provedorPadrao, &atualizadoEm); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	resp := gin.H{"provedor_padrao": nil, "atualizado_em": nil}
	if provedorPadrao.Valid {
		resp["provedor_padrao"] = provedorPadrao.String
	}
	if atualizadoEm.Valid {
		resp["atualizado_em"] = atualizadoEm.Time
	}
	c.JSON(http.StatusOK, resp)
}

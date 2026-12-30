package autenticacao

// Telefone (Plano 1, Parte 22): verificação por código e recuperação de senha
// por SMS. Os códigos usam o mesmo serviço de desafios do 2FA (hash, validade,
// tentativas, intervalo, teto por hora, uso único).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/notificacoes"
	"spuri/internal/services"
	"spuri/internal/utils"
)

func remetenteSMS(client *db.Client, evento notificacoes.Evento, userID uuid.UUID, userType string) services.DoisFatoresSender {
	return notificacoes.RemetenteCodigoSMS{Servico: notificacoes.Para(client), Evento: evento, UsuarioID: userID, Tipo: userType}
}

func mascararTelefone(t string) string {
	if len(t) < 5 {
		return "*****"
	}
	return t[:2] + strings.Repeat("*", len(t)-4) + t[len(t)-2:]
}

// responderErroDeCodigo traduz os erros do serviço; no SMS o texto não fala em e-mail.
func responderErroDeCodigo(c *gin.Context, err error, canal string) {
	if canal == notificacoes.CanalSMS {
		switch {
		case errors.Is(err, services.ErrDoisFatoresEnvioFalhou):
			utils.RespondWithError(c, http.StatusServiceUnavailable, "não foi possível enviar o código por SMS. Tente novamente mais tarde", err)
			return
		case errors.Is(err, services.ErrDoisFatoresCodigoSubstituido):
			utils.RespondWithError(c, http.StatusBadRequest, "um código mais recente foi enviado. Use o código mais recente", nil)
			return
		}
	}
	respondDoisFatoresError(c, err, http.StatusBadRequest)
}

// telefoneVerificavel diz se a conta pode verificar o PRÓPRIO telefone. O
// estudante do nível escolar não: o contacto dele é o do encarregado (regra 9),
// que verifica o seu na própria conta.
func telefoneVerificavel(c *gin.Context, userType string, userID uuid.UUID) (bool, error) {
	if userType != "estudante" {
		return true, nil
	}
	r, err := services.ResolverContatoDoEstudante(apoio.GetDbClient(c).DB(), userID)
	switch {
	case errors.Is(err, services.ErrSemContatoDoEncarregado):
		return false, nil
	case err != nil:
		// Sem telefone válido ou sem nível definido: não há o que verificar.
		return false, nil
	}
	return r.Origem == services.OrigemContatoEstudante, nil
}

// ObterVerificacaoTelefone — GET /me/telefone/verificacao
func ObterVerificacaoTelefone(c *gin.Context) {
	userID, userType, ok := usuarioAutenticado(c)
	if !ok {
		return
	}
	conta, err := notificacoes.Para(apoio.GetDbClient(c)).CarregarConta(c.Request.Context(), userType, userID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	pode, err := telefoneVerificavel(c, userType, userID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	resp := gin.H{"telefone_mascarado": nil, "verificado": conta.TelefoneVerificado,
		"pode_verificar": pode && conta.Telefone != "" && !conta.TelefoneVerificado, "disponivel": pode}
	if conta.Telefone != "" {
		resp["telefone_mascarado"] = mascararTelefone(conta.Telefone)
	}
	c.JSON(http.StatusOK, resp)
}

// SolicitarVerificacaoTelefone — POST /me/telefone/verificacao/solicitar
func SolicitarVerificacaoTelefone(c *gin.Context) {
	userID, userType, ok := usuarioAutenticado(c)
	if !ok {
		return
	}
	client := apoio.GetDbClient(c)
	conta, err := notificacoes.Para(client).CarregarConta(c.Request.Context(), userType, userID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	pode, err := telefoneVerificavel(c, userType, userID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	switch {
	case !pode:
		utils.RespondWithError(c, http.StatusBadRequest, "no nível escolar o contacto é o do encarregado, que verifica o telefone na própria conta", nil)
		return
	case conta.Telefone == "":
		utils.RespondWithError(c, http.StatusBadRequest, "a conta não tem um telefone angolano válido", nil)
		return
	case conta.TelefoneVerificado:
		utils.RespondWithConflictError(c, "este telefone já está verificado")
		return
	}
	d, err := services.NewDoisFatoresService(client.DB(), remetenteSMS(client, notificacoes.EvVerificacaoTelefone, userID, userType)).
		Criar(c.Request.Context(), userID, userType, services.DoisFatoresFinalidadeVerificacaoTelefone, conta.Telefone, conta.Nome, nil)
	if err != nil {
		responderErroDeCodigo(c, err, notificacoes.CanalSMS)
		return
	}
	c.JSON(http.StatusOK, gin.H{"desafio_id": d.ID, "telefone_mascarado": mascararTelefone(conta.Telefone),
		"expira_em_segundos": d.ExpiraEmSegundos, "reenvio_em_segundos": d.ReenvioEmSegundos,
		"message": "Enviámos um código de 6 dígitos por SMS."})
}

// ConfirmarVerificacaoTelefone — POST /me/telefone/verificacao/confirmar
func ConfirmarVerificacaoTelefone(c *gin.Context) {
	userID, userType, ok := usuarioAutenticado(c)
	if !ok {
		return
	}
	var req confirmarDoisFatoresRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("desafio_id e codigo são obrigatórios"))
		return
	}
	desafioID, err := uuid.Parse(strings.TrimSpace(req.DesafioID))
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, services.ErrDoisFatoresDesafioInvalido.Error(), nil)
		return
	}
	client := apoio.GetDbClient(c)
	d, err := services.NewDoisFatoresService(client.DB(), remetenteSMS(client, notificacoes.EvVerificacaoTelefone, userID, userType)).
		Verificar(c.Request.Context(), desafioID, req.Codigo, services.DoisFatoresFinalidadeVerificacaoTelefone,
			&services.UsuarioDoisFatores{ID: userID, Tipo: userType})
	if err != nil {
		responderErroDeCodigo(c, err, notificacoes.CanalSMS)
		return
	}
	err = marcarTelefoneVerificado(c, userType, userID, d.EmailDestino)
	var pqErr *pq.Error
	switch {
	case errors.Is(err, errTelefoneMudou):
		utils.RespondWithConflictError(c, err.Error())
		return
	case errors.As(err, &pqErr) && pqErr.Code == "23505":
		utils.RespondWithConflictError(c, "este número já está verificado noutra conta")
		return
	case err != nil:
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Telefone verificado com sucesso.", "verificado": true})
}

var errTelefoneMudou = errors.New("o telefone mudou desde o pedido; peça um novo código")

// marcarTelefoneVerificado só marca se o número ainda for o que recebeu o código.
func marcarTelefoneVerificado(c *gin.Context, userType string, userID uuid.UUID, numero string) error {
	tabela, chave := "", "id"
	filtro := ""
	switch userType {
	case "admin":
		tabela = "projection_admins"
	case "academia":
		tabela = "projection_academias"
	case "estudante":
		tabela, chave = "estudante_cadastro", "estudante_id"
	case "secretario", "professor", "encarregado":
		tabela, filtro = "projection_contas_pessoa", " AND tipo = '"+userType+"'"
	default:
		return fmt.Errorf("tipo de usuário inválido: %s", userType)
	}
	ctx := c.Request.Context()
	audit := db.AuditContext{UserID: userID.String(), UserType: userType, IP: c.ClientIP()}
	return apoio.GetDbClient(c).ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		var atual sql.NullString
		if err := tx.GetContext(ctx, &atual, `SELECT telefone FROM `+tabela+` WHERE `+chave+` = $1`+filtro+` FOR UPDATE`, userID); err != nil {
			return err
		}
		if n, err := utils.NormalizarTelefoneNacional(atual.String); err != nil || n != numero {
			return errTelefoneMudou
		}
		if _, err := tx.ExecContext(ctx, `UPDATE `+tabela+` SET telefone_verificado = TRUE WHERE `+chave+` = $1`+filtro, userID); err != nil {
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: "Conta", EntidadeID: userID.String(),
			Acao: "TelefoneVerificado", Depois: map[string]any{"telefone_verificado": true}})
	})
}

// ── Recuperação de senha por SMS ────────────────────────────────────────────

// Administradores ficam de fora: recuperam só por e-mail (um SIM trocado não
// pode dar acesso de administrador).
var tiposRecuperacaoSMS = []string{"estudante", "academia", "secretario", "professor", "encarregado"}

const (
	mensagemRecuperacaoSMS = "Se existir uma conta elegível, enviámos um código por SMS para o telefone verificado."
	mensagemCodigoInvalido = "código inválido ou expirado. Peça um novo código"
)

type pedidoRecuperacaoSMS struct {
	Identificador string `json:"identificador" binding:"required"`
	Tipo          string `json:"tipo"`
	Codigo        string `json:"codigo"`
	NovaSenha     string `json:"nova_senha"`
}

// contaRecuperavelPorSMS devolve a conta elegível: existe, não está eliminada e
// tem o telefone PRÓPRIO verificado (e, no estudante, não é do nível escolar).
func contaRecuperavelPorSMS(c *gin.Context, identificador, tipo string) (notificacoes.Conta, bool) {
	tipos := tiposRecuperacaoSMS
	if tipo != "" {
		tipos = nil
		for _, t := range tiposRecuperacaoSMS {
			if t == tipo {
				tipos = []string{t}
			}
		}
	}
	client := apoio.GetDbClient(c)
	ident := strings.TrimSpace(identificador)
	for _, t := range tipos {
		var query string
		args := []any{ident}
		switch t {
		case "estudante":
			query = `SELECT id::text FROM projection_estudantes WHERE status <> 'deletado' AND (codigo_estudante = $1
				OR id IN (SELECT estudante_id FROM estudante_cadastro WHERE email = $1))`
		case "academia":
			query = `SELECT id::text FROM projection_academias WHERE status <> 'deletado' AND (codigo_academia = $1 OR email = $1)`
		default:
			query = `SELECT id::text FROM projection_contas_pessoa WHERE status <> 'deletado' AND tipo = $2
				AND (UPPER(codigo) = UPPER($1) OR LOWER(email) = LOWER($1))`
			args = append(args, t)
		}
		var idStr string
		if err := client.DB().QueryRowContext(c.Request.Context(), query+" LIMIT 1", args...).Scan(&idStr); err != nil {
			continue
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			return notificacoes.Conta{}, false
		}
		conta, err := notificacoes.Para(client).CarregarConta(c.Request.Context(), t, id)
		if err != nil || conta.Telefone == "" || !conta.TelefoneVerificado {
			return notificacoes.Conta{}, false
		}
		if pode, err := telefoneVerificavel(c, t, id); err != nil || !pode {
			return notificacoes.Conta{}, false
		}
		return conta, true
	}
	return notificacoes.Conta{}, false
}

// SolicitarRecuperacaoSenhaSMS — POST /telefone/recuperar-senha/solicitar.
// Responde sempre igual, exista a conta ou não (não permite enumerar).
func SolicitarRecuperacaoSenhaSMS(c *gin.Context) {
	var req pedidoRecuperacaoSMS
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("identificador é obrigatório"))
		return
	}
	// O saldo é conferido ANTES de procurar a conta: a resposta é a mesma para
	// todos e não revela se a conta existe.
	if !notificacoes.SMSDisponivel() || !notificacoes.HaSaldoDoSpuri(c.Request.Context(), apoio.GetDbClient(c)) {
		utils.RespondWithServiceUnavailable(c, fmt.Errorf("o envio de SMS está temporariamente indisponível"))
		return
	}
	if conta, ok := contaRecuperavelPorSMS(c, req.Identificador, req.Tipo); ok {
		client := apoio.GetDbClient(c)
		svc := services.NewDoisFatoresService(client.DB(), remetenteSMS(client, notificacoes.EvRecuperacaoSenha, conta.ID, conta.Tipo))
		apoio.ExecutarEnvioRecuperacao(func() {
			if _, err := svc.Criar(context.Background(), conta.ID, conta.Tipo, services.DoisFatoresFinalidadeRecuperacaoSMS, conta.Telefone, conta.Nome, nil); err != nil {
				log.Printf("[recuperacao-sms] código não enviado (tipo %s): %v", conta.Tipo, err)
			}
		})
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": mensagemRecuperacaoSMS})
}

// ConfirmarRecuperacaoSenhaSMS — POST /telefone/recuperar-senha/confirmar.
// Toda recusa tem a mesma resposta.
func ConfirmarRecuperacaoSenhaSMS(c *gin.Context) {
	var req pedidoRecuperacaoSMS
	if err := c.ShouldBindJSON(&req); err != nil || req.Codigo == "" || req.NovaSenha == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("identificador, codigo e nova_senha são obrigatórios"))
		return
	}
	if err := utils.ValidateSenha(req.NovaSenha); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	recusar := func() { utils.RespondWithError(c, http.StatusBadRequest, mensagemCodigoInvalido, nil) }
	conta, ok := contaRecuperavelPorSMS(c, req.Identificador, req.Tipo)
	if !ok {
		recusar()
		return
	}
	client := apoio.GetDbClient(c)
	var desafioID uuid.UUID
	if err := client.DB().QueryRowContext(c.Request.Context(), `SELECT id FROM dois_fatores_desafios
		WHERE user_id = $1 AND user_type = $2 AND finalidade = $3 AND usado_em IS NULL AND invalidado_em IS NULL
		  AND email_destino = $4`, conta.ID, conta.Tipo, services.DoisFatoresFinalidadeRecuperacaoSMS, conta.Telefone).Scan(&desafioID); err != nil {
		recusar()
		return
	}
	if _, err := services.NewDoisFatoresService(client.DB(), nil).Verificar(c.Request.Context(), desafioID, req.Codigo,
		services.DoisFatoresFinalidadeRecuperacaoSMS, &services.UsuarioDoisFatores{ID: conta.ID, Tipo: conta.Tipo}); err != nil {
		recusar()
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NovaSenha), bcrypt.DefaultCost)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if err := redefinirSenhaPorCodigo(c, conta.Tipo, conta.ID, string(hash)); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if err := apoio.GetEmailService(c).InvalidarTokensPendentes(conta.ID, conta.Tipo, "recuperacao_senha"); err != nil {
		log.Printf("[recuperacao-sms] %v", err)
	}
	avisarSenhaAlterada(c, conta.Tipo, conta.ID)
	c.JSON(http.StatusOK, gin.H{"message": "Senha redefinida com sucesso!", "proximos_passos": "Faça login com sua nova senha."})
}

func redefinirSenhaPorCodigo(c *gin.Context, tipo string, id uuid.UUID, hash string) error {
	repo := apoio.GetRepository(c)
	audit := db.AuditContext{UserID: "sistema", UserType: "sistema", IP: c.ClientIP()}
	switch tipo {
	case "academia":
		agg, err := repo.Load(id, "Academia")
		if err != nil {
			return err
		}
		a, ok := agg.(*aggregates.Academia)
		if !ok {
			return fmt.Errorf("tipo de aggregate inesperado")
		}
		if err := a.AlterarSenha(hash, uuid.Nil, aggregates.MotivoSenhaResetSenha); err != nil {
			return err
		}
		return repo.SaveWithAudit(a, audit)
	case "estudante":
		agg, err := repo.Load(id, "Estudante")
		if err != nil {
			return err
		}
		e, ok := agg.(*aggregates.Estudante)
		if !ok {
			return fmt.Errorf("tipo de aggregate inesperado")
		}
		if err := e.AlterarSenhaComMotivo(hash, aggregates.MotivoSenhaResetSenha); err != nil {
			return err
		}
		return repo.SaveWithAudit(e, audit)
	}
	conta, err := carregarContaPessoa(c, tipo, id)
	if err != nil {
		return err
	}
	if err := conta.AlterarSenhaComMotivo(hash, aggregates.MotivoSenhaResetSenha); err != nil {
		return err
	}
	return repo.SaveWithAudit(conta, audit)
}

func avisarSenhaAlterada(c *gin.Context, tipo string, id uuid.UUID) {
	apoio.Notificar(c, func(ctx context.Context, s *notificacoes.Servico) error {
		return s.AvisarSenhaAlterada(ctx, tipo, id)
	})
}

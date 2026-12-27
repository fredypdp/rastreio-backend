package estudantes

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/services"
	"spuri/internal/utils"
)

// Tarefa 148 — credenciais pendentes da demonstração.
//
//	GET  /academia/credenciais-pendentes         informações e lista (com ou sem módulo pago)
//	POST /academia/credenciais-pendentes/enviar  envia (só com a Gestão Acadêmica paga)
//
// As credenciais de estudantes e encarregados cadastrados durante a demonstração
// não são enviadas. Aqui a academia as envia depois: gera-se uma senha temporária
// NOVA para cada conta (a original nunca foi entregue) e o SMS segue sempre para o
// telefone certo (regra única de contato: no nível escolar, o do encarregado).

// motivoContaAindaNaoDisponivel: a conta ainda não está na projeção (tentar de novo depois).
const motivoContaAindaNaoDisponivel = apoio.MotivoContaAindaNaoDisponivel

type academiaDaPendencia struct {
	ID     uuid.UUID
	Codigo string
}

func academiaDasPendencias(c *gin.Context) (*academiaDaPendencia, bool) {
	id, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithUnauthorizedError(c)
		return nil, false
	}
	a, err := apoio.GetAcademiaProjection(c).GetByID(id)
	if err != nil || a == nil {
		utils.RespondWithNotFoundError(c, "academia")
		return nil, false
	}
	return &academiaDaPendencia{ID: id, Codigo: a.CodigoAcademia}, true
}

// ListarCredenciaisPendentes — GET /academia/credenciais-pendentes
func ListarCredenciaisPendentes(c *gin.Context) {
	ac, ok := academiaDasPendencias(c)
	if !ok {
		return
	}
	client := apoio.GetDbClient(c)
	itens, err := apoio.ListarCredenciaisPendentes(c.Request.Context(), client, ac.Codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	estado, err := modulos.ParaCliente(client).Estado(c.Request.Context(), ac.Codigo, modulos.GestaoAcademica)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	emDemo := estado.Ativo && estado.Origem == modulos.OrigemDemonstracao
	bloqueado := apoio.CredenciaisBloqueadasPelaDemonstracao(c.Request.Context(), client, ac.Codigo)
	info := gin.H{
		"total":                 len(itens),
		"itens":                 itens,
		"em_demonstracao":       emDemo,
		"gestao_ativa":          estado.Ativo,
		"pode_enviar":           estado.Ativo && !bloqueado && len(itens) > 0,
		"envio_bloqueado":       bloqueado || !estado.Ativo,
		"demonstracao_fim":      nil,
		"modulo_gestao_pago":    estado.Ativo && estado.Origem != modulos.OrigemDemonstracao,
		"modulo":                modulos.GestaoAcademica,
		"limite_demonstracao":   modulos.LimiteEstudantesDemonstracao,
		"mensagem_demonstracao": "Durante a demonstração gratuita as credenciais não são enviadas. Depois de contratar a Gestão Acadêmica, envie-as aqui.",
	}
	if emDemo && estado.Fim != nil {
		info["demonstracao_fim"] = estado.Fim
	}
	c.JSON(http.StatusOK, gin.H{"data": info})
}

type pedidoEnvioPendentes struct {
	IDs []uuid.UUID `json:"ids"`
}

type resultadoEnvioPendente struct {
	ID          uuid.UUID                   `json:"id"`
	Tipo        string                      `json:"tipo"`
	Codigo      string                      `json:"codigo"`
	Nome        string                      `json:"nome"`
	Credenciais *apoio.ResultadoCredenciais `json:"credenciais,omitempty"`
	Resultado   string                      `json:"resultado"`
}

// EnviarCredenciaisPendentes — POST /academia/credenciais-pendentes/enviar
// Corpo opcional {"ids": [...]}: sem ele, envia todas. O módulo (Gestão paga)
// é exigido pelo gate de módulos (recurso envio_credenciais_estudantes).
func EnviarCredenciaisPendentes(c *gin.Context) {
	ac, ok := academiaDasPendencias(c)
	if !ok {
		return
	}
	var req pedidoEnvioPendentes
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
			return
		}
	}
	ctx := c.Request.Context()
	client := apoio.GetDbClient(c)
	// Defesa em profundidade: o gate de módulos já recusa na demonstração.
	if apoio.CredenciaisBloqueadasPelaDemonstracao(ctx, client, ac.Codigo) {
		utils.RespondWithErrorData(c, http.StatusForbidden, middleware.MensagemServicoIndisponivel, nil,
			gin.H{"code": modulos.CodigoRecursoIndisp, "modulo": modulos.GestaoAcademica, "recurso": modulos.RecursoEnvioCredenciais})
		return
	}
	pendentes, err := apoio.ListarCredenciaisPendentes(ctx, client, ac.Codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	filtro := map[uuid.UUID]bool{}
	for _, id := range req.IDs {
		filtro[id] = true
	}
	userID, _ := middleware.GetUserID(c)
	audit := apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")
	ator := apoio.AtorComunicacao{ID: ac.ID, Tipo: "academia", CodigoAcademia: ac.Codigo}
	saida := []resultadoEnvioPendente{}
	enviadas, falhas := 0, 0
	for _, p := range pendentes {
		if len(filtro) > 0 && !filtro[p.ID] {
			continue
		}
		reservou, err := apoio.ReivindicarCredencialPendente(ctx, client, ac.Codigo, p.ID, userID)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if !reservou {
			continue // outro envio já a pegou
		}
		item := resultadoEnvioPendente{ID: p.ID, Tipo: p.ContaTipo, Codigo: p.CodigoConta, Nome: p.Nome}
		cred, disponivel := enviarUmaPendente(c, ac, ator, audit, p)
		switch {
		case !disponivel:
			item.Resultado = apoio.PendenteResultadoContaIndisponivel
			_ = apoio.FecharCredencialPendente(ctx, client, audit, ac.ID, ac.Codigo, p.ID, apoio.PendenteResultadoContaIndisponivel)
		case cred.Enviada:
			item.Resultado, item.Credenciais = apoio.PendenteResultadoEnviada, &cred
			enviadas++
			if err := apoio.FecharCredencialPendente(ctx, client, audit, ac.ID, ac.Codigo, p.ID, apoio.PendenteResultadoEnviada); err != nil {
				log.Printf("[WARN] pendência %s enviada mas não fechada: %v", p.ID, err)
			}
		default:
			item.Resultado, item.Credenciais = "falha", &cred
			falhas++
			_ = apoio.ReabrirCredencialPendente(ctx, client, p.ID)
		}
		saida = append(saida, item)
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "envio de credenciais concluído",
		"data":    gin.H{"enviadas": enviadas, "falhas": falhas, "itens": saida},
	})
}

// enviarUmaPendente gera a senha nova da conta, grava-a e envia o SMS. O segundo
// retorno é false quando a conta já não está disponível (excluída ou de outra
// academia).
func enviarUmaPendente(c *gin.Context, ac *academiaDaPendencia, ator apoio.AtorComunicacao, audit db.AuditContext, p apoio.PendenteCredencial) (apoio.ResultadoCredenciais, bool) {
	client := apoio.GetDbClient(c)
	repo := apoio.GetRepository(c)
	var telefone, nome, codigo string
	var tipoAgregado string

	switch p.ContaTipo {
	case apoio.PendenteTipoEstudante:
		var status, codigoAcademia string
		err := client.DB().QueryRow(`SELECT nome, status, COALESCE(codigo_academia,'') FROM projection_estudantes WHERE id = $1`, p.ContaID).Scan(&nome, &status, &codigoAcademia)
		if err == sql.ErrNoRows {
			// A projeção é assíncrona: o estudante pode ainda não ter chegado a ela.
			// Não é "conta indisponível" (fecharia a pendência para sempre): a pendência
			// continua e o próximo envio tenta de novo.
			return apoio.ResultadoCredenciais{Canal: "sms", Motivo: motivoContaAindaNaoDisponivel}, true
		}
		if err == nil && (status == "deletado" || codigoAcademia != ac.Codigo) {
			return apoio.ResultadoCredenciais{}, false
		}
		if err != nil {
			return apoio.ResultadoCredenciais{Canal: "sms", Motivo: apoio.MotivoFalhaEnvio}, true
		}
		contato, err := services.ResolverContatoDoEstudante(client.DB(), p.ContaID)
		if err != nil || strings.TrimSpace(contato.Telefone) == "" {
			return apoio.ResultadoCredenciais{}, false
		}
		telefone, codigo, tipoAgregado = contato.Telefone, p.CodigoConta, "Estudante"
	case apoio.PendenteTipoEncarregado:
		dto, err := apoio.GetContasProjection(c).GetByID(p.ContaID, aggregates.TipoContaEncarregado)
		if err != nil {
			return apoio.ResultadoCredenciais{Canal: "sms", Motivo: apoio.MotivoFalhaEnvio}, true
		}
		if dto == nil || dto.Status == aggregates.StatusContaDeletado || strings.TrimSpace(dto.Telefone) == "" {
			return apoio.ResultadoCredenciais{}, false
		}
		nome, telefone, codigo, tipoAgregado = dto.Nome, dto.Telefone, dto.Codigo, aggregates.AggregateEncarregado
	default:
		return apoio.ResultadoCredenciais{}, false
	}

	senha, err := services.GenerateTempPassword()
	if err != nil {
		return apoio.ResultadoCredenciais{Canal: "sms", Motivo: apoio.MotivoFalhaEnvio}, true
	}
	hash, err := hashSenhaTemporaria(senha)
	if err != nil {
		return apoio.ResultadoCredenciais{Canal: "sms", Motivo: apoio.MotivoFalhaEnvio}, true
	}
	agg, err := repo.Load(p.ContaID, tipoAgregado)
	if err != nil {
		return apoio.ResultadoCredenciais{Canal: "sms", Motivo: apoio.MotivoFalhaEnvio}, true
	}
	switch a := agg.(type) {
	case *aggregates.Estudante:
		err = a.AlterarSenhaComMotivo(hash, aggregates.MotivoSenhaCredenciaisReenviadas)
	case *aggregates.Encarregado:
		err = a.AlterarSenhaComMotivo(hash, aggregates.MotivoSenhaCredenciaisReenviadas)
	default:
		err = fmt.Errorf("tipo de aggregate inesperado")
	}
	if err == nil {
		err = repo.SaveWithAudit(agg, audit)
	}
	if err != nil {
		log.Printf("[credenciais] pendência %s: senha não redefinida: %v", p.ID, err)
		return apoio.ResultadoCredenciais{Canal: "sms", Motivo: apoio.MotivoFalhaEnvio}, true
	}
	return apoio.EnviarCredenciaisSMS(c.Request.Context(), c, ator, audit, telefone, nome, codigo, senha, false), true
}

func hashSenhaTemporaria(senha string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	return string(h), err
}

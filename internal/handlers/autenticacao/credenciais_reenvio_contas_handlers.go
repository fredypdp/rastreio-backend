package autenticacao

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/utils"
)

// Tarefa 152 (Plano 1, Parte 28) — reenvio de credenciais de SECRETÁRIO, PROFESSOR
// e ENCARREGADO, no mesmo desenho do reenvio do estudante (Tarefa 123):
//
//   - gera NOVA senha temporária, grava o evento de senha com motivo
//     credenciais_reenviadas (liga deve_alterar_senha e invalida as sessões
//     anteriores), envia pelo canal do tipo de conta e devolve "credenciais";
//   - intervalo mínimo de 10 minutos por conta (verificarIntervaloReenvio);
//   - ação auditada com o executor real (o secretário aparece como executor).
//
// Quem pode:
//   - a ACADEMIA redefine os seus secretários, professores e encarregados;
//   - o SECRETÁRIO da academia redefine professores e encarregados (permissões
//     professores.gerir e estudantes.credenciais), NUNCA outro secretário;
//   - admin 'adm' ou 'fpp' só redefine conta sem nenhuma academia, como no estudante
//     (na prática, só encarregado sem educando em academia: secretário e professor
//     sempre têm academia).
//
// Encarregado: a academia só redefine se TODOS os educandos dele (não deletados)
// forem dela. A academia de cada educando vem do LEDGER (agregado Estudante), que é
// síncrono, e não de projection_estudantes (assíncrona): um educando acabado de
// cadastrar já é da academia. Se o encarregado tem educando noutra academia, ou
// sem academia, a resposta para a academia é GENÉRICA e não revela a existência de
// outras instituições.
//
// Canal (a falha de envio nunca apaga nem desativa conta; o estado é o
// deve_alterar_senha, o mesmo "credenciais pendentes" do estudante):
//   - encarregado: SMS ao telefone dele. Em demonstração a rota é barrada pelo
//     módulo (recurso envio_credenciais_estudantes);
//   - professor: SMS ao telefone dele; em demonstração, e-mail;
//   - secretário (usuário administrativo): E-MAIL por padrão, para reduzir custo,
//     sempre que a conta tem e-mail (decisão do produto: vale mesmo sem verificação);
//     sem e-mail, SMS ao telefone dele (na demonstração, sem e-mail a recusa é 422).
//     Nunca para outro telefone ou e-mail.
//
// Sem canal válido, a recusa vem ANTES de trocar a senha (422).

const codigoReenvioIndisponivel = "reenvio_indisponivel"

// ReenviarCredenciaisSecretario — POST /secretarios/:id/credenciais/reenviar
func ReenviarCredenciaisSecretario(c *gin.Context) {
	reenviarCredenciaisConta(c, aggregates.TipoContaSecretario)
}

// ReenviarCredenciaisProfessor — POST /professores/:id/credenciais/reenviar
func ReenviarCredenciaisProfessor(c *gin.Context) {
	reenviarCredenciaisConta(c, aggregates.TipoContaProfessor)
}

// ReenviarCredenciaisEncarregado — POST /encarregados/:id/credenciais/reenviar
func ReenviarCredenciaisEncarregado(c *gin.Context) {
	reenviarCredenciaisConta(c, aggregates.TipoContaEncarregado)
}

// educandosPorAcademia resume em que academias estão os educandos (não deletados)
// de um encarregado, lendo o ledger.
type educandosPorAcademia struct {
	total       int
	academias   map[string]bool
	semAcademia int
}

func (e educandosPorAcademia) soDaAcademia(codigo string) bool {
	return e.total > 0 && e.semAcademia == 0 && len(e.academias) == 1 && e.academias[codigo]
}

func (e educandosPorAcademia) temEducandoNaAcademia(codigo string) bool { return e.academias[codigo] }

func (e educandosPorAcademia) semNenhumaAcademia() bool { return len(e.academias) == 0 }

func educandosDoEncarregadoPorAcademia(c *gin.Context, encarregadoID uuid.UUID) (educandosPorAcademia, error) {
	res := educandosPorAcademia{academias: map[string]bool{}}
	educandos, err := apoio.GetContasProjection(c).EducandosDoEncarregado(encarregadoID)
	if err != nil {
		return res, err
	}
	repo := apoio.GetRepository(c)
	for _, ed := range educandos {
		agg, err := repo.Load(ed.EstudanteID, "Estudante")
		if err != nil {
			// Falha fechada: sem saber de quem é o educando, ninguém redefine.
			return res, fmt.Errorf("não foi possível confirmar a instituição do educando %s: %w", ed.CodigoEstudante, err)
		}
		est, ok := agg.(*aggregates.Estudante)
		if !ok {
			return res, fmt.Errorf("tipo de aggregate inesperado")
		}
		if est.Status == "deletado" {
			continue
		}
		res.total++
		if est.CodigoAcademia == nil || strings.TrimSpace(*est.CodigoAcademia) == "" {
			res.semAcademia++
			continue
		}
		res.academias[strings.TrimSpace(*est.CodigoAcademia)] = true
	}
	return res, nil
}

func responderReenvioIndisponivel(c *gin.Context, mensagem string) {
	utils.RespondWithErrorData(c, http.StatusForbidden, mensagem, nil, gin.H{"code": codigoReenvioIndisponivel})
}

const mensagemEncarregadoForaDeAlcance = "não é possível redefinir as credenciais deste encarregado por aqui: ele pode recuperar a senha pela opção \"Esqueci a senha\" no login"

func reenviarCredenciaisConta(c *gin.Context, tipo string) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("identificador inválido"))
		return
	}
	userID, _ := middleware.GetUserID(c)
	userType, _ := middleware.GetUserType(c)

	conta, err := apoio.GetContasProjection(c).GetByID(id, tipo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if conta == nil || conta.Status == aggregates.StatusContaDeletado {
		utils.RespondWithNotFoundError(c, tipo)
		return
	}

	// ── Quem pode ──────────────────────────────────────────────────────────
	var ator apoio.AtorComunicacao
	var codAtor string
	switch userType {
	case "academia":
		cod, _ := c.Get("codigo_academia")
		codAtor, _ = cod.(string)
		if codAtor == "" {
			utils.RespondWithForbiddenError(c, "acesso negado")
			return
		}
		if tipo == aggregates.TipoContaSecretario {
			// Defesa em profundidade: a rota já é reservada à academia.
			if tipoAtor, _ := c.Get("ator_tipo"); tipoAtor == "secretario" {
				utils.RespondWithForbiddenError(c, "apenas a instituição pode redefinir as credenciais de um secretário")
				return
			}
		}
		if tipo == aggregates.TipoContaEncarregado {
			pos, errPos := educandosDoEncarregadoPorAcademia(c, conta.ID)
			if errPos != nil {
				utils.RespondWithInternalError(c, errPos)
				return
			}
			if !pos.temEducandoNaAcademia(codAtor) {
				// Mesma resposta de "não existe": não revela encarregado de outra academia.
				utils.RespondWithNotFoundError(c, tipo)
				return
			}
			if !pos.soDaAcademia(codAtor) {
				responderReenvioIndisponivel(c, mensagemEncarregadoForaDeAlcance)
				return
			}
		} else if conta.CodigoAcademia == nil || *conta.CodigoAcademia != codAtor {
			utils.RespondWithNotFoundError(c, tipo)
			return
		}
		ator = apoio.AtorComunicacao{ID: userID, Tipo: "academia", CodigoAcademia: codAtor}
	case "admin":
		if err := apoio.VerificarPermissaoAdmin(c, "adm"); err != nil {
			utils.RespondWithForbiddenError(c, "apenas admin com role 'adm' ou 'fpp' pode reenviar credenciais")
			return
		}
		if tipo != aggregates.TipoContaEncarregado {
			utils.RespondWithForbiddenError(c, "esta conta pertence a uma instituição: apenas a instituição (ou o seu secretário) pode reenviar as credenciais")
			return
		}
		pos, errPos := educandosDoEncarregadoPorAcademia(c, conta.ID)
		if errPos != nil {
			utils.RespondWithInternalError(c, errPos)
			return
		}
		if !pos.semNenhumaAcademia() {
			utils.RespondWithErrorData(c, http.StatusForbidden,
				"este encarregado tem educando em uma instituição: apenas a instituição pode reenviar as credenciais", nil,
				gin.H{"code": codigoReenvioIndisponivel})
			return
		}
		ator = apoio.AtorComunicacao{ID: userID, Tipo: "admin"}
	default:
		utils.RespondWithForbiddenError(c, "acesso negado")
		return
	}

	if conta.Status != aggregates.StatusContaAtivo {
		utils.RespondWithErrorData(c, http.StatusConflict,
			"a conta está desativada: reative-a antes de reenviar as credenciais", nil, gin.H{"code": "conta_inativa"})
		return
	}

	// ── Intervalo mínimo (10 min, só enquanto a senha temporária está por trocar) ──
	var desde sql.NullTime
	errDesde := apoio.GetDbClient(c).DB().QueryRow(
		`SELECT sessoes_validas_desde FROM credenciais_conta WHERE conta_tipo = $1 AND conta_id = $2`, tipo, conta.ID,
	).Scan(&desde)
	if errDesde != nil && errDesde != sql.ErrNoRows {
		utils.RespondWithInternalError(c, errDesde)
		return
	}
	if bloqueado, restante := verificarIntervaloReenvio(desde, conta.DeveAlterarSenha); bloqueado {
		responderIntervaloReenvio(c, restante)
		return
	}

	// ── Canal: decidido e validado ANTES de trocar a senha ──────────────────
	emDemo := false
	if conta.CodigoAcademia != nil && tipo != aggregates.TipoContaEncarregado {
		em, errDemo := modulos.ParaCliente(apoio.GetDbClient(c)).EmDemonstracao(c.Request.Context(), *conta.CodigoAcademia)
		if errDemo != nil {
			// Falha fechada: não se emite SMS por conta do Spuri sem saber se é demonstração.
			utils.RespondWithInternalError(c, errDemo)
			return
		}
		emDemo = em
	}
	email := ""
	if conta.Email != nil {
		email = strings.TrimSpace(*conta.Email)
	}
	// Mesma regra do cadastro (Parte 31): mudar o canal é mudar um só lugar.
	usaEmail := apoio.CredenciaisPorEmail(tipo, email, emDemo)
	if emDemo && email == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("durante a demonstração gratuita as credenciais são enviadas por e-mail: cadastre o e-mail desta conta antes de reenviar"))
		return
	}
	telefone := ""
	if !usaEmail {
		quem := map[string]string{
			aggregates.TipoContaSecretario: "do secretário", aggregates.TipoContaProfessor: "do professor",
			aggregates.TipoContaEncarregado: "do encarregado",
		}[tipo]
		telefone, err = apoio.TelefoneDestinoCredenciaisConta(conta.Telefone, quem)
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
	}

	// ── Nova senha temporária ───────────────────────────────────────────────
	senha, hash, err := novaSenhaTemporariaComHash()
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	agg, err := carregarContaPessoa(c, tipo, conta.ID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if err := agg.AlterarSenhaComMotivo(hash, aggregates.MotivoSenhaCredenciaisReenviadas); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	audit := apoio.AuditoriaDaRequisicao(c, userID, userType)
	if err := apoio.GetRepository(c).SaveWithAudit(agg, audit); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}

	// ── Envio (depois do commit: a falha nunca desfaz nem apaga a conta) ───
	log.Printf("[credenciais] reenvio solicitado por %s para %s %s", userType, tipo, conta.Codigo)
	var credenciais apoio.ResultadoCredenciais
	if usaEmail {
		credenciais = apoio.EnviarAtivacaoEmail(c, audit, apoio.ContaAAtivar{
			Tipo: tipo, ID: conta.ID, Email: email, Nome: conta.Nome, Identificador: conta.Codigo,
		}, true)
	} else {
		credenciais = apoio.EnviarCredenciaisSMS(c.Request.Context(), c, ator, audit, telefone, conta.Nome, conta.Codigo, senha, true)
		if tipo == aggregates.TipoContaEncarregado && ator.Tipo == "academia" {
			apoio.AcompanharEntregaCredenciais(context.WithoutCancel(c.Request.Context()), apoio.GetDbClient(c), audit, ator.ID, ator.CodigoAcademia,
				apoio.PendenteTipoEncarregado, conta.ID, conta.Codigo, conta.Nome, credenciais)
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "credenciais redefinidas", "credenciais": credenciais})
}

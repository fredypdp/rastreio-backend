package assinaturas

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/finance"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/services"
	"spuri/internal/utils"
)

// Pagamento manual de cobranças do Spuri (Parte 11) — só o administrador FPP,
// sempre com o código de 6 dígitos enviado por e-mail (finalidade
// pagamento_manual). Rotas em /admin/modulos/pagamentos-manuais.

func responderErroPagamentoManual(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, finance.ErrMotivoPagamentoManual), errors.Is(err, finance.ErrFormaPagamentoInvalida), errors.Is(err, finance.ErrDataPagamentoInvalida),
		errors.Is(err, finance.ErrDataPagamentoFutura), errors.Is(err, finance.ErrDataPagamentoAntiga), errors.Is(err, finance.ErrValorPagamentoManual),
		errors.Is(err, modulos.ErrInicioManualInvalido), errors.Is(err, modulos.ErrSolicitacaoManualExpirada), errors.Is(err, modulos.ErrAcademiaNaoAprovada),
		errors.Is(err, modulos.ErrPlanoGratuito), errors.Is(err, modulos.ErrLimiteInvalido), errors.Is(err, modulos.ErrLimiteAbaixoDosAtivos),
		errors.Is(err, modulos.ErrLimiteNaoSeInforma):
		utils.RespondWithValidationError(c, err)
	case errors.Is(err, modulos.ErrPedidoNaoEncontrado):
		utils.RespondWithNotFoundError(c, "pedido")
	case errors.Is(err, modulos.ErrAcademiaNaoEncontrada):
		utils.RespondWithNotFoundError(c, "academia")
	case errors.Is(err, modulos.ErrSolicitacaoManualNaoEncontrada):
		utils.RespondWithNotFoundError(c, "solicitação de pagamento manual")
	case errors.Is(err, modulos.ErrModuloDesconhecido), errors.Is(err, modulos.ErrPlanoDesconhecido):
		utils.RespondWithNotFoundError(c, "plano")
	case errors.Is(err, modulos.ErrPedidoNaoMarcavel), errors.Is(err, finance.ErrCobrancaNaoMarcavel):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "pedido_nao_marcavel"})
	case errors.Is(err, modulos.ErrPedidoAbertoDoModulo):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "pedido_aberto_do_modulo"})
	case errors.Is(err, modulos.ErrGestaoObrigatoria):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "gestao_academica_obrigatoria"})
	case errors.Is(err, modulos.ErrPedidoAbertoIncompativel):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "pedido_pendente"})
	case errors.Is(err, modulos.ErrPeriodoPagoEmCurso):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "periodo_pago_em_curso"})
	case errors.Is(err, finance.ErrPagamentoExistente):
		utils.RespondWithErrorData(c, http.StatusConflict, "esta cobrança já foi paga no sistema; os efeitos foram aplicados e nada foi marcado", err, gin.H{"code": "pagamento_existente"})
	case errors.Is(err, finance.ErrUpstream):
		utils.RespondWithErrorData(c, http.StatusServiceUnavailable, "o provedor de pagamento está indisponível; nada foi marcado, tente de novo em instantes", err, gin.H{"code": "pagamento_indisponivel"})
	default:
		utils.RespondWithInternalError(c, err)
	}
	return true
}

// ListarPedidosPagamentoManual — GET /admin/modulos/pagamentos-manuais/pedidos
// (só FPP). Filtros: ?codigo_academia= e ?limite= (até 200).
func ListarPedidosPagamentoManual(c *gin.Context) {
	svc := servico(c)
	if svc == nil {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	limite, _ := strconv.Atoi(c.Query("limite"))
	vs, err := svc.ListarPedidosParaFPP(c.Request.Context(), finance.FinanceiroService, c.Query("codigo_academia"), limite)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": vs})
}

// SolicitarPagamentoManual — POST /admin/modulos/pagamentos-manuais/solicitacoes
// (só FPP). Tipo "cobranca": {pedido_id, ...}; tipo "atribuicao":
// {codigo_academia, modulo, plano, limite, data_inicio, ...}. Comuns: motivo
// (obrigatório), forma_pagamento, referencia_externa, data_pagamento, valor.
// Valida, envia o código por e-mail e guarda a solicitação. NADA muda até confirmar.
func SolicitarPagamentoManual(c *gin.Context) {
	svc := servico(c)
	adminID, ok := middleware.GetUserID(c)
	if svc == nil || !ok {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	var req struct {
		Tipo           string `json:"tipo"`
		PedidoID       string `json:"pedido_id"`
		CodigoAcademia string `json:"codigo_academia"`
		Modulo         string `json:"modulo"`
		Plano          string `json:"plano"`
		Limite         *int   `json:"limite"` // só na Gestão Acadêmica
		DataInicio     string `json:"data_inicio"`
		finance.DadosPagamentoManual
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("payload inválido"))
		return
	}
	ctx := c.Request.Context()
	var (
		pv  *modulos.PreviaManual
		err error
	)
	switch req.Tipo {
	case modulos.TipoManualCobranca:
		pid, perr := uuid.Parse(req.PedidoID)
		if perr != nil {
			utils.RespondWithValidationError(c, fmt.Errorf("pedido_id inválido"))
			return
		}
		pv, err = svc.PrepararMarcacaoDeCobranca(ctx, finance.FinanceiroService, pid, req.DadosPagamentoManual)
	case modulos.TipoManualAtribuicao:
		limite := 0
		if req.Limite != nil {
			if modulos.EhComplementar(req.Modulo) {
				responderErroPagamentoManual(c, modulos.ErrLimiteNaoSeInforma)
				return
			}
			limite = *req.Limite
		}
		if err = svc.GarantirPrecosIniciais(ctx); err == nil {
			pv, err = svc.PrepararAtribuicao(ctx, modulos.EntradaAtribuicao{CodigoAcademia: req.CodigoAcademia, Modulo: req.Modulo, Plano: req.Plano,
				Limite: limite, DataInicio: req.DataInicio}, req.DadosPagamentoManual)
		}
	default:
		utils.RespondWithValidationError(c, fmt.Errorf("tipo deve ser %q ou %q", modulos.TipoManualCobranca, modulos.TipoManualAtribuicao))
		return
	}
	if responderErroPagamentoManual(c, err) {
		return
	}
	admin, err := carregarAdmin(c, adminID)
	if err != nil {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	if !admin.EmailVerificado || admin.Email == "" {
		utils.RespondWithError(c, http.StatusForbidden, "verifique o seu e-mail antes de registar um pagamento manual: o código de confirmação é enviado para ele", nil)
		return
	}
	d, err := doisFatores(c).Criar(ctx, adminID, "admin", services.DoisFatoresFinalidadePagamentoManual, admin.Email, admin.Nome, nil)
	if err != nil {
		apoio.ResponderErroDoisFatores(c, err, http.StatusBadRequest)
		return
	}
	sol, err := svc.RegistrarSolicitacaoManual(ctx, apoio.AuditoriaDaRequisicao(c, adminID, "admin"), adminID, d.ID, pv)
	if responderErroPagamentoManual(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Enviámos um código de 6 dígitos para %s.", apoio.MaskEmail(d.EmailDestino)), "data": gin.H{
		"solicitacao_id": sol.ID, "previa": pv, "email_mascarado": apoio.MaskEmail(d.EmailDestino),
		"expira_em_segundos": d.ExpiraEmSegundos, "reenvio_em_segundos": d.ReenvioEmSegundos,
	}})
}

// ConfirmarPagamentoManual — POST /admin/modulos/pagamentos-manuais/solicitacoes/:id/confirmar
// (só FPP). Corpo: {codigo}. Verifica o código e executa a marcação; o módulo é
// ativado pelo mesmo gancho de um pagamento confirmado, com origem manual.
// Repetir a confirmação não soma o prazo de novo (ja_confirmada=true).
func ConfirmarPagamentoManual(c *gin.Context) {
	svc := servico(c)
	adminID, ok := middleware.GetUserID(c)
	if svc == nil || !ok {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithNotFoundError(c, "solicitação de pagamento manual")
		return
	}
	var req struct {
		Codigo string `json:"codigo"`
	}
	if err = c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("envie {codigo}"))
		return
	}
	ctx := c.Request.Context()
	desafio, err := svc.DesafioDaSolicitacaoManual(ctx, adminID, id)
	if responderErroPagamentoManual(c, err) {
		return
	}
	// Uma solicitação já concluída devolve o resultado sem pedir o código outra vez.
	if res, e := svc.ConfirmarPagamentoManualConcluido(ctx, finance.FinanceiroService, adminID, id); e == nil && res != nil {
		c.JSON(http.StatusOK, gin.H{"message": "pagamento já registado", "data": res})
		return
	}
	if _, err = doisFatores(c).Verificar(ctx, desafio, req.Codigo, services.DoisFatoresFinalidadePagamentoManual, &services.UsuarioDoisFatores{ID: adminID, Tipo: "admin"}); err != nil {
		apoio.ResponderErroDoisFatores(c, err, http.StatusBadRequest)
		return
	}
	res, err := svc.ConfirmarPagamentoManual(ctx, finance.FinanceiroService, apoio.AuditoriaDaRequisicao(c, adminID, "admin"), adminID, id, c.ClientIP())
	if responderErroPagamentoManual(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "pagamento registado; o módulo foi ativado com origem manual", "data": res})
}

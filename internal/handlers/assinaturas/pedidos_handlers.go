package assinaturas

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/finance"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/utils"
)

// Contratação paga de módulos e compra de excedente (Parte 10). Todas as
// rotas são reservadas à academia e isentas do bloqueio por módulo (a academia
// sempre entra para pagar). A cobrança sai no provedor ativo do Spuri; a
// ativação acontece quando o pagamento é confirmado (webhook, consulta ou
// reconciliação), nunca nesta resposta.

func academiaDoPedido(c *gin.Context, svc *modulos.Servico) (uuid.UUID, string, bool) {
	codigo, ok := codigoDaAcademia(c, svc)
	if !ok {
		return uuid.Nil, "", false
	}
	id, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithUnauthorizedError(c)
		return uuid.Nil, "", false
	}
	return id, codigo, true
}

func responderErroPedido(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	var pendente *modulos.ErrPedidoPendente
	var emissao *modulos.ErroEmissao
	switch {
	case errors.As(err, &pendente):
		utils.RespondWithErrorData(c, http.StatusConflict, pendente.Error(), err, gin.H{"code": "pedido_pendente", "data": pendente.Pedido})
	case errors.Is(err, modulos.ErrModuloDesconhecido), errors.Is(err, modulos.ErrPlanoDesconhecido):
		utils.RespondWithNotFoundError(c, "plano")
	case errors.Is(err, modulos.ErrPedidoNaoEncontrado):
		utils.RespondWithNotFoundError(c, "pedido")
	case errors.Is(err, modulos.ErrPedidoJaPago):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "pedido_ja_pago"})
	case errors.Is(err, modulos.ErrSemGestaoEmCurso):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "sem_gestao_em_curso"})
	case errors.Is(err, modulos.ErrPagamentoIndisponivel):
		utils.RespondWithErrorData(c, http.StatusServiceUnavailable, err.Error(), err, gin.H{"code": "pagamento_indisponivel"})
	case errors.Is(err, finance.ErrMetodoIndisponivel):
		utils.RespondWithErrorData(c, http.StatusBadRequest, err.Error(), err, gin.H{"code": "metodo_indisponivel"})
	case errors.Is(err, modulos.ErrPlanoGratuito), errors.Is(err, modulos.ErrLimiteInvalido), errors.Is(err, modulos.ErrQuantidadeInvalida),
		errors.Is(err, modulos.ErrLimiteAbaixoDosAtivos), errors.Is(err, modulos.ErrMetodoInvalido), errors.Is(err, modulos.ErrTelefoneObrigatorio):
		utils.RespondWithValidationError(c, err)
	case errors.Is(err, finance.ErrCobrancaEmAberto), errors.Is(err, finance.ErrConflict):
		utils.RespondWithErrorData(c, http.StatusConflict, "já existe uma cobrança em aberto para este pedido", err, gin.H{"code": "pedido_pendente"})
	case errors.Is(err, finance.ErrUpstream):
		utils.RespondWithErrorData(c, http.StatusServiceUnavailable, "o provedor de pagamento está indisponível; tente de novo em instantes", err, gin.H{"code": "pagamento_indisponivel"})
	case errors.As(err, &emissao):
		// Recusa do provedor (telefone inválido, valor fora dos limites...).
		utils.RespondWithValidationError(c, emissao.Err)
	default:
		utils.RespondWithInternalError(c, err)
	}
	return true
}

// MetodosPagamentoModulos — GET /academia/modulos/pagamento. O que a academia
// pode usar para pagar o Spuri: o provedor ativo do Spuri e os seus métodos.
// Sem provedor configurado, configurado=false e a lista vem vazia.
func MetodosPagamentoModulos(c *gin.Context) {
	svc := servico(c)
	if _, _, ok := academiaDoPedido(c, svc); !ok {
		return
	}
	m, err := svc.MetodosDePagamento(c.Request.Context(), apoio.FinanceiroService)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	metodos := m.Metodos
	if metodos == nil {
		metodos = []string{}
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"configurado": m.Configurado, "provedor": m.Provedor, "metodos": metodos}})
}

type corpoContratacao struct {
	Modulo   string `json:"modulo"`
	Plano    string `json:"plano"`
	Limite   int    `json:"limite"`
	Metodo   string `json:"metodo"`
	Telefone string `json:"telefone"`
}

// ContratarModulo — POST /academia/modulos/contratacoes. Cria o pedido ao preço
// vigente (congelado nele) e emite a cobrança no provedor do Spuri. 201 com o
// pedido e como pagar; 200 se o mesmo pedido já estava aberto (reaproveitado).
func ContratarModulo(c *gin.Context) {
	svc := servico(c)
	academiaID, codigo, ok := academiaDoPedido(c, svc)
	if !ok {
		return
	}
	var body corpoContratacao
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	v, reaproveitado, err := svc.CriarContratacao(c.Request.Context(), apoio.FinanceiroService, modulos.EntradaContratacao{
		AcademiaID: academiaID, CodigoAcademia: codigo, Modulo: strings.TrimSpace(body.Modulo), Plano: strings.TrimSpace(body.Plano),
		Limite: body.Limite, Metodo: body.Metodo, Telefone: body.Telefone, IP: c.ClientIP()})
	if responderErroPedido(c, err) {
		return
	}
	responderPedidoCriado(c, v, reaproveitado)
}

type corpoExcedente struct {
	Quantidade int    `json:"quantidade"`
	Metodo     string `json:"metodo"`
	Telefone   string `json:"telefone"`
}

// ComprarExcedente — POST /academia/modulos/excedente. Cobrança única do
// excedente de estudantes (uma linha por módulo com período pago em curso). O
// limite só sobe depois do pagamento completo.
func ComprarExcedente(c *gin.Context) {
	svc := servico(c)
	academiaID, codigo, ok := academiaDoPedido(c, svc)
	if !ok {
		return
	}
	var body corpoExcedente
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	v, reaproveitado, err := svc.CriarExcedente(c.Request.Context(), apoio.FinanceiroService, modulos.EntradaExcedente{
		AcademiaID: academiaID, CodigoAcademia: codigo, Quantidade: body.Quantidade, Metodo: body.Metodo, Telefone: body.Telefone, IP: c.ClientIP()})
	if responderErroPedido(c, err) {
		return
	}
	responderPedidoCriado(c, v, reaproveitado)
}

func responderPedidoCriado(c *gin.Context, v *modulos.PedidoView, reaproveitado bool) {
	if reaproveitado {
		c.JSON(http.StatusOK, gin.H{"message": "este pedido já estava aberto; pague a cobrança existente", "reaproveitado": true, "data": v})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "pedido criado; o módulo ativa quando o pagamento for confirmado", "reaproveitado": false, "data": v})
}

// ListarPedidosModulos — GET /academia/modulos/pedidos?limit=&offset=.
func ListarPedidosModulos(c *gin.Context) {
	svc := servico(c)
	_, codigo, ok := academiaDoPedido(c, svc)
	if !ok {
		return
	}
	limit, offset := apoio.GetPaginationParams(c)
	itens, total, err := svc.ListarPedidos(c.Request.Context(), apoio.FinanceiroService, codigo, limit, offset)
	if responderErroPedido(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": itens, "total": total, "limit": limit, "offset": offset})
}

// ObterPedidoModulo — GET /academia/modulos/pedidos/:id[?atualizar=true]. Com
// atualizar=true pergunta ao provedor o estado da cobrança (como o webhook faz)
// e aplica o pagamento se ele já foi confirmado.
func ObterPedidoModulo(c *gin.Context) {
	svc := servico(c)
	_, codigo, ok := academiaDoPedido(c, svc)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithNotFoundError(c, "pedido")
		return
	}
	atualizar := strings.EqualFold(c.Query("atualizar"), "true") || c.Query("atualizar") == "1"
	v, err := svc.ObterPedido(c.Request.Context(), apoio.FinanceiroService, codigo, id, atualizar, c.ClientIP())
	if responderErroPedido(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": v})
}

// CancelarPedidoModulo — POST /academia/modulos/pedidos/:id/cancelar. Fecha a
// cobrança aberta e libera o módulo para um novo pedido. Pedido pago, ou com
// pagamento em andamento, não se cancela (409 pedido_ja_pago).
func CancelarPedidoModulo(c *gin.Context) {
	svc := servico(c)
	academiaID, codigo, ok := academiaDoPedido(c, svc)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithNotFoundError(c, "pedido")
		return
	}
	var body struct {
		Motivo string `json:"motivo"`
	}
	_ = c.ShouldBindJSON(&body)
	v, err := svc.CancelarPedido(c.Request.Context(), apoio.FinanceiroService, academiaID, codigo, id, body.Motivo, c.ClientIP())
	if responderErroPedido(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "pedido cancelado", "data": v})
}

package finance

// Parte comum do HTTP do financeiro (Plano 1, Parte 2). Antes viviam em
// handlers/apoio, que não pode importar este pacote (ver doc.go).

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"spuri/internal/domain/aggregates"
	"spuri/internal/utils"
)

// FinanceiroService is initialised with the application database in initDB.
var FinanceiroService = NewService(nil)

func FinanceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		utils.RespondWithNotFoundError(c, "recurso financeiro")
	case errors.Is(err, ErrPagamentoEmAndamento):
		utils.RespondWithConflictError(c, ErrPagamentoEmAndamento.Error())
	case errors.Is(err, ErrPagamentoExistente):
		utils.RespondWithConflictError(c, ErrPagamentoExistente.Error())
	case errors.Is(err, ErrCobrancaNaoMarcavel):
		utils.RespondWithConflictError(c, ErrCobrancaNaoMarcavel.Error())
	case errors.Is(err, ErrConflict):
		utils.RespondWithConflictError(c, "operação financeira equivalente em processamento")
	case errors.Is(err, ErrUpstream):
		utils.RespondWithServiceUnavailable(c, err)
	default:
		utils.RespondWithValidationError(c, err)
	}
}

// Métodos de pagamento como o PAGADOR (estudante) os vê (Tarefa 121).
//
// Regra única, em PagamentoDisponivel: só aparecem os métodos habilitados pela
// academia que o provedor ativo dela suporta; quando a lista fica vazia, um
// aviso (codigo + mensagem) explica o motivo. Os campos de aviso são aditivos:
// clientes antigos ignoram-nos.

// SolicitacaoServicoExtraParaPagador ajusta a serialização de uma solicitação
// (já em gin.H) aos métodos que o estudante realmente pode usar para pagar a
// taxa de inscrição. disps guarda a consulta ao provedor por academia.
func SolicitacaoServicoExtraParaPagador(ctx context.Context, disps map[string]PagamentoDisponivel, s *aggregates.SolicitacaoServicoExtra, h gin.H) gin.H {
	if len(s.MetodosPagamentoTaxaInscricao) == 0 && s.ValorTaxaInscricao <= 0 {
		return h // sem taxa de inscrição: nada a pagar nem a explicar
	}
	disp, ok := disps[s.CodigoAcademia]
	if !ok {
		disp = FinanceiroService.PagamentoDisponivel(ctx, s.CodigoAcademia)
		disps[s.CodigoAcademia] = disp
	}
	metodos := disp.Filtrar(s.MetodosPagamentoTaxaInscricao)
	h["metodos_pagamento_taxa_inscricao"] = metodos
	if aviso := disp.Aviso(s.MetodosPagamentoTaxaInscricao, metodos); aviso != nil {
		h["metodos_pagamento_taxa_inscricao_aviso"] = aviso
	}
	return h
}

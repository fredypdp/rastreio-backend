package servicosextras

// Catálogo como o pagador o vê. Saiu de handlers/apoio (Plano 1, Parte 2)
// porque usa o financeiro, que apoio não pode importar.

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"spuri/internal/cadastros"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/finance"
	"spuri/internal/middleware"
	"spuri/internal/utils"
)

// metodosParaPagador filtra os métodos pelo provedor ativo da academia e
// devolve os avisos quando nenhum sobra (Tarefa 121).
func metodosParaPagador(disp finance.PagamentoDisponivel, res cadastros.ServicoResolvido, h gin.H) {
	if !res.Gratuito {
		m := disp.Filtrar(res.Metodos)
		h["metodos_pagamento"] = m
		if av := disp.Aviso(res.Metodos, m); av != nil {
			h["metodos_pagamento_aviso"] = av
		}
	} else {
		h["metodos_pagamento"] = []string{}
	}
	if res.Taxa.Valor > 0 {
		mt := disp.Filtrar(res.Taxa.Metodos)
		h["metodos_pagamento_taxa_inscricao"] = mt
		if av := disp.Aviso(res.Taxa.Metodos, mt); av != nil {
			h["metodos_pagamento_taxa_inscricao_aviso"] = av
		}
	} else {
		h["metodos_pagamento_taxa_inscricao"] = []string{}
	}
}

// ajusteDoPagador consulta uma vez o provedor ativo da academia.
func ajusteDoPagador(c *gin.Context, codigo string) apoio.AjusteDeMetodos {
	disp := finance.FinanceiroService.PagamentoDisponivel(c.Request.Context(), codigo)
	return func(res cadastros.ServicoResolvido, h gin.H) { metodosParaPagador(disp, res, h) }
}

// ListarServicosExtrasPublico: catálogo público da academia (sem estudante, sem
// filtro de elegibilidade), só o que está ativo e configurado.
func ListarServicosExtrasPublico(c *gin.Context) {
	codigo := c.Param("codigo_academia")
	out, _, err := apoio.CatalogoParaPagador(c, codigo, nil, ajusteDoPagador(c, codigo))
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ListarServicosExtrasCatalogoEstudante: o catálogo do estudante autenticado,
// já filtrado pela elegibilidade (ano/curso atual).
func ListarServicosExtrasCatalogoEstudante(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	est, e := apoio.GetEstudanteProjection(c).GetByID(uid)
	if e != nil || est == nil {
		utils.RespondWithForbiddenError(c, "estudante não encontrado")
		return
	}
	// SEC-15 / D10: estudante desvinculado (inativo) ou deletado não vê catálogo
	if !apoio.EstudanteVinculado(est.Status) {
		c.JSON(http.StatusOK, gin.H{"transporte": nil, "atividades": []any{}, "total": 0})
		return
	}
	if est.CodigoAcademia == nil {
		utils.RespondWithForbiddenError(c, "estudante não está vinculado a uma instituição")
		return
	}
	out, _, err := apoio.CatalogoParaPagador(c, *est.CodigoAcademia, est, ajusteDoPagador(c, *est.CodigoAcademia))
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

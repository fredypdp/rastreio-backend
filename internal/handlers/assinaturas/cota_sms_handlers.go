package assinaturas

// Cota de SMS (Plano 1, Parte 23).

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"spuri/internal/cotasms"
	"spuri/internal/handlers/apoio"
	"spuri/internal/modulos"
	"spuri/internal/notificacoes"
	"spuri/internal/utils"
)

func paginacao(c *gin.Context) (limite, offset int) {
	limite, _ = strconv.Atoi(c.Query("limit"))
	if limite <= 0 || limite > 100 {
		limite = 20
	}
	offset, _ = strconv.Atoi(c.Query("offset"))
	return limite, max(offset, 0)
}

// responderCota devolve saldo, extrato e pacotes de um dono.
func responderCota(c *gin.Context, svc *modulos.Servico, dono string) {
	ctx, base := c.Request.Context(), apoio.GetDbClient(c).DB()
	if err := svc.GarantirPrecosIniciais(ctx); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	limite, offset := paginacao(c)
	cota, err := cotasms.Saldo(ctx, base, dono)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	extrato, total, err := cotasms.Extrato(ctx, base, dono, limite, offset)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	pacotes, err := svc.PacotesComPreco(ctx)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"cota": cota, "extrato": extrato, "total": total, "pacotes": pacotes}})
}

// CotaSMSDaAcademia — GET /academia/comunicacao/cota.
func CotaSMSDaAcademia(c *gin.Context) {
	svc := servico(c)
	if svc == nil {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	codigo, ok := codigoDaAcademia(c, svc)
	if !ok {
		return
	}
	responderCota(c, svc, codigo)
}

// SaldoSMSDoSpuri — GET /admin/comunicacao/cota-spuri (só FPP). Consulta o
// provedor e devolve: saldo no provedor, reservado às academias, disponível do
// Spuri, histórico de carregamentos e os movimentos antigos da cota do Spuri.
func SaldoSMSDoSpuri(c *gin.Context) {
	client := apoio.GetDbClient(c)
	ctx := c.Request.Context()
	limite, offset := paginacao(c)
	resumo, carregamentos, falhou, err := notificacoes.SituacaoDoSaldo(ctx, client)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	extrato, total, err := cotasms.Extrato(ctx, client.DB(), cotasms.DonoSpuri, limite, offset)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"tem_leitura": resumo.TemLeitura, "saldo_provedor": resumo.SaldoProvedor,
		"reservado_academias": resumo.Reservado, "disponivel_spuri": resumo.Disponivel,
		"postpaid": resumo.Postpaid, "lido_em": resumo.LidoEm, "consulta_falhou": falhou,
		"carregamentos": carregamentos, "extrato": extrato, "total": total,
	}})
}

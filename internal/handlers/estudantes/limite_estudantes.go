package estudantes

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/utils"
)

// Limite de cadastro de estudantes (Parte 9).
//
// O cadastro (individual e cada item do lote) só deixa passar enquanto os
// estudantes ATIVOS vinculados à academia forem menos que o limite vigente da
// Gestão Acadêmica. A garantia é a reserva atómica de vaga
// (modulos.Servico.ReservarVaga): dois cadastros ao mesmo tempo não passam do
// limite. No lote, a pré-verificação recusa o lote INTEIRO e informa quantas
// vagas restam; a reserva por item continua a ser a garantia final.

// CodigoErroLimiteEstudantes é o código estável da recusa por limite.
const CodigoErroLimiteEstudantes = "limite_estudantes"

func responderLimiteEstudantes(c *gin.Context, v modulos.Vagas, pedidos int) {
	msg := fmt.Sprintf("Limite de estudantes atingido (%d). Compre o excedente para cadastrar mais estudantes.", v.Limite)
	dados := gin.H{
		"code": CodigoErroLimiteEstudantes, "modulo": modulos.GestaoAcademica,
		"limite": v.Limite, "estudantes_ativos": v.Ativos, "vagas_restantes": v.Restam,
		"pode_comprar_excedente": true,
	}
	if pedidos > 1 {
		msg = fmt.Sprintf("O lote tem %d estudantes, mas restam %d vagas (limite %d). O lote foi recusado inteiro: reduza o lote ou compre o excedente.", pedidos, v.Restam, v.Limite)
		dados["pedidos"] = pedidos
	}
	utils.RespondWithErrorData(c, http.StatusConflict, msg, nil, dados)
}

// reservarVagaEstudante toma uma vaga antes de gravar o estudante. Devolve false
// quando já respondeu (limite atingido ou erro).
func reservarVagaEstudante(c *gin.Context, codigoAcademia string) (*modulos.VagaReservada, bool) {
	client := apoio.GetDbClient(c)
	if client == nil {
		utils.RespondWithInternalError(c, errors.New("cliente de banco ausente"))
		return nil, false
	}
	vaga, v, err := modulos.ParaCliente(client).ReservarVaga(c.Request.Context(), codigoAcademia)
	switch {
	case errors.Is(err, modulos.ErrLimiteDeEstudantes):
		responderLimiteEstudantes(c, v, 1)
		return nil, false
	case err != nil:
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	return vaga, true
}

// verificarVagasDoLote recusa o lote inteiro se ele ultrapassa as vagas.
func verificarVagasDoLote(c *gin.Context, tamanho int) bool {
	academiaID, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithUnauthorizedError(c)
		return false
	}
	academia, err := apoio.GetAcademiaProjection(c).GetByID(academiaID)
	if err != nil || academia == nil {
		utils.RespondWithError(c, http.StatusNotFound, "instituição não encontrada", err)
		return false
	}
	v, err := modulos.ParaCliente(apoio.GetDbClient(c)).Vagas(c.Request.Context(), academia.CodigoAcademia)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return false
	}
	if tamanho > v.Restam {
		responderLimiteEstudantes(c, v, tamanho)
		return false
	}
	return true
}

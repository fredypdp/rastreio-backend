package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"spuri/internal/db"
	"spuri/internal/modulos"
	"spuri/internal/utils"
)

// Bloqueio por módulo (Parte 9).
//
// Roda dentro do AuthMiddleware, DEPOIS da identidade efetiva: o secretário já
// age como a academia e o encarregado como o educando, então o módulo
// consultado é o da academia certa. A regra de cada rota vem da tabela
// declarada em internal/modulos/rotas.go.
//
//   - módulo inativo mas já usado (situação "consulta"): a consulta (GET/HEAD) passa e a ação é
//     recusada;
//   - módulo NUNCA usado pela academia (situação "oculto", Parte 14): nem a consulta passa
//     (exceto as de ConsultaLivreComModuloOculto);
//   - recurso excluído do plano ativo (ex.: cadastro de estudantes na
//     demonstração): a ação é recusada com recurso_indisponivel;
//   - rota ação sem declaração: recusada (negar por padrão) — o teste de
//     cobertura do router garante que isso nunca aconteça em produção;
//   - administradores e rotas isentas (autenticação, assinatura, pagamento de
//     módulos, webhooks, admin e sistema) não são bloqueados.

// MensagemServicoIndisponivel é o texto genérico (regra 10): o código estável e
// o id do módulo vão em data, para o front montar o aviso de contratação.
const MensagemServicoIndisponivel = "Serviço indisponível no momento"

func aplicarModulo(c *gin.Context) bool {
	tipo, _ := GetUserType(c)
	if tipo == "admin" {
		return true
	}
	metodo, caminho := c.Request.Method, c.FullPath()
	consultaPorMetodo := metodo == http.MethodGet || metodo == http.MethodHead || metodo == http.MethodOptions
	regra, declarada := modulos.RegraDaRota(metodo, caminho)
	if !declarada {
		if consultaPorMetodo {
			return true
		}
		responderPortaNegada(c, http.StatusForbidden, "rota_sem_modulo", MensagemServicoIndisponivel, gin.H{"metodo": metodo})
		return false
	}
	if regra.Isenta || regra.Modulo == "" {
		return true
	}
	clientRaw, existe := c.Get("dbClient")
	if !existe {
		log.Printf("⚠️ [Modulos] dbClient ausente no contexto — path: %s", c.Request.URL.Path)
		return true
	}
	svc := modulos.ParaCliente(clientRaw.(*db.Client))
	codigo, err := codigoDaAcademiaDoUsuario(c, svc, tipo)
	if err != nil {
		utils.RespondWithError(c, http.StatusServiceUnavailable, "serviço temporariamente indisponível. Tente novamente em instantes.", err)
		c.Abort()
		return false
	}
	if codigo == "" {
		return true // sem academia vinculada não há módulo a conferir
	}
	estado, err := svc.Estado(c.Request.Context(), codigo, regra.Modulo)
	if err != nil {
		utils.RespondWithError(c, http.StatusServiceUnavailable, "serviço temporariamente indisponível. Tente novamente em instantes.", err)
		c.Abort()
		return false
	}
	_, temAtor := c.Get("ator_id")
	dados := gin.H{"modulo": regra.Modulo, "pode_contratar": tipo == "academia" && !temAtor}
	if regra.Consulta {
		// Consulta: passa com o módulo ativo ou em "consulta" (já usado). Só o módulo NUNCA usado
		// ("oculto") a recusa, salvo as poucas consultas que o front faz antes de qualquer contratação.
		if estado.Situacao == modulos.SituacaoOculto && !modulos.ConsultaLivreComModuloOculto(metodo, caminho) {
			responderPortaNegada(c, http.StatusForbidden, modulos.CodigoModuloInativo, MensagemServicoIndisponivel, dados)
			return false
		}
		return true
	}
	if !estado.Ativo {
		responderPortaNegada(c, http.StatusForbidden, modulos.CodigoModuloInativo, MensagemServicoIndisponivel, dados)
		return false
	}
	if regra.Recurso != "" {
		for _, r := range estado.RecursosExcluidos {
			if r == regra.Recurso {
				dados["recurso"] = regra.Recurso
				dados["plano"] = estado.Plano
				responderPortaNegada(c, http.StatusForbidden, modulos.CodigoRecursoIndisp, MensagemServicoIndisponivel, dados)
				return false
			}
		}
	}
	return true
}

// codigoDaAcademiaDoUsuario descobre a academia em que o usuário atua: a
// academia (inclusive o secretário, que já a traz no contexto), o professor
// (vínculo na conta) e o estudante (vínculo atual).
func codigoDaAcademiaDoUsuario(c *gin.Context, svc *modulos.Servico, tipo string) (string, error) {
	if v, ok := c.Get("codigo_academia"); ok {
		if cod, _ := v.(string); cod != "" {
			return cod, nil
		}
	}
	id, ok := GetUserID(c)
	if !ok {
		return "", nil
	}
	switch tipo {
	case "academia":
		return svc.CodigoDaAcademia(c.Request.Context(), id)
	case "estudante":
		return svc.CodigoDoEstudante(c.Request.Context(), id)
	}
	return "", nil
}

// CodigoAcademiaDoUsuario devolve a academia em que o usuário atua (vazio se
// não houver), já com a identidade efetiva aplicada. É usado pelos handlers de
// "Módulos ativos" para responder pelo módulo da academia certa.
func CodigoAcademiaDoUsuario(c *gin.Context) (string, error) {
	clientRaw, existe := c.Get("dbClient")
	if !existe {
		return "", nil
	}
	tipo, _ := GetUserType(c)
	return codigoDaAcademiaDoUsuario(c, modulos.ParaCliente(clientRaw.(*db.Client)), tipo)
}

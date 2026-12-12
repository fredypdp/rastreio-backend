package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"spuri/internal/db"
	"spuri/internal/facturacao"
	"spuri/internal/finance"
	"spuri/internal/handlers/apoio"
	"spuri/internal/modulos"
)

// aplicarEfeitosPagamento executa os efeitos de negócio de uma cobrança
// confirmada como paga que NÃO vivem no pacote finance: vínculo e lançamento
// do serviço extra e, desde a Parte 10, a ativação do módulo (ou a soma do
// excedente) de uma cobrança do Spuri. A propina é confirmada dentro do
// próprio Service. É a definição única desses efeitos, usada pelo webhook, pela
// consulta manual e pelo job de reconciliação; todos os passos são idempotentes
// (reaplicar sobre uma cobrança já efetivada não muda nada), por isso o
// chamador pode repetir esta função até ela dar certo.
//
// identificador é o id interno, o id do provedor ou o id do comerciante da
// cobrança.
func aplicarEfeitosPagamento(c *gin.Context, identificador, actorID, actorType, ip string) error {
	if err := aplicarEfeitosDeNegocio(c, identificador, actorID, actorType, ip); err != nil {
		return err
	}
	// Parte 12: com os efeitos aplicados, regista o comprovativo (FR) da cobrança.
	// Nunca faz o pagamento falhar: o documento tem fila e nova tentativa própria.
	registrarComprovativo(c.Request.Context(), identificador)
	return nil
}

// registrarComprovativo cria o registro do recibo da cobrança paga (idempotente).
func registrarComprovativo(ctx context.Context, identificador string) {
	s := facturacao.Padrao
	if s == nil {
		return
	}
	id, err := apoio.FinanceiroService.CobrancaIDDe(ctx, identificador)
	if err != nil {
		log.Printf("facturação: cobrança %q não resolvida: %v", identificador, err)
		return
	}
	if err := s.RegistrarPagamento(ctx, id); err != nil && !errors.Is(err, facturacao.ErrModuloInativo) {
		log.Printf("facturação: documento da cobrança %s não registrado: %v", id, err)
	}
}

func aplicarEfeitosDeNegocio(c *gin.Context, identificador, actorID, actorType, ip string) error {
	ctx := c.Request.Context()
	if cobrancaID, ok := apoio.FinanceiroService.CobrancaEhDeModulo(ctx, identificador); ok {
		return aplicarEfeitoDeModulo(c, cobrancaID, ip)
	}
	if codigo, tipo, mes, ano, err := apoio.FinanceiroService.DadosServicoExtraDaCobranca(ctx, identificador); err == nil && codigo != "" {
		switch tipo {
		case "taxa_inscricao":
			if err := apoio.EfetivarVinculoServicoExtraPago(c, codigo); err != nil {
				return err
			}
		case "mensalidade", "preco_unico":
			_ = apoio.FinanceiroService.ConfirmarLancamentoServicoExtraPago(ctx, codigo, tipo, ano, mes, actorID, actorType, ip)
		}
	}
	return nil
}

// aplicarEfeitoDeModulo ativa o módulo (ou soma o excedente) do pedido que a
// cobrança paga. Idempotente: o pedido só é aplicado uma vez. Um valor que não
// confere com o do pedido nunca ativa nada; fica no log para o FPP e não faz o
// webhook falhar, porque repetir não o resolveria.
func aplicarEfeitoDeModulo(c *gin.Context, cobrancaID uuid.UUID, ip string) error {
	client := apoio.GetDbClient(c)
	if client == nil {
		return errors.New("cliente de banco ausente")
	}
	_, _, err := modulos.ParaCliente(client).AplicarPagamento(c.Request.Context(), apoio.FinanceiroService, cobrancaID, ip)
	if errors.Is(err, modulos.ErrPedidoDivergente) {
		log.Printf("módulos: cobrança %s paga com valor que não confere com o pedido: %v", cobrancaID, err)
		return nil
	}
	return err
}

// contextoDeSegundoPlano cria o contexto Gin sintético que os efeitos esperam
// (mesmo padrão do worker de jobs em lote), para executá-los fora de uma
// requisição HTTP.
func contextoDeSegundoPlano(ctx context.Context, client *db.Client, repo *db.AggregateRepository) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest(http.MethodPost, "/reconciliacao", nil).WithContext(ctx)
	req.RemoteAddr = "127.0.0.1:0"
	c.Request = req
	c.Set("dbClient", client)
	c.Set("repository", repo)
	return c
}

// NovosEfeitosPagamento devolve os efeitos de pagamento para o job de
// reconciliação do pacote finance (ver finance.EfeitosPagamento).
func NovosEfeitosPagamento(client *db.Client, repo *db.AggregateRepository) finance.EfeitosPagamento {
	return func(ctx context.Context, cob finance.CobrancaConfirmada) error {
		c := contextoDeSegundoPlano(ctx, client, repo)
		return aplicarEfeitosPagamento(c, cob.ID.String(), "pagamento:reconciliacao", "sistema", "reconciliacao")
	}
}

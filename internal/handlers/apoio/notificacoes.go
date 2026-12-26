package apoio

import (
	"context"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/notificacoes"
)

// Notificar enfileira um aviso DEPOIS do commit (Parte 21). A falha nunca muda a
// resposta do pedido: a alteração já aconteceu.
func Notificar(c *gin.Context, f func(ctx context.Context, s *notificacoes.Servico) error) {
	client := GetDbClient(c)
	if client == nil {
		return
	}
	if err := f(context.WithoutCancel(c.Request.Context()), notificacoes.Para(client)); err != nil {
		log.Printf("[notificacoes] aviso não enfileirado: %v", err)
	}
}

// ContatoAntes lê os contactos de uma conta antes de um terceiro os alterar.
func ContatoAntes(c *gin.Context, tipo string, id uuid.UUID) notificacoes.Conta {
	conta := notificacoes.Conta{ID: id, Tipo: tipo}
	Notificar(c, func(ctx context.Context, s *notificacoes.Servico) error {
		lida, err := s.CarregarConta(ctx, tipo, id)
		if err == nil {
			conta = lida
		}
		return err
	})
	return conta
}

// AvisarContatosAlterados avisa o contacto ANTIGO do que mudou (eventos 7 e 8).
func AvisarContatosAlterados(c *gin.Context, antes notificacoes.Conta, email, telefone *string) {
	if email != nil && antes.Email != "" && !strings.EqualFold(strings.TrimSpace(*email), antes.Email) {
		Notificar(c, func(ctx context.Context, s *notificacoes.Servico) error {
			return s.AvisarContatoAlterado(ctx, "email", antes)
		})
	}
	if telefone != nil && antes.Telefone != "" && strings.TrimSpace(*telefone) != antes.Telefone {
		Notificar(c, func(ctx context.Context, s *notificacoes.Servico) error {
			return s.AvisarContatoAlterado(ctx, "telefone", antes)
		})
	}
}

package estudantes

import (
	"context"
	"log"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
)

// EncerrarSolicitacoesBIEncarregado reprova, pelo ledger, as solicitações de
// edição do BI do encarregado que ficaram pendentes: desde a Parte 9 (Plano 2) o
// documento é da conta do encarregado e não há mais rota para decidi-las.
// Idempotente: depois da primeira execução não há o que encerrar.
func EncerrarSolicitacoesBIEncarregado(ctx context.Context, client *db.Client, repo *db.AggregateRepository) error {
	var ids []uuid.UUID
	if err := client.DB().SelectContext(ctx, &ids, `SELECT id FROM projection_solicitacoes_edicao_dados_estudante
		WHERE campo = $1 AND status = $2`, aggregates.CampoEdicaoBIEncarregado, aggregates.StatusSolicitacaoPendente); err != nil {
		return err
	}
	for _, id := range ids {
		agg, err := repo.WithContext(ctx).Load(id, "SolicitacaoEdicaoDadoEstudante")
		if err != nil {
			return err
		}
		sol := agg.(*aggregates.SolicitacaoEdicaoDadoEstudante)
		if err := sol.Reprovar("sistema", "o documento do encarregado passou para a conta do encarregado: a troca é feita lá"); err != nil {
			log.Printf("[WARN] solicitação %s não encerrada: %v", id, err)
			continue
		}
		if err := repo.WithContext(ctx).SaveWithAudit(sol, db.AuditContext{UserType: "sistema"}); err != nil {
			return err
		}
	}
	return nil
}

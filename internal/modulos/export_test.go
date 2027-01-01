package modulos

// Acesso dos testes de integração (pacote modulos_test) ao que é interno. Eles
// usam o serviço financeiro real, que importa este pacote; por isso têm de viver
// num pacote de teste externo (ver contrato_financeiro.go).

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"spuri/internal/db"
	"spuri/internal/projections"
)

const ColunasSolicitacaoManual = colunasSolicitacaoManual

var (
	ChaveTravaDemonstracao = chaveTravaDemonstracao
	DoModulo               = doModulo
	LuandaTZ               = luandaTZ
	MaisTarde              = maisTarde
)

func (s *Servico) DBX() *sqlx.DB                           { return s.dbx() }
func (s *Servico) Proj() *projections.FinanceiroProjection { return s.proj }
func (s *Servico) PrecosParaCotar(ctx context.Context) (Precos, error) {
	return s.precosParaCotar(ctx)
}

func (s *Servico) ExecutarAtribuicao(ctx context.Context, fin Financeiro, audit db.AuditContext, sol SolicitacaoManual, d DadosPagamentoManual, adminID uuid.UUID, ip string) (uuid.UUID, error, error) {
	return s.executarAtribuicao(ctx, fin, audit, sol, d, adminID, ip)
}

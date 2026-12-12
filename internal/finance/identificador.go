package finance

import (
	"context"

	"github.com/google/uuid"
)

// CobrancaIDDe resolve o identificador usado pelos efeitos de pagamento (id
// interno, id do provedor ou id do comerciante) para o id interno da cobrança.
// Só leitura; usado pela Facturação (Parte 12) para ligar o recibo à cobrança.
func (s *Service) CobrancaIDDe(ctx context.Context, identificador string) (uuid.UUID, error) {
	row, err := s.loadCharge(ctx, identificador)
	if err != nil {
		return uuid.Nil, err
	}
	return row.ID, nil
}

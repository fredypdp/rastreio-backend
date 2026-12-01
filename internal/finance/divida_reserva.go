package finance

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// Reserva de dívida (Parte 8, Garantia 3).
//
// Uma dívida (estudante + item + período) nunca tem duas cobranças abertas. A
// verificação "já existe cobrança aberta?" sozinha não basta: dois pedidos
// simultâneos passam os dois e criam duas cobranças. A restrição vive no banco:
// financeiro_dividas_reservas tem a dívida como chave primária e a reserva é
// tomada, atomicamente, antes de a cobrança ser gravada (CreateCharge e
// CreateGPOQRCode).
//
// A reserva se refaz sozinha: quem a segura pode ter terminado sem pagar
// (cancelada, falhada, expirada) ou ter caído antes de gravar a cobrança. Uma
// cobrança paga (Success) mantém a reserva: a dívida está quitada e nada novo
// pode ser cobrado por ela.

// ErrCobrancaEmAberto indica que a dívida já tem uma cobrança aberta.
var ErrCobrancaEmAberto = errors.New("esta dívida já possui cobrança em aberto")

// reservaOrfaApos é o tempo depois do qual uma reserva sem cobrança gravada é
// considerada abandonada (o processo caiu entre a reserva e o ledger).
const reservaOrfaApos = "5 minutes"

// chavesDivida devolve as chaves de dívida de um pedido de cobrança, ordenadas
// e sem repetição. Vazio para cobranças avulsas (sem dívida associada).
func chavesDivida(academia, estudante string, meses []MensalidadeSelecaoMes, inscricao, tipo string, mes, ano *int) []string {
	set := map[string]struct{}{}
	for _, m := range meses {
		set[fmt.Sprintf("m|%s|%s|%s|%02d", strings.TrimSpace(academia), strings.TrimSpace(estudante), strings.TrimSpace(m.AnoLetivo), m.Mes)] = struct{}{}
	}
	if strings.TrimSpace(inscricao) != "" {
		set[fmt.Sprintf("s|%s|%s|%s|%s", strings.TrimSpace(inscricao), strings.TrimSpace(tipo), inteiroOuZero(ano), inteiroOuZero(mes))] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func inteiroOuZero(v *int) string {
	if v == nil {
		return "0"
	}
	return strconv.Itoa(*v)
}

// reservarDividas toma a reserva de todas as chaves para a cobrança id. Se uma
// delas já está com outra cobrança aberta, devolve ErrCobrancaEmAberto sem
// deixar reserva nenhuma tomada por esta chamada.
func (s *Service) reservarDividas(ctx context.Context, id uuid.UUID, chaves []string) error {
	var tomadas []string
	for _, chave := range chaves {
		var got string
		err := s.client.DB().QueryRowContext(ctx, `INSERT INTO financeiro_dividas_reservas (chave, charge_id) VALUES ($1, $2)
			ON CONFLICT (chave) DO UPDATE SET charge_id = EXCLUDED.charge_id, reservada_em = now()
			WHERE EXISTS (SELECT 1 FROM financeiro_cobrancas c
					WHERE c.id = financeiro_dividas_reservas.charge_id
					AND lower(COALESCE(c.payload->>'status','')) IN ('cancelada','falhada','failed','cancelled','expired'))
				OR (NOT EXISTS (SELECT 1 FROM financeiro_cobrancas c WHERE c.id = financeiro_dividas_reservas.charge_id)
					AND financeiro_dividas_reservas.reservada_em < now() - interval '`+reservaOrfaApos+`')
			RETURNING chave`, chave, id.String()).Scan(&got)
		switch {
		case err == nil:
			tomadas = append(tomadas, chave)
		case errors.Is(err, sql.ErrNoRows):
			s.liberarDividas(ctx, id, tomadas)
			return ErrCobrancaEmAberto
		default:
			s.liberarDividas(ctx, id, tomadas)
			return err
		}
	}
	return nil
}

// liberarDividas devolve as reservas que a cobrança id tomou. Só apaga as que
// ainda são dela. Chamado quando a cobrança não chega a ser criada; as demais
// saídas (cancelada, falhada, expirada) se refazem sozinhas na próxima reserva.
func (s *Service) liberarDividas(ctx context.Context, id uuid.UUID, chaves []string) {
	for _, chave := range chaves {
		_, _ = s.client.DB().ExecContext(ctx, `DELETE FROM financeiro_dividas_reservas WHERE chave=$1 AND charge_id=$2`, chave, id.String())
	}
}

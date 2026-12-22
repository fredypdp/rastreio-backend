package db

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ============================================================================
// Regra 21 — histórico de vínculo do professor e do secretário com a academia
// (migration 161, tabela CRUD vinculos_conta_academia)
// ============================================================================
//
// Cada período em que a conta esteve ligada à academia é uma linha. Criar a
// conta abre o período; desativar ou eliminar fecha; reativar abre outro. Tudo
// acontece na MESMA transação do comando de conta (Efeito de armazenamentoConta),
// então o histórico nunca diverge do estado.

// TabelaVinculosConta é a tabela do histórico (CRUD: nunca reconstruída).
const TabelaVinculosConta = "vinculos_conta_academia"

// Motivos de fim de vínculo.
const (
	MotivoVinculoContaDesativada = "conta_desativada"
	MotivoVinculoContaEliminada  = "conta_eliminada"
)

func contaTemVinculoComAcademia(tipo string) bool {
	return tipo == "secretario" || tipo == "professor"
}

// abrirVinculoContaTx abre o período da conta com a academia, se não houver um
// aberto (idempotente: o índice único parcial garante um só aberto por conta).
func abrirVinculoContaTx(ctx context.Context, tx *sqlx.Tx, contaID uuid.UUID, tipo, codigoAcademia string, quando time.Time) error {
	if !contaTemVinculoComAcademia(tipo) || codigoAcademia == "" {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO `+TabelaVinculosConta+` (conta_id, tipo, codigo_academia, vinculado_em)
		SELECT $1, $2, $3, $4
		 WHERE NOT EXISTS (SELECT 1 FROM `+TabelaVinculosConta+` WHERE conta_id = $1 AND desvinculado_em IS NULL)`,
		contaID, tipo, codigoAcademia, quando)
	return err
}

// fecharVinculoContaTx encerra o período aberto da conta (sem erro se não houver).
func fecharVinculoContaTx(ctx context.Context, tx *sqlx.Tx, contaID uuid.UUID, quando time.Time, motivo string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE `+TabelaVinculosConta+`
		   SET desvinculado_em = GREATEST($1::timestamptz, vinculado_em), motivo_desvinculo = $2
		 WHERE conta_id = $3 AND desvinculado_em IS NULL`, quando, motivo, contaID)
	return err
}

// reabrirVinculoContaTx abre um novo período para a conta reativada, lendo o
// tipo e a academia da própria conta.
func reabrirVinculoContaTx(ctx context.Context, tx *sqlx.Tx, contaID uuid.UUID, quando time.Time) error {
	var tipo string
	var codigo sql.NullString
	if err := tx.QueryRowxContext(ctx,
		`SELECT tipo, codigo_academia FROM `+tabelaContasPessoa+` WHERE id = $1`, contaID).Scan(&tipo, &codigo); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	return abrirVinculoContaTx(ctx, tx, contaID, tipo, codigo.String, quando)
}

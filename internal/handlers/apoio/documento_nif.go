package apoio

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
)

// Tarefa 149 — documento NIF (PDF) da academia.
//
// O PDF deixou de ser obrigatório quando o NIF é preenchido (como no estudante, em que a
// falta de documento é um estado, não um impedimento): a academia fica com a "anexação do
// documento NIF pendente" até o anexar. Não é um status da conta: a academia usa tudo
// normalmente; só aparece o aviso.

const (
	DocumentoNIFAnexado        = "anexado"
	DocumentoNIFPendente       = "pendente"
	DocumentoNIFNaoAplicavel   = "nao_aplicavel" // academia sem NIF
	RotuloDocumentoNIFPendente = "anexação do documento NIF pendente"
)

// DocumentoNIFStatus diz se o documento NIF da academia está anexado. Sem NIF preenchido não
// há documento a anexar. Erro de consulta é tratado como pendente (o aviso só incomoda; nunca
// bloqueia).
func DocumentoNIFStatus(ctx context.Context, client *db.Client, codigoAcademia, nif string) string {
	if strings.TrimSpace(nif) == "" {
		return DocumentoNIFNaoAplicavel
	}
	var existe bool
	if err := client.DB().QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM academia_documento_nif WHERE codigo_academia = $1)`, codigoAcademia).Scan(&existe); err != nil || !existe {
		return DocumentoNIFPendente
	}
	return DocumentoNIFAnexado
}

// DocumentoNIFStatusDaAcademia é o mesmo estado para quem já sabe que a academia tem NIF (o
// NIF é obrigatório no cadastro): usado nas listagens, que não trazem o NIF.
func DocumentoNIFStatusDaAcademia(ctx context.Context, client *db.Client, codigoAcademia string) string {
	return DocumentoNIFStatus(ctx, client, codigoAcademia, "obrigatorio-no-cadastro")
}

// RotuloDocumentoNIF devolve o texto do estado pendente, ou vazio nos outros casos.
func RotuloDocumentoNIF(status string) string {
	if status == DocumentoNIFPendente {
		return RotuloDocumentoNIFPendente
	}
	return ""
}

// RegistrarDocumentoNIFAnexado marca o documento como anexado (idempotente: reenviar o PDF
// só atualiza a data), com auditoria na mesma transação.
func RegistrarDocumentoNIFAnexado(ctx context.Context, client *db.Client, audit db.AuditContext, academiaID uuid.UUID, codigoAcademia, por string) error {
	return client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO academia_documento_nif (codigo_academia, anexado_em, anexado_por) VALUES ($1, now(), $2)
			ON CONFLICT (codigo_academia) DO UPDATE SET anexado_em = now(), anexado_por = EXCLUDED.anexado_por`, codigoAcademia, por); err != nil {
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: "DocumentoNIFAcademia", EntidadeID: academiaID.String(), AcademiaID: academiaID.String(),
			Acao: "DocumentoNIFAnexado", Depois: map[string]any{"codigo_academia": codigoAcademia},
		})
	})
}

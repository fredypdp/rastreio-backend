package apoio

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/modulos"
)

// Tarefa 148 — credenciais pendentes da demonstração.
//
// Durante a demonstração gratuita a academia pode cadastrar estudantes e
// encarregados, mas o Spuri não emite SMS por conta própria: as credenciais
// ficam PENDENTES (tabela credenciais_envio_pendente, sem senha nem código,
// regra 19) e só seguem quando a Gestão Acadêmica está paga, a pedido da
// academia (POST /academia/credenciais-pendentes/enviar). No envio gera-se uma
// senha temporária nova, como no reenvio de credenciais.

// MotivoDemonstracaoCredenciaisPendentes é o motivo de "credenciais.enviada ==
// false" quando a conta foi criada durante a demonstração.
const MotivoDemonstracaoCredenciaisPendentes = "demonstracao_credenciais_pendentes"

// Tipos de conta com credencial pendente.
const (
	PendenteTipoEstudante   = "estudante"
	PendenteTipoEncarregado = "encarregado"
)

// CredenciaisBloqueadasPelaDemonstracao diz se o envio de credenciais está
// bloqueado para a academia: a Gestão Acadêmica está ativa em um plano que
// exclui o envio (a demonstração). Erro de consulta => false (não bloqueia o
// cadastro; o servidor continua a decidir pelo gate de módulos).
func CredenciaisBloqueadasPelaDemonstracao(ctx context.Context, client *db.Client, codigoAcademia string) bool {
	if client == nil || strings.TrimSpace(codigoAcademia) == "" {
		return false
	}
	estado, err := modulos.ParaCliente(client).Estado(ctx, codigoAcademia, modulos.GestaoAcademica)
	if err != nil || !estado.Ativo {
		return false
	}
	for _, r := range estado.RecursosExcluidos {
		if r == modulos.RecursoEnvioCredenciais {
			return true
		}
	}
	return false
}

// RegistrarCredencialPendente grava (ou mantém) a pendência aberta da conta,
// com auditoria na mesma transação. Idempotente: repetir não duplica.
func RegistrarCredencialPendente(ctx context.Context, client *db.Client, audit db.AuditContext, academiaID uuid.UUID, codigoAcademia, tipo string, contaID uuid.UUID, codigoConta, nome string) error {
	return registrarPendente(ctx, client, audit, academiaID, codigoAcademia, tipo, contaID, codigoConta, nome, "demonstracao")
}

// motivoEntregaFalhou: o SMS com as credenciais não saiu (por exemplo, sem saldo).
const motivoEntregaFalhou = "envio_falhou"

// AcompanharEntregaCredenciais trata o resultado do SMS de credenciais de um
// estudante ou encarregado (Parte 23): o que não foi entregue fica pendente para
// reenvio; o que foi entregue fecha a pendência aberta, para não se gerar outra
// senha depois. Nunca desfaz a operação: a falha fica no log.
func AcompanharEntregaCredenciais(ctx context.Context, client *db.Client, audit db.AuditContext, academiaID uuid.UUID, codigoAcademia, tipo string, contaID uuid.UUID, codigoConta, nome string, r ResultadoCredenciais) {
	if r.Canal != "sms" || strings.TrimSpace(codigoAcademia) == "" {
		return
	}
	var err error
	switch {
	case r.Enviada:
		_, err = client.DB().ExecContext(ctx, `UPDATE credenciais_envio_pendente SET enviado_em = now(), resultado = $3
			WHERE conta_tipo = $1 AND conta_id = $2 AND enviado_em IS NULL`, tipo, contaID, PendenteResultadoEnviada)
	case r.Motivo == MotivoFalhaEnvio || r.Motivo == motivoProvedorNaoConfigurado:
		err = registrarPendente(ctx, client, audit, academiaID, codigoAcademia, tipo, contaID, codigoConta, nome, motivoEntregaFalhou)
	}
	if err != nil {
		log.Printf("[WARN] pendência de credenciais de %s %s não atualizada: %v", tipo, codigoConta, err)
	}
}

func registrarPendente(ctx context.Context, client *db.Client, audit db.AuditContext, academiaID uuid.UUID, codigoAcademia, tipo string, contaID uuid.UUID, codigoConta, nome, motivo string) error {
	return client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		id := uuid.New()
		res, err := tx.ExecContext(ctx, `
			INSERT INTO credenciais_envio_pendente (id, codigo_academia, conta_tipo, conta_id, codigo_conta, nome, motivo)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (conta_tipo, conta_id) WHERE enviado_em IS NULL DO NOTHING`,
			id, codigoAcademia, tipo, contaID, codigoConta, nome, motivo)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: "CredencialPendente", EntidadeID: id.String(), AcademiaID: academiaID.String(),
			Acao:   "CredencialPendenteRegistrada",
			Depois: map[string]any{"conta_tipo": tipo, "codigo_conta": codigoConta},
			Motivo: motivo,
		})
	})
}

// PendenteCredencial é uma linha da lista de pendências.
type PendenteCredencial struct {
	ID          uuid.UUID `db:"id" json:"id"`
	ContaTipo   string    `db:"conta_tipo" json:"tipo"`
	ContaID     uuid.UUID `db:"conta_id" json:"conta_id"`
	CodigoConta string    `db:"codigo_conta" json:"codigo"`
	Nome        string    `db:"nome" json:"nome"`
	CriadoEm    time.Time `db:"criado_em" json:"criado_em"`
}

// condicaoPendenteAberta: aberta, ou reservada para envio há mais de 10 minutos
// (o processo que a reservou caiu antes de terminar).
const condicaoPendenteAberta = `(enviado_em IS NULL OR (resultado = 'em_envio' AND enviado_em < now() - interval '10 minutes'))`

// ListarCredenciaisPendentes devolve as pendências abertas da academia, as mais
// antigas primeiro (encarregados antes dos estudantes, para a ordem de envio).
func ListarCredenciaisPendentes(ctx context.Context, client *db.Client, codigoAcademia string) ([]PendenteCredencial, error) {
	itens := []PendenteCredencial{}
	err := client.DB().SelectContext(ctx, &itens, `
		SELECT id, conta_tipo, conta_id, codigo_conta, nome, criado_em
		  FROM credenciais_envio_pendente
		 WHERE codigo_academia = $1 AND `+condicaoPendenteAberta+`
		 ORDER BY CASE conta_tipo WHEN 'encarregado' THEN 0 ELSE 1 END, criado_em, id`, codigoAcademia)
	if err == sql.ErrNoRows {
		return []PendenteCredencial{}, nil
	}
	return itens, err
}

// ReivindicarCredencialPendente reserva a pendência para envio, de forma
// atómica: dois envios ao mesmo tempo nunca enviam duas vezes (regra 8).
// Devolve false quando outro já a reservou ou ela já foi resolvida.
func ReivindicarCredencialPendente(ctx context.Context, client *db.Client, codigoAcademia string, id uuid.UUID, porID uuid.UUID) (bool, error) {
	res, err := client.DB().ExecContext(ctx, `
		UPDATE credenciais_envio_pendente SET enviado_em = now(), enviado_por = $3, resultado = 'em_envio'
		 WHERE id = $1 AND codigo_academia = $2 AND `+condicaoPendenteAberta, id, codigoAcademia, porID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// ReabrirCredencialPendente devolve a pendência à fila quando o envio falhou.
func ReabrirCredencialPendente(ctx context.Context, client *db.Client, id uuid.UUID) error {
	_, err := client.DB().ExecContext(ctx, `
		UPDATE credenciais_envio_pendente SET enviado_em = NULL, enviado_por = NULL, resultado = NULL
		 WHERE id = $1 AND resultado = 'em_envio'`, id)
	return err
}

// Resultados finais de uma pendência.
const (
	PendenteResultadoEnviada           = "enviada"
	PendenteResultadoContaIndisponivel = "conta_indisponivel"
)

// FecharCredencialPendente marca a pendência (já reservada) como resolvida,
// com auditoria na mesma transação.
func FecharCredencialPendente(ctx context.Context, client *db.Client, audit db.AuditContext, academiaID uuid.UUID, codigoAcademia string, id uuid.UUID, resultado string) error {
	return client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE credenciais_envio_pendente SET resultado = $3
			 WHERE id = $1 AND codigo_academia = $2 AND resultado = 'em_envio'`, id, codigoAcademia, resultado)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: "CredencialPendente", EntidadeID: id.String(), AcademiaID: academiaID.String(),
			Acao: "CredencialPendenteResolvida", Depois: map[string]any{"resultado": resultado},
		})
	})
}

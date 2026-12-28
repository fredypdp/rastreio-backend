package modulos

// Pacotes de SMS do módulo Comunicação (Plano 1, Parte 23). Não têm prazo: o
// módulo está ativo enquanto houver cota. A compra usa o mesmo pedido, a mesma
// cobrança, o mesmo pagamento manual e o mesmo gancho dos outros módulos; o
// plano do pedido é o identificador do pacote.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"
	"spuri/internal/db"
)

// BuscarPacoteSMS devolve o pacote do catálogo.
func BuscarPacoteSMS(id string) (Pacote, bool) {
	for _, p := range PacotesSMS {
		if p.ID == id {
			return p, true
		}
	}
	return Pacote{}, false
}

// PrecoDoPacote é quantidade × preço por SMS vigente.
func (s *Servico) PrecoDoPacote(ctx context.Context, p Pacote) (porSMS, total float64, err error) {
	precos, err := s.precosParaCotar(ctx)
	if err != nil {
		return 0, 0, err
	}
	porSMS, err = preco(precos, p.ChavePreco)
	if err != nil {
		return 0, 0, err
	}
	return porSMS, arredondar(porSMS * float64(p.Quantidade)), nil
}

func (s *Servico) cotarPacoteSMS(ctx context.Context, codigo, pacoteID string, limite int) (Cotacao, error) {
	p, ok := BuscarPacoteSMS(pacoteID)
	if !ok {
		return Cotacao{}, ErrPlanoDesconhecido
	}
	if limite != 0 {
		return Cotacao{}, ErrLimiteNaoSeInforma
	}
	// Plano 2, Parte 39: sem Gestão Acadêmica paga não se contrata outro módulo.
	if contratada, err := s.GestaoContratada(ctx, codigo); err != nil {
		return Cotacao{}, err
	} else if !contratada {
		return Cotacao{}, ErrGestaoObrigatoria
	}
	porSMS, total, err := s.PrecoDoPacote(ctx, p)
	if err != nil {
		return Cotacao{}, err
	}
	return Cotacao{Modulo: Comunicacao, Plano: p.ID, SMS: p.Quantidade, PrecoUnitario: &porSMS, Total: total, TotalAPagar: total}, nil
}

// creditarPacote soma o pacote pago à cota, uma vez por cobrança.
func (s *Servico) creditarPacote(ctx context.Context, p Pedido, cot Cotacao, referencia, autor, autorTipo, ip string) error {
	audit := db.AuditContext{UserID: autor, UserType: autorTipo, IP: ip}
	return s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		novo, err := cotasms.Creditar(ctx, tx, cotasms.Credito{Dono: p.CodigoAcademia, Quantidade: cot.SMS, Referencia: referencia,
			Pacote: cot.Plano, Valor: p.Valor, CriadoPor: autor})
		if err != nil || !novo {
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadeModuloPedido, EntidadeID: p.ID.String(),
			AcademiaID: p.AcademiaID.String(), Acao: "CotaSMSCreditada", Depois: map[string]any{"pacote": cot.Plano, "quantidade": cot.SMS}})
	})
}

// estadoComunicacao: ativo com cota; consulta se já comprou; oculto se nunca.
func (s *Servico) estadoComunicacao(ctx context.Context, codigo string) (EstadoModulo, error) {
	c, err := cotasms.Saldo(ctx, s.dbx(), codigo)
	if err != nil {
		return EstadoModulo{}, err
	}
	e := EstadoModulo{Modulo: Comunicacao, Situacao: SituacaoOculto, RecursosExcluidos: []string{}}
	switch {
	case c.Saldo > 0:
		e.Ativo, e.Situacao = true, SituacaoAtivo
	case c.Existe && c.Base > 0:
		e.Situacao = SituacaoConsulta
	}
	if c.Existe {
		e.SMSRestantes = &c.Saldo
	}
	return e, nil
}

// ──────────────────── pacotes do próprio Spuri (FPP) ────────────────────
// O Spuri paga ao fornecedor fora do sistema e regista aqui o pacote comprado,
// com o mesmo cuidado de um pagamento manual: motivo, código por e-mail e
// auditoria.

// SolicitacaoSpuri é um registo por confirmar.
type SolicitacaoSpuri struct {
	ID                uuid.UUID    `db:"id" json:"id"`
	AdminID           uuid.UUID    `db:"admin_id" json:"-"`
	DesafioID         uuid.UUID    `db:"desafio_id" json:"-"`
	Pacote            string       `db:"pacote" json:"pacote"`
	Quantidade        int          `db:"quantidade" json:"quantidade"`
	Valor             float64      `db:"valor" json:"valor"`
	Motivo            string       `db:"motivo" json:"motivo"`
	ReferenciaExterna string       `db:"referencia_externa" json:"referencia_externa,omitempty"`
	ExpiraEm          time.Time    `db:"expira_em" json:"-"`
	ConcluidaEm       sql.NullTime `db:"concluida_em" json:"-"`
}

var (
	ErrMotivoDoPacote       = errors.New("o motivo é obrigatório (até 300 caracteres)")
	ErrSolicitacaoSpuriNula = errors.New("registo de pacote não encontrado ou expirado")
)

// PrepararPacoteSpuri valida o pedido e congela o preço. Não grava nada.
func (s *Servico) PrepararPacoteSpuri(ctx context.Context, pacoteID, motivo, referencia string) (*SolicitacaoSpuri, error) {
	p, ok := BuscarPacoteSMS(strings.TrimSpace(pacoteID))
	if !ok {
		return nil, ErrPlanoDesconhecido
	}
	motivo, referencia = strings.TrimSpace(motivo), strings.TrimSpace(referencia)
	if motivo == "" || len([]rune(motivo)) > 300 || len([]rune(referencia)) > 100 {
		return nil, ErrMotivoDoPacote
	}
	_, total, err := s.PrecoDoPacote(ctx, p)
	if err != nil {
		return nil, err
	}
	return &SolicitacaoSpuri{ID: uuid.New(), Pacote: p.ID, Quantidade: p.Quantidade, Valor: total, Motivo: motivo, ReferenciaExterna: referencia}, nil
}

// GravarSolicitacaoSpuri guarda o registo à espera do código.
func (s *Servico) GravarSolicitacaoSpuri(ctx context.Context, sol *SolicitacaoSpuri) error {
	_, err := s.dbx().ExecContext(ctx, `INSERT INTO sms_cota_solicitacoes
		(id, admin_id, desafio_id, pacote, quantidade, valor, motivo, referencia_externa, expira_em)
		VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($8,''),$9)`,
		sol.ID, sol.AdminID, sol.DesafioID, sol.Pacote, sol.Quantidade, sol.Valor, sol.Motivo, sol.ReferenciaExterna, s.agora().Add(30*time.Minute))
	return err
}

// SolicitacaoSpuriDoAdmin devolve o registo do próprio administrador.
func (s *Servico) SolicitacaoSpuriDoAdmin(ctx context.Context, adminID, id uuid.UUID) (*SolicitacaoSpuri, error) {
	var sol SolicitacaoSpuri
	err := s.dbx().GetContext(ctx, &sol, `SELECT id, admin_id, desafio_id, pacote, quantidade, valor, motivo,
		COALESCE(referencia_externa, '') AS referencia_externa, expira_em, concluida_em
		FROM sms_cota_solicitacoes WHERE id = $1 AND admin_id = $2`, id, adminID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !sol.ConcluidaEm.Valid && !sol.ExpiraEm.After(s.agora())) {
		return nil, ErrSolicitacaoSpuriNula
	}
	return &sol, err
}

// ConfirmarPacoteSpuri credita a cota do Spuri, uma única vez.
func (s *Servico) ConfirmarPacoteSpuri(ctx context.Context, audit db.AuditContext, sol *SolicitacaoSpuri) error {
	return s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		novo, err := cotasms.Creditar(ctx, tx, cotasms.Credito{Dono: cotasms.DonoSpuri, Quantidade: sol.Quantidade,
			Referencia: "spuri|" + sol.ID.String(), Pacote: sol.Pacote, Valor: sol.Valor, Motivo: sol.Motivo, CriadoPor: audit.UserID})
		if err != nil || !novo {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sms_cota_solicitacoes SET concluida_em = now() WHERE id = $1`, sol.ID); err != nil {
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: "CotaSMS", EntidadeID: sol.ID.String(), Acao: "PacoteSMSDoSpuriRegistado",
			Motivo: sol.Motivo, Depois: map[string]any{"pacote": sol.Pacote, "quantidade": sol.Quantidade, "valor": sol.Valor, "referencia_externa": sol.ReferenciaExterna}})
	})
}

// PacoteComPreco é um pacote do catálogo ao preço vigente.
type PacoteComPreco struct {
	Pacote
	PrecoPorSMS float64 `json:"preco_por_sms"`
	Total       float64 `json:"total"`
}

// PacotesComPreco lista os pacotes para as telas de compra.
func (s *Servico) PacotesComPreco(ctx context.Context) ([]PacoteComPreco, error) {
	out := make([]PacoteComPreco, 0, len(PacotesSMS))
	for _, p := range PacotesSMS {
		por, total, err := s.PrecoDoPacote(ctx, p)
		if err != nil {
			return nil, err
		}
		out = append(out, PacoteComPreco{Pacote: p, PrecoPorSMS: por, Total: total})
	}
	return out, nil
}

package modulos

// Pacotes de SMS do módulo Comunicação (Plano 1, Parte 23). Não têm prazo: o
// módulo está ativo enquanto houver cota. A compra usa o mesmo pedido, a mesma
// cobrança, o mesmo pagamento manual e o mesmo gancho dos outros módulos; o
// plano do pedido é o identificador do pacote.

import (
	"context"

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
		// A academia passa a ter mais SMS por usar: o FPP é avisado se o provedor não chegar.
		if err := cotasms.AvaliarAlertas(ctx, tx); err != nil {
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

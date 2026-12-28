package modulos

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/finance"
	"spuri/internal/utils"
)

// Contratação paga (Parte 10). A academia paga o Spuri por um módulo ou pelo
// excedente de estudantes; o pagamento confirmado pelo provedor do Spuri chama
// a função única de ativação (Ativar) ou AplicarExcedente, ambas idempotentes.
//
// O pedido (modulos_pedidos, CRUD com auditoria) é a intenção de compra, com a
// cotação congelada na criação: o preço de um pedido não muda entre o pedido e
// o pagamento. A cobrança é do ledger (agregado Financeiro, contexto Spuri) e
// vive no pacote finance; este arquivo só fala com ela pela interface
// Financeiro, nunca com o provedor.

const (
	PedidoContratacao = "contratacao"
	PedidoExcedente   = "excedente"

	EntidadeModuloPedido = "ModuloPedido"

	// Estados de um pedido, derivados da cobrança (nunca gravados à parte).
	EstadoPedidoAguardando  = "aguardando_pagamento"
	EstadoPedidoConfirmando = "confirmando"
	EstadoPedidoPago        = "pago"
	EstadoPedidoCancelado   = "cancelado"
	EstadoPedidoExpirado    = "expirado"
	EstadoPedidoFalhou      = "falhou"

	// AutorPagamentoModulo é o autor dos efeitos aplicados por um pagamento
	// confirmado (webhook, consulta ou reconciliação).
	AutorPagamentoModulo = "pagamento:modulo"
)

var (
	ErrPedidoNaoEncontrado   = errors.New("pedido não encontrado")
	ErrPagamentoIndisponivel = errors.New("o pagamento de módulos está indisponível neste momento")
	ErrMetodoInvalido        = errors.New("método de pagamento inválido: use REF, GPO ou GPO_QR")
	ErrTelefoneObrigatorio   = errors.New("o telefone é obrigatório para pagar por GPO")
	ErrPedidoJaPago          = errors.New("o pedido já foi pago e não pode ser cancelado")
	ErrPedidoDivergente      = errors.New("o valor da cobrança não confere com o do pedido")
)

// ErrPedidoPendente: a academia já tem um pedido aberto para o mesmo módulo
// (ou para o excedente) diferente do pedido. Carrega o pedido aberto para o
// front mostrar e oferecer o cancelamento.
type ErrPedidoPendente struct{ Pedido *PedidoView }

func (e *ErrPedidoPendente) Error() string {
	return "já existe um pedido em aberto para este módulo: pague-o ou cancele-o antes de fazer outro"
}

// ErroEmissao: o provedor (ou o financeiro) recusou a cobrança do pedido. O
// pedido já foi encerrado. Embrulha o erro original para o handler decidir o
// status (provedor fora do ar, método indisponível, telefone inválido...).
type ErroEmissao struct{ Err error }

func (e *ErroEmissao) Error() string { return e.Err.Error() }
func (e *ErroEmissao) Unwrap() error { return e.Err }

// Financeiro é o que o pacote precisa do financeiro (*finance.Service).
type Financeiro interface {
	MetodosDoSpuri(ctx context.Context) (finance.MetodosSpuri, error)
	EmitirCobrancaDeModulo(ctx context.Context, in finance.CobrancaModuloInput, actorID, actorType, ip string) (finance.QRCodeResult, error)
	EstadoDaCobrancaDeModulo(ctx context.Context, id uuid.UUID) (finance.CobrancaModuloEstado, error)
	ConsultarCobrancaDeModulo(ctx context.Context, id uuid.UUID, academia, actorID, actorType, ip string) (finance.CobrancaModuloEstado, error)
	CancelarCobrancaDeModulo(ctx context.Context, id uuid.UUID, academia, motivo, actorID, actorType, ip string) (finance.CobrancaModuloEstado, error)
	// Parte 11: pagamento manual (só o administrador FPP, com código por e-mail).
	MarcarCobrancaDeModuloPagaManualmente(ctx context.Context, id uuid.UUID, d finance.DadosPagamentoManual, actorID, actorType, ip string) (finance.CobrancaModuloEstado, bool, error)
	RegistrarCobrancaManualDeModulo(ctx context.Context, in finance.CobrancaManualModuloInput, d finance.DadosPagamentoManual, actorID, actorType, ip string) (finance.CobrancaModuloEstado, error)
}

// Pedido é uma linha de modulos_pedidos.
type Pedido struct {
	ID              uuid.UUID      `db:"id"`
	AcademiaID      uuid.UUID      `db:"academia_id"`
	CodigoAcademia  string         `db:"codigo_academia"`
	Tipo            string         `db:"tipo"`
	Modulo          sql.NullString `db:"modulo"`
	Plano           sql.NullString `db:"plano"`
	Limite          sql.NullInt64  `db:"limite"`
	Quantidade      sql.NullInt64  `db:"quantidade"`
	Valor           float64        `db:"valor"`
	Metodo          string         `db:"metodo"`
	Cotacao         []byte         `db:"cotacao"`
	CobrancaID      uuid.NullUUID  `db:"cobranca_id"`
	CriadoPor       uuid.UUID      `db:"criado_por"`
	CriadoEm        time.Time      `db:"criado_em"`
	AplicadoEm      sql.NullTime   `db:"aplicado_em"`
	Resultado       []byte         `db:"resultado"`
	CanceladoEm     sql.NullTime   `db:"cancelado_em"`
	CanceladoMotivo sql.NullString `db:"cancelado_motivo"`
	EncerradoEm     sql.NullTime   `db:"encerrado_em"`
	EncerradoMotivo sql.NullString `db:"encerrado_motivo"`
	// InicioManual é a data de início combinada numa atribuição manual (Parte 11).
	InicioManual sql.NullTime `db:"inicio_manual"`
}

const colunasPedido = `id, academia_id, codigo_academia, tipo, modulo, plano, limite, quantidade, valor::float8 AS valor, metodo,
	cotacao, cobranca_id, criado_por, criado_em, aplicado_em, resultado, cancelado_em, cancelado_motivo, encerrado_em, encerrado_motivo, inicio_manual`

// PagamentoView é o que a academia precisa para pagar uma cobrança aberta.
type PagamentoView struct {
	CobrancaID            uuid.UUID      `json:"cobranca_id"`
	Provedor              string         `json:"provedor,omitempty"`
	Status                string         `json:"status"`
	Metodo                string         `json:"metodo"`
	MerchantTransactionID string         `json:"merchant_transaction_id,omitempty"`
	QRCode                string         `json:"qr_code,omitempty"`
	Response              map[string]any `json:"response,omitempty"`
	// Referencia/ReferenciaSituacao: entidade e número a pagar (Parte 34).
	Referencia         *utils.ReferenciaPagamento `json:"referencia,omitempty"`
	ReferenciaSituacao string                     `json:"referencia_situacao,omitempty"`
	Mensagem           string                     `json:"mensagem,omitempty"`
}

// PedidoView é o pedido como a API o devolve.
type PedidoView struct {
	ID              uuid.UUID       `json:"id"`
	Tipo            string          `json:"tipo"`
	Modulo          string          `json:"modulo,omitempty"`
	Plano           string          `json:"plano,omitempty"`
	Limite          *int            `json:"limite,omitempty"`
	Quantidade      *int            `json:"quantidade,omitempty"`
	Valor           float64         `json:"valor"`
	Metodo          string          `json:"metodo"`
	Estado          string          `json:"estado"`
	CriadoEm        time.Time       `json:"criado_em"`
	AplicadoEm      *time.Time      `json:"aplicado_em,omitempty"`
	CanceladoEm     *time.Time      `json:"cancelado_em,omitempty"`
	EncerradoMotivo string          `json:"encerrado_motivo,omitempty"`
	Cotacao         json.RawMessage `json:"cotacao"`
	Resultado       json.RawMessage `json:"resultado,omitempty"`
	Pagamento       *PagamentoView  `json:"pagamento,omitempty"`
}

func (p Pedido) aberto() bool {
	return !p.AplicadoEm.Valid && !p.CanceladoEm.Valid && !p.EncerradoEm.Valid
}

func pagamentoView(e finance.CobrancaModuloEstado) *PagamentoView {
	v := &PagamentoView{CobrancaID: e.ID, Provedor: e.Provedor, Status: e.Status, Metodo: e.Metodo,
		MerchantTransactionID: e.MerchantTransactionID, Response: e.Response, Mensagem: e.MensagemProvedor,
		Referencia: e.Referencia, ReferenciaSituacao: e.ReferenciaSituacao}
	if qr, ok := e.Response["qrCodeArr"].(string); ok {
		v.QRCode = qr
	}
	return v
}

// estadoDoPedido deriva o estado do pedido e da cobrança.
func estadoDoPedido(p Pedido, c *finance.CobrancaModuloEstado) string {
	switch {
	case p.AplicadoEm.Valid:
		return EstadoPedidoPago
	case p.CanceladoEm.Valid:
		return EstadoPedidoCancelado
	case p.EncerradoEm.Valid:
		return EstadoPedidoFalhou
	case c == nil:
		return EstadoPedidoAguardando
	case c.Paga():
		return EstadoPedidoConfirmando
	case c.Cancelada():
		return EstadoPedidoCancelado
	case c.Expirada():
		return EstadoPedidoExpirado
	case c.Terminal():
		return EstadoPedidoFalhou
	}
	return EstadoPedidoAguardando
}

func intPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

func timePtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func (s *Servico) visao(p Pedido, c *finance.CobrancaModuloEstado) *PedidoView {
	v := &PedidoView{ID: p.ID, Tipo: p.Tipo, Modulo: p.Modulo.String, Plano: p.Plano.String, Limite: intPtr(p.Limite),
		Quantidade: intPtr(p.Quantidade), Valor: p.Valor, Metodo: p.Metodo, Estado: estadoDoPedido(p, c), CriadoEm: p.CriadoEm,
		AplicadoEm: timePtr(p.AplicadoEm), CanceladoEm: timePtr(p.CanceladoEm), EncerradoMotivo: p.EncerradoMotivo.String,
		Cotacao: json.RawMessage(p.Cotacao), Resultado: json.RawMessage(p.Resultado)}
	if c != nil {
		v.Pagamento = pagamentoView(*c)
	}
	return v
}

func (s *Servico) estadoDaCobranca(ctx context.Context, fin Financeiro, p Pedido) *finance.CobrancaModuloEstado {
	if !p.CobrancaID.Valid {
		return nil
	}
	e, err := fin.EstadoDaCobrancaDeModulo(ctx, p.CobrancaID.UUID)
	if err != nil {
		return nil
	}
	return &e
}

func (s *Servico) pedidoPorID(ctx context.Context, q sqlx.QueryerContext, codigo string, id uuid.UUID) (*Pedido, error) {
	var p Pedido
	err := sqlx.GetContext(ctx, q, &p, `SELECT `+colunasPedido+` FROM modulos_pedidos WHERE id = $1 AND codigo_academia = $2`, id, codigo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPedidoNaoEncontrado
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func normalizarMetodo(metodo, telefone string) (string, error) {
	m := strings.ToUpper(strings.TrimSpace(metodo))
	switch m {
	case "REF", "GPO", "GPO_QR":
	default:
		return "", ErrMetodoInvalido
	}
	if m == "GPO" && strings.TrimSpace(telefone) == "" {
		return "", ErrTelefoneObrigatorio
	}
	return m, nil
}

// validarMetodoDisponivel confere que o Spuri tem provedor configurado e que
// ele aceita o método.
func validarMetodoDisponivel(ctx context.Context, fin Financeiro, metodo string) error {
	m, err := fin.MetodosDoSpuri(ctx)
	if err != nil {
		return err
	}
	if !m.Configurado || len(m.Metodos) == 0 {
		return ErrPagamentoIndisponivel
	}
	for _, x := range m.Metodos {
		if x == metodo {
			return nil
		}
	}
	return fmt.Errorf("%w: %s não é aceite pelo provedor de pagamento", finance.ErrMetodoIndisponivel, metodo)
}

// MetodosDePagamento devolve o que a academia pode usar para pagar o Spuri.
func (s *Servico) MetodosDePagamento(ctx context.Context, fin Financeiro) (finance.MetodosSpuri, error) {
	return fin.MetodosDoSpuri(ctx)
}

// EntradaContratacao é o pedido de contratação de um plano.
type EntradaContratacao struct {
	AcademiaID     uuid.UUID
	CodigoAcademia string
	Modulo, Plano  string
	Limite         int
	Metodo         string
	Telefone       string
	IP             string
}

// EntradaExcedente é o pedido de compra de excedente de estudantes.
type EntradaExcedente struct {
	AcademiaID     uuid.UUID
	CodigoAcademia string
	Quantidade     int
	// LimiteAtual é o limite que a tela mostrou (obrigatório quando o aumento
	// não tem valor a pagar; opcional nos outros casos).
	LimiteAtual *int
	Metodo      string
	Telefone    string
	IP          string
}

func (s *Servico) auditoriaDaAcademia(academiaID uuid.UUID, ip string) db.AuditContext {
	return db.AuditContext{UserID: academiaID.String(), UserType: "academia", IP: ip}
}

func auditoriaDoSistema(ip string) db.AuditContext {
	return db.AuditContext{UserID: AutorPagamentoModulo, UserType: "sistema", IP: ip}
}

func descricaoDoPedidoContratacao(c Cotacao) string {
	nome := c.Modulo
	if m, ok := BuscarModulo(c.Modulo); ok {
		nome = m.Nome
	}
	d := "Spuri - " + nome
	if c.Limite > 0 {
		d += fmt.Sprintf(" (%d estudantes)", c.Limite)
	}
	if c.SMS > 0 {
		d += fmt.Sprintf(" (%d SMS)", c.SMS)
	}
	return d
}

func chaveReservaContratacao(codigo, modulo string) string { return "modulo|" + codigo + "|" + modulo }
func chaveReservaExcedente(codigo string) string           { return "excedente|" + codigo }

// CriarContratacao cria o pedido de contratação e emite a cobrança no provedor
// do Spuri. Repetir o mesmo pedido enquanto a cobrança está aberta devolve o
// pedido existente (reaproveitado=true); um pedido diferente enquanto há um
// aberto para o módulo falha com *ErrPedidoPendente.
func (s *Servico) CriarContratacao(ctx context.Context, fin Financeiro, in EntradaContratacao) (view *PedidoView, reaproveitado bool, err error) {
	metodo, err := normalizarMetodo(in.Metodo, in.Telefone)
	if err != nil {
		return nil, false, err
	}
	mod, ok := BuscarModulo(in.Modulo)
	if !ok {
		return nil, false, ErrModuloDesconhecido
	}
	cot, err := s.CotarContratacao(ctx, in.CodigoAcademia, in.Modulo, in.Plano, in.Limite, nil)
	if err != nil {
		return nil, false, err
	}
	if err = validarMetodoDisponivel(ctx, fin, metodo); err != nil {
		return nil, false, err
	}
	cotJSON, err := json.Marshal(cot)
	if err != nil {
		return nil, false, err
	}
	novo := Pedido{Tipo: PedidoContratacao, Modulo: sql.NullString{String: in.Modulo, Valid: true}, Plano: sql.NullString{String: in.Plano, Valid: true},
		Valor: cot.TotalAPagar, Metodo: metodo, Cotacao: cotJSON}
	if mod.CobraPorEstudante {
		novo.Limite = sql.NullInt64{Int64: int64(cot.Limite), Valid: true}
	}
	return s.criarPedido(ctx, fin, in.AcademiaID, in.CodigoAcademia, in.Telefone, in.IP, novo,
		chaveReservaContratacao(in.CodigoAcademia, in.Modulo), descricaoDoPedidoContratacao(cot))
}

// CriarExcedente cria o pedido de compra de excedente (uma cobrança única, com
// uma linha por módulo) e emite a cobrança.
func (s *Servico) CriarExcedente(ctx context.Context, fin Financeiro, in EntradaExcedente) (view *PedidoView, reaproveitado bool, err error) {
	metodo, err := normalizarMetodo(in.Metodo, in.Telefone)
	if err != nil {
		return nil, false, err
	}
	cot, err := s.CotarExcedenteDaAcademia(ctx, in.CodigoAcademia, in.Quantidade)
	if err != nil {
		return nil, false, err
	}
	if in.LimiteAtual != nil && *in.LimiteAtual != cot.LimiteAtual {
		return nil, false, ErrLimiteMudou
	}
	if cot.Total <= 0 {
		return nil, false, ErrExcedenteSemCobranca
	}
	if err = validarMetodoDisponivel(ctx, fin, metodo); err != nil {
		return nil, false, err
	}
	cotJSON, err := json.Marshal(cot)
	if err != nil {
		return nil, false, err
	}
	novo := Pedido{Tipo: PedidoExcedente, Quantidade: sql.NullInt64{Int64: int64(in.Quantidade), Valid: true},
		Valor: cot.Total, Metodo: metodo, Cotacao: cotJSON}
	return s.criarPedido(ctx, fin, in.AcademiaID, in.CodigoAcademia, in.Telefone, in.IP, novo,
		chaveReservaExcedente(in.CodigoAcademia), fmt.Sprintf("Spuri - excedente de %d estudantes", in.Quantidade))
}

func mesmoPedido(a, b Pedido) bool {
	return a.Tipo == b.Tipo && a.Modulo == b.Modulo && a.Plano == b.Plano && a.Limite == b.Limite &&
		a.Quantidade == b.Quantidade && a.Metodo == b.Metodo
}

// criarPedido é o miolo comum: sob trava por (academia, tipo, módulo), reaproveita
// ou encerra o pedido aberto, grava o novo e emite a cobrança.
func (s *Servico) criarPedido(ctx context.Context, fin Financeiro, academiaID uuid.UUID, codigo, telefone, ip string, novo Pedido, chaveReserva, descricao string) (*PedidoView, bool, error) {
	novo.ID, novo.AcademiaID, novo.CodigoAcademia, novo.CriadoPor = uuid.New(), academiaID, codigo, academiaID
	novo.CriadoEm = s.agora()
	var (
		resultado  *PedidoView
		reusado    bool
		falhaEmite error
	)
	err := s.comTravas(ctx, []string{chaveAssinatura(codigo), "pedido|" + codigo + "|" + novo.Tipo + "|" + novo.Modulo.String}, func() error {
		// Parte 39: conferido de novo dentro da trava.
		if novo.Tipo == PedidoContratacao && novo.Modulo.String != GestaoAcademica {
			if contratada, e := s.GestaoContratada(ctx, codigo); e != nil {
				return e
			} else if !contratada {
				return ErrGestaoObrigatoria
			}
		}
		// 1) Pedido aberto: reaproveita se for igual, recusa se for outro.
		var aberto Pedido
		e := s.dbx().GetContext(ctx, &aberto, `SELECT `+colunasPedido+` FROM modulos_pedidos
			WHERE codigo_academia = $1 AND tipo = $2 AND COALESCE(modulo, '') = $3
			  AND aplicado_em IS NULL AND cancelado_em IS NULL AND encerrado_em IS NULL
			ORDER BY criado_em DESC LIMIT 1`, codigo, novo.Tipo, novo.Modulo.String)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		if e == nil {
			livre, v, e2 := s.resolverPedidoAberto(ctx, fin, aberto, ip)
			if e2 != nil {
				return e2
			}
			if !livre {
				if mesmoPedido(aberto, novo) && v.Estado == EstadoPedidoAguardando {
					resultado, reusado = v, true
					return nil
				}
				return &ErrPedidoPendente{Pedido: v}
			}
		}
		// Parte 41: um pedido de outro módulo (ou do excedente) que, pago, deixaria
		// a cobertura abaixo do limite impede este.
		atravessados, e := s.pedidosQueSeAtravessam(ctx, novo, novo.ID)
		if e != nil {
			return e
		}
		for _, a := range atravessados {
			livre, v, e2 := s.resolverPedidoAberto(ctx, fin, a, ip)
			if e2 != nil {
				return e2
			}
			if !livre {
				return &ErrPedidoPendente{Pedido: v}
			}
		}
		// 2) Grava o pedido (com auditoria) antes de falar com o provedor.
		audit := s.auditoriaDaAcademia(academiaID, ip)
		if e = s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
			if _, e := tx.ExecContext(ctx, `INSERT INTO modulos_pedidos
				(id, academia_id, codigo_academia, tipo, modulo, plano, limite, quantidade, valor, metodo, cotacao, criado_por, criado_em)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
				novo.ID, novo.AcademiaID, novo.CodigoAcademia, novo.Tipo, novo.Modulo, novo.Plano, novo.Limite, novo.Quantidade,
				novo.Valor, novo.Metodo, novo.Cotacao, novo.CriadoPor, novo.CriadoEm); e != nil {
				return e
			}
			return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadeModuloPedido, EntidadeID: novo.ID.String(),
				AcademiaID: academiaID.String(), Acao: "ModuloPedidoCriado",
				Depois: map[string]any{"tipo": novo.Tipo, "modulo": novo.Modulo.String, "plano": novo.Plano.String, "valor": novo.Valor, "metodo": novo.Metodo}})
		}); e != nil {
			return e
		}
		// 3) Emite a cobrança no provedor do Spuri.
		qr, e := fin.EmitirCobrancaDeModulo(ctx, finance.CobrancaModuloInput{CodigoAcademia: codigo, PedidoID: novo.ID, Metodo: novo.Metodo,
			Telefone: telefone, Valor: novo.Valor, Descricao: descricao, ChaveReserva: chaveReserva}, academiaID.String(), "academia", ip)
		if e != nil {
			falhaEmite = &ErroEmissao{Err: e}
			return s.encerrarPedido(ctx, novo.ID, codigo, "falha ao emitir a cobrança", audit)
		}
		cobrancaID := qr.ID
		if e = s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
			if _, e := tx.ExecContext(ctx, `UPDATE modulos_pedidos SET cobranca_id = $2 WHERE id = $1`, novo.ID, cobrancaID); e != nil {
				return e
			}
			return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadeModuloPedido, EntidadeID: novo.ID.String(),
				AcademiaID: academiaID.String(), Acao: "ModuloPedidoCobrancaEmitida", Depois: map[string]any{"cobranca_id": cobrancaID.String()}})
		}); e != nil {
			return e
		}
		novo.CobrancaID = uuid.NullUUID{UUID: cobrancaID, Valid: true}
		est, e := fin.EstadoDaCobrancaDeModulo(ctx, cobrancaID)
		if e != nil {
			return e
		}
		resultado = s.visao(novo, &est)
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	if falhaEmite != nil {
		return nil, false, falhaEmite
	}
	return resultado, reusado, nil
}

// resolverPedidoAberto olha, no provedor, o que aconteceu com o pedido aberto.
// Devolve livre=true quando ele já terminou sem pagamento (e foi encerrado) e
// um novo pedido pode nascer; livre=false com a visão atual quando continua
// aguardando, foi pago agora ou o pagamento está sendo confirmado.
func (s *Servico) resolverPedidoAberto(ctx context.Context, fin Financeiro, p Pedido, ip string) (bool, *PedidoView, error) {
	audit := auditoriaDoSistema(ip)
	if !p.CobrancaID.Valid {
		// Emissão interrompida antes de a cobrança existir (a trava garante
		// que ninguém está emitindo agora).
		if err := s.encerrarPedido(ctx, p.ID, p.CodigoAcademia, "emissão da cobrança interrompida", audit); err != nil {
			return false, nil, err
		}
		return true, nil, nil
	}
	est, err := fin.ConsultarCobrancaDeModulo(ctx, p.CobrancaID.UUID, p.CodigoAcademia, p.AcademiaID.String(), "academia", ip)
	if err != nil {
		// Sem resposta do provedor: não dá para afirmar que está livre.
		cur, e := fin.EstadoDaCobrancaDeModulo(ctx, p.CobrancaID.UUID)
		if e != nil {
			return false, nil, err
		}
		est = cur
	}
	if est.Paga() {
		if _, _, e := s.AplicarPagamento(ctx, fin, est.ID, ip); e != nil {
			return false, nil, e
		}
		atual, e := s.pedidoPorID(ctx, s.dbx(), p.CodigoAcademia, p.ID)
		if e != nil {
			return false, nil, e
		}
		return false, s.visao(*atual, &est), nil
	}
	if est.Terminal() {
		if err := s.encerrarPedido(ctx, p.ID, p.CodigoAcademia, "cobrança "+strings.ToLower(est.Status), audit); err != nil {
			return false, nil, err
		}
		return true, nil, nil
	}
	return false, s.visao(p, &est), nil
}

func (s *Servico) encerrarPedido(ctx context.Context, id uuid.UUID, codigo, motivo string, audit db.AuditContext) error {
	return s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		var academiaID uuid.UUID
		err := tx.GetContext(ctx, &academiaID, `UPDATE modulos_pedidos SET encerrado_em = $2, encerrado_motivo = $3
			WHERE id = $1 AND codigo_academia = $4 AND aplicado_em IS NULL AND cancelado_em IS NULL AND encerrado_em IS NULL
			RETURNING academia_id`, id, s.agora(), motivo, codigo)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadeModuloPedido, EntidadeID: id.String(),
			AcademiaID: academiaID.String(), Acao: "ModuloPedidoEncerrado", Motivo: motivo})
	})
}

// ObterPedido devolve o pedido da academia. Com atualizar=true pergunta antes
// ao provedor o estado da cobrança (o mesmo caminho do webhook); em qualquer
// caso, um pagamento confirmado ainda não aplicado é aplicado aqui.
func (s *Servico) ObterPedido(ctx context.Context, fin Financeiro, codigo string, id uuid.UUID, atualizar bool, ip string) (*PedidoView, error) {
	p, err := s.pedidoPorID(ctx, s.dbx(), codigo, id)
	if err != nil {
		return nil, err
	}
	var est *finance.CobrancaModuloEstado
	if p.CobrancaID.Valid {
		if atualizar && p.aberto() {
			if e, err := fin.ConsultarCobrancaDeModulo(ctx, p.CobrancaID.UUID, codigo, p.AcademiaID.String(), "academia", ip); err == nil {
				est = &e
			}
		}
		if est == nil {
			est = s.estadoDaCobranca(ctx, fin, *p)
		}
		if est != nil && est.Paga() && !p.AplicadoEm.Valid {
			if _, _, err = s.AplicarPagamento(ctx, fin, est.ID, ip); err != nil {
				return nil, err
			}
			if p, err = s.pedidoPorID(ctx, s.dbx(), codigo, id); err != nil {
				return nil, err
			}
		}
	}
	return s.visao(*p, est), nil
}

// ListarPedidos lista os pedidos da academia, do mais recente ao mais antigo.
func (s *Servico) ListarPedidos(ctx context.Context, fin Financeiro, codigo string, limit, offset int) ([]*PedidoView, int, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	var total int
	if err := s.dbx().GetContext(ctx, &total, `SELECT COUNT(*) FROM modulos_pedidos WHERE codigo_academia = $1`, codigo); err != nil {
		return nil, 0, err
	}
	var ps []Pedido
	if err := s.dbx().SelectContext(ctx, &ps, `SELECT `+colunasPedido+` FROM modulos_pedidos WHERE codigo_academia = $1
		ORDER BY criado_em DESC, id LIMIT $2 OFFSET $3`, codigo, limit, offset); err != nil {
		return nil, 0, err
	}
	out := make([]*PedidoView, 0, len(ps))
	for _, p := range ps {
		out = append(out, s.visao(p, s.estadoDaCobranca(ctx, fin, p)))
	}
	return out, total, nil
}

// CancelarPedido cancela um pedido aberto: fecha a cobrança no provedor e
// libera o módulo para um novo pedido. Pedido já pago, ou com pagamento em
// andamento, não se cancela (ErrPedidoJaPago).
func (s *Servico) CancelarPedido(ctx context.Context, fin Financeiro, academiaID uuid.UUID, codigo string, id uuid.UUID, motivo, ip string) (*PedidoView, error) {
	p, err := s.pedidoPorID(ctx, s.dbx(), codigo, id)
	if err != nil {
		return nil, err
	}
	motivo = strings.TrimSpace(motivo)
	if len(motivo) > 300 {
		motivo = motivo[:300]
	}
	if p.CanceladoEm.Valid {
		return s.visao(*p, s.estadoDaCobranca(ctx, fin, *p)), nil
	}
	if p.AplicadoEm.Valid {
		return nil, ErrPedidoJaPago
	}
	var est *finance.CobrancaModuloEstado
	if p.CobrancaID.Valid {
		e, err := fin.EstadoDaCobrancaDeModulo(ctx, p.CobrancaID.UUID)
		if err != nil {
			return nil, err
		}
		est = &e
		switch {
		case est.Paga():
			if _, _, err = s.AplicarPagamento(ctx, fin, est.ID, ip); err != nil {
				return nil, err
			}
			return nil, ErrPedidoJaPago
		case !est.Terminal():
			e, err := fin.CancelarCobrancaDeModulo(ctx, p.CobrancaID.UUID, codigo, motivo, academiaID.String(), "academia", ip)
			if errors.Is(err, finance.ErrPagamentoExistente) {
				if _, _, e2 := s.AplicarPagamento(ctx, fin, p.CobrancaID.UUID, ip); e2 != nil {
					return nil, e2
				}
				return nil, ErrPedidoJaPago
			}
			if err != nil {
				return nil, err
			}
			est = &e
		}
	}
	audit := s.auditoriaDaAcademia(academiaID, ip)
	err = s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		res, e := tx.ExecContext(ctx, `UPDATE modulos_pedidos SET cancelado_em = $2, cancelado_motivo = NULLIF($3, '')
			WHERE id = $1 AND codigo_academia = $4 AND aplicado_em IS NULL AND cancelado_em IS NULL`, id, s.agora(), motivo, codigo)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadeModuloPedido, EntidadeID: id.String(),
			AcademiaID: academiaID.String(), Acao: "ModuloPedidoCancelado", Motivo: motivo})
	})
	if err != nil {
		return nil, err
	}
	atual, err := s.pedidoPorID(ctx, s.dbx(), codigo, id)
	if err != nil {
		return nil, err
	}
	return s.visao(*atual, est), nil
}

// ResultadoAplicacao é o que ficou gravado no pedido depois do pagamento.
type ResultadoAplicacao struct {
	Tipo string `json:"tipo"`
	// Contratação.
	PeriodoID   string `json:"periodo_id,omitempty"`
	PeriodoNovo *bool  `json:"periodo_novo,omitempty"`
	// Pacote de SMS (Parte 23): mensagens somadas à cota.
	SMSCreditados int `json:"sms_creditados,omitempty"`
	// Excedente: módulos em que o limite subiu e módulos sem período pago em
	// curso (o dinheiro entrou e não havia onde somar: o FPP resolve).
	LinhasAplicadas  []string `json:"linhas_aplicadas,omitempty"`
	LinhasSemPeriodo []string `json:"linhas_sem_periodo,omitempty"`
	// SemGestaoAcademica: ativado depois de a Gestão Acadêmica acabar (Parte 39).
	SemGestaoAcademica bool `json:"sem_gestao_academica,omitempty"`
}

// AplicarPagamento aplica o efeito de uma cobrança paga: ativa o módulo ou
// soma o excedente. É chamada pelo webhook, pela consulta, pela reconciliação
// e pela leitura do pedido, e é idempotente: a chave de ativação é o id da
// cobrança e o pedido só é marcado como aplicado uma vez.
//
// aplicado=false com err=nil quando a cobrança não é de módulos, ainda não está
// paga ou já tinha sido aplicada.
func (s *Servico) AplicarPagamento(ctx context.Context, fin Financeiro, cobrancaID uuid.UUID, ip string) (*Pedido, bool, error) {
	est, err := fin.EstadoDaCobrancaDeModulo(ctx, cobrancaID)
	if err != nil {
		if errors.Is(err, finance.ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	var ped Pedido
	err = s.dbx().GetContext(ctx, &ped, `SELECT `+colunasPedido+` FROM modulos_pedidos WHERE cobranca_id = $1`, cobrancaID)
	if errors.Is(err, sql.ErrNoRows) {
		// A cobrança foi emitida mas o processo caiu antes de gravar o vínculo: o
		// payload da cobrança guarda o id do pedido.
		pid, perr := uuid.Parse(est.PedidoID)
		if perr != nil {
			return nil, false, nil
		}
		err = s.dbx().GetContext(ctx, &ped, `SELECT `+colunasPedido+` FROM modulos_pedidos WHERE id = $1 AND cobranca_id IS NULL`, pid)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if ped.AplicadoEm.Valid || !est.Paga() {
		return &ped, false, nil
	}
	if est.AcademiaPagadora != ped.CodigoAcademia || !amountsIguais(est.Valor, ped.Valor) {
		return &ped, false, fmt.Errorf("%w: pedido %s", ErrPedidoDivergente, ped.ID)
	}
	var aplicado bool
	err = s.comTrava(ctx, "pedido-aplicar|"+ped.ID.String(), func() error {
		cur, e := s.pedidoPorID(ctx, s.dbx(), ped.CodigoAcademia, ped.ID)
		if e != nil {
			return e
		}
		ped = *cur
		if ped.AplicadoEm.Valid {
			return nil
		}
		res, e := s.efeitoDoPedido(ctx, ped, cobrancaID, est, ip)
		if e != nil {
			return e
		}
		resJSON, e := json.Marshal(res)
		if e != nil {
			return e
		}
		audit := auditoriaDoSistema(ip)
		if e = s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
			if _, e := tx.ExecContext(ctx, `UPDATE modulos_pedidos SET aplicado_em = $2, resultado = $3, cobranca_id = $4
				WHERE id = $1 AND aplicado_em IS NULL`, ped.ID, s.agora(), resJSON, cobrancaID); e != nil {
				return e
			}
			return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadeModuloPedido, EntidadeID: ped.ID.String(),
				AcademiaID: ped.AcademiaID.String(), Acao: "ModuloPedidoAplicado", Depois: res})
		}); e != nil {
			return e
		}
		aplicado = true
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	atual, err := s.pedidoPorID(ctx, s.dbx(), ped.CodigoAcademia, ped.ID)
	if err != nil {
		return nil, false, err
	}
	return atual, aplicado, nil
}

// efeitoDoPedido executa o efeito no ledger (idempotente por cobrança).
func (s *Servico) efeitoDoPedido(ctx context.Context, p Pedido, cobrancaID uuid.UUID, est finance.CobrancaModuloEstado, ip string) (ResultadoAplicacao, error) {
	chave := cobrancaID.String()
	switch p.Tipo {
	case PedidoContratacao:
		var cot Cotacao
		if err := json.Unmarshal(p.Cotacao, &cot); err != nil {
			return ResultadoAplicacao{}, err
		}
		entrada := EntradaAtivacao{CodigoAcademia: p.CodigoAcademia, Modulo: p.Modulo.String, Plano: p.Plano.String,
			Origem: OrigemPlataforma, Chave: chave, CobrancaID: &cobrancaID, Cotacao: cot,
			AutorID: AutorPagamentoModulo, AutorTipo: "sistema", IP: ip}
		// Cobrança marcada paga fora do sistema (Parte 11): o mesmo gancho, com
		// origem manual e o administrador que marcou como autor.
		if est.PagamentoManual && strings.TrimSpace(est.MarcadoPor) != "" {
			entrada.Origem, entrada.AutorID, entrada.AutorTipo = OrigemManual, est.MarcadoPor, "admin"
			if p.InicioManual.Valid {
				t := p.InicioManual.Time
				entrada.Inicio = &t
			}
		}
		// Parte 23: o pacote de SMS soma à cota; não há período.
		if p.Modulo.String == Comunicacao {
			if err := s.creditarPacote(ctx, p, cot, chave, autorDoPagamento(est), tipoAutorDoPagamento(est), ip); err != nil {
				return ResultadoAplicacao{}, err
			}
			return ResultadoAplicacao{Tipo: p.Tipo, SMSCreditados: cot.SMS}, nil
		}
		// Parte 41: primeiro as diferenças dos períodos que já existem, depois a
		// ativação. Assim uma falha a meio nunca deixa um módulo descoberto.
		var antes, depois []LinhaExcedente
		for _, d := range cot.Diferencas {
			if d.PeriodoNovo {
				d.PeriodoID = IDPeriodo(chave, p.Modulo.String).String()
				depois = append(depois, d)
			} else {
				antes = append(antes, d)
			}
		}
		res := ResultadoAplicacao{Tipo: p.Tipo}
		aplicar := func(linhas []LinhaExcedente) error {
			if len(linhas) == 0 {
				return nil
			}
			if _, err := s.AplicarExcedente(ctx, p.CodigoAcademia, chave, &cobrancaID, CotacaoExcedente{Linhas: linhas},
				autorDoPagamento(est), tipoAutorDoPagamento(est), ip); err != nil {
				return err
			}
			return s.anotarLinhas(ctx, chave, linhas, &res)
		}
		if err := aplicar(antes); err != nil {
			return ResultadoAplicacao{}, err
		}
		r, err := s.Ativar(ctx, entrada)
		if err != nil {
			return ResultadoAplicacao{}, err
		}
		if err := aplicar(depois); err != nil {
			return ResultadoAplicacao{}, err
		}
		// Parte 39: a Gestão Acadêmica acabou ou foi cancelada entre o pedido e o
		// pagamento. O dinheiro entrou: o módulo ativa e o FPP fica avisado.
		if p.Modulo.String != GestaoAcademica {
			contratada, err := s.GestaoContratada(ctx, p.CodigoAcademia)
			if err != nil {
				return ResultadoAplicacao{}, err
			}
			if !contratada {
				res.SemGestaoAcademica = true
				log.Printf("[MODULOS] pedido %s ativado sem Gestão Acadêmica em curso (academia %s, módulo %s)", p.ID, p.CodigoAcademia, p.Modulo.String)
			}
		}
		novo := r.Criado
		res.PeriodoID, res.PeriodoNovo = r.Periodo.ID.String(), &novo
		return res, nil
	case PedidoExcedente:
		var cot CotacaoExcedente
		if err := json.Unmarshal(p.Cotacao, &cot); err != nil {
			return ResultadoAplicacao{}, err
		}
		if _, err := s.AplicarExcedente(ctx, p.CodigoAcademia, chave, &cobrancaID, cot, autorDoPagamento(est), tipoAutorDoPagamento(est), ip); err != nil {
			return ResultadoAplicacao{}, err
		}
		res := ResultadoAplicacao{Tipo: p.Tipo}
		if err := s.anotarLinhas(ctx, chave, cot.Linhas, &res); err != nil {
			return ResultadoAplicacao{}, err
		}
		return res, nil
	}
	return ResultadoAplicacao{}, fmt.Errorf("tipo de pedido desconhecido: %s", p.Tipo)
}

// autorDoPagamento e tipoAutorDoPagamento dizem quem consta como autor do
// efeito: o administrador FPP, se a cobrança foi marcada à mão; senão o sistema.
func autorDoPagamento(est finance.CobrancaModuloEstado) string {
	if est.PagamentoManual && strings.TrimSpace(est.MarcadoPor) != "" {
		return est.MarcadoPor
	}
	return AutorPagamentoModulo
}

func tipoAutorDoPagamento(est finance.CobrancaModuloEstado) string {
	if est.PagamentoManual && strings.TrimSpace(est.MarcadoPor) != "" {
		return "admin"
	}
	return "sistema"
}

// anotarLinhas regista no resultado do pedido que linhas entraram e quais já não
// tinham período onde somar.
func (s *Servico) anotarLinhas(ctx context.Context, chave string, linhas []LinhaExcedente, res *ResultadoAplicacao) error {
	for _, l := range linhas {
		existe, err := s.existeNoLedger(ctx, idLinhaExcedente(chave, l))
		if err != nil {
			return err
		}
		if existe {
			res.LinhasAplicadas = append(res.LinhasAplicadas, l.Modulo)
		} else {
			res.LinhasSemPeriodo = append(res.LinhasSemPeriodo, l.Modulo)
		}
	}
	return nil
}

func marshalCotacao(v any) ([]byte, error)   { return json.Marshal(v) }
func unmarshalCotacao(b []byte, v any) error { return json.Unmarshal(b, v) }

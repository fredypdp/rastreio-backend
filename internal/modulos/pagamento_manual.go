package modulos

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/finance"
)

// Pagamento manual de cobranças do Spuri (Parte 11). O administrador FPP marca
// como paga, fora do sistema, a cobrança de um pedido (módulo ou excedente), ou
// atribui um módulo que a academia pagou por fora. Nos dois casos:
//
//   - a solicitação é validada e o código de 6 dígitos vai por e-mail ao FPP
//     (finalidade pagamento_manual); nada muda antes de o código ser confirmado;
//   - a confirmação é idempotente: repetir a mesma solicitação nunca soma o
//     prazo duas vezes nem cria um segundo pedido;
//   - o módulo é ativado pelo MESMO gancho de um pagamento confirmado pelo
//     provedor (AplicarPagamento), só que com origem "manual".

const (
	TipoManualCobranca   = "cobranca"
	TipoManualAtribuicao = "atribuicao"

	// MetodoManual é o "método de pagamento" do pedido de uma atribuição manual.
	MetodoManual = "MANUAL"

	// ValidadeSolicitacaoManual acompanha a validade do código por e-mail.
	ValidadeSolicitacaoManual = 10 * time.Minute

	// JanelaInicioManual: quantos dias para trás a data de início pode ir.
	JanelaInicioManual = 30

	EntidadePagamentoManual = "ModuloPagamentoManual"
)

var (
	ErrSolicitacaoManualNaoEncontrada = errors.New("solicitação de pagamento manual não encontrada")
	ErrSolicitacaoManualExpirada      = errors.New("a solicitação expirou: peça um código novo")
	ErrPedidoNaoMarcavel              = errors.New("este pedido não pode ser marcado como pago: já foi pago, cancelado ou não tem cobrança")
	ErrPedidoAbertoDoModulo           = errors.New("a instituição já tem um pedido em aberto para este módulo: marque essa cobrança como paga ou aguarde o seu fim")
	ErrPeriodoPagoEmCurso             = errors.New("a instituição já tem um período pago em curso deste módulo: a renovação soma ao fim atual e não aceita data de início")
	ErrInicioManualInvalido           = errors.New("data_inicio inválida: use AAAA-MM-DD, não futura, no máximo 30 dias atrás e ainda dentro do prazo do plano")
	ErrAcademiaNaoEncontrada          = errors.New("instituição não encontrada")
)

var luandaTZ = time.FixedZone("WAT", 3600)

// SolicitacaoManual é uma linha de modulos_pagamentos_manuais.
type SolicitacaoManual struct {
	ID             uuid.UUID      `db:"id"`
	Tipo           string         `db:"tipo"`
	DesafioID      uuid.UUID      `db:"desafio_id"`
	AdminID        uuid.UUID      `db:"admin_id"`
	AcademiaID     uuid.UUID      `db:"academia_id"`
	CodigoAcademia string         `db:"codigo_academia"`
	PedidoID       uuid.UUID      `db:"pedido_id"`
	CobrancaID     uuid.NullUUID  `db:"cobranca_id"`
	Modulo         sql.NullString `db:"modulo"`
	Plano          sql.NullString `db:"plano"`
	Limite         sql.NullInt64  `db:"limite"`
	Valor          float64        `db:"valor"`
	Cotacao        []byte         `db:"cotacao"`
	Inicio         sql.NullTime   `db:"inicio"`
	Dados          []byte         `db:"dados"`
	CriadaEm       time.Time      `db:"criada_em"`
	ExpiraEm       time.Time      `db:"expira_em"`
	ConcluidaEm    sql.NullTime   `db:"concluida_em"`
	Resultado      []byte         `db:"resultado"`
}

const colunasSolicitacaoManual = `id, tipo, desafio_id, admin_id, academia_id, codigo_academia, pedido_id, cobranca_id, modulo, plano, limite,
	valor::float8 AS valor, cotacao, inicio, dados, criada_em, expira_em, concluida_em, resultado`

// PreviaManual é o que uma solicitação válida vai fazer, mostrado ao FPP antes
// de o código ser pedido.
type PreviaManual struct {
	Tipo           string    `json:"tipo"`
	CodigoAcademia string    `json:"codigo_academia"`
	PedidoID       uuid.UUID `json:"pedido_id"`
	CobrancaID     string    `json:"cobranca_id,omitempty"`
	Modulo         string    `json:"modulo,omitempty"`
	Plano          string    `json:"plano,omitempty"`
	Limite         *int      `json:"limite,omitempty"`
	Valor          float64   `json:"valor"`
	Inicio         *string   `json:"inicio,omitempty"`
	// Diferencas: linhas de cobertura incluídas no valor (Parte 41).
	Diferencas []LinhaExcedente `json:"diferencas,omitempty"`

	academiaID uuid.UUID
	cotacao    []byte
	inicio     *time.Time
	dados      finance.DadosPagamentoManual
}

// EntradaAtribuicao é o pedido de atribuição manual de um módulo.
type EntradaAtribuicao struct {
	CodigoAcademia string
	Modulo, Plano  string
	Limite         int
	// DataInicio (AAAA-MM-DD, fuso de Luanda) é opcional; vazio = agora.
	DataInicio string
}

func (s *Servico) pedidoGlobal(ctx context.Context, id uuid.UUID) (*Pedido, error) {
	var p Pedido
	err := s.dbx().GetContext(ctx, &p, `SELECT `+colunasPedido+` FROM modulos_pedidos WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPedidoNaoEncontrado
	}
	return &p, err
}

// PrepararMarcacaoDeCobranca valida a marcação manual da cobrança de um pedido
// existente e devolve a prévia. Não grava nada.
func (s *Servico) PrepararMarcacaoDeCobranca(ctx context.Context, fin Financeiro, pedidoID uuid.UUID, d finance.DadosPagamentoManual) (*PreviaManual, error) {
	if err := d.Normalizar(s.agora()); err != nil {
		return nil, err
	}
	ped, err := s.pedidoGlobal(ctx, pedidoID)
	if err != nil {
		return nil, err
	}
	if !ped.CobrancaID.Valid || ped.AplicadoEm.Valid || ped.CanceladoEm.Valid {
		return nil, ErrPedidoNaoMarcavel
	}
	est, err := fin.EstadoDaCobrancaDeModulo(ctx, ped.CobrancaID.UUID)
	if err != nil {
		return nil, err
	}
	if est.Paga() || est.Cancelada() {
		return nil, ErrPedidoNaoMarcavel
	}
	if err = d.ConferirValor(ped.Valor); err != nil {
		return nil, err
	}
	pv := &PreviaManual{Tipo: TipoManualCobranca, CodigoAcademia: ped.CodigoAcademia, PedidoID: ped.ID, CobrancaID: est.ID.String(),
		Modulo: ped.Modulo.String, Plano: ped.Plano.String, Limite: intPtr(ped.Limite), Valor: ped.Valor,
		academiaID: ped.AcademiaID, dados: d}
	return pv, nil
}

// PrepararAtribuicao valida a atribuição manual de um módulo e congela a
// cotação. Não grava nada.
func (s *Servico) PrepararAtribuicao(ctx context.Context, in EntradaAtribuicao, d finance.DadosPagamentoManual) (*PreviaManual, error) {
	in.CodigoAcademia = strings.TrimSpace(in.CodigoAcademia)
	if err := d.Normalizar(s.agora()); err != nil {
		return nil, err
	}
	var ac struct {
		ID     uuid.UUID `db:"id"`
		Status string    `db:"status"`
	}
	if err := s.dbx().GetContext(ctx, &ac, `SELECT id, status FROM projection_academias WHERE codigo_academia = $1`, in.CodigoAcademia); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAcademiaNaoEncontrada
		}
		return nil, err
	}
	if ac.Status != "ativo" {
		return nil, ErrAcademiaNaoAprovada
	}
	mod, ok := BuscarModulo(in.Modulo)
	if !ok {
		return nil, ErrModuloDesconhecido
	}
	if err := s.garantirSemPedidoAberto(ctx, in.CodigoAcademia, in.Modulo, uuid.Nil); err != nil {
		return nil, err
	}
	inicio, err := s.validarInicioManual(ctx, in, mod)
	if err != nil {
		return nil, err
	}
	// Parte 39 e 41: a mesma cotação da academia (também para o FPP).
	cot, err := s.CotarContratacao(ctx, in.CodigoAcademia, in.Modulo, in.Plano, in.Limite, inicio)
	if err != nil {
		return nil, err
	}
	if err = d.ConferirValor(cot.TotalAPagar); err != nil {
		return nil, err
	}
	cotJSON, err := json.Marshal(cot)
	if err != nil {
		return nil, err
	}
	pv := &PreviaManual{Tipo: TipoManualAtribuicao, CodigoAcademia: in.CodigoAcademia, PedidoID: uuid.New(), Modulo: in.Modulo, Plano: in.Plano,
		Valor: cot.TotalAPagar, Diferencas: cot.Diferencas, academiaID: ac.ID, cotacao: cotJSON, inicio: inicio, dados: d}
	if mod.CobraPorEstudante {
		l := cot.Limite
		pv.Limite = &l
	}
	if err = s.garantirSemPedidoQueSeAtravessa(ctx, Pedido{Tipo: PedidoContratacao, CodigoAcademia: in.CodigoAcademia,
		Modulo: sql.NullString{String: in.Modulo, Valid: true}, Cotacao: cotJSON}, uuid.Nil); err != nil {
		return nil, err
	}
	if inicio != nil {
		t := inicio.In(luandaTZ).Format("2006-01-02")
		pv.Inicio = &t
	}
	return pv, nil
}

func (s *Servico) garantirSemPedidoAberto(ctx context.Context, codigo, modulo string, exceto uuid.UUID) error {
	var n int
	err := s.dbx().GetContext(ctx, &n, `SELECT COUNT(*) FROM modulos_pedidos WHERE codigo_academia = $1 AND tipo = 'contratacao' AND modulo = $2
		AND aplicado_em IS NULL AND cancelado_em IS NULL AND encerrado_em IS NULL AND id <> $3`, codigo, modulo, exceto)
	if err != nil {
		return err
	}
	if n > 0 {
		return ErrPedidoAbertoDoModulo
	}
	return nil
}

func (s *Servico) garantirSemPedidoQueSeAtravessa(ctx context.Context, novo Pedido, exceto uuid.UUID) error {
	abertos, err := s.pedidosQueSeAtravessam(ctx, novo, exceto)
	if err != nil {
		return err
	}
	if len(abertos) > 0 {
		return ErrPedidoAbertoIncompativel
	}
	return nil
}

func (s *Servico) validarInicioManual(ctx context.Context, in EntradaAtribuicao, mod Modulo) (*time.Time, error) {
	texto := strings.TrimSpace(in.DataInicio)
	if texto == "" {
		return nil, nil
	}
	agora := s.agora()
	dia, err := time.ParseInLocation("2006-01-02", texto, luandaTZ)
	if err != nil || texto > agora.In(luandaTZ).Format("2006-01-02") || dia.Before(agora.AddDate(0, 0, -JanelaInicioManual)) {
		return nil, ErrInicioManualInvalido
	}
	pl, ok := mod.BuscarPlano(in.Plano)
	if !ok || !dia.Add(time.Duration(pl.Dias)*24*time.Hour).After(agora) {
		return nil, ErrInicioManualInvalido
	}
	var n int
	if err = s.dbx().GetContext(ctx, &n, `SELECT COUNT(*) FROM modulos_periodos WHERE codigo_academia = $1 AND modulo = $2
		AND cancelado_em IS NULL AND origem <> 'demonstracao' AND fim > $3`, in.CodigoAcademia, in.Modulo, agora); err != nil {
		return nil, err
	}
	if n > 0 {
		return nil, ErrPeriodoPagoEmCurso
	}
	t := dia.UTC()
	return &t, nil
}

// RegistrarSolicitacaoManual grava a solicitação (substituindo a pendente
// anterior do mesmo administrador: o código anterior já foi invalidado pelo
// desafio novo) e audita.
func (s *Servico) RegistrarSolicitacaoManual(ctx context.Context, audit db.AuditContext, adminID, desafioID uuid.UUID, pv *PreviaManual) (*SolicitacaoManual, error) {
	dados, err := json.Marshal(pv.dados)
	if err != nil {
		return nil, err
	}
	sol := &SolicitacaoManual{ID: uuid.New(), Tipo: pv.Tipo, DesafioID: desafioID, AdminID: adminID, AcademiaID: pv.academiaID, CodigoAcademia: pv.CodigoAcademia,
		PedidoID: pv.PedidoID, Modulo: sql.NullString{String: pv.Modulo, Valid: pv.Modulo != ""}, Plano: sql.NullString{String: pv.Plano, Valid: pv.Plano != ""},
		Valor: pv.Valor, Cotacao: pv.cotacao, Dados: dados, CriadaEm: s.agora(), ExpiraEm: s.agora().Add(ValidadeSolicitacaoManual)}
	if pv.CobrancaID != "" {
		if id, e := uuid.Parse(pv.CobrancaID); e == nil {
			sol.CobrancaID = uuid.NullUUID{UUID: id, Valid: true}
		}
	}
	if pv.Limite != nil {
		sol.Limite = sql.NullInt64{Int64: int64(*pv.Limite), Valid: true}
	}
	if pv.inicio != nil {
		sol.Inicio = sql.NullTime{Time: *pv.inicio, Valid: true}
	}
	err = s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if _, e := tx.ExecContext(ctx, `DELETE FROM modulos_pagamentos_manuais WHERE admin_id = $1 AND concluida_em IS NULL`, adminID); e != nil {
			return e
		}
		if _, e := tx.ExecContext(ctx, `INSERT INTO modulos_pagamentos_manuais
			(id, tipo, desafio_id, admin_id, academia_id, codigo_academia, pedido_id, cobranca_id, modulo, plano, limite, valor, cotacao, inicio, dados, criada_em, expira_em)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
			sol.ID, sol.Tipo, sol.DesafioID, sol.AdminID, sol.AcademiaID, sol.CodigoAcademia, sol.PedidoID, sol.CobrancaID, sol.Modulo, sol.Plano, sol.Limite,
			sol.Valor, nullJSON(sol.Cotacao), sol.Inicio, sol.Dados, sol.CriadaEm, sol.ExpiraEm); e != nil {
			return e
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadePagamentoManual, EntidadeID: sol.ID.String(), AcademiaID: sol.AcademiaID.String(),
			Acao: "PagamentoManualSolicitado", Motivo: pv.dados.Motivo,
			Depois: map[string]any{"tipo": sol.Tipo, "pedido_id": sol.PedidoID.String(), "modulo": sol.Modulo.String, "valor": sol.Valor}})
	})
	if err != nil {
		return nil, err
	}
	return sol, nil
}

func nullJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

// DesafioDaSolicitacaoManual devolve o desafio do código por e-mail da
// solicitação pendente do administrador.
func (s *Servico) DesafioDaSolicitacaoManual(ctx context.Context, adminID, id uuid.UUID) (uuid.UUID, error) {
	var d uuid.UUID
	err := s.dbx().GetContext(ctx, &d, `SELECT desafio_id FROM modulos_pagamentos_manuais WHERE id = $1 AND admin_id = $2`, id, adminID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrSolicitacaoManualNaoEncontrada
	}
	return d, err
}

// ResultadoManual é o que a confirmação devolve.
type ResultadoManual struct {
	Tipo           string      `json:"tipo"`
	CodigoAcademia string      `json:"codigo_academia"`
	JaConfirmada   bool        `json:"ja_confirmada,omitempty"`
	Pedido         *PedidoView `json:"pedido,omitempty"`
}

// ConfirmarPagamentoManual executa a solicitação DEPOIS de o código ter sido
// verificado pelo chamador. Idempotente.
func (s *Servico) ConfirmarPagamentoManual(ctx context.Context, fin Financeiro, audit db.AuditContext, adminID, solicitacaoID uuid.UUID, ip string) (*ResultadoManual, error) {
	var res *ResultadoManual
	var falha error
	err := s.comTrava(ctx, "pagamento-manual|"+solicitacaoID.String(), func() error {
		var sol SolicitacaoManual
		e := s.dbx().GetContext(ctx, &sol, `SELECT `+colunasSolicitacaoManual+` FROM modulos_pagamentos_manuais WHERE id = $1 AND admin_id = $2`, solicitacaoID, adminID)
		if errors.Is(e, sql.ErrNoRows) {
			return ErrSolicitacaoManualNaoEncontrada
		}
		if e != nil {
			return e
		}
		if sol.ConcluidaEm.Valid {
			v, e := s.visaoDoPedidoManual(ctx, fin, sol.PedidoID)
			if e != nil {
				return e
			}
			res = &ResultadoManual{Tipo: sol.Tipo, CodigoAcademia: sol.CodigoAcademia, JaConfirmada: true, Pedido: v}
			return nil
		}
		if s.agora().After(sol.ExpiraEm) {
			return ErrSolicitacaoManualExpirada
		}
		var d finance.DadosPagamentoManual
		if e = json.Unmarshal(sol.Dados, &d); e != nil {
			return e
		}
		d.AtorReal = finance.AtorManual{ID: adminID.String(), Tipo: "admin"}
		var cobrancaID uuid.UUID
		switch sol.Tipo {
		case TipoManualCobranca:
			cobrancaID, falha, e = s.executarMarcacao(ctx, fin, sol, d, adminID, ip)
		case TipoManualAtribuicao:
			cobrancaID, falha, e = s.executarAtribuicao(ctx, fin, audit, sol, d, adminID, ip)
		default:
			e = fmt.Errorf("tipo de solicitação desconhecido: %s", sol.Tipo)
		}
		if e != nil {
			return e
		}
		if falha != nil {
			// Falha de negócio (ex.: já paga no provedor): nada é concluído, mas
			// o que já foi feito fica registado e a transação não é desfeita.
			return nil
		}
		resultado := map[string]any{"cobranca_id": cobrancaID.String(), "pedido_id": sol.PedidoID.String(), "modulo": sol.Modulo.String}
		resJSON, _ := json.Marshal(resultado)
		if e = s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
			if _, e := tx.ExecContext(ctx, `UPDATE modulos_pagamentos_manuais SET concluida_em = $2, cobranca_id = $3, resultado = $4 WHERE id = $1 AND concluida_em IS NULL`,
				sol.ID, s.agora(), cobrancaID, resJSON); e != nil {
				return e
			}
			return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadePagamentoManual, EntidadeID: sol.ID.String(), AcademiaID: sol.AcademiaID.String(),
				Acao: "PagamentoManualConfirmado", Motivo: d.Motivo, Depois: resultado})
		}); e != nil {
			return e
		}
		v, e := s.visaoDoPedidoManual(ctx, fin, sol.PedidoID)
		if e != nil {
			return e
		}
		res = &ResultadoManual{Tipo: sol.Tipo, CodigoAcademia: sol.CodigoAcademia, Pedido: v}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if falha != nil {
		return nil, falha
	}
	return res, nil
}

func (s *Servico) visaoDoPedidoManual(ctx context.Context, fin Financeiro, id uuid.UUID) (*PedidoView, error) {
	p, err := s.pedidoGlobal(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.visao(*p, s.estadoDaCobranca(ctx, fin, *p)), nil
}

// executarMarcacao marca a cobrança do pedido e aplica os efeitos. O segundo
// retorno é uma falha de negócio (a solicitação não conclui); o terceiro, um
// erro técnico.
func (s *Servico) executarMarcacao(ctx context.Context, fin Financeiro, sol SolicitacaoManual, d finance.DadosPagamentoManual, adminID uuid.UUID, ip string) (uuid.UUID, error, error) {
	if !sol.CobrancaID.Valid {
		return uuid.Nil, nil, ErrPedidoNaoMarcavel
	}
	cobrancaID := sol.CobrancaID.UUID
	ped, err := s.pedidoGlobal(ctx, sol.PedidoID)
	if err != nil {
		return uuid.Nil, nil, err
	}
	if ped.CanceladoEm.Valid {
		return uuid.Nil, ErrPedidoNaoMarcavel, nil
	}
	_, _, merr := fin.MarcarCobrancaDeModuloPagaManualmente(ctx, cobrancaID, d, adminID.String(), "admin", ip)
	if merr != nil {
		if errors.Is(merr, finance.ErrPagamentoExistente) {
			// Já paga dentro do sistema: garante os efeitos e informa o FPP.
			_, _, _ = s.AplicarPagamento(ctx, fin, cobrancaID, ip)
		}
		return uuid.Nil, merr, nil
	}
	if _, _, err = s.AplicarPagamento(ctx, fin, cobrancaID, ip); err != nil {
		return uuid.Nil, nil, err
	}
	return cobrancaID, nil, nil
}

// executarAtribuicao cria o pedido (uma única vez) e a cobrança já paga, e
// ativa o módulo pelo gancho de pagamento.
func (s *Servico) executarAtribuicao(ctx context.Context, fin Financeiro, audit db.AuditContext, sol SolicitacaoManual, d finance.DadosPagamentoManual, adminID uuid.UUID, ip string) (uuid.UUID, error, error) {
	cobrancaID := uuid.NewSHA1(nsAtivacao, []byte("pagamento-manual|"+sol.ID.String()))
	var negocio error
	err := s.comTravas(ctx, []string{chaveAssinatura(sol.CodigoAcademia), "pedido|" + sol.CodigoAcademia + "|" + PedidoContratacao + "|" + sol.Modulo.String}, func() error {
		if e := s.garantirSemPedidoAberto(ctx, sol.CodigoAcademia, sol.Modulo.String, sol.PedidoID); e != nil {
			negocio = e
			return nil
		}
		// Parte 39 e 41: conferido de novo na confirmação, salvo se o pedido desta
		// solicitação já existe (repetição depois de uma falha).
		var jaCriado int
		if e := s.dbx().GetContext(ctx, &jaCriado, `SELECT COUNT(*) FROM modulos_pedidos WHERE id = $1`, sol.PedidoID); e != nil {
			return e
		}
		if jaCriado == 0 {
			if sol.Modulo.String != GestaoAcademica {
				contratada, e := s.GestaoContratada(ctx, sol.CodigoAcademia)
				if e != nil {
					return e
				}
				if !contratada {
					negocio = ErrGestaoObrigatoria
					return nil
				}
			}
			if e := s.garantirSemPedidoQueSeAtravessa(ctx, Pedido{Tipo: PedidoContratacao, CodigoAcademia: sol.CodigoAcademia,
				Modulo: sol.Modulo, Cotacao: sol.Cotacao}, sol.PedidoID); e != nil {
				negocio = e
				return nil
			}
		}
		return s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
			r, e := tx.ExecContext(ctx, `INSERT INTO modulos_pedidos
				(id, academia_id, codigo_academia, tipo, modulo, plano, limite, valor, metodo, cotacao, cobranca_id, criado_por, criado_em, inicio_manual)
				VALUES ($1,$2,$3,'contratacao',$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (id) DO NOTHING`,
				sol.PedidoID, sol.AcademiaID, sol.CodigoAcademia, sol.Modulo, sol.Plano, sol.Limite, sol.Valor, MetodoManual, sol.Cotacao,
				cobrancaID, adminID, s.agora(), sol.Inicio)
			if e != nil {
				return e
			}
			if n, _ := r.RowsAffected(); n == 0 {
				return nil // repetição: o pedido já existe
			}
			return aud.Registrar(ctx, db.EntradaAuditoria{EntidadeTipo: EntidadeModuloPedido, EntidadeID: sol.PedidoID.String(), AcademiaID: sol.AcademiaID.String(),
				Acao: "ModuloPedidoCriadoManualmente", Motivo: d.Motivo,
				Depois: map[string]any{"modulo": sol.Modulo.String, "plano": sol.Plano.String, "valor": sol.Valor, "metodo": MetodoManual}})
		})
	})
	if err != nil {
		return uuid.Nil, nil, err
	}
	if negocio != nil {
		return uuid.Nil, negocio, nil
	}
	desc := "Spuri - atribuição manual de " + sol.Modulo.String
	if m, ok := BuscarModulo(sol.Modulo.String); ok {
		desc = "Spuri - " + m.Nome + " (atribuição manual)"
	}
	if _, err = fin.RegistrarCobrancaManualDeModulo(ctx, finance.CobrancaManualModuloInput{ID: cobrancaID, CodigoAcademia: sol.CodigoAcademia,
		PedidoID: sol.PedidoID, Valor: sol.Valor, Descricao: desc}, d, adminID.String(), "admin", ip); err != nil {
		return uuid.Nil, nil, err
	}
	if _, _, err = s.AplicarPagamento(ctx, fin, cobrancaID, ip); err != nil {
		return uuid.Nil, nil, err
	}
	return cobrancaID, nil, nil
}

// PedidoFPPView é um pedido como o FPP o vê na tela de pagamento manual.
type PedidoFPPView struct {
	PedidoView
	CodigoAcademia string `json:"codigo_academia"`
	// MarcavelManualmente: tem cobrança em aberto (ou expirada/falhada) que o FPP
	// pode marcar como paga.
	MarcavelManualmente bool `json:"marcavel_manualmente"`
	PagamentoManual     bool `json:"pagamento_manual,omitempty"`
	PagoEmDuplicidade   bool `json:"pago_em_duplicidade,omitempty"`
}

// ListarPedidosParaFPP lista os pedidos (mais recentes primeiro), opcionalmente
// de uma academia.
func (s *Servico) ListarPedidosParaFPP(ctx context.Context, fin Financeiro, codigo string, limite int) ([]PedidoFPPView, error) {
	if limite <= 0 || limite > 200 {
		limite = 100
	}
	var ps []Pedido
	err := s.dbx().SelectContext(ctx, &ps, `SELECT `+colunasPedido+` FROM modulos_pedidos WHERE ($1 = '' OR codigo_academia = $1) ORDER BY criado_em DESC LIMIT $2`, strings.TrimSpace(codigo), limite)
	if err != nil {
		return nil, err
	}
	out := make([]PedidoFPPView, 0, len(ps))
	for _, p := range ps {
		est := s.estadoDaCobranca(ctx, fin, p)
		v := PedidoFPPView{PedidoView: *s.visao(p, est), CodigoAcademia: p.CodigoAcademia}
		if est != nil {
			v.PagamentoManual, v.PagoEmDuplicidade = est.PagamentoManual, est.PagoEmDuplicidade
			v.MarcavelManualmente = !p.AplicadoEm.Valid && !p.CanceladoEm.Valid && !est.Paga() && !est.Cancelada()
		}
		out = append(out, v)
	}
	return out, nil
}

// ConfirmarPagamentoManualConcluido devolve o resultado de uma solicitação JÁ
// concluída (nil se ainda não foi), para repetir a confirmação sem pedir outro
// código. Não executa nada.
func (s *Servico) ConfirmarPagamentoManualConcluido(ctx context.Context, fin Financeiro, adminID, id uuid.UUID) (*ResultadoManual, error) {
	var sol SolicitacaoManual
	err := s.dbx().GetContext(ctx, &sol, `SELECT `+colunasSolicitacaoManual+` FROM modulos_pagamentos_manuais WHERE id = $1 AND admin_id = $2 AND concluida_em IS NOT NULL`, id, adminID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	v, err := s.visaoDoPedidoManual(ctx, fin, sol.PedidoID)
	if err != nil {
		return nil, err
	}
	return &ResultadoManual{Tipo: sol.Tipo, CodigoAcademia: sol.CodigoAcademia, JaConfirmada: true, Pedido: v}, nil
}

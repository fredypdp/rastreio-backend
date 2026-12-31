package finance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"spuri/internal/domain/aggregates"
)

const (
	// MetodoPagamentoExterno é gravado em payment_method das cobranças criadas
	// para pendências pagas fora da plataforma.
	MetodoPagamentoExterno = "EXTERNO"

	maxReferenciaPagamentoExterno = 100
)

// ErrPagamentoExistente é devolvido quando uma cobrança/obrigação já foi paga
// (dentro ou fora da plataforma) ou tem um pagamento já confirmado pelo
// provedor, ainda aguardando confirmação local. Nesses casos ela não pode ser
// cancelada, anulada nem reativada. O handler mapeia este erro para HTTP 409.
var ErrPagamentoExistente = errors.New("esta cobrança já foi paga ou tem um pagamento em andamento (aguardando confirmação), por isso não pode ser cancelada, anulada nem reativada")

// PagamentoExternoInput são os dados da marcação de uma cobrança existente
// como paga fora da plataforma (Parte 11): motivo obrigatório, forma, referência
// e data do pagamento opcionais, e valor opcional só para conferência.
type PagamentoExternoInput = DadosPagamentoManual

// PagamentoExternoMensalidadesInput marca pendências de mensalidade (sem
// cobrança em aberto) como pagas fora da plataforma.
type PagamentoExternoMensalidadesInput struct {
	CodigoEstudante string                  `json:"codigo_estudante"`
	Meses           []MensalidadeSelecaoMes `json:"meses"`
	DadosPagamentoManual
}

// PagamentoExternoResultado é a resposta de ambos os endpoints de pagamento
// externo. JaRegistrado é true quando a mesma cobrança já tinha sido marcada
// antes (a operação é idempotente e não grava um segundo evento).
type PagamentoExternoResultado struct {
	ChargeResult
	JaRegistrado bool                    `json:"ja_registrado,omitempty"`
	Valor        float64                 `json:"valor,omitempty"`
	Meses        []MensalidadeSelecaoMes `json:"meses,omitempty"`
}

func copiarPayload(src map[string]any) map[string]any {
	out := make(map[string]any, len(src)+8)
	for k, v := range src {
		out[k] = v
	}
	return out
}

// payloadIndicaPagamento é true quando o payload de uma cobrança carrega
// qualquer sinal de pagamento: status Success, Success observado no provedor
// depois de um cancelamento local (provider_status) ou pagamento externo.
func payloadIndicaPagamento(payload map[string]any) bool {
	if status, _ := payload["status"].(string); isSuccessfulChargeStatus(normalizeChargeStatus(status)) {
		return true
	}
	if status, _ := payload["provider_status"].(string); isSuccessfulChargeStatus(normalizeChargeStatus(status)) {
		return true
	}
	externo, _ := payload["pagamento_externo"].(bool)
	return externo
}

// cobrancaPagaExternamente é true para uma cobrança Success marcada como paga
// fora da plataforma.
func cobrancaPagaExternamente(row chargeRow) bool {
	externo, _ := row.Payload["pagamento_externo"].(bool)
	return externo && isSuccessfulChargeStatus(row.Status)
}

// CobrancaEstaPaga informa se a cobrança está com status Success localmente.
func (s *Service) CobrancaEstaPaga(ctx context.Context, identifier string) (bool, error) {
	row, err := s.loadCharge(ctx, identifier)
	if err != nil {
		return false, err
	}
	return isSuccessfulChargeStatus(row.Status), nil
}

// statusAoVivoSeDisponivel consulta o provedor QUE EMITIU a cobrança (mecanismo
// retroativo: mesmo que o contexto já tenha trocado de provedor). Devolve
// verificada=false (sem erro) apenas quando não há provedor com que o
// pagamento possa conflitar — cobrança sem provedor real (registrada fora da
// plataforma) ou provedor sem credenciais neste contexto. Qualquer outra
// falha bloqueia, porque sem consulta não se sabe se o pagador já pagou.
func (s *Service) statusAoVivoSeDisponivel(ctx context.Context, row chargeRow) (status string, verificada bool, err error) {
	prov, cred, err := s.provedorDaCobranca(ctx, row)
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrProvedorDesconhecido) {
			return "", false, nil
		}
		return "", false, err
	}
	resp, err := prov.ConsultarCobranca(ctx, cred, referenciaCobranca{IDProvedor: row.ProviderID, IDComerciante: row.Merchant})
	if err != nil {
		return "", false, fmt.Errorf("%w: não foi possível confirmar com o provedor %s se a cobrança já foi paga", ErrUpstream, prov.Nome())
	}
	status = normalizeChargeStatus(resp.Outcome.Status)
	return status, status != "", nil
}

// reconciliarPagamentoDescoberto aplica, em melhor esforço, os efeitos
// financeiros de um pagamento que acabou de ser descoberto fora do fluxo
// normal (mensalidade e lançamento de serviço extra). Os efeitos da taxa de
// inscrição vivem na camada de handlers.
func (s *Service) reconciliarPagamentoDescoberto(ctx context.Context, chargeID uuid.UUID, actorID, actorType, ip string) {
	_ = s.confirmMensalidadeCharge(ctx, chargeID, actorID, actorType, ip)
	codigo, tipo, mes, ano, err := s.DadosServicoExtraDaCobranca(ctx, chargeID.String())
	if err == nil && codigo != "" && (tipo == "mensalidade" || tipo == "preco_unico") {
		_ = s.ConfirmarLancamentoServicoExtraPago(ctx, codigo, tipo, ano, mes, actorID, actorType, ip)
	}
}

// cobrancaPodeSerMarcada diz se o estado permite a marcação manual. Nunca
// permite cobrança cancelada/anulada; só permite expiradas e falhadas quando
// aceitaTerminais é true (cobranças do Spuri, que podem ser pagas fora depois
// de expirar).
func cobrancaPodeSerMarcada(status string, aceitaTerminais bool) bool {
	if !isTerminalChargeStatus(status) {
		return true
	}
	if !aceitaTerminais {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "expired", "failed", "falhada":
		return true
	}
	return false
}

// marcarCobrancaPagaManualmente é o núcleo único da marcação manual, usado
// tanto para cobranças de estudante como para as do Spuri. Idempotente:
// repetir a marcação de uma cobrança já marcada devolve JaRegistrado. Antes de
// gravar consulta o provedor; se ele já reporta Success, o pagamento aconteceu
// dentro do ecossistema (reconcilia e devolve ErrPagamentoExistente). Se o
// provedor sabe fechar cobranças, fecha-a; se não sabe, deixa a marca
// referencia_pode_ser_paga para que um pagamento posterior seja sinalizado
// como duplicidade.
func (s *Service) marcarCobrancaPagaManualmente(ctx context.Context, row chargeRow, d DadosPagamentoManual, aceitaTerminais bool, actorID, actorType, ip string) (PagamentoExternoResultado, error) {
	resultado := PagamentoExternoResultado{ChargeResult: ChargeResult{ID: row.ID, ProviderChargeID: row.ProviderID, MerchantTransactionID: row.Merchant, Status: row.Status}, Valor: valorCobradoDoPayload(row.Payload)}
	if externo, _ := row.Payload["pagamento_externo"].(bool); externo && isSuccessfulChargeStatus(row.Status) {
		resultado.JaRegistrado = true
		return resultado, nil
	}
	if isSuccessfulChargeStatus(row.Status) {
		return resultado, ErrPagamentoExistente
	}
	if !cobrancaPodeSerMarcada(row.Status, aceitaTerminais) {
		return resultado, ErrCobrancaNaoMarcavel
	}
	if err := d.ConferirValor(resultado.Valor); err != nil {
		return resultado, err
	}
	live, verificada, err := s.statusAoVivoSeDisponivel(ctx, row)
	if err != nil {
		return resultado, err
	}
	if verificada && isSuccessfulChargeStatus(live) {
		current, err := s.consultCharge(ctx, row, actorID, actorType, ip)
		if err != nil {
			return resultado, err
		}
		s.reconciliarPagamentoDescoberto(ctx, row.ID, actorID, actorType, ip)
		return PagamentoExternoResultado{ChargeResult: current, Valor: resultado.Valor}, ErrPagamentoExistente
	}

	payload := copiarPayload(row.Payload)
	if row.Provedor != "" && row.Provedor != ProvedorExterno && row.ProviderID != "" && !isTerminalChargeStatus(row.Status) {
		if s.provedorPermiteFechar(row.Provedor) {
			if err := s.fecharNoProvedor(ctx, row); err != nil {
				return resultado, fmt.Errorf("%w: não foi possível fechar a cobrança no provedor; nada foi marcado, tente novamente", ErrUpstream)
			}
			payload["fechada_no_provedor"] = true
		} else {
			payload["referencia_pode_ser_paga"] = true
		}
	}
	payload["status_anterior"] = row.Status
	payload["status"] = "Success"
	marcarPagamentoManual(payload, d, actorID, time.Now())
	if err = s.record(ctx, row.ID, aggregates.CobrancaPagamentoExternoRegistrado, payload, actorID, actorType, ip); err != nil {
		return resultado, err
	}
	resultado.Status = "Success"
	return resultado, nil
}

// RegistrarPagamentoExternoCobranca marca uma cobrança real da academia, ainda
// aguardando pagamento, como paga fora da plataforma (ver
// marcarCobrancaPagaManualmente).
func (s *Service) RegistrarPagamentoExternoCobranca(ctx context.Context, academia, identifier string, in PagamentoExternoInput, actorID, actorType, ip string) (PagamentoExternoResultado, error) {
	if err := in.Normalizar(time.Now()); err != nil {
		return PagamentoExternoResultado{}, err
	}
	if strings.TrimSpace(identifier) == "" {
		return PagamentoExternoResultado{}, errors.New("id da cobrança é obrigatório")
	}
	row, err := s.loadCharge(ctx, identifier)
	if err != nil {
		return PagamentoExternoResultado{}, err
	}
	if actorType != "academia" || strings.TrimSpace(academia) == "" || row.Contexto != ContextoAcademia || row.Academia != academia {
		return PagamentoExternoResultado{}, fmt.Errorf("%w: cobrança não encontrada no contexto", ErrNotFound)
	}
	resultado, err := s.marcarCobrancaPagaManualmente(ctx, row, in, false, actorID, actorType, ip)
	if err != nil {
		if errors.Is(err, ErrCobrancaNaoMarcavel) {
			return resultado, errors.New("somente cobranças aguardando pagamento podem ser marcadas como pagas fora da plataforma")
		}
		return resultado, err
	}
	// Idempotente: garante que a confirmação de mensalidade foi aplicada,
	// também na repetição do mesmo pedido.
	if err = s.confirmMensalidadeCharge(ctx, row.ID, actorID, actorType, ip); err != nil {
		return resultado, err
	}
	return resultado, nil
}

func merchantExterno(id uuid.UUID) string {
	return "EXT" + strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))[:12]
}

// RegistrarPagamentoExternoMensalidades marca mensalidades pendentes (sem
// cobrança em aberto) como pagas fora da plataforma. Cria uma cobrança já
// paga — para que o pagamento apareça no histórico — e confirma as
// mensalidades pelo mesmo caminho do pagamento normal.
func (s *Service) RegistrarPagamentoExternoMensalidades(ctx context.Context, academia string, in PagamentoExternoMensalidadesInput, actorID, actorType, ip string) (PagamentoExternoResultado, error) {
	academia, in.CodigoEstudante = strings.TrimSpace(academia), strings.TrimSpace(in.CodigoEstudante)
	if actorType != "academia" || academia == "" || strings.TrimSpace(actorID) == "" {
		return PagamentoExternoResultado{}, errors.New("somente a instituição pode registar um pagamento feito fora da plataforma")
	}
	if err := in.DadosPagamentoManual.Normalizar(time.Now()); err != nil {
		return PagamentoExternoResultado{}, err
	}
	if in.CodigoEstudante == "" || len(in.Meses) == 0 {
		return PagamentoExternoResultado{}, errors.New("codigo_estudante e pelo menos um mês são obrigatórios")
	}
	seen := map[string]bool{}
	meses := make([]MensalidadeSelecaoMes, 0, len(in.Meses))
	total := 0.0
	for _, m := range in.Meses {
		m.AnoLetivo = strings.TrimSpace(m.AnoLetivo)
		if !anoLetivoValido(m.AnoLetivo) || !mesValido(m.Mes) {
			return PagamentoExternoResultado{}, errors.New("cada mês deve ter ano_letivo válido e mes entre 1 e 12")
		}
		key := fmt.Sprintf("%s:%d", m.AnoLetivo, m.Mes)
		if seen[key] {
			return PagamentoExternoResultado{}, errors.New("mês selecionado mais de uma vez")
		}
		seen[key] = true
		view, err := s.mesDevido(ctx, in.CodigoEstudante, academia, m.AnoLetivo, m.Mes)
		if err != nil {
			return PagamentoExternoResultado{}, err
		}
		estado, _, err := s.estadoObrigacao(ctx, in.CodigoEstudante, academia, m.AnoLetivo, m.Mes)
		if err != nil {
			return PagamentoExternoResultado{}, err
		}
		switch estado {
		case EstadoPago:
			return PagamentoExternoResultado{}, ErrPagamentoExistente
		case EstadoAnulado:
			return PagamentoExternoResultado{}, fmt.Errorf("mensalidade %s/%02d está anulada: reative-a antes de registar o pagamento", m.AnoLetivo, m.Mes)
		}
		aberta, err := s.mensalidadeTemCobrancaAberta(ctx, in.CodigoEstudante, academia, m.AnoLetivo, m.Mes)
		if err != nil {
			return PagamentoExternoResultado{}, err
		}
		if aberta {
			return PagamentoExternoResultado{}, fmt.Errorf("mensalidade %s/%02d já possui cobrança em aberto: marque essa cobrança como paga", m.AnoLetivo, m.Mes)
		}
		total += view.Valor
		meses = append(meses, MensalidadeSelecaoMes{AnoLetivo: m.AnoLetivo, Mes: m.Mes})
	}
	total = roundAmount(total)
	if err := in.DadosPagamentoManual.ConferirValor(total); err != nil {
		return PagamentoExternoResultado{}, err
	}
	id := uuid.New()
	request := ChargeRequest{
		ContextoTipo:          ContextoAcademia,
		CodigoAcademia:        academia,
		Amount:                total,
		Currency:              "AOA",
		Description:           fmt.Sprintf("Propinas %s: %d mensalidade(s) — pagamento fora da plataforma", academia, len(meses)),
		MerchantTransactionID: merchantExterno(id),
		PaymentMethod:         MetodoPagamentoExterno,
		CodigoEstudante:       in.CodigoEstudante,
		Mensalidades:          meses,
	}
	// Registro feito fora da plataforma: não há PSP por trás desta cobrança.
	payload := comProvedor(chargePayload(id, request, "", "Success", nil), ProvedorExterno)
	payload["status_anterior"] = EstadoPendente
	marcarPagamentoManual(payload, in.DadosPagamentoManual, actorID, time.Now())
	if err := s.record(ctx, id, aggregates.CobrancaPagamentoExternoRegistrado, payload, actorID, actorType, ip); err != nil {
		return PagamentoExternoResultado{}, err
	}
	resultado := PagamentoExternoResultado{
		ChargeResult: ChargeResult{ID: id, MerchantTransactionID: request.MerchantTransactionID, Status: "Success"},
		Valor:        total,
		Meses:        meses,
	}
	if err := s.confirmMensalidadeCharge(ctx, id, actorID, actorType, ip); err != nil {
		return resultado, err
	}
	return resultado, nil
}

// garantirCobrancasSemPagamento falha com ErrPagamentoExistente quando alguma
// das cobranças tem pagamento em andamento (regra única: pagamentoEmAndamento).
func (s *Service) garantirCobrancasSemPagamento(ctx context.Context, ids []string, actorID, actorType, ip string) error {
	for _, id := range ids {
		row, err := s.loadCharge(ctx, id)
		if err != nil {
			return err
		}
		andamento, err := s.pagamentoEmAndamento(ctx, row, actorID, actorType, ip)
		if err != nil {
			return err
		}
		if andamento {
			return ErrPagamentoExistente
		}
	}
	return nil
}

func (s *Service) idsDeCobrancas(ctx context.Context, query string, args ...any) ([]string, error) {
	rows, err := s.client.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// garantirObrigacaoMensalidadeSemPagamento é a regra única de "nunca foi paga e
// não está aguardando confirmação" para anular/reativar uma mensalidade.
func (s *Service) garantirObrigacaoMensalidadeSemPagamento(ctx context.Context, estudante, academia, ano string, mes int, actorID, actorType, ip string) error {
	estado, _, err := s.estadoObrigacao(ctx, estudante, academia, ano, mes)
	if err != nil {
		return err
	}
	if estado == EstadoPago {
		return ErrPagamentoExistente
	}
	ids, err := s.idsDeCobrancas(ctx, `SELECT c.id::text FROM financeiro_mensalidade_cobrancas m JOIN financeiro_cobrancas c ON c.id=m.charge_id
		WHERE m.codigo_estudante=$1 AND m.codigo_academia=$2 AND m.ano_letivo=$3 AND m.mes=$4`, estudante, academia, ano, mes)
	if err != nil {
		return err
	}
	return s.garantirCobrancasSemPagamento(ctx, ids, actorID, actorType, ip)
}

// garantirObrigacaoServicoExtraSemPagamento é o equivalente para lançamentos
// de serviço extra (mensalidade e preço único).
func (s *Service) garantirObrigacaoServicoExtraSemPagamento(ctx context.Context, id, tipo string, ano, mes int, actorID, actorType, ip string) error {
	estado, err := s.estadoObrigacaoServicoExtra(ctx, id, tipo, ano, mes)
	if err != nil {
		return err
	}
	if estado == EstadoPago {
		return ErrPagamentoExistente
	}
	ids, err := s.idsDeCobrancas(ctx, `SELECT id::text FROM financeiro_cobrancas WHERE payload->>'codigo_inscricao_servico'=$1 AND payload->>'tipo_lancamento_servico_extra'=$2 AND COALESCE((payload->>'ano_referencia')::int,0)=$3 AND COALESCE((payload->>'mes_referencia')::int,0)=$4`, id, tipo, ano, mes)
	if err != nil {
		return err
	}
	return s.garantirCobrancasSemPagamento(ctx, ids, actorID, actorType, ip)
}

// valorCobradoDoPayload devolve o valor cobrado (0 se o payload não o tiver).
func valorCobradoDoPayload(payload map[string]any) float64 {
	v, _ := valorDoPayload(payload["amount"])
	return v
}

// PagamentoExternoServicoExtraInput marca o lançamento (mensalidade) de uma
// inscrição de serviço extra, sem cobrança em aberto, como pago fora da
// plataforma.
type PagamentoExternoServicoExtraInput struct {
	SolicitacaoID  string `json:"solicitacao_id"`
	TipoLancamento string `json:"tipo_lancamento"`
	Ano            int    `json:"ano"`
	Mes            int    `json:"mes"`
	DadosPagamentoManual
}

// RegistrarPagamentoExternoServicoExtra cria uma cobrança já paga para o
// lançamento de serviço extra (para o pagamento aparecer no histórico) e
// confirma o lançamento pelo mesmo caminho do pagamento normal. O preço vem do
// serviço (decidido pelo servidor, nunca do cliente). Idempotente: repetir
// depois de pago devolve ErrPagamentoExistente (nada é gravado de novo).
func (s *Service) RegistrarPagamentoExternoServicoExtra(ctx context.Context, in PagamentoExternoServicoExtraInput, codigoAcademia, codigoEstudante string, preco float64, actorID, actorType, ip string) (PagamentoExternoResultado, error) {
	codigoAcademia = strings.TrimSpace(codigoAcademia)
	if actorType != "academia" || codigoAcademia == "" || strings.TrimSpace(actorID) == "" {
		return PagamentoExternoResultado{}, errors.New("somente a instituição pode registar um pagamento feito fora da plataforma")
	}
	if err := in.DadosPagamentoManual.Normalizar(time.Now()); err != nil {
		return PagamentoExternoResultado{}, err
	}
	if in.TipoLancamento != "mensalidade" {
		return PagamentoExternoResultado{}, errors.New("tipo_lancamento deve ser 'mensalidade'")
	}
	if in.Mes < 1 || in.Mes > 12 || in.Ano < 2000 {
		return PagamentoExternoResultado{}, errors.New("ano e mes válidos são obrigatórios para mensalidade")
	}
	if preco <= 0 {
		return PagamentoExternoResultado{}, errors.New("este serviço não tem preço a cobrar")
	}
	estado, err := s.estadoObrigacaoServicoExtra(ctx, in.SolicitacaoID, in.TipoLancamento, in.Ano, in.Mes)
	if err != nil {
		return PagamentoExternoResultado{}, err
	}
	switch estado {
	case EstadoPago:
		return PagamentoExternoResultado{}, ErrPagamentoExistente
	case EstadoAnulado:
		return PagamentoExternoResultado{}, errors.New("este lançamento está anulado: reative-o antes de registar o pagamento")
	}
	aberta, err := s.servicoExtraObrigacaoTemCobrancaAberta(ctx, in.SolicitacaoID, in.TipoLancamento, in.Ano, in.Mes)
	if err != nil {
		return PagamentoExternoResultado{}, err
	}
	if aberta {
		return PagamentoExternoResultado{}, errors.New("este lançamento já possui cobrança em aberto: marque essa cobrança como paga")
	}
	if err = in.DadosPagamentoManual.ConferirValor(preco); err != nil {
		return PagamentoExternoResultado{}, err
	}
	id := uuid.New()
	mes, ano := in.Mes, in.Ano
	request := ChargeRequest{
		ContextoTipo:               ContextoAcademia,
		CodigoAcademia:             codigoAcademia,
		CodigoEstudante:            codigoEstudante,
		CodigoInscricaoServico:     in.SolicitacaoID,
		TipoLancamentoServicoExtra: in.TipoLancamento,
		MesReferencia:              &mes,
		AnoReferencia:              &ano,
		Amount:                     preco,
		Currency:                   "AOA",
		Description:                fmt.Sprintf("Serviço extra %s - %02d/%d — pagamento fora da plataforma", codigoAcademia, in.Mes, in.Ano),
		MerchantTransactionID:      merchantExterno(id),
		PaymentMethod:              MetodoPagamentoExterno,
	}
	payload := comProvedor(chargePayload(id, request, "", "Success", nil), ProvedorExterno)
	payload["status_anterior"] = EstadoPendente
	marcarPagamentoManual(payload, in.DadosPagamentoManual, actorID, time.Now())
	if err = s.record(ctx, id, aggregates.CobrancaPagamentoExternoRegistrado, payload, actorID, actorType, ip); err != nil {
		return PagamentoExternoResultado{}, err
	}
	resultado := PagamentoExternoResultado{ChargeResult: ChargeResult{ID: id, MerchantTransactionID: request.MerchantTransactionID, Status: "Success"}, Valor: roundAmount(preco)}
	if err = s.ConfirmarLancamentoServicoExtraPago(ctx, in.SolicitacaoID, in.TipoLancamento, in.Ano, in.Mes, actorID, actorType, ip); err != nil {
		return resultado, err
	}
	return resultado, nil
}

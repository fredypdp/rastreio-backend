package finance

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"spuri/internal/utils"

	"spuri/internal/domain/aggregates"
)

// Cobrança de módulos (Parte 10): a academia paga o Spuri. A cobrança nasce no
// ContextoSpuri, com as credenciais do provedor ativo do Spuri (Parte 6), e
// não tem codigo_academia (validContext o proíbe nesse contexto). Quem paga e
// o pedido a que a cobrança pertence vão como metadados no payload
// (academia_pagadora e modulo_pedido_id), gravados só por este arquivo.
//
// Este arquivo é a única porta de entrada do pacote modulos no financeiro: o
// pacote modulos nunca fala com o provedor, nem monta payload de cobrança.

// CobrancaModuloInput é o pedido de cobrança de um pedido de módulos.
type CobrancaModuloInput struct {
	CodigoAcademia string
	PedidoID       uuid.UUID
	// Metodo é REF, GPO ou GPO_QR, já normalizado pelo chamador.
	Metodo string
	// Telefone só é usado no GPO.
	Telefone  string
	Valor     float64
	Descricao string
	// Merchant é o merchantTransactionId; vazio gera um novo.
	Merchant string
	// ChaveReserva garante uma única cobrança aberta por academia e módulo
	// (ver divida_reserva.go).
	ChaveReserva string
}

// CobrancaModuloEstado é o que o pacote modulos precisa saber de uma cobrança
// de módulos, lido do payload (a verdade do ledger), sem reexpor o payload.
type CobrancaModuloEstado struct {
	ID                    uuid.UUID
	Status                string
	Valor                 float64
	Provedor              string
	ProviderChargeID      string
	MerchantTransactionID string
	Metodo                string
	AcademiaPagadora      string
	PedidoID              string
	// PagamentoDivergente: o provedor confirmou um valor diferente do cobrado;
	// a cobrança não é quitada.
	PagamentoDivergente bool
	// Response é a resposta do provedor já sem segredos (referência, entidade,
	// qrCodeArr, ...), o que a academia precisa para pagar.
	Response map[string]any
	// Referencia/ReferenciaSituacao: ver ChargeResult (Parte 34).
	Referencia         *utils.ReferenciaPagamento
	ReferenciaSituacao string
	// MensagemProvedor explica ao humano porque uma cobrança falhou.
	MensagemProvedor string
	// PagamentoManual: a cobrança foi marcada paga fora do sistema (Parte 11).
	// MarcadoPor é o id de quem marcou (o administrador FPP).
	PagamentoManual bool
	MarcadoPor      string
	// PagoEmDuplicidade: marcada manualmente e confirmada também no provedor.
	PagoEmDuplicidade bool
}

// Paga diz se o pagamento está confirmado e pode ser aplicado: Success, valor
// conferido e nunca uma cobrança cancelada.
func (e CobrancaModuloEstado) Paga() bool {
	return isSuccessfulChargeStatus(e.Status) && !e.PagamentoDivergente
}

// Terminal diz se a cobrança terminou SEM pagamento (falhou, expirou ou foi
// cancelada). Success nunca é terminal aqui, nem com valor divergente: dinheiro
// recebido nunca encerra o pedido.
func (e CobrancaModuloEstado) Terminal() bool {
	return !isSuccessfulChargeStatus(e.Status) && isTerminalChargeStatus(e.Status)
}

// Cancelada diz se foi cancelada (por nós ou pelo provedor).
func (e CobrancaModuloEstado) Cancelada() bool {
	return strings.EqualFold(e.Status, "cancelada") || strings.EqualFold(e.Status, "Cancelled") || strings.EqualFold(e.Status, "Canceled")
}

// Expirada diz se o prazo de pagamento terminou.
func (e CobrancaModuloEstado) Expirada() bool {
	return strings.EqualFold(e.Status, "Expired") || strings.EqualFold(e.Status, "expirada")
}

// MetodosSpuri descreve o que o provedor ativo do Spuri aceita.
type MetodosSpuri struct {
	Configurado bool
	Provedor    string
	Metodos     []string
}

// MetodosDoSpuri devolve o provedor ativo do Spuri e os métodos que ele
// aceita. Sem provedor configurado devolve Configurado=false, sem erro: a
// academia vê "pagamento indisponível" em vez de um erro técnico.
func (s *Service) MetodosDoSpuri(ctx context.Context) (MetodosSpuri, error) {
	prov, cred, err := s.loadCredentialAtiva(ctx, ContextoSpuri, "")
	if err != nil {
		if errors.Is(err, ErrProvedorNaoConfigurado) || errors.Is(err, ErrNotFound) {
			return MetodosSpuri{}, nil
		}
		return MetodosSpuri{}, err
	}
	out := MetodosSpuri{Configurado: true, Provedor: prov.ID()}
	for _, m := range prov.Metodos() {
		// O QR GPO não passa por ResolverMetodo (CreateGPOQRCode só exige que o
		// provedor o declare), por isso entra pelo que o provedor declara.
		if m == MetodoGPOQR {
			out.Metodos = append(out.Metodos, m)
			continue
		}
		if _, err := prov.ResolverMetodo(cred, m); err == nil {
			out.Metodos = append(out.Metodos, m)
		}
	}
	sort.Strings(out.Metodos)
	return out, nil
}

// EmitirCobrancaDeModulo emite a cobrança de um pedido de módulos no provedor
// ativo do Spuri. Nunca cria cobrança no contexto da academia.
func (s *Service) EmitirCobrancaDeModulo(ctx context.Context, in CobrancaModuloInput, actorID, actorType, ip string) (QRCodeResult, error) {
	if in.PedidoID == uuid.Nil || strings.TrimSpace(in.CodigoAcademia) == "" {
		return QRCodeResult{}, errors.New("pedido e instituição são obrigatórios")
	}
	metodo := strings.ToUpper(strings.TrimSpace(in.Metodo))
	if metodo != MetodoGPOQR && metodo != "REF" && metodo != "GPO" {
		return QRCodeResult{}, fmt.Errorf("%w: método inválido", ErrMetodoIndisponivel)
	}
	var reservas []string
	if k := strings.TrimSpace(in.ChaveReserva); k != "" {
		reservas = []string{k}
	}
	return s.gerarCobranca(ctx, gerarCobrancaInput{
		ContextoTipo:          ContextoSpuri,
		AcademiaPagadora:      in.CodigoAcademia,
		PedidoModuloID:        in.PedidoID.String(),
		ChavesReserva:         reservas,
		MetodoPagamento:       metodo,
		Amount:                in.Valor,
		Description:           in.Descricao,
		MerchantTransactionID: in.Merchant,
		Telefone:              in.Telefone,
	}, actorID, actorType, ip)
}

func estadoDeCobrancaDeModulo(row chargeRow) (CobrancaModuloEstado, error) {
	if row.Contexto != ContextoSpuri || row.Academia != "" {
		return CobrancaModuloEstado{}, fmt.Errorf("%w: cobrança não é de módulos", ErrNotFound)
	}
	st := CobrancaModuloEstado{ID: row.ID, Status: row.Status, Provedor: row.Provedor, ProviderChargeID: row.ProviderID, MerchantTransactionID: row.Merchant}
	st.Valor, _ = row.Payload["amount"].(float64)
	st.Metodo, _ = row.Payload["payment_method"].(string)
	if t, ok := row.Payload["qr_code_type"].(string); ok && t != "" {
		st.Metodo = MetodoGPOQR
	}
	st.AcademiaPagadora, _ = row.Payload["academia_pagadora"].(string)
	st.PedidoID, _ = row.Payload["modulo_pedido_id"].(string)
	st.PagamentoDivergente, _ = row.Payload["pagamento_divergente"].(bool)
	st.Response, _ = row.Payload["response"].(map[string]any)
	st.Referencia = utils.ReferenciaDoPayload(row.Payload)
	st.ReferenciaSituacao = utils.SituacaoDaReferencia(row.Payload, row.Status == EstadoCobrancaAguardandoPagamento)
	st.MensagemProvedor, _ = row.Payload["mensagem_provedor"].(string)
	st.PagamentoManual, st.MarcadoPor = pagamentoManualDoPayload(row.Payload)
	st.PagoEmDuplicidade, _ = row.Payload["pago_em_duplicidade"].(bool)
	if st.PedidoID == "" || st.AcademiaPagadora == "" {
		return CobrancaModuloEstado{}, fmt.Errorf("%w: cobrança não é de módulos", ErrNotFound)
	}
	return st, nil
}

// EstadoDaCobrancaDeModulo lê o estado gravado da cobrança, sem ir ao provedor.
func (s *Service) EstadoDaCobrancaDeModulo(ctx context.Context, id uuid.UUID) (CobrancaModuloEstado, error) {
	row, err := s.loadChargeByID(ctx, id)
	if err != nil {
		return CobrancaModuloEstado{}, err
	}
	return estadoDeCobrancaDeModulo(row)
}

func (s *Service) cobrancaDaAcademia(ctx context.Context, id uuid.UUID, academia string) (chargeRow, error) {
	row, err := s.loadChargeByID(ctx, id)
	if err != nil {
		return chargeRow{}, err
	}
	st, err := estadoDeCobrancaDeModulo(row)
	if err != nil {
		return chargeRow{}, err
	}
	if st.AcademiaPagadora != academia {
		return chargeRow{}, fmt.Errorf("%w: cobrança não encontrada", ErrNotFound)
	}
	return row, nil
}

// ConsultarCobrancaDeModulo pergunta ao provedor o estado atual da cobrança e
// o grava (o mesmo caminho do webhook e da reconciliação). A academia só vê a
// sua própria cobrança.
func (s *Service) ConsultarCobrancaDeModulo(ctx context.Context, id uuid.UUID, academia, actorID, actorType, ip string) (CobrancaModuloEstado, error) {
	row, err := s.cobrancaDaAcademia(ctx, id, academia)
	if err != nil {
		return CobrancaModuloEstado{}, err
	}
	// Paga é definitiva e cancelada nunca vira paga (conflito do núcleo). Já
	// uma cobrança expirada ou falhada continua sendo consultada: o dinheiro
	// pode entrar depois do prazo e o núcleo promove para Success.
	if !isSuccessfulChargeStatus(row.Status) && !strings.EqualFold(row.Status, "cancelada") {
		if _, err = s.consultCharge(ctx, row, actorID, actorType, ip); err != nil {
			return CobrancaModuloEstado{}, err
		}
	} else if ainda, _ := row.Payload["referencia_pode_ser_paga"].(bool); ainda && cobrancaPagaExternamente(row) {
		// Marcada paga à mão com a referência ainda aberta no provedor: confirma
		// se foi paga também lá (duplicidade). Nunca rebaixa a cobrança.
		if _, err = s.consultCharge(ctx, row, actorID, actorType, ip); err != nil {
			return CobrancaModuloEstado{}, err
		}
	}
	return s.EstadoDaCobrancaDeModulo(ctx, id)
}

// CancelarCobrancaDeModulo cancela a cobrança aberta de um pedido. Falha com
// ErrPagamentoExistente se já foi paga ou tem pagamento em andamento.
func (s *Service) CancelarCobrancaDeModulo(ctx context.Context, id uuid.UUID, academia, motivo, actorID, actorType, ip string) (CobrancaModuloEstado, error) {
	row, err := s.cobrancaDaAcademia(ctx, id, academia)
	if err != nil {
		return CobrancaModuloEstado{}, err
	}
	if _, err = s.cancelarCobranca(ctx, row, motivo, actorID, actorType, ip); err != nil {
		st, e := s.EstadoDaCobrancaDeModulo(ctx, id)
		if e != nil {
			return CobrancaModuloEstado{}, err
		}
		return st, err
	}
	return s.EstadoDaCobrancaDeModulo(ctx, id)
}

// CobrancaEhDeModulo diz se o identificador (id, id do provedor ou merchant)
// é uma cobrança de módulos e devolve o seu id. Não é erro não ser.
func (s *Service) CobrancaEhDeModulo(ctx context.Context, identificador string) (uuid.UUID, bool) {
	row, err := s.loadCharge(ctx, identificador)
	if err != nil {
		return uuid.Nil, false
	}
	if _, err = estadoDeCobrancaDeModulo(row); err != nil {
		return uuid.Nil, false
	}
	return row.ID, true
}

func comChavesExtras(chaves, extras []string) []string {
	if len(extras) == 0 {
		return chaves
	}
	seen := make(map[string]struct{}, len(chaves)+len(extras))
	out := make([]string, 0, len(chaves)+len(extras))
	for _, k := range append(append([]string{}, chaves...), extras...) {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func comMetadadosModulo(payload map[string]any, academia, pedido string) map[string]any {
	if academia != "" {
		payload["academia_pagadora"] = academia
	}
	if pedido != "" {
		payload["modulo_pedido_id"] = pedido
	}
	return payload
}

// MarcarCobrancaDeModuloPagaManualmente marca como paga, fora do sistema, a
// cobrança aberta de um pedido de módulos (Parte 11). Só o administrador FPP
// chega aqui (o handler exige o código por e-mail). Aceita cobrança pendente,
// expirada ou falhada; nunca uma cancelada ou já paga. O segundo resultado é
// true quando a cobrança já tinha sido marcada (repetição idempotente). Os
// efeitos (ativar o módulo) NÃO são aplicados aqui: seguem pelo gancho de
// pagamento confirmado, com origem manual.
func (s *Service) MarcarCobrancaDeModuloPagaManualmente(ctx context.Context, id uuid.UUID, d DadosPagamentoManual, actorID, actorType, ip string) (CobrancaModuloEstado, bool, error) {
	if err := d.Normalizar(time.Now()); err != nil {
		return CobrancaModuloEstado{}, false, err
	}
	if strings.TrimSpace(actorID) == "" {
		return CobrancaModuloEstado{}, false, errors.New("quem marca o pagamento é obrigatório")
	}
	row, err := s.loadChargeByID(ctx, id)
	if err != nil {
		return CobrancaModuloEstado{}, false, err
	}
	if _, err = estadoDeCobrancaDeModulo(row); err != nil {
		return CobrancaModuloEstado{}, false, err
	}
	res, err := s.marcarCobrancaPagaManualmente(ctx, row, d, true, actorID, actorType, ip)
	if err != nil {
		st, e := s.EstadoDaCobrancaDeModulo(ctx, id)
		if e != nil {
			return CobrancaModuloEstado{}, false, err
		}
		return st, false, err
	}
	st, err := s.EstadoDaCobrancaDeModulo(ctx, id)
	return st, res.JaRegistrado, err
}

// CobrancaManualModuloInput cria a cobrança de uma atribuição manual de módulo.
type CobrancaManualModuloInput struct {
	// ID, quando informado, torna a criação idempotente: repetir a chamada
	// devolve a cobrança já criada em vez de criar outra.
	ID             uuid.UUID
	CodigoAcademia string
	PedidoID       uuid.UUID
	Valor          float64
	Descricao      string
}

// RegistrarCobrancaManualDeModulo cria, de uma só vez, a cobrança de módulos de
// uma atribuição manual já paga: sem provedor (nada é emitido), com a marca de
// pagamento manual. Não aplica os efeitos (o módulo é ativado pelo gancho).
func (s *Service) RegistrarCobrancaManualDeModulo(ctx context.Context, in CobrancaManualModuloInput, d DadosPagamentoManual, actorID, actorType, ip string) (CobrancaModuloEstado, error) {
	if in.PedidoID == uuid.Nil || strings.TrimSpace(in.CodigoAcademia) == "" || in.Valor <= 0 {
		return CobrancaModuloEstado{}, errors.New("pedido, instituição e valor são obrigatórios")
	}
	if strings.TrimSpace(actorID) == "" {
		return CobrancaModuloEstado{}, errors.New("quem marca o pagamento é obrigatório")
	}
	if err := d.Normalizar(time.Now()); err != nil {
		return CobrancaModuloEstado{}, err
	}
	if err := d.ConferirValor(in.Valor); err != nil {
		return CobrancaModuloEstado{}, err
	}
	id := in.ID
	if id == uuid.Nil {
		id = uuid.New()
	} else if existente, err := s.loadChargeByID(ctx, id); err == nil {
		st, e := estadoDeCobrancaDeModulo(existente)
		return st, e
	}
	request := ChargeRequest{
		ContextoTipo:          ContextoSpuri,
		AcademiaPagadora:      in.CodigoAcademia,
		PedidoModuloID:        in.PedidoID.String(),
		Amount:                in.Valor,
		Currency:              "AOA",
		Description:           in.Descricao,
		MerchantTransactionID: merchantExterno(id),
		PaymentMethod:         MetodoPagamentoExterno,
	}
	payload := comProvedor(chargePayload(id, request, "", "Success", nil), ProvedorExterno)
	payload["status_anterior"] = EstadoPendente
	marcarPagamentoManual(payload, d, actorID, time.Now())
	if err := s.record(ctx, id, aggregates.CobrancaPagamentoExternoRegistrado, payload, actorID, actorType, ip); err != nil {
		return CobrancaModuloEstado{}, err
	}
	return s.EstadoDaCobrancaDeModulo(ctx, id)
}

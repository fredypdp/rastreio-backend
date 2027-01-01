package finance

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNormalizarPagamentoManual(t *testing.T) {
	agora := time.Date(2026, 12, 5, 23, 30, 0, 0, time.UTC) // 00:30 de 6/12 em Luanda
	casos := []struct {
		nome string
		in   DadosPagamentoManual
		err  error
	}{
		{"motivo obrigatório", DadosPagamentoManual{}, ErrMotivoPagamentoManual},
		{"motivo só com espaços", DadosPagamentoManual{Motivo: "   "}, ErrMotivoPagamentoManual},
		{"motivo longo", DadosPagamentoManual{Motivo: strings.Repeat("a", 301)}, ErrMotivoPagamentoManual},
		{"motivo no limite", DadosPagamentoManual{Motivo: strings.Repeat("a", 300)}, nil},
		{"forma inválida", DadosPagamentoManual{Motivo: "x", FormaPagamento: "cheque"}, ErrFormaPagamentoInvalida},
		{"forma válida em maiúsculas", DadosPagamentoManual{Motivo: "x", FormaPagamento: "Transferencia"}, nil},
		{"data com formato errado", DadosPagamentoManual{Motivo: "x", DataPagamento: "05/12/2026"}, ErrDataPagamentoInvalida},
		{"data futura (fuso de Luanda)", DadosPagamentoManual{Motivo: "x", DataPagamento: "2026-12-07"}, ErrDataPagamentoFutura},
		{"hoje em Luanda é permitido", DadosPagamentoManual{Motivo: "x", DataPagamento: "2026-12-06"}, nil},
		{"data antiga demais", DadosPagamentoManual{Motivo: "x", DataPagamento: "2024-01-01"}, ErrDataPagamentoAntiga},
	}
	for _, c := range casos {
		d := c.in
		err := d.Normalizar(agora)
		if !errors.Is(err, c.err) {
			t.Errorf("%s: erro = %v, queria %v", c.nome, err, c.err)
		}
	}
	vazia := DadosPagamentoManual{Motivo: "x"}
	if err := vazia.Normalizar(agora); err != nil || vazia.DataPagamento != "2026-12-06" {
		t.Fatalf("data vazia deve virar hoje em Luanda: %q (%v)", vazia.DataPagamento, err)
	}
	valor := 1500.0
	d := DadosPagamentoManual{Valor: &valor}
	if err := d.ConferirValor(1500); err != nil {
		t.Fatalf("valor igual deve passar: %v", err)
	}
	if err := d.ConferirValor(1000); !errors.Is(err, ErrValorPagamentoManual) {
		t.Fatalf("valor diferente deve falhar: %v", err)
	}
}

// A marcação grava motivo, forma, data e o ator real; valor diferente do
// cobrado é recusado sem gravar nada.
func TestIntegrationPagamentoManualGravaAuditoriaERecusaValorDiferente(t *testing.T) {
	f := newExtFixture(t, true)
	ctx := context.Background()
	id := f.abrirCobranca(t)

	errado := 1.0
	_, err := f.service.RegistrarPagamentoExternoCobranca(ctx, f.academia, id.String(),
		PagamentoExternoInput{Motivo: "Pago no balcão", Valor: &errado}, uuid.NewString(), "academia", "127.0.0.1")
	if !errors.Is(err, ErrValorPagamentoManual) {
		t.Fatalf("valor errado: erro = %v", err)
	}
	if n := ledgerCount(t, f.client, id, "CobrancaPagamentoExternoRegistrado"); n != 0 {
		t.Fatalf("valor recusado não pode gravar evento, gravou %d", n)
	}
	if _, err = f.service.RegistrarPagamentoExternoCobranca(ctx, f.academia, id.String(), PagamentoExternoInput{}, uuid.NewString(), "academia", "127.0.0.1"); !errors.Is(err, ErrMotivoPagamentoManual) {
		t.Fatalf("sem motivo: erro = %v", err)
	}

	certo := 1000.0
	secretario := uuid.NewString()
	out, err := f.service.RegistrarPagamentoExternoCobranca(ctx, f.academia, id.String(), PagamentoExternoInput{
		Motivo: "Pago em numerário", FormaPagamento: "dinheiro", ReferenciaExterna: "REC-9", DataPagamento: "2026-01-10", Valor: &certo,
		AtorReal: AtorManual{ID: secretario, Tipo: "secretario"},
	}, uuid.NewString(), "academia", "127.0.0.1")
	if err != nil || out.Status != "Success" {
		t.Fatalf("marcação falhou: %+v %v", out, err)
	}
	p := f.cobranca(t, id)
	if p["pagamento_manual_motivo"] != "Pago em numerário" || p["pagamento_manual_forma"] != "dinheiro" || p["pagamento_manual_data"] != "2026-01-10" ||
		p["origem_pagamento"] != "manual" || p["pagamento_manual_ator_id"] != secretario || p["pagamento_manual_ator_tipo"] != "secretario" {
		t.Fatalf("auditoria incompleta no payload: %v", p)
	}
	if f.estado(t) != EstadoPago {
		t.Fatalf("a mensalidade devia ficar paga, está %q", f.estado(t))
	}
}

// Se o provedor não sabe fechar a referência, um pagamento posterior no provedor
// deixa a cobrança sinalizada "pago em duplicidade" — uma só vez, sem rebaixar
// o status nem gravar outro pagamento.
func TestIntegrationPagamentoManualDepoisPagoNoProvedorFicaEmDuplicidade(t *testing.T) {
	f := newExtFixture(t, true)
	ctx := context.Background()
	id := f.abrirCobranca(t)
	if _, err := f.service.RegistrarPagamentoExternoCobranca(ctx, f.academia, id.String(), PagamentoExternoInput{Motivo: "Pago no balcão"}, uuid.NewString(), "academia", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	p := f.cobranca(t, id)
	if p["referencia_pode_ser_paga"] != true {
		t.Fatalf("provedor sem fecho: devia marcar referencia_pode_ser_paga: %v", p)
	}
	// O provedor ainda diz Pending: nada acontece.
	row, _ := f.service.loadCharge(ctx, id.String())
	if _, err := f.service.consultCharge(ctx, row, uuid.NewString(), "academia", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if dup, _ := f.cobranca(t, id)["pago_em_duplicidade"].(bool); dup {
		t.Fatal("sem pagamento no provedor não há duplicidade")
	}
	// Agora o provedor confirma.
	f.transport.status = "Success"
	row, _ = f.service.loadCharge(ctx, id.String())
	for i := 0; i < 2; i++ { // a segunda consulta não repete
		if _, err := f.service.consultCharge(ctx, row, uuid.NewString(), "academia", "127.0.0.1"); err != nil {
			t.Fatal(err)
		}
		row, _ = f.service.loadCharge(ctx, id.String())
	}
	p = f.cobranca(t, id)
	if p["pago_em_duplicidade"] != true || p["duplicidade_motivo"] != "pago_fora_e_no_provedor" || row.Status != "Success" {
		t.Fatalf("devia ficar em duplicidade e continuar Success: %v (status %s)", p, row.Status)
	}
	if n := ledgerCount(t, f.client, id, "CobrancaConsultada"); n < 1 {
		t.Fatalf("esperava o evento de consulta que sinaliza a duplicidade")
	}
	if n := ledgerCount(t, f.client, id, "CobrancaPagamentoExternoRegistrado"); n != 1 {
		t.Fatalf("o pagamento manual deve continuar a ser um só evento, há %d", n)
	}
}

// Lançamento de serviço extra sem cobrança: cria a cobrança já paga, confirma o
// lançamento e é idempotente; valor errado, mês anulado e ator errado falham.
func TestIntegrationPagamentoManualServicoExtraSemCobranca(t *testing.T) {
	client := integrationClient(t)
	svc := NewService(client)
	ctx := context.Background()
	academia := mensalidadeCodigo()
	sid := uuid.NewString()
	in := PagamentoExternoServicoExtraInput{SolicitacaoID: sid, TipoLancamento: "mensalidade", Ano: 2026, Mes: 3,
		DadosPagamentoManual: DadosPagamentoManual{Motivo: "Pago na secretaria", FormaPagamento: "deposito"}}

	if _, err := svc.RegistrarPagamentoExternoServicoExtra(ctx, in, academia, "EST-1", 5000, uuid.NewString(), "estudante", "127.0.0.1"); err == nil {
		t.Fatal("só a academia pode marcar")
	}
	errado := 10.0
	mau := in
	mau.Valor = &errado
	if _, err := svc.RegistrarPagamentoExternoServicoExtra(ctx, mau, academia, "EST-1", 5000, uuid.NewString(), "academia", "127.0.0.1"); !errors.Is(err, ErrValorPagamentoManual) {
		t.Fatalf("valor errado: %v", err)
	}
	if _, err := svc.RegistrarPagamentoExternoServicoExtra(ctx, in, academia, "EST-1", 0, uuid.NewString(), "academia", "127.0.0.1"); err == nil {
		t.Fatal("sem preço não há o que marcar")
	}
	out, err := svc.RegistrarPagamentoExternoServicoExtra(ctx, in, academia, "EST-1", 5000, uuid.NewString(), "academia", "127.0.0.1")
	if err != nil || out.Status != "Success" || out.Valor != 5000 {
		t.Fatalf("marcação falhou: %+v %v", out, err)
	}
	estado, err := svc.estadoObrigacaoServicoExtra(ctx, sid, "mensalidade", 2026, 3)
	if err != nil || estado != EstadoPago {
		t.Fatalf("lançamento devia ficar pago: %q %v", estado, err)
	}
	row, err := svc.loadCharge(ctx, out.ID.String())
	if err != nil || row.Provedor != ProvedorExterno || row.Payload["pagamento_manual_motivo"] != "Pago na secretaria" || row.Payload["codigo_inscricao_servico"] != sid {
		t.Fatalf("cobrança incompleta: %+v %v", row.Payload, err)
	}
	if _, err = svc.RegistrarPagamentoExternoServicoExtra(ctx, in, academia, "EST-1", 5000, uuid.NewString(), "academia", "127.0.0.1"); !errors.Is(err, ErrPagamentoExistente) {
		t.Fatalf("repetir depois de pago: %v", err)
	}
	var n int
	if err = client.DB().QueryRow(`SELECT count(*) FROM financeiro_cobrancas WHERE payload->>'codigo_inscricao_servico'=$1`, sid).Scan(&n); err != nil || n != 1 {
		t.Fatalf("devia existir uma só cobrança: %d %v", n, err)
	}
}

package modulos_test

import (
	"context"
	"errors"
	. "spuri/internal/modulos"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/handlers/finance"
)

// Pagamento manual (Parte 11): PostgreSQL e finance.Service reais, provedor
// (AppyPay) simulado no transporte HTTP.

func auditoriaFPP(admin uuid.UUID) db.AuditContext {
	return db.AuditContext{UserID: admin.String(), UserType: "admin", IP: "127.0.0.1"}
}

func dadosManuais(motivo string) finance.DadosPagamentoManual {
	return finance.DadosPagamentoManual{Motivo: motivo, FormaPagamento: "transferencia", ReferenciaExterna: "TRF-1"}
}

// solicitar prepara e grava uma solicitação (o código por e-mail é do handler).
func solicitarCobranca(t *testing.T, s *Servico, fin *finance.Service, admin, pedido uuid.UUID, d finance.DadosPagamentoManual) *SolicitacaoManual {
	t.Helper()
	pv, err := s.PrepararMarcacaoDeCobranca(context.Background(), fin, pedido, d)
	if err != nil {
		t.Fatalf("preparar marcação: %v", err)
	}
	sol, err := s.RegistrarSolicitacaoManual(context.Background(), auditoriaFPP(admin), admin, uuid.New(), pv)
	if err != nil {
		t.Fatal(err)
	}
	return sol
}

func periodosManuais(t *testing.T, s *Servico, codigo, modulo string) []Periodo {
	t.Helper()
	ps, err := s.PeriodosDaAcademia(context.Background(), codigo)
	if err != nil {
		t.Fatal(err)
	}
	var out []Periodo
	for _, p := range ps {
		if p.Modulo == modulo && p.Origem == OrigemManual && p.CanceladoEm == nil {
			out = append(out, p)
		}
	}
	return out
}

func TestPagamentoManualMarcaCobrancaDoPedidoEAtivaComOrigemManualUmaSoVez(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	admin := uuid.New()
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	// Recusas antes de gravar qualquer coisa.
	if _, err = s.PrepararMarcacaoDeCobranca(ctx, fin, v.ID, finance.DadosPagamentoManual{}); !errors.Is(err, finance.ErrMotivoPagamentoManual) {
		t.Fatalf("sem motivo: %v", err)
	}
	errado := 1.0
	if _, err = s.PrepararMarcacaoDeCobranca(ctx, fin, v.ID, finance.DadosPagamentoManual{Motivo: "x", Valor: &errado}); !errors.Is(err, finance.ErrValorPagamentoManual) {
		t.Fatalf("valor errado: %v", err)
	}
	if _, err = s.PrepararMarcacaoDeCobranca(ctx, fin, uuid.New(), dadosManuais("x")); !errors.Is(err, ErrPedidoNaoEncontrado) {
		t.Fatalf("pedido inexistente: %v", err)
	}

	sol := solicitarCobranca(t, s, fin, admin, v.ID, dadosManuais("Transferência confirmada pelo banco"))
	// Nada mudou até confirmar.
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); ativo {
		t.Fatal("o módulo ativou antes da confirmação")
	}
	// Outro administrador não confirma a solicitação alheia.
	if _, err = s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(uuid.New()), uuid.New(), sol.ID, "127.0.0.1"); !errors.Is(err, ErrSolicitacaoManualNaoEncontrada) {
		t.Fatalf("solicitação alheia: %v", err)
	}
	res, err := s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol.ID, "127.0.0.1")
	if err != nil || res.JaConfirmada || res.Pedido.Estado != EstadoPedidoPago {
		t.Fatalf("confirmar: %+v %v", res, err)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); !ativo {
		t.Fatal("o módulo devia estar ativo")
	}
	ps := periodosManuais(t, s, cod, GestaoAcademica)
	if len(ps) != 1 || periodosPagos(t, s, cod, GestaoAcademica) != 0 {
		t.Fatalf("devia haver 1 período de origem manual e nenhum de plataforma: %+v", ps)
	}
	// A cobrança carrega a marcação e o autor do efeito é o administrador.
	st, _ := fin.EstadoDaCobrancaDeModulo(ctx, v.Pagamento.CobrancaID)
	if !st.PagamentoManual || st.MarcadoPor != admin.String() || !st.Paga() {
		t.Fatalf("estado da cobrança: %+v", st)
	}
	var autor string
	if err = c.DB().QueryRow(`SELECT metadata->>'user_id' FROM spuri_ledger WHERE aggregate_id=$1 AND event_type='ModuloPeriodoAtivado'`, ps[0].ID).Scan(&autor); err != nil || autor != admin.String() {
		t.Fatalf("autor do período = %q (%v), queria %s", autor, err, admin)
	}
	// Repetir a confirmação não soma o prazo nem cria outro período.
	again, err := s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol.ID, "127.0.0.1")
	if err != nil || !again.JaConfirmada {
		t.Fatalf("repetição: %+v %v", again, err)
	}
	if out, e := s.ConfirmarPagamentoManualConcluido(ctx, fin, admin, sol.ID); e != nil || out == nil || !out.JaConfirmada {
		t.Fatalf("concluído: %+v %v", out, e)
	}
	if n := len(periodosManuais(t, s, cod, GestaoAcademica)); n != 1 {
		t.Fatalf("a repetição criou período: %d", n)
	}
	// O pedido já pago não se marca de novo.
	if _, err = s.PrepararMarcacaoDeCobranca(ctx, fin, v.ID, dadosManuais("x")); !errors.Is(err, ErrPedidoNaoMarcavel) {
		t.Fatalf("pedido pago: %v", err)
	}
	// O provedor confirma DEPOIS: duplicidade sinalizada, sem segundo período.
	prov.definir("Success")
	if _, err = fin.ConsultarCobrancaDeModulo(ctx, v.Pagamento.CobrancaID, cod, "x", "academia", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListarPedidosParaFPP(ctx, fin, cod, 10)
	if err != nil || len(lista) != 1 || !lista[0].PagamentoManual || !lista[0].PagoEmDuplicidade || lista[0].MarcavelManualmente {
		t.Fatalf("lista do FPP: %+v %v", lista, err)
	}
	if n := len(periodosManuais(t, s, cod, GestaoAcademica)); n != 1 {
		t.Fatalf("a duplicidade criou período: %d", n)
	}
}

func TestPagamentoManualAceitaCobrancaExpiradaERecusaCancelada(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	admin := uuid.New()
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	prov.definir("Expired")
	if _, err = fin.ConsultarCobrancaDeModulo(ctx, v.Pagamento.CobrancaID, cod, "x", "academia", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	// Expirada e pedido encerrado pela academia: o FPP ainda pode marcar (ela pagou por fora).
	if _, err = s.ObterPedido(ctx, fin, cod, v.ID, true, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	sol := solicitarCobranca(t, s, fin, admin, v.ID, dadosManuais("Pagou no balcão depois de expirar"))
	prov.definir("Pending")
	if res, e := s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol.ID, "127.0.0.1"); e != nil || res.Pedido.Estado != EstadoPedidoPago {
		t.Fatalf("expirada: %+v %v", res, e)
	}
	if n := len(periodosManuais(t, s, cod, GestaoAcademica)); n != 1 {
		t.Fatalf("períodos manuais = %d", n)
	}

	// Cancelada nunca se marca.
	id2, cod2 := novaAcademia(t, c, "ativo")
	v2, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id2, cod2, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CancelarPedido(ctx, fin, id2, cod2, v2.ID, "x", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.PrepararMarcacaoDeCobranca(ctx, fin, v2.ID, dadosManuais("x")); !errors.Is(err, ErrPedidoNaoMarcavel) {
		t.Fatalf("pedido cancelado: %v", err)
	}
}

func TestPagamentoManualDoExcedenteSomaOLimiteUmaVez(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	admin := uuid.New()
	pr, _ := s.PrecosVigentes(ctx)
	cg, _ := CotarPlano(GestaoAcademica, PlanoAnual, 500, pr)
	cf, _ := CotarPlano(Financas, PlanoAnual, 500, pr)
	_, _ = s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoAnual, uuid.NewString(), cg))
	_, _ = s.Ativar(ctx, entrada(cod, Financas, PlanoAnual, uuid.NewString(), cf))
	v, _, err := s.CriarExcedente(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 100, Metodo: "REF", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	sol := solicitarCobranca(t, s, fin, admin, v.ID, dadosManuais("Excedente pago por transferência"))
	for i := 0; i < 2; i++ {
		if _, err = s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol.ID, "127.0.0.1"); err != nil {
			t.Fatalf("tentativa %d: %v", i, err)
		}
	}
	g, _ := s.Estado(ctx, cod, GestaoAcademica)
	f, _ := s.Estado(ctx, cod, Financas)
	if g.Limite != 600 || f.Limite != 600 {
		t.Fatalf("o excedente devia somar 100 uma só vez: gestão=%d finanças=%d", g.Limite, f.Limite)
	}
}

func TestAtribuicaoManualCriaPedidoCobrancaPagaEAtivaUmaSoVez(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	admin := uuid.New()
	in := EntradaAtribuicao{CodigoAcademia: cod, Modulo: GestaoAcademica, Plano: PlanoAnual, Limite: 500}

	if _, err := s.PrepararAtribuicao(ctx, EntradaAtribuicao{CodigoAcademia: "NAOEXISTE", Modulo: GestaoAcademica, Plano: PlanoAnual, Limite: 500}, dadosManuais("x")); !errors.Is(err, ErrAcademiaNaoEncontrada) {
		t.Fatalf("academia inexistente: %v", err)
	}
	_, codPendente := novaAcademia(t, c, "inativo")
	if _, err := s.PrepararAtribuicao(ctx, EntradaAtribuicao{CodigoAcademia: codPendente, Modulo: GestaoAcademica, Plano: PlanoAnual, Limite: 500}, dadosManuais("x")); !errors.Is(err, ErrAcademiaNaoAprovada) {
		t.Fatalf("academia não aprovada: %v", err)
	}
	if _, err := s.PrepararAtribuicao(ctx, in, finance.DadosPagamentoManual{}); !errors.Is(err, finance.ErrMotivoPagamentoManual) {
		t.Fatalf("sem motivo: %v", err)
	}
	if _, err := s.PrepararAtribuicao(ctx, EntradaAtribuicao{CodigoAcademia: cod, Modulo: "inexistente", Plano: PlanoAnual}, dadosManuais("x")); !errors.Is(err, ErrModuloDesconhecido) {
		t.Fatalf("módulo desconhecido: %v", err)
	}
	pv, err := s.PrepararAtribuicao(ctx, in, dadosManuais("Contrato assinado e pago em numerário"))
	if err != nil || pv.Valor != 360000 {
		t.Fatalf("prévia: %+v %v", pv, err)
	}
	sol, err := s.RegistrarSolicitacaoManual(ctx, auditoriaFPP(admin), admin, uuid.New(), pv)
	if err != nil {
		t.Fatal(err)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); ativo {
		t.Fatal("o módulo ativou antes do código")
	}
	res, err := s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol.ID, "127.0.0.1")
	if err != nil || res.Pedido.Estado != EstadoPedidoPago || res.Pedido.Metodo != MetodoManual || res.Pedido.Valor != 360000 {
		t.Fatalf("confirmar: %+v %v", res, err)
	}
	ps := periodosManuais(t, s, cod, GestaoAcademica)
	if len(ps) != 1 || ps[0].LimiteContratado != 500 || ps[0].Valor != 360000 || ps[0].CobrancaID == nil {
		t.Fatalf("período: %+v", ps)
	}
	// A cobrança existe no contexto Spuri, já paga, sem provedor.
	var contexto, provedor, status string
	if err = c.DB().QueryRow(`SELECT contexto_tipo, provedor, payload->>'status' FROM financeiro_cobrancas WHERE id=$1`, *ps[0].CobrancaID).Scan(&contexto, &provedor, &status); err != nil ||
		contexto != finance.ContextoSpuri || provedor != finance.ProvedorExterno || status != "Success" {
		t.Fatalf("cobrança manual: %q %q %q %v", contexto, provedor, status, err)
	}
	// Idempotente: repetir não cria pedido, cobrança nem período.
	if _, err = s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol.ID, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	var pedidos, cobrancas int
	_ = c.DB().QueryRow(`SELECT count(*) FROM modulos_pedidos WHERE codigo_academia=$1`, cod).Scan(&pedidos)
	_ = c.DB().QueryRow(`SELECT count(*) FROM financeiro_cobrancas WHERE payload->>'academia_pagadora'=$1`, cod).Scan(&cobrancas)
	if pedidos != 1 || cobrancas != 1 || len(periodosManuais(t, s, cod, GestaoAcademica)) != 1 {
		t.Fatalf("a repetição duplicou algo: pedidos=%d cobrancas=%d", pedidos, cobrancas)
	}
	// Com período pago em curso: data de início é recusada; renovar soma ao fim.
	comData := in
	comData.DataInicio = time.Now().In(LuandaTZ).Format("2006-01-02")
	if _, err = s.PrepararAtribuicao(ctx, comData, dadosManuais("x")); !errors.Is(err, ErrPeriodoPagoEmCurso) {
		t.Fatalf("início com período em curso: %v", err)
	}
	pv2, err := s.PrepararAtribuicao(ctx, in, dadosManuais("Renovação paga por fora"))
	if err != nil {
		t.Fatal(err)
	}
	sol2, _ := s.RegistrarSolicitacaoManual(ctx, auditoriaFPP(admin), admin, uuid.New(), pv2)
	if _, err = s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol2.ID, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	ps = periodosManuais(t, s, cod, GestaoAcademica)
	if len(ps) != 2 {
		t.Fatalf("esperava 2 períodos: %+v", ps)
	}
	primeiro, segundo := ps[0], ps[1]
	if segundo.Inicio.Before(primeiro.Inicio) {
		primeiro, segundo = segundo, primeiro
	}
	if !segundo.Inicio.Equal(primeiro.Fim) {
		t.Fatalf("a renovação devia começar no fim do período atual: %v != %v", segundo.Inicio, primeiro.Fim)
	}
}

func TestAtribuicaoManualComDataDeInicioEBloqueios(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	admin := uuid.New()
	hoje := time.Now().In(LuandaTZ)
	base := EntradaAtribuicao{CodigoAcademia: cod, Modulo: GestaoAcademica, Plano: PlanoAnual, Limite: 500}

	for nome, data := range map[string]string{
		"futura":       hoje.AddDate(0, 0, 1).Format("2006-01-02"),
		"muito antiga": hoje.AddDate(0, 0, -31).Format("2006-01-02"),
		"formato":      "05/12/2026",
	} {
		in := base
		in.DataInicio = data
		if _, err := s.PrepararAtribuicao(ctx, in, dadosManuais("x")); !errors.Is(err, ErrInicioManualInvalido) {
			t.Fatalf("data %s: %v", nome, err)
		}
	}
	mod, _ := BuscarModulo(GestaoAcademica)
	plano, _ := mod.BuscarPlano(PlanoAnual)
	diasAnual := plano.Dias
	in := base
	in.DataInicio = hoje.AddDate(0, 0, -5).Format("2006-01-02")
	pv, err := s.PrepararAtribuicao(ctx, in, dadosManuais("Pagou há cinco dias"))
	if err != nil || pv.Inicio == nil || *pv.Inicio != in.DataInicio {
		t.Fatalf("prévia: %+v %v", pv, err)
	}
	sol, _ := s.RegistrarSolicitacaoManual(ctx, auditoriaFPP(admin), admin, uuid.New(), pv)
	if _, err = s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol.ID, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	ps := periodosManuais(t, s, cod, GestaoAcademica)
	esperado, _ := time.ParseInLocation("2006-01-02", in.DataInicio, LuandaTZ)
	if len(ps) != 1 || !ps[0].Inicio.Equal(esperado) || !ps[0].Fim.Equal(esperado.Add(time.Duration(diasAnual)*24*time.Hour)) {
		t.Fatalf("início combinado não respeitado: %+v (queria %v)", ps, esperado)
	}

	// Pedido aberto do módulo bloqueia a atribuição (marque essa cobrança).
	id2, cod2 := novaAcademia(t, c, "ativo")
	if _, _, err = s.CriarContratacao(ctx, fin, pedidoGestao(id2, cod2, PlanoAnual, 500, "REF")); err != nil {
		t.Fatal(err)
	}
	if _, err = s.PrepararAtribuicao(ctx, EntradaAtribuicao{CodigoAcademia: cod2, Modulo: GestaoAcademica, Plano: PlanoAnual, Limite: 500}, dadosManuais("x")); !errors.Is(err, ErrPedidoAbertoDoModulo) {
		t.Fatalf("pedido aberto: %v", err)
	}
	_ = id
}

func TestSolicitacaoManualExpiradaNaoExecuta(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	admin := uuid.New()
	pv, err := s.PrepararAtribuicao(ctx, EntradaAtribuicao{CodigoAcademia: cod, Modulo: GestaoAcademica, Plano: PlanoAnual, Limite: 500}, dadosManuais("x"))
	if err != nil {
		t.Fatal(err)
	}
	sol, _ := s.RegistrarSolicitacaoManual(ctx, auditoriaFPP(admin), admin, uuid.New(), pv)
	if _, err = c.DB().Exec(`UPDATE modulos_pagamentos_manuais SET expira_em = CURRENT_TIMESTAMP - interval '1 minute' WHERE id=$1`, sol.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ConfirmarPagamentoManual(ctx, fin, auditoriaFPP(admin), admin, sol.ID, "127.0.0.1"); !errors.Is(err, ErrSolicitacaoManualExpirada) {
		t.Fatalf("expirada: %v", err)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); ativo {
		t.Fatal("solicitação expirada não pode ativar")
	}
	// Uma solicitação nova do mesmo administrador substitui a pendente.
	pv2, _ := s.PrepararAtribuicao(ctx, EntradaAtribuicao{CodigoAcademia: cod, Modulo: GestaoAcademica, Plano: PlanoAnual, Limite: 500}, dadosManuais("x"))
	novo, _ := s.RegistrarSolicitacaoManual(ctx, auditoriaFPP(admin), admin, uuid.New(), pv2)
	var n int
	_ = c.DB().QueryRow(`SELECT count(*) FROM modulos_pagamentos_manuais WHERE admin_id=$1 AND concluida_em IS NULL`, admin).Scan(&n)
	if n != 1 || novo.ID == sol.ID {
		t.Fatalf("devia ficar só a solicitação nova pendente: %d", n)
	}
}

// Se a execução da atribuição for interrompida a meio e repetida (a
// solicitação ainda não estava concluída), nada se duplica: um só pedido, uma só
// cobrança, um só período.
func TestAtribuicaoManualRetomadaAposInterrupcaoNaoDuplica(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	admin := uuid.New()
	pv, err := s.PrepararAtribuicao(ctx, EntradaAtribuicao{CodigoAcademia: cod, Modulo: GestaoAcademica, Plano: PlanoAnual, Limite: 500}, dadosManuais("Pago por fora"))
	if err != nil {
		t.Fatal(err)
	}
	sol, err := s.RegistrarSolicitacaoManual(ctx, auditoriaFPP(admin), admin, uuid.New(), pv)
	if err != nil {
		t.Fatal(err)
	}
	var lida SolicitacaoManual
	if err = s.DBX().GetContext(ctx, &lida, `SELECT `+ColunasSolicitacaoManual+` FROM modulos_pagamentos_manuais WHERE id = $1`, sol.ID); err != nil {
		t.Fatal(err)
	}
	d := dadosManuais("Pago por fora")
	if err = d.Normalizar(time.Now()); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // a segunda volta simula a retomada depois de uma interrupção
		if _, negocio, e := s.ExecutarAtribuicao(ctx, fin, auditoriaFPP(admin), lida, d, admin, "127.0.0.1"); e != nil || negocio != nil {
			t.Fatalf("volta %d: %v %v", i, negocio, e)
		}
	}
	var pedidos, cobrancas int
	_ = c.DB().QueryRow(`SELECT count(*) FROM modulos_pedidos WHERE codigo_academia=$1`, cod).Scan(&pedidos)
	_ = c.DB().QueryRow(`SELECT count(*) FROM financeiro_cobrancas WHERE payload->>'academia_pagadora'=$1`, cod).Scan(&cobrancas)
	if pedidos != 1 || cobrancas != 1 || len(periodosManuais(t, s, cod, GestaoAcademica)) != 1 {
		t.Fatalf("a retomada duplicou algo: pedidos=%d cobrancas=%d periodos=%d", pedidos, cobrancas, len(periodosManuais(t, s, cod, GestaoAcademica)))
	}
}

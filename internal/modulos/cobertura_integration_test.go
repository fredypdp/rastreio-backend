package modulos_test

import (
	"context"
	"errors"
	. "spuri/internal/modulos"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/handlers/finance"
)

// ativarGestao dá à academia um período pago de Gestão Acadêmica.
func ativarGestao(t *testing.T, s *Servico, codigo, plano string, limite int) *ResultadoAtivacao {
	t.Helper()
	return ativarPago(t, s, codigo, GestaoAcademica, plano, limite)
}

// ativarPago cria um período pago direto, sem passar pela regra da contratação
// (serve também para reproduzir dados anteriores à Parte 41).
func ativarPago(t *testing.T, s *Servico, codigo, modulo, plano string, limite int) *ResultadoAtivacao {
	t.Helper()
	ctx := context.Background()
	pr, err := s.PrecosParaCotar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cot, err := CotarPlano(modulo, plano, limite, pr)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Ativar(ctx, entrada(codigo, modulo, plano, uuid.NewString(), cot))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func contratar(id uuid.UUID, codigo, modulo, plano string, limite int) EntradaContratacao {
	return EntradaContratacao{AcademiaID: id, CodigoAcademia: codigo, Modulo: modulo, Plano: plano, Limite: limite, Metodo: "REF", IP: "127.0.0.1"}
}

func pagarPedido(t *testing.T, s *Servico, fin *finance.Service, prov *provedorSimulado, codigo string, id uuid.UUID) *PedidoView {
	t.Helper()
	prov.definir("Success")
	v, err := s.ObterPedido(context.Background(), fin, codigo, id, true, "127.0.0.1")
	prov.definir("Pending")
	if err != nil || v.Estado != EstadoPedidoPago {
		t.Fatalf("pagamento do pedido: %+v %v", v, err)
	}
	return v
}

func limitesDe(t *testing.T, s *Servico, codigo, modulo string) []int {
	t.Helper()
	ps, err := s.PeriodosPagos(context.Background(), codigo)
	if err != nil {
		t.Fatal(err)
	}
	out := []int{}
	// A cobertura no fim do período: conta os acréscimos com data de início.
	for _, p := range DoModulo(ps, modulo) {
		out = append(out, p.LimiteEm(p.Fim.Add(-time.Second)))
	}
	return out
}

// Parte 39: sem Gestão Acadêmica PAGA em curso não se contrata, cota nem atribui
// outro módulo; a demonstração e o pedido por pagar não contam.
func TestParte39NenhumModuloSemGestaoAcademica(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	recusa := func(caso string) {
		t.Helper()
		for _, m := range []string{Financas, Facturacao, Servicos} {
			if _, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, m, PlanoMensal, 0)); !errors.Is(err, ErrGestaoObrigatoria) {
				t.Fatalf("%s, contratar %s: %v", caso, m, err)
			}
			if _, err := s.CotarContratacao(ctx, cod, m, PlanoMensal, 0, nil); !errors.Is(err, ErrGestaoObrigatoria) {
				t.Fatalf("%s, cotar %s: %v", caso, m, err)
			}
			if _, err := s.PrepararAtribuicao(ctx, EntradaAtribuicao{CodigoAcademia: cod, Modulo: m, Plano: PlanoMensal},
				finance.DadosPagamentoManual{FormaPagamento: "transferencia", Motivo: "teste"}); !errors.Is(err, ErrGestaoObrigatoria) {
				t.Fatalf("%s, atribuir %s: %v", caso, m, err)
			}
		}
	}
	recusa("sem nada")
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	recusa("só demonstração")
	if _, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, GestaoAcademica, PlanoMensal, 300)); err != nil {
		t.Fatal(err)
	}
	recusa("Gestão pedida e não paga")
	r := ativarGestao(t, s, cod, PlanoMensal, 300)
	if _, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, Financas, PlanoMensal, 0)); err != nil {
		t.Fatalf("com a Gestão paga: %v", err)
	}
	if err := s.CancelarPeriodo(ctx, r.Periodo.ID, uuid.New(), "teste", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, Servicos, PlanoMensal, 0)); !errors.Is(err, ErrGestaoObrigatoria) {
		t.Fatalf("Gestão cancelada: %v", err)
	}
}

// Parte 39, regra 5 e "depois de a Gestão terminar": o pagamento ativa na mesma e
// fica marcado; o módulo pago continua ativo e não entram estudantes novos.
func TestParte39GestaoAcabaEntreOPedidoEOPagamento(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	r := ativarGestao(t, s, cod, PlanoMensal, 300)
	v, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, Financas, PlanoAnual, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CancelarPeriodo(ctx, r.Periodo.ID, uuid.New(), "teste", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	pago := pagarPedido(t, s, fin, prov, cod, v.ID)
	if string(pago.Resultado) == "" || !containsBytes(pago.Resultado, `"sem_gestao_academica": true`) && !containsBytes(pago.Resultado, `"sem_gestao_academica":true`) {
		t.Fatalf("resultado sem a marca: %s", pago.Resultado)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, Financas); !ativo {
		t.Fatal("o módulo pago continua a funcionar")
	}
	if _, _, err := s.ReservarVaga(ctx, cod); !errors.Is(err, ErrLimiteDeEstudantes) {
		t.Fatalf("sem Gestão não entram estudantes: %v", err)
	}
}

// Parte 41: os complementares herdam o limite e recusam um limite próprio.
func TestParte41ComplementarHerdaOLimite(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoAnual, 3000)
	if _, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, Financas, PlanoAnual, 4000)); !errors.Is(err, ErrLimiteNaoSeInforma) {
		t.Fatalf("limite próprio: %v", err)
	}
	for _, caso := range []struct {
		modulo, plano string
		total         float64
	}{{Financas, PlanoAnual, 540000}, {Servicos, PlanoMensal, 45000}, {Facturacao, PlanoMensal, 30000}} {
		v, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, caso.modulo, caso.plano, 0))
		if err != nil || v.Valor != caso.total || v.Limite == nil || *v.Limite != 3000 {
			t.Fatalf("%s: %+v %v", caso.modulo, v, err)
		}
	}
}

// Parte 41, regra 5 e pagamento unificado: a Gestão renovada com limite maior
// leva as diferenças no mesmo pedido; a menor não mexe.
func TestParte41RenovacaoMaiorCobraADiferencaNoMesmoPedido(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	// Finanças primeiro: acaba um instante antes dos 360 dias contados da Gestão,
	// e assim os meses que faltam são exatos (um dia parcial conta inteiro).
	ativarPago(t, s, cod, Financas, PlanoAnual, 1000)
	ativarGestao(t, s, cod, PlanoMensal, 1000)
	v, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, GestaoAcademica, PlanoMensal, 1500))
	if err != nil {
		t.Fatal(err)
	}
	// Gestão 30 × 1.500 × 1 = 45.000; Finanças: 500 × 15 × 11 meses (a partir do
	// início da renovação) = 82.500.
	if v.Valor != 127500 {
		t.Fatalf("total do pedido = %v (%s)", v.Valor, v.Cotacao)
	}
	if got := limitesDe(t, s, cod, Financas); got[0] != 1000 {
		t.Fatalf("antes do pagamento: %v", got)
	}
	pagarPedido(t, s, fin, prov, cod, v.ID)
	pagarPedido(t, s, fin, prov, cod, v.ID)
	if got := limitesDe(t, s, cod, Financas); len(got) != 1 || got[0] != 1500 {
		t.Fatalf("Finanças: %v", got)
	}
	if got := limitesDe(t, s, cod, GestaoAcademica); len(got) != 2 || got[0] != 1000 || got[1] != 1500 {
		t.Fatalf("Gestão: %v", got)
	}
	menor, err := s.CotarContratacao(ctx, cod, GestaoAcademica, PlanoMensal, 800, nil)
	if err != nil || len(menor.Diferencas) != 0 || menor.TotalAPagar != menor.Total {
		t.Fatalf("renovação menor: %+v %v", menor, err)
	}
	// Um complementar renovado começa no fim do atual e usa o último limite contratado.
	renov, err := s.CotarContratacao(ctx, cod, Financas, PlanoMensal, 0, nil)
	if err != nil || renov.Limite != 1500 {
		t.Fatalf("renovação do complementar: %+v %v", renov, err)
	}
}

// Um complementar contratado com uma renovação maior já paga para depois paga a
// diferença desse período e fica coberto.
func TestParte41ComplementarNovoCobreARenovacaoJaPaga(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoMensal, 1000)
	ativarGestao(t, s, cod, PlanoMensal, 2000)
	v, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, Servicos, PlanoAnual, 0))
	if err != nil {
		t.Fatal(err)
	}
	// 15 × 1.000 × 12 meses, mais a diferença de 1.000 estudantes a partir do
	// início da renovação: faltam 330 dias e uma fração, que contam 12 meses.
	if v.Valor != 360000 {
		t.Fatalf("total = %v (%s)", v.Valor, v.Cotacao)
	}
	pagarPedido(t, s, fin, prov, cod, v.ID)
	if got := limitesDe(t, s, cod, Servicos); len(got) != 1 || got[0] != 2000 {
		t.Fatalf("Serviços: %v", got)
	}
}

// Regra 9 e regra 4: dados antigos com limite diferente corrigem-se na expansão,
// numa só cobrança; a falha de uma linha não deixa módulo descoberto.
func TestParte41ExpansaoCorrigeDadosAntigos(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoAnual, 3000)
	ativarPago(t, s, cod, Financas, PlanoAnual, 4000)
	ativarPago(t, s, cod, Servicos, PlanoMensal, 2000)
	v, _, err := s.CriarExcedente(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 4000, Metodo: "REF", IP: "127.0.0.1"})
	if err != nil || v.Valor != 1440000+540000+75000 {
		t.Fatalf("%+v %v", v, err)
	}
	pagarPedido(t, s, fin, prov, cod, v.ID)
	for m, quer := range map[string]int{GestaoAcademica: 7000, Financas: 7000, Servicos: 7000} {
		if got := limitesDe(t, s, cod, m); len(got) != 1 || got[0] != quer {
			t.Fatalf("%s: %v", m, got)
		}
	}
}

// Decisão de 2026-12-27: aumento de 0 Kz sobe sem pedido de pagamento, uma vez só.
func TestParte41AumentoSemCobranca(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoAnual, 600)
	in := EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 200, Metodo: "REF", IP: "127.0.0.1"}
	if _, _, err := s.CriarExcedente(ctx, fin, in); !errors.Is(err, ErrExcedenteSemCobranca) {
		t.Fatalf("CriarExcedente de 0 Kz: %v", err)
	}
	if _, err := s.ExpandirSemCobranca(ctx, fin, in); !errors.Is(err, ErrLimiteAtualObrigatorio) {
		t.Fatalf("sem limite_atual: %v", err)
	}
	atual := 600
	in.LimiteAtual = &atual
	if _, err := s.ExpandirSemCobranca(ctx, fin, in); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExpandirSemCobranca(ctx, fin, in); !errors.Is(err, ErrLimiteMudou) {
		t.Fatalf("repetir o envio: %v", err)
	}
	if got := limitesDe(t, s, cod, GestaoAcademica); got[0] != 800 {
		t.Fatalf("limite: %v", got)
	}
	var pedidos, eventos int
	_ = c.DB().Get(&pedidos, `SELECT COUNT(*) FROM modulos_pedidos WHERE codigo_academia = $1`, cod)
	_ = c.DB().Get(&eventos, `SELECT COUNT(*) FROM spuri_ledger WHERE event_type = 'ModuloExcedenteAplicado' AND payload->>'codigo_academia' = $1`, cod)
	if pedidos != 0 || eventos != 1 {
		t.Fatalf("pedidos %d, eventos %d", pedidos, eventos)
	}
}

// Pedidos que se atravessam: um complementar por pagar não pode coexistir com um
// pedido que eleva o limite (nos dois sentidos).
func TestParte41PedidosQueSeAtravessam(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoAnual, 1000)
	compl, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, Financas, PlanoAnual, 0))
	if err != nil {
		t.Fatal(err)
	}
	var pend *ErrPedidoPendente
	exc := EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 500, Metodo: "REF", IP: "127.0.0.1"}
	if _, _, err := s.CriarExcedente(ctx, fin, exc); !errors.As(err, &pend) || pend.Pedido.ID != compl.ID {
		t.Fatalf("excedente com Finanças por pagar: %v", err)
	}
	if _, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, GestaoAcademica, PlanoAnual, 1500)); !errors.As(err, &pend) {
		t.Fatalf("renovação maior com Finanças por pagar: %v", err)
	}
	if _, err := s.CancelarPedido(ctx, fin, id, cod, compl.ID, "teste", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	ev, _, err := s.CriarExcedente(ctx, fin, exc)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.CriarContratacao(ctx, fin, contratar(id, cod, Servicos, PlanoMensal, 0)); !errors.As(err, &pend) || pend.Pedido.ID != ev.ID {
		t.Fatalf("complementar com excedente por pagar: %v", err)
	}
}

// Parte 47, regras 5 e 6: a Facturação antiga (preço fixo, sem limite) não entra
// no excedente e um pedido antigo por pagar ainda ativa.
func TestParte47FacturacaoDePrecoFixoAntiga(t *testing.T) {
	s, c, _, _ := ambientePedidos(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoAnual, 1200)
	fixo := 5000.0
	antiga := Cotacao{Modulo: Facturacao, Plano: PlanoMensal, Meses: 1, Dias: 30, Total: fixo, PrecoFixo: &fixo}
	if _, err := s.Ativar(ctx, entrada(cod, Facturacao, PlanoMensal, uuid.NewString(), antiga)); err != nil {
		t.Fatalf("pedido antigo: %v", err)
	}
	s.DefinirRelogio(func() time.Time { return time.Now().UTC().Add(time.Minute) })
	cot, err := s.CotarExcedenteDaAcademia(ctx, cod, 100)
	if err != nil || len(cot.Linhas) != 1 || cot.Linhas[0].Modulo != GestaoAcademica {
		t.Fatalf("%+v %v", cot, err)
	}
}

func containsBytes(b []byte, s string) bool { return strings.Contains(string(b), s) }

// Entrega da Parte 41: uma falha a meio não deixa módulo descoberto. A linha da
// Gestão falha; a das Finanças já entrou (cobre a mais, nunca a menos) e a
// repetição conclui sem somar duas vezes.
func TestParte41FalhaAMeioNaoDeixaModuloDescoberto(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoAnual, 1200)
	ativarPago(t, s, cod, Financas, PlanoAnual, 1200)
	v, _, err := s.CriarExcedente(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 300, Metodo: "REF", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	c.DB().MustExec(`CREATE FUNCTION falha_gestao() RETURNS trigger AS $$
		BEGIN RAISE EXCEPTION 'falha simulada'; END $$ LANGUAGE plpgsql`)
	c.DB().MustExec(`CREATE TRIGGER falha_gestao BEFORE INSERT ON spuri_ledger FOR EACH ROW
		WHEN (NEW.event_type = 'ModuloExcedenteAplicado' AND NEW.payload->>'modulo' = 'gestao_academica')
		EXECUTE FUNCTION falha_gestao()`)
	limpar := func() {
		c.DB().MustExec(`DROP TRIGGER IF EXISTS falha_gestao ON spuri_ledger`)
		c.DB().MustExec(`DROP FUNCTION IF EXISTS falha_gestao()`)
	}
	defer limpar()
	prov.definir("Success")
	_, _ = s.ObterPedido(ctx, fin, cod, v.ID, true, "127.0.0.1")
	_, aplicado, err := s.AplicarPagamento(ctx, fin, v.Pagamento.CobrancaID, "127.0.0.1")
	if err == nil || aplicado {
		t.Fatalf("a falha simulada não apareceu: %v %v", aplicado, err)
	}
	if g, f := limitesDe(t, s, cod, GestaoAcademica)[0], limitesDe(t, s, cod, Financas)[0]; g != 1200 || f != 1500 {
		t.Fatalf("depois da falha: gestão %d, finanças %d", g, f)
	}
	limpar()
	if _, aplicado, err = s.AplicarPagamento(ctx, fin, v.Pagamento.CobrancaID, "127.0.0.1"); err != nil || !aplicado {
		t.Fatalf("repetição: %v %v", aplicado, err)
	}
	if g, f := limitesDe(t, s, cod, GestaoAcademica)[0], limitesDe(t, s, cod, Financas)[0]; g != 1500 || f != 1500 {
		t.Fatalf("depois da repetição: gestão %d, finanças %d", g, f)
	}
}

// Parte 39 e 41 sob concorrência: o aumento sem cobrança repetido em paralelo
// soma uma vez; um complementar e uma renovação maior não ficam os dois abertos.
func TestParte41Concorrencia(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoAnual, 600)
	atual := 600
	var wg sync.WaitGroup
	var sucessos atomic.Int32
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.ExpandirSemCobranca(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 100, LimiteAtual: &atual, IP: "127.0.0.1"}); err == nil {
				sucessos.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := limitesDe(t, s, cod, GestaoAcademica)[0]; sucessos.Load() != 1 || got != 700 {
		t.Fatalf("sucessos %d, limite %d", sucessos.Load(), got)
	}
	for _, e := range []EntradaContratacao{contratar(id, cod, Financas, PlanoAnual, 0), contratar(id, cod, GestaoAcademica, PlanoAnual, 900)} {
		wg.Add(1)
		go func(e EntradaContratacao) {
			defer wg.Done()
			_, _, _ = s.CriarContratacao(ctx, fin, e)
		}(e)
	}
	wg.Wait()
	var abertos int
	_ = c.DB().Get(&abertos, `SELECT COUNT(*) FROM modulos_pedidos WHERE codigo_academia = $1 AND aplicado_em IS NULL AND cancelado_em IS NULL AND encerrado_em IS NULL`, cod)
	if abertos != 1 {
		t.Fatalf("pedidos abertos que se atravessam: %d", abertos)
	}
}

package modulos_test

import (
	"context"
	"errors"
	. "spuri/internal/modulos"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Plano 2, Parte 30: a demonstração gratuita é para quem ainda não paga.

func TestDemonstracaoParte30SemPlanoPagoAtivaNormalmente(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	if pago, err := s.PlanoPagoEmCurso(ctx, cod); err != nil || pago {
		t.Fatalf("academia nova não tem plano pago: %v %v", pago, err)
	}
	if ps, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); err != nil || len(ps) != 2 {
		t.Fatalf("sem plano pago a demonstração ativa: %+v %v", ps, err)
	}
}

func TestDemonstracaoParte30PlanoPagoVigenteRecusaESemCriarPeriodo(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	if _, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 20))); err != nil {
		t.Fatal(err)
	}
	if pago, _ := s.PlanoPagoEmCurso(ctx, cod); !pago {
		t.Fatal("o plano acabou de ser pago: deve estar em curso")
	}
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); !errors.Is(err, ErrDemonstracaoComPlanoPago) {
		t.Fatalf("com plano pago em curso a demonstração é recusada: %v", err)
	}
	ps, _ := s.PeriodosDaAcademia(ctx, cod)
	for _, p := range ps {
		if p.Origem == OrigemDemonstracao {
			t.Fatalf("a recusa não pode criar período de demonstração: %+v", p)
		}
	}
	// A recusa NÃO "queima" a demonstração: vencido o plano, ela volta a estar disponível.
	s.DefinirRelogio(func() time.Time { return time.Now().UTC().Add(60 * 24 * time.Hour) })
	if ps, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); err != nil || len(ps) != 2 {
		t.Fatalf("plano vencido e demonstração nunca usada: ativa: %+v %v", ps, err)
	}
}

func TestDemonstracaoParte30QualquerModuloPagoBloqueiaAsDuas(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	if _, err := s.Ativar(ctx, entrada(cod, Financas, PlanoMensal, uuid.NewString(), mustCot(t, s, Financas, PlanoMensal, 10))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); !errors.Is(err, ErrDemonstracaoComPlanoPago) {
		t.Fatalf("só Finanças paga já basta para recusar: %v", err)
	}
}

func TestDemonstracaoParte30PagamentoManualVigenteTambemBloqueia(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	in := entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 10))
	in.Origem, in.CobrancaID = OrigemManual, nil
	if _, err := s.Ativar(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); !errors.Is(err, ErrDemonstracaoComPlanoPago) {
		t.Fatalf("período manual vigente conta como pago: %v", err)
	}
}

func TestDemonstracaoParte30PagoCanceladoOuVencidoNaoBloqueia(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()

	// cancelado
	id, cod := novaAcademia(t, c, "ativo")
	r, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 10)))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CancelarPeriodo(ctx, r.Periodo.ID, uuid.New(), "pedido do cliente", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if pago, _ := s.PlanoPagoEmCurso(ctx, cod); pago {
		t.Fatal("período cancelado não é plano em curso")
	}
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); err != nil {
		t.Fatalf("plano cancelado não bloqueia a demonstração: %v", err)
	}

	// vencido
	id2, cod2 := novaAcademia(t, c, "ativo")
	if _, err := s.Ativar(ctx, entrada(cod2, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 10))); err != nil {
		t.Fatal(err)
	}
	s.DefinirRelogio(func() time.Time { return time.Now().UTC().Add(90 * 24 * time.Hour) })
	if pago, _ := s.PlanoPagoEmCurso(ctx, cod2); pago {
		t.Fatal("período vencido não é plano em curso")
	}
	if _, err := s.AtivarDemonstracao(ctx, cod2, id2, "127.0.0.1"); err != nil {
		t.Fatalf("plano vencido não bloqueia a demonstração: %v", err)
	}
}

func TestDemonstracaoParte30JaUsadaContinuaRecusadaEOPagoNaoReabreADemonstracao(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	// compra no meio da demonstração: o pago substitui a demonstração de Gestão
	if _, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 10))); err != nil {
		t.Fatal(err)
	}
	// "já usada" tem precedência sobre "plano pago": é o fato mais específico
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); !errors.Is(err, ErrDemonstracaoJaUsada) {
		t.Fatalf("a demonstração não volta: %v", err)
	}
	// e continua sem voltar depois que tudo vence
	s.DefinirRelogio(func() time.Time { return time.Now().UTC().Add(120 * 24 * time.Hour) })
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); !errors.Is(err, ErrDemonstracaoJaUsada) {
		t.Fatalf("a demonstração não volta nem com tudo vencido: %v", err)
	}
}

// O Ativar (confirmação de pagamento) toma a MESMA trava da demonstração. Prova
// determinística: com a trava da demonstração presa por outra transação, o Ativar
// espera; solta, ele conclui.
func TestDemonstracaoParte30AtivarEsperaATravaDaDemonstracao(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	tx, err := c.DB().BeginTxx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, ChaveTravaDemonstracao(cod)); err != nil {
		t.Fatal(err)
	}
	feito := make(chan error, 1)
	go func() {
		_, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 10)))
		feito <- err
	}()
	select {
	case err := <-feito:
		t.Fatalf("o Ativar não pode concluir com a trava da demonstração presa (err=%v)", err)
	case <-time.After(700 * time.Millisecond):
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-feito:
		if err != nil {
			t.Fatalf("solta a trava, o Ativar conclui: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("o Ativar não concluiu depois de soltar a trava")
	}
}

// Invariante sob concorrência: nunca existem, ao mesmo tempo e no mesmo módulo, um
// período pago e uma demonstração não cancelada. Várias rodadas, academia nova cada.
func TestDemonstracaoParte30CompraEPedidoSimultaneosNaoDeixamAsDuasPassar(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	for rodada := 0; rodada < 15; rodada++ {
		id, cod := novaAcademia(t, c, "ativo")
		in := entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 10))
		var wg sync.WaitGroup
		wg.Add(3)
		go func() { defer wg.Done(); _, _ = s.Ativar(ctx, in) }()
		go func() { defer wg.Done(); _, _ = s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1") }()
		go func() { defer wg.Done(); _, _ = s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1") }()
		wg.Wait()
		var n int
		if err := c.DB().GetContext(ctx, &n, `SELECT COUNT(*) FROM modulos_periodos d JOIN modulos_periodos p
			ON p.codigo_academia = d.codigo_academia AND p.modulo = d.modulo
			WHERE d.codigo_academia = $1 AND d.origem = 'demonstracao' AND d.cancelado_em IS NULL
			  AND p.origem <> 'demonstracao' AND p.cancelado_em IS NULL`, cod); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("rodada %d: pago e demonstração vigentes no mesmo módulo", rodada)
		}
		var demos int
		_ = c.DB().GetContext(ctx, &demos, `SELECT COUNT(*) FROM modulos_periodos WHERE codigo_academia = $1 AND origem = 'demonstracao'`, cod)
		if demos != 0 && demos != 2 {
			t.Fatalf("rodada %d: a demonstração é tudo ou nada (dois módulos), veio %d", rodada, demos)
		}
	}
}

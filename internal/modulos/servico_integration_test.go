package modulos_test

import (
	"context"
	"encoding/json"
	"os"
	. "spuri/internal/modulos"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/projections"
)

// Testes de integração: rodam com RUN_POSTGRES_INTEGRATION=1 e um PostgreSQL
// com as migrations aplicadas (o db.NewClient aplica). Cada teste usa uma
// academia nova (código aleatório): repetíveis no mesmo banco.

func ambiente(t *testing.T) (*Servico, *db.Client) {
	t.Helper()
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("teste de integração requer RUN_POSTGRES_INTEGRATION=1 e PostgreSQL")
	}
	t.Setenv("JWT_SECRET", "segredo-de-teste-modulos")
	anterior, _ := os.Getwd()
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(anterior) })
	cliente, err := db.NewClient(db.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cliente.Close() })
	if err := cliente.RunMigrations(); err != nil {
		t.Fatal(err)
	}
	s := NovoServico(cliente)
	if err := s.GarantirPrecosIniciais(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s, cliente
}

func novaAcademia(t *testing.T, c *db.Client, status string) (uuid.UUID, string) {
	t.Helper()
	id := uuid.New()
	codigo := "MT" + strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))[:8]
	_, err := c.DB().Exec(`INSERT INTO projection_academias (id, nivel, nivel_escolar, nome, codigo_academia, provincia, endereco, created_at, type, nif, status, email)
		VALUES ($1, 'escola', 'fundamental', 'Academia Teste', $2, 'LDA', 'Rua 1', now(), 'private', '1234567890', $3, $4)`, id, codigo, status, codigo+"@teste.local")
	if err != nil {
		t.Fatal(err)
	}
	// e-mail verificado (2B-2: vive em credenciais_conta)
	if _, err := c.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash, email_verificado) VALUES ('academia', $1, 'x', TRUE)`, id); err != nil {
		t.Fatal(err)
	}
	return id, codigo
}

func novoEstudante(t *testing.T, c *db.Client, codigoAcademia, statusNivel string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	cod := strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))[:7]
	_, err := c.DB().Exec(`INSERT INTO projection_estudantes (id, nome, codigo_estudante, codigo_academia, status, status_escolar_medio, created_at)
		VALUES ($1, 'Estudante Teste', $2, $3, 'ativo', $4, now())`, id, cod, codigoAcademia, statusNivel)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.DB().Exec(`INSERT INTO estudante_cadastro (estudante_id, telefone) VALUES ($1, '900000001')`, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func cotGestao(t *testing.T, s *Servico, plano string, n int) Cotacao {
	t.Helper()
	p, err := s.PrecosVigentes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	c, err := CotarPlano(GestaoAcademica, plano, n, p)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func entrada(codigo, modulo, plano, chave string, c Cotacao) EntradaAtivacao {
	cb := uuid.New()
	return EntradaAtivacao{CodigoAcademia: codigo, Modulo: modulo, Plano: plano, Origem: OrigemPlataforma, Chave: chave, CobrancaID: &cb, Cotacao: c,
		AutorID: uuid.NewString(), AutorTipo: "academia", IP: "127.0.0.1"}
}

func ledgerCount(t *testing.T, c *db.Client, id uuid.UUID) int {
	t.Helper()
	var n int
	if err := c.DB().Get(&n, `SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPrecosIniciaisCarregadosNoBanco(t *testing.T) {
	s, _ := ambiente(t)
	ps, err := s.ListarPrecos(context.Background())
	if err != nil || len(ps) != 10 {
		t.Fatalf("esperava 10 preços editáveis, veio %d: %v", len(ps), err)
	}
	for _, p := range ps {
		if p.Modulo == "" || p.Descricao == "" || p.Valor <= 0 || p.Versao < 1 {
			t.Fatalf("preço incompleto: %+v", p)
		}
	}
	// Repetir não duplica nem altera nada.
	if err := s.GarantirPrecosIniciais(context.Background()); err != nil {
		t.Fatal(err)
	}
	vs, err := s.ListarVersoes(context.Background(), ChaveFinancasPorEstudante, 10, 0)
	if err != nil || len(vs) == 0 || vs[len(vs)-1].Versao != 1 || vs[len(vs)-1].ValorAnterior != nil {
		t.Fatalf("a versão 1 nasce sem valor anterior: %+v %v", vs, err)
	}
}

func TestAtivarIdempotenteECongelaPrecosELimite(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	cot := cotGestao(t, s, PlanoAnual, 500)
	chave := uuid.NewString()
	r1, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoAnual, chave, cot))
	if err != nil || !r1.Criado {
		t.Fatalf("primeira ativação: %+v %v", r1, err)
	}
	p := r1.Periodo
	if p.Origem != OrigemPlataforma || p.LimiteContratado != 500 || p.Limite != 500 || p.Valor != 360000 ||
		p.PrecoFixo == nil || *p.PrecoFixo != 30000 || p.PrecoUnitario == nil || *p.PrecoUnitario != 30 {
		t.Fatalf("período sem os preços/limite congelados: %+v", p)
	}
	if got := p.Fim.Sub(p.Inicio); got != 360*24*time.Hour {
		t.Fatalf("anual = 12 × 30 dias, veio %v", got)
	}
	// Repetir a mesma ativação (webhook + consulta + reconciliação) não soma prazo.
	for i := 0; i < 3; i++ {
		r, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoAnual, chave, cot))
		if err != nil || r.Criado || r.Periodo.ID != p.ID || !r.Periodo.Fim.Equal(p.Fim) {
			t.Fatalf("repetição %d deve devolver o mesmo período: %+v %v", i, r, err)
		}
	}
	ps, _ := s.PeriodosDaAcademia(ctx, cod)
	if len(ps) != 1 || ledgerCount(t, c, p.ID) != 1 {
		t.Fatalf("um período e um evento no ledger: %d períodos, %d eventos", len(ps), ledgerCount(t, c, p.ID))
	}
	e, _ := s.Estado(ctx, cod, GestaoAcademica)
	if !e.Ativo || e.Limite != 500 || e.Plano != PlanoAnual {
		t.Fatalf("estado: %+v", e)
	}
	if e2, _ := s.Estado(ctx, cod, Financas); e2.Ativo {
		t.Fatal("cada módulo é independente: Finanças não foi contratada")
	}
}

func TestAtivarConcorrenteGravaUmEventoSo(t *testing.T) {
	s, c := ambiente(t)
	_, cod := novaAcademia(t, c, "ativo")
	cot := cotGestao(t, s, PlanoMensal, 100)
	chave := uuid.NewString()
	var criados int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := s.Ativar(context.Background(), entrada(cod, GestaoAcademica, PlanoMensal, chave, cot))
			if err != nil {
				t.Errorf("ativar: %v", err)
				return
			}
			if r.Criado {
				atomic.AddInt32(&criados, 1)
			}
		}()
	}
	wg.Wait()
	ps, _ := s.PeriodosDaAcademia(context.Background(), cod)
	if criados != 1 || len(ps) != 1 || ledgerCount(t, c, ps[0].ID) != 1 {
		t.Fatalf("8 chamadas simultâneas: criados=%d períodos=%d", criados, len(ps))
	}
}

func TestRenovacaoSomaPrazoAoFimAtualELimiteNovoVaiParaOPeriodoNovo(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	r1, _ := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 100)))
	r2, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 300)))
	if err != nil || !r2.Criado {
		t.Fatalf("%+v %v", r2, err)
	}
	if !r2.Periodo.Inicio.Equal(r1.Periodo.Fim) || r2.Periodo.Fim.Sub(r2.Periodo.Inicio) != 30*24*time.Hour {
		t.Fatalf("renovar soma ao fim atual: 1=%v..%v 2=%v..%v", r1.Periodo.Inicio, r1.Periodo.Fim, r2.Periodo.Inicio, r2.Periodo.Fim)
	}
	e, _ := s.Estado(ctx, cod, GestaoAcademica)
	if e.Limite != 100 || e.FimContratado == nil || !e.FimContratado.Equal(r2.Periodo.Fim) {
		t.Fatalf("o limite novo só vale no período novo: %+v", e)
	}
	// Depois do fim do primeiro, o segundo está em curso com o limite novo.
	s.DefinirRelogio(func() time.Time { return r1.Periodo.Fim.Add(time.Hour) })
	e, _ = s.Estado(ctx, cod, GestaoAcademica)
	if !e.Ativo || e.Limite != 300 {
		t.Fatalf("limite do período novo: %+v", e)
	}
	// E depois do fim do segundo o módulo desativa sozinho, por data.
	s.DefinirRelogio(func() time.Time { return r2.Periodo.Fim.Add(time.Second) })
	e, _ = s.Estado(ctx, cod, GestaoAcademica)
	if e.Ativo {
		t.Fatalf("o módulo desativa pela data: %+v", e)
	}
	if ant, _ := s.LimiteAnterior(ctx, cod); ant != 300 {
		t.Fatalf("o limite do contrato anterior vem como sugestão: %d", ant)
	}
}

func TestDemonstracaoUmaVezSoDoisModulosQuinzeDiasESubstituidaPorPago(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ps, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1")
	if err != nil || len(ps) != 2 {
		t.Fatalf("demonstração: %+v %v", ps, err)
	}
	for _, p := range ps {
		if p.Origem != OrigemDemonstracao || p.Plano != PlanoDemonstracao || p.Limite != 0 || p.Valor != 0 || p.CobrancaID != nil ||
			p.Fim.Sub(p.Inicio) != 15*24*time.Hour || (p.Modulo != GestaoAcademica && p.Modulo != Financas) {
			t.Fatalf("período de demonstração: %+v", p)
		}
	}
	if _, err := s.AtivarDemonstracao(ctx, cod, id, "127.0.0.1"); err != ErrDemonstracaoJaUsada {
		t.Fatalf("só uma vez: %v", err)
	}
	if emDemo, _ := s.EmDemonstracao(ctx, cod); !emDemo {
		t.Fatal("deve estar em demonstração")
	}
	// Tarefa 148: a demonstração permite cadastrar estudantes, até o teto fixo.
	if v, _ := s.Vagas(ctx, cod); v.Limite != LimiteEstudantesDemonstracao || v.Restam != LimiteEstudantesDemonstracao {
		t.Fatalf("a demonstração tem o teto de %d estudantes: %+v", LimiteEstudantesDemonstracao, v)
	}
	// Plano pago substitui a demonstração daquele módulo e começa já.
	r, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 50)))
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(r.Periodo.Inicio); d > time.Minute || d < -time.Minute {
		t.Fatalf("o pago começa na confirmação do pagamento: %v", r.Periodo.Inicio)
	}
	e, _ := s.Estado(ctx, cod, GestaoAcademica)
	if e.Origem != OrigemPlataforma || e.Limite != 50 {
		t.Fatalf("o período pago substitui a demonstração: %+v", e)
	}
	if f, _ := s.Estado(ctx, cod, Financas); !f.Ativo || f.Origem != OrigemDemonstracao {
		t.Fatalf("a demonstração de Finanças segue: %+v", f)
	}
}

func TestDemonstracaoExigeAcademiaAprovada(t *testing.T) {
	s, c := ambiente(t)
	id, cod := novaAcademia(t, c, "inativo")
	if _, err := s.AtivarDemonstracao(context.Background(), cod, id, "127.0.0.1"); err != ErrAcademiaNaoAprovada {
		t.Fatalf("academia não aprovada: %v", err)
	}
	if _, err := s.AtivarDemonstracao(context.Background(), "NAOEXISTE", id, "127.0.0.1"); err != ErrAcademiaNaoAprovada {
		t.Fatalf("academia inexistente: %v", err)
	}
}

func TestLimiteDeCadastroAtomicoSobConcorrencia(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	if _, _, err := s.ReservarVaga(ctx, cod); err != ErrLimiteDeEstudantes {
		t.Fatalf("sem módulo ativo não há vaga: %v", err)
	}
	if _, err := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 3))); err != nil {
		t.Fatal(err)
	}
	novoEstudante(t, c, cod, "em_andamento") // 1 ativo, restam 2
	var ok, recusadas int32
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, v, err := s.ReservarVaga(ctx, cod)
			switch err {
			case nil:
				atomic.AddInt32(&ok, 1)
			case ErrLimiteDeEstudantes:
				atomic.AddInt32(&recusadas, 1)
				if v.Limite != 3 || v.Restam != 0 {
					t.Errorf("a recusa informa as vagas: %+v", v)
				}
			default:
				t.Errorf("erro: %v", err)
			}
		}()
	}
	wg.Wait()
	if ok != 2 || recusadas != 8 {
		t.Fatalf("10 cadastros simultâneos com 2 vagas: %d passaram, %d recusados", ok, recusadas)
	}
}

func TestVagaLiberadaEConfirmadaEEstudanteInativoLiberaVaga(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoMensal, uuid.NewString(), cotGestao(t, s, PlanoMensal, 1)))
	v1, _, err := s.ReservarVaga(ctx, cod)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ReservarVaga(ctx, cod); err != ErrLimiteDeEstudantes {
		t.Fatalf("a reserva em andamento conta: %v", err)
	}
	v1.Liberar(ctx) // o cadastro falhou: a vaga volta
	v2, _, err := s.ReservarVaga(ctx, cod)
	if err != nil {
		t.Fatalf("vaga liberada: %v", err)
	}
	est := novoEstudante(t, c, cod, "em_andamento")
	v2.Confirmar(ctx, est) // aparece na projeção: conta como ativo, a reserva deixa de contar
	vg, _ := s.Vagas(ctx, cod)
	if vg.Ativos != 1 || vg.Reservas != 0 || vg.Restam != 0 {
		t.Fatalf("depois de confirmado: %+v", vg)
	}
	// Estudante finalizado, inativo ou desvinculado libera vaga.
	for _, q := range []string{
		`UPDATE projection_estudantes SET status_escolar_medio = 'finalizado' WHERE id = $1`,
		`UPDATE projection_estudantes SET status_escolar_medio = 'em_andamento', status_escolar_fundamental = 'inativo' WHERE id = $1`,
	} {
		if _, err := c.DB().Exec(q, est); err != nil {
			t.Fatal(err)
		}
		if n, _ := s.EstudantesAtivos(ctx, cod); n != 0 && strings.Contains(q, "finalizado") {
			t.Fatalf("finalizado libera a vaga: %d", n)
		}
	}
	c.DB().Exec(`UPDATE projection_estudantes SET status_escolar_medio = 'em_andamento', status = 'inativo' WHERE id = $1`, est)
	if n, _ := s.EstudantesAtivos(ctx, cod); n != 0 {
		t.Fatalf("desvinculado (status inativo) libera a vaga: %d", n)
	}
	if err := s.ValidarLimiteNovo(ctx, cod, 0); err != ErrLimiteInvalido {
		t.Fatal(err)
	}
	c.DB().Exec(`UPDATE projection_estudantes SET status = 'ativo' WHERE id = $1`, est)
	if err := s.ValidarLimiteNovo(ctx, cod, 1); err != nil {
		t.Fatalf("limite igual aos ativos é válido: %v", err)
	}
	novoEstudante(t, c, cod, "em_andamento")
	if err := s.ValidarLimiteNovo(ctx, cod, 1); err == nil || !strings.Contains(err.Error(), "2 ativos") {
		t.Fatalf("limite menor que os ativos: %v", err)
	}
}

func TestExcedenteAplicadoSomaAoLimiteUmaVezEUsaPrecoCongelado(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	pr, _ := s.PrecosVigentes(ctx)
	cg, _ := CotarPlano(GestaoAcademica, PlanoAnual, 1200, pr)
	cf, _ := CotarPlano(Financas, PlanoAnual, 1200, pr)
	s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoAnual, uuid.NewString(), cg))
	s.Ativar(ctx, entrada(cod, Financas, PlanoAnual, uuid.NewString(), cf))
	cot, err := s.CotarExcedenteDaAcademia(ctx, cod, 100)
	if err != nil || len(cot.Linhas) != 2 {
		t.Fatalf("%+v %v", cot, err)
	}
	// 12 meses de plano acabando de começar: faltam 12 meses.
	if cot.Linhas[0].Valor != 30*100*12 || cot.Linhas[1].Valor != 15*100*12 {
		t.Fatalf("preço unitário × E × meses: %+v", cot.Linhas)
	}
	chave := uuid.NewString()
	for i := 0; i < 3; i++ {
		if _, err := s.AplicarExcedente(ctx, cod, chave, nil, cot, uuid.NewString(), "academia", "127.0.0.1"); err != nil {
			t.Fatal(err)
		}
	}
	g, _ := s.Estado(ctx, cod, GestaoAcademica)
	f, _ := s.Estado(ctx, cod, Financas)
	if g.Limite != 1300 || g.LimiteContratado != 1200 || f.Limite != 1300 {
		t.Fatalf("E soma ao limite de cada módulo cobrado, uma vez só: gestão=%+v finanças=%+v", g, f)
	}
}

func TestCancelarPeriodoManualDesativaOModulo(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	r, _ := s.Ativar(ctx, entrada(cod, Financas, PlanoMensal, uuid.NewString(), mustCot(t, s, Financas, PlanoMensal, 10)))
	adm := uuid.New()
	if err := s.CancelarPeriodo(ctx, r.Periodo.ID, adm, "pedido do cliente", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if e, _ := s.Estado(ctx, cod, Financas); e.Ativo {
		t.Fatalf("cancelado: %+v", e)
	}
	if err := s.CancelarPeriodo(ctx, r.Periodo.ID, adm, "de novo", "127.0.0.1"); err != ErrPeriodoJaCancelado {
		t.Fatalf("%v", err)
	}
	if err := s.CancelarPeriodo(ctx, uuid.New(), adm, "x", "127.0.0.1"); err != ErrPeriodoNaoEncontrado {
		t.Fatalf("%v", err)
	}
}

func jsonDe(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func mustCot(t *testing.T, s *Servico, modulo, plano string, n int) Cotacao {
	t.Helper()
	p, _ := s.PrecosVigentes(context.Background())
	c, err := CotarPlano(modulo, plano, n, p)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// O replay do ledger reconstrói exatamente os mesmos períodos e excedentes.
func TestReplayDoLedgerReconstroiPeriodosEExcedentes(t *testing.T) {
	s, c := ambiente(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	cg := mustCot(t, s, GestaoAcademica, PlanoSemestral, 200)
	r, _ := s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoSemestral, uuid.NewString(), cg))
	cot, _ := s.CotarExcedenteDaAcademia(ctx, cod, 20)
	s.AplicarExcedente(ctx, cod, uuid.NewString(), nil, cot, uuid.NewString(), "academia", "127.0.0.1")
	antes, _ := s.PeriodosDaAcademia(ctx, cod)

	var ids []uuid.UUID
	if err := c.DB().Select(&ids, `SELECT event_id FROM spuri_ledger WHERE aggregate_type='Financeiro' AND payload->>'codigo_academia' = $1 ORDER BY id`, cod); err != nil || len(ids) != 2 {
		t.Fatalf("eventos da academia no ledger: %d %v", len(ids), err)
	}
	if _, err := c.DB().Exec(`DELETE FROM modulos_excedentes WHERE codigo_academia = $1`, cod); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DB().Exec(`DELETE FROM modulos_periodos WHERE codigo_academia = $1`, cod); err != nil {
		t.Fatal(err)
	}
	proj := projections.NewFinanceiroProjection(c)
	for _, id := range ids {
		if err := proj.ApplyNow(id); err != nil {
			t.Fatal(err)
		}
		if err := proj.ApplyNow(id); err != nil { // aplicar duas vezes não muda nada
			t.Fatal(err)
		}
	}
	depois, _ := s.PeriodosDaAcademia(ctx, cod)
	if len(antes) != 1 || len(depois) != 1 || jsonDe(antes[0]) != jsonDe(depois[0]) || depois[0].Limite != 220 || depois[0].ID != r.Periodo.ID {
		t.Fatalf("replay diferente:\nantes  %s\ndepois %s", jsonDe(antes), jsonDe(depois))
	}
}

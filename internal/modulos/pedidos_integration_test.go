package modulos_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	. "spuri/internal/modulos"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/handlers/finance"
)

// Contratação paga (Parte 10): testes de integração com o PostgreSQL e o
// finance.Service REAL, com o provedor (AppyPay) simulado no transporte HTTP.
// Cada teste usa uma academia nova.

// provedorSimulado responde como a AppyPay: cria cobranças pendentes e
// responde o estado que o teste definir.
type provedorSimulado struct {
	mu      sync.Mutex
	status  string
	criadas atomic.Int32
}

func (p *provedorSimulado) definir(s string) { p.mu.Lock(); p.status = s; p.mu.Unlock() }

func (p *provedorSimulado) RoundTrip(req *http.Request) (*http.Response, error) {
	p.mu.Lock()
	status := p.status
	p.mu.Unlock()
	body := ""
	switch {
	case strings.Contains(req.URL.Path, "/oauth2/token"):
		body = `{"access_token":"test-token","expires_in":3600}`
	case req.Method == http.MethodGet:
		id := strings.TrimPrefix(req.URL.EscapedPath(), "/v2.0/charges/")
		if id == req.URL.EscapedPath() || id == "" {
			id = req.URL.Query().Get("merchantTransactionId")
		}
		body = fmt.Sprintf(`{"payment":{"id":%q,"status":%q,"transactionEvents":[{"responseStatus":{"successful":true,"status":%q,"source":"GPO"}}]}}`, id, status, status)
	case strings.HasSuffix(req.URL.Path, "/qr-codes"):
		p.criadas.Add(1)
		body = fmt.Sprintf(`{"id":"qr-%s","responseStatus":{"successful":true,"status":"Pending","source":"GPO"},"qrCodeArr":"base64-qr"}`, uuid.NewString())
	case req.Method == http.MethodPost:
		p.criadas.Add(1)
		body = fmt.Sprintf(`{"id":"ch-%s","responseStatus":{"successful":true,"status":"Pending","source":"REF"},"reference":"123456789"}`, uuid.NewString())
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func ambientePedidos(t *testing.T) (*Servico, *db.Client, *finance.Service, *provedorSimulado) {
	t.Helper()
	s, c := ambiente(t)
	t.Setenv("ENV", "test")
	t.Setenv("APPYPAY_RESOURCE", "integration-resource")
	t.Setenv("JWT_SECRET", "test-only-secret-material-at-least-32")
	prov := &provedorSimulado{status: "Pending"}
	fin := finance.NewService(c)
	fin.SetHTTPClient(&http.Client{Transport: prov})
	if _, _, err := fin.ConfigureCredential(context.Background(), nil, finance.CredentialInput{ContextoTipo: finance.ContextoSpuri, Provedor: finance.ProvedorAppyPay,
		Credenciais: map[string]string{"client_id": "integration-client", "client_secret": "integration-secret", "gpo_method": "GPO_INTEGRATION", "ref_method": "REF_INTEGRATION"}},
		"integration-test", "sistema", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	return s, c, fin, prov
}

func pedidoGestao(id uuid.UUID, codigo, plano string, limite int, metodo string) EntradaContratacao {
	return EntradaContratacao{AcademiaID: id, CodigoAcademia: codigo, Modulo: GestaoAcademica, Plano: plano, Limite: limite, Metodo: metodo, Telefone: "923000000", IP: "127.0.0.1"}
}

func periodosPagos(t *testing.T, s *Servico, codigo, modulo string) int {
	t.Helper()
	ps, err := s.PeriodosDaAcademia(context.Background(), codigo)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, p := range ps {
		if p.Modulo == modulo && p.Origem == OrigemPlataforma && p.CanceladoEm == nil {
			n++
		}
	}
	return n
}

func TestContratacaoCriaPedidoECobrancaENaoAtivaAntesDoPagamento(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v, reaproveitado, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "ref"))
	if err != nil || reaproveitado {
		t.Fatalf("criar: %+v reaproveitado=%v err=%v", v, reaproveitado, err)
	}
	if v.Estado != EstadoPedidoAguardando || v.Valor != 360000 || v.Metodo != "REF" || v.Pagamento == nil || v.Pagamento.Status == "" {
		t.Fatalf("pedido sem os dados esperados: %+v pagamento=%+v", v, v.Pagamento)
	}
	if v.Limite == nil || *v.Limite != 500 || v.Modulo != GestaoAcademica || v.Plano != PlanoAnual {
		t.Fatalf("pedido sem módulo/plano/limite: %+v", v)
	}
	// A cobrança é do Spuri e liga a academia pagadora e o pedido.
	st, err := fin.EstadoDaCobrancaDeModulo(ctx, v.Pagamento.CobrancaID)
	if err != nil || st.AcademiaPagadora != cod || st.PedidoID != v.ID.String() || st.Valor != 360000 {
		t.Fatalf("cobrança sem metadados do pedido: %+v %v", st, err)
	}
	var ctxCobranca, acadCobranca string
	if err = c.DB().QueryRow(`SELECT contexto_tipo, COALESCE(codigo_academia,'') FROM financeiro_cobrancas WHERE id=$1`, v.Pagamento.CobrancaID).Scan(&ctxCobranca, &acadCobranca); err != nil {
		t.Fatal(err)
	}
	if ctxCobranca != finance.ContextoSpuri || acadCobranca != "" {
		t.Fatalf("a cobrança tem de nascer no contexto Spuri, sem academia: %q %q", ctxCobranca, acadCobranca)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); ativo {
		t.Fatal("o módulo ativou antes do pagamento")
	}
	// O FPP vê a cobrança na lista do contexto Spuri (a academia, que não é o
	// contexto, nunca a vê na lista de cobranças da academia).
	lista, err := fin.ListCobrancas(ctx, finance.ContextoSpuri, "", nil, nil, nil, nil, "", "", nil, 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	achou := false
	for _, cb := range lista.Cobrancas {
		if cb.ID == v.Pagamento.CobrancaID {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("a cobrança do pedido não aparece na lista do contexto spuri (%d cobranças)", len(lista.Cobrancas))
	}
	propria, err := fin.ListCobrancas(ctx, finance.ContextoAcademia, cod, nil, nil, nil, nil, "", "", nil, 50, 0)
	if err != nil || propria.Total != 0 {
		t.Fatalf("a cobrança do Spuri apareceu na lista da academia: %+v %v", propria, err)
	}
	// Cada criação é auditada.
	var n int
	if err = c.DB().Get(&n, `SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo=$1 AND entidade_id=$2`, EntidadeModuloPedido, v.ID.String()); err != nil || n < 2 {
		t.Fatalf("auditoria do pedido = %d, %v", n, err)
	}
}

func TestPagamentoConfirmadoAtivaUmaVezSoComOPrecoCongeladoNoPedido(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	prov.definir("Success")
	for i := 0; i < 3; i++ { // consulta repetida: idempotente
		got, err := s.ObterPedido(ctx, fin, cod, v.ID, true, "127.0.0.1")
		if err != nil || got.Estado != EstadoPedidoPago || got.AplicadoEm == nil {
			t.Fatalf("tentativa %d: %+v %v", i, got, err)
		}
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); !ativo {
		t.Fatal("o módulo não ativou depois do pagamento")
	}
	if n := periodosPagos(t, s, cod, GestaoAcademica); n != 1 {
		t.Fatalf("períodos pagos = %d, queria 1", n)
	}
	est, _ := s.Estado(ctx, cod, GestaoAcademica)
	if est.Limite != 500 || est.LimiteContratado != 500 {
		t.Fatalf("limite do período = %+v", est)
	}
	ps, _ := s.PeriodosDaAcademia(ctx, cod)
	for _, p := range ps {
		if p.Modulo == GestaoAcademica && (p.Valor != 360000 || p.PrecoFixo == nil || *p.PrecoFixo != 30000) {
			t.Fatalf("o período não congelou o preço do pedido (360000): %+v", p)
		}
	}
	// Chamar o efeito de novo (webhook + reconciliação) não soma prazo.
	for i := 0; i < 3; i++ {
		if _, aplicado, err := s.AplicarPagamento(ctx, fin, v.Pagamento.CobrancaID, "127.0.0.1"); err != nil || aplicado {
			t.Fatalf("reaplicação %d: aplicado=%v err=%v", i, aplicado, err)
		}
	}
	if n := periodosPagos(t, s, cod, GestaoAcademica); n != 1 {
		t.Fatalf("períodos pagos depois de reaplicar = %d", n)
	}
}

func TestPedidoIgualEReaproveitadoEDiferenteEConflitoAteCancelar(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v1, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	v2, reaproveitado, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil || !reaproveitado || v2.ID != v1.ID {
		t.Fatalf("o mesmo pedido tem de ser reaproveitado: %+v %v %v", v2, reaproveitado, err)
	}
	if n := prov.criadas.Load(); n != 1 {
		t.Fatalf("cobranças emitidas no provedor = %d, queria 1", n)
	}
	// Outro plano ou outro limite: conflito, com o pedido aberto.
	for _, outro := range []EntradaContratacao{pedidoGestao(id, cod, PlanoSemestral, 500, "REF"), pedidoGestao(id, cod, PlanoAnual, 1200, "REF"), pedidoGestao(id, cod, PlanoAnual, 500, "GPO")} {
		_, _, err = s.CriarContratacao(ctx, fin, outro)
		var pend *ErrPedidoPendente
		if !errors.As(err, &pend) || pend.Pedido == nil || pend.Pedido.ID != v1.ID {
			t.Fatalf("pedido diferente (%+v) devia dar ErrPedidoPendente, deu %v", outro, err)
		}
	}
	// Cancelar libera o módulo para um pedido novo.
	cancelado, err := s.CancelarPedido(ctx, fin, id, cod, v1.ID, "limite errado", "127.0.0.1")
	if err != nil || cancelado.Estado != EstadoPedidoCancelado {
		t.Fatalf("cancelar: %+v %v", cancelado, err)
	}
	if again, err := s.CancelarPedido(ctx, fin, id, cod, v1.ID, "", "127.0.0.1"); err != nil || again.Estado != EstadoPedidoCancelado {
		t.Fatalf("cancelar duas vezes é idempotente: %+v %v", again, err)
	}
	v3, reaproveitado, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 1200, "REF"))
	if err != nil || reaproveitado || v3.ID == v1.ID || v3.Valor != 30*1200*12 {
		t.Fatalf("pedido novo depois de cancelar: %+v %v %v", v3, reaproveitado, err)
	}
}

func TestCobrancaExpiradaLiberaOMóduloParaNovoPedido(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v1, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	prov.definir("Expired")
	v2, reaproveitado, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil || reaproveitado || v2.ID == v1.ID {
		t.Fatalf("depois de expirar nasce um pedido novo: %+v %v %v", v2, reaproveitado, err)
	}
	antigo, err := s.ObterPedido(ctx, fin, cod, v1.ID, false, "127.0.0.1")
	if err != nil || antigo.Estado != EstadoPedidoFalhou && antigo.Estado != EstadoPedidoExpirado {
		t.Fatalf("pedido expirado = %+v %v", antigo, err)
	}
}

func TestPagamentoDepoisDeExpirarAindaAtiva(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	prov.definir("Expired")
	if got, err := s.ObterPedido(ctx, fin, cod, v.ID, true, "127.0.0.1"); err != nil || got.Estado != EstadoPedidoExpirado {
		t.Fatalf("expirado = %+v %v", got, err)
	}
	// O dinheiro entrou mesmo assim: a consulta promove a cobrança para Success
	// e o pagamento ativa o módulo (o dinheiro entrou, o prazo da referência não
	// pode custar o módulo à academia).
	prov.definir("Success")
	got, err := s.ObterPedido(ctx, fin, cod, v.ID, true, "127.0.0.1")
	if err != nil || got.Estado != EstadoPedidoPago {
		t.Fatalf("pagamento depois de expirar = %+v %v", got, err)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); !ativo {
		t.Fatal("o módulo não ativou com o pagamento tardio")
	}
	if n := periodosPagos(t, s, cod, GestaoAcademica); n != 1 {
		t.Fatalf("períodos pagos = %d", n)
	}
}

func TestCobrancaCanceladaPorNosNaoAtivaMesmoPagaDepois(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CancelarPedido(ctx, fin, id, cod, v.ID, "", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	prov.definir("Success")
	_, _, _ = s.AplicarPagamento(ctx, fin, v.Pagamento.CobrancaID, "127.0.0.1")
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); ativo {
		t.Fatal("um pedido cancelado não pode ativar o módulo")
	}
}

func TestPedidoJaPagoNaoSeCancela(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	prov.definir("Success")
	// A academia tenta cancelar quando o pagamento já entrou: aplica e recusa.
	if _, err = s.CancelarPedido(ctx, fin, id, cod, v.ID, "", "127.0.0.1"); !errors.Is(err, ErrPedidoJaPago) {
		t.Fatalf("cancelar pedido pago = %v, queria ErrPedidoJaPago", err)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); !ativo {
		t.Fatal("o pagamento descoberto no cancelamento tem de ativar o módulo")
	}
	if _, err = s.CancelarPedido(ctx, fin, id, cod, v.ID, "", "127.0.0.1"); !errors.Is(err, ErrPedidoJaPago) {
		t.Fatalf("cancelar de novo = %v", err)
	}
}

func TestPedidoDeOutraAcademiaNaoApareceNemCancela(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	idB, codB := novaAcademia(t, c, "ativo")
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ObterPedido(ctx, fin, codB, v.ID, false, "127.0.0.1"); !errors.Is(err, ErrPedidoNaoEncontrado) {
		t.Fatalf("outra academia viu o pedido: %v", err)
	}
	if _, err = s.CancelarPedido(ctx, fin, idB, codB, v.ID, "", "127.0.0.1"); !errors.Is(err, ErrPedidoNaoEncontrado) {
		t.Fatalf("outra academia cancelou o pedido: %v", err)
	}
	if _, err = fin.ConsultarCobrancaDeModulo(ctx, v.Pagamento.CobrancaID, codB, "x", "academia", "127.0.0.1"); !errors.Is(err, finance.ErrNotFound) {
		t.Fatalf("outra academia consultou a cobrança: %v", err)
	}
	lista, total, err := s.ListarPedidos(ctx, fin, codB, 20, 0)
	if err != nil || total != 0 || len(lista) != 0 {
		t.Fatalf("lista da outra academia: %d %v", total, err)
	}
}

func TestCriacaoConcorrenteDoMesmoPedidoEmiteUmaCobrancaSo(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	var wg sync.WaitGroup
	ids := make(chan uuid.UUID, 6)
	erros := make(chan error, 6)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
			if err != nil {
				erros <- err
				return
			}
			ids <- v.ID
		}()
	}
	wg.Wait()
	close(ids)
	close(erros)
	for err := range erros {
		t.Fatalf("criação concorrente falhou: %v", err)
	}
	distintos := map[uuid.UUID]bool{}
	for v := range ids {
		distintos[v] = true
	}
	if len(distintos) != 1 {
		t.Fatalf("pedidos distintos = %d, queria 1", len(distintos))
	}
	if n := prov.criadas.Load(); n != 1 {
		t.Fatalf("cobranças emitidas no provedor = %d, queria 1", n)
	}
}

func TestMetodosGPOExigeTelefoneEGPOQRDevolveQRCode(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	in := pedidoGestao(id, cod, PlanoAnual, 500, "GPO")
	in.Telefone = " "
	if _, _, err := s.CriarContratacao(ctx, fin, in); !errors.Is(err, ErrTelefoneObrigatorio) {
		t.Fatalf("GPO sem telefone = %v", err)
	}
	if _, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "CARTAO")); !errors.Is(err, ErrMetodoInvalido) {
		t.Fatalf("método inválido = %v", err)
	}
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "gpo_qr"))
	if err != nil || v.Metodo != "GPO_QR" || v.Pagamento == nil || v.Pagamento.QRCode != "base64-qr" || v.Pagamento.Metodo != "GPO_QR" {
		t.Fatalf("GPO_QR = %+v %v", v, err)
	}
	// O QR continua disponível ao reabrir o pedido.
	got, err := s.ObterPedido(ctx, fin, cod, v.ID, false, "127.0.0.1")
	if err != nil || got.Pagamento == nil || got.Pagamento.QRCode != "base64-qr" {
		t.Fatalf("QR ao reabrir = %+v %v", got, err)
	}
	m, err := s.MetodosDePagamento(ctx, fin)
	if err != nil || !m.Configurado || strings.Join(m.Metodos, ",") != "GPO,GPO_QR,REF" {
		t.Fatalf("métodos do Spuri = %+v %v", m, err)
	}
}

func TestValidacoesDaContratacao(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	for i := 0; i < 3; i++ {
		novoEstudante(t, c, cod, "em_andamento")
	}
	if _, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 0, "REF")); !errors.Is(err, ErrLimiteInvalido) && !errors.Is(err, ErrLimiteAbaixoDosAtivos) {
		t.Fatalf("limite 0 = %v", err)
	}
	if _, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 2, "REF")); !errors.Is(err, ErrLimiteAbaixoDosAtivos) {
		t.Fatalf("limite abaixo dos ativos = %v", err)
	}
	if _, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, "demonstracao", 500, "REF")); err == nil {
		t.Fatal("a demonstração não se contrata")
	}
	in := pedidoGestao(id, cod, PlanoAnual, 500, "REF")
	in.Modulo = "inexistente"
	if _, _, err := s.CriarContratacao(ctx, fin, in); !errors.Is(err, ErrModuloDesconhecido) {
		t.Fatalf("módulo inexistente = %v", err)
	}
	var n int
	if err := c.DB().Get(&n, `SELECT COUNT(*) FROM modulos_pedidos WHERE codigo_academia = $1`, cod); err != nil || n != 0 {
		t.Fatalf("pedidos criados por pedidos inválidos = %d %v", n, err)
	}
}

func TestExcedenteCobrancaUnicaSomaLimiteSoDepoisDoPagamentoEUmaVez(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	// Sem Gestão Acadêmica paga em curso não há excedente a comprar.
	if _, _, err := s.CriarExcedente(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 100, Metodo: "REF", IP: "127.0.0.1"}); !errors.Is(err, ErrSemGestaoEmCurso) {
		t.Fatalf("sem gestão em curso = %v", err)
	}
	pr, _ := s.PrecosVigentes(ctx)
	cg, _ := CotarPlano(GestaoAcademica, PlanoAnual, 1200, pr)
	cf, _ := CotarPlano(Financas, PlanoAnual, 1200, pr)
	_, _ = s.Ativar(ctx, entrada(cod, GestaoAcademica, PlanoAnual, uuid.NewString(), cg))
	_, _ = s.Ativar(ctx, entrada(cod, Financas, PlanoAnual, uuid.NewString(), cf))

	if _, _, err := s.CriarExcedente(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 0, Metodo: "REF", IP: "127.0.0.1"}); !errors.Is(err, ErrQuantidadeInvalida) {
		t.Fatalf("quantidade 0 = %v", err)
	}
	v, _, err := s.CriarExcedente(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 100, Metodo: "REF", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	// Uma cobrança única: Gestão 30×100×12 + Finanças 15×100×12.
	if v.Tipo != PedidoExcedente || v.Valor != 36000+18000 || v.Quantidade == nil || *v.Quantidade != 100 {
		t.Fatalf("pedido de excedente = %+v", v)
	}
	if g, _ := s.Estado(ctx, cod, GestaoAcademica); g.Limite != 1200 {
		t.Fatalf("o limite subiu antes do pagamento: %+v", g)
	}
	// Mesmo pedido: reaproveitado; outra quantidade: conflito.
	if again, reap, err := s.CriarExcedente(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 100, Metodo: "REF", IP: "127.0.0.1"}); err != nil || !reap || again.ID != v.ID {
		t.Fatalf("excedente repetido: %+v %v %v", again, reap, err)
	}
	var pend *ErrPedidoPendente
	if _, _, err = s.CriarExcedente(ctx, fin, EntradaExcedente{AcademiaID: id, CodigoAcademia: cod, Quantidade: 50, Metodo: "REF", IP: "127.0.0.1"}); !errors.As(err, &pend) {
		t.Fatalf("outra quantidade enquanto há pedido aberto = %v", err)
	}
	prov.definir("Success")
	for i := 0; i < 3; i++ {
		got, err := s.ObterPedido(ctx, fin, cod, v.ID, true, "127.0.0.1")
		if err != nil || got.Estado != EstadoPedidoPago {
			t.Fatalf("tentativa %d: %+v %v", i, got, err)
		}
	}
	g, _ := s.Estado(ctx, cod, GestaoAcademica)
	f, _ := s.Estado(ctx, cod, Financas)
	if g.Limite != 1300 || g.LimiteContratado != 1200 || f.Limite != 1300 {
		t.Fatalf("E soma ao limite de cada módulo cobrado, uma vez só: gestão=%+v finanças=%+v", g, f)
	}
	got, _ := s.ObterPedido(ctx, fin, cod, v.ID, false, "127.0.0.1")
	var res ResultadoAplicacao
	if err := decodificarJSON(got.Resultado, &res); err != nil || len(res.LinhasAplicadas) != 2 || len(res.LinhasSemPeriodo) != 0 {
		t.Fatalf("resultado da aplicação = %+v %v", res, err)
	}
}

func TestValorDaCobrancaQueNaoConfereComOPedidoNaoAtiva(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.DB().Exec(`UPDATE modulos_pedidos SET valor = valor + 1 WHERE id = $1`, v.ID); err != nil {
		t.Fatal(err)
	}
	prov.definir("Success")
	if _, err = fin.ConsultarCobrancaDeModulo(ctx, v.Pagamento.CobrancaID, cod, "x", "academia", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.AplicarPagamento(ctx, fin, v.Pagamento.CobrancaID, "127.0.0.1"); !errors.Is(err, ErrPedidoDivergente) {
		t.Fatalf("valor divergente = %v", err)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); ativo {
		t.Fatal("valor divergente ativou o módulo")
	}
}

func TestCobrancaQueNaoEDeModuloNaoTemEfeitoDeModulo(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	_, cod := novaAcademia(t, c, "ativo")
	// Cobrança avulsa do Spuri (sem pedido): nada a aplicar.
	avulsa, err := fin.CreateCharge(ctx, finance.ChargeRequest{ContextoTipo: finance.ContextoSpuri, Amount: 100, Description: "Avulsa", PaymentMethod: "REF"}, "teste", "admin", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := fin.CobrancaEhDeModulo(ctx, avulsa.ID.String()); ok {
		t.Fatal("cobrança avulsa tratada como de módulo")
	}
	if p, aplicado, err := s.AplicarPagamento(ctx, fin, avulsa.ID, "127.0.0.1"); err != nil || aplicado || p != nil {
		t.Fatalf("cobrança avulsa: %+v %v %v", p, aplicado, err)
	}
	_ = cod
}

func TestListarPedidosPaginaOsMaisRecentesPrimeiro(t *testing.T) {
	s, c, fin, _ := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	a, _, _ := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if _, err := s.CancelarPedido(ctx, fin, id, cod, a.ID, "", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	b, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoSemestral, 300, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	lista, total, err := s.ListarPedidos(ctx, fin, cod, 1, 0)
	if err != nil || total != 2 || len(lista) != 1 || lista[0].ID != b.ID {
		t.Fatalf("página 1: total=%d %+v %v", total, lista, err)
	}
	lista, _, _ = s.ListarPedidos(ctx, fin, cod, 1, 1)
	if len(lista) != 1 || lista[0].ID != a.ID || lista[0].Estado != EstadoPedidoCancelado {
		t.Fatalf("página 2: %+v", lista)
	}
}

func decodificarJSON(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		return errors.New("sem resultado")
	}
	return json.Unmarshal(raw, dst)
}

// A ativação é idempotente pelo id da cobrança, não só pelo marcador do pedido:
// se o processo cai depois de gravar o período e antes de marcar o pedido como
// aplicado, a reaplicação (webhook, consulta ou reconciliação) não soma o prazo
// duas vezes.
func TestReaplicarDepoisDeQuedaAntesDoMarcadorNaoSomaPrazoDeNovo(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	for _, pedido := range []struct {
		nome string
		cria func() (*PedidoView, error)
	}{
		{"contratação", func() (*PedidoView, error) {
			v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
			return v, err
		}},
	} {
		v, err := pedido.cria()
		if err != nil {
			t.Fatal(err)
		}
		prov.definir("Success")
		if got, err := s.ObterPedido(ctx, fin, cod, v.ID, true, "127.0.0.1"); err != nil || got.Estado != EstadoPedidoPago {
			t.Fatalf("%s: %+v %v", pedido.nome, got, err)
		}
		fim1, _ := s.Estado(ctx, cod, GestaoAcademica)
		// Simula a queda: o ledger já tem o período, o pedido ficou sem marcador.
		if _, err = c.DB().Exec(`UPDATE modulos_pedidos SET aplicado_em = NULL, resultado = NULL WHERE id = $1`, v.ID); err != nil {
			t.Fatal(err)
		}
		if _, aplicado, err := s.AplicarPagamento(ctx, fin, v.Pagamento.CobrancaID, "127.0.0.1"); err != nil || !aplicado {
			t.Fatalf("%s: reaplicação = aplicado %v err %v", pedido.nome, aplicado, err)
		}
		if n := periodosPagos(t, s, cod, GestaoAcademica); n != 1 {
			t.Fatalf("%s: períodos pagos depois de reaplicar = %d, queria 1", pedido.nome, n)
		}
		s.InvalidarAcademia(cod)
		fim2, _ := s.Estado(ctx, cod, GestaoAcademica)
		if fim1.Fim == nil || fim2.Fim == nil || !fim1.Fim.Equal(*fim2.Fim) {
			t.Fatalf("%s: o prazo mudou ao reaplicar: %v -> %v", pedido.nome, fim1.Fim, fim2.Fim)
		}
	}
}

// Cobrança já gravada como paga (o webhook chegou) mas ainda não aplicada: o
// cancelamento não fecha nada, aplica o pagamento e recusa.
func TestCancelarPedidoComCobrancaJaPagaAplicaERecusa(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	v, _, err := s.CriarContratacao(ctx, fin, pedidoGestao(id, cod, PlanoAnual, 500, "REF"))
	if err != nil {
		t.Fatal(err)
	}
	prov.definir("Success")
	if est, err := fin.ConsultarCobrancaDeModulo(ctx, v.Pagamento.CobrancaID, cod, "x", "sistema", "127.0.0.1"); err != nil || !est.Paga() {
		t.Fatalf("a cobrança tinha de ficar paga: %+v %v", est, err)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); ativo {
		t.Fatal("ainda não foi aplicado")
	}
	if _, err = s.CancelarPedido(ctx, fin, id, cod, v.ID, "", "127.0.0.1"); !errors.Is(err, ErrPedidoJaPago) {
		t.Fatalf("cancelar com cobrança paga = %v, queria ErrPedidoJaPago", err)
	}
	if ativo, _ := s.ModuloAtivo(ctx, cod, GestaoAcademica); !ativo {
		t.Fatal("o pagamento já confirmado tinha de ser aplicado ao recusar o cancelamento")
	}
}

// Parte 47: a Facturação cobra por estudante, com o limite da Gestão Acadêmica.
// Comunicação (pacotes de SMS) não se contrata por plano: é a Parte 23.
func TestFacturacaoHerdaOLimiteDaGestao(t *testing.T) {
	s, c, fin, prov := ambientePedidos(t)
	ctx := context.Background()
	id, cod := novaAcademia(t, c, "ativo")
	ativarGestao(t, s, cod, PlanoAnual, 300)
	in := EntradaContratacao{AcademiaID: id, CodigoAcademia: cod, Modulo: Facturacao, Plano: PlanoTrimestral, Metodo: "REF", IP: "127.0.0.1"}
	v, _, err := s.CriarContratacao(ctx, fin, in)
	if err != nil {
		t.Fatal(err)
	}
	if v.Limite == nil || *v.Limite != 300 || v.Valor != 9000 {
		t.Fatalf("pedido = %+v", v)
	}
	prov.definir("Success")
	if got, err := s.ObterPedido(ctx, fin, cod, v.ID, true, "127.0.0.1"); err != nil || got.Estado != EstadoPedidoPago {
		t.Fatalf("pagamento: %+v %v", got, err)
	}
	if e, _ := s.Estado(ctx, cod, Facturacao); !e.Ativo || e.Limite != 300 {
		t.Fatalf("a Facturação: %+v", e)
	}
	// Comunicação não tem plano por período.
	in.Modulo = Comunicacao
	if _, _, err = s.CriarContratacao(ctx, fin, in); err == nil {
		t.Fatal("a Comunicação (pacotes de SMS) não se contrata por plano nesta parte")
	}
}

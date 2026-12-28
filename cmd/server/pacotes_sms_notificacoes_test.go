package main

// Plano 1, Partes 23, 24 e 25: cota de SMS e notificações académicas,
// financeiras e de serviços, contra PostgreSQL real.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/finance"
	"spuri/internal/handlers/assinaturas"
	"spuri/internal/modulos"
	"spuri/internal/notificacoes"
)

// correrNotificacoes vence já os atrasos e resumos e despacha a fila. Duas
// voltas: a primeira trata os factos, a segunda os resumos que eles criam.
func correrNotificacoes(t *testing.T, client *db.Client) {
	t.Helper()
	ctx := context.Background()
	s := notificacoes.Para(client)
	for range 2 {
		if _, err := client.DB().Exec(`UPDATE notificacoes_tarefas SET executar_em = now() WHERE estado = 'pendente'`); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ExecutarTarefasDevidas(ctx); err != nil {
			t.Fatal(err)
		}
	}
	for {
		n, err := s.ProcessarPendentes(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			return
		}
	}
}

func TestParte23PacotesDeSMS(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	prov := comProvedorDoSpuri(t, fx)
	mail := prepararEmail(t)
	email, _, _ := contactosDaAcademia(t, fx, true, true)
	codigo := fx.academia.CodigoAcademia
	compra := map[string]any{"modulo": modulos.Comunicacao, "plano": "basico", "metodo": "REF"}

	code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, compra)
	if code != http.StatusConflict || codigoDeErro(resp) != "gestao_academica_obrigatoria" {
		t.Fatalf("sem Gestão Acadêmica: %d %v", code, resp)
	}
	const cotacao = "/academia/modulos/cotacao?modulo=comunicacao&plano=basico"
	if code, resp = statusDe(t, fx, http.MethodGet, cotacao, fx.token, nil); code != http.StatusConflict {
		t.Fatalf("cotar sem Gestão Acadêmica: %d %v", code, resp)
	}
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoAnual, 100)
	if code, resp = statusDe(t, fx, http.MethodGet, cotacao, fx.token, nil); code != http.StatusOK {
		t.Fatalf("cotar o pacote: %d %v", code, resp)
	}
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token, compra)
	if code != http.StatusCreated || dadosDe(resp)["valor"] != float64(8800) {
		t.Fatalf("comprar pacote: %d %v", code, resp)
	}
	pedido := dadosDe(resp)["id"].(string)
	enviar := func(texto string) (int, map[string]any) {
		return statusDe(t, fx, http.MethodPost, "/comunicacao/mensagens", fx.token, map[string]any{"destinatario": "923000111", "conteudo": texto})
	}
	if code, resp = enviar("sem cota"); code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo {
		t.Fatalf("antes de pagar não há módulo: %d %v", code, resp)
	}
	prov.definir("Success")
	for range 2 { // repetir a consulta não credita outra vez
		code, resp = statusDe(t, fx, http.MethodGet, "/academia/modulos/pedidos/"+pedido+"?atualizar=true", fx.token, nil)
		if code != http.StatusOK || dadosDe(resp)["estado"] != modulos.EstadoPedidoPago {
			t.Fatalf("pagar: %d %v", code, resp)
		}
	}
	sms := prepararSMS(t, fx, true)
	saldo := func() int {
		return contar(t, fx, `SELECT saldo FROM sms_cotas WHERE dono = $1`, codigo)
	}
	if saldo() != 1000 {
		t.Fatalf("saldo depois de pagar = %d", saldo())
	}
	code, resp = statusDe(t, fx, http.MethodGet, "/academia/comunicacao/cota", fx.token, nil)
	if code != http.StatusOK || len(dadosDe(resp)["extrato"].([]any)) != 1 || len(dadosDe(resp)["pacotes"].([]any)) != 5 {
		t.Fatalf("cota e extrato: %d %v", code, resp)
	}
	if code, resp = enviar("ola"); code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("enviar: %d %v", code, resp)
	}
	if saldo() != 999 {
		t.Fatalf("o SMS enviado consome 1: %d", saldo())
	}
	// SMS que falha no envio não consome.
	sms.falhar = errors.New("provedor fora do ar")
	enviar("vai falhar")
	sms.falhar = nil
	if saldo() != 999 {
		t.Fatalf("o SMS falhado devolve a cota: %d", saldo())
	}
	// Dois segmentos com saldo 1: recusado sem consumir nem enviar.
	if _, err := fx.client.DB().Exec(`UPDATE sms_cotas SET saldo = 1 WHERE dono = $1`, codigo); err != nil {
		t.Fatal(err)
	}
	antes := len(sms.itens)
	if code, resp = enviar(strings.Repeat("a", 200)); code != http.StatusConflict || codigoDeErro(resp) != "cota_sms_insuficiente" {
		t.Fatalf("cota insuficiente: %d %v", code, resp)
	}
	if len(sms.itens) != antes || saldo() != 1 {
		t.Fatal("nada pode sair nem ser consumido")
	}
	enviar("ultima")
	if saldo() != 0 {
		t.Fatalf("saldo = %d", saldo())
	}
	if code, resp = enviar("depois"); code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo {
		t.Fatalf("cota esgotada desativa o módulo: %d %v", code, resp)
	}
	if code, resp = statusDe(t, fx, http.MethodGet, "/comunicacao/mensagens", fx.token, nil); code != http.StatusOK {
		t.Fatalf("o histórico continua consultável: %d %v", code, resp)
	}
	correrNotificacoes(t, fx.client)
	var esgotada int
	for _, m := range mail.para(email) {
		if strings.Contains(m.Assunto, "esgotada") {
			esgotada++
		}
	}
	if esgotada != 1 {
		t.Fatalf("evento 14: esperava 1 aviso de cota esgotada, veio %d", esgotada)
	}
}

func TestParte23CotaDoSpuriComCodigoPorEmail(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	cap := &capturaPrecos{}
	t.Cleanup(assinaturas.SubstituirEnviosParaTestes(cap, cap))
	criador := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, criador, "fpp", "FppDeTeste#123")
	gerenteID, _ := criarAdminParaTeste(t, fx, criador, "gerente", "GerenteTeste#123")
	token := tokenDe(t, fppID, "admin")
	const base = "/admin/comunicacao/cota-spuri"

	for _, outro := range []string{tokenDe(t, gerenteID, "admin"), fx.token} {
		if code, _ := statusDe(t, fx, http.MethodGet, base, outro, nil); code != http.StatusForbidden {
			t.Fatalf("só o FPP: %d", code)
		}
	}
	saldo := func() int {
		return contar(t, fx, `SELECT COALESCE((SELECT saldo FROM sms_cotas WHERE dono = 'spuri'), 0)`)
	}
	antes := saldo()
	if code, _ := statusDe(t, fx, http.MethodPost, base+"/solicitacoes", token, map[string]any{"pacote": "basico", "motivo": " "}); code != http.StatusBadRequest {
		t.Fatal("o motivo é obrigatório")
	}
	code, resp := statusDe(t, fx, http.MethodPost, base+"/solicitacoes", token, map[string]any{"pacote": "basico", "motivo": "compra de dezembro"})
	if code != http.StatusOK || saldo() != antes {
		t.Fatalf("pedir não credita: %d %v", code, resp)
	}
	sol := dadosDe(resp)["solicitacao_id"].(string)
	if code, _ = statusDe(t, fx, http.MethodPost, base+"/solicitacoes/"+sol+"/confirmar", token, map[string]any{"codigo": "000000"}); code == http.StatusOK {
		t.Fatal("código errado não credita")
	}
	for range 2 {
		code, resp = statusDe(t, fx, http.MethodPost, base+"/solicitacoes/"+sol+"/confirmar", token, map[string]any{"codigo": cap.codigos[len(cap.codigos)-1].codigo})
		if code != http.StatusOK {
			t.Fatalf("confirmar: %d %v", code, resp)
		}
	}
	if saldo() != antes+1000 {
		t.Fatalf("credita uma só vez: %d → %d", antes, saldo())
	}
	// O SMS de segurança sai mesmo sem cota e fica contado como excedente.
	sms := prepararSMS(t, fx, true)
	if _, err := fx.client.DB().Exec(`UPDATE sms_cotas SET saldo = 0 WHERE dono = 'spuri'`); err != nil {
		t.Fatal(err)
	}
	tel := novoTelefone()
	excedentes := contar(t, fx, `SELECT COUNT(*) FROM sms_cota_movimentos WHERE dono = 'spuri' AND tipo = 'excedente'`)
	if err := notificacoes.Para(fx.client).EnviarAgora(context.Background(), notificacoes.Mensagem{Evento: notificacoes.EvVerificacaoTelefone,
		Canal: notificacoes.CanalSMS, Destinatario: tel, Texto: "codigo", Ocorrencia: uuid.NewString()}); err != nil {
		t.Fatal(err)
	}
	if len(sms.para(tel)) != 1 || contar(t, fx, `SELECT COUNT(*) FROM sms_cota_movimentos WHERE dono = 'spuri' AND tipo = 'excedente'`) != excedentes+1 {
		t.Fatal("o SMS de segurança do Spuri nunca é bloqueado")
	}
}

func TestParte24NotasEFaltasNumSoResumoSemanalPorEmail(t *testing.T) {
	fx := setupRegistrosCorrecaoIntegration(t)
	mail := prepararEmail(t)
	var id uuid.UUID
	var nome string
	if err := fx.client.DB().QueryRow(`SELECT id, nome FROM projection_estudantes WHERE codigo_estudante = $1`, fx.codigoAlunoSuperior).Scan(&id, &nome); err != nil {
		t.Fatal(err)
	}
	email := "aluno-" + uuid.NewString()[:12] + "@spuri.test"
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO estudante_cadastro (estudante_id, telefone, email) VALUES ($1, $3, $2) ON CONFLICT (estudante_id) DO UPDATE SET email = $2`, []any{id, email, novoTelefone()}},
		{`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash, email_verificado) VALUES ('estudante', $1, 'hash', TRUE)
			ON CONFLICT (conta_tipo, conta_id) DO UPDATE SET email_verificado = TRUE`, []any{id}},
		{`INSERT INTO projection_faltas_configuracao (codigo_academia, limite_faltas_por_periodo, reprovacao_por_faltas, atualizado_por, atualizado_em, version)
			VALUES ($1, 2, FALSE, $2, now(), 1)`, []any{fx.academia.CodigoAcademia, fx.academia.ID}},
	} {
		if _, err := fx.client.DB().Exec(q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	carregado, err := fx.repository.Load(id, "Estudante")
	if err != nil {
		t.Fatal(err)
	}
	agg := carregado.(*aggregates.Estudante)
	ano := "1_ano_superior"
	if err := agg.RegistrarNota(fx.academia.CodigoAcademia, "2026", ano, "1_semestre", fx.materiaSuperiorID, aggregates.TipoSuperior,
		"exame_final", 14, nil, []string{"exame_final"}, []string{"1_semestre", "2_semestre"}, fx.academia.ID, 20); err != nil {
		t.Fatal(err)
	}
	if err := agg.RegistrarFalta(fx.academia.CodigoAcademia, "2026", ano, "1_semestre", time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC),
		fx.materiaSuperiorID, 3, nil, fx.academia.ID, []string{"1_semestre", "2_semestre"}, aggregates.MaxQuantidadeFaltasPadrao); err != nil {
		t.Fatal(err)
	}
	if err := fx.repository.SaveWithAudit(agg, db.AuditContext{UserID: fx.academia.ID.String(), UserType: "academia", IP: "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	reconstruirNotasEFaltas(t, fx)

	// Antes da sexta-feira só existe a tarefa do resumo: nada de notas ou faltas sai.
	s := notificacoes.Para(fx.client)
	if _, err := fx.client.DB().Exec(`UPDATE notificacoes_tarefas SET executar_em = now() WHERE estado = 'pendente' AND tipo = 'facto'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExecutarTarefasDevidas(context.Background()); err != nil {
		t.Fatal(err)
	}
	var tarefas int
	var quando time.Time
	if err := fx.client.DB().QueryRow(`SELECT COUNT(DISTINCT t.chave), MIN(t.executar_em) FROM notificacoes_tarefas t
		JOIN notificacoes_resumo_itens i ON i.tarefa_chave = t.chave WHERE i.destinatario = $1`, email).Scan(&tarefas, &quando); err != nil {
		t.Fatal(err)
	}
	luanda := quando.In(time.FixedZone("WAT", 3600))
	if tarefas != 1 || luanda.Weekday() != time.Friday || luanda.Hour() != 18 {
		t.Fatalf("notas e faltas num só resumo, sexta às 18h: %d tarefas, %s", tarefas, luanda)
	}
	correrNotificacoes(t, fx.client)
	var resumo, limite []string
	for _, m := range mail.para(email) {
		switch {
		case strings.Contains(m.Assunto, "Resumo semanal de notas e faltas"):
			resumo = append(resumo, m.Texto)
		case strings.Contains(m.Assunto, "Limite de faltas ultrapassado"):
			limite = append(limite, m.Texto)
		default:
			t.Fatalf("e-mail inesperado: %q", m.Assunto)
		}
	}
	if len(resumo) != 1 || !strings.Contains(resumo[0], "exame final: 14") || !strings.Contains(resumo[0], "3 falta(s) em 10/03/2026") {
		t.Fatalf("resumo: %q", resumo)
	}
	if len(limite) != 1 {
		t.Fatalf("aviso do limite de faltas: %q", limite)
	}
	if n := contar(t, &turmaVinculoFixture{client: fx.client}, `SELECT COUNT(*) FROM projection_mensagens_comunicacao WHERE canal = 'sms' AND evento IN (21, 22, 23, 24)`); n != 0 {
		t.Fatalf("notas e faltas nunca saem por SMS (%d)", n)
	}
}

// Corre os factos gravados por TODA a suíte: nenhum tratador pode falhar com os
// payloads reais, e o que foi enviado cobre os eventos financeiros e de serviços.
func TestZZPartes24e25TodosOsFactosDaSuiteSaoTratados(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	prepararEmail(t)
	correrNotificacoes(t, fx.client)
	var tipo, erro string
	err := fx.client.DB().QueryRow(`SELECT l.event_type, t.ultimo_erro FROM notificacoes_tarefas t
		JOIN spuri_ledger l ON l.event_id::text = t.parametros->>'evento_id'
		WHERE t.tipo = 'facto' AND t.ultimo_erro IS NOT NULL LIMIT 1`).Scan(&tipo, &erro)
	if err == nil {
		t.Fatalf("facto %s falhou: %s", tipo, erro)
	}
	rows, err := fx.client.DB().Query(`SELECT evento, COUNT(*) FROM projection_mensagens_comunicacao WHERE evento >= 21 GROUP BY 1 ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var e, n int
		if err := rows.Scan(&e, &n); err != nil {
			t.Fatal(err)
		}
		t.Logf("evento %d: %d mensagens", e, n)
	}
}

func TestParte25AvisosFinanceirosEDeServicosPorEmail(t *testing.T) {
	fx := setupRegistrosCorrecaoIntegration(t)
	mail := prepararEmail(t)
	codigo := fx.academia.CodigoAcademia
	emailAcademia, _, _ := contactosDaAcademia(t, &turmaVinculoFixture{client: fx.client, academia: fx.academia}, true, true)
	var id uuid.UUID
	if err := fx.client.DB().QueryRow(`SELECT id FROM projection_estudantes WHERE codigo_estudante = $1`, fx.codigoAlunoSuperior).Scan(&id); err != nil {
		t.Fatal(err)
	}
	email := "pagador-" + uuid.NewString()[:12] + "@spuri.test"
	if _, err := fx.client.DB().Exec(`INSERT INTO estudante_cadastro (estudante_id, telefone, email) VALUES ($1, $2, $3)
		ON CONFLICT (estudante_id) DO UPDATE SET email = $3`, id, novoTelefone(), email); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash, email_verificado) VALUES ('estudante', $1, 'hash', TRUE)
		ON CONFLICT (conta_tipo, conta_id) DO UPDATE SET email_verificado = TRUE`, id); err != nil {
		t.Fatal(err)
	}
	audit := db.AuditContext{UserID: fx.academia.ID.String(), UserType: "academia", IP: "127.0.0.1"}
	gravar := func(agg aggregates.Aggregate) {
		t.Helper()
		if err := fx.repository.SaveWithAudit(agg, audit); err != nil {
			t.Fatal(err)
		}
	}
	// Cada facto com o formato que o financeiro grava no ledger.
	facto := func(tipo string, extra map[string]any) {
		t.Helper()
		f := aggregates.NewFinanceiro()
		p := map[string]any{"charge_id": f.ID.String(), "merchant_transaction_id": "T" + f.ID.String()[:14], "provedor": "APPYPAY", "codigo_academia": codigo, "codigo_estudante": fx.codigoAlunoSuperior,
			"contexto_tipo": "academia", "amount": 1500.0, "description": "Propina", "payment_method": "REF"}
		for k, v := range extra {
			p[k] = v
		}
		f.Registrar(tipo, p)
		gravar(f)
	}
	ref := map[string]any{"entidade": "00123", "numero": "123456789"}
	facto("CobrancaCriada", map[string]any{"status": "Pending", "referencia": ref})
	facto("CobrancaCriada", map[string]any{"status": "Pending", "referencia": ref, "payment_method": "GPO"})
	facto("CobrancaCancelada", map[string]any{"status": "cancelada"})
	facto("CobrancaCancelada", map[string]any{"status": "cancelada", "substituida": true})
	facto("CobrancaPagamentoExternoRegistrado", map[string]any{"status": "Success", "pagamento_externo": true})
	facto("CobrancaConsultada", map[string]any{"status": "Success"})
	facto("CobrancaConflitoPosCancelamento", map[string]any{"status": "cancelada"})
	// Credenciais: pelo serviço real, para o evento ter o formato completo.
	t.Setenv("APPYPAY_RESOURCE", "integration-resource")
	t.Setenv("JWT_SECRET", "test-only-secret-material-at-least-32")
	if _, _, err := finance.NewService(fx.client).ConfigureCredential(context.Background(), nil, finance.CredentialInput{
		ContextoTipo: "academia", CodigoAcademia: codigo, Provedor: finance.ProvedorAppyPay,
		Credenciais: map[string]string{"client_id": "c", "client_secret": "s", "gpo_method": "GPO_INTEGRATION", "ref_method": "REF_INTEGRATION"}},
		fx.academia.ID.String(), "academia", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	facto("ObrigacaoMensalidadeAnulada", map[string]any{"mes": 9, "ano_letivo": "2025_2026"})
	facto("ObrigacaoMensalidadeAnulada", map[string]any{"mes": 10, "ano_letivo": "2025_2026"})

	s := aggregates.NewSolicitacaoServicoExtra()
	s.ID = uuid.New()
	s.RaiseEvent(&aggregates.SolicitacaoServicoExtraCriadaEvent{
		BaseEvent:      aggregates.BaseEvent{EventType: "SolicitacaoServicoExtraCriada", AggregateID: s.ID},
		ServicoExtraID: uuid.New(), CodigoAcademia: codigo, CodigoEstudante: fx.codigoAlunoSuperior, CreatedAt: time.Now()})
	gravar(s)

	correrNotificacoes(t, fx.client)
	textos := func(destino string) map[string][]string {
		out := map[string][]string{}
		for _, m := range mail.para(destino) {
			out[m.Assunto] = append(out[m.Assunto], m.Texto)
		}
		return out
	}
	aluno, academia := textos(email), textos(emailAcademia)
	for assunto, trecho := range map[string]string{
		"Referência para pagamento - Spuri":           "Referência: 123456789",
		"Cobrança não concluída - Spuri":              "foi cancelada",
		"Pagamento registado - Spuri":                 "1500.00 Kz",
		"Mensalidades anuladas ou reativadas - Spuri": "mês 10 (2025/2026) anulada",
	} {
		if got := aluno[assunto]; len(got) != 1 || !strings.Contains(got[0], trecho) {
			t.Errorf("estudante, %q: %q", assunto, got)
		}
	}
	// Nada de recibo duplicado (evento 30), nem aviso de GPO ou de substituição.
	if len(aluno) != 4 {
		t.Errorf("assuntos do estudante: %v", aluno)
	}
	for _, assunto := range []string{"Pagamento depois do cancelamento - Spuri", "Credenciais de pagamento alteradas - Spuri", "Novas solicitações de serviço - Spuri"} {
		if len(academia[assunto]) != 1 {
			t.Errorf("academia, %q: %v", assunto, academia)
		}
	}
}

func TestParte23EnviosSimultaneosNaoGastamAMesmaCota(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	ctx := context.Background()
	dono := "C" + uuid.NewString()[:12]
	tx := func(fn func(*sqlx.Tx) (bool, error)) bool {
		x, err := fx.client.DB().BeginTxx(ctx, nil)
		if err != nil {
			t.Error(err)
			return false
		}
		defer func() { _ = x.Rollback() }()
		ok, err := fn(x)
		if err == nil {
			err = x.Commit()
		}
		if err != nil {
			t.Error(err)
		}
		return ok
	}
	credito := cotasms.Credito{Dono: dono, Quantidade: 5, Referencia: uuid.NewString()}
	if !tx(func(x *sqlx.Tx) (bool, error) { return cotasms.Creditar(ctx, x, credito) }) ||
		tx(func(x *sqlx.Tx) (bool, error) { return cotasms.Creditar(ctx, x, credito) }) {
		t.Fatal("o mesmo pagamento credita uma só vez")
	}
	var passaram atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if tx(func(x *sqlx.Tx) (bool, error) { return cotasms.Consumir(ctx, x, dono, 1, uuid.NewString()) }) {
				passaram.Add(1)
			}
		}()
	}
	wg.Wait()
	cota, err := cotasms.Saldo(ctx, fx.client.DB(), dono)
	if err != nil || passaram.Load() != 5 || cota.Saldo != 0 {
		t.Fatalf("passaram %d, saldo %d, %v", passaram.Load(), cota.Saldo, err)
	}
}

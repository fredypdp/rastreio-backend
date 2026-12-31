package main

// Plano 1, Parte 23 (correções): o saldo do Spuri vem do provedor, todo SMS
// pago pelo Spuri exige saldo, a unidade é o SMS e a GoSMS é o padrão.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"spuri/internal/notificacoes"
)

func reporSaldoDeSMS(t *testing.T, fx *turmaVinculoFixture) {
	t.Helper()
	for _, q := range []string{
		`UPDATE sms_saldo_provedor SET disponivel = NULL, postpaid = FALSE, lido_em = NULL, total_enviados = 0, marca_leitura = 0,
			carregamentos = '[]', base_alerta = 0, alerta_baixo = FALSE, alerta_zero = FALSE, alerta_cobertura = FALSE, alerta_postpaid = FALSE`,
		`DELETE FROM sms_reservas`,
		`UPDATE sms_cotas SET saldo = 0`,
		`UPDATE projection_mensagens_comunicacao SET status = 'falhou' WHERE status = 'pendente'`,
		`DELETE FROM notificacoes_tarefas WHERE tipo = 'cota_sms'`,
	} {
		if _, err := fx.client.DB().Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

type provedorDeSaldo struct {
	mu         sync.Mutex
	disponivel int64
	postpaid   bool
	falha      error
}

func (p *provedorDeSaldo) definir(n int64, postpaid bool, falha error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.disponivel, p.postpaid, p.falha = n, postpaid, falha
}

func (p *provedorDeSaldo) consultar(context.Context) (notificacoes.SaldoNoProvedor, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.falha != nil {
		return notificacoes.SaldoNoProvedor{}, p.falha
	}
	return notificacoes.SaldoNoProvedor{Disponivel: p.disponivel, Postpaid: p.postpaid,
		Carregamentos: []json.RawMessage{json.RawMessage(`{"valor":1,"campo_novo":{"a":1}}`)}}, nil
}

func TestParte23SaldoDoSpuriVemDoProvedor(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	// Instalação sem padrão definido fica com a GoSMS.
	var padrao string
	if err := fx.client.DB().QueryRow(`SELECT COALESCE(provedor_padrao, '') FROM projection_comunicacao_config WHERE id = 1`).Scan(&padrao); err != nil || padrao != "GOSMS" {
		t.Fatalf("provedor padrão = %q %v", padrao, err)
	}
	mail := prepararEmail(t)
	sms := prepararSMS(t, fx, true)
	prov := &provedorDeSaldo{}
	t.Cleanup(notificacoes.SubstituirSaldoSMSParaTeste(prov.consultar))
	reporSaldoDeSMS(t, fx)
	t.Cleanup(func() { reporSaldoDeSMS(t, fx) })

	criador := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, criador, "fpp", "FppDeTeste#123")
	gerenteID, _ := criarAdminParaTeste(t, fx, criador, "gerente", "GerenteTeste#123")
	token := tokenDe(t, fppID, "admin")
	var emailFpp string
	if err := fx.client.DB().QueryRow(`SELECT email FROM projection_admins WHERE id = $1`, fppID).Scan(&emailFpp); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash, email_verificado) VALUES ('admin', $1, 'hash', TRUE)
		ON CONFLICT (conta_tipo, conta_id) DO UPDATE SET email_verificado = TRUE`, fppID); err != nil {
		t.Fatal(err)
	}
	const base = "/admin/comunicacao/cota-spuri"
	ler := func() map[string]any {
		t.Helper()
		code, resp := statusDe(t, fx, http.MethodGet, base, token, nil)
		if code != http.StatusOK {
			t.Fatalf("saldo: %d %v", code, resp)
		}
		return dadosDe(resp)
	}
	enviar := func() error {
		return notificacoes.Para(fx.client).EnviarAgora(context.Background(), notificacoes.Mensagem{Evento: notificacoes.EvVerificacaoTelefone,
			Canal: notificacoes.CanalSMS, Destinatario: novoTelefone(), Texto: strings.Repeat("a", 400), Ocorrencia: uuid.NewString()})
	}

	// Sem leitura nenhuma não se envia, e a recuperação pública não revela contas.
	prov.definir(0, false, errors.New("provedor fora do ar"))
	if err := enviar(); err == nil || sms.total() != 0 {
		t.Fatalf("sem leitura não sai: %v", err)
	}
	_, telAcademia, _ := contactosDaAcademia(t, fx, true, true)
	for _, id := range []string{telAcademia, "999999999"} {
		code, _ := statusDe(t, fx, http.MethodPost, "/telefone/recuperar-senha/solicitar", "", map[string]any{"identificador": id})
		if code != http.StatusServiceUnavailable {
			t.Fatalf("sem saldo a resposta é a mesma para todos: %d", code)
		}
	}

	for _, outro := range []string{tokenDe(t, gerenteID, "admin"), fx.token} {
		if code, _ := statusDe(t, fx, http.MethodGet, base, outro, nil); code != http.StatusForbidden {
			t.Fatalf("só o FPP: %d", code)
		}
	}
	// Os movimentos antigos continuam legíveis; o registo manual deixou de existir.
	if _, err := fx.client.DB().Exec(`INSERT INTO sms_cota_movimentos (id, dono, tipo, quantidade, saldo_apos, referencia)
		VALUES (gen_random_uuid(), 'spuri', 'excedente', 1, 0, 'antigo')`); err != nil {
		t.Fatal(err)
	}
	if code, _ := statusDe(t, fx, http.MethodPost, base+"/solicitacoes", token, map[string]any{"pacote": "basico", "motivo": "x"}); code != http.StatusNotFound {
		t.Fatalf("a rota de registo manual foi retirada: %d", code)
	}
	prov.definir(100, false, nil)
	d := ler()
	if d["saldo_provedor"] != float64(100) || d["disponivel_spuri"] != float64(100) || d["consulta_falhou"] != false ||
		len(d["carregamentos"].([]any)) != 1 || len(d["extrato"].([]any)) == 0 {
		t.Fatalf("tela do FPP: %v", d)
	}

	// 10% do que havia depois do último carregamento, e zero.
	prov.definir(10, false, nil)
	ler()
	prov.definir(0, false, nil)
	ler()
	if err := enviar(); err == nil {
		t.Fatal("com saldo zero não sai")
	}
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
		WHERE status = 'nao_enviada' AND detalhes_tentativas->0->>'erro_codigo' = $1 AND canal = 'sms'`, notificacoes.MotivoSemSaldo); n == 0 {
		t.Fatal("o que não saiu fica registado com o motivo")
	}

	// Falha da consulta: vale a última leitura menos os envios feitos depois.
	prov.definir(3, false, nil)
	ler()
	prov.definir(0, false, errors.New("fora do ar"))
	antes := sms.total()
	for i := range 3 {
		if err := enviar(); err != nil {
			t.Fatalf("envio %d com a última leitura: %v", i, err)
		}
	}
	if err := enviar(); err == nil || sms.total() != antes+3 {
		t.Fatalf("a quarta mensagem não tem saldo: %v (%d)", err, sms.total()-antes)
	}
	if d = ler(); d["saldo_provedor"] != float64(0) || d["consulta_falhou"] != true {
		t.Fatalf("depois de três envios: %v", d)
	}

	// Envios simultâneos não gastam o mesmo saldo.
	prov.definir(5, false, nil)
	ler()
	prov.definir(0, false, errors.New("fora do ar"))
	var passaram atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if enviar() == nil {
				passaram.Add(1)
			}
		}()
	}
	wg.Wait()
	if passaram.Load() != 5 {
		t.Fatalf("com saldo 5 passaram %d", passaram.Load())
	}

	// Academia: precisa da cota dela E de saldo no provedor; o Spuri não gasta o
	// que as academias têm por usar.
	codigo := fx.academia.CodigoAcademia
	if _, err := fx.client.DB().Exec(`INSERT INTO sms_cotas (dono, saldo, base_alerta) VALUES ($1, 20, 20)
		ON CONFLICT (dono) DO UPDATE SET saldo = 20`, codigo); err != nil {
		t.Fatal(err)
	}
	cota := func() int { return contar(t, fx, `SELECT saldo FROM sms_cotas WHERE dono = $1`, codigo) }
	mensagem := map[string]any{"destinatario": "923000222", "conteudo": "aviso da academia"}
	prov.definir(0, false, nil)
	ler()
	antes = sms.total()
	if code, resp := statusDe(t, fx, http.MethodPost, "/comunicacao/mensagens", fx.token, mensagem); code != http.StatusServiceUnavailable ||
		sms.total() != antes || cota() != 20 {
		t.Fatalf("sem saldo no provedor: %d %v (cota %d)", code, resp, cota())
	}
	prov.definir(5, false, nil)
	if d = ler(); d["reservado_academias"] != float64(20) || d["disponivel_spuri"] != float64(-15) {
		t.Fatalf("reservado às academias: %v", d)
	}
	if err := enviar(); err == nil {
		t.Fatal("o Spuri não usa o saldo reservado às academias")
	}
	if code, resp := statusDe(t, fx, http.MethodPost, "/comunicacao/mensagens", fx.token, mensagem); code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("a academia envia o que comprou: %d %v", code, resp)
	}
	if cota() != 19 {
		t.Fatalf("cota = %d", cota())
	}

	// Conta pós-paga: parar e avisar.
	reporSaldoDeSMS(t, fx)
	prov.definir(100, true, nil)
	ler()
	if err := enviar(); err == nil {
		t.Fatal("conta pós-paga não envia até haver decisão")
	}

	// Os avisos ao FPP, um por cruzamento.
	reporSaldoDeSMS(t, fx)
	prov.definir(100, false, nil)
	ler()
	for _, n := range []int64{10, 9, 0, 0} {
		prov.definir(n, false, nil)
		ler()
	}
	if _, err := fx.client.DB().Exec(`UPDATE sms_cotas SET saldo = 20 WHERE dono = $1`, codigo); err != nil {
		t.Fatal(err)
	}
	prov.definir(5, false, nil)
	ler()
	ler()
	mail.mu.Lock()
	mail.itens = nil
	mail.mu.Unlock()
	correrNotificacoes(t, fx.client)
	assuntos := map[string]int{}
	for _, m := range mail.para(emailFpp) {
		assuntos[m.Assunto]++
	}
	for _, a := range []string{"Saldo de SMS do Spuri baixo", "Saldo de SMS do Spuri esgotado", "Instituições com mais SMS do que o saldo no provedor - Spuri"} {
		if assuntos[a] != 1 {
			t.Errorf("aviso %q: %d (%v)", a, assuntos[a], assuntos)
		}
	}

	// A Ziett não tem rota de saldo.
	if code, resp := statusDe(t, fx, http.MethodPut, "/admin/comunicacao/provedor-padrao", token, map[string]any{"provedor_padrao": "ZIETT"}); code != http.StatusBadRequest {
		t.Fatalf("Ziett como padrão: %d %v", code, resp)
	}
	if code, resp := statusDe(t, fx, http.MethodPost, "/integracoes/ziett/mensagens/teste", token, map[string]any{}); code != http.StatusServiceUnavailable ||
		codigoDeErro(resp) != "ziett_sem_saldo" {
		t.Fatalf("rota de teste da Ziett: %d %v", code, resp)
	}
}

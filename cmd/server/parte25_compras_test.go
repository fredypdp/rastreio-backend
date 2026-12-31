package main

// Plano 2, Parte 25 (evento 44): os administradores ativos com e-mail verificado
// são avisados por e-mail quando uma cobrança do Spuri é PAGA, uma vez por
// cobrança e destinatário. Sem envios reais: o Brevo é um servidor de teste.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/finance"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/assinaturas"
	"spuri/internal/modulos"
)

const assuntoDaCompra = "Compra de uma instituição - Spuri"

func comprasAvisadas(mail *capturaEmails, destino string) (textos []string) {
	for _, m := range mail.para(destino) {
		if m.Assunto == assuntoDaCompra {
			textos = append(textos, m.Texto)
		}
	}
	return textos
}

func contemTodos(t *testing.T, texto string, trechos ...string) {
	t.Helper()
	for _, trecho := range trechos {
		if !strings.Contains(texto, trecho) {
			t.Errorf("o e-mail devia conter %q:\n%s", trecho, texto)
		}
	}
}

func webhookDePagamento(t *testing.T, fx *turmaVinculoFixture, merchantID string) {
	t.Helper()
	var credencial uuid.UUID
	if err := fx.client.DB().QueryRow(`SELECT id FROM financeiro_credenciais_provedor WHERE contexto_tipo = 'spuri' AND provedor = $1`,
		finance.ProvedorAppyPay).Scan(&credencial); err != nil {
		t.Fatal(err)
	}
	segredo, err := apoio.FinanceiroService.WebhookSecret(context.Background(), credencial)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/webhooks/appypay/ref", bytes.NewBufferString(fmt.Sprintf(
		`{"merchantTransactionId":%q,"responseStatus":{"successful":true,"status":"Success","source":"REF"}}`, merchantID)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Spuri-Webhook-Secret", segredo)
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	if rec.Code >= 300 {
		t.Fatalf("webhook: %d %s", rec.Code, rec.Body.String())
	}
}

func TestParte25AdministradoresSaoAvisadosDaCompraPaga(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	prov := comProvedorDoSpuri(t, fx)
	mail := prepararEmail(t)
	t.Setenv("FRONTEND_URL", "https://painel.spuri.test/")
	academiaEmail, _, _ := contactosDaAcademia(t, fx, true, true)

	criador := criarAdminCriador(t, fx)
	_, fpp := criarAdminParaTeste(t, fx, criador, "fpp", "FppDeTeste#123")
	_, adm := criarAdminParaTeste(t, fx, criador, "adm", "AdmDeTeste#123")
	_, gerente := criarAdminParaTeste(t, fx, criador, "gerente", "GerenteTeste#123")
	inativoID, inativo := criarAdminParaTeste(t, fx, criador, "adm", "AdmInativo#123")
	porVerificarID, porVerificar := criarAdminParaTeste(t, fx, criador, "adm", "AdmSemEmail#123")
	if _, err := fx.client.DB().Exec(`UPDATE projection_admins SET status = 'inativo' WHERE id = $1`, inativoID); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET email_verificado = FALSE WHERE conta_tipo = 'admin' AND conta_id = $1`, porVerificarID); err != nil {
		t.Fatal(err)
	}
	ativos := []string{fpp, adm, gerente}

	code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token,
		map[string]any{"modulo": modulos.GestaoAcademica, "plano": modulos.PlanoAnual, "limite": 500, "metodo": "REF"})
	if code != http.StatusCreated {
		t.Fatalf("contratar: %d %v", code, resp)
	}
	pedidoID := dadosDe(resp)["id"].(string)
	var cobranca, merchant string
	if err := fx.client.DB().QueryRow(`SELECT c.id::text, c.merchant_transaction_id FROM modulos_pedidos p
		JOIN financeiro_cobrancas c ON c.id = p.cobranca_id WHERE p.id = $1::uuid`, pedidoID).Scan(&cobranca, &merchant); err != nil {
		t.Fatal(err)
	}

	// Criar a cobrança não avisa ninguém.
	correrNotificacoes(t, fx.client)
	for _, destino := range ativos {
		if got := comprasAvisadas(mail, destino); len(got) != 0 {
			t.Fatalf("aviso antes do pagamento: %v", got)
		}
	}

	// O webhook chega duas vezes e a academia ainda consulta o pedido.
	prov.definir("Success")
	webhookDePagamento(t, fx, merchant)
	webhookDePagamento(t, fx, merchant)
	if code, resp = statusDe(t, fx, http.MethodGet, "/academia/modulos/pedidos/"+pedidoID+"?atualizar=true", fx.token, nil); code != http.StatusOK || dadosDe(resp)["estado"] != modulos.EstadoPedidoPago {
		t.Fatalf("pedido depois do webhook: %d %v", code, resp)
	}
	correrNotificacoes(t, fx.client)

	// Um segundo facto de sucesso da mesma cobrança (como o de uma nova consulta)
	// não repete o aviso: a chave é a cobrança, não o evento.
	var payload []byte
	if err := fx.client.DB().QueryRow(`SELECT payload FROM spuri_ledger WHERE event_type = 'CobrancaConsultada'
		AND payload->>'charge_id' = $1 AND lower(payload->>'status') = 'success' LIMIT 1`, cobranca).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var repetido map[string]any
	if err := json.Unmarshal(payload, &repetido); err != nil {
		t.Fatal(err)
	}
	// No MESMO agregado, como faz uma nova consulta: um agregado novo com o
	// mesmo merchant_transaction_id impediria a reconstrução da projeção.
	facto, err := fx.repository.Load(uuid.MustParse(cobranca), "Financeiro")
	if err != nil {
		t.Fatal(err)
	}
	facto.(*aggregates.Financeiro).Registrar("CobrancaConsultada", repetido)
	if err := fx.repository.SaveWithAudit(facto, db.AuditContext{UserID: fx.academia.ID.String(), UserType: "academia", IP: "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	correrNotificacoes(t, fx.client)

	for _, destino := range ativos {
		got := comprasAvisadas(mail, destino)
		if len(got) != 1 {
			t.Fatalf("%s: esperava 1 aviso, veio %d %v", destino, len(got), got)
		}
		contemTodos(t, got[0], fx.academia.CodigoAcademia, "Módulo Gestão Acadêmica, plano anual, limite de 500 estudantes",
			"Valor: 360000.00 Kz", "Método: Referência", "Data do pagamento: ", "Número da cobrança: "+merchant)
		if strings.Contains(got[0], "Registado por") {
			t.Errorf("pagamento pelo provedor não tem registador:\n%s", got[0])
		}
	}
	// O botão leva ao painel; só o FPP abre a tela dos pedidos.
	contemTodos(t, comprasAvisadas(mail, fpp)[0], "Abrir no painel: https://painel.spuri.test/modulos/pagamentos-manuais")
	contemTodos(t, comprasAvisadas(mail, gerente)[0], "Abrir no painel: https://painel.spuri.test/modulos\n")
	for _, destino := range []string{inativo, porVerificar, academiaEmail} {
		if got := comprasAvisadas(mail, destino); len(got) != 0 {
			t.Errorf("%s não devia receber o aviso: %v", destino, got)
		}
	}
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
		WHERE evento = 44 AND canal <> 'email'`); n != 0 {
		t.Errorf("o evento 44 é só por e-mail: %d", n)
	}

	// Pacote de SMS: o e-mail diz o pacote.
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/modulos/contratacoes", fx.token,
		map[string]any{"modulo": modulos.Comunicacao, "plano": "basico", "metodo": "REF"})
	if code != http.StatusCreated {
		t.Fatalf("pacote: %d %v", code, resp)
	}
	if code, resp = statusDe(t, fx, http.MethodGet, "/academia/modulos/pedidos/"+dadosDe(resp)["id"].(string)+"?atualizar=true", fx.token, nil); code != http.StatusOK || dadosDe(resp)["estado"] != modulos.EstadoPedidoPago {
		t.Fatalf("pagar o pacote: %d %v", code, resp)
	}
	correrNotificacoes(t, fx.client)
	got := comprasAvisadas(mail, adm)
	if len(got) != 2 {
		t.Fatalf("a segunda cobrança avisa uma vez: %v", got)
	}
	pacote, ok := modulos.BuscarPacoteSMS("basico")
	if !ok {
		t.Fatal("pacote básico não existe")
	}
	contemTodos(t, got[1], "Comprado: Pacote "+pacote.Nome)
}

func TestParte25PagamentoManualDizQuemRegistou(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	codigos := &capturaPrecos{}
	t.Cleanup(assinaturas.SubstituirEnviosParaTestes(codigos, codigos))
	anterior := apoio.FinanceiroService
	apoio.FinanceiroService = finance.NewService(fx.client)
	t.Cleanup(func() { apoio.FinanceiroService = anterior })
	mail := prepararEmail(t)
	if err := svcModulos(fx).GarantirPrecosIniciais(context.Background()); err != nil {
		t.Fatal(err)
	}
	criador := criarAdminCriador(t, fx)
	fppID, fppEmail := criarAdminParaTeste(t, fx, criador, "fpp", "FppDeTeste#123")
	_, gerente := criarAdminParaTeste(t, fx, criador, "gerente", "GerenteTeste#123")
	token := tokenDe(t, fppID, "admin")
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoAnual, 100)

	base := "/admin/modulos/pagamentos-manuais/solicitacoes"
	code, resp := statusDe(t, fx, http.MethodPost, base, token, map[string]any{"tipo": "atribuicao",
		"codigo_academia": fx.academia.CodigoAcademia, "modulo": modulos.Financas, "plano": modulos.PlanoMensal,
		"motivo": "Pagou em numerário no escritório", "forma_pagamento": "dinheiro"})
	if code != http.StatusOK {
		t.Fatalf("solicitar: %d %v", code, resp)
	}
	solicitacao := dataMap(resp)["solicitacao_id"].(string)
	if code, resp = statusDe(t, fx, http.MethodPost, base+"/"+solicitacao+"/confirmar", token,
		map[string]any{"codigo": codigos.codigos[len(codigos.codigos)-1].codigo}); code != http.StatusOK {
		t.Fatalf("confirmar: %d %v", code, resp)
	}
	correrNotificacoes(t, fx.client)

	for _, destino := range []string{fppEmail, gerente} {
		got := comprasAvisadas(mail, destino)
		if len(got) != 1 {
			t.Fatalf("%s: esperava 1 aviso, veio %v", destino, got)
		}
		contemTodos(t, got[0], "plano mensal", "Método: Registado fora do sistema (dinheiro)", "Registado por: Admin fpp")
		// O motivo é texto livre do FPP e não vai no e-mail.
		if strings.Contains(got[0], "numerário no escritório") {
			t.Errorf("o motivo não vai no e-mail:\n%s", got[0])
		}
	}
}

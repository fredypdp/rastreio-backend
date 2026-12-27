package main

import (
	"context"
	"net/http"
	"testing"

	"spuri/internal/finance"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/assinaturas"
	"spuri/internal/modulos"
	"spuri/internal/services"
)

// Pagamento manual (Parte 11) de ponta a ponta pelo HTTP: só o FPP, sempre com
// o código por e-mail, e o módulo só ativa depois da confirmação.
func TestModulosPagamentoManualAtribuicaoComCodigoPorEmail(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	cap := &capturaPrecos{}
	t.Cleanup(assinaturas.SubstituirEnviosParaTestes(cap, cap))
	anterior := apoio.FinanceiroService
	apoio.FinanceiroService = finance.NewService(fx.client)
	t.Cleanup(func() { apoio.FinanceiroService = anterior })
	ctx := context.Background()
	s := svcModulos(fx)
	if err := s.GarantirPrecosIniciais(ctx); err != nil {
		t.Fatal(err)
	}
	criador := criarAdminCriador(t, fx)
	fppID, fppEmail := criarAdminParaTeste(t, fx, criador, "fpp", "FppDeTeste#123")
	outroFPP, _ := criarAdminParaTeste(t, fx, criador, "fpp", "FppDeTeste#456")
	gerenteID, _ := criarAdminParaTeste(t, fx, criador, "gerente", "GerenteTeste#123")
	tFPP, tGer := tokenDe(t, fppID, "admin"), tokenDe(t, gerenteID, "admin")
	tAcademia := tokenDe(t, fx.academia.ID.String(), "academia")
	codigo := fx.academia.CodigoAcademia

	base := "/admin/modulos/pagamentos-manuais"
	// Só o FPP: gerente e academia são recusados nas três rotas.
	for _, tok := range []string{tGer, tAcademia} {
		for _, r := range []struct{ m, p string }{{"GET", base + "/pedidos"}, {"POST", base + "/solicitacoes"}, {"POST", base + "/solicitacoes/" + fppID + "/confirmar"}} {
			if code, _ := statusDe(t, fx, r.m, r.p, tok, map[string]any{}); code != http.StatusForbidden {
				t.Fatalf("%s %s: %d (queria 403)", r.m, r.p, code)
			}
		}
	}

	corpo := func(extra map[string]any) map[string]any {
		m := map[string]any{"tipo": "atribuicao", "codigo_academia": codigo, "modulo": modulos.Financas, "plano": modulos.PlanoMensal,
			"motivo": "Pagou em numerário no escritório", "forma_pagamento": "dinheiro"}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	// Parte 39: a Gestão Acadêmica paga vem primeiro (e dá o limite, Parte 41).
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoAnual, 100)
	invalidos := []struct {
		corpo map[string]any
		code  int
	}{
		{corpo(map[string]any{"motivo": "  "}), 400},
		{corpo(map[string]any{"forma_pagamento": "cheque"}), 400},
		{corpo(map[string]any{"data_pagamento": "2999-01-01"}), 400},
		{corpo(map[string]any{"valor": 1}), 400},
		{corpo(map[string]any{"tipo": "outro"}), 400},
		{corpo(map[string]any{"codigo_academia": "NAOEXISTE"}), 404},
		{corpo(map[string]any{"modulo": "inexistente"}), 404},
		{corpo(map[string]any{"limite": 100}), 400},
		{corpo(map[string]any{"data_inicio": "2999-01-01"}), 400},
	}
	for i, p := range invalidos {
		if code, resp := statusDe(t, fx, "POST", base+"/solicitacoes", tFPP, p.corpo); code != p.code {
			t.Fatalf("pedido inválido %d: esperava %d, veio %d %v", i, p.code, code, resp)
		}
	}
	if len(cap.codigos) != 0 {
		t.Fatalf("pedidos inválidos não enviam código: %d", len(cap.codigos))
	}

	code, resp := statusDe(t, fx, "POST", base+"/solicitacoes", tFPP, corpo(nil))
	if code != http.StatusOK {
		t.Fatalf("solicitar: %d %v", code, resp)
	}
	solID, _ := dataMap(resp)["solicitacao_id"].(string)
	previa, _ := dataMap(resp)["previa"].(map[string]any)
	if len(cap.codigos) != 1 || cap.codigos[0].destinatario != fppEmail || cap.codigos[0].finalidade != services.DoisFatoresFinalidadePagamentoManual || previa["valor"] == nil {
		t.Fatalf("o código vai para o e-mail do FPP: %+v previa=%v", cap.codigos, previa)
	}
	if ativo, _ := s.ModuloAtivo(ctx, codigo, modulos.Financas); ativo {
		t.Fatal("o módulo ativou antes de confirmar o código")
	}
	if code, _ := statusDe(t, fx, "POST", base+"/solicitacoes/"+solID+"/confirmar", tFPP, map[string]any{"codigo": "000000"}); code != http.StatusBadRequest && code != http.StatusUnauthorized && code != http.StatusTooManyRequests {
		t.Fatalf("código errado: %d", code)
	}
	if ativo, _ := s.ModuloAtivo(ctx, codigo, modulos.Financas); ativo {
		t.Fatal("código errado não pode ativar o módulo")
	}
	if code, _ := statusDe(t, fx, "POST", base+"/solicitacoes/"+solID+"/confirmar", tokenDe(t, outroFPP, "admin"), map[string]any{"codigo": cap.codigos[0].codigo}); code != http.StatusNotFound {
		t.Fatalf("solicitação de outro administrador: %d", code)
	}
	code, resp = statusDe(t, fx, "POST", base+"/solicitacoes/"+solID+"/confirmar", tFPP, map[string]any{"codigo": cap.codigos[0].codigo})
	if code != http.StatusOK {
		t.Fatalf("confirmar: %d %v", code, resp)
	}
	if ativo, _ := s.ModuloAtivo(ctx, codigo, modulos.Financas); !ativo {
		t.Fatal("o módulo devia estar ativo depois da confirmação")
	}
	var origem string
	if err := fx.client.DB().QueryRow(`SELECT origem FROM modulos_periodos WHERE codigo_academia=$1 AND modulo=$2 AND cancelado_em IS NULL AND origem<>'demonstracao'`, codigo, modulos.Financas).Scan(&origem); err != nil || origem != "manual" {
		t.Fatalf("origem do período = %q (%v)", origem, err)
	}
	// Repetir a confirmação devolve o resultado sem outro código nem outro período.
	code, resp = statusDe(t, fx, "POST", base+"/solicitacoes/"+solID+"/confirmar", tFPP, map[string]any{"codigo": "123456"})
	if d := dataMap(resp); code != http.StatusOK || d["ja_confirmada"] != true {
		t.Fatalf("repetição: %d %v", code, resp)
	}
	var n int
	_ = fx.client.DB().QueryRow(`SELECT count(*) FROM modulos_periodos WHERE codigo_academia=$1 AND modulo=$2 AND origem='manual'`, codigo, modulos.Financas).Scan(&n)
	if n != 1 {
		t.Fatalf("a repetição criou período: %d", n)
	}
	// A auditoria da solicitação e da confirmação ficou registada.
	_ = fx.client.DB().QueryRow(`SELECT count(*) FROM auditoria_crud WHERE entidade_tipo='ModuloPagamentoManual' AND entidade_id=$1 AND acao IN ('PagamentoManualSolicitado','PagamentoManualConfirmado')`, solID).Scan(&n)
	if n != 2 {
		t.Fatalf("auditoria da solicitação/confirmação: %d", n)
	}
	// A lista do FPP mostra o pedido como pago manualmente.
	code, resp = statusDe(t, fx, "GET", base+"/pedidos?codigo_academia="+codigo, tFPP, nil)
	lista, _ := resp["data"].([]any)
	if code != http.StatusOK || len(lista) != 1 || lista[0].(map[string]any)["pagamento_manual"] != true || lista[0].(map[string]any)["metodo"] != "MANUAL" {
		t.Fatalf("lista do FPP: %d %v", code, resp)
	}
}

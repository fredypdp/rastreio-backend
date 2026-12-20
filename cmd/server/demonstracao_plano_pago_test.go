package main

import (
	"net/http"
	"testing"

	"spuri/internal/modulos"
)

// Plano 2, Parte 30 pela API: a demonstração é para quem ainda não paga.

func demonstracaoDaAssinatura(t *testing.T, fx *turmaVinculoFixture) map[string]any {
	t.Helper()
	code, resp := statusDe(t, fx, http.MethodGet, "/academia/modulos", fx.token, nil)
	if code != http.StatusOK {
		t.Fatalf("minha assinatura: %d %v", code, resp)
	}
	d, _ := dadosDe(resp)["demonstracao"].(map[string]any)
	if d == nil {
		t.Fatalf("a resposta deve trazer demonstracao: %v", resp)
	}
	return d
}

func TestDemonstracaoParte30DisponivelSoParaQuemNaoPaga(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)

	d := demonstracaoDaAssinatura(t, fx)
	if d["disponivel"] != true || d["usada"] != false || d["plano_pago_em_curso"] != false || d["motivo_indisponivel"] != "" {
		t.Fatalf("academia sem nada: a demonstração está disponível: %v", d)
	}

	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 10)
	d = demonstracaoDaAssinatura(t, fx)
	if d["disponivel"] != false || d["usada"] != false || d["plano_pago_em_curso"] != true || d["motivo_indisponivel"] != "plano_pago_em_curso" {
		t.Fatalf("quem paga não vê 'já usada', vê plano pago em curso: %v", d)
	}
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil)
	if code != http.StatusConflict || codigoDeErro(resp) != "demonstracao_indisponivel_com_plano_pago" {
		t.Fatalf("com plano pago: 409 com código estável: %d %v", code, resp)
	}
	// nada foi criado pela recusa
	ps, err := svcModulos(fx).PeriodosDaAcademia(t.Context(), fx.academia.CodigoAcademia)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.Origem == modulos.OrigemDemonstracao {
			t.Fatalf("a recusa não cria demonstração: %+v", p)
		}
	}
}

func TestDemonstracaoParte30UsadaMostraJaUsadaEOutroCodigo(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	if code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil); code != http.StatusCreated {
		t.Fatalf("demonstração: %d %v", code, resp)
	}
	d := demonstracaoDaAssinatura(t, fx)
	if d["disponivel"] != false || d["usada"] != true || d["em_curso"] != true || d["motivo_indisponivel"] != "ja_usada" {
		t.Fatalf("demonstração em curso: %v", d)
	}
	// Compra durante a demonstração: continua "já usada", não "plano pago".
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 10)
	d = demonstracaoDaAssinatura(t, fx)
	if d["disponivel"] != false || d["motivo_indisponivel"] != "ja_usada" {
		t.Fatalf("já usada tem precedência: %v", d)
	}
	if code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil); code != http.StatusConflict || codigoDeErro(resp) != "demonstracao_ja_usada" {
		t.Fatalf("já usada: %d %v", code, resp)
	}
}

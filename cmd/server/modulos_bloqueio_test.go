package main

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/handlers/apoio"
	"spuri/internal/modulos"
)

// Bloqueio por módulo (Parte 9) com ASSINATURAS REAIS: estes testes restauram o
// cálculo verdadeiro do estado (os testes antigos usam a costura
// modulos.EstadoParaTestes com todos os módulos ativos).

func comAssinaturasReais(t *testing.T) {
	t.Helper()
	anterior := modulos.EstadoParaTestes
	modulos.EstadoParaTestes = nil
	t.Cleanup(func() { modulos.EstadoParaTestes = anterior })
}

func svcModulos(fx *turmaVinculoFixture) *modulos.Servico { return modulos.ParaCliente(fx.client) }

func ativarParaTeste(t *testing.T, fx *turmaVinculoFixture, modulo, plano string, limite int) *modulos.ResultadoAtivacao {
	t.Helper()
	s := svcModulos(fx)
	precos, err := s.PrecosVigentes(context.Background())
	if err != nil || len(precos) == 0 {
		if err := s.GarantirPrecosIniciais(context.Background()); err != nil {
			t.Fatal(err)
		}
		precos, _ = s.PrecosVigentes(context.Background())
	}
	cot, err := modulos.CotarPlano(modulo, plano, limite, precos)
	if err != nil {
		t.Fatal(err)
	}
	cb := uuid.New()
	r, err := s.Ativar(context.Background(), modulos.EntradaAtivacao{CodigoAcademia: fx.academia.CodigoAcademia, Modulo: modulo, Plano: plano,
		Origem: modulos.OrigemPlataforma, Chave: cb.String(), CobrancaID: &cb, Cotacao: cot, AutorID: fx.academia.ID.String(), AutorTipo: "academia"})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// dadosDoErro devolve os campos extras da recusa (code, modulo, pode_contratar...),
// que o RespondWithErrorData põe no nível de cima da resposta.
func dadosDoErro(resp map[string]any) map[string]any {
	if d, ok := resp["data"].(map[string]any); ok {
		return d
	}
	return resp
}

// Toda rota registrada declara o seu módulo (ou a isenção); declaração órfã falha.
func TestModulosTodaRotaDeclaraModuloOuIsencao(t *testing.T) {
	router := setupRouter()
	registradas := map[string]bool{}
	var semDecl []string
	for _, r := range router.Routes() {
		if r.Method == "OPTIONS" || r.Method == "HEAD" {
			continue
		}
		registradas[r.Method+" "+r.Path] = true
		if _, ok := modulos.RegraDaRota(r.Method, r.Path); !ok {
			semDecl = append(semDecl, r.Method+" "+r.Path)
		}
	}
	sort.Strings(semDecl)
	if len(semDecl) > 0 {
		t.Fatalf("%d rota(s) sem módulo declarado (declare em internal/modulos/rotas.go):\n  %s", len(semDecl), strings.Join(semDecl, "\n  "))
	}
	for _, k := range modulos.RotasDeclaradas() {
		if !registradas[k] {
			t.Errorf("declaração de módulo para rota que não existe no router: %q", k)
		}
	}
}

func TestModulosSemAssinaturaBloqueiaAcaoEPermiteConsulta(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	// Parte 14: módulo NUNCA usado ("oculto") recusa até a consulta, com o mesmo código estável.
	code, resp := statusDe(t, fx, http.MethodGet, "/academia/turmas", fx.token, nil)
	if code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo || dadosDoErro(resp)["modulo"] != modulos.GestaoAcademica {
		t.Fatalf("consulta de módulo nunca usado deve ser recusada: %d %v", code, resp)
	}
	// Exceção: o guia de configuração inicial é consultado antes de qualquer contratação.
	if code, resp := statusDe(t, fx, http.MethodGet, "/academia/configuracao-status", fx.token, nil); code == http.StatusForbidden && codigoDeErro(resp) == modulos.CodigoModuloInativo {
		t.Fatalf("a consulta do guia de configuração não pode ser barrada pelo módulo oculto: %d %v", code, resp)
	}
	// A situação vai no estado, para o front esconder o que nunca foi usado.
	e, err := svcModulos(fx).Estado(context.Background(), fx.academia.CodigoAcademia, modulos.GestaoAcademica)
	if err != nil || e.Ativo || e.Situacao != modulos.SituacaoOculto {
		t.Fatalf("sem período a situação é oculto: %+v %v", e, err)
	}
	// Ação: recusada com o código estável e o módulo.
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/turma", fx.token, map[string]any{})
	d := dadosDoErro(resp)
	if code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo || d["modulo"] != modulos.GestaoAcademica || d["pode_contratar"] != true {
		t.Fatalf("ação sem Gestão: %d %v", code, resp)
	}
	if resp["error"] != "Serviço indisponível no momento" && resp["message"] != "Serviço indisponível no momento" {
		t.Fatalf("mensagem genérica esperada: %v", resp)
	}
	// Cada módulo é independente: Finanças inativa mesmo com Gestão ativa.
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 10)
	code, resp = statusDe(t, fx, http.MethodPost, "/financeiro/cobrancas", fx.token, map[string]any{})
	if code != http.StatusForbidden || dadosDoErro(resp)["modulo"] != modulos.Financas {
		t.Fatalf("Finanças inativa: %d %v", code, resp)
	}
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/turma", fx.token, map[string]any{})
	if code == http.StatusForbidden && codigoDeErro(resp) == modulos.CodigoModuloInativo {
		t.Fatalf("com Gestão ativa a ação não pode ser barrada pelo módulo: %d %v", code, resp)
	}
	if code, _ := statusDe(t, fx, http.MethodGet, "/academia/turmas", fx.token, nil); code != http.StatusOK {
		t.Fatalf("com Gestão ativa a consulta passa: %d", code)
	}
	// Finanças continua nunca usada: oculta, e a consulta dela também é recusada.
	if code, resp := statusDe(t, fx, http.MethodGet, "/financeiro/cobrancas", fx.token, nil); code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo {
		t.Fatalf("Finanças nunca usada: a consulta deve ser recusada: %d %v", code, resp)
	}
	// Isentas: a academia sempre entra e vê o estado (Minha assinatura).
	if code, _ := statusDe(t, fx, http.MethodGet, "/academia/modulos", fx.token, nil); code != http.StatusOK {
		t.Fatalf("Minha assinatura deve abrir sem assinatura: %d", code)
	}
}

func TestModulosSecretarioHerdaOModuloDaAcademiaSemPoderContratar(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	_, _, tokenSec := criarSecretario(t, fx, sms, []string{"turmas.gerir", "turmas.ver"})
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/turma", tokenSec, map[string]any{})
	if code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo || dadosDoErro(resp)["pode_contratar"] != false {
		t.Fatalf("secretário sem módulo: %d %v (sem botão de contratar)", code, resp)
	}
	code, resp = statusDe(t, fx, http.MethodGet, "/modulos/ativos", tokenSec, nil)
	if code != http.StatusOK || dadosDoErro(resp)["pode_contratar"] != false {
		t.Fatalf("módulos ativos para o secretário: %d %v", code, resp)
	}
	if code, _ := statusDe(t, fx, http.MethodGet, "/academia/modulos", tokenSec, nil); code != http.StatusForbidden {
		t.Fatalf("Minha assinatura é reservada à academia: %d", code)
	}
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 10)
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/turma", tokenSec, map[string]any{})
	if code == http.StatusForbidden && codigoDeErro(resp) == modulos.CodigoModuloInativo {
		t.Fatalf("com o módulo ativo o secretário passa pelo bloqueio: %d %v", code, resp)
	}
}

func TestModulosDemonstracaoUmaVezSoEPermiteCadastroMasNaoEnviaCredenciais(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil)
	if code != http.StatusCreated {
		t.Fatalf("demonstração: %d %v", code, resp)
	}
	if code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil); code != http.StatusConflict || codigoDeErro(resp) != "demonstracao_ja_usada" {
		t.Fatalf("só uma vez: %d %v", code, resp)
	}
	// Ações comuns passam; o cadastro de estudante e de encarregado também (Tarefa 148).
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/turma", fx.token, map[string]any{})
	if code == http.StatusForbidden && codigoDeErro(resp) != "" {
		t.Fatalf("a demonstração libera o resto da Gestão: %d %v", code, resp)
	}
	rec := postCadastro(t, fx, camposCadastro("Aluno Demo"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("cadastro de estudante na demonstração deve passar: %d %s", rec.Code, rec.Body.String())
	}
	// O que a demonstração exclui é o ENVIO (e o reenvio) das credenciais.
	code, resp = statusDe(t, fx, http.MethodPost, "/estudantes/XX0000000/credenciais/reenviar", fx.token, map[string]any{})
	if code != http.StatusForbidden || dadosDoErro(resp)["recurso"] != modulos.RecursoEnvioCredenciais {
		t.Fatalf("reenvio na demonstração: %d %v", code, resp)
	}
	code, resp = statusDe(t, fx, http.MethodGet, "/modulos/ativos", fx.token, nil)
	d := dadosDoErro(resp)
	if code != http.StatusOK || d["em_demonstracao"] != true {
		t.Fatalf("módulos ativos: %d %v", code, resp)
	}
	// Plano pago de Gestão substitui a demonstração e libera o envio.
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 5)
	rec = postCadastro(t, fx, camposCadastro("Aluno Pago"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("com plano pago o cadastro funciona: %d %s", rec.Code, rec.Body.String())
	}
}

func TestModulosExpiramPelaDataSemAcaoDeNinguem(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	r := ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 10)
	s := svcModulos(fx)
	t.Cleanup(func() { s.DefinirRelogio(func() time.Time { return time.Now().UTC() }) })
	if e, _ := s.Estado(context.Background(), fx.academia.CodigoAcademia, modulos.GestaoAcademica); !e.Ativo {
		t.Fatal("deveria estar ativo")
	}
	s.DefinirRelogio(func() time.Time { return r.Periodo.Fim.Add(time.Minute) })
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/turma", fx.token, map[string]any{})
	if code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo {
		t.Fatalf("depois do fim o módulo está inativo: %d %v", code, resp)
	}
	if code, _ := statusDe(t, fx, http.MethodGet, "/academia/turmas", fx.token, nil); code != http.StatusOK {
		t.Fatalf("a consulta continua: %d", code)
	}
	// Já usado e vencido: "consulta", não "oculto".
	if e, _ := s.Estado(context.Background(), fx.academia.CodigoAcademia, modulos.GestaoAcademica); e.Ativo || e.Situacao != modulos.SituacaoConsulta {
		t.Fatalf("depois do fim a situação é consulta: %+v", e)
	}
}

func TestModulosLimiteDeEstudantesIndividualELote(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	// Sem módulo, o gate recusa antes do limite.
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 2)
	for i := 1; i <= 2; i++ {
		if rec := postCadastro(t, fx, camposCadastro("Aluno Limite "+string(rune('A'+i)))); rec.Code != http.StatusCreated {
			t.Fatalf("cadastro %d dentro do limite: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	// Cada estudante cadastrado precisa estar na projeção para contar como ativo
	// (a reserva cobre o intervalo); o terceiro é recusado de qualquer forma.
	rec := postCadastro(t, fx, camposCadastro("Aluno Limite Excedente"))
	resp := decodeMap(t, rec.Body.Bytes())
	d := dadosDoErro(resp)
	if rec.Code != http.StatusConflict || codigoDeErro(resp) != "limite_estudantes" || d["limite"] != float64(2) || d["vagas_restantes"] != float64(0) || d["pode_comprar_excedente"] != true {
		t.Fatalf("terceiro cadastro: %d %s", rec.Code, rec.Body.String())
	}
	// Lote que ultrapassa é recusado INTEIRO, informando as vagas.
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/estudante/register/async", fx.token, map[string]any{
		"com_arquivo": false, "estudantes": []any{map[string]any{"nome": "A"}, map[string]any{"nome": "B"}},
	})
	d = dadosDoErro(resp)
	if code != http.StatusConflict || codigoDeErro(resp) != "limite_estudantes" || d["pedidos"] != float64(2) || d["vagas_restantes"] != float64(0) {
		t.Fatalf("lote acima das vagas: %d %v", code, resp)
	}
	// O excedente pago sobe o limite do período e libera o cadastro.
	cot, err := svcModulos(fx).CotarExcedenteDaAcademia(context.Background(), fx.academia.CodigoAcademia, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svcModulos(fx).AplicarExcedente(context.Background(), fx.academia.CodigoAcademia, uuid.NewString(), nil, cot, fx.academia.ID.String(), "academia", ""); err != nil {
		t.Fatal(err)
	}
	if rec := postCadastro(t, fx, camposCadastro("Aluno Depois Excedente")); rec.Code != http.StatusCreated {
		t.Fatalf("com o excedente o cadastro passa: %d %s", rec.Code, rec.Body.String())
	}
}

func TestModulosCredenciaisDeSecretarioVaoPorEmailSoNaDemonstracao(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	type envio struct{ email, nome, codigo, senha string }
	var enviados []envio
	anterior := apoio.EnviarEmailCredenciais
	apoio.EnviarEmailCredenciais = func(_ *gin.Context, email, nome, ident, senha string) error {
		enviados = append(enviados, envio{email, nome, ident, senha})
		return nil
	}
	t.Cleanup(func() { apoio.EnviarEmailCredenciais = anterior })
	if code, resp := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil); code != http.StatusCreated {
		t.Fatalf("demonstração: %d %v", code, resp)
	}
	corpo := func(email string) map[string]any {
		c := map[string]any{"nome": "Secretario Demo", "genero": "feminino", "data_nascimento": "1990-05-10", "telefone": novoTelefone(), "permissoes": []string{"turmas.ver"}}
		if email != "" {
			c["email"] = email
		}
		return c
	}
	emailDemo := "sec." + uuid.NewString()[:8] + "@teste.local"
	// Sem e-mail: recusado ANTES de gravar (não há SMS na demonstração).
	if code, resp := statusDe(t, fx, http.MethodPost, "/academia/secretarios", fx.token, corpo("")); code != http.StatusBadRequest {
		t.Fatalf("e-mail é obrigatório na demonstração: %d %v", code, resp)
	}
	antesSMS := sms.total()
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/secretarios", fx.token, corpo(emailDemo))
	if code != http.StatusCreated {
		t.Fatalf("criação com e-mail: %d %v", code, resp)
	}
	cred, _ := dataMap(resp)["credenciais"].(map[string]any)
	if cred["canal"] != "email" || cred["enviada"] != true || sms.total() != antesSMS || len(enviados) != 1 {
		t.Fatalf("na demonstração as credenciais vão por e-mail e nenhum SMS sai: %v, SMS=%d, e-mails=%d", cred, sms.total()-antesSMS, len(enviados))
	}
	if enviados[0].email != emailDemo || enviados[0].senha == "" || len(enviados[0].codigo) != 8 {
		t.Fatalf("e-mail enviado: %+v", enviados[0])
	}
}

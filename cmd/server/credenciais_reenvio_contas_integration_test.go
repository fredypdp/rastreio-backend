package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
)

// Tarefa 152 (Plano 1, Parte 28) — reenvio de credenciais de secretário,
// professor e encarregado, no router real com PostgreSQL real.

const senhaProfessorOuSecretarioTeste = "MinhaSenhaNova#9"

func toJSONTeste(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func caminhoReenvio(plural, id string) string {
	return "/" + plural + "/" + id + "/credenciais/reenviar"
}

// liberarIntervaloDeReenvio recua o "desde" da conta para passar o intervalo de 10 minutos.
func liberarIntervaloDeReenvio(t *testing.T, fx *turmaVinculoFixture, tipo, id string) {
	t.Helper()
	if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET sessoes_validas_desde = now() - interval '1 hour'
		WHERE conta_tipo = $1 AND conta_id = $2::uuid`, tipo, id); err != nil {
		t.Fatal(err)
	}
}

func statusDaConta(t *testing.T, fx *turmaVinculoFixture, id string) string {
	t.Helper()
	var st string
	if err := fx.client.DB().QueryRow(`SELECT status FROM projection_contas_pessoa WHERE id = $1::uuid`, id).Scan(&st); err != nil {
		t.Fatalf("a conta %s deveria continuar existindo: %v", id, err)
	}
	return st
}

func loginStatus(t *testing.T, fx *turmaVinculoFixture, codigo, senha string) (int, map[string]any) {
	t.Helper()
	rec, resp := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": senha})
	return rec.Code, resp
}

func professorTeste(t *testing.T, fx *turmaVinculoFixture, sms *capturaSMS, extra map[string]any) (id, codigo, senha, tel string) {
	t.Helper()
	materia := criarMateriaTeste(t, fx, "Matemática "+uuid.NewString()[:4])
	tel = novoTelefone()
	corpo := map[string]any{
		"nome": "Professor Reenvio", "genero": "masculino", "data_nascimento": "1985-02-03", "telefone": tel,
		"disciplinas": []map[string]any{{"materia_id": materia, "ano_academico": "1_ano_fundamental"}},
	}
	for k, v := range extra {
		corpo[k] = v
	}
	id, codigo, senha = criarContaViaAPI(t, fx, sms, "/academia/professores", corpo)
	return id, codigo, senha, tel
}

// encarregadoDoCadastro devolve a conta do encarregado criada pelo cadastro escolar.
func encarregadoDoCadastro(t *testing.T, fx *turmaVinculoFixture, telEnc string) (id, codigo string) {
	t.Helper()
	if err := fx.client.DB().QueryRow(`SELECT id::text, codigo FROM projection_contas_pessoa WHERE tipo = 'encarregado' AND telefone = $1`, telEnc).Scan(&id, &codigo); err != nil {
		t.Fatalf("encarregado com telefone %s não encontrado: %v", telEnc, err)
	}
	return id, codigo
}

func senhaDoUltimoSMS(t *testing.T, sms *capturaSMS) string {
	t.Helper()
	m := reSenhaNoSMS.FindStringSubmatch(sms.ultimo(t).Conteudo)
	if m == nil {
		t.Fatalf("o SMS não traz a senha temporária: %q", sms.ultimo(t).Conteudo)
	}
	return m[1]
}

// ── Secretário ──────────────────────────────────────────────────────────────

func TestReenvioContas01SecretarioPelaAcademiaTrocaASenhaInvalidaSessoesELimitaOIntervalo(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	id, codigo, tokenAntigo := criarSecretario(t, fx, sms, []string{"turmas.ver"})
	secretarioSemEmail(t, fx, id)
	var telConta string
	if err := fx.client.DB().QueryRow(`SELECT telefone FROM projection_contas_pessoa WHERE id = $1::uuid`, id).Scan(&telConta); err != nil {
		t.Fatal(err)
	}
	antes := sms.total()
	// o iat do JWT tem precisão de segundos: o token antigo precisa ser anterior ao reenvio
	time.Sleep(1100 * time.Millisecond)

	code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio("secretarios", id), fx.token, nil)
	if code != http.StatusOK {
		t.Fatalf("reenvio pela academia: %d %v", code, resp)
	}
	cred, _ := resp["credenciais"].(map[string]any)
	if cred["canal"] != "sms" || cred["enviada"] != true || sms.total() != antes+1 {
		t.Fatalf("sem e-mail cadastrado vai por SMS: %v", cred)
	}
	if sms.ultimo(t).Destinatario != telConta {
		t.Fatalf("o SMS vai para o telefone da PRÓPRIA conta %q, foi para %q", telConta, sms.ultimo(t).Destinatario)
	}
	nova := senhaDoUltimoSMS(t, sms)

	if c, _ := loginStatus(t, fx, codigo, senhaProfessorOuSecretarioTeste); c == http.StatusOK {
		t.Fatal("a senha antiga não pode mais entrar")
	}
	c, login := loginStatus(t, fx, codigo, nova)
	if c != http.StatusOK || login["deve_alterar_senha"] != true {
		t.Fatalf("a senha nova entra e exige troca: %d %v", c, login)
	}
	// a sessão anterior do secretário caiu
	if c, _ := statusDe(t, fx, http.MethodGet, "/academia/turmas", tokenAntigo, nil); c != http.StatusUnauthorized {
		t.Fatalf("a sessão anterior deveria ser invalidada: %d", c)
	}
	// intervalo mínimo
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("secretarios", id), fx.token, nil); c != http.StatusTooManyRequests {
		t.Fatalf("segundo reenvio imediato: esperava 429, recebi %d %v", c, r)
	}
	liberarIntervaloDeReenvio(t, fx, "secretario", id)
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("secretarios", id), fx.token, nil); c != http.StatusOK {
		t.Fatalf("passado o intervalo o reenvio volta a valer: %d %v", c, r)
	}
}

func TestReenvioContas02SecretarioComEmailRecebePorEmailMesmoSemVerificar(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	type envio struct{ email, nome, codigo, senha string }
	var enviados []envio
	anterior := apoio.EnviarEmailCredenciaisReenviadas
	apoio.EnviarEmailCredenciaisReenviadas = func(_ *gin.Context, email, nome, ident, senha string) error {
		enviados = append(enviados, envio{email, nome, ident, senha})
		return nil
	}
	t.Cleanup(func() { apoio.EnviarEmailCredenciaisReenviadas = anterior })

	email := "sec." + uuid.NewString()[:8] + "@teste.local"
	id, codigo, _ := criarContaViaAPI(t, fx, sms, "/academia/secretarios", map[string]any{
		"nome": "Secretaria Email", "genero": "feminino", "data_nascimento": "1990-05-10",
		"telefone": novoTelefone(), "email": email, "permissoes": []string{"turmas.ver"},
	})
	antesSMS := sms.total()
	code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio("secretarios", id), fx.token, nil)
	if code != http.StatusOK {
		t.Fatalf("reenvio: %d %v", code, resp)
	}
	cred, _ := resp["credenciais"].(map[string]any)
	if cred["canal"] != "email" || cred["enviada"] != true || sms.total() != antesSMS || len(enviados) != 1 {
		t.Fatalf("com e-mail cadastrado as credenciais vão por e-mail, sem SMS: %v SMS=%d e-mails=%d", cred, sms.total()-antesSMS, len(enviados))
	}
	if enviados[0].email != email || enviados[0].codigo != codigo || enviados[0].senha == "" {
		t.Fatalf("e-mail enviado: %+v", enviados[0])
	}
	if c, _ := loginStatus(t, fx, codigo, enviados[0].senha); c != http.StatusOK {
		t.Fatalf("a senha enviada por e-mail entra: %d", c)
	}
	// falha do e-mail: a conta fica, o estado é "credenciais pendentes" e o reenvio segue possível
	apoio.EnviarEmailCredenciaisReenviadas = func(*gin.Context, string, string, string, string) error { return errors.New("falha simulada") }
	liberarIntervaloDeReenvio(t, fx, "secretario", id)
	code, resp = statusDe(t, fx, http.MethodPost, caminhoReenvio("secretarios", id), fx.token, nil)
	cred, _ = resp["credenciais"].(map[string]any)
	if code != http.StatusOK || cred["enviada"] != false || cred["motivo"] != apoio.MotivoFalhaEnvio {
		t.Fatalf("falha do e-mail: 200 com enviada=false: %d %v", code, resp)
	}
	if st := statusDaConta(t, fx, id); st != aggregates.StatusContaAtivo {
		t.Fatalf("a falha do envio nunca desativa a conta: %s", st)
	}
}

func TestReenvioContas03SecretarioNaoRedefineSecretarioMasRedefineProfessorEEncarregadoComAPermissao(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	secAlvo, _, _ := criarSecretario(t, fx, sms, []string{"turmas.ver"})
	secretarioSemEmail(t, fx, secAlvo)
	_, _, tokSec := criarSecretario(t, fx, sms, []string{"professores.gerir", "estudantes.credenciais", "estudantes.ver"})
	_, _, tokSemPerm := criarSecretario(t, fx, sms, []string{"turmas.ver"})
	prof, _, _, _ := professorTeste(t, fx, sms, nil)
	telEnc := novoTelefone()
	cadastrarEscolar(t, fx, "Aluno Reenvio Sec", telEnc)
	enc, _ := encarregadoDoCadastro(t, fx, telEnc)

	// secretário nunca redefine secretário (nem com todas as permissões)
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("secretarios", secAlvo), tokSec, nil); c != http.StatusForbidden {
		t.Fatalf("secretário → secretário: esperava 403, recebi %d %v", c, r)
	}
	// sem a permissão: 403
	for _, alvo := range []string{caminhoReenvio("professores", prof), caminhoReenvio("encarregados", enc)} {
		if c, r := statusDe(t, fx, http.MethodPost, alvo, tokSemPerm, nil); c != http.StatusForbidden {
			t.Fatalf("sem permissão em %s: esperava 403, recebi %d %v", alvo, c, r)
		}
	}
	// com a permissão: professor e encarregado
	for _, alvo := range []string{caminhoReenvio("professores", prof), caminhoReenvio("encarregados", enc)} {
		if c, r := statusDe(t, fx, http.MethodPost, alvo, tokSec, nil); c != http.StatusOK {
			t.Fatalf("com permissão em %s: esperava 200, recebi %d %v", alvo, c, r)
		}
	}
	// auditoria: o executor real é o secretário
	linhas, err := fx.client.ListarAuditoria(context.Background(), db.EntidadeAuditoriaCredenciais, prof, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	achou := false
	for _, l := range linhas {
		if l.ExecutorTipo == "secretario" && l.Acao == "SenhaAlterada" {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("a auditoria deveria registrar o secretário como executor da troca de senha: %+v", linhas)
	}
}

// ── Isolamento e papéis ─────────────────────────────────────────────────────

func TestReenvioContas04OutraAcademiaNaoAlcancaEAdminSoSeSemAcademia(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	secID, _, _ := criarSecretario(t, fx, sms, []string{"turmas.ver"})
	secretarioSemEmail(t, fx, secID)
	profID, _, _, _ := professorTeste(t, fx, sms, nil)
	telEnc := novoTelefone()
	cadastrarEscolar(t, fx, "Aluno Isolamento", telEnc)
	encID, _ := encarregadoDoCadastro(t, fx, telEnc)
	alvos := map[string]string{
		caminhoReenvio("secretarios", secID): "secretario", caminhoReenvio("professores", profID): "professor",
		caminhoReenvio("encarregados", encID): "encarregado",
	}
	tokOutra := tokenDe(t, fx.outraAcademia.ID.String(), "academia")
	for caminho := range alvos {
		if c, r := statusDe(t, fx, http.MethodPost, caminho, tokOutra, nil); c != http.StatusNotFound {
			t.Errorf("outra academia em %s: esperava 404, recebi %d %v", caminho, c, r)
		}
	}
	// admin: secretário e professor sempre têm academia; o encarregado tem educando numa academia
	raiz := criarAdminCriador(t, fx)
	admID, _ := criarAdminParaTeste(t, fx, raiz, "adm", "SenhaAdm#123456")
	aplicarEventosAdmin(t, fx, admID, 0)
	tAdm := tokenDe(t, admID, "admin")
	for caminho := range alvos {
		if c, r := statusDe(t, fx, http.MethodPost, caminho, tAdm, nil); c != http.StatusForbidden {
			t.Errorf("adm em conta com academia %s: esperava 403, recebi %d %v", caminho, c, r)
		}
	}
	// conta inexistente / id inválido
	if c, _ := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", uuid.NewString()), fx.token, nil); c != http.StatusNotFound {
		t.Errorf("conta inexistente: esperava 404, recebi %d", c)
	}
	if c, _ := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", "nao-e-uuid"), fx.token, nil); c != http.StatusBadRequest && c != http.StatusUnprocessableEntity {
		t.Errorf("id inválido: esperava 400/422, recebi %d", c)
	}
	// professor não é reservado à academia: um professor logado não alcança a rota
	_, codProf, senhaProf, _ := professorTeste(t, fx, sms, nil)
	tokProf := entrarTrocandoSenha(t, fx, codProf, senhaProf)
	if c, _ := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", profID), tokProf, nil); c != http.StatusForbidden {
		t.Errorf("professor logado não redefine credenciais: esperava 403, recebi %d", c)
	}
}

// ── Professor ───────────────────────────────────────────────────────────────

func TestReenvioContas05ProfessorPorSMSAoTelefoneDele(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	id, codigo, senhaOriginal, tel := professorTeste(t, fx, sms, nil)
	code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", id), fx.token, nil)
	cred, _ := resp["credenciais"].(map[string]any)
	if code != http.StatusOK || cred["canal"] != "sms" || cred["enviada"] != true {
		t.Fatalf("reenvio do professor: %d %v", code, resp)
	}
	if sms.ultimo(t).Destinatario != tel {
		t.Fatalf("o SMS vai só para o telefone do professor %q, foi para %q", tel, sms.ultimo(t).Destinatario)
	}
	if c, _ := loginStatus(t, fx, codigo, senhaOriginal); c == http.StatusOK {
		t.Fatal("a senha anterior não pode mais entrar")
	}
	if c, _ := loginStatus(t, fx, codigo, senhaDoUltimoSMS(t, sms)); c != http.StatusOK {
		t.Fatal("a senha nova entra")
	}
	if c, _ := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", id), fx.token, nil); c != http.StatusTooManyRequests {
		t.Fatalf("intervalo mínimo: esperava 429, recebi %d", c)
	}
}

func TestReenvioContas06ContaDesativadaNaoRecebeReenvio(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	id, _, _, _ := professorTeste(t, fx, sms, nil)
	if c, r := statusDe(t, fx, http.MethodPut, "/academia/professores/"+id+"/desativar", fx.token, nil); c != http.StatusOK {
		t.Fatalf("desativar: %d %v", c, r)
	}
	antes := sms.total()
	code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", id), fx.token, nil)
	if code != http.StatusConflict || codigoDeErro(resp) != "conta_inativa" || sms.total() != antes {
		t.Fatalf("conta desativada: 409 conta_inativa e nenhum SMS: %d %v", code, resp)
	}
}

// ── Encarregado ─────────────────────────────────────────────────────────────

func TestReenvioContas07EncarregadoDeEducandoRecemCadastradoSemEsperarAProjecao(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	telEnc := novoTelefone()
	cadastrarEscolar(t, fx, "Aluno Recem Cadastrado", telEnc)
	// NÃO aplicamos eventos à projection_estudantes: a decisão vem do ledger (síncrono).
	id, codigo := encarregadoDoCadastro(t, fx, telEnc)
	antes := sms.total()
	code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio("encarregados", id), fx.token, nil)
	cred, _ := resp["credenciais"].(map[string]any)
	if code != http.StatusOK || cred["canal"] != "sms" || cred["enviada"] != true || sms.total() != antes+1 {
		t.Fatalf("reenvio do encarregado logo após o cadastro: %d %v", code, resp)
	}
	if sms.ultimo(t).Destinatario != telEnc {
		t.Fatalf("o SMS vai para o telefone do encarregado %q, foi para %q", telEnc, sms.ultimo(t).Destinatario)
	}
	if c, login := loginStatus(t, fx, codigo, senhaDoUltimoSMS(t, sms)); c != http.StatusOK || login["deve_alterar_senha"] != true {
		t.Fatalf("a senha nova do encarregado entra e exige troca: %d %v", c, login)
	}
}

func TestReenvioContas08EncarregadoComEducandoEmOutraAcademiaFicaForaDoAlcanceSemVazarNada(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	prepararSMS(t, fx, true)
	telEnc := novoTelefone()
	cadastrarEscolar(t, fx, "Aluno Academia Um", telEnc)
	encID, _ := encarregadoDoCadastro(t, fx, telEnc)

	// segundo educando do MESMO encarregado, na OUTRA academia
	fx2 := *fx
	fx2.token = tokenDe(t, fx.outraAcademia.ID.String(), "academia")
	campos := camposCadastro("Aluno Academia Dois")
	campos["telefone_encarregado"], campos["encarregado_telefone"] = telEnc, telEnc
	campos["encarregado_bilhete_identidade"] = "BI" + geraDigitosTurmaVinculo(9) + "LA042"
	campos["codigo_turma"] = fx.turmaOutra.CodigoTurma
	if rec := postCadastro(t, &fx2, campos); rec.Code != http.StatusCreated {
		t.Skipf("não foi possível cadastrar o segundo educando na outra academia neste cenário: %d %s", rec.Code, rec.Body.String())
	}
	var vinculos int
	if err := fx.client.DB().QueryRow(`SELECT count(*) FROM projection_encarregado_educandos WHERE encarregado_id = $1::uuid AND desvinculado_em IS NULL`, encID).Scan(&vinculos); err != nil {
		t.Fatal(err)
	}
	if vinculos != 2 {
		t.Skipf("o encarregado não foi reutilizado entre academias (vínculos=%d)", vinculos)
	}

	for nome, tok := range map[string]string{"academia 1": fx.token, "academia 2": fx2.token} {
		code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio("encarregados", encID), tok, nil)
		if code != http.StatusForbidden || codigoDeErro(resp) != "reenvio_indisponivel" {
			t.Errorf("%s: esperava 403 reenvio_indisponivel, recebi %d %v", nome, code, resp)
		}
		corpo := strings.ToLower(toJSONTeste(resp))
		for _, proibido := range []string{strings.ToLower(fx.academia.CodigoAcademia), strings.ToLower(fx.outraAcademia.CodigoAcademia), "outra academia", "outras academias"} {
			if proibido != "" && strings.Contains(corpo, proibido) {
				t.Errorf("%s: a resposta não pode revelar outras academias (%q): %s", nome, proibido, corpo)
			}
		}
	}
	raiz := criarAdminCriador(t, fx)
	admID, _ := criarAdminParaTeste(t, fx, raiz, "adm", "SenhaAdm#123456")
	aplicarEventosAdmin(t, fx, admID, 0)
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("encarregados", encID), tokenDe(t, admID, "admin"), nil); c != http.StatusForbidden {
		t.Errorf("adm com educandos em academias: esperava 403, recebi %d %v", c, r)
	}
}

func TestReenvioContas09EncarregadoSemNenhumaAcademiaSoAdmAdmOuFpp(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	telEnc := novoTelefone()
	cadastrarEscolar(t, fx, "Aluno Que Sai", telEnc)
	encID, _ := encarregadoDoCadastro(t, fx, telEnc)
	// sem educando ativo: a conta deixa de pertencer a qualquer academia
	if _, err := fx.client.DB().Exec(`UPDATE projection_encarregado_educandos SET desvinculado_em = now() WHERE encarregado_id = $1::uuid`, encID); err != nil {
		t.Fatal(err)
	}
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("encarregados", encID), fx.token, nil); c != http.StatusNotFound {
		t.Fatalf("a academia não alcança encarregado sem educando seu: esperava 404, recebi %d %v", c, r)
	}
	raiz := criarAdminCriador(t, fx)
	admID, _ := criarAdminParaTeste(t, fx, raiz, "adm", "SenhaAdm#123456")
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#123456")
	gerID, _ := criarAdminParaTeste(t, fx, raiz, "gerente", "SenhaGer#123456")
	for _, id := range []string{admID, fppID, gerID} {
		aplicarEventosAdmin(t, fx, id, 0)
	}
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("encarregados", encID), tokenDe(t, gerID, "admin"), nil); c != http.StatusForbidden {
		t.Fatalf("gerente: esperava 403, recebi %d %v", c, r)
	}
	antes := sms.total()
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("encarregados", encID), tokenDe(t, admID, "admin"), nil); c != http.StatusOK || sms.total() != antes+1 {
		t.Fatalf("adm → encarregado sem academia: esperava 200 e 1 SMS, recebi %d %v", c, r)
	}
	if sms.ultimo(t).Destinatario != telEnc {
		t.Fatalf("o SMS vai para o encarregado %q, foi para %q", telEnc, sms.ultimo(t).Destinatario)
	}
	if c, _ := statusDe(t, fx, http.MethodPost, caminhoReenvio("encarregados", encID), tokenDe(t, fppID, "admin"), nil); c != http.StatusTooManyRequests {
		t.Fatalf("o intervalo vale também para o fpp: esperava 429, recebi %d", c)
	}
}

// ── Falha de envio nunca apaga nem desativa conta ───────────────────────────

func TestReenvioContas10FalhaDeSMSNuncaApagaNemDesativaEOReenvioContinuaDisponivel(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	secID, _, _ := criarSecretario(t, fx, sms, []string{"turmas.ver"})
	secretarioSemEmail(t, fx, secID)
	profID, _, _, _ := professorTeste(t, fx, sms, nil)
	telEnc := novoTelefone()
	cadastrarEscolar(t, fx, "Aluno Falha Reenvio", telEnc)
	encID, _ := encarregadoDoCadastro(t, fx, telEnc)

	sms.mu.Lock()
	sms.falhar = errors.New("provedor indisponível")
	sms.mu.Unlock()
	for tipo, caso := range map[string][2]string{
		"secretario": {"secretarios", secID}, "professor": {"professores", profID}, "encarregado": {"encarregados", encID},
	} {
		code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio(caso[0], caso[1]), fx.token, nil)
		cred, _ := resp["credenciais"].(map[string]any)
		if code != http.StatusOK || cred["enviada"] != false || cred["motivo"] == "" {
			t.Errorf("%s: falha do provedor → 200 com enviada=false: %d %v", tipo, code, resp)
		}
		if st := statusDaConta(t, fx, caso[1]); st != aggregates.StatusContaAtivo {
			t.Errorf("%s: a conta continua ativa depois da falha: %s", tipo, st)
		}
		liberarIntervaloDeReenvio(t, fx, tipo, caso[1])
	}
	// o provedor volta: o reenvio entrega
	sms.mu.Lock()
	sms.falhar = nil
	sms.mu.Unlock()
	for tipo, caso := range map[string][2]string{
		"secretario": {"secretarios", secID}, "professor": {"professores", profID}, "encarregado": {"encarregados", encID},
	} {
		antes := sms.total()
		code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio(caso[0], caso[1]), fx.token, nil)
		cred, _ := resp["credenciais"].(map[string]any)
		if code != http.StatusOK || cred["enviada"] != true || sms.total() != antes+1 {
			t.Errorf("%s: depois da falha o reenvio entrega: %d %v", tipo, code, resp)
		}
	}
}

func TestReenvioContas11TelefoneInvalidoRecusaAntesDeTrocarASenha(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	id, codigo, senha, _ := professorTeste(t, fx, sms, nil)
	if _, err := fx.client.DB().Exec(`UPDATE projection_contas_pessoa SET telefone = '12' WHERE id = $1::uuid`, id); err != nil {
		t.Fatal(err)
	}
	antes := sms.total()
	code, resp := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", id), fx.token, nil)
	if code != http.StatusBadRequest && code != http.StatusUnprocessableEntity {
		t.Fatalf("telefone inválido: esperava 400/422, recebi %d %v", code, resp)
	}
	if sms.total() != antes {
		t.Fatal("nenhum SMS pode sair para telefone inválido")
	}
	if c, _ := loginStatus(t, fx, codigo, senha); c != http.StatusOK {
		t.Fatalf("a senha NÃO pode ter sido trocada quando o canal é inválido: %d", c)
	}
	if st := statusDaConta(t, fx, id); st != aggregates.StatusContaAtivo {
		t.Fatalf("a conta continua ativa: %s", st)
	}
}

func TestReenvioContas12CadastroComFalhaDeSMSNaoApagaNemDesativaSecretarioProfessorEEncarregado(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	sms.mu.Lock()
	sms.falhar = errors.New("provedor indisponível")
	sms.mu.Unlock()
	materia := criarMateriaTeste(t, fx, "Física "+uuid.NewString()[:4])
	casos := map[string]struct {
		caminho string
		corpo   map[string]any
	}{
		"secretario": {"/academia/secretarios", map[string]any{"nome": "Sec Falha", "genero": "feminino", "data_nascimento": "1990-05-10", "telefone": novoTelefone(), "email": "sec." + uuid.NewString()[:8] + "@teste.local", "permissoes": []string{"turmas.ver"}}},
		"professor": {"/academia/professores", map[string]any{"nome": "Prof Falha", "genero": "masculino", "data_nascimento": "1985-02-03", "telefone": novoTelefone(),
			"disciplinas": []map[string]any{{"materia_id": materia, "ano_academico": "1_ano_fundamental"}}}},
	}
	ids := map[string]string{}
	for tipo, c := range casos {
		code, resp := statusDe(t, fx, http.MethodPost, c.caminho, fx.token, c.corpo)
		cred, _ := dataMap(resp)["credenciais"].(map[string]any)
		if code != http.StatusCreated || cred["enviada"] != false {
			t.Fatalf("%s: o cadastro conclui mesmo com o SMS falhando: %d %v", tipo, code, resp)
		}
		ids[tipo], _ = dataMap(resp)["id"].(string)
	}
	telEnc := novoTelefone()
	cadastrarEscolar(t, fx, "Aluno Cadastro Falha", telEnc)
	ids["encarregado"], _ = encarregadoDoCadastro(t, fx, telEnc)
	for tipo, id := range ids {
		if st := statusDaConta(t, fx, id); st != aggregates.StatusContaAtivo {
			t.Errorf("%s: conta ativa depois da falha do SMS no cadastro: %s", tipo, st)
		}
	}
	// recuperável: com o provedor de volta, o reenvio entrega para os três
	sms.mu.Lock()
	sms.falhar = nil
	sms.mu.Unlock()
	secretarioSemEmail(t, fx, ids["secretario"])
	for tipo, plural := range map[string]string{"secretario": "secretarios", "professor": "professores", "encarregado": "encarregados"} {
		antes := sms.total()
		if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio(plural, ids[tipo]), fx.token, nil); c != http.StatusOK || sms.total() != antes+1 {
			t.Errorf("%s: o reenvio recupera a entrega: %d %v", tipo, c, r)
		}
	}
}

// ── Demonstração ────────────────────────────────────────────────────────────

func TestReenvioContas13NaDemonstracaoProfessorVaiPorEmailEEncarregadoEBarrado(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	var emails []string
	anterior, anteriorReenvio := apoio.EnviarEmailCredenciais, apoio.EnviarEmailCredenciaisReenviadas
	apoio.EnviarEmailCredenciais = func(_ *gin.Context, email, _, _, _ string) error { return nil }
	apoio.EnviarEmailCredenciaisReenviadas = func(_ *gin.Context, email, _, _, _ string) error { emails = append(emails, email); return nil }
	t.Cleanup(func() {
		apoio.EnviarEmailCredenciais, apoio.EnviarEmailCredenciaisReenviadas = anterior, anteriorReenvio
	})
	if c, r := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil); c != http.StatusCreated {
		t.Fatalf("demonstração: %d %v", c, r)
	}
	emailProf := "prof." + uuid.NewString()[:8] + "@teste.local"
	materia := criarMateriaTeste(t, fx, "Química "+uuid.NewString()[:4])
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/professores", fx.token, map[string]any{
		"nome": "Professor Demo", "genero": "masculino", "data_nascimento": "1985-02-03", "telefone": novoTelefone(), "email": emailProf,
		"disciplinas": []map[string]any{{"materia_id": materia, "ano_academico": "1_ano_fundamental"}},
	})
	if code != http.StatusCreated {
		t.Fatalf("professor na demonstração: %d %v", code, resp)
	}
	id, _ := dataMap(resp)["id"].(string)
	emails = nil
	antesSMS := sms.total()
	code, resp = statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", id), fx.token, nil)
	cred, _ := resp["credenciais"].(map[string]any)
	if code != http.StatusOK || cred["canal"] != "email" || cred["enviada"] != true || len(emails) != 1 || emails[0] != emailProf || sms.total() != antesSMS {
		t.Fatalf("na demonstração o professor recebe por e-mail e nenhum SMS sai: %d %v e-mails=%v", code, resp, emails)
	}
	// sem e-mail na demonstração: recusa ANTES de trocar a senha
	if _, err := fx.client.DB().Exec(`UPDATE projection_contas_pessoa SET email = NULL WHERE id = $1::uuid`, id); err != nil {
		t.Fatal(err)
	}
	liberarIntervaloDeReenvio(t, fx, "professor", id)
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", id), fx.token, nil); c != http.StatusBadRequest && c != http.StatusUnprocessableEntity {
		t.Fatalf("sem e-mail na demonstração: esperava 400/422, recebi %d %v", c, r)
	}
	if sms.total() != antesSMS {
		t.Fatal("a demonstração nunca emite SMS por conta do Spuri")
	}
	// encarregado: o SMS é por conta do Spuri, a demonstração o deixa de fora
	c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("encarregados", uuid.NewString()), fx.token, nil)
	if c != http.StatusForbidden {
		t.Fatalf("encarregado na demonstração: esperava 403 do módulo, recebi %d %v", c, r)
	}
}

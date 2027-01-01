package main

// Plano 2, Parte 50: secretário, professor e encarregado verificam o e-mail
// (link) e o telefone (código por SMS) e trocar o contacto anula a verificação.
// Sem envios reais: e-mail e SMS são capturados.

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/google/uuid"
)

var (
	reLinkDeVerificacao = regexp.MustCompile(`/verificar-email/([A-Za-z0-9_\-.=]+)`)
	reCodigoNoEmail     = regexp.MustCompile(`Seu código: (\d{6})`)
)

func TestParte50ContasPessoaVerificamEmailETelefone(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	mail := prepararEmail(t)

	_, _, secretario := criarSecretario(t, fx, sms, []string{"turmas.ver"})
	_, codigoProf, senhaProf, _ := professorTeste(t, fx, sms, nil)
	professor := entrarTrocandoSenha(t, fx, codigoProf, senhaProf)

	campos := camposCadastro("Estudante Com Encarregado")
	if rec := postCadastro(t, fx, campos); rec.Code != http.StatusCreated {
		t.Fatalf("cadastro: %d %s", rec.Code, rec.Body.String())
	}
	_, codigoEnc := encarregadoDoCadastro(t, fx, campos["telefone_encarregado"])
	encarregado := entrarTrocandoSenha(t, fx, codigoEnc, senhaDoSMSDe(t, sms, codigoEnc))

	for tipo, token := range map[string]string{"secretario": secretario, "professor": professor, "encarregado": encarregado} {
		t.Run(tipo, func(t *testing.T) {
			chamar := func(metodo, caminho string, corpo map[string]any, esperado int) map[string]any {
				t.Helper()
				code, resp := statusDe(t, fx, metodo, caminho, token, corpo)
				if code != esperado {
					t.Fatalf("%s %s: esperava %d, veio %d %v", metodo, caminho, esperado, code, resp)
				}
				return resp
			}
			perfil := func() map[string]any {
				t.Helper()
				return chamar(http.MethodGet, "/meu-perfil", nil, http.StatusOK)
			}

			// Parte 48: quem ativou pelo link já tem o e-mail verificado (o
			// secretário). Repõe o "por verificar" para percorrer o mesmo fluxo.
			if tipo == "secretario" {
				if perfil()["email_verificado"] != true {
					t.Fatalf("o link de ativação marca o e-mail como verificado: %v", perfil())
				}
				if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET email_verificado = FALSE WHERE conta_tipo = 'secretario' AND conta_id::text = $1`, perfil()["id"]); err != nil {
					t.Fatal(err)
				}
			}

			// E-mail: guardar, pedir o link, abrir.
			email := tipo + "." + uuid.NewString()[:12] + "@spuri.test"
			chamar(http.MethodPut, "/me/email", map[string]any{"email": email}, http.StatusOK)
			if perfil()["email_verificado"] != false {
				t.Fatalf("um e-mail novo nasce por verificar: %v", perfil())
			}
			chamar(http.MethodPost, "/email/verificar-email/solicitar", nil, http.StatusOK)
			enviados := mail.para(email)
			if len(enviados) == 0 {
				t.Fatal("o link de verificação não saiu para o e-mail da própria conta")
			}
			m := reLinkDeVerificacao.FindStringSubmatch(enviados[len(enviados)-1].Texto)
			if m == nil {
				t.Fatalf("e-mail sem link: %q", enviados[len(enviados)-1].Texto)
			}
			if code, resp := statusDe(t, fx, http.MethodPost, "/email/verificar-email/"+m[1], "", nil); code != http.StatusOK {
				t.Fatalf("abrir o link: %d %v", code, resp)
			}
			if perfil()["email_verificado"] != true {
				t.Fatalf("o e-mail devia estar verificado: %v", perfil())
			}

			// Telefone: estado, código por SMS, confirmação.
			telefone := perfil()["telefone"].(string)
			estado := chamar(http.MethodGet, "/me/telefone/verificacao", nil, http.StatusOK)
			if estado["disponivel"] != true || estado["verificado"] != false || estado["telefone_mascarado"] == nil {
				t.Fatalf("estado do telefone: %v", estado)
			}
			pedido := chamar(http.MethodPost, "/me/telefone/verificacao/solicitar", nil, http.StatusOK)
			chamar(http.MethodPost, "/me/telefone/verificacao/confirmar",
				map[string]any{"desafio_id": pedido["desafio_id"], "codigo": codigoDoSMS(t, sms, telefone)}, http.StatusOK)
			if estado = chamar(http.MethodGet, "/me/telefone/verificacao", nil, http.StatusOK); estado["verificado"] != true {
				t.Fatalf("o telefone devia estar verificado: %v", estado)
			}

			// Trocar o telefone anula a verificação (o código de troca vai ao número atual).
			novo := novoTelefone()
			code, resp := statusDe(t, fx, http.MethodPut, "/me/telefone", token, map[string]any{"telefone": novo})
			if code != http.StatusAccepted {
				t.Fatalf("trocar um telefone verificado pede código: %d %v", code, resp)
			}
			chamar(http.MethodPost, "/me/contato/confirmar",
				map[string]any{"desafio_id": resp["desafio_id"], "codigo": codigoDoSMS(t, sms, telefone)}, http.StatusOK)
			estado = chamar(http.MethodGet, "/me/telefone/verificacao", nil, http.StatusOK)
			if perfil()["telefone"] != novo || estado["verificado"] != false {
				t.Fatalf("o número novo nasce por verificar: %v %v", perfil()["telefone"], estado)
			}

			// Trocar o e-mail verificado também anula.
			outro := tipo + "." + uuid.NewString()[:12] + "@spuri.test"
			code, resp = statusDe(t, fx, http.MethodPut, "/me/email", token, map[string]any{"email": outro})
			if code != http.StatusAccepted {
				t.Fatalf("trocar um e-mail verificado pede código: %d %v", code, resp)
			}
			m = reCodigoNoEmail.FindStringSubmatch(mail.para(email)[len(mail.para(email))-1].Texto)
			if m == nil {
				t.Fatal("o e-mail de troca não traz o código")
			}
			chamar(http.MethodPost, "/me/contato/confirmar", map[string]any{"desafio_id": resp["desafio_id"], "codigo": m[1]}, http.StatusOK)
			if p := perfil(); p["email"] != outro || p["email_verificado"] != false {
				t.Fatalf("o e-mail novo nasce por verificar: %v", p)
			}
		})
	}
}

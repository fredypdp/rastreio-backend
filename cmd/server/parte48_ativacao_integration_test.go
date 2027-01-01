package main

// Plano 2, Parte 48 — link de ativação no lugar da senha por e-mail.

import (
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"spuri/internal/services"
)

type emailBrevo struct {
	para, assunto, texto, html string
}

type caixaBrevo struct {
	mu     sync.Mutex
	emails []emailBrevo
}

// brevoFalso recebe tudo o que o serviço de e-mail realmente enviaria.
func brevoFalso(t *testing.T) *caixaBrevo {
	t.Helper()
	caixa := &caixaBrevo{}
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var p struct {
			To []struct {
				Email string `json:"email"`
			} `json:"to"`
			Subject     string `json:"subject"`
			TextContent string `json:"textContent"`
			HTMLContent string `json:"htmlContent"`
		}
		_ = json.Unmarshal(b, &p)
		caixa.mu.Lock()
		for _, d := range p.To {
			caixa.emails = append(caixa.emails, emailBrevo{d.Email, p.Subject, p.TextContent, p.HTMLContent})
		}
		caixa.mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"messageId":"x"}`))
	}))
	anterior := services.BrevoAPIURL
	services.BrevoAPIURL = servidor.URL
	t.Cleanup(func() { services.BrevoAPIURL = anterior; servidor.Close() })
	t.Setenv("ENV", "production")
	t.Setenv("BREVO_API_KEY", "xkeysib-teste")
	t.Setenv("EMAIL_FROM", "spuri@example.com")
	return caixa
}

func (c *caixaBrevo) para(email string) []emailBrevo {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []emailBrevo
	for _, e := range c.emails {
		if strings.EqualFold(e.para, email) {
			out = append(out, e)
		}
	}
	return out
}

var (
	reChaveNoEmail = regexp.MustCompile(`/ativar-conta#([A-Za-z0-9_-]{20,})`)
	reEstilo       = regexp.MustCompile(`(?s)<style.*?</style>`)
	reTag          = regexp.MustCompile(`<[^>]*>`)
	reSeparador    = regexp.MustCompile(`[\s"',;:()=]+`)
)

// palavrasDoEmail são todos os pedaços visíveis que poderiam ser uma senha.
func palavrasDoEmail(e emailBrevo) []string {
	visivel := html.UnescapeString(reTag.ReplaceAllString(reEstilo.ReplaceAllString(e.html, " "), " "))
	vistas := map[string]bool{}
	var out []string
	for _, p := range reSeparador.Split(e.assunto+" "+e.texto+" "+visivel, -1) {
		for _, c := range []string{p, strings.Trim(p, ".!?<>[]")} {
			if len(c) >= 8 && len(c) <= 72 && !vistas[c] {
				vistas[c] = true
				out = append(out, c)
			}
		}
	}
	return out
}

// conferirEmailsSemSenha exige: exatamente n e-mails de ativação para o
// endereço e nenhuma palavra de nenhum e-mail dele que abra a conta.
func conferirEmailsSemSenha(t *testing.T, fx *turmaVinculoFixture, caixa *caixaBrevo, tabela, tipo, email string, n int) string {
	t.Helper()
	var hash string
	if err := fx.client.DB().QueryRow(`SELECT c.senha_hash FROM credenciais_conta c JOIN `+tabela+` p ON p.id = c.conta_id
		WHERE c.conta_tipo = $1 AND lower(p.email) = lower($2)`, tipo, email).Scan(&hash); err != nil {
		t.Fatalf("hash de %s: %v", email, err)
	}
	chave, ativacoes := "", 0
	for _, e := range caixa.para(email) {
		for _, p := range palavrasDoEmail(e) {
			if bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil {
				t.Fatalf("o e-mail %q para %s contém a senha da conta", e.assunto, email)
			}
		}
		if regexp.MustCompile(`(?i)senha tempor`).MatchString(e.texto + e.html) {
			t.Fatalf("o e-mail %q fala de senha temporária", e.assunto)
		}
		if m := reChaveNoEmail.FindStringSubmatch(e.texto); m != nil {
			chave, ativacoes = m[1], ativacoes+1
		}
	}
	if ativacoes != n {
		t.Fatalf("%s: esperava %d e-mail(s) de ativação, houve %d (%d e-mails)", email, n, ativacoes, len(caixa.para(email)))
	}
	return chave
}

func emailNovo(prefixo string) string { return prefixo + "." + uuid.NewString()[:10] + "@teste.local" }

func TestParte48NenhumEmailLevaSenha(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	caixa := brevoFalso(t)
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	tokenFPP := tokenDe(t, fppID, "admin")
	exigir := func(passo string, code, quer int, resp map[string]any) {
		t.Helper()
		if code != quer {
			t.Fatalf("%s: %d %v", passo, code, resp)
		}
	}

	// Administrador: criação e reenvio.
	emailAdmin := emailNovo("adm")
	code, resp := statusDe(t, fx, http.MethodPost, "/dominis/register", tokenFPP, map[string]any{
		"nome": "Admin Novo", "email": emailAdmin, "telefone": novoTelefone(), "role": "adm",
	})
	exigir("criar administrador", code, http.StatusCreated, resp)
	primeira := conferirEmailsSemSenha(t, fx, caixa, "projection_admins", "admin", emailAdmin, 1)
	idAdmin := dataMap(resp)["id"].(string)
	if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET sessoes_validas_desde = now() - interval '1 hour' WHERE conta_id::text = $1`, idAdmin); err != nil {
		t.Fatal(err)
	}
	code, resp = statusDe(t, fx, http.MethodPost, "/dominis/administradores/"+idAdmin+"/credenciais/reenviar", tokenFPP, map[string]any{})
	exigir("reenviar ao administrador", code, http.StatusOK, resp)
	segunda := conferirEmailsSemSenha(t, fx, caixa, "projection_admins", "admin", emailAdmin, 2)
	if primeira == segunda {
		t.Fatal("o reenvio deve criar outra chave")
	}

	// Instituição criada pelo FPP: cadastro e reenvio.
	emailInst := emailNovo("inst")
	corpo := pedidoAcademia(emailInst)
	delete(corpo, "senha")
	code, resp = statusDe(t, fx, http.MethodPost, "/dominis/academia/cadastro", tokenFPP, corpo)
	exigir("cadastro pelo FPP", code, http.StatusCreated, resp)
	conferirEmailsSemSenha(t, fx, caixa, "projection_academias", "academia", emailInst, 1)
	codigo := resp["codigo_academia"].(string)
	if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET sessoes_validas_desde = now() - interval '1 hour' WHERE conta_id::text = $1`, dataMap(resp)["id"]); err != nil {
		t.Fatal(err)
	}
	code, resp = statusDe(t, fx, http.MethodPost, "/dominis/academias/"+codigo+"/credenciais/reenviar", tokenFPP, map[string]any{})
	exigir("reenviar à instituição", code, http.StatusOK, resp)
	conferirEmailsSemSenha(t, fx, caixa, "projection_academias", "academia", emailInst, 2)

	// Secretário: criação e reenvio.
	emailSec := emailNovo("sec")
	code, resp = statusDe(t, fx, http.MethodPost, "/academia/secretarios", fx.token, map[string]any{
		"nome": "Secretaria Nova", "genero": "feminino", "data_nascimento": "1990-05-10",
		"telefone": novoTelefone(), "email": emailSec, "permissoes": []string{"turmas.ver"},
	})
	exigir("criar secretário", code, http.StatusCreated, resp)
	conferirEmailsSemSenha(t, fx, caixa, "projection_contas_pessoa", "secretario", emailSec, 1)
	idSec := dataMap(resp)["id"].(string)
	liberarIntervaloDeReenvio(t, fx, "secretario", idSec)
	code, resp = statusDe(t, fx, http.MethodPost, caminhoReenvio("secretarios", idSec), fx.token, nil)
	exigir("reenviar ao secretário", code, http.StatusOK, resp)
	conferirEmailsSemSenha(t, fx, caixa, "projection_contas_pessoa", "secretario", emailSec, 2)
	if sms.total() != 0 {
		t.Fatalf("nenhum destes envios usa SMS: %d", sms.total())
	}
}

func TestParte48ProfessorNaDemonstracaoRecebeLink(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	caixa := brevoFalso(t)
	if c, r := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil); c != http.StatusCreated {
		t.Fatalf("demonstração: %d %v", c, r)
	}
	email := emailNovo("prof")
	materia := criarMateriaTeste(t, fx, "Física "+uuid.NewString()[:4])
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/professores", fx.token, map[string]any{
		"nome": "Professor Link", "genero": "masculino", "data_nascimento": "1985-02-03", "telefone": novoTelefone(), "email": email,
		"disciplinas": []map[string]any{{"materia_id": materia, "ano_academico": "1_ano_fundamental"}},
	})
	if code != http.StatusCreated {
		t.Fatalf("professor: %d %v", code, resp)
	}
	conferirEmailsSemSenha(t, fx, caixa, "projection_contas_pessoa", "professor", email, 1)
	id := dataMap(resp)["id"].(string)
	liberarIntervaloDeReenvio(t, fx, "professor", id)
	if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("professores", id), fx.token, nil); c != http.StatusOK {
		t.Fatalf("reenvio: %d %v", c, r)
	}
	conferirEmailsSemSenha(t, fx, caixa, "projection_contas_pessoa", "professor", email, 2)
	if sms.total() != 0 {
		t.Fatalf("a demonstração não emite SMS: %d", sms.total())
	}
}

// secretarioComLink cria um secretário e devolve id, código e a chave enviada.
func secretarioComLink(t *testing.T, fx *turmaVinculoFixture, enviados *[]envioAtivacao) (id, codigo, chave, email string) {
	t.Helper()
	email = emailNovo("sec")
	antes := len(*enviados)
	code, resp := statusDe(t, fx, http.MethodPost, "/academia/secretarios", fx.token, map[string]any{
		"nome": "Secretaria Link", "genero": "feminino", "data_nascimento": "1990-05-10",
		"telefone": novoTelefone(), "email": email, "permissoes": []string{"turmas.ver"},
	})
	if code != http.StatusCreated || len(*enviados) != antes+1 {
		t.Fatalf("criar secretário: %d %v", code, resp)
	}
	d := dataMap(resp)
	return d["id"].(string), d["codigo"].(string), (*enviados)[antes].chave, email
}

func tentarAtivar(fx *turmaVinculoFixture, chave, senha string) (int, map[string]any) {
	rec, resp := chamarJSON(fx, http.MethodPost, "/ativar-conta", "", map[string]any{"chave": chave, "nova_senha": senha})
	return rec.Code, resp
}

func TestParte48ChaveDeUsoUnicoEInvalidacoes(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	t.Setenv("ENV", "production")
	enviados := capturarAtivacao(t)

	id, codigo, chave, _ := secretarioComLink(t, fx, enviados)
	// Só o hash é guardado.
	var emClaro int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM chaves_ativacao WHERE chave_hash = $1`, chave).Scan(&emClaro); err != nil || emClaro != 0 {
		t.Fatalf("a chave não pode ser guardada em claro: %d %v", emClaro, err)
	}
	var horas float64
	if err := fx.client.DB().QueryRow(`SELECT EXTRACT(EPOCH FROM expira_em - criada_em)/3600 FROM chaves_ativacao WHERE conta_id::text = $1 AND usada_em IS NULL AND invalidada_em IS NULL`, id).Scan(&horas); err != nil || horas != 72 {
		t.Fatalf("validade: %v %v", horas, err)
	}
	// Senha fraca não gasta a chave.
	if c, r := tentarAtivar(fx, chave, "123"); c == http.StatusOK {
		t.Fatalf("senha fraca: %d %v", c, r)
	}
	// Pedidos simultâneos: um só consegue.
	resultados := make(chan int, 6)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, _ := tentarAtivar(fx, chave, senhaDeAtivacao)
			resultados <- c
		}()
	}
	wg.Wait()
	close(resultados)
	certos := 0
	for c := range resultados {
		if c == http.StatusOK {
			certos++
		} else if c != http.StatusBadRequest {
			t.Errorf("status inesperado: %d", c)
		}
	}
	if certos != 1 {
		t.Fatalf("a chave é de uso único: %d sucessos", certos)
	}
	code, login := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigo, "senha": senhaDeAtivacao})
	if code.Code != http.StatusOK || login["deve_alterar_senha"] == true {
		t.Fatalf("login depois de ativar: %d %v", code.Code, login)
	}
	var verificado bool
	if err := fx.client.DB().QueryRow(`SELECT email_verificado FROM credenciais_conta WHERE conta_id::text = $1`, id).Scan(&verificado); err != nil || !verificado {
		t.Fatalf("o link marca o e-mail como verificado: %v %v", verificado, err)
	}

	// Usada, inventada e expirada respondem igual.
	_, usada := tentarAtivar(fx, chave, "OutraSenha#2026")
	_, inventada := tentarAtivar(fx, "nao-existe-esta-chave", "OutraSenha#2026")
	id2, _, chave2, _ := secretarioComLink(t, fx, enviados)
	if _, err := fx.client.DB().Exec(`UPDATE chaves_ativacao SET expira_em = now() - interval '1 second' WHERE conta_id::text = $1`, id2); err != nil {
		t.Fatal(err)
	}
	c, expirada := tentarAtivar(fx, chave2, "OutraSenha#2026")
	if c != http.StatusBadRequest {
		t.Fatalf("expirada: %d %v", c, expirada)
	}
	iguais := func(a, b map[string]any) bool {
		ja, _ := json.Marshal(semCamposVariaveis(a))
		jb, _ := json.Marshal(semCamposVariaveis(b))
		return string(ja) == string(jb)
	}
	if !iguais(usada, inventada) || !iguais(usada, expirada) {
		t.Fatalf("respostas diferentes: %v / %v / %v", usada, inventada, expirada)
	}

	// Reenviar, desativar, trocar a senha e trocar o e-mail matam o link.
	invalida := func(caso string, mexer func(id, codigo string)) {
		t.Helper()
		idX, codX, chaveX, _ := secretarioComLink(t, fx, enviados)
		mexer(idX, codX)
		if c, r := tentarAtivar(fx, chaveX, senhaDeAtivacao); c != http.StatusBadRequest {
			t.Fatalf("%s: o link antigo devia ter morrido: %d %v", caso, c, r)
		}
	}
	sql := func(q string, args ...any) {
		t.Helper()
		if _, err := fx.client.DB().Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	invalida("reenvio", func(id, _ string) {
		liberarIntervaloDeReenvio(t, fx, "secretario", id)
		if c, r := statusDe(t, fx, http.MethodPost, caminhoReenvio("secretarios", id), fx.token, nil); c != http.StatusOK {
			t.Fatalf("reenvio: %d %v", c, r)
		}
	})
	invalida("desativar e reativar", func(id, _ string) {
		for _, acao := range []string{"desativar", "ativar"} {
			if c, r := statusDe(t, fx, http.MethodPut, "/academia/secretarios/"+id+"/"+acao, fx.token, map[string]any{"motivo": "teste da parte 48"}); c != http.StatusOK {
				t.Fatalf("%s: %d %v", acao, c, r)
			}
		}
	})
	invalida("senha trocada", func(id, _ string) {
		sql(`UPDATE credenciais_conta SET senha_hash = 'outra' WHERE conta_id::text = $1`, id)
	})
	invalida("e-mail trocado", func(id, _ string) {
		sql(`UPDATE projection_contas_pessoa SET email = $2 WHERE id::text = $1`, id, emailNovo("troca"))
	})
}

// semCamposVariaveis tira o que muda de pedido para pedido numa resposta de erro.
func semCamposVariaveis(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		if k != "timestamp" && k != "request_id" {
			out[k] = v
		}
	}
	return out
}

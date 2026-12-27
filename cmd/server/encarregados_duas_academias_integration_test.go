package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/projections"
)

// Parte 15: um encarregado com educandos em DUAS academias. Cada uma vê só os
// seus; o botão de reenvio (pode_reenviar_credenciais) diz o mesmo que a rota.
func TestParte15EncarregadoComEducandosEmDuasAcademias(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	outra, err := middleware.GenerateToken(fx.outraAcademia.ID, "academia")
	if err != nil {
		t.Fatal(err)
	}
	tel := novoTelefone()
	cadastrar := func(token, nome string) (string, map[string]any) {
		t.Helper()
		campos := camposCadastro(nome)
		campos["telefone_encarregado"], campos["encarregado_telefone"], campos["encarregado_bilhete_identidade"] = tel, tel, "BI"+tel
		rec, r := chamarMultipart(t, fx, http.MethodPost, "/academia/estudante/register", token, campos, "cedula_estudante", "bi_encarregado")
		if rec.Code != http.StatusCreated {
			t.Fatalf("cadastro de %s: %d %s", nome, rec.Code, rec.Body.String())
		}
		aplicarEventosEstudante(t, fx, dataMap(r)["id"].(string), 0)
		// Os períodos de vínculo (regra 21) vêm da sua própria projeção.
		if err := projections.NewEstudanteVinculosProjection(fx.client).Rebuild(); err != nil {
			t.Fatal(err)
		}
		return codigoEstudante(r), dataMap(r)["encarregado"].(map[string]any)
	}
	detalhe := func(token, caminho string) map[string]any {
		t.Helper()
		rec, r := chamarJSON(fx, http.MethodGet, caminho, token, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", caminho, rec.Code, rec.Body.String())
		}
		return r["data"].(map[string]any)
	}

	meu, enc := cadastrar(fx.token, "Aluno Da Primeira")
	codEnc, idEnc := enc["codigo"].(string), enc["id"].(string)
	if _, err := fx.client.DB().Exec(`INSERT INTO projection_turmas (id, codigo_turma, codigo_academia, nivel, turno, estudantes, status, created_at)
		SELECT $1, 'T-ENC-1', codigo_academia, 'fundamental', 'manha', jsonb_build_array($2::text), 'ativo', now()
		  FROM projection_estudantes WHERE codigo_estudante = $2`, uuid.New(), meu); err != nil {
		t.Fatal(err)
	}

	// Só uma academia: turma e ano aparecem, e ela pode reenviar.
	d := detalhe(fx.token, "/academia/encarregados/"+codEnc)
	aluno := d["educandos"].([]any)[0].(map[string]any)
	if aluno["turma"] != "T-ENC-1" || aluno["ano"] != "1_ano_fundamental" {
		t.Fatalf("turma e ano do educando: %v", aluno)
	}
	if d["pode_reenviar_credenciais"] != true || d["deve_alterar_senha"] != true {
		t.Fatalf("academia única com conta por confirmar: %v", d)
	}
	_, _, semCred := criarSecretario(t, fx, sms, []string{"encarregados.ver"})
	_, _, comCred := criarSecretario(t, fx, sms, []string{"encarregados.ver", "estudantes.credenciais"})
	if detalhe(semCred, "/academia/encarregados/"+codEnc)["pode_reenviar_credenciais"] != false {
		t.Fatal("secretário sem estudantes.credenciais não vê o reenvio")
	}
	if detalhe(comCred, "/academia/encarregados/"+codEnc)["pode_reenviar_credenciais"] != true {
		t.Fatal("secretário com estudantes.credenciais vê o reenvio")
	}

	dela, outroEnc := cadastrar(outra, "Aluno Da Segunda")
	if outroEnc["codigo"] != codEnc {
		t.Fatalf("o encarregado devia ser o mesmo: %v", outroEnc)
	}
	for _, caso := range []struct{ token, proprio, alheio string }{{fx.token, meu, dela}, {outra, dela, meu}} {
		rec, r := chamarJSON(fx, http.MethodGet, "/academia/encarregados?busca="+tel, caso.token, nil)
		if rec.Code != http.StatusOK || r["total"].(float64) != 1 {
			t.Fatalf("lista: %d %s", rec.Code, rec.Body.String())
		}
		item := r["data"].([]any)[0].(map[string]any)
		if item["total_educandos"].(float64) != 1 || item["pode_reenviar_credenciais"] != false {
			t.Fatalf("cada academia conta só os seus e não reenvia: %v", item)
		}
		rec, r = chamarJSON(fx, http.MethodGet, "/academia/encarregados/"+codEnc, caso.token, nil)
		educandos := r["data"].(map[string]any)["educandos"].([]any)
		if len(educandos) != 1 || educandos[0].(map[string]any)["codigo_estudante"] != caso.proprio || strings.Contains(rec.Body.String(), caso.alheio) {
			t.Fatalf("o detalhe não pode mostrar o educando da outra academia: %s", rec.Body.String())
		}
	}
	// A rota de reenvio concorda com o botão escondido.
	rec, r := chamarJSON(fx, http.MethodPost, "/encarregados/"+idEnc+"/credenciais/reenviar", fx.token, nil)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "reenvio_indisponivel") {
		t.Fatalf("reenvio com educandos em duas academias: %d %v", rec.Code, r)
	}

	// Administração: vê os dois, com a instituição de cada um, e não reenvia.
	admin, _ := criarAdminParaTeste(t, fx, criarAdminCriador(t, fx), "fpp", "SenhaFpp#12345")
	d = detalhe(tokenDe(t, admin, "admin"), "/dominis/encarregados/"+codEnc)
	academias := map[any]bool{}
	for _, e := range d["educandos"].([]any) {
		m := e.(map[string]any)
		academias[m["codigo_academia"]] = true
		if m["nome_academia"] == nil {
			t.Fatalf("falta o nome da instituição: %v", m)
		}
	}
	if len(academias) != 2 || d["pode_reenviar_credenciais"] != false {
		t.Fatalf("visão do administrador: %v", d)
	}
}

// Parte 31: na demonstração o secretário também recebe por e-mail (nenhum SMS), e
// sem e-mail o cadastro é recusado.
func TestParte31SecretarioNaDemonstracao(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	if code, r := statusDe(t, fx, http.MethodPost, "/academia/modulos/demonstracao", fx.token, nil); code != http.StatusCreated {
		t.Fatalf("iniciar demonstração: %d %v", code, r)
	}
	var destino string
	anterior := apoio.EnviarEmailCredenciais
	apoio.EnviarEmailCredenciais = func(_ *gin.Context, email, _, _, _ string) error { destino = email; return nil }
	defer func() { apoio.EnviarEmailCredenciais = anterior }()
	corpo := map[string]any{"nome": "Secretaria Demo", "genero": "feminino", "data_nascimento": "1990-05-10", "telefone": novoTelefone(), "permissoes": []string{"turmas.ver"}}
	if code, r := statusDe(t, fx, http.MethodPost, "/academia/secretarios", fx.token, corpo); code != http.StatusBadRequest {
		t.Fatalf("demonstração sem e-mail: %d %v", code, r)
	}
	email := "demo-" + uuid.NewString()[:8] + "@teste.local"
	corpo["email"] = email
	code, r := statusDe(t, fx, http.MethodPost, "/academia/secretarios", fx.token, corpo)
	cred, _ := dataMap(r)["credenciais"].(map[string]any)
	if code != http.StatusCreated || cred["canal"] != "email" || cred["enviada"] != true || destino != email || sms.total() != 0 {
		t.Fatalf("demonstração: %d %v (SMS %d)", code, r, sms.total())
	}
}

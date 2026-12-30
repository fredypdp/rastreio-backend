package main

// Plano 1, Parte 26: SMS manual da academia (individual, coletivo e citação).

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestParte26EnvioColetivoComCitacaoPreviaECota(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	correrNotificacoes(t, fx.client)
	codigo := fx.academia.CodigoAcademia

	// Dois educandos do mesmo encarregado e um de outro.
	primeiro := camposCadastro("Ana Parte Vinte")
	tel := primeiro["encarregado_telefone"]
	cadastrar := func(campos map[string]string) (string, string) {
		t.Helper()
		rec := postCadastro(t, fx, campos)
		if rec.Code != http.StatusCreated {
			t.Fatalf("cadastro: %d %s", rec.Code, rec.Body.String())
		}
		resp := decodeMap(t, rec.Body.Bytes())
		id := dataMap(resp)["id"].(string)
		aplicarEventosEstudante(t, fx, id, 0)
		return id, codigoEstudante(resp)
	}
	ana, _ := cadastrar(primeiro)
	irmao := camposCadastro("Bruno Parte Vinte")
	for _, k := range []string{"telefone_encarregado", "encarregado_telefone", "encarregado_bilhete_identidade"} {
		irmao[k] = primeiro[k]
	}
	cadastrar(irmao)
	outro := camposCadastro("Carla Parte Vinte")
	cadastrar(outro)

	// Professor sem telefone válido: fica listado, não bloqueia.
	professor := uuid.New()
	if _, err := fx.client.DB().Exec(`INSERT INTO projection_contas_pessoa (id, tipo, codigo, nome, genero, data_nascimento, telefone, codigo_academia, academia_id, created_at)
		VALUES ($1, 'professor', $2, 'Paulo Sem Telefone', 'masculino', '1980-01-01', 'x', $3, $4, now())`,
		professor, "PF"+uuid.NewString()[:6], codigo, fx.academia.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`INSERT INTO sms_cotas (dono, saldo, base_alerta) VALUES ($1, 50, 50)
		ON CONFLICT (dono) DO UPDATE SET saldo = 50`, codigo); err != nil {
		t.Fatal(err)
	}
	cota := func() int { return contar(t, fx, `SELECT saldo FROM sms_cotas WHERE dono = $1`, codigo) }
	enviados := func() int { return len(sms.para(tel)) + len(sms.para(outro["encarregado_telefone"])) }

	const base = "/academia/comunicacao/sms"
	previa := func(corpo map[string]any) map[string]any {
		t.Helper()
		code, resp := statusDe(t, fx, http.MethodPost, base+"/previa", fx.token, corpo)
		if code != http.StatusOK {
			t.Fatalf("prévia: %d %v", code, resp)
		}
		return dadosDe(resp)
	}
	alunos := map[string]any{"tipos": []string{"estudante"}, "busca": "parte vinte"}

	// Mesmo telefone e mesmo texto: um SMS só. O nível escolar vai ao encarregado.
	d := previa(map[string]any{"texto": "Reuniao amanha.", "filtros": alunos})
	if d["total_usuarios"] != float64(3) || len(d["usuarios"].([]any)) != 3 || d["total_sms"] != float64(2) || d["pode_enviar"] != true {
		t.Fatalf("sem citação: %v", d)
	}
	// Textos finais diferentes são separados; só o primeiro nome entra.
	texto := "Bom dia [usuario.nome], reuniao amanha."
	d = previa(map[string]any{"texto": texto, "filtros": alunos})
	if d["total_sms"] != float64(3) || !strings.Contains(d["destinatarios"].([]any)[0].(map[string]any)["texto"].(string), "Bom dia Ana,") {
		t.Fatalf("com citação: %v", d)
	}
	// Citar um usuário específico.
	if x := previa(map[string]any{"texto": texto, "filtros": alunos, "citado": map[string]any{"tipo": "professor", "id": professor}}); x["total_sms"] != float64(2) ||
		!strings.Contains(x["destinatarios"].([]any)[0].(map[string]any)["texto"].(string), "Bom dia Paulo,") {
		t.Fatalf("citado específico: %v", x)
	}
	if x := previa(map[string]any{"texto": "Aviso", "filtros": map[string]any{"tipos": []string{"professor"}}}); x["total_sms"] != float64(0) || x["total_ignorados"] != float64(1) {
		t.Fatalf("sem telefone: %v", x)
	}
	if x := previa(map[string]any{"texto": "Aviso", "filtros": map[string]any{"tipos": []string{"estudante"}, "genero": "feminino", "busca": "parte vinte"}}); x["total_usuarios"] != float64(0) {
		t.Fatalf("filtro de gênero: %v", x)
	}
	if x := previa(map[string]any{"texto": "Aviso", "filtros": map[string]any{"tipos": []string{"estudante"}, "financeiro": "em_dia", "busca": "parte vinte"}}); x["total_usuarios"] != float64(3) {
		t.Fatalf("filtro financeiro: %v", x)
	}
	if x := previa(map[string]any{"texto": strings.Repeat("a", 161), "usuarios": []any{map[string]any{"tipo": "estudante", "id": ana}}}); x["total_sms"] != float64(0) {
		t.Fatalf("o limite conta depois da troca: %v", x)
	}

	// Recusas.
	for nome, corpo := range map[string]map[string]any{
		"citação desconhecida": {"texto": "Ola [usuario.sobrenome]", "filtros": alunos},
		"usuário de fora":      {"texto": "Ola", "usuarios": []any{map[string]any{"tipo": "estudante", "id": uuid.New()}}},
		"citado de fora":       {"texto": texto, "filtros": alunos, "citado": map[string]any{"tipo": "estudante", "id": uuid.New()}},
		"sem tipos":            {"texto": "Ola", "filtros": map[string]any{}},
	} {
		if code, resp := statusDe(t, fx, http.MethodPost, base+"/previa", fx.token, corpo); code != http.StatusBadRequest {
			t.Errorf("%s: %d %v", nome, code, resp)
		}
	}

	// Enviar exige a confirmação da prévia e não repete.
	antes := enviados() // o cadastro já mandou as credenciais
	corpo := map[string]any{"texto": texto, "filtros": alunos, "envio_id": uuid.NewString(), "confirmacao": "outra"}
	if code, resp := statusDe(t, fx, http.MethodPost, base+"/envios", fx.token, corpo); code != http.StatusConflict || codigoDeErro(resp) != "previa_desatualizada" {
		t.Fatalf("sem confirmar: %d %v", code, resp)
	}
	corpo["confirmacao"] = previa(map[string]any{"texto": texto, "filtros": alunos})["confirmacao"]
	for i, esperados := range []float64{3, 0} {
		code, resp := statusDe(t, fx, http.MethodPost, base+"/envios", fx.token, corpo)
		if code != http.StatusOK || dadosDe(resp)["enfileirados"] != esperados {
			t.Fatalf("envio %d: %d %v", i, code, resp)
		}
	}
	processarFila(t, fx)
	if enviados()-antes != 3 || cota() != 47 {
		t.Fatalf("saíram %d, cota %d", enviados()-antes, cota())
	}

	// Sem cota para todos: nada entra. Teto diário também.
	if _, err := fx.client.DB().Exec(`UPDATE sms_cotas SET saldo = 1 WHERE dono = $1`, codigo); err != nil {
		t.Fatal(err)
	}
	novo := map[string]any{"texto": "Outro aviso [usuario.nome]", "filtros": alunos}
	novo["confirmacao"], novo["envio_id"] = previa(novo)["confirmacao"], uuid.NewString()
	if code, resp := statusDe(t, fx, http.MethodPost, base+"/envios", fx.token, novo); code != http.StatusConflict || codigoDeErro(resp) != "cota_sms_insuficiente" || cota() != 1 {
		t.Fatalf("cota insuficiente: %d %v (%d)", code, resp, cota())
	}
	if _, err := fx.client.DB().Exec(`UPDATE sms_cotas SET saldo = 50 WHERE dono = $1`, codigo); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`INSERT INTO notificacoes_limites_academia (academia_id, teto_diario, limite_por_destinatario)
		VALUES ($1, 4, 3) ON CONFLICT (academia_id) DO UPDATE SET teto_diario = 4`, fx.academia.ID); err != nil {
		t.Fatal(err)
	}
	if code, resp := statusDe(t, fx, http.MethodPost, base+"/envios", fx.token, novo); code != http.StatusConflict || codigoDeErro(resp) != "limite_diario_sms" || cota() != 50 {
		t.Fatalf("teto diário: %d %v", code, resp)
	}
	processarFila(t, fx)
	if enviados()-antes != 3 {
		t.Fatalf("nada mais podia sair: %d", enviados()-antes)
	}
	if code, _ := statusDe(t, fx, http.MethodPost, base+"/previa", "", map[string]any{}); code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d", code)
	}
}

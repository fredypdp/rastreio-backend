package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/finance"
	"spuri/internal/middleware"
	"spuri/internal/projections"
)

// Plano de Atualizações 2, Parte 13 — regras 21 e 22, ponta a ponta (router
// real, PostgreSQL real).
//
//	Regra 21: a academia só acessa os dados de uma pessoa nos períodos em que ela
//	          esteve vinculada e no que foi registrado com o código dela; o
//	          secretário tem o MESMO limite da academia em nome de quem trabalha.
//	Regra 22: todo fato registra a academia e as partes envolvidas.

// transferido é o cenário "estudante escolar com encarregado, que esteve na
// academia A (período já encerrado) e agora está na B".
type transferido struct {
	cod, estID, encID string
	tokA, tokB, tokC  string
}

func cenarioTransferido(t *testing.T, fx *turmaVinculoFixture, nome string) transferido {
	t.Helper()
	resp := cadastrarEscolar(t, fx, nome, novoTelefone())
	cod := codigoEstudante(resp)
	estID := dataMap(resp)["id"].(string)
	aplicarEventosEstudante(t, fx, estID, 0)
	aplicarEventos(t, fx, estID, 0, projections.NewEstudanteVinculosProjection(fx.client).Handle)

	sql := func(q string, a ...any) {
		t.Helper()
		if _, err := fx.client.DB().Exec(q, a...); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	// A: vinculada de 3 h atrás até 1 h atrás (encerrado). B: de 1 h atrás em diante.
	sql(`UPDATE projection_estudante_vinculos SET vinculado_em = now() - interval '3 hours', desvinculado_em = now() - interval '1 hour'
	      WHERE codigo_estudante = $1 AND codigo_academia = $2`, cod, fx.academia.CodigoAcademia)
	sql(`UPDATE projection_estudantes SET codigo_academia = $2, status = 'ativo' WHERE codigo_estudante = $1`, cod, fx.outraAcademia.CodigoAcademia)
	sql(`INSERT INTO projection_estudante_vinculos (estudante_id,codigo_estudante,codigo_academia,tipo_ensino,ano_academico,evento_tipo,evento_version,vinculado_em)
	     VALUES ($1,$2,$3,'fundamental','1_ano_fundamental','EstudanteReintegrado',1, now() - interval '1 hour')`, estID, cod, fx.outraAcademia.CodigoAcademia)
	sql(`UPDATE projection_encarregado_educandos SET vinculado_em = now() - interval '3 hours' WHERE codigo_estudante = $1 AND desvinculado_em IS NULL`, cod)

	var encID string
	if err := fx.client.DB().QueryRow(`SELECT encarregado_id::text FROM projection_encarregado_educandos WHERE codigo_estudante = $1 AND desvinculado_em IS NULL`, cod).Scan(&encID); err != nil {
		t.Fatalf("encarregado do educando: %v", err)
	}
	terceira := criarAcademiaCorrecao(t, fx.repository, time.Now().UnixNano(), "Y")
	tokB, _ := middleware.GenerateToken(fx.outraAcademia.ID, "academia")
	tokC, _ := middleware.GenerateToken(terceira.ID, "academia")
	return transferido{cod: cod, estID: estID, encID: encID, tokA: fx.token, tokB: tokB, tokC: tokC}
}

func comToken(fx *turmaVinculoFixture, token string) *turmaVinculoFixture {
	c := *fx
	c.token = token
	return &c
}

// ── Regra 22: ledger ─────────────────────────────────────────────────────────

func lerEnvoltorio(t *testing.T, fx *turmaVinculoFixture, consulta string, args ...any) map[string]any {
	t.Helper()
	var bruto []byte
	if err := fx.client.DB().QueryRow(consulta, args...).Scan(&bruto); err != nil {
		t.Fatalf("ler envoltório: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(bruto, &m); err != nil {
		t.Fatalf("envoltório inválido: %v (%s)", err, bruto)
	}
	return m
}

func submapa(t *testing.T, m map[string]any, chave string) map[string]any {
	t.Helper()
	v, ok := m[chave].(map[string]any)
	if !ok {
		t.Fatalf("falta %q em %v", chave, m)
	}
	return v
}

func TestRegra22LedgerGravaAcademiaAtorSujeitoEPartes(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)

	// 1) A própria academia cadastra o estudante.
	resp := cadastrarEscolar(t, fx, "Estudante Envoltorio Academia", novoTelefone())
	cod := codigoEstudante(resp)
	estID := dataMap(resp)["id"].(string)

	env := lerEnvoltorio(t, fx, `SELECT metadata->'envoltorio' FROM spuri_ledger WHERE aggregate_id = $1 ORDER BY id LIMIT 1`, estID)
	if env["academia"] != fx.academia.CodigoAcademia {
		t.Fatalf("academia do fato: esperava %s, veio %v (%v)", fx.academia.CodigoAcademia, env["academia"], env)
	}
	if ator := submapa(t, env, "ator"); ator["tipo"] != "academia" || ator["id"] != fx.academia.ID.String() {
		t.Fatalf("ator: %v", ator)
	}
	if suj := submapa(t, env, "sujeito"); suj["tipo"] != "Estudante" || suj["id"] != estID {
		t.Fatalf("sujeito: %v", suj)
	}
	if partes := submapa(t, env, "partes"); partes["estudante"] != cod {
		t.Fatalf("partes.estudante: esperava %s, veio %v", cod, partes)
	}

	// 2) Um secretário (com a permissão) cadastra outro: o ator é o secretário,
	// a conta é a academia, e o vínculo do secretário com a academia é citado.
	secID, _, tokSec := criarSecretario(t, fx, sms, []string{"estudantes.cadastrar", "estudantes.ver"})
	campos := camposCadastro("Estudante Envoltorio Secretario")
	campos["telefone_encarregado"] = novoTelefone()
	campos["encarregado_telefone"] = campos["telefone_encarregado"]
	campos["encarregado_bilhete_identidade"] = "BI" + geraDigitosTurmaVinculo(9) + "LA042"
	b, ct := montarMultipartCadastroEstudante(t, campos, true)
	req := httptest.NewRequest(http.MethodPost, "/academia/estudante/register", b)
	req.Header.Set("Authorization", "Bearer "+tokSec)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	fx.router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("cadastro pelo secretário: %d %s", w.Code, w.Body.String())
	}
	estSec := dataMap(decodeMap(t, w.Body.Bytes()))["id"].(string)
	env = lerEnvoltorio(t, fx, `SELECT metadata->'envoltorio' FROM spuri_ledger WHERE aggregate_id = $1 ORDER BY id LIMIT 1`, estSec)
	if env["academia"] != fx.academia.CodigoAcademia {
		t.Fatalf("academia (secretário): %v", env)
	}
	if ator := submapa(t, env, "ator"); ator["tipo"] != "secretario" || ator["id"] != secID {
		t.Fatalf("o ator deveria ser o secretário: %v", ator)
	}
	if conta := submapa(t, env, "conta"); conta["tipo"] != "academia" {
		t.Fatalf("a conta em nome de quem se agiu deveria ser a academia: %v", conta)
	}
	partes := submapa(t, env, "partes")
	if partes["secretario"] != secID {
		t.Fatalf("partes.secretario: %v", partes)
	}
	vinc := submapa(t, env, "vinculo")
	var abertoID string
	if err := fx.client.DB().QueryRow(`SELECT id::text FROM vinculos_conta_academia WHERE conta_id = $1 AND desvinculado_em IS NULL`, secID).Scan(&abertoID); err != nil {
		t.Fatal(err)
	}
	if vinc["tipo"] != "secretario_academia" || vinc["id"] != abertoID {
		t.Fatalf("vínculo do secretário: esperava %s, veio %v", abertoID, vinc)
	}
}

// ── Regra 22: auditoria_crud ─────────────────────────────────────────────────

func TestRegra22AuditoriaCrudGravaEnvoltorioEOHashAntigoNaoMuda(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)

	// A academia cria um secretário: linha de auditoria_crud da conta.
	secID, _, _ := criarSecretario(t, fx, sms, []string{"turmas.ver"})
	env := lerEnvoltorio(t, fx, `SELECT envoltorio FROM auditoria_crud WHERE entidade_id = $1 AND entidade_tipo <> 'CredenciaisConta' ORDER BY sequencia LIMIT 1`, secID)
	if env["academia"] != fx.academia.CodigoAcademia {
		t.Fatalf("academia na auditoria: %v", env)
	}
	if suj := submapa(t, env, "sujeito"); suj["id"] != secID {
		t.Fatalf("sujeito: %v", suj)
	}
	if partes := submapa(t, env, "partes"); partes["secretario"] != secID {
		t.Fatalf("a própria conta é parte do fato: %v", partes)
	}

	// A cadeia continua válida com a linha nova.
	var valida bool
	if err := fx.client.DB().QueryRow(`SELECT is_valid FROM verificar_cadeia_auditoria_crud(
		(SELECT entidade_tipo FROM auditoria_crud WHERE entidade_id = $1 LIMIT 1), $1)`, secID).Scan(&valida); err != nil || !valida {
		t.Fatalf("cadeia com envoltório: válida=%v err=%v", valida, err)
	}

	// Compatibilidade: uma linha SEM envoltório (como as anteriores à 161) tem o
	// hash que a fórmula antiga produzia, byte a byte.
	tipo, id := "TesteEnvoltorioNulo", uuid.NewString()
	if _, err := fx.client.DB().Exec(`INSERT INTO auditoria_crud (entidade_tipo, entidade_id, acao, conta_id, conta_tipo, sequencia, hash)
		VALUES ($1,$2,'TesteAcao','c','academia',0,'')`, tipo, id); err != nil {
		t.Fatal(err)
	}
	var confere bool
	if err := fx.client.DB().QueryRow(`
		SELECT hash = encode(digest(concat_ws('|',
			audit_id::text, entidade_tipo, entidade_id, COALESCE(academia_id::text,''), acao,
			conta_id, conta_tipo, executor_id, executor_tipo, ip,
			COALESCE(antes::text,'null'), COALESCE(depois::text,'null'), motivo,
			(extract(epoch FROM ocorrido_em)*1000000)::bigint::text, sequencia::text, COALESCE(hash_anterior,'')
		),'sha256'),'hex')
		FROM auditoria_crud WHERE entidade_tipo = $1 AND entidade_id = $2`, tipo, id).Scan(&confere); err != nil || !confere {
		t.Fatalf("o hash de uma linha sem envoltório mudou (fórmula antiga): confere=%v err=%v", confere, err)
	}

	// O envoltório não aceita chave proibida (senha, token…).
	if _, err := fx.client.DB().Exec(`INSERT INTO auditoria_crud (entidade_tipo, entidade_id, acao, conta_id, conta_tipo, envoltorio, sequencia, hash)
		VALUES ('TesteProibida',$1,'X','c','academia','{"token":"abc"}'::jsonb,0,'')`, uuid.NewString()); err == nil {
		t.Fatal("o envoltório com a chave proibida \"token\" deveria ser recusado")
	}
}

// ── Regra 21: vínculo de professor e secretário ──────────────────────────────

func TestRegra21VinculoDeSecretarioAbreFechaEReabre(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	secID, _, _ := criarSecretario(t, fx, sms, []string{"turmas.ver"})

	periodos := func() (total, abertos int, motivo string) {
		_ = fx.client.DB().QueryRow(`SELECT count(*), count(*) FILTER (WHERE desvinculado_em IS NULL),
			COALESCE(max(motivo_desvinculo) FILTER (WHERE desvinculado_em IS NOT NULL), '')
			FROM vinculos_conta_academia WHERE conta_id = $1`, secID).Scan(&total, &abertos, &motivo)
		return
	}
	if total, abertos, _ := periodos(); total != 1 || abertos != 1 {
		t.Fatalf("criar abre um período: total=%d abertos=%d", total, abertos)
	}
	if code, r := statusDe(t, fx, http.MethodPut, "/academia/secretarios/"+secID+"/desativar", fx.token, map[string]any{"motivo": "teste"}); code != http.StatusOK {
		t.Fatalf("desativar: %d %v", code, r)
	}
	if total, abertos, motivo := periodos(); total != 1 || abertos != 0 || motivo != "conta_desativada" {
		t.Fatalf("desativar fecha o período: total=%d abertos=%d motivo=%q", total, abertos, motivo)
	}
	if code, r := statusDe(t, fx, http.MethodPut, "/academia/secretarios/"+secID+"/ativar", fx.token, nil); code != http.StatusOK {
		t.Fatalf("ativar: %d %v", code, r)
	}
	if total, abertos, _ := periodos(); total != 2 || abertos != 1 {
		t.Fatalf("reativar abre outro período: total=%d abertos=%d", total, abertos)
	}
	if code, r := statusDe(t, fx, http.MethodDelete, "/academia/secretarios/"+secID, fx.token, map[string]any{"motivo": "teste"}); code != http.StatusOK {
		t.Fatalf("eliminar: %d %v", code, r)
	}
	if total, abertos, _ := periodos(); total != 2 || abertos != 0 {
		t.Fatalf("eliminar fecha o período: total=%d abertos=%d", total, abertos)
	}
	var motivo string
	_ = fx.client.DB().QueryRow(`SELECT motivo_desvinculo FROM vinculos_conta_academia WHERE conta_id = $1 ORDER BY vinculado_em DESC LIMIT 1`, secID).Scan(&motivo)
	if motivo != "conta_eliminada" {
		t.Fatalf("motivo ao eliminar: %q", motivo)
	}

	// Acesso: a academia dona vê (anterior, já eliminado); outra não vê nada.
	ctx := context.Background()
	id := uuid.MustParse(secID)
	if nivel, _, err := apoio.AcessoDaAcademiaAConta(ctx, fx.client.DB(), id, fx.academia.CodigoAcademia); err != nil || nivel != apoio.AcessoAnterior {
		t.Fatalf("a academia dona de um secretário eliminado tem acesso anterior: nivel=%v err=%v", nivel, err)
	}
	if nivel, _, err := apoio.AcessoDaAcademiaAConta(ctx, fx.client.DB(), id, fx.outraAcademia.CodigoAcademia); err != nil || nivel != apoio.SemAcesso {
		t.Fatalf("outra academia não tem acesso à conta: nivel=%v err=%v", nivel, err)
	}
}

// ── Regra 21: encarregado ────────────────────────────────────────────────────

func TestRegra21EncarregadoSoPeloPeriodoDoEducandoNaAcademia(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	prepararSMS(t, fx, true)
	c := cenarioTransferido(t, fx, "Educando Regra Vinte E Um")
	ctx := context.Background()
	enc := uuid.MustParse(c.encID)
	q := fx.client.DB()

	nivelDe := func(academia string) apoio.AcessoAcademia {
		n, _, err := apoio.AcessoDaAcademiaAoEncarregado(ctx, q, enc, academia)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := nivelDe(fx.academia.CodigoAcademia); n != apoio.AcessoAnterior {
		t.Fatalf("A teve o educando e já não tem: esperava anterior, veio %v", n)
	}
	if n := nivelDe(fx.outraAcademia.CodigoAcademia); n != apoio.AcessoAtual {
		t.Fatalf("B tem o educando agora: esperava atual, veio %v", n)
	}
	var codC string
	_ = q.QueryRow(`SELECT codigo_academia FROM projection_academias WHERE id = (SELECT id FROM projection_academias WHERE codigo_academia NOT IN ($1,$2) ORDER BY created_at DESC LIMIT 1)`,
		fx.academia.CodigoAcademia, fx.outraAcademia.CodigoAcademia).Scan(&codC)
	if codC != "" {
		if n := nivelDe(codC); n != apoio.SemAcesso {
			t.Fatalf("uma academia sem vínculo nenhum não tem acesso: %v", n)
		}
	}

	// A janela é a INTERSEÇÃO: o encarregado só foi encarregado deste educando de
	// 3 h atrás até agora; B só teve o educando de 1 h atrás. O acesso de B começa
	// há 1 h, não há 3 h.
	_, periodos, _ := apoio.AcessoDaAcademiaAoEncarregado(ctx, q, enc, fx.outraAcademia.CodigoAcademia)
	if len(periodos) != 1 || time.Since(periodos[0].Inicio) > 90*time.Minute || periodos[0].Fim != nil {
		t.Fatalf("período de B (interseção): %+v", periodos)
	}

	// A busca devolve só os educandos DA academia que consulta.
	tel := ""
	_ = q.QueryRow(`SELECT telefone FROM projection_contas_pessoa WHERE id = $1`, c.encID).Scan(&tel)
	totalVisto := func(token string) any {
		rr, corpo := chamarJSON(fx, http.MethodGet, "/academia/encarregados/buscar?telefone="+tel, token, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("buscar encarregado: %d %s", rr.Code, rr.Body.String())
		}
		e, _ := dataMap(corpo)["encarregado"].(map[string]any)
		return e["total_educandos"]
	}
	if v := totalVisto(c.tokB); v != float64(1) {
		t.Fatalf("B (educando atual) deveria ver 1 educando, vê %v", v)
	}
	if v := totalVisto(c.tokA); v != float64(0) {
		t.Fatalf("A (já não tem o educando) não pode contar educandos de outra academia, vê %v", v)
	}
	if v := totalVisto(c.tokC); v != float64(0) {
		t.Fatalf("C (nunca teve) vê %v educandos", v)
	}
}

// ── Regra 21: cobranças ficam com a academia que as emitiu ───────────────────

func TestRegra21CobrancasDaAcademiaSeguemVisiveisDepoisDaSaidaDoEstudante(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	anterior := finance.FinanceiroService
	finance.FinanceiroService = finance.NewService(fx.client)
	t.Cleanup(func() { finance.FinanceiroService = anterior })
	c := cenarioTransferido(t, fx, "Estudante Cobrancas Periodo")
	perms := []string{"financeiro.ver"}
	_, _, secA := criarSecretario(t, fx, sms, perms)

	// A teve o estudante (período encerrado) e nunca o pôs numa turma: ainda
	// consulta as cobranças que emitiu. B (atual) também. C, sem vínculo, é barrada.
	for nome, par := range map[string]struct {
		token string
		quer  int
	}{"A (anterior)": {c.tokA, http.StatusOK}, "secretário de A": {secA, http.StatusOK}, "B (atual)": {c.tokB, http.StatusOK}, "C (nunca teve)": {c.tokC, http.StatusForbidden}} {
		rr, _ := chamarJSON(fx, http.MethodGet, "/financeiro/cobrancas/estudante/"+c.cod, par.token, nil)
		if rr.Code != par.quer {
			t.Fatalf("%s: esperava %d, veio %d %s", nome, par.quer, rr.Code, rr.Body.String())
		}
	}
}

// ── Regra 21: o secretário tem o MESMO limite da academia ────────────────────

func TestRegra21SecretarioTemOMesmoLimiteDaAcademiaAposTransferencia(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	c := cenarioTransferido(t, fx, "Estudante Secretario Mesmo Limite")
	perms := []string{"estudantes.ver", "notas.ver", "faltas.ver", "avaliacoes.ver", "financeiro.ver"}

	// Secretário da academia A (anterior) e da B (atual).
	_, _, secA := criarSecretario(t, fx, sms, perms)
	_, _, secB := criarSecretario(t, comToken(fx, c.tokB), sms, perms)

	// Uma falta registada por cada academia (a matéria é só âncora da chave estrangeira).
	materiaID := uuid.NewString()
	for _, q := range []string{
		fmt.Sprintf(`INSERT INTO projection_materias (id, nome, type, codigo_academia) VALUES ('%s','Matematica Limite','fundamental','%s')`, materiaID, fx.academia.CodigoAcademia),
	} {
		if _, err := fx.client.DB().Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for i, ac := range []string{fx.academia.CodigoAcademia, fx.outraAcademia.CodigoAcademia} {
		if _, err := fx.client.DB().Exec(`INSERT INTO projection_faltas (id,codigo_estudante,codigo_academia,ano_lectivo,ano_academico,periodo,data,materia_disciplinar_id,quantidade,registered_at,event_id,version)
			VALUES ($1,$2,$3,'2026','1_ano_fundamental','1_trimestre',$4::date,$5,1,CURRENT_TIMESTAMP,$6,1)`,
			uuid.NewString(), c.cod, ac, fmt.Sprintf("2026-02-1%d", i+1), materiaID, uuid.NewString()); err != nil {
			t.Fatal(err)
		}
	}

	rotas := []string{"/consultar-estudante/", "/notas-estudante/", "/faltas-estudante/", "/avaliacoes-estudante/", "/eventos-estudante/", "/verificar-integridade/", "/turmas-estudante/", "/financeiro/cobrancas/estudante/", "/financeiro/mensalidades/estudante/"}
	for _, par := range []struct {
		nome, academia, secretario string
	}{{"A", c.tokA, secA}, {"B", c.tokB, secB}, {"C", c.tokC, ""}} {
		for _, rota := range rotas {
			codA, corpoA := chamarJSON(fx, http.MethodGet, rota+c.cod, par.academia, nil)
			if par.secretario == "" {
				continue
			}
			codS, corpoS := chamarJSON(fx, http.MethodGet, rota+c.cod, par.secretario, nil)
			if codA.Code != codS.Code {
				t.Fatalf("%s %s: a academia recebeu %d e o secretário %d", par.nome, rota, codA.Code, codS.Code)
			}
			if codA.Code == http.StatusOK && fmt.Sprint(corpoA["tipo_acesso"]) != fmt.Sprint(corpoS["tipo_acesso"]) {
				t.Fatalf("%s %s: tipo_acesso difere (academia %v, secretário %v)", par.nome, rota, corpoA["tipo_acesso"], corpoS["tipo_acesso"])
			}
		}
	}

	// O que o secretário de cada academia vê das faltas é só o que ela registou.
	academiasDasFaltas := func(token string) []string {
		_, corpo := chamarJSON(fx, http.MethodGet, "/faltas-estudante/"+c.cod, token, nil)
		var saida []string
		if arr, ok := corpo["faltas"].([]any); ok {
			for _, f := range arr {
				if m, ok := f.(map[string]any); ok {
					saida = append(saida, fmt.Sprint(m["codigo_academia"]))
				}
			}
		}
		return saida
	}
	if v := academiasDasFaltas(secA); len(v) != 1 || v[0] != fx.academia.CodigoAcademia {
		t.Fatalf("o secretário de A (anterior) deveria ver só a falta de A: %v", v)
	}
	if v := academiasDasFaltas(secB); len(v) != 1 || v[0] != fx.outraAcademia.CodigoAcademia {
		t.Fatalf("o secretário de B (atual) deveria ver só a falta de B: %v", v)
	}

	// Perfil reduzido para o secretário da anterior, como para a academia.
	rr, corpo := chamarJSON(fx, http.MethodGet, "/consultar-estudante/"+c.cod, secA, nil)
	if rr.Code != http.StatusOK || corpo["tipo_acesso"] != "anterior" {
		t.Fatalf("perfil do secretário da academia anterior: %d %s", rr.Code, rr.Body.String())
	}
	est, _ := corpo["estudante"].(map[string]any)
	for _, proibido := range []string{"codigo_academia", "email", "telefone", "bilhete_identidade"} {
		if _, existe := est[proibido]; existe {
			t.Fatalf("o perfil reduzido do secretário não pode conter %q: %v", proibido, est)
		}
	}

	// Eventos só do período, igual para a academia e para o secretário dela:
	// os eventos de agora caem depois do fim do vínculo de A (0) e dentro do de B (>= 1).
	totalEventos := func(token string) int {
		rr, corpo := chamarJSON(fx, http.MethodGet, "/eventos-estudante/"+c.cod, token, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("eventos: %d %s", rr.Code, rr.Body.String())
		}
		arr, _ := corpo["eventos"].([]any)
		return len(arr)
	}
	if a, s := totalEventos(c.tokA), totalEventos(secA); a != 0 || s != 0 {
		t.Fatalf("eventos depois do fim do vínculo de A: academia=%d secretário=%d (esperava 0 e 0)", a, s)
	}
	if b, s := totalEventos(c.tokB), totalEventos(secB); b < 1 || b != s {
		t.Fatalf("eventos dentro do vínculo de B: academia=%d secretário=%d (esperava iguais e >= 1)", b, s)
	}

	// E a academia nunca vinculada (C) é barrada em tudo o que é do estudante.
	secC := func() string {
		_, _, tok := criarSecretario(t, comToken(fx, c.tokC), sms, perms)
		return tok
	}()
	for _, rota := range []string{"/consultar-estudante/", "/notas-estudante/", "/faltas-estudante/", "/avaliacoes-estudante/", "/eventos-estudante/"} {
		if rr, _ := chamarJSON(fx, http.MethodGet, rota+c.cod, secC, nil); rr.Code != http.StatusForbidden {
			t.Fatalf("secretário de C em %s: esperava 403, veio %d", rota, rr.Code)
		}
	}
	_ = strings.TrimSpace
}

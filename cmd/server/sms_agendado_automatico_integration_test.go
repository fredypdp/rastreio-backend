package main

// Plano 1, Parte 27: SMS agendado e mensagens automáticas.

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"spuri/internal/handlers/comunicacao"
	"spuri/internal/notificacoes"
)

const baseSMS = "/academia/comunicacao/sms"

type cenarioP27 struct {
	t                *testing.T
	fx               *turmaVinculoFixture
	sms              *capturaSMS
	codigo           string
	telEncarregado   string
	estudante        string // código
	estudanteID      string
	filtrosDosAlunos map[string]any
}

func prepararP27(t *testing.T) *cenarioP27 {
	t.Helper()
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	correrNotificacoes(t, fx.client)
	comunicacao.RegistrarExecutores(fx.client)
	c := &cenarioP27{t: t, fx: fx, sms: sms, codigo: fx.academia.CodigoAcademia,
		filtrosDosAlunos: map[string]any{"tipos": []string{"estudante"}, "busca": "parte vinte sete"}}
	campos := camposCadastro("Dina Parte Vinte Sete")
	c.telEncarregado = campos["encarregado_telefone"]
	rec := postCadastro(t, fx, campos)
	if rec.Code != http.StatusCreated {
		t.Fatalf("cadastro: %d %s", rec.Code, rec.Body.String())
	}
	resp := decodeMap(t, rec.Body.Bytes())
	c.estudanteID, c.estudante = dataMap(resp)["id"].(string), codigoEstudante(resp)
	aplicarEventosEstudante(t, fx, c.estudanteID, 0)
	correrNotificacoes(t, fx.client)
	c.cota(20)
	return c
}

func (c *cenarioP27) exec(query string, args ...any) {
	c.t.Helper()
	if _, err := c.fx.client.DB().Exec(query, args...); err != nil {
		c.t.Fatal(err)
	}
}

func (c *cenarioP27) cota(saldo int) {
	c.exec(`INSERT INTO sms_cotas (dono, saldo, base_alerta) VALUES ($1, $2, 50)
		ON CONFLICT (dono) DO UPDATE SET saldo = $2`, c.codigo, saldo)
}

func (c *cenarioP27) saldo() int {
	return contar(c.t, c.fx, `SELECT saldo FROM sms_cotas WHERE dono = $1`, c.codigo)
}

// comTexto conta os SMS que saíram com o texto.
func (c *cenarioP27) comTexto(trecho string) int {
	c.sms.mu.Lock()
	defer c.sms.mu.Unlock()
	n := 0
	for _, i := range c.sms.itens {
		if strings.Contains(i.Conteudo, trecho) {
			n++
		}
	}
	return n
}

// disparar faz de conta que a hora marcada chegou há "atraso" e corre tarefas e
// fila. Só mexe nas tarefas desta parte.
func (c *cenarioP27) disparar(atraso time.Duration) {
	c.t.Helper()
	quando := time.Now().Add(-atraso)
	c.exec(`UPDATE sms_agendamentos SET executar_em = $1 WHERE codigo_academia = $2 AND estado = 'agendado'`, quando, c.codigo)
	c.exec(`UPDATE sms_regras SET proxima_execucao = $1 WHERE ativa AND apagado_em IS NULL`, quando)
	c.exec(`UPDATE notificacoes_tarefas SET executar_em = now() WHERE estado = 'pendente' AND tipo IN ('sms_agendado', 'sms_regra')`)
	if _, err := notificacoes.Para(c.fx.client).ExecutarTarefasDevidas(context.Background()); err != nil {
		c.t.Fatal(err)
	}
	processarFila(c.t, c.fx)
}

func (c *cenarioP27) pedir(metodo, caminho, token string, corpo map[string]any, esperado int) map[string]any {
	c.t.Helper()
	code, resp := statusDe(c.t, c.fx, metodo, caminho, token, corpo)
	if code != esperado {
		c.t.Fatalf("%s %s: %d (esperado %d) %v", metodo, caminho, code, esperado, resp)
	}
	return resp
}

func (c *cenarioP27) lista(caminho, token, id string) map[string]any {
	c.t.Helper()
	for _, item := range c.pedir(http.MethodGet, caminho, token, nil, http.StatusOK)["data"].([]any) {
		if m := item.(map[string]any); m["id"] == id {
			return m
		}
	}
	c.t.Fatalf("%s: %s não aparece", caminho, id)
	return nil
}

// novoDia apaga a execução registada, como se a ocorrência seguinte fosse de
// outro dia. O texto muda para as mensagens terem chaves novas, como teriam.
func (c *cenarioP27) novoDia(id string) {
	c.t.Helper()
	c.exec(`DELETE FROM sms_regra_execucoes WHERE regra_id = $1`, id)
	c.exec(`UPDATE sms_regras SET texto = texto || ' x' WHERE id = $1`, id)
}

func daquiA(d time.Duration) string {
	return time.Now().Add(d).In(notificacoes.FusoLuanda()).Format("2006-01-02T15:04")
}

func TestParte27SMSAgendado(t *testing.T) {
	c := prepararP27(t)
	mail := prepararEmail(t)
	email, _, _ := contactosDaAcademia(t, c.fx, true, true)
	agendar := func(texto string) string {
		t.Helper()
		r := c.pedir(http.MethodPost, baseSMS+"/agendamentos", c.fx.token,
			map[string]any{"texto": texto, "filtros": c.filtrosDosAlunos, "executar_em": daquiA(24 * time.Hour)}, http.StatusCreated)
		return dadosDe(r)["id"].(string)
	}
	estado := func(id string) (string, any) {
		m := c.lista(baseSMS+"/agendamentos", c.fx.token, id)
		return m["estado"].(string), m["motivo"]
	}

	c.pedir(http.MethodPost, baseSMS+"/agendamentos", c.fx.token,
		map[string]any{"texto": "Passado", "filtros": c.filtrosDosAlunos, "executar_em": daquiA(-time.Hour)}, http.StatusBadRequest)

	// Editar troca o texto e a tarefa antiga deixa de valer.
	id := agendar("Reuniao na sexta [usuario.nome].")
	c.pedir(http.MethodPut, baseSMS+"/agendamentos/"+id, c.fx.token,
		map[string]any{"texto": "Reuniao no sabado [usuario.nome].", "filtros": c.filtrosDosAlunos, "executar_em": daquiA(48 * time.Hour)}, http.StatusOK)
	cancelado := agendar("Nunca sai.")
	c.pedir(http.MethodDelete, baseSMS+"/agendamentos/"+cancelado, c.fx.token, nil, http.StatusOK)
	// Outra instituição não mexe neste agendamento.
	c.pedir(http.MethodDelete, baseSMS+"/agendamentos/"+id, tokenDe(t, c.fx.outraAcademia.ID.String(), "academia"), nil, http.StatusConflict)
	if e, _ := estado(id); e != "agendado" || c.saldo() != 20 {
		t.Fatalf("antes da hora: %s, cota %d", e, c.saldo())
	}

	c.disparar(0)
	c.disparar(0) // repetir não envia outra vez
	if c.comTexto("Reuniao no sabado Dina") != 1 || c.comTexto("Reuniao na sexta") != 0 || c.comTexto("Nunca sai") != 0 || c.saldo() != 19 {
		t.Fatalf("envio: sabado=%d sexta=%d cota=%d", c.comTexto("sabado"), c.comTexto("sexta"), c.saldo())
	}
	if e, _ := estado(id); e != "enviado" {
		t.Fatalf("estado depois do envio: %s", e)
	}
	if e, _ := estado(cancelado); e != "cancelado" {
		t.Fatalf("cancelado: %s", e)
	}
	c.pedir(http.MethodDelete, baseSMS+"/agendamentos/"+id, c.fx.token, nil, http.StatusConflict)

	// Sem cota: nada sai, nada é descontado, fica "não enviado".
	semCota := agendar("Sem cota.")
	c.cota(0)
	c.disparar(0)
	if e, motivo := estado(semCota); e != "falhou" || motivo != "nao_enviado" || c.comTexto("Sem cota") != 0 {
		t.Fatalf("sem cota: %s %v", e, motivo)
	}
	c.cota(19)

	// Passada a tolerância expira e avisa o autor por e-mail.
	tarde := agendar("Demasiado tarde.")
	c.disparar(2 * time.Hour)
	if e, _ := estado(tarde); e != "expirado" || c.comTexto("Demasiado tarde") != 0 || c.saldo() != 19 {
		t.Fatalf("expirado: %s", e)
	}
	if len(mail.para(email)) != 1 {
		t.Fatalf("aviso de expiração: %d", len(mail.para(email)))
	}
}

func TestParte27RegrasDaAcademia(t *testing.T) {
	c := prepararP27(t)
	const regras = baseSMS + "/regras"
	corpo := func(nome, gatilho, texto string, publico map[string]any) map[string]any {
		return map[string]any{"nome": nome, "gatilho": gatilho, "quando": map[string]any{"hora": "09:00"}, "texto": texto,
			"publico": map[string]any{"filtros": publico}}
	}
	for nome, ruim := range map[string]map[string]any{
		"professores":       corpo("x", "diaria", "Ola", map[string]any{"tipos": []string{"professor"}}),
		"sem tipos":         corpo("x", "diaria", "Ola", map[string]any{}),
		"uma vez":           corpo("x", "uma_vez", "Ola", c.filtrosDosAlunos),
		"aniversario a enc": corpo("x", "aniversario", "Ola", map[string]any{"tipos": []string{"encarregado"}}),
		"citacao":           corpo("x", "diaria", "Ola [usuario.sobrenome]", c.filtrosDosAlunos),
	} {
		if code, resp := statusDe(t, c.fx, http.MethodPost, regras, c.fx.token, ruim); code != http.StatusBadRequest {
			t.Errorf("%s: %d %v", nome, code, resp)
		}
	}
	id := dadosDe(c.pedir(http.MethodPost, regras, c.fx.token, corpo("Diaria", "diaria", "Bom dia [usuario.nome], regra.", c.filtrosDosAlunos), http.StatusCreated))["id"].(string)
	execucoes := func() []any {
		return c.pedir(http.MethodGet, regras+"/"+id+"/execucoes", c.fx.token, nil, http.StatusOK)["data"].([]any)
	}
	c.disparar(0)
	if c.comTexto("Bom dia Dina, regra") != 1 || c.saldo() != 19 || len(execucoes()) != 1 {
		t.Fatalf("1.ª execução: %d sms, cota %d, %v", c.comTexto("regra"), c.saldo(), execucoes())
	}
	if m := c.lista(regras, c.fx.token, id); m["proxima_execucao"] == nil || m["ultima_execucao"].(map[string]any)["estado"] != "enviado" {
		t.Fatalf("lista: %v", m)
	}
	// A mesma ocorrência não se repete, mesmo com a tarefa marcada outra vez.
	c.disparar(0)
	if c.comTexto("regra") != 1 || c.saldo() != 19 {
		t.Fatalf("repetiu: %d", c.comTexto("regra"))
	}

	// Sem cota a ocorrência fica "não enviada" e a regra continua.
	c.novoDia(id)
	c.cota(0)
	c.disparar(0)
	if e := execucoes()[0].(map[string]any); e["estado"] != "nao_enviado" || e["motivo"] != "cota" || c.comTexto("regra") != 1 {
		t.Fatalf("sem cota: %v", e)
	}
	c.cota(19)
	// Ocorrência perdida além da tolerância não é enviada.
	c.novoDia(id)
	c.disparar(3 * time.Hour)
	if e := execucoes()[0].(map[string]any); e["estado"] != "expirado" || c.comTexto("regra") != 1 {
		t.Fatalf("expirada: %v", e)
	}

	// Pausada não corre; retomar não reenvia o que se perdeu.
	c.pedir(http.MethodPut, regras+"/"+id+"/estado", c.fx.token, map[string]any{"ativa": false}, http.StatusOK)
	if m := c.lista(regras, c.fx.token, id); m["ativa"] != false || m["proxima_execucao"] != nil {
		t.Fatalf("pausa: %v", m)
	}
	c.novoDia(id)
	c.disparar(0)
	if len(execucoes()) != 0 || c.comTexto("regra") != 1 {
		t.Fatal("regra pausada correu")
	}
	c.pedir(http.MethodPut, regras+"/"+id+"/estado", c.fx.token, map[string]any{"ativa": true}, http.StatusOK)
	if len(execucoes()) != 0 || c.comTexto("regra") != 1 {
		t.Fatal("retomar reenviou")
	}

	// Outra instituição não vê nem mexe; apagar é definitivo.
	outra := tokenDe(t, c.fx.outraAcademia.ID.String(), "academia")
	c.pedir(http.MethodDelete, regras+"/"+id, outra, nil, http.StatusNotFound)
	c.pedir(http.MethodDelete, regras+"/"+id, c.fx.token, nil, http.StatusOK)
	c.disparar(0)
	if c.comTexto("regra") != 1 || len(c.pedir(http.MethodGet, regras, c.fx.token, nil, http.StatusOK)["data"].([]any)) != 0 {
		t.Fatal("regra apagada ainda existe")
	}

	// Aniversário: só quem faz anos hoje; no nível escolar vai ao encarregado.
	id = dadosDe(c.pedir(http.MethodPost, regras, c.fx.token, corpo("Anos", "aniversario", "Parabens [usuario.nome]!", c.filtrosDosAlunos), http.StatusCreated))["id"].(string)
	hoje := time.Now().In(notificacoes.FusoLuanda())
	c.exec(`UPDATE projection_estudantes SET data_nascimento = $2 WHERE id = $1`, c.estudanteID, hoje.AddDate(-8, 0, 1))
	c.disparar(0)
	if c.comTexto("Parabens") != 0 || execucoes()[0].(map[string]any)["estado"] != "sem_destinatarios" {
		t.Fatalf("não faz anos: %v", execucoes())
	}
	c.exec(`DELETE FROM sms_regra_execucoes WHERE regra_id = $1`, id)
	c.exec(`UPDATE projection_estudantes SET data_nascimento = $2 WHERE id = $1`, c.estudanteID, time.Date(2016, hoje.Month(), hoje.Day(), 0, 0, 0, 0, time.UTC))
	c.disparar(0)
	if c.comTexto("Parabens Dina") != 1 || len(c.sms.para(c.telEncarregado)) == 0 {
		t.Fatalf("aniversário: %d", c.comTexto("Parabens"))
	}
}

func TestParte27RegrasDoSpuri(t *testing.T) {
	c := prepararP27(t)
	const regras = "/admin/comunicacao/sms/regras"
	_, telAcademia, _ := contactosDaAcademia(t, c.fx, true, true)
	raiz := criarAdminCriador(t, c.fx)
	fppID, _ := criarAdminParaTeste(t, c.fx, raiz, "fpp", "SenhaFpp#12345")
	admID, _ := criarAdminParaTeste(t, c.fx, raiz, "adm", "SenhaAdm#12345")
	fpp, adm := tokenDe(t, fppID, "admin"), tokenDe(t, admID, "admin")
	corpo := func(texto string, publico map[string]any) map[string]any {
		return map[string]any{"nome": "Aviso do Spuri", "gatilho": "diaria", "quando": map[string]any{"hora": "09:00"},
			"texto": texto, "publico": publico}
	}
	estudantes := map[string]any{"estudantes": []string{c.estudante}}
	c.pedir(http.MethodPost, regras, adm, corpo("Ola", estudantes), http.StatusForbidden)
	c.pedir(http.MethodPost, regras, c.fx.token, corpo("Ola", estudantes), http.StatusForbidden)
	c.pedir(http.MethodPost, regras, fpp, corpo("Ola [usuario.nome]", map[string]any{"academias": map[string]any{}}), http.StatusBadRequest)
	c.pedir(http.MethodPost, regras, fpp, corpo("Ola", map[string]any{}), http.StatusBadRequest)

	c.cota(0) // o Spuri paga: não depende da cota nem do módulo da instituição
	r := c.pedir(http.MethodPost, regras, fpp, corpo("Novidade Spuri.", map[string]any{
		"academias": map[string]any{"status": "ativo"}, "estudantes": []string{c.estudante}}), http.StatusCreated)
	id := dadosDe(r)["id"].(string)
	c.disparar(0)
	enviados := c.comTexto("Novidade Spuri")
	if enviados < 2 || len(c.sms.para(telAcademia)) != 1 || c.saldo() != 0 {
		t.Fatalf("envio do Spuri: %d (academia %d), cota %d", enviados, len(c.sms.para(telAcademia)), c.saldo())
	}
	if n := contar(t, c.fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao WHERE evento = 45 AND (pagador <> 'spuri' OR codigo_academia IS NOT NULL)`); n != 0 {
		t.Fatalf("o pagador devia ser o Spuri: %d", n)
	}
	c.disparar(0)
	if c.comTexto("Novidade Spuri") != enviados {
		t.Fatal("repetiu a ocorrência")
	}
	// Teto diário próprio: tudo ou nada.
	t.Setenv("SMS_SPURI_AUTOMATICO_TETO_DIARIO", "0")
	c.novoDia(id)
	c.disparar(0)
	e := c.pedir(http.MethodGet, regras+"/"+id+"/execucoes", fpp, nil, http.StatusOK)["data"].([]any)[0].(map[string]any)
	if e["estado"] != "nao_enviado" || e["motivo"] != "limite_diario" || c.comTexto("Novidade Spuri") != enviados {
		t.Fatalf("teto: %v", e)
	}
	if contar(t, c.fx, `SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo = 'RegraSMSAutomatico' AND entidade_id = $1`, id) == 0 {
		t.Fatal("sem auditoria")
	}
	c.pedir(http.MethodDelete, regras+"/"+id, fpp, nil, http.StatusOK)
}

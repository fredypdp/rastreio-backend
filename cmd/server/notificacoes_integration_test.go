package main

// Plano 1, Partes 21 e 22: núcleo de notificações e avisos de segurança, no
// router real com PostgreSQL real. Brevo e SMS são simulados.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"spuri/internal/handlers/comunicacao"
	"spuri/internal/modulos"
	"spuri/internal/notificacoes"
	"spuri/internal/services"
)

type emailCapturado struct{ Para, Assunto, Texto string }

type capturaEmails struct {
	mu     sync.Mutex
	itens  []emailCapturado
	status []int // respostas a dar, por ordem; depois 201
}

func (c *capturaEmails) para(destino string) (out []emailCapturado) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, e := range c.itens {
		if e.Para == destino {
			out = append(out, e)
		}
	}
	return out
}

func prepararEmail(t *testing.T) *capturaEmails {
	t.Helper()
	cap := &capturaEmails{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			To          []struct{ Email string } `json:"to"`
			Subject     string                   `json:"subject"`
			TextContent string                   `json:"textContent"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		cap.mu.Lock()
		defer cap.mu.Unlock()
		if len(cap.status) > 0 {
			s := cap.status[0]
			cap.status = cap.status[1:]
			w.WriteHeader(s)
			return
		}
		if len(req.To) > 0 {
			cap.itens = append(cap.itens, emailCapturado{req.To[0].Email, req.Subject, req.TextContent})
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"messageId":"x"}`))
	}))
	t.Setenv("BREVO_API_KEY", "chave-de-teste")
	t.Setenv("EMAIL_FROM", "nao-responder@spuri.test")
	anterior := services.BrevoAPIURL
	services.BrevoAPIURL = srv.URL
	t.Cleanup(func() { services.BrevoAPIURL = anterior; srv.Close() })
	return cap
}

func processarFila(t *testing.T, fx *turmaVinculoFixture) {
	t.Helper()
	if _, err := notificacoes.Para(fx.client).ProcessarPendentes(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func (c *capturaSMS) para(destino string) (out []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, s := range c.itens {
		if s.Destinatario == destino {
			out = append(out, s.Conteudo)
		}
	}
	return out
}

func contar(t *testing.T, fx *turmaVinculoFixture, query string, args ...any) int {
	t.Helper()
	var n int
	if err := fx.client.DB().QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// contactosDaAcademia dá à academia do fixture e-mail, telefone e senha conhecidos.
func contactosDaAcademia(t *testing.T, fx *turmaVinculoFixture, emailVerificado, telefoneVerificado bool) (email, telefone, senha string) {
	t.Helper()
	email, telefone, senha = "acad-"+uuid.NewString()[:12]+"@spuri.test", novoTelefone(), "SenhaDaAcademia#1"
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`UPDATE projection_academias SET email = $2, telefone = $3, telefone_verificado = $4 WHERE id = $1`,
		fx.academia.ID, email, telefone, telefoneVerificado); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash, email_verificado)
		VALUES ('academia', $1, $2, $3) ON CONFLICT (conta_tipo, conta_id) DO UPDATE SET senha_hash = $2, email_verificado = $3`,
		fx.academia.ID, string(hash), emailVerificado); err != nil {
		t.Fatal(err)
	}
	return email, telefone, senha
}

var reCodigoSMS = regexp.MustCompile(`codigo (\d{6}) para`)

func codigoDoSMS(t *testing.T, sms *capturaSMS, telefone string) string {
	t.Helper()
	msgs := sms.para(telefone)
	if len(msgs) == 0 {
		t.Fatalf("nenhum SMS para %s", telefone)
	}
	m := reCodigoSMS.FindStringSubmatch(msgs[len(msgs)-1])
	if m == nil {
		t.Fatalf("SMS sem código: %q", msgs[len(msgs)-1])
	}
	return m[1]
}

func codigoDiferente(c string) string {
	if c == "000000" {
		return "111111"
	}
	return "000000"
}

// ── Parte 21 ────────────────────────────────────────────────────────────────

func TestParte21SenhaTemporariaNuncaFicaNoHistorico(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	campos := camposCadastro("Estudante Historico Protegido")
	if rec := postCadastro(t, fx, campos); rec.Code != http.StatusCreated {
		t.Fatalf("cadastro: %d %s", rec.Code, rec.Body.String())
	}
	enviados := sms.para(campos["telefone_encarregado"])
	if len(enviados) == 0 {
		t.Fatal("nenhum SMS de credenciais")
	}
	// Uma linha por SMS (conta do estudante e, se criada, a do encarregado).
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
		WHERE destinatario = $1 AND conteudo = 'Credenciais enviadas por SMS (conteúdo protegido)'`, campos["telefone_encarregado"]); n != len(enviados) {
		t.Fatalf("cada envio devia estar no histórico com o conteúdo protegido (%d de %d)", n, len(enviados))
	}
	for _, texto := range enviados {
		m := reSenhaNoSMS.FindStringSubmatch(texto)
		if m == nil {
			t.Fatal("SMS sem senha")
		}
		if n := contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao WHERE position($1 in conteudo) > 0`, m[1]); n != 0 {
			t.Fatal("a senha temporária ficou no histórico")
		}
		if n := contar(t, fx, `SELECT COUNT(*) FROM spuri_ledger WHERE position($1 in payload::text) > 0`, m[1]); n != 0 {
			t.Fatal("a senha temporária ficou no ledger")
		}
		if n := contar(t, fx, `SELECT COUNT(*) FROM auditoria_crud WHERE position($1 in coalesce(to_jsonb(auditoria_crud)::text, '')) > 0`, m[1]); n != 0 {
			t.Fatal("a senha temporária ficou na auditoria")
		}
	}

	// A migration 167 apaga o que já estava gravado antes desta versão.
	id := uuid.New()
	if _, err := fx.client.DB().Exec(`INSERT INTO projection_mensagens_comunicacao
		(id, destinatario, conteudo, status, detalhes_tentativas, enviado_por, enviado_por_tipo, created_at, updated_at)
		VALUES ($1, '923000000', 'Spuri: conta criada. Usuario: X Senha temporaria: Abc12345 Altere', 'enviada', '[]', $1, 'admin', now(), now())`, id); err != nil {
		t.Fatal(err)
	}
	sql, err := os.ReadFile("migrations/167_notificacoes_nucleo.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(string(sql)); err != nil {
		t.Fatalf("a migration 167 devia poder correr de novo: %v", err)
	}
	var conteudo string
	if err := fx.client.DB().QueryRow(`SELECT conteudo FROM projection_mensagens_comunicacao WHERE id = $1`, id).Scan(&conteudo); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(conteudo, "Abc12345") {
		t.Fatalf("a migration não apagou a senha antiga: %s", conteudo)
	}
}

func TestParte21FilaIdempotenteApagaOCorpoEEnviaUmaVez(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	mail := prepararEmail(t)
	s := notificacoes.Para(fx.client)
	destino := "fila-" + uuid.NewString()[:12] + "@spuri.test"
	msg := notificacoes.Mensagem{Evento: notificacoes.EvSenhaAlterada, Canal: notificacoes.CanalEmail, Destinatario: destino,
		Assunto: "Assunto de teste", Texto: "corpo que nao pode ficar guardado", Ocorrencia: "facto-1"}
	for range 2 {
		if err := s.Enfileirar(context.Background(), msg); err != nil {
			t.Fatal(err)
		}
	}
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao WHERE destinatario = $1`, destino); n != 1 {
		t.Fatalf("a mesma ocorrência não pode duplicar (%d)", n)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = s.ProcessarPendentes(context.Background()) }()
	}
	wg.Wait()
	if n := len(mail.para(destino)); n != 1 {
		t.Fatalf("esperava 1 e-mail, saíram %d", n)
	}
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
		WHERE destinatario = $1 AND status = 'enviada' AND conteudo_cifrado IS NULL AND conteudo = 'Assunto de teste'`, destino); n != 1 {
		t.Fatal("o histórico devia guardar só o assunto e apagar o corpo")
	}
}

func TestParte21SMSDoSpuriSoNaListaFechada(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	err := notificacoes.Para(fx.client).Enfileirar(context.Background(), notificacoes.Mensagem{
		Evento: notificacoes.EvNotasRegistradas, Canal: notificacoes.CanalSMS, Destinatario: novoTelefone(), Texto: "x"})
	if !errors.Is(err, notificacoes.ErrSMSForaDaLista) {
		t.Fatalf("o Spuri não pode pagar SMS fora da lista: %v", err)
	}
}

func TestParte21EmailSoRepeteQuandoOBrevoRecusa(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	mail := prepararEmail(t)
	processarFila(t, fx) // esvazia o que outros testes deixaram
	mail.status = []int{http.StatusInternalServerError}
	s := notificacoes.Para(fx.client)
	destino := "repete-" + uuid.NewString()[:12] + "@spuri.test"
	if err := s.Enfileirar(context.Background(), notificacoes.Mensagem{Evento: notificacoes.EvSenhaAlterada,
		Canal: notificacoes.CanalEmail, Destinatario: destino, Assunto: "a", Texto: "b"}); err != nil {
		t.Fatal(err)
	}
	processarFila(t, fx)
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
		WHERE destinatario = $1 AND status = 'pendente' AND proxima_tentativa_em > now()`, destino); n != 1 {
		t.Fatal("uma recusa 500 devia ficar pendente para mais tarde")
	}
	if _, err := fx.client.DB().Exec(`UPDATE projection_mensagens_comunicacao SET proxima_tentativa_em = now() WHERE destinatario = $1`, destino); err != nil {
		t.Fatal(err)
	}
	processarFila(t, fx)
	if len(mail.para(destino)) != 1 {
		t.Fatal("devia ter saído à segunda")
	}
}

func TestParte21EnvioInterrompidoNaoERepetido(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	mail := prepararEmail(t)
	s := notificacoes.Para(fx.client)
	destino := "interrompida-" + uuid.NewString()[:12] + "@spuri.test"
	if err := s.Enfileirar(context.Background(), notificacoes.Mensagem{Evento: notificacoes.EvSenhaAlterada,
		Canal: notificacoes.CanalEmail, Destinatario: destino, Assunto: "a", Texto: "b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`UPDATE projection_mensagens_comunicacao
		SET status = 'enviando', updated_at = now() - INTERVAL '1 hour' WHERE destinatario = $1`, destino); err != nil {
		t.Fatal(err)
	}
	ctx, parar := context.WithCancel(context.Background())
	defer parar()
	s.Iniciar(ctx)
	limite := time.Now().Add(5 * time.Second)
	for contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao WHERE destinatario = $1 AND status = 'falhou'`, destino) != 1 {
		if time.Now().After(limite) {
			t.Fatal("o envio interrompido devia ficar como falhado")
		}
		time.Sleep(50 * time.Millisecond)
	}
	if len(mail.para(destino)) != 0 {
		t.Fatal("um envio interrompido nunca se repete")
	}
}

func TestParte21TarefaAgendadaCorreUmaVezEJuntaOResumo(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	mail := prepararEmail(t)
	s := notificacoes.Para(fx.client)
	destino := "resumo-" + uuid.NewString()[:12] + "@spuri.test"
	for _, linha := range []string{"Matemática: 14", "Física: 12", "Física: 12"} {
		if err := s.AdicionarAoResumo(context.Background(), notificacoes.ItemResumo{Evento: notificacoes.EvNotasRegistradas,
			Canal: notificacoes.CanalEmail, Destinatario: destino, Nome: "Encarregado", Linha: linha, Ocorrencia: linha}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.ExecutarTarefasDevidas(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao WHERE destinatario = $1`, destino); n != 0 {
		t.Fatal("o resumo não pode sair antes da hora")
	}
	if _, err := fx.client.DB().Exec(`UPDATE notificacoes_tarefas SET executar_em = now()
		WHERE chave IN (SELECT tarefa_chave FROM notificacoes_resumo_itens WHERE destinatario = $1)`, destino); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = s.ExecutarTarefasDevidas(context.Background()) }()
	}
	wg.Wait()
	processarFila(t, fx)
	recebidos := mail.para(destino)
	if len(recebidos) != 1 || strings.Count(recebidos[0].Texto, "Física: 12") != 1 || !strings.Contains(recebidos[0].Texto, "Matemática: 14") {
		t.Fatalf("esperava um só resumo com as duas linhas: %+v", recebidos)
	}
}

func TestParte21ConfiguracaoExigeModuloEValida(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	const rota = "/academia/notificacoes/configuracao"
	t.Run("sem o módulo Comunicação a rota é recusada", func(t *testing.T) {
		comAssinaturasReais(t)
		r, corpo := chamarJSON(fx, http.MethodGet, rota, fx.token, nil)
		if r.Code != http.StatusForbidden || corpo["code"] != modulos.CodigoModuloInativo {
			t.Fatalf("esperava 403 modulo_inativo: %d %s", r.Code, r.Body.String())
		}
	})
	r, corpo := chamarJSON(fx, http.MethodGet, rota, fx.token, nil)
	if r.Code != http.StatusOK {
		t.Fatalf("ler: %d %s", r.Code, r.Body.String())
	}
	for _, e := range corpo["eventos"].([]any) {
		if e.(map[string]any)["ativo"] != false {
			t.Fatal("todo evento nasce desligado")
		}
	}
	for _, mau := range []map[string]any{
		{"teto_diario": 0, "limite_por_destinatario": 1, "eventos": []any{}},
		{"teto_diario": 10, "limite_por_destinatario": 1, "eventos": []any{map[string]any{"evento": 6, "destinatario": "encarregado", "modo": "imediato"}}},
		{"teto_diario": 10, "limite_por_destinatario": 1, "eventos": []any{map[string]any{"evento": 25, "destinatario": "encarregado", "modo": "resumo"}}},
		// Parte 24: notas e faltas nunca saem por SMS, por isso não se ligam.
		{"teto_diario": 10, "limite_por_destinatario": 1, "eventos": []any{map[string]any{"evento": 21, "destinatario": "encarregado", "modo": "imediato"}}},
	} {
		if r, _ := chamarJSON(fx, http.MethodPut, rota, fx.token, mau); r.Code != http.StatusUnprocessableEntity && r.Code != http.StatusBadRequest {
			t.Fatalf("devia recusar %v: %d %s", mau, r.Code, r.Body.String())
		}
	}
	r, _ = chamarJSON(fx, http.MethodPut, rota, fx.token, map[string]any{"teto_diario": 50, "limite_por_destinatario": 2,
		"eventos": []any{map[string]any{"evento": 25, "ativo": true, "destinatario": "encarregado", "modo": "imediato"}}})
	if r.Code != http.StatusOK {
		t.Fatalf("gravar: %d %s", r.Code, r.Body.String())
	}
	if n := contar(t, fx, `SELECT COUNT(*) FROM auditoria_crud WHERE acao = 'ConfiguracaoNotificacoesAtualizada' AND entidade_id = $1`, fx.academia.ID.String()); n != 1 {
		t.Fatalf("a alteração tem de ser auditada (%d)", n)
	}
}

type cotaDeTeste struct{ restam int }

func (c *cotaDeTeste) Consumir(_ context.Context, _ *sqlx.Tx, _ string, n int, _ string) (bool, error) {
	if c.restam < n {
		return false, nil
	}
	c.restam -= n
	return true, nil
}

func TestParte21SMSDaAcademiaRespeitaCotaELimites(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	campos := camposCadastro("Estudante Cota")
	rec := postCadastro(t, fx, campos)
	if rec.Code != http.StatusCreated {
		t.Fatalf("cadastro: %d %s", rec.Code, rec.Body.String())
	}
	id := uuid.MustParse(dataMap(decodeMap(t, rec.Body.Bytes()))["id"].(string))
	aplicarEventosEstudante(t, fx, id.String(), 0)
	reconstruirContas(t, fx)
	tel := campos["telefone_encarregado"]
	antesDeLigar := len(sms.para(tel))
	s := notificacoes.Para(fx.client)
	enviar := func(ocorrencia string) {
		t.Helper()
		if err := s.NotificarAcademico(context.Background(), notificacoes.EventoAcademico{Evento: notificacoes.EvAvaliacaoFinal,
			AcademiaID: fx.academia.ID, CodigoAcademia: fx.academia.CodigoAcademia, EstudanteID: id,
			Assunto: "Avaliação final", TextoEmail: "e", TextoSMS: "Spuri: resultado de avaliacao final.", Ocorrencia: ocorrencia}); err != nil {
			t.Fatal(err)
		}
		processarFila(t, fx)
	}
	motivo := func(m string) int {
		return contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
			WHERE destinatario = $1 AND evento = 25 AND status = 'nao_enviada' AND detalhes_tentativas->0->>'erro_codigo' = $2`, tel, m)
	}
	enviar("desligado")
	if len(sms.para(tel)) != antesDeLigar {
		t.Fatal("evento desligado não envia")
	}
	if r, _ := chamarJSON(fx, http.MethodPut, "/academia/notificacoes/configuracao", fx.token, map[string]any{"teto_diario": 50, "limite_por_destinatario": 1,
		"eventos": []any{map[string]any{"evento": 25, "ativo": true, "destinatario": "encarregado", "modo": "imediato"}}}); r.Code != http.StatusOK {
		t.Fatalf("ligar: %d %s", r.Code, r.Body.String())
	}
	enviar("sem-cota")
	if len(sms.para(tel)) != antesDeLigar || motivo(notificacoes.MotivoSemCota) != 1 {
		t.Fatal("sem cota não sai SMS Academia")
	}
	anterior := notificacoes.Cota
	notificacoes.Cota = &cotaDeTeste{restam: 10}
	t.Cleanup(func() { notificacoes.Cota = anterior })
	enviar("primeiro")
	enviar("primeiro") // a mesma ocorrência não repete
	enviar("segundo")  // limite de 1 por destinatário por dia
	if n := len(sms.para(tel)) - antesDeLigar; n != 1 {
		t.Fatalf("esperava exatamente 1 SMS da academia, saíram %d", n)
	}
	if motivo(notificacoes.MotivoLimiteDestino) == 0 {
		t.Fatal("o excesso devia ficar registado com o motivo")
	}
}

func TestParte21LimitesNasRotasPublicas(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	t.Run("falhas de login bloqueiam a conta por 15 minutos", func(t *testing.T) {
		usuario := "nao-existe-" + uuid.NewString()[:8]
		ultimo := 0
		for range 11 {
			r, _ := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": usuario, "senha": "errada"})
			ultimo = r.Code
		}
		if ultimo != http.StatusTooManyRequests {
			t.Fatalf("esperava 429 à 11.ª falha, recebi %d", ultimo)
		}
	})
	t.Run("recuperação por e-mail: limite por origem e por conta", func(t *testing.T) {
		prepararEmail(t)
		restaurar := comunicacao.EnvioRecuperacaoSincronoParaTeste()
		t.Cleanup(restaurar)
		email, _, _ := contactosDaAcademia(t, fx, true, false)
		for range 6 {
			if r, _ := chamarJSON(fx, http.MethodPost, "/email/recuperar-senha/solicitar", "", map[string]any{"identificador": email}); r.Code != http.StatusOK {
				t.Fatalf("a resposta não muda ao atingir o limite da conta: %d", r.Code)
			}
		}
		if n := contar(t, fx, `SELECT COUNT(*) FROM auth_tokens WHERE user_id = $1 AND tipo = 'recuperacao_senha'`, fx.academia.ID); n != 3 {
			t.Fatalf("no máximo 3 links por hora, foram %d", n)
		}
		ultimo := 0
		for range 6 {
			r, _ := chamarJSON(fx, http.MethodPost, "/email/recuperar-senha/solicitar", "", map[string]any{"identificador": "x"})
			ultimo = r.Code
		}
		if ultimo != http.StatusTooManyRequests {
			t.Fatalf("esperava 429 por origem, recebi %d", ultimo)
		}
	})
}

// ── Parte 22 ────────────────────────────────────────────────────────────────

func TestParte22SenhaAlteradaAvisaESMSSoSemEmailVerificado(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	mail := prepararEmail(t)
	sms := prepararSMS(t, fx, true)
	for _, verificado := range []bool{false, true} {
		email, tel, senha := contactosDaAcademia(t, fx, verificado, false)
		r, _ := chamarJSON(fx, http.MethodPut, "/alterar-senha", fx.token, map[string]any{"senha_atual": senha, "nova_senha": "OutraSenha#22"})
		if r.Code != http.StatusOK {
			t.Fatalf("alterar senha: %d %s", r.Code, r.Body.String())
		}
		processarFila(t, fx)
		if len(mail.para(email)) != 1 {
			t.Fatalf("o e-mail do aviso devia sair (verificado=%v)", verificado)
		}
		quer := 1
		if verificado {
			quer = 0
		}
		if n := len(sms.para(tel)); n != quer {
			t.Fatalf("e-mail verificado=%v: esperava %d SMS, saíram %d", verificado, quer, n)
		}
	}
}

func TestParte22AcademiaDesativadaEAtivadaAvisa(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	mail := prepararEmail(t)
	sms := prepararSMS(t, fx, true)
	email, tel, _ := contactosDaAcademia(t, fx, false, false)
	criador := criarAdminCriador(t, fx)
	adminID, _ := criarAdminParaTeste(t, fx, criador, "fpp", "AdminDeTeste#1")
	token := tokenDe(t, adminID, "admin")
	base := "/dominis/academia/" + fx.academia.CodigoAcademia
	if r, _ := chamarJSON(fx, http.MethodPut, base+"/desativar", token, map[string]any{"motivo": "Falta de documentos"}); r.Code != http.StatusOK {
		t.Fatalf("desativar: %d %s", r.Code, r.Body.String())
	}
	processarFila(t, fx)
	if e := mail.para(email); len(e) != 1 || !strings.Contains(e[0].Texto, "Falta de documentos") {
		t.Fatalf("o e-mail devia trazer o motivo: %+v", e)
	}
	if m := sms.para(tel); len(m) != 1 || !strings.Contains(m[0], "desativada") || len(m[0]) > 160 {
		t.Fatalf("SMS de desativação: %v", m)
	}
	if r, _ := chamarJSON(fx, http.MethodPut, base+"/ativar", token, nil); r.Code != http.StatusOK {
		t.Fatalf("ativar: %d %s", r.Code, r.Body.String())
	}
	processarFila(t, fx)
	if len(mail.para(email)) != 2 || len(sms.para(tel)) != 2 {
		t.Fatal("a ativação também avisa por e-mail e SMS")
	}
}

func TestParte22AdminAvisadoDeMudancaDaConta(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	mail := prepararEmail(t)
	criador := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, criador, "fpp", "AdminDeTeste#1")
	alvoID, alvoEmail := criarAdminParaTeste(t, fx, criador, "gerente", "AdminDeTeste#1")
	token := tokenDe(t, fppID, "admin")
	for _, passo := range []struct {
		metodo, rota string
		corpo        map[string]any
	}{
		{http.MethodPut, "/dominis/admin/" + alvoID + "/role", map[string]any{"novo_role": "adm"}},
		{http.MethodPut, "/dominis/admin/" + alvoID + "/desativar", map[string]any{"motivo": "teste"}},
		{http.MethodDelete, "/dominis/admin/" + alvoID, map[string]any{"motivo": "teste"}},
	} {
		if r, _ := chamarJSON(fx, passo.metodo, passo.rota, token, passo.corpo); r.Code != http.StatusOK {
			t.Fatalf("%s %s: %d %s", passo.metodo, passo.rota, r.Code, r.Body.String())
		}
	}
	processarFila(t, fx)
	if n := len(mail.para(alvoEmail)); n != 3 {
		t.Fatalf("esperava 3 avisos ao administrador, saíram %d", n)
	}
}

func TestParte22VerificacaoDeTelefone(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	_, tel, _ := contactosDaAcademia(t, fx, true, false)
	r, corpo := chamarJSON(fx, http.MethodPost, "/me/telefone/verificacao/solicitar", fx.token, nil)
	if r.Code != http.StatusOK {
		t.Fatalf("solicitar: %d %s", r.Code, r.Body.String())
	}
	codigo := codigoDoSMS(t, sms, tel)
	if strings.Contains(r.Body.String(), codigo) || contar(t, fx, `SELECT COUNT(*) FROM projection_mensagens_comunicacao
		WHERE position($1 in conteudo) > 0 OR conteudo_cifrado IS NOT NULL AND destinatario = $2`, codigo, tel) != 0 {
		t.Fatal("o código não pode aparecer na resposta nem no histórico")
	}
	corpoConfirmar := map[string]any{"desafio_id": corpo["desafio_id"], "codigo": codigoDiferente(codigo)}
	if r, _ := chamarJSON(fx, http.MethodPost, "/me/telefone/verificacao/confirmar", fx.token, corpoConfirmar); r.Code != http.StatusBadRequest {
		t.Fatalf("código errado: %d", r.Code)
	}
	corpoConfirmar["codigo"] = codigo
	if r, _ := chamarJSON(fx, http.MethodPost, "/me/telefone/verificacao/confirmar", fx.token, corpoConfirmar); r.Code != http.StatusOK {
		t.Fatalf("confirmar: %d %s", r.Code, r.Body.String())
	}
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_academias WHERE id = $1 AND telefone_verificado`, fx.academia.ID); n != 1 {
		t.Fatal("o telefone devia ficar verificado")
	}
	if r, _ := chamarJSON(fx, http.MethodPost, "/me/telefone/verificacao/solicitar", fx.token, nil); r.Code != http.StatusConflict {
		t.Fatalf("verificado uma vez, não há novo SMS: %d", r.Code)
	}
}

func TestParte22RecuperacaoDeSenhaPorSMS(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	restaurar := comunicacao.EnvioRecuperacaoSincronoParaTeste()
	t.Cleanup(restaurar)
	_, tel, _ := contactosDaAcademia(t, fx, false, false)
	codigoAcad := fx.academia.CodigoAcademia
	solicitar := func(ident string) string {
		t.Helper()
		r, _ := chamarJSON(fx, http.MethodPost, "/telefone/recuperar-senha/solicitar", "", map[string]any{"identificador": ident})
		if r.Code != http.StatusOK {
			t.Fatalf("solicitar: %d %s", r.Code, r.Body.String())
		}
		var m map[string]any
		_ = json.Unmarshal(r.Body.Bytes(), &m)
		return m["message"].(string)
	}
	semVerificar := solicitar(codigoAcad)
	if len(sms.para(tel)) != 0 {
		t.Fatal("sem telefone verificado não sai SMS")
	}
	if _, err := fx.client.DB().Exec(`UPDATE projection_academias SET telefone_verificado = TRUE WHERE id = $1`, fx.academia.ID); err != nil {
		t.Fatal(err)
	}
	if solicitar("nao-existe") != semVerificar || solicitar(codigoAcad) != semVerificar {
		t.Fatal("a resposta tem de ser sempre a mesma")
	}
	codigo := codigoDoSMS(t, sms, tel)
	confirmar := func(ident, c string) (int, string) {
		r, m := chamarJSON(fx, http.MethodPost, "/telefone/recuperar-senha/confirmar", "",
			map[string]any{"identificador": ident, "codigo": c, "nova_senha": "SenhaPorSms#22"})
		msg, _ := m["message"].(string)
		return r.Code, msg
	}
	c1, m1 := confirmar(codigoAcad, codigoDiferente(codigo))
	c2, m2 := confirmar("nao-existe", codigo)
	if c1 != http.StatusBadRequest || c2 != c1 || m1 != m2 {
		t.Fatalf("recusas diferentes revelam a conta: %d %q / %d %q", c1, m1, c2, m2)
	}
	if c, m := confirmar(codigoAcad, codigo); c != http.StatusOK {
		t.Fatalf("confirmar: %d %s", c, m)
	}
	if r, _ := chamarJSON(fx, http.MethodPost, "/login", "", map[string]any{"usuario": codigoAcad, "senha": "SenhaPorSms#22"}); r.Code != http.StatusOK {
		t.Fatalf("login com a senha nova: %d %s", r.Code, r.Body.String())
	}
	if c, _ := confirmar(codigoAcad, codigo); c != http.StatusBadRequest {
		t.Fatalf("o código é de uso único: %d", c)
	}

	// Administrador nunca recupera por SMS, mesmo com o telefone verificado.
	criador := criarAdminCriador(t, fx)
	adminID, adminEmail := criarAdminParaTeste(t, fx, criador, "fpp", "AdminDeTeste#1")
	var telAdmin string
	if err := fx.client.DB().QueryRow(`UPDATE projection_admins SET telefone_verificado = TRUE WHERE id = $1 RETURNING telefone`, adminID).Scan(&telAdmin); err != nil {
		t.Fatal(err)
	}
	solicitar(adminEmail)
	if len(sms.para(telAdmin)) != 0 {
		t.Fatal("administrador não recupera a senha por SMS")
	}
}

func TestParte22TrocaDeTelefoneConfirmadaNoAntigo(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	sms := prepararSMS(t, fx, true)
	mail := prepararEmail(t)
	email, antigo, _ := contactosDaAcademia(t, fx, true, true)
	novo := novoTelefone()
	r, corpo := chamarJSON(fx, http.MethodPut, "/me/telefone", fx.token, map[string]any{"telefone": novo})
	if r.Code != http.StatusAccepted || corpo["confirmacao_necessaria"] != true {
		t.Fatalf("esperava 202: %d %s", r.Code, r.Body.String())
	}
	atual := func() (v string) {
		if err := fx.client.DB().QueryRow(`SELECT telefone FROM projection_academias WHERE id = $1`, fx.academia.ID).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	if atual() != antigo || len(sms.para(novo)) != 0 {
		t.Fatal("antes do código nada muda e nada vai para o número novo")
	}
	codigo := codigoDoSMS(t, sms, antigo)
	req := map[string]any{"desafio_id": corpo["desafio_id"], "codigo": codigo}
	if r, _ := chamarJSON(fx, http.MethodPost, "/me/contato/confirmar", fx.token, req); r.Code != http.StatusOK {
		t.Fatalf("confirmar: %d %s", r.Code, r.Body.String())
	}
	processarFila(t, fx)
	if atual() != novo {
		t.Fatal("o telefone devia ser o novo")
	}
	if n := contar(t, fx, `SELECT COUNT(*) FROM projection_academias WHERE id = $1 AND NOT telefone_verificado`, fx.academia.ID); n != 1 {
		t.Fatal("o número novo nasce por verificar")
	}
	if len(sms.para(antigo)) != 2 || len(mail.para(email)) != 1 {
		t.Fatalf("o aviso vai para o número antigo e para o e-mail: %v %v", sms.para(antigo), mail.para(email))
	}
	if r, _ := chamarJSON(fx, http.MethodPost, "/me/contato/confirmar", fx.token, req); r.Code != http.StatusBadRequest {
		t.Fatalf("o pedido não se repete: %d", r.Code)
	}
}

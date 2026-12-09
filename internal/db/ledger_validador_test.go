package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"spuri/internal/domain/aggregates"
)

// ── Unitários do validador ───────────────────────────────────────────────────

func TestValidadorLedgerRecusaCamposProibidos(t *testing.T) {
	casos := map[string]string{
		"hash em Go (sem tag)":      `{"SenhaHash":"$2a$10$x"}`,
		"nova senha hash":           `{"NovaSenhaHash":"$2a$10$x"}`,
		"snake_case":                `{"senha_hash":"x"}`,
		"kebab-case":                `{"senha-hash":"x"}`,
		"senha em claro":            `{"Senha":"abc"}`,
		"nova senha em claro":       `{"nova_senha":"abc"}`,
		"password":                  `{"password":"abc"}`,
		"maiúsculas":                `{"PASSWORD_HASH":"x"}`,
		"aninhado":                  `{"conta":{"dados":{"senha_hash":"x"}}}`,
		"dentro de lista":           `{"itens":[{"ok":1},{"codigo_verificacao":"123456"}]}`,
		"codigo 2fa":                `{"codigo_2fa":"123456"}`,
		"codigo de verificacao":     `{"CodigoDeVerificacao":"123456"}`,
		"senha temporária em claro": `{"SenhaTemporaria":"x"}`,
		"otp":                       `{"otp":"1"}`,
	}
	for nome, json := range casos {
		t.Run(nome, func(t *testing.T) {
			err := ValidarEventoParaLedger("NotasRegistradas", []byte(json), nil)
			if !errors.Is(err, ErrLedgerCampoProibido) {
				t.Fatalf("err = %v, queria ErrLedgerCampoProibido", err)
			}
		})
	}
}

func TestValidadorLedgerAceitaDadosNormais(t *testing.T) {
	aceitos := map[string]string{
		"vazio":                           ``,
		"objeto vazio":                    `{}`,
		"data da troca de senha":          `{"SenhaAlteradaEm":"2026-11-28T10:00:00Z"}`,
		"flag de troca obrigatória":       `{"DeveAlterarSenha":true}`,
		"evento de senha temporária":      `{"DefinidaEm":"2026-11-28T10:00:00Z"}`,
		"código da academia":              `{"CodigoAcademia":"ACA-1","CodigoEstudante":"E1"}`,
		"código da categoria":             `{"Codigo":"P1"}`,
		"segredo como flag":               `{"Segredo":true}`,
		"token cifrado (Parte 21)":        `{"TokenAPICifrado":"abc"}`,
		"lista de objetos":                `{"itens":[{"id":1}]}`,
		"mensagem que cita a palavra":     `{"Motivo":"o aluno esqueceu a senha"}`,
		"a palavra só no valor":           `{"Nome":"senha_hash"}`,
		"chave que apenas contém 'senha'": `{"HistoricoDeSenhas":3}`,
	}
	for nome, json := range aceitos {
		t.Run(nome, func(t *testing.T) {
			if err := ValidarEventoParaLedger("NotasRegistradas", []byte(json), nil); err != nil {
				t.Fatalf("err = %v, queria nil", err)
			}
		})
	}
}

func TestValidadorLedgerNaoTemMaisLegadoDeTransicao(t *testing.T) {
	payload := []byte(`{"SenhaHash":"$2a$10$x"}`)
	// 2B-2: nem as criações de conta carregam o hash — a lista de transição está vazia.
	if len(EventosComCredencialNoPayload) != 0 {
		t.Fatalf("a lista de transição deveria estar vazia depois da 2B-2: %v", EventosComCredencialNoPayload)
	}
	for _, tipo := range []string{"EstudanteCriadoComVinculo", "NotasRegistradas"} {
		if err := ValidarEventoParaLedger(tipo, payload, nil); !errors.Is(err, ErrLedgerCampoProibido) {
			t.Fatalf("%s com hash deveria ser recusado, err = %v", tipo, err)
		}
	}
	// 2B-4: os eventos de admin e de contas de pessoa saíram do ledger;
	// qualquer tentativa de gravá-los é recusada.
	for _, tipo := range []string{"AdminCriado", "ContaPessoaCriada", "AcademiaCriada"} {
		if err := ValidarEventoParaLedger(tipo, payload, nil); !errors.Is(err, ErrLedgerTipoConvertido) {
			t.Fatalf("%s deveria ser recusado como tipo convertido, err = %v", tipo, err)
		}
	}
	// JSON inválido não passa em silêncio.
	if err := ValidarEventoParaLedger("NotasRegistradas", []byte(`{`), nil); err == nil {
		t.Fatal("JSON inválido deveria falhar")
	}
}

// Os 9 tipos de credencial que a 2B-2 tirou do ledger continuam legíveis (o
// ledger de produção os tem), mas nada novo pode ser gravado com eles.
func TestValidadorLedgerRecusaTiposDeCredencialConvertidos(t *testing.T) {
	tipos := []string{"SenhaAlterada", "AcademiaSenhaAlterada", "AdminSenhaAlterada", "ContaPessoaSenhaAlterada",
		"SenhaTemporariaDefinida", "DoisFatoresAtivados", "DoisFatoresDesativados", "EmailVerificado", "EmailVerificadoEstudante"}
	for _, tipo := range tipos {
		if !EventosConvertidosHistoricos[tipo] {
			t.Errorf("%s deveria estar em EventosConvertidosHistoricos", tipo)
		}
		if err := ValidarEventoParaLedger(tipo, []byte(`{}`), nil); !errors.Is(err, ErrLedgerTipoConvertido) {
			t.Errorf("%s: gravar deveria falhar com ErrLedgerTipoConvertido, err = %v", tipo, err)
		}
	}
}

func TestEventosComCredencialNoPayloadTemEntregaValida(t *testing.T) {
	for tipo, entrega := range EventosComCredencialNoPayload {
		if entrega != EntregaConversao2B2 {
			t.Errorf("%s: entrega %q — o legado de credencial só pode sair na 2B-2", tipo, entrega)
		}
		if !validEventTypes[tipo] {
			t.Errorf("%s está na lista de legado mas não existe na whitelist", tipo)
		}
	}
}

// ── Reflexão sobre os eventos ────────────────────────────────────────────────

// camposProibidosDoTipo percorre, por reflexão, os campos de um struct de
// evento (inclusive structs aninhados, ponteiros, slices e mapas) e devolve os
// nomes JSON proibidos, como o validador os veria no payload gravado.
func camposProibidosDoTipo(tipo reflect.Type, visto map[reflect.Type]bool) []string {
	for tipo.Kind() == reflect.Ptr || tipo.Kind() == reflect.Slice || tipo.Kind() == reflect.Array || tipo.Kind() == reflect.Map {
		tipo = tipo.Elem()
	}
	if tipo.Kind() != reflect.Struct || visto[tipo] {
		return nil
	}
	visto[tipo] = true
	var achados []string
	for i := 0; i < tipo.NumField(); i++ {
		f := tipo.Field(i)
		if !f.IsExported() {
			continue
		}
		nome := f.Name
		if tag := strings.Split(f.Tag.Get("json"), ",")[0]; tag != "" && tag != "-" {
			nome = tag
		} else if tag == "-" {
			continue
		}
		if f.Anonymous && f.Tag.Get("json") == "" {
			achados = append(achados, camposProibidosDoTipo(f.Type, visto)...)
			continue
		}
		if camposProibidosLedger[normalizarChaveLedger(nome)] {
			achados = append(achados, nome)
		}
		achados = append(achados, camposProibidosDoTipo(f.Type, visto)...)
	}
	return achados
}

// Os eventos reais que carregam hash: a reflexão acha o campo, e o validador
// recusa o payload gravado de verdade (marshal do struct).
func TestReflexaoAchaOHashNosEventosReais(t *testing.T) {
	// 2B-2: os eventos reais de criação de conta NÃO têm mais campo de credencial.
	reais := map[string]any{
		"AcademiaCriada":            aggregates.AcademiaCriadaEvent{},
		"AdminCriado":               aggregates.AdminCriadoEvent{},
		"ContaPessoaCriada":         aggregates.ContaPessoaCriadaEvent{},
		"EstudanteCriadoComVinculo": aggregates.EstudanteCriadoComVinculoEvent{},
	}
	for tipo, ev := range reais {
		if campos := camposProibidosDoTipo(reflect.TypeOf(ev), map[reflect.Type]bool{}); len(campos) != 0 {
			t.Errorf("%s ainda carrega campo de credencial: %v", tipo, campos)
		}
	}
	// A reflexão em si continua achando o campo num struct que o tenha.
	type eventoRuim struct{ NovaSenhaHash string }
	if len(camposProibidosDoTipo(reflect.TypeOf(eventoRuim{}), map[reflect.Type]bool{})) == 0 {
		t.Error("a reflexão deveria achar NovaSenhaHash")
	}
	bruto, _ := json.Marshal(eventoRuim{NovaSenhaHash: "$2a$10$x"})
	if err := ValidarEventoParaLedger("NotasRegistradas", bruto, nil); !errors.Is(err, ErrLedgerCampoProibido) {
		t.Errorf("payload com hash deveria ser recusado, err = %v", err)
	}
}

// structsDeEventoComCampoProibido varre o código-fonte (go/ast) de todos os
// structs de evento (os que embutem BaseEvent) e devolve, por tipo de evento
// (nome do struct sem o sufixo "Event"), os campos proibidos. Cobre TODOS os
// eventos, inclusive os novos — a reflexão em tempo de execução só alcança
// tipos listados à mão.
func structsDeEventoComCampoProibido(t *testing.T, dirs ...string) (comCampo map[string][]string, todos map[string]bool) {
	t.Helper()
	comCampo, todos = map[string][]string{}, map[string]bool{}
	fset := token.NewFileSet()
	for _, dir := range dirs {
		arquivos, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(arquivos) == 0 {
			t.Fatalf("sem fontes em %s (%v)", dir, err)
		}
		for _, arq := range arquivos {
			if strings.HasSuffix(arq, "_test.go") {
				continue
			}
			af, err := parser.ParseFile(fset, arq, nil, 0)
			if err != nil {
				t.Fatalf("ler %s: %v", arq, err)
			}
			for _, decl := range af.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts := spec.(*ast.TypeSpec)
					st, ok := ts.Type.(*ast.StructType)
					if !ok || !strings.HasSuffix(ts.Name.Name, "Event") {
						continue
					}
					embuteBase := false
					for _, f := range st.Fields.List {
						if id, ok := f.Type.(*ast.Ident); ok && len(f.Names) == 0 && id.Name == "BaseEvent" {
							embuteBase = true
						}
					}
					if !embuteBase {
						continue
					}
					tipo := strings.TrimSuffix(ts.Name.Name, "Event")
					todos[tipo] = true
					for _, f := range st.Fields.List {
						for _, nome := range f.Names {
							chave := nome.Name
							if f.Tag != nil {
								tag := reflect.StructTag(strings.Trim(f.Tag.Value, "`"))
								if j := strings.Split(tag.Get("json"), ",")[0]; j != "" && j != "-" {
									chave = j
								} else if j == "-" {
									continue
								}
							}
							if camposProibidosLedger[normalizarChaveLedger(chave)] {
								comCampo[tipo] = append(comCampo[tipo], chave)
							}
						}
					}
				}
			}
		}
	}
	return comCampo, todos
}

// O guarda de verdade: evento novo com campo de senha/hash/código fora da
// lista de transição falha aqui; tipo da lista que já foi limpo também falha
// (a lista só encolhe).
func TestNenhumEventoNovoCarregaCredencial(t *testing.T) {
	comCampo, todos := structsDeEventoComCampoProibido(t, aggregatesSourceDir, financeSourceDir)
	if len(todos) < 50 {
		t.Fatalf("a varredura achou só %d structs de evento: o guarda não está enxergando o código", len(todos))
	}

	var novos, velhos []string
	for tipo, campos := range comCampo {
		if _, ok := EventosComCredencialNoPayload[tipo]; !ok {
			novos = append(novos, tipo+" ("+strings.Join(campos, ", ")+")")
		}
	}
	for tipo := range EventosComCredencialNoPayload {
		if todos[tipo] && len(comCampo[tipo]) == 0 {
			velhos = append(velhos, tipo)
		}
	}
	sort.Strings(novos)
	sort.Strings(velhos)
	if len(novos) > 0 {
		t.Errorf("evento(s) com campo de senha/hash/código de verificação fora de EventosComCredencialNoPayload "+
			"(regra 19: o ledger é imutável, o hash fica só em credenciais_conta): %s", strings.Join(novos, "; "))
	}
	if len(velhos) > 0 {
		t.Errorf("tipo(s) em EventosComCredencialNoPayload que já não têm campo proibido — "+
			"tire-os da lista (ela só encolhe): %s", strings.Join(velhos, ", "))
	}
}

// ── Integração: a porta do ledger de verdade ─────────────────────────────────

// clienteIsoladoParaTeste cria um banco PRÓPRIO para o teste. O ledger é
// imutável: um evento gravado aqui nunca sai, e uma reconstrução de projeções
// em outro pacote reprocessaria um evento de teste com payload incompleto e
// falharia. Num banco descartável, nada disso vaza (aprendido na Tarefa 138).
func clienteIsoladoParaTeste(t *testing.T) *Client {
	t.Helper()
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("teste de integração requer RUN_POSTGRES_INTEGRATION=1 e PostgreSQL")
	}
	original := os.Getenv("DATABASE_URL")
	if original == "" {
		t.Skip("DATABASE_URL não definida: o teste cria um banco próprio")
	}
	u, err := url.Parse(original)
	if err != nil {
		t.Fatalf("DATABASE_URL inválida: %v", err)
	}
	nome := "ledger_val_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	admin := *u
	admin.Path = "/postgres"
	conn, err := sql.Open("postgres", admin.String())
	if err != nil {
		t.Skipf("não foi possível abrir conexão administrativa: %v", err)
	}
	if _, err := conn.Exec(`CREATE DATABASE ` + nome); err != nil {
		_ = conn.Close()
		t.Skipf("sem permissão para criar banco de teste isolado: %v", err)
	}
	novo := *u
	novo.Path = "/" + nome
	t.Setenv("DATABASE_URL", novo.String())
	t.Cleanup(func() {
		_, _ = conn.Exec(`DROP DATABASE IF EXISTS ` + nome + ` WITH (FORCE)`)
		_ = conn.Close()
	})
	return clienteAuditoriaParaTeste(t)
}

func TestLedgerRecusaHashNosDoisINSERT(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	ctx := context.Background()
	es := NewEventStore(client)

	novo := func(tipo string, payload string) *Event {
		return &Event{
			EventID: uuid.New(), AggregateID: uuid.New(), AggregateType: "Estudante",
			EventType: tipo, EventVersion: 1, Payload: json.RawMessage(payload),
			Metadata: json.RawMessage(`{}`), OccurredAt: time.Now().UTC(),
		}
	}
	antes := contaLinhas(t, client, `SELECT COUNT(*) FROM spuri_ledger`)

	// 1) appendDirect
	if err := es.appendDirect(ctx, novo("NotasRegistradas", `{"SenhaHash":"$2a$10$x"}`)); !errors.Is(err, ErrLedgerCampoProibido) {
		t.Fatalf("appendDirect: err = %v, queria ErrLedgerCampoProibido", err)
	}
	// 2) AppendTx — e nada fica gravado na transação.
	tx, err := client.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := es.AppendTx(ctx, tx, novo("NotasRegistradas", `{"x":{"codigo_verificacao":"123456"}}`)); !errors.Is(err, ErrLedgerCampoProibido) {
		_ = tx.Rollback()
		t.Fatalf("AppendTx: err = %v, queria ErrLedgerCampoProibido", err)
	}
	_ = tx.Rollback()
	if depois := contaLinhas(t, client, `SELECT COUNT(*) FROM spuri_ledger`); depois != antes {
		t.Fatalf("o ledger cresceu (%d -> %d) apesar da recusa", antes, depois)
	}

	// Evento normal continua entrando pelos dois caminhos.
	if err := es.appendDirect(ctx, novo("NotasRegistradas", `{"CodigoAcademia":"A1"}`)); err != nil {
		t.Fatalf("appendDirect normal: %v", err)
	}
	tx, err = client.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := es.AppendTx(ctx, tx, novo("NotasRegistradas", `{"CodigoAcademia":"A2"}`)); err != nil {
		_ = tx.Rollback()
		t.Fatalf("AppendTx normal: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	// 2B-2: nem a criação do estudante leva o hash...
	if err := es.appendDirect(ctx, novo("EstudanteCriadoComVinculo", `{"SenhaHash":"$2a$10$x"}`)); !errors.Is(err, ErrLedgerCampoProibido) {
		t.Fatalf("EstudanteCriadoComVinculo com hash: err = %v, queria ErrLedgerCampoProibido", err)
	}
	// ... e os tipos de credencial convertidos não se gravam mais.
	if err := es.appendDirect(ctx, novo("AdminSenhaAlterada", `{}`)); !errors.Is(err, ErrLedgerTipoConvertido) {
		t.Fatalf("appendDirect de tipo convertido: err = %v, queria ErrLedgerTipoConvertido", err)
	}
	tx, err = client.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := es.AppendTx(ctx, tx, novo("DoisFatoresAtivados", `{}`)); !errors.Is(err, ErrLedgerTipoConvertido) {
		_ = tx.Rollback()
		t.Fatalf("AppendTx de tipo convertido: err = %v, queria ErrLedgerTipoConvertido", err)
	}
	_ = tx.Rollback()
}

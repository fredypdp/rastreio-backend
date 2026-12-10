package aggregates

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// 2B-5 — o contato do estudante sai do ledger: o evento de criação leva só
// identidade e vínculo, e os comandos de contato registram CadastroOp em vez de
// levantar evento.

func estudanteDeCadastroParaTeste(t *testing.T) (*Estudante, string, string, string) {
	t.Helper()
	email, tel, telEnc := "a@example.test", "923000001", "923000002"
	ano := "1_ano_fundamental"
	biResp := "001LA103"
	e := NewEstudante()
	if err := e.CriarComVinculo("Aluno", "EST2001", strings.Repeat("h", 60), &email, &tel, &telEnc, nil, &biResp,
		"feminino", time.Now().AddDate(-10, 0, 0), &ano, nil, nil, nil, nil, nil, "ACA2026",
		map[string]DocumentoMatricula{"bi_encarregado": {Path: "x"}, "cedula_estudante": {Path: "y"}}); err != nil {
		t.Fatal(err)
	}
	return e, email, tel, telEnc
}

func TestEventoDeCriacaoDoEstudanteNaoTemCampoDeContato(t *testing.T) {
	typ := reflect.TypeOf(EstudanteCriadoComVinculoEvent{})
	for _, campo := range []string{"Email", "Telefone", "TelefoneVerificado", "TelefoneEncarregado", "TelefoneEncarregadoVerificado"} {
		if _, ok := typ.FieldByName(campo); ok {
			t.Errorf("EstudanteCriadoComVinculoEvent não pode ter o campo %s (contato vive em estudante_cadastro)", campo)
		}
	}
}

func TestCriacaoDoEstudanteRegistraCadastroEmVezDeLevarContatoNoEvento(t *testing.T) {
	e, email, tel, telEnc := estudanteDeCadastroParaTeste(t)

	ops := e.CadastroPendente()
	if len(ops) != 1 || ops[0].Tipo != CadOpCriar {
		t.Fatalf("operações de cadastro = %+v", ops)
	}
	if ops[0].Email == nil || *ops[0].Email != email || *ops[0].Telefone != tel || *ops[0].TelefoneEncarregado != telEnc {
		t.Fatalf("a operação de criação perdeu o contato: %+v", ops[0])
	}
	for _, ev := range e.GetUncommittedEvents() {
		bruto, err := ev.ToJSON()
		if err != nil {
			t.Fatal(err)
		}
		for _, valor := range []string{email, tel, telEnc} {
			if strings.Contains(string(bruto), valor) {
				t.Fatalf("o evento %s leva o contato %q", ev.GetEventType(), valor)
			}
		}
	}
	// O estado transitório continua útil para as regras do agregado.
	if e.Email == nil || *e.Email != email || e.Telefone == nil || *e.Telefone != tel {
		t.Fatalf("estado de contato do agregado: %+v", e)
	}
}

func TestAtualizarDadosPessoaisRegistraCadastroSemLevantarEvento(t *testing.T) {
	e, _, tel, _ := estudanteDeCadastroParaTeste(t)
	e.LimparCadastroPendente()
	e.LimparCredenciaisPendentes()
	e.ClearUncommittedEvents()

	// Mesmo telefone, e-mail novo: só o e-mail muda; nenhum evento.
	novo := "b@example.test"
	if err := e.AtualizarDadosPessoais(nil, &novo, &tel, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(e.GetUncommittedEvents()) != 0 {
		t.Fatalf("contato não gera evento: %d", len(e.GetUncommittedEvents()))
	}
	ops := e.CadastroPendente()
	if len(ops) != 1 || ops[0].Tipo != CadOpContato || ops[0].TelefoneAlterado || ops[0].TelefoneEncAlterado {
		t.Fatalf("operação inesperada: %+v", ops)
	}
	if len(e.CredenciaisPendentes()) != 1 || e.CredenciaisPendentes()[0].Tipo != CredOpEmailInvalidado {
		t.Fatalf("e-mail novo deveria invalidar a verificação: %+v", e.CredenciaisPendentes())
	}

	// Telefone novo: a flag de mudança sobe.
	e.LimparCadastroPendente()
	outro := "923000009"
	if err := e.AtualizarDadosPessoais(nil, nil, &outro, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if ops := e.CadastroPendente(); len(ops) != 1 || !ops[0].TelefoneAlterado {
		t.Fatalf("telefone novo deveria marcar TelefoneAlterado: %+v", ops)
	}
}

func TestAlterarTelefoneEncarregadoRegistraCadastroSemEvento(t *testing.T) {
	e, _, _, _ := estudanteDeCadastroParaTeste(t)
	e.LimparCadastroPendente()
	e.ClearUncommittedEvents()
	if err := e.AlterarTelefoneEncarregado("923000077"); err != nil {
		t.Fatal(err)
	}
	if len(e.GetUncommittedEvents()) != 0 {
		t.Fatal("telefone do encarregado não gera evento")
	}
	if ops := e.CadastroPendente(); len(ops) != 1 || !ops[0].TelefoneEncAlterado || *ops[0].TelefoneEncarregado != "923000077" {
		t.Fatalf("operação inesperada: %+v", ops)
	}
}

// A regra "telefone do estudante ≠ telefone do encarregado" continua no agregado.
func TestAtualizarDadosPessoaisRecusaTelefonesIguais(t *testing.T) {
	e, _, _, telEnc := estudanteDeCadastroParaTeste(t)
	e.LimparCadastroPendente()
	if err := e.AtualizarDadosPessoais(nil, nil, &telEnc, nil, nil, nil, nil); err == nil {
		t.Fatal("telefones iguais deveriam ser recusados")
	}
	if len(e.CadastroPendente()) != 0 {
		t.Fatal("uma alteração recusada não pode deixar operação pendente")
	}
}

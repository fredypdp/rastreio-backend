package aggregates

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// 2B-2: a senha temporária e a troca de senha não são mais eventos do ledger.
// Os comandos registram CredencialOp, que o repositório grava em
// credenciais_conta na mesma transação.
func TestDefinirSenhaTemporariaRegistraOperacaoNosAgregados(t *testing.T) {
	adm := NewAdmin()
	aca := NewAcademia()
	est := NewEstudante()
	for nome, def := range map[string]struct {
		id  uuid.UUID
		fn  func() error
		ops func() []CredencialOp
		evs func() []DomainEvent
	}{
		"admin":     {adm.ID, adm.DefinirSenhaTemporaria, adm.CredenciaisPendentes, adm.GetUncommittedEvents},
		"academia":  {aca.ID, aca.DefinirSenhaTemporaria, aca.CredenciaisPendentes, aca.GetUncommittedEvents},
		"estudante": {est.ID, est.DefinirSenhaTemporaria, est.CredenciaisPendentes, est.GetUncommittedEvents},
	} {
		if err := def.fn(); err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		if len(def.evs()) != 0 {
			t.Fatalf("%s: a senha temporária não pode levantar evento de ledger: %+v", nome, def.evs())
		}
		ops := def.ops()
		if len(ops) != 1 || ops[0].Tipo != CredOpSenhaTemporaria {
			t.Fatalf("%s: operações inesperadas %+v", nome, ops)
		}
	}
}

func TestEstudanteAlterarSenhaComMotivo(t *testing.T) {
	hash := "$2a$10$" + strings.Repeat("x", 53)
	est := NewEstudante()
	if err := est.AlterarSenha(hash); err != nil {
		t.Fatal(err)
	}
	if err := est.AlterarSenhaComMotivo(hash, MotivoSenhaCredenciaisReenviadas); err != nil {
		t.Fatal(err)
	}
	if len(est.GetUncommittedEvents()) != 0 {
		t.Fatal("a troca de senha não pode levantar evento de ledger")
	}
	ops := est.CredenciaisPendentes()
	if len(ops) != 2 {
		t.Fatalf("esperava 2 operações, houve %d", len(ops))
	}
	if ops[0].Tipo != CredOpSenha || ops[0].Motivo != MotivoSenhaAlteracaoUsuario {
		t.Errorf("AlterarSenha deve registar o motivo %q, registou %+v", MotivoSenhaAlteracaoUsuario, ops[0])
	}
	if ops[1].Motivo != MotivoSenhaCredenciaisReenviadas || ops[1].SenhaHash != hash {
		t.Errorf("operação inesperada: %+v", ops[1])
	}
	if err := est.AlterarSenhaComMotivo("curto", MotivoSenhaResetSenha); err == nil {
		t.Error("hash curto deve ser recusado")
	}
}

// A criação leva o hash numa operação, nunca no evento (que vai para o ledger).
func TestCriacaoDeContaNaoPoeHashNoEvento(t *testing.T) {
	hash := strings.Repeat("h", 60)
	tel := "923456789"
	a := NewAdmin()
	if err := a.Criar("Admin Teste", "admin@example.test", &tel, hash, "adm", nil); err != nil {
		t.Fatal(err)
	}
	for _, ev := range a.GetUncommittedEvents() {
		raw, _ := ev.ToJSON()
		if strings.Contains(string(raw), hash) {
			t.Fatalf("o hash vazou para o evento %s: %s", ev.GetEventType(), raw)
		}
	}
	ops := a.CredenciaisPendentes()
	if len(ops) != 1 || ops[0].Tipo != CredOpCriar || ops[0].SenhaHash != hash {
		t.Fatalf("operações inesperadas: %+v", ops)
	}
}

// Trocar o e-mail desfaz a verificação em credenciais_conta.
func TestTrocaDeEmailInvalidaVerificacaoViaOperacao(t *testing.T) {
	a := novoAdminVerificado(t, true)
	a.LimparCredenciaisPendentes()
	novo := "novo@example.test"
	if err := a.AtualizarDados(nil, &novo, nil, uuid.New()); err != nil {
		t.Fatal(err)
	}
	ops := a.CredenciaisPendentes()
	if len(ops) != 1 || ops[0].Tipo != CredOpEmailInvalidado {
		t.Fatalf("operações inesperadas: %+v", ops)
	}
}

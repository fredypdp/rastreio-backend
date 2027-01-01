package services

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Tarefa 123 (SEC-07): sem Brevo configurado nenhum envio finge que correu bem
// e nenhum segredo (link com token, senha) vai para o log.

func capturarLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	antigo := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(antigo) })
	return &buf
}

func semBrevo(t *testing.T) {
	t.Helper()
	t.Setenv("BREVO_API_KEY", "")
	t.Setenv("EMAIL_FROM", "")
	t.Setenv("ENV", "test")
	t.Setenv("CREDENCIAIS_LOG_DEV", "")
}

func TestSendVerificationEmailSemBrevoFalhaFechadoSemLogarLink(t *testing.T) {
	semBrevo(t)
	buf := capturarLog(t)
	// db nil: o envio tem de falhar ANTES de tocar na base (nenhum token é gravado).
	err := NewEmailService(nil).SendVerificationEmail(uuid.New(), "estudante", "ana@example.com", "Ana")
	if !errors.Is(err, ErrEmailNaoConfigurado) {
		t.Fatalf("quer ErrEmailNaoConfigurado, obteve %v", err)
	}
	if strings.Contains(buf.String(), "/verificar-email/") {
		t.Fatalf("o link de verificação (contém o token) foi escrito no log: %s", buf.String())
	}
}

func TestSendPasswordResetLinkEmailSemBrevoFalhaFechado(t *testing.T) {
	semBrevo(t)
	buf := capturarLog(t)
	err := NewEmailService(nil).SendPasswordResetLinkEmail(uuid.New(), "admin", "ana@example.com", "Ana")
	if !errors.Is(err, ErrEmailNaoConfigurado) {
		t.Fatalf("quer ErrEmailNaoConfigurado, obteve %v", err)
	}
	if strings.Contains(buf.String(), "/recuperar-senha/") {
		t.Fatalf("o link de recuperação foi escrito no log: %s", buf.String())
	}
}

func TestLinkDeAtivacaoSemBrevoFalhaFechadoSemLogarALink(t *testing.T) {
	semBrevo(t)
	buf := capturarLog(t)
	err := NewEmailService(nil).EnviarLinkDeAtivacao("ana@example.com", "Ana", "AB123456", "chave-secreta-de-teste", false)
	if !errors.Is(err, ErrEmailNaoConfigurado) {
		t.Fatalf("quer ErrEmailNaoConfigurado (o chamador não pode afirmar que enviou), obteve %v", err)
	}
	if strings.Contains(buf.String(), "chave-secreta-de-teste") {
		t.Fatalf("a chave foi escrita no log: %s", buf.String())
	}
}

func TestLogAtivacaoDevSoForaDeProducao(t *testing.T) {
	semBrevo(t)
	t.Setenv("CREDENCIAIS_LOG_DEV", "true")
	buf := capturarLog(t)
	if !LogAtivacaoDev("AB123456", "http://localhost/ativar-conta#abc") || !strings.Contains(buf.String(), "#abc") {
		t.Fatalf("em desenvolvimento com a flag o link vai ao log: %s", buf.String())
	}
	t.Setenv("ENV", "production")
	buf2 := capturarLog(t)
	if LogAtivacaoDev("AB123456", "http://localhost/ativar-conta#xyz") || buf2.Len() != 0 {
		t.Fatalf("em produção o link NUNCA vai ao log: %s", buf2.String())
	}
}

func TestEnviosRejeitamEmailVazio(t *testing.T) {
	semBrevo(t)
	svc := NewEmailService(nil)
	if err := svc.SendVerificationEmail(uuid.New(), "admin", "", "A"); err == nil {
		t.Error("verificação com e-mail vazio deveria falhar")
	}
	if err := svc.SendPasswordResetLinkEmail(uuid.New(), "admin", "", "A"); err == nil {
		t.Error("recuperação com e-mail vazio deveria falhar")
	}
	if err := svc.EnviarLinkDeAtivacao("", "A", "AB123456", "x", false); err == nil {
		t.Error("ativação com e-mail vazio deveria falhar")
	}
}

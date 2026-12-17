package services

import (
	"errors"
	"fmt"
	"html"
	"strings"
)

// Tarefa 149 — e-mails da solicitação de cadastro de academia. Nunca levam senha: a escolhida
// por quem pediu fica só no hash; a temporária (solicitação antiga, sem senha própria) segue no
// e-mail de credenciais, à parte.

// EnviarSolicitacaoCadastroAprovada avisa a instituição de que o cadastro foi aprovado.
func (s *EmailService) EnviarSolicitacaoCadastroAprovada(destinatario, nome, codigoAcademia string, senhaPropria bool) error {
	if strings.TrimSpace(destinatario) == "" {
		return errors.New("email vazio")
	}
	cfg, ok := loadBrevoConfig()
	if !ok {
		return ErrEmailNaoConfigurado
	}
	esc := html.EscapeString
	loginURL := s.frontendURL + "/login"
	acesso := "As credenciais de acesso seguem num e-mail à parte: entre com elas e defina uma senha nova no primeiro acesso."
	acessoTexto := "As credenciais seguem num e-mail à parte."
	if senhaPropria {
		acesso = "Entre com o código da instituição e a senha que você definiu no pedido de cadastro."
		acessoTexto = "Entre com o código da instituição e a senha que você definiu no pedido."
	}
	corpo := fmt.Sprintf(`
      <p style="margin:0 0 6px; font-family:%s; font-size:12px; font-weight:700; letter-spacing:0.08em; text-transform:uppercase; color:%s;">Cadastro aprovado</p>
      <h1 class="spuri-h1 spuri-heading" style="margin:0 0 16px; font-family:%s; font-size:24px; line-height:1.3; font-weight:700; color:%s;">Bem-vindo ao Spuri</h1>
      <p class="spuri-body-text" style="margin:0 0 16px; font-family:%s; font-size:15px; line-height:1.65; color:%s;">A solicitação de cadastro de <strong>%s</strong> foi aprovada. O código da instituição é <strong>%s</strong>. %s</p>
      <p style="margin:16px 0 0; font-family:%s; font-size:14px;"><a href="%s">Entrar no Spuri</a></p>
    `, emailTplFontStack, emailTplBrandBlue, emailTplFontStack, emailTplNavy, emailTplFontStack, emailTplGray700, esc(nome), esc(codigoAcademia), esc(acesso), emailTplFontStack, esc(loginURL))
	assunto := "O cadastro da sua instituição foi aprovado - Spuri"
	texto := fmt.Sprintf("O cadastro de %s foi aprovado. Código da instituição: %s. %s Entre em %s.\n", nome, codigoAcademia, acessoTexto, loginURL)
	if err := sendBrevoEmail(cfg, destinatario, nome, assunto, texto, renderEmailShell("O cadastro da sua instituição foi aprovado.", assunto, corpo, s.frontendURL)); err != nil {
		return fmt.Errorf("brevo: %w", err)
	}
	return nil
}

// EnviarSolicitacaoCadastroReprovada avisa a instituição de que o cadastro foi reprovado, com o motivo.
func (s *EmailService) EnviarSolicitacaoCadastroReprovada(destinatario, nome, motivo string) error {
	if strings.TrimSpace(destinatario) == "" {
		return errors.New("email vazio")
	}
	cfg, ok := loadBrevoConfig()
	if !ok {
		return ErrEmailNaoConfigurado
	}
	esc := html.EscapeString
	corpo := fmt.Sprintf(`
      <p style="margin:0 0 6px; font-family:%s; font-size:12px; font-weight:700; letter-spacing:0.08em; text-transform:uppercase; color:%s;">Cadastro não aprovado</p>
      <h1 class="spuri-h1 spuri-heading" style="margin:0 0 16px; font-family:%s; font-size:24px; line-height:1.3; font-weight:700; color:%s;">A solicitação não foi aprovada</h1>
      <p class="spuri-body-text" style="margin:0 0 16px; font-family:%s; font-size:15px; line-height:1.65; color:%s;">A solicitação de cadastro de <strong>%s</strong> não foi aprovada.</p>
      <p style="margin:0; padding:16px; background-color:%s; border:1px solid %s; border-radius:12px; font-family:%s; font-size:15px; line-height:1.65; color:%s;"><strong>Motivo:</strong> %s</p>
      <p class="spuri-body-text" style="margin:16px 0 0; font-family:%s; font-size:14px; line-height:1.65; color:%s;">Se corrigir o que foi apontado, pode enviar uma nova solicitação.</p>
    `, emailTplFontStack, emailTplBrandBlue, emailTplFontStack, emailTplNavy, emailTplFontStack, emailTplGray700, esc(nome),
		emailTplGray50, emailTplGray100, emailTplFontStack, emailTplNavy, esc(motivo), emailTplFontStack, emailTplGray700)
	assunto := "Sobre a solicitação de cadastro da sua instituição - Spuri"
	texto := fmt.Sprintf("A solicitação de cadastro de %s não foi aprovada.\n\nMotivo: %s\n\nSe corrigir o que foi apontado, pode enviar uma nova solicitação.\n", nome, motivo)
	if err := sendBrevoEmail(cfg, destinatario, nome, assunto, texto, renderEmailShell("A solicitação de cadastro não foi aprovada.", assunto, corpo, s.frontendURL)); err != nil {
		return fmt.Errorf("brevo: %w", err)
	}
	return nil
}

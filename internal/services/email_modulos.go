package services

import (
	"errors"
	"fmt"
	"html"
	"log"
	"strings"
	"time"
)

// Parte 9 — e-mails de módulos e credenciais da demonstração.
//
//   - Evento 42 (aviso aos outros FPP): preço de módulo alterado, COM o nome de
//     quem alterou;
//   - Evento 43 (aviso às academias com o módulo contratado): preço atualizado,
//     SEM dizer quem alterou;
//   - credenciais de secretário e professor por e-mail, só enquanto a academia
//     está em demonstração (exceção à regra de nunca enviar senha por e-mail,
//     porque a demonstração não pode emitir SMS por conta do Spuri).
//
// Os avisos de preço são de melhor esforço: Brevo não configurado só regista no
// log. As credenciais são falha fechada (ErrEmailNaoConfigurado), como o 2FA.

// AvisoPrecoModulo reúne os dados de um aviso de alteração de preço.
type AvisoPrecoModulo struct {
	ModuloNome    string
	Descricao     string // ex.: "Finanças: valor mensal por estudante"
	ValorAnterior float64
	ValorNovo     float64
	Em            time.Time
	AlteradoPor   string // só no aviso aos FPP
}

func formatarKz(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	inteiro, dec := s[:len(s)-3], s[len(s)-2:]
	var out []byte
	for i, ch := range []byte(inteiro) {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, ch)
	}
	return string(out) + "," + dec + " Kz"
}

func corpoAvisoPreco(titulo, abertura string, a AvisoPrecoModulo, rodape string) string {
	esc := html.EscapeString
	return fmt.Sprintf(`
      <p style="margin:0 0 6px; font-family:%s; font-size:12px; font-weight:700; letter-spacing:0.08em; text-transform:uppercase; color:%s;">Módulos e preços</p>
      <h1 class="spuri-h1 spuri-heading" style="margin:0 0 16px; font-family:%s; font-size:24px; line-height:1.3; font-weight:700; color:%s;">%s</h1>
      <p class="spuri-body-text" style="margin:0 0 16px; font-family:%s; font-size:15px; line-height:1.65; color:%s;">%s</p>
      <p style="margin:0; padding:16px; background-color:%s; border:1px solid %s; border-radius:12px; font-family:%s; font-size:14px; line-height:1.7; color:%s;">
        <strong>%s</strong><br>Valor anterior: %s<br>Novo valor: <strong>%s</strong><br>Data: %s
      </p>
      <p class="spuri-muted" style="margin:20px 0 0; font-family:%s; font-size:13px; line-height:1.6; color:%s;">%s</p>
    `,
		emailTplFontStack, emailTplBrandBlue,
		emailTplFontStack, emailTplNavy, esc(titulo),
		emailTplFontStack, emailTplGray700, abertura,
		emailTplGray50, emailTplGray100, emailTplFontStack, emailTplNavy,
		esc(a.Descricao), esc(formatarKz(a.ValorAnterior)), esc(formatarKz(a.ValorNovo)), esc(a.Em.Format("02/01/2006 15:04")),
		emailTplFontStack, emailTplGray500, esc(rodape))
}

// EnviarAvisoPrecoModuloAdmin — Evento 42: avisa os outros FPP, com o nome de quem alterou.
func (s *EmailService) EnviarAvisoPrecoModuloAdmin(destinatario, nome string, a AvisoPrecoModulo) error {
	if strings.TrimSpace(destinatario) == "" {
		return errors.New("email vazio")
	}
	cfg, ok := loadBrevoConfig()
	if !ok {
		log.Printf("[EMAIL-BREVO] ⚠️  Brevo não configurado — aviso de alteração de preço (%s) não enviado ao admin %s", a.Descricao, destinatario)
		return nil
	}
	esc := html.EscapeString
	abertura := fmt.Sprintf("Olá, <strong>%s</strong>! O administrador <strong>%s</strong> alterou o preço de um plano do módulo <strong>%s</strong>.", esc(nome), esc(a.AlteradoPor), esc(a.ModuloNome))
	assunto := "Preço de módulo alterado - Spuri"
	corpo := corpoAvisoPreco("Preço de módulo alterado", abertura, a, "Este aviso foi enviado aos administradores FPP. A alteração fica registada no histórico de preços.")
	texto := fmt.Sprintf("Olá %s! O administrador %s alterou o preço de um plano do módulo %s.\n\n%s\nValor anterior: %s\nNovo valor: %s\nData: %s\n",
		nome, a.AlteradoPor, a.ModuloNome, a.Descricao, formatarKz(a.ValorAnterior), formatarKz(a.ValorNovo), a.Em.Format("02/01/2006 15:04"))
	if err := sendBrevoEmail(cfg, destinatario, nome, assunto, texto, renderEmailShell("Um preço de módulo foi alterado.", assunto, corpo, s.frontendURL)); err != nil {
		return fmt.Errorf("brevo: %w", err)
	}
	return nil
}

// EnviarAvisoPrecoModuloAcademia — Evento 43: avisa a academia com o módulo
// contratado, SEM dizer quem alterou.
func (s *EmailService) EnviarAvisoPrecoModuloAcademia(destinatario, nome string, a AvisoPrecoModulo) error {
	if strings.TrimSpace(destinatario) == "" {
		return errors.New("email vazio")
	}
	cfg, ok := loadBrevoConfig()
	if !ok {
		log.Printf("[EMAIL-BREVO] ⚠️  Brevo não configurado — aviso de atualização de preço (%s) não enviado à academia %s", a.Descricao, destinatario)
		return nil
	}
	esc := html.EscapeString
	abertura := fmt.Sprintf("Olá, <strong>%s</strong>! Atualizámos o preço de um plano do módulo <strong>%s</strong>. O seu período em curso <strong>não muda</strong>: o novo preço vale na sua próxima contratação.", esc(nome), esc(a.ModuloNome))
	assunto := "Atualização de preços - Spuri"
	corpo := corpoAvisoPreco("Atualização de preços", abertura, a, "O período que já pagou mantém o preço contratado, inclusive no excedente de estudantes.")
	texto := fmt.Sprintf("Olá %s! Atualizámos o preço de um plano do módulo %s. O seu período em curso não muda: o novo preço vale na sua próxima contratação.\n\n%s\nValor anterior: %s\nNovo valor: %s\nData: %s\n",
		nome, a.ModuloNome, a.Descricao, formatarKz(a.ValorAnterior), formatarKz(a.ValorNovo), a.Em.Format("02/01/2006 15:04"))
	if err := sendBrevoEmail(cfg, destinatario, nome, assunto, texto, renderEmailShell("Os preços de um módulo foram atualizados.", assunto, corpo, s.frontendURL)); err != nil {
		return fmt.Errorf("brevo: %w", err)
	}
	return nil
}

// EnviarCredenciaisDemonstracao envia as credenciais de um secretário ou
// professor por e-mail (só durante a demonstração). Falha fechada: sem Brevo,
// devolve ErrEmailNaoConfigurado e a conta fica elegível a reenvio.
func (s *EmailService) EnviarCredenciaisDemonstracao(destinatario, nome, identificador, senha string) error {
	return s.enviarCredenciaisPorEmail(destinatario, nome, identificador, senha, false)
}

// EnviarCredenciaisReenviadas é o mesmo e-mail para uma conta que JÁ existia e cuja
// senha foi redefinida (reenvio de credenciais, Plano 1, Parte 28): o texto não
// diz que a conta "foi criada".
func (s *EmailService) EnviarCredenciaisReenviadas(destinatario, nome, identificador, senha string) error {
	return s.enviarCredenciaisPorEmail(destinatario, nome, identificador, senha, true)
}

func (s *EmailService) enviarCredenciaisPorEmail(destinatario, nome, identificador, senha string, reenvio bool) error {
	if strings.TrimSpace(destinatario) == "" {
		return errors.New("email vazio")
	}
	cfg, ok := loadBrevoConfig()
	if !ok {
		return ErrEmailNaoConfigurado
	}
	esc := html.EscapeString
	loginURL := s.frontendURL + "/login"
	frase, fraseTexto := "A sua conta foi criada.", "A sua conta foi criada."
	if reenvio {
		frase, fraseTexto = "As suas credenciais de acesso foram redefinidas.", "As suas credenciais de acesso foram redefinidas."
	}
	corpo := fmt.Sprintf(`
      <p style="margin:0 0 6px; font-family:%s; font-size:12px; font-weight:700; letter-spacing:0.08em; text-transform:uppercase; color:%s;">Acesso ao Spuri</p>
      <h1 class="spuri-h1 spuri-heading" style="margin:0 0 16px; font-family:%s; font-size:24px; line-height:1.3; font-weight:700; color:%s;">As suas credenciais</h1>
      <p class="spuri-body-text" style="margin:0 0 16px; font-family:%s; font-size:15px; line-height:1.65; color:%s;">Olá, <strong>%s</strong>! `+esc(frase)+` Entre com o código e a senha temporária abaixo; ser-lhe-á pedido para definir uma senha nova no primeiro acesso.</p>
      <p style="margin:0; padding:16px; background-color:%s; border:1px solid %s; border-radius:12px; font-family:%s; font-size:15px; line-height:1.9; color:%s;">Código: <strong>%s</strong><br>Senha temporária: <strong>%s</strong></p>
      <p style="margin:16px 0 0; font-family:%s; font-size:14px;"><a href="%s">Entrar no Spuri</a></p>
      %s
    `,
		emailTplFontStack, emailTplBrandBlue,
		emailTplFontStack, emailTplNavy,
		emailTplFontStack, emailTplGray700, esc(nome),
		emailTplGray50, emailTplGray100, emailTplMonoStack, emailTplNavy, esc(identificador), esc(senha),
		emailTplFontStack, esc(loginURL),
		renderEmailAlert("warning", "Não partilhe a senha", "A equipa do Spuri nunca pede a sua senha. Troque-a no primeiro acesso."))
	assunto := "As suas credenciais de acesso - Spuri"
	if reenvio {
		assunto = "As suas credenciais foram redefinidas - Spuri"
	}
	texto := fmt.Sprintf("Olá %s! %s\n\nCódigo: %s\nSenha temporária: %s\n\nEntre em %s e defina uma senha nova no primeiro acesso. Nunca partilhe a senha.\n", nome, fraseTexto, identificador, senha, loginURL)
	if err := sendBrevoEmail(cfg, destinatario, nome, assunto, texto, renderEmailShell("As suas credenciais de acesso ao Spuri.", assunto, corpo, s.frontendURL)); err != nil {
		return fmt.Errorf("brevo: %w", err)
	}
	return nil
}

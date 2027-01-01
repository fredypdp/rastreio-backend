package services

// E-mail do link de ativação (Plano 2, Parte 48). Substitui todo envio de senha
// por e-mail: nenhuma função deste pacote que envia e-mail recebe uma senha
// (guarda: email_sem_senha_test.go).

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"log"
	"strings"

	"spuri/internal/db"
)

// GerarSenhaInacessivel devolve a senha que a conta tem até ser ativada: 32
// bytes aleatórios que ninguém recebe (43 caracteres, abaixo do limite de 72
// bytes do bcrypt).
func GerarSenhaInacessivel() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("falha ao gerar senha: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// LinkDeAtivacao monta o endereço da página de ativação. A chave vai depois do
// "#": o navegador não a envia ao servidor nem no cabeçalho Referer.
func (s *EmailService) LinkDeAtivacao(chave string) string {
	return strings.TrimRight(s.frontendURL, "/") + "/ativar-conta#" + chave
}

// LogAtivacaoDev escreve o link no log SOMENTE quando CredenciaisLogDevAtivo()
// (a mesma exceção das credenciais por SMS; nunca com ENV=production).
func LogAtivacaoDev(identificador, link string) bool {
	if !CredenciaisLogDevAtivo() {
		return false
	}
	log.Printf("[CREDENCIAIS-DEV] ⚠️  somente desenvolvimento — usuário: %s link de ativação: %s", identificador, link)
	return true
}

// EnviarLinkDeAtivacao envia o nome, o identificador de entrada (código, ou o
// e-mail no caso de administrador) e o link.
//
// O link vai como TEXTO, sem <a href>: o Brevo reescreve os links <a> dos
// e-mails transacionais para medir cliques e não há opção por mensagem para o
// desligar.
func (s *EmailService) EnviarLinkDeAtivacao(destinatario, nome, identificador, chave string, reenvio bool) error {
	if strings.TrimSpace(destinatario) == "" {
		return errors.New("email vazio")
	}
	cfg, ok := loadBrevoConfig()
	if !ok {
		return ErrEmailNaoConfigurado
	}
	esc := html.EscapeString
	link := s.LinkDeAtivacao(chave)
	frase, assunto := "A sua conta foi criada.", "Ative a sua conta - Spuri"
	if reenvio {
		frase, assunto = "Foi pedido um novo acesso para a sua conta.", "Novo link de ativação - Spuri"
	}
	validade := int(db.ValidadeChaveAtivacao.Hours())
	corpo := fmt.Sprintf(`
      <p style="margin:0 0 6px; font-family:%s; font-size:12px; font-weight:700; letter-spacing:0.08em; text-transform:uppercase; color:%s;">Acesso ao Spuri</p>
      <h1 class="spuri-h1 spuri-heading" style="margin:0 0 16px; font-family:%s; font-size:24px; line-height:1.3; font-weight:700; color:%s;">Defina a sua senha</h1>
      <p class="spuri-body-text" style="margin:0 0 16px; font-family:%s; font-size:15px; line-height:1.65; color:%s;">Olá, <strong>%s</strong>! %s Para entrar, abra o endereço abaixo no seu navegador e defina a sua senha.</p>
      <p style="margin:0 0 16px; font-family:%s; font-size:14px; color:%s;">Para entrar use: <strong>%s</strong></p>
      <p style="margin:0; padding:16px; background-color:%s; border:1px solid %s; border-radius:12px; font-family:%s; font-size:13px; line-height:1.6; color:%s; word-break:break-all;">%s</p>
      %s
    `,
		emailTplFontStack, emailTplBrandBlue,
		emailTplFontStack, emailTplNavy,
		emailTplFontStack, emailTplGray700, esc(nome), esc(frase),
		emailTplFontStack, emailTplGray700, esc(identificador),
		emailTplGray50, emailTplGray100, emailTplMonoStack, emailTplNavy, esc(link),
		renderEmailAlert("warning", "Não partilhe este endereço", fmt.Sprintf("Vale %d horas e só funciona uma vez. A equipa do Spuri nunca o pede.", validade)))
	texto := fmt.Sprintf("Olá %s! %s\n\nPara entrar use: %s\n\nAbra o endereço abaixo no seu navegador e defina a sua senha:\n%s\n\nO endereço vale %d horas e só funciona uma vez. Não o partilhe.\n",
		nome, frase, identificador, link, validade)
	if err := sendBrevoEmail(cfg, destinatario, nome, assunto, texto, renderEmailShell("Defina a sua senha no Spuri.", assunto, corpo, s.frontendURL)); err != nil {
		return fmt.Errorf("brevo: %w", err)
	}
	return nil
}

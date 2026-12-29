package services

import (
	"errors"
	"fmt"
	"html"
	"net/http"
	"strings"
)

// EnviarEmailNotificacao envia uma notificação em texto simples (Parte 21),
// com o mesmo texto em HTML. Falha fechada sem Brevo.
func EnviarEmailNotificacao(destinatario, nome, assunto, texto string) error {
	return EnviarEmailNotificacaoComBotao(destinatario, nome, assunto, texto, "", "")
}

// EnviarEmailNotificacaoComBotao é a mesma notificação com um botão para uma
// página do painel (sem botão quando botaoURL é vazio).
func EnviarEmailNotificacaoComBotao(destinatario, nome, assunto, texto, botaoRotulo, botaoURL string) error {
	if strings.TrimSpace(destinatario) == "" {
		return fmt.Errorf("email vazio")
	}
	cfg, ok := loadBrevoConfig()
	if !ok {
		return ErrEmailNaoConfigurado
	}
	saudacao := "Olá"
	if n := strings.TrimSpace(nome); n != "" {
		saudacao += ", " + n
	}
	botao, ligacao := "", ""
	if botaoURL != "" {
		botao = renderEmailButton(html.EscapeString(botaoURL), html.EscapeString(botaoRotulo))
		ligacao = botaoRotulo + ": " + botaoURL + "\n\n"
	}
	corpoHTML := fmt.Sprintf(`<!DOCTYPE html><html lang="pt-AO"><head><meta charset="UTF-8"></head>
<body style="margin:0;padding:24px;background:#F9FAFB;font-family:'Segoe UI',Arial,sans-serif;color:#344054;">
<div style="max-width:600px;margin:0 auto;background:#fff;border:1px solid #E4E7EC;border-radius:16px;padding:32px;">
<p style="margin:0 0 16px;font-size:18px;font-weight:700;color:#172741;">Spuri</p>
<p style="margin:0 0 12px;">%s,</p>
<p style="margin:0;line-height:1.6;">%s</p>%s</div></body></html>`,
		html.EscapeString(saudacao), strings.ReplaceAll(html.EscapeString(texto), "\n", "<br>"), botao)
	return sendBrevoEmail(cfg, destinatario, nome, assunto, saudacao+",\n\n"+texto+"\n\n"+ligacao+"Spuri", corpoHTML)
}

// ErroBrevo é a recusa do Brevo (houve resposta HTTP).
type ErroBrevo struct {
	Status int
	texto  string
}

func (e *ErroBrevo) Error() string { return e.texto }

// ErroBrevoRepetivel: só se repete quando o Brevo respondeu que não aceitou
// (429 ou 5xx). Falha de rede é ambígua (pode ter saído) e não se repete.
func ErroBrevoRepetivel(err error) bool {
	var e *ErroBrevo
	return errors.As(err, &e) && (e.Status == http.StatusTooManyRequests || e.Status >= 500)
}

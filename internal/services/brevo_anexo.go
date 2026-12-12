package services

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// maxAnexoEmail é o limite do anexo (o Brevo aceita até 4 MB no total).
const maxAnexoEmail = 3 << 20

type brevoAnexo struct {
	Name    string `json:"name"`
	Content string `json:"content"` // base64
}

type brevoSendRequestComAnexo struct {
	Sender      brevoEmailAddress   `json:"sender"`
	To          []brevoEmailAddress `json:"to"`
	Subject     string              `json:"subject"`
	HTMLContent string              `json:"htmlContent"`
	TextContent string              `json:"textContent,omitempty"`
	Attachment  []brevoAnexo        `json:"attachment,omitempty"`
}

// SendBrevoEmailComAnexo envia um e-mail com um arquivo anexado (usado pela
// Facturação para entregar o recibo em PDF). As demais funções de envio não
// mudam. anexo vazio envia sem anexo.
func SendBrevoEmailComAnexo(cfg BrevoConfig, toEmail, toName, subject, textBody, htmlBody, anexoNome string, anexo []byte) error {
	return sendBrevoEmailComAnexoToURL(cfg, BrevoAPIURL, toEmail, toName, subject, textBody, htmlBody, anexoNome, anexo)
}

func sendBrevoEmailComAnexoToURL(cfg BrevoConfig, url, toEmail, toName, subject, textBody, htmlBody, anexoNome string, anexo []byte) error {
	if len(anexo) > maxAnexoEmail {
		return errors.New("o anexo é maior que o limite do e-mail")
	}
	body := brevoSendRequestComAnexo{
		Sender:      brevoEmailAddress{Email: cfg.SenderEmail, Name: cfg.SenderName},
		To:          []brevoEmailAddress{{Email: toEmail, Name: toName}},
		Subject:     subject,
		HTMLContent: htmlBody,
		TextContent: textBody,
	}
	if len(anexo) > 0 {
		body.Attachment = []brevoAnexo{{Name: anexoNome, Content: base64.StdEncoding.EncodeToString(anexo)}}
	}
	jsonData, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("erro ao serializar email: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("erro ao montar requisição: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("api-key", cfg.APIKey)
	resp, err := brevoHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("erro na requisição ao Brevo: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	var apiErr brevoErrorResponse
	_ = json.NewDecoder(resp.Body).Decode(&apiErr)
	if apiErr.Message != "" {
		return fmt.Errorf("brevo respondeu %d: %s (%s)", resp.StatusCode, apiErr.Message, apiErr.Code)
	}
	return fmt.Errorf("brevo respondeu status %d", resp.StatusCode)
}

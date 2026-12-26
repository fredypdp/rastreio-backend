package notificacoes

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"
)

// RemetenteCodigoSMS entrega por SMS os códigos do serviço de desafios (mesmo
// ciclo do 2FA: hash, validade, tentativas, intervalo, teto e uso único). O
// código não é guardado nem registado.
type RemetenteCodigoSMS struct {
	Servico   *Servico
	Evento    Evento
	UsuarioID uuid.UUID
	Tipo      string
}

var finalidadesSMS = map[Evento]string{
	EvRecuperacaoSenha:    "redefinir a senha",
	EvVerificacaoTelefone: "confirmar o telefone",
	EvTelefoneAlterado:    "autorizar a troca de telefone",
}

// EnviarCodigoDoisFatores satisfaz services.DoisFatoresSender; destinatario é o telefone.
func (r RemetenteCodigoSMS) EnviarCodigoDoisFatores(destinatario, nome, _, codigo string, validadeMinutos int) error {
	if !SMSDisponivel() {
		if strings.EqualFold(strings.TrimSpace(os.Getenv("DOIS_FATORES_LOG_CODIGO")), "true") {
			log.Printf("[SMS] ambiente sem SMS — código de desenvolvimento (evento %d): %s", r.Evento, codigo)
			return nil
		}
	}
	return r.Servico.EnviarAgora(context.Background(), Mensagem{
		Evento: r.Evento, Canal: CanalSMS, Destinatario: destinatario, Nome: nome,
		Assunto: "Código por SMS para " + finalidadesSMS[r.Evento], UsuarioID: r.UsuarioID, UsuarioTipo: r.Tipo,
		Texto: fmt.Sprintf("Spuri: codigo %s para %s. Valido %d minutos. Nao partilhe.", codigo, finalidadesSMS[r.Evento], validadeMinutos),
	})
}

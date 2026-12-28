// Package notificacoes é o núcleo de notificações (Plano 1, Parte 21): catálogo
// de eventos, envio com fila e idempotência, executor de tarefas agendadas,
// resumos, configuração por academia e as notificações de segurança (Parte 22).
package notificacoes

import (
	"strings"
	"unicode/utf16"
)

// Evento é o número do evento no Anexo A do Plano 1.
type Evento int

const (
	EvRecuperacaoSenha    Evento = 1
	EvCodigoDoisFatores   Evento = 2
	EvDoisFatoresAtivado  Evento = 3
	EvDoisFatoresDesativo Evento = 4
	EvVerificacaoTelefone Evento = 5
	EvSenhaAlterada       Evento = 6
	EvEmailAlterado       Evento = 7
	EvTelefoneAlterado    Evento = 8
	EvContaAdmin          Evento = 11
	EvAcademiaAtivada     Evento = 12
	EvAcademiaDesativada  Evento = 13
	EvNotasRegistradas    Evento = 21
	EvNotaCorrigida       Evento = 22
	EvFaltas              Evento = 23
	EvLimiteFaltas        Evento = 24
	EvAvaliacaoFinal      Evento = 25
	EvAnoLetivoFinalizado Evento = 26
	EvDecisaoStatus       Evento = 27
	EvSolicitacaoCriada   Evento = 28
	EvSolicitacaoDecidida Evento = 29
	EvPagamentoConfirmado Evento = 30
	EvPagamentoManual     Evento = 31
	EvCobrancaFalhou      Evento = 32
	EvReferenciaCriada    Evento = 33
	EvObrigacaoAlterada   Evento = 35
	EvConflitoPagamento   Evento = 36
	EvCredenciaisMudaram  Evento = 37
	EvServicoSolicitado   Evento = 38
	EvDecisaoServico      Evento = 39
	EvServicoVinculado    Evento = 40
)

// smsSpuri é a LISTA FECHADA dos eventos cujo SMS é pago pelo Spuri (Parte 22).
// Todo o resto é SMS Academia. O evento 2 (2FA por SMS) fica de fora enquanto o
// canal não existir.
var smsSpuri = map[Evento]bool{
	EvRecuperacaoSenha: true, EvDoisFatoresDesativo: true, EvVerificacaoTelefone: true,
	EvSenhaAlterada: true, EvEmailAlterado: true, EvTelefoneAlterado: true,
	EvAcademiaAtivada: true, EvAcademiaDesativada: true,
}

// PermiteSMSSpuri diz se o Spuri paga SMS para o evento.
func PermiteSMSSpuri(e Evento) bool { return smsSpuri[e] }

// EventoConfiguravel é um evento que a academia liga ou desliga (SMS Academia).
type EventoConfiguravel struct {
	Evento        Evento `json:"evento"`
	Nome          string `json:"nome"`
	PermiteResumo bool   `json:"permite_resumo"`
}

// EventosConfiguraveis segue o Anexo A (coluna "SMS Academia: Config."). Todos
// NASCEM DESLIGADOS. Notas e faltas (21 a 24) não estão aqui: saem só por
// e-mail, nunca por SMS.
var EventosConfiguraveis = []EventoConfiguravel{
	{EvAvaliacaoFinal, "Avaliação final", false},
	{EvDecisaoStatus, "Decisão de interrupção, desvinculação ou revinculação", false},
	{EvPagamentoConfirmado, "Pagamento confirmado", false},
	{EvPagamentoManual, "Pagamento registado fora do sistema", false},
	{EvCobrancaFalhou, "Cobrança falhada, expirada ou cancelada", false},
	{EvDecisaoServico, "Decisão sobre serviço pedido", false},
}

func eventoConfiguravel(e Evento) (EventoConfiguravel, bool) {
	for _, c := range EventosConfiguraveis {
		if c.Evento == e {
			return c, true
		}
	}
	return EventoConfiguravel{}, false
}

// gsm7 é o alfabeto básico do SMS (GSM 03.38); extensao conta 2 caracteres.
const (
	gsm7     = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"
	extensao = "^{}\\[~]|€"
)

// Segmentos calcula em quantos SMS o texto sai (GSM-7: 160/153; UCS-2: 70/67).
func Segmentos(texto string) int {
	if texto == "" {
		return 0
	}
	n, unicodeNecessario := 0, false
	for _, r := range texto {
		switch {
		case strings.ContainsRune(gsm7, r):
			n++
		case strings.ContainsRune(extensao, r):
			n += 2
		default:
			unicodeNecessario = true
		}
	}
	um, varios := 160, 153
	if unicodeNecessario {
		n, um, varios = len(utf16.Encode([]rune(texto))), 70, 67
	}
	if n <= um {
		return 1
	}
	return (n + varios - 1) / varios
}

var semAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c",
	"Á", "A", "À", "A", "Â", "A", "Ã", "A", "É", "E", "Ê", "E", "Í", "I", "Ó", "O", "Ô", "O", "Õ", "O", "Ú", "U", "Ç", "C",
)

// TextoSMS tira os acentos (o texto cabe em GSM-7) e corta em 160 caracteres.
func TextoSMS(texto string) string {
	t := []rune(semAcento.Replace(strings.TrimSpace(texto)))
	if len(t) > 160 {
		return string(t[:157]) + "..."
	}
	return string(t)
}

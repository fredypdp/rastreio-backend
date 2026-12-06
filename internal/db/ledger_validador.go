package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ============================================================================
// Validador do ledger: sem senha, hash nem código de verificação
// (regra 19 do Plano de Atualizações 1 — Parte 2B, entrega 2B-0, Tarefa 138)
// ============================================================================
//
// O ledger é imutável: o que entra nunca sai. Um hash de senha gravado ali fica
// para sempre, e o hash bcrypt do admin FPP já está em AdminCriado no ledger de
// produção (a 2B-2 força a troca dessa senha, o que torna o hash antigo
// inútil). Por isso a defesa fica NA PORTA: os dois INSERT de event_store.go
// (appendDirect e AppendTx) chamam ValidarEventoParaLedger antes de gravar, e
// recusam qualquer evento cujo payload ou metadata traga um campo de senha, de
// hash de senha ou de código de verificação.
//
// A 2B-2 esvaziou a lista de transição (EventosComCredencialNoPayload): nenhum
// evento carrega mais o hash. As criações de academia, admin, conta de pessoa e
// estudante não levam o hash (ele vai para credenciais_conta na mesma
// transação) e as alterações de senha, o 2FA e o e-mail verificado deixaram de
// ser eventos. O teste por reflexão (ledger_validador_test.go) falha se surgir
// um evento novo com campo proibido; a lista só poderia voltar a crescer com
// uma exceção explícita e justificada, o que não se espera.
//
// Os tipos de evento de credencial que já existem no ledger (o do admin FPP,
// por exemplo) são EventosConvertidosHistoricos: legíveis, nunca regravados.

// ErrLedgerTipoConvertido é devolvido quando se tenta gravar um tipo de evento já
// convertido para CRUD (EventosConvertidosHistoricos): ele só pode ser lido.
var ErrLedgerTipoConvertido = errors.New("ledger: tipo de evento convertido para CRUD não pode mais ser gravado")

// ErrLedgerCampoProibido é devolvido quando um evento traz campo proibido.
var ErrLedgerCampoProibido = errors.New("ledger: campo de senha, hash ou código de verificação não pode ser gravado")

// camposProibidosLedger são os nomes (já normalizados por normalizarChaveLedger:
// minúsculas, sem "_", "-" nem espaço) que nunca podem aparecer em eventos.
// A comparação é por igualdade do nome inteiro: "DeveAlterarSenha" ou
// "SenhaAlteradaEm" (data/flag, sem segredo) NÃO são proibidos.
var camposProibidosLedger = map[string]bool{
	// senha em claro
	"senha": true, "novasenha": true, "senhaatual": true, "senhatemporaria": true,
	"senhaprovisoria": true, "password": true, "newpassword": true, "novopassword": true,
	// hash de senha
	"senhahash": true, "novasenhahash": true, "hashsenha": true, "hashdasenha": true,
	"passwordhash": true, "novopasswordhash": true, "newpasswordhash": true,
	// código de verificação (e-mail, 2FA)
	"codigoverificacao": true, "codigodeverificacao": true, "codigo2fa": true,
	"verificationcode": true, "otp": true,
}

// EventosComCredencialNoPayload eram os tipos de evento que, até a 2B-2, ainda
// podiam levar hash de senha no payload. Está vazia desde a 2B-2.
var EventosComCredencialNoPayload = map[string]string{}

// normalizarChaveLedger deixa "NovaSenhaHash", "nova_senha_hash" e
// "nova-senha-hash" iguais.
func normalizarChaveLedger(chave string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(chave))
}

// ChaveProibidaNoLedger devolve o primeiro nome proibido achado na árvore JSON
// (em qualquer nível, inclusive dentro de listas), ou "" se não houver.
func ChaveProibidaNoLedger(bruto []byte) (string, error) {
	if len(bruto) == 0 {
		return "", nil
	}
	var arvore any
	if err := json.Unmarshal(bruto, &arvore); err != nil {
		return "", fmt.Errorf("ledger: JSON inválido: %w", err)
	}
	return buscaChaveProibidaLedger(arvore), nil
}

func buscaChaveProibidaLedger(no any) string {
	switch v := no.(type) {
	case map[string]any:
		for chave, filho := range v {
			if camposProibidosLedger[normalizarChaveLedger(chave)] {
				return chave
			}
			if achou := buscaChaveProibidaLedger(filho); achou != "" {
				return achou
			}
		}
	case []any:
		for _, filho := range v {
			if achou := buscaChaveProibidaLedger(filho); achou != "" {
				return achou
			}
		}
	}
	return ""
}

// ValidarEventoParaLedger é chamado antes de gravar um evento. Recusa campo
// proibido no payload ou no metadata, exceto nos tipos de transição de
// EventosComCredencialNoPayload (e, mesmo neles, nunca no metadata).
func ValidarEventoParaLedger(eventType string, payload, metadata []byte) error {
	// Tipo convertido (2B-2 em diante): só existe para ler o ledger antigo.
	if EventosConvertidosHistoricos[eventType] {
		return fmt.Errorf("%w: evento %s", ErrLedgerTipoConvertido, eventType)
	}
	if _, ok := EventosComCredencialNoPayload[eventType]; !ok {
		chave, err := ChaveProibidaNoLedger(payload)
		if err != nil {
			return err
		}
		if chave != "" {
			return fmt.Errorf("%w: evento %s, campo %q no payload", ErrLedgerCampoProibido, eventType, chave)
		}
	}
	chave, err := ChaveProibidaNoLedger(metadata)
	if err != nil {
		return err
	}
	if chave != "" {
		return fmt.Errorf("%w: evento %s, campo %q no metadata", ErrLedgerCampoProibido, eventType, chave)
	}
	return nil
}

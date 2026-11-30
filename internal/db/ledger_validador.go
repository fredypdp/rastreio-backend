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
// TRANSIÇÃO (até a 2B-2): hoje 8 tipos de evento carregam o hash bcrypt (as
// criações de academia, admin, conta de pessoa e estudante, e as quatro
// alterações de senha). Eles estão em EventosComCredencialNoPayload, com a
// entrega que os limpa. A lista SÓ PODE ENCOLHER: o teste por reflexão
// (ledger_validador_test.go) falha se surgir um evento novo com campo proibido
// fora dela, e também se um tipo da lista deixar de ter o campo (para a lista
// não ficar velha). Quando a 2B-2 terminar, a lista fica vazia.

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

// EventosComCredencialNoPayload são os tipos de evento que, ATÉ a entrega
// indicada, ainda podem levar hash de senha no payload (legado). Só encolhe.
var EventosComCredencialNoPayload = map[string]string{
	// Criações: a 2B-2 passa a gravar o hash só em credenciais_conta.
	"AcademiaCriada":            EntregaConversao2B2,
	"AdminCriado":               EntregaConversao2B2,
	"ContaPessoaCriada":         EntregaConversao2B2,
	"EstudanteCriadoComVinculo": EntregaConversao2B2,
	// Alterações de senha: a 2B-2 tira estes tipos do ledger.
	"SenhaAlterada":            EntregaConversao2B2,
	"AcademiaSenhaAlterada":    EntregaConversao2B2,
	"AdminSenhaAlterada":       EntregaConversao2B2,
	"ContaPessoaSenhaAlterada": EntregaConversao2B2,
}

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

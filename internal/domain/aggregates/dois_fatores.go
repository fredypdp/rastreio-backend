package aggregates

import (
	"errors"
)

// Tarefa 122 — Verificação em duas etapas (2FA).
//
// Desde a 2B-2 o estado "2FA ativo" vive em credenciais_conta (não é evento do
// ledger): ativar/desativar é uma CredencialOp, gravada com auditoria na
// transação do comando. As regras abaixo valem para todas as contas.

// MetodoDoisFatoresEmail é o único método suportado hoje (código de 6 dígitos
// enviado por e-mail).
const MetodoDoisFatoresEmail = "email"

var (
	// ErrDoisFatoresJaAtivo — ativar quando já está ativo.
	ErrDoisFatoresJaAtivo = errors.New("a verificação em duas etapas já está ativa")
	// ErrDoisFatoresNaoAtivo — desativar quando não está ativo.
	ErrDoisFatoresNaoAtivo = errors.New("a verificação em duas etapas não está ativa")
	// ErrDoisFatoresEmailNaoVerificado — ativar sem e-mail verificado.
	ErrDoisFatoresEmailNaoVerificado = errors.New("verifique o seu e-mail antes de ativar a verificação em duas etapas")
	// ErrEmailBloqueadoPorDoisFatores — alterar o e-mail com o 2FA ativo.
	//
	// Regra de segurança: o e-mail é o canal do segundo fator. Se pudesse ser
	// trocado com o 2FA ligado, quem tivesse uma sessão aberta redirecionaria os
	// códigos para um endereço seu. Para trocar o e-mail, o titular desativa
	// primeiro o 2FA (o que exige senha e código enviado ao e-mail atual).
	ErrEmailBloqueadoPorDoisFatores = errors.New("não é possível alterar o e-mail enquanto a verificação em duas etapas estiver ativa; o titular da conta deve desativá-la primeiro")
)

// validarAtivacaoDoisFatores concentra a regra de ativação (igual nos 3 agregados).
func validarAtivacaoDoisFatores(jaAtivo, emailPresente, emailVerificado bool) error {
	if jaAtivo {
		return ErrDoisFatoresJaAtivo
	}
	if !emailPresente || !emailVerificado {
		return ErrDoisFatoresEmailNaoVerificado
	}
	return nil
}

// validarDesativacaoDoisFatores concentra a regra de desativação.
func validarDesativacaoDoisFatores(ativo bool) error {
	if !ativo {
		return ErrDoisFatoresNaoAtivo
	}
	return nil
}

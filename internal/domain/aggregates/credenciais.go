package aggregates

import (
	"time"
)

// ============================================================================
// Credenciais fora do ledger (Plano de Atualizações 1 — Parte 2B, entrega 2B-2)
// ============================================================================
//
// Hash de senha, flag de senha temporária, invalidação de sessões, 2FA e e-mail
// verificado NÃO são eventos: vivem em `credenciais_conta` (regra 19), uma
// tabela CRUD com auditoria. Os agregados de conta (Estudante, Academia, Admin e
// Secretario/Professor/Encarregado) continuam sendo o lugar onde a regra de
// negócio é decidida (um 2FA só liga com e-mail verificado, por exemplo), por
// isso os comandos de credencial seguem nos agregados — mas, em vez de levantar
// um evento, eles registram uma CredencialOp. O repositório (db.AggregateRepository)
// grava as operações pendentes NA MESMA TRANSAÇÃO dos eventos do agregado, com
// a auditoria, e as limpa no commit. Nenhum segredo passa pelo ledger.
//
// O estado de credencial (EstadoCredenciais) é lido de credenciais_conta no
// Load e fica nos campos transitórios do agregado (json:"-"): serve só para as
// regras acima e para o login; nunca vira evento nem snapshot.

// Tipos de conta em credenciais_conta (coluna conta_tipo).
const (
	CredContaEstudante   = "estudante"
	CredContaAcademia    = "academia"
	CredContaAdmin       = "admin"
	CredContaSecretario  = "secretario"
	CredContaProfessor   = "professor"
	CredContaEncarregado = "encarregado"
)

// Operações de credencial (CredencialOp.Tipo).
const (
	// CredOpCriar insere a linha da conta (hash inicial). Roda na transação da
	// criação da conta, junto do evento de criação (que não leva o hash).
	CredOpCriar = "criar"
	// CredOpSenha troca o hash; o Motivo decide deve_alterar_senha e as sessões.
	CredOpSenha = "senha"
	// CredOpSenhaTemporaria liga deve_alterar_senha (conta criada por terceiros).
	CredOpSenhaTemporaria = "senha_temporaria"
	// CredOpEmailVerificado marca o e-mail como verificado.
	CredOpEmailVerificado = "email_verificado"
	// CredOpEmailInvalidado desfaz a verificação do e-mail (e, sem e-mail
	// verificado, o 2FA por e-mail): acontece quando o e-mail da conta muda.
	CredOpEmailInvalidado = "email_invalidado"
	// CredOpDoisFatores liga ou desliga a verificação em duas etapas.
	CredOpDoisFatores = "dois_fatores"
)

// CredencialOp é uma alteração pendente em credenciais_conta. NUNCA é serializada
// para o ledger nem para a auditoria com o hash: a auditoria recebe só o tipo da
// operação, o motivo e as flags.
type CredencialOp struct {
	Tipo      string
	SenhaHash string // CredOpCriar e CredOpSenha
	Motivo    string // CredOpSenha (ver MotivoSenha*)
	Ativo     bool   // CredOpDoisFatores
	// AlteradoPor é quem pediu a troca (CredOpSenha), quando conhecido; só vai
	// para a auditoria.
	AlteradoPor string
	Em          time.Time
}

// EstadoCredenciais é o que credenciais_conta guarda de uma conta.
type EstadoCredenciais struct {
	SenhaHash           string
	DeveAlterarSenha    bool
	SessoesValidasDesde *time.Time
	DoisFatoresAtivo    bool
	EmailVerificado     bool
}

// CredenciaisCarregaveis é implementada pelos agregados de conta. O repositório
// usa a interface em Load (para preencher o estado) e nas gravações (para obter
// as operações pendentes).
type CredenciaisCarregaveis interface {
	// TipoConta devolve o conta_tipo em credenciais_conta (CredConta*).
	TipoConta() string
	// CarregarCredenciais preenche o estado transitório lido de credenciais_conta.
	CarregarCredenciais(EstadoCredenciais)
	// CredenciaisPendentes devolve as operações ainda não gravadas.
	CredenciaisPendentes() []CredencialOp
	// LimparCredenciaisPendentes é chamado depois do commit.
	LimparCredenciaisPendentes()
}

// levantarCredencial acrescenta uma operação pendente (método de BaseAggregate).
func (a *BaseAggregate) levantarCredencial(op CredencialOp) {
	if op.Em.IsZero() {
		op.Em = time.Now().UTC()
	}
	a.credOps = append(a.credOps, op)
}

// CredenciaisPendentes — ver CredenciaisCarregaveis.
func (a *BaseAggregate) CredenciaisPendentes() []CredencialOp {
	return a.credOps
}

// LimparCredenciaisPendentes — ver CredenciaisCarregaveis.
func (a *BaseAggregate) LimparCredenciaisPendentes() {
	a.credOps = nil
}

// ValidarAtivacaoDoisFatores concentra a regra de ativação do 2FA (igual para
// todas as contas): não estar ativo e ter e-mail verificado.
func ValidarAtivacaoDoisFatores(jaAtivo, emailPresente, emailVerificado bool) error {
	return validarAtivacaoDoisFatores(jaAtivo, emailPresente, emailVerificado)
}

// ValidarDesativacaoDoisFatores concentra a regra de desativação do 2FA.
func ValidarDesativacaoDoisFatores(ativo bool) error {
	return validarDesativacaoDoisFatores(ativo)
}

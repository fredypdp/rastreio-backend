package aggregates

import "time"

// ============================================================================
// Cadastro do estudante fora do ledger (Plano de Atualizações 1 — Parte 2B,
// entrega 2B-5)
// ============================================================================
//
// O ledger do estudante guarda a identidade e a trajetória (criação com vínculo,
// desvinculação, reintegração, interrupções, equivalências, avaliações, notas,
// faltas, dados críticos e solicitações de edição). O CADASTRO — e-mail,
// telefone, telefone do encarregado e as suas verificações — não é prova de
// nada: vive em `estudante_cadastro`, uma tabela CRUD com auditoria (regras 17
// a 20).
//
// O agregado continua sendo o lugar onde a regra de negócio é decidida (o
// telefone do estudante e o do encarregado não podem ser iguais, o e-mail não
// muda com 2FA ativo...), por isso os comandos de contato seguem nele — mas, em
// vez de levantar um evento, registram uma CadastroOp. O repositório
// (db.AggregateRepository) grava as operações pendentes NA MESMA TRANSAÇÃO dos
// eventos do agregado, com a auditoria, e as limpa no commit. Mesmo desenho das
// credenciais (credenciais.go).
//
// O estado de contato (EstadoCadastroEstudante) é lido de estudante_cadastro no
// Load e fica nos campos transitórios do agregado (json:"-"): serve às regras
// acima; nunca vira evento nem snapshot.

// Operações de cadastro (CadastroOp.Tipo).
const (
	// CadOpCriar insere a linha do estudante, na transação do evento de criação.
	CadOpCriar = "criar"
	// CadOpContato altera o contato (só os campos não nulos); as flags dizem o
	// que mudou de fato, para desfazer a verificação do telefone alterado.
	CadOpContato = "contato"
)

// CadastroOp é uma alteração pendente em estudante_cadastro. Nunca é serializada
// para o ledger. A auditoria recebe só os NOMES dos campos alterados, nunca os
// valores (são dados pessoais).
type CadastroOp struct {
	Tipo                string
	Email               *string
	Telefone            *string
	TelefoneEncarregado *string
	// Flags de mudança real (CadOpContato).
	TelefoneAlterado    bool
	TelefoneEncAlterado bool
	Em                  time.Time
}

// EstadoCadastroEstudante é o que estudante_cadastro guarda de um estudante.
type EstadoCadastroEstudante struct {
	Email                         *string
	Telefone                      *string
	TelefoneVerificado            bool
	TelefoneEncarregado           *string
	TelefoneEncarregadoVerificado bool
}

// CadastroEstudanteCarregavel é implementada pelo agregado Estudante. O
// repositório usa a interface em Load (para preencher o estado) e nas
// gravações (para obter as operações pendentes).
type CadastroEstudanteCarregavel interface {
	// CarregarCadastro preenche o estado transitório lido de estudante_cadastro.
	CarregarCadastro(EstadoCadastroEstudante)
	// CadastroPendente devolve as operações ainda não gravadas.
	CadastroPendente() []CadastroOp
	// LimparCadastroPendente é chamado depois do commit.
	LimparCadastroPendente()
}

// levantarCadastro acrescenta uma operação pendente (método de BaseAggregate).
func (a *BaseAggregate) levantarCadastro(op CadastroOp) {
	if op.Em.IsZero() {
		op.Em = time.Now().UTC()
	}
	a.cadOps = append(a.cadOps, op)
}

// CadastroPendente — ver CadastroEstudanteCarregavel.
func (a *BaseAggregate) CadastroPendente() []CadastroOp { return a.cadOps }

// LimparCadastroPendente — ver CadastroEstudanteCarregavel.
func (a *BaseAggregate) LimparCadastroPendente() { a.cadOps = nil }

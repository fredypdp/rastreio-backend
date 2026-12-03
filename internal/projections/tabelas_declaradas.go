package projections

// ============================================================================
// Regra 18 — cada projeção declara as tabelas que reconstrói
// (Parte 2B, entrega 2B-0, Tarefa 138)
// ============================================================================
//
// Uma projeção reconstruível é DERIVADA do ledger: Rebuild() apaga as suas
// tabelas e o replay as repovoa. Uma tabela CRUD (db.TabelasCRUD) é o registro
// oficial e nunca pode ser apagada por um Rebuild. A regra 18 diz:
//
//  1. toda projeção registrada declara, aqui, as tabelas que o seu Rebuild
//     apaga (TabelasReconstruidas);
//  2. nenhuma projeção reconstruível declara uma tabela CRUD;
//  3. a única exceção é a PROJEÇÃO DE EFEITO: o Handle dela aplica um fato do
//     ledger numa tabela CRUD (ex.: a avaliação final tira o estudante da
//     turma), e o Rebuild dela não faz nada. Ela declara as tabelas CRUD que o
//     Handle altera (TabelasCRUDAfetadas) e fica listada no teste.
//
// O teste cmd/server/projecoes_tabelas_test.go confere as três coisas contra o
// código: lê o Rebuild de cada projeção (go/ast), compara os TRUNCATE e
// DELETE sem WHERE com a declaração e falha se uma projeção nova não declarar.
// Ao converter uma entidade para CRUD, a tarefa tira a projeção daqui.

// DeclaraTabelas é implementada por toda projeção registrada.
type DeclaraTabelas interface {
	// TabelasReconstruidas lista as tabelas que Rebuild() esvazia (TRUNCATE ou
	// DELETE sem WHERE). Vazia quando o Rebuild não apaga nada.
	TabelasReconstruidas() []string
}

// ProjecaoDeEfeito é a exceção da regra 18: Handle() altera tabelas CRUD.
type ProjecaoDeEfeito interface {
	DeclaraTabelas
	// TabelasCRUDAfetadas lista as tabelas CRUD que o Handle() atualiza.
	TabelasCRUDAfetadas() []string
}

func (p *AdminProjection) TabelasReconstruidas() []string { return []string{"projection_admins"} }

func (p *ContasProjection) TabelasReconstruidas() []string {
	return []string{"projection_contas_pessoa", "projection_professor_vinculos", "projection_encarregado_educandos"}
}

func (p *AcademiaProjection) TabelasReconstruidas() []string {
	return []string{"projection_academias"}
}

func (p *RemetenteComunicacaoProjection) TabelasReconstruidas() []string {
	return []string{"projection_remetentes_comunicacao"}
}

func (p *MensagemComunicacaoProjection) TabelasReconstruidas() []string {
	return []string{"projection_mensagens_comunicacao"}
}

// O Rebuild de solicitações de serviço extra não apaga nada: as escritas do
// Handle são idempotentes (ON CONFLICT DO NOTHING / UPDATE por id).
func (p *SolicitacaoServicoExtraProjection) TabelasReconstruidas() []string { return nil }

func (p *EstudanteProjection) TabelasReconstruidas() []string {
	return []string{"projection_estudantes"}
}

func (p *EstudanteVinculosProjection) TabelasReconstruidas() []string {
	return []string{"projection_estudante_vinculos"}
}

func (p *NotasProjection) TabelasReconstruidas() []string  { return []string{"projection_notas"} }
func (p *FaltasProjection) TabelasReconstruidas() []string { return []string{"projection_faltas"} }

func (p *AvaliacaoFinalProjection) TabelasReconstruidas() []string {
	return []string{"projection_avaliacao_final", "projection_materias_pendentes"}
}

func (p *SolicitacaoEdicaoDadoEstudanteProjection) TabelasReconstruidas() []string {
	return []string{"projection_solicitacoes_edicao_dados_estudante"}
}

func (p *SolicitacaoAlteracaoNIFAcademiaProjection) TabelasReconstruidas() []string {
	return []string{"projection_solicitacoes_alteracao_nif_academia"}
}

func (p *FinanceiroProjection) TabelasReconstruidas() []string {
	return []string{
		"financeiro_mensalidade_obrigacoes_eventos", "financeiro_mensalidade_inicio_cobranca",
		"financeiro_mensalidade_inicio_cobranca_remocoes", "financeiro_mensalidade_configuracoes",
		"financeiro_mensalidade_configuracoes_remocoes", "financeiro_mensalidade_cobrancas",
		"financeiro_webhooks_recebidos", "financeiro_cobrancas", "financeiro_credenciais_provedor",
		"financeiro_credenciais_arquivadas", "financeiro_provedores_pagamento", "modulos_excedentes", "modulos_periodos",
	}
}

// TurmasProjection é a ÚNICA projeção de efeito: a avaliação final aprovada
// tira o estudante das turmas do ano (UPDATE projection_turmas no Handle). O
// Rebuild dela é vazio, então reconstruir nunca apaga nem repete o efeito.
func (p *TurmasProjection) TabelasReconstruidas() []string { return nil }
func (p *TurmasProjection) TabelasCRUDAfetadas() []string  { return []string{"projection_turmas"} }

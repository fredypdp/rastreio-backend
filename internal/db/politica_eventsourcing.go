package db

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// ============================================================================
// Política de event sourcing (regra 17 do Plano de Atualizações 1 — Parte 2B)
// ============================================================================
//
// Regra 17 (revista em 2026-11-26): só entra em event sourcing o que (a) serve
// de PROVA de um fato e é base para reconstruir outros dados (dinheiro, nota,
// falta, avaliação, ano letivo, identidade e trajetória do estudante) e (b)
// precisa responder "qual era o estado em tal data e quem mudou". O resto é
// CRUD, com auditoria em auditoria_crud (auditoria_crud.go). Contas, acesso,
// permissões, vínculos e a própria academia são CRUD: a mudança vale na hora
// (o middleware lê o status em tabela) e a auditoria já dá cadeia de hash e
// história.
//
// Nenhum agregado nem evento novo entra em event sourcing fora da lista
// aprovada abaixo: o teste politica_eventsourcing_test.go falha se um tipo
// existir na whitelist (safe_queries.go) ou no código sem estar classificado
// aqui.
//
// Cada tipo está em UMA destas situações:
//
//   - aprovado: continua em event sourcing (dinheiro, notas/faltas/resultados,
//     identidade e trajetória do estudante, ano letivo, solicitações de dado
//     crítico);
//   - pendente de conversão: ainda está no ledger, mas sai dele numa entrega
//     da Parte 2B (2B-1, 2B-2, 2B-3, 2B-4 ou 2B-5) ou da Parte 21
//     (comunicação). Cada tarefa de conversão REMOVE seus tipos de
//     ConversaoPendente*, e os tipos deixam de ser gravados — o ledger antigo
//     não é apagado;
//   - convertido histórico: já convertido, mas congelado na whitelist porque
//     existem eventos reais a ler (ver EventosConvertidosHistoricos).
//
// Quando ConversaoPendente* ficar vazio, a Parte 2B está concluída.
//
// Decisões da 2B-0 (Tarefa 138), por entrega de destino:
//
//   - 2B-4 (contas e academia): Admin, Secretario, Professor e Encarregado
//     saem do ledger por inteiro (agregados e eventos, incluindo permissões,
//     vínculos e a ação administrativa — AcaoAdminRegistrada só alimenta o
//     contador total_acoes_realizadas, que a auditoria_crud passa a dar). O
//     agregado Academia continua APROVADO até a 2B-4 porque guarda o ano letivo
//     (AnoLetivoAcademia*), que é prova e fica em event sourcing; na 2B-4 o ano
//     letivo ganha agregado próprio (ver docs da Tarefa 138) e os eventos de
//     ciclo de vida, dados e NIF da academia saem.
//   - 2B-5 (estudante): o cadastro (contato, endereço, dados não críticos) vai
//     para tabela própria; a identidade e a trajetória ficam no ledger.
//   - Parte 21 (comunicação): remetente e mensagens são convertidos junto da
//     migration de comunicação.
//
// Entregas do plano a que uma pendência pertence.
const (
	EntregaConversao2B1     = "2B-1"     // catálogos e configurações
	EntregaConversao2B2     = "2B-2"     // autenticação (senha, 2FA, e-mail)
	EntregaConversao2B3     = "2B-3"     // pagamentos, parte operacional (condicional)
	EntregaConversao2B4     = "2B-4"     // contas e academia (admin, secretário, professor, encarregado)
	EntregaConversao2B5     = "2B-5"     // cadastro do estudante
	EntregaConversaoParte21 = "Parte 21" // comunicação (remetente e mensagens)
	entregaNaoClassifica    = ""
)

// AgregadosEventSourcingAprovados são os aggregate types que continuam no
// ledger. Um agregado aprovado pode ter eventos pendentes de conversão (por
// exemplo, Estudante e Academia misturam eventos sensíveis e cadastrais): a
// decisão por evento está em EventosEventSourcingAprovados/ConversaoPendente.
var AgregadosEventSourcingAprovados = setDe(
	"SolicitacaoServicoExtra",
	"Estudante",
	// 2B-4: o ano letivo da academia (prova) tem agregado próprio; a Academia
	// em si saiu do ledger.
	"AnoLetivoAcademia",
	"SolicitacaoEdicaoDadoEstudante",
	"SolicitacaoAlteracaoNIFAcademia",
	"Financeiro",
	"System",
)

// ConversaoPendenteAgregados são os aggregate types inteiros que vão para CRUD.
var ConversaoPendenteAgregados = map[string]string{
	// Parte 21 concluída: remetente e mensagens de comunicação são CRUD.
}

// EventosEventSourcingAprovados são os event types que continuam no ledger.
var EventosEventSourcingAprovados = setDe(
	"SchemaCreated",

	// ── Dinheiro: cobranças, pagamentos, obrigações e serviços extras pagos ──
	"SolicitacaoServicoExtraCriada",
	"SolicitacaoServicoExtraAprovadaPendentePagamento",
	"SolicitacaoServicoExtraVinculada",
	"SolicitacaoServicoExtraReprovada",
	"SolicitacaoServicoExtraCanceladaAntesDaVinculacao",
	"SolicitacaoServicoExtraCancelada",
	"CobrancaSolicitada", "CobrancaCriada", "CobrancaFalhou", "CobrancaCancelada",
	"CobrancaConflitoPosCancelamento", "CobrancaPagamentoExternoRegistrado",
	// Nomes AppyPay: continuam aceitos porque existem para sempre no ledger.
	"CobrancaAppyPaySolicitada", "CobrancaAppyPayCriada", "CobrancaAppyPayFalhou",
	"CobrancaAppyPayCancelada", "CobrancaAppyPayConflitoPosCancelamento",
	"MensalidadePaga", "MensalidadesCobrancaConfirmada", "ServicoExtraLancamentoPago",
	"MensalidadeConfigurada", "MensalidadeConfiguracaoRemovida",
	"MesInicioCobrancaDefinido", "MesInicioCobrancaRemovido",
	"ObrigacaoMensalidadeAnulada", "ObrigacaoMensalidadeReativada",
	"ObrigacaoServicoExtraAnulada", "ObrigacaoServicoExtraReativada",
	// Parte 9: períodos de assinatura (prazo, limite e preços congelados) são prova.
	"ModuloPeriodoAtivado", "ModuloExcedenteAplicado", "ModuloPeriodoCancelado",

	// ── Notas, faltas e resultados ──
	"NotasRegistradas", "FaltasRegistradas", "FaltaRegistrada",
	"NotaCorrigida", "FaltaCorrigida",
	// Plano 2, Parte 2: remover uma nota/falta (o evento original fica) e recalcular a
	// avaliação final quando a nota muda o resultado (guarda valor anterior, novo e motivo).
	"NotaRemovida", "FaltaRemovida", "AvaliacaoFinalRecalculada",
	"AvaliacaoFinalEscolar", "AvaliacaoFinalSuperior",

	// ── Estudante: identidade, vínculo e trajetória ──
	"EstudanteCriadoComVinculo", "EstudanteDeletado",
	"EstudanteDesvinculadoDaAcademia", "EstudanteReintegrado", "CursoAlterado",
	// 2B-5 (decisão): EstudanteDocumentosCompletados muda o status (pendente de
	// documentos → ativo) e acrescenta os documentos de identidade, que são prova
	// da matrícula; DadosAcademicosAtualizados muda ano e curso, que são
	// trajetória. Os dois ficam em event sourcing.
	"EstudanteDocumentosCompletados", "DadosAcademicosAtualizados",
	"FundamentalRetomado", "FundamentalInterrompido", "EquivalenciaFundamentalReconhecida",
	"MedioRetomado", "MedioInterrompido", "EquivalenciaMedioReconhecida",
	"MatriculaSuperiorReativada", "IngressoSuperiorPorEquivalenciaRegistrado",
	"SuperiorInterrompido", "SuperiorAbandonado",
	// Dados críticos (nome, BI, data de nascimento) e o fluxo de solicitação.
	"SolicitacaoEdicaoDadoEstudanteCriada", "SolicitacaoEdicaoDadoEstudanteAprovada",
	"SolicitacaoEdicaoDadoEstudanteReprovada",
	"NomeEstudanteAlteradoPorSolicitacao", "BilheteIdentidadeEstudanteAlteradoPorSolicitacao",
	"BilheteIdentidadeEstudanteAlteradoDiretamente", "BilheteIdentidadeEncarregadoAlteradoPorSolicitacao",
	"DataNascimentoEstudanteAlteradaPorSolicitacao",
	// Plano 2, Parte 9: o passaporte é dado crítico do estudante, como o BI.
	"PassaporteEstudanteAlteradoPorSolicitacao", "PassaporteEstudanteAlteradoDiretamente",

	// ── Academia: ano letivo e solicitação de alteração de NIF ──
	// O ano letivo condiciona a validade das notas e das faltas, e finalizar
	// fecha as contas do ano: é prova e fica. A mudança de NIF aprovada passa a
	// ser CRUD na 2B-4; a solicitação (criada, aprovada, reprovada) fica.
	"SolicitacaoAlteracaoNIFAcademiaCriada", "SolicitacaoAlteracaoNIFAcademiaAprovada",
	"SolicitacaoAlteracaoNIFAcademiaReprovada",
	"AnoLetivoAcademiaDefinido", "AnoLetivoAcademiaFinalizado",
)

// ConversaoPendenteEventos são os event types que ainda estão no ledger mas
// vão para CRUD (ou, no caso da 2B-2 e 2B-3, saem do ledger por outro meio).
//
// Decisões de classificação (cada tarefa de conversão as confirma ao converter
// e as registra no seu documento):
//   - 2B-5 (concluída na Tarefa 146): DadosPessoaisAtualizados e
//     TelefoneEncarregadoAlterado (só contato) viraram EventosConvertidosHistoricos;
//     EstudanteDocumentosCompletados e DadosAcademicosAtualizados ficam em event
//     sourcing (ver a lista aprovada).
//   - ProfessorVinculoAtribuido/Removido e EncarregadoEducandoVinculado/
//     Desvinculado: vínculos (com início e fim) das contas → 2B-4, junto das
//     contas (a Tarefa 138 moveu os de professor, antes na 2B-1).
//   - AcaoAdminRegistrada: só alimenta o contador total_acoes_realizadas; vira
//     ação de auditoria na 2B-4 (a Tarefa 138 conferiu que nada mais a lê).
//   - ProvedorPagamentoDefinido: provedor escolhido pela academia (operacional)
//     → 2B-3, condicional.
var ConversaoPendenteEventos = map[string]string{
	// ── 2B-1: concluída (Tarefa 139). Nada mais pendente aqui; a entrega fica
	// declarada porque as tarefas seguintes (2B-2...) usam o mesmo mapa. ──

	// ── 2B-4: concluída (Tarefas 145 e 49). Nada mais pendente aqui. ──

	// ── 2B-5: concluída (Tarefa 146). Nada mais pendente aqui. ──

	// ── Parte 21: concluída (comunicação em CRUD). Nada mais pendente aqui. ──

	// ── 2B-3 (condicional): pagamentos, parte operacional ──
	"CredenciaisAppyPayConfiguradas":       EntregaConversao2B3,
	"CredenciaisAppyPayRemovidas":          EntregaConversao2B3,
	"SegredoWebhookAppyPayRotacionado":     EntregaConversao2B3,
	"CobrancaAppyPayConsultada":            EntregaConversao2B3,
	"QRCodeAppyPaySolicitado":              EntregaConversao2B3,
	"QRCodeAppyPayGerado":                  EntregaConversao2B3,
	"QRCodeAppyPayFalhou":                  EntregaConversao2B3,
	"WebhookAppyPayRecebido":               EntregaConversao2B3,
	"CredenciaisProvedorConfiguradas":      EntregaConversao2B3,
	"CredenciaisProvedorRemovidas":         EntregaConversao2B3,
	"CredenciaisArquivadasPurgadas":        EntregaConversao2B3,
	"CredenciaisProvedorSnapshotPorEdicao": EntregaConversao2B3,
	"SegredoWebhookProvedorRotacionado":    EntregaConversao2B3,
	"ProvedorPagamentoDefinido":            EntregaConversao2B3,
	"CobrancaConsultada":                   EntregaConversao2B3,
	"QRCodeSolicitado":                     EntregaConversao2B3,
	"QRCodeGerado":                         EntregaConversao2B3,
	"QRCodeFalhou":                         EntregaConversao2B3,
	"WebhookProvedorRecebido":              EntregaConversao2B3,
}

// EventosConvertidosHistoricos / AgregadosConvertidosHistoricos são os tipos
// cuja conversão para CRUD já foi feita: deixaram de ser gravados, mas ficam na
// whitelist porque o ledger antigo ainda os contém e precisa continuar legível
// (replay e verificação de integridade). A tarefa de conversão MOVE o tipo de
// ConversaoPendente* para cá; nada novo pode ser gravado com eles.
var (
	EventosConvertidosHistoricos = map[string]bool{
		// ── 2B-2: autenticação (senha, verificação em duas etapas, e-mail) ──
		// A credencial vive em credenciais_conta. O admin FPP é real e tem esses
		// eventos no ledger de produção: continuam legíveis (replay ignora),
		// mas nada novo é gravado com eles (ValidarEventoParaLedger).
		"SenhaAlterada":            true,
		"AcademiaSenhaAlterada":    true,
		"AdminSenhaAlterada":       true,
		"ContaPessoaSenhaAlterada": true,
		"SenhaTemporariaDefinida":  true,
		"DoisFatoresAtivados":      true,
		"DoisFatoresDesativados":   true,
		"EmailVerificado":          true,
		"EmailVerificadoEstudante": true,

		// ── 2B-5: contato do estudante ──
		// O contato (e-mail, telefone, telefone do encarregado) vive em
		// estudante_cadastro. Os eventos antigos seguem legíveis (o replay ignora
		// o contato); nada novo é gravado com eles.
		"DadosPessoaisAtualizados":    true,
		"TelefoneEncarregadoAlterado": true,

		// ── 2B-4, grupo 1: administradores ──
		// O admin FPP é real e tem esses eventos no ledger de produção: continuam
		// legíveis, mas nada novo é gravado (ValidarEventoParaLedger recusa). A
		// tabela projection_admins é o registro oficial; a ação administrativa
		// virou ação de auditoria (auditoria_crud).
		"AdminCriado":           true,
		"AdminAtivado":          true,
		"AdminDesativado":       true,
		"AdminDeletado":         true,
		"AdminRoleAtualizado":   true,
		"AdminDadosAtualizados": true,
		"AcaoAdminRegistrada":   true,

		// ── 2B-4, grupo 2: contas de pessoa ──
		// Secretário, professor e encarregado: contas, permissões e vínculos
		// saíram do ledger. Os eventos antigos seguem legíveis; nada novo é gravado.
		"ContaPessoaCriada":               true,
		"ContaPessoaAtivada":              true,
		"ContaPessoaDesativada":           true,
		"ContaPessoaDeletada":             true,
		"ContaPessoaDadosAtualizados":     true,
		"SecretarioPermissoesDefinidas":   true,
		"EncarregadoEducandoVinculado":    true,
		"EncarregadoEducandoDesvinculado": true,
		"EncarregadoRelacaoAtualizada":    true,
		// Parte 9 (Plano 2): comando CRUD do documento do encarregado.
		"EncarregadoDocumentoDefinido": true,
		"ProfessorVinculoAtribuido":    true,
		"ProfessorVinculoRemovido":     true,
		"ProfessorDisciplinaAtribuida": true,
		"ProfessorDisciplinaRemovida":  true,

		// ── 2B-4, grupo 3: academia ──
		// Ciclo de vida, dados, NIF, cursos e documentos obrigatórios da academia
		// saíram do ledger. O ano letivo ficou em event sourcing, no agregado
		// próprio AnoLetivoAcademia.
		"AcademiaCriada":                            true,
		"AcademiaAtivada":                           true,
		"AcademiaDesativada":                        true,
		"AcademiaDeletada":                          true,
		"AcademiaNIFAlteradoPorSolicitacao":         true,
		"AcademiaDadosAtualizados":                  true,
		"CursosAtualizados":                         true,
		"AcademiaDocumentosObrigatoriosAtualizados": true,
	}
	AgregadosConvertidosHistoricos = map[string]bool{
		"Admin":       true,
		"Secretario":  true,
		"Professor":   true,
		"Encarregado": true,
		"Academia":    true,
	}
)

// TabelasCRUD são as tabelas que já são CRUD (registro oficial, não
// reconstruídas a partir do ledger). Toda tarefa de conversão acrescenta as
// suas aqui. Duas defesas usam esta lista:
//
//   - o teste TestTabelasCRUDNaoDependemDeProjecoesReconstruiveis (internal/
//     cadastros), que falha se uma migration der a uma tabela CRUD uma chave
//     estrangeira para uma projeção que o ledger reconstrói;
//   - a guarda em tempo de execução do gestor de projeções
//     (VerificarTabelasCRUDProtegidas), que recusa qualquer reconstrução
//     enquanto essa chave existir, para que um TRUNCATE ... CASCADE nunca
//     apague dados que não têm como voltar.
//
// Apontar para outra tabela CRUD é permitido.
var TabelasCRUD = []string{
	TabelaCursos,
	TabelaMaterias,
	TabelaTurmas,
	TabelaSumarios,
	TabelaFaltasConfiguracao,
	TabelaDocumentosExtra,
	TabelaCategoriasNota,
	TabelaConfiguracaoSistema,
	// Parte 9: preços, versões, alteração pendente e reservas de vaga.
	"modulos_precos", "modulos_precos_versoes", "modulos_precos_alteracoes", "cadastro_vagas_reservas",
	// Parte 10: pedido de contratação e de excedente (liga a cobrança do Spuri ao que ela compra).
	"modulos_pedidos",
	// Parte 11: solicitação de marcação manual (com código por e-mail) de cobranças do Spuri.
	"modulos_pagamentos_manuais",
	// 2B-2: hash de senha, 2FA, senha temporária e e-mail verificado das contas.
	TabelaCredenciaisConta,
	// Plano 2, Parte 48: links de ativação.
	TabelaChavesAtivacao,
	// Tarefa 148: credenciais pendentes (demonstração) e guias de avaliação final.
	"credenciais_envio_pendente", "guias_avaliacao_final",
	// Tarefa 149: solicitações de cadastro de academia e documento NIF anexado.
	"solicitacoes_cadastro_academia",
	// 2B-4, grupo 1: administradores (registro oficial; o nome é histórico).
	TabelaAdmins,
	// 2B-4, grupo 2: contas de pessoa, vínculos de professor e educandos.
	TabelaContasPessoa,
	TabelaProfessorVinculos,
	TabelaProfessorDisciplinas,
	TabelaEncarregadoEducand,
	// 2B-4, grupo 3: academias (registro oficial; o nome é histórico).
	TabelaAcademias,
	// 2B-5: contato do estudante.
	TabelaEstudanteCadastro,
	// Parte 12: facturação (emissores e credenciais Ulemo, documentos fiscais, envios de e-mail).
	"facturacao_emissores", "facturacao_documentos", "facturacao_envios_email",
	// Parte 21: comunicação, configuração de notificações, tarefas e resumos.
	"projection_remetentes_comunicacao", "projection_mensagens_comunicacao",
	"notificacoes_config_academia", "contato_alteracoes_pendentes", "notificacoes_limites_academia", "notificacoes_tarefas", "notificacoes_resumo_itens",
	// Parte 27: SMS agendado, regras automáticas e registo de execuções.
	"sms_agendamentos", "sms_regras", "sms_regra_execucoes",
	// Parte 13 (regra 21): períodos de vínculo do professor e do secretário com a academia.
	TabelaVinculosConta,
	// Plano 2, Parte 9: configuração de documentos da academia.
	"academia_config_documentos",
}

const (
	TabelaCursos             = "projection_cursos"
	TabelaMaterias           = "projection_materias"
	TabelaTurmas             = "projection_turmas"
	TabelaSumarios           = "projection_sumarios"
	TabelaFaltasConfiguracao = "projection_faltas_configuracao"
	// Tarefa 139 (2B-1, último grupo):
	TabelaDocumentosExtra     = "projection_documentos_extra"
	TabelaCategoriasNota      = "projection_categorias_nota"
	TabelaConfiguracaoSistema = "projection_configuracao_sistema"
	// 2B-2: credenciais das contas (sem chave estrangeira para projeções).
	TabelaCredenciaisConta = "credenciais_conta"
	// 2B-4, grupo 1.
	TabelaAdmins = "projection_admins"
	// 2B-4, grupo 3.
	TabelaAcademias = "projection_academias"
)

// FKCRUDPerigosa é uma chave estrangeira de uma tabela CRUD para uma tabela
// que não é CRUD (e que, portanto, o ledger pode reconstruir).
type FKCRUDPerigosa struct{ Origem, Destino, Nome string }

func (f FKCRUDPerigosa) String() string {
	return fmt.Sprintf("tabela CRUD %s tem a chave estrangeira %s para %s, que o ledger reconstrói: "+
		"um TRUNCATE ... CASCADE na reconstrução apagaria dados que não têm como voltar",
		f.Origem, f.Nome, f.Destino)
}

// FKsCRUDPerigosas procura, no banco, chaves estrangeiras de tabelas CRUD para
// tabelas que não são CRUD. Cobre também cadeias: se A (reconstruída) <- B
// (reconstruída) <- C (CRUD), a chave de C para B é achada aqui.
func (c *Client) FKsCRUDPerigosas(ctx context.Context) ([]FKCRUDPerigosa, error) {
	crud := make(map[string]bool, len(TabelasCRUD))
	for _, t := range TabelasCRUD {
		crud[t] = true
	}
	var linhas []struct {
		Origem  string `db:"origem"`
		Destino string `db:"destino"`
		Nome    string `db:"nome"`
	}
	if err := c.db.SelectContext(ctx, &linhas, `
		SELECT conrelid::regclass::text AS origem, confrelid::regclass::text AS destino, conname AS nome
		FROM pg_constraint WHERE contype = 'f'`); err != nil {
		return nil, fmt.Errorf("listar chaves estrangeiras: %w", err)
	}
	var achadas []FKCRUDPerigosa
	for _, l := range linhas {
		if crud[l.Origem] && !crud[l.Destino] {
			achadas = append(achadas, FKCRUDPerigosa{Origem: l.Origem, Destino: l.Destino, Nome: l.Nome})
		}
	}
	return achadas, nil
}

// VerificarTabelasCRUDProtegidas devolve erro se alguma tabela CRUD tiver
// chave estrangeira para uma tabela reconstruível. O gestor de projeções chama
// isto antes de QUALQUER reconstrução.
func (c *Client) VerificarTabelasCRUDProtegidas(ctx context.Context) error {
	achadas, err := c.FKsCRUDPerigosas(ctx)
	if err != nil {
		return err
	}
	if len(achadas) == 0 {
		return nil
	}
	msgs := make([]string, len(achadas))
	for i, f := range achadas {
		msgs[i] = f.String()
	}
	return fmt.Errorf("reconstrução recusada: %s", strings.Join(msgs, "; "))
}

// ClassificacaoES diz em que situação um event type ou aggregate type está.
type ClassificacaoES int

const (
	// ESNaoClassificado: o tipo não está em nenhuma das listas. É violação.
	ESNaoClassificado ClassificacaoES = iota
	// ESAprovado: continua em event sourcing.
	ESAprovado
	// ESPendenteConversao: vai para CRUD (ver a entrega em EntregaDeConversao*).
	ESPendenteConversao
	// ESConvertidoHistorico: já convertido; só existe na whitelist para leitura
	// do ledger antigo.
	ESConvertidoHistorico
)

// ClassificarEventType classifica um event type pela política.
func ClassificarEventType(eventType string) ClassificacaoES {
	switch {
	case EventosEventSourcingAprovados[eventType]:
		return ESAprovado
	case ConversaoPendenteEventos[eventType] != entregaNaoClassifica:
		return ESPendenteConversao
	case EventosConvertidosHistoricos[eventType]:
		return ESConvertidoHistorico
	}
	return ESNaoClassificado
}

// ClassificarAggregateType classifica um aggregate type pela política.
func ClassificarAggregateType(aggregateType string) ClassificacaoES {
	switch {
	case AgregadosEventSourcingAprovados[aggregateType]:
		return ESAprovado
	case ConversaoPendenteAgregados[aggregateType] != entregaNaoClassifica:
		return ESPendenteConversao
	case AgregadosConvertidosHistoricos[aggregateType]:
		return ESConvertidoHistorico
	}
	return ESNaoClassificado
}

// EntregaDeConversaoDoEvento devolve a entrega do plano responsável por tirar o
// event type do ledger ("" se não houver pendência).
func EntregaDeConversaoDoEvento(eventType string) string {
	return ConversaoPendenteEventos[eventType]
}

// EventosPendentesDeConversao lista (ordenados) os event types pendentes de uma
// entrega; entrega "" lista todos.
func EventosPendentesDeConversao(entrega string) []string {
	var out []string
	for tipo, e := range ConversaoPendenteEventos {
		if entrega == "" || e == entrega {
			out = append(out, tipo)
		}
	}
	sort.Strings(out)
	return out
}

func setDe(itens ...string) map[string]bool {
	m := make(map[string]bool, len(itens))
	for _, i := range itens {
		m[i] = true
	}
	return m
}

// ViolacoesPoliticaEventSourcing confere a política contra a whitelist e os
// tipos descobertos no código, e devolve uma mensagem por violação (vazio =
// política respeitada). É a lógica do teste-guarda, separada para poder ser
// provada com entradas sintéticas (ver politica_eventsourcing_test.go).
//
// Violações:
//  1. tipo da whitelist ou do código que não está classificado (nem aprovado,
//     nem pendente, nem convertido) — é o caso de um agregado/evento novo fora
//     da lista;
//  2. tipo classificado em mais de uma lista ao mesmo tempo;
//  3. tipo classificado que não existe mais na whitelist (lista desatualizada);
//  4. pendência sem entrega de conversão válida.
func ViolacoesPoliticaEventSourcing(
	whitelistEventos, whitelistAgregados map[string]bool,
	descobertosEventos, descobertosAgregados map[string]bool,
) []string {
	var v []string
	entregasValidas := map[string]bool{
		EntregaConversao2B1: true, EntregaConversao2B2: true,
		EntregaConversao2B3: true, EntregaConversao2B4: true,
		EntregaConversao2B5: true, EntregaConversaoParte21: true,
	}

	// situacoes devolve em quantas listas o tipo está (deve ser exatamente 1).
	situacoes := func(tipo string, aprovado, historico map[string]bool, pendente map[string]string) int {
		n := 0
		if aprovado[tipo] {
			n++
		}
		if historico[tipo] {
			n++
		}
		if pendente[tipo] != "" {
			n++
		}
		return n
	}

	verifica := func(natureza string, whitelist, descobertos map[string]bool,
		aprovado, historico map[string]bool, pendente map[string]string) {
		for tipo := range whitelist {
			switch n := situacoes(tipo, aprovado, historico, pendente); {
			case n == 0:
				v = append(v, natureza+" "+tipo+": está na whitelist mas não consta na lista aprovada de event sourcing nem na de conversão para CRUD (regra 17)")
			case n > 1:
				v = append(v, natureza+" "+tipo+": consta em mais de uma lista da política")
			}
		}
		for tipo := range descobertos {
			if !whitelist[tipo] {
				v = append(v, natureza+" "+tipo+": usado no código mas ausente da whitelist (safe_queries.go)")
			}
			if situacoes(tipo, aprovado, historico, pendente) == 0 {
				v = append(v, natureza+" "+tipo+": usado no código e não classificado (regra 17)")
			}
		}
		for tipo := range aprovado {
			if !whitelist[tipo] {
				v = append(v, natureza+" "+tipo+": está na lista aprovada mas não existe na whitelist")
			}
		}
		for tipo := range historico {
			if !whitelist[tipo] {
				v = append(v, natureza+" "+tipo+": está como convertido (histórico) mas não existe na whitelist")
			}
		}
		for tipo, entrega := range pendente {
			if !whitelist[tipo] {
				v = append(v, natureza+" "+tipo+": está na lista de conversão mas não existe na whitelist")
			}
			if !entregasValidas[entrega] {
				v = append(v, natureza+" "+tipo+": entrega de conversão inválida "+entrega)
			}
		}
	}

	verifica("evento", whitelistEventos, descobertosEventos,
		EventosEventSourcingAprovados, EventosConvertidosHistoricos, ConversaoPendenteEventos)
	verifica("agregado", whitelistAgregados, descobertosAgregados,
		AgregadosEventSourcingAprovados, AgregadosConvertidosHistoricos, ConversaoPendenteAgregados)

	sort.Strings(v)
	return v
}

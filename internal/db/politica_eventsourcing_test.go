package db

import (
	"errors"
	"strings"
	"testing"
)

// Teste-guarda da regra 17 (Parte 2B): nenhum agregado nem evento entra em
// event sourcing fora da lista aprovada. A lógica está em
// ViolacoesPoliticaEventSourcing; aqui ela é provada com os dados reais do
// repositório e com entradas sintéticas (para provar que o guarda realmente
// reprova o que deve reprovar).

func copiaSet(m map[string]bool) map[string]bool {
	c := make(map[string]bool, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

// TestPoliticaEventSourcingRespeitadaPeloCodigo é o guarda de verdade: toda
// whitelist e todo tipo usado no código estão classificados.
func TestPoliticaEventSourcingRespeitadaPeloCodigo(t *testing.T) {
	descEventos, descAgregados := discoverEventAndAggregateTypes(t, aggregatesSourceDir, financeSourceDir)

	violacoes := ViolacoesPoliticaEventSourcing(
		copiaSet(validEventTypes), copiaSet(validAggregateTypes),
		descEventos, descAgregados,
	)
	if len(violacoes) > 0 {
		t.Fatalf("política de event sourcing violada (regra 17 — só o aprovado fica no ledger; "+
			"o resto é CRUD com auditoria_crud):\n  - %s", strings.Join(violacoes, "\n  - "))
	}
}

// TestPoliticaClassificaTodaWhitelistExatamenteUmaVez confere a partição: todo
// tipo da whitelist cai em exatamente uma situação.
func TestPoliticaClassificaTodaWhitelistExatamenteUmaVez(t *testing.T) {
	for tipo := range validEventTypes {
		if ClassificarEventType(tipo) == ESNaoClassificado {
			t.Errorf("evento %s não classificado", tipo)
		}
	}
	for tipo := range validAggregateTypes {
		if ClassificarAggregateType(tipo) == ESNaoClassificado {
			t.Errorf("agregado %s não classificado", tipo)
		}
	}
	if got := len(EventosEventSourcingAprovados) + len(ConversaoPendenteEventos) + len(EventosConvertidosHistoricos); got != len(validEventTypes) {
		t.Errorf("aprovados+pendentes+convertidos = %d eventos, whitelist tem %d", got, len(validEventTypes))
	}
	if got := len(AgregadosEventSourcingAprovados) + len(ConversaoPendenteAgregados) + len(AgregadosConvertidosHistoricos); got != len(validAggregateTypes) {
		t.Errorf("aprovados+pendentes+convertidos = %d agregados, whitelist tem %d", got, len(validAggregateTypes))
	}
}

// Cada agregado pendente de conversão só pode ter eventos pendentes ou
// convertidos — nunca um evento aprovado. (O inverso é permitido: Estudante e
// Academia são aprovados e têm eventos pendentes.)
func TestPoliticaAgregadoPendenteNaoTemEventoAprovado(t *testing.T) {
	prefixos := map[string][]string{
		"DocumentoExtra":       {"DocumentoExtra"},
		"ConfiguracaoFaltas":   {"ConfiguracaoFaltas"},
		"ConfiguracaoSistema":  {"ConfiguracaoSistema"},
		"RemetenteComunicacao": {"RemetenteComunicacao"},
		"MensagemComunicacao":  {"MensagemComunicacao"},
		"Admin":                {"Admin", "AcaoAdmin"},
		"Secretario":           {"Secretario"},
		"Professor":            {"Professor"},
		"Encarregado":          {"Encarregado"},
	}
	for agregado := range ConversaoPendenteAgregados {
		pfx, ok := prefixos[agregado]
		if !ok {
			t.Errorf("agregado pendente %s sem prefixo de eventos no teste", agregado)
			continue
		}
		for evento := range EventosEventSourcingAprovados {
			for _, p := range pfx {
				if strings.HasPrefix(evento, p) {
					t.Errorf("agregado %s é pendente de conversão mas o evento %s está aprovado", agregado, evento)
				}
			}
		}
	}
}

// Dinheiro, notas/faltas e identidade nunca podem aparecer como pendentes.
func TestPoliticaSensivelContinuaAprovado(t *testing.T) {
	devemFicar := []string{
		"CobrancaCriada", "CobrancaPagamentoExternoRegistrado", "MensalidadePaga",
		"ObrigacaoMensalidadeAnulada", "NotasRegistradas", "NotaCorrigida", "FaltaCorrigida",
		"AvaliacaoFinalEscolar", "AvaliacaoFinalSuperior", "EstudanteCriadoComVinculo",
		"NomeEstudanteAlteradoPorSolicitacao", "DataNascimentoEstudanteAlteradaPorSolicitacao",
		// Ano letivo é prova (condiciona notas e faltas) e fica no ledger.
		"AnoLetivoAcademiaDefinido", "AnoLetivoAcademiaFinalizado",
		"SolicitacaoAlteracaoNIFAcademiaCriada",
	}
	for _, e := range devemFicar {
		if ClassificarEventType(e) != ESAprovado {
			t.Errorf("evento sensível %s deveria continuar em event sourcing", e)
		}
	}
}

// Regra 17 revista em 2026-11-26: contas, acesso, permissões, vínculos e a
// academia NÃO são prova de fato — saíram do ledger na 2B-4. Este teste trava a
// classificação para que ninguém os devolva à lista aprovada por engano.
// 2B-4, grupo 3: a academia saiu do ledger e o ano letivo (prova) ficou, em
// agregado próprio.
func TestPoliticaAcademiaSaiuDoLedgerEOAnoLetivoFicou(t *testing.T) {
	sairam := []string{
		"AcademiaCriada", "AcademiaAtivada", "AcademiaDesativada", "AcademiaDeletada",
		"AcademiaNIFAlteradoPorSolicitacao", "AcademiaDadosAtualizados", "CursosAtualizados",
		"AcademiaDocumentosObrigatoriosAtualizados",
	}
	for _, e := range sairam {
		if got := ClassificarEventType(e); got != ESConvertidoHistorico {
			t.Errorf("evento %s: classificação %v, queria convertido histórico", e, got)
		}
		if err := ValidarEventoParaLedger(e, []byte(`{}`), nil); !errors.Is(err, ErrLedgerTipoConvertido) {
			t.Errorf("evento %s deveria ser recusado no ledger, err = %v", e, err)
		}
	}
	if ClassificarAggregateType("Academia") != ESConvertidoHistorico || !AgregadoGravadoEmTabela("Academia") {
		t.Error("agregado Academia deveria ser convertido histórico e gravado em tabela")
	}
	// O ano letivo é prova (condiciona notas e faltas): continua em event sourcing.
	for _, e := range []string{"AnoLetivoAcademiaDefinido", "AnoLetivoAcademiaFinalizado"} {
		if got := ClassificarEventType(e); got != ESAprovado {
			t.Errorf("evento %s: classificação %v, queria aprovado", e, got)
		}
	}
	if ClassificarAggregateType("AnoLetivoAcademia") != ESAprovado || AgregadoGravadoEmTabela("AnoLetivoAcademia") {
		t.Error("AnoLetivoAcademia deveria ser agregado aprovado de event sourcing")
	}
	achou := false
	for _, tb := range TabelasCRUD {
		if tb == TabelaAcademias {
			achou = true
		}
	}
	if !achou {
		t.Error("projection_academias deveria estar em TabelasCRUD")
	}
	// Nada ficou pendente da 2B-4 (as entregas 2B-3 e seguintes seguem na lista).
	for e, entrega := range ConversaoPendenteEventos {
		if entrega == EntregaConversao2B4 {
			t.Errorf("evento %s ainda pendente da 2B-4", e)
		}
	}
	for a, entrega := range ConversaoPendenteAgregados {
		if entrega == EntregaConversao2B4 {
			t.Errorf("agregado %s ainda pendente da 2B-4", a)
		}
	}
}

// 2B-4, grupo 2: secretário, professor e encarregado saíram do ledger (contas,
// permissões e vínculos viraram tabela, com auditoria).
func TestPoliticaContasDePessoaSairamDoLedgerNa2B4(t *testing.T) {
	eventos := []string{
		"ContaPessoaCriada", "ContaPessoaAtivada", "ContaPessoaDesativada", "ContaPessoaDeletada",
		"ContaPessoaDadosAtualizados", "SecretarioPermissoesDefinidas",
		"EncarregadoEducandoVinculado", "EncarregadoEducandoDesvinculado", "EncarregadoRelacaoAtualizada",
		"ProfessorVinculoAtribuido", "ProfessorVinculoRemovido",
	}
	for _, e := range eventos {
		if got := ClassificarEventType(e); got != ESConvertidoHistorico {
			t.Errorf("evento %s: classificação %v, queria convertido histórico", e, got)
		}
		if err := ValidarEventoParaLedger(e, []byte(`{}`), nil); !errors.Is(err, ErrLedgerTipoConvertido) {
			t.Errorf("evento %s deveria ser recusado no ledger, err = %v", e, err)
		}
	}
	for _, a := range []string{"Secretario", "Professor", "Encarregado"} {
		if ClassificarAggregateType(a) != ESConvertidoHistorico || !AgregadoGravadoEmTabela(a) {
			t.Errorf("agregado %s deveria ser convertido histórico e gravado em tabela", a)
		}
	}
	for _, tb := range []string{TabelaContasPessoa, TabelaProfessorVinculos, TabelaEncarregadoEducand} {
		achou := false
		for _, c := range TabelasCRUD {
			if c == tb {
				achou = true
			}
		}
		if !achou {
			t.Errorf("tabela %s deveria estar em TabelasCRUD", tb)
		}
	}
}

// 2B-4, grupo 1: o Admin saiu do ledger. Os eventos antigos (o admin FPP real
// os tem em produção) seguem legíveis, mas nada novo é gravado; a tabela é o
// registro oficial.
func TestPoliticaAdminSaiuDoLedgerNa2B4(t *testing.T) {
	for _, e := range []string{"AdminCriado", "AdminAtivado", "AdminDesativado", "AdminDeletado",
		"AdminRoleAtualizado", "AdminDadosAtualizados", "AcaoAdminRegistrada"} {
		if got := ClassificarEventType(e); got != ESConvertidoHistorico {
			t.Errorf("evento %s: classificação %v, queria convertido histórico", e, got)
		}
		if err := ValidarEventoParaLedger(e, []byte(`{}`), nil); !errors.Is(err, ErrLedgerTipoConvertido) {
			t.Errorf("evento %s deveria ser recusado no ledger, err = %v", e, err)
		}
	}
	if ClassificarAggregateType("Admin") != ESConvertidoHistorico {
		t.Error("agregado Admin deveria ser convertido histórico")
	}
	if !AgregadoGravadoEmTabela("Admin") {
		t.Error("Admin deveria estar registrado como agregado gravado em tabela")
	}
	crud := false
	for _, tb := range TabelasCRUD {
		if tb == TabelaAdmins {
			crud = true
		}
	}
	if !crud {
		t.Error("projection_admins deveria estar em TabelasCRUD")
	}
}

// O cadastro do estudante vai para tabela própria na 2B-5; a comunicação, na
// Parte 21. Identidade e trajetória do estudante nunca aparecem como pendentes.
func TestPoliticaDestinosDeEstudanteEComunicacao(t *testing.T) {
	// 2B-5 concluída (Tarefa 146): o contato saiu do ledger. Os dois eventos de
	// contato viraram históricos; os outros dois ficaram em event sourcing
	// (mudam status/documentos de identidade e ano/curso, que são trajetória).
	for _, e := range []string{"DadosPessoaisAtualizados", "TelefoneEncarregadoAlterado"} {
		if ClassificarEventType(e) != ESConvertidoHistorico {
			t.Errorf("evento %s deveria ser convertido histórico (2B-5)", e)
		}
	}
	for _, e := range []string{"DadosAcademicosAtualizados", "EstudanteDocumentosCompletados"} {
		if ClassificarEventType(e) != ESAprovado {
			t.Errorf("evento %s deveria continuar em event sourcing (2B-5)", e)
		}
	}
	if len(EventosPendentesDeConversao(EntregaConversao2B5)) != 0 {
		t.Errorf("a 2B-5 está concluída: não pode haver evento pendente dela")
	}
	// Parte 21 concluída: remetente e mensagens saíram do ledger e da whitelist.
	for _, e := range []string{"RemetenteComunicacaoConfigurado", "MensagemComunicacaoRegistrada"} {
		if ClassificarEventType(e) != ESNaoClassificado || validEventTypes[e] {
			t.Errorf("evento %s não deveria mais existir na whitelist nem na política", e)
		}
	}
	for _, a := range []string{"RemetenteComunicacao", "MensagemComunicacao"} {
		if validAggregateTypes[a] {
			t.Errorf("agregado %s não deveria mais existir na whitelist", a)
		}
	}
	for _, e := range []string{"EstudanteCriadoComVinculo", "EstudanteDeletado", "EstudanteDesvinculadoDaAcademia",
		"EstudanteReintegrado", "CursoAlterado", "NomeEstudanteAlteradoPorSolicitacao"} {
		if ClassificarEventType(e) != ESAprovado {
			t.Errorf("evento %s (identidade/trajetória) deveria continuar aprovado", e)
		}
	}
}

func TestPoliticaGuardaReprovaTipoNovoForaDaLista(t *testing.T) {
	// Tipo fictício "pendente de conversão": os testes não dependem de tipos
	// reais, que saem da lista conforme as conversões da Parte 2B avançam.
	const pendente = "XptoConvertivel"
	ConversaoPendenteEventos[pendente] = EntregaConversao2B1
	t.Cleanup(func() { delete(ConversaoPendenteEventos, pendente) })
	base := func() (map[string]bool, map[string]bool) {
		ev := copiaSet(validEventTypes)
		ev[pendente] = true
		return ev, copiaSet(validAggregateTypes)
	}

	t.Run("evento novo na whitelist sem classificar", func(t *testing.T) {
		ev, ag := base()
		ev["XptoCriado"] = true
		v := ViolacoesPoliticaEventSourcing(ev, ag, nil, nil)
		if len(v) != 1 || !strings.Contains(v[0], "XptoCriado") || !strings.Contains(v[0], "regra 17") {
			t.Fatalf("violações = %v; queria exatamente a de XptoCriado", v)
		}
	})

	t.Run("agregado novo na whitelist sem classificar", func(t *testing.T) {
		ev, ag := base()
		ag["Xpto"] = true
		v := ViolacoesPoliticaEventSourcing(ev, ag, nil, nil)
		if len(v) != 1 || !strings.Contains(v[0], "agregado Xpto") {
			t.Fatalf("violações = %v; queria exatamente a de Xpto", v)
		}
	})

	t.Run("tipo usado no código mas fora da whitelist e da política", func(t *testing.T) {
		ev, ag := base()
		v := ViolacoesPoliticaEventSourcing(ev, ag,
			map[string]bool{"XptoCriado": true}, map[string]bool{"Xpto": true})
		if len(v) != 4 {
			t.Fatalf("violações = %v; queria 4 (whitelist e política, para evento e agregado)", v)
		}
	})

	t.Run("tipo em duas listas", func(t *testing.T) {
		ev, ag := base()
		// O tipo já é pendente; marcá-lo também como histórico duplica.
		EventosConvertidosHistoricos[pendente] = true
		defer delete(EventosConvertidosHistoricos, pendente)
		v := ViolacoesPoliticaEventSourcing(ev, ag, nil, nil)
		if len(v) != 1 || !strings.Contains(v[0], pendente) || !strings.Contains(v[0], "mais de uma lista") {
			t.Fatalf("violações = %v", v)
		}
	})

	t.Run("lista com tipo que não existe mais na whitelist", func(t *testing.T) {
		ev, ag := base()
		delete(ev, pendente)
		v := ViolacoesPoliticaEventSourcing(ev, ag, nil, nil)
		if len(v) != 1 || !strings.Contains(v[0], pendente) || !strings.Contains(v[0], "não existe na whitelist") {
			t.Fatalf("violações = %v", v)
		}
	})

	t.Run("entrega de conversão inválida", func(t *testing.T) {
		ev, ag := base()
		ConversaoPendenteEventos[pendente] = "entrega-inventada"
		defer func() { ConversaoPendenteEventos[pendente] = EntregaConversao2B1 }()
		v := ViolacoesPoliticaEventSourcing(ev, ag, nil, nil)
		if len(v) != 1 || !strings.Contains(v[0], "entrega de conversão inválida") {
			t.Fatalf("violações = %v", v)
		}
	})

	t.Run("convertido histórico continua aceito", func(t *testing.T) {
		ev, ag := base()
		// Simula a conclusão da conversão do tipo pendente.
		delete(ConversaoPendenteEventos, pendente)
		EventosConvertidosHistoricos[pendente] = true
		defer func() {
			delete(EventosConvertidosHistoricos, pendente)
			ConversaoPendenteEventos[pendente] = EntregaConversao2B1
		}()
		if v := ViolacoesPoliticaEventSourcing(ev, ag, nil, nil); len(v) != 0 {
			t.Fatalf("violações = %v; convertido histórico deveria ser aceito", v)
		}
	})
}

func TestEventosPendentesDeConversaoOrdenadosEPorEntrega(t *testing.T) {
	todos := EventosPendentesDeConversao("")
	if len(todos) != len(ConversaoPendenteEventos) {
		t.Fatalf("len = %d, want %d", len(todos), len(ConversaoPendenteEventos))
	}
	for i := 1; i < len(todos); i++ {
		if todos[i-1] > todos[i] {
			t.Fatalf("lista não ordenada em %q > %q", todos[i-1], todos[i])
		}
	}
	for _, e := range EventosPendentesDeConversao(EntregaConversao2B2) {
		if EntregaDeConversaoDoEvento(e) != EntregaConversao2B2 {
			t.Fatalf("%s não é da 2B-2", e)
		}
	}
	// A 2B-2 converteu os eventos de autenticação: não restam pendências dela.
	if p := EventosPendentesDeConversao(EntregaConversao2B2); len(p) != 0 {
		t.Fatalf("2B-2 ainda com pendências: %v", p)
	}
}

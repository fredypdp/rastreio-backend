package modulos

import (
	"fmt"
	"net/http"
	"sort"
)

// Declaração de módulo e recurso de TODAS as rotas (Parte 9).
//
// Cada rota registrada no router declara aqui o seu módulo (ou a isenção). O
// teste cmd/server/modulos_rotas_test.go percorre o router e FALHA se uma rota
// não estiver declarada, se houver declaração de rota que não existe mais ou se
// uma rota estiver em dois grupos: nada nasce sem proteção (regra 11). A chave
// é "MÉTODO /caminho-registrado" (o c.FullPath() do Gin).
//
// Consulta (GET e HEAD) passa mesmo com o módulo inativo; ação (POST, PUT,
// PATCH, DELETE, inclusive /async) é bloqueada. Uma rota POST que é só consulta
// (uma busca) se declara em rotasPostConsulta.

// Regra é a declaração de uma rota.
type Regra struct {
	Modulo   string // vazio quando Isenta
	Recurso  string // recurso que o plano pode excluir (ex.: cadastro_estudantes); vazio = nenhum
	Isenta   bool   // autenticação, assinatura, pagamento de módulos, webhooks, admin e sistema
	Consulta bool   // GET, HEAD ou POST declarado como consulta
}

// Gestão Acadêmica: processos acadêmicos (e o que depende diretamente deles).
var rotasGestaoAcademica = []string{
	"DELETE /academia/anos-academicos",
	"DELETE /academia/curso/:id",
	"DELETE /academia/curso/async",
	"DELETE /academia/estudante/:codigo/conta",
	"DELETE /academia/materia/:id",
	"DELETE /academia/materia/async",
	"DELETE /academia/professores/:id",
	"DELETE /academia/professores/:id/vinculos/:vinculo_id",
	"DELETE /academia/professores/:id/disciplinas/:disciplina_id",
	"DELETE /academia/sumario/:id",
	"DELETE /academia/turma/:codigo",
	"DELETE /academia/turma/:codigo/estudantes/:codigo_estudante",
	"DELETE /academia/turma/async",
	"DELETE /academia/turma/estudante/async",
	"DELETE /estudante/encarregado",
	"GET /academia/ano-letivo",
	"GET /academia/anos-academicos",
	"GET /academia/anos-letivos-lista",
	"GET /academia/anos-letivos/finalizacoes",
	"GET /academia/avaliacao-final/guia",
	"GET /academia/avaliacao-final/guia/download",
	"GET /academia/avaliacao-final/disponibilidade",
	"GET /academia/credenciais-pendentes",
	"GET /academia/categorias-nota",
	"GET /academia/configuracao-status",
	"GET /academia/curso/:id",
	"GET /academia/cursos",
	"GET /academia/documentos-extra",
	"GET /academia/documentos/estudantes/:codigo/:campo/download",
	"GET /academia/documentos/solicitacoes-edicao-estudante/:codigo/documento/download",
	"GET /academia/encarregados/buscar",
	"GET /academia/faltas/configuracao",
	"GET /academia/materia/:id",
	"GET /academia/materias",
	"GET /academia/professores",
	"GET /academia/professores/:id",
	"GET /academia/turma/:codigo/professores",
	"GET /academia/solicitacoes",
	"GET /academia/solicitacoes-edicao-estudante",
	"GET /academia/sumario/:id",
	"GET /academia/sumarios",
	"GET /academia/turma/:codigo",
	"GET /academia/turmas",
	"GET /ano-letivo",
	"GET /anos-letivos-lista",
	"GET /anos-letivos/configuracoes",
	"GET /aprovacoes",
	"GET /avaliacoes",
	"GET /avaliacoes-estudante/:codigo",
	"GET /consultar-estudante/:codigo",
	"GET /documentos/estudantes/:codigo/:campo/download",
	"GET /estudante/categorias-nota",
	"GET /estudante/documentos",
	"GET /estudante/documentos/:campo/download",
	"GET /estudante/minhas-avaliacoes",
	"GET /estudante/solicitacoes",
	"GET /estudante/solicitacoes-edicao",
	"GET /estudante/solicitacoes-edicao/:codigo/documento/download",
	"GET /estudantes",
	"GET /eventos-estudante/:codigo",
	"GET /eventos/:event_id",
	"GET /faltas",
	"GET /faltas-estudante/:codigo",
	"GET /notas",
	"GET /notas-estudante/:codigo",
	"GET /professor/categorias-nota",
	"GET /professor/sumarios",
	"GET /professor/turmas",
	"GET /professor/turmas/:codigo/estudantes",
	"GET /professor/turmas/:codigo/faltas",
	"GET /professor/turmas/:codigo/notas",
	"GET /professor/vinculos",
	// Plano 2, Parte 2: lançar, corrigir e remover notas e faltas (só o professor; ação: exige o módulo).
	"DELETE /professor/faltas/:id",
	"DELETE /professor/notas/:id",
	"PATCH /professor/faltas/:id",
	"PATCH /professor/notas/:id",
	"POST /professor/faltas",
	"POST /professor/faltas/async",
	"POST /professor/notas",
	"POST /professor/notas/async",
	"PUT /professor/faltas/:id/desvincular-sumario",
	"GET /reprovacoes",
	"GET /turmas-estudante/:codigo",
	"GET /verificar-integridade/:codigo",
	"POST /academia/anos-academicos",
	"POST /academia/anos-letivos/finalizar",
	"POST /academia/avaliacao-final/guia",
	"POST /academia/credenciais-pendentes/enviar",
	"POST /academia/curso",
	"POST /academia/curso/async",
	"POST /academia/definir-ano-letivo",
	"POST /academia/documentos-extra",
	"POST /academia/estudante/:codigo/desvincular",
	"POST /academia/estudante/:codigo/desvincular/reprovar",
	"POST /academia/estudante/:codigo/documentos",
	"POST /academia/estudante/:codigo/interromper/percurso-academico",
	"POST /academia/estudante/:codigo/interromper/percurso-academico/reprovar",
	"POST /academia/estudante/:codigo/revincular",
	"POST /academia/estudante/:codigo/revincular/reprovar",
	"POST /academia/estudante/register",
	"POST /academia/estudante/register/async",
	"POST /academia/materia",
	"POST /academia/materia/async",
	"POST /academia/professores",
	"POST /academia/professores/:id/disciplinas",
	"PUT /academia/turma/:codigo/professores/:materia_id",
	"POST /academia/sumario",
	"POST /academia/turma",
	"POST /academia/turma/:codigo/estudante",
	"POST /academia/turma/async",
	"POST /academia/turma/estudante/async",
	"POST /estudante/solicitacoes-edicao/bilhete-identidade",
	"POST /estudante/solicitacoes-edicao/passaporte",
	"POST /estudante/solicitacoes-edicao/data-nascimento",
	"POST /estudante/solicitacoes-edicao/nome",
	"POST /estudante/solicitacoes-status/desvinculacao",
	"POST /estudante/solicitacoes-status/interrupcao",
	"POST /estudante/solicitacoes-status/revinculacao/:codigo_academia",
	"POST /estudantes/:codigo/credenciais/reenviar",
	"POST /encarregados/:id/credenciais/reenviar",
	"PUT /academia/curso/:id/ativar",
	"PUT /academia/curso/:id/dados",
	"PUT /academia/curso/:id/desativar",
	"PUT /academia/curso/ativar/async",
	"PUT /academia/curso/dados/async",
	"PUT /academia/curso/desativar/async",
	"PUT /academia/documentos-extra/:id",
	"PUT /academia/documentos-extra/:id/desativar",
	"PUT /academia/documentos-extra/:id/reativar",
	"PUT /academia/estudante/:codigo/encarregado",
	"PUT /academia/faltas/configuracao",
	"PUT /academia/materia/:id/ativar",
	"PUT /academia/materia/:id/dados",
	"PUT /academia/materia/:id/desativar",
	"PUT /academia/materia/ativar/async",
	"PUT /academia/materia/dados/async",
	"PUT /academia/materia/desativar/async",
	"PUT /academia/professores/:id",
	"PUT /academia/professores/:id/ativar",
	"PUT /academia/professores/:id/desativar",
	"PUT /academia/solicitacoes-edicao-estudante/passaporte/:codigo/aprovar",
	"PUT /academia/solicitacoes-edicao-estudante/passaporte/:codigo/reprovar",
	"PUT /academia/solicitacoes-edicao-estudante/bilhete-identidade/:codigo/aprovar",
	"PUT /academia/solicitacoes-edicao-estudante/bilhete-identidade/:codigo/reprovar",
	"PUT /academia/solicitacoes-edicao-estudante/data-nascimento/:codigo/aprovar",
	"PUT /academia/solicitacoes-edicao-estudante/data-nascimento/:codigo/reprovar",
	"PUT /academia/solicitacoes-edicao-estudante/nome/:codigo/aprovar",
	"PUT /academia/solicitacoes-edicao-estudante/nome/:codigo/reprovar",
	"PUT /academia/sumario/:id/dados",
	"PUT /academia/turma/:codigo/ativar",
	"PUT /academia/turma/:codigo/dados",
	"PUT /academia/turma/:codigo/desativar",
	"PUT /academia/turma/ativar/async",
	"PUT /academia/turma/dados/async",
	"PUT /academia/turma/desativar/async",
	"PUT /estudante/bilhete-identidade",
	"PUT /estudante/passaporte",
	"GET /academia/configuracao/passaporte",
	"PUT /academia/configuracao/passaporte",
	"GET /academia/encarregados",
	"GET /academia/encarregados/:codigo",
	"GET /academia/encarregados/:codigo/documento",
}

// Finanças: receber pagamentos, configurar cobranças, propinas, credenciais, pagamento manual.
var rotasFinancas = []string{
	"DELETE /financeiro/credenciais",
	"DELETE /financeiro/mensalidades/configuracoes",
	"DELETE /financeiro/mensalidades/inicio-cobranca",
	"GET /financeiro/cobrancas",
	"GET /financeiro/cobrancas/:id",
	"GET /financeiro/cobrancas/estudante/:codigo",
	"GET /financeiro/credenciais",
	"GET /financeiro/credenciais/:id/webhook-secret",
	"GET /financeiro/mensalidades/configuracoes",
	"GET /financeiro/mensalidades/estudante/:codigo",
	"GET /financeiro/mensalidades/inicio-cobranca",
	"GET /financeiro/provedor",
	"GET /financeiro/provedores",
	"POST /financeiro/cobrancas",
	"POST /financeiro/cobrancas/:id/cancelar",
	"POST /financeiro/cobrancas/:id/pago-externamente",
	"POST /financeiro/credenciais",
	"POST /financeiro/credenciais/:id/webhook-secret/rotacionar",
	"POST /financeiro/mensalidades/configuracoes",
	"POST /financeiro/mensalidades/inicio-cobranca",
	"POST /financeiro/mensalidades/obrigacoes/anular",
	"POST /financeiro/mensalidades/obrigacoes/pago-externamente",
	"POST /financeiro/mensalidades/obrigacoes/reativar",
	"POST /financeiro/mensalidades/pagamento",
	"POST /financeiro/qr-codes",
	"POST /financeiro/servicos-extras/obrigacao/pago-externamente",
	"PUT /financeiro/credenciais/:id",
	"PUT /financeiro/mensalidades/configuracoes",
	"PUT /financeiro/provedor",
}

// Facturação (Parte 12): credenciais Ulemo, documentos, factura, nota de crédito e reemissão.
// Consultar e baixar o que já foi emitido continua com o módulo inativo (são GET).
var rotasFacturacao = []string{
	"DELETE /facturacao/credenciais",
	"GET /facturacao/configuracao",
	"GET /facturacao/documentos",
	"GET /facturacao/documentos/:id",
	"GET /facturacao/documentos/:id/pdf",
	"POST /facturacao/documentos/:id/emitir",
	"POST /facturacao/documentos/:id/notas-credito",
	"POST /facturacao/facturas",
	"PUT /facturacao/configuracao",
	"PUT /facturacao/credenciais",
}

// Serviços: Transporte e Atividade extracurricular (Parte 7).
var rotasServicos = []string{
	"DELETE /academia/servicos-extras/atividades/:id",
	"DELETE /academia/servicos-extras/transporte/rotas/:id",
	"DELETE /academia/servicos-extras/transporte/veiculos/:id",
	"DELETE /academia/servicos-extras/turmas-atividade/:turma_id",
	"GET /academia/servico/:codigo_academia/servicos-extras",
	"GET /academia/servicos-extras",
	"GET /academia/servicos-extras/atividades",
	"GET /academia/servicos-extras/atividades/:id",
	"GET /academia/servicos-extras/inscricoes/:id/pendencias",
	"GET /academia/servicos-extras/solicitacoes",
	"GET /academia/servicos-extras/solicitacoes/:id",
	"GET /academia/servicos-extras/solicitacoes/:id/documento/download",
	"GET /academia/servicos-extras/transporte",
	"GET /academia/servicos-extras/turmas-atividade/:turma_id/membros",
	"GET /estudante/servicos-extras/catalogo",
	"GET /estudante/servicos-extras/minhas-inscricoes",
	"GET /estudante/servicos-extras/minhas-inscricoes/:id/documento/download",
	"GET /estudante/servicos-extras/minhas-inscricoes/:id/pendencias",
	"POST /academia/servicos-extras/atividades",
	"POST /academia/servicos-extras/atividades/:id/turmas",
	"POST /academia/servicos-extras/transporte/rotas",
	"POST /academia/servicos-extras/transporte/rotas/:id/veiculos",
	"POST /estudante/servicos-extras/:id/solicitacao",
	"POST /financeiro/servicos-extras/obrigacao/anular",
	"POST /financeiro/servicos-extras/obrigacao/pagamento",
	"POST /financeiro/servicos-extras/obrigacao/reativar",
	"POST /financeiro/servicos-extras/taxa-inscricao/pagamento",
	"PUT /academia/servicos-extras/atividades/:id",
	"PUT /academia/servicos-extras/atividades/:id/desativar",
	"PUT /academia/servicos-extras/atividades/:id/reativar",
	"PUT /academia/servicos-extras/inscricoes/:id/cancelar",
	"PUT /academia/servicos-extras/solicitacoes/:id/aprovar",
	"PUT /academia/servicos-extras/solicitacoes/:id/reprovar",
	"PUT /academia/servicos-extras/transporte",
	"PUT /academia/servicos-extras/transporte/rotas/:id",
	"PUT /academia/servicos-extras/transporte/rotas/:id/desativar",
	"PUT /academia/servicos-extras/transporte/rotas/:id/reativar",
	"PUT /academia/servicos-extras/transporte/veiculos/:id",
	"PUT /academia/servicos-extras/turmas-atividade/:turma_id",
	"PUT /estudante/servicos-extras/minhas-inscricoes/:id/cancelar",
}

// Comunicação: ativo enquanto houver cota de SMS (Parte 23).
var rotasComunicacao = []string{
	"GET /comunicacao/mensagens",
	"POST /comunicacao/mensagens",
	"POST /academia/comunicacao/sms/previa",
	"POST /academia/comunicacao/sms/envios",
	"GET /academia/comunicacao/sms/agendamentos",
	"POST /academia/comunicacao/sms/agendamentos",
	"PUT /academia/comunicacao/sms/agendamentos/:id",
	"DELETE /academia/comunicacao/sms/agendamentos/:id",
	"GET /academia/comunicacao/sms/regras",
	"POST /academia/comunicacao/sms/regras",
	"PUT /academia/comunicacao/sms/regras/:id",
	"PUT /academia/comunicacao/sms/regras/:id/estado",
	"DELETE /academia/comunicacao/sms/regras/:id",
	"GET /academia/comunicacao/sms/regras/:id/execucoes",
	"GET /academia/notificacoes/configuracao",
	"PUT /academia/notificacoes/configuracao",
}

// Isentas: autenticação, conta, "Minha assinatura / Módulos", pagamento de módulos, webhooks,
// consulta de pagamento, rotas de admin (/admin, /dominis) e rotas do sistema.
var rotasIsentas = []string{
	// Facturação (Parte 12): o recibo de cada pagamento é de quem pagou (estudante,
	// encarregado, academia ou FPP), não depende do módulo da academia; e a
	// facturação do Spuri (FPP) não depende de módulo nenhum.
	"GET /facturacao/recibos",
	"GET /facturacao/recibos/cobranca/:cobranca_id",
	"GET /facturacao/recibos/cobranca/:cobranca_id/pdf",
	"DELETE /admin/facturacao/credenciais",
	"GET /admin/facturacao/configuracao",
	"GET /admin/facturacao/documentos",
	"GET /admin/facturacao/documentos/:id",
	"GET /admin/facturacao/documentos/:id/pdf",
	"POST /admin/facturacao/documentos/:id/emitir",
	"POST /admin/facturacao/documentos/:id/notas-credito",
	"POST /admin/facturacao/facturas",
	"PUT /admin/facturacao/configuracao",
	"PUT /admin/facturacao/credenciais",
	"GET /admin/modulos/precos",
	"GET /admin/modulos/precos/:chave/versoes",
	"POST /admin/modulos/precos/alteracoes",
	"POST /admin/modulos/precos/alteracoes/:id/confirmar",
	"GET /admin/modulos/pagamentos-manuais/pedidos",
	"POST /admin/modulos/pagamentos-manuais/solicitacoes",
	"POST /admin/modulos/pagamentos-manuais/solicitacoes/:id/confirmar",
	"GET /admin/academias/:codigo/modulos",
	"GET /modulos/ativos",
	"GET /academia/modulos",
	"GET /academia/modulos/cotacao",
	"GET /academia/modulos/excedente/cotacao",
	"POST /academia/modulos/demonstracao",
	"GET /academia/comunicacao/cota",
	"GET /admin/comunicacao/cota-spuri",
	"GET /admin/comunicacao/sms/regras",
	"POST /admin/comunicacao/sms/regras",
	"PUT /admin/comunicacao/sms/regras/:id",
	"PUT /admin/comunicacao/sms/regras/:id/estado",
	"DELETE /admin/comunicacao/sms/regras/:id",
	"GET /admin/comunicacao/sms/regras/:id/execucoes",
	"GET /academia/modulos/pagamento",
	"POST /academia/modulos/contratacoes",
	"POST /academia/modulos/excedente",
	"GET /academia/modulos/pedidos",
	"GET /academia/modulos/pedidos/:id",
	"POST /academia/modulos/pedidos/:id/cancelar",
	"DELETE /academia/secretarios/:id",
	"DELETE /admin/sistema/configuracoes/:chave",
	"DELETE /dominis/academia/:codigo",
	"DELETE /dominis/admin/:id",
	"DELETE /estudante/conta",
	"DELETE /jobs/:id/sse",
	"GET /academia/documentos",
	"GET /academia/permissoes",
	"GET /academia/secretarios",
	"GET /academia/secretarios/:id",
	"GET /academia/solicitacoes-nif",
	"GET /academias",
	"GET /admin/academias/anos-letivos/finalizacoes",
	"GET /admin/comunicacao/provedor-padrao",
	"GET /admin/sistema/anos-letivos/configuracoes",
	"GET /admin/sistema/anos-letivos/finalizacao-limites",
	"GET /admin/sistema/configuracoes",
	"GET /comunicacao/remetentes",
	"GET /consultar-academia/:codigo",
	"GET /dois-fatores",
	"GET /dominis/admin-lista",
	"GET /dominis/auditoria/delecoes",
	"GET /dominis/consultar-admin/:email",
	"GET /dominis/metrics",
	"GET /dominis/solicitacoes-nif-academia",
	"GET /dominis/avaliacao-final/guias",
	"GET /dominis/solicitacoes-cadastro-academia",
	"PUT /dominis/solicitacoes-cadastro-academia/:id/aprovar",
	"PUT /dominis/solicitacoes-cadastro-academia/:id/reprovar",
	"GET /dominis/avaliacao-final/guias/:codigo_academia/download",
	"GET /dominis/avaliacao-final/sem-mecanismo",
	"GET /dominis/storage/quota",
	"GET /encarregado/educandos",
	"GET /health",
	"GET /jobs",
	"GET /jobs/:id",
	"GET /jobs/stream",
	"GET /meu-perfil",
	"POST /academia/cadastro",
	"POST /academia/secretarios",
	"POST /academia/solicitacoes-nif",
	"POST /admin/definir-ano-letivo-geral",
	"POST /bootstrap",
	"POST /comunicacao/remetentes",
	"POST /dois-fatores/ativacao/confirmar",
	"POST /dois-fatores/ativacao/solicitar",
	"POST /dois-fatores/desativacao/confirmar",
	"POST /dois-fatores/desativacao/solicitar",
	"POST /dominis/academia/cadastro",
	"POST /dominis/academia/register/async",
	"POST /dominis/academias/:codigo/credenciais/reenviar",
	"POST /dominis/administradores/:id/credenciais/reenviar",
	"POST /dominis/projections/rebuild/:name",
	"POST /dominis/projections/rebuild/:name/async",
	"POST /dominis/register",
	"POST /dominis/storage/migrar-local-para-mega",
	"POST /ativar-conta",
	"POST /email/recuperar-senha/:token",
	"POST /email/recuperar-senha/solicitar",
	"POST /email/verificar-email/:token",
	"POST /email/verificar-email/solicitar",
	"POST /integracoes/ziett/mensagens/teste",
	"POST /jobs/:id/retry-failed",
	"POST /login",
	"POST /login/dois-fatores/reenviar",
	"POST /login/dois-fatores/verificar",
	"POST /logout",
	// Tarefa 152: reenvio de credenciais de secretário e professor. O SMS de credenciais
	// é do sistema (na demonstração vai por e-mail): não depende de módulo.
	"POST /professores/:id/credenciais/reenviar",
	"POST /secretarios/:id/credenciais/reenviar",
	"POST /webhooks/appypay/gpo",
	"POST /webhooks/appypay/ref",
	"POST /webhooks/paypay/notificacoes",
	"PUT /academia/dados",
	"PUT /academia/dados/async",
	"PUT /academia/nivel-escolar",
	"PUT /academia/secretarios/:id",
	"PUT /academia/secretarios/:id/ativar",
	"PUT /academia/secretarios/:id/desativar",
	"PUT /admin/comunicacao/provedor-padrao",
	"PUT /admin/sistema/anos-letivos/configuracoes/:type",
	"PUT /admin/sistema/configuracoes/:chave",
	"PUT /alterar-senha",
	"PUT /dominis/academia/:codigo/ativar",
	"PUT /dominis/academia/:codigo/desativar",
	"PUT /dominis/academia/ativar/async",
	"PUT /dominis/academia/desativar/async",
	"PUT /dominis/admin/:id/ativar",
	"PUT /dominis/admin/:id/dados",
	"PUT /dominis/admin/:id/desativar",
	"PUT /dominis/admin/:id/role",
	"PUT /dominis/admin/ativar/async",
	"PUT /dominis/admin/desativar/async",
	"PUT /dominis/solicitacoes-nif-academia/:codigo/aprovar",
	"PUT /dominis/solicitacoes-nif-academia/:codigo/reprovar",
	"PUT /encarregado/educandos/:codigo/relacao",
	"GET /encarregado/documento-identificacao",
	"PUT /encarregado/documento-identificacao",
	"GET /dominis/encarregados",
	"GET /dominis/encarregados/:codigo",
	"GET /dominis/encarregados/:codigo/documento",
	"PUT /me/email",
	"PUT /me/telefone",
	"POST /me/contato/confirmar",
	"GET /me/telefone/verificacao",
	"POST /me/telefone/verificacao/solicitar",
	"POST /me/telefone/verificacao/confirmar",
	"POST /telefone/recuperar-senha/solicitar",
	"POST /telefone/recuperar-senha/confirmar",
}

// rotasPostConsulta são rotas POST que só consultam (uma busca): passam como consulta.
var rotasPostConsulta = []string{}

// recursosDasRotas liga a rota ao recurso que um plano pode excluir. O envio de
// credenciais de estudantes e encarregados emite SMS por conta do Spuri; a
// demonstração o deixa de fora (o cadastro em si é permitido e as credenciais
// ficam pendentes: Tarefa 148).
var recursosDasRotas = map[string]string{
	"POST /estudantes/:codigo/credenciais/reenviar": RecursoEnvioCredenciais,
	"POST /encarregados/:id/credenciais/reenviar":   RecursoEnvioCredenciais,
	"POST /academia/credenciais-pendentes/enviar":   RecursoEnvioCredenciais,
}

var tabelaRotas = construirTabela()

func construirTabela() map[string]Regra {
	t := map[string]Regra{}
	add := func(rotas []string, modulo string, isenta bool) {
		for _, r := range rotas {
			if _, dup := t[r]; dup {
				panic(fmt.Sprintf("modulos: rota declarada duas vezes: %s", r))
			}
			metodo := r
			for i := 0; i < len(r); i++ {
				if r[i] == ' ' {
					metodo = r[:i]
					break
				}
			}
			t[r] = Regra{Modulo: modulo, Isenta: isenta, Recurso: recursosDasRotas[r], Consulta: metodo == http.MethodGet || metodo == http.MethodHead}
		}
	}
	add(rotasGestaoAcademica, GestaoAcademica, false)
	add(rotasFinancas, Financas, false)
	add(rotasFacturacao, Facturacao, false)
	add(rotasServicos, Servicos, false)
	add(rotasComunicacao, Comunicacao, false)
	add(rotasIsentas, "", true)
	for _, r := range rotasPostConsulta {
		g, ok := t[r]
		if !ok {
			panic(fmt.Sprintf("modulos: rota POST de consulta não declarada: %s", r))
		}
		g.Consulta = true
		t[r] = g
	}
	for r := range recursosDasRotas {
		if g, ok := t[r]; !ok || g.Isenta {
			panic(fmt.Sprintf("modulos: recurso declarado para rota inexistente ou isenta: %s", r))
		}
	}
	return t
}

// consultasLivresComModuloOculto são consultas de módulo que continuam abertas quando a academia
// nunca usou o módulo: o front as chama em toda sessão, antes de qualquer contratação (o guia de
// configuração inicial). Qualquer outra consulta de módulo "oculto" é recusada (Parte 14).
var consultasLivresComModuloOculto = map[string]bool{
	"GET /academia/configuracao-status": true,
}

// ConsultaLivreComModuloOculto diz se a consulta passa mesmo com o módulo nunca usado.
func ConsultaLivreComModuloOculto(metodo, caminho string) bool {
	return consultasLivresComModuloOculto[metodo+" "+caminho]
}

// RegraDaRota devolve a declaração da rota ("MÉTODO /caminho-registrado").
func RegraDaRota(metodo, caminho string) (Regra, bool) {
	r, ok := tabelaRotas[metodo+" "+caminho]
	return r, ok
}

// RotasDeclaradas lista as chaves declaradas, em ordem (para o teste de cobertura).
func RotasDeclaradas() []string {
	out := make([]string, 0, len(tabelaRotas))
	for k := range tabelaRotas {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

# Tarefa 143 — (feito) Parte 11 — Pagamento manual: estudante → academia e academia → Spuri (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `a66107c` (Tarefa 142)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** **este back-end vai primeiro**, e o front-end (Tarefa 47 do `rastreio-frontend`) logo a seguir. **A API passa de 6.1.0 para 7.0.0 (MAJOR):** o `motivo` passa a ser obrigatório e o campo `observacao` deixa de existir em `POST /financeiro/cobrancas/:id/pago-externamente` e `POST /financeiro/mensalidades/obrigacoes/pago-externamente`. O front-end atual (Tarefa 46), que chama essas rotas sem `motivo`, **recebe 400 ao marcar como pago** até a Tarefa 47 entrar. Por isso as duas vão juntas, back-end primeiro. A migration 152 corre sozinha no arranque.

---

## Contexto

Plano de Atualizações 1, **Parte 11 — Pagamento manual**. Já existia o pagamento externo da academia (mensalidades e cobranças do estudante): sem motivo obrigatório, sem forma nem data do pagamento, sem cobrir o lançamento de serviço extra e sem nada do lado do Spuri. A tarefa **generaliza** o mecanismo: toda cobrança pode ser marcada como paga fora do sistema, nas duas direções, pelo **mesmo gancho idempotente** de um pagamento confirmado pelo provedor.

## Decisões de design

- **Núcleo único.** `marcarCobrancaPagaManualmente` (finance) serve às cobranças de estudante e às do Spuri: confere o valor, consulta o provedor ao vivo (se ele já confirma, reconcilia e recusa a marcação), fecha a cobrança no provedor quando ele sabe fechar e grava um só evento. Repetir devolve `ja_registrado`.
- **Dados da marcação** (`DadosPagamentoManual`, usados nas cinco rotas): `motivo` obrigatório (até 300 caracteres), `forma_pagamento`, `referencia_externa`, `data_pagamento` (não futura, fuso de Luanda, até 366 dias atrás) e `valor` (só conferência). O valor cobrado nunca vem do cliente; pagamento parcial não existe.
- **Auditoria:** o payload da cobrança guarda quem marcou, o motivo, a forma, a data, `origem_pagamento: "manual"` e o **ator real** (o secretário age como a academia; o seu id e tipo ficam em `pagamento_manual_ator_*`).
- **Duplicidade.** Se o provedor sabe fechar (PayPay), a cobrança é fechada antes de marcar (falha do fecho = nada é marcado, 503). Se não sabe (AppyPay), fica `referencia_pode_ser_paga`; se o provedor confirmar depois (webhook ou consulta), a cobrança continua paga **uma só vez** e fica `pago_em_duplicidade` (aviso para o FPP; nada é abatido).
- **Cobrança do Spuri.** Só o FPP, em dois passos: pedir (valida e envia o código, finalidade nova `pagamento_manual`, para o e-mail verificado do próprio FPP) e confirmar (verifica o código e executa). A solicitação é **CRUD** (`modulos_pagamentos_manuais`, regra 17) com auditoria na mesma transação.
- **Atribuição manual.** A cobrança **só nasce na confirmação**, já paga e sem provedor, para nunca sobrar cobrança pendente sem dono (interpretação adotada: o plano diz "cria a cobrança e depois marca"; o resultado é o mesmo). O id do pedido é reservado na solicitação e o id da cobrança é derivado dela, por isso repetir ou retomar nunca duplica pedido, cobrança nem período.
- **Mesmo gancho, origem `manual`.** O pagamento do pedido ativa o módulo (ou soma o excedente) pelo mesmo `AplicarPagamento`; só muda a origem do período (`manual`) e o autor (o administrador).
- **Interpretações adotadas (pontos a confirmar no fim):** `data_inicio` só vale sem período pago em curso (a renovação soma ao fim atual), nunca é futura, vai até 30 dias atrás e tem de deixar o período ainda em vigor; a cobrança **expirada ou falhada** do Spuri pode ser marcada (a academia pode ter pago por fora depois de expirar), a **cancelada** nunca; academia **inativa** não recebe atribuição; um pedido **em aberto** do módulo bloqueia a atribuição (marque essa cobrança em vez disso).

## O que foi atualizado e onde

**20 arquivos alterados + 8 novos.**

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/finance/pagamento_manual.go` (**novo**) | `DadosPagamentoManual.Normalizar` (77), `ConferirValor` (112), `marcarPagamentoManual` (125), `sinalizarPagamentoPosManual` (156) | Dados e validação da marcação, gravação da auditoria no payload e sinalização de "pago em duplicidade" |
| `internal/finance/pagamento_externo.go` | `PagamentoExternoInput` (32), `cobrancaPodeSerMarcada` (128), `marcarCobrancaPagaManualmente` (150), `RegistrarPagamentoExternoCobranca` (202), `RegistrarPagamentoExternoMensalidades` (239), `RegistrarPagamentoExternoServicoExtra` (414, **novo**) | O input de cobrança vira `DadosPagamentoManual`; `observacao` sai; núcleo único de marcação; conferência do valor; fecho no provedor; serviço extra sem cobrança |
| `internal/finance/servico.go` | `consultCharge` (1031), webhook (1278) | Cobrança marcada à mão e depois paga no provedor: sinaliza duplicidade (webhook e consulta), sem rebaixar nem reaplicar |
| `internal/finance/cobranca_modulo.go` | `CobrancaModuloEstado` (64), `ConsultarCobrancaDeModulo` (216), `MarcarCobrancaDeModuloPagaManualmente` (294), `CobrancaManualModuloInput`/`RegistrarCobrancaManualDeModulo` (321, 334) | Estado ganha `PagamentoManual`, `MarcadoPor`, `PagoEmDuplicidade`; marcação da cobrança do Spuri; criação idempotente da cobrança já paga da atribuição |
| `internal/modulos/pagamento_manual.go` (**novo**) | `PrepararMarcacaoDeCobranca` (123), `PrepararAtribuicao` (152), `validarInicioManual` (232), `RegistrarSolicitacaoManual` (261), `ConfirmarPagamentoManual` (329), `executarMarcacao` (413), `executarAtribuicao` (441), `ListarPedidosParaFPP` (499) | Serviço do pagamento manual do Spuri: validação e prévia, solicitação com auditoria, confirmação idempotente, lista do FPP |
| `internal/modulos/pedidos.go` | interface `Financeiro` (82), `Pedido.InicioManual` (109), `efeitoDoPedido` (748), `autorDoPagamento` (801) | Interface com as duas funções novas; pedido guarda `inicio_manual`; o gancho ativa com origem `manual` e o administrador como autor quando a cobrança foi marcada à mão |
| `internal/modulos/servico.go` | `EntradaAtivacao.Inicio` (446), `Ativar` (552) | Início combinado só na origem `manual`, sem período pago em curso e nunca futuro |
| `internal/handlers/assinaturas/pagamento_manual_handlers.go` (**novo**) | `ListarPedidosPagamentoManual` (59), `SolicitarPagamentoManual` (79), `ConfirmarPagamentoManual` (153) | Rotas do FPP, com o código por e-mail; erros mapeados (`pedido_nao_marcavel`, `pedido_aberto_do_modulo`, `periodo_pago_em_curso`, `pagamento_existente`, `pagamento_indisponivel`) |
| `internal/handlers/financeiro_pagamento_externo_handlers.go` | `executarEfeitosPagamentoConfirmado` (21), `atorRealDaRequisicao` (31), ators (64, 103) | Os efeitos passam pelo gancho único `aplicarEfeitosPagamento`; o ator real vai para a auditoria |
| `internal/handlers/servicosextras/servico_extra_solicitacao_handlers.go` | `RegistrarPagamentoExternoServicoExtra` (601, **novo**) | Marca a mensalidade de serviço extra sem cobrança; o preço vem do serviço |
| `internal/handlers/apoio/financeiro.go` | `FinanceError` (39) | `ErrCobrancaNaoMarcavel` → 409 |
| `cmd/server/main.go` | linhas 524 e 849 a 851 | Quatro rotas novas (uma da academia, três do FPP com `RequireFPP`) |
| `internal/modulos/rotas.go` | linhas 211 e 274 a 276 | A rota da academia no módulo Finanças; as do FPP isentas de módulo |
| `internal/permissoes/rotas.go` | linha 211 | A rota nova no mesmo grupo das outras de pagamento externo (academia e secretário) |
| `internal/db/politica_eventsourcing.go` | linha 277 | `modulos_pagamentos_manuais` declarada como CRUD |
| `internal/services/dois_fatores_service.go`, `internal/services/email_dois_fatores.go` | linhas 51 e 166; 60 e 76 | Finalidade nova `pagamento_manual` e o texto do e-mail |
| `migrations/152_modulos_pagamentos_manuais.sql` (**novo**) | — | Tabela das solicitações; `modulos_pedidos` aceita o método `MANUAL` e ganha `inicio_manual`; `dois_fatores_desafios` aceita a finalidade nova |
| `internal/finance/pagamento_externo_integration_test.go`, `internal/handlers/financeiro_pagamento_externo_integration_test.go` | chamadas de pagamento externo | Passam a enviar o `motivo` (único ajuste: os testes antigos mantêm o resto) |
| `internal/finance/pagamento_manual_integration_test.go`, `internal/modulos/pagamento_manual_integration_test.go`, `cmd/server/modulos_pagamento_manual_test.go` (**novos**) | 4 + 7 + 1 testes | Validação dos dados, auditoria, duplicidade, serviço extra, marcação e atribuição, início combinado, bloqueios, expiração, retomada e o fluxo HTTP com código por e-mail |
| `Documentação da API.md`, `Dockerfile` | cabeçalho, linha 117 da tabela de versões, seção 19 (Pagamento fora da plataforma) e **29.11** (nova); `LABEL version` | Versão **7.0.0** e o contrato das rotas |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | Parte 11, tabela, ordem de execução, referências, Registro | Parte 11 ✅; **Fase 6 removida** (stub com a tabela antiga→nova); dependências e referências ajustadas |
| `docs/Planos de Atualização/Plano de Atualizações 2.md` | título, Visão geral, Partes 2 a 9 (**novas, vindas da Fase 6**), Registro | Passa a reunir Comunidade e Gestão acadêmica |
| `docs/Tarefas feitas/143 - …md` (**novo**) | — | Este documento |

**Contrato resumido**
- `POST /financeiro/cobrancas/:id/pago-externamente`, `POST /financeiro/mensalidades/obrigacoes/pago-externamente` e `POST /financeiro/servicos-extras/obrigacao/pago-externamente` (academia e secretário): corpo com `motivo` (obrigatório) e opcionais `forma_pagamento`, `referencia_externa`, `data_pagamento`, `valor`. Erros: 400 dados inválidos, 403, 404, 409 (já paga, anulada ou com cobrança em aberto), 503.
- `GET /admin/modulos/pagamentos-manuais/pedidos`, `POST /admin/modulos/pagamentos-manuais/solicitacoes` e `POST …/solicitacoes/:id/confirmar` (só FPP). Detalhes na seção 29.11.

## Validação realizada

**Ambiente:** Go 1.24.13 e PostgreSQL 16.16 (instalados por conda no sandbox; o CI usa Go 1.24.12). Como o proxy oficial de módulos Go e `golang.org` estão bloqueados no sandbox, as dependências vieram de espelhos do GitHub por um `go.mod` alternativo **fora do repositório** (o `go.mod` e o `go.sum` do projeto não foram tocados). Variáveis como no CI: `JWT_SECRET`, `RUN_POSTGRES_INTEGRATION=1`, mais `SPURI_RUN_DB_INTEGRITY_TESTS=1` para os testes de `cmd/server`.

- **Baseline (`main` @ `a66107c`, sem a mudança):** `cmd/server` passa **duas vezes seguidas** numa base nova (`ok` nas duas). Resultado da suíte completa sem a mudança, seguida de `cmd/server` outra vez na mesma base: ver "Falha antiga" abaixo.
- **Com a mudança, num clone novo de `main` com a pasta por cima, base de dados nova:** `gofmt -l .` **vazio**; `go build ./...` limpo; `go vet ./...` limpo; `go test -p 1 ./...` → **30 pacotes `ok`, nenhuma falha**.
- **Depois de acrescentar o teste de retomada (último teste escrito):** `internal/modulos`, `internal/finance`, `internal/handlers`, `internal/permissoes` e `internal/db` voltaram a passar; `cmd/server` passou **duas vezes seguidas** em base nova (`ok` e `ok`).
- **Testes novos (12) e ajustados:** 22 testes de pagamento manual e de pagamento externo passam, incluindo o HTTP de ponta a ponta (gerente e academia recebem 403 nas três rotas do FPP; 8 pedidos inválidos sem enviar código; código errado não ativa; outro administrador recebe 404; código certo ativa com `origem` `manual`; repetir devolve `ja_confirmada` sem novo período; auditoria da solicitação e da confirmação; lista do FPP).
- **Ciclo reverter → falhar → restaurar** (cada regra desfeita no arquivo, o teste que a protege falhou, e o arquivo foi restaurado e conferido byte a byte):

| Regra desfeita | Teste que falhou |
| --- | --- |
| Motivo obrigatório (`Normalizar`) | `TestNormalizarPagamentoManual`, `TestIntegrationPagamentoManualGravaAuditoriaERecusaValorDiferente` |
| Valor igual ao cobrado (`ConferirValor`) | os mesmos dois |
| Sinalização de duplicidade na consulta (`consultCharge`) | `TestIntegrationPagamentoManualDepoisPagoNoProvedorFicaEmDuplicidade` |
| Origem `manual` e autor administrador (`efeitoDoPedido`) | `TestPagamentoManualMarcaCobrancaDoPedidoEAtivaComOrigemManualUmaSoVez` |
| Bloqueio por pedido em aberto (`PrepararAtribuicao`) | `TestAtribuicaoManualComDataDeInicioEBloqueios` |
| Pedido criado uma só vez na retomada (`ON CONFLICT DO NOTHING`) | `TestAtribuicaoManualRetomadaAposInterrupcaoNaoDuplica` |

- **Não validado:** o envio real do e-mail do código (nos testes o envio é substituído por uma captura, como nos testes do código de alteração de preço) e a chamada real aos provedores PayPay e AppyPay (simulados no transporte HTTP, como nas Partes 6 e 10).

## Falha antiga que não é desta tarefa

Os testes de `cmd/server` (faltas e notas: `TestFaltasPeriodo02` a `13`, `TestHTTPIntegrationCorrigirNotaEFalta`, `TestIntegrationRebuildNotasEFaltasMantemRegistrosCorrigidos`, 14 no total) **falham se forem corridos uma segunda vez numa base que já recebeu a suíte completa**. Isto já acontece em `main` @ `a66107c`, **sem a mudança desta tarefa**: reproduzido com a suíte completa seguida de `go test ./cmd/server/` na mesma base (as mesmas 14 falham). Em base nova, `cmd/server` passa duas vezes seguidas, com e sem a mudança. Não é desta tarefa e não foi corrigido aqui: use uma base descartável nova para cada execução da suíte completa.

## Como aplicar

1. **Confirme que a base não mudou:** `git diff --stat a66107c HEAD -- cmd/server/main.go internal/finance internal/modulos internal/handlers internal/permissoes internal/db/politica_eventsourcing.go internal/services Dockerfile "Documentação da API.md" "docs/Planos de Atualização"`. Vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base: não substitua e avise. (Não consegui conferir `origin/main` no fim da sessão: o `git fetch` pediu credenciais; a base é o commit clonado no início.)
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos. Nenhum arquivo é apagado, movido ou renomeado.
3. **Verifique** (abaixo) e faça o commit com o bloco git da entrega.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 DATABASE_URL=postgres://… go test ./...
```

`gofmt` sem saída; `build` e `vet` limpos; todos os pacotes `ok`. Os testes `TestIntegration…` só correm de verdade com PostgreSQL de teste descartável; os de `cmd/server` também pedem `SPURI_RUN_DB_INTEGRITY_TESTS=1`.

## Fora de escopo

- **Pacotes de SMS** (Parte 23) e **recibo** (Parte 12): usam a mesma rota e o mesmo gancho quando essas partes existirem.
- **Cortesia** (módulo sem cobrança) e **desfazer** uma marcação: não existem; a marcação é definitiva (regra 7). Devolução automática do "pago em duplicidade" também fica fora.
- **Pagamento parcial.**
- **Excedente atribuído à mão** sem pedido prévio da academia (só se marca o pedido que ela gerou).
- Front-end: **Tarefa 47 do `rastreio-frontend`**.
- Fase 6 do plano: só foi **movida** de plano (documentação); nenhuma das suas partes foi implementada.

## Marcar como feito

Já feito: este documento nasce em `docs/Tarefas feitas/` com `**Estado:** feito`.

## Checklist

- [x] Base conferida (clone de `a66107c`; origem não consultável no fim)
- [x] Arquivos copiados (20 alterados, 8 novos); migration 152 sem conflito de número
- [x] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [x] `go test ./...` — todos `ok`
- [x] Estado **feito** e documento em `docs/Tarefas feitas/`

## Resultado

Pagamento manual implementado nas duas direções, pelo mesmo gancho de um pagamento por provedor: motivo obrigatório com forma, referência, data e ator real; lançamento de serviço extra sem cobrança; marcação da cobrança do Spuri e atribuição de módulo pelo FPP com código por e-mail; duplicidade e idempotência. API 7.0.0 (MAJOR). Desvios: a cobrança da atribuição nasce na confirmação (já paga), e pacotes de SMS e recibo ficam com as Partes 23 e 12.

# Tarefa 140 — Parte 8: validação do módulo financeiro (backend)

**Estado:** pendente
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `862f0ab`
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** deve ir para produção **antes** da Tarefa 44 do `rastreio-frontend`. A 44 funciona sem ela (os campos novos são opcionais; o aviso só não aparece), mas, com a 140 sozinha, o backend já substitui as referências antigas e o estudante ainda não vê o aviso para não pagar por elas. Recomendado: 140 e, logo a seguir, 44. A migration 149 corre no arranque; não há remoção nem renomeação de campo JSON, então o frontend atual não é afetado.

Plano: Parte 8, todos os itens (Garantias 1 a 5).

---

## Contexto

A Parte 8 pede provar com testes, e corrigir o que faltar, nas cinco garantias do módulo financeiro, para os dois provedores, estudante e encarregado, mensalidade e serviços. Em 2026-11-30 você decidiu três pontos que fazem parte desta entrega:

1. **Garantia 5, parte da AppyPay (a que o Plano pedia para confirmar):** implementar como o Plano descreve. A cobrança pendente de um provedor que não sabe fechar pedidos deixa de bloquear a cobrança nova; se a referência antiga for paga depois, o pagamento é aplicado à dívida.
2. **Aviso ao estudante:** ao gerar a referência nova, o estudante tem de ser avisado para não pagar pela antiga (campos novos na resposta da geração; a tela está na Tarefa 44 do `rastreio-frontend`).
3. **Regra válida para todos os provedores:** "cobrança pendente" e "pagamento em andamento" valem para qualquer provedor, não só para a AppyPay e o PayPay de hoje.

O Plano mandava que as falhas 1 e 2 (identificadas por leitura) fossem **reproduzidas antes da correção**. Foi feito, e a auditoria achou **mais dois defeitos reais** que a leitura não tinha apontado:

| Defeito | Como foi reproduzido |
| --- | --- |
| Falha 2: nenhuma validação de valor tinha teto | `ConfigureMensalidade` com `valor` 1e12 foi recusada pelo banco **depois** de o evento já estar no ledger (1 evento gravado). Esse evento permanece no ledger e quebrou o rebuild das projeções do banco de teste (`numeric field overflow`). O valor infinito também passava a validação |
| Garantia 3: nada no banco impedia duas cobranças abertas para a mesma dívida | 12 pedidos simultâneos de pagamento do mesmo mês geraram **10 cobranças** e 10 respostas de sucesso |
| Garantia 1: pago não era definitivo na cobrança | Depois de paga, uma consulta em que o provedor voltava a dizer "pendente" fez a **cobrança** regredir para `aguardando_pagamento` (a mensalidade continuava paga). Teste falhou com "a cobrança paga ficou aguardando_pagamento", nos dois provedores |

A falha 1 do Plano já estava resolvida pela Parte 7 (o agregado antigo saiu). A falha 3 era `amountsEqual` sem uso em produção.

## Relatório: o que já cumpria e o que foi corrigido

| Regra | Já cumpria | Corrigido / provado agora |
| --- | --- | --- |
| **G1** Só o provedor confirma; webhook sozinho não quita | Sim (conferência ao vivo, Tarefa 79) | Provado (AppyPay): webhook Success com o provedor ainda em Pending não quita |
| **G1** Callback repetido não duplica | Sim (`financeiro_webhooks_recebidos`) | Provado: mesmo evento repetido ignorado; consultas repetidas geram 1 evento "paga" (os dois provedores) |
| **G1** Valor confirmado = valor cobrado | Sim no PayPay (Parte 6) | `amountsEqual` passa a ser a única comparação (`divergencia_valor.go`). **Limitação:** a AppyPay não devolve o valor na consulta, então só o PayPay é verificado, como já era |
| **G1** "Pago" aparece para academia, estudante e encarregado e não volta a pendente | Parcial | **Corrigido:** a cobrança paga já não regride. Provado: a academia vê `Success` e o estudante vê o mês pago. O encarregado paga com a identidade efetiva do educando (Parte 4), então vê a mesma consulta; um teste no router real prova que ele chega à rota de pagamento do educando (ver abaixo) |
| **G1** Pagamento sem dívida correspondente fica "não identificado" | Sim (por desenho) | Provado: webhook de cobrança desconhecida é aceito, fica registado no ledger (`WebhookProvedorRecebido`) e nenhuma dívida é paga |
| **G2** Preço só no servidor | Sim | Provado: `MensalidadePagamentoInput` não tem campo monetário (teste por reflexão) |
| **G2** Preço congelado na cobrança | Sim | Provado nos dois provedores: depois de a configuração passar de 1500 para 2000, a cobrança continua em 1500 e quita o mês |
| **G2** Um teste por combinação | Parcial | Fundamental, médio com curso e superior com curso (valor por nível/ano/curso, ignorando o de outro ano). Serviços: o preço geral/da rota/da atividade vem do handler (já coberto na Tarefa 137); o pagamento de serviço é provado em troca de provedor, pagamento tardio e meses removidos |
| **G3** Já pago / já pendente antes de criar cobrança | Sim | Provado: pagar mês já pago é recusado (mensalidade e serviço, dois provedores) |
| **G3** Restrição única no banco; criações simultâneas geram uma cobrança | **Não** | **Corrigido** (migration 149). Duplo clique, dois aparelhos e estudante + encarregado passam pelo mesmo serviço e pela mesma reserva (o encarregado entra pela identidade efetiva do educando) |
| **G4** Dinheiro com tipo e validação certos | Parcial | **Corrigido:** validador único; falhas 2 e 3 |
| **G5** Cobrança pendente × pagamento em andamento | Parcial (regra espalhada) | **Implementado**, ver decisões |

## Decisões de design

- **Validador único** (`utils.ValidarValorMonetario`): finito, maior que zero, no máximo 2 casas, no máximo `999999999999.99`. As casas são contadas pela representação decimal mais curta do número (a que o JSON leu), porque `v*100` com tolerância erra perto do teto. Erro tipado (`ErroValorMonetario`) com código; entrada inválida é recusada, nunca arredondada. `float64` e `roundAmount` continuam (Tarefa 26).
- **Reserva de dívida** em vez de advisory lock: o banco é Neon com pooler, onde lock de sessão não é confiável. A chave primária é a dívida (`m|academia|estudante|ano_letivo|mes` ou `s|inscricao|tipo|ano|mes`). A reserva se refaz sozinha quando a cobrança que a segurava está cancelada, falhada ou expirada, ou nunca chegou a existir e a reserva tem mais de 5 minutos. Cobrança paga mantém a reserva. Tabela operacional (não é projeção; não entra no rebuild).
- **`pagamentoEmAndamento` é a única regra** de "há pagamento em andamento?": sinal local de pagamento ou `Success` ao vivo no provedor que emitiu a cobrança; falha de comunicação com o provedor bloqueia. Quando descobre o pagamento, reconcilia os efeitos antes de recusar. Usada por cancelar, anular, reativar, meses removidos e troca de provedor.
- **Troca de provedor:** substitui a cobrança pendente do outro provedor, qualquer que seja o provedor (fecha no provedor quando ele sabe; cancela sempre no Spuri), marcando `substituida` e `referencia_pode_ser_paga`. Se o fecho no provedor for recusado, a cobrança nova **não** é criada. Cobrança do provedor ativo continua a bloquear a nova.
- **Pagamento tardio da substituída:** vira `Success`, os efeitos correm, e as outras cobranças abertas da mesma dívida são canceladas e marcadas também como substituídas (assim um pagamento posterior delas cai na detecção de duplicidade da Parte 6, em vez de virar conflito sem dono; vale para qualquer provedor). Continuam a gerar conflito: valor diferente, dívida anulada, cancelamento por outro motivo.
- **Reconciliação:** a substituída com referência ainda pagável fica no registro, e o snapshot das suas credenciais não é descartado enquanto ela existir.
- **Versão da API 5.1.0 (MINOR).** A regra de versionamento diz MAJOR para "regra que passa a negar o que antes era permitido". Foi tratado como MINOR porque o que passa a ser negado nunca funcionou (valor acima do teto já falhava no banco, depois de gravar no ledger; pedidos simultâneos geravam várias cobranças), enquanto o que muda para mais permissivo é a cobrança nova depois de uma troca com a AppyPay. **Decisão sua, se preferir 6.0.0.**

## O que foi atualizado e onde

**16 arquivos alterados + 11 novos** (os arquivos de documentação incluídos).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/utils/dinheiro.go` (**novo**) | `MaxValorMonetario` (22), `ValidarValorMonetario` (52), `CasasDecimais` (69) | Validador único de valor monetário |
| `internal/utils/dinheiro_test.go` (**novo**) | — | Aceitos/recusados (15,999, teto, NaN, infinito, zero, negativo) e contagem de casas perto do teto |
| `internal/cadastros/servicos.go` | `MaxValorServico` (37), `ValidarValorServico` (182) | Passa a delegar ao validador único; mantém a dica do modo gratuito; sai a checagem `v*100` |
| `internal/finance/mensalidade.go` | validação do `valor` (492); `IniciarPagamentoMensalidades` (354, 383, 411) | `valor` usa o validador (teto e infinito); a troca de provedor devolve as cobranças substituídas, que vão na resposta |
| `internal/finance/servico.go` | `validateCharge` (1486, 1544) e `validateQRCode` (1554) | `amount` e `minAmount` usam o validador; saem `validAmount` e a checagem local |
| `internal/finance/servico.go` | `ChargeResult` (138) | Campos novos opcionais `cobrancas_substituidas` e `aviso_substituicao` |
| `internal/finance/servico.go` | `CreateCharge` (323) e `CreateGPOQRCode` (425) | Tomam a reserva de dívida antes de gravar a cobrança; liberam em caso de erro |
| `internal/finance/servico.go` | `cancelarCobranca` (508), `cancelarCobrancaComMarcas` (515) | Cancelar passa pela regra única; novas marcas de substituição no payload |
| `internal/finance/servico.go` | `aplicarConsulta` (1029; guarda em 1043; tardio em 1092) | Pago é definitivo (corrige a regressão); pagamento tardio da substituída é aplicado à dívida |
| `internal/finance/servico.go` | `AcceptWebhook` (1303) | O mesmo tratamento do pagamento tardio no webhook |
| `internal/finance/divergencia_valor.go` | linhas 32 e 83 | Usa `amountsEqual`; sai a tolerância duplicada |
| `internal/finance/pagamento_andamento.go` (**novo**) | `ErrPagamentoEmAndamento` (25), `pagamentoEmAndamento` (41), `CobrancaSubstituida` (88), `avisoSubstituicao` (99) | A regra única, o erro novo (também satisfaz `ErrPagamentoExistente`), o tipo da cobrança substituída e o texto do aviso |
| `internal/finance/pagamento_tardio.go` (**novo**) | `pagamentoTardioAplicavel` (32), `dividaAnulada` (53), `concluirPagamentoTardio` (77) | Aplicação do pagamento tardio e cancelamento das outras cobranças da dívida |
| `internal/finance/divida_reserva.go` (**novo**) | `chavesDivida` (38), `reservarDividas` (64), `liberarDividas` (93) | Reserva de dívida |
| `internal/finance/troca_provedor.go` | `motivoSubstituicao` (29), `liberarCobrancasDeOutroProvedor` (37) | Substitui a cobrança pendente de qualquer provedor; recusa com `ErrPagamentoEmAndamento`; devolve as substituídas |
| `internal/finance/pagamento_externo.go` | `ErrPagamentoExistente` (29), `garantirCobrancasSemPagamento` (304) | Mensagem com "pagamento em andamento (aguardando confirmação)"; a garantia usa a regra única |
| `internal/finance/servico_extra.go` | linhas 53, 77, 276 e 297 | Troca de provedor e aviso também na taxa de inscrição e nas obrigações de serviço |
| `internal/finance/credenciais.go` | `pendentesDoSnapshot` (720) | A substituída com referência pagável conta como pendente (o snapshot das credenciais é mantido) |
| `internal/finance/reconciliacao_job.go` | `observarReconciliacao` (322), carregamento (377), `verificar` (605) | A substituída pagável continua no registro e é verificada |
| `internal/handlers/apoio/financeiro.go` | linhas 35-36 | `ErrPagamentoEmAndamento` responde `409` com a sua mensagem |
| `migrations/149_financeiro_dividas_reservas.sql` (**novo**) | — | Tabela `financeiro_dividas_reservas` (chave primária = a dívida) |
| `internal/finance/validacao_dinheiro_integration_test.go` (**novo**) | — | Valor inválido não grava no ledger; 19,99 e 0,10 aceitos |
| `internal/finance/divida_unica_integration_test.go` (**novo**) | — | 12 pedidos simultâneos × 6 rodadas geram 1 cobrança |
| `internal/finance/garantias_1_a_3_integration_test.go` (**novo**) | — | G1 (os dois provedores, webhook, desconhecido), G2 (congelado, por nível), G3 (dívida paga recusada) |
| `internal/finance/garantia5_troca_integration_test.go` (**novo**) | — | 12 testes: substituição nos dois sentidos com aviso, pagamento em andamento, tardio por consulta e por webhook (AppyPay e PayPay assinado), duplicidade, conflito mantido, regra única, serviço extra, PayPay→AppyPay e meses removidos |
| `cmd/server/encarregado_integration_test.go` | `TestEncarregado06…` (no fim do arquivo) | Teste novo no router real: o encarregado, na fase de ação, chega à rota `POST /financeiro/mensalidades/pagamento` em nome do educando (resposta de negócio 4xx do serviço financeiro, nunca da porta); sem `X-Educando` ou com educando alheio a porta barra. Liga `apoio.FinanceiroService` só durante o teste (o `main()` o liga; o `setupRouter()` não) |
| `internal/finance/provedor_paypay_integration_test.go` | `cenarioTroca` (393), duplicidade (541) | Removido `TestIntegrationTrocaAppyPayParaPayPayMantemACobrancaAbertaPorqueNaoSeFecha` (o comportamento mudou, ver os novos); a AppyPay do cenário passa a ser controlável; o teste de duplicidade apaga a reserva para simular dado anterior à migração |
| `internal/finance/mensalidade_integration_test.go` | `seedMensalidadeAcademia` (35) | Corrige um helper instável (o NIF tirado de um UUID podia ter menos de 10 dígitos e dar panic) |
| `Documentação da API.md` | topo, tabela de versões (5.1.0), 19.18, 19.31 e as regras de valor | Limites, campos novos, erro `409` novo e regras da troca de provedor, do pagamento tardio e da reserva |
| `Dockerfile` | `LABEL version` | 5.0.1 → 5.1.0 |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | Visão geral, Parte 8, Registro | Parte 8 Implementada, "Como ficou" e linha do Registro |
| `docs/Lista de Tarefas/140 - Parte 8 - validacao do modulo financeiro.md` (**novo**) | — | Este documento |

**Contrato (resumo).** `POST /financeiro/mensalidades/pagamento` (19.18) e os dois pagamentos de serviço extra devolvem, em `cobranca`, quando houve substituição: `cobrancas_substituidas` (lista com `id`, `provedor`, `metodo`, `merchant_transaction_id`, `fechada_no_provedor`, `referencia_pode_ser_paga`) e `aviso_substituicao` (texto para o estudante). Erros: `409` "há um pagamento em andamento para esta dívida; aguarde a confirmação antes de gerar outra referência"; `400` "esta dívida já possui cobrança em aberto" também para quem perde uma corrida; `400` para valor inválido ou acima do teto.

## Validação realizada

Ambiente: Go 1.24.13 (pacote Ubuntu `golang-1.24`) e PostgreSQL 16.15. O `proxy.golang.org` não é acessível no ambiente de validação; as dependências foram obtidas de espelhos do GitHub por um `-modfile` alternativo **fora do repositório** (o `go.mod` e o `go.sum` do repositório não foram tocados).

- **Todas as flags de integração ligadas.** O CI só liga `RUN_POSTGRES_INTEGRATION=1`; os testes de `cmd/server` e de outros pacotes só correm com `SPURI_RUN_DB_INTEGRITY_TESTS=1` e ficam **pulados** sem ela. Ambas as flags foram ligadas nas duas validações abaixo (`go test ./... -p 1 -v`), para nenhum teste ficar de fora.
- **Baseline de `main` @ `862f0ab`** (clone novo): `gofmt -l .` vazio; `go build ./...` e `go vet ./...` limpos; **banco novo: 1351 testes passam, 0 falham, 2 pulados, 29 pacotes `ok`**. 915 funções de teste.
- **Com a entrega** (clone novo de `main` com a pasta `rastreio-backend/` copiada por cima): `gofmt -l .` vazio; `go build` e `go vet` limpos; **banco novo: 1389 passam, 0 falham, 2 pulados, 29 pacotes `ok`**. 936 funções de teste: **22 novas, 1 removida** (o teste do comportamento antigo da AppyPay, substituído pelos de `garantia5_troca_integration_test.go`). Nenhuma falha nova.
- **Os 2 pulados** são os mesmos no baseline e na entrega, e são pulos deliberados do projeto (`TestHTTPIntegrationCorrigirNotaRecalculaAvaliacaoFinal` e `TestFaltasPeriodo15HistoricaSemPeriodoListavelECorrigivel`: "ver Tarefa 50", dependem de uma decisão de design sobre recálculo/histórico). Não são desta tarefa.
- **2.ª execução no mesmo banco** (a que o modelo manda fazer): ver a próxima secção. O resultado é **idêntico** no baseline e na entrega.
- **Reproduzido antes da correção** (o teste novo falhou no código antigo): falha 2 (`TestIntegrationMensalidadeRecusaValorInvalidoSemGravarNoLedger`: "valor recusado gravou 1 evento(s) no ledger"); Garantia 3 (`TestIntegrationCriacoesSimultaneasGeramUmaSoCobranca`: "12 pedidos simultâneos geraram 10 cobrança(s)"); Garantia 1 (`TestIntegrationG1ProvedorConfirmaUmaVezEPagoNaoVoltaAPendente`: "a cobrança paga ficou aguardando_pagamento", nos dois provedores).
- **Ciclo reverter → falhar → restaurar** (cada regra desfeita à mão, o teste caiu, a regra foi restaurada e o código compilou de novo):

| Regra desfeita | Teste que falhou |
| --- | --- |
| Pagamento tardio da substituída volta a ser só conflito | `TestIntegrationPagamentoTardioDaReferenciaSubstituidaQuitaADivida` e `TestIntegrationWebhookTardioDaReferenciaSubstituidaQuitaADivida` |
| A AppyPay volta a bloquear a cobrança nova | `TestIntegrationTrocaAppyPayParaPayPaySubstituiACobrancaPendenteEAvisa` (REF e GPO) |
| Sem reserva de dívida | `TestIntegrationCriacoesSimultaneasGeramUmaSoCobranca` |
| Regra única sem a consulta ao vivo | `TestIntegrationPagamentoEmAndamentoRegraUnica` (os dois provedores). Nenhum teste existente pegava esta mutação; o teste foi escrito por isso |
| Pagamento tardio não cancela a cobrança nova | `TestIntegrationPagamentoTardioDaReferenciaSubstituidaQuitaADivida` |
| A cobrança nova cancelada deixa de ser marcada como substituída | `TestIntegrationPagamentoTardioPayPayParaAppyPayENovaPagaDepoisEDuplicidade` |
| Meses removidos sem a guarda de pagamento em andamento | `TestIntegrationMesesRemovidosSoCancelamCobrancaPendente` (os dois provedores) |

As Garantias 1 e 2 foram provadas por testes novos que passam no código corrigido; só a regressão da cobrança paga (G1) foi apanhada pelo teste no código antigo, as demais não têm mutação própria.

## Falhas antigas que não são desta tarefa

1. **Segunda execução no mesmo banco, com `SPURI_RUN_DB_INTEGRITY_TESTS=1`:** 15 testes falham em 5 pacotes (`cmd/server`, `internal/handlers/administradores` e outros: os `TestFaltasPeriodo02` a `13`, `TestHTTPIntegrationCorrigirNotaEFalta`, `TestIntegrationConfiguracaoSistemaDefineEAuditaDeXParaY`, `TestIntegrationRebuildNotasEFaltasMantemRegistrosCorrigidos`), por exemplo com `duplicate key value violates unique constraint "idx_bootstrap_fpp_unique"`. É o conjunto que a própria flag descreve como exigindo "um banco isolado" (fixtures fixas que ficam no banco). **O conjunto é exatamente o mesmo no baseline de `main` e na entrega** (comparados por nome): a entrega não acrescenta nem remove nenhuma falha. Num banco novo, os 1389 passam. Sem essa flag (como no CI), a segunda execução passa em tudo.
2. **Só `go test ./internal/handlers` duas vezes no mesmo banco** falha em até 5 testes `TestIntegrationConsultarCobrancasEstudante…` (códigos de estudante fixos `ESTCOB1`…). Também em `main`. Na suíte completa sem a flag não se manifesta.
3. O helper `seedMensalidadeAcademia` podia dar panic quando o UUID sorteado tinha menos de 10 dígitos (instabilidade rara em `main`). **Corrigido nesta entrega** porque ele é usado pelos testes novos.

## Como aplicar

1. **Confirme que a base não mudou:** `git diff --stat 862f0ab HEAD -- <arquivos que serão substituídos>` (os caminhos da tabela acima, sem os marcados como novos). Vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base: não substitua e avise. `main` não tinha mudado quando a entrega foi gerada.
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos.
3. **Verifique** (abaixo). A migration 149 é aplicada no arranque; confirme que 149 continua o próximo número livre.
4. **Marque como feito** (abaixo).

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

`gofmt -l .` sem saída; `go build` e `go vet` limpos; `go test ./...` com todos os pacotes `ok`. Os testes `TestIntegration…` só correm de verdade com PostgreSQL de teste descartável: `RUN_POSTGRES_INTEGRATION=1 DATABASE_URL=postgres://… go test ./...`; para incluir também os de `cmd/server` (que o CI não corre), acrescente `SPURI_RUN_DB_INTEGRITY_TESTS=1` e use um **banco novo** (ver "Falhas antigas"). Esperado: 1389 passam, 0 falham, 2 pulados.

## Fora de escopo

- **Aviso antes de gerar a referência:** o backend só sabe da referência antiga ao gerar a nova; o aviso vai na resposta da geração. Avisar antes exigiria uma rota de consulta nova.
- **Valor confirmado na AppyPay:** a consulta da AppyPay não devolve o valor, então não há como compará-lo (limitação do provedor, não desta tarefa).
- **Cobrança cancelada por outro motivo** (por exemplo, a academia cancelou na mão) que receba pagamento tardio continua a gerar conflito para análise manual, como já era.
- Qualquer mudança de regra de preço. As telas (máscara monetária, aviso e textos) estão na **Tarefa 44 do `rastreio-frontend`**.

## Marcar como feito

1. `**Estado:** feito`, `(feito)` no título.
2. Secção **Resultado** no fim: um parágrafo curto do que foi efetivamente feito e qualquer desvio.
3. Mover para `docs/Tarefas feitas/`, mesmo nome.

## Checklist

- [ ] Base conferida
- [ ] Arquivos copiados (16 alterados, 11 novos); migration 149 sem conflito de número
- [ ] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [ ] `go test ./...` — todos `ok` (1389 passam, 0 falham, 2 pulados com as duas flags, banco novo)
- [ ] Estado trocado para **feito**, secção **Resultado** adicionada, documento movido para `docs/Tarefas feitas/`

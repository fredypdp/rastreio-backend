# (feito) Tarefa 142 — Parte 10: contratação paga de módulos e de excedente de estudantes (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `b81e4b1` (a própria Tarefa 141)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** **este back-end vai primeiro**, e o front-end (Tarefa 46 do `rastreio-frontend`) logo a seguir. Só acrescenta rotas e campos: o front-end atual **não é afetado** (a API passa de 6.0.0 para 6.1.0, MINOR). O contrário não serve: com a Tarefa 46 sem esta, o botão "Contratar" chama rotas que ainda não existem (404). **Pré-requisito operacional:** o FPP precisa ter um provedor ativo no contexto `spuri` (`/financeiro/credenciais`) e o webhook desse provedor apontado para a API; sem isso as rotas respondem `503 pagamento_indisponivel`, sem criar nada.

---

## Contexto

Parte 10 do `Plano de Atualizações 1.md`. A Parte 9 (Tarefa 141) deixou prontos o catálogo, a cotação, a função única de ativação (`Ativar`, idempotente) e a aplicação do excedente (`AplicarExcedente`, idempotente), mas **nada ainda os chamava por pagamento**: só a demonstração gratuita ativava um módulo. Esta tarefa liga o dinheiro ao módulo: a academia pede um plano (ou excedente), o Spuri emite uma cobrança no **provedor ativo do Spuri** (Parte 6, contexto `spuri`), a academia paga, e **o pagamento confirmado** (webhook, consulta ou reconciliação, o mesmo gancho dos outros pagamentos) ativa o módulo ou soma o limite.

O pedido original deixava o formato em aberto: o texto "[descreva aqui as atualizações]" do modelo veio vazio e foi entendido como "Parte 10 do Plano 1, back-end e front-end".

## Decisões de design

1. **O pedido é uma tabela CRUD (`modulos_pedidos`); o dinheiro continua no ledger.** A cobrança é do agregado `Financeiro` (contexto `spuri`) e o período ativado ou o excedente aplicado são eventos do ledger (`ModuloPeriodoAtivado`, `ModuloExcedenteAplicado`). O pedido só liga uma cobrança ao que ela compra e guarda a **cotação congelada** na criação. Nenhum agregado ou evento novo entrou em event sourcing (regra 17, com teste-guarda: `modulos_pedidos` foi acrescentada à lista de tabelas CRUD) e as escritas têm auditoria na mesma transação (entidade `ModuloPedido`).
2. **O preço do pedido é o da criação.** Se o FPP muda o preço depois, o período ativado usa o preço cotado no pedido (o teste confere o preço congelado no período).
3. **`internal/finance/cobranca_modulo.go` é a única porta do pacote `modulos` no financeiro.** O pacote `modulos` nunca fala com o provedor nem monta payload de cobrança; usa uma interface (`Financeiro`) que `*finance.Service` satisfaz. `gerarCobranca` (a função que já gerava mensalidade e serviço extra) passou a aceitar o contexto, em vez de duplicar a lógica de REF, GPO e GPO_QR.
4. **Quem paga e o pedido vão no payload da cobrança** (`academia_pagadora`, `modulo_pedido_id`), porque `validContext` proíbe `codigo_academia` no contexto `spuri`. Esses campos são `json:"-"`: **nenhum JSON público consegue preenchê-los** (teste), só o código do Spuri.
5. **Uma cobrança aberta por academia e módulo (e uma para o excedente).** Garantida em duas camadas: a reserva de dívida que já existe (`financeiro_divida_reservas`, no banco) e uma trava por (academia, tipo, módulo) que serializa a criação. O mesmo pedido devolve o existente (`200`, `reaproveitado: true`); um pedido **diferente** (plano, limite, método ou quantidade) recebe `409 pedido_pendente` com o pedido aberto. Antes de recusar, o pedido aberto é consultado no provedor: se já expirou, falhou ou foi cancelado, é encerrado e o novo nasce; se foi pago agora, é aplicado.
6. **A ativação é idempotente pelo id da cobrança**, não só pelo marcador do pedido: se o processo cair depois de gravar o período e antes de marcar o pedido, reaplicar não soma o prazo de novo (teste que simula a queda).
7. **Pagamento depois de expirar ativa; pagamento depois de a academia cancelar não ativa.** A consulta do pedido continua a perguntar ao provedor por cobrança expirada ou falhada, porque o núcleo financeiro promove para paga; já a cobrança cancelada gera o conflito que o núcleo regista para o FPP (o mesmo comportamento das cobranças de estudante).
8. **Valor confirmado que não bate com o do pedido nunca ativa**, e `Success` nunca encerra um pedido (descoberto por um teste: `Terminal()` tratava como terminal um `Success` com valor divergente).
9. **Excedente:** uma cobrança única com uma linha por módulo cobrado por estudante com período pago em curso (a cotação de `GET /academia/modulos/excedente/cotacao`); o limite só sobe depois do pagamento completo. Um módulo cujo período acabou entre o pedido e o pagamento não recebe o limite e fica em `resultado.linhas_sem_periodo` (o dinheiro entrou; o FPP trata).
10. **Rota acrescentada que o plano não listava: cancelar o pedido.** A regra de uma cobrança por módulo a exige: sem ela, um plano escolhido errado travaria o módulo até a cobrança expirar.
11. **Só a academia.** O secretário recebe `403` (rotas reservadas) e as rotas são isentas do bloqueio por módulo (a academia sempre entra para pagar).
12. **Pacotes de SMS (Comunicação) ficam de fora** (Parte 23): o módulo `comunicacao` não tem plano por período e a tentativa de contratá-lo por plano é recusada.

## O que foi atualizado e onde

**11 arquivos alterados + 7 novos** (3 de código, 3 de teste e a migration), mais este documento e o **documento da Tarefa 141 movido** para "Tarefas feitas".

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/151_modulos_pedidos.sql` (**novo**) | — | Tabela `modulos_pedidos` (pedido, cotação congelada, vínculo com a cobrança, `aplicado_em`, `resultado`, cancelamento e encerramento), índice único por `cobranca_id` e índice dos pedidos abertos. Idempotente (aplicada duas vezes sem erro) |
| `internal/finance/cobranca_modulo.go` (**novo**) | `EmitirCobrancaDeModulo` (linha 120), `ConsultarCobrancaDeModulo` (193), `CancelarCobrancaDeModulo` (211), `EstadoDaCobrancaDeModulo` (167), `MetodosDoSpuri` (94), `CobrancaEhDeModulo` (228), `CobrancaModuloEstado` e os helpers `Paga`, `Terminal`, `Cancelada`, `Expirada` (41 a 80) | Porta única do financeiro para módulos: emite, consulta e cancela a cobrança do contexto `spuri` e lê o estado do payload. A consulta vai ao provedor também para cobrança expirada ou falhada (pagamento tardio). `MetodosDoSpuri` devolve só o que o provedor ativo aceita (o `GPO_QR` entra pelo que o provedor declara) |
| `internal/finance/servico.go` | `ChargeRequest` (linha 101) e `QRCodeRequest` (131); `CreateCharge` (341) e `CreateGPOQRCode` (444); `chargePayload` (1602) e `qrCodePayload` (1612) | Três campos internos `json:"-"` (academia pagadora, pedido, chaves de reserva); as chaves extras entram na reserva de dívida; o payload leva `academia_pagadora` e `modulo_pedido_id` só quando preenchidos |
| `internal/finance/cobranca_geracao.go` | `gerarCobrancaInput` e `contexto()` (linha 41); uso nas linhas 76 e 100 | `gerarCobranca` aceita o contexto (padrão: academia, como sempre) e repassa academia pagadora, pedido e reservas |
| `internal/modulos/pedidos.go` (**novo**) | `CriarContratacao` (311), `CriarExcedente` (356), `criarPedido` (388), `resolverPedidoAberto` (473), `ObterPedido` (531), `ListarPedidos` (559), `CancelarPedido` (585), `AplicarPagamento` (669), `efeitoDoPedido` (743), `estadoDoPedido` (156) | O serviço de pedidos: cria, reaproveita, consulta, cancela e **aplica o pagamento** (chama `Ativar` ou `AplicarExcedente` com o id da cobrança como chave). Estados derivados da cobrança, nunca gravados à parte. Auditoria em cada escrita |
| `internal/handlers/assinaturas/pedidos_handlers.go` (**novo**) | `MetodosPagamentoModulos` (77), `ContratarModulo` (105), `ComprarExcedente` (134), `ListarPedidosModulos` (162), `ObterPedidoModulo` (179), `CancelarPedidoModulo` (201), `responderErroPedido` (37) | As seis rotas novas e o mapeamento dos erros para status e `code` |
| `internal/handlers/efeitos_pagamento.go` | `aplicarEfeitosPagamento` (linha 31) e `aplicarEfeitoDeModulo` (51) | O gancho único dos pagamentos confirmados passa a aplicar o pedido de módulos. Valor divergente vai para o log e não faz o webhook falhar |
| `cmd/server/main.go` | grupo `academia` (linhas 656 a 662) | Registra as seis rotas |
| `internal/modulos/rotas.go` | lista de rotas isentas (linhas 279 a 284) | As seis rotas entram como isentas do bloqueio por módulo |
| `internal/permissoes/rotas.go` | rotas reservadas à academia (linhas 267 a 270) | As seis rotas entram como reservadas (o secretário não paga o Spuri) |
| `internal/db/politica_eventsourcing.go` | `TabelasCRUD` (linha 275) | `modulos_pedidos` declarada como CRUD |
| `Documentação da API.md` | cabeçalho, tabela de versões (linha 117), índice, seções 29 e **29.10** (nova) | Versão 6.1.0 e o contrato das rotas novas, estados, regras e erros |
| `Dockerfile` | `LABEL version` (linha 50) | 6.0.0 para 6.1.0 |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | tabela de partes, Partes 9 e 10, registro de andamento | Partes 9 e 10 marcadas como implementadas, com as decisões desta parte |
| `internal/finance/cobranca_modulo_test.go` (**novo**) | — | Testes unitários: chaves extras, metadados fora do JSON público, payloads, estado e `Paga/Terminal/Cancelada/Expirada` |
| `internal/modulos/pedidos_integration_test.go` (**novo**) | — | 18 testes de integração com PostgreSQL e o financeiro real (provedor simulado no transporte HTTP) |
| `internal/handlers/efeitos_pagamento_integration_test.go` | `TestIntegrationEfeitosPagamentoAtivamOModuloDoPedidoUmaVezSo` (novo) | O gancho de pagamento ativa o módulo uma vez só, mesmo repetido |
| `cmd/server/modulos_pagamento_test.go` (**novo**) | — | Duas rotinas pela API: rotas só da academia e isentas; ciclo completo pedido → pagamento → excedente |
| `docs/Tarefas feitas/141 - …md` | cabeçalho e fim | Documento da Tarefa 141 passa a **feito** (ver "Arquivos a mover") |
| `docs/Tarefas feitas/142 - …md` (**novo**) | — | Este documento |

### Contrato resumido (detalhe na seção 29.10 da API)

Todas só da academia. Pedido e erros:

- `GET /academia/modulos/pagamento` devolve `data.configurado`, `data.provedor` e `data.metodos`.
- `POST /academia/modulos/contratacoes` recebe `{ modulo, plano, limite, metodo, telefone }`. `201` com o pedido e como pagar, ou `200` com `reaproveitado: true`.
- `POST /academia/modulos/excedente` recebe `{ quantidade, metodo, telefone }`, com as mesmas respostas.
- `GET /academia/modulos/pedidos?limit=&offset=` devolve `data`, `total`, `limit`, `offset`.
- `GET /academia/modulos/pedidos/:id?atualizar=true` consulta o provedor e aplica o pagamento se já confirmado.
- `POST /academia/modulos/pedidos/:id/cancelar` recebe `{ motivo }` opcional.
- Estados: `aguardando_pagamento`, `confirmando`, `pago`, `cancelado`, `expirado`, `falhou`.
- Erros: `400` método ou telefone inválido, limite inválido ou abaixo dos ativos, plano gratuito, quantidade inválida, `metodo_indisponivel`; `404` módulo, plano ou pedido; `409` `pedido_pendente`, `pedido_ja_pago`, `sem_gestao_em_curso`; `503` `pagamento_indisponivel`.

## Validação realizada

**Ambiente:** Go 1.24.13 e PostgreSQL 16.16 (conda-forge); a rede do sandbox só alcança o GitHub, então os módulos de `golang.org/x/*` e similares vieram de espelhos do GitHub num `go.mod` alternativo **fora do repositório** (`go.mod` e `go.sum` ficaram sem alteração).

**Baseline de `main` @ `b81e4b1`** (sem a mudança, banco novo): `go test ./... -p 1` com `RUN_POSTGRES_INTEGRATION=1` e `SPURI_RUN_DB_INTEGRITY_TESTS=1`: **970 passam, 2 ignorados, 0 falham**; 30 pacotes `ok`, 10 sem testes.

**Com a mudança** (mesma configuração, banco novo): `gofmt -l cmd internal` vazio; `go build ./...` e `go vet ./...` limpos; `go test ./... -p 1`: **996 passam, 2 ignorados, 0 falham** (+26 testes); 30 pacotes `ok`, 10 sem testes. A migration 151 foi aplicada duas vezes no mesmo banco sem erro.

**Ciclo regra desfeita → teste que falhou** (cada regra foi desfeita no código, o teste correspondente rodou e o arquivo foi restaurado):

| Regra desfeita | Teste que falhou |
| --- | --- |
| A ativação deixa de ser idempotente pelo id da cobrança (chave aleatória) | `TestReaplicarDepoisDeQuedaAntesDoMarcadorNaoSomaPrazoDeNovo` |
| Criação sem trava por (academia, tipo, módulo) | `TestCriacaoConcorrenteDoMesmoPedidoEmiteUmaCobrancaSo` |
| Aplicar sem exigir pagamento confirmado | `TestCobrancaCanceladaPorNosNaoAtivaMesmoPagaDepois` |
| Aplicar sem conferir o valor com o do pedido | `TestValorDaCobrancaQueNaoConfereComOPedidoNaoAtiva` |
| Cobrança consultável por outra academia | `TestPedidoDeOutraAcademiaNaoApareceNemCancela` |
| Cobrança expirada deixa de ser consultada (pagamento tardio) | `TestPagamentoDepoisDeExpirarAindaAtiva` |
| Cancelar pedido com cobrança já paga | `TestCancelarPedidoComCobrancaJaPagaAplicaERecusa` |
| Pedido diferente deixa de dar conflito | `TestPedidoIgualEReaproveitadoEDiferenteEConflitoAteCancelar` |
| Excedente aplicado na criação, antes do pagamento | `TestExcedenteCobrancaUnicaSomaLimiteSoDepoisDoPagamentoEUmaVez` |
| Metadados internos preenchíveis pelo JSON público | `TestMetadadosDeModuloNaoVemDoJSONDeEntrada` |
| `Success` com valor divergente tratado como terminal | `TestEstadoDeCobrancaDeModuloPagaTerminalCanceladaExpirada` |

Dois destes ciclos **não falharam na primeira tentativa** e mostraram testes fracos, não código errado: o marcador `aplicado_em` mascarava a idempotência pela cobrança (agora há o teste da queda antes do marcador) e o cancelamento caía noutro ramo (agora há o teste com a cobrança já gravada como paga). Foram corrigidos e os dois ciclos refeitos, e passaram a falhar.

**Não foi possível:** rodar com `-race` (o Go do sandbox não tem cgo); a concorrência da criação é coberta pelo teste de 6 pedidos simultâneos (uma única cobrança emitida no provedor), não pelo detector de corridas. Também não houve teste contra um provedor real: o provedor foi simulado no transporte HTTP. O primeiro pagamento real deve ser acompanhado.

## Falha antiga que não é desta tarefa

Nenhuma em `main`. Dois testes falharam **só no meu ambiente** e não são código: `TestModulosPrecosAlteracaoComCodigoVersoesAuditoriaEAvisos` sem `JWT_SECRET` no ambiente (erro `JWT_SECRET é obrigatória`), e `TestIntegrationConfiguracaoSistemaDefineEAuditaDeXParaY` num banco reaproveitado por vários pacotes (passa em banco novo, com e sem esta mudança). Rode a suíte com `JWT_SECRET` definido e, se possível, um banco descartável por execução.

## Como aplicar

1. **Confirme que a base não mudou:** `git diff --stat b81e4b1 HEAD -- cmd internal migrations Dockerfile "Documentação da API.md" docs`. Vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base: não substitua e avise. (Não consegui reverificar o remoto na hora de entregar, só a base do clone: confirme também com `git log --oneline -1 origin/main`, que deve ser `b81e4b1`.) Confirme ainda que `migrations/` termina em `150_modulos_assinaturas.sql`.
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos.
3. **Rode o bloco git** do final da entrega (ele apaga o documento antigo da 141 da "Lista de Tarefas", faz o `add`, o commit e o push).
4. **Verifique** (abaixo) e, **antes do primeiro pagamento real**, confira que o contexto `spuri` tem provedor ativo e webhook configurado.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
JWT_SECRET=<defina um valor de teste com 32+ caracteres> go test ./...
```

Esperado: `gofmt -l .` sem saída; `go build` e `go vet` sem erros; `go test` com todos os pacotes `ok`. Os testes `TestIntegration…` e os de `internal/modulos` só correm de verdade com PostgreSQL descartável: `RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=postgres://…/banco_de_teste?sslmode=disable go test ./... -p 1`. Esperado nesta base: 996 passam e 2 ignorados.

Teste manual sugerido, com o provedor do Spuri em sandbox: (1) academia sem módulo → `POST /academia/modulos/contratacoes` com `REF` → pagar a referência → o módulo ativa sozinho; (2) repetir o mesmo `POST` → `200 reaproveitado`; (3) outro plano com o pedido aberto → `409 pedido_pendente`; (4) cancelar e refazer; (5) com a Gestão paga, `POST /academia/modulos/excedente` e conferir que o limite só sobe depois de pagar.

## Fora de escopo

- **Front-end** (botão "Contratar" ativo, escolha do método, referência e QR, excedente e histórico de pedidos): Tarefa 46 do `rastreio-frontend`.
- **Pacotes de SMS da Comunicação** (cobrança, cota e ativação): Parte 23.
- **Pagamento e cancelamento manuais pelo FPP**, e a tela do FPP para ver os pedidos de uma academia: Parte 11. Nesta tarefa o FPP vê as cobranças na lista do contexto `spuri`.
- **Avisos de fim de período e de limite próximo**: Parte 12.
- **Reembolso** e **tratamento automático** de pagamento recebido depois de a academia cancelar o pedido (fica registado como conflito para o FPP resolver).
- **Facturação** (emissão de faturas): Parte 24.

## Marcar como feito

Já feito: `**Estado:** feito`, `(feito)` no título, secção **Resultado** e documento em `docs/Tarefas feitas/`.

## Checklist

- [x] Base conferida (clone de `main` @ `b81e4b1`; reconfirme com o comando acima)
- [x] Arquivos copiados (11 alterados, 7 novos de código e teste, 2 documentos); migration 151 sem conflito de número
- [x] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [x] `go test ./...` — todos `ok` (996 passam, 2 ignorados)
- [x] Estado **feito**, secção **Resultado** adicionada, documento em `docs/Tarefas feitas/`

## Resultado

Contratação paga implementada de ponta a ponta no back-end: a academia cria o pedido (plano ao preço vigente, com o limite quando o módulo cobra por estudante) ou compra excedente, o Spuri emite a cobrança no provedor ativo do contexto `spuri`, e o pagamento confirmado ativa o módulo ou soma o limite pelo mesmo gancho de webhook, consulta e reconciliação, uma única vez. Há reaproveitamento do pedido igual, conflito para o diferente, cancelamento, histórico e pagamento tardio. Desvio do plano: acrescentada a rota de cancelar o pedido. Suíte: 996 passam, 2 ignorados, 0 falham.

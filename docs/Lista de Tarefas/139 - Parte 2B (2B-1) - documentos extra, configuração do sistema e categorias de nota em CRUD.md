# Tarefa 139 — Parte 2B (2B-1, último grupo): documentos extra, configuração do sistema e categorias de nota em CRUD (backend)

**Estado:** pendente
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `65ddea9`, **depois da Tarefa 138** (as duas vão no mesmo pacote, nesta ordem; os números de linha são os dos arquivos entregues)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório; **4 arquivos a apagar** (lista abaixo)
**Plano:** Parte 2B, entrega 2B-1 (fim): configurações e catálogos
**Versão da API:** 5.0.0 → **5.0.1** (a mesma versão da 138)
**Ordem de deploy:** só backend; sem dependência com o `rastreio-frontend`. A migration 148 roda sozinha na subida. Rotas, corpos, respostas e permissões são os mesmos.

---

## Contexto

Falta converter o último grupo da 2B-1 (fora a comunicação, que a Parte 21 converte): **documentos extra** (agregado `DocumentoExtra`, 4 eventos), **configuração do sistema** (agregado `ConfiguracaoSistema`, 2 eventos) e **categorias de nota** (2 eventos dentro do agregado `Academia`). As tabelas `projection_documentos_extra`, `projection_configuracao_sistema` e `projection_categorias_nota` viram tabelas de registro, gravadas por `internal/cadastros` com a auditoria na mesma transação, no padrão das Tarefas 133 a 135. Nada se migra: as linhas atuais continuam.

## Decisões de design

1. **Documentos extra.** As regras do agregado foram portadas sem mudança (rótulo de 1 a 150 caracteres, tipo `pdf` ou `jpg`, anos validados pelos mesmos validadores por sufixo, sem duplicados e ordenados, desativar e reativar). **A pré-checagem de rótulo repetido foi removida:** o índice único `ux_documentos_extra_rotulo_ativo` (já existia, ignora maiúsculas e só vale entre os ativos) é a defesa de verdade e agora o erro dele vira o mesmo erro de regra de antes, com a mesma mensagem. Duas requisições simultâneas com o mesmo rótulo: uma vence, a outra recebe a mensagem de sempre (provado com 8 simultâneas). Reativar com o rótulo ocupado por outro ativo e atualizar para o rótulo de outro ativo também são barrados. A linha é lida com `FOR UPDATE`; a auditoria guarda o estado anterior.
2. **Configuração do sistema.** O valor (ou o texto cifrado do segredo no cofre `configuracao_sistema_segredos`), a linha da configuração e a auditoria entram **na mesma transação**; antes, o cofre e o evento eram gravados em passos separados, com uma restauração manual se o segundo falhasse (a falha era possível). O valor de um segredo **nunca** entra na auditoria: o antes e o depois só dizem `e_segredo` e se há valor definido. (A chave tem de ser `e_segredo`, e não `segredo`, porque `segredo` é proibida na auditoria pelo trigger.) Remover mantém a linha com `definida = false` (guarda quem e quando) e limpa o cofre na mesma transação. O leitor (`sysconfig`, cache, `LEFT JOIN` com `projection_admins` para o nome de quem alterou) não muda. `NovaConfiguracaoSistemaService` perde o parâmetro do repositório de agregados (só o handler a chama).
3. **Categorias de nota.** O agregado `Academia` **perde os comandos** (`AdicionarCategoriaNota`, `RemoverCategoriaNota`) e os tipos saem da whitelist e da política; os `Apply` e os structs dos dois eventos **ficam** como legado de replay, porque o ledger é imutável e um evento desconhecido faria o carregamento da academia inteira falhar. Os handlers `CriarCategoriaNota`, `DeletarCategoriaNota` e os itens de lote (que chamam os mesmos handlers) usam o repositório novo. A auditoria usa `codigo_categoria`, e não `codigo`, porque `codigo` é chave proibida na auditoria.
4. **Chave estrangeira das categorias.** `projection_categorias_nota` tinha FK para `projection_academias` com `ON DELETE CASCADE`, e a reconstrução das academias faz `TRUNCATE ... CASCADE`: reconstruir apagaria todas as categorias, que agora não voltam do ledger. A migration 148 a remove (a regra de 133 e 143); a academia passa a ser exigida pelo código, na transação. `event_id` deixa de ser obrigatório (não há mais evento). As outras duas tabelas não tinham FK.
5. **Mudança de comportamento (a única que lhe peço para confirmar):** recadastrar o código de uma categoria **removida** agora a **reativa** com os dados novos. Antes, o `ON CONFLICT` da projeção não atualizava o `status`, então a categoria voltava inativa e o código ficava inutilizável para sempre (a rota de criação aceitava e o resultado nunca aparecia na listagem). Categoria ativa duplicada continua sendo recusada. Duas criações simultâneas do mesmo código: uma vence (UNIQUE `codigo_academia` + `codigo`).
6. **Regra do snapshot (levantamento).** `NotasRegistradas` guarda só o **código** da categoria; nenhuma leitura de nota usa o `nome` da categoria, e não existe rota para editar categoria. Logo nada reescreve o passado hoje. **Ponto de atenção:** a reativação com dados novos de um código já usado em notas antigas muda o `nome` e os `anos_academicos` desse código na listagem de categorias; se um dia a nota passar a exibir o rótulo, o evento de nota terá de gravar o rótulo do momento (regra do plano).
7. **Quem agiu.** Os três grupos passam `Ator: apoio.AtorDaRequisicao(c)` onde há requisição de academia (secretário em nome da academia fica registrado como executor). `CriarCategoriaNota` antes gravava sem nenhum contexto de auditoria.
8. **Ledger antigo.** Os agregados `DocumentoExtra` e `ConfiguracaoSistema` saem da whitelist e da fábrica de agregados; os 8 tipos de evento saem da whitelist e da política. O ledger antigo não é apagado. Se houver eventos reais, as linhas das tabelas já os refletem (ver a consulta abaixo).

## O que foi atualizado e onde

**22 arquivos alterados (6 deles também tocados pela 138; `tabelas_declaradas.go` é novo da 138 e aqui só perde linhas) + 7 novos + 4 apagados.** O pacote inteiro (138 + 139) tem 31 arquivos alterados, 17 novos (inclui os 2 documentos) e 4 apagados.

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/148_documentos_extra_configuracao_sistema_categorias_nota_crud.sql` (**novo**) | — | Remove a FK `projection_categorias_nota_codigo_academia_fkey`; `event_id` sem `NOT NULL`; apaga os checkpoints `documentos_extra`, `configuracao_sistema`, `categorias_nota`; `COMMENT` nas três tabelas. |
| `internal/cadastros/documentos_extra.go` (**novo**) | `NovoDocumentoExtra` (56), `Atualizar` (73), `validarCamposDocumentoExtra` (130), `traduzRotuloRepetido` (179), `Criar` (190), `Alterar` (218), `carregarDocumentoExtraTx` (266) | Regras puras e persistência com auditoria. |
| `internal/cadastros/categorias_nota.go` (**novo**) | `NormalizarCodigoCategoriaNota` (49), `NovaCategoriaNota` (81), `snapshot` (109), `Adicionar` (145), `Remover` (194) | Regras (normalização do código movida do agregado), inclusão com reativação, remoção lógica. |
| `internal/cadastros/configuracao_sistema.go` (**novo**) | `snapshot` (51), `Definir` (84), `Remover` (150) | Valor, cofre e auditoria na mesma transação; segredo fora da auditoria. |
| `internal/cadastros/erros.go` | `ErrOutraAcademia` (22) | Novo erro para "documento de outra academia" (403). |
| `internal/cadastros/documentos_extra_test.go`, `categorias_nota_test.go`, `configuracao_sistema_test.go` (**novos**) | ver "Validação" | Regras puras e integração (concorrência, atomicidade, auditoria, reativação). |
| `internal/handlers/documentos/documento_extra_handlers.go` | `auditoriaDocumentoExtra` (49), `responderErroDocumentoExtra` (56), `CriarDocumentoExtra` (71), `alterarDocumentoExtra` (99), `AtualizarDocumentoExtra` (117), `toggleDocumentoExtra` (132) | Chamam o repositório; 404 (inexistente) e 403 (outra academia) como antes; some a pré-checagem de rótulo. Resposta igual. |
| `internal/handlers/notas/notas_handlers.go` | `CriarCategoriaNota` (448), `auditoriaCategoriaNota` (617), `responderErroCategoriaNota` (623), `DeletarCategoriaNota` (633) | Usam o repositório; resposta igual (`categoria` devolve o código enviado). |
| `internal/services/configuracao_sistema_service.go` | `NovaConfiguracaoSistemaService` (57), `Definir` (109), `Remover` (136), `depoisDeGravar` (154) | Sem agregado, sem restauração manual; recarrega o cache e devolve a configuração. |
| `internal/handlers/administradores/configuracao_sistema_handlers.go` | construtor do serviço (17) | Nova assinatura. |
| `internal/projections/documento_extra_projection.go` (18), `categorias_nota_projection.go` (16), `configuracao_sistema_projection.go` (17) | tipos | Sem `Name`, checkpoint, `Handle`, `Rebuild`; ficam os DTOs e as consultas de leitura. |
| `internal/projections/tabelas_declaradas.go` (da 138) | — | Saem as três declarações. |
| `internal/projections/manager.go` (compartilhado com a 138) | `defaultRebuildOrder` (358) | Sai `categorias_nota`. |
| `internal/projections/manager_rebuild_test.go` | `TestDefaultRebuildOrderCoversAllRegisteredProjections`, `TestCursosEMateriasNaoSaoReconstruiveis` (71) | Atualizados; o segundo passa a exigir que as três tabelas fiquem fora da reconstrução. |
| `cmd/server/main.go` (compartilhado com a 138) | `registrarProjecoes` (186 em diante) | Saem os registros de `documentos_extra`, `categorias_nota` e `configuracao_sistema`. |
| `internal/db/politica_eventsourcing.go` (compartilhado com a 138) | `ConversaoPendente*` (os 8 eventos e os 2 agregados saem), `TabelasCRUD` (261) e constantes (279) | Entram `projection_documentos_extra`, `projection_categorias_nota` e `projection_configuracao_sistema` em `TabelasCRUD`; a guarda do gestor passa a protegê-las. |
| `internal/db/safe_queries.go` | whitelist de agregados e de eventos | Saem 2 agregados e 8 tipos de evento. |
| `internal/domain/aggregates/aggregate.go` | fábrica (139) | Saem `DocumentoExtra` e `ConfiguracaoSistema`. |
| `internal/domain/aggregates/academia_categorias_nota.go` | cabeçalho (12) | Saem os comandos e a normalização; ficam os applies e os structs como legado de replay. |
| `internal/domain/aggregates/identificadores_test.go` | — | Os testes de código de categoria foram para `cadastros`. |
| `internal/handlers/administradores/configuracao_sistema_integration_test.go` | `…DefineEAuditaDeXParaY` (133), `…SegredoNuncaApareceEmLugarNenhum` (191), `…SequenciaTerminaNoUltimoEstado` (380) | A auditoria agora é a `auditoria_crud` (de X para Y, quem, cadeia íntegra); o segredo e o cifrado não aparecem nem nela; sem eventos novos no ledger. Saíram os testes de idempotência da projeção e de reconstrução (não há projeção). |
| `cmd/server/rebuild_crud_integration_test.go` | trecho "Tarefa 139" (102) | A reconstrução completa real passa a provar que documento extra, categoria, configuração e cofre sobrevivem. |
| `Documentação da API.md`, `Dockerfile` | versão 5.0.1; tabela de versões; seções 6.3 (categorias), 16.5 (métricas) e 16.7 (configurações) | Textos que falavam de evento e de projeção agora falam de gravação direta e auditoria; ver "Contrato". |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | Parte 2B | Fim da 2B-1 marcado; numeração. |

**Arquivos a APAGAR (4):**

- `internal/domain/aggregates/documento_extra.go`
- `internal/domain/aggregates/documento_extra_test.go`
- `internal/domain/aggregates/configuracao_sistema.go`
- `internal/projections/categorias_nota_projection_test.go`

**Contrato HTTP:** igual (rotas, corpos, respostas, permissões, códigos de erro). Mudam só os efeitos listados na decisão 5 e a documentação (tabela de versões 5.0.1).

## Antes de aplicar em produção

```sql
SELECT aggregate_type, event_type, count(*) FROM spuri_ledger
 WHERE aggregate_type IN ('DocumentoExtra','ConfiguracaoSistema')
    OR event_type IN ('CategoriaNotaAdicionada','CategoriaNotaRemovida')
 GROUP BY 1, 2;
SELECT (SELECT count(*) FROM projection_documentos_extra)    AS documentos_extra,
       (SELECT count(*) FROM projection_configuracao_sistema) AS configuracoes,
       (SELECT count(*) FROM projection_categorias_nota)      AS categorias;   -- iguais depois do deploy
```

Se a primeira consulta mostrar eventos reais, as linhas das tabelas já os refletem (nada se migra) e o ledger antigo não é apagado. Os eventos de categoria continuam sendo lidos no replay da academia. Sem volta automática: depois do deploy, voltar ao código anterior deixaria as gravações novas fora do ledger.

## Validação realizada

**Ambiente, base e execução:** os da Tarefa 138 (Go 1.24.13, PostgreSQL 16, banco novo, migrations aplicadas do zero em cada execução, incluindo a 147 e a 148).

**Base (`main` @ `65ddea9`):** `go test -p 1 -v ./...` com `SPURI_RUN_DB_INTEGRITY_TESTS=1` — 29 pacotes `ok`; **880 testes** de nível superior passam (mais 409 subtestes), **2 pulados**, **0 falhas**.

**Estado final (138 + 139, o pacote como entregue):** 29 pacotes `ok`; **913 testes** de nível superior passam (mais 438 subtestes), **2 pulados** (os mesmos da base: `TestHTTPIntegrationCorrigirNotaRecalculaAvaliacaoFinal` e `TestFaltasPeriodo15HistoricaSemPeriodoListavelECorrigivel`), **0 falhas**; saldo de +33 testes (os novos menos os que saíram junto com os agregados e as projeções convertidas). `gofmt -l .` vazio; `go build ./...` e `go vet ./...` limpos.

**Ciclos reverter → falhar → restaurar (cada mutação confirmada como aplicada):**

| Regra desfeita | Teste que falhou |
| --- | --- |
| Sem a tradução do índice único (rótulo repetido vira erro cru) | `TestDocumentosExtraRotuloUnicoEntreOsAtivos` ("rótulo repetido (outra caixa): … duplicate key value violates unique constraint") |
| Sem reativar código de categoria removida | `TestCategoriasNotaRecadastrarCodigoRemovidoReativa` ("categoria 'teste_final' já existe") |
| Cofre gravado fora da transação | `TestConfiguracaoSistemaFalhaNaAuditoriaDesfazCofreELinha` ("linha=0 cofre=1") |
| Auditoria deixa vazar o cifrado do segredo | `TestConfiguracaoSistemaSegredoNaoVazaParaAAuditoria` |
| Migration 148 sem remover a FK das categorias | `TestReconstrucaoRealPreservaTabelasCRUD` ("tabela CRUD projection_categorias_nota tem a chave estrangeira … para projection_acade…") |

Cada uma foi restaurada e o teste voltou a passar.

**Concorrência real:** 8 criações simultâneas do mesmo rótulo de documento extra → 1 vence e 7 recebem o erro de regra; 8 criações simultâneas do mesmo código de categoria → 1 vence e 7 recebem o erro de regra.

**Atomicidade real:** com a auditoria forçada a falhar (identificador de 200 caracteres numa coluna de 80) **depois** de a linha e o cofre terem sido gravados dentro da transação, não sobra nada: nem linha, nem cofre; trocar um segredo existente mantém o cifrado antigo; remover mantém linha e cofre.

**Reconstrução real:** a completa (`TestReconstrucaoRealPreservaTabelasCRUD`) preserva as três tabelas e o cofre, e a guarda do gestor recusaria a reconstrução se a FK das categorias voltasse (provado acima).

**Não provado:** a documentação da API foi revista por leitura, sem teste automático; o gestor de projeções do servidor real não foi executado fora dos testes.

## Falha antiga que não é desta tarefa

A reexecução no mesmo banco, igual em `main` e na entrega (ver a Tarefa 138). **Segunda execução no mesmo banco, pacote entregue:** `internal/cadastros`, `internal/db`, `internal/handlers/notas`, `internal/handlers/documentos` e `internal/projections` passam; falham `cmd/server` (14 testes) e `TestIntegrationConfiguracaoSistemaDefineEAuditaDeXParaY`, **exatamente os mesmos que falham em `main` sem a mudança**. Nenhuma falha nova.

## Como aplicar / Verificação

Como na 138 (mesmo pacote, mesmos comandos), **mais**: apagar os 4 arquivos acima depois de copiar a pasta, e conferir que `ls migrations | grep ^148` não lista nada antes da cópia.

## Fora de escopo

A comunicação (`RemetenteComunicacao`, `MensagemComunicacao`): Parte 21. Uma rota para **editar** categoria de nota. Qualquer mudança no front-end (nenhuma rota mudou). A conversão de `Academia`, `Admin` e contas (2B-4), das credenciais (2B-2) e do estudante (2B-5). Remover os `Apply` de legado das categorias no agregado `Academia` (só é seguro quando a `Academia` sair do ledger, na 2B-4). Decisões sobre o catálogo de serviços (Parte 7, já feita).

## Marcar como feito

Depois dos testes: trocar `**Estado:** pendente` por `**Estado:** feito` e mover o documento para `docs/Tarefas feitas/` (mesmo nome), junto com o da outra tarefa. O script `aplicar-tarefas-138-139.sh` (ou `.ps1`) faz isso, depois de você confirmar que os testes passaram, e já faz o commit.

## Checklist

- [ ] Entregue e aplicada junto com a 138
- [ ] 4 arquivos apagados; migration 148 sem conflito
- [ ] `go test ./...` — todos `ok`
- [ ] Consultas "Antes de aplicar" feitas; contagens iguais depois do deploy
- [ ] Estado trocado para **feito** e documentos movidos

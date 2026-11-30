# Tarefa 138 — Parte 2B (2B-0): política, auditoria e portão da 2B-4 (backend)

**Estado:** pendente
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `65ddea9` (Tarefa 137, API 5.0.0, última migration 146)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório. **O mesmo pacote leva a Tarefa 139**; os números de linha deste documento são os dos arquivos entregues (estado final das duas).
**Plano:** Parte 2B, entrega 2B-0 (sem converter dados)
**Versão da API:** 5.0.0 → **5.0.1** (a mesma versão da 139)
**Ordem de deploy:** só backend; sem dependência com o `rastreio-frontend` (nenhuma rota, campo ou resposta mudou; `GET /dominis/metrics` ganha o campo `integridade`, e o front só tipa `metrics` como `Record<string, unknown>`). A migration 147 roda sozinha na subida do servidor.

---

## Contexto

A 2B-0 prepara o terreno das conversões 2B-2, 2B-4 e 2B-5 sem converter dado nenhum: (1) ajusta a política de event sourcing ao critério revisto em 2026-11-26; (2) corrige os nomes das colunas da `auditoria_crud`; (3) dá à auditoria do CRUD uma verificação global; (4) fecha a porta do ledger para senha, hash e código de verificação; (5) transforma a regra 18 em teste; (6) prova com um teste real que a 2B-4 pode tirar do ledger os eventos de academia, admin e contas; (7) decide e documenta duas questões de desenho.

## Decisões de design

1. **Política (regra 17 revista).** Admin, Secretario, Professor e Encarregado passam de "aprovados" a "pendentes da 2B-4", com todos os seus eventos (ciclo de vida, dados, permissões, vínculos e `AcaoAdminRegistrada`). Os eventos cadastrais do estudante (`DadosPessoaisAtualizados`, `DadosAcademicosAtualizados`, `TelefoneEncarregadoAlterado`, `EstudanteDocumentosCompletados`) ficam pendentes da 2B-5; a comunicação, da Parte 21; `ProfessorVinculo*` e `EncarregadoRelacaoAtualizada` passam da 2B-1 para a 2B-4 (o plano os põe em "Contas e acesso"). **O agregado `Academia` continua aprovado até a 2B-4**, porque guarda o ano letivo (prova); só os eventos de ciclo de vida, dados e NIF aplicado dela saem. As solicitações (de NIF da academia e de edição de dado crítico) e o ano letivo ficam em event sourcing. Três entregas novas (`2B-4`, `2B-5`, `Parte 21`) entram na validação do teste-guarda.
2. **`AcaoAdminRegistrada`:** o levantamento achou um único consumidor — o contador `total_acoes_realizadas` de `projection_admins`, exposto na API de admins. Nada exige o ledger; vira ação de auditoria na 2B-4 (o contador sai da `auditoria_crud` por contagem de executor, ou fica como coluna incrementada).
3. **Colunas da auditoria.** `ator_*` → `conta_*` (a conta dona da ação) e `em_nome_de_*` → `executor_*` (quem executou). **Em Go só mudam `LinhaAuditoria` e os testes:** `AuditContext.UserID/UserType` já são a conta e `AuditContext.Ator` já é o executor (o mesmo "ator" que o ledger grava em `metadata.ator_id`), então nenhum handler muda. O hash recebe os mesmos valores na mesma ordem, por isso nenhuma cadeia muda.
4. **Verificação global sem temporizador.** O Neon suspende em 5 minutos e conta horas ativas, e o projeto proíbe polling. A rotina roda **na subida e depois de uma gravação auditada, no máximo uma vez por intervalo** (padrão 24 h; `AUDITORIA_CRUD_VERIFICACAO_HORAS`; `0` desliga), isto é, só quando o banco já está acordado. Alerta: log `[SECURITY][ALERTA]` e `integridade` em `GET /dominis/metrics`. *(Interpretação minha do "rotina periódica" do plano; ver a pergunta final.)* O ledger, hoje, também não tem rotina periódica: só confere antes de reconstruir e por estudante, a pedido.
5. **Validador do ledger com legado de transição.** Hoje 8 tipos de evento carregam hash bcrypt (as criações de academia, admin, conta de pessoa e estudante, e as quatro alterações de senha). Eles ficam numa lista (`EventosComCredencialNoPayload`) que **só pode encolher**: o teste varre os structs de evento e falha se surgir um evento novo com credencial fora da lista, ou se um tipo da lista já estiver limpo. A comparação é por nome inteiro normalizado (`SenhaHash`, `senha_hash` e `senha-hash` são iguais; `DeveAlterarSenha` e `SenhaAlteradaEm` não são proibidos). O metadata nunca pode levar credencial, nem nos tipos legados. A 2B-2 esvazia a lista.
6. **Regra 18 em teste.** Interface `DeclaraTabelas` (toda projeção registrada declara as tabelas que o `Rebuild` esvazia) e `ProjecaoDeEfeito` (a exceção: `turmas`, cujo `Handle` altera `projection_turmas`). O teste lê o código-fonte (`go/ast`) de cada tipo de projeção, extrai `TRUNCATE` e `DELETE FROM` sem `WHERE` e compara com a declaração. **Achado:** `SolicitacaoServicoExtraProjection` tem `Rebuild` vazio e escreve por upsert idempotente; foi declarada sem tabelas (não alterei o comportamento).
7. **Portão da 2B-4: aberto.** Ver "Validação". A 2B-4 **não** precisa manter o evento mínimo de criação. Há dependências reais que a 2B-4 tem de respeitar (a tabela de academias continua existindo e gravada antes do estudante).
8. **Decisão: auditoria do CRUD nos endpoints atuais.** Nenhuma rota muda agora. `/eventos-estudante/:codigo` e `/eventos/:event_id` seguem lendo o ledger (identidade e trajetória do estudante). A auditoria do CRUD ganha **rota própria, só de leitura**, para administradores, quando a primeira conversão a precisar na tela (2B-4, junto do endpoint de deleções, que passa a ler as duas fontes com o mesmo contrato). Motivo: formatos e garantias diferentes (versão e cadeia por agregado no ledger; sequência por entidade na `auditoria_crud`) e o front não tem tela.
9. **Decisão: agregado do ano letivo.** Tipo `AnoLetivoAcademia`, ID determinístico derivado do ID da academia, mesmos nomes e conteúdo de evento (com o `CodigoAcademia` do momento); eventos antigos ficam congelados dentro dos streams de `Academia`, e a projeção do ano letivo consome os dois tipos. Pela regra 18 ele ganha **tabela de projeção própria**; as colunas de ano letivo saem de `projection_academias`. Nada disso é implementado agora (a 2B-4 faz); o desenho está no plano.

## O que foi atualizado e onde

**16 arquivos alterados + 8 novos** (código, migration e testes; mais os dois documentos da pasta `docs/`).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/147_auditoria_crud_conta_executor.sql` (**novo**) | — | Renomeia as 4 colunas (com guarda de idempotência) e o índice; recria `auditoria_crud_calcular_hash` (DROP + CREATE, pois não se renomeia parâmetro), `auditoria_crud_antes_de_inserir` e `verificar_cadeia_auditoria_crud`; cria `verificar_todas_cadeias_auditoria_crud()` (uma linha por entidade). Mesmos valores e mesma ordem no hash. |
| `internal/db/politica_eventsourcing.go` | cabeçalho (11), `EntregaConversao2B4/2B5/Parte21` (63), `AgregadosEventSourcingAprovados` (73), `ConversaoPendenteAgregados` (86), `EventosEventSourcingAprovados` (96; bloco Academia, 136), `ConversaoPendenteEventos` (163; blocos 2B-4 em 167, 2B-5 em 195, Parte 21 em 201), `entregasValidas` (424) | Reclassificação descrita na decisão 1; texto da regra 17 revista. (Na 139 também mudam `TabelasCRUD`, 261, e as constantes, 279.) |
| `internal/db/politica_eventsourcing_test.go` | prefixos de agregado (68), `TestPoliticaContasEAcessoSaemDoLedgerNa2B4` (110), `TestPoliticaDestinosDeEstudanteEComunicacao` (144) | Trava a classificação nova: os 26 eventos de conta e academia são pendentes da 2B-4; estudante e comunicação têm destino; identidade e trajetória continuam aprovadas. |
| `internal/db/auditoria_crud.go` | "QUEM É QUEM" (52), `Auditor` (86), `NovoAuditor` (96), `INSERT` (129), `notifyAuditoriaWritten` (242), `LinhaAuditoria` (247), `ListarAuditoria` (267) | Colunas e campos novos (`ContaID`, `ContaTipo`, `ExecutorID`, `ExecutorTipo`; JSON `conta_*` e `executor_*`); gancho depois do commit. |
| `internal/db/repository.go` | `AuditContext.Ator` (57) | Só o comentário: `UserID/UserType` = conta, `Ator` = executor. |
| `internal/db/auditoria_verificacao.go` (**novo**) | `CadeiaAuditoriaQuebrada` (35), `VerificarTodasCadeiasAuditoria` (60), `VerificadorAuditoria` (92), `Notificar` (122), `SetAuditoriaWriteHook` (207) | Verificação global e verificador com intervalo, alerta e callback de métricas. |
| `internal/db/ledger_validador.go` (**novo**) | `camposProibidosLedger` (38), `EventosComCredencialNoPayload` (52), `ValidarEventoParaLedger` (108) | Validador da regra 19. |
| `internal/db/event_store.go` | `appendDirect` (60), `AppendTx` (104) | Chamam o validador antes do `INSERT`. São os dois únicos `INSERT INTO spuri_ledger` do código. |
| `internal/monitoring/metrics.go` | `IntegrityStatus` (30), `RecordIntegrity` (39), `GetSnapshot` (129) | Campo `integridade` em `GET /dominis/metrics`. |
| `internal/projections/tabelas_declaradas.go` (**novo**) | `DeclaraTabelas` (26), `ProjecaoDeEfeito` (33), declarações por projeção, `TurmasProjection` (98) | Regra 18. |
| `internal/projections/manager.go` | `UnregisterProjection` (108), `RegisteredProjections` (793) | Acessores para os testes (o registro e a ordem de reconstrução não mudam nesta tarefa). |
| `cmd/server/projecoes_tabelas_test.go` (**novo**) | 4 testes (53, 63, 179, 200) | Regra 18. Rodam sem banco, sobre a lista real de `registrarProjecoes`. |
| `cmd/server/portao_2b4_integration_test.go` (**novo**) | `montarCenarioPortao` (60), teste do portão (291) | Portão da 2B-4 (descrito em "Validação"). |
| `internal/db/auditoria_verificacao_test.go` (**novo**) | 8 testes (44 a 272) | Colunas novas, migration idempotente com cadeia válida, verificação global, verificador (intervalo, desligado, alerta, banco fora do ar), gancho só no commit. |
| `internal/db/ledger_validador_test.go` (**novo**) | 7 testes (28 a 321) | Recusa e aceitação de campos, legado de transição, reflexão sobre os eventos reais, varredura `go/ast` de todos os structs de evento e a porta de verdade, **num banco isolado** (ver "Falha antiga"). |
| `internal/db/auditoria_crud_test.go` | `TestAuditoriaCrudDetectaAdulteracao` | Passa a apagar a cadeia adulterada de propósito ao terminar (antes ela ficava para sempre no banco de teste e a verificação global a acusaria). Campos novos. |
| `cmd/server/contas_integration_test.go`, `internal/cadastros/repo_integration_test.go`, `internal/cadastros/turmas_integration_test.go` | asserts da auditoria | Campos novos (`ContaID`, `ExecutorID`...). |
| `.env.example`, `Dockerfile`, `Documentação da API.md`, `docs/Planos de Atualização/Plano de Atualizações 1.md` | ver a Tarefa 139 (a versão e a tabela de versões são compartilhadas) | Variável `AUDITORIA_CRUD_VERIFICACAO_HORAS`; `integridade` na seção 16.5; plano (2B-0 feita, decisões, resultado do portão, regras 18 e 19). |

**Contrato HTTP:** só `GET /dominis/metrics`, com o campo novo `metrics.integridade.auditoria_crud` (`ok`, `detalhe`, `verificados`, `quebrados`, `verificado_em`); vazio até a primeira verificação.

## Validação realizada

**Ambiente:** Go 1.24.13 (pacote conda-forge; `go.dev` e `proxy.golang.org` não respondem neste sandbox), PostgreSQL 16 (Ubuntu 24). Os módulos com endereço próprio (`golang.org/x/*`, `google.golang.org/protobuf`, `gopkg.in/yaml.v3`, `go.opentelemetry.io/*`) vieram dos espelhos no GitHub, **nas mesmas versões do `go.mod`**, por um `go.mod` de teste fora do repositório (o `go.mod` e o `go.sum` entregues não mudam). Banco novo por execução, `SPURI_RUN_DB_INTEGRITY_TESTS=1` e `RUN_POSTGRES_INTEGRATION=1`.

**Base (`main` @ `65ddea9`, sem mudança):** `go test -p 1 -v ./...` — 29 pacotes `ok`; 880 testes de nível superior passam (mais 409 subtestes), 2 pulados, 0 falhas.

**Com a Tarefa 138 sozinha** (cópia congelada antes de começar a 139): `go test -p 1 ./...` — 29 pacotes `ok`, 0 falhas. **Estado final (138 + 139):** ver a Tarefa 139 (913 testes, 0 falhas).

**Renome das colunas sobre dados reais do esquema antigo:** banco com as migrations até a 146 e **72 cadeias de auditoria (179 linhas)** geradas pelos testes de `main`. Depois da 147: as 72 cadeias têm **a mesma validade de antes** (71 íntegras; a 72ª é a adulteração proposital que o teste antigo deixava no banco); o md5 do conjunto de (hash, sequência, id) é **idêntico**; colunas `conta_id`/`executor_id` existem e `ator_id`/`em_nome_de_id` não. A migration roda duas vezes sem erro (`TestMigration147IdempotenteEMantemAsCadeiasValidas`, que também continua a cadeia com uma linha nova).

**Portão da 2B-4 (resultado):** o cenário tem duas academias, admin, secretário, professor com vínculo, encarregado com educando, estudante, nota e falta. No banco B o ledger é o mesmo **sem os 10 eventos da 2B-4** (5 eventos ficam; o hash do ledger é refeito e o `recorded_at` original é mantido) e as tabelas de academias, admins e contas, mais as CRUD, são copiadas como a 2B-4 as deixa. **24 tabelas de 15 projeções reconstroem idênticas.** Controle negativo: sem as linhas de `projection_academias` a reconstrução de estudantes falha ("academia 'T…' ainda não disponível na projeção") — é a dependência real. Controle de determinismo: duas reconstruções em A dão a mesma foto (a foto ignora carimbos de manutenção e chaves de sequência).

**Ciclos reverter → falhar → restaurar (cópia isolada, cada mutação confirmada como aplicada):**

| Regra desfeita | Teste que falhou |
| --- | --- |
| `AdminCriado` de volta à lista aprovada | `TestPoliticaContasEAcessoSaemDoLedgerNa2B4` e `TestPoliticaAgregadoPendenteNaoTemEventoAprovado` |
| Tipo de evento novo na whitelist sem classificação | `TestPoliticaEventSourcingRespeitadaPeloCodigo`, `TestPoliticaClassificaTodaWhitelistExatamenteUmaVez`, `TestPoliticaGuardaReprovaTipoNovoForaDaLista` |
| Validador fora de `AppendTx` | `TestLedgerRecusaHashNosDoisINSERT` ("AppendTx: err = nil") |
| `AdminCriado` fora da lista de legado | `TestNenhumEventoNovoCarregaCredencial` e `TestReflexaoAchaOHashNosEventosReais` |
| Struct de evento novo com `SenhaHash` | `TestNenhumEventoNovoCarregaCredencial` |
| Projeção declara tabela CRUD | `TestNenhumaProjecaoReconstruivelDeclaraTabelaCRUD` e `TestDeclaracaoDeTabelasBateComOCodigoDoRebuild` |
| `Rebuild` com `DELETE FROM projection_cursos` | `TestNenhumRebuildEsvaziaTabelaCRUDNoCodigo` e `TestDeclaracaoDeTabelasBateComOCodigoDoRebuild` |
| Ordem do hash trocada na migration 147 | `TestMigration147IdempotenteEMantemAsCadeiasValidas` ("Hash inválido na sequência 1") |
| Verificador ignora o intervalo | `TestVerificadorRodaUmaVezPorIntervalo` ("verificações = 2, queria 1") |
| Criação do estudante também sai do ledger | `TestPortaoDa2B4…` ("PORTÃO FECHADO": estudantes, vínculos, faltas e notas deixam de reconstruir) |

Cada uma foi restaurada e o teste voltou a passar.

**Não provado:** a verificação automática na subida do servidor real (o `main` não é executado nos testes); o que se prova é o `Verificador`, o gancho e a leitura da variável. O alerta é só o log e a métrica; não há notificação externa.

## Falha antiga que não é desta tarefa

1. **Reexecutar a suíte no mesmo banco falha em `main` e na entrega, do mesmo jeito.** Na segunda execução sobre o banco da primeira, 14 testes de `cmd/server` (`TestHTTPIntegrationCorrigirNotaEFalta`, `TestIntegrationRebuildNotasEFaltasMantemRegistrosCorrigidos` e `TestFaltasPeriodo02` a `13`) e `TestIntegrationConfiguracaoSistemaDefineEAuditaDeXParaY` (o admin FPP é único: `idx_bootstrap_fpp_unique`) falham; medido nos dois, **o conjunto é idêntico** (`main` sem a mudança e o pacote entregue). Numa execução anterior, em banco com restos de execuções interrompidas, falharam também 5 testes `TestIntegrationConsultarCobrancasEstudante*` (chave duplicada em `projection_estudantes`). Com banco novo, tudo passa; use banco novo por execução.
2. `TestAuditoriaCrudDetectaAdulteracao` deixava uma cadeia adulterada no banco de teste; esta tarefa o corrige (ver tabela).
3. **O `Dockerfile` compila só `cmd/server/main.go`** (`go build cmd/server/main.go`): código novo do `package main` em outro arquivo compila no `go build ./...` e quebra a imagem ("undefined: initVerificacaoAuditoria"). A primeira versão do pacote errou isso e foi corrigida; agora o código novo está no `main.go` e a verificação inclui o build exatamente como o `Dockerfile` o faz.
4. **Lição desta tarefa:** um evento de teste gravado no ledger compartilhado nunca sai (é imutável) e quebra reconstruções de outros pacotes; a primeira versão de um teste meu fez isso e foi corrigida (o teste da porta do ledger usa banco isolado).

## Como aplicar

1. **Confirme que a base não mudou** (os 35 arquivos que o pacote substitui ou apaga; os 18 novos não existem em `main`). Saída vazia = pode substituir; se aparecer algum arquivo, ele mudou depois da base: não substitua e avise. (Em 2026-11-29 o `main` era idêntico à base.)

```bash
git fetch origin && git diff --stat 65ddea9 origin/main -- ".env.example" "Dockerfile" "Documentação da API.md" "cmd/server/contas_integration_test.go" "cmd/server/main.go" "cmd/server/rebuild_crud_integration_test.go" "docs/Planos de Atualização/Plano de Atualizações 1.md" "internal/cadastros/erros.go" "internal/cadastros/repo_integration_test.go" "internal/cadastros/turmas_integration_test.go" "internal/db/auditoria_crud.go" "internal/db/auditoria_crud_test.go" "internal/db/event_store.go" "internal/db/politica_eventsourcing.go" "internal/db/politica_eventsourcing_test.go" "internal/db/repository.go" "internal/db/safe_queries.go" "internal/domain/aggregates/academia_categorias_nota.go" "internal/domain/aggregates/aggregate.go" "internal/domain/aggregates/identificadores_test.go" "internal/handlers/administradores/configuracao_sistema_handlers.go" "internal/handlers/administradores/configuracao_sistema_integration_test.go" "internal/handlers/documentos/documento_extra_handlers.go" "internal/handlers/notas/notas_handlers.go" "internal/monitoring/metrics.go" "internal/projections/categorias_nota_projection.go" "internal/projections/configuracao_sistema_projection.go" "internal/projections/documento_extra_projection.go" "internal/projections/manager.go" "internal/projections/manager_rebuild_test.go" "internal/services/configuracao_sistema_service.go" "internal/domain/aggregates/configuracao_sistema.go" "internal/domain/aggregates/documento_extra.go" "internal/domain/aggregates/documento_extra_test.go" "internal/projections/categorias_nota_projection_test.go"
```

   Conferência mais larga, do repositório todo: `git diff --stat 65ddea9 origin/main`.
2. **Copie** a pasta `rastreio-backend/` para a raiz, mantendo os caminhos, **e apague os 4 arquivos da lista da Tarefa 139** (são da 139, mas vão no mesmo pacote).
3. `ls migrations | grep -E "^14[78]"` não deve listar nada antes da cópia (conflito de número).
4. **Verifique** (abaixo) e **marque como feito**.

**Atalho:** `aplicar-tarefas-138-139.sh` (bash) ou `aplicar-tarefas-138-139.ps1` (PowerShell) fazem os passos 1 a 4, apagam os 4 arquivos, rodam `gofmt`, `build` e `vet`, pedem confirmação dos testes, marcam as tarefas como feitas, movem os documentos e fazem o commit. Não há arquivo renomeado nem movido no código.

## Verificação

```bash
gofmt -l .
go build ./...
CGO_ENABLED=0 go build -o /tmp/spuri cmd/server/main.go   # igual ao Dockerfile
go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 JWT_SECRET=... DATABASE_URL=postgres://... go test -p 1 ./...
```

Esperado: `gofmt` vazio; build e vet limpos; todos `ok`. O teste do portão e o do ledger criam bancos descartáveis (precisam de permissão para `CREATE DATABASE`; sem ela, são pulados). `-p 1` evita pacotes disputando o mesmo banco.

## Fora de escopo

Qualquer conversão de dado (2B-2, 2B-4, 2B-5; a Parte 21 converte a comunicação). Criar a rota própria de leitura da auditoria do CRUD (decisão 8: fica para a 2B-4). Implementar o agregado `AnoLetivoAcademia` (decisão 9: 2B-4). Esvaziar `EventosComCredencialNoPayload` (2B-2). Notificação externa do alerta de cadeia quebrada. Mudanças no front-end (a próxima tarefa do `rastreio-frontend` continua a 44).

## Marcar como feito

Depois dos testes: trocar `**Estado:** pendente` por `**Estado:** feito` e mover o documento para `docs/Tarefas feitas/` (mesmo nome), junto com o da outra tarefa. O script `aplicar-tarefas-138-139.sh` (ou `.ps1`) faz isso, depois de você confirmar que os testes passaram, e já faz o commit.

## Checklist

- [ ] Base conferida
- [ ] Pacote copiado, 4 arquivos apagados (lista da 139), migration 147 sem conflito
- [ ] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [ ] `go test ./...` — todos `ok`
- [ ] `GET /dominis/metrics` mostra `integridade.auditoria_crud` depois da subida
- [ ] Estado trocado para **feito** e documento movido

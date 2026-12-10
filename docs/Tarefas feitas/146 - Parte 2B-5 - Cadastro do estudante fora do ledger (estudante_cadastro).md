# Tarefa 146 — (feito) Parte 2B-5: cadastro do estudante fora do ledger (`estudante_cadastro`) (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `71da28b` (Tarefa 145). `git fetch` feito antes de entregar: `origin/main` continuava em `71da28b`.
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** nenhuma dependência com a Tarefa 50 do `rastreio-frontend` (o contrato da API não muda). Se for aplicar as duas, qualquer ordem; o backend é o que tem migration.

---

## Contexto

Entrega **2B-5** da Parte 2B (Plano de Atualizações 1): o cadastro do estudante deixa de viver no ledger e na projeção reconstruível e passa para uma tabela própria, com auditoria. O evento de criação do estudante passa a levar só identidade e vínculo.

Levantamento no código (`main` @ `71da28b`):

- O que o estudante tem de "cadastro" é **só contato**: e-mail, telefone, telefone do encarregado e a verificação dos dois telefones. **Não há endereço nem outro dado cadastral** no estudante (endereço só existe na academia). Era o que `EstudanteCriadoComVinculo`, `DadosPessoaisAtualizados` e `TelefoneEncarregadoAlterado` levavam e o que `projection_estudantes` guardava em 5 colunas.
- `AtualizarDadosPessoais` **só aceita contato**: nome, BI, BI do encarregado e data de nascimento já eram recusados ali e têm eventos próprios (`NomeEstudanteAlteradoPorSolicitacao`, `BilheteIdentidade…`, etc.), que ficam. Por isso `DadosPessoaisAtualizados` inteiro pôde ser convertido.
- `DadosAcademicosAtualizados` (ano e curso) **não é chamado por nenhum código de produção**, só por teste.

## Decisões de design

1. **Mesmo molde das credenciais (2B-2).** O agregado `Estudante` continua decidindo as regras (telefones diferentes, e-mail bloqueado com 2FA ativo), mas os comandos de contato registram uma `CadastroOp` em vez de levantar evento. O repositório grava as operações pendentes **na mesma transação** dos eventos, com a auditoria, e o `Load` hidrata o contato (campos `json:"-"`: nunca entram em evento nem em snapshot). Regra 18 respeitada: nenhuma projeção reconstruível escreve nesta tabela.
2. **Tabela `estudante_cadastro` sem chave estrangeira** e em `db.TabelasCRUD` (regra 18/19: o `Rebuild` da projeção apaga e recria `projection_estudantes`; uma chave estrangeira com `CASCADE` esvaziaria o cadastro). Mantém as duas constraints que a projeção tinha (ao menos um telefone; telefones diferentes).
3. **Auditoria só com os nomes dos campos**, nunca os valores: e-mail e telefone são dados pessoais.
4. **`DadosPessoaisAtualizados` e `TelefoneEncarregadoAlterado` viram `EventosConvertidosHistoricos`**: continuam legíveis no ledger antigo (o replay ignora o contato) e a validação do ledger recusa gravá-los de novo.
5. **Decisão pedida pelo plano:** `EstudanteDocumentosCompletados` **fica em event sourcing** (muda o status de `pendente_documentos` para `ativo` e acrescenta os documentos de identidade da matrícula, que são prova). `DadosAcademicosAtualizados` **também fica** (ano e curso são trajetória). Os dois passam para a lista aprovada e saem da lista de pendentes.
6. **Leituras: join, não view.** Cada consulta que lia o contato de `projection_estudantes` passou a usar `db.JoinCadastroEstudante` (LATERAL, alias `cad`). O login por e-mail e a recuperação de senha consultam `estudante_cadastro` pelo índice do e-mail em vez de varrer a projeção. As duas views existentes foram recriadas.
7. **Efeito aceito:** alterar só o contato já não incrementa `version` nem muda `updated_at` do estudante na projeção (não há evento). Nenhum consumidor encontrado depende disso.

## O que foi atualizado e onde

**22 arquivos alterados + 7 novos** (`migrations/155_estudante_cadastro.sql`, `internal/db/estudante_cadastro.go`, `internal/domain/aggregates/cadastro_estudante.go`, 3 arquivos de teste novos e este documento).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/155_estudante_cadastro.sql` (**novo**) | — | Cria `estudante_cadastro` (PK `estudante_id`, sem FK, 2 constraints, índice parcial do e-mail); copia o contato de `projection_estudantes`; remove as 5 colunas de lá; recria `v_estudantes_com_cursos` e `v_estudante_completo` lendo da tabela nova. Idempotente. |
| `internal/domain/aggregates/cadastro_estudante.go` (**novo**) | `CadastroOp` (linha 41), `EstadoCadastroEstudante` (53), `CadastroEstudanteCarregavel` (64), `levantarCadastro` (74) | Operação de cadastro, estado de contato e interface que o repositório usa. |
| `internal/domain/aggregates/aggregate.go` | `BaseAggregate` (linha 43) | Campo `cadOps`. |
| `internal/domain/aggregates/estudante.go` | struct `Estudante` (25) | Campos de contato passam a `json:"-"`. |
| | `EstudanteCriadoComVinculoEvent` (153) | Sem e-mail, telefones e verificações. |
| | criação (566) | Registra `CadOpCriar` com o contato em vez de pô-lo no evento. |
| | `CarregarCadastro` (612) | Preenche o estado a partir de `estudante_cadastro`. |
| | `AtualizarDadosPessoais` (647), `aplicarContato` (736) | Contato vira `CadastroOp` (`CadOpContato`), sem evento; a perda de verificação do e-mail continua como `CredOpEmailInvalidado`. |
| | `AlterarTelefoneEncarregado` (1469) | Idem, sem evento. |
| | `applyDadosPessoaisAtualizados` (1306) | Ignora o contato de eventos antigos. |
| `internal/db/estudante_cadastro.go` (**novo**) | `TabelaEstudanteCadastro` (31), `ObterCadastroEstudante` (54), `hidratarCadastro` (78), `persistirCadastroTx` (109), `aplicarCadastroOp` (127), `JoinCadastroEstudante` (187) | Leitura, gravação com auditoria (só nomes dos campos) e o join das leituras. |
| `internal/db/repository.go` | `Load` (170); `Save` (230), `SaveWithAudit` (332), `SaveManyWithAudit` (415) | Hidrata o contato; grava e limpa as operações de cadastro na mesma transação; as condições de "nada a gravar" (186, 284, 371) consideram o cadastro. |
| `internal/db/politica_eventsourcing.go` | lista aprovada (127), comentário (153), convertidos (219), `TabelasCRUD` (314–315) | `EstudanteDocumentosCompletados` e `DadosAcademicosAtualizados` aprovados; `DadosPessoaisAtualizados` e `TelefoneEncarregadoAlterado` convertidos; `estudante_cadastro` em `TabelasCRUD`; a 2B-5 sai dos pendentes. |
| `internal/projections/estudante_projection.go` | `handleEstudanteCriadoComVinculo` (221) | `INSERT` sem as colunas de contato (placeholders renumerados). |
| | `handleDadosPessoaisAtualizados` (677) | Sem contato. |
| | `estudanteCols` (1040), `GetByEmail` (1103), `GetAuthByIdentificador` (1251) | Contato lido de `cad`; e-mail pesquisado em `estudante_cadastro`. |
| `internal/handlers/estudantes/estudante_handlers.go` | listagem (488), busca livre (615), joins (681) | `cad.email`, `cad.telefone`; o join entra no trecho comum da contagem e da página. |
| `internal/handlers/autenticacao/auth_email_handlers.go` | 202, 319 | E-mail do estudante lido do cadastro. |
| `internal/handlers/autenticacao/dois_fatores_handlers.go` | 100 | Idem. |
| `internal/services/contato_estudante.go` | 143 | Telefone e e-mail do estudante lidos do cadastro. |
| `internal/handlers/testsupport/servicosextras_helpers.go` | 37 | Semente do estudante grava o contato no cadastro. |
| `internal/db/politica_eventsourcing_test.go` | 229 | Novas expectativas da política (convertidos, aprovados, nada pendente da 2B-5). |
| `internal/db/credenciais_conta_integration_test.go` | 322 | O teste da migration 153 reconstitui as colunas de contato que a 155 removeu. |
| `internal/db/estudante_cadastro_migration_test.go` (**novo**) | `TestMigration155…` | Migration sobre dados reais, duas execuções, views, constraints. |
| `internal/domain/aggregates/cadastro_estudante_test.go` (**novo**) | 5 testes | Evento sem contato (reflexão e JSON), `CadastroOp`, sem evento, regra de telefones iguais. |
| `internal/handlers/estudantes/estudante_cadastro_integration_test.go` (**novo**) | 5 testes | Criação fora do ledger, atomicidade, contato sem evento + `Rebuild`, estrutura, evento antigo. |
| 6 testes de integração que inseriam contato na projeção | `nivel_escolar_…`, `estudantes_listagem_vinculo_…`, `estudantes_busca_livre_…`, `dois_fatores_…`, `financeiro_cobrancas_estudante_…`, `modulos/servico_…` | Semeiam o contato em `estudante_cadastro`. |
| `Documentação da API.md` | cabeçalho, tabela 1.2, seção 8, lista de projeções | **7.0.3**; notas da 2B-5. |
| `Dockerfile` | `LABEL version` (50) | `7.0.3`. |
| `CLAUDE.md` | seção 2 (modelo híbrido), seção 6 | Contato do estudante em `estudante_cadastro`; como é gravado. |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | atualização de 2026-12-09, item 16, tabela de partes, Parte 2B, entrega 2B-5, registro de andamento | 2B-5 feita; a 2B fica feita, exceto a 2B-3 (condicional). |

**Contrato da API:** sem mudança de rotas, campos, permissões ou respostas → **7.0.3 (PATCH)**, pelo precedente da 7.0.1 e 7.0.2.

## Validação realizada

**Ambiente:** Go **1.22.2** e PostgreSQL **16.15**. O ambiente não alcança o proxy de módulos Go, então a validação foi feita numa **cópia** com `go.mod` ajustado (Go 1.22; `golang.org/x/*`, `google.golang.org/protobuf`, `gopkg.in/yaml.v3` e `filippo.io/edwards25519` trocados por espelhos do GitHub; `go-mega` clonado localmente; requires do OpenTelemetry removidos) e com `t.Context()` (Go 1.24) trocado por `context.Background()` nos testes, só na cópia. **O `go.mod` do repositório não foi tocado.** O CI (Go 1.24.12) é quem confirma. Testes de integração ligados (`RUN_POSTGRES_INTEGRATION=1`, `SPURI_RUN_DB_INTEGRITY_TESTS=1`), com o banco recriado antes de cada pacote.

**Baseline de `main` @ `71da28b`, antes de qualquer mudança:** todos os pacotes passaram, **exceto** `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` (`internal/projections`).

**Com a mudança:**

```
gofmt -l .        → (vazio)
go build ./...    → ok
go vet ./...      → limpo
go test (40 pacotes, um a um, banco recriado antes de cada) → todos ok,
  exceto a mesma falha antiga de internal/projections
  (db 19.9s, finance 12.7s, cmd/server ok, handlers/* ok)
```

**Clone novo de `main` @ `71da28b` com a pasta `rastreio-backend/` copiada por cima** (29 arquivos): `gofmt -l .` vazio, `go build` e `go vet` limpos; `aggregates`, `db`, `handlers/estudantes`, `handlers/autenticacao`, `modulos` e `cmd/server` passaram.

**Testes novos, todos executados (não saltados):**
`TestEstudanteCadastroCriacaoContatoForaDoLedger`, `TestEstudanteCadastroFalhaNoCadastroDesfazOEvento`, `TestEstudanteContatoAtualizadoSemEventoESobreviveAoRebuild`, `TestEstudanteCadastroEstruturaDoBanco`, `TestEstudanteCadastroEventoAntigoComContatoEhLidoEIgnorado`, `TestMigration155CopiaContatoRemoveColunasERecriaViews`, `TestEventoDeCriacaoDoEstudanteNaoTemCampoDeContato`, `TestCriacaoDoEstudanteRegistraCadastroEmVezDeLevarContatoNoEvento`, `TestAtualizarDadosPessoaisRegistraCadastroSemLevantarEvento`, `TestAlterarTelefoneEncarregadoRegistraCadastroSemEvento`, `TestAtualizarDadosPessoaisRecusaTelefonesIguais`.

**Reverter → falhar → restaurar** (feito na cópia de build; o código entregue é o restaurado):

| Regra desfeita | Testes que falharam |
| --- | --- |
| `SaveWithAudit` deixa de gravar o cadastro | `CriacaoContatoForaDoLedger`, `FalhaNoCadastroDesfazOEvento`, `ContatoAtualizadoSemEventoESobreviveAoRebuild`, `EstruturaDoBanco` |
| O telefone alterado deixa de perder a verificação | `ContatoAtualizadoSemEventoESobreviveAoRebuild` ("o telefone alterado deveria perder a verificação") |

Os outros testes novos **não** foram desfeitos um a um.

## Falha antiga que não é desta tarefa

`TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` (`internal/projections`) já falha em `main` @ `71da28b` neste ambiente, antes da mudança. A causa não foi investigada (pode depender de dado de bootstrap do ambiente). Não é afetada por esta tarefa.

## Como aplicar

1. **Confirme que a base não mudou:** `git fetch origin && git diff --stat 71da28b origin/main` (vazio = pode substituir). Antes de aplicar, `ls migrations | tail -2` deve terminar em `154_…`: a **155** é desta tarefa.
2. **Copie** a pasta `rastreio-backend/` por cima da raiz do repositório, mantendo os caminhos.
3. **Verifique** (abaixo) e faça o commit/push com o bloco de comandos entregue.
4. **Deploy:** a migration 155 roda sozinha no início do servidor. Ela copia o contato e **remove as 5 colunas** de `projection_estudantes`; **não há volta sem restaurar um backup**. Faça backup antes. Durante o deploy, uma instância antiga ainda no ar falharia ao ler contato do estudante: não rode duas versões ao mesmo tempo.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=postgres://… go test -p 1 ./...
```

Esperado: `gofmt` vazio; `build` e `vet` limpos; testes todos ok (confira se `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` também falha no seu ambiente em `main`: é a falha antiga). Os `TestEstudante…` e `TestMigration155…` só correm de verdade com PostgreSQL de teste descartável.

## Fora de escopo

- Fechar a rota pública de cadastro de academia no backend (decisão: continua aberta por enquanto).
- Endereço do estudante (não existe no código).
- Remover os tipos de evento `DadosPessoaisAtualizadosEvent` e `TelefoneEncarregadoAlteradoEvent` e o código de replay: ficam para ler o ledger antigo (candidato à limpeza do item 5 da seção 6 do `CLAUDE.md`).
- `version`/`updated_at` do estudante refletirem alterações de contato.
- Comunicação (Parte 21) e 2B-3 (condicional, depende da Parte 8).
- Frontend: nenhuma mudança necessária (Tarefa 50 do `rastreio-frontend` é independente).

## Checklist

- [x] Base conferida (`origin/main` = `71da28b`)
- [x] Arquivos copiados (22 alterados, 7 novos); migration 155 sem conflito de número
- [x] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [x] Suíte completa passando, exceto a falha antiga documentada

## Resultado

Implementada a 2B-5. O contato do estudante vive em `estudante_cadastro`, gravado na mesma transação do restante, com auditoria só dos nomes dos campos; o evento de criação leva só identidade e vínculo; `DadosPessoaisAtualizados` e `TelefoneEncarregadoAlterado` são históricos; `EstudanteDocumentosCompletados` e `DadosAcademicosAtualizados` ficam em event sourcing. O `Rebuild` da projeção do estudante não apaga o contato (provado). Desvio do plano: não há endereço a mover, e a validação foi em Go 1.22 numa cópia com `go.mod` ajustado (o CI com 1.24 confirma).

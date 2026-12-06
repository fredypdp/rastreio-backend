# Tarefa 144 — (feito) Parte 2B, entrega 2B-2 — Credenciais fora do ledger: `credenciais_conta` (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `19f6b9c` (Tarefa 143). A origem **não pôde ser consultada de novo no fim** (o `git fetch` e a API do GitHub recusaram o acesso): confira a divergência com o comando de "Como aplicar" antes de substituir.
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório (zip)
**Ordem de deploy:** **nenhuma dependência com o `rastreio-frontend`**: rotas, campos, permissões e respostas não mudam, e esta tarefa não tem par no front-end. Qualquer ordem; o back-end pode ir sozinho. **Efeito operacional ao subir:** o admin FPP existente passa a ser obrigado a trocar a senha no primeiro acesso e as sessões dele caem (ver "Decisões de design", item 6).

---

## Contexto

Plano de Atualizações 1, Parte 2B, **entrega 2B-2** (regra 19: hash de senha, senha temporária e código de verificação nunca entram em evento, em payload de auditoria nem em log). Antes desta tarefa o hash bcrypt estava em 8 tipos de evento do ledger (as criações de academia, admin, conta de pessoa e estudante e as quatro alterações de senha) e as flags de credencial (`deve_alterar_senha`, `sessoes_validas_desde`, 2FA, e-mail verificado) eram colunas das quatro tabelas de conta, reconstruídas a partir de eventos. O ledger é imutável: um segredo gravado nele não sai mais.

Pedido de 2026-12-06: implementar **só** a 2B-2. Os demais itens do pedido (os dois `CLAUDE.md` e o erro da página de assinatura no front-end) foram para a **Parte 29** do plano.

## Decisões de design

1. **Tabela única `credenciais_conta`** (migration 153): chave `(conta_tipo, conta_id)`, com `conta_tipo` em `estudante`, `academia`, `admin`, `secretario`, `professor` e `encarregado`. Guarda `senha_hash`, `deve_alterar_senha`, `sessoes_validas_desde`, `dois_fatores_ativo`, `email_verificado` e `senha_alterada_em`. É tabela CRUD (`db.TabelasCRUD`), **sem chave estrangeira** para projeções (uma reconstrução com `TRUNCATE … CASCADE` nunca a esvazia).
2. **Os comandos de credencial continuam nos agregados** (aprovado por você em 2026-12-06): `DefinirSenhaTemporaria`, `AlterarSenha`, `VerificarEmail`, `AtivarDoisFatores`, `DesativarDoisFatores` e a troca de e-mail em `AtualizarDados`. Eles seguem aplicando as regras (2FA só com e-mail verificado; troca de e-mail bloqueada com 2FA ativo), mas em vez de levantar evento registram uma **`CredencialOp`** pendente. A alternativa (cada handler chamar um repositório de credenciais) tocaria bem mais arquivos e foi descartada.
3. **Gancho de transação no repositório:** `AggregateRepository` grava as operações pendentes **na mesma transação** dos eventos, em `Save`, `SaveWithAudit` e `SaveManyWithAudit`, e as limpa depois do commit. Uma gravação só com operações (sem evento) é válida e não aciona a projeção. Se a gravação da credencial falha, o evento também não entra.
4. **`Load` preenche o estado de credencial** (campos `json:"-"`, fora de snapshot e de evento) lendo `credenciais_conta`. Conta sem linha fica com estado zerado; **atualizar** credencial de conta sem linha é erro (não é no-op).
5. **Auditoria sem o hash:** cada operação grava uma linha em `auditoria_crud` (entidade `CredenciaisConta`) com a ação, o motivo e as flags. O hash nunca vai para a auditoria (e o trigger da `auditoria_crud` já recusaria).
6. **Troca de senha do FPP forçada:** o hash do admin FPP já está em `AdminCriado` no ledger de produção e não pode ser apagado. A migration liga `deve_alterar_senha` e derruba as sessões dele; o hash antigo fica inútil depois da troca.
7. **Os 9 tipos de evento de credencial ficam congelados** (`EventosConvertidosHistoricos`), não apagados: o FPP é real e os tem no ledger. O replay os aceita e ignora; `ValidarEventoParaLedger` recusa gravá-los (`ErrLedgerTipoConvertido`). Os eventos de criação perdem o campo do hash e a lista de transição `EventosComCredencialNoPayload` fica **vazia**.
8. **Leituras:** as consultas passaram a anexar as credenciais com `db.JoinCredenciais*` (um `LEFT JOIN LATERAL`) ou com subconsulta, mantendo os mesmos campos nas respostas.
9. **Views:** `v_estudante_completo` e `v_estudantes_com_cursos` vazavam `senha_hash` e dependiam das colunas que saem; ninguém as consulta no código; foram recriadas sem as colunas de credencial.

## O que foi atualizado e onde

**57 arquivos alterados (30 de código, 3 de documentação e Dockerfile, 24 de teste), 4 novos de código e migration, 1 documento novo (este) e 4 apagados.**

### Banco

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/153_credenciais_conta.sql` (**novo**) | — | Cria `credenciais_conta` e o índice por `conta_id`; copia as colunas das 4 tabelas de conta (a de contas de pessoa usa o próprio `tipo`); liga `deve_alterar_senha` e derruba as sessões do admin FPP; apaga as 2 views, remove as 5 colunas de cada uma das 4 tabelas e recria as views sem credencial. Idempotente (as cópias só rodam se as colunas ainda existem). |

### Agregados (`internal/domain/aggregates`)

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `credenciais.go` (**novo**) | tipos `CredencialOp`, `EstadoCredenciais`, `CredenciaisCarregaveis`; constantes `CredConta*` e `CredOp*` (linhas 1–125) | Operações de credencial pendentes, estado carregado e a interface que o repositório usa; `ValidarAtivacaoDoisFatores` e `ValidarDesativacaoDoisFatores` exportam a regra única do 2FA. |
| `aggregate.go` | `BaseAggregate` (linha 36) | Campo `credOps` (as operações pendentes, nunca vão ao ledger). |
| `admin.go` | struct (linha 35); `Apply` (79); `Criar` (139); `TipoConta`/`CarregarCredenciais` (146); `VerificarEmail` (158); 2FA (169, 179); `AtualizarDados` (309); `DefinirSenhaTemporaria` (350); `AlterarSenha` (365) | Estado de credencial transitório; `Criar` registra `CredOpCriar` e o evento sai sem hash; comandos viram operações; troca de e-mail registra `CredOpEmailInvalidado`; `Apply` aceita e ignora os eventos legados; removidos `AdminSenhaAlteradaEvent`, `applyEmailVerificado` e `applyAdminSenhaAlterada`. |
| `academia.go` | struct; `Apply` (112); `Criar` (219); `TipoConta` (257); `AtualizarDados` (419) | Mesma adaptação; removidos `AcademiaSenhaAlteradaEvent` e seus `apply`. |
| `conta_pessoa.go` | struct; `Apply` (264); `Criar` (291); `TipoConta` (318, devolve o próprio `Tipo`); `AtualizarDados` (423) | Mesma adaptação; removido `ContaPessoaSenhaAlteradaEvent`. |
| `estudante.go` | struct; `Apply` (132); `CriarComVinculo*` (565); `TipoConta` (602); `AtualizarDadosPessoais` (725) | Mesma adaptação; removidos `SenhaAlteradaEvent` e `EmailVerificadoEstudanteEvent`. |
| `senha_temporaria.go`, `dois_fatores.go` | comentários e tipos | Saem `SenhaTemporariaDefinidaEvent`, `DoisFatoresAtivadosEvent` e `DoisFatoresDesativadosEvent`; ficam os motivos, as mensagens de erro e as regras. |
| `sistema_config.go` | **apagado** | Só tinha `EmailVerificadoEvent`. |

### Repositório e política do ledger (`internal/db`)

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `credenciais_conta.go` (**novo**) | `hidratarCredenciais`, `persistirCredenciaisTx`, `aplicarCredencialOp`, `JoinCredenciais*` | Leitura do estado no `Load`, gravação das operações com a semântica por motivo (a mesma que a projeção tinha: `credenciais_reenviadas` liga a flag e derruba sessões; `reset_senha` e `troca_senha_temporaria` desligam e derrubam; `alteracao_usuario` só desliga), auditoria sem hash e o helper de `LEFT JOIN LATERAL`. |
| `repository.go` | `Load` (linha 158), `Save` (172), `saveWithAuditOnce` (251), `SaveManyWithAudit` (300) | Hidratação no `Load`; operações gravadas dentro da transação; só há notificação de projeção se houve evento. |
| `politica_eventsourcing.go` | `EventosConvertidosHistoricos` e `TabelasCRUD` (linhas 282, 296) | Os 9 tipos saem da lista de pendentes e entram em convertidos históricos; `credenciais_conta` em `TabelasCRUD`. |
| `ledger_validador.go` | `ValidarEventoParaLedger` (linha 106), `ErrLedgerTipoConvertido` (36) | Recusa gravar tipo convertido; lista de transição vazia. |

### Projeções, leituras e handlers

| Arquivo | O que mudou |
| --- | --- |
| `internal/projections/academia_projection.go`, `admin_projection.go`, `contas_projection.go`, `estudante_projection.go` | Deixam de gravar e de ler colunas de credencial; os 5 handlers de credencial de cada uma saem; as consultas de leitura anexam as credenciais por `JoinCredenciais*`. |
| `internal/projections/senha_temporaria.go`, `dois_fatores.go` | **Apagados** (só tinham os auxiliares que escreviam a flag e o 2FA nas projeções). |
| `internal/middleware/auth.go` (linhas 414, 432, 435), `admin_auth_middleware.go` (75) | O estado da conta lido a cada pedido (`deve_alterar_senha`, `sessoes_validas_desde`, e-mail verificado do admin) vem de `credenciais_conta`. |
| `internal/handlers/autenticacao/` (`auth_handlers.go`, `auth_email_handlers.go`, `contas_pessoa_auth.go`, `credenciais_reenvio_handlers.go`, `dois_fatores_handlers.go`, `profile_handlers.go`) | Login, recuperação por link, perfil, 2FA e reenvio de credenciais leem as credenciais da nova tabela. |
| `internal/handlers/apoio/autenticacao.go` | `AnexarDeveAlterarSenha` consulta `credenciais_conta` por `conta_tipo`. |
| `internal/handlers/academias/academia_handlers.go`, `estudantes/estudante_handlers.go`, `assinaturas/assinaturas_handlers.go` | Listagens e consulta do admin leem `email_verificado` por subconsulta. |
| `internal/services/contato_estudante.go`, `internal/modulos/precos.go` | Destinatários de aviso e contato exigem e-mail verificado em `credenciais_conta`. |
| `internal/credmigracao/credmigracao.go` | O comando de migração de credenciais lê as contas com as credenciais anexadas. |
| `internal/handlers/testsupport/servicosextras_helpers.go` | Os dois seeds também gravam a linha de credencial. |

### Documentação

| Arquivo | O que mudou |
| --- | --- |
| `Documentação da API.md` | **7.0.0 → 7.0.1 (PATCH)**: linha `Versão atual`, `modificado:`, tabela de versionamento e três trechos de texto (origem da flag de senha temporária, motivos da troca de senha, auditoria do 2FA). Nenhum contrato mudou. |
| `Dockerfile` | `LABEL version` 7.0.0 → 7.0.1. |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | 2B-2 marcada `[x]` com o resultado; Estado e tabela da Visão geral; Registro de andamento; interpretações 79 a 83; próxima tarefa de front-end corrigida para 48; **nova Parte 29** (itens 2, 3 e 4 do seu pedido). |

### Testes

| Arquivo | O que mudou |
| --- | --- |
| `internal/db/credenciais_conta_integration_test.go` (**novo**) | Criação sem hash no ledger e com hash só em `credenciais_conta`; falha na credencial desfaz o evento; ciclo de e-mail e 2FA sem evento; operação sem linha falha; semântica por motivo nos 6 `conta_tipo`; tabela CRUD sem chave estrangeira e sem colunas nas projeções; **migration 153 sobre dados reais** (cópia, FPP forçado, remoção das colunas, views, idempotência). |
| `internal/db/ledger_validador_test.go`, `politica_eventsourcing_test.go` | Lista de transição vazia; criação com hash recusada; tipos convertidos recusados nas duas portas de gravação; sem pendências da 2B-2. |
| `internal/domain/aggregates/senha_temporaria_test.go`, `dois_fatores_test.go` | Comandos registram operação e **não** levantam evento; hash não vaza para o evento de criação; troca de e-mail invalida a verificação; eventos legados são ignorados no replay. |
| `internal/handlers/autenticacao/dois_fatores_integration_test.go` | Seeds usam `credenciais_conta`; o teste das projeções de 2FA passou a provar que o evento legado não mexe nas credenciais. |
| `internal/handlers/autenticacao/senha_temporaria_projecao_integration_test.go` | **Apagado** (testava a projeção; a semântica agora é testada em `internal/db`). |
| 20 arquivos de teste de `cmd/server`, `internal/cadastros`, `finance`, `handlers/*`, `modulos` e `projections` | Os `INSERT` e `UPDATE` diretos nas projeções deixam de usar as colunas de credencial; onde o valor importava (e-mail verificado, flag), gravam em `credenciais_conta`. |

### Arquivos a apagar (`git rm`) — todos conferidos com `git ls-tree` na base `19f6b9c`

- `internal/domain/aggregates/sistema_config.go`
- `internal/projections/senha_temporaria.go`
- `internal/projections/dois_fatores.go`
- `internal/handlers/autenticacao/senha_temporaria_projecao_integration_test.go`

Nenhum arquivo é renomeado ou movido de pasta.

## Validação realizada

**Ambiente (limitação):** Go **1.22.2** e PostgreSQL **16.15**, com `RUN_POSTGRES_INTEGRATION=1`. O `go.mod` exige 1.24 e o ambiente só alcança o GitHub: o build usou **uma cópia do `go.mod`** (`-modfile`, fora do repositório) com `golang.org/x/*`, `protobuf` e `yaml.v3` apontados para espelhos do GitHub em versões compatíveis com 1.22 e o `go-mega` com a versão de Go relaxada. Quatro arquivos de teste usam `t.Context()` (Go 1.24); rodaram com um **overlay** que o troca por `context.Background()`. **O CI (Go 1.24.12) é quem confirma de verdade.**

- **Baseline** (`main` @ `19f6b9c`, sem a mudança): verde, exceto os 4 arquivos de `t.Context()` (sem o overlay).
- **Com a mudança:** `gofmt -l .` vazio; `go build ./...` ok; `go vet` limpo nos pacotes que o Go 1.22 consegue vetar (os 3 com `t.Context()` só são vetados pelo CI); `go test -count=1 ./...` com o overlay: **30 pacotes, todos `ok`**.
- **Checkout limpo:** um `git worktree` de `19f6b9c` com o zip aplicado por cima e os 4 arquivos removidos (exatamente o que o bloco git faz): `gofmt` vazio, `go build` ok e `go test` com 30 pacotes `ok`.
- **Migration 153:** aplicada do zero em banco novo (os testes de banco isolado) e reaplicada sobre dados reais reconstituídos (idempotente).

**Ciclo reverter → falhar → restaurar** (cada regra desfeita foi restaurada e a suíte voltou a `ok`):

| Regra desfeita | Teste que falhou |
| --- | --- |
| Credencial gravada na mesma transação do comando | `TestCredenciaisCriacaoGravaHashSoEmCredenciaisConta`, `TestCredenciaisFalhaNaCredencialDesfazOEvento`, `TestCredenciaisCicloEmailEDoisFatoresPeloRepositorio` |
| Ledger recusa tipo de evento convertido | `TestValidadorLedgerRecusaTiposDeCredencialConvertidos`, `TestLedgerRecusaHashNosDoisINSERT` |
| Troca de senha forçada do FPP na migration | `TestMigration153CopiaCredenciaisForcaTrocaDoFPPERemoveColunas` |
| Motivo `credenciais_reenviadas` (liga a flag e derruba sessões) | `TestCredenciaisSemanticaPorMotivoParaTodosOsTipos` |
| Troca de e-mail derruba a verificação | `TestTrocaDeEmailInvalidaVerificacaoViaOperacao`, `TestCredenciaisCicloEmailEDoisFatoresPeloRepositorio` |
| Hash de volta no evento de criação | `TestReflexaoAchaOHashNosEventosReais`, `TestNenhumEventoNovoCarregaCredencial` |
| `credenciais_conta` fora de `TabelasCRUD` | `TestCredenciaisContaEhTabelaCRUDSemChaveEstrangeira` |

**Não provado por teste:** o comportamento em produção com o ledger real (os tipos de credencial que o FPP já tem). A consulta de "O que ainda preciso receber" do plano mostra o que existe; o replay deles é coberto por `TestEventosDeCredencialLegadosSaoIgnoradosNoReplay`.

## Falha antiga que não é desta tarefa

Os testes que usam `t.Context()` (Go 1.24) não compilam em Go 1.22: é limitação do ambiente de validação, não do código. Fora isso, nenhuma.

## Como aplicar

1. **Confirme que a base não mudou** (rode na raiz do repositório): `git fetch origin && git diff --stat 19f6b9c origin/main -- internal/db internal/domain/aggregates internal/projections internal/middleware internal/handlers internal/modulos internal/services internal/credmigracao internal/cadastros internal/finance cmd migrations Dockerfile "Documentação da API.md" "docs/Planos de Atualização"`. Vazio = pode substituir; se aparecer algum arquivo (ou outra `migrations/153_*`), ele mudou depois da base: **não substitua e avise**.
2. **Antes de aplicar em produção**, rode `SELECT aggregate_type, event_type, count(*) FROM spuri_ledger WHERE aggregate_type IN ('Academia','Admin','ContaPessoa','Estudante') GROUP BY 1, 2` (ver o plano) para saber que credenciais já estão no ledger.
3. **Copie** o conteúdo da pasta `rastreio-backend/` do zip para a raiz do repositório.
4. **Rode o bloco git** do fim da resposta (apaga os 4 arquivos, `git add -A`, commit e push).
5. **Verifique** (abaixo). Depois do deploy, o admin FPP entra com a senha atual e é levado a trocá-la.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 DATABASE_URL=postgres://… JWT_SECRET=… go test ./...
```

Esperado: `gofmt` sem saída, `build` e `vet` limpos, e todos os pacotes `ok`. Os testes de integração só correm de verdade com PostgreSQL descartável (os de `internal/db` criam um banco próprio).

## Fora de escopo

- **2B-4** (admin, academia, secretário, professor e encarregado em CRUD) e **2B-5** (cadastro do estudante em tabela própria): continuam pendentes; as contas ainda têm o evento de criação no ledger (sem hash).
- **Parte 29** (novo): os dois `CLAUDE.md`, as instruções de criação de tarefa para o site e para o CLI, e o erro `Cannot read properties of null (reading 'length')` da página de assinatura do front-end. Nada disso foi tocado aqui.
- **Parte 22** (notificações de segurança e conta): o disparo continua nos handlers atuais.
- **Front-end:** sem mudança.
- **Apagar o hash antigo do FPP do ledger:** impossível (ledger imutável); a troca forçada o torna inútil.

## Marcar como feito

Já marcado: `**Estado:** feito`, `(feito)` no título, secção **Resultado** abaixo e documento em `docs/Tarefas feitas/`.

## Checklist

- [x] Base conferida (clone de `19f6b9c`; origem **não consultável no fim**: rode o comando de "Como aplicar")
- [x] Arquivos copiados (57 alterados, 4 novos de código e migration, 4 apagados, 1 documento); migration 153 sem conflito de número no clone
- [x] `gofmt -l .` vazio; `go build` e `go vet` limpos (nos pacotes vetáveis em Go 1.22)
- [x] `go test ./...` — 30 pacotes `ok` (com o overlay de `t.Context()`)
- [x] Estado **feito** e documento em `docs/Tarefas feitas/`

## Resultado

Credenciais fora do ledger: tabela `credenciais_conta` (migration 153) com hash, senha temporária, sessões, 2FA e e-mail verificado das seis contas, gravada na mesma transação dos comandos e auditada sem o hash. Os agregados mantêm as regras e registram operações de credencial em vez de eventos; os eventos de criação perderam o hash; os 9 tipos de evento de senha, 2FA e e-mail ficaram congelados (lidos, nunca regravados); as quatro projeções e todos os pontos de leitura foram migrados; o admin FPP é obrigado a trocar a senha. API 7.0.1 (PATCH). Desvio: validação feita em Go 1.22.2 com `go.mod` alternativo e overlay de `t.Context()`; o CI confirma.

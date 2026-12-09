# (feito) Tarefa 145 — Parte 2B-4 (contas e academia fora do ledger) e Parte 29 (`CLAUDE.md` e erro da página de assinatura) (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `bbbaa76` (Tarefa 144), **tirado do zip enviado**: o `git fetch origin main` não funciona no ambiente de validação (repositório privado, sem credencial). A base **não foi comparada com `origin/main`**: o comando de conferência está em "Como aplicar".
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório (43 alterados + 16 novos + 1 a apagar)
**Ordem de deploy:** o back-end vai **primeiro**; a Tarefa 49 do `rastreio-frontend` (Parte 29-3) funciona com o back-end antigo ou novo (ela só tolera `null`). **Cuidados antes de subir em produção:** ver "Como aplicar", passo 2 (checkpoints `admins`, `academias`, `contas` precisam ter alcançado o ledger).

---

## Contexto

Pedido: implementar a **Parte 2B-4** (administrador, academia, secretário, professor e encarregado — com permissões e vínculos — fora do ledger, com `auditoria_crud`; `AnoLetivoAcademia*` em agregado próprio; endpoint de deleções lendo as duas fontes) e a **Parte 29** (`CLAUDE.md` do back-end e do front-end, instruções de criação de plano e de tarefa em dois modos, e o erro `Cannot read properties of null (reading 'length')` da página de assinatura). O usuário pediu **tudo no mesmo pacote** (recusou a entrega em três grupos).

**Bug da 29-3 (causa raiz, confirmada):** `modulos.Servico.PeriodosDaAcademia` (`internal/modulos/servico.go`, linha 147) devolvia `var out []Periodo`; para uma academia sem nenhum período de módulo o slice ficava `nil` e o JSON saía `"periodos": null`. O painel de assinatura faz `dados.periodos.length`. A hipótese do plano estava certa para este campo.

## Interpretações adotadas (para você confirmar; também no plano, linhas 84 a 88 da tabela)

1. **Agregado de conta continua como entidade de domínio.** O plano diz "saem o agregado, os eventos e o handler de projeção". Apagar os agregados exigiria reescrever dezenas de pontos de carga e de testes, com risco de regressão nas regras (hierarquia de admin, transições, 2FA). Em vez disso o tipo mantém as regras e o `AggregateRepository` passa a **ler e gravar a tabela** (mesma transação da auditoria e das credenciais), **sem escrever no ledger**. Os "eventos" levantados só descrevem o comando e viram a ação da auditoria. Saíram: o evento persistido e o handler de projeção.
2. **Efeitos de eventos do ledger sobre tabelas** (estudante criado soma 1 em `total_estudantes` da academia; estudante deletado encerra o vínculo com o encarregado) foram feitos **na transação do repositório**, e não por "projeção de efeito" (regra 18). É atômico com o evento.
3. **Conflitos que a projeção descartava agora são erro:** e-mail de conta em uso e vínculo (professor, encarregado) em conflito eram ignorados em silêncio; agora o comando falha e nada é gravado.
4. **`AnoLetivoAcademia` não migra eventos antigos** (não há academias): ficam congelados no fluxo da `Academia`, a projeção nova os entende; a migration 154 copia o ano letivo das colunas antigas.
5. **API 7.0.2 (PATCH)**, pelo precedente de 4.0.1, 4.0.2 e 5.0.1.
6. **Documento nasce em "Tarefas feitas"** com `Estado: feito`, pela regra do pedido para tarefa já implementada.

## Decisões de design

- **Mecanismo genérico** (`internal/db/crud_agregados.go`): cada tipo registra um `armazenamentoCRUD` (`Carregar`, `Snapshot`, `Efeito`, `AcademiaDaEntidade`). `Load` lê a linha e hidrata as credenciais; `Save`, `SaveWithAudit` e `SaveManyWithAudit` aplicam o efeito de cada comando como `INSERT/UPDATE` e gravam **uma linha de `auditoria_crud` por comando**, com o estado da linha antes e depois, tudo na mesma transação (isolamento serializável do cliente; o repasse em conflito continua o mesmo). Os efeitos são **por instrução** (os mesmos `UPDATE` da projeção antiga), não por gravação do estado inteiro, para um comando repetido após conflito não pisar numa alteração concorrente.
- **Segredo nunca entra na auditoria:** o conteúdo do comando passa por `removerChavesProibidas` (retira a chave, em qualquer nível, porque o auditor recusa até a presença dela). O teste achou um defeito real aqui (o primeiro desenho trocava o valor por "[omitido]" e o auditor recusava a chave). A chave `codigo` é proibida (é o código de verificação): o código da conta vai como `codigo_conta`.
- **Ano letivo = agregado próprio em event sourcing** (`aggregates/ano_letivo_academia.go`): ID derivado do ID da academia (`uuid.NewSHA1`), mesmos nomes de evento, conteúdo igual mais `AcademiaID`. Projeção `anos_letivos_academia` (reconstruível) consome o agregado novo **e** os eventos antigos do agregado `Academia`; escreve `projection_anos_letivos_academia` e `..._finalizacoes`. O `Rebuild` usa `TRUNCATE` **sem CASCADE**: se alguém ligar uma FK a essas tabelas, a reconstrução falha em vez de apagar dados.
- **Leituras da academia** juntam o ano letivo por `LEFT JOIN LATERAL` com colunas de apelido único; o contrato (`ano_letivo`, `tipo_ano_letivo`, `ano_letivo_ativado_em`, `anos_letivos_lista`) não muda.
- **Política de event sourcing** (`politica_eventsourcing.go`): `Admin`, `Secretario`, `Professor`, `Encarregado`, `Academia` e os 26 eventos deles viram "convertidos históricos" (leitura mantida, gravação recusada com `ErrLedgerTipoConvertido`); `AnoLetivoAcademia` entra como agregado aprovado; as 5 tabelas entram em `db.TabelasCRUD`. Nada fica pendente da 2B-4.

## O que foi atualizado e onde

**43 arquivos alterados + 16 novos + 1 apagado.**

### Mecanismo e armazenamento (novos)

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/db/crud_agregados.go` (**novo**) | `armazenamentoCRUD` (l. 44), `carregarEmTabela` (78), `gravarEmTabelaTx` (95), `removerChavesProibidas` (185), `efeitosEmTabelaDoEventoTx` (220) | interface e registro dos tipos em tabela; leitura da linha; gravação dos comandos com auditoria; retirada de chaves proibidas; efeitos de `EstudanteCriadoComVinculo` e `EstudanteDeletado` sobre tabelas |
| `internal/db/crud_admin.go` (**novo**) | `Carregar` (62), `Efeito` (119) | `projection_admins`: criar, ativar, desativar, deletar (terminal), papel, dados (com checagem de e-mail) e ação administrativa (soma em `total_acoes_realizadas`) |
| `internal/db/crud_contas.go` (**novo**) | registro (50), `Efeito` (223), `encerrarVinculosDoEstudanteTx` (349) | secretário, professor e encarregado: conta, permissões, vínculos de professor, educandos do encarregado; eliminar a conta encerra vínculos (`conta_eliminada`) |
| `internal/db/crud_academia.go` (**novo**) | `Efeito` (190), `dadosAtualizados` (271), `contarEstudanteCriadoNaAcademiaTx` (344) | `projection_academias`: criar (inativa), ativar, desativar com motivo, deletar (lógico), cursos, NIF, dados e documentos obrigatórios; sem ano letivo |
| `internal/db/repository.go` | `Load` (112), `Save` (180), `saveWithAuditOnce` (274), `SaveManyWithAudit` (341) | desvio para o armazenamento em tabela quando o tipo é convertido; nada vai ao ledger; gancho dos efeitos entre ledger e tabelas |
| `internal/db/politica_eventsourcing.go` | `AgregadosConvertidosHistoricos` (261), eventos (225 a 270), `TabelasCRUD` (283), lista aprovada (78) | conversões da 2B-4 registradas; `AnoLetivoAcademia` aprovado; tabelas CRUD |
| `internal/db/safe_queries.go` | lista de tipos de agregado | `AnoLetivoAcademia` permitido |

### Ano letivo (novo agregado, projeção, migration)

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/domain/aggregates/ano_letivo_academia.go` (**novo**) | `AnoLetivoAcademiaID` (38), `Definir` (110), `Finalizar` (139) | agregado, eventos (com `AcademiaID`) e validações (formato `YYYY_YYYY` consecutivo, tipo) |
| `internal/domain/aggregates/academia.go` | campos, `Apply`, comandos | saíram o ano letivo, `DefinirAnoLetivo`, `FinalizarAnoLetivo` e seus eventos; os eventos antigos são ignorados no `Apply` |
| `internal/domain/aggregates/aggregate.go` | fábrica | cria `AnoLetivoAcademia` |
| `internal/projections/ano_letivo_academia_projection.go` (**novo**) | `Handle` (56), `Rebuild` (69), `handleDefinido` (120) | projeção do ano letivo (dois tipos de agregado) |
| `migrations/154_ano_letivo_academia_agregado_proprio.sql` (**novo**) | — | cria `projection_anos_letivos_academia`, copia o ano letivo das colunas antigas, remove as 5 colunas de `projection_academias` (as views não as usam); idempotente |
| `internal/handlers/apoio/academias.go` | `CarregarAnoLetivoDaAcademia` (285) | carrega o agregado pelo ID derivado (ou cria vazio) |
| `internal/handlers/academias/academia_handlers.go` | `DefinirAnoLetivoAcademia` (1126), `FinalizarAnoLetivoAcademia` (1404), contagem (1492) | usam o agregado novo; contagem de academias com ano letivo junta a tabela nova |
| `internal/finance/mensalidade.go` (715), `mensalidade_pendencias.go` (31) | consultas de turmas privadas | `JOIN projection_anos_letivos_academia` no lugar da coluna que saiu |

### Projeções, gestor e deleções

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/projections/admin_projection.go`, `contas_projection.go` | — | sem `Handle`, `Rebuild` nem checkpoint: só consultas (tabelas de registro) |
| `internal/projections/academia_projection.go` | `joinAnoLetivoAcademia` (35) | só consultas, juntando o ano letivo |
| `internal/projections/tabelas_declaradas.go`, `manager.go` (`defaultRebuildOrder`, 356) | — | a projeção nova declara suas tabelas; `admins`, `academias` e `contas` saem da ordem |
| `cmd/server/main.go` | l. 193 | registra `anos_letivos_academia` e tira as três projeções |
| `internal/handlers/administradores/auditoria_delecoes_handler.go` | `delecoesDaAuditoriaCRUD` (192), uso (74) | junta ledger e `auditoria_crud`, ordena e pagina; mesmo formato de resposta |

### 29-3 (erro da página de assinatura)

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/modulos/servico.go` | `PeriodosDaAcademia` (147) | devolve `[]` e nunca `nil` |

### Documentação e processo

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `CLAUDE.md` (**novo**) | — | 29-1, 29-1 parte 2 e 29-2 (modos A e B); cada regra aponta para um teste que existe e passa (citações conferidas por script; dois testes saltados ficaram de fora e estão em "A confirmar") |
| `Documentação da API.md` | cabeçalho, tabela 1.2, seções 6, 7, 16, 26 a 28, deleções, reconstrução | **7.0.2**, notas da 2B-4 e lista de projeções |
| `Dockerfile` | `LABEL version` (50) | `7.0.2` |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | cabeçalho, itens 14 a 15, Visão geral, Parte 2B, Parte 29, interpretações 84 a 88, registro | 2B-4 e Parte 29 marcadas, Partes 22 e 28 liberadas |
| este documento (**novo**) | — | — |

### Testes (alterados e novos)

Novos: `internal/db/crud_admin_integration_test.go` (4), `crud_contas_integration_test.go` (4), `crud_academia_integration_test.go` (3), `crud_academia_test.go` (1), `internal/handlers/academias/ano_letivo_academia_integration_test.go` (3, incluindo a migration 154 sobre dados reais), `cmd/server/admin_fora_do_ledger_integration_test.go` (1, no router real), `internal/modulos/periodos_json_integration_test.go` (1), mais `TestDeletarContaEstudanteEncerraOVinculoDoEncarregadoComAuditoria` e as políticas novas. Alterados: os testes que aplicavam as projeções removidas ou definiam ano letivo pelo agregado `Academia` (semeadores em `testsupport`, `cmd/server/*`, `internal/handlers/*`, `internal/finance`); o **portão da 2B-0** agora exige `omitido = 0` (o sistema não grava mais nenhum evento de tipo convertido) e mantém o controle negativo. **Apagado:** `internal/projections/academia_projection_test.go` (o teste de normalização foi para `internal/db/crud_academia_test.go`).

## Contrato (API 7.0.2, PATCH)

Rotas, campos, permissões e respostas **não mudam**. Mudam: (1) `GET /academia/modulos` devolve `"periodos": []` em vez de `null`; (2) `POST /dominis/projections/rebuild/:name` com `admins`, `academias` ou `contas` responde "projeção não encontrada", e existe `anos_letivos_academia`; (3) `GET /dominis/auditoria/delecoes` lê ledger e `auditoria_crud` (mesmo formato); (4) e-mail ou vínculo em conflito é recusado com erro.

## Validação realizada

**Ambiente:** Go 1.24.13 (o do CI) e PostgreSQL 16.15, instalados no sandbox. As dependências `golang.org/x/*` vêm de espelhos do GitHub por um `go.mod` alternativo (`-modfile`) **só no ambiente de validação** (o proxy de módulos não é alcançável); o `go.mod` entregue é o original.

**Baseline (código original, antes de qualquer mudança):** todos os pacotes `ok`; `cmd/server` com `SPURI_RUN_DB_INTEGRITY_TESTS=1`: 32 passando e 72 saltados sem a variável.

**Com a mudança, num clone limpo do zip original com a pasta copiada por cima** (a simulação exata do que você fará):

- `go build ./...` e `go vet ./...` limpos; `gofmt -l` vazio nos arquivos desta tarefa.
- Pacotes (menos `cmd/server`), banco novo, `RUN_POSTGRES_INTEGRATION=1`: **29 pacotes `ok`, 0 falhas**.
- `cmd/server` com `SPURI_RUN_DB_INTEGRITY_TESTS=1`, banco novo: **103 passando, 0 falhas, 2 saltados** (os dois `t.Skip` antigos da Tarefa 50: `TestHTTPIntegrationCorrigirNotaRecalculaAvaliacaoFinal` e `TestFaltasPeriodo15HistoricaSemPeriodoListavelECorrigivel`, "requer decisão de design"; **não são desta tarefa**).
- A migration 154 foi testada sobre dados reais (estado anterior reconstituído, cópia, remoção das colunas, views vivas, idempotência) e a suíte roda com todas as migrations do zero.

**Ciclo reverter → falhar → restaurar** (cada regra crítica):

| Regra desfeita | Teste que falhou |
| --- | --- |
| `PeriodosDaAcademia` volta a devolver `nil` | `PeriodosDaAcademiaSemPeriodoSerializaComoListaVazia` |
| Admin deixa de ser registrado como armazenamento em tabela (volta ao ledger) | `AdminCicloDeVidaGravaTabelaEAuditoriaSemLedger`, `AdminEmailDuplicadoNaoGravaNemAudita` |
| Deleções deixam de ler `auditoria_crud` | `AdminDeletadoFicaForaDoLedgerEApareceNaAuditoriaDeDelecoes` |
| Contas de pessoa deixam de ser registradas em tabela | `SecretarioGravaTabelaEAuditoriaSemLedger`, `ProfessorVinculosENaoReativarSoComVinculoAtivo`, `EncarregadoEducandosEmTabela`, `ContaDePessoaEmailEmUsoNaoGravaNemAudita` |
| Gancho de `EstudanteDeletado` desligado | `DeletarContaEstudanteEncerraOVinculoDoEncarregadoComAuditoria` |
| Academia deixa de ser registrada em tabela | `AcademiaCicloDeVidaGravaTabelaEAuditoriaSemLedger`, `AcademiaCodigoDuplicadoNaoGravaNemAudita` |
| Leitura da academia deixa de juntar o ano letivo | `AnoLetivoAcademiaEventSourcingProjecaoELeitura` |

O teste de segredo (`senha_hash` nos detalhes de uma ação administrativa) **falhou de verdade durante o desenvolvimento** e levou à correção descrita em "Decisões de design". O teste "falha de credencial desfaz a linha do Admin" prova a atomicidade com a credencial. O portão da 2B-0 e `ReconstrucaoRealPreservaTabelasCRUD` foram adaptados (a reconstrução direta do ano letivo com uma FK perigosa agora **falha** em vez de apagar a turma) e passam.

**O que não foi validado:** o deploy real no Render/Neon; a execução em produção da migration 154 sobre dados reais (não há academias, segundo o plano); o `git fetch` contra `origin/main`; o envio real de SMS e e-mail.

## Falha antiga que não é desta tarefa

1. **Muitos testes de integração assumem banco vazio** (códigos fixos como `ESTCOB…`): rodar `go test ./internal/handlers/` **duas vezes seguidas** no mesmo banco falha na segunda, **também no código original** (confirmado nesta tarefa rodando o zip original duas vezes). A CI usa banco novo, e foi assim que validei.
2. Os dois `t.Skip` da Tarefa 50 acima.
3. O zip enviado não traz `.github/workflows/ci.yml` (pasta oculta); ele **não foi tocado** e continua no repositório.

## Como aplicar

1. **Confirme que a base não mudou** (rode no repositório do back-end):
   ```bash
   git fetch origin main
   git rev-parse origin/main   # esperado: o commit da Tarefa 144 (bbbaa76...)
   git diff --stat bbbaa76 origin/main -- Dockerfile "Documentação da API.md" cmd/server/main.go internal/db/repository.go internal/db/politica_eventsourcing.go internal/projections internal/handlers/academias/academia_handlers.go internal/finance/mensalidade.go internal/modulos/servico.go "docs/Planos de Atualização/Plano de Atualizações 1.md"
   ```
   Vazio = pode substituir. Se aparecer arquivo, ele mudou depois da base: **não substitua** e avise (o plano e a API doc são os mais sujeitos a mudar).
2. **Antes de subir em produção**, confira que as projeções que deixam de existir alcançaram o ledger (a tabela passa a ser o registro oficial):
   ```sql
   SELECT p.projection_name, p.last_processed_event_id,
          (SELECT COALESCE(MAX(id),0) FROM spuri_ledger
            WHERE aggregate_type IN ('Admin','Academia','Secretario','Professor','Encarregado')) AS ultimo_evento_dos_tipos
     FROM projection_checkpoints p WHERE p.projection_name IN ('admins','academias','contas');
   ```
   Cada `last_processed_event_id` deve ser **maior ou igual** ao `ultimo_evento_dos_tipos`. Se algum estiver atrás, deixe o worker alcançar antes do deploy.
3. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos, e **apague** o arquivo da lista abaixo (o bloco git já faz o `git rm`).
4. **Verifique** (abaixo) e rode o bloco git do fim da conversa.

**Arquivo a apagar (1):** `internal/projections/academia_projection_test.go` (existe na base). **Nenhum arquivo renomeado ou movido.**

## Verificação

```bash
gofmt -l .                      # só arquivos com fim de linha CRLF antigos, se houver
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=postgres://… go test -p 1 -count=1 ./...
```

Esperado: tudo `ok` (banco **novo**); em `cmd/server`, 2 testes saltados (os `t.Skip` da Tarefa 50).

## Fora de escopo

- **2B-5** (estudante: cadastro em tabela própria) e a conversão de comunicação (Parte 21): seguem pendentes.
- **Limpar o `Apply`/replay dos agregados convertidos** e os testes que "recarregam do ledger": candidata depois da 2B-5 (interpretação 88 do plano).
- **Ações da Parte 22** disparadas pelos handlers: a Parte 22 ainda não existe e nenhuma projeção removida enviava mensagem.
- **Front-end:** nenhuma mudança por causa da 2B-4 (o formato da auditoria de deleções é o mesmo). A 29-3 do front é a Tarefa 49 do `rastreio-frontend`.
- **Framework de testes no front** e **decisões de design da Tarefa 50** (recalcular avaliação final ao corrigir nota; falta histórica sem período).
- Regra 12 (SMS pago nasce desligado) e a matriz completa de papéis do financeiro: em "A confirmar" do `CLAUDE.md`.

## Resultado

Implementadas a **2B-4 inteira** (administradores, secretários, professores, encarregados e academias gravados direto em tabela com auditoria na mesma transação, sem evento no ledger; `AnoLetivoAcademia` em agregado próprio com projeção, migration 154 e leituras juntando as duas tabelas; deleções lendo as duas fontes; efeitos entre ledger e tabelas na transação do repositório) e a **Parte 29** (`CLAUDE.md` do back-end com regras por módulo e instruções de plano e de tarefa nos modos A e B; correção do `periodos: null`). API **7.0.2**. Desvio principal: o agregado de conta **continua existindo como entidade de domínio** (interpretação 1), e conflitos que a projeção ignorava agora são recusados.

## Checklist

- [x] Base conferida (do zip; comando de conferência fornecido)
- [x] Arquivos copiados (43 alterados, 16 novos, 1 apagado); migration 154 sem conflito de número (a última era 153)
- [x] `gofmt` nos arquivos da tarefa, `go build` e `go vet` limpos
- [x] `go test` — todos `ok` (29 pacotes + `cmd/server` com 103 passando e 2 saltados antigos)
- [x] Estado **feito**, seção **Resultado** adicionada, documento em `docs/Tarefas feitas/`

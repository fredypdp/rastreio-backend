# (feito) Tarefa 154 — Plano 2, Partes 12 e 13: termos do sistema, acesso por período de vínculo e envoltório da academia em todo registro (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `c468f6e` (o código é o da Tarefa 153, `12ebc53`; o commit novo só atualizou o plano, e o plano entregue aqui já parte dele)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** sem dependência obrigatória com a Tarefa 57 do `rastreio-frontend`. Recomendado o back-end primeiro: as mensagens de erro já saem com "Disciplina/Cadeira" e o front-end só passa a escrever o termo certo nas telas. A migration 161 é aplicada pelo próprio servidor ao subir.

---

## Contexto

Pedido do dono do produto, na primeira entrega das duas Partes do `Plano de Atualizações 2.md`:

- **Parte 12 (terminologia):** "matéria disciplinar"/"matéria" vira "Disciplina" (escola) ou "Cadeira" (ensino superior) em todo texto que a API devolve, pelo **nível da academia**; "plataforma de gestão" vira "sistema de gestão". É só exibição.
- **Parte 13 (regras 21 e 22):** a academia só acessa dados de uma pessoa nos períodos em que ela esteve vinculada e no que foi registrado com o código dela; todo fato registra a academia e as partes envolvidas, com o vínculo do momento.
- **Nota do pedido:** o **secretário tem o mesmo limite da academia** a que está vinculado quando consulta os dados dela.

Conferido na base: a regra 21 existia só para o estudante (SEC-15); o `metadata` do ledger guardava só `ator_id` e `ator_tipo`; a busca de encarregado somava os educandos de **todas** as academias; o acesso às cobranças exigia turma (uma academia que teve o estudante sem turma levava 403 nas cobranças que ela mesma emitiu); não existe "plataforma de gestão" em nenhum texto do back-end.

## Decisões de design

Todas aprovadas pelo dono do produto em 2026-12-22.

1. **Histórico de vínculo de professor e secretário:** guardado (tabela `vinculos_conta_academia`). Um período por vínculo; reativar abre outro. É o que permite citar "o vínculo do momento" no envoltório e protege uma futura troca de academia.
2. **Cobranças e documentos fiscais** continuam visíveis à academia que os emitiu **depois** da saída do estudante: são fatos registrados com o código dela (regra 21, item b). O que mudou foi o acesso: quem já teve o estudante vinculado passa pelo controle sem precisar ter turma.
3. **Documentos do estudante** seguem só para a academia **atual** (a anterior perde o acesso, como já era).
4. **Sem colunas novas** nas tabelas de notas, faltas e cobranças: já têm `codigo_academia`, e as demais partes ficam no envoltório do ledger (ligado pelo `event_id`).
5. **Busca de encarregado** conta só os educandos **da academia que consulta**.
6. **Termo pelo nível da academia, resolvido na saída.** Um único ponto (os responders de erro) aplica o glossário; o código segue interpretando `materia` como antes. Sem academia no contexto: "Disciplina/Cadeira".
7. **Envoltório sem DB extra por padrão e sem engolir erro.** As consultas do envoltório (vínculo, academia da conta) propagam erro: engolir deixava a transação abortada e o `INSERT` seguinte falhava com erro genérico (isso quebrou, no meio do caminho, o teste de aprovações simultâneas da Tarefa 149; ver "Validação").

### Mapa das rotas por código de estudante (lacuna 4, medido de verdade)

Sonda com a academia A (vínculo encerrado, estudante nunca em turma), a B (vínculo atual) e uma C (sem vínculo):

| Rota | A (anterior) | B (atual) | C | Decisão |
| --- | --- | --- | --- | --- |
| `GET /consultar-estudante`, `/eventos-estudante`, `/notas-estudante`, `/faltas-estudante`, `/avaliacoes-estudante` | 200 (reduzido/por período) | 200 | 403 | já usam `AcessoAcademiaAoEstudante`; mantido |
| `GET /financeiro/cobrancas/estudante`, `/financeiro/mensalidades/estudante` | **200** (só as que A emitiu) | 200 | 403 | **corrigido**: antes A recebia 403 sem turma |
| `GET /verificar-integridade`, `/turmas-estudante` | 403 | 200 | 403 | só academia atual (mais estrito que a regra); justificado: expõem o estado de hoje |
| `POST /estudantes/:codigo/credenciais/reenviar` | 403 | 200 | 403 | só academia atual; justificado |
| `GET /documentos/estudantes/:codigo/:campo/download` | atual apenas | atual | 403 | decisão 3 |
| `PUT /academia/estudante/:codigo/encarregado`, `POST …/documentos`, `DELETE …/conta`, solicitações de edição | barradas pela academia atual do estudante | permitido | barrada | ações só da academia atual; justificado |
| **Exportações e listas** (`/academia/registros` de notas e faltas) | — | — | — | filtram pelo `codigo_academia` da linha (item b) |
| **Notificações** | — | — | — | a academia envia para o telefone que ela informa e vê só o histórico dela; não há notificação indexada por pessoa de outra academia |

## O que foi atualizado e onde

**19 arquivos alterados + 9 novos de código** (entre os alterados: `CLAUDE.md`, `Documentação da API.md`, `Dockerfile` e o plano, além dos 15 de código; este documento é o décimo arquivo novo).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/161_envoltorio_regra22_vinculos_conta_academia.sql` (**novo**) | — | coluna `auditoria_crud.envoltorio` (JSONB); função de hash com o envoltório (NULL nas linhas antigas ⇒ **hash antigo intacto**); gatilho e verificador de cadeia atualizados (o gatilho recusa chave proibida também no envoltório); tabela `vinculos_conta_academia` com índice único parcial (um período aberto por conta) e preenchimento retroativo das contas existentes |
| `internal/db/envoltorio.go` (**novo**) | `Envoltorio`, `envoltorioDoEvento` (l.241), `resolverVinculo` (l.180), `envoltorioDaAuditoria`, `academiaDaConta`, `extrairDoPayload` | monta o envoltório (academia, ator, conta, sujeito, partes, vínculo) para o ledger e para a `auditoria_crud`; erros de banco sobem |
| `internal/db/vinculos_conta.go` (**novo**) | `abrirVinculoContaTx`, `fecharVinculoContaTx`, `reabrirVinculoContaTx` | histórico de vínculo, na mesma transação do comando de conta |
| `internal/db/repository.go` | campo `academia` e `ComAcademia` (l.36); `dbEventWithAudit` (l.652) e `metadata["envoltorio"]` (l.680); cópias em `ComAtor`/`WithContext` | todo evento gravado com `SaveWithAudit` leva o envoltório no `metadata` |
| `internal/db/auditoria_crud.go` | `EntradaAuditoria` (`CodigoAcademia`, `Partes`, l.82); `Registrar` (l.138) | grava o envoltório na linha de auditoria |
| `internal/db/crud_contas.go` | criada (l.274), ativada (l.303), desativada e eliminada (l.310, l.320) | abrem e fecham o período de vínculo |
| `internal/db/politica_eventsourcing.go` | `TabelasCRUD` (l.329) | `vinculos_conta_academia` declarada como tabela CRUD |
| `internal/handlers/apoio/helpers.go` | `GetRepository` (l.32) | passa o código da academia da requisição ao repositório |
| `internal/handlers/apoio/acesso_pessoas.go` (**novo**) | `AcessoDaAcademiaAoEncarregado`, `PeriodosDaAcademiaComEncarregado`, `EducandosAtuaisDaAcademia`, `AcessoDaAcademiaAConta` | regra 21 para encarregado (interseção dos períodos encarregado↔educando e educando↔academia) e para professor/secretário |
| `internal/handlers/contas/encarregados_handlers.go` | `BuscarEncarregado` (l.66) | `total_educandos` conta só os da academia que consulta |
| `internal/handlers/mensalidade_handlers.go` | `academiaPossuiVinculoMensalidade` (l.338) | quem já teve o estudante vinculado passa pelo controle (cobranças próprias, sem exigir turma) |
| `internal/handlers/academias/solicitacao_cadastro_handlers.go` | auditoria da aprovação (l.490) | informa `CodigoAcademia` (evita uma leitura que gerava conflito falso na transação serializável) |
| `internal/termos/termos.go` (**novo**) | `Aplicar`, `DaDisciplina`, `Para`, `RegistrarResolvedor` | glossário Disciplina/Cadeira pelo nível, com cache de 5 min; não toca identificadores (`materia_id`, `/academia/materia`) nem "material" |
| `internal/utils/errors.go` | `aplicarGlossario` (l.46) e os três responders de erro | aplicam o glossário a `message` e `details` |
| `internal/handlers/contas/contas_handlers.go` | `ListarPermissoes` (l.134) | rótulos do catálogo seguem o nível ("Gerir cadeiras") |
| `internal/permissoes/permissoes.go` | `MateriasVer` (l.88) | descrição sem "disciplinares" (o glossário cuida do termo) |
| `internal/handlers/materias/materia_disciplinar_handlers.go` | mensagens de sucesso (l.166, 258, 302, 528) | passam por `termos.Para` |
| `cmd/server/main.go` | `registrarResolvedorDeTermos` (l.1079) e chamada na inicialização | liga o glossário ao nível da academia no banco |
| `internal/db/auditoria_verificacao_test.go` | teste de idempotência da 147 | reaplica a 147 **e depois a 161** (a sequência real das migrations) |
| `cmd/server/turma_vinculo_estudante_integration_test.go` | fixture | registra o resolvedor de termos |
| `cmd/server/regra21_22_integration_test.go` (**novo**) | 6 testes | envoltório no ledger e na auditoria, hash antigo, vínculo abre/fecha/reabre, encarregado por período, cobranças, secretário = academia |
| `cmd/server/parte12_termos_integration_test.go` (**novo**) | 1 teste | Disciplina (escola), Cadeira (superior), secretário, catálogo |
| `internal/termos/termos_test.go`, `internal/termos/guarda_test.go` (**novos**) | — | casos do glossário e teste-guarda dos termos antigos nos textos do código |

**Contrato alterado:** `GET /academia/encarregados/buscar` → `encarregado.total_educandos` agora é o número de educandos **da academia que consulta**. Demais rotas: mesmo contrato, mensagens com o termo do nível. Detalhes em `Documentação da API.md` (versão 8.1.0).

## Validação realizada

**Ambiente:** Go 1.27.5 (o `go.mod` pede 1.24; compilado sem alterar o `go.mod`, usando um `go.mod` alternativo em `/tmp` só para baixar os módulos `golang.org/x` dos espelhos do GitHub), PostgreSQL 16 local, `RUN_POSTGRES_INTEGRATION=1`, `JWT_SECRET` definido, banco recriado antes de cada rodada.

- `gofmt -l ./cmd ./internal`: vazio. `go vet ./...`: limpo.
- `go test -p 1 -count=1 ./...`: **32 pacotes `ok`, 0 falhas** (`cmd/server` 66 s; `internal/db` 23 s).
- **Banco com dados (regra 23):** migration 161 reaplicada sobre um banco com os dados dos testes: 110 contas de professor e secretário ⇒ 110 períodos (107 abertos = contas ativas, 3 encerrados); todas as cadeias de `auditoria_crud` seguem íntegras e as linhas antigas (envoltório nulo) mantêm o hash da fórmula antiga, **verificado byte a byte** por um teste.
- **Concorrência:** a primeira versão do envoltório quebrou `TestSolicitacaoCadastroAprovacoesSimultaneasCriamUmaAcademia` (4 academias em vez de 1). Causa: uma leitura extra dentro da transação serializável gerava conflito falso, a decisão era repetida e outra requisição "vencia", deixando academias órfãs. Corrigido (erros propagados, `CodigoAcademia` informado, leituras só onde a entidade é uma conta); o teste passa 3 em 3.

**Ciclo reverter → falhar → restaurar:**

| Regra desfeita | Teste que falhou |
| --- | --- |
| tirar `metadata["envoltorio"]` de `dbEventWithAudit` | `TestRegra22LedgerGravaAcademiaAtorSujeitoEPartes` |
| não abrir o período ao criar a conta | `TestRegra21VinculoDeSecretarioAbreFechaEReabre` |
| `total_educandos` voltar a somar todas as academias | `TestRegra21EncarregadoSoPeloPeriodoDoEducandoNaAcademia` ("B deveria ver 1 educando, vê 100") |
| tirar o vínculo histórico do controle de cobranças | `TestRegra21CobrancasDaAcademiaSeguemVisiveisDepoisDaSaidaDoEstudante` (A recebia 403) |
| não aplicar o glossário nos responders | `TestParte12GlossarioPorNivelDaAcademia` ("ID de materia invalido") |

**O secretário tem o mesmo limite da academia:** `TestRegra21SecretarioTemOMesmoLimiteDaAcademiaAposTransferencia` repete 9 rotas com a academia e com o secretário dela (A anterior, B atual) e exige **o mesmo status e o mesmo `tipo_acesso`**; o secretário de A vê só as faltas que A registrou e perfil reduzido (sem `codigo_academia`, e-mail, telefone, BI), o de B só as de B, e o secretário de uma academia sem vínculo recebe 403 em tudo. Isso vale porque o secretário entra com a identidade da academia (`identidade_efetiva.go`); o teste é o que impede alguém de quebrar isso sem perceber.

## Falha antiga que não é desta tarefa

Nenhuma. (Sem `JWT_SECRET` no ambiente, 7 testes de Facturação e Módulos falham em `main` também; com a variável definida, passam.)

## Como aplicar

1. **Confirme que a base não mudou:** `git diff --stat c468f6e HEAD -- <arquivos que serão substituídos>`. Vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base — não substitua e avise.
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos.
3. **Verifique** (abaixo) e rode o bloco git que acompanha a entrega.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 JWT_SECRET=<32+ caracteres> DATABASE_URL=postgres://… go test -p 1 ./...
```

`gofmt -l` e `go vet` saem vazios. Os testes de integração precisam de um PostgreSQL de teste **descartável e vazio**.

## Fora de escopo

- **Aplicar a regra 21 ao fluxo de pessoas das Partes 9, 15 e 19** (documentos do encarregado, ficha do encarregado): cada uma declara como aplica a regra ao nascer, com `AcessoDaAcademiaAoEncarregado` pronto para usar.
- **Preencher o envoltório nos eventos antigos do ledger:** não se reescrevem; ficam "sem referência" e o acesso segue pelos períodos do estudante.
- **E-mails, SMS e PDFs:** conferido por varredura que nenhum texto do código usa "matéria disciplinar" nem "plataforma de gestão"; o teste-guarda impede que voltem. A palavra "plataforma" sozinha **não** mudou (a confirmar, como no plano).
- **Documentos do estudante da academia anterior** (decisão 3) e **vínculo de professor/secretário a mais de uma academia** (decisão de 2026-12-15: uma só).
- **Telas:** Tarefa 57 do `rastreio-frontend`.

## Marcar como feito

Feito nesta entrega (documento já em `docs/Tarefas feitas/`).

## Resultado

Regras 21 e 22 escritas e aplicadas: envoltório (academia, ator, conta, sujeito, partes, vínculo) em todo evento novo do ledger e em toda linha nova de `auditoria_crud`, com hash antigo preservado; histórico de vínculo de professor e secretário com preenchimento retroativo; regra 21 para encarregado, professor e secretário; busca de encarregado e acesso às cobranças corrigidos; o secretário tem o mesmo limite da academia, provado por teste; glossário Disciplina/Cadeira nos textos da API pelo nível da academia, com teste-guarda. Desvio: o plano previa colunas novas nas tabelas de notas, faltas e cobranças; não foram necessárias (decisão 4).

## Checklist

- [x] Base conferida (`c468f6e`)
- [x] Arquivos copiados (19 alterados, 10 novos); migration 161 sem conflito de número
- [x] `gofmt -l .` vazio; `go build` e `go vet` limpos; `go test` verde

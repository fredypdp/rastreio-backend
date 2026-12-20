# Tarefa 153 — Notas e faltas só por professores, remoção e recálculo da avaliação final (backend)

**Estado:** pendente (implementada e validada; passa a "feito" depois de aplicada)
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `677c10b` (Tarefa 152)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório, mais a lista de arquivos a apagar
**Ordem de deploy:** **junto com a Tarefa 56 do `rastreio-frontend`.** O front-end antigo lança nota e falta por `/academia/notas-aluno` e `/academia/faltas-aluno`, que deixam de existir (404); o front-end novo chama `/professor/...`, que só existem neste backend. A migração `160` roda sozinha no arranque.

---

## Contexto

Parte 2 do Plano de Atualizações 2 (antiga Parte 13 do Plano 1): lançar, corrigir e remover notas e faltas passa a ser **só do professor vinculado**; a academia e o secretário apenas consultam; e a avaliação final passa a ser **recalculada** quando uma nota ou falta muda. Decisões suas de 2026-12-18: criar os eventos `NotaRemovida` e `FaltaRemovida`; o recálculo é "refazer tudo como no primeiro cálculo" (aprovado direto se basta; colocado no exame de recurso se obriga); se o aprovado/reprovado mudar, o estudante volta ao estado anterior à progressão; vale para o escolar **e** o superior; remover nota ou falta também recalcula.

## Decisões de design

- **Vínculo:** o professor só escreve onde tem vínculo ATIVO turma + matéria com o estudante. Conta também quem **esteve** na turma durante o ano letivo do registro (a turma guarda o histórico), porque a aprovação tira o estudante da turma de origem e o professor dela precisa continuar podendo corrigir aquele ano. Sem vínculo: 403 com mensagem única.
- **Recálculo por fila durável:** as projeções são assíncronas, então calcular dentro do pedido leria dados velhos. Cada mudança marca o estudante em `recalculo_avaliacao_final_pendente`; um worker (a cada 3 s) espera as projeções `notas` e `faltas` alcançarem o ledger (máximo 2 min) e recalcula. Várias mudanças viram um só recálculo; sem mudança de resultado não grava evento.
- **Cadeia pelas regras, não pelas avaliações antigas:** raiz e, enquanto reprovar, a regra que se aplica à reprovação anterior (exame de recurso), desde que a nota que a desperta exista. Assim o recurso aparece ou some conforme o resultado novo.
- **Um evento só** (`AvaliacaoFinalRecalculada`): troca a cadeia e guarda as avaliações anteriores, as novas, o motivo e o autor; reverte a progressão pelo estado "antes da cadeia"; as projeções `estudante`, `turmas` e `avaliacao_final` o consomem.
- **Defeito antigo corrigido junto (migração 160):** `projection_avaliacao_final` tinha três unicidades antigas (uma avaliação por estudante e ano letivo) que impediam a cadeia normal → exame de recurso de ser projetada. Fica só a unicidade por tipo.

## O que foi atualizado e onde

**33 arquivos alterados + 8 novos + 2 a apagar.** (A numeração de linhas varia; o ponto está na função indicada.)

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `cmd/server/main.go` | grupo `/professor`; `main()` | 12 rotas do professor (lançar, corrigir, remover, desvincular-sumário, lotes, `GET categorias-nota`, `GET sumarios`); sete rotas de escrita da academia removidas; inicia o `RecalculoWorker` |
| `internal/handlers/apoio/lancador.go` (**novo**) | `ProfessorComoLancador`, `ProfessorLecionaAoEstudante`, `MarcarRecalculo` | identidade do professor (também no lote), academia ativa, vínculo turma + matéria (inclui histórico do ano letivo) |
| `internal/handlers/notas/notas_handlers.go` | `RegistrarNota`, `CorrigirNota`, `RemoverNota` (novo), `ListarCategoriasNotaDoProfessor` (novo) | usam o lançador; autor = professor; gatilho do recálculo |
| `internal/handlers/faltas/faltas_handlers.go` | `RegistrarFaltas`, `CorrigirFalta`, `RemoverFalta` (novo), `DesvincularSumarioFalta` | idem |
| `internal/domain/aggregates/estudante_notas.go`, `estudante_falta.go`, `estudante.go` | `RemoverNota`, `RemoverFalta`, `applyNotaRemovida`, `applyFaltaRemovida` | eventos `NotaRemovida` e `FaltaRemovida` libertam a chave de idempotência |
| `internal/domain/aggregates/estudante_avaliacao_recalculo.go` (**novo**) | `RecalcularAvaliacaoFinal`, `applyAvaliacaoFinalRecalculada` | evento que troca a cadeia e reverte a progressão |
| `internal/handlers/apoio/avaliacoes.go` | `executarRegraAvaliacaoFinalAutomatica`, `ConstruirAvaliacaoFinal` (novo), `CalcularResultadoMateriasAvaliacaoFinal` | cálculo extraído em função sem gravação (mesmo cálculo do primeiro lançamento e do recálculo); resultado anterior injetável |
| `internal/handlers/apoio/recalculo_avaliacao_final.go` (**novo**) | `EnfileirarRecalculoAvaliacaoFinal`, `RecalcularAvaliacaoFinalDoEstudante` | fila e motor do recálculo |
| `internal/handlers/apoio/recalculo_worker.go` (**novo**) | `RecalculoWorker` | processa a fila |
| `internal/projections/avaliacao_final_projection.go` | `handleAvaliacaoFinalRecalculada`, DTO | troca as linhas da cadeia; novos campos `recalculada_em`, `nota_final_anterior`, `aprovado_anterior`, `motivo_recalculo` |
| `internal/projections/estudante_projection.go`, `turmas_projection.go` | `handleAvaliacaoFinalRecalculada` | reverte e refaz a progressão (ano, semestre, estado; turmas) |
| `internal/projections/notas_projection.go`, `faltas_projection.go` | `handleNotaRemovida`, `handleFaltaRemovida` | a linha sai da projeção; rebuild repete a ordem |
| `internal/db/politica_eventsourcing.go`, `safe_queries.go` | listas de eventos | `NotaRemovida`, `FaltaRemovida`, `AvaliacaoFinalRecalculada` (regra 17 aprovada por você) |
| `migrations/160_recalculo_avaliacao_final.sql` (**novo**) | — | unicidade corrigida, colunas do recálculo, fila |
| `internal/middleware/identidade_efetiva.go` | `aplicarProfessor` | o professor também acompanha os próprios lotes em `/jobs` |
| `internal/modulos/rotas.go`, `internal/permissoes/rotas.go` | listas de rotas | rotas novas declaradas como ação do módulo; rotas antigas saem |
| `internal/handlers/contas/professor_area_handlers.go` | `ListarMeusVinculos`, `ListarMinhasTurmas` | `materia_periodo` e `materia_tipo` nos vínculos; **corrige o 500** de `GET /professor/turmas` |
| `internal/handlers/sumarios/sumario_handlers.go` | `ListarSumariosDoProfessor` (novo) | `GET /professor/sumarios`: sumários da matéria, só de vínculo ativo; alimenta o modelo de planilha de faltas |
| `internal/handlers/avaliacoes/*` | `RegistrarAvaliacaoFinal`, `validarNotasParaAprovacao`, `getRegraAvaliacaoFinal`, `carregarNotasFormula`; **apagar** `batch_handlers.go` e `async_batch_handlers.go` | código morto da avaliação final manual eliminado, sem substituto |
| `internal/jobs/job.go` | `JobTypeRegistrarAvaliacaoFinalBatch` | removido |
| `cmd/server/*_test.go`, `internal/**/_test.go` | ver Validação | testes novos e migrados |
| `Documentação da API.md`, `CLAUDE.md`, `Dockerfile` (`LABEL version="8.0.0"`), `docs/Manual avaliacao final ensino superior.md`, `docs/Planos de Atualização/Plano de Atualizações 2.md` | — | API 8.0.0 (**breaking**), regras, plano com ✅ |

**Comportamento:** o professor lança, corrige e remove (com motivo) só onde tem vínculo; a academia e o secretário consultam. Depois de cada mudança, em segundos, a avaliação final do estudante é refeita; a tela de avaliações mostra o resultado anterior e o motivo.

## Validação realizada

PostgreSQL 16 real e Go 1.27 (o CI usa 1.24.12; dependências obtidas por espelhos do GitHub, sem alterar `go.mod`). `go build ./...` e `go vet ./...` limpos; `gofmt` limpo. `go test -p 1 ./...` em banco limpo: **tudo passa**.

- **Professor:** lançar/corrigir/remover nota e falta (autor, ledger preservado, rebuild, chave livre); sem vínculo, vínculo removido, outra academia, academia e rotas antigas (404); item de lote de professor × academia; `GET /professor/turmas`; vínculos e categorias.
- **Nota intacta:** com o limite de faltas excedido o cálculo usa 0, mas `projection_notas` e a contagem de `NotasRegistradas`/`NotaCorrigida` ficam idênticos, também depois de corrigir e remover faltas.
- **Recálculo (escolar):** aprovado → corrigir → reprovado (volta ao 6º ano e à turma de origem; agregado recarregado do ledger confere) → exame de recurso aprova → corrigir → aprovado direto (recurso anulado) → reprovado com recurso reprovado → remover a nota do recurso (volta a aguardar o recurso) → recalcular sem mudança não grava → reconstruir as projeções do zero dá o mesmo.
- **Recálculo (superior):** aprovado (2º semestre) → corrigir → reprovado (volta ao 1º semestre; turmas intocadas) → corrigir → aprovado.
- **Recálculo por faltas:** corrigir e remover uma falta vira e desvira o resultado; notas registradas idênticas.
- **Mutações provadas (reverter, falhar, restaurar):** sem a verificação de vínculo; com o cálculo gravando 0 na nota; sem reverter a progressão no agregado (só caiu depois de eu passar a conferir o agregado).
- **Rotas:** lista registrada idêntica antes e depois da eliminação do código morto (370).

## Falha antiga que não é desta tarefa

Nenhuma nesta validação (a falha antiga de `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` foi corrigida na Tarefa 152). Rode `go test` sempre em banco limpo e na ordem de `./...`: eventos de teste de `internal/db` deixados no mesmo banco quebram o rebuild dos testes de `cmd/server`.

## Como aplicar

1. **Confirme a base:** `git fetch origin && git diff --stat 677c10b origin/main`. Vazio = pode substituir.
2. **Apague** `internal/handlers/avaliacoes/batch_handlers.go` e `internal/handlers/avaliacoes/async_batch_handlers.go`.
3. **Copie** a pasta `rastreio-backend/` por cima da raiz.
4. **Verifique** (abaixo) e publique **junto** com a Tarefa 56 do front-end.

## Verificação

```bash
go build ./... && go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 JWT_SECRET=x DATABASE_URL=<banco limpo> go test -p 1 ./...
```

Esperado: tudo passa.

## Fora de escopo

- Mostrar o recálculo nas telas de avaliação: é a **Parte 32** do Plano 2 (a API já devolve `recalculada_em`, `nota_final_anterior`, `aprovado_anterior` e `motivo_recalculo`).
- Lançar falta **nova** de um ano que o estudante já deixou continua recusado (regra antiga: o estudante está noutro ano); corrigir e remover valem.
- Parte 3 do Plano 2 (avaliação final do superior fixa no código).

## Marcar como feito

`**Estado:** feito`, `(feito)` no título, secção **Resultado**, mover para `docs/Tarefas feitas/`, e a linha na tabela de versões da API (já inclusa: 8.0.0).

## Checklist

- [x] ✅ Rotas do professor e escrita da academia fechada
- [x] ✅ Remoção de nota e falta (eventos novos)
- [x] ✅ Recálculo (escolar e superior), com reversão da progressão
- [x] ✅ Código morto eliminado; rotas idênticas
- [x] ✅ Testes e provas por mutação
- [x] ✅ API 8.0.0, `CLAUDE.md`, plano com ✅

# (feito) Tarefa 157 — Plano 2, Partes 3, 35 e 32: avaliação final do superior fixa no código, limite de faltas sem teto e recálculo visível (backend)

**Estado:** feito (a Parte 3 fica parcial: falta o mecanismo da primeira instituição)
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `bcea630` (Tarefa 156)
**Entrega:** arquivos completos na pasta `rastreio-backend/`, com os mesmos caminhos do repositório. **Há 7 arquivos a apagar** (lista abaixo); nada a mover ou renomear.
**Ordem de deploy:** publicar **junto** com a Tarefa 61 do `rastreio-frontend`, **o front primeiro**. API **9.0.0** (rotas e campos removidos). Com o back novo e o front antigo, o Guia de Configuração do superior fica preso no passo do guia e as telas de regras e categorias respondem 404.

---

## Contexto

Pedidas as Partes 3, 35 e 32. Os planos mudaram: a primeira instituição real entra só em **janeiro de 2027**. A guia de avaliação dela ainda não foi entregue, e não há **nenhuma nota registada em produção**.

## Decisões de design

- **Mecanismo = código.** `internal/avaliacaosuperior` define o contrato (categorias adicionais e cadeia de regras) e o registo por `codigo_academia`. O motor de fórmulas, a cadeia, o zero por faltas, as pendências e o recálculo continuam os mesmos.
- **Sem mecanismo não se calcula.** Não há padrão. Notas continuam a ser lançadas; avaliações já gravadas ficam como estão e não são recalculadas.
- **Configuração removida antes do mecanismo** (o plano mandava o inverso). Aprovado em 2026-12-23: só há dados de demonstração.
- **Sem mapa de códigos antigos:** não há notas em produção.
- **Tabelas mantidas** (`projection_regras_avaliacao_final`, `projection_categorias_nota`), sem escrita. Apagá-las é outra entrega.
- **`avaliacoes.configurar` mantida:** ainda protege o envio da guia; só mudou o texto. O contrato de permissões não muda.
- **Reprovação definitiva:** quem diz se há etapa seguinte passa a ser o mecanismo, e não a tabela de regras. Avaliações de demonstração calculadas com regras antigas podem agora aparecer como reprovação definitiva.
- **Parte 35:** o teto passa a ser o da coluna `INTEGER` (`2147483647`). Acima disso, `400`.
- **Parte 32:** o motivo passa a `…: antes: <cadeia>; agora: <cadeia>`. A lista `avaliacoes_anuladas` é derivada dele, sem coluna nova. Motivos antigos não são separados. `recalculo_pendente` considera, para a academia, só as suas pendências.

## O que foi atualizado e onde

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/avaliacaosuperior/mecanismo.go` (**novo**) | — | Contrato, registo, categorias base, validação |
| `internal/handlers/apoio/avaliacao_superior.go` (**novo**) | — | Regras e categorias do superior a partir do mecanismo |
| `internal/handlers/apoio/avaliacoes.go` | `ListarRegrasAvaliacaoFinalAplicaveis` (1069) | Deixa de ler a tabela de regras |
| `internal/handlers/apoio/helpers.go` | — | Sai o acesso à projeção de categorias |
| `internal/handlers/apoio/recalculo_avaliacao_final.go` | motivo (358) | Formato `antes:`/`agora:` |
| `internal/handlers/avaliacoes/disponibilidade_superior_handlers.go` (**novo**) | — | Disponibilidade e lista dos admins |
| `internal/handlers/avaliacoes/formula_validacao.go` (**novo**) | — | Validação de fórmulas que ficou do arquivo removido |
| `internal/handlers/avaliacoes/avaliacao_final_handler.go` | `GetAvaliacoesFinaisEstudante` (88) e filtros | `recalculo_pendente`, `so_recalculadas` |
| `internal/handlers/estudantes/estudante_handlers.go` | `GetMinhasAvaliacoes` (1115) | Idem |
| `internal/handlers/notas/notas_handlers.go` | `ListarCategoriasNota` (464) e lançamento | Categorias fixas; sai a escrita |
| `internal/handlers/notas/async_batch_handlers.go`, `internal/jobs/job.go` | — | Saem os lotes de categorias |
| `internal/handlers/academias/configuracao_status_handlers.go` | passos (261) | Saem guia, categorias e regras; entra `limite-faltas` (opcional) |
| `internal/handlers/academias/anos_academicos_handlers.go`, `nivel_escolar_handlers.go` | dependências | Configuração antiga deixa de bloquear a remoção de anos e a troca de nível |
| `internal/projections/avaliacao_final_projection.go` | `condicaoReprovacaoDefinitiva` (686), `scanAvaliacoes` (698) | Dependências do mecanismo; `avaliacoes_anuladas`; filtro |
| `internal/projections/recalculo_motivo.go` (**novo**) | — | Formato do motivo, anuladas, pendência |
| `internal/cadastros/faltas_configuracao.go` | constante | Sem teto de 500 |
| `migrations/163_limite_faltas_sem_teto.sql` (**novo**) | — | `CHECK` passa a «nulo ou >= 1» |
| `cmd/server/main.go` | 698 e 878 | Duas rotas novas; saem as de configuração |
| `internal/permissoes/rotas.go`, `permissoes.go`, `internal/modulos/rotas.go` | — | Rotas e descrições |
| `CLAUDE.md`, `Dockerfile`, `Documentação da API.md`, plano 2 | — | Regras, versão 9.0.0, documentação e andamento |
| Testes (`cmd/server/*`, `internal/**`) | — | Novos casos e adaptação ao mecanismo |

**Apagar:**

```
docs/Manual avaliacao final ensino superior.md
internal/cadastros/categorias_nota.go
internal/cadastros/categorias_nota_test.go
internal/handlers/avaliacoes/avaliacao_final_regras.go
internal/handlers/avaliacoes/modelo_avaliativo_escolar.go
internal/handlers/notas/job_item_handlers.go
internal/projections/categorias_nota_projection.go
```

### Contrato

| Rota | Mudança |
| --- | --- |
| `GET /academia/avaliacao-final/disponibilidade` | Nova. `{disponivel, mensagem?}` |
| `GET /dominis/avaliacao-final/sem-mecanismo` | Nova. `{data: [{codigo_academia, nome, status}], total}` |
| `/academia/avaliacao-final/regras` (todos os métodos) | Removida |
| `POST`/`DELETE /academia/categorias-nota` e `/async` | Removidas |
| `GET …/categorias-nota` | Superior: fixas + do mecanismo, `anos_academicos: []` |
| `GET /academia/configuracao-status` | Saem `guia-avaliacao-final`, `categorias-superiores`, `regras-superiores`; entra `limite-faltas` |
| Listas de avaliação | `so_recalculadas`, `avaliacoes_anuladas`; nas do estudante, `recalculo_pendente` |

## Como integrar a primeira instituição

Criar `internal/avaliacaosuperior/mecanismo_<codigo>.go` com um `init()` que chama `Registrar(<codigo_academia>, Mecanismo{…})`, a partir da guia, com testes dos cálculos dela. Se a guia pedir uma conta que as fórmulas não exprimem, o contrato é alargado nessa tarefa.

## Validação realizada

Go 1.24.13 e PostgreSQL 16.16 descartável, banco novo por pacote, `RUN_POSTGRES_INTEGRATION=1`. As dependências do Go foram obtidas pelo GitHub com um `go.mod` temporário (o `proxy.golang.org` não é acessível no ambiente); o `go.mod` e o `go.sum` do repositório **não mudam**.

- Base (antes do commit 156): 32 pacotes `ok`. Depois da mudança, sobre `bcea630`: **33 pacotes `ok`, nenhuma falha**; `gofmt`, `go build` e `go vet` limpos.
- Clone novo de `bcea630`, com os arquivos copiados e os 7 apagados: `gofmt -l .` vazio, `go build` e `go vet` limpos, 33 pacotes `ok`, nenhuma falha.

| Regra desfeita | Teste que caiu |
| --- | --- |
| Instituição sem mecanismo passa a ter um padrão | `TestSuperiorSemMecanismo` |
| Reprovação intermédia conta como definitiva | `TestSuperiorReprovacaoSoEDefinitivaNoFimDaCadeia` |
| Volta o teto de 500 | `TestConfiguracaoStatusPassoOpcionalDoLimiteDeFaltas` |
| `recalculo_pendente` sempre falso | `TestRecalculoNoEnsinoSuperior` |

## Falha antiga que não é desta tarefa

Nenhuma.

## Como aplicar

1. `git diff --stat bcea630 HEAD` sobre os arquivos a substituir: vazio = pode substituir.
2. Copiar a pasta `rastreio-backend/` para a raiz e apagar os 7 arquivos.
3. Verificar (abaixo). A migration 163 aplica-se no arranque.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
go test -p 1 ./...   # com PostgreSQL descartável e JWT_SECRET de teste; os testes supõem banco vazio
```

## Fora de escopo

- Mecanismo da primeira instituição (aguarda a guia).
- Apagar as duas tabelas de configuração.
- Telas: Tarefa 61 do `rastreio-frontend`.
- Consulta de avaliação para professor: não existe hoje e não foi aberta.

## Resultado

Partes 35 e 32 implementadas. Parte 3: estrutura fixa no código feita e configuração removida; falta o mecanismo da instituição, e até lá a avaliação final do superior não é calculada.

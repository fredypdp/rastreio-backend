# (feito) Tarefa 170 — SMS agendado e automático (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `612ad29`, depois do commit de planos da mesma entrega
**Ordem de deploy:** antes da Tarefa 75 do `rastreio-frontend`

## Contexto

Plano de Atualizações 1, Parte 27.

## Decisões de design

- Disparo pelo executor de tarefas da Parte 21; o executor só grava na fila, quem envia é a fila.
- Público resolvido no envio pelo mesmo caminho do SMS manual (Parte 26).
- Uma execução por regra e por dia (chave primária). Sem cota ou acima do teto: nada é gravado (savepoint).
- Regra automática da instituição é reservada à conta dela.
- SMS automático do Spuri entra na lista fechada (evento 45), com teto próprio.

## O que foi atualizado e onde

| Arquivo | O que mudou |
| --- | --- |
| `migrations/173_sms_agendado_automatico.sql` (**novo**) | Três tabelas CRUD |
| `internal/handlers/comunicacao/{agendamento_handlers,regras_handlers,executores}.go` (**novos**) | Rotas e executores |
| `internal/notificacoes/{recorrencia,spuri}.go` (**novos**), `campanha.go`, `catalogo.go` | Recorrência, envio do Spuri, chaves, eventos 45 e 46 |
| `internal/{modulos,permissoes}/rotas.go`, `internal/db/politica_eventsourcing.go`, `internal/sysconfig/definicoes.go`, `cmd/server/main.go` | Rotas, permissões, tabelas, configuração, arranque |
| `cmd/server/sms_agendado_automatico_integration_test.go`, `internal/notificacoes/recorrencia_test.go` (**novos**) | Testes |
| `Documentação da API.md` (18.1.0), `Dockerfile`, `CLAUDE.md`, Plano 1 | Documentação |

## Validação realizada

- Go 1.24.13 e PostgreSQL 16, `GOPROXY=direct` com espelhos do GitHub numa cópia do `go.mod` fora do repositório.
- `go test -p 1 -count=1 ./...` com integração: verde (a base, antes da mudança, também).
- `go vet ./...` e `gofmt -l` limpos.
- Reverter → falhar → restaurar: tolerância (agendado e regra), cancelamento, sem cota, pausa, dono da regra, público das automáticas, teto do Spuri.
- Não executado: envio real pelo provedor; deploy.

## Resultado

Um defeito foi achado e corrigido pelos testes: a tarefa da ocorrência seguinte podia ter a mesma chave da que estava a correr, e a regra parava.

Fica por fazer: gatilhos por evento do sistema (a Parte 27 não os define) e o filtro do público do Spuri por módulo (sugestão).

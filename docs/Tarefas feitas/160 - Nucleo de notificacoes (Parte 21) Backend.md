---
criado: 26-12-2026
---
# (feito) Tarefa 160 — Núcleo de notificações, Parte 21 do Plano 1 (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `a281076`
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/` (o mesmo zip da Tarefa 161)
**Ordem de deploy:** back-end antes da Tarefa 65 do `rastreio-frontend`.

---

## Contexto

Implementar a Parte 21. Na análise apareceu um **problema de segurança que já existia**: o envio das credenciais por SMS gravava o texto completo, **com a senha temporária**, no ledger (`MensagemComunicacaoRegistrada`) e em `projection_mensagens_comunicacao`, legível em `GET /comunicacao/mensagens` por administradores e pela academia.

## Decisões de design

- Disparo no handler, depois do commit. A fila é a própria tabela de histórico; o corpo fica cifrado só enquanto está pendente e o histórico guarda o assunto.
- "Nunca duas vezes": envio interrompido fica `falhou` e não se repete; e-mail só se repete quando o Brevo responde 429 ou 5xx; SMS não se repete.
- Sem polling (NeonDB): o executor dorme até ser acordado ou até à próxima data.
- Cota de SMS é uma porta (`notificacoes.Cota`) sem implementação até a Parte 23: **nenhum SMS Academia automático sai**.
- A configuração é só da conta da academia (secretário não), porque decide gasto.
- `custo` fica `null`: não há preço por SMS no sistema.

## O que foi atualizado e onde

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/167_notificacoes_nucleo.sql` | — | **novo**: colunas e estados do histórico, **apaga as senhas já gravadas na tabela**, configuração por academia, tarefas e itens de resumo |
| `internal/notificacoes/catalogo.go` | `PermiteSMSSpuri` (linha 48) | **novo**: eventos, lista fechada, segmentos e texto de 160 |
| `internal/notificacoes/servico.go` | `ProcessarPendentes` (linha 318) | **novo**: fila, idempotência, envio imediato, executor |
| `internal/notificacoes/sms.go` | `EnviarSMS` (linha 52) | **novo**: envio com provedor de reserva (saiu de `apoio`) |
| `internal/notificacoes/agendador.go` | `executarUma` (linha 65) | **novo**: tarefa reivindicada, feita e concluída na mesma transação |
| `internal/notificacoes/resumo.go` | `JanelaResumo` (linha 42) | **novo**: notas 18h; faltas sexta 18h |
| `internal/notificacoes/config.go` | `despacharSMSAcademia` (linha 166) | **novo**: configuração, teto, limite, cota e ponto de entrada das Partes 24 e 25 |
| `internal/services/email_notificacao.go` | `EnviarEmailNotificacao` (linha 13) | **novo**: e-mail de notificação e erro tipado do Brevo |
| `internal/services/brevo_mailer.go` | `sendBrevoEmail` (linha 114) | devolve o status da recusa |
| `internal/handlers/apoio/comunicacao.go` | `EnviarSMSProtegido` (linha 63) | histórico em tabela com auditoria; texto com segredo nunca é guardado |
| `internal/handlers/apoio/autenticacao.go` | `EnviarCredenciaisSMS` (linha 122) | usa o envio protegido |
| `internal/handlers/comunicacao/comunicacao_handlers.go` | `CriarRemetenteComunicacao` (linha 109) | remetente em CRUD; filtro `canal` |
| `internal/handlers/comunicacao/notificacoes_config_handlers.go` | `AtualizarConfiguracaoNotificacoes` (linha 59) | **novo** |
| `internal/projections/mensagem_comunicacao_projection.go` | `List` (linha 80) | só consulta; campos novos |
| `internal/projections/remetente_comunicacao_projection.go` | `RemetenteComunicacaoProjection` (linha 15) | só consulta |
| `internal/projections/tabelas_declaradas.go` | — | sai a declaração das duas projeções |
| `internal/db/politica_eventsourcing.go` | `TabelasCRUD` (linha 331) | Parte 21 concluída; tabelas novas |
| `internal/db/safe_queries.go` | — | saem os dois agregados e eventos da whitelist |
| `internal/domain/aggregates/aggregate.go` | — | saem os dois casos da fábrica |
| `internal/middleware/rate_limit.go` | `RateLimitMiddleware` (linha 49) | `429` com `Retry-After`; mapa com limite de tamanho |
| `internal/handlers/autenticacao/dois_fatores_handlers.go` | `loginBloqueado` (linha 207) | falhas de login por conta |
| `internal/handlers/autenticacao/auth_handlers.go` | `Login` (linha 55) | aplica o limite |
| `internal/handlers/autenticacao/auth_email_handlers.go` | `linksDeRecuperacaoNaHora` (linha 382) | 3 links por conta por hora; registro no histórico |
| `cmd/server/main.go` | `main` (linha 107) | executor, limites por rota e rotas novas |
| `internal/modulos/rotas.go` | `rotasComunicacao` (linha 292) | rotas sob o módulo Comunicação; rotas de conta isentas |
| `internal/permissoes/rotas.go` | `reservada` (linha 243) | só a conta da academia |
| `cmd/server/notificacoes_integration_test.go` | `TestParte21…` (linha 151) | **novo**: testes das Partes 21 e 22 |
| `cmd/server/credenciais_temporarias_integration_test.go` | `totalMensagensRegistadas` (linha 156) | conta a tabela |
| `internal/db/politica_eventsourcing_test.go` | `—` (linha 245) | reprova a volta dos tipos |

Também: `Dockerfile` (versão), `Documentação da API.md` (11.1.0: seções 25 e 35), `CLAUDE.md`, `Plano de Atualizações 1.md`. **Apagados:** os três arquivos dos agregados de comunicação.

## Validação realizada

Go 1.24.11 e PostgreSQL 16 no sandbox. Módulos `golang.org/x`, `protobuf` e `yaml.v3` vieram dos espelhos no GitHub (arquivo de módulos à parte; `go.mod` e `go.sum` **não** mudaram). Base `main` @ `d229db5` verde antes da mudança; a base avançou para `a281076` (tarefa 159) durante o trabalho e a validação abaixo foi refeita num **clone novo** de `a281076` com os arquivos copiados por cima e as remoções aplicadas:

```
gofmt -l .      -> (vazio)
go build ./...  -> ok
go vet ./...    -> ok
go test -p 1 -count=1 ./...  (integração ligada) -> 33 pacotes "ok", 0 falhas
  ok spuri/cmd/server 64.667s
  ok spuri/internal/db 21.344s
  ok spuri/internal/handlers/autenticacao 4.003s
```

O envio real ao Brevo e aos provedores de SMS **não foi testado** (simulados). O Render/NeonDB de produção não foi testado.

| Regra desfeita | Teste que falhou |
| --- | --- |
| credenciais usando o envio comum | `Parte21SenhaTemporariaNuncaFica…` |
| lista fechada ignorada | `Parte21SMSDoSpuriSoNaListaFechada` |
| chave sem ocorrência fixa | `Parte21FilaIdempotente…` |
| repetição sem ser recusa do Brevo | `Parte21EmailSoRepete…` |
| limite de login retirado | `Parte21LimitesNasRotasPublicas` |
| limite de links por conta retirado | `Parte21LimitesNasRotasPublicas` |
| limite por destinatário retirado | `Parte21SMSDaAcademiaRespeitaCota…` |

Também testado: atualizar uma base parada na migration 165 com uma linha contendo senha, aplicar as duas migrations novas (na altura numeradas 166 e 167, mesmo conteúdo) e reaplicá-las: a senha foi apagada.

## Falha antiga que não é desta tarefa

Nenhuma falha de teste. Fora do escopo, mas visto: `ClientIP` aceita `X-Forwarded-For` de qualquer origem (gin sem `SetTrustedProxies`), por isso os limites **por origem** podem ser contornados; os limites por conta não.

## Como aplicar

1. **Confirme que a base não mudou:** `git fetch origin && git diff --stat a281076 origin/main` (vazio = pode copiar).
2. **Copie** o conteúdo do zip `rastreio-backend/` para a raiz do repositório.
3. **Apague** os três arquivos (estão no bloco git): `internal/domain/aggregates/mensagem_comunicacao.go`, `remetente_comunicacao.go`, `remetente_comunicacao_test.go`. Sem apagá-los o projeto **não compila**.
4. Aplique as migrations `167` e `168` **antes** de subir o binário.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 JWT_SECRET=... DATABASE_URL=postgres://... go test -p 1 -count=1 ./...
```

## Fora de escopo

- **Ledger:** os eventos antigos com senha temporária são só-inserção e **continuam lá**. Para ver se há algum: `SELECT count(*) FROM spuri_ledger WHERE event_type='MensagemComunicacaoRegistrada' AND payload::text ILIKE '%Senha temporaria:%';`. Contas ainda com `deve_alterar_senha` devem receber reenvio de credenciais (invalida a senha exposta).
- Cota de SMS e evento 14 (Parte 23); eventos académicos e financeiros (Partes 24 e 25).
- E-mails que já existiam (verificação, boas-vindas, código do 2FA, credenciais, recibos) continuam fora do histórico novo.

## Resultado

Implementado e validado como descrito acima; falta o utilizador aplicar, fazer o deploy e conferir o envio real.

---
criado: 26-12-2026
---
# (feito) Tarefa 161 — Notificações de segurança e conta, Parte 22 do Plano 1 (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `a281076` (depois da Tarefa 160, no mesmo zip)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`
**Ordem de deploy:** back-end e logo a seguir a Tarefa 66 do `rastreio-frontend`: `PUT /me/email` e `PUT /me/telefone` podem responder `202`, que o front antigo mostraria como "atualizado".

---

## Contexto

Implementar a Parte 22 **sem o login suspeito** (não há mecanismo para detectá-lo). Na análise: o 2FA de secretário, professor e encarregado falhava, porque o serviço só aceitava três tipos de conta.

## Decisões de design

- O código no contacto antigo só é exigido quando ele está **verificado**; sem verificação não há prova de posse, e exigir o código prenderia a conta a um endereço escrito errado. O antigo é avisado em qualquer caso.
- Os códigos usam o serviço de desafios do 2FA (hash, validade, tentativas, intervalo, teto, uso único). A troca pedida fica presa ao desafio.
- Estudante do nível escolar não verifica o próprio telefone (regra 9).
- Administrador **não** recupera senha por SMS (um SIM trocado não pode dar acesso de administrador).
- SMS do 2FA (opcional no plano) **não** foi criado.

## O que foi atualizado e onde

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/168_notificacoes_seguranca.sql` | — | **novo**: finalidades novas e trocas pendentes |
| `internal/notificacoes/seguranca.go` | `AvisarSenhaAlterada e irmãs` (linha 113) | **novo**: eventos 3, 4, 6, 7, 8, 11, 12, 13 |
| `internal/notificacoes/codigo_sms.go` | `RemetenteCodigoSMS` (linha 30) | **novo**: código por SMS, sem guardar o código |
| `internal/handlers/apoio/notificacoes.go` | `Notificar` (linha 16) | **novo**: aviso depois do commit |
| `internal/handlers/autenticacao/contact_handlers.go` | `ConfirmarTrocaContato` (linha 190) | troca confirmada no contacto antigo |
| `internal/handlers/autenticacao/telefone_handlers.go` | `Verificação e recuperação` (linha 281) | **novo** |
| `internal/handlers/autenticacao/auth_email_handlers.go` | `ResetarSenha` (linha 444) | evento 6 |
| `internal/handlers/autenticacao/profile_handlers.go` | `responderSenhaAlterada` (linha 454) | evento 6 |
| `internal/handlers/autenticacao/dois_fatores_handlers.go` | `confirmarMudancaDoisFatores` (linha 651) | eventos 3 e 4 |
| `internal/handlers/administradores/admin_handlers.go` | `Desativar, Deletar, AtualizarRole` (linha 570) | evento 11 |
| `internal/handlers/academias/academia_handlers.go` | `Ativar e Desativar` (linha 413) | eventos 12 e 13 |
| `internal/handlers/academias/solicitacao_cadastro_handlers.go` | `aprovação` (linha 437) | evento 12 (só SMS; o e-mail já existia) |
| `internal/handlers/contas/contas_handlers.go` | `edição de secretário e professor` (linha 294) | eventos 7 e 8 |
| `internal/services/dois_fatores_service.go` | `finalidades e tipos` (linha 54) | corrige o 2FA das contas de pessoa |
| `internal/services/email_dois_fatores.go` | `textos` (linha 62) | e-mail da troca |
| `internal/middleware/auth.go` | `allowlist do estudante inativo` (linha 170) | rotas novas |
| `internal/middleware/identidade_efetiva.go` | `rotaDeContaPropria` (linha 68) | rotas novas |
| `internal/handlers/autenticacao/dois_fatores_integration_test.go` | `—` (linha 84) | troca de e-mail agora confirmada; eventos 3 e 4 |
| `cmd/server/permissoes_rotas_test.go` | `rotas públicas` (linha 81) | duas rotas novas |

Também `cmd/server/main.go`, `internal/modulos/rotas.go`, `internal/db/politica_eventsourcing.go`, `Documentação da API.md` (12.0.0), `Dockerfile`.

Contrato: `POST /me/contato/confirmar`, `GET/POST /me/telefone/verificacao...`, `POST /telefone/recuperar-senha/{solicitar,confirmar}` (seção 35 da API).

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
| troca sem código no contacto antigo | `Parte22TrocaDeTelefoneConfirmadaNoAntigo` |
| SMS de senha mesmo com e-mail verificado | `Parte22SenhaAlteradaAvisa…` |
| recuperação sem telefone verificado | `Parte22RecuperacaoDeSenhaPorSMS` |

## Falha antiga que não é desta tarefa

Nenhuma falha de teste.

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

**Atenção ao custo:** em produção os eventos 4, 6 (sem e-mail verificado), 7, 8, 12 e 13 passam a gastar SMS do Spuri.

## Fora de escopo

- Login suspeito (evento 9) e SMS do 2FA.
- Quem perdeu o acesso ao contacto antigo **verificado** não consegue trocá-lo sozinho; não há fluxo de suporte.
- Telas (Tarefa 66 do front-end).

## Resultado

Implementado e validado como descrito acima; falta o utilizador aplicar, fazer o deploy e conferir o envio real.

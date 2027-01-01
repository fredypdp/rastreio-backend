# (feito) Tarefa 169 — Pacote `finance` (Plano 1, Parte 2) e link de ativação (Plano 2, Parte 48) (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `e60e1f4`
**Entrega:** arquivos completos na pasta `rastreio-backend/`, mais `git rm` dos caminhos antigos
**Ordem de deploy:** junto com a Tarefa 74 do `rastreio-frontend`. O front-end (página `/ativar-conta`) tem de estar publicado antes ou ao mesmo tempo: o link dos e-mails aponta para ela. Migration 172.

---

## Contexto

Duas Partes na mesma entrega: (1) refatoração pura que junta o financeiro num só pacote; (2) nenhum e-mail leva senha.

A Parte 49 (secretário administrador) fazia parte do mesmo pedido e **não foi começada**.

## Decisões de design

**Pacote `finance`**
- Três caminhos de ciclo, não dois: além de `apoio` ↔ financeiro e `modulos` ↔ financeiro, `middleware`, `apoio` e `notificacoes` importam `modulos`, e o HTTP do financeiro precisa deles. Injetar só os efeitos de `efeitos_pagamento.go` não bastava.
- `apoio`: o que usava o financeiro saiu (`FinanceiroService`, `FinanceError`, filtro da taxa de inscrição → `finance`; catálogo do pagador → `servicosextras`). `apoio.CatalogoParaPagador` recebe o filtro como parâmetro.
- `modulos`: deixou de importar o financeiro. O contrato entre os dois está em `modulos/contrato_financeiro.go`; `finance` usa aliases. Uma assinatura interna mudou: `EmitirCobrancaDeModulo` devolve só o id.
- `finance` é pacote de base (importado por `assinaturas`, `comunicacao`, `servicosextras`).
- Serviço e HTTP continuam num só pacote (ponto 31 das Interpretações).

**Link de ativação**
- A invalidação da chave está em gatilhos do banco, para nenhum caminho a esquecer.
- A chave fica presa ao e-mail para onde foi: se o e-mail mudar, não ativa.
- Criar o link não mexe em `sessoes_validas_desde`, senão o intervalo de reenvio bloquearia o primeiro reenvio após o cadastro.
- O endereço vai como texto, sem `<a href>`.
- O e-mail do administrador continua a sair em qualquer ambiente, como antes; os outros só com `ENV=production`.

## O que foi atualizado e onde

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/handlers/finance/` (**novo local**) | pacote inteiro | recebe `internal/finance` e o HTTP de `internal/handlers` |
| `internal/handlers/finance/{doc,financeiro_http,contrato_modulos}.go` (**novos**) | — | explicação dos ciclos; parte comum do HTTP; aliases do contrato |
| `internal/modulos/contrato_financeiro.go` (**novo**) | — | tipos, erros e validações trocados com o financeiro |
| `internal/modulos/export_test.go` (**novo**) | — | testes de integração passam a pacote externo `modulos_test` |
| `internal/handlers/servicosextras/catalogo_pagador_handlers.go` (**novo**) | — | catálogo público e do estudante |
| `internal/handlers/apoio/arquitetura_test.go` | regra de isolamento | aceita `finance` como base |
| `internal/db/safe_queries_test.go` | `financeSourceDir` | novo caminho |
| `migrations/172_chaves_ativacao.sql` (**novo**) | — | tabela, índice e gatilhos |
| `internal/db/chaves_ativacao.go` (**novo**) | `PrepararAtivacao` (51), `AtivarConta` (108) | emitir e consumir a chave em transação |
| `internal/db/politica_eventsourcing.go` | `TabelasCRUD` | `chaves_ativacao` |
| `internal/services/email_ativacao.go` (**novo**) | `EnviarLinkDeAtivacao` (52) | e-mail sem senha |
| `internal/services/{email_service,email_modulos,email_html_templates}.go` | — | removidas as funções que punham senha no e-mail |
| `internal/handlers/apoio/ativacao.go` (**novo**) | `PrepararAtivacao` (38), `EnviarAtivacaoEmail` (53) | caminho único de envio por e-mail |
| `internal/handlers/autenticacao/ativar_conta_handlers.go` (**novo**) | `AtivarConta` (20) | `POST /ativar-conta` |
| `cmd/server/main.go` | linha 382 | rota pública, com limite |
| `internal/modulos/rotas.go`, `cmd/server/permissoes_rotas_test.go` | listas de rotas | declaram a rota nova |
| `academias/`, `contas/`, `administradores/`, `autenticacao/credenciais_reenvio*`, `internal/credmigracao` | pontos de envio | link em vez de senha |
| `CLAUDE.md`, `Documentação da API.md` (18.0.0), Planos 1 e 2 | — | estado e regras |

**API:** `POST /ativar-conta` `{chave, nova_senha}` → `200 {message}`; `400` igual para chave desconhecida, usada, invalidada ou expirada.

## Validação realizada

Go 1.24.13, PostgreSQL 16, banco vazio. Os módulos foram obtidos por espelhos do GitHub com um `go.mod` fora do repositório (o `go.mod` não mudou).

- Base (`e60e1f4`): 1.663 passam, 3 saltados, 0 falhas.
- Só com a Parte 2: os mesmos 1.666 testes pelo nome, com o mesmo resultado; 388 rotas com as mesmas cadeias de middlewares.
- Entrega completa, num clone novo do `main` com o pacote e o bloco git aplicados: 46 pacotes, 1.665 passam, 3 saltados, 0 falhas; 389 rotas (as 388 de antes com as mesmas cadeias, mais `POST /ativar-conta`). Saíram 5 testes do antigo e-mail de boas-vindas com senha.

| Defeito introduzido de propósito | Teste que falhou |
| --- | --- |
| senha dentro do e-mail | `TestParte48NenhumEmailLevaSenha` |
| sem o gatilho de contas de pessoa | `TestParte48ChaveDeUsoUnicoEInvalidacoes` |
| um módulo a importar outro | `TestPacotesDeModuloNaoSeImportam` |

Nota: a suíte precisa de `JWT_SECRET`, que faltava no comando do `CLAUDE.md` (acrescentado).

## Falha antiga que não é desta tarefa

Nenhuma.

## Não validado

- Envio real pelo Brevo: em particular, se ele reescreve o endereço mesmo sendo texto.
- Nenhuma conta real; nada em navegador.

## Como aplicar

`git diff --stat e60e1f4 HEAD` deve vir vazio; copiar a pasta por cima da raiz e correr o bloco git da entrega.

## Fora de escopo

Parte 49; envio por SMS (não muda); o e-mail de recuperação de senha (continua com link `<a>`).

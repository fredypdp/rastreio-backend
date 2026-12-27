# (feito) Tarefa 162 — Partes 15 e 31 do Plano 2: o que faltava, e nada de detalhe interno para o cliente (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` com as Tarefas 160 e 161
**Versão da API:** 13.0.0 (**breaking**)
**Migration:** nenhuma
**Ordem de deploy:** junto com a Tarefa 67 do `rastreio-frontend`.

## Contexto

Reenviar credenciais mostrava ao cliente que o servidor não estava em modo de produção. A mesma família de falhas existia no armazenamento de arquivos (a resposta podia citar variáveis do servidor) e no erro cru do provedor de SMS.

## O que mudou

- `ResultadoCredenciais` só serializa motivos de negócio; o resto sai como `falha_envio` e o motivo real vai para o log.
- Falha de armazenamento: frase neutra (`apoio.ResponderArquivosIndisponiveis`). `/health` deixa de devolver o erro do banco.
- Comunicação: código e texto de erro do provedor só para o administrador.
- Encarregados: `turma`, `ano`, `nome_academia`, `deve_alterar_senha`, `pode_reenviar_credenciais`.
- Testes: encarregado com educandos em duas academias; secretário na demonstração.
- Planos 1 e 2, `Documentação da API.md`, `CLAUDE.md`, `Dockerfile`.

## Sobre o reenvio fora de produção

O cadastro e o reenvio usam a mesma verificação de `ENV=production`. A mensagem que foi vista quer dizer que o servidor que atendeu o reenvio não tinha `ENV=production` naquele momento. Confirmar a variável no servidor; o registo passa a mostrar `[credenciais] envio por ... não feito: ...`.

## Validação

`go build`, `go vet` e `go test -p 1 ./...` com PostgreSQL 16; telas vistas num navegador com o servidor local.

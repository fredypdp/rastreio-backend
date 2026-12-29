# (feito) Tarefa 166 — Plano 2, Partes 50, 36 e 25: contactos das contas e aviso de compra aos administradores (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `8fbd599`
**Entrega:** arquivos completos e atualizados, com os mesmos caminhos do repositório
**Ordem de deploy:** nenhuma dependência com a Tarefa 71 do `rastreio-frontend`; qualquer ordem.

---

## Contexto

- **Parte 50:** secretário, professor e encarregado passam a ver o estado de cada contacto e a verificá-lo. O servidor já o permitia; faltava a prova de ponta a ponta. A tela é a Tarefa 71 do front-end.
- **Parte 36:** só front-end. A integração com a Intelize (Parte 37) **não** foi feita.
- **Parte 25:** os administradores passam a ser avisados das compras das academias (evento 44).

## Decisões de design

- **Gatilho pela caixa de saída do ledger**, e não por uma chamada em `aplicarEfeitosPagamento`: o pagamento manual do FPP chama `modulos.AplicarPagamento` diretamente e não passa por essa função. O facto que confirma o pagamento é gravado em todos os caminhos, a tarefa do aviso nasce na mesma transação e a reconstrução não a repete.
- **Uma notificação por cobrança e destinatário:** a ocorrência da chave é a cobrança, não o evento.
- **Destinatários:** todos os administradores ativos com e-mail verificado, incluindo `gerente`. `GetAdminsParaNotificar` não foi reaproveitada porque só escolhe `adm` e `fpp`.
- **Botão:** o FPP vai para `/modulos/pagamentos-manuais` (onde vê os pedidos); os demais para `/modulos`.
- **Fora do e-mail:** referência, telefone, motivo do pagamento manual e referência externa. Pagamento divergente ou "pago em duplicidade" não gera aviso.
- **Parte 50 sem código de produção:** as rotas já eram "de conta" (agem sobre a conta real do secretário, professor e encarregado).

## O que foi atualizado e onde

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/notificacoes/compras.go` (**novo**) | `EvCompraAcademia` (l. 27), `compraDaAcademia` (l. 38), `oQueFoiComprado` (l. 127) | evento 44: destinatários, texto, botão e chave |
| `internal/notificacoes/factos.go` | `cobranca`, caso `success` (l. 530) | chama o aviso de compra |
| `internal/notificacoes/servico.go` | `Mensagem`, `corpo`, `corpoDe`, `entregar` (l. 73 a 276) | botão opcional nos e-mails |
| `internal/services/email_notificacao.go` | `EnviarEmailNotificacaoComBotao` | o mesmo e-mail, com botão quando há endereço |
| `cmd/server/parte25_compras_test.go` (**novo**) | — | webhook duplicado, segundo facto da mesma cobrança, destinatários, pacote e pagamento manual |
| `cmd/server/parte50_verificacao_contas_test.go` (**novo**) | — | secretário, professor e encarregado: verificar e-mail e telefone; trocar anula |
| `Documentação da API.md` | versão 15.1.0, §5 e §36.1 | contrato atualizado |
| `Dockerfile` | `LABEL version` | 15.1.0 |
| `CLAUDE.md` | §5 | duas regras novas e as provas |
| Planos 1 e 2 | Anexo A (evento 44); Partes 50, 36 e 25 | implementadas |

Sem rotas novas, sem migration (a 171 ficou livre), sem variáveis novas (usa o `FRONTEND_URL` que já existe).

## Validação realizada

Go 1.24.13 e PostgreSQL 16, banco novo por execução. Neste ambiente `proxy.golang.org` não responde: as dependências vieram dos espelhos no GitHub por um `-modfile` temporário fora do repositório (`go.mod` e `go.sum` não mudaram).

- Base sem a mudança: todos os pacotes `ok`.
- Com a mudança: `gofmt -l internal cmd` vazio; `go build` e `go vet` limpos; `cmd/server` `ok` e os outros 33 pacotes `ok`.
- E-mail e SMS capturados por servidores de teste; nenhum envio real.

| Regra desfeita | Resultado |
| --- | --- |
| chave por evento em vez de cobrança | falhou: 2 avisos onde se esperava 1 |
| sem o gancho no facto | falharam os dois testes da Parte 25 |
| só `adm` e `fpp` | falhou: o `gerente` não recebeu |
| sem exigir e-mail verificado | falhou: recebeu quem não devia |
| `/email/verificar-email/solicitar` fora das rotas de conta | falhou a Parte 50 (403) |

## Falha antiga que não é desta tarefa

Nenhuma.

## Como aplicar

1. `git fetch origin && git diff --stat 8fbd599 origin/main -- CLAUDE.md Dockerfile "Documentação da API.md" "docs/Planos de Atualização" internal/notificacoes internal/services/email_notificacao.go`. Vazio = pode copiar; se aparecer algum arquivo (há outra sessão a trabalhar), não substitua: peça a reaplicação.
2. Copie o conteúdo do zip para a raiz do repositório.
3. `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test -p 1 -count=1 ./...`.

## Fora de escopo

Integração com a Intelize (Parte 37); Partes 26, 27, 28 e correções da Parte 23 do Plano 1; Partes 41 (correções) e 54 do Plano 2.

## Resultado

As três Partes foram implementadas. Desvio do plano: o gatilho da Parte 25 é a caixa de saída do ledger (ver "Decisões de design"), e o texto da Parte foi ajustado.

# (feito) Tarefa 156 — Plano 2, Parte 34: entidade e referência no pagamento por referência (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `5a6a130` (Tarefa 155)
**Entrega:** arquivos completos na pasta `rastreio-backend/`, com os mesmos caminhos do repositório. Nenhum arquivo a apagar, mover ou renomear.
**Ordem de deploy:** **o back-end vai primeiro**, antes da Tarefa 60 do `rastreio-frontend`. O front novo só lê o bloco `referencia`; com o back-end antigo, toda cobrança REF apareceria como erro.

---

## Contexto

A consulta ao provedor substituía `payload.response`, e o `trade_query` do PayPay não devolve `entity_id` nem `reference_id`. **Reproduzido no `main`** com o PayPay simulado: depois de criar, entidade `00123` e referência `100000001`; depois de consultar, as duas vazias. A AppyPay não tinha um formato comum e a tela mostrava o JSON cru.

Também pedido: grafia «acadêmico/a» no lugar da grafia com acento agudo.

## Decisões de design

- **Bloco em `payload.referencia`**, separado da resposta bruta. Sem coluna nova: o bloco viaja com o payload que todos os escritores já copiam.
- **Duas travas:** quem grava o evento anota o bloco (`utils.AnotarReferencia`); a projeção deriva-o de eventos antigos e nunca o apaga com um evento sem ele.
- **Sem o bloco, a cobrança não é marcada como falhada:** o provedor pode tê-la criado. Fica pendente com `referencia_situacao` (`a_gerar` ou `indisponivel`).
- **`valor` no resultado da cobrança:** a tela tem de mostrar quanto pagar e o resultado dos serviços extras não o trazia.
- **Dois defeitos do caminho assíncrono da AppyPay, fora do texto da Parte 34:**
  - O aviso «referência gerada» e o aviso «paga» têm o mesmo id; o segundo seria descartado como repetido. O aviso de estado pendente passa a ter chave própria; os restantes ficam como antes.
  - Se o 202 não devolver o id, o webhook não encontrava a cobrança. Agora procura também pelo `merchantTransactionId`.
- **Grafia:** substituída em código, mensagens, testes e documentos, inclusive documentos de tarefas antigas. Os `.patch` históricos ficaram intactos, para continuarem a aplicar. Nenhuma ocorrência era chave gravada nem comparada.

## O que foi atualizado e onde

**37 arquivos alterados + 4 novos**, mais este documento.

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/utils/referencia_pagamento.go` (**novo**) | — | Bloco, extração PayPay e AppyPay, situação |
| `internal/finance/servico.go` | `ChargeResult` (linha ~150), `CobrancaResumo` (~205), criação (391), cancelamento (597), consulta (1119), webhook (1298 e 1367), `preencherReferencia` (1542), `completarReferencia` (1550) | Grava e devolve o bloco; webhook pelo `merchantTransactionId` |
| `internal/finance/provedor_appypay.go` | `ChaveEventoWebhook` (534) | Chave própria do aviso pendente |
| `internal/projections/financeiro_projection.go` | upsert da cobrança (~340) | Deriva e preserva o bloco |
| `internal/finance/cobranca_modulo.go` | `CobrancaModuloEstado` (61) e (172) | Bloco nos módulos |
| `internal/modulos/pedidos.go` | `PagamentoView` (125, 158) | `data.pagamento.referencia` |
| `migrations/162_referencia_de_pagamento.sql` (**novo**) | — | Recupera do ledger o bloco das cobranças antigas; idempotente, não altera o ledger |
| `internal/finance/referencia_integration_test.go`, `internal/utils/referencia_pagamento_test.go` (**novos**) | — | Testes |
| `Documentação da API.md` | versão **8.3.0**, 19 (introdução), 19.4, 19.6, 19.7, 19.11, 19.18, **19.32** (nova), 29.10 | Contrato |
| `Dockerfile` | `LABEL version` | `8.3.0` (estava em 8.1.0) |
| `CLAUDE.md` | 5.6 | Regra do pagamento por referência |
| `docs/Planos de Atualização/` (1 e 2) | Plano 2: Partes 33 e 34, visão geral, registro; Plano 1: Partes 6 e 8 | Andamento |
| Demais arquivos alterados | textos e comentários | Só a grafia «acadêmico/a» |

API (só acrescenta): `referencia {entidade, numero, valido_ate?}`, `referencia_situacao`, `valor`.

## Validação realizada

Go 1.24.13 e PostgreSQL 16, com um banco novo por pacote. O proxy de módulos do Go estava bloqueado: os módulos vieram dos espelhos no GitHub, por um `go.mod` temporário fora do repositório.

- `gofmt -l .` vazio; `go build ./...` e `go vet ./...` limpos.
- `go test -p 1 ./...`: **32 pacotes ok, 1633 PASS, 0 FAIL, 2 SKIP** (testes de notas e faltas, sem relação).
- Testes `Referencia` duas vezes no mesmo banco: ok.

| Proteção desfeita | Teste que falhou |
| --- | --- |
| Bloco na criação | testes `IntegrationReferencia…` |
| Trava da projeção | testes `IntegrationReferencia…` |
| Derivação na projeção | `ReferenciaProjecaoDerivaENuncaApaga` |
| Derivação e bloco no webhook | também `ReferenciaAssincronaChegaPorWebhookEDepoisEPaga` (sozinho, o webhook é coberto pela projeção) |
| Chave do aviso pendente | `ReferenciaAssincrona…` |
| Busca pelo `merchantTransactionId` | `ReferenciaAssincrona…` |

## Falha antiga que não é desta tarefa

Nenhuma.

## Como aplicar

1. `git fetch origin && git diff --stat 5a6a130 origin/main` — vazio = pode substituir.
2. Copiar o conteúdo de `rastreio-backend/` por cima da raiz.
3. Publicar. A migration 162 corre no arranque.

## Verificação

Depois do deploy, listar as cobranças que **não deu para recuperar** (só leitura). As falhadas são esperadas; interessam as pendentes.

```sql
SELECT id, codigo_academia, provedor, merchant_transaction_id, payload->>'status' AS estado
FROM financeiro_cobrancas
WHERE upper(payload->>'payment_method') LIKE 'REF%' AND NOT (payload ? 'referencia')
ORDER BY estado;
```

Não executei esta consulta sobre dados de produção.

## Fora de escopo

- **Gerar e pagar uma referência no ambiente de teste da AppyPay e do PayPay** (faltam as credenciais). A Parte 34 fica **parcial**.
- O formato da referência na AppyPay vem da documentação dela; não foi visto numa resposta real.
- Intelize (Parte 37).

## Resultado

Implementado e validado com provedores simulados. Desvios: o número da versão é 8.3.0, porque a Tarefa 155 usou a 8.2.0; corrigidos os dois defeitos assíncronos acima.

## Checklist

- [x] Base conferida
- [x] `gofmt`, `build`, `vet` e suíte completa
- [x] Ciclo desfazer, falhar, restaurar
- [ ] Referência paga de ponta a ponta no ambiente de teste

# (feito) Tarefa 164 — Partes 23, 24 e 25 do Plano 1: pacotes de SMS e notificações académicas e financeiras (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `03aa5ac` (já com a Tarefa 163)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`
**Ordem de deploy:** este back-end primeiro, depois a Tarefa 69 do `rastreio-frontend`

---

## Contexto

Implementar a Parte 23 (os pacotes valem para academias **e para o Spuri**), a Parte 24 com regra nova (notas e faltas no mesmo resumo semanal, só quando há registos, só por e-mail e nunca por SMS), a Parte 25 (o e-mail de recibo e factura só com a Parte 19 do Plano 2) e marcar a Parte 22 como implementada (login suspeito descartado).

## Decisões de design

- **O pacote é um pedido de módulo** (`modulo: comunicacao`, `plano`: o pacote). Cobrança, pagamento manual, atribuição, cancelamento e recibo são os que já existem.
- **Cota em CRUD** (`internal/cotasms`), com linha travada (`FOR UPDATE`) e extrato. Consumo por **segmento**.
- **SMS de segurança e credenciais do Spuri nunca é bloqueado** por falta de cota (fica `excedente`). O escrito por um administrador é recusado.
- **Caixa de saída transacional** (`db/outbox.go`): a tarefa do aviso é gravada na transação do evento. Apanha rotas, lotes e recálculo num só ponto, e a reconstrução não reenvia.
- **Limite de faltas sem SMS** (conta como "faltas"), um e-mail ao atingir e um ao ultrapassar.
- **Correções e remoções** entram no resumo semanal, para o encarregado não ficar com um dado errado.
- **Evento 30** não ganha e-mail novo: o recibo atual da Facturação mantém-se.

## O que foi atualizado e onde

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/169_pacotes_sms.sql` (**novo**) | — | `sms_cotas`, `sms_cota_movimentos`, `sms_cota_solicitacoes` |
| `internal/cotasms/cota.go` (**novo**) | `Consumir` (133), `ConsumirSemBloqueio` (152), `Devolver` (181), `Creditar` (217) | Cota, extrato e tarefa do aviso 14 |
| `internal/modulos/pacotes_sms.go` (**novo**) | `cotarPacoteSMS` (45), `creditarPacote` (67), `estadoComunicacao` (81), `ConfirmarPacoteSpuri` (162) | Preço, crédito, estado do módulo e registo do Spuri |
| `internal/modulos/cobertura.go` | `CotarContratacao` | Comunicação cota por pacote |
| `internal/modulos/pedidos.go` | `efeitoDoPedido` (796) | Pagamento do pacote soma à cota; `sms_creditados` |
| `internal/modulos/servico.go`, `calculo.go`, `rotas.go` | estado, `Cotacao` | `sms_restantes`, `sms`, rotas isentas |
| `internal/notificacoes/factos.go` (**novo**) | `executarFacto` (72), `limiteDeFaltas` (270), `NotificarSolicitacaoStatus` (403) | Eventos 21 a 33 e 35 a 40 |
| `internal/notificacoes/cota.go` (**novo**) | `acertarCota`, `executarAvisoCota` | Devolução, excedente e evento 14 |
| `internal/notificacoes/config.go` | `despacharSMSAcademia` (165), `notificarEstudante` (255) | Cota real; sem consumo repetido; contacto em falta não envia |
| `internal/notificacoes/resumo.go` | `grupoResumo` (42), `JanelaResumo` (52) | Resumo semanal único; sem resumo por SMS |
| `internal/notificacoes/catalogo.go` | `EventosConfiguraveis` | Saem 21 a 24; novos números do Anexo A |
| `internal/notificacoes/servico.go`, `agendador.go` | `concluir` (296), `executarUma` | Acerto da cota; tarefa `facto` |
| `internal/db/outbox.go` (**novo**), `event_store.go` | `agendarFactoTx` (24), `AppendTx` | Caixa de saída |
| `internal/handlers/apoio/comunicacao.go` | `enviarSMS` (69) | Reserva e devolução da cota no envio manual |
| `internal/handlers/assinaturas/cota_sms_handlers.go` (**novo**) | — | Saldo, extrato e registo do Spuri |
| `internal/handlers/academias/academia_status_escolar_handlers.go` | `avisarSolicitacaoStatus` (302) | Avisos 27 e 28 que não passam pelo ledger |
| `internal/handlers/comunicacao/*.go` | envio e `responderConfiguracao` (37) | `409 cota_sms_insuficiente`; `cota_disponivel` pelo saldo |
| `internal/services/contato_estudante.go` | `SemContato` (81) | Distingue "não há a quem enviar" de falha |
| `internal/permissoes/rotas.go` | reservadas | A cota é só da conta da academia |
| `cmd/server/main.go` | rotas; `SetLedgerWriteHook` (235) | Rotas novas; acorda o executor |
| `cmd/server/pacotes_sms_notificacoes_test.go` (**novo**), `notificacoes_integration_test.go` | — | Testes |
| `Documentação da API.md`, `Dockerfile` | §25, §29.12, §36 | **15.0.0** |
| `CLAUDE.md`, Planos 1 e 2 | — | Regras e estado |

**API:** `GET /academia/comunicacao/cota`; `GET /admin/comunicacao/cota-spuri`; `POST /admin/comunicacao/cota-spuri/solicitacoes` e `.../:id/confirmar`. Contratação, cotação e atribuição manual aceitam `modulo: comunicacao`. Erro novo: `409 cota_sms_insuficiente`.

## Validação realizada

Go 1.24.13 e PostgreSQL 16, base nova, dependências por espelhos do GitHub (`-modfile` fora do repositório). Base antes da mudança: verde.

```
gofmt -l cmd internal   -> vazio
go build ./... && go vet ./...   -> sem erros
go test -p 1 -count=1 ./...   -> exit 0, 34 pacotes ok, 0 FAIL
```

Os factos gerados por toda a suíte (mais de 200) foram processados sem nenhum erro.

| Regra desfeita | Resultado |
| --- | --- |
| Consumo sem verificar saldo | teste falhou |
| SMS falhado sem devolver | teste falhou |
| Faltas fora do resumo das notas | teste falhou |
| Pacote sem exigir Gestão Acadêmica na cotação | teste falhou |
| SMS de segurança do Spuri sem acerto | teste falhou |
| Aviso de cobrança substituída | teste falhou |

Restauradas, voltaram a passar. Não validado: envio real por Brevo, GoSMS, Ziett e provedor de pagamento.

## Falha antiga que não é desta tarefa

Nenhuma na ordem normal. Os testes partilham a base: correr `./internal/...` antes de `./cmd/server` faz os testes do professor falharem na reconstrução.

## Depois do deploy

1. O FPP regista o saldo atual de SMS do Spuri em Comunicação → Cota de SMS; até lá o SMS escrito por administrador é recusado.
2. Só factos **novos** avisam; não há envio retroativo.
3. O plano gratuito do Brevo tem 300 e-mails por dia: os avisos novos gastam desse limite.

## Fora de escopo

SMS manual da academia e envio coletivo (Parte 26), agendados (Parte 27), canal por evento (Parte 24 do Plano 2), FT + RC (Parte 19 do Plano 2). A rota de teste da Ziett não consome cota.

## Resultado

Partes 22, 23 e 24 implementadas; Parte 25 parcial (falta o e-mail de recibo e factura).

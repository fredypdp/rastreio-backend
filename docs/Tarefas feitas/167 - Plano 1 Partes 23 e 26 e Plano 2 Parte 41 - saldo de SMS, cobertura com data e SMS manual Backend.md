# Tarefa 167 — Saldo de SMS no provedor, cobertura com data e SMS manual da academia (backend) (feito)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `6f4e0fd` (inclui a Tarefa 166)
**Entrega:** arquivos completos na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** antes da Tarefa 72 do `rastreio-frontend`, na mesma janela (a API 16.0.0 é incompatível com as telas antigas de SMS)

## Contexto

Plano 2, Parte 41 (correções); Plano 1, correções da Parte 23, Parte 26 e conferência da Parte 28; Plano 2, Parte 54 (só escrita).

## Decisões de design

- Cada acréscimo de cobertura tem intervalo; a cobertura calcula-se por segmentos, para nunca cobrar duas vezes.
- A reserva de saldo fica em `EnviarSMS`, o único caminho ao provedor, sob trava de linha.
- Sem resposta do provedor a um envio, conta como gasto até à leitura seguinte.
- Conta `postpaid`: o envio para e o FPP é avisado.
- A Ziett não tem rota de saldo na referência oficial (só mensagens e campanhas): não é usada; a migration passa o padrão `ZIETT` para `GOSMS`.

## O que foi atualizado e onde

### Parte 41 (cobertura)
| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/170_cobertura_com_data.sql` (**novo**) | — | `vale_desde`/`vale_ate` em `modulos_excedentes` |
| `internal/modulos/calculo.go` | `CotarExcedente` (linha 207) | excedente em todos os períodos de Gestão já pagos; tipo `Acrescimo` e `LimiteEm` |
| `internal/modulos/cobertura.go` | `diferencasDoPeriodo` (linha 96) | cobra por intervalo só o que falta; renovação por pagar e excedente não coexistem |
| `internal/modulos/servico.go` | `aplicarAcrescimos` (linha 792) | limite de hoje e intervalos no evento `ModuloExcedenteAplicado` |
| `internal/projections/financeiro_modulos.go` | `aplicação do excedente` (linha 84) | grava o intervalo; `limite` só soma o que não tem data |

### Parte 23 (saldo de SMS)
| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/171_saldo_sms_provedor.sql` (**novo**) | — | leitura do provedor, reservas, GoSMS padrão |
| `internal/cotasms/saldo.go` (**novo**) | `Reservar` (linha 223) | saldo do provedor, reserva sob trava, avisos ao FPP |
| `internal/cotasms/cota.go` | — | retirado o consumo sem saldo (`excedente`) |
| `internal/notificacoes/saldo.go` (**novo**) | `atualizarSaldo` (linha 111) | consulta à GoSMS e última leitura |
| `internal/notificacoes/sms.go` | `EnviarSMS` (linha 79) | único caminho ao provedor: reserva antes de enviar; sem Ziett |
| `internal/notificacoes/servico.go` | `entregar` (linha 270) | recebe quem paga; motivo `sem_saldo_sms` |
| `internal/notificacoes/cota.go` | `textoDoAviso` (linha 82) | textos dos avisos; unidade por SMS |
| `internal/notificacoes/catalogo.go` | — | retirado o cálculo de segmentos; evento 41 |
| `internal/services/comunicacao_gosms_client.go` | `Creditos / Carregamentos` (linha 165) | `/v1/credits` e `/v1/recharges` |
| `internal/handlers/assinaturas/cota_sms_handlers.go` | `SaldoSMSDoSpuri` (linha 70) | saldo do Spuri; registo manual retirado |
| `internal/modulos/pacotes_sms.go` | — | retirados os pacotes do Spuri; compra da academia reavalia os avisos |
| `internal/handlers/apoio/comunicacao.go` | `enviarSMS` (linha 98) | cota só da academia; saldo conferido no envio |
| `internal/handlers/apoio/credenciais_pendentes.go` | `AcompanharEntregaCredenciais` (linha 69) | credenciais não entregues ficam pendentes |
| `internal/handlers/apoio/conta_pessoa_plano.go` | `envio de credenciais` (linha 489) | idem (encarregado) |
| `internal/handlers/estudantes/estudante_handlers.go` | `cadastro` (linha 580) | idem (estudante) |
| `internal/handlers/autenticacao/credenciais_reenvio_handlers.go` | `reenvio` (linha 190) | idem |
| `internal/handlers/autenticacao/credenciais_reenvio_contas_handlers.go` | `reenvio` (linha 291) | idem |
| `internal/handlers/autenticacao/telefone_handlers.go` | `recuperação pública` (linha 289) | `503` igual para todos sem saldo |
| `internal/handlers/comunicacao/comunicacao_handlers.go` | `envio manual` (linha 190) | mensagem sem detalhes à academia; Ziett recusada como padrão |
| `internal/handlers/comunicacao/ziett_sms_test_handler.go` | `teste da Ziett` (linha 29) | desativado |
| `internal/projections/mensagem_comunicacao_projection.go` | — | sem `segmentos` |

### Parte 26 (SMS manual)
| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/notificacoes/campanha.go` (**novo**) | `EnfileirarCampanha` (linha 49) | cota, teto diário e fila, tudo ou nada |
| `internal/handlers/comunicacao/campanha_handlers.go` (**novo**) | `resolver` (linha 407) | destinatários, filtros, citação, prévia e envio |
| `cmd/server/main.go` | `rotas` (linha 759) | 2 rotas da Parte 26 e rotas retiradas do Spuri |
| `internal/permissoes/rotas.go` | `ComunicacaoEnviar` (linha 254) | permissão das rotas novas |
| `internal/modulos/rotas.go` | `rotasComunicacao` (linha 292) | módulo das rotas novas |

### Cruzamentos com a Tarefa 166
| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/notificacoes/compras.go` | `descreverDiferenca` (linha 180) | e-mail de compra (Tarefa 166) diz o intervalo e as renovações |
| `cmd/server/parte25_compras_test.go` | `segundo facto de sucesso` (linha 131) | o teste criava outro agregado com o mesmo `merchant_transaction_id` e quebrava o rebuild |

**Testes:** `internal/modulos/cobertura_data_integration_test.go`, `internal/modulos/cobertura_integration_test.go`, `internal/services/comunicacao_gosms_saldo_test.go`, `internal/notificacoes/compras_test.go`, `cmd/server/saldo_sms_integration_test.go`, `cmd/server/campanha_sms_integration_test.go`, `cmd/server/pacotes_sms_notificacoes_test.go`, `cmd/server/notificacoes_integration_test.go`, `cmd/server/credenciais_temporarias_integration_test.go`.
**Documentos:** `CLAUDE.md`, `Documentação da API.md` (16.0.0), `Dockerfile` (`LABEL version`), Planos 1 e 2.

## Validação realizada

- `gofmt -l` vazio; `go build ./...` e `go vet ./...` limpos (Go 1.24.13).
- `RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 go test -p 1 -count=1 ./...` em PostgreSQL 16, banco novo: 35 pacotes `ok`, 0 falhas. Provedor de SMS e de saldo simulados; nenhum SMS real.
- Módulos `golang.org/x/*` e `yaml.v3` obtidos do GitHub por um `-modfile` temporário (o ambiente não alcança o proxy de módulos); `go.mod` não mudou.

## Ordem de deploy

1. Backend (migrations 170 e 171). 2. Frontend (Tarefa 72). Antes: confirmar que há remetente GoSMS ativo, porque sem leitura de saldo nenhum SMS sai.

## Fora de escopo

Parte 27 (SMS agendado e automático) e Parte 54 (só no plano). Consulta real à conta GoSMS não foi feita (sem acesso).

## Resultado

Partes 41 (correções), 23 (correções), 26 e 28 marcadas como implementadas.

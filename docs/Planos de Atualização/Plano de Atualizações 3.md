# Plano de Atualizações 3

Atualizado em 2026-12-31. Este plano, o `Plano de Atualizações 1.md` e o `Plano de Atualizações 2.md` são **planos irmãos**: nenhum deles é o principal, e cada um tem a sua numeração.

**Base verificada:** `rastreio-backend` `main` @ `3c3910e` (Tarefa 167) e `rastreio-frontend` `main` @ `904dad1` (Tarefa 72), com as alterações das Tarefas 168 e 73 aplicadas por cima. **Executado:** leitura do código. **Não executado:** nada da Parte 1, nenhuma cobrança real e nenhuma chamada aos provedores.

---

## O que mudou nesta versão

1. **2026-12-31:** criação do plano, com a Parte 1 (homologação de pagamentos em produção).

## Como acompanhar o andamento

Como nos Planos 1 e 2: cada Parte tem **Estado** (`Pendente` · `Parcial` · `Implementado ✅`), as entregas são marcadas `[x]` com a tarefa, e cada entrega acrescenta uma linha ao **Registro de andamento**.

## Visão geral

| Fase | Parte | O que é | Depende de | Estado | Tarefa |
|---|---|---|---|---|---|
| **1 — Finanças em produção** | 1 | Homologação de pagamentos em produção | Plano 2, Parte 37 (Intelize) e Parte 49 (secretário administrador, que remove o login da instituição) | Pendente | |

**Ordem de execução:** Plano 2, Parte 37 → Plano 2, Parte 49 → Parte 1 deste plano.

## Termos usados

- **Homologação:** o teste final de um provedor, com dinheiro real, em produção.
- **Contexto:** quem recebe o dinheiro, uma instituição ou o Spuri.
- **Combinação:** contexto + provedor + método de pagamento.
- **Cobrança de homologação:** uma cobrança normal, marcada como homologação.

## Regras que valem para todas as partes

Valem as **regras 1 a 20 do Plano 1** e as **21 a 27 do Plano 2**, em especial: o back-end decide; segredo nunca é exibido; todo recurso declara o módulo que o protege; nos textos visíveis escreve-se "instituição".

---

# Fase 1 — Finanças em produção

## Parte 1 — Homologação de pagamentos em produção

**Estado:** Pendente · **Depende de:** Plano 2, **Parte 37** (Intelize) e **Parte 49** (secretário administrador, que remove o login da instituição).

**Objetivo:** cada instituição (e o Spuri) testa o pagamento e a cobrança com **dinheiro real, em produção**, como homologação final do provedor.

### Já existe (conferido no código, back-end `3c3910e`)

| O quê | Onde | O que serve à homologação |
|---|---|---|
| Interface única de provedor (criar, QR, consultar, resolver método, webhooks, cancelar, validar pedido) | `internal/finance/provedor.go` | Todos os provedores passam pelo mesmo caminho |
| Criação da cobrança, com reserva do identificador e da dívida | `internal/finance/servico.go` (`CreateCharge`, `CreateGPOQRCode`), `divida_reserva.go` (`ChargeRequest.ChavesReserva`) | A reserva é uma restrição única no banco: serve para haver **um só teste aberto** |
| `CreateCharge` usa **sempre o provedor ativo** (`loadCredentialAtiva`) | `internal/finance/credenciais.go` | **Falta** um caminho que aceite o provedor pedido; já existe `loadCredentialDoProvedor` |
| Factos no ledger (`CobrancaSolicitada`, `CobrancaCriada`, `CobrancaFalhou`, `WebhookProvedorRecebido`) e projeção `financeiro_cobrancas` | `internal/finance`, `internal/projections/financeiro_projection.go` | A linha do tempo sai daqui |
| Webhook autenticado por credencial, com idempotência e consulta de confirmação | `internal/finance/servico.go` (`AcceptWebhook`) | Distingue a confirmação por webhook da confirmação por consulta |
| Consulta e reconciliação automática | `internal/finance/servico.go` (`ConsultCharge`), `reconciliacao_job.go` | Usadas sem alteração |
| Fotografia das credenciais antigas quando há cobranças pendentes | `internal/finance/credenciais_snapshot.go` | Um teste aberto continua consultável depois de as credenciais mudarem |
| Efeitos do pagamento confirmado (módulo, serviço extra, recibo) | `internal/handlers/efeitos_pagamento.go` | **A homologação não pode passar por eles** |
| Avisos de pagamento a quem paga e de compra aos administradores | `internal/notificacoes/factos.go` (`cobranca`), `compras.go` | **A homologação não pode avisar** |
| Lista de cobranças: sem estudante nem inscrição, a origem é `avulsa` | `internal/finance/servico.go` | **Sem exclusão, a homologação apareceria na lista** |
| Permissão `financeiro.gerir` e contexto Spuri só para `fpp` | `internal/permissoes/rotas.go`, `internal/handlers/financeiro_handlers.go` | Quem pode fazer a homologação |
| Cartão por provedor e subtela; consulta das credenciais de uma instituição | front-end: `ProvedorPagamentoPainel.tsx`, `CredenciaisDasInstituicoes.tsx` (Tarefa 73) | Onde a página nova e o estado entram |

### Valores mínimos

| Provedor e método | Valor do teste | Situação |
|---|---|---|
| PayPay, Referência | **1000,01 Kz** | Confirmado: o código recusa 1000 Kz ou menos (`paypayValorMinimoREF`) e a documentação do PayPay diz "acima de 1000 Kz" |
| PayPay, Express | 1 Kz | **A confirmar** com o PayPay: a documentação não indica mínimo e o código não valida nenhum |
| AppyPay, Express e Referência | 1 Kz | **A confirmar** em produção: a documentação só exige valor acima de zero (erro 718). O mínimo "acima de 49 Kz" (erro 759) é da Unitel Money, que o sistema não usa |
| AppyPay, QR Code | 1 Kz | **A confirmar** em produção: a documentação pede `minAmount` de 1 ou mais |
| Intelize (todos) | — | **A confirmar** na Parte 37 do Plano 2: não há documentação da API |

**Atenção ao custo (a confirmar):** o texto de adesão da AppyPay indica comissão mínima de 50 Kz por cobrança. Um teste de 1 Kz pode custar mais do que o valor cobrado a quem não usa um dos bancos parceiros.

### Regras

**O que é uma homologação**
1. Há **uma** homologação por **contexto** (instituição ou Spuri) + **provedor** + **método**. Vale para todas as cobranças; não há um teste por tipo de cobrança.
2. Usa **obrigatoriamente o mesmo mecanismo** da cobrança convencional: credenciais, criação da cobrança, ledger, webhook, consulta e reconciliação. A cobrança é **marcada como homologação** desde o primeiro facto do ledger. Não há caminho paralelo nem simulação.
3. Pode testar um provedor **configurado mas ainda não ativo**, sem o ativar.
4. O **valor é definido pelo servidor** (tabela acima); o pedido não o envia e a API recusa qualquer valor vindo do cliente. É **1 Kz** onde for possível; onde não for, o mínimo aceite pelo provedor e método. Um método sem mínimo conhecido usa 1 Kz e, se o provedor recusar, o teste fica **Falhou** com o motivo do provedor.
5. Só há **um teste aberto** por combinação. Gerar outro exige que o anterior esteja pago, falhado, expirado ou cancelado.

**Quem**
6. Na instituição, **fazem** a homologação os secretários com a permissão `financeiro.gerir` (inclui o secretário administrador). No Spuri, os administradores `fpp`. O administrador **não** homologa em nome de uma instituição: só vê o estado.
7. **Não há restrição sobre quem paga.**

**O que ela não faz**
8. Não gera factura nem recibo (nem a emissão automática, nem a manual).
9. Não dispara avisos de compra nem avisos a quem paga.
10. Não entra em totais financeiros, nem na lista normal de cobranças, nem na do estudante, nem na escolha de cobranças a facturar.
11. Não altera mensalidades, serviços nem módulos.
12. Não se marca como paga fora da plataforma.
13. Não conta como cobrança pendente para avisos nem para substituição na troca de provedor ou remoção de credenciais (mas continua consultável, pela fotografia das credenciais).
14. **Não bloqueia a ativação** do provedor, nem com o teste por fazer ou falhado.

**Estados**

| Estado | Quando |
|---|---|
| Não testado | Nunca houve teste, ou as credenciais mudaram depois do último |
| Aguarda pagamento | A cobrança foi emitida e ainda não há confirmação |
| Parcial | Pago, confirmado **só por consulta** (ou pela resposta síncrona) num provedor e método **com** webhook |
| Homologado | Pago e **confirmado por webhook**. Num provedor ou método **sem** webhook, a confirmação por consulta basta |
| Falhou | O provedor recusou, a cobrança expirou, foi cancelada ou o valor pago é diferente do cobrado |

15. De **Parcial** passa-se a **Homologado** quando o webhook da mesma cobrança chega depois, sem novo pagamento. A ordem de chegada (webhook ou consulta primeiro) não muda o resultado.
16. **Mudar as credenciais** volta a **Não testado**. O teste guarda a versão das credenciais com que foi feito; um pagamento ou webhook de uma versão antiga nunca homologa a nova. Rodar o segredo do webhook conta como mudar as credenciais *(sugestão)*.
17. O estado é calculado pelo servidor a partir do ledger; a interface só o mostra.

**Telas**
18. **Página própria, subpágina de cada provedor**, com **um cartão por método**: botão de gerar, instruções de pagamento (entidade e referência, telefone do Express ou QR), **linha do tempo** (criada, enviada ao provedor, webhook recebido, consulta, resultado) e **histórico** dos testes anteriores. Nenhum segredo aparece.
19. A página abre logo e mostra esqueleto enquanto carrega; usa os componentes únicos do projeto; entra no manifesto de páginas com a permissão `financeiro.gerir` e o módulo Finanças.
20. Em "Credenciais das Instituições", o administrador **vê o estado** da homologação de cada provedor e método, sem a poder gerar.

### Entregas

**Back-end**
- [ ] Modelo da homologação (eventos no ledger e projeção), com contexto, provedor, método, versão das credenciais e estado; migration que preserva os dados.
- [ ] Criação da cobrança pelo provedor pedido (ativo ou não), marcada como homologação, com valor do servidor e um só teste aberto.
- [ ] Exclusões das regras 8 a 13 em cada leitor de `financeiro_cobrancas` (finanças, facturação, avisos, troca de provedor e projeções).
- [ ] Rotas (gerar, estado, histórico, linha do tempo), com permissão, módulo, classificação de cache e `Documentação da API.md`.
- [ ] Mínimos da AppyPay, do Express do PayPay e da Intelize **confirmados** e registados na tabela acima.

**Front-end**
- [ ] Subpágina de homologação por provedor, com um cartão por método (gerar, instruções, linha do tempo, histórico).
- [ ] Estado da homologação na subtela do provedor e na consulta das credenciais de uma instituição.

**Testes**
- [ ] Um teste **pago não gera factura nem recibo**, não dispara avisos e **não altera dívidas**, mensalidades, serviços nem módulos.
- [ ] Não aparece na lista de cobranças, na do estudante, na facturação nem nos pendentes da troca de provedor.
- [ ] **Mudar as credenciais anula** a homologação (volta a "Não testado"); um webhook atrasado da versão antiga não a recupera.
- [ ] Webhook → Homologado; só consulta → Parcial; webhook depois da consulta → Homologado; método sem webhook → Homologado por consulta.
- [ ] Segundo teste aberto na mesma combinação é recusado; valor enviado pelo cliente é recusado; provedor inativo pode ser testado.
- [ ] Permissões: secretário sem `financeiro.gerir` e administrador não `fpp` recebem 403; o administrador não gera em nome de uma instituição.

---

## Anexos

Nenhum.

## Interpretações adotadas e pontos a confirmar

| # | Ponto | Padrão adotado |
|---|---|---|
| 1 | Rodar o segredo do webhook anula a homologação? | Sim *(sugestão)*: a confirmação por webhook foi provada com o segredo antigo |
| 2 | Mínimos de AppyPay, PayPay Express e Intelize | 1 Kz até haver confirmação |
| 3 | Quem suporta a comissão mínima de um teste | Quem recebe (instituição ou Spuri), como em qualquer cobrança |
| 4 | Devolução do valor pago no teste | Fora do sistema; o dinheiro vai para a conta de quem recebe |

## O que ainda preciso receber

- Do PayPay: o mínimo do Express.
- Da AppyPay: o mínimo real por método em produção e a comissão aplicada a um valor de 1 Kz.
- Da Intelize: a documentação da API (Parte 37 do Plano 2).

## Fora do escopo

Devoluções automáticas, ambiente de testes dos provedores e bloqueio de ativação por falta de homologação.

## Registro de andamento

| Data | O que foi feito | Tarefa | API | Migration |
|---|---|---|---|---|
| 2026-12-31 | Criação do plano (só plano) | 168 | — | — |

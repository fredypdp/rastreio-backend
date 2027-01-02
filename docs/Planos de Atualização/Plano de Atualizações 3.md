# Plano de Atualizações 3

Atualizado em 2027-01-02. Este plano, o `Plano de Atualizações 1.md` e o `Plano de Atualizações 2.md` são **planos irmãos**: nenhum deles é o principal, e cada um tem a sua numeração.

**Base verificada:** `rastreio-backend` `main` @ `3c3910e` (Tarefa 167) e `rastreio-frontend` `main` @ `904dad1` (Tarefa 72), com as alterações das Tarefas 168 e 73 aplicadas por cima. **Executado:** leitura do código. **Não executado:** nada da Parte 1, nenhuma cobrança real e nenhuma chamada aos provedores.

**Base das Partes 2 e 3 (2027-01-02):** `rastreio-backend` `main` @ `612ad29` (Tarefa 169) e `rastreio-frontend` `main` @ `91532d0` (Tarefa 74), por leitura do código. Nenhuma chamada ao Ulemo.

**Atenção, documentação do Ulemo:** as decisões da Parte 2 foram tomadas com base na documentação de **30/12/2026**, mas o ficheiro que está no repositório (`docs/Integrações/Ulemo IBA API - Documentação.md`) diz **"Ult. actualização: 12/06/2026"** e não confirma parte delas (lista em "Pontos a confirmar", ponto 5). As decisões **prevalecem**; a versão nova tem de ser guardada no repositório antes de implementar a Parte 2.

---

## O que mudou nesta versão

1. **2026-12-31:** criação do plano, com a Parte 1 (homologação de pagamentos em produção).
2. **2027-01-02 (só plano):** entram a **Parte 2** (conformidade com a documentação do Ulemo de 30/12/2026, **urgente**) e a **Parte 3** (vencimento das cobranças), com as pendências que ficaram por decidir.

## Como acompanhar o andamento

Como nos Planos 1 e 2: cada Parte tem **Estado** (`Pendente` · `Parcial` · `Implementado ✅`), as entregas são marcadas `[x]` com a tarefa, e cada entrega acrescenta uma linha ao **Registro de andamento**.

## Visão geral

| Fase | Parte | O que é | Depende de | Estado | Tarefa |
|---|---|---|---|---|---|
| **1 — Finanças em produção** | 1 | Homologação de pagamentos em produção | Plano 2, Parte 37 (Intelize) e Parte 49 (secretário administrador, que remove o login da instituição) | Pendente | |
| **2 — Facturação com o Ulemo** | 2 | Conformidade com a documentação do Ulemo de 30/12/2026 *(urgente)* | Plano 1, Parte 12 (feita); por entrega: Plano 2, Partes 19, 20 e 21 | Pendente | |
| **3 — Cobranças** | 3 | Vencimento das cobranças | Plano 1, Partes 7, 8 e 10 (feitas) | Pendente | |

**Ordem de execução** (os números não são a ordem; são três trilhas independentes):

1. **Facturação (urgente, antes de qualquer emissão real):** **Parte 2** deste plano, junto do Plano 2, **Parte 19** (sai a FT e o RC) → Plano 2, **Parte 20** (NIF confirmado) → Plano 2, **Parte 21** (catálogo e IVA).
2. **Cobranças e multas:** **Parte 3** deste plano → Plano 2, **Parte 22** (multas), que também espera as Partes 16 e 21 de lá.
3. **Finanças em produção:** Plano 2, Parte 37 → Plano 2, Parte 49 → **Parte 1** deste plano.

## Termos usados

- **Homologação:** o teste final de um provedor, com dinheiro real, em produção.
- **Contexto:** quem recebe o dinheiro, uma instituição ou o Spuri.
- **Combinação:** contexto + provedor + método de pagamento.
- **Cobrança de homologação:** uma cobrança normal, marcada como homologação.
- **Distribuidor IBA:** quem integra o Ulemo para vários comerciantes e paga as licenças deles de uma carteira própria. É a Spuri.
- **Comerciante:** a conta Ulemo de quem emite (cada instituição e a própria Spuri).
- **FR:** Factura/Recibo, o único comprovativo de um pagamento (Plano 2, Parte 19).
- **Vencimento:** o último dia em que a cobrança se paga sem atraso, no fuso de Luanda.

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

# Fase 2 — Facturação com o Ulemo

## Parte 2 — Conformidade com a documentação do Ulemo de 30/12/2026   *(urgente; criada em 2027-01-02)*

**Estado:** Pendente · **Depende de:** Plano 1, **Parte 12** (feita). Por entrega: os comerciantes pedem o NIF confirmado (Plano 2, **Parte 20**); os códigos de artigo saem do catálogo (Plano 2, **Parte 21**); a remoção de FT e RC é o Plano 2, **Parte 19**. · **Executar antes de qualquer emissão real.**

**Objetivo:** o que o Spuri envia ao Ulemo passa a ser aceite por ele, e a Spuri gere as contas e licenças das instituições como Distribuidora.

### Já existe (conferido no código, back-end `612ad29`)

| O quê | Onde | O que muda |
|---|---|---|
| Cada emissor informa **duas** chaves (distribuidor e comerciante), cifradas por linha | `internal/facturacao/tipos.go` (`CredenciaisInput`), `servico.go` (`SalvarCredenciais`), migration 156 (`chave_distribuidor_cif`), front `FacturacaoPainel.tsx` | A chave de distribuidor sai do banco e das telas |
| Não há criação de comerciante, renovação de licença nem chaves da AGT | `internal/facturacao/ulemo.go` (só emitir, listar e baixar PDF) | Novo |
| NC sem `tipoDescontoGlobal` | `pedido.go` (`MontarPedido`) | Passa a levar sempre |
| `codigoArtigo`: `MODULO-SPURI` (12) e `SERVICO-EXTRA` (13) | `cobranca.go` (`descreverCobranca`) | Excedem 9 |
| NC com um artigo artificial `CREDITO` e várias notas parciais até ao valor original | `documentos.go` (`EmitirNotaCredito`) | Mesmo código do original, uma vez por artigo |
| Limites: artigo 150, cliente 120, observação 60 | `tipos.go`, `pedido.go` | Novos limites |
| Cálculo em `float64` com `math.Round`; unitário = valor ÷ (1 + taxa) | `pedido.go` (`arred`, `artigoJSON`) | Decimal, com a regra do cêntimo |
| 21 motivos de isenção | `pedido.go` (`motivosIsencao`) | 22, com o M22 |
| Erros: só os **nomes de código** são reconhecidos; `field` como `ASSINATURA`, `licenca` ou `chaveAssinatura` cai em recusa **definitiva** | `ulemo.go` (`classificarResposta`) | Classificar pelo `field` |
| Ensino isento com `M11` por omissão: **com chaves de produção guardadas, a FR de ensino sai sozinha** | `pedido.go` (`FiscalPadrao`), `documentos.go` (`RegistrarPagamento`) | Travar até à pendência 1 |
| NIF da instituição: **exatamente 10 dígitos** | `internal/utils/validators_nif.go` | O Ulemo documenta 9 ou 14 para comerciante (pendência 6) |
| A instituição não tem logótipo | — | Novo campo, com ficheiro |
| Referência interna com 22 caracteres (`SP-FR-…`) | `documentos.go` (`refInterna`) | Já cabe em 25 |

### Regras

**Distribuidor e comerciantes**
1. A Spuri é **Distribuidora IBA**. A chave de distribuidor é **única**, fica **só no servidor** (variável de ambiente) e as instituições **deixam de a informar**.
2. Cada instituição é um **comerciante** da conta da Spuri. A Spuri mantém a **sua própria chave de comerciante** para as FR dos módulos.
3. Quando a instituição **paga o módulo Facturação**, o sistema **cria o comerciante** (`/comerciante/add`) ou **renova a licença** (`/comerciante/renovar-licenca`), com **o mesmo pacote** do plano pago. O valor sai da **carteira da Spuri no Ulemo**, carregada manualmente com antecedência.
4. A **atribuição manual** do módulo Facturação também cria ou renova a licença e **gasta saldo**. A **demonstração gratuita** não envolve facturação.
5. A gestão de comerciantes no Ulemo é **sempre real**, mesmo fora de produção: **testes e ambientes de desenvolvimento usam o simulador** para criar e renovar.
6. Pede-se à instituição o que o Ulemo exige (incluindo **logótipo** e **NIF**) e as **chaves de facturação electrónica da AGT** (`/comerciante/configurar-chaves-fe`). Guardam-se o **id** do comerciante, a **SEDE** e as chaves **cifradas**.
7. Sem saldo ou com falha, o estado fica **pendente**, o `fpp` é avisado e a operação pode ser repetida. **Antes de repetir**, confirma-se que o comerciante não foi já criado (procura pelo **NIF** em `/comerciante/list-comerciantes`) ou a licença já renovada. Uma falha do Ulemo nunca desfaz o pagamento do módulo.
8. Os **preços da Spuri não mudam**. O custo nas instituições pequenas é coberto pelo fluxo de caixa.
9. Chave do comerciante: `ulemoiba_test_` em Development e `ulemoiba_live_` em Production. O servidor recusa o prefixo do outro ambiente.

**Pedidos**

10. FR e NC levam **sempre** `tipoDescontoGlobal`, com desconto **0**.
11. `codigoArtigo`: **máximo 9 caracteres**, **único por comerciante**.
12. Limites: nome do artigo e do cliente **50**; categoria **50**; e-mail **50**; `referenciaInterna` **25**; `obs` **80**. Pessoas identificadas pelo **primeiro e último nome**.
13. `totalFinal` **coincide ao cêntimo** com o que o Ulemo calcula: por linha, o líquido arredonda **para baixo** e o imposto **sempre para cima**. Usa-se **cálculo decimal**, nunca `float64`.
14. NC: **mesmo `codigoArtigo`** do original; **cada artigo só pode ser creditado uma vez por factura**. As notas parciais repetidas deixam de ser aceites.
15. **22 motivos de isenção** (entra o **M22**). Retenção aceite: **0, 6,5 ou 15**.
16. Erros classificados pelo campo **`field`** (`ASSINATURA`, `licenca`, `API-Key`, `chaveAssinatura`, `CHAVES_FACTURAÇÃO_ELECTRÓNICA`, `COMERCIANTE_SUSPENSO`): problema de licença ou de chaves **nunca** vira falha definitiva do documento. Na gestão, **HTTP 200 pode trazer `success=false`**.
17. Estado fiscal: **`SUBMETIDO`**, **`PENDENTE`** ou **`NA`**.
18. O simulador (`ulemosim`) passa a **recusar o mesmo que o Ulemo** recusa (regras 10 a 17).
19. Enquanto o motivo de isenção do ensino não estiver confirmado (pendência 1), **não se emitem documentos reais de ensino**: ficam pendentes.

### Entregas

**Back-end**
- [ ] Documentação de 30/12/2026 guardada no repositório e conferida com as regras 6 e 9 a 17
- [ ] Trava de emissão real para itens de ensino até à pendência 1 (regra 19)
- [ ] Chave de distribuidor em variável de ambiente; sai das rotas, do banco (migration) e das telas
- [ ] Cliente do Ulemo: criar, listar, consultar, renovar e configurar chaves, lendo `success`
- [ ] Comerciante por instituição (id, SEDE, chaves cifradas, logótipo, dados exigidos), com auditoria
- [ ] Criação ou renovação no pagamento e na atribuição manual do módulo, uma só vez por período, com estado pendente, aviso ao `fpp` e repetição segura
- [ ] Pedidos conforme as regras 10 a 15 e 17, com cálculo decimal
- [ ] Classificação de erros pelo `field` (regra 16)
- [ ] `ulemosim` com as rotas de gestão, saldo e as recusas da regra 18
- [ ] `Documentação da API.md` (MAJOR: sai `chave_distribuidor`), `CLAUDE.md` (5.11) e Plano 1 (Parte 12)

**Front-end**
- [ ] `/facturacao` deixa de pedir a chave de distribuidor; recolhe os dados do comerciante, o logótipo e as chaves da AGT; mostra o estado (pendente, ativo) sem detalhe interno
- [ ] Painel do `fpp`: comerciantes pendentes, com repetir

**Testes**
- [ ] Sem saldo → pendente e aviso; repetição não cria segundo comerciante nem renova duas vezes
- [ ] Fora de produção nenhuma chamada de gestão chega ao Ulemo real
- [ ] Cêntimo: 30 000,00 com IVA de 14 % e os casos-limite das três taxas
- [ ] Recusas: código com 10 caracteres, textos acima do limite, NC sem `tipoDescontoGlobal`, artigo creditado duas vezes, M inválido, retenção inválida
- [ ] Licença ou chaves em falta não viram `falhou`
- [ ] Pagamento nunca falha por causa do Ulemo

---

# Fase 3 — Cobranças

## Parte 3 — Vencimento das cobranças   *(criada em 2027-01-02)*

**Estado:** Pendente · **Depende de:** Plano 1, Partes 7, 8 e 10 (feitas) · **Vem antes da Parte 22 do Plano 2** (multas) · **Módulo:** Finanças.

### Já existe (conferido no código, back-end `612ad29`)

- **Nenhuma cobrança tem vencimento.** `vencimento` só aparece na FT da Facturação (`dataVencimento`, escolhida à mão; sai com o Plano 2, Parte 19). O `CLAUDE.md` (5.6) regista "não existe data de vencimento nem lembrete": **deixa de valer com esta Parte**.
- A mensalidade tem histórico de preço; os **serviços** só guardam o preço atual (`internal/cadastros/servicos_repo.go`).

### Regras

1. **Toda cobrança tem vencimento**, sem opção de desativar.
2. Cobrança **por período** (mensalidade, serviço mensal): por padrão, o **último dia do período**. A instituição pode dar **mais** prazo, **nunca menos**.
3. **Preço único, taxa de inscrição e planos dos módulos da Spuri:** o **dia da emissão**.
4. **Todos os dias contam**, incluindo sábados, domingos e feriados.
5. Ao mudar o prazo, **quem o define** (instituição ou Spuri) escolhe o **alcance**: (a) só cobranças **ainda não vencidas** (padrão); (b) também as **vencidas e por pagar**, **apenas quando o prazo é alargado**. As multas que deixem de se aplicar são **retiradas**.
6. **Encurtar** o prazo **nunca afecta cobranças vencidas**, e **nenhuma cobrança pode ficar em atraso no momento da mudança**.
7. **Multas pagas nunca mudam.**
8. A escolha do alcance fica na **auditoria** (quem, quando, prazo anterior e novo).

### Entregas

- [ ] Vencimento calculado no servidor e gravado na cobrança (e nas pendências sem cobrança); cobranças existentes recebem o vencimento por migration, sem ficarem em atraso no momento da mudança
- [ ] Configuração do prazo pela instituição (por período) com o alcance, e auditoria
- [ ] Vencimento visível ao pagador e à instituição (lista, detalhe e referência)
- [ ] Testes: fim de mês, 28/29 de fevereiro, fim de semana, alargar com e sem vencidas, encurtar, virada do dia no fuso de Luanda
- [ ] `Documentação da API.md` e `CLAUDE.md` (5.6)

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
| 5 | Vencimento de uma dívida **sem cobrança emitida** (mensalidade em aberto) | A dívida tem vencimento próprio, calculado pelo período; a cobrança herda-o *(a confirmar)* |
| 6 | Emissão fora de produção para instituições | Como a criação de comerciantes é simulada (Parte 2, regra 5), a chave de teste delas não existe no Ulemo real: a emissão delas fora de produção também usa o simulador *(a confirmar)* |
| 7 | Um pagamento de renovação quando o anterior ainda não terminou | Renova no momento do pagamento; falta saber se o Ulemo soma os dias ao que resta (ponto 5h abaixo) |

### Pontos a confirmar (registados em 2027-01-02, **não decididos**)

1. **Isenção do ensino.** O código usa **M11**, que na documentação é o art. 12.º, alínea b), e não é o do ensino. O código correto parece ser **M21** (art. 12.º, n.º 1, al. l), que **não está na lista do Ulemo** (salta de M20 para M30). Perguntar ao Ulemo e confirmar com o contabilista. **Até lá, não emitir documentos reais de ensino.**
2. **Consumidor final.** O Ulemo reutiliza clientes pelo NIF: **testar** que nenhum nome de um pagador aparece no documento de outro (todos saem com `999999999`).
3. **Consulta automática de NIF/BI** (mecanismo futuro): abrir `https://portaldocontribuinte.minfin.gov.ao/consultar-nif-do-contribuinte`, preencher o campo, aguardar e ler o resultado. Consultar **só no registo ou na alteração** e guardar o resultado; se o portal falhar, marcar **"não verificado"** sem bloquear pagamentos; guardar **só o necessário**. Testar se há **captcha** e perguntar à **AGT** se existe **API oficial**.
4. Como saber se uma **FR foi anulada pela AGT por NIF inválido**.
5. O que o ficheiro do Ulemo no repositório (12/06/2026) **não confirma** ou contradiz, a conferir na versão de 30/12/2026:
   - a. M22 (a lista tem 21 códigos, sem ele);
   - b. retenção de 15 % (só lista 0 e 6,5);
   - c. `obs` com 80 (diz 60);
   - d. `codigoArtigo` com máximo 9 e os limites 50/50/50/50/25 (não traz nenhum);
   - e. estado fiscal `PENDENTE` (só mostra `SUBMETIDO` e `NA`);
   - f. regra de arredondamento e "cada artigo creditado uma vez" (não constam);
   - g. logótipo (aparece como **opcional** em `/comerciante/add`);
   - h. duração de cada pacote de licença e o que acontece ao renovar antes do fim;
   - i. nota de crédito só em `Production` (a secção 7.29 diz isso), o que impede testá-la no Ulemo em Development.
6. **Formato do NIF.** O Spuri exige **10 dígitos**; o Ulemo documenta **9 ou 14** para comerciante (o próprio exemplo dele tem 10). Confirmar antes de criar comerciantes.
7. Como fazer **nota de crédito parcial de uma linha única**.
8. Se o Ulemo **consulta ou bloqueia `referenciaInterna` repetida**.
9. **Regra do cêntimo** e **classificação de IVA de cada cobrança** (contabilista).

## O que ainda preciso receber

- Do PayPay: o mínimo do Express.
- Da AppyPay: o mínimo real por método em produção e a comissão aplicada a um valor de 1 Kz.
- Da Intelize: a documentação da API (Parte 37 do Plano 2).
- Do dono do produto: a **documentação do Ulemo de 30/12/2026** guardada no repositório (Parte 2).
- Do Ulemo e do contabilista: os "Pontos a confirmar" acima.

## Fora do escopo

Devoluções automáticas, ambiente de testes dos provedores e bloqueio de ativação por falta de homologação.

Das Partes 2 e 3: mudar os preços da Spuri; carregar a carteira do Ulemo pelo sistema; estabelecimentos além da SEDE e utilizadores do Ulemo; a consulta automática de NIF (pendência 3); FT e RC (Plano 2, Parte 19); bloqueios académicos por dívida.

## Registro de andamento

| Data | O que foi feito | Tarefa | API | Migration |
|---|---|---|---|---|
| 2026-12-31 | Criação do plano (só plano) | 168 | — | — |
| 2027-01-02 | Partes 2 (conformidade Ulemo, urgente) e 3 (vencimento) e pendências (só plano). Base: `612ad29` (back) e `91532d0` (front) | — | — | — |

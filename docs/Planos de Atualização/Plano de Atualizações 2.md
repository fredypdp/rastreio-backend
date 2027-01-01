# Plano de Atualizações 2

Atualizado em 2026-12-31. Este plano, o `Plano de Atualizações 1.md` e o `Plano de Atualizações 3.md` são **planos irmãos**: nenhum deles é o principal, e cada um tem a sua numeração. O **Plano 1** reúne as fundações, a Facturação, a Comunicação, as notificações e a documentação de trabalho. **Este plano** reúne a **preparação da primeira instituição real** (notas e avaliação final do superior), as **urgências e fundações do painel** (cache, termos, acesso por vínculo, navegação), as **contas e cadastros**, as **finanças e a facturação**, os **serviços e as notificações**, a **Gestão acadêmica** (que era a Fase 6 do Plano 1, antigas Partes 13 a 20) e o módulo **Comunidade** com o guia de **Ajuda**. As Partes do Plano 1 são sempre citadas como "Parte N do Plano 1"; as deste plano, como "Parte N" ou "Parte N deste plano".

Só análise e planejamento, com uma exceção: a **Parte 5** (grupos do 4º ano de cursos técnicos, antiga 16) já tem itens implementados (Tarefas 116, 117 e 134).

**Atualização de 2026-12-31 (Tarefa 168 no back-end, API 17.0.0, sem migration; Tarefa 73 no front-end):** as Partes **42** e **43** estão **implementadas ✅**; a **Parte 36** foi revista (passos da Intelize iguais aos do texto, "0,4%", requisitos em lista, página do administrador em duas secções). Corrigido o ciclo de pedidos ao perfil que deixava o secretário sem abrir nenhuma página, e as páginas do painel passam a abrir antes de carregar. Nasce o **Plano 3**, cuja Parte 1 (homologação de pagamentos em produção) depende das Partes 37 e 49 deste plano. Base: `main` depois das Tarefas 167 (back-end) e 72 (front-end).

**Atualização de 2026-12-29 (Tarefa 166 no back-end, API 15.1.0, sem migration; Tarefa 71 no front-end):** as Partes **50**, **36** e **25** estão **implementadas ✅**. Base: back-end `main` @ `8fbd599` e front-end `main` @ `7b4d18c`.

**Atualização de 2026-12-27 (Tarefa 163 no back-end, API 14.0.0, sem migration; Tarefa 68 no front-end):** as Partes **46**, **39**, **41** e **47** estão **implementadas ✅** e a **Parte 3** passa a **implementada ✅** (a base está criada; o mecanismo de cada instituição é tarefa própria). Na Gestão Acadêmica o excedente passa a cobrar só acima de 1.000. Base: back-end e front-end `main` clonados do GitHub em 2026-12-27.

**Atualização de 2026-12-26 (só plano):** entraram as **Partes 46 a 53**: nomes legíveis em «Minhas permissões» (Fase 0); Facturação cobrada por número de estudantes e mensagens de erro por pacote (Fase 2); link de ativação no lugar da senha por e-mail, academia sem conta própria com secretário administrador, verificação de contatos do secretário e do professor um só login com vários perfis e login por e-mail ou telefone (Fase 3). A Parte 41 passa a incluir a Facturação. Decidido no mesmo dia: a academia deixa de ter login, e a Facturação passa a 10 Kz por estudante por mês e mantém os prazos do Ulemo (mensal, trimestral, semestral e anual). Juntado ao que as Tarefas 162 e 67 publicaram. Base: back-end `main` @ `ca4f119` e front-end `main` @ `af80586`, por leitura do código; **nada foi executado**.

**Atualização de 2026-12-26 (Tarefas 162 e 67, API 13.0.0):** Partes **15** e **31** **implementadas ✅**; corrigidos na página de secretários o motivo interno exposto no reenvio, as confirmações em pop-up e o texto ilegível no tema escuro. Na Fase 3 faltam as Partes **44** e **45**.

**Atualização de 2026-12-24 (Tarefa 158 no back-end, API 10.0.0, migrations 164 e 165; Tarefa 63 no front-end):** as Partes **9** e **27** estão **implementadas ✅**; **15** e **31** estão **parciais**. Base: back-end `main` @ `95140bd` e front-end `main` @ `62e4c16`. Na Fase 3 faltam ainda as Partes **44** e **45**.

**Atualização de 2026-12-24 (só plano):** entraram as **Partes 39, 41, 42 e 43** (Fase 2: Gestão Acadêmica obrigatória, limite de estudantes só nela com pagamento unificado, DatePicker e seletor únicos), **44 e 45** (Fase 3: verificação do e-mail no cadastro e um guia por módulo) e **40** (Fase 4: contratação conjunta). A **Parte 11** perde a opção "só na memória da aba" e o cache passa a valer até ao fim da sessão de login. Base: back-end `main` @ `9546dfa` e front-end `main` @ `a48fb4a`.

**Atualização de 2026-12-23 (Tarefa 157 no back-end, API 9.0.0, migration 163; Tarefa 61 no front-end):** a **primeira instituição real passa a entrar em janeiro de 2027**. As Partes **35** e **32** estão **implementadas ✅** e a **Parte 3** está **parcial**: a estrutura fixa no código está feita e a configuração por academia foi removida (antes do mecanismo, com a sua concordância, porque não há nenhuma nota registada em produção); **falta o mecanismo da primeira instituição**, que depende da guia dela. Base: `main` @ `bcea630` (back-end) e `e2d4584` (front-end).

**Atualização de 2026-12-22 (só plano):** a **Parte 11** foi dividida em etapas (11-1 a 11-6), a começar pelo canal único de requisições no front-end. Entraram a **Fase 0 — Correções imediatas** (**Parte 33**: «Cancelar» que aprova solicitações, bloqueio e novos nomes da interrupção, desvinculação e revinculação; **Parte 34**: entidade e referência no pagamento por referência e documentação de finanças) e as **Partes 35** (limite de faltas sem teto e passo opcional no Guia), **36** (página de provedores e adesão à Intelize), **37** (integração com a Intelize) e **38** (regras de situação acadêmica por instituição). Base conferida: back-end `main` @ `12ebc53` e front-end `main` @ `52ade5b`, por leitura do código; **nada foi executado**.

**Base lida em 2026-12-15:** back-end `main` @ `f42a677` (Tarefa 149) e front-end `main` @ `165a8b9` (Tarefa 52), por clonagem dos repositórios `rastreio-backend` e `rastreio-frontend`. Tudo o que aparece como "já existe" nas Partes novas foi conferido nesse código; o que não foi conferido está dito.

**Sincronização de 2026-12-17:** back-end `main` @ `5f8a8e9` (Tarefa 150, API 7.4.0) e front-end `main` @ `87ac444` (Tarefa 53), por clonagem. Entraram as **Partes 27, 29 e 28** (criadas em 2026-12-14 pela Tarefa 150 como Partes 11, 12 e 13; **renumeradas** porque aqui as Partes 11 a 26 já estavam em uso) e o **Estado da Parte 17** passou a Parcial (botões de anular e cancelar desabilitados no front-end pela Tarefa 53). O que a Tarefa 150 e a 53 citam como "Parte 11", "Parte 12" e "Parte 13 do Plano 2" são as Partes **27, 28 e 29** deste arquivo. Não foram executados testes nesta sincronização; a leitura foi do plano, do commit e do documento da Tarefa 150.

**Atualização de 2026-12-19 (Tarefa 152 no back-end, API 7.6.0; Tarefa 55 no front-end):** implementada a **Parte 30** (demonstração gratuita só para quem não paga) e, do Plano 1, a **Parte 28 em parte** (reenvio de credenciais de secretário, professor e encarregado). A **Parte 15** ganha o botão **"Reenviar credenciais"** do encarregado (a rota já existe). Nasce a **Parte 31** (credenciais do secretário por e-mail também no cadastro).
**Sincronização de 2026-12-24 (GitHub):** back-end `main` @ `879b3ca` (Tarefas 155, 156 e 157; API 9.0.0; migration 163) e front-end `main` @ `9c3260f` (Tarefas 58 a 62). O commit `879b3ca` (assunto «docs(plano)») levou também toda a Tarefa 157, que estava aplicada na árvore local, e o plano que trouxe sobrescreveu as alterações que a 157 fizera ao plano; foram reunidas aqui a partir do zip original da 157 (fusão a três vias, sem conflito de conteúdo). Verificado sobre este `main`: sem marcadores de conflito nem números de tarefa repetidos; bateria completa do back-end (33 pacotes `ok`) e do front-end (162 testes); no navegador, contra o servidor real, os avisos da Tarefa 61 (administrador e superior), o passo opcional do limite de faltas no Guia e a ausência de 404/500 do administrador. **Não verificado no navegador:** o limite de faltas acima de 500 e o filtro «Só recalculadas» (ver o achado abaixo; o back-end está coberto por testes). **Achado, anterior à 157 e à 62:** `POST /admin/definir-ano-letivo-geral` devolve 409 `column "ano_letivo" does not exist`, porque `validarDefinicaoGlobalPermitida` (Tarefa 129) ainda lê `projection_academias.ano_letivo`, coluna que a migration `154_ano_letivo_academia_agregado_proprio.sql` apagou; num banco construído pelas migrations o administrador não consegue definir o ano letivo global, e sem ele as academias não definem o seu. **A decidir se entra como Parte nova.**
**Atualização de 2026-12-23 (Tarefa 62, só front-end):** correções da **Parte 14** depois do uso: **Gestão de Cobranças deixa de aparecer ao administrador** (a tela já o recusava) com auditoria de todas as páginas por tipo e um guarda genérico; o botão das etapas do provedor passa a **"← Passo anterior"** (recua no histórico, e o nome de uma etapa já feita faz o mesmo) e o "Voltar" do cartão a "Voltar para provedores"; a página do provedor perde o card da nota e o manual (as regras passam para o manual de `/financas/configuracoes`).
**Atualização de 2026-12-22 (Tarefa 156 no back-end, API 8.3.0, migration 162; Tarefa 60 no front-end):** a **Parte 33** está **implementada ✅** e a **Parte 34** está **parcial** (falta gerar e pagar uma referência no ambiente de teste da AppyPay e do PayPay), sobre `main` @ `5a6a130` (back-end) e `81c62f9` (front-end).

**Atualização de 2026-12-22 (Tarefa 155 no back-end, API 8.2.0; Tarefas 58 e 59 no front-end):** as Partes **14** e **29** estão **implementadas ✅**, sobre `main` @ `b5e6918` (back-end) e `584d003` (front-end). A **Parte 33** fica **parcial**: o «Cancelar» que aprovava está corrigido (Tarefa 59). Pendem só duas decisões suas na Parte 14 (aprovar o agrupamento da barra; confirmar quais processos do inventário viram etapas). Achados: **havia um erro em `/solicitacoes`** (Cancelar aprovava) e o levantamento de diálogos nativos estava curto (14 `confirm`, 4 `prompt`, 4 `alert`).

**Atualização de 2026-12-19:** a **Parte 2** está **implementada ✅** (back-end Tarefa 153, API 8.0.0; front-end Tarefa 56). Os repositórios foram reconferidos em `main` @ `677c10b` (back-end) e `25ddce0` (front-end) antes de começar.

**Atualização de 2026-12-18 (Tarefa 151 no back-end, API 7.5.0; Tarefa 54 no front-end):** entregues **em parte** as Partes **14** (manifesto único de páginas, barra e guard derivados dele, estados "ativo / em consulta / oculto" do módulo, componente de passo a passo) e **29** (pendências da Tarefa 53 que não dependem de navegador). **Criada a Parte 30** (urgente): a demonstração gratuita não pode estar habilitada quando a academia tem plano ou módulo pago em curso. O que não foi possível validar, e o que ficou para depois, está no Estado de cada Parte. Base: back-end `main` @ `8e8f8f2` e front-end `main` @ `87ac444`.

---

## Como usar este plano

- Valem as **regras 1 a 20 do Plano 1** ("Regras que valem para todas as partes"), em especial: o back-end decide (regra 1), todo recurso declara o módulo que o protege (regra 11), o preço por número de estudantes conta só estudantes ativos vinculados à academia (regra 15) e a persistência segue a regra 17 (os eventos da Comunidade ficam em CRUD, não em event sourcing).
- **Regras novas deste plano**, que valem também para o Plano 1 e entram no `CLAUDE.md` de cada repositório na primeira entrega que as tocar:
  - **Regra 21 — Acesso por período de vínculo** (Parte 13, implementada ✅ na Tarefa 154; no `CLAUDE.md` do back-end).
  - **Regra 22 — Todo fato registra a academia e as partes envolvidas** (Parte 13, implementada ✅ na Tarefa 154; no `CLAUDE.md` do back-end).
  - **Regra 23 — A primeira instituição real (ensino superior) entra em janeiro de 2027: nenhuma mudança de estrutura perde dado.** Migrations **preservam e migram** os dados existentes. Antes de a primeira instituição começar só há dados de demonstração e teste, e essa é a janela mais barata para mudar estrutura (por isso as Partes 2 e 3 vão primeiro). "Sem academias, sem migração e sem legado", que várias Partes diziam, **deixou de valer para dados**; continua valendo para **código morto** (não se mantém rota nem campo que ninguém usa mais, depois de migrar).
  - **Regra 24 — Toda rota de escrita declara as chaves de cache que invalida** (Parte 11).
  - **Regra 25 — Datas só pelo componente único baseado no DatePicker da KendoReact** (Parte 42, implementada ✅; regra 36 do `CLAUDE.md` do front-end).
  - **Regra 26 — Seletores só pelo `SearchableSelect`**, pesquisável ou não (Parte 43, implementada ✅; regra 37 do `CLAUDE.md` do front-end).
  - **Regra 27 — Texto de erro da API só vem do `mensagens_de_erro.json` do pacote** (Parte 52).
- Tarefas, enumeração, documentos de tarefa, ordem de deploy e atualização deste arquivo seguem o mesmo método do Plano 1 ("Como acompanhar o andamento").
- **(sugestão)** = regra acrescentada por mim para fechar lacuna; pode ser cortada. **(a confirmar)** = decisão pendente.

---


## Visão geral por fases

Cada fase reúne Partes que se apoiam umas nas outras; as fases estão na ordem em que devem ser feitas. **Os números das Partes não mudam** (tarefas, commits e o Plano 1 já os citam), por isso a ordem das fases não segue a numeração.

| Fase | Parte | O que é | Depende de | Estado | Tarefa |
|---|---|---|---|---|---|
| **0 — Correções imediatas** | 33 | Situação acadêmica: corrigir o «Cancelar» que aprova, bloquear as ações e dar nomes completos *(urgente)* | — | **Implementado ✅** (front-end Tarefas 59 e 60) | 59 · 60 (front) |
| | 34 | Pagamento por referência: entidade e referência sempre devolvidas, guardadas e mostradas; documentação de finanças *(urgente)* | Parte 8 do Plano 1 (feita) | **Parcial** (falta o pagamento de ponta a ponta no ambiente de teste) | 156 (back) · 60 (front) |
| | 46 | «Minhas permissões» com nomes legíveis, sem códigos internos *(urgente)* | — | **Implementado ✅** (2026-12-27) | 163 (back) · 68 (front) |
| **1 — Notas e avaliação final do superior (antes da primeira instituição)** | 2 | Notas e faltas só por professores + recálculo da avaliação final *(antiga 13)* | Parte 4 do Plano 1 | **Implementado ✅** (back-end Tarefa 153; front-end Tarefa 56) | |
| | 3 | Avaliação final do ensino superior fixa no código *(antiga 14)* | Parte 2 do Plano 1; Parte 2 | **Implementado ✅** | 157 (back) · 61 (front) |
| | 35 | Limite de faltas sem teto e passo opcional no Guia de Configuração | Tarefa 117 (feita) | **Implementado ✅** | 157 (back) · 61 (front) |
| | 32 | Mostrar o recálculo da avaliação final nas telas (resultado anterior, motivo e aviso) *(criada em 2026-12-20)* | Parte 2 (feita); Parte 3 (as telas do superior mudam com ela) | **Implementado ✅** | 157 (back) · 61 (front) |
| **2 — Urgências e fundações do painel** | 11 | Cache do painel com invalidação por aviso do servidor *(urgente)* | — | Pendente | |
| | 30 | **Urgente:** demonstração gratuita não pode estar habilitada quando a academia tem plano ou módulo pago em curso | Parte 9 do Plano 1 (feita) | **Implementado ✅** | 152 (back) · 55 (front) |
| | 12 | Terminologia e textos (Disciplina e Cadeira; "sistema de gestão"; frase da assinatura) | — | Implementado ✅ (2026-12-22) | 154 (back) · 57 (front) |
| | 13 | Acesso por período de vínculo (regra 21) e referência da academia em todo registro (regra 22) | — | Implementado ✅ (2026-12-22) | 154 (back) |
| | 14 | Navegação por manifesto de páginas e processos em etapas (passo a passo) | — | **Implementado ✅** (2026-12-22) | 155 (back) · 58 (front) |
| | 29 | Pendências da Tarefa 53 (front-end): revisão visual, modais que sobraram, ajustes de tela e testes automatizados | Tarefa 53 (feita) | **Implementado ✅** (2026-12-22) | 59 (front) |
| | 39 | Nenhum módulo sem a Gestão Acadêmica *(urgente)* | Partes 9 a 11 do Plano 1 (feitas) | **Implementado ✅** (2026-12-27) | 163 (back) · 68 (front) |
| | 41 | Limite de estudantes só pela Gestão Acadêmica *(urgente)* | 39 | **Implementado ✅** (2026-12-27) | 163 (back) · 68 (front) |
| | 47 | Facturação também cobrada por número de estudantes, 10 Kz *(urgente)* | 39, 41 | **Implementado ✅** (2026-12-27) | 163 (back) · 68 (front) |
| | 42 | Datas: só o DatePicker da KendoReact | — | **Implementado ✅** (2026-12-31) | 73 (front) |
| | 43 | Seletores: só o `SearchableSelect` | — | **Implementado ✅** (2026-12-31) | 73 (front) |
| | 52 | Mensagens de erro em `mensagens_de_erro.json` por pacote do back-end *(melhoria; por etapas)* | — | Pendente | |
| **3 — Contas e cadastros** | 9 | Documento de identificação alternativo: passaporte *(antiga 20)*; **a correção do encarregado vai primeiro** | Partes 4 e 5 e 2B-5 do Plano 1 (feitas) | **Implementado ✅** | 158 · 159 (back) · 63 · 64 (front) |
| | 15 | Página "Encarregados" | 9 (correção), 13 | **Implementado ✅** | 158 · 159 · 162 (back) · 63 · 64 · 67 (front) |
| | 31 | Credenciais do secretário por e-mail também no cadastro *(canal padrão dos usuários administrativos)* | Tarefa 152 (feita); relacionada com a 24 | **Implementado ✅** | 158 · 159 · 162 (back) · 63 · 64 · 67 (front) |
| | 27 | Remoção total do suporte a upload e armazenamento de documento do NIF (o NIF fica só como código no campo) | Tarefas 149, 150 e 53 (feitas) | **Implementado ✅** | 158 · 159 (back) · 63 (front) |
| | 48 ✅ | Link de ativação no lugar da senha temporária por e-mail | 31 (feita) | Implementado ✅ | 169 (back) · 74 (front) |
| | 49 | Academia sem conta própria: secretário administrador *(antes da primeira instituição)* | 13 (feita), 48 | Pendente | |
| | 50 | Secretário e professor verificam e-mail e telefone | — | **Implementado ✅** (2026-12-29) | 166 (back) · 71 (front) |
| | 53 | Um só login por pessoa, com vários perfis | 49, 50 | Pendente | |
| | 51 | Login com e-mail e telefone verificados, além do código | 50, 53 | Pendente | |
| | 44 | Verificação do e-mail no cadastro independente | Tarefas 150 e 53 (feitas); 43 | Pendente | |
| | 45 | Um guia de configuração inicial por módulo | 14, 44 | Pendente | |
| **4 — Finanças e facturação** | 36 | Página de provedores: ordem Intelize, AppyPay, PayPay; passo a passo em cartões; adesão à Intelize | — | **Implementado ✅** (2026-12-29; revisto em 2026-12-31) | 71 · 73 (front) |
| | 37 | Integração com a Intelize como provedor | Partes 34 e 36; respostas e credenciais da Intelize | Pendente | |
| | 10 | Complemento da Parte 11 do Plano 1: bloquear a data de início na atribuição manual (só front-end) | Parte 11 do Plano 1 (feita) | Pendente | |
| | 16 | Uma referência de pagamento por cobrança e provedor | Parte 8 do Plano 1 (feita); Parte 34 | Pendente | |
| | 17 | Pagamentos a resolver manualmente; revisão das regras de anular, cancelar e reativar | 16 | Parcial | 53 (front) |
| | 18 | Prazo do plano contratado: conferência e testes | Partes 9 a 11 do Plano 1 (feitas) | Pendente | |
| | 19 | Factura e recibo no lugar da FR | Parte 12 do Plano 1 (feita) | Pendente | |
| | 20 | NIF como requisito (academia e pagador) | 9 (correção), 19 | Pendente | |
| | 21 | Isenção configurável e catálogo de cobranças | 19 | Pendente | |
| | 22 | Multas dos estudantes: regra fixa no código por academia | 16, 21; executor de tarefas agendadas | Pendente | |
| | 28 | Revisão das regras de anulação, cancelamento e afins de cobrança pela academia e pelo secretário *(decisão que a Parte 17 aguarda)* | Tarefa 53 (feita); decisão do dono do produto | Pendente | |
| | 40 | Contratação conjunta de módulos | 39, 41, 43 | Pendente | |
| | 54 | Contratação manual por solicitação | 40 | Pendente | |
| **5 — Serviços e notificações** | 23 | Serviços: eliminar um serviço | Parte 7 do Plano 1 (feita) | Pendente | |
| | 24 | E-mail como canal de tudo o que o SMS faz | Parte 21 do Plano 1 | Pendente | |
| | 25 | Notificação aos administradores das compras das academias | — | **Implementado ✅** (2026-12-29) | 166 (back) |
| **6 — Gestão acadêmica** *(antigas Partes 13 a 20 do Plano 1; a 2 e a 3 estão na Fase 1)* | 5 | Grupos do 4º ano de cursos técnicos *(antiga 16)* | Parte 4 e 2B (2B-1 feita) do Plano 1 | Parcial | |
| | 8 | Sumários sequenciais *(antiga 19)* | Parte 4 e 2B (2B-1 feita) do Plano 1 | Pendente | |
| | 4 | Horários das turmas *(antiga 15)* | Parte 4 do Plano 1 | Pendente | |
| | 6 | Material de apoio *(antiga 17)* | Partes 4 e 9 do Plano 1 | Pendente | |
| | 7 | Refazer matrícula *(antiga 18)* | Parte 8 do Plano 1; Parte 2 | Pendente | |
| | 38 | Regras de interrupção, desvinculação e revinculação por instituição, no código *(sugestão)* | Parte 33; normas da instituição | Pendente | |
| **7 — Comunidade e ajuda** | 1 | Módulo Comunidade: Eventos | Partes 4 e 9 do Plano 1; preço do módulo | Pendente | |
| | 26 | Guia de regras e processos na página "Ajuda" | 12, 14 (versão inicial); cada Parte a atualiza | Pendente | |

## Ordem de execução e por quê

0. **Fase 0 — antes de tudo.** A **Parte 33** corrige um defeito que **aprova** pedidos quando a pessoa cancela. A **Parte 34** repõe o pagamento por referência, que sem a entidade e a referência não funciona. A 33 é pequena e só de front-end: vai primeiro. A **Parte 46** é pequena e tira códigos internos da tela do secretário: entra já.
1. **Fase 1 — antes da primeira instituição começar.** A primeira instituição real (ensino superior) entra em janeiro de 2027. As **Partes 2 e 3** mexem em notas, faltas e avaliação final; feitas **antes** do uso real só há dados de demonstração e teste, e depois toda mudança precisa migrar dados reais (regra 23). A **Parte 2** primeiro e a **Parte 3** junto dela (a limpeza da configuração de avaliação final por academia é a mesma tarefa, e a 3 espera a 2). No Plano 1, a Parte 24 depende da **Parte 2 deste plano**. A **Parte 35** é pequena e entra depois da 3: a instituição define o limite de faltas quando prepara o ano letivo.
2. **Fase 2.** O cache (11) vem **primeiro** por ser urgente para o início de uso e porque toda tela nova que nasce depois já deve usar a camada de cache. A terminologia (12) vem cedo para as telas novas já saírem com os termos certos; ambas mexem muito no front-end, então **uma tarefa por vez** nele. A regra de vínculo (13, back-end) e o manifesto de páginas (14, front-end) podem andar em paralelo; a Parte 15 precisa da 13. **A Parte 30 (urgente) abre a fase, antes até do cache:** é uma regra de negócio do back-end, pequena, que impede a demonstração gratuita em academia que já paga. As **Partes 39 e 41** (dinheiro) são urgentes e entram logo, antes da primeira instituição; a **43** e a **42** vêm antes das telas novas, uma de cada vez no front-end. A Parte 11 anda por etapas: a **11-1** (canal único no front-end) pode começar já e não muda comportamento. A **Parte 47** (preço da Facturação) vem logo depois da 39 e da 41, para a primeira instituição já contratar pelo preço novo. A **Parte 52** fica no fim da fase: é organização do código, sem efeito para quem usa; a sua primeira etapa (52-1) convém entrar cedo, para as Partes seguintes já nascerem com o padrão.
3. **Fase 3.** A **correção urgente da Parte 9** e o passaporte estão feitos. Seguem, por importância: **48** (tirar a senha do e-mail; é pequena e a 49 usa-a), **49** (secretário administrador: muda a estrutura das contas, por isso deve entrar **antes de a primeira instituição ser cadastrada**, regra 23), **50** (verificar contatos), **53** (um login com vários perfis, também estrutura de contas) e **51** (entrar por e-mail ou telefone, que assim já nasce sobre o login único). As Partes **15**, **27** e **31** também estão feitas; por fim vêm a **44** e a **45**, nesta ordem, já no formato da 49.
4. **Fase 4.** A **Parte 40** (contratação conjunta) convém entrar antes da 19, porque a factura ganha uma linha por módulo; a **54** (contratação manual por solicitação) vem logo depois da 40, de que depende. A **Parte 36** abre a fase: a adesão à Intelize demora em média de 1 a 3 meses, por isso o passo a passo deve chegar cedo às instituições; a **37** (integração) corre enquanto elas esperam as credenciais. Depois, primeiro o que reduz conflito e erro (10, 16, 17, 18); depois a facturação em ordem de dependência: **19 (sequência FT→RC) → 20 (NIF) → 21 (isenção e catálogo)**; as **multas (22)** por último, porque precisam da reserva de dívida (16), do catálogo de cobranças (21) e de um executor de tarefas agendadas.
5. **Fase 5.** A Parte 23 (eliminar serviço) pode andar em qualquer momento depois da Fase 2. As Partes 24 e 25 pertencem às notificações do Plano 1: a **24 espera a Parte 21 do Plano 1** (ou se junta a ela); a **25 não espera** e usa o envio de e-mail existente.
6. **Fase 6.** **5 e 8** (já liberadas), **4**, **6** e, por último, a **7**, que espera a Parte 2 (Fase 1).
7. **Fase 7.** A Comunidade (1) está **bloqueada** pela definição do preço e do plano do módulo; sem plano contratável ela não pode ser entregue. O guia de Ajuda (26) pode sair numa primeira versão antes, e é atualizado por todas as outras.

**Atenção, ordem a confirmar:** em 2026-12-12 as **Partes 2 e 3** já estavam decididas como a próxima tarefa, e a **Parte 1** e a **Parte 10** como as primeiras do plano. Agora as **Partes 2 e 3 abrem o plano** (a primeira instituição real entra em janeiro de 2027), o cache e as fundações vêm logo a seguir por serem urgentes para o início de uso, e a Comunidade foi para o fim porque está bloqueada pelo preço. Se você prefere outra ordem, é só trocar as fases; as dependências acima não mudam.

**Numeração:** as Partes 2 a 9 foram as Partes 13 a 20 do Plano 1 (13→2, 14→3, 15→4, 16→5, 17→6, 18→7, 19→8, 20→9). A Parte 10 foi criada em 2026-12-06; as Partes 11 a 26 foram criadas em 2026-12-15; as Partes 27, 28 e 29 foram pedidas em 2026-12-14 (Tarefa 150, que as chamou de 11, 12 e 13) e renumeradas em 2026-12-17; a Parte 30 foi criada em 2026-12-18, a Parte 31 em 2026-12-19 (Tarefa 152) e a **Parte 32 em 2026-12-20**; as Partes 33 a 38 foram criadas em 2026-12-22, as **Partes 39 a 45** em 2026-12-24 e as **Partes 46 a 53** em 2026-12-26. Tarefas e commits anteriores a 2026-12-05 citam os números antigos.

---

## Sincronização com o Plano 1, o código e o `CLAUDE.md`

Cada Parte, quando for implementada, atualiza na **mesma entrega** o que está abaixo (regra de processo do Plano 1). Até lá, o Plano 1 e o código continuam descrevendo o que existe.

| Quando esta Parte for implementada | O que muda no Plano 1, no código e nos `CLAUDE.md` |
|---|---|
| 33 (situação acadêmica) | `CLAUDE.md` do front-end (ações desativadas, ao lado da regra 21); `Documentação da API.md` só se o servidor passar a recusar |
| 34 (referência) | `Documentação da API.md` (seção 19 e versão); `CLAUDE.md` do back-end (5.6); Plano 1, Partes 6 e 8 |
| 35 (limite de faltas) | `Documentação da API.md` (configuração de faltas e `configuracao-status`); `CLAUDE.md` do front-end (passo opcional no Guia) |
| 36 e 37 (provedores) | Plano 1, Parte 6 (provedores); `CLAUDE.md` dos dois repositórios; `Documentação da API.md` |
| 11 (cache) | Regra 24 nova; `CLAUDE.md` dos dois repositórios (cache e teste-guarda); o front-end deixa de chamar a API a cada abertura |
| 12 (termos) | Terminologia nos dois `CLAUDE.md`, na `Documentação da API.md` e na landing (SEO, Tarefa 48) |
| 13 (vínculo e referência) | Regras 21 e 22 novas, **acrescentadas às regras transversais do Plano 1** (a regra 2 passa a remeter à 21); `CLAUDE.md` do back-end (isolamento por período); envoltório do ledger |
| 14 (manifesto) | `CLAUDE.md` do front-end (o manifesto como fonte única; seção de `route-guards.ts`); **Plano 1, Parte 9** (o front passa a ocultar as páginas de módulo nunca usado e a mostrar só para consulta as de módulo inativo com dados; antes mostrava todas com aviso; o servidor passa a bloquear também a consulta de módulo nunca usado) |
| 30 (demonstração) | `Documentação da API.md` (nova recusa e o código estável); `CLAUDE.md` do back-end (regra de módulos); Plano 1, Parte 9 (a demonstração só vale para quem não paga) |
| 15 (Encarregados) | Plano 1, Parte 4 (nova página e permissão); `CLAUDE.md` (isolamento por período) |
| 31 (credenciais do secretário por e-mail) | `Documentação da API.md` (canal no cadastro do secretário); `CLAUDE.md` do back-end (regra de reenvio de credenciais) e do front-end (regra 24); Plano 1, Parte 5 (canal das credenciais); a Parte 24 reaproveita a escolha de canal |
| 16, 17, 18, 22 (finanças) | Plano 1, Parte 8 (referência única, resolução manual, multas: o evento 34 continua retirado, a multa usa a data limite do mecanismo); Parte 11 (anular, cancelar, reativar); Parte 9 (prazo) |
| 19, 20, 21 (facturação) | **Plano 1, Parte 12**: a FR deixa de ser emitida (FT e RC), o consumidor final sai, as regras fiscais passam a ser por item; **as perguntas 1, 2 e 3 do Plano 1 ficam respondidas**; Parte 9 (bloqueio por NIF) |
| 23 (serviços) | Plano 1, Parte 7 (eliminar serviço e item) |
| 24, 25 (notificações) | Plano 1, Partes 21, 23, 26 e 27 (canal por evento; módulo Comunicação sem exigir cota de SMS) e **Anexo A** (evento 44) |
| 27 (documento do NIF) | `Documentação da API.md` (rotas e campos de documento da academia), `CLAUDE.md` dos dois repositórios e a linha "Cadastro de academia" da tabela de regras |
| 28 (regras de cobrança) | Plano 1, Parte 11 (anular, cancelar, reativar) e Parte 12 (recibo e factura já emitidos) |
| 26 (ajuda) | Modelo de tarefa dos dois repositórios (atualizar o guia) |
| 46 (permissões) | `Documentação da API.md` (`GET /meu-perfil`); `CLAUDE.md` do front-end (nunca mostrar chave interna) |
| 47 (preço da Facturação) | **Plano 1, Parte 9** (preço da Facturação e regra 15) e Parte 10 (excedente); `CLAUDE.md` e `Documentação da API.md` |
| 48 (link de ativação) | `CLAUDE.md` dos dois repositórios (senha temporária e canal de e-mail); `Documentação da API.md`; Plano 1, Parte 5 |
| 49 (secretário administrador) | Plano 1, Partes 4 e 5 (contas, papéis, credenciais); `CLAUDE.md` dos dois repositórios (papéis, seções 4, 5.1 a 5.3); `Documentação da API.md` (MAJOR); Partes 44, 45 e 51 deste plano |
| 53 (vários perfis) | Plano 1, Partes 4 e 5; `CLAUDE.md` dos dois repositórios (contas, sessão, rotas que emitem token, regra 21); `Documentação da API.md` (MAJOR); Parte 11 (cache por perfil) |
| 54 (contratação manual) | Plano 1, Partes 9 e 11 (pagamento e atribuição manual); Parte 41 (limite); `CLAUDE.md` dos dois repositórios; `Documentação da API.md` |
| 50 e 51 (contatos e login) | `CLAUDE.md` (login e unicidade de contato); `Documentação da API.md`; Plano 1, Partes 5 e 22 |
| 52 (mensagens de erro) | `CLAUDE.md` do back-end (regra 27 e mapa do repositório); modelo de tarefa do back-end |

**Edição do Plano 1 feita junto desta atualização:** só duas marcas mínimas, para ninguém seguir uma regra superada: o rótulo antigo no cabeçalho da tabela de renumeração, e uma nota no início da Parte 12 apontando para as Partes 19 a 21 deste plano.

---

## Interpretações adotadas em 2026-12-15

O documento de pedidos tinha pontos abertos; escolhi a leitura mais segura e a deixei escrita (cada uma está dentro da Parte).

| Item do pedido | Leitura adotada | Parte |
|---|---|---|
| "campo NF preenchido" | É o **NIF** do pagador | 20 |
| "Navegação progressiva" | Processos longos viram passo a passo (etapas), como a configuração do provedor de pagamento; não é carregamento progressivo | 14 |
| Pagamento sem NIF do pagador | O pagamento vale; nenhum documento é emitido até haver NIF (e há risco fiscal a confirmar com o contabilista) | 20 |
| Módulo pago sem NIF da academia | Bloqueia as **ações** (a consulta continua); a demonstração gratuita fica fora | 20 |
| Prazo do plano "não de janeiro a dezembro" | Já começa no pagamento; falta provar com testes; 12 meses = 360 dias hoje | 18 |
| "Serviço padrão" × "criado pela academia" | Padrão = Transporte e Atividade extracurricular; criado = rota, veículo, atividade. Apagar de verdade só sem referências | 23 |
| Multas | Regra **fixa no código por academia**, a partir de uma guia em PDF (como a avaliação final); sem configuração pela academia | 22 |
| "Administradores FPP" | Todos os administradores ativos com e-mail verificado | 25 |
| E-mail no lugar do SMS | Canal escolhido por evento; módulo Comunicação sem exigir cota de SMS | 24 |
| "Dividir a barra lateral e a navegação em módulos" | Agrupar as páginas por contexto de módulo e recurso (Finanças, Cursos, Turmas, Faltas, Notas, Comunicação, Facturação, Estudantes…); módulo ativo aparece completo, módulo inativo com dados fica só para consulta e módulo nunca usado fica oculto e bloqueado | 14 |
| "Cache por usuário" | Chaves de dados compartilhadas por academia, com cache por usuário | 11 |

---

## Interpretações adotadas em 2026-12-22

| Item do pedido | Leitura adotada | Parte |
|---|---|---|
| "Mesmos bloqueios do cancelamento de cobrança" | Botões sem clique, aviso e uma constante única para reativar; o back-end não muda (como na Tarefa 53) | 33 |
| Alcance do bloqueio | O recurso inteiro: o estudante não cria o pedido e a academia e o secretário não aprovam nem reprovam. A aba "Edição de dados" continua ativa | 33 |
| Nomes das três ações | "Interrupção do percurso acadêmico", "Desvinculação acadêmica" e "Revinculação acadêmica" | 33 |
| "Documentação" de finanças que só fala da AppyPay | A seção 19 da `Documentação da API.md` | 34 |
| "Período (semestre)" | O limite vale para o período da academia (trimestre na escola, semestre no superior) | 35 |
| "Remover o limite de 500" | Sem teto de negócio; o servidor continua a exigir um inteiro a partir de 1 que caiba na coluna | 35 |
| Intelize na página antes de estar integrada | Aparece em primeiro, só com o passo a passo e marcada como "Integração em preparação" | 36 |

---


## Interpretações adotadas em 2026-12-24

| Item do pedido | Leitura adotada | Parte |
|---|---|---|
| "Erro de cálculo" do excedente | A conta de cada módulo está certa para o limite digitado, e o limite não é um acréscimo; o defeito são os limites diferentes entre módulos. Não há Parte separada de cálculo | 41 |
| "Contratado" a Gestão Acadêmica | Período pago em curso ou a linha no mesmo pedido; a demonstração nunca conta (decidido) | 39 |
| Uso depois de a Gestão Acadêmica terminar | Decidido: continua, limitado aos estudantes cadastrados; contratar ou renovar continua bloqueado | 39 |
| Diferença nos outros módulos | Decidido: só quando o limite sobe, num pagamento unificado | 41 |
| "O período/plano dos outros pode ser diferente" | Períodos independentes, limite único e cobrança da diferença quando o limite sobe | 41 |
| Validade do cache igual à da sessão | Adotada: é o `exp` do token, com limpeza pelo próprio front-end | 11 |
| "As guias serão divididas em secções" | Uma secção por módulo ativo e não configurado | 45 |

---

## Interpretações adotadas em 2026-12-26

| Item do pedido | Leitura adotada | Parte |
|---|---|---|
| «Conteúdo sensível» em «Minhas permissões» | Nenhuma chave interna aparece na tela; o servidor entrega o nome legível | 46 |
| Facturação «também cobrará por número de estudantes» | **Decidido:** deixa de ter preço fixo por plano; cobra 10 Kz por estudante (× limite × meses, como Finanças e Serviços) | 47 |
| «URL codificada» com as credenciais | Link com chave aleatória de uso único, **sem credenciais dentro**: codificar não esconde. A senha deixa de ir no e-mail | 48 |
| «Talvez remover a conta de academia» | **Decidido:** a instituição continua a existir, sem login próprio | 49 |
| Professor que também é encarregado | **Decidido:** um só login com vários perfis, sem somar permissões | 53 |
| Login «desde que verificados» | E-mail e telefone só depois de verificados; o código continua a valer | 51 |
| «Para cada pacote» | Cada pacote que tenha mensagens para o usuário; pacote sem nenhuma não ganha arquivo vazio | 52 |

---

## Interpretações adotadas em 2026-12-27

| Item | Leitura adotada | Parte |
|---|---|---|
| Excedente abaixo de 1.000 | **Decidido:** a Gestão Acadêmica só cobra o que passar de 1.000; total 0 Kz sobe sem pedido | 41 |
| Pedidos por pagar que se atravessam | O segundo é recusado (`pedido_pendente`) para nenhum módulo ficar a cobrir menos | 41 |
| Excedente e renovação da Gestão já paga para depois | **Decidido em 2026-12-28:** o excedente vale também para as renovações já pagas; cada uma fica com o maior entre o limite dela e o novo, e paga na mesma cobrança | 41 |
| Cobertura subida por uma renovação futura | **Decidido em 2026-12-28:** a diferença só cobre a partir da data da renovação; uma expansão antes dessa data cobra o intervalo ainda não pago, sem cobrar duas vezes | 41 |
| Chave `facturacao.por_estudante` | Semeada no arranque, como os outros preços, sem migration | 47 |

---

## Módulo Comunidade no catálogo

- **Id:** `comunidade`. É um **módulo independente**, como todo módulo: só depende da própria assinatura e nenhum outro módulo precisa estar ativo.
- **Recursos:** Eventos (Parte 1 deste plano); as demais funcionalidades ainda não estão definidas.
- **Preço e planos:** **a definir** (entrada que preciso de você). Sem plano contratável, o módulo fica inativo para todas as academias.
- **Catálogo:** quando este plano for executado, o módulo entra no catálogo da Parte 9 do Plano 1, por código (módulos não são criados por administradores).
- **Bloqueio:** o mesmo dos outros módulos. Com `comunidade` inativo, o middleware do back-end bloqueia só as **ações** e a **consulta continua**; o front permite navegar e mostra o aviso (CTA) com o botão para a página de assinatura do módulo (Parte 9 do Plano 1).


---

# Fase 0 — Correções imediatas

*Defeitos que afetam o uso de hoje: passam à frente das outras fases.*


### Parte 33 — Situação acadêmica: «Cancelar» que aprova, bloqueio e nomes ✅   *(urgente; criada em 2026-12-22)*

**Estado:** Implementado ✅ em 2026-12-22 («Cancelar»: Tarefa 59; bloqueio, nomes e textos: Tarefa 60, ambas no front-end) · **Depende de:** nada · **Só front-end**

**Como estava antes (conferido em 2026-12-22, front-end `main` @ `52ade5b`):**
- **Defeito aberto.** Em `/solicitacoes`, a função `decidir` (`solicitacoes/PageContent.tsx`, linha 252) pede a observação com `window.prompt` e só para o caso de reprovar quando a pessoa carrega em "Cancelar". Ao **aprovar** uma interrupção, desvinculação ou revinculação, "Cancelar" **aprova o pedido na mesma**. Uma correção foi feita e testada numa sessão anterior, mas **não está no `main`**. Até ser publicada, quem usa esta tela deve ser avisado.
- O bloqueio das cobranças (Tarefa 53) é a constante `ACOES_DE_COBRANCA_ATIVAS` (`lib/regras-em-revisao.ts`) e o componente `AvisoRegrasEmRevisao`; o back-end não mudou.
- O estudante cria os três pedidos em `/estudante/solicitacoes-status/*`; a academia decide nas rotas `interromper/percurso-academico`, `desvincular` e `revincular` de `/academia/estudante/:codigo`.

**Regras**
- **Correção do defeito:** cancelar **nunca** decide nada. O `window.prompt` sai; aprovar e reprovar passam a uma **subtela** de confirmação (regra 17 do `CLAUDE.md` do front-end), com "Cancelar" e "Confirmar" separados. O pedido só é enviado no "Confirmar".
- **Bloqueio, igual ao das cobranças:** botões visíveis e sem clique, com o aviso, controlados por uma constante própria (ex.: `ACOES_DE_SITUACAO_ACADEMICA_ATIVAS = false`), separada da das cobranças. Vale para **criar** o pedido (estudante) e para **aprovar e reprovar** (academia e secretário). As funções que enviam conferem a constante, não só o botão.
- **Aviso:** "Estamos revendo as melhores regras para a interrupção, a desvinculação e a revinculação acadêmica. Esses recursos serão montados seguindo as normas e os processos da instituição. Por isso estas ações estão temporariamente desativadas."
- **Nomes:** "Interrupção do percurso acadêmico", "Desvinculação acadêmica" e "Revinculação acadêmica", em abas, seletor, tabela, confirmações e mensagens, definidos num só lugar.
- Os pedidos já feitos continuam visíveis e **pendentes**; nada é apagado nem decidido sozinho. A aba "Edição de dados" não muda.
- **Textos que apontam para estas ações** passam a dizer que estão temporariamente indisponíveis: a "Zona de Perigo" do perfil (o estudante vinculado tem de se desvincular antes de apagar a conta) e a faixa da conta desvinculada (manda pedir a revinculação).

**Entregas**
- [x] ✅ **Primeiro:** correção do "Cancelar", com teste que falha sem a correção **Feito (Tarefa 59):** `window.prompt` fora; aprovar e reprovar abrem uma subtela (`SubtelaDeTexto`: observação opcional ao aprovar, motivo obrigatório ao reprovar), e o pedido só é enviado no botão que o nomeia ("Aprovar" ou "Reprovar"); "Cancelar" e "Voltar" não enviam nada. Teste: `solicitacoes/PageContent.test.tsx` (falha se o Cancelar voltar a decidir; provado desfazendo a correção). A mesma regra vale para as edições de dados (aba "Edição de dados") e para `/solicitacoes-nif`. Os botões ficaram "Aprovar" e "Reprovar" (não "Confirmar"): dizem o que fazem.
- [x] Constante, aviso adaptado e botões sem clique (estudante, academia, secretário), com teste **Feito (Tarefa 60).**
- [x] Novos nomes; textos do perfil e da conta desvinculada **Feito (Tarefa 60).**
- [x] Corrigir o comentário de `lib/regras-em-revisao.ts`, que aponta para a "Parte 12" (hoje é a Parte 28) **Feito (Tarefa 60).**
- [x] `CLAUDE.md` do front-end **Feito (Tarefa 60).**

---


### Parte 34 — Pagamento por referência: entidade e referência   *(urgente; criada em 2026-12-22)*

**Estado:** Parcial (implementado em 2026-12-22, back-end Tarefa 156, API 8.3.0, migration 162; front-end Tarefa 60; falta o pagamento de ponta a ponta) · **Depende de:** Parte 8 do Plano 1 (feita) · **Base de:** Partes 16 e 37

**Como estava antes (conferido em 2026-12-22 por leitura, back-end `main` @ `12ebc53` e front-end `main` @ `52ade5b`):**
- **PayPay:** a criação devolve `response.entity_id` e `response.reference_id`, e a tela mostra os dois logo após gerar (`ReferenciaPagamento`, em `financeiroShared.tsx`).
- **AppyPay:** a resposta passa em bruto. A documentação dela mostra um bloco `reference` (`entity`, `referenceNumber`, `dueDate`), na criação provavelmente dentro de `responseStatus` (**a confirmar** em teste). A tela só reconhece os nomes do PayPay, por isso mostra o **JSON cru**.
- **Risco de perda (lido no código, não reproduzido):** a consulta e a reconciliação **substituem** `payload["response"]` pela resposta da consulta (`internal/finance/servico.go`, `aplicarConsulta`). O `trade_query` documentado do PayPay **não traz** `entity_id` nem `reference_id`, e uma referência nova é consultada a cada 15 minutos na primeira hora. Os dois campos devem desaparecer da cobrança na primeira consulta.
- A entidade e a referência só aparecem **no momento de gerar** (mensalidade e serviço extra); o histórico de cobranças (`CobrancaResumo`) não as devolve. Quem fecha a tela não as volta a ver.

**Regras**
- Toda cobrança REF tem um **bloco igual em todos os provedores**: `referencia` com `entidade`, `numero` e `valido_ate` quando o provedor o der (nomes **sugeridos**). O `response` bruto continua como está.
- O bloco é gravado em **campo próprio** e **nunca** é apagado nem substituído por resposta sem esses dados (consulta, webhook, reconciliação, cancelamento).
- É devolvido na criação, na repetição do pedido, no detalhe e no histórico de cobranças, mensalidades, serviços e módulos, só a quem já pode ver a cobrança.
- **Sem entidade e número, a cobrança não se apresenta como pronta:** no envio assíncrono a tela diz que a referência está a ser gerada; nos outros casos é um erro claro. **Nunca** JSON cru ao pagador.
- A tela mostra entidade, referência, valor e validade, com botão de copiar, **sempre que a cobrança estiver pendente**.
- **Cobranças já criadas:** recuperar os dois campos do evento de criação no ledger, que guarda a resposta original. A tarefa lista as que não der para recuperar.
- **Intelize:** cumpre o mesmo bloco na Parte 37.
- **Documentação:** a seção 19 da `Documentação da API.md` ainda diz que só a AppyPay está implementada e que o PayPay está previsto. Passa a descrever os dois (credenciais, métodos, ambiente, webhooks, cancelamento, referência) e a Intelize como prevista.

**Entregas**
- [x] Teste que reproduz a perda (criar REF no PayPay, consultar, ler a referência) e a correção
- [x] Bloco `referencia` para PayPay e AppyPay, incluindo o caminho assíncrono e o webhook
- [x] Recuperação das cobranças existentes
- [x] Devolução em todas as consultas e tela do pagador (também depois de reabrir)
- [ ] Uma referência gerada e **paga de ponta a ponta** no ambiente de teste da AppyPay e do PayPay (precisa das credenciais de teste)
- [x] Seção 19 da documentação atualizada

**Como ficou (2026-12-22)**
- A perda foi **reproduzida** antes da correção: a primeira consulta ao PayPay apagava a entidade e a referência.
- O bloco vive em `payload.referencia` da cobrança; a projeção preserva-o e deriva-o de eventos antigos. A migration `162` recupera as cobranças já criadas a partir do ledger. O documento da Tarefa 156 tem a consulta que lista, na produção, as que não der para recuperar.
- AppyPay: o bloco é lido em `responseStatus.reference` (criação), `reference` (webhook) e `payment` (consulta). Confirmado por documentação pública, **não em teste real**.
- Dois defeitos do caminho assíncrono da AppyPay foram corrigidos junto: o aviso de referência gerada consumia a chave do aviso de pagamento, e a cobrança sem id do provedor não era encontrada pelo webhook.

---

### Parte 46 — «Minhas permissões» com nomes legíveis ✅   *(urgente; criada em 2026-12-26)*

**Estado:** Implementado ✅ em 2026-12-27 (back-end: Tarefa 163, API 14.0.0; front-end: Tarefa 68) · **Depende de:** nada.

**Já existe (conferido em 2026-12-26):** `ContaPessoaCard.tsx` escreve na tela cada item de `profile.permissoes`, que são chaves internas (`estudantes.ver`, `financeiro.gerir`). `GET /meu-perfil` devolve só as chaves. O catálogo com nomes (`GET /academia/permissoes`) é **reservado à academia** (`permissoes/rotas.go`), por isso o secretário não o pode consultar.

**Regras**
1. `GET /meu-perfil` do secretário devolve também, para cada permissão **que ele tem**, o nome, a descrição e o grupo do catálogo, já com os termos do nível da academia (Disciplina ou Cadeira). O campo `permissoes` continua, porque o menu depende dele.
2. O perfil mostra os **nomes**, agrupados por grupo. **Nunca** a chave.
3. Permissão sem nome no catálogo não é mostrada (sugestão); a chave não serve de texto reserva. O mesmo vale para a dica da lista de secretários, que hoje cai na chave quando não acha o nome.
4. Conferir no perfil os outros valores mostrados em bruto (estado e tipo da conta) e dar-lhes nome legível.

**Entregas**
- [x] ✅ Nomes das permissões em `GET /meu-perfil` e `Documentação da API.md`
- [x] ✅ Perfil e lista de secretários sem chaves, com teste que reprova chave em texto visível

**Como ficou (2026-12-27):** `GET /meu-perfil` do secretário ganhou `permissoes_detalhes` (nome, descrição e grupo, nos termos do nível); o perfil agrupa por grupo e a dica da lista de secretários deixou de cair na chave. Estado e tipo da conta passaram a ter nome legível.

---

# Fase 1 — Notas e avaliação final do superior, antes da primeira instituição começar

*A primeira instituição real (ensino superior) entra em janeiro de 2027 e hoje só há dados de demonstração e teste. Estas duas Partes mexem em notas, faltas e avaliação final, e ficam mais baratas antes do uso real (regra 23). A Parte 3 vai junto da 2.*

### Parte 2 — Notas e faltas só por professores + recálculo da avaliação final ✅   *(antiga Parte 13 do Plano 1)*

**Estado:** Implementado ✅ em 2026-12-19 (back-end: Tarefa 152, API 8.0.0; front-end: Tarefa 55) · **Depende de:** Parte 4 do Plano 1

**Já existe**
- Hoje **só a academia** lança e corrige (`/academia/notas-aluno`, `/faltas-aluno`, `PATCH` e rotas `/async`). O **secretário já está impedido** de lançar (rota `Negada` em `internal/permissoes/rotas.go`, Tarefa 130). O professor já tem **rotas próprias de consulta** (`/professor/*`), filtradas pelos vínculos turma + matéria, mas ainda **não lança** nada.
- [x] Configuração de limite de faltas e **reprovação por faltas** por academia (Tarefa 117).
- **A regra de recálculo NÃO está em vigor** (você pediu para verificar). Corrigir uma nota só dispara a avaliação final se **ainda não existir** avaliação gravada; registrar ou corrigir **faltas não dispara nada**; depois de gravada, a avaliação **nunca é recalculada** (documento da Tarefa 117 diz isso expressamente).
- [x] **Zerar por faltas só lê como 0; não altera a nota registrada** (verificado em `main` @ `ffc13e2`). O zero é aplicado num mapa em memória (`AplicarZeroPorFaltas`, em `internal/handlers/apoio/avaliacoes.go`, chamado por `CalcularResultadoMateriasAvaliacaoFinal`), montado a cada cálculo por um `SELECT` em `projection_notas`. A soma de faltas é só leitura. Só `Estudante.RegistrarNota` e `Estudante.CorrigirNota` escrevem em `projection_notas`, e só por ação explícita. O zero fica registrado no resultado (`notas_zeradas_por_faltas`), nunca na nota. **Falta um teste que prove isso:** hoje nenhum teste afirma que a nota registrada continua intacta.
- **Código morto da avaliação final manual:** `RegistrarAvaliacaoFinal`, `RegistrarAvaliacaoFinalBatch`, `RegistrarAvaliacaoFinalBatchAsync` e o tipo de job `registrar_avaliacao_final_batch` não têm rota nem worker (já apontado no item 3.1 do `Manual avaliacao final ensino superior.md`). O `RegistrarAvaliacaoFinal` calcula a nota sem aplicar a regra de faltas. **Decisão: eliminar, sem suporte a legado.**

**Registro de notas e faltas**
- Lançar, corrigir e remover: **só o professor vinculado** à turma+disciplina. Academia e secretário apenas consultam. Os caminhos de escrita da academia (inclusive `/async`) são removidos ou fechados.
- Cada nota/falta guarda **quem lançou**. Se o professor sai, a academia/secretário reatribui o vínculo e o novo professor passa a poder corrigir.

**Recálculo da avaliação final ✅ (implementado; decisões de 2026-12-18)**
- **Vale para o ensino escolar e para o superior** (o mesmo código; no superior o que volta é o semestre e o ano superior, e as turmas não são tocadas).
- O recálculo é **refazer tudo, como no primeiro cálculo da avaliação final**: a cadeia de avaliações é refeita pelas regras (a regra raiz e, enquanto reprovar, a que se aplica à reprovação anterior, como o exame de recurso, desde que a nota que a desperta exista). Se o resultado novo basta para passar, o estudante fica **aprovado direto** e um exame de recurso que já existia é anulado; se obriga ao exame de recurso, o estudante é **colocado lá**.
- Se o **aprovado/reprovado mudar**, o estudante volta ao estado anterior à progressão (ano, semestre, estado e turmas de origem) e a progressão nova é aplicada. Um único evento `AvaliacaoFinalRecalculada` troca a cadeia (guarda as avaliações anteriores, as novas, o motivo e o autor); os eventos antigos ficam no ledger.
- Nota lançada, corrigida ou **removida** → o resultado final é **recalculado**.
- Falta adicionada, alterada ou removida → recalcula **somente se a academia ativou a reprovação por faltas**.
- Só recalcula **enquanto o ano letivo do registro está em andamento** para a academia (`FinalizarAnoLetivoAcademia` ainda não aconteceu). Depois, o resultado fica fechado.
- Como o ledger é imutável, o recálculo grava um **novo evento** com valor anterior, novo valor e motivo. Dois professores ao mesmo tempo: o resultado reflete sempre os dados atuais.
- O recálculo **nunca grava nota**. A nota zerada por faltas continua sendo só leitura em memória: o evento de recálculo guarda o resultado novo e o motivo, e as notas registradas ficam como o professor lançou. Se as faltas deixarem de ultrapassar o limite, o recálculo volta a usar a nota original.

**Entregas**
- [x] ✅ Rotas de professor para lançar/corrigir/remover notas e faltas (inclusive em lote)
- [x] ✅ Escrita da academia/secretário nessas rotas removida
- [x] ✅ Autor registrado em cada nota/falta
- [x] ✅ Remover nota e falta: eventos `NotaRemovida` e `FaltaRemovida` (o evento original fica no ledger), com motivo e autor
- [x] ✅ Recálculo ao lançar, corrigir ou remover nota e ao lançar, corrigir ou remover falta, dentro do ano letivo, com evento de histórico (`AvaliacaoFinalRecalculada`, valor anterior, novo e motivo), para o escolar e o superior; fila durável e worker que espera as projeções
- [x] ✅ Testes: escolar (aprovado → reprovado → recurso → aprovado direto → recurso reprovado → remover a nota do recurso), faltas corrigidas e removidas, superior; idempotência; reconstrução das projeções a partir do ledger; estado do agregado recarregado do ledger
- [x] ✅ Teste de integração: com o limite de faltas excedido, o cálculo usa 0, mas `projection_notas` (nota, version, event_id, valor_anterior) e a contagem de eventos `NotasRegistradas`/`NotaCorrigida` no `spuri_ledger` ficam idênticos antes e depois; ao subir o limite, o cálculo volta a usar a nota original; provado por mutação
- [x] ✅ Mesmo teste depois do recálculo (faltas corrigidas e removidas): as notas registradas ficam idênticas
- [x] ✅ Eliminar o código morto da avaliação final manual, sem substituto (sem rota 410, sem stub, sem alias): `RegistrarAvaliacaoFinal` e `validarNotasParaAprovacao`; `RegistrarAvaliacaoFinalBatch`; `RegistrarAvaliacaoFinalBatchAsync`; `JobTypeRegistrarAvaliacaoFinalBatch`; `getRegraAvaliacaoFinal`; `carregarNotasFormula`
- [x] ✅ Prova de que nada mudou para quem usa a API depois da eliminação: lista de rotas registrada idêntica antes e depois (370 rotas); `go build`, `go vet` e `go test ./...` limpos, salvo a falha antiga de `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao`
- [x] ✅ Atualizar o `Manual avaliacao final ensino superior.md`: marcar como removido
- [x] ✅ Front-end: telas do professor (lançar por tabela e por planilha, corrigir, remover); academia só consulta (Tarefa 56)
- [x] ✅ Documentação da API atualizada (versão 8.0.0)
- [x] ✅ Correção de defeitos antigos encontrados: `GET /professor/turmas` respondia 500; `projection_avaliacao_final` só aceitava uma avaliação por estudante e ano letivo (impedia a cadeia normal → exame de recurso; migração 160)

**Achados e decisões de implementação (2026-12-19)**
- O professor continua podendo corrigir notas e faltas de um estudante que **já saiu da turma** por aprovação: o vínculo vale também para quem **esteve** na turma durante o ano letivo do registro (histórico da turma).
- A turma de destino da progressão não ficava gravada: o recálculo usa as turmas de origem guardadas na avaliação (`codigos_turmas_removidas`) e grava no evento as turmas a restaurar e a esvaziar.
- Falta que muda o resultado só tem efeito se a academia ativou a reprovação por faltas; sem ela o recálculo refaz o mesmo resultado e não grava evento.
- Lançar falta **nova** de um ano já encerrado para o estudante (que mudou de ano) segue recusado pela regra antiga ("estudante está no ano acadêmico X, fora da matéria"); corrigir e remover continuam valendo.
- A leitura do recálculo espera as projeções de notas e faltas alcançarem o ledger (fila `recalculo_avaliacao_final_pendente`, worker a cada 3 s; depois de 2 minutos processa mesmo assim).
- O **lançamento em massa por planilha Excel foi mantido e passou da academia para o professor** (decisão de 2026-12-19): `/professor/lancar-notas` e `/professor/lancar-faltas`, com o modelo preparado para as turmas e matérias dos vínculos dele (`GET /professor/sumarios` para o sumário opcional das faltas). A academia deixou de ter essas páginas. Além da planilha, o professor lança por tabela na própria turma.

---


### Parte 3 — Avaliação final do ensino superior fixa no código ✅   *(antiga Parte 14 do Plano 1)*

**Estado:** Implementado ✅ em 2026-12-23 (back-end Tarefa 157, API 9.0.0; front-end Tarefa 61; marcada como implementada em 2026-12-27 por decisão do dono do produto: a base está criada) · **Depende de:** Parte 2 do Plano 1 e Parte 2 deste plano (antiga 13)

**Já existe:** o modelo do **escolar já é fixo** (`regraAvaliacaoFinalEscolarFixa`). O **superior é configurável** pela academia (`POST/PUT/DELETE /academia/avaliacao-final/regras` com fórmula, e `/academia/categorias-nota`); há um manual em `docs/`. O código morto do registro manual da avaliação final (`RegistrarAvaliacaoFinal` e afins) **sai na Parte 2 deste plano (antiga 13)**; aqui só sobram as rotas e a lógica de regras configuráveis (`avaliacao_final_regras.go`, incluindo `getRegraAvaliacaoFinalPorID`).

**Adiantado pela Tarefa 148 (back) e Tarefa 52 (front), fora do plano (urgência: demonstração gratuita a uma instituição de ensino superior):** o **novo modelo** já tem suporte. Cada instituição envia um **guia de avaliação final em PDF** (só leitura, versionado, tabela `guias_avaliacao_final`, rotas em `/academia/avaliacao-final/guia` e `/dominis/avaliacao-final/guias`; páginas "Avaliações Finais" e "Guias de avaliação final"), e o Guia de Configuração do superior **já não tem** os passos de categorias de nota e de regras. **Pendente para esta Parte (a próxima tarefa a implementar, junto da Parte 2):** remover **todo** o código da configuração por academia: rotas `POST/PUT/DELETE /academia/avaliacao-final/regras`, `GET /academia/avaliacao-final/regras`, `/academia/categorias-nota` (e as `async`), `avaliacao_final_regras.go`, os campos `categorias-superiores` e `regras-superiores` de `GET /academia/configuracao-status`, as permissões `avaliacoes.configurar` que só serviam a isso, as páginas `/configuracoes/regras-avaliacao-final` e `/configuracoes/categorias-nota` do front e o manual em `docs/`.

**Regras**
- A estrutura atual vira **só a base**: o contrato do que um mecanismo recebe e devolve. Deixa de ser configurável.
- Cada academia de ensino superior tem **seu mecanismo no código**, ligado à academia por identificador estável. Removem-se as rotas e telas de configuração do superior.
- Academia superior **sem mecanismo**: o recurso fica **desabilitado** e a avaliação final **não é calculada** (nunca um padrão silencioso). Enquanto uma academia de ensino superior estiver com o recurso desabilitado: (a) os **administradores** recebem **aviso** (alerta que persiste, não só uma vez, e a lista de academias superiores sem mecanismo fica visível a eles); (b) a **própria academia** é avisada de que o recurso está desabilitado, com texto genérico e **sem detalhes da tecnologia do Spuri** (ex.: "Avaliação final indisponível no momento"; regra 10).
- **A primeira instituição real é de ensino superior e entra em janeiro de 2027; hoje nenhuma instituição está ativa.** O melhor é fazer esta Parte **antes** de ela começar a usar o sistema: só existem dados de demonstração e teste, e a remoção é quase só código. Mesmo assim vale a regra 23. Ordem da tarefa: **(1)** ler do banco de produção o que existe de configuração e de categorias (dado de demonstração, a preservar até a remoção); **(2)** escrever o mecanismo da instituição no código a partir da **guia dela**; **(3)** provar com testes que ele calcula como a guia manda e, onde houver avaliações de demonstração já calculadas, que o cálculo não muda em silêncio; **(4)** publicar o mecanismo e só então **remover** as rotas, as telas e, por último, as tabelas de configuração, em entregas separadas. Academia superior nova só tem avaliação final depois que o mecanismo dela for implementado e publicado (consequência de fixar tudo no código).
- **Categorias de nota do superior (`/configuracoes/categorias-nota`): decisão de 2026-12-15, a estrutura se mantém e as categorias viram fixas no código.** A base fixa vale para **todos os semestres** do ensino superior angolano: **2 provas parcelares, 1 exame final e 1 exame de recurso** (**Prova Parcelar 1** `pp1`, **Prova Parcelar 2** `pp2`, **Exame Final** `exame_final`, **Exame de Recurso** `exame_recurso`). **Depois do exame de recurso**, cada instituição segue o seu próprio modelo de **provas de recuperação**, que o **mecanismo dela acrescenta como categorias adicionais**, conforme a guia. A página `/configuracoes/categorias-nota` e as rotas de **escrita** (`POST` e `DELETE`, e as `async`) saem; a **leitura** (`GET /academia/categorias-nota` e `GET /estudante/categorias-nota`) continua e passa a devolver as quatro fixas mais as adicionais do mecanismo, de modo que `NotasAcademia`, `NotasAdmin` e `NotasEstudante` seguem funcionando (função `categoriasSuperioresDoAno`). A regra de **anos acadêmicos** que hoje existe nas categorias (a constante `ANOS_COM_EXAME`) **deixa de valer para o superior**, porque as quatro se aplicam a todo semestre; no nível escolar ela continua como hoje. **Dados de demonstração e teste:** a tarefa confere os códigos que as notas existentes usam; se houver códigos diferentes de `pp1` e `pp2`, o mecanismo leva um **mapa dos antigos para os novos** aplicado na leitura (notas lançadas não se reescrevem, regra 23); se não houver, não há nada a mapear.
- **O envio da guia de avaliação final muda de lugar** (pedido de 2026-12-15): sai do **Guia de Configuração** (o passo "Enviar o guia de avaliação final", em `useAcademiaConfiguracaoStatus.ts`, e o campo `guia-avaliacao-final` de `GET /academia/configuracao-status`) e deixa de ficar embutido em `/avaliacoes/avaliacoes-finais`. Passa para uma **página própria** dentro de `/avaliacoes/` (sugestão de caminho: `/avaliacoes/guia-avaliacao-final`; a página dos administradores continua em `/avaliacoes/guias-avaliacao-final`), com o mesmo componente (`GuiaAvaliacaoFinalAcademia`), entrada na barra lateral e no manifesto de páginas (Parte 14) e o módulo e a permissão de hoje.
- O nível escolar não muda.

**Entregas**
- [x] Contrato do mecanismo e registro por academia
*O mecanismo de cada instituição (a começar pela primeira) **não é entrega desta Parte**: é uma tarefa própria, pequena, feita quando a instituição for integrada e a guia dela for entregue (decisão de 2026-12-27).*
- [x] Quatro categorias fixas (`pp1`, `pp2`, `exame_final`, `exame_recurso`) mais as adicionais do mecanismo (recuperações); leitura mantida; escrita e página removidas; mapa de códigos antigos só se houver notas de demonstração com outros códigos
- [x] Página própria da guia de avaliação final; passo e campo removidos do Guia de Configuração e do `configuracao-status` (remoção de campo: versão MAJOR da API, junto dos campos obsoletos já marcados)
- [x] Rotas de configuração do superior removidas
- [x] Aviso aos administradores e à academia (texto genérico) enquanto o recurso estiver desabilitado
- [x] Front-end: telas de configuração removidas
- [x] Documentação da API atualizada

**Como entra cada academia:** sempre que uma instituição de ensino superior for integrada, **você entrega as regras de avaliação dela** e isso habilita o recurso (cada mecanismo é uma tarefa pequena). A entrada pendente agora é a da **primeira instituição**: você me entrega a guia de avaliação dela (a configuração que existir no banco é só de demonstração).

**Como ficou (2026-12-23)**
- O mecanismo é um ficheiro em `internal/avaliacaosuperior` que chama `Registrar(codigo_academia, …)`. Se a guia pedir uma conta que as fórmulas não exprimem, a tarefa do mecanismo alarga o contrato.
- A configuração foi removida **antes** do mecanismo (mudança de ordem aprovada em 2026-12-23). Não há notas em produção, por isso não há mapa de códigos antigos.
- As tabelas `projection_regras_avaliacao_final` e `projection_categorias_nota` **ficam** (sem escrita); apagá-las é uma entrega separada.
- `avaliacoes.configurar` fica só para o envio da guia.


### Parte 35 — Limite de faltas sem teto e passo opcional no Guia ✅   *(criada em 2026-12-22)*

**Estado:** Implementado ✅ em 2026-12-23 (back-end Tarefa 157, migration 163; front-end Tarefa 61) · **Depende de:** Tarefa 117 (feita)

**Já existe (conferido em 2026-12-22):** o teto de **500** está em quatro lugares: `MaxLimiteFaltasPorPeriodo` (`internal/cadastros/faltas_configuracao.go`), o `CHECK` da migration 130, `LIMITE_MAX` (`ConfiguracaoFaltas.tsx`) e a `Documentação da API.md`. A página `/faltas/configuracoes` já define o limite e a reprovação por faltas. O Guia de Configuração (`useAcademiaConfiguracaoStatus.ts`) **não tem** esse passo, e cada passo só abre quando todos os anteriores estão concluídos.

**Regras**
- **A academia escolhe o limite:** sai o teto de 500. Continua obrigatório ser um inteiro a partir de 1; um número maior do que a coluna suporta recebe `400`, nunca `500`. O limite de 500 estudantes da demonstração é outra coisa e não muda.
- **Novo passo, logo depois de "Definir ano letivo":** "Configurar o limite de faltas", com o selo **Opcional**, para definir o limite por período (trimestre ou semestre, conforme a academia) e a reprovação por faltas. Leva a `/faltas/configuracoes`.
- **O passo opcional não bloqueia os seguintes**, não conta no "X de Y passos", nunca é o "Próximo passo" e fica marcado como concluído quando há limite definido.
- O estado do passo vem do servidor (`GET /academia/configuracao-status`), como os outros. Com o módulo Gestão Acadêmica inativo, vale o bloqueio que a página já tem.

**Entregas**
- [x] Migration nova que troca o `CHECK` por "a partir de 1"; validação e testes no back-end
- [x] Tela sem teto e `Documentação da API.md`
- [x] Passo opcional no `configuracao-status`, no Guia e no resumo do painel, com teste de que não bloqueia os seguintes

**Como ficou (2026-12-23):** o máximo aceito é o da coluna (`2147483647`).

---


### Parte 32 — Mostrar o recálculo da avaliação final nas telas ✅   *(criada em 2026-12-20)*

**Estado:** Implementado ✅ em 2026-12-23 (back-end Tarefa 157; front-end Tarefa 61) · **Depende de:** Parte 2 (feita) · **Convém depois da Parte 3**, porque as telas de avaliação do superior mudam com ela e não vale a pena mexer nelas duas vezes

**Já existe (Parte 2, Tarefa 152):** quando uma nota ou falta muda, a avaliação final é refeita sozinha e a API **já devolve** em cada avaliação os campos `recalculada_em`, `nota_final_anterior`, `aprovado_anterior` e `motivo_recalculo` (em `GET /avaliacoes`, `/aprovacoes`, `/reprovacoes` e `/avaliacoes-estudante/:codigo`). **Nenhuma tela mostra esses campos.** O professor só vê a mensagem "a avaliação final é recalculada" ao gravar. Quem consulta a avaliação (academia, secretário, estudante, encarregado) não tem como saber que o resultado mudou nem por quê.

**Regras**
- Toda avaliação que foi recalculada mostra, **junto do resultado**, um selo "Recalculada" com a data e uma linha "Antes: *aprovado/reprovado*, nota *X*. Agora: *aprovado/reprovado*, nota *Y*", mais o motivo (`motivo_recalculo`) em texto legível. Avaliação nunca recalculada não mostra nada disso.
- Vale para o **escolar e o superior**, e para todos os perfis que já veem a avaliação final: academia, secretário (com a permissão que já tem), professor da turma, estudante e encarregado do educando. Cada perfil continua vendo só o que já via; esta Parte não abre dado novo.
- Quando o resultado **mudou de aprovado para reprovado (ou o contrário)**, o selo fica em destaque (a progressão do estudante também mudou) e a tela do estudante mostra o aviso "O seu resultado foi atualizado porque uma nota ou falta foi alterada". Quando só a nota mudou e o resultado é o mesmo, o selo é discreto.
- A **lista de avaliações** ganha o filtro "Só recalculadas" e a coluna/ícone do selo; a exportação, se existir, leva a nota anterior e o motivo.
- Se o exame de recurso foi **anulado** pelo recálculo (o estudante passou direto), a tela explica "O exame de recurso deixou de ser necessário" em vez de apenas sumir. Isso pede da API a lista das avaliações anuladas ou o motivo no registro da avaliação que ficou; **a decidir na Tarefa** (a opção mais simples é gravar no `motivo_recalculo` a frase pronta, o que já acontece: o motivo descreve a cadeia anterior e a nova).
- O recálculo é feito em segundos, em segundo plano: a tela mostra "Avaliação final em atualização…" quando houver recálculo pendente do estudante (**sugestão**: um campo `recalculo_pendente` na consulta de avaliações do estudante, lido de `recalculo_avaliacao_final_pendente`). Pode ser cortada se a atualização automática da tela bastar.
- Textos pelo glossário da Parte 12 (Disciplina e Cadeira; sistema de gestão); sem preço e sem dado de outra academia (regras 21 e 22).

**Entregas**
- [x] Componente único do selo e do "antes e depois", usado por todas as telas de avaliação
- [ ] Telas: avaliações da academia, aprovações, reprovações, avaliações do estudante (academia e área do estudante), área do encarregado, e a consulta do professor **Feito onde há tela: academia, administrador, estudante e encarregado (que usa a tela do estudante). Não existem telas de aprovações, reprovações, avaliações de um estudante pela academia, nem consulta de avaliação do professor; nada novo foi aberto.**
- [x] Aviso ao estudante quando o resultado mudou; filtro "Só recalculadas"
- [x] Campo opcional `recalculo_pendente` na API (se mantido) e documentação da API atualizada
- [x] Testes de tela (com e sem recálculo; mudou o resultado e não mudou) e de API (o campo novo)
- [ ] Texto da página "Ajuda" (Parte 26) sobre o recálculo, quando a Parte 26 existir

**Como ficou (2026-12-23)**
- `motivo_recalculo` passou a separar `antes:` e `agora:`, e a API devolve `avaliacoes_anuladas`. Motivos antigos aparecem como texto.
- Não há exportação de avaliações, por isso nada a acrescentar nela.
- O texto da «Ajuda» espera a Parte 26.

---

# Fase 2 — Urgências e fundações do painel

*Cache, termos, acesso por vínculo e navegação: o que toda tela nova deve já usar.*


### Parte 11 — Cache do painel com invalidação por aviso do servidor   *(urgente)*

**Estado:** Pendente · **Depende de:** nada (mexe em `src/lib/api/` do front-end e em pontos novos do back-end) · **Urgência:** pedido de 2026-12-15, urgente por causa da primeira instituição real, que entra em janeiro de 2027. O NeonDB (plano gratuito: 100 horas de computação por mês e suspensão após 5 minutos parado) é o recurso que mais encarece cada consulta repetida.

**Já existe (conferido em 2026-12-15, front-end `main` @ `165a8b9`):** nenhum cache de dados. Cada abertura de página chama a API de novo; o `package.json` não tem SWR nem React Query, e o armazenamento do navegador só guarda rascunhos de formulário (`massaDraft`, `notasDraft`, `faltasDraft`) e o tema. No back-end, nenhuma resposta traz validador (`ETag`) nem versão de dado.

**Conferido de novo em 2026-12-22 (front-end `main` @ `52ade5b`):** o canal central **já existe em boa parte**: `lib/api/client.ts` (`api.get/post/…` e `fetchApiBlob`) e os serviços por área, que os componentes importam (ex.: `consultasService.listarEstudantes`). Ficam **fora** dele: `TurmasPainel.tsx` (linha 103), `NotificationDropdown.tsx` (linhas 254 e 314), `testes/PageContent.tsx` (linha 656) e `estudantes/cadastrar/massaApi.ts` (usa `api` fora de `lib/api/`). `lib/utils/email.ts` chama uma rota do próprio Next e fica como está.

**O modelo da sua ideia:** chama-se **cache com invalidação por eventos** (*event-driven cache invalidation*, ou *push invalidation*): o front-end guarda a resposta junto de uma **versão**, e **só volta a perguntar quando o servidor avisa que a versão mudou**. A versão "de rede" do mesmo princípio é o **cache condicional** (`ETag` + `If-None-Match`, resposta `304`): ela ainda faz a pergunta, mas o servidor responde pela versão, sem tocar no banco. As duas se combinam (regra 4).

**Regras**
1. **A unidade é a chave de dados, não o usuário.** Exemplo: `academia:{código}:estudantes`, `estudante:{código}`, `academia:{código}:cobrancas`, `usuario:{id}:perfil`. Quando a secretária cadastra um estudante, **todos** os que enxergam a lista da academia (a conta da academia, as outras secretárias) precisam ser avisados; "por usuário" não basta, porque o dado é compartilhado. O cache em si continua sendo **por usuário** (cada navegador guarda o que aquele usuário consultou).
2. **O servidor mantém um contador de versão por chave, em memória** (zero consulta ao banco para saber se algo mudou). **Toda escrita que muda um dado consultável sobe o contador das chaves que afeta**, venha ela de uma ação do usuário, de um webhook de pagamento, da reconciliação, de uma tarefa agendada ou de uma expiração por data.
3. **Regra 24 (nova): toda rota de escrita (`POST`, `PUT`, `PATCH`, `DELETE`, inclusive `/async`) declara as chaves que invalida**, no mesmo lugar em que já declara o módulo (regra 11). Um teste-guarda reprova a rota de escrita sem declaração, como já ocorre com o módulo. É isso que impede o cache velho silencioso.
4. **Como o aviso chega ao navegador** (a tarefa mede e decide; ordem de preferência): (a) um canal de eventos do servidor para o navegador (*Server-Sent Events*) que só carrega as chaves alteradas, sem consultar o banco; (b) a versão das chaves vai também num cabeçalho de **toda** resposta da API, e o front confere ao voltar para a aba e ao navegar; (c) consulta leve de versões (respondida da memória) a cada intervalo e ao focar a janela. Sem canal de aviso, o cache nunca vê a mudança feita por outra pessoa; por isso o canal faz parte da Parte, não é opcional. Quem fez a escrita atualiza as próprias chaves na hora, pela resposta da escrita.
5. **Preguiça:** o aviso só marca a chave como velha. A consulta ao servidor acontece **quando alguém abre a tela que precisa dela**, nunca para telas que ninguém abriu.
6. **Reinício e mais de uma instância:** os contadores vivem na memória, então o servidor guarda um **identificador de arranque**; quando ele muda (deploy, reinício, Render acordando), o front revalida cada chave uma vez e segue. É seguro por construção. Com **uma só instância** (o caso hoje) os contadores bastam; se um dia houver duas, é preciso um canal compartilhado entre elas (**a confirmar**, ver "o que preciso receber").
7. **Mudanças que acontecem sozinhas com o tempo não passam por uma escrita**, e o cache não as vê: o módulo que "desativa por data, sem ação de ninguém" (`internal/modulos/servico.go`), a mensalidade que muda de situação com o mês. Todo dado que depende do relógio chega com o instante até o qual vale (`valido_ate`), e o front não o usa depois disso; ou o servidor agenda o aviso para aquele instante.
8. **O servidor continua decidindo (regra 1).** O cache só evita ler de novo; nunca autoriza nada. Limites (ex.: limite de estudantes), preços e permissões são conferidos pelo servidor **no momento da ação**. Uma resposta `403` ou `409` invalida a chave envolvida e a tela se refaz.
9. **Segurança e validade do que fica no navegador** (escolas usam computadores compartilhados): o cache é **por usuário e por sessão**, guardado no armazenamento do navegador (IndexedDB), e **vale no máximo até ao fim da sessão de login** (o `exp` do token, fonte única; hoje 24 horas por omissão). O navegador não apaga isto sozinho: o front-end grava `expira_em` em cada entrada, confere ao abrir e antes de cada leitura, e apaga ao expirar, ao sair, ao receber `401`, ao trocar de usuário ou de senha e ao mudarem as permissões. **Nunca** guarda segredos, tokens, credenciais, o conteúdo de documentos nem PDFs. Com o navegador fechado os dados ficam no disco até à próxima abertura; por isso as entradas são **cifradas com uma chave da sessão**, entregue pelo servidor e mantida só em memória, e uma sessão expirada deixa-as ilegíveis (sugestão). A validade é um **teto**: a invalidação por versão (regras 1 a 6) continua a valer.
10. **Ficam fora do cache:** o estado de um pagamento em andamento, 2FA e credenciais, e qualquer contagem que decide limite. Leem sempre do servidor.
11. **Não se cria cache de respostas no servidor** (a memória do Render é a mais cara): o servidor guarda só os contadores. Cache de dado estático e comum (por exemplo, o catálogo de módulos) é opcional e decidido na tarefa.
12. **Medir antes e depois:** número de consultas ao banco por tela e horas de computação do NeonDB. Critério de aceite: abrir de novo uma lista já consultada, sem escrita no meio, **não chama a API**; depois de uma escrita feita por **outro** usuário, a lista se atualiza sozinha na próxima abertura.

**Etapas** *(nesta ordem; cada uma cabe numa tarefa)*

**11-1 — Canal único de requisições (front-end).** Pode começar já; **não muda o comportamento**.
- Toda requisição ao back-end (leitura, escrita, arquivo e fluxo de eventos) passa por **uma só função** em `src/lib/api/`, que trata endereço, token, educando escolhido, erros e sessão. Os serviços por área usam-na.
- O componente **pede o dado e espera a resposta**, sem saber se veio da API ou do cache. Não monta URL, não chama `fetch` e não passa token.
- A leitura já nasce identificada por uma **chave** (recurso, filtros, usuário e educando), que a 11-4 usa sem tocar nos componentes.
- Quem precisa de dado fresco (botão "Atualizar") pede-o por uma opção da mesma função.
- Teste-guarda: o build reprova `fetch` ou `api.` fora de `src/lib/api/`.
- [ ] Função única e serviços a usá-la · [ ] Os pontos de fora movidos para o canal · [ ] Teste-guarda e `CLAUDE.md` do front-end

**11-2 — Chaves e versões (back-end).** Depende de: nada.
- [ ] Registro das chaves de dados e contadores em memória, com identificador de arranque
- [ ] Declaração das chaves em toda rota de escrita, mais webhooks e tarefas, e teste-guarda (regra 24)

**11-3 — Aviso ao front-end.** Depende de: 11-1 e 11-2.
- [ ] Canal de aviso (e o cabeçalho de versões como reserva)

**11-4 — Cache no canal único (front-end).** Depende de: 11-1, 11-2 e 11-3. **Não se liga o cache antes do aviso**, senão mostra dado velho.
- [ ] Chave, versão, validade igual à da sessão de login, limpeza (regra 9) e cifra; o que a regra 10 exclui lê sempre do servidor

**11-5 — Dados que mudam com o tempo.** Depende de: 11-4.
- [ ] Datas de validade (`valido_ate`) nos dados que dependem do relógio

**11-6 — Prova e medição.** Depende de: 11-4 e 11-5.
- [ ] Testes: escrita por outro usuário invalida; webhook e tarefa agendada invalidam; reinício revalida; sair e expirar a sessão apagam
- [ ] Medição das consultas ao banco por tela, antes (medir **antes da 11-4**) e depois
- [ ] Documentação da API atualizada e regra 24 no `CLAUDE.md` dos dois repositórios

---


### Parte 30 ✅ — Demonstração gratuita só para quem não paga   *(urgente; criada em 2026-12-18)*

**Estado:** Implementado ✅ (Tarefa 152 no back-end e 55 no front-end) · **Depende de:** Parte 9 do Plano 1 (módulos e assinaturas, feita). Registrada em 2026-12-18 a pedido do dono do produto.

**Regra, em uma linha:** se a academia tem **plano ou módulo pago em curso**, ela **não pode pedir a demonstração gratuita**. Simples assim.

**Já existe (conferido em 2026-12-18, back-end `main` @ `8e8f8f2` e front-end `main` @ `87ac444`):** `AtivarDemonstracao` (`internal/modulos/servico.go`) confere **duas coisas**: se a academia está ativa e se ela **já teve** uma demonstração (uma só por academia, para sempre), tudo dentro de uma trava (`comTrava`, `pg_advisory_xact_lock` por academia). **Não olha os períodos pagos.** O botão "Experimentar grátis" em `/assinatura` (`MinhaAssinaturaPainel.tsx`) aparece quando o servidor devolve `demonstracao.disponivel` em `GET /academia/modulos`, que hoje é só `!usada` (`assinaturas_handlers.go`, linha 126); o front-end não tem regra própria. Resultado: uma academia que nunca usou a demonstração e já paga um módulo vê o botão e consegue ativá-la, e os períodos de demonstração e pago passam a conviver no mesmo módulo (o estado de um módulo mostra um só período, o último vigente na ordem lida).

**Regras**
- **Plano ou módulo pago em curso** = existe período **vigente** (início ≤ agora < fim, não cancelado) de **qualquer módulo** cuja origem **não** seja `demonstracao` (compra pela plataforma ou atribuição manual). Período pago **vencido ou cancelado não conta**: a academia que parou de pagar pode, se ainda não usou a demonstração, pedi-la.
- No **servidor** (regra 1): `POST /academia/modulos/demonstracao` recusa com **409** e um `code` estável (por exemplo `demonstracao_indisponivel_com_plano_pago`), com mensagem clara, e `demonstracao.disponivel` passa a ser `false` enquanto houver plano ou módulo pago em curso (assim o botão some sem mudar o front-end). A conferência entra **dentro da trava que já existe** (`comTrava`), junto da conferência de "já usada"; a confirmação de um pagamento que cria período pago deve **tomar a mesma trava**, para uma compra no meio do pedido não passar as duas.
- **Ordem inversa:** se a academia está **em demonstração** e compra um módulo, vale o que já existe na Parte 9 (o pago **substitui** a demonstração desse módulo). Esta Parte não muda isso; só confere, com teste, que a demonstração **não volta** depois.
- No **front-end**: como o botão já segue `demonstracao.disponivel`, **não há mudança de tela obrigatória**; só conferir que o aviso "demonstração já usada" não aparece para quem simplesmente já paga (hoje ele depende de `usada`), e tratar o `409` com a mensagem do servidor. O texto da landing não muda (ela fala da demonstração em geral).
- Conferir o que acontece com a academia **que já está** com demonstração e plano pago ao mesmo tempo (se existir alguma): a tarefa lista os casos antes de decidir se há correção de dados.

**Entregas**
- [x] Back-end: a regra e o `code` (`demonstracao_indisponivel_com_plano_pago`) na ativação da demonstração, dentro da trava, e a linha na `Documentação da API.md` (7.6.0) (Tarefa 152)
- [x] Testes de integração (PostgreSQL real): academia sem nada pode; com módulo pago vigente não pode (plataforma e manual, qualquer módulo); com pago vencido ou cancelado pode; já usou a demonstração não pode; a demonstração não volta depois da compra; dois pedidos ao mesmo tempo; compra e pedido simultâneos; o `Ativar` espera a trava da demonstração (Tarefa 152, `DemonstracaoParte30…`, com reversão: sem a trava o teste de concorrência falha na 1ª rodada)
- [x] Front-end: aviso para quem já paga (não aparece "já usada") e tratamento do `409` (Tarefa 56)
- [x] `CLAUDE.md` do back-end (a regra) e Plano 1, Parte 9 (uma linha)

**Resultado (Tarefa 152, 2026-12-19).** `demonstracao` em `GET /academia/modulos` ganhou `plano_pago_em_curso` e `motivo_indisponivel` (`ja_usada` | `plano_pago_em_curso` | `""`); `disponivel = !usada && !plano_pago`. Se a academia já usou **e** paga, vale `ja_usada` (o fato mais específico). O `Ativar` (confirmação de pagamento) passou a tomar também a trava `demonstracao:<codigo>`; as travas são tomadas em ordem alfabética, sem risco de deadlock. **Academias que já estão com demonstração e plano pago ao mesmo tempo:** não há correção de dados nesta tarefa (não tenho acesso ao banco de produção); a consulta de leitura para listá-las está no documento da tarefa. Sem migration.

---

### Parte 12 — Terminologia e textos do sistema ✅

**Estado:** Implementado ✅ em 2026-12-22 (back-end: Tarefa 154, API 8.1.0; front-end: Tarefa 57) · **Depende de:** nada · **Dica de ordem (cumprida):** vem cedo para que as telas novas já nasçam com os termos certos; mexe em muitos arquivos do front-end, então entra **uma tarefa por vez** no front-end.

**Como ficou:** um glossário único em cada repositório. **Back-end:** `internal/termos` aplicado pelos responders de erro, pelo catálogo de permissões e pelas mensagens de sucesso, com o nível da academia da requisição (o secretário recebe o termo da academia dele). **Front-end:** `lib/termos.ts` e o hook `useTermos` (nível vindo do perfil; sem academia, "Disciplina/Cadeira"); a troca nas telas foi feita por *codemod* sobre a árvore do TypeScript (só texto visível: identificadores, rotas e dados interpolados não mudam). Teste-guarda nos dois repositórios. "Plataforma de gestão" não existia no back-end; no front-end saiu da landing, dos metadados, do JSON-LD, da imagem de compartilhamento e do `llms.txt`. A palavra "plataforma" sozinha **não** mudou (**a confirmar**, como o plano dizia). E-mails, SMS e PDFs: varredura do código não achou nenhum texto com os termos antigos. Foram removidas do `/assinatura` a frase citada (o prazo que se soma ao período em curso e a proteção do preço) e, em "Regras de cobrança", a frase "Se o preço mudar depois, o período já contratado não muda".

**Já existe (conferido em 2026-12-15):**
- "Plataforma de gestão acadêmica" aparece na landing (`LandingContent.tsx`, `LandingJsonLd.tsx`, `data/landing.ts`), no `page.tsx` (descrição e palavras-chave) e na imagem de compartilhamento (`opengraph-image.tsx`).
- No front-end há **164** ocorrências de "Matéria/matéria" em 19 arquivos `.tsx`; "Cadeira" não aparece em lugar nenhum e "Disciplina" aparece 8 vezes (a Tarefa 149 já usa "disciplina" no vínculo do professor).
- A frase "O período que contratar guarda o preço do momento do pedido. Se já tem um período pago em curso, o novo soma-se ao fim dele…" está em `src/components/paineis/ModuloAssinaturaPainel.tsx` (linha 268).

**Regras**
- **"Plataforma de gestão…" vira "sistema de gestão…"** em todo texto visível: landing, metadados, descrição para SEO/AEO/GEO (Tarefa 48), marcação estruturada (JSON-LD), imagem de compartilhamento, FAQ, e-mails e documentos. Só a expressão "plataforma de gestão" muda; o resto do texto fica (**a confirmar** se a palavra "plataforma" sozinha também deve sair). "Sistema de gestão escolar/acadêmica" é uma busca comum em português, então a troca não prejudica a descoberta.
- **"Matéria disciplinar" (e "matéria") vira "Disciplina"** para escolas e para estudantes do nível escolar, e **"Cadeira"** para o ensino superior. Vale **no front-end e em todo texto devolvido pela API** (mensagens de erro, e-mails, SMS, PDFs, guias). É só exibição: nomes de campo, rotas e identificadores (`materia`) **não mudam**, e o código interpreta como hoje. Plural: "Disciplinas" / "Cadeiras". As duas palavras são femininas, então os artigos não mudam.
- **O termo vem do nível da academia**, nunca fixo na tela. Onde não há academia no contexto (administradores), usar "Disciplina/Cadeira" (sugestão). Cuidado para não trocar "**material** de apoio" (Parte 6), que é outra coisa.
- **Remover do front-end das academias a frase citada acima.** O cliente não precisa saber disso: o preço já está protegido no servidor, então não há risco a avisar. Na mesma varredura, a tarefa lê todos os textos de `/assinatura` e retira o que explica regra interna sem ser necessário ao usuário (regra 10).
- **Teste-guarda (sugestão):** o build reprova se "matéria disciplinar" ou "plataforma de gestão" voltarem em texto visível (com lista de exceções para identificadores).

**Entregas**
- [x] "Sistema de gestão…" na landing, metadados, JSON-LD, imagem de compartilhamento e FAQ
- [x] "Disciplina" / "Cadeira" por nível da academia em todas as telas
- [x] Textos devolvidos pela API (mensagens, e-mails, SMS, PDFs) com o mesmo critério
- [x] Frase removida de `ModuloAssinaturaPainel.tsx` e textos de `/assinatura` revistos
- [x] Teste-guarda dos termos
- [x] `Documentação da API.md` e os dois `CLAUDE.md` (termos) atualizados

---


### Parte 13 — Acesso por período de vínculo e referência da academia em todo registro ✅

**Estado:** Implementado ✅ em 2026-12-22 (back-end: Tarefa 154, API 8.1.0, migration 161) · **Depende de:** nada · **Base de:** Parte 15, e do que mais consulta dados de pessoas

**Como ficou (decisões aprovadas em 2026-12-22):** histórico de vínculo de professor e secretário guardado (`vinculos_conta_academia`, com os períodos já existentes migrados); envoltório no `metadata` do ledger e em `auditoria_crud.envoltorio` (protegido pelo hash; as linhas antigas mantêm o hash); busca de encarregado conta só os educandos da academia que consulta; cobranças e documentos fiscais seguem visíveis à academia que os emitiu depois da saída do estudante (o controle de acesso passou a usar o histórico de vínculos); documentos do estudante só para a academia atual; **sem colunas novas** nas tabelas de notas, faltas e cobranças (já têm o código da academia; as demais partes ficam no envoltório). **O secretário tem o mesmo limite da academia** (pedido de 2026-12-22), provado por teste. Para as Partes 15, 19 e 22: `AcessoDaAcademiaAoEncarregado` e `AcessoDaAcademiaAConta` estão prontos em `internal/handlers/apoio/acesso_pessoas.go`. O mapa das rotas por estudante, medido de verdade, está no documento da Tarefa 154.

**Duas regras novas** (valem para os dois planos e entram na seção "Regras" do `CLAUDE.md` do back-end na primeira entrega desta Parte):

- **Regra 21 — Acesso por período de vínculo.** A academia só tem acesso direto aos dados de uma pessoa (estudante, encarregado, professor, secretário) **(a)** nos **intervalos de datas em que a pessoa esteve vinculada a ela** e **(b)** nas informações que a pessoa tem registradas **com o código dessa academia**. Fora disso, nem leitura. Vale para consulta, lista, exportação, auditoria e notificação. O servidor decide (regra 1). Os administradores da plataforma ficam fora desta regra por papel, mas as ações deles são auditadas.
- **Regra 22 — Todo fato registra a academia e as partes envolvidas.** Todo registro de um fato (evento do ledger, linha de `auditoria_crud`, cobrança, nota, falta, documento fiscal) leva o **código da academia** e a identificação de **cada pessoa envolvida** (quem agiu, sobre quem, e, quando existirem, o estudante, o encarregado, o professor e o secretário), **com o vínculo que ligava as partes naquele momento**. Assim, a auditoria mostra a relação entre todas as partes no ato.

**Já existe (conferido por leitura em 2026-12-15, back-end `main` @ `f42a677`):**
- A regra 21 existe **só para o estudante** (SEC-15, migration 136, tabela `projection_estudante_vinculos`): `AcessoAcademiaAoEstudante` devolve `SemAcesso`, `AcessoAnterior` (a academia já teve vínculo) ou `AcessoAtual`, e os eventos são filtrados pelos períodos (`FiltrarEventosPorPeriodos`). É aplicada no perfil e nos eventos do estudante (`estudante_handlers.go`), nas notas (`notas_handlers.go`), nas faltas (`faltas_handlers.go`), na avaliação final (`avaliacao_final_handler.go`), na listagem (academia atual **ou** já vinculada) e no reenvio de credenciais.
- **Não está escrita** como regra no `CLAUDE.md` nem nas regras transversais; a regra 2 ("nenhuma academia acessa dados de outra") não diz nada sobre períodos.
- O `metadata` do ledger guarda só `ator_id` e `ator_tipo` (`internal/db/repository.go`, linhas 654 e 655): **sem academia e sem as partes envolvidas**. Isso é a regra 22 por fazer.

**Mapa de lacunas (a conferir na primeira entrega; o que segue é o que a leitura já mostra):**
1. **Encarregado:** a relação com o educando (`projection_encarregado_educandos`) não tem academia nem período de academia; a ligação com a academia só existe **através do estudante**. A regra 21 precisa ser derivada dos períodos do estudante.
2. **Professor e secretário:** a conta tem uma única `codigo_academia` e o status; não há histórico de vínculo (um professor ou secretário desativado perde o rastro de quando esteve ali). A tarefa decide se guarda esse histórico (**a confirmar**); o secretário continua vinculado a **uma só** academia (decisão de 2026-12-15).
3. **Cobranças, documentos fiscais e arquivos:** filtram pelo `codigo_academia` da linha, **não** pelo período; é preciso decidir e provar o que a academia vê depois que o estudante sai.
4. **Rotas por código de estudante** fora de `AcessoAcademiaAoEstudante` (documentos, solicitações, serviços, cobranças) e **exportações e notificações**: a tarefa lista todas e aplica ou justifica.
5. **Eventos antigos do ledger não se reescrevem.** Os novos levam o envoltório da regra 22; os antigos ficam "sem referência" e o acesso a eles segue pelos períodos do estudante (como hoje).

**Regras de implementação**
- O envoltório da regra 22 é gravado no `metadata` do ledger e nas linhas de `auditoria_crud` (ator com papel, academia, sujeito, partes e identificador do vínculo, quando houver). Nas tabelas CRUD de fatos (notas, faltas, cobranças), as colunas faltantes entram **nulas** e são **preenchidas** onde o dado puder ser derivado do vínculo (a primeira instituição real entra em breve: nada se perde, regra 23).
- **Um teste-guarda por tipo de pessoa:** uma academia sem vínculo recebe `403`/`404` e uma com vínculo antigo só vê o que está dentro do período.
- Cada Parte futura que criar uma consulta de pessoa declara como aplica a regra 21 (entra no modelo de tarefa).

**Entregas**
- [x] Regras 21 e 22 escritas no `CLAUDE.md` e nas regras transversais do plano
- [x] Mapa completo das rotas e consultas, com a decisão de cada lacuna
- [x] Envoltório da regra 22 no ledger e na `auditoria_crud` (e nas colunas CRUD necessárias), com preenchimento do que for derivável
- [x] Aplicação da regra 21 ao encarregado, ao professor e ao secretário, e às lacunas 3 e 4
- [x] Testes-guarda (por tipo de pessoa) e testes de período
- [x] `Documentação da API.md` (versão) e `CLAUDE.md` atualizados

---


### Parte 14 ✅ — Navegação por manifesto de páginas e processos em etapas

**Estado:** Implementada ✅ (2026-12-22, Tarefas 155 no back-end e 58 no front-end, sobre `main` @ `b5e6918` e `584d003`). **Aguardam a sua decisão** (não bloqueiam): a **aprovação do agrupamento da barra lateral** (a proposta foi aplicada; trocar um item de grupo é uma linha em `lib/paginas.ts`) e **quais processos do inventário viram etapas** (ver "Entregas"). Detalhes em "Entregas" · **Depende de:** nada (só front-end e um contrato de leitura com o catálogo de permissões do back-end)

**Já existe (conferido em 2026-12-15, front-end `main` @ `165a8b9`):** o arquivo `src/lib/route-guards.ts` (544 linhas) já documenta, página a página, **quais tipos de usuário** abrem cada rota (`ROUTE_PERMISSIONS`), e `perfil-efetivo-regras.ts` tem `permissaoDaPagina` e `secretarioPodeAbrir`. **Mas a barra lateral não os usa como fonte**: o `AppSidebar.tsx` (743 linhas) repete as regras à mão, caso a caso (professor e encarregado só veem a própria área, secretários, professores, assinatura, academias, configurações do sistema…). São **duas fontes** que podem divergir, e foi assim que páginas ficaram visíveis para quem não podia abri-las.

**Regras**
- **Um único manifesto de páginas** (por exemplo `src/lib/paginas.ts`) com, para cada página: caminho, rótulo, grupo, **tipos de usuário** (efetivo e real), **permissão do secretário** (o identificador do catálogo do back-end), **módulo** que a protege, **nível da academia** (escolar ou superior) e se aparece na barra lateral. A **barra lateral, o `RouteGuard` e a rota inicial** são todos **derivados dele**; o `AppSidebar` perde as regras escritas à mão.
- **Professor e secretário só veem o que podem abrir**: pelo tipo da conta e, no secretário, pelas permissões que a academia lhe deu . Não se mostram páginas para o usuário clicar e receber o bloqueio.
- **O servidor continua decidindo (regra 1).** Esconder é conveniência. No servidor, o bloqueio do módulo inativo continua como na Parte 9 do Plano 1 (**ações bloqueadas, consulta liberada**) para o estado "em consulta"; passa a bloquear **também a consulta** no estado "oculto" (módulo nunca usado, em que não há o que consultar). **Isto muda a regra do front-end da Parte 9 do Plano 1**, que mantinha toda página visível com aviso: agora a página some quando o módulo nunca foi usado.
- **Teste-guarda:** o build reprova se existir um `page.tsx` sem entrada no manifesto, se a barra lateral e o guard divergirem para algum tipo de usuário, ou se a permissão citada não existir no catálogo de permissões do back-end (um arquivo de contrato gerado a partir de `internal/permissoes`).
- **Navegação progressiva = processos em etapas.** Todo processo com **muita informação** deixa de ser uma tela única e passa a ser um **passo a passo**: uma decisão por etapa, indicador de progresso, botões "Voltar" e "Avançar", cada etapa validada antes de avançar e uma **revisão final** antes de gravar. **Nenhum formulário usa modal** (hoje 27 arquivos do front-end usam).
- **Exemplo-guia: a configuração do provedor de pagamento (Finanças).** Hoje é uma tela só (`ProvedorPagamentoPainel.tsx`, 896 linhas) com a lista de provedores, o aviso "antes de configurar", o formulário de credenciais, o segredo do webhook e a rotação. Em etapas *(sugestão)*: **1.** escolher o provedor → **2.** o que preparar antes → **3.** credenciais → **4.** webhook (o segredo gerado e onde registrá-lo no provedor) → **5.** revisão e ativação. As etapas variam por provedor.
- **Regras do passo a passo:** um **componente único** de assistente, usado por todos os processos; a **etapa fica na rota**, então o botão "voltar" do navegador funciona; as escolhas não secretas ficam guardadas até concluir, e **credenciais e segredos nunca são guardados no navegador** (regra 5); **só se grava no servidor na confirmação final**, exceto uma etapa que por natureza já cria algo no servidor (como gerar o segredo do webhook), que vem **rotulada** e é idempotente; cada etapa é validada também no servidor (regra 1).
- **Candidatos além do provedor** *(a tarefa faz o inventário e você confirma)*: credenciais e regras fiscais da Facturação (`FacturacaoPainel.tsx`, 558 linhas), o Guia de Configuração inicial, a contratação de um módulo em `/assinatura`, o cadastro de academia por solicitação e os cadastros longos de pessoas.

**Pedidos seus de 2026-12-12 que esta Parte executa.** Conferi o front-end `main` @ `165a8b9` e nenhum está aplicado ainda (a tarefa confere de novo antes de começar, caso outro pacote já os tenha trazido):
- **Barra lateral e navegação agrupadas por contexto de módulo e recurso** *(esclarecido em 2026-12-15)*: as páginas deixam de estar como estão (soltas) e passam a ficar em **grupos do contexto a que pertencem**: um grupo para tudo que envolve Finanças; outro para Cursos; Turmas; Faltas; Notas; Comunicação; Facturação; Estudantes (com matrículas e encarregados dentro); e assim por diante. Cada grupo pertence a um módulo do catálogo (Gestão Acadêmica, Finanças, Facturação, Comunicação, Serviços e, depois, Comunidade). A tarefa **propõe o agrupamento página a página** (hoje a ligação rota→módulo vive em `lib/modulos/rotas.ts`) e você aprova.
- **Só aparece o que a academia pode usar** *(decisão de 2026-12-15)*. Cada módulo tem um de **três estados para cada academia**: **(1) ativo:** as páginas aparecem e tudo funciona; **(2) em consulta:** o módulo está inativo, mas a academia **já o contratou e tem dados gravados nele**; as páginas continuam aparecendo **só para consultar** (as ações ficam bloqueadas, com um aviso genérico e o botão para `/assinatura`); **(3) oculto:** a academia **nunca usou** o módulo; as páginas **não aparecem** (a existência delas fica oculta) e o **uso fica bloqueado**; quem abrir o endereço direto vê um bloqueio genérico com o botão para `/assinatura`. A `/assinatura` **sempre** aparece, é onde se vê e se contrata cada módulo.
- **Como o servidor sabe que há dados gravados** *(sugestão)*: um **marcador por academia e módulo**, gravado **uma vez**, na primeira escrita bem-sucedida dentro do módulo (como as ações só rodam com o módulo ativo, qualquer dado gravado implica que o módulo esteve ativo). Assim a decisão não consulta tabelas de dados a cada pedido (NeonDB). O servidor devolve ao front o estado dos módulos (`ativo`, `consulta` ou `oculto`), e o manifesto de páginas o usa; o estado entra no cache da Parte 11 e muda também por data (expiração do período). A demonstração conta como "já contratou" **(a confirmar)**.
- `/assinatura`: cards dos módulos clicáveis; botão para a subtela com as regras de cobrança dos módulos (sem detalhe de tecnologia, incluindo o excedente); "Mais estudantes (excedente)", "Histórico de períodos" e "Pedidos e pagamentos" viram botões para subtelas; a subtela do módulo mostra também os recursos dele.
- **Título de cada tela de módulo:** em `/assinatura/{módulo}`, por exemplo `/assinatura/gestao_academica`, o título passa de "Assinatura — Gestão Acadêmica" para "Assinatura — Módulo de Gestão Acadêmica" (hoje vem de `ModuloAssinaturaPainel.tsx`, linha 143).
- **Criar a página `/modulos`**, fora das configurações, com a gestão de módulos que hoje está em `/configuracoes/modulos-precos` (preços dos módulos, só para administradores) (**a confirmar** se mais alguma coisa entra nela).
- Todo botão "voltar" de subtela segue o modelo "← Voltar para estudantes" (contorno arredondado escuro).
- Cadastro de professores e secretários numa **subtela**, com checkboxes melhores, no lugar do modal.

**Entregas**
- [x] Manifesto único e leitura do catálogo de permissões do back-end (arquivo de contrato) **Feito (Tarefa 54):** `src/lib/paginas.ts` com as 82 páginas; o contrato é o arquivo gerado de `internal/permissoes` (`docs/Contratos/permissoes-do-secretario.json`, com teste que reprova se o catálogo mudar) copiado para `src/lib/permissoes-contrato.json`.
- [x] Barra lateral, `RouteGuard` e rota inicial derivados do manifesto **Feito (Tarefa 54).** Comparei com as regras antigas em 29 perfis: idêntico, exceto 4 divergências antigas corrigidas (o `RouteGuard` nem recebia o tipo real e as permissões; "Matérias Disciplinares" sem permissão do secretário; "Segurança" levava professor e encarregado a um redirecionamento; "Personalizar" aparecia para o encarregado com educando) e 15 páginas que caíam em "qualquer autenticado".
- [x] ✅ Barra lateral agrupada por contexto de módulo e recurso (proposta aprovada por você); estados do módulo (ativo, em consulta, oculto) com o marcador de uso gravado uma vez; bloqueio genérico no endereço direto **Feito.** Estados e bloqueio genérico (Tarefas 151 e 54). **Agrupamento (Tarefa 58, 2026-12-22):** dentro de cada seção os itens são grupos por contexto: Estudantes (Listar, Cadastrar, Credenciais, Solicitações, Matrícula), Professores, Cursos e Matérias (Cursos, Matérias, Sumários; o glossário da Parte 12 mostra "Cursos e Disciplinas" na escola e "Cursos e Cadeiras" no superior), Turmas, Notas (Notas, Categorias de nota), Faltas (Faltas, Limite de faltas), Avaliações (Avaliações Finais, Guias, Regras de avaliação) e Ano Letivo (Ano Letivo, Anos acadêmicos); em Configurações ficam só as gerais. A configuração de cada assunto saiu de Configurações para o grupo do assunto. Um grupo com um único subitem visível vira link direto ("Listar" sozinho fica com o nome do grupo). **A proposta aguarda a sua aprovação**; Encarregados entra no grupo Estudantes na Parte 15. **Textos de ajuda corrigidos:** cinco telas mandavam o utilizador para menus que o reagrupamento fez desaparecer ("Gerenciamento > Turmas", "Configurações", "Gerenciamento"); agora apontam para "Turmas", "Avaliações > Regras de avaliação" e "Cursos e {Disciplinas ou Cadeiras}". O atalho "Gerenciamento" do painel continua e aponta para `/gerenciamento` (redireciona para Turmas). Conferida em navegador (claro, escuro, celular, barra recolhida, hover e gaveta). Resto da entrada, como estava: **Desvio da sugestão:** não há marcador gravado; "em consulta" = a academia **já teve período do módulo** (qualquer origem, inclusive demonstração e cancelado) e "oculto" = **nunca teve**. É equivalente, porque toda ação exige módulo ativo, e dispensa migration e escrita extra. A consulta de módulo oculto é recusada no servidor, **exceto** `GET /academia/configuracao-status` (o guia inicial). **Falta:** a proposta de agrupamento da barra por contexto (hoje só há as seções por módulo da Tarefa 53) para você aprovar.
- [x] ✅ Componente único de passo a passo, com a etapa na rota e sem guardar segredos no navegador **Feito (Tarefas 54 e 57):** `Assistente` com a etapa na URL (`?etapa=`); segredos só em memória. **Teste dos segredos (Tarefa 58):** `ProvedorPagamentoPainel.test.tsx` percorre as etapas e a rotação e falha se um segredo aparecer na URL, em `localStorage`, `sessionStorage` ou cookie (provado: com um vazamento posto de propósito o teste falha). Confirmado também em navegador contra o servidor real.
- [x] ✅ Configuração do provedor de pagamento refeita em etapas e inventário dos outros processos candidatos **Feito (Tarefas 155 e 58).** **Criar:** 5 etapas (provedor, o que preparar, credenciais, webhook, revisão e ativação); **editar:** 4 (o provedor já está escolhido); **rotacionar o segredo:** 2 (o que acontece, gerar e registar, com confirmação de que tem acesso ao painel do provedor; o segredo só é gerado no botão final). Só se grava no clique final; na revisão os segredos aparecem como "Preenchido (não é mostrado)"; quando já há outro provedor ativo, trocar para o novo é uma caixa **desligada por defeito**. **Validação por etapa:** o catálogo do servidor passou a devolver o `prefixo` esperado (`GPO_`, `REF_`; API 8.2.0, Tarefa 155) e a etapa de credenciais avisa antes de avançar; o servidor continua a decidir. **Inventário (a confirmar por você):** (1) **Facturação** (credenciais do Ulemo e regras fiscais no mesmo ecrã, 561 linhas, 14 campos): **candidato claro**, em dois fluxos de 3 etapas; (2) **cadastro singular de estudante** (901 linhas, mas 8 campos): **sem evidência de que precise**, decidir olhando o ecrã; (3) **cadastro de academia pelo FPP** (164 linhas, 13 campos): fica como está, porque a Parte 27 ainda o altera; (4) **contratação em `/assinatura`**: já é sequencial (limite, preço, pagamento), não converter; (5) **Guia de Configuração inicial**: já é um guia por passos ("1 de 8 passos"), não converter. **A conversão dos candidatos fica aguardando a sua confirmação.**
- [x] Botão "voltar" padrão ("← Voltar para …") nas subtelas, título "Assinatura — Módulo de …" e a página `/modulos` **Feito na Tarefa 53** (conferido em 2026-12-18).
- [x] ✅ Testes-guarda (página sem entrada, divergência, permissão inexistente) e testes do passo a passo (etapa na rota, nenhum segredo guardado) **Feito (Tarefas 54 e 57):** página sem entrada, divergência barra × guard, permissão inexistente, estados do módulo, o componente de passo a passo (30 + 5 testes), o agrupamento da barra e o teste dos segredos. Mais: `lib/sem-dialogos-nativos.test.ts` (Parte 29) impede `alert`, `confirm` e `prompt`.
- [x] `CLAUDE.md` do front-end (manifesto como fonte única) **Feito (Tarefa 54).**
- [x] ✅ Correções depois do teste em uso **Feito (2026-12-23, Tarefa 62, só front-end, sobre `main` @ `50e2d2e`).** (1) **Gestão de Cobranças aparecia ao administrador**, mas a própria tela responde "indisponível para o administrador FPP" (acesso negado): o manifesto listava `admin` nas 4 páginas (`/financas/gestao-cobrancas` e as 3 subpáginas). Agora são só da academia: saem da barra e do acesso do administrador. **Auditoria no navegador**, página a página, por tipo (administrador, academia superior, escola, estudante): este era o **único** caso; os restantes sinais eram módulos não contratados, URLs antigas que redirecionam e o desenho de `/encarregado`. Novos testes: o caso concreto e um **guarda genérico** que lê as telas das páginas listadas ao administrador e falha se alguma o recusa (provado: falha com o defeito original). (2) **"Voltar" das etapas:** o botão de baixo passa a **"← Passo anterior"** e recua **no histórico** (antes acrescentava uma entrada por clique, de modo que o "voltar" do navegador reentrava na etapa de onde tinha saído); clicar no **nome de uma etapa já feita** faz o mesmo (só para trás, nunca pula à frente); um duplo clique recua um passo só. O "Voltar" de dentro do cartão passa a **"← Voltar para provedores"** e sai do assistente, para não se confundir com o passo anterior. (3) **Página do provedor:** sai o card "Antes de configurar as credenciais" (as instruções ficam só na etapa "O que preparar") e sai o "Manual de funcionamento"; as 6 regras do provedor (um único provedor, trocar de provedor, editar e remover credenciais com cobranças pendentes…) **mudaram para o manual de `/financas/configuracoes`**, que passa a ser o único. Verificado no navegador contra o servidor real: histórico (8 → 8 entradas ao recuar), nome da etapa, duplo clique, "voltar" do navegador, e as 4 variantes visuais (claro, escuro, celular).

---

### Parte 29 ✅ — Pendências da Tarefa 53 (front-end)   *(criada como Parte 13 pela Tarefa 150)*

**Estado:** Implementada ✅ (2026-12-22, Tarefa 59, sobre `main` @ `584d003`): feitas a revisão visual, o teste contra o back-end real, a troca dos diálogos nativos e os testes das páginas de assinatura. A decisão sobre "cancelar pedido de módulo" foi tomada (fica ativo; ver "Entregas"). Detalhes em "Entregas" · **Depende de:** Tarefa 53 (front-end, feita). **Registrada em 2026-12-14**, na entrega da Tarefa 53, que foi fechada antes de tudo estar completo por pedido do dono do produto ("entregue o que já foi feito, e o que falta deixe documentado"). O que **está** feito e validado está no documento da Tarefa 53; aqui está o que **falta ou não foi verificado**.

**O que não foi validado (nenhuma destas verificações foi possível no ambiente de desenvolvimento):**
- **Revisão visual em navegador** de todas as telas mexidas: espaçamentos, **modo escuro**, **celular**, e o comportamento da subtela (a página escondida volta com a rolagem certa?), da barra lateral por seções (recolhida, em hover e no celular) e do cartão de assinatura clicável. Só foram validados tipos, ESLint, o build de produção e testes de interface em jsdom (renderização e cliques dos componentes novos).
- **Fluxo ponta a ponta com o back-end real** (frontend falando com o servidor): só se conferiu que cada rota usada pelo frontend novo existe no servidor.

**O que falta fazer:**
- **Modais que sobraram.** Ficaram como modal só as **confirmações sem campo** ("tem certeza?") e as janelas de **progresso ou resultado** de operações em lote (cursos, matérias, turmas, academias) e de **consulta** (histórico de preços, membros de atividade). Decidir se alguma delas também deve virar subtela. Conferir também se há **formulário que usa outro tipo de janela** (por exemplo, um componente de terceiros) que o levantamento não pegou.
- **Cadastro de academia pelo FPP** (`AcademiaCadastroForm`): o telefone continua obrigatório no formulário embora o servidor o aceite vazio, e o campo do PDF continua lá (sai na Parte 27).
- **Estado "anexação do documento NIF pendente"** não aparece em tela nenhuma (decisão: a Parte 27 remove o documento); o servidor ainda devolve `documento_nif_status` até lá.
- **Botão "reenviar credenciais"** nas telas de estudante: na demonstração o servidor responde 403 e a tela mostra a mensagem de erro genérica; falta um aviso próprio apontando para Estudantes > Credenciais.
- **Cancelar pedido de módulo** (Assinatura) ficou **ativo**: foi entendido como o pedido da própria academia, não como "cobrança" de estudante. Confirmar com o dono do produto.
- **Secretários e professores:** o formulário de secretário ganhou subtela e caixas de seleção em cartão, mas **não foi reescrito** (só o seletor de permissões). Rever a tela inteira (ordem dos campos, mensagens).
- **Textos de ajuda e landing** que ainda falem de "cadastro público desabilitado" ou da demonstração antiga: varrer.
- **Testes automatizados no front-end:** o repositório não tem nenhum. Os testes de interface desta entrega rodaram fora do repositório. Adotar uma ferramenta (por exemplo, vitest com jsdom) e trazer para o repositório os testes de `BotaoVoltar`, `Subtela`, `SeletorDisciplinas`, `PermissoesPicker`, `CaixaDeSelecao` e das páginas de assinatura.
- **Back-end:** nenhum item novo. A Parte 27 (documento de NIF) e a Parte 28 (regras de cobrança) continuam pendentes.

**Entregas**
- [x] ✅ Revisão visual completa (claro, escuro, celular) e correções **Feito (Tarefa 59, 2026-12-22):** Chromium sem ecrã sobre o front-end de produção e o servidor real (PostgreSQL), com os ícones servidos localmente. Capturei, na academia **superior**, painel, assinatura e as quatro subtelas, página do módulo, estudantes, turmas, `/solicitacoes` e o assistente do provedor (início, preparar, credenciais com erro de prefixo, webhook, revisão), e na escola a subtela de motivo; mais a barra recolhida, em hover e a gaveta do celular; em claro, escuro e celular (390 px). Rolagem horizontal e erros de rede e de consola medidos em cada página: nenhum. **Examinei à mão** só parte das capturas (painel, assinatura, página do módulo, subtela de motivo, provedor); **não capturei** as páginas do administrador nem do estudante. Não encontrei nada para corrigir. **Não capturei o diálogo de confirmação no sistema real** (só os testes automáticos: Cancelar, Esc e fechar respondem "não").
- [x] ✅ Teste do frontend contra o back-end real nas telas novas **Feito (Tarefa 59):** criei administrador, duas academias (superior e escola, com demonstração), um estudante e um pedido de desvinculação pela API real e percorri no navegador: aprovar com Cancelar (o pedido **fica pendente**), aprovar com confirmação (**aprovada**, e o estudante passa a "conta desvinculada"), e o assistente do provedor de ponta a ponta (gravar, rotacionar, sem segredo na URL nem no armazenamento). A bateria completa do back-end passou antes (31 pacotes, sobre `12ebc53`) e depois da Tarefa 155 (32 pacotes, sobre `b5e6918`).
- [x] ✅ Decisão e conversão dos modais restantes **Feito (Tarefa 59):** os modais que sobraram não têm campo e ficam como modal. **O levantamento de 2026-12-18 estava curto:** não eram 5 usos de `window.confirm`, eram **14**, mais **4 `window.prompt`** e **4 `alert`**. Todos foram trocados: confirmação e aviso por `useConfirmacao()`, e texto (motivo, observação, nome novo) por `<SubtelaDeTexto>` numa subtela (regra 17). Um teste-guarda (`sem-dialogos-nativos.test.ts`) reprova qualquer volta. **Erro grave encontrado e corrigido:** em `/solicitacoes`, carregar em "Cancelar" no `prompt` ao **aprovar** interrupção, desvinculação ou revinculação **aprovava na mesma** (reproduzido na página original; agora cancelar deixa o pedido pendente). Também: aprovar uma alteração de NIF passou a pedir confirmação.
- [x] Itens de tela listados acima **Feito (Tarefa 54):** telefone opcional no cadastro de academia pelo FPP (a senha temporária segue por e-mail; os textos que falavam de SMS foram corrigidos); aviso próprio no reenvio de credenciais na demonstração; formulário do secretário revisto (título e Voltar da subtela, erro no modo escuro, telefone validado); comentário antigo do cadastro público corrigido; landing conferida (coerente com a demonstração atual). **Continuam:** o campo do PDF (sai na Parte 27), `documento_nif_status` (Parte 27) e a confirmação de "cancelar pedido", que continua ativo.
- [x] ✅ Testes automatizados no repositório **Feito (Tarefas 54 e 58):** Vitest com jsdom; testes de `BotaoVoltar`, `Subtela`, `CaixaDeSelecao`, `PermissoesPicker`, `SeletorDisciplinas`, do bloqueio por módulo e do manifesto (60 testes) e, agora, das **páginas de assinatura** (cartões como links, subtelas, título "Assinatura — Módulo de …", demonstração). Total no front-end: 122 testes nas Tarefas 58 e 59, e 132 com os da Tarefa 57 (termos).
- [x] ✅ Cancelar pedido de módulo **Decidido (2026-12-22): continua ativo.** É o pedido da própria academia, não uma cobrança de estudante; o servidor recusa pedido pago ou com pagamento em curso (409 `pedido_ja_pago`, coberto por testes de integração) e o ecrã já confirma na própria página e trata esse 409. Se a regra mudar na Parte 28, reabrir aqui.

---

### Parte 39 — Nenhum módulo é contratado sem a Gestão Acadêmica ✅   *(urgente; criada em 2026-12-24)*

**Estado:** Implementado ✅ em 2026-12-27 (back-end: Tarefa 163, API 14.0.0; front-end: Tarefa 68) · **Depende de:** Partes 9 a 11 do Plano 1 (feitas) · **Motivo:** todos os outros módulos dependem da Gestão Acadêmica.

**Já existe:** só o excedente exige a Gestão Acadêmica em curso (`ErrSemGestaoEmCurso`). A contratação (`CriarContratacao`) e a atribuição manual (`PrepararAtribuicao`) não conferem.

**Regras**
1. O **back-end recusa** contratar, renovar ou atribuir manualmente qualquer outro módulo (Finanças, Facturação, Serviços e, quando existirem, os pacotes de SMS da Comunicação) sem Gestão Acadêmica contratada. Código próprio: `409 gestao_academica_obrigatoria`.
2. "Contratada" é um **período pago** (pela plataforma ou manual), em curso e não cancelado, **ou** a linha da Gestão Acadêmica no mesmo pedido conjunto (Parte 40). Pedido por pagar não conta.
3. A **demonstração não conta** (não tem limite contratado, ver Parte 41). A demonstração de Finanças, que nasce junto com a da Gestão Acadêmica, não muda.
4. A regra vale também para o `fpp` na atribuição manual, e é conferida de novo dentro da trava do pedido.
5. Se a Gestão Acadêmica acabar ou for cancelada **entre o pedido e o pagamento**, o pagamento confirmado ativa o módulo na mesma (o dinheiro entrou) e o caso é registado para o `fpp`.
6. Front-end: sem Gestão Acadêmica, os outros módulos mostram "Contrate primeiro a Gestão Acadêmica", com a ação desabilitada.

**Depois de a Gestão Acadêmica terminar** (decidido): os módulos já pagos **continuam a funcionar, limitados aos estudantes já cadastrados**. Finanças, por exemplo, continua a cobrar e a receber; não entram estudantes novos, porque o cadastro é da Gestão Acadêmica, que fica em consulta. **Contratar ou renovar** continua a exigir a Gestão Acadêmica.

**Demonstração** (decidido em 2026-12-24): **nunca conta** como Gestão Acadêmica contratada. Para contratar qualquer módulo, a Gestão Acadêmica é paga antes ou no mesmo pedido (Parte 40).

**Entregas**
- [x] ✅ Teste: com a Gestão Acadêmica terminada, cobranças e pagamentos de Finanças e os Serviços pagos funcionam, e o cadastro de estudante é recusado
- [x] ✅ Regra única no back-end (contratação, renovação, atribuição manual) e testes, incluindo demonstração, cancelamento e concorrência
- [x] ✅ Aviso e ação desabilitada em `/assinatura` e em `/configuracoes/pagamentos-manuais`
- [x] ✅ `Documentação da API.md`

**Como ficou (2026-12-27):** a regra está na cotação única de contratação e é conferida de novo dentro da trava do pedido e na confirmação da atribuição manual. «No mesmo pedido conjunto» passa a valer com a Parte 40, ainda por fazer. O pedido ativado sem Gestão em curso fica com `sem_gestao_academica` no resultado, que a tela de pagamentos manuais mostra ao `fpp`.

---

### Parte 41 — Limite de estudantes definido só pela Gestão Acadêmica ✅   *(urgente; criada em 2026-12-24)*

**Estado:** Implementado ✅ em 2026-12-27 (back-end: Tarefa 163, API 14.0.0; front-end: Tarefa 68) · **Depende de:** Parte 39.

**Caso que motivou** (ambiente de testes, academia `LSU20261`, atribuições manuais):

| Módulo | Plano | Limite digitado | Cobrado hoje | Com esta Parte |
|---|---|---|---|---|
| Gestão Acadêmica (17/12) | anual | 3.000 | 1.080.000 Kz | 1.080.000 Kz |
| Finanças (22/12) | anual | 4.000 | 720.000 Kz (15 × 4.000 × 12) | 540.000 Kz (15 × 3.000 × 12) |
| Serviços (22/12) | **mensal** | 2.000 | 30.000 Kz (15 × 2.000 × 1) | 45.000 Kz (15 × 3.000 × 1) |

**Diagnóstico.** A conta de cada módulo está certa para o limite digitado (`CotarPlano`: preço × limite do próprio módulo × meses). O limite de um módulo é o **total** dele, não um acréscimo, e o cadastro de estudantes obedece **só** ao limite da Gestão Acadêmica (`LimiteVigente`). O defeito é permitir limites diferentes:
- Finanças com 4.000 paga 180.000 Kz por 1.000 estudantes que a academia não pode cadastrar.
- Serviços com 2.000 deixa 1.000 estudantes sem cobertura paga.
- O excedente soma a mesma quantidade a cada módulo, por isso a diferença **nunca se corrige** e o módulo com sobra volta a pagar.

Para chegar a 7.000 estudantes com Finanças: Finanças com os 3.000 atuais (540.000 Kz) e depois **excedente de 4.000**, que cobra a Gestão Acadêmica (1.440.000 Kz) e Finanças (720.000 Kz). Total das Finanças e da expansão: 2.700.000 Kz. Se Serviços estiver em curso com 1 mês por cumprir, o excedente inclui mais 60.000 Kz.

**Quando há valor extra:** só quando o limite da Gestão Acadêmica **sobe** (excedente, ou contratação com limite maior) e há Finanças ou Serviços pagos que passariam a cobrir menos estudantes. Limite igual ou menor, ou mudança de plano com o mesmo limite, não cobra nada a mais. Com a **Parte 47**, a Facturação passa a ser complementar: tudo o que esta Parte diz de Finanças e Serviços vale também para ela.

**Pagamento unificado** (decidido): a Gestão Acadêmica e todas as diferenças vão **num só pedido e num só pagamento**, tudo ou nada, nunca módulo a módulo. A tela mostra uma linha por módulo e o total antes de confirmar. Vale também na atribuição manual, e **não depende da Parte 40**. Exemplo: todos com 3.000, mais 1.000 estudantes, com 12 meses (Gestão Acadêmica e Finanças) e 1 mês (Serviços) por cumprir: 360.000 + 180.000 + 15.000 = **555.000 Kz** numa cobrança.

**Regras**
1. O limite só se informa **ao contratar ou expandir a Gestão Acadêmica**. Finanças e Serviços não têm campo de limite; a API **recusa** `limite` para eles (não ignora em silêncio).
2. Cada complementar custa: preço unitário × limite da Gestão Acadêmica × meses do **seu** plano. Os planos e períodos continuam independentes.
3. **Invariante:** nenhum período complementar fica a cobrir menos estudantes do que o limite da Gestão Acadêmica em vigor na mesma data.
4. **Expansão (excedente):** numa só cobrança com uma linha por módulo, preço congelado e meses que faltam. **Gestão Acadêmica** (decidido em 2026-12-27): os 30.000 Kz mensais cobrem até 1.000 estudantes, por isso só se cobra o que passar de 1.000: `máx(0, novo limite − máx(limite atual, 1.000))`. De 600 para 800 não paga nada; de 600 para 1.200 paga 200 estudantes; de 1.500 para 1.700 paga 200. **Finanças, Facturação e Serviços** pagam cada estudante a mais que ainda não esteja coberto: `máx(0, novo limite − cobertura atual)`. Se o total for **0 Kz** (só Gestão Acadêmica, sem passar de 1.000), o limite sobe **sem pedido de pagamento**, com auditoria.
5. **Renovação, ou nova contratação depois de terminada, com limite maior:** cobra a diferença aos complementares que ainda estejam pagos quando o novo limite passar a valer, contando os meses **a partir do início do novo período** (a renovação começa no fim do atual).
6. **Renovação com limite menor:** sem devolução nem crédito; o complementar conserva o que pagou até ao fim.
7. **Renovação de um complementar:** usa o limite da Gestão Acadêmica que valer no início do novo período. Se a Gestão Acadêmica ainda não estiver paga para essa data, usa o último limite contratado e a regra 5 cobra depois a diferença.
8. O `fixo até 1.000` continua a ser só da Gestão Acadêmica; os complementares pagam preço unitário × limite. No excedente, a Gestão Acadêmica só cobra acima de 1.000 (regra 4). **Isto substitui a regra do Plano 1** de cobrar o excedente ao preço unitário mesmo abaixo de 1.000 (Plano 1 atualizado em 2026-12-27).
9. **Dados existentes:** os eventos não são reescritos nem há devolução automática. Os períodos com limite diferente ficam como histórico, e a regra 4 corrige a cobertura na expansão seguinte.

**Correções (decididas em 2026-12-28)** — nada que a academia deva pagar fica por cobrar, e nenhum estudante que ela pagou para cobrir fica sem cobertura.

10. **O excedente vale também para as renovações já pagas.** Cada período de Gestão Acadêmica pago para depois fica com o maior entre o limite dele e o novo limite (mesmo que tenha sido comprado com limite menor). Na Gestão cobra-se, **por período**: `máx(0, novo limite − máx(limite desse período, 1.000)) × preço congelado dele × meses dele`. Os complementares ficam cobertos em todos esses períodos, na mesma cobrança, com uma linha por módulo e período, visível antes de pagar. Exemplo: 1.500 agora e 1.500 já pago para o mês seguinte, +200 = 6.000 Kz + 6.000 Kz na Gestão, e 1.700 nos dois períodos.
11. **Renovação por pagar e excedente não coexistem.** Com um pedido de renovação da Gestão por pagar, o excedente é recusado (`pedido_pendente`), e o inverso.
12. **A cobertura dos complementares tem data de início.** Uma diferença paga por uma renovação futura só cobre a partir da data dessa renovação; guarda-se desde quando (e até quando) cada acréscimo vale. Uma expansão antes dessa data cobra o intervalo ainda não pago, sem cobrar duas vezes o que já foi pago. Meses do intervalo = meses restantes desde o início dele − meses restantes desde o fim dele. Exemplo: 1.000 estudantes e Finanças anual; Gestão renovada com 1.500 para daqui a 3 meses (Finanças paga 67.500 Kz); expandir já para 1.500 cobra mais 22.500 Kz em Finanças.
13. Registos anteriores, sem data, continuam a valer no período inteiro. As regras 10 a 12 valem também na atribuição manual e no pagamento marcado à mão.

- [x] ✅ Excedente sobre as renovações já pagas e exclusão mútua com a renovação por pagar, com os testes dos exemplos
- [x] ✅ Acréscimos de cobertura com data (migration 170), telas com o intervalo de cada linha e replay testado

Substitui, para os complementares, a frase da regra 15 do Plano 1 "o número que a academia define ao contratar".

**Entregas**
- [x] ✅ Cotação dos complementares pelo limite da Gestão Acadêmica e recusa de `limite`
- [x] ✅ Diferença de cobertura no excedente e nas novas contratações, num só pedido e pagamento (teste: falha a meio não deixa módulo descoberto)
- [x] ✅ Testes: o caso da tabela; expansão de 4.000; renovação maior, menor e enfileirada; dados antigos com limite diferente
- [x] ✅ Telas sem o campo nos complementares (contratação e atribuição manual), mostrando o limite herdado
- [x] ✅ `Documentação da API.md`, `CLAUDE.md` e ordem de deploy (front e back juntos)

**Como ficou (2026-12-27)**
- A diferença de cobertura vai no mesmo pedido (`diferencas` e `total_a_pagar`) e aplica-se **antes** da Gestão Acadêmica: uma falha a meio nunca deixa um módulo a cobrir menos.
- Não coexistem um pedido por pagar de um complementar e um pedido que eleve o limite acima do que ele cobre (o segundo recebe `pedido_pendente`).
- O aumento de 0 Kz exige o `limite_atual` mostrado na tela: repetir o envio não soma duas vezes.

---

### Parte 47 — Facturação também cobrada por número de estudantes (10 Kz) ✅   *(urgente; criada em 2026-12-26)*

**Estado:** Implementado ✅ em 2026-12-27 (back-end: Tarefa 163, API 14.0.0; front-end: Tarefa 68) · **Depende de:** Partes 39 e 41.

**Já existe (conferido em 2026-12-26, `internal/modulos/catalogo.go`):** a Facturação tem **preço fixo por plano** (mensal 5.000 Kz, trimestral 10.000, semestral 19.000, anual 35.000), sem limite de estudantes e fora do excedente.

**Regras** (preço fixo removido: **decidido em 2026-12-26**)
1. Preço = **10 Kz × limite de estudantes × meses do plano** (10 Kz por estudante por mês), como Finanças e Serviços. Substitui o preço fixo.

   **Os prazos são os do Ulemo** (decidido em 2026-12-26), porque o serviço é de um provedor terceirizado: **mensal, trimestral, semestral e anual** (pacotes 1 a 4 da `Ulemo IBA API - Documentação.md`, secção 3.2). Não seguem os planos dos outros módulos. A documentação do Ulemo não diz quantos dias dura cada pacote; o Spuri conta 30 dias por mês (anual = 360 dias). Confirmar com o Ulemo.
2. O limite é o da Gestão Acadêmica (Parte 41); a API recusa `limite` para a Facturação.
3. A Facturação entra no excedente e na diferença de cobertura (Parte 41, regras 4 e 5).
4. O preço por estudante é editável só pelo `fpp`, com versões, auditoria e aviso. As quatro chaves de preço fixo deixam de ser usadas.
5. Períodos já contratados não mudam nem são cobrados de novo: um período de preço fixo não tem limite e vale até ao fim; o preço novo aplica-se na renovação.
6. Pedidos ainda por pagar mantêm o valor que congelaram.

| Exemplo | Hoje | Com esta Parte |
|---|---|---|
| 300 estudantes, mensal | 5.000 Kz | 3.000 Kz |
| 300 estudantes, anual | 35.000 Kz | 36.000 Kz |
| 3.000 estudantes, mensal | 5.000 Kz | 30.000 Kz |
| 3.000 estudantes, anual | 35.000 Kz | 360.000 Kz |

**Entregas**
- [x] ✅ Catálogo com os quatro prazos do Ulemo, chave `facturacao.por_estudante` (semeada no arranque do servidor, como os outros preços; sem migration) e cotação, com teste dos quatro prazos
- [x] ✅ Excedente e diferença de cobertura com a Facturação, com testes, incluindo período antigo de preço fixo
- [x] ✅ Telas de assinatura, atribuição manual e preços do `fpp`
- [x] ✅ `Documentação da API.md`, `CLAUDE.md`, Plano 1 (Partes 9 e 10) e ordem de deploy

**Como ficou (2026-12-27):** período antigo de preço fixo não entra no excedente nem na cobertura; pedido antigo por pagar ativa como foi feito. Sem migration.

---

### Parte 42 — Datas: só o DatePicker da KendoReact   *(criada em 2026-12-24)* ✅

**Estado:** Implementado ✅ em 2026-12-31 (front-end: Tarefa 73) · **Depende de:** nada · **Regra 25.**

**Componente:** [KendoReact DatePicker](https://www.telerik.com/kendo-react-ui/datepicker), pacote `@progress/kendo-react-dateinputs`. Na documentação da Telerik consultada em 2026-12-24 é **gratuito, também em produção, sem chave de licença**. Só se usam recursos gratuitos (o `TimePicker` e o `DateRangePicker` são pagos).

**Inventário a substituir**
- Campo nativo `type="date"`: `PagamentosManuaisPainel`, `financeiroShared`, `LancamentoProfessor`, `ProfileEditCard`, `professores`, `secretarios` e `Calendar` (2).
- `BirthDatePicker` (MUI): cadastro de estudante e de encarregado.
- `form/date-picker.tsx` (flatpickr): só usado por componentes de exemplo do modelo.

**Regras**
1. **Um único componente do projeto**, `src/components/form/DatePicker.tsx`, é o único que importa a KendoReact. Todo campo de data ou seleção de data usa-o; **nunca outro**.
2. Entrada e saída em `AAAA-MM-DD`, sem deslocar o dia pelo fuso; textos e formato em português (`DD/MM/AAAA`); mínimo e máximo; tema claro e escuro; telemóvel.
3. Componentes de exemplo sem uso são apagados; saem `flatpickr` e `@mui/x-date-pickers` do `package.json`.
4. Teste-guarda: reprova `type="date"`, `datetime-local`, `month`, `week` e qualquer outra biblioteca de datas.
5. **Horas** (`type="time"`) não são datas e ficam como estão (a confirmar).

**Entregas**
- [x] Componente único · [x] Substituições e limpeza das dependências · [x] Teste-guarda, `CLAUDE.md` e conferência no navegador (claro, escuro e telemóvel)

**Como ficou:** `components/form/DatePicker.tsx` (KendoReact 18.1.0; dados de localização do CLDR em `pt-AO`; só o CSS dos módulos usados, gerado em `components/form/datepicker/kendo.css`). O `ProfileEditCard` do inventário já não existia no código. O `BirthDatePicker` foi removido. Saíram também `@mui/material`, `@emotion/*`, `dayjs` e `@fullcalendar/*`, que só serviam os componentes apagados. Horas (`type="time"`) ficaram como estavam.

---

### Parte 43 — Seletores: só o `SearchableSelect`   *(criada em 2026-12-24)* ✅

**Estado:** Implementado ✅ em 2026-12-31 (front-end: Tarefa 73) · **Depende de:** nada · **Regra 26.**

**Regra:** o único seletor permitido é `src/components/form/SearchableSelect.tsx`, nas duas versões: **pesquisável** e **não pesquisável** (`isSearchable={false}`). Nunca um seletor nativo nem outra adaptação.

**Referência visual:** o próprio `SearchableSelect`. (A redação anterior apontava para os campos `Contexto` e `Academia` de `/financas/configuracoes/provedor`, que a revisão da Parte 36 de 2026-12-31 removeu.)

**Inventário**
- **27 `<select>` nativos:** `LancamentoProfessor` (5), `FacturacaoPainel` (5), `comunicacao` (2), `SistemaConfiguracoesSection` (2), `EncarregadoCadastroFields` (2), `PagamentosManuaisPainel` (2), `PhoneInput` (2), `encarregado`, `professor`, `professores`, `secretarios`, `testes`, `ProfessoresDaTurma` e `financeiroShared` (1 cada).
- **Adaptações:** `form/Select.tsx` (usado em `/financas/configuracoes/provedor`), `BuscarEstudanteSelect` (`react-select/async`), `MultiSelect` (exemplo do modelo) e o `datalist` do `TurmasPainel`.

**Como fazer**
1. A busca de estudante no servidor vira uma propriedade do próprio `SearchableSelect` (versão pesquisável); o resto da aplicação não importa `react-select`.
2. `Select.tsx`, `MultiSelect` e o `PhoneInput` de exemplo são removidos depois de migrados os usos.
3. Listas que vêm de dados (academias, estudantes, cursos, turmas) usam a versão pesquisável; listas curtas e fixas, a não pesquisável (sugestão).
4. Os cartões de método de pagamento e as caixas de marcar não são seletores e ficam.
5. Teste-guarda: reprova `<select`, `<datalist` e `react-select` fora do componente.

**Entregas**
- [x] Busca no servidor dentro do componente · [x] Nativos e adaptações substituídos · [x] Teste-guarda, `CLAUDE.md` e conferência no navegador (claro, escuro e telemóvel)

**Como ficou:** o inventário acima é o de 2026-12-24; o de 2026-12-31 incluía também os ecrãs de SMS (Tarefa 72), de encarregados e o seletor de tipo de documento. A busca no servidor é a propriedade `onSearch` (`BuscarEstudanteSelect` ficou só a configurá-la, sem importar `react-select`). O menu é desenhado fora do fluxo, para não ficar cortado, e o `Escape` que o fecha já não fecha a subtela nem o diálogo.

---

### Parte 52 — Mensagens de erro em `mensagens_de_erro.json` por pacote   *(criada em 2026-12-26)*

**Estado:** Pendente · **Depende de:** nada · **Regra 27.** Só back-end.

**Já existe (conferido em 2026-12-26):** os textos estão escritos no próprio código, em `internal/handlers` e `internal/middleware` (mais de 1.800 chamadas a `RespondWith…Error`) e nos erros do domínio e dos serviços. `internal/utils/errors.go` centraliza a resposta e aplica o glossário Disciplina/Cadeira, mas não os textos. A Tarefa 162 criou a regra «Nada interno para o cliente» (`CLAUDE.md`) e frases neutras em `apoio` (`servico_indisponivel.go`), que entram nos JSON.

**Regras**
1. Cada pacote de `internal/` (subpacotes incluídos) que tenha mensagens para o usuário tem o seu `mensagens_de_erro.json`.
2. Cada mensagem tem chave única, texto, ocasião em que se usa, código HTTP, código estável para o front-end e os parâmetros aceites:
```json
{
  "turma.codigo_duplicado": {
    "mensagem": "Já existe uma turma com o código {codigo}.",
    "ocasiao": "Criar ou editar turma com um código já usado na academia",
    "http": 409,
    "codigo": "turma_codigo_duplicado",
    "parametros": ["codigo"]
  }
}
```
3. **Reutilizar, nunca copiar:** as mensagens comuns (erro interno, indisponibilidade, não encontrado, sem permissão) vivem uma só vez em `internal/utils`.
4. Os arquivos entram no binário (`go:embed`) e são validados em teste: chave ou código repetido, campo em falta ou parâmetro que não bate reprova.
5. O glossário (Disciplina/Cadeira) continua a ser aplicado, e o teste-guarda dos termos passa a ler os JSON.
6. **Segurança:** o JSON só tem texto público. Detalhe técnico fica no log (regra «Nada interno para o cliente»). Login e recuperação continuam com uma única mensagem genérica.
7. A migração **não muda** nenhuma resposta (texto, código HTTP e código estável), provado por testes. Códigos que o front-end já usa são mantidos.
8. Um teste-guarda reprova mensagem nova escrita no código num pacote já migrado.

**Entregas** (uma tarefa por etapa)
- [ ] 52-1: leitura e validação dos JSON, mensagens comuns e teste-guarda
- [ ] 52-2: autenticação e contas
- [ ] 52-3: finanças, módulos e facturação
- [ ] 52-4: gestão acadêmica
- [ ] 52-5: restantes pacotes (domínio, banco, serviços) e `CLAUDE.md`

---

# Fase 3 — Contas e cadastros

*Depois da Parte 9 (feita), vêm a segurança das credenciais e a estrutura das contas (48 a 51), antes da primeira instituição; a seguir, a 44 e a 45.*


### Parte 9 — Documento de identificação alternativo: passaporte ✅   *(antiga Parte 20 do Plano 1)*

**Estado:** Implementado ✅ em 2026-12-24 (back-end: Tarefa 158, API 10.0.0, migration 164; front-end: Tarefa 63); ajustado em 2026-12-25 (back-end: Tarefa 159, API 11.0.0, migration 166; front-end: Tarefa 64) · **Depende de:** Partes 4 e 5 e 2B (2B-5) do Plano 1 (todas feitas) · **A correção urgente abre a Fase 3**

**Persistência (2B-5):** o passaporte e o BI são dados críticos do estudante e ficam em event sourcing; o arquivo e os metadados do documento ficam no cadastro, em CRUD. Por isso a Parte 9 deste plano (antiga 20) começa depois da 2B-5, que separa o cadastro do estudante.

As Partes 4 e 5 do Plano 1 e a 2B-5 já estão implementadas.

**Já existe:** o cadastro do estudante guarda o **BI do estudante** (`bilhete_identidade`) e o **BI do encarregado** (`bilhete_identidade_encarregado`), cada um com o arquivo do documento (`bi_estudante`, `bi_encarregado`). As regras estão em `internal/domain/aggregates/documentos_matricula.go`: o BI é obrigatório no ensino superior e o número exige o arquivo. A Parte 4 do Plano 1 criou a conta do encarregado (código `EN`, identificado por telefone), mas o **BI do encarregado continuou nos documentos de matrícula do estudante**, não na conta dele.

**Regras**
- O cadastro passa a aceitar **passaporte** no lugar do BI, para o **estudante** e para o **encarregado**. São dois dados, como no BI: um campo para o **número do passaporte** e o armazenamento do **documento em PDF**. Número sem documento, ou o contrário, é recusado, como no BI.
- O passaporte é **o único documento equivalente** ao BI: nenhum outro (cartão de residente etc.) o substitui.
- **A academia ativa ou desativa** a aceitação do passaporte, numa configuração da própria academia. **Padrão: ativada.** Desativada, cadastros novos e edições que passem a usar passaporte são recusados com mensagem clara; os **cadastros já feitos com passaporte continuam válidos** (nada é invalidado, regra 7).
- **Achar encarregado já existente (correção da Parte 5 do Plano 1):** a Parte 5 do Plano 1 foi implementada identificando por telefone ou e-mail. Aqui passa a ser pelo **bilhete de identidade do encarregado** e, com o passaporte, também pelo **código do passaporte** (confirmado por você). O BI do encarregado **fica na conta do encarregado** (decidido em 2026-11-28; ver a correção urgente abaixo).
- Cada pessoa tem **BI ou passaporte**, nunca os dois no mesmo papel (sugestão). Onde hoje se exige BI (ex.: ensino superior), o passaporte cumpre a exigência.
- Validação de formato do código: mínima, para não recusar passaporte estrangeiro válido (sugestão). A unicidade segue o que o BI já faz hoje; a tarefa confere.
- Vale em todo lugar onde o BI aparece: cadastro individual e em lote (`/academia/estudante/register`), edição, lista de documentos faltantes, consulta e detalhes.

**Correção urgente (2026-11-28): os documentos do encarregado ficam na conta do encarregado**
- **O defeito** (verificado em `main` @ `452b3e3`): o BI do encarregado (`bilhete_identidade_encarregado` e o arquivo `bi_encarregado`) continua nos documentos de matrícula **do estudante** (`documentos_matricula.go`, projeção do estudante, `matricula_validation.go`), e `GET /academia/encarregados/buscar` acha o encarregado só por telefone ou e-mail. Como um encarregado pode ter **mais de um educando**, os documentos dele ficam, na prática, **no primeiro estudante cadastrado** com ele; um segundo educando procura os dados do encarregado nos dados de outro estudante, e o BI se repete (ou diverge) a cada educando.
- **Ponto de referência = a conta do encarregado** (código `EN`). O **número do BI ou do passaporte e o PDF** pertencem à conta do encarregado, **uma vez só**, não importa quantos educandos ele tenha. Todo estudante chega aos dados do encarregado **pela relação estudante → conta do encarregado**, nunca pelos documentos de outro estudante.
- **Sem repetição:** cadastrar um novo educando com um encarregado que já existe (achado por BI, passaporte ou telefone) **reaproveita a conta e os documentos** dele: não se pede nem se guarda o BI de novo. Se o cadastro trouxer um número diferente do guardado, **não sobrescreve em silêncio**: recusa com mensagem clara, e a troca do número e do arquivo se faz **na conta do encarregado, só por ele** (decidido em 2026-12-25; auditada), nunca pela academia nem por um cadastro de estudante. A academia consulta o documento e, no cadastro, apenas preenche o que a conta ainda não tem.
- **O que sai do estudante:** `bilhete_identidade_encarregado`, `bi_encarregado` e o passaporte do encarregado deixam de existir nos documentos de matrícula do estudante (e na lista de documentos faltantes dele); a exigência "encarregado com documento" passa a ser lida da conta do encarregado. Pela regra 23, a tarefa **migra** o BI e o arquivo que hoje estão nos documentos de matrícula do estudante para a conta do encarregado e só então remove o campo antigo, sem deixar código legado (mesmo critério da Parte 1 do Plano 1). Se o mesmo encarregado tiver números de BI diferentes em educandos diferentes, é um conflito que a migração não escolhe. **Decidido em 2026-12-25:** não há academia em produção, por isso não há fila de conflitos a manter (migration 166).
- **Urgência e ordem:** esta correção é uma **tarefa própria, antes das demais entregas da Parte 9 deste plano (antiga 20)** (a 2B-4 e a 2B-5 já estão feitas). A conta do encarregado é CRUD (`projection_contas_pessoa`), então os documentos dele ficam na conta, com a `auditoria_crud`; o passaporte e o BI **do estudante** seguem em event sourcing. O NIF do encarregado (Parte 20) também mora nessa conta. Mudança incompatível na API (campos do encarregado saem do cadastro e da consulta do estudante e passam a vir da conta): **MAJOR**.

**Entregas**
- [x] ✅ **Urgente:** documentos do encarregado (BI e arquivo) na conta do encarregado; saem dos documentos do estudante; busca do encarregado por BI; sem repetição entre educandos; testes com encarregado de dois educandos (segundo cadastro reaproveita, divergência recusada); front-end e documentação da API **Feito (Tarefas 158 e 63).** Conta do encarregado, migration 164 e testes de reaproveitamento e divergência.
- [x] ✅ Número e documento em PDF do passaporte para estudante e encarregado (migration, agregado, eventos, projeção) **Feito (Tarefas 158 e 63).** Passaporte de 6 a 9 letras ou números.
- [x] ✅ Achar o encarregado já existente pelo BI e pelo passaporte (correção da Parte 5 do Plano 1) **Feito (Tarefas 158 e 63).** O servidor reconhece pelo documento ao salvar; a tela de cadastro também procura pelo documento (Tarefa 67).
- [x] ✅ `documentos_matricula` aceitando BI ou passaporte **Feito (Tarefas 158 e 63).**
- [x] ✅ Configuração "aceitar passaporte" por academia (padrão ativada), com auditoria **Feito (Tarefas 158 e 63).** Auditada.
- [x] ✅ Cadastro individual e em lote, edição e consulta **Feito (Tarefas 158 e 63).** A planilha ganhou as colunas O e P.
- [x] ✅ Front-end: escolha BI/passaporte nos formulários e chave na configuração da academia **Feito (Tarefas 158 e 63).** A parte visual não foi vista num navegador.
- [x] ✅ Testes (academia com a opção ligada e desligada; cadastro antigo continua válido) e Documentação da API atualizada **Feito (Tarefas 158 e 63).**

---


### Parte 15 ✅ — Página "Encarregados"

**Estado:** Implementado ✅ em 2026-12-26 (back-end: Tarefas 158, 159 e 162, API 13.0.0; front-end: Tarefas 63, 64 e 67)

**Já existe:** a área do **próprio** encarregado (`/encarregado`, "Meus educandos"), as rotas `GET /academia/encarregados/buscar` e `PUT /academia/estudante/:codigo/encarregado` e a relação encarregado↔educando em `projection_encarregado_educandos`. **Não existe nenhuma listagem de encarregados** nem para a academia nem para os administradores.

**Regras**
- Nova página **Encarregados**, num padrão parecido com a de Estudantes (lista com busca e filtros, e página de detalhe), **dentro do grupo "Estudantes"** da barra lateral. Caminho sugerido: `/estudantes/encarregados` (para não confundir com `/encarregado`, a área do próprio encarregado).
- **Visão da academia:** lista os encarregados **vinculados a ela** e mostra **somente a relação encarregado↔academia**, porque um encarregado pode ter educandos em mais de uma instituição. No detalhe: nome, código (`EN`), parentesco, contato (o mesmo que a academia já usa para avisos), situação do documento de identificação, e **só os educandos dessa academia** (nome, código, turma, ano, estado e período do vínculo). **Nunca** aparecem educandos nem existência de outras academias. É a regra 21 aplicada: o encarregado que deixou de ter educando na academia só aparece nos períodos em que teve (filtro "anteriores").
- **Visão dos administradores:** lista **todos** os encarregados da plataforma, com os educandos agrupados por academia, busca por nome, código, telefone e documento, e filtro por academia. Só leitura nesta Parte.
- **Secretário:** abre com uma permissão nova do catálogo, no padrão de `estudantes.ver` (nome definido na tarefa, sugestão `encarregados.ver`); a academia concede (Plano 1, Parte 4). **Professor, estudante e encarregado não abrem** esta página.
- O documento (número de BI ou passaporte e o PDF) **pertence à conta do encarregado** (Parte 9): a página mostra se está completo e o número; o PDF só abre para a academia que **precisa dele** na matrícula (**a confirmar** se a academia vê o PDF).
- **Reenviar credenciais** (Plano 1, Parte 28, Tarefa 152): no **detalhe** do encarregado, botão **"Reenviar credenciais"** (e na lista, quando `deve_alterar_senha` indica credenciais ainda não confirmadas). Chama `POST /encarregados/:id/credenciais/reenviar`, que **já existe**. Aparece para a **academia** (só se **todos** os educandos dele são dela: a resposta `403` `reenvio_indisponivel` vira o aviso "ele pode recuperar a senha pelo login", sem citar outras academias), para o **secretário** com `estudantes.credenciais` e, na visão dos administradores, só para `adm`/`fpp` e só se ele **não tem educando em nenhuma academia**. Na demonstração o servidor responde `403` `recurso_indisponivel` (SMS por conta do Spuri). Respeita o intervalo de 10 minutos (`429`).
- **Fora de escopo:** criar encarregado (isso continua no cadastro do estudante) e editar a conta dele.

**Entregas**
- [x] ✅ Rotas `GET /academia/encarregados` e `/academia/encarregados/:codigo`; `GET /dominis/encarregados` e `/dominis/encarregados/:codigo`, com o módulo declarado e a regra 21 provada por teste **Feito (Tarefas 158 e 162):** turma e ano do educando em vínculo atual; nome da instituição na visão do administrador.
- [x] ✅ Permissão nova no catálogo do secretário e entrada no manifesto de páginas (Parte 14) **Feito (Tarefas 158 e 63).** `encarregados.ver`.
- [x] ✅ Front-end: lista e detalhe nas duas visões, no grupo Estudantes, **com o botão "Reenviar credenciais"** descrito acima (rota pronta desde a Tarefa 152) **Feito (Tarefas 63 e 67):** turma e ano, agrupamento e filtro por instituição, reenvio na lista e no perfil só a quem o servidor permite (`pode_reenviar_credenciais`). Visto num navegador.
- [x] ✅ Testes: encarregado com educandos em duas academias (cada uma vê só os seus); período anterior **Feito (Tarefa 162):** `TestParte15EncarregadoComEducandosEmDuasAcademias`.
- [x] ✅ `Documentação da API.md` (versão MINOR) atualizada **Feito (Tarefas 158 a 162):** API e Plano 1, Parte 4.

---

### Parte 27 ✅ — Remoção total do suporte a upload e armazenamento de documento do NIF   *(criada como Parte 11 pela Tarefa 150)*

**Estado:** Implementado ✅ em 2026-12-24 (back-end: Tarefa 158, API 10.0.0, migration 165; front-end: Tarefa 63); decisão sobre os PDFs em 2026-12-25 (Tarefa 159, migration 166) · **Depende de:** Tarefas 149 e 150 (back-end) e Tarefa 53 (front-end), todas feitas. **Pedido em 2026-12-14.**

**Origem do pedido:** o documento enviado e guardado hoje é o **alvará**; foi confundido com um "documento do NIF". **Nunca existiu armazenamento de documento do NIF.** O **NIF deve continuar existindo só como código gravado no campo `nif`** (10 dígitos, validado, não único, alteração por solicitação aprovada), sem nenhum documento associado. Por isso todo o suporte a enviar, guardar, baixar e acompanhar esse documento sai.

**O que sai (levantamento em 2026-12-14; conferir no código antes de começar):**

- **Rotas:** `POST /documentos/academias/:codigo/alvara/upload`, `GET /documentos/academias/:codigo/alvara/download` e `GET /dominis/solicitacoes-cadastro-academia/:id/alvara`; o campo `alvara` (multipart) de `POST /dominis/academia/cadastro` e de `POST /academia/cadastro`; o campo `documentos` (links de download) nas respostas de academia.
- **Código:** `DocumentosComDownloadAcademia` e o caminho `<código>/Documentação formal/alvara_<código>.pdf` (`apoio/documentos.go`); `UploadDocumentoAcademia` e `DownloadDocumentoAcademia` (`documentos/documento_download_handlers.go`); o envio do PDF no cadastro (`academia_handlers.go`) e na solicitação (`solicitacao_cadastro_handlers.go`, inclusive mover/apagar o PDF na aprovação e na reprovação); a referência a `alvara` em `storage/migration.go`, em `administradores/storage_migration_handlers.go`, em `permissoes/permissoes.go` e em `modulos/rotas.go`.
- **Estado "anexação do documento NIF pendente" (Tarefa 149):** `apoio/documento_nif.go`, os campos `documento_nif_status` e `documento_nif_rotulo` (ficha e lista de academias, respostas de cadastro e de aprovação) e `documento_nif_anexado` na lista de solicitações.
- **Tabelas:** `academia_documento_nif` e a coluna `solicitacoes_cadastro_academia.alvara_path` (migration nova; **não** editar as já aplicadas). Migration 080 (`academia_nif_alvara_pdf_errors`) e o que mais citar `alvara` só mudam por migration nova.
- **Armazenamento:** os PDFs já guardados (`<código>/Documentação formal/alvara_*.pdf` e `Solicitações de cadastro/*`) precisam de decisão: **(a confirmar)** apagar todos ou deixar sem uso. Apagar exige o relatório de quantos existem e a confirmação antes.
- **Front-end:** o campo de PDF no cadastro de academia (FPP e independente), o estado pendente (se algum dia for exibido), qualquer link de download do alvará.
- **Documentação:** `Documentação da API.md` (rotas e campos acima), `CLAUDE.md` e a linha "Cadastro de academia" da tabela de regras.

**Fica:** o campo `nif` (cadastro, validação de 10 dígitos, solicitação de alteração do NIF `/academia/solicitacoes-nif`); a auditoria do que já aconteceu (o histórico não se apaga).

**Entregas**
- [x] ✅ Levantamento final do que existe e relatório de PDFs guardados no armazenamento **Feito (Tarefa 158):** levantamento do código. O relatório dos PDFs foi **dispensado em 2026-12-25**: não há academia em produção.
- [x] ✅ Decisão sobre os PDFs já guardados (**a confirmar**): **Decidido em 2026-12-25:** não há academia em produção, nada a preservar; a tabela de inventário saiu (migration 166).
- [x] ✅ Remoção no back-end (rotas, código, tabelas por migration nova) com os testes ajustados **Feito (Tarefa 158).**
- [x] ✅ Remoção no front-end e na documentação **Feito (Tarefas 158 e 63).**
- [x] ✅ Teste: cadastro de academia (FPP e independente) sem nenhum campo de documento; `nif` continua obrigatório e validado **Feito (Tarefa 158).**

---


### Parte 31 ✅ — Credenciais do secretário por e-mail também no cadastro   *(criada em 2026-12-19, pela Tarefa 152)*

**Estado:** Implementado ✅ em 2026-12-26 (back-end: Tarefas 158, 159 e 162, API 13.0.0; front-end: Tarefas 63, 64 e 67)

**Origem do pedido:** para reduzir o custo do SMS, o canal padrão dos **usuários administrativos** (todos os que não são encarregado, estudante nem professor) é o **e-mail**. A academia e o admin já recebem por e-mail. O **reenvio** das credenciais do secretário passou a usar e-mail na Tarefa 152; falta o **cadastro**, que ainda envia por SMS (e por e-mail só na demonstração gratuita). Hoje, um secretário criado com o SMS falhando só passa a receber por e-mail quando alguém usa o reenvio.

**Já existe:** `EnviarCredenciaisEmail` e o e-mail "a sua conta foi criada" (Tarefa 149); `EnviarCredenciaisReenviadasEmail` e a regra de canal do reenvio, em `credenciais_reenvio_contas_handlers.go` (Tarefa 152); a decisão "demonstração ⇒ e-mail" no cadastro, em `contas_handlers.go` (`emDemonstracao`).

**Regras**
- **Cadastro de secretário:** o e-mail é **obrigatório** (decidido em 2026-12-24) e as credenciais vão por **e-mail**, mesmo não verificado. O SMS só vale no reenvio a contas antigas sem e-mail.
- **Professor e encarregado não mudam:** continuam por SMS (não são usuários administrativos).
- **Uma só regra de canal:** o cadastro e o reenvio passam a usar a **mesma função** (hoje a decisão está escrita no reenvio e a do cadastro à parte), para as duas nunca divergirem. Mudar a regra é mudar um lugar.
- **Falha do e-mail** não desfaz a conta (como o SMS): `credenciais.canal = "email"`, `enviada = false` com o motivo, e o reenvio (que também vai por e-mail) segue disponível. O estado continua sendo o `deve_alterar_senha`.
- **Front-end:** o campo de e-mail do formulário de secretário ganha a dica "recebe as credenciais por e-mail e poupa SMS". O e-mail é obrigatório no formulário.

**Impacto medido em 2026-12-19:** a mudança no código é pequena. Só **3 arquivos de teste** criam secretário pela API e **1** deles manda e-mail no corpo; o helper `criarSecretario` lê a senha do SMS capturado e continua valendo para secretário **sem** e-mail. O teste `ReenvioContas02` (Tarefa 152) cria o secretário com e-mail e hoje confia no SMS do cadastro: passará a capturar o e-mail. O trabalho maior é a **documentação** (API, `CLAUDE.md`, Plano 1 Parte 5), o texto da tela e os testes novos.

**Entregas**
- [x] ✅ Back-end: regra única de canal para cadastro e reenvio do secretário; cadastro por e-mail quando há e-mail **Feito (Tarefa 158):** `apoio.CredenciaisPorEmail`.
- [x] ✅ Testes: cadastro com e-mail (vai por e-mail e nenhum SMS sai), sem e-mail (SMS), na demonstração (e-mail obrigatório), falha do e-mail sem desfazer a conta, e o reenvio seguindo a mesma regra; ajuste do `ReenvioContas02` **Feito (Tarefas 158 e 162):** inclui a demonstração (`TestParte31SecretarioNaDemonstracao`).
- [x] ✅ Front-end: a dica no campo de e-mail do secretário e o texto de resultado pelo canal verdadeiro **Feito (Tarefas 63 e 67).** O texto de resultado diz o canal e nunca a causa interna da falha.
- [x] ✅ `Documentação da API.md` (canal no cadastro do secretário, `POST /academia/secretarios`); `CLAUDE.md`; Plano 1, Parte 5 (regra de canal das credenciais) **Feito (Tarefas 158 e 162):** API, Plano 1, Parte 5, e regra 24 do front-end.

---

### Parte 48 — Link de ativação no lugar da senha temporária por e-mail   ✅ *(criada em 2026-12-26)*

**Estado:** Implementado ✅ (Tarefas 169 back e 74 front) · **Depende de:** nada que bloqueie; usa a mesma regra de canal da Parte 31 (implementada).

**Já existe (conferido em 2026-12-26):** o e-mail de credenciais leva o código e a **senha temporária em texto** (`enviarCredenciaisPorEmail`, `SendAdminWelcomeEmail`): cadastro de academia pelo administrador, secretário, professor na demonstração, administrador e reenvios. A recuperação de senha já usa link de uso único (1 hora). Desde a Tarefa 162, a falha de envio chega ao cliente só como `falha_envio`, sem a causa interna: o envio do link segue a mesma regra.

**Porque não codificar as credenciais no link:** codificação reverte-se, e quem tem o link teria a senha; o link ainda fica no histórico do navegador, em registos e em ferramentas de e-mail. O link leva por isso **só uma chave aleatória**, que o servidor liga à conta.

**Regras**
1. O e-mail leva o nome, o código da conta (quando houver) e o link `…/ativar-conta#<chave>`. **Nenhuma senha**, nem codificada.
2. Chave aleatória forte, guardada só como hash, de **uso único** (mesmo com pedidos simultâneos), válida por 72 horas (confirmado). Reenviar invalida a anterior; desativar a conta ou trocar a senha também.
3. Abrir o link **não gasta** a chave (leitores de e-mail abrem links sozinhos); só definir a senha a gasta.
4. A chave vai depois do `#`, para não entrar nos registos do servidor. Chave inválida, usada ou expirada dá a mesma resposta genérica.
5. A página só define a senha; **não emite token**. A pessoa entra depois pelo login, e o 2FA continua a valer.
6. Definir a senha por este link marca o e-mail como **verificado**, porque prova acesso à caixa (confirmado; ajuda a Parte 51).
7. Até ativar, a conta tem uma senha aleatória que ninguém recebe.
8. Conferir se o Brevo reescreve os links para contar cliques e desligar isso neste e-mail.
9. O envio por **SMS não muda** nesta Parte.

**Entregas**
- [x] ✅ Chave de ativação (migration), rota de ativação com limite de tentativas e invalidações
- [x] ✅ E-mails de cadastro e de reenvio sem senha, com teste que reprova senha no corpo
- [x] ✅ Página `/ativar-conta` no front-end
- [x] ✅ Testes (expirada, repetida, concorrente, reenvio), `Documentação da API.md`, `CLAUDE.md` e ordem de deploy

---

**Como ficou (Tarefa 169)**
- Tabela `chaves_ativacao` (migration 172): só o hash, uma chave em aberto por conta. A invalidação por troca de senha, desativação, exclusão e troca de e-mail está em **gatilhos** do banco, para valer em qualquer caminho.
- Regra 8: o Brevo reescreve os links `<a href>` e **não há opção por mensagem** para desligar; o endereço vai como texto. **Falta conferir num envio real** que o Brevo não o reescreve; se reescrever, pedir ao suporte do Brevo que desligue o rastreio na conta.
- Quem ativa pelo link já fica com o e-mail verificado, por isso a troca de e-mail dessas contas pede confirmação (Parte 50).


### Parte 49 — Academia sem conta própria: secretário administrador   *(criada em 2026-12-26)*

**Estado:** Pendente · **Depende de:** Partes 13 (feita) e 48 · **Decidido em 2026-12-26** · **Motivo:** a conta da academia não diz **quem** a está a usar.

**Já existe (conferido em 2026-12-26):** a academia é uma conta (login por código ou e-mail, senha, 2FA, recuperação). Só ela altera os próprios dados, nível e NIF, gere secretários e passaporte, contrata módulos (`permissoes/rotas.go`) e guarda credenciais de provedor e de facturação. O secretário já age em nome da academia com o ator registado (`identidade_efetiva.go`).

**Regras**
1. A academia passa a ser uma **entidade**: código, dados, estado, e-mail e telefone institucionais. Sem senha, login nem 2FA.
2. O secretário ganha o cargo extra **administrador**, com **tudo o que a academia tem hoje**, incluindo o que hoje é reservado. Como ela, não lança notas nem faltas.
3. O **último passo do cadastro** é criar o secretário administrador. No cadastro independente, quem pede define a senha (guardada só como hash até à decisão); no cadastro pelo administrador da plataforma, ele recebe o link da Parte 48. Academia e secretário nascem **na mesma transação**.
4. Cada academia ativa tem **pelo menos um** secretário administrador ativo: não se desativa, elimina nem retira o cargo ao último, mesmo com pedidos simultâneos. Pode haver mais (recomendar dois).
5. Só outro secretário administrador ou o `fpp` dá ou tira o cargo. Secretário comum não edita um administrador nem reenvia as credenciais dele.
6. Se a academia perder o acesso, o `fpp` reenvia o link ou cria outro administrador, com motivo auditado.
7. Todo registro guarda a **pessoa** e a academia (regra 22). O histórico antigo não é reescrito.
8. Academia desativada continua a cortar o acesso de todos os secretários.
9. Avisos de segurança vão à pessoa; os de negócio continuam no e-mail institucional (a confirmar).
10. **Migração sem perder dados (regra 23), em duas entregas:** (a) criar o cargo e o `fpp` cadastrar o primeiro administrador de cada academia existente; (b) só depois de todas as ativas terem um, remover o login, as credenciais e as sessões da conta da academia. A migration **não inventa** pessoas. Solicitação pendente só é aprovada com os dados do administrador.

**Entregas**
- [ ] Cargo, permissões completas, proteção do último administrador e testes
- [ ] Cadastro (independente e pelo administrador) com o passo do secretário
- [ ] Cadastro dos administradores das academias existentes
- [ ] Remoção do login da academia (MAJOR; back e front juntos)
- [ ] `Documentação da API.md`, `CLAUDE.md`, Plano 1 (Partes 4 e 5) e ajuste das Partes 44 e 45

---

### Parte 50 — Secretário e professor verificam e-mail e telefone   *(criada em 2026-12-26)* ✅

**Estado:** Implementado ✅ em 2026-12-29 (back-end: Tarefa 166, só teste, API 15.1.0; front-end: Tarefa 71) · **Depende de:** nada.

**Já existe (conferido em 2026-12-26):** o back-end aceita os dois pedidos nas contas de secretário e professor (`/email/verificar-email/solicitar` e `/me/telefone/verificacao/…`). No front-end, `ContaPessoaCard` tem o cartão do telefone, mas **não tem estado nem botão de verificação do e-mail**: depois da troca a tela pede para verificar, sem oferecer como.

**Regras**
1. O perfil mostra, para cada contato, **verificado** ou **por verificar**, com a ação de verificar: link no e-mail e código por SMS no telefone, como os fluxos atuais.
2. Mudar o contato anula a verificação (como hoje).
3. Se a verificação não estiver disponível, a tela diz porquê; hoje o cartão do telefone desaparece em silêncio.
4. Vale também para o encarregado, que usa o mesmo cartão (adotado em 2026-12-29).

**Entregas**
- [x] Estado e botão de verificação do e-mail no perfil (Tarefa 71) · [x] Verificação do telefone conferida de ponta a ponta nas duas contas e no encarregado (Tarefa 166) · [x] Testes (Tarefas 166 e 71)

---

### Parte 53 — Um só login por pessoa, com vários perfis   *(criada em 2026-12-26)*

**Estado:** Pendente · **Depende de:** Partes 49 e 50 · **Decidido em 2026-12-26.**

**Já existe (conferido em 2026-12-26):** secretário, professor e encarregado são contas separadas, cada uma com senha e código. A conta de professor é de **uma só** academia. O e-mail não se repete entre elas (`uq_contas_pessoa_email`), por isso a mesma pessoa precisa hoje de e-mails diferentes. A academia pode alterar o e-mail e o telefone dos seus professores e secretários e reenviar-lhes credenciais. Ao encarregado só reenvia se **todos** os educandos forem dela (`pode_reenviar_credenciais`, Tarefa 162): a regra 7 estende esta ideia a todos os perfis.

**Regras**
1. **Pessoa** é o login: uma senha, um 2FA, um e-mail e um telefone.
2. **Perfis** da pessoa: secretário (no máximo um, decisão de 2026-12-15), professor (um por academia) e encarregado (no máximo um). Cada perfil tem a sua academia, permissões, estado e código.
3. Depois de entrar, quem tem mais de um perfil **escolhe** um e pode trocar sem digitar a senha. A troca só dá um perfil da própria pessoa e não prolonga a sessão (é a única rota, além do login, que emite token). Todos os códigos existentes continuam a entrar.
4. As permissões **nunca se somam**: cada pedido age por um só perfil. O cache (Parte 11) é separado por perfil.
5. A auditoria grava pessoa, perfil e academia (regra 22).
6. Desativar ou eliminar um perfil não toca nos outros. Sem perfil ativo, não há login.
7. Quem tem perfil **fora** de uma academia não tem contatos alterados nem senha redefinida por ela; recupera o acesso sozinho. Se perder a senha e os contatos, o `fpp` recupera, com motivo auditado. A academia continua a gerir o perfil dela (turmas, disciplinas, ativar e desativar). (**aprovado em 2026-12-26**)
8. **Ligar perfis nunca é automático.** A pessoa, já autenticada, aceita e prova o contato por código. O número coincidir não basta, porque pode ter mudado de dono. (**aprovado em 2026-12-26**)
9. O cadastro feito pela academia (incluindo o do estudante, que cria o encarregado) **não fica bloqueado** por o contato já existir: o perfil fica pendente, sem dar acesso, até a pessoa aceitar ou recusar. A resposta à academia não revela os outros perfis, e o convite não mostra dados de estudantes antes de ser aceito.
10. **Contas existentes (regra 23):** cada uma vira uma pessoa; a migration não junta ninguém. A própria pessoa junta duas contas, provando a segunda com a senha dela e o código.
11. Estudante e administrador da plataforma ficam fora desta Parte.

**Entregas**
- [ ] Identidade separada do perfil (migration que preserva contas, senhas e códigos)
- [ ] Escolha e troca de perfil, no back-end e no front-end
- [ ] Convite, aceitação, recusa e junção de contas existentes
- [ ] Testes: professor em duas academias; professor e encarregado; academia sem poder sobre quem tem perfil fora; isolamento (regra 21)
- [ ] `Documentação da API.md`, `CLAUDE.md`, Plano 1 (Partes 4 e 5) e ordem de deploy

---

### Parte 51 — Login com e-mail e telefone verificados, além do código   *(criada em 2026-12-26)*

**Estado:** Pendente · **Depende de:** Partes 50 e 53.

**Já existe (conferido em 2026-12-26, `auth_handlers.go`):** academia, estudante, secretário, professor e encarregado entram pelo código ou pelo e-mail verificado; o administrador pelo e-mail, sem exigir verificação; **ninguém entra pelo telefone**.

**Regras**
1. Toda conta entra pelo código (se tiver), pelo e-mail verificado ou pelo telefone verificado.
2. Um contato verificado pertence a **uma só pessoa** ou conta, de qualquer tipo (**decidido em 2026-12-26**); os perfis de uma pessoa partilham os contatos dela (Parte 53). A segunda verificação do mesmo telefone é recusada, e só se diz isso depois de o código provar a posse. Repetidos que já existam não entram por esse contato até serem resolvidos; a migration não escolhe.
3. O estudante do nível escolar **não** entra com o telefone do encarregado (regra 9).
4. O administrador continua a entrar pelo e-mail mesmo por verificar, para não ficar trancado fora (a confirmar); o telefone só depois de verificado.
5. O telefone é aceite com ou sem `+244`.
6. O limite de tentativas conta **por conta**: hoje conta pelo texto digitado, e três identificadores dariam o triplo das tentativas.
7. A resposta de falha continua genérica e o 2FA não muda.

**Entregas**
- [ ] Resolução única do identificador e unicidade dos contatos verificados (migration)
- [ ] Limite por conta · [ ] Texto da tela de login · [ ] Testes (repetidos, estudante escolar, 2FA, limites) e `Documentação da API.md`

---

### Parte 44 — Verificação do e-mail dentro do cadastro independente da academia   *(criada em 2026-12-24)*

**Estado:** Pendente · **Depende de:** cadastro por solicitação (Tarefas 150 e 53, feitas) e Parte 43.

**Com a Parte 49:** o e-mail confirmado no cadastro passa a incluir o do secretário administrador, que é quem entra no sistema.

**Já existe:** `POST /academia/cadastro` grava a solicitação sem provar o e-mail; a academia aprovada nasce com o e-mail por verificar e faz isso depois, pelo Guia.

**Regras**
1. O formulário passa a ter etapas: dados → **código no e-mail** → envio da solicitação.
2. Código numérico de 6 dígitos, com os mesmos limites do 2FA: 10 minutos, 5 tentativas, reenvio após 60 segundos, 5 envios por hora; guardado só como hash, numa tabela própria (ainda não há usuário).
3. A confirmação devolve um comprovante de **uso único**, curto e preso àquele e-mail. **Sem ele o servidor recusa a solicitação**.
4. Mudar o e-mail depois de confirmado obriga a confirmar de novo.
5. As rotas são públicas e limitadas por IP e por e-mail; a resposta não revela se o e-mail já tem conta.
6. A solicitação guarda quando o e-mail foi confirmado. **Só se for aprovada**, a academia nasce com o e-mail **verificado** (evento na mesma aprovação). Reprovada, nada é marcado.
7. Solicitações pendentes anteriores são aprovadas como hoje, com o e-mail por verificar.
8. Academia criada pelo administrador, ou que troque de e-mail, continua a verificar como hoje.

**Entregas**
- [ ] Migration e rotas do código · [ ] Exigência na solicitação e marca na aprovação · [ ] Formulário em etapas · [ ] Testes (expirado, repetido, outro e-mail, reprovação) e `Documentação da API.md`

---

### Parte 45 — Um guia de configuração inicial por módulo   *(criada em 2026-12-24)*

**Estado:** Pendente · **Depende de:** Partes 14 e 44.

**Com a Parte 49:** onde esta Parte diz «conta da academia», passa a ser o secretário administrador.

**Já existe:** um guia geral na página inicial (`GuiaConfiguracoesSection` e `GET /academia/configuracao-status`): e-mail, ano letivo, limite de faltas (opcional), cursos, matérias, turmas, estudantes e estudantes nas turmas. **Substitui a decisão da Tarefa 52** de um guia generalista.

**Regras**
1. A página inicial mostra **uma secção por módulo** que esteja **ativo** e **não configurado**. Módulo configurado, inativo, em consulta ou oculto não tem secção.
2. O **servidor** diz os módulos, os passos e o que falta; o front-end não calcula.
3. Os passos têm ordem dentro do módulo. Um passo que dependa de outro módulo fica bloqueado, com a ligação para o passo de origem.
4. Passo opcional não bloqueia nem conta para concluir.
5. A verificação do e-mail deixa de ser passo de módulo: só aparece, numa secção "Conta da instituição", quando o e-mail **ainda não** está verificado (Parte 44, regra 8).
6. Quem vê o guia não muda (conta da academia).

| Módulo | Passos do guia (sugestão, a confirmar) |
|---|---|
| Gestão Acadêmica | ano letivo; limite de faltas (opcional); cursos; matérias; turmas; estudantes; estudantes nas turmas; no superior, envio da guia de avaliação final |
| Finanças | provedor de pagamento e credenciais; mensalidades; início da cobrança |
| Facturação | NIF da academia; configuração da facturação |
| Serviços | pelo menos um serviço configurado (transporte ou atividade) |
| Comunicação | sem guia enquanto não houver nada a configurar (Parte 23 do Plano 1) |

**Entregas**
- [ ] `configuracao-status` por módulo, com testes por tipo de academia e combinação de módulos · [ ] Página inicial em secções · [ ] `Documentação da API.md`; como o formato da resposta muda, back e front sobem juntos

---

# Fase 4 — Finanças e facturação

*Primeiro o que reduz conflitos de pagamento; depois a facturação (FT e RC, NIF, isenção); as multas por último.*

### Parte 36 — Página de provedores: ordem, passo a passo e adesão à Intelize   *(criada em 2026-12-22)* ✅

**Estado:** Implementado ✅ em 2026-12-29 (front-end: Tarefa 71) e **revisto em 2026-12-31** (back-end: Tarefa 168; front-end: Tarefa 73) · **Depende de:** nada · **Relacionada:** Parte 14 (processos em etapas); Plano 3, Parte 1 (homologação)

**Atenção ao implementar (2026-12-22):** a Parte 14 (Tarefa 58) já refez o formulário do provedor em **etapas** (provedor, **o que preparar**, credenciais, webhook, revisão e ativação). Os cartões desta Parte entram na etapa **"O que preparar"** (hoje o componente `InstrucoesDeAdesao`) e na etapa "Provedor" (a ordem Intelize, AppyPay, PayPay), **sobre o `ProvedorPagamentoPainel.tsx` das Tarefas 58 e 62**, não sobre o do `main` @ `52ade5b` que a leitura abaixo descreve. **A página do provedor já não tem o card da nota de adesão nem o manual** (Tarefa 62): as instruções vivem só nessa etapa, e o manual do provedor está em `/financas/configuracoes`. Não recriar esses dois elementos.

**Já existe (conferido em 2026-12-22, `ProvedorPagamentoPainel.tsx`, antes da Tarefa 58):** o catálogo vem em ordem alfabética (AppyPay, PayPay). A adesão é a "Nota para Adesão ao Serviço", uma lista de texto corrido; só a AppyPay tem orientações próprias.

**Regras** (como ficaram na revisão de 2026-12-31, que substitui as anteriores)
- Ordem, em toda lista de provedores: **Intelize, AppyPay, PayPay**, definida num só lugar.
- O passo a passo é feito de **cartões numerados em sequência**. Visual cuidado e sóbrio, bom no celular e no modo escuro.
- **Intelize** aparece como "Integração em preparação": mostra o passo a passo, sem "Configurar credenciais" nem "Definir como ativo", até a Parte 37.
- **Os cartões da Intelize são os próprios passos do texto**, na ordem e com a numeração dele (1, 2, 3, 4.1, 4.2, 4.3), sem passos, títulos ou numeração inventados. O restante do texto continua presente, fora dos cartões. Os blocos abaixo aparecem **sem legenda nenhuma** ("Texto da Intelize: …" é a identificação **neste plano** e nunca vai para a tela).
- **Única alteração ao original:** "0,004" é uma percentagem e mostra-se como **"0,4%"** (substitui a regra antiga de o texto não mudar em nada).
- **Requisitos em lista, sem caixas de marcar**, em todos os provedores.
- AppyPay mantém as orientações de hoje, em cartões. PayPay mostra os passos gerais até haver texto próprio.
- **Sem seletor de contexto** (acaba a divisão "Spuri"/"Academia" no cartão "Provedor de pagamento"). O administrador `fpp` vê duas secções: **"Minhas credenciais"** (um cartão por provedor; clicar abre uma subtela com o passo a passo e o botão de configurar) e **"Credenciais das Instituições"** (lista paginada, cada uma com "Ver credenciais", subtela com as credenciais dela em cada provedor). Esta segunda é **só consulta** e nunca mostra segredos; o servidor também já não entrega ao administrador o segredo de webhook de uma instituição (API 17.0.0).
- Para as instituições a página continua como estava, com os ajustes acima.
- Nos textos visíveis usa-se sempre **"instituição"** ("academia" é termo técnico), em todo o painel e nas mensagens da API.

**Texto da Intelize: como aderir**

```text
1- Para esses dois meios de pagamento, os serviços seriam os pagamentos por sector(Referências) e o GPO(express).
2-Ambas soluções têm um custo de 0,4% pelo valor transacionado mensalmente.
3-Requisitos necessários:
Alvará comercial
Certidão comercial
BI do proprietário/representante legal.
NIF da empresa.
*Conta bancária empresa e não particular.
4-O passo a passo:
4.1 O cliente envia a documentação solicitada para a Intelize e nós mandamos os contratos para que vocês assinem e mandem de volta para nós.
4.2 O cliente vai ao banco e informa que quer passar a utilizar os serviços referidos anteriormente e lá mesmo no banco vai preencher 2 formulários(1 para cada serviço),conforme a orientação do gestor de conta e vai informar ao banco que o Facilitador tecnológico para pagamentos ou o PST, será a Intelize.
4.3 Uma vez preenchidos os formulários, o banco dará seguimento ao processo, enviando uma carta à Emis solicitando estes serviços pela empresa sua cliente.
Depois disso, o cliente só vai aguardar que lhe sejam disponibilizadas as credenciais (o que leva em média de 1-3 meses).
```

**Texto da Intelize: quem envia as credenciais**

```text
As credenciais são sempre enviadas pela Emis, o nosso trabalho é apenas pegar as credenciais fazer a devida parametrização para que vcs estejam cadastrados no multicaixa express ou que apareçam como entidade.
```

**Entregas**
- [x] Ordem dos provedores (Tarefa 71)
- [x] Passo a passo em cartões (Intelize, AppyPay, PayPay) (Tarefa 71)
- [x] Teste que compara o texto mostrado da Intelize com o desta Parte, caractere a caractere (Tarefa 71; atualizado na Tarefa 73)
- [x] Revisão de 2026-12-31: sem legendas, cartões iguais aos passos, "0,4%", requisitos em lista, página do administrador em duas secções, "instituição" em todo o painel (Tarefas 168 e 73)

---


### Parte 37 — Integração com a Intelize como provedor   *(criada em 2026-12-22)*

**Estado:** Pendente · **Depende de:** Partes 34 e 36, das respostas da Intelize e de credenciais (que a EMIS envia, em média de 1 a 3 meses)

**Já existe:** a interface `Provedor` está preparada para um provedor novo (`internal/finance/provedor.go`). Há documentação guardada em `docs/Integrações/Intelize Pagamentos - Documentação.md`: autenticação por Bearer token; `POST /auth/referencias` devolve `entidade_cliente` e `num_referencia`; a consulta é `GET /auth/pagamentos/referencia/{num_referencia}`. **Não documenta** webhooks, o endereço de produção, a emissão do token nem o GPO (Express).

**Regras**
- **Referência primeiro;** o GPO (Express) entra quando houver documentação.
- A entidade e a referência cumprem o bloco da Parte 34.
- Nos pagamentos e facturas (`tipo_de_registro` 1 e 3) o `num_referencia` é enviado por nós: **único** por entidade, inclusive em pedidos simultâneos.
- **Valor exato** (**sugestão, a confirmar**): factura (`tipo_de_registro` 3) com `montante_minimo` e `montante_maximo` iguais ao valor cobrado. O exemplo da documentação tem o mínimo maior que o máximo: confirmar formato e unidade.
- Sem webhook confirmado, o estado vem da **consulta**, pela reconciliação que já existe; o webhook entra se a Intelize o tiver.
- Token cifrado, nunca devolvido nem registrado em log.

**Entregas**
- [ ] Respostas da Intelize às perguntas em aberto
- [ ] `provedor_intelize.go`, credenciais e reconciliação, com servidor simulado nos testes
- [ ] Referência gerada e paga com credenciais reais ou de teste; só então ativar na página
- [ ] `Documentação da API.md` e `CLAUDE.md`

---


### Parte 10 — Complemento da Parte 11 do Plano 1: bloquear a data de início na atribuição manual (só front-end)

**Estado:** Pendente · **Depende de:** Parte 11 do Plano 1 (Tarefas 143 e 47). **Prioridade:** abre a Fase 4 (o pedido de 2026-12-06 era "logo depois da Parte 1", que agora está bloqueada pelo preço); não depende de nenhuma das outras Partes.

Hoje a tela `/configuracoes/pagamentos-manuais` deixa o campo "Data de início" sempre editável. O servidor já recusa a data quando a academia tem plano pago em curso do módulo (409 `periodo_pago_em_curso`), mas só depois de o FPP clicar em "Enviar código". O ajuste faz o front-end avisar antes.

- Ao preencher o código da academia, a tela consulta os módulos dela (`GET /admin/academias/:codigo/modulos`, que já existe).
- Se a academia já tem **plano pago em vigor do módulo escolhido**, o campo "Data de início" fica **desativado e vazio**, com a frase "Esta academia já tem este módulo em vigor até DD/MM/AAAA; a renovação começa nessa data".
- Ao trocar de módulo, a verificação é refeita, porque cada módulo tem os seus períodos.
- **Demonstração gratuita** em curso não bloqueia o campo (o servidor também não a trata como plano pago).
- O campo ganha `min` de 30 dias atrás (hoje só tem `max` igual a hoje) e o front-end valida o intervalo antes de enviar.
- Se a consulta dos módulos falhar, o campo continua editável e o servidor decide (o front-end sozinho não é segurança).

O campo usa o componente de datas da **Parte 42**.

**Fora de escopo:** qualquer mudança no back-end (as regras de `data_inicio` ficam como na Tarefa 143), aceitar data futura e alterar a janela de 30 dias.

**Entregas**
- [ ] Consulta dos módulos da academia na tela do FPP e desativação do campo "Data de início" com a frase
- [ ] `min` e validação do intervalo da data no front-end
- [ ] Teste do comportamento: com plano pago em curso o campo fica desativado; com demonstração ou sem período fica editável; troca de módulo refaz a verificação

---

### Parte 16 — Uma referência de pagamento por cobrança e provedor

**Estado:** Pendente · **Depende de:** Parte 8 do Plano 1 (feita) e Parte 34 deste plano (sem a referência guardada não há o que devolver)

**Já existe (conferido em 2026-12-15):** a **reserva de dívida** (Plano 1, Parte 8, Garantia 3; `internal/finance/divida_reserva.go`, tabela `financeiro_dividas_reservas`). Uma dívida (estudante + item + período) **nunca tem duas cobranças abertas**, nem com pedidos simultâneos. **Mas o segundo pedido é recusado** (`ErrCobrancaEmAberto`: "esta dívida já possui cobrança em aberto"; `mensalidade.go`, linha 389): o estudante que tenta gerar a referência de novo **não recebe a primeira**, recebe erro. A reserva cobre mensalidades e inscrições de serviço (as chaves `m|…` e `s|…` de `chavesDivida`); **módulos, excedente e pacotes de SMS** (academia→Spuri) não foram conferidos e ficam para a tarefa.

**Regras**
- **Nunca gerar mais de uma referência de pagamento para a mesma cobrança com o mesmo provedor.** Exemplo: a academia usa o PayPay; o estudante pede para pagar a mensalidade de março por referência: ela é gerada **na primeira vez e guardada**. Todas as outras vezes que ele pedir para essa mesma cobrança, o sistema **devolve a mesma referência** (entidade, número, valor e validade), até ela **expirar, ser paga, ser cancelada ou o provedor ser trocado**. O pedido repetido **deixa de ser erro** e passa a ser uma resposta igual à primeira, marcada como reaproveitada (sugestão: `referencia_reaproveitada: true`).
- Vale para **todos os pagadores e processos**: mensalidade, serviços, módulos, excedente, pacotes de SMS e as multas (Parte 22), e para **todos os métodos que criam um pedido no provedor** (referência, pagamento por telefone, QR). A chave é a mesma da reserva de dívida, estendida aos itens da academia→Spuri.
- **Corrida entre dois pedidos:** quem perde a reserva lê a cobrança que o vencedor gravou (espera até ela existir) e devolve a **mesma** resposta. Em nenhum caso nascem dois pedidos no provedor.
- **Outro método para a mesma dívida** (trocar referência por pagamento por telefone): enquanto houver cobrança aberta, vale a regra atual (uma por dívida); o sistema devolve a existente e diz qual é o método. Poder cancelar a aberta para trocar de método depende do que o provedor permite (**a confirmar**).
- **Seleção de vários meses:** só reaproveita a cobrança quando o conjunto de meses é **exatamente o mesmo**; um conjunto que se sobrepõe a outro aberto continua recusado, com mensagem clara (**a confirmar**).
- Isto reduz os conflitos e as resoluções manuais (Parte 17) e protege a regra 8.

**Entregas**
- [ ] Mensalidades e serviços: devolver a cobrança aberta em vez do erro; teste dos 12 pedidos simultâneos passa a esperar **uma só** cobrança e **a mesma resposta nos 12**
- [ ] Módulos, excedente, pacotes de SMS e multas na mesma reserva (chaves novas)
- [ ] Referência reaproveitada marcada na resposta; front-end mostra a referência existente
- [ ] Testes: expira, paga, cancela e troca de provedor liberam uma nova
- [ ] `Documentação da API.md` (a resposta do pedido repetido muda: **MINOR**, ou **MAJOR** se algum consumidor dependia do erro) e `CLAUDE.md` atualizados

---


### Parte 17 — Pagamentos a resolver manualmente

**Estado:** Parcial (botões de anular e cancelar desabilitados no front-end pela Tarefa 53; o resto pendente) · **Depende de:** Parte 8 do Plano 1 (feita); melhor depois da Parte 16, que elimina uma fonte de conflitos

**Atualização de 2026-12-17:** o front-end desativou os botões de anular e cancelar cobrança e mostra o aviso de que as regras estão em revisão (Tarefa 53, front-end `main` @ `87ac444`); o back-end continua como estava. A definição das regras está na **Parte 28**.

**Pendência aberta (2026-12-15):** depois que os botões de **anular** e **cancelar** cobrança forem desabilitados, **eles ficam assim até as regras novas serem definidas** (decisão sua, no item de decisões deste plano). Esta Parte **não se fecha** enquanto isso estiver aberto: ao entregar a desabilitação, o Estado desta Parte e o Registro de andamento passam a dizer "botões de anular e cancelar desabilitados desde AAAA-MM-DD, aguardando a definição das regras".

**Já existe:** os casos aparecem hoje **espalhados**, sem uma tela que os junte: **pagamento divergente** (`internal/finance/divergencia_valor.go`: o provedor confirma um valor diferente do cobrado e a cobrança fica marcada para a academia e o FPP verem), o **conflito de pagamento depois do cancelamento local** (`CobrancaConflitoPosCancelamento`, evento 36 do Anexo A do Plano 1), o **pagamento em duplicidade** (que já impede o recibo) e os documentos fiscais `incerto` e `falhou` (Plano 1, Parte 12). A tarefa começa **inventariando** todos os casos que o código já marca.

**Regras**
- Nova página, **para o Spuri (administradores) e para as academias**, que **lista e permite ver** todos os pagamentos que precisam de resolução manual (os bugs e situações que o código das partes anteriores não consegue resolver sozinho) e **os conflitos de pagamento a resolver**. Caminho sugerido: `/financas/resolucoes`.
- **Quem vê o quê:** a academia e o secretário (com a permissão financeira) veem **só os casos da academia**; os administradores veem os do contexto do Spuri (módulos, excedente, pacotes) e, para suporte, os das academias (**a confirmar** se todos os administradores ou só o `fpp`).
- Cada caso tem: tipo, cobrança, valores (cobrado e pago), provedor, linha do tempo (do ledger), estado (**aberto, em análise, resolvido, descartado**) e o que fazer. **Resolver exige motivo e fica auditado** (regra 6); a resolução passa pelo **mesmo caminho** do pagamento (regra 16), por exemplo marcar a cobrança como paga com origem manual. **Nada se apaga** (regra 7).
- Cada novo caso notifica por e-mail (evento 36 e os que a Parte 25 do Plano 1 já prevê) e entra no contador da barra lateral, via cache (Parte 11).
- **Desabilitar anular e cancelar cobrança, com aviso** *(pedido seu de 2026-12-12)*: os botões de **anular** e **cancelar** cobrança (academia e secretários) ficam **desabilitados, com um aviso** do tipo "estamos revendo as melhores regras para esta ação", até a revisão terminar. Em 2026-12-15 (front-end `main` @ `165a8b9`) isso ainda não estava aplicado; **foi aplicado na Tarefa 53** (2026-12-17).
- **Revisão das regras de anular, cancelar e reativar cobranças:** as regras novas dependem de uma definição sua (ver "o que preciso receber"); partem das restrições que a Parte 11 do Plano 1 já impôs ao pagamento manual.

**Entregas**
- [ ] Inventário dos casos que o código já marca e o que cada um exige
- [ ] Modelo e rotas de listagem, detalhe e resolução (estados, motivo, auditoria)
- [ ] Front-end: página para a academia e para o Spuri; contador na barra lateral
- [x] Botões de anular e cancelar cobrança desabilitados, com o aviso, e a pendência registrada no Estado desta Parte e no Registro de andamento (front-end, Tarefa 53)
- [ ] Regras revistas de anular, cancelar e reativar (**depende da sua definição**; ver a Parte 28)
- [ ] Testes e `Documentação da API.md`

---


### Parte 18 — Prazo do plano contratado: conferência e testes

**Estado:** Pendente (pequena) · **Depende de:** Partes 9 a 11 do Plano 1 (feitas)

**Pedido:** "certificar-se de que o prazo do plano assinado pela academia começa na data em que pagou até o prazo terminar (1 mês, 6 meses, 12 meses), e não em janeiro até dezembro".

**Conferido em 2026-12-15 (`internal/modulos/servico.go`, função `Ativar`):** **já é assim.** O período começa em `agora` (o instante em que o pagamento é aplicado); se já existe período **pago** em curso do mesmo módulo, o novo **começa no fim dele**; a atribuição manual pode recuar o início em até 30 dias; a demonstração é substituída pelo período pago. Nada na ativação usa o ano civil nem o ano letivo.

**O que falta**
- **Testes que provem** o comportamento: pagar em 2026-12-15 um plano de 6 meses termina 180 dias depois, não em dezembro; a renovação encadeia sem lacuna e sem sobreposição; a demonstração dá lugar ao período pago; o pagamento manual respeita a data combinada. Hoje não há teste que afirme que o prazo **não** depende do calendário.
- **Pergunta para você:** pela regra 4 do Plano 1, **1 mês = 30 dias** (`DiasPorMes = 30`), logo o plano **anual dura 360 dias** (não 365) e o semestral, 180. Se a sua ideia é "12 meses" de calendário (pagou em 14/12, termina em 14/12 do ano seguinte), a regra muda (**a confirmar**).
- O módulo desativa por data sem ação de ninguém; a tela mostra o fim do período vindo do servidor (nada calculado no front) e o cache respeita a validade (Parte 11, regra 7).
- A frase do front-end que explica essa regra ao cliente sai na Parte 12.

**Entregas**
- [ ] Testes de início no pagamento, renovação encadeada, demonstração e pagamento manual
- [ ] Varredura do front-end e do back-end atrás de qualquer cálculo de prazo por ano civil ou ano letivo
- [ ] Decisão sobre 30 dias × meses de calendário, aplicada se mudar

---


### Parte 19 — Factura e recibo no lugar da FR

**Estado:** Pendente · **Depende de:** Parte 12 do Plano 1 (feita). **Revisa** a decisão de 2026-12-12 dessa Parte.

**Já existe (conferido em 2026-12-15, `internal/facturacao/documentos.go`):** quando o pagamento é confirmado, o sistema emite **uma FR** (factura/recibo, um só documento). Só se a cobrança já tinha uma **FT** emitida por ação do emissor (botão "Emitir factura") sai um **RC** ligado a ela. A FR foi montada **por dedução**: a documentação do Ulemo só detalha FT e RC (perguntas 1 e 2 da seção de perguntas ao Ulemo e ao contabilista do Plano 1).

**Decisão (2026-12-15): deixa-se de usar a FR.** Sempre que uma cobrança é paga, o sistema gera **primeiro a factura (FT) e depois o recibo (RC) dessa factura**. É o que está documentado pelo Ulemo, e assim as regras dele são respeitadas. As perguntas 1 e 2 do Plano 1 ficam respondidas por esta decisão.

**Regras**
- **Sequência obrigatória e idempotente:** pagamento confirmado → FT emitida → RC ligado à FT. **Nunca** sai RC sem FT emitida. Se a FT ficar `incerto` ou `falhou`, o RC **espera** (estado "aguardando factura") e segue o mesmo tratamento de dúvida que já existe (consultar o Ulemo, nunca reenviar às cegas). Uma FT e um RC por cobrança (índices únicos por cobrança e tipo).
- **Factura já emitida antes do pagamento** (botão "Emitir factura" numa cobrança em aberto): o pagamento gera **só o RC**, como hoje; a FT não se repete.
- **Vencimento:** a FT do Ulemo exige `dataVencimento` e a cobrança do Spuri não tem data de vencimento. Na FT emitida no ato do pagamento, o vencimento é o **dia da emissão** (sugestão); se a Parte 22 criar um dia limite da mensalidade, ele passa a valer para a FT emitida antes do pagamento (**a confirmar**).
- **Documentos antigos não mudam** (regra 7): as FR já emitidas continuam válidas, visíveis, baixáveis e com nota de crédito possível. O tipo FR deixa de ser **emitido**, não de ser **lido**.
- **Visualizar e baixar:** o detalhe do pagamento mostra **os dois documentos** (FT e RC). O e-mail ao pagador leva **os dois PDFs** num só e-mail (sugestão), com idempotência por documento. A cópia no Mega e o caminho continuam como na Parte 12 do Plano 1.
- Vale para os dois emissores: a **academia** (para estudantes e encarregados) e o **Spuri** (para academias).
- **Data dos documentos:** FT e RC saem com a data da emissão; o caso de emissão tardia (credenciais configuradas depois) continua sujeito à pergunta 11 do Plano 1.
- A emissão passa a depender da Parte 20 (NIF do pagador) e usa a regra fiscal da Parte 21.

**Entregas**
- [ ] Sequência FT → RC no gancho de efeitos de pagamento (webhook, consulta, reconciliação e pagamento manual), com estado "aguardando factura"
- [ ] Índices únicos por cobrança e tipo; migration que preserva os documentos já emitidos
- [ ] Cliente simulado (`ulemosim`) cobrindo FT e RC em sequência, com falha e dúvida na FT
- [ ] Detalhe do pagamento, e-mail e cópia no Mega com os dois documentos
- [ ] O e-mail com o recibo e a factura fecha também a Parte 25 do Plano 1 (evento 30)
- [ ] Plano 1 (Parte 12 e as perguntas 1 e 2) e `CLAUDE.md` atualizados; a primeira emissão real é acompanhada
- [ ] `Documentação da API.md` atualizada

---


### Parte 20 — NIF como requisito (academia e pagador)

**Estado:** Pendente · **Depende de:** Parte 19 e da correção urgente da Parte 9 (o documento do encarregado vive na conta dele)

**Atenção (2026-12-17):** a **Parte 27** remove o documento do NIF e o estado "anexação do documento NIF pendente" (`apoio/documento_nif.go`); o NIF fica só como código no campo `nif`. Quem fizer a Parte 20 ou a 27 primeiro deve conferir a outra: depois da 27, "academia sem NIF" só pode significar o campo `nif` vazio.

**Já existe (conferido em 2026-12-15):** a academia **pode existir sem NIF** (a Tarefa 149 tornou opcional o PDF do NIF e o estado "academia sem NIF" já existe, `documento_nif.go`; a alteração do NIF passa por solicitação). Para o Spuri facturar a uma academia sem NIF, o código usa o NIF de consumidor final (`999999999`). **Estudantes e encarregados não têm NIF no cadastro**; por isso toda factura da academia sai para "Consumidor final" (`cobranca.go`).

**Regras**
- **Módulo pago só funciona com o NIF da academia.** Mesmo que a academia já tenha pago, **as ações do módulo ficam bloqueadas enquanto o NIF não estiver preenchido** (a consulta continua, como em todo bloqueio de módulo, Plano 1 Parte 9), com o aviso genérico "informe o NIF da instituição para usar este módulo" e o botão para a página do NIF (regra 10: sem detalhe interno). **Melhor ainda: não deixar pagar sem NIF** (sugestão): a contratação paga e a atribuição manual pedem o NIF antes; o bloqueio de uso fica como segurança para os casos em que o NIF falta mesmo assim. Vale para períodos pagos ou atribuídos manualmente, **não para a demonstração gratuita** (**a confirmar**).
- **Que o prazo do plano continua correndo** enquanto o NIF falta é uma consequência a decidir (**a confirmar**): ou corre (a academia perde dias), ou o prazo só começa quando houver NIF.
- **O pagador precisa de NIF para receber documento.** Novo campo **NIF** do pagador: no **estudante** do ensino superior (é ele quem paga) e na **conta do encarregado** no nível escolar (é ele quem paga; um NIF só, para todos os educandos, igual ao princípio da Parte 9). Opcional no cadastro; validado pelo validador de NIF existente (**a confirmar** o formato de pessoa singular com o Ulemo, pergunta 9 do Plano 1).
- **A factura e o recibo só são gerados se o usuário que pagou tem o NIF preenchido.** Sem NIF do pagador, **o pagamento vale e nenhum documento fiscal é emitido**; a cobrança fica marcada "documento fiscal aguardando NIF". Quando o NIF for preenchido, o emissor pode **emitir depois** com a data de então (botão "Emitir agora") ou, por configuração do emissor, de forma automática (o mesmo padrão manual/automático de "quando faltam credenciais"). A regra do consumidor final (NIF `999999999`, pergunta 3 do Plano 1) **sai**.
- **Aviso ao pagador:** na tela de pagamento e no detalhe da cobrança, um texto genérico diz que, sem NIF, **não** haverá factura e recibo, com o botão para preenchê-lo. A academia e o secretário veem "sem NIF do pagador" no detalhe da cobrança.
- **Risco fiscal a confirmar com o contabilista antes de aplicar:** receber um pagamento e **não emitir nenhum documento** pode não ser aceitável perante a AGT, que costuma admitir o consumidor final para clientes sem NIF. Esta decisão é sua e eu a implemento como pediu; a pergunta ao contabilista entra na lista abaixo.
- Quem paga o Spuri é a academia: o cliente do documento é ela, com o NIF dela (snapshot no documento, imutável).

**Entregas**
- [ ] NIF no cadastro do estudante (superior) e na conta do encarregado, com validação e auditoria
- [ ] Bloqueio de uso do módulo sem NIF da academia (middleware) e verificação na contratação e na atribuição manual
- [ ] Emissão condicionada ao NIF do pagador; estado "aguardando NIF"; emissão posterior manual ou automática
- [ ] Avisos genéricos ao pagador e à academia; front-end dos campos de NIF
- [ ] Testes e `Documentação da API.md` (MAJOR se o cadastro mudar de forma incompatível)
- [ ] Plano 1 (Parte 12, regra do consumidor final; Parte 9, bloqueio) e `CLAUDE.md` atualizados

---


### Parte 21 — Isenção configurável e catálogo de cobranças

**Estado:** Pendente · **Depende de:** Parte 19 · **Base de:** Parte 22

**Já existe (conferido em 2026-12-15):** **uma só regra fiscal por emissor**: `FiscalPadrao` (a academia isenta, `ISE`, motivo `M11`, grupo `SE`; o Spuri com imposto normal, `NOR` 14 %, grupo `SG`), editável em `/facturacao` > Configuração. O código já valida os **21 códigos de motivo de isenção** do Ulemo (`M00` a `M38`, seção 3.5 da documentação) e os grupos de artigo (3.6), mas **a descrição de cada código não aparece em lugar nenhum da interface**.

**Regras**
- **Isenção por cobrança, não por emissor.** A **academia** define se cada tipo de cobrança dela (mensalidade, cada um dos serviços habilitados, taxa de inscrição, multa…) **é ou não isento**; o **Spuri** define se cada **módulo** (e o excedente e os pacotes de SMS) **é ou não isento**.
- **Isento exige um código.** Ao marcar isento, é **obrigatório escolher o código de motivo** adequado, e a tela mostra **sempre a descrição de cada código** explicando do que se trata. Usa-se a **descrição do Ulemo** (ex.: "M11 — Isento ao abrigo do Artigo 12.º, alínea b) do CIVA"). O mesmo para o grupo do artigo (ex.: `SE` — Prestação de Serviços de Educação; `STP` — Serviços de Transporte de Passageiros). Os códigos e as descrições vivem numa tabela no código, devolvidos pela API (`GET /facturacao/codigos-isencao`).
- **Não isento** exige o código de imposto e a taxa (`NOR`, `RED`, `INT`); o servidor valida a combinação (isento com motivo; não isento sem motivo).
- **Catálogo de cobranças (o mecanismo que pediu).** Cada emissor tem uma lista das **cobranças que de fato faz**, montada do código e da configuração: do **Spuri**, os módulos do catálogo, o excedente e os pacotes de SMS; da **academia**, a mensalidade, a taxa de inscrição, os serviços que ela **habilitou** (e cada atividade, se for tratada à parte) e a multa. Cada item tem uma **chave estável** (`mensalidade`, `servico:transporte`, `modulo:gestao_academica`, `multa`…) e uma **regra fiscal** (isento ou não, código, grupo). A tela de configuração lista **só o que a academia realmente cobra**: ao habilitar um serviço novo, o item aparece e pede a regra.
- **Item sem regra não emite:** só os itens de educação têm valor inicial (a regra atual: `ISE`/`M11`/`SE`, ainda **a confirmar** com o contabilista, pergunta 4 do Plano 1); os outros (como o Transporte) ficam em "regra fiscal pendente" e o documento espera (o mesmo padrão de "sem credenciais"), em vez de sair com uma isenção que ninguém escolheu.
- **A regra usada fica gravada no documento** (imutável). Mudar a regra vale só para documentos **futuros**.
- A regra de isenção do **Spuri por módulo** é do `fpp`, em `/admin/facturacao`; a da **academia por item**, da conta da academia em `/facturacao` (o secretário consulta, como já ocorre com a regra fiscal).

**Entregas**
- [ ] Tabela de códigos de isenção e de grupos com as descrições do Ulemo, e rota de leitura
- [ ] Catálogo de cobranças por emissor e regra fiscal por item (migration; os dados atuais viram a regra inicial dos itens)
- [ ] Validação no servidor e "regra fiscal pendente" nos itens sem regra
- [ ] Front-end: configuração por item, com a descrição de cada código ao lado
- [ ] Testes e `Documentação da API.md`; Plano 1 (Parte 12, regras fiscais) e `CLAUDE.md` atualizados

---


### Parte 22 — Multas dos estudantes: regra fixa no código por academia e cobrança automática

**Estado:** Pendente · **Depende de:** Partes 16 e 21, do suporte a guias em PDF feito na Tarefa 148 (back) e na Tarefa 52 (front) para a avaliação final, e de um executor de tarefas agendadas (o da Parte 21 do Plano 1, ou o padrão que a Facturação já usa, que dorme até a próxima data) · **Módulo:** Finanças

**Decisão (2026-12-15): a multa funciona como a avaliação final do superior (Parte 3).** A academia **não configura** a multa. A instituição nos entrega uma **guia com a regra de multas** dela, e **nós colocamos a regra direto no código**, por enquanto, porque é mais seguro. Substitui a ideia inicial de uma tela de configuração e de cobrança automática ajustável pela academia.

**Importante (conferido em 2026-12-15):** o modelo **não tem data de vencimento** da mensalidade (por isso o evento 34, lembrete de mensalidade em aberto, saiu do Plano 1). Multa por atraso precisa de uma data limite; **ela passa a fazer parte do mecanismo da academia**, escrita no código junto do resto da regra.

**Regras**
- **A guia de multas:** a academia envia um **PDF** pela página de multas, com uma breve explicação. É **só leitura, versionado e não afeta o código**: serve para nós lermos e implementarmos. O suporte já existe para a avaliação final (tabela `guias_avaliacao_final`, rotas `/academia/avaliacao-final/guia` e `/dominis/avaliacao-final/guias`); a tarefa o **generaliza para "guias de regras"** com o tipo `avaliacao_final` ou `multas` (**interpretação**, a confirmar) e a página de guias dos administradores identifica a academia e o tipo.
- **O mecanismo no código:** existe um **contrato** (o que o mecanismo recebe da mensalidade: valor, ano letivo, mês, datas, o que já foi pago; e o que devolve: as multas devidas, com valor e data) e **um mecanismo por academia**, ligado a ela por identificador estável. **Tudo o que a academia chamaria de configuração** (data limite, carência, valor fixo ou percentual, frequência, teto, a que cobranças se aplica) **vive no mecanismo**, nunca numa tela.
- **Academia sem mecanismo: não há multa** e nada é cobrado (nunca uma regra padrão silenciosa). Diferente da avaliação final, a **maioria das academias pode não ter multa**, e isso é normal: os **administradores só recebem aviso** quando há **guia enviada e mecanismo ainda não publicado** (o alerta persiste até publicar). A própria academia vê um texto genérico, sem detalhe da tecnologia do Spuri (regra 10): "Nenhuma regra de multa ativa" ou "Guia recebida, em análise".
- **A multa é uma cobrança própria**, do tipo `multa`, ligada à mensalidade de origem (valor calculado no servidor, validado, `NUMERIC(14,2)`). Entra no catálogo de cobranças da Parte 21, com a sua regra fiscal, e usa a reserva de dívida da Parte 16, de modo que **nunca nasce duas vezes** para o mesmo atraso (regra 8).
- **Geração automática sem consulta periódica ao banco** (NeonDB): uma tarefa dorme até a próxima data em que alguma multa vence (a mais próxima de todas as academias com mecanismo) e, ao acordar, gera as devidas. No arranque, ela se reconstrói com **uma** consulta.
- **Pagar a mensalidade antes do limite** não gera multa. **Anular a mensalidade** cancela a multa pendente (as pagas nunca se tocam, regra 7).
- **Sem efeito retroativo:** o mecanismo registra a **data em que entrou em vigor** e só atinge mensalidades cujo limite passa **depois** dela (a primeira instituição real entra em janeiro de 2027, regra 23).
- **Dispensar uma multa** (perdão) continua sendo uma ação da academia, com motivo e auditoria. Como mexe em dinheiro, **fica a confirmar** se a academia pode fazê-lo sozinha ou só os administradores, já que a ideia é manter tudo sob o nosso controle por enquanto.
- O pagador **vê a multa quando ela nasce**, como linha própria com a explicação; o aviso (e-mail e, se a academia ligou o SMS, SMS) usa o catálogo de notificações (Partes 24 e 25 do Plano 1 e a Parte 24 deste plano).
- **O vencimento da FT** (Parte 19) pode usar a data limite do mecanismo, nas academias que o têm (**a confirmar**).

**Como entra cada academia:** sempre que uma instituição quiser multa, **você entrega a guia dela** e o mecanismo é uma tarefa pequena (como na avaliação final). Não há entrada pendente agora, a não ser saber se a **primeira instituição** já tem regra de multa.

**Entregas**
- [ ] Guias de regras generalizadas (tipo `multas`), com a página da academia (envio, estado) e a dos administradores
- [ ] Contrato do mecanismo e registro por academia, com a data de entrada em vigor
- [ ] Cobrança do tipo `multa` e geração por tarefa agendada, idempotente, sem retroatividade
- [ ] Alerta aos administradores (guia enviada sem mecanismo) e texto genérico para a academia
- [ ] Front-end: página de multas (guia, estado e multas geradas) e linha da multa nos pagamentos
- [ ] Testes (limite, anulação, reinício da tarefa, concorrência, sem retroatividade) e `Documentação da API.md`

---

### Parte 28 — Revisão das regras de anulação, cancelamento e afins de cobrança   *(criada como Parte 12 pela Tarefa 150)*

**Estado:** Pendente · **Depende de:** Tarefa 53 (front-end, feita) e da decisão do dono do produto. **Pedido em 2026-12-14.** É a definição que a **Parte 17** (item "Regras revistas de anular, cancelar e reativar") aguarda.

Estamos **revendo as melhores regras** para a academia ou o secretário **anular, cancelar e executar operações parecidas** sobre uma cobrança (hoje existem as rotas de anulação e de cancelamento no back-end). Enquanto não houver regra nova, o **front-end deixou os botões desativados** (sem clique) e mostra o aviso de que as regras estão em revisão (Tarefa 53). O back-end continua como está até esta parte.

**A decidir (a confirmar):** quem pode (academia, secretário com permissão, só administrador), em que situações e prazos, se exige motivo e aprovação, o que acontece com pagamento já recebido e com o recibo ou a factura já emitidos (Parte 12 do Plano 1, Facturação), e o que fica registrado.

**Entregas**
- [ ] Definir as regras (**a confirmar** com o dono do produto)
- [ ] Ajustar o back-end às regras e decidir o destino das rotas atuais
- [ ] Reativar os botões no front-end conforme as regras e retirar o aviso de revisão
- [ ] Testes das regras novas (quem pode, quando pode, o que fica registrado)

---

### Parte 40 — Contratação conjunta de módulos   *(criada em 2026-12-24)*

**Estado:** Pendente · **Depende de:** Partes 39, 41 e 43.

**Já existe:** um pedido por módulo (`modulos_pedidos`), uma cobrança por pedido, e uma reserva de dívida por academia e módulo.

**Regras**
1. A academia escolhe **vários módulos de uma vez**, cada um com o seu plano (período). O limite de estudantes é **um só**, o da Gestão Acadêmica (Parte 41).
2. O servidor cota **uma linha por módulo** e o total; há **um pedido, uma cobrança, um método de pagamento**. A Gestão Acadêmica pode ir no mesmo pedido, e isso satisfaz a Parte 39.
3. **Tudo ou nada:** não há pagamento parcial. Cancelar, expirar ou falhar encerra o pedido inteiro.
4. O pagamento confirmado ativa **todas as linhas**, com idempotência por (cobrança, módulo): se uma ativação falhar, a repetição completa as que faltam sem somar prazo duas vezes.
5. Se algum dos módulos já tiver pedido aberto, o pedido conjunto é recusado inteiro (`409 pedido_pendente`, com o pedido aberto), sem criar parte dele.
6. Cada linha **congela os seus preços** e substitui a demonstração do próprio módulo.
7. Contratar um só módulo é o mesmo fluxo com uma linha (um único caminho no código).
8. A atribuição manual do `fpp` também aceita vários módulos, com um só código de confirmação e um só registo de pagamento.
9. Front-end em etapas (Parte 14): módulos → planos e limite → resumo → pagamento.

**A confirmar:** (a) os **tetos de valor** dos métodos de pagamento (um total conjunto pode ultrapassá-los); (b) na Parte 19, uma factura com uma linha por módulo (sugestão); (c) os pacotes de SMS entram no conjunto só depois da Parte 23 do Plano 1.

**Entregas**
- [ ] Migration das linhas do pedido (pedidos antigos viram pedidos de uma linha) · [ ] Cotação, cobrança e ativação conjuntas, com testes de repetição, falha a meio e concorrência · [ ] Atribuição manual conjunta · [ ] Telas · [ ] `Documentação da API.md` e ordem de deploy (back antes do front)

---

### Parte 54 — Contratação manual por solicitação   *(criada em 2026-12-28)*

**Estado:** Pendente · **Depende de:** Parte 40 (contratação conjunta).

**Objetivo:** a academia monta a encomenda e envia uma solicitação; o `fpp` marca-a como paga quando o dinheiro chega por fora da plataforma.

**Regras**
1. A academia personaliza a encomenda por etapas: **módulos → plano de cada um → limite de estudantes → resumo** (uma linha por módulo e o total) **→ enviar a solicitação**. Enviar **não cobra nem ativa nada**.
2. Usa a **mesma cotação e as mesmas regras** da contratação conjunta: Gestão Acadêmica obrigatória, limite único e diferenças de cobertura (Parte 41).
3. Estados: **pendente, paga, recusada, cancelada, expirada**. A academia acompanha e pode cancelar enquanto estiver pendente.
4. Os preços e o total ficam **congelados no envio, por 30 dias**. Passado o prazo, a solicitação expira.
5. **Uma só solicitação pendente** por academia.
6. Enquanto houver uma solicitação pendente, é **recusada qualquer mudança do limite** da academia (excedente, contratação, renovação ou atribuição manual direta), com a indicação de cancelar a solicitação primeiro.
7. Se a Gestão Acadêmica de que a solicitação depende **terminar antes** de ela ser marcada como paga, a solicitação tem de ser refeita.
8. O administrador vê as solicitações. Para marcar como paga, passa pela **atribuição manual e pela confirmação do pagamento à mão** que já existem: só o `fpp`, com motivo, forma de pagamento e código por e-mail.
9. **Um só código e um só registo de pagamento**; ativa todas as linhas ou nenhuma; repetir não ativa nem soma duas vezes.
10. A atribuição manual direta pelo `fpp`, sem solicitação, continua a existir.
11. O `fpp` é avisado por e-mail de cada solicitação nova, e a academia do resultado.

**Entregas**
- [ ] Back-end: migration da solicitação e das linhas (tabela CRUD, com auditoria); cotar e congelar; enviar, listar, cancelar, recusar e expirar; bloqueio das mudanças de limite; marcar como paga pela atribuição manual com ativação atómica; avisos por e-mail
- [ ] Front-end: etapas da encomenda (Parte 14), acompanhamento e cancelamento pela academia; lista, detalhe, recusa e "marcar como paga" no administrador
- [ ] Testes: preço congelado e expiração aos 30 dias; segunda solicitação pendente; mudança de limite recusada; Gestão terminada; repetição da confirmação; falha a meio não ativa nada; permissões (só `fpp` marca como paga)
- [ ] `Documentação da API.md`
- [ ] Ordem de deploy: back-end antes do front-end


---

# Fase 5 — Serviços e notificações

*As Partes 24 e 25 pertencem às notificações do Plano 1; a 24 espera ou se junta à Parte 21 dele.*


### Parte 23 — Serviços: eliminar um serviço

**Estado:** Pendente · **Depende de:** Parte 7 do Plano 1 (feita) · **Módulo:** Serviços

**Já existe:** o catálogo é fixo no código (Transporte e Atividade extracurricular) e a academia só **configura e disponibiliza** o que ele oferece e cria **dentro** dele rotas, veículos e atividades (Plano 1, Parte 7). **Não há como a academia deixar de prestar um serviço**; a Parte 7 tirou apenas a criação de serviços genéricos.

**Duas coisas diferentes** *(interpretação, a confirmar)*: o **serviço do catálogo** (Transporte, Atividade extracurricular), que a sua frase chama de "padrão", e o que a **academia cria dentro** dele (uma rota, um veículo, uma atividade).

**Regras**
- **Eliminar um serviço do catálogo não apaga nada do banco.** Significa que a academia **deixa de prestar o serviço**: novas adesões e solicitações param; **nenhuma cobrança futura é gerada**; as cobranças **não pagas** dos meses que faltam são canceladas e as **pagas nunca são tocadas** (a mesma regra da Parte 7); os vínculos ativos dos estudantes terminam com o motivo "serviço eliminado" e o histórico fica. A configuração antiga (preço, prazos, rotas) fica **arquivada**, e o serviço **volta a ficar disponível, sem configuração**, para a academia habilitar e configurar de novo (uma configuração nova, nunca a antiga ressuscitada).
- **Eliminar o que a academia criou** (rota, veículo, atividade) **apaga de verdade** quando **nada se refere a ele** (nenhum vínculo, adesão ou cobrança, nunca). Se algo se refere, a exclusão é **lógica**: some da vista da academia, o histórico e as cobranças pagas mantêm o nome e o preço do momento (regra 7). *(Você disse "deleta sim"; a regra 7 impede apagar o que prova uma cobrança paga, então entendi assim.)*
- **Sem modal:** a eliminação abre uma **subtela** que mostra o **impacto** (quantos estudantes vinculados, quantas cobranças serão canceladas, quantas pagas ficam) e pede o **motivo** e a confirmação.
- **Quem:** a academia e o secretário com a permissão de serviços que já existe (a tarefa confere o nome). **Com o módulo Serviços inativo** a eliminação continua permitida, porque só reduz o que se cobra (**a confirmar**).
- Os estudantes afetados são avisados (evento 39 do Anexo A do Plano 1, por e-mail e, se configurado, SMS). Tudo é auditado (regra 6), com a academia e as partes (regra 22).

**Entregas**
- [ ] Eliminar serviço do catálogo: bloqueio de novas adesões, cancelamento das cobranças futuras não pagas, encerramento dos vínculos, arquivo da configuração
- [ ] Reabilitar o serviço sem configuração
- [ ] Eliminar rota, veículo e atividade: exclusão física sem referências, lógica com referências
- [ ] Front-end: subtela de impacto e confirmação (sem modal)
- [ ] Testes (cobranças pagas intactas, reabilitação) e `Documentação da API.md`; Plano 1, Parte 7, atualizado

---


### Parte 24 — E-mail como canal de tudo o que o SMS faz

**Estado:** Pendente · **Depende de:** Parte 21 do Plano 1 (núcleo de notificações, Parcial). **Complementa** as Partes 23, 26 e 27 do Plano 1. Se a Parte 21 do Plano 1 ainda não tiver começado quando esta for pegar, as duas viram **uma única tarefa**, para o núcleo já nascer com o canal por evento.

**Já existe:** o Plano 1 prevê o e-mail **só como alternativa** quando a academia não tem cota de SMS (Parte 21, evento 14 da Parte 23) e o Anexo A marca "Sim" de e-mail em quase todos os eventos; o SMS Academia é configurável por evento. Falta o e-mail como **canal escolhido** para **tudo** o que hoje se faz por SMS.

**Regras**
- **Cada evento que a academia pode mandar por SMS pode ser mandado por e-mail**, e a academia escolhe o **canal por evento**: SMS, e-mail, os dois ou nenhum. Vale para o SMS Academia (Anexo A), o **SMS manual** (individual, coletivo e citação, Parte 26 do Plano 1) e o **agendado e automático** (Parte 27). Dá às instituições outra alternativa e **reduz o custo** do SMS.
- **Só e-mail verificado** (regra de contato da Parte 5 do Plano 1): no nível escolar, o do **encarregado**. Se o destinatário não tem e-mail verificado e o canal é só e-mail, a academia escolhe o que fazer: **usar SMS** (se houver cota) ou **não enviar**; nunca troca de canal em silêncio, para não gerar gasto inesperado.
- **O e-mail tem custo para o Spuri** (Brevo) e **limite no plano contratado**: teto diário por academia e limite por destinatário, como no SMS (sugestão).
- **Texto por canal:** o SMS continua com 160 caracteres; o e-mail tem assunto e corpo próprios por evento, e o comunicado manual por e-mail aceita texto maior.
- **Histórico único** (Parte 21 do Plano 1): a tabela já ganha a coluna do canal; a academia vê só o seu.
- **Módulo Comunicação (a confirmar):** o Plano 1 diz que o módulo está ativo "com cota de SMS". Isso **impediria uma instituição que só quer e-mail**. Proposta: o módulo ativo pela assinatura; **SMS exige cota, e-mail não**. Isso altera a definição da Parte 23 do Plano 1. A Parte 23 já está implementada com o módulo ativo por cota (Tarefa 164): mudar isto é trabalho desta Parte. Os eventos 21 a 24 (notas e faltas) **nunca** saem por SMS.

**Entregas**
- [ ] Canal por evento na configuração de notificações da academia (tabela da Parte 21 do Plano 1)
- [ ] E-mail para o SMS Academia, o SMS manual e o agendado/automático, com modelos por canal
- [ ] Regra de destinatário sem e-mail verificado; tetos e limites
- [ ] Front-end da configuração; histórico com o canal
- [ ] `Documentação da API.md`; Plano 1 (Partes 21, 23, 26 e 27 e o Anexo A) atualizado

---


### Parte 25 — Notificação aos administradores das compras das academias ✅

**Estado:** Implementado ✅ em 2026-12-29 (back-end: Tarefa 166, API 15.1.0, sem migration) · **Depende de:** nada (usa o núcleo de notificações da Parte 21 do Plano 1)

**Regras**
- **Novo evento 44** (continua o Anexo A do Plano 1, que recebe a linha quando for implementado): **"Academia pagou ou comprou algo do Spuri"**. Para: os **administradores**, por **e-mail**.
- **Gatilho:** o **pagamento confirmado** de uma cobrança do contexto Spuri (módulo, excedente, pacote de SMS), gravado na caixa de saída pelo **facto do ledger** que o confirma, **não** a criação da cobrança. (Ajustado em 2026-12-29: o texto anterior citava o gancho `aplicarEfeitosPagamento`, por onde o pagamento manual do FPP não passa.) Cobre também o **pagamento manual** (aí o e-mail diz quem o registrou).
- **Conteúdo:** academia (nome e código), o que foi comprado (módulo e plano, limite, excedente, pacote), valor, método, data e o número da cobrança, com o botão para a página no painel. **Nunca** vai segredo nem dado de pagamento.
- **Destinatários:** **todos os administradores ativos** com **e-mail verificado**, incluindo o papel `gerente` (confirmado em 2026-12-29). A função `GetAdminsParaNotificar` não serve aqui porque só escolhe `adm` e `fpp`.
- **Idempotência** (regra 8): uma notificação por cobrança e destinatário, mesmo que o webhook chegue duas vezes.

**Entregas**
- [x] Evento 44 no gancho de pagamento, com o modelo do e-mail e a idempotência (Tarefa 166)
- [x] Teste: webhook duplicado envia uma vez; pagamento manual identifica quem registrou (Tarefa 166)
- [x] Linha do evento 44 no Anexo A do Plano 1 e `Documentação da API.md` se houver rota (Tarefa 166)

---


# Fase 6 — Gestão acadêmica

*Eram as Partes 13 a 20 do Plano 1; as Partes 2 e 3 passaram para a Fase 1. A 7 espera a 2.*


### Parte 5 — Grupos do 4º ano de cursos técnicos   *(antiga Parte 16 do Plano 1)*

**Estado:** Parcial · **Depende de:** Parte 4 e 2B (2B-1, feita na Tarefa 134) do Plano 1

**Já existe (Tarefa 116):** no `4_ano_medio` não há turmas, há **grupos**. O registro da turma (tabela `projection_turmas`, CRUD desde a Tarefa 134) continua sendo a fonte (`tipo_agrupamento` derivado do nível) e já tem **`tema_trabalho`** (opcional, até 200 caracteres). Vínculo de estudantes, histórico por ano letivo, faltas e notas já dependem de `Turma`; **não criar agregado paralelo** (`Turma` é CRUD desde a Tarefa 134; a regra de não criar estrutura paralela vale para a tabela).

**O que falta**
- Dados: **mentor** (professor ativo da mesma academia), descrição, estado (em formação, em andamento, concluído) e data de defesa (sugestão). Um mentor pode orientar vários grupos (limite a definir na tarefa).
- Um estudante em **um só grupo por ano letivo**, matriculado no 4º ano técnico do mesmo curso. Grupo sem integrantes ou sem mentor não vai para "em andamento".
- Mudanças de mentor, tema e integrantes ficam em histórico; "concluído" é só leitura.
- **Cria/edita:** academia e secretário. **Vê:** o mentor (seus grupos), os integrantes e seus encarregados.
- Se o estudante deixar o 4º ano técnico (ex.: refazer matrícula, Parte 7 deste plano (antiga 18)), sai do grupo.

**Entregas**
- [x] Grupo = turma do 4º ano médio, com tema (Tarefa 116)
- [ ] Mentor, descrição, estado e histórico
- [ ] Regra de um grupo por estudante/ano e validação do curso
- [ ] Visões por perfil
- [ ] Front-end e Documentação da API

---


### Parte 8 — Sumários sequenciais   *(antiga Parte 19 do Plano 1)*

**Estado:** Pendente · **Depende de:** Parte 4 e 2B (2B-1, feita na Tarefa 134) do Plano 1

**Já existe (Tarefa 75; `internal/handlers/sumarios`; CRUD desde a Tarefa 134, em `internal/cadastros`):** o sumário pertence a uma academia e tem título, descrição, período, ano acadêmico, nível, curso (opcional) e **matéria**. **Não tem número de ordem**; a auditoria registra criado, dados atualizados e deletado. A tarefa confere como a listagem ordena hoje.

**Regras**
- Os sumários de uma **disciplina** (matéria) passam a poder ser **sequenciais**: cada um tem um **número de ordem** (1, 2, 3...) que define a ordem em que a matéria é dada. A sequência vale por (academia, matéria, curso quando houver, nível, ano acadêmico, período), a mesma chave que o sumário já usa (interpretação adotada).
- A sequência é **opcional** por disciplina; sem ela, o comportamento atual continua (a confirmar).
- Quem define e reordena: **só academia e secretário** (o secretário, com a permissão `sumarios.gerir` do catálogo da Parte 4 do Plano 1, que a academia concede). **O professor não gerencia sumários**: só os visualiza, na ordem.
- Numeração **sem lacunas e sem repetição**. O sumário novo nasce no fim (próximo número) ou numa posição escolhida, empurrando os seguintes.
- **Reordenar** = mover um sumário para outra posição, renumerando os afetados **numa só operação**. Duas pessoas ao mesmo tempo nunca geram número repetido (guarda de versão).
- Remover um sumário faz os seguintes subirem uma posição (a confirmar). O removido continua no histórico (regra 7).
- **Persistência (Parte 2B do Plano 1, regra 17):** o sumário já é CRUD (Tarefa 134). O número de ordem é uma coluna da tabela do sumário, e cada criação com posição, reordenação e remoção grava um registro de histórico (ordem anterior, nova e autor) na mesma transação.
- Estudantes, encarregados e professores veem os sumários **na ordem**. Módulo Gestão Acadêmica (`gestao_academica`).

**Entregas**
- [ ] Número de ordem na tabela do sumário, com unicidade por escopo (migration que roda do zero)
- [ ] Criar com posição, reordenar e remover renumerando, com registro de histórico
- [ ] Listagens ordenadas pela sequência
- [ ] Testes: sem lacuna e sem repetição, concorrência e histórico
- [ ] Front-end: ordenar (arrastar) e exibir a sequência
- [ ] Documentação da API atualizada

---


### Parte 4 — Horários das turmas   *(antiga Parte 15 do Plano 1)*

**Estado:** Pendente · **Depende de:** Parte 4 do Plano 1

**Já existe:** os horários em si, nada (os "sumários de aula" da Tarefa 75 são outra coisa). Desde a Tarefa 149 (2026-12-14) o vínculo do professor com a **turma** se faz na **gestão de turma**, e o vínculo com a **disciplina** fica no cadastro, por disciplina + ano acadêmico; os horários entram como o passo seguinte dessa gestão de turma.

**Regras**
- O horário é uma lista de aulas: turma, disciplina, professor, dia da semana, hora de início e fim (sala opcional).
- O professor vem do vínculo turma+disciplina (Parte 4 do Plano 1); não se agenda aula sem professor vinculado.
- **Conflito bloqueia salvar:** mesma turma com duas aulas ao mesmo tempo; mesmo professor em duas turmas ao mesmo tempo; mesma sala, se usada.
- Pertence ao período letivo da turma. Se o professor do vínculo muda, as aulas passam ao novo e os conflitos são revalidados.
- **Gerencia:** academia e secretário. **Vê:** professor (o seu), estudante e encarregado (o da turma), academia e secretário (todos). Módulo Gestão Acadêmica (`gestao_academica`).

**Entregas**
- [ ] Modelo, regras de conflito e rotas
- [ ] Visões por perfil
- [ ] Front-end: montagem e consulta do horário
- [ ] Documentação da API atualizada

---


### Parte 6 — Material de apoio   *(antiga Parte 17 do Plano 1)*

**Estado:** Pendente · **Depende de:** Partes 4 e 9 do Plano 1

**Já existe:** nada de material de apoio. Há camada de armazenamento (`internal/storage`, Mega ou local) e padrões de upload/download autenticado para reaproveitar.

**Regras**
- Tipos: **PDF, JPG e documentos do pacote Office** (Word, Excel, PowerPoint). Confere a extensão **e** o conteúdo real; outros são recusados.
- Limite por arquivo e cota por academia, ajustáveis na Parte 3 do Plano 1 (sugestão).
- Caminho montado **só por identificadores internos**, nome do arquivo higienizado (impede acessar outras pastas). Cada academia só enxerga a sua pasta.

| Nível | Caminho (dentro do diretório da academia) |
|---|---|
| Primário e Iº Ciclo | `/Material de Apoio/{N_ano_fundamental}/{identificador da matéria}/` |
| Ensino Médio | `/Material de Apoio/{identificador do curso}/{N_ano_medio}/{identificador da matéria}/` |
| Ensino Superior | `/Material de Apoio/{identificador do curso}/{identificador da matéria}/` |

- **Envia e remove:** academia, secretário e professor da disciplina, só na sua matéria (sugestão). **Baixa:** estudantes matriculados naquele ano/curso/matéria (o ano atual), seus encarregados, o professor da disciplina, academia e secretário.
- Download sempre pela API com verificação de acesso; sem link público permanente. Com o módulo Gestão Acadêmica inativo: só consultar e baixar (Parte 9 do Plano 1).

**Entregas**
- [ ] Upload com validação de tipo e conteúdo
- [ ] Estrutura de pastas por nível e controle de acesso
- [ ] Download autenticado
- [ ] Front-end e Documentação da API

---


### Parte 7 — Refazer matrícula   *(antiga Parte 18 do Plano 1)*

**Estado:** Pendente · **Depende de:** Parte 8 do Plano 1 e Parte 2 deste plano (antiga 13)

**Já existe:** não há rota dedicada para corrigir nível, ano ou curso da matrícula de um estudante (a Tarefa 94 só valida dependências ao trocar o nível escolar da academia).

**Regras**
- **Quem:** academia e secretário, só estudantes da própria academia; exige **motivo** e fica na auditoria.
- Mesma pessoa e mesma conta (credenciais não mudam). Muda a matrícula: nível, ano, curso e turma. Refazer para a mesma situação é recusado.
- A matrícula antiga fica no histórico como **"refeita"**, nunca apagada.
- **Cobranças não pagas** da antiga são canceladas e **recalculadas** pelo preço da nova (Parte 8 do Plano 1). **Cobranças pagas** não são apagadas nem devolvidas pelo sistema; a academia é avisada da diferença (a confirmar).
- **Notas e faltas** da matrícula errada ficam no histórico dela; a avaliação final antiga fica "anulada" e a nova começa do zero (a confirmar).
- Sai da turma e do grupo antigos. Horário e material de apoio seguem sozinhos a nova matrícula. O acesso do encarregado segue o novo nível (Parte 4 do Plano 1).

**Entregas**
- [ ] Rota e agregado de refazer matrícula, com motivo e histórico
- [ ] Efeitos em cobranças, notas/faltas, turma e grupo
- [ ] Front-end e Documentação da API

---


### Parte 38 — Interrupção, desvinculação e revinculação por normas da instituição *(sugestão; criada em 2026-12-22)*

**Estado:** Pendente · **Depende de:** Parte 33 e das normas e processos de cada instituição

**Regras**
- Seguem o desenho da avaliação final do superior (Parte 3): a instituição entrega as normas e o **mecanismo dela fica no código**, ligado por identificador estável, sem configuração pela academia.
- Academia sem mecanismo: os recursos continuam desativados, com o aviso da Parte 33.
- Com o mecanismo publicado, os botões são reativados para essa academia, e o **servidor** aplica as regras e recusa o que elas não permitem.

**Entregas**
- [ ] Receber as normas da primeira instituição
- [ ] Contrato do mecanismo, implementação, testes e reativação por academia

---


# Fase 7 — Comunidade e ajuda

*A Comunidade está bloqueada pelo preço do módulo; a Ajuda documenta o que as outras Partes entregam.*


### Parte 1 — Módulo Comunidade: Eventos

**Estado:** Pendente · **Depende de:** Partes 4 e 9 do Plano 1 e do preço do módulo · **Posição:** Fase 7 (era a primeira do plano; está bloqueada até o preço e os planos do módulo serem definidos)

**Já existe:** nada. Cuidado com o nome: o back-end já tem rotas `/eventos-estudante/:codigo` e `/eventos/:event_id`, que são **eventos de auditoria do ledger**. Os da Comunidade usam **`/comunidade/eventos`**.

**Regras**
- **Eventos** é a primeira funcionalidade do módulo.
- A academia e o secretário criam, editam, cancelam e **agendam** eventos: título, descrição, início e fim, local, **público-alvo** (todos, ou por tipo de usuário, nível, curso, turma) e estado (agendado, cancelado, realizado).
- Só vê quem é vinculado à academia **dentro do público-alvo**. Estudante do nível escolar: visível ao estudante e ao encarregado.
- Evento cancelado continua aparecendo como "cancelado"; mudança de data/hora marca "alterado"; o passado vira histórico só de leitura.
- Aviso por SMS (sugestão) usa a Parte 26 do Plano 1 e só aparece com o módulo Comunicação ativo (com cota de SMS). Avisos automáticos de evento aguardam o catálogo de notificações.
- Fora do escopo: confirmação de presença.

**Entregas**
- [ ] Módulo Comunidade (`comunidade`; rotas `/comunidade/...`) e permissões, declarando o módulo em todas as rotas
- [ ] Eventos: criar, editar, cancelar, agendar, público-alvo e visibilidade
- [ ] Front-end e Documentação da API

---

### Parte 26 — Guia de regras e processos na página "Ajuda"

**Estado:** Pendente · **Depende de:** Parte 14 (manifesto de páginas) e da terminologia da Parte 12. A primeira versão pode sair antes das outras Partes; **depois, cada Parte que muda uma regra visível às instituições atualiza o guia na mesma entrega** (entra no modelo de tarefa).

**Já existe:** o Guia de Configuração inicial e a subtela com as regras de cobrança dos módulos (pedido de 2026-12-12). **Não existe** a rota `/ajuda` no front-end `main` @ `165a8b9`.

**Regras**
- Nova página **`/ajuda`**, na barra lateral **antes de "Configurações"**, com o **guia/manual de regras e processos de cada módulo e recurso**, em forma **limitada**, porque é para as **instituições**: o que cada coisa faz, quando acontece, o que a academia precisa fazer. **Nada de tecnologia interna** (regra 10), de preços internos nem de detalhe de segurança.
- **Quem abre:** a conta da academia e o secretário (e o professor, só o que lhe diz respeito) (**a confirmar**). Os termos seguem o nível da academia (Disciplina ou Cadeira, a Parte 12).
- **Uma única fonte de texto**, no código e revisada como código, dividida por módulo e por nível (escolar ou superior). O Guia de Configuração e a subtela de regras de cobrança dos módulos **leem dela**, em vez de repetir o texto.
- Cada módulo tem a sua seção. Aparecem **os módulos ativos e os em consulta**, como na barra lateral (**a confirmar**).
- Sem modal e com busca.

**Entregas**
- [ ] Fonte única de texto por módulo e por nível; Guia de Configuração e regras de cobrança passam a lê-la
- [ ] Página `/ajuda` no manifesto de páginas, antes de "Configurações"
- [ ] Primeira versão para os módulos de hoje (Gestão Acadêmica, Finanças, Facturação, Comunicação, Serviços)
- [ ] Regra de processo: cada Parte atualiza o guia (modelo de tarefa)

---


## O que ainda preciso receber

**Entradas de sempre**
- **Preço e planos do módulo Comunidade** (Parte 1).
- **Parte 3:** as regras de avaliação de cada instituição de ensino superior, **sempre que uma for integrada** (você as entrega no momento); a da **primeira instituição**, que entra em janeiro de 2027, é a próxima: sem ela a avaliação final dessa instituição não é calculada.
- **Parte 22:** a guia de multas de cada instituição que quiser multa, **sempre que uma for integrada**. Preciso saber agora só se a **primeira instituição** já tem regra de multa.
- **Duas confirmações sobre o provedor PayPay** (Parte 6 do Plano 1, já implementada), detalhadas na seção seguinte: (1) se os pagamentos Express e Reference chegam sempre ao estado `TRADE_FINISHED`; (2) se o `seller_actual_amount` é o valor bruto pago ou já descontado das taxas.

**Decisões pedidas pelas Partes novas** (cada uma tem uma recomendação dentro da Parte; sem resposta, vale a recomendação)
1. **Ordem das fases** (cache e fundações antes das Partes 2 e 3; Comunidade no fim), ver "Ordem de execução".
2. **Cache (11):** o servidor tem **uma só instância** no Render?
3. **Facturação (19 a 21), a confirmar com o contabilista:** (a) receber um pagamento e **não emitir documento** quando o pagador não tem NIF é aceitável perante a AGT, ou é preciso manter o consumidor final? (b) o vencimento da FT emitida no ato do pagamento; (c) o formato do NIF de pessoa singular (pergunta 9 do Plano 1); (d) os valores iniciais de isenção dos itens de educação (pergunta 4 do Plano 1).
4. **NIF (20):** com o NIF da academia em falta, o **prazo do plano continua correndo** ou só começa quando houver NIF? A demonstração gratuita fica fora do bloqueio?
5. **Prazo do plano (18):** manter 1 mês = 30 dias (anual = 360 dias) ou usar meses de calendário?
6. **Anular, cancelar e reativar cobranças (17):** quais são as regras novas que você quer? Até lá os botões de anular e cancelar ficam desabilitados com o aviso.
7. **Resoluções manuais (17):** todos os administradores veem os casos das academias, ou só o `fpp`?
8. **Encarregados (15):** a academia pode abrir o PDF do documento do encarregado, ou só ver o número e se está completo?
9. **Serviços (23):** confirmo que apagar de verdade só vale quando nada se refere ao item (senão, exclusão lógica)? A eliminação é permitida com o módulo Serviços inativo?
10. **Notificações (24 e 25):** o módulo Comunicação passa a estar ativo pela assinatura, com SMS exigindo cota e e-mail não? "Administradores FPP" são todos os administradores ou só o papel `fpp`?
11. **Multas (22):** a academia pode **dispensar** uma multa sozinha, ou só os administradores? A FT usa a data limite do mecanismo como vencimento?
12. **Ajuda (26):** quem abre (academia, secretário, professor)? Aparecem só os módulos ativos e em consulta, como na barra lateral, ou todos?
13. **Termos (12):** a palavra "plataforma" sozinha também sai, ou só "plataforma de gestão"?
14. **Barra lateral (14):** uma academia que só usou a **demonstração** e gravou dados continua podendo consultar esses dados depois de ela acabar? Assumi que sim.

15. **Situação acadêmica (33):** o bloqueio fica só na tela, como o das cobranças (adotado), ou o **servidor** também deve recusar? Só na tela, a API continua a aceitar.
16. **Efeitos do bloqueio (33):** enquanto durar, o estudante vinculado não consegue apagar a própria conta, o desvinculado não consegue voltar e a academia não liberta vaga por desvinculação. Aceita? (Adotado: sim.)
17. **Provedores (36):** há um passo a passo de adesão do **PayPay**? E o "0,004" da Intelize corresponde a 0,4%? (O texto fica como está; é só para saber.)
18. **Credenciais de teste** da AppyPay e do PayPay (34).
19. **Renovação de um complementar sem Gestão Acadêmica paga para essa data (41):** respondido em 2026-12-27: vale o último limite contratado.
20. **Contratação conjunta (40):** quais são os tetos de valor dos seus métodos de pagamento?
21. **Guias (45):** os passos por módulo da tabela estão certos?

**Perguntas ainda por fazer à Intelize (37).** Ela respondeu quem envia as credenciais, mas **não respondeu sobre os webhooks**.
- Têm webhooks que avisem o nosso sistema do estado de um pagamento em tempo real?
- Qual é o endereço de produção, há ambiente de teste, e como se obtém e renova o token?
- Há documentação da API do GPO (Express)?
- Que formato e que intervalo deve ter o `num_referencia`, e como se fixa o valor exato de uma referência?
- Como se cancela uma referência ainda não paga?


## Dúvidas em aberto sobre o PayPay (Parte 6 do Plano 1)

Estas dúvidas não têm relação com o módulo Comunidade; ficam aqui por pedido, como pendências a resolver. Nada disto impede o uso do PayPay, só afina duas regras. A resposta vem do PayPay ou de um teste com credenciais de teste.

**Dúvida 1 — Os pagamentos Express e Reference chegam sempre ao estado `TRADE_FINISHED`?**
- **O que está implementado:** só `TRADE_FINISHED` (pagamento liquidado) quita a cobrança. `TRADE_SUCCESS` é tratado como aviso sem efeito, porque a documentação do PayPay recomenda ignorá-lo e só chama de concluído o `TRADE_FINISHED`.
- **Hipótese:** sim, todo pagamento concluído passa por `TRADE_FINISHED`, e o `TRADE_SUCCESS` é só um passo intermédio. É o que a documentação sugere, mas ela não diz se vale para os dois métodos.
- **Hipótese alternativa:** em algum método (por exemplo, Reference pago num caixa) o pedido fica em `TRADE_SUCCESS` e nunca avança. Nesse caso a cobrança **nunca quitaria** e o pagador ficaria com a dívida aberta, apesar de ter pago.
- **Como confirmar:** perguntar ao PayPay, ou, com credenciais de teste, pagar um pedido de cada método e consultar o estado (`trade_query`) logo a seguir e algumas horas depois.
- **O que muda se a alternativa for a verdadeira:** `TRADE_SUCCESS` (confirmado pela consulta ao vivo) passa a quitar, no método afetado. É uma alteração pequena na tradução de estados do provedor e nos testes.

**Dúvida 2 — O `seller_actual_amount` da consulta é o valor bruto pago ou já descontado das taxas?**
- **O que está implementado:** a regra de "pagamento divergente" compara o `amount` (valor do pedido no PayPay) com o valor cobrado. O `seller_actual_amount` não entra na comparação.
- **Hipótese A (bruto):** é o valor que o pagador pagou. Então a comparação passa a usá-lo também, o que apanha o caso de o pagador pagar um valor diferente do pedido, caso que a comparação só do `amount` não apanha.
- **Hipótese B (líquido de taxas):** é o que chegou à conta da escola depois das taxas do PayPay. Então comparar com o cobrado marcaria **todo** pagamento como divergente (por exemplo, 1470 contra 1500) e nenhuma cobrança quitaria. Nesse caso o campo continua de fora.
- **Qual parece mais provável:** não há como afirmar só pela documentação, que descreve o campo apenas como "valor real pago".
- **Como confirmar:** perguntar ao PayPay, ou, com credenciais de teste, pagar 1500 Kz e ver o que a consulta devolve: 1500 indica bruto; menos que 1500, líquido.
- **O que muda:** só se for bruto, acrescenta-se a comparação na consulta do provedor e um teste. Se for líquido, nada muda.

## Fora do escopo deste plano

- Confirmação de presença em eventos.
- Outras funcionalidades da Comunidade (ainda não definidas).
- **Multa configurável pela academia** (decidido em 2026-12-15: a regra fica fixa no código, por academia, a partir de uma guia).
- **Emitir documento fiscal para pagador sem NIF como consumidor final** (a Parte 20 revoga essa regra).
- Estornos e nota de crédito sobre o recibo (RC).
- Cache de respostas no servidor (a Parte 11 guarda só contadores de versão).

---

# Registro de andamento

Preencher a cada entrega.

| Data | Parte | Tarefa back | Tarefa front | Observação |
|---|---|---|---|---|
| 2026-11-22 | — | — | — | Plano criado: a Parte 28 (Módulo Comunidade: Eventos) do Plano 1 passou para cá. Só análise e planejamento |
| 2026-11-27 | — | — | — | Registadas aqui, por pedido, duas dúvidas em aberto sobre o PayPay (Parte 6 do Plano 1), com hipóteses. Sem relação com o módulo Comunidade; sem alteração de código |
| 2026-12-05 | — | — | — | A **Fase 6 — Gestão acadêmica** do Plano 1 (antigas Partes 13 a 20) passou para cá como **Partes 2 a 9**, com as dependências reescritas. Texto preservado; no cabeçalho das antigas Partes 14 e 18 a dependência "11" era engano de numeração e vale a da tabela (13, hoje Parte 2 deste plano). Só plano; sem alteração de código |
| 2026-12-06 | 10 (nova) | — | — | Criada a **Parte 10**, complemento da Parte 11 do Plano 1: bloquear a "Data de início" na atribuição manual quando a academia já tem plano pago em curso. Só front-end. Só plano; sem alteração de código |
| 2026-12-12 | 3 (adiantada em parte) | 148 | 52 | Urgência fora do plano (demonstração a uma instituição de ensino superior): guia de avaliação final em PDF no lugar dos passos de categorias e regras no Guia de Configuração; **a remoção do código da configuração por academia continua pendente na Parte 3** (nota na própria Parte). Também: demonstração com cadastro de estudantes e credenciais pendentes |
| 2026-12-14 | — | 149 | — | Fora do plano: professor por disciplina e vínculo de turma na gestão de turma; cadastro de academia por solicitação → aprovação; documento NIF opcional com estado pendente; encarregado mais velho que o estudante; guia de avaliação final em arquivo único. **A remoção da configuração de avaliação final (Parte 3) continua pendente.** |
| 2026-12-15 | 11 a 26 (novas) | — | — | **Reorganização do plano em seis fases** e entrada das Partes 11 a 26 (cache, termos, vínculo e referência, manifesto de páginas, encarregados, referência única de pagamento, resoluções manuais, prazo do plano, factura e recibo, NIF, isenção, multas, eliminar serviço, e-mail como canal, notificação de compras, ajuda). Deixou de existir um plano "principal": os dois planos são irmãos. Regras 21 a 24 novas. Só plano; sem alteração de código |
| 2026-12-15 | 3, 14, 17 | — | — | **A primeira instituição real é de ensino superior e ainda não está ativa (entra em pouco tempo):** as Partes 2 e 3 passaram a abrir o plano (Fase 1), para serem feitas antes de ela começar a usar; regra 23 mantida. Categorias de nota do superior fixas no código (`pp1`, `pp2`, `exame_final`, `exame_recurso`) mais as adicionais do mecanismo (recuperações). Envio da guia de avaliação final sai do Guia de Configuração para página própria em `/avaliacoes/`. Barra lateral agrupada por módulo e recurso: módulo ativo completo, inativo com dados só para consulta, nunca usado oculto. Pendência registrada na Parte 17 (botões desabilitados até as regras novas). Só plano; sem alteração de código |
| 2026-12-17 | 27, 28, 29 (novas; pedidas em 2026-12-14 como 11, 12 e 13) | 150 | 53 | Sincronização com o `main`. Tarefa 150 (back-end, API 7.4.0, migration 159): cadastro independente de academia volta a aceitar a senha de quem pede (guardada só como hash), disciplina obrigatória no professor, aprovações simultâneas dão 409. Tarefa 53 (front-end): subtelas no lugar de modais, botão Voltar único, assinatura em subtelas, /modulos, barra lateral por módulos, professor por disciplina, solicitações de cadastro. Criadas as Partes **27** (documento do NIF), **28** (regras de cobrança) e **29** (pendências da Tarefa 53), renumeradas por colisão com as Partes 11 a 26 |
| 2026-12-17 | 17 (parcial) | — | 53 | O front-end desabilitou os botões de anular e cancelar cobrança, com aviso de revisão; o Estado da Parte 17 passa a Parcial até a definição das regras (Parte 28). Back-end sem mudança |
| 2026-12-18 | 14 e 29 (parciais); 30 (nova) | 151 | 54 | Back-end (API 7.5.0, sem migration): estado do módulo ganha `situacao` (ativo, consulta, oculto); a consulta de módulo **nunca usado** passa a ser recusada (exceto o guia de configuração inicial); contrato das permissões do secretário gerado do catálogo. Front-end: manifesto único de páginas (barra, guard, módulo e rota inicial derivados dele), `Assistente` e o provedor em duas etapas, Vitest com 60 testes, itens de tela da Parte 29. Validado: `tsc`, ESLint sem avisos novos, build, testes do front; no back-end, PostgreSQL real e a suíte do `cmd/server` (ver a Tarefa 151). Não validado: navegador (visual, escuro, celular) e front com back-end real. **Criada a Parte 30** (urgente): demonstração gratuita só para quem não tem plano pago em curso |
| 2026-12-19 | 30 (implementada ✅); 15 (botão registrado) | 152 | 55 | Back-end (API 7.6.0, sem migration): demonstração só para quem não paga (409 `demonstracao_indisponivel_com_plano_pago`, `disponivel`, `plano_pago_em_curso`, `motivo_indisponivel`; o `Ativar` toma a mesma trava); reenvio de credenciais de secretário, professor e encarregado (Plano 1, Parte 28, em parte). Front-end: ver o documento da Tarefa 55. Nasce a Parte 31 (pedido em 2026-12-19) |
| 2026-12-22 | 14 e 29 (implementadas ✅); 33 (parcial) | 155 | 58, 59 | Back-end (API 8.2.0, sem migration): `prefixo` opcional nos campos de credencial do catálogo de provedores. Front-end: barra agrupada por contexto; provedor de pagamento em 5 etapas (rotação em 2) com teste de que nenhum segredo vai para a URL nem para o armazenamento; diálogos nativos (`alert`, `confirm`, `prompt`) trocados pelos do sistema, com **correção do erro em que cancelar aprovava um pedido** (primeira entrega da Parte 33, com teste permanente); testes das páginas de assinatura; revisão visual e teste contra o servidor real. Decisões pendentes na Parte 14 (agrupamento e inventário) |
| 2026-12-20 | 32 (nova); 2 (implementada ✅) | 153 | 56 | Pedido de 2026-12-19: **criada a Parte 32** (mostrar o recálculo da avaliação final nas telas, Fase 1, depois da Parte 3). Ajuste na Parte 2: o lançamento por planilha (notas e faltas) **não foi removido**: passou da academia para o professor (`/professor/lancar-notas` e `/professor/lancar-faltas`, com `GET /professor/sumarios`). Só plano nesta linha para a Parte 32; a Parte 2 está implementada (API 8.0.0) |
| 2026-12-22 | 11 (dividida); 33 a 38 (novas) | — | — | Só plano. Criada a Fase 0 (Partes 33 e 34). Achados por leitura do código em `12ebc53` e `52ade5b`: o "Cancelar" que aprova continua no `main`; a referência do PayPay deve perder-se na primeira consulta (não reproduzido); a AppyPay mostra JSON cru; a seção 19 da API está desatualizada |
| 2026-12-22 | 12 e 13 (implementadas ✅) | 154 | 57 | Partes 12 e 13 feitas. **Parte 12:** glossário Disciplina/Cadeira pelo nível da academia em todo texto da API e do front-end, "sistema de gestão", frases do `/assinatura` removidas, teste-guarda nos dois repositórios. **Parte 13:** regras 21 e 22 no `CLAUDE.md`; envoltório (academia, ator, conta, sujeito, partes, vínculo) no ledger e na `auditoria_crud`; histórico de vínculo de professor e secretário; regra 21 para encarregado; busca de encarregado e acesso às cobranças próprias corrigidos; secretário com o mesmo limite da academia (provado). Migration 161, API 8.1.0. Achado: a referência a "Parte 12" em `lib/regras-em-revisao.ts` e na regra 21 do `CLAUDE.md` do front-end é a Parte 28 (fica para a Parte 33) |
| 2026-12-22 | 33 (implementada ✅); 34 (parcial) | 156 | 60 | **Parte 33** (front-end): sobre a correção do «Cancelar» da Tarefa 59, ações de situação acadêmica sem clique e nomes completos. **Parte 34** (API 8.3.0, migration 162): bloco `referencia` em toda cobrança REF, perda na consulta corrigida, tela com entidade, referência, valor, validade e copiar. **Falta:** gerar e pagar uma referência no ambiente de teste da AppyPay e do PayPay. Também: grafia «acadêmico/a» nos dois repositórios |
| 2026-12-23 | 35 e 32 (implementadas ✅); 3 (parcial) | 157 | 61 | A primeira instituição passa para janeiro de 2027. **Parte 3** (API 9.0.0): avaliação final do superior fixa no código, configuração removida, avisos e página própria da guia; falta o mecanismo da instituição. **Parte 35** (migration `163`): limite sem teto e passo opcional. **Parte 32**: selo de recálculo, filtro e aviso. Apagado o manual da avaliação final configurável |
| 2026-12-23 | 14 (correções) | — | 62 | Só front-end. **Gestão de Cobranças** só da academia (o administrador via um item cuja tela o recusava); auditoria de todas as páginas por tipo e guarda genérico no manifesto. Etapas do provedor: **"← Passo anterior"** recua no histórico (nome da etapa feita igual), **"Voltar para provedores"** sai do assistente. Página do provedor sem o card "Antes de configurar" e sem manual; regras do provedor no manual de `/financas/configuracoes` |
| 2026-12-24 | 39 a 45 (novas); 11 (ajustada) | — | — | Só plano. Fases 2, 3 e 4: Gestão Acadêmica obrigatória, contratação conjunta, limite único de estudantes, DatePicker e seletor únicos, verificação do e-mail no cadastro, guia por módulo. Preços da tabela da Parte 41 conferidos executando `calculo.go` e `catalogo.go` |
| 2026-12-24 | 9 (implementada ✅); 15, 27 e 31 (parciais) | 158 | 63 | API 10.0.0 (breaking), migrations 164 e 165. Documento do encarregado na conta dele, passaporte (6 a 9 letras ou números), página de Encarregados, fim do alvará e e-mail do secretário obrigatório. As Partes **44** e **45**, que entraram na Fase 3 depois do pedido, **não** foram feitas. Em aberto: os PDFs de alvará (nenhum apagado) e os conflitos de documento da migração |
| 2026-12-25 | 9 e 27 (implementadas ✅); 15 e 31 (parciais) | 159 | 64 | Decisões sobre a Fase 3 (API 11.0.0, migration 166): só o encarregado altera o documento; sem academias em produção, saem a fila de conflitos e o inventário de alvarás. Correção das marcações das quatro Partes |
| 2026-12-26 | 15 e 31 (implementadas ✅) | 162 | 67 | API 13.0.0, sem migration. A API e as telas deixam de mostrar causas internas (ambiente, provedor, armazenamento, erro do SMS para quem não é administrador); confirmações de secretários e professores em subtela; tema escuro corrigido; encarregado achado por documento no cadastro |
| 2026-12-27 | 46 a 53 (novas); 41 (ajustada) | — | — | Só plano (decisões de 2026-12-26). Permissões legíveis, Facturação a 10 Kz por estudante por mês nos prazos do Ulemo, mensagens de erro por pacote, link de ativação, academia sem login com secretário administrador, um login com vários perfis, verificação de contatos e login por e-mail ou telefone. Juntado ao plano da Tarefa 162; base conferida por leitura: `ca4f119` e `af80586` |
| 2026-12-27 | 46, 39, 41 e 47 (implementadas ✅); 3 (marcada como implementada ✅) | 163 | 68 | API 14.0.0, sem migration. Gestão Acadêmica obrigatória e única dona do limite, diferença de cobertura no mesmo pedido, excedente da Gestão só acima de 1.000, Facturação a 10 Kz por estudante, nomes das permissões no perfil. Deploy: back-end e front-end juntos. |
| 2026-12-29 | 50, 36 e 25 (implementadas ✅) | 166 | 71 | API 15.1.0, sem migration. Secretário, professor e encarregado verificam e-mail e telefone no perfil; página de provedores com a ordem Intelize, AppyPay, PayPay e passo a passo em cartões; aviso de compra aos administradores (evento 44). Deploy: back-end e front-end em qualquer ordem. |
| 2026-12-29 | 54 (nova); 41 (correções) | 167 | 72 | API 16.0.0, migrations 170 e 171. Parte 54 só no plano. Parte 41: excedente nas renovações já pagas e cobertura com data de início. Na mesma entrega, do Plano 1: correções da Parte 23 e Partes 26 e 28. Deploy: back-end antes do front-end. |
| 2026-12-31 | 42 e 43 (implementadas ✅); 36 (revista) | 168 | 73 | API 17.0.0, sem migration. Corrigido o ciclo de pedidos do secretário; as páginas abrem antes de carregar; "instituição" nos textos; criado o Plano 3. Deploy: back-end e front-end em qualquer ordem. |
| 2027-01-01 | 48 (implementada ✅); Plano 1, Parte 2 (implementada ✅) | 169 | 74 | API 18.0.0, migration 172. Link de ativação no lugar da senha por e-mail; financeiro num só pacote. Deploy: back-end e front-end juntos. |

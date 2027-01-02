# Plano de Atualizações — Regras de Negócio e Partes (v2)

> Base: `Lista de tarefas.md` (2026-11-08) + `notificacoes_eventos_spuri.md` · Atualizado em 2026-12-19
> **Planos irmãos (2026-12-31):** este, o `Plano de Atualizações 2.md` e o `Plano de Atualizações 3.md` (finanças em produção). Nenhum é o principal e cada um tem a sua numeração.
> **Back-end verificado:** `rastreio-backend`, `main` @ `d9c47fd`, por leitura do código, das rotas e dos documentos de tarefa. A suíte de testes **não foi executada**.
> **Verificação de 2026-11-21 (Partes 8 e 13):** `rastreio-backend`, `main` @ `ffc13e2`. `gofmt`, `go vet` e `go test ./...` limpos, com os testes de integração executados em PostgreSQL 16.15 (Go 1.27.4; o CI usa 1.24.12). O front-end não foi reanalisado nessa verificação.
> **Front-end:** `rastreio-frontend`, `main` @ `740ce90` (2026-11-18), lido e validado com `tsc` e `eslint` na Tarefa 39. Os trechos do plano sobre telas que ainda não foram implementadas continuam vindo das regras do plano; cada tarefa de front começa pela análise do código.
> **Atualização de 2026-11-21 (módulos, serviços, facturação, passaporte, sumários):** só plano, sem código. `rastreio-backend`, `main` @ `ffc13e2` (o mesmo commit da verificação anterior): conferidos por leitura a estrutura de `internal/`, quem importa `internal/finance`, os status por nível do estudante, os campos de BI, o agregado `Sumario` e o agregado `ServicoExtra`. Nada foi executado. O front-end não foi reanalisado.
> **Verificação de 2026-11-23:** `rastreio-backend`, `main` @ `7f9b70e`: lidos o commit das Tarefas 130 e 131, os documentos dessas tarefas, o plano que o commit alterou, `internal/permissoes` e o reenvio de credenciais. O front-end é privado e não foi lido; o que consta dele vem do plano e dos documentos de tarefa.
> **Partes 4 e 5** estão implementadas (back-end `7f9b70e`, Tarefas 130 e 131; front-end, Tarefas 40 e 41), e os detalhes da implementação estão integrados nesta versão.
> **Atualização de 2026-11-23 (Parte 2B):** só plano, sem código. `rastreio-backend`, `main` @ `86ef281`: contados em `internal/db/safe_queries.go` 22 tipos de agregado e 165 tipos de evento. Entram a **Parte 2B** (modelo híbrido) e a regra 17; a planilha de custo operacional foi analisada. Nada foi executado; o front-end não foi lido.
> **Atualização de 2026-11-26 (Parte 2B, revisão da política):** `rastreio-backend`, `main` @ `14ff9dd` (Tarefas 134 e 135 já em produção). Lidos no código: quem consome os eventos de Academia, Admin e contas de pessoa, quem carrega esses agregados, os pontos de escrita no ledger e a leitura de credenciais. **Executado:** o renome das colunas da `auditoria_crud` numa transação desfeita (PostgreSQL 16: as 46 cadeias de hash continuaram válidas). A Parte 6 está em andamento em outro chat e **não foi alterada** por esta atualização. O front-end não foi lido.
> **Atualização de 2026-12-06 (Parte 2B, entrega 2B-2, Tarefa 144):** `rastreio-backend`, `main` @ `19f6b9c`. Implementada e validada: suíte completa (30 pacotes) em PostgreSQL 16.15, com os testes de integração ligados. **Validação feita com Go 1.22.2** (o ambiente não alcança o proxy de módulos; dependências `golang.org/x` trocadas por espelhos do GitHub numa cópia do `go.mod`, e 4 arquivos de teste que usam `t.Context()` rodaram com um overlay): o CI (Go 1.24.12) é quem confirma. O front-end não foi tocado.
> **Atualização de 2026-12-08 (Parte 2B, entrega 2B-4, e Parte 29, Tarefa 145 no back-end e 49 no front-end):** `rastreio-backend`, base `bbbaa76` (Tarefa 144) e `rastreio-frontend`, base `f3f6848` (Tarefa 48), **dos zips enviados** (o `git fetch` de `origin/main` não é possível no ambiente: repositório privado; conferir antes de aplicar). **Validação com Go 1.24.13** (o mesmo do CI) e PostgreSQL 16.15: suíte completa, 29 pacotes mais `cmd/server` com os testes de integração ligados (103 testes passando; os 2 saltados são `t.Skip` antigos da Tarefa 50, com decisão de design pendente), cada regra nova provada com revert → falha → restauração. Front: `tsc` e `eslint` limpos; o projeto não tem framework de testes.

> **Atualização de 2026-12-09 (Parte 2B, entrega 2B-5, Tarefa 146 no back-end; Tarefa 50 no front-end, landing e remoção da rota pública):** `rastreio-backend`, base `71da28b` (Tarefa 145), e `rastreio-frontend`, base `01c772f` (Tarefa 49), clonados do GitHub. **Validação com Go 1.22.2 e PostgreSQL 16.15** (o proxy de módulos não é alcançável: `golang.org/x` e `go-mega` trocados por espelhos do GitHub numa **cópia** do `go.mod`; os usos de `t.Context()` foram trocados só na cópia): suíte completa passando, **menos 1 falha que já existia em `main`** (`TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao`, ver a Tarefa 146). O CI (Go 1.24.12) é quem confirma. Front: `tsc` limpo e `eslint` com os mesmos 6 problemas antigos; `next build` não terminou no ambiente (rede).

> **Sincronização de 2026-12-17:** `rastreio-backend`, `main` @ `5f8a8e9` (Tarefa 150, API **7.4.0**) e `rastreio-frontend`, `main` @ `87ac444` (Tarefa 53), por clonagem. As Tarefas 148 a 150 (back-end) e 52 e 53 (front-end) são do **Plano de Atualizações 2** (demonstração do ensino superior, cadastro de academia por solicitação, professor por disciplina, subtelas e módulos no painel) e **não fecharam Partes deste plano**; só foram corrigidos aqui a numeração das próximas tarefas e o registro. Nada foi executado.

> **Atualização de 2026-12-26 (Partes 21 e 22, Tarefas 160 e 161 no back-end; 65 e 66 no front-end):** `rastreio-backend`, base `a281076`, e `rastreio-frontend`, base `a0d4560`, clonados do GitHub. Back-end: `gofmt`, `go build`, `go vet` e `go test -p 1 ./...` limpos num clone novo (33 pacotes, Go 1.24.11, PostgreSQL 16, integração ligada). Front-end: `tsc`, `eslint` e 171 testes. Brevo e SMS simulados.

> **Atualização de 2027-01-02 (só plano):** decisões sobre a documentação do Ulemo de 30/12/2026. A Facturação passa a ter **só FR e NC**, o Spuri passa a ser **Distribuidor IBA** e entram, no `Plano de Atualizações 3.md`, a **Parte 2** (conformidade Ulemo, **urgente**) e a **Parte 3** (vencimento das cobranças). `rastreio-backend`, `main` @ `612ad29`; `rastreio-frontend`, `main` @ `91532d0`; leitura do código, nada executado.

## O que mudou nesta versão

1. Plano conferido com o back-end: cada Parte tem **Estado** e o que **já existe** no código. Várias partes ficaram menores.
2. **Eventos** passa a ser funcionalidade do módulo **Comunidade**, tratado no `Plano de Atualizações 2.md`.
3. **Não há academias cadastradas**: removidas as migrações de dados e a "assinatura de migração".
4. **Pesquisa e Estatística** saiu do plano.
5. **Envios automáticos de SMS** redefinidos (Parte 27): academia → encarregados/estudantes; Spuri (FPP) → academias.
6. **Notificações** do arquivo anexo incorporadas: Partes 21 a 27 e Anexo A.
7. Nova seção **Como acompanhar o andamento** (logo abaixo) para marcar o que foi implementado.
8. **Atualização de 2026-11-21:** (a) Parte 8 ganha a **Garantia 4** (valor monetário com tipo e validação certos); (b) Parte 13 registra que **zerar por faltas já é só leitura em memória** (com teste que prova isso), que o recálculo **nunca grava nota**, e que o **código morto da avaliação final manual é eliminado**, sem suporte a legado; (c) a regra 3 passa a conter a **convenção de dinheiro**; (d) pontos 29 e 30 em "Interpretações adotadas".
9. **Atualização de 2026-11-21 (módulos, serviços, facturação, passaporte, sumários):** (a) **módulos, recursos e planos passam a ser definidos no código, e os preços são editáveis pelo FPP** (Gestão Acadêmica, Finanças, Facturação, Comunicação e Serviços); administradores deixam de criar planos (Parte 9); o bloqueio por módulo é feito em **middleware no back-end** e a **consulta continua**; (b) **novo modelo de cobrança por número de estudantes**: a academia define o **limite** ao contratar e paga **excedente** por módulo para ultrapassá-lo; **demonstração gratuita** de 15 dias (Partes 9 e 10); preços editáveis pelo FPP, valendo só para quem não tem o módulo contratado, e Finanças e Serviços a 15 Kz por estudante; (c) **toda cobrança pode ser marcada como paga manualmente**, com a mesma sequência de efeitos de um pagamento por provedor (Parte 11, nova); (d) **Serviços** vira catálogo nosso, com Transporte e Atividade extracurricular (Parte 7 reescrita, Parte 8 ajustada); (e) **Facturação** sobe para a Parte 12, logo depois das Partes 8 a 11, ganha cópia de segurança no Mega e envio do recibo por e-mail; (f) novas Partes **19** (sumários sequenciais) e **20** (passaporte no cadastro); (g) o pacote `finance` vai para `internal/handlers/finance` (Parte 2); (h) a Parte 23 passa a tratar os pacotes de SMS como **cota de envio**, complemento das Partes 26 e 27; (i) **renumeração** das partes depois da 10; (j) revisões do mesmo dia: o front permite navegar e bloqueia a ação com aviso (CTA) para a página de assinatura do módulo; a Comunidade e seus recursos vão para o `Plano de Atualizações 2.md`; o reset de credenciais de encarregado, professor e secretário vira a Parte 28; o evento 34 foi retirado.
10. **Atualização de 2026-11-23 (versão final):** as Partes 4 e 5 foram implementadas (Tarefas 130 e 131 no back-end; 40 e 41 no front-end), com os detalhes integrados ao plano; entram o passo 9 (versão da API em SemVer) e as interpretações 56 a 64; a seção de renumeração foi removida.
11. **Atualização de 2026-11-23 (Parte 2B):** nova **Parte 2B — Modelo híbrido: event sourcing só no que é sensível**, logo depois da Parte 2, com as listas aprovadas por você (o que fica em event sourcing e o que vai para CRUD), a **regra 17** e a nova redação da regra 6 (auditoria do CRUD). As Partes 16 e 19 passam a depender da 2B-1 e a Parte 28, da 2B-2; as Partes 7, 9, 12, 21 e 23 ganham uma nota de persistência; a Parte 19 deixa de depender do ledger e do `rebuild`. Interpretações 65 a 69.
12. **Atualização de 2026-11-26 (Parte 2B, política revista por você):** o critério de event sourcing fica mais estreito: **só o que serve de prova de um fato e de base para reconstruir outros dados** (dinheiro, nota, falta, avaliação, ano letivo, identidade e trajetória do estudante). **Academia, admin, secretário, professor, encarregado, permissões e vínculos saem do ledger** (CRUD com `auditoria_crud`), e o **estudante** fica com a identidade e a trajetória no ledger e o cadastro em tabela própria. Entram as regras 18 a 20; as entregas **2B-0** (política e auditoria), **2B-4** (contas) e **2B-5** (estudante); a 2B-2 ganha uma tabela única de credenciais; a comunicação é convertida dentro da Parte 21; e as Partes 20, 22 e 28 passam a depender das entregas novas. A 2B sai da sequência obrigatória porque a Parte 6 já foi iniciada. Interpretações 70 a 78.
13. **Atualização de 2026-12-05:** (a) a **Parte 11 (pagamento manual) foi implementada** (Tarefa 143 no back-end; 47 no front-end), liberando as Partes 12 e 23 (os pacotes de SMS e o recibo ligam-se ao mesmo gancho quando essas partes existirem); (b) a **Fase 6 — Gestão acadêmica** (antigas Partes 13 a 20) **passou para o `Plano de Atualizações 2.md`** (Partes 2 a 9 de lá), e este plano foi ajustado: as Partes 21 a 28 mantêm o número, e as dependências que apontavam para a Fase 6 apontam agora para o Plano 2.
14. **Atualização de 2026-12-06:** (a) a **entrega 2B-2 (credenciais) foi implementada** (Tarefa 144 no back-end; sem mudança no front-end), com a API em **7.0.1** (PATCH, sem mudar o contrato); (b) nova **Parte 29** (documentação de trabalho para o Claude, em `CLAUDE.md`, e correção do erro da página de assinatura), com as entregas 29-1 a 29-3; (c) o plano passa a dizer que a próxima tarefa de front-end é a **48** (o texto ainda dizia 44, mas a 47 já está feita). Interpretações 79 a 83.
15. **Atualização de 2026-12-08:** (a) a **entrega 2B-4 foi implementada** inteira (administradores, contas de pessoa e academia fora do ledger, mais o agregado próprio `AnoLetivoAcademia`; Tarefa 145 no back-end; sem mudança no front-end), com a API em **7.0.2** (PATCH); (b) a **Parte 29 foi implementada** (`CLAUDE.md` dos dois repositórios e a correção do erro da página de assinatura; Tarefa 145 no back-end e 49 no front-end). A Parte 28 deixa de depender da 2B-4.
16. **Atualização de 2026-12-09:** (a) a **entrega 2B-5 foi implementada** (cadastro do estudante fora do ledger: `estudante_cadastro`; Tarefa 146 no back-end), com a API em **7.0.3** (PATCH, sem mudar o contrato). Com ela, a 2B está feita **exceto a 2B-3 (condicional)**; (b) no front-end (Tarefa 50): módulo **Auditoria** na landing (incluído em todas as instituições, sem custo), seção "Porquê o Spuri" passou a pergunta do FAQ, Instagram `@spuri.ao`, **textos sem nenhum detalhe da tecnologia de proteção** (regra 12 do `CLAUDE.md` do front-end) e **cadastro público de instituição desabilitado no front-end** (a rota pública do back-end continua aberta, por decisão).
17. **Atualização de 2026-12-12:** (a) a **Parte 12 (Facturação com Ulemo) foi implementada** (Tarefa 147 no back-end; 51 no front-end), com a API em **7.1.0** (MINOR: só rotas novas) e a migration 156. O comprovativo do pagamento é a **FR** (factura/recibo), que não depende de nenhum outro documento; só com uma factura já emitida por ação do emissor sai um **RC** ligado a ela; (b) por pedido, a escolha do que fazer **quando faltam credenciais** passou a ser uma **configuração de cada emissor** (manual por omissão, ou emitir sozinho ao configurar); (c) as dúvidas fiscais e de contrato com o Ulemo estão na seção "Parte 12 — perguntas para o suporte do Ulemo e para o contabilista", com um exemplo simples para cada uma.
18. **Sincronização de 2026-12-17:** as Tarefas **148, 149 e 150** (API 7.2.0, 7.3.0 e 7.4.0) e a **52 e a 53** (front-end) foram aplicadas e estão descritas no `Plano de Atualizações 2.md` (Registro de andamento e Partes 27 a 29). Nenhuma Parte deste plano mudou de Estado. A Tarefa 149 mudou o cadastro público de academia (agora por solicitação e aprovação) e retirou as rotas de vínculo de professor; os trechos deste plano que descrevem o cadastro de academia como "ativação por admin" (Parte 9, "Já existe") descrevem o que havia antes, e a fonte atual é a `Documentação da API.md`.
19. **Atualização de 2026-12-19:** a **Parte 28 foi implementada em parte** (Tarefa 152 no back-end e 55 no front-end; API **7.6.0**, MINOR): o reenvio de credenciais de **secretário, professor e encarregado** (`POST /secretarios|professores|encarregados/:id/credenciais/reenviar`), no mesmo desenho do estudante. Falta só a **tela do encarregado**, que não existe e vem na Parte 15 do `Plano de Atualizações 2.md` (o botão já está registrado lá). Decisões tomadas na implementação, em "Resultado" da Parte 28: o secretário recebe por **e-mail** sempre que tem e-mail (decisão sua, para reduzir custo); a academia de cada educando do encarregado é lida do **ledger**; o estado "credenciais não entregues" é o `deve_alterar_senha` (sem migration). Na mesma tarefa, a **Parte 30 do Plano 2** (demonstração só para quem não paga).

20. **Atualização de 2027-01-02 (só plano):** a revisão da Parte 12 de 2026-12-15 (FT e depois RC; só com NIF do pagador) **foi cancelada**. Vale: **uma FR por pagamento**, pagador sem NIF como **consumidor final**, **NC** para corrigir. As perguntas ao Ulemo que a documentação nova responde estão marcadas na secção própria; as que ficam abertas passaram para o **Plano 3**.

21. **Atualização de 2027-01-02 (Parte 27):** SMS agendado e mensagens automáticas por data e recorrência implementados; eventos 45 e 46. Faltam os gatilhos por evento do sistema.

---

## Como acompanhar o andamento (marcar como implementado)

Este documento é a fonte do que falta fazer. **Sempre que uma atualização ou uma Parte for implementada, atualize-o na mesma entrega da tarefa:**

1. Na Parte, em **Entregas**, troque `[ ]` por `[x]` no item concluído e acrescente `(Tarefa N)` ao lado.
2. Quando **todos** os itens da Parte estiverem `[x]` (back-end e front-end aplicados), mude o **Estado** da Parte para **Implementado** e atualize a linha dela na tabela da Visão geral (Estado, Tarefa).
3. Estados: **Pendente** (nada feito) · **Parcial** (algo já existe ou só alguns itens marcados) · **Implementado** (todos os itens marcados).
4. Uma dependência só está liberada quando a Parte de que depende está **Implementada** (ou quando o item específico de que se depende está `[x]`).
5. Se a implementação mudar uma regra, corrija a regra no texto e anote em **Registro de andamento** (última seção).
6. O documento da tarefa e o texto do commit citam a Parte e os itens fechados (ex.: "Plano: Parte 5, itens 3 e 4").
7. Ou de preferência (prefiro assim), marcar com ✅, principalmente no fim do título da parte implementada
8. **Este arquivo (`docs/Planos de Atualização/Plano de Atualizações 1.md`) atualizado vai em TODA entrega de back-end**, dentro do zip, ao lado do documento da tarefa e da `Documentação da API.md` com a versão atualizada (passo 9), com os passos 1 a 7 já aplicados (itens marcados, Estado, tabela da Visão geral, ✅ e Registro de andamento). Uma entrega sem o plano atualizado está incompleta. Se a entrega for só de front-end, o plano vai mesmo assim no zip do back-end (ou em um zip avulso de `docs/`).
9. **A `Documentação da API.md` vai em toda entrega que mexe na API, com a linha `Versão atual:` (no topo) atualizada no formato de Versionamento Semântico `MAJOR.MINOR.PATCH`.** Escolha o número assim:
   - **MAJOR** — algo que funcionava deixa de funcionar para quem já consome a API: rota removida ou renomeada, campo JSON removido ou com outro significado, campo novo **obrigatório** num pedido, regra que passa a negar o que antes era permitido.
   - **MINOR** — acréscimo compatível: rota nova, campo novo opcional, permissão nova, código de erro novo em fluxo novo.
   - **PATCH** — correção de comportamento ou de texto sem mudar o contrato.
9.2 Atualizar também a versão no Dockerfile

   Atualize junto: `modificado:` no cabeçalho e a tabela **Versionamento da API** (seção 1.2 da documentação), com a versão, a(s) tarefa(s) e um resumo de uma linha. O documento da tarefa informa a versão anterior e a nova. Uma entrega que altera a API sem atualizar a versão está incompleta.

**Outras orientações**
- Cada Parte vira uma ou mais tarefas (modelo de criação de tarefa). Backend: **(atualização de 2026-12-17: a última tarefa aplicada é a 150 e as 138 a 150 já estão aplicadas; o que segue é o histórico anterior)** a última tarefa aplicada era a **137** e as **138** (2B-0) e **139** (fim da 2B-1) estão entregues, à espera de aplicação (a 130 fechou a Parte 4, a 131, a Parte 5, a 132 abriu a Parte 2B, a 133 converteu cursos e matérias, a 134 turmas e sumários, a 135 a configuração de faltas, a 136 a Parte 6, a 137 o back-end da Parte 7, a 138 a política e a auditoria da 2B-0, a 139 documentos extra, configuração do sistema e categorias de nota e a **144** as credenciais, a 2B-2, entregue, à espera de aplicação). **Com mais de um chat trabalhando ao mesmo tempo** (a Parte 6 corre em outro), o número da tarefa e o da migration **não são pré-atribuídos neste plano**: cada tarefa reserva o seu ao começar, conferindo o último em `origin/main` (`ls migrations | tail -3` e a pasta de tarefas) e dizendo qual reservou na primeira mensagem; se dois chats tomarem o mesmo número, o pacote aplicado por último é renumerado antes de aplicar. Front-end (numeração própria): a próxima é a **54** (as 48 a 53 estão feitas, ver o Plano 2; a 40 fechou a Parte 4, a 41, a Parte 5, a 42, a Parte 6, a 43, a Parte 7, a 44, a Parte 8, a 45 e a 46, a Parte 9 e a Parte 10 no front-end, e a 47, a Parte 11).
- **(sugestão)** = regra acrescentada por mim para fechar lacuna; pode ser cortada. **(a confirmar)** = decisão pendente, com padrão na seção final.
- Ordem de deploy padrão: back-end primeiro, depois front-end. Exceção: partes que removem funcionalidade (1 e 14, e a remoção da criação genérica de serviços na Parte 7): front-end primeiro.
- As partes estão na ordem de execução; as que não dependem uma da outra podem andar em paralelo (ver "Ordem de execução").

---

## Visão geral

| Parte | O que é | Depende de | Estado | Tarefa |
|---|---|---|---|---|
| **Fase 1 — Fundações** | | | | |
| 1 ✅ | Remover a matrícula pública | — | Implementado ✅ | 128 (back) · 38 (front) |
| 2 ✅ | Back-end em pacotes (refatoração) | 1 | Implementado ✅ | 129 e 169 (back) |
| 2B | Modelo híbrido: event sourcing só no que é sensível (2B-0 a 2B-2, 2B-4 e 2B-5; 2B-3 condicional) | 2 (2B-3: 8) | Implementado ✅, exceto a 2B-3 (condicional) | 132 (back: regra 17 e auditoria), 133 (back: cursos e matérias), 134 (back: turmas e sumários), 135 (back: configuração de faltas), 145 (back: 2B-4), 146 (back: 2B-5) |
| 3 ✅ | Configurações do sistema (variáveis de ambiente → banco) | 2 | Implementado ✅ | 129 (back) · 39 (front) |
| 4 ✅ | Usuários e permissões (encarregado, secretário, professor) | 2, 3 | Implementado ✅ | 130 (back) · 40 (front) |
| **Fase 2 — Credenciais** | | | | |
| 5 ✅ | Credenciais temporárias: ajustes do cadastro e do reset | 4 | Implementado ✅ | 131 (back) · 41 (front) |
| **Fase 3 — Finanças** | | | | |
| 6 ✅ | Provedor PayPay e troca de provedor | 2 (inclui `finance`), 4 | Implementado ✅ (validado contra servidor simulado; falta só o teste com credenciais reais do PayPay) | 136 (back) · 42 (front) |
| 7 | Serviços: catálogo fixo (Transporte e Atividade extracurricular) | 2 (inclui `finance`) | Implementada ✅ | 137 (back) · 43 (front) |
| 8 ✅ | Validação do módulo financeiro | 6, 7 | Implementada ✅ | 140 (back) · 44 (front) |
| **Fase 4 — Assinaturas e pagamento manual** | | | | |
| 9 ✅ | Módulos e assinaturas: catálogo no código, preço por limite de estudantes, demonstração, bloqueio e ativação | 4 | Implementada ✅ | 141 (back) · 45 (front) |
| 10 ✅ | Contratação paga de módulos e de excedente de estudantes | 8, 9 | Implementada ✅ | 142 (back) · 46 (front) |
| 11 ✅ | Pagamento manual (fora do sistema) | 4, 8, 10 | Implementada ✅ para estudantes e para módulos e excedente; falta só ligar os pacotes de SMS (Parte 23) e o recibo (Parte 12) ao mesmo gancho | 143 (back) · 47 (front) |
| **Fase 5 — Facturação** | | | | |
| 12 | Facturação com Ulemo | 8, 9, 10, 11 | Implementada ✅ (FR/RC automático, factura, nota de crédito, e-mail e cópia no Mega); falta ligar os pacotes de SMS (Parte 23). **Antes de qualquer emissão real: Parte 2 do Plano 3** (urgente) e Parte 19 do Plano 2 (saem a FT e o RC) | 147 (back) · 51 (front) |
| **Fase 6 — Gestão acadêmica** (movida para o `Plano de Atualizações 2.md`: Partes 2 a 9 de lá; as Partes 13 a 20 não existem mais aqui) | | | | |
| **Fase 7 — Comunicação e notificações** | | | | |
| 21 | Núcleo de notificações (e-mail e SMS) ✅ | 3, 5 | Implementado ✅ | 160 (back) · 65 (front) |
| 22 ✅ | Notificações de segurança e conta | 21, 2B-4 (a 2B-2 já está feita) | Implementada ✅ (login suspeito descartado) | 161 (back) · 66 (front) |
| 23 | Pacotes de SMS: cota de envio da academia | 8, 9, 10, 11, 21 | Implementada ✅ | 164 (back) · 69 (front) |
| 24 | Notificações acadêmicas | 4, Parte 2 do Plano 2 (antiga 13), 21, 23 | Implementada ✅ (regras novas de 2026-12-28) | 164 (back) · 69 (front) |
| 25 | Notificações financeiras e de serviços | 7, 8, 21, 23 | Parcial (falta o e-mail de recibo e factura: Parte 19 do Plano 2) | 164 (back) |
| 26 ✅ | SMS manual da academia (individual, coletivo, citação) | 9, 21, 23 | Implementada ✅ (2026-12-29) | 167 (back) · 72 (front) |
| 27 | SMS agendado e automático (academia e Spuri) | 26 | Parcial (faltam os gatilhos por evento do sistema) | |
| **Fase 8 — Credenciais complementares** | | | | |
| 28 ✅ | Reset de credenciais de encarregado, professor e secretário | 4, 5 (a 2B-2 e a 2B-4 já estão feitas) | Implementada ✅ (tela do encarregado conferida em 2026-12-29) | 152 (back) · 55 (front) |
| **Fase 9 — Ferramentas de trabalho** | | | | |
| 29 ✅ | Documentação de trabalho para o Claude (`CLAUDE.md` do back-end e do front-end) e correção do erro da página de assinatura | — (29-1 acompanha a 2B-5) | Implementado ✅ | 145 (back) · 49 (front) |

### Ordem de execução

**1. Sequência obrigatória.** Cada passo só começa quando o anterior fecha. As partes entre colchetes precisam estar prontas juntas, e `+` marca uma segunda parte de que o passo também depende:

`2 → [6 e 7] → 8 → (+ 9) 10 → 11 → (+ 21) 23 → 26 → 27`

Trilha da 2B (anda em paralelo à sequência, **uma tarefa por vez**): `2B-0 → 2B-1 (restante) → 2B-2 → 2B-4 e 2B-5`. A 2B-3 só vem depois da 8.

- A **2** (pacote `finance`) vem antes de **6** e **7**, porque as duas mexem nesse pacote. A **8** precisa das duas.
- A **2B** saiu da sequência obrigatória em 2026-11-26, porque a Parte **6** foi iniciada em outro chat antes de a 2B terminar. A regra antiga (2B antes de 6 e 7) existia porque as duas mexem nos mesmos arquivos (`handlers`, `safe_queries.go`, `main.go`); agora isso se resolve **aplicando uma tarefa de cada vez** e conferindo `main` antes de substituir (ver Cuidados). Quem espera a 2B: as antigas **16** e **19** (hoje Partes 5 e 8 do Plano 2) já estão liberadas (turmas e sumários, Tarefa 134); a antiga **20** (Parte 9 do Plano 2) espera a **2B-5**; a **22** espera a **21**, a **2B-2** e a **2B-4**; a **28** espera a **2B-2** e a **2B-4**. A **2B-3** é condicional: só vem depois da **8** e só se a medição pedir.
- A **10** precisa da **8** e da **9**. A **11** precisa da **10**.
- A **23** precisa da **11** e da **21**. A **26** precisa da **23**, e a **27**, da **26**.
- Dependem das partes da sequência, mas ficam fora dela: **12** (depois da 11), **22** (depois da 21, da 2B-2 e da 2B-4), **24** (depois da Parte 2 do Plano 2, da 21 e da 23) e **25** (depois da 7, 8, 21 e 23).
- As Partes **1, 3, 4 e 5** já foram feitas.
- **Entre planos (2027-01-02):** a Parte 12 só faz emissão real depois da **Parte 2 do Plano 3**; a Parte 25 fecha o e-mail do evento 30 com a **Parte 19 do Plano 2**.

**2. Etapas em ordem, com o que pode andar em paralelo.** Em cada etapa, a coluna "Em paralelo" pode ser feita em qualquer combinação, desde que a parte de que ela depende já tenha fechado.

| Etapa | Obrigatória | Em paralelo | Observação |
|---|---|---|---|
| 0 | 1, 3, 4, 5 (feitas) | — | Já aplicadas (commit `7f9b70e`; Tarefas 130, 131, 40 e 41) |
| 1 | 2 (pacote `finance`) | 21 (e, no Plano 2, as Partes 2 e 4, antigas 13 e 15) | Nenhuma dessas mexe em `finance`, em Turma, em Sumário nem na autenticação. A antiga 20 (Parte 9 do Plano 2) saiu daqui: espera a 2B-5 (mexe no cadastro do estudante). A 21 converte também a comunicação (2B) |
| 1B | 2B-0, 2B-1 (restante) e 2B-2 | 28 (depois da 2B-2 e da 2B-4); no Plano 2, as Partes 5 e 8 (antigas 16 e 19, liberadas desde a Tarefa 134) | Andam junto da etapa 2 (a Parte 6 foi iniciada antes). Uma tarefa de cada vez: a 2B mexe em `safe_queries.go` e `main.go`. A 2B-3 não entra aqui |
| 2 | 6 e 7 (andam juntas) | 9; 22 (se a 21, a 2B-2 e a 2B-4 já fecharam) | A 9 está no caminho crítico e só depende da 4. **A 6 já está em andamento (outro chat)** |
| 3 | 8 | 2B-3 (condicional); 2B-4 e 2B-5 (depois da 2B-2, uma de cada vez; podem começar antes, na etapa 2); no Plano 2, a Parte 6 (antiga 17, precisa da 9) e a Parte 9 (antiga 20, depois da 2B-5) | |
| 4 | 10 | no Plano 2, a Parte 7 (antiga 18, precisa da 8 e da Parte 2 do Plano 2) | |
| 5 | 11 | O que sobrou das etapas anteriores | |
| 6 | 12 e 23 | — | As duas só esperam a 11 (a 23 também espera a 21) |
| 7 | 24, 25 e 26 | — | Esperam a 23 (e a 21) |
| 8 | 27 | — | Espera a 26 |

**Cuidados com o paralelo**
- A **Parte 9** declara o módulo em **todas** as rotas. Se rodar ao mesmo tempo que partes que criam rotas (28... e, no Plano 2, as Partes 2, 4, 5 e 8), aplique a 9 por último ou reconfira as rotas novas depois, pela regra 11.
- Cada parte em paralelo é uma tarefa separada, com seu pacote de arquivos e seu documento de tarefa. Como cada entrega substitui arquivos inteiros, duas tarefas que mexam no **mesmo arquivo** se sobrescrevem: aplique uma de cada vez e rode o comando de divergência (`git fetch origin && git diff <commit-base> origin/main`) antes de substituir.
- **Mais de um chat ao mesmo tempo (Parte 6 e 2B):** os arquivos mais disputados são este plano, `safe_queries.go`, `politica_eventsourcing.go`, `main.go`, a `Documentação da API.md` e a versão no `Dockerfile`. Antes de aplicar qualquer pacote: `git fetch origin && git diff --stat <commit-base-do-pacote> origin/main`. Se aparecer um arquivo que o pacote também altera, avise antes: o pacote entregue depois reaplica a sua alteração **em cima** do arquivo novo, em vez de substituí-lo. No plano, cada chat altera só as suas Partes e o Registro de andamento. A versão da API é a que estiver em `main` na hora de aplicar, mais o PATCH ou MINOR da tarefa.
- Se preferir uma parte de cada vez, a ordem das etapas acima já serve como ordem única.

---

## Termos usados

- **Spuri**: a plataforma. **Administradores**: papéis `gerente`, `adm` e `fpp` (hierarquia existente). Atribuição e pagamento manual de módulos do Spuri: só `fpp`.
- **Academia**: a instituição. Cada academia só vê os próprios dados.
- **Nível escolar**: Ensino Primário e Iº Ciclo (1º–9º ano) e Ensino Médio. **Ensino superior** é separado.
- **Educando**: estudante do nível escolar. **Pagador**: estudante ou encarregado quando paga a academia; a academia, quando paga o Spuri.
- **Eventos (Comunidade)**: tratados no `Plano de Atualizações 2.md`.
- **Módulo**: conjunto de recursos vendido à academia (Gestão Acadêmica, Finanças, Facturação, Comunicação, Serviços). Definido no código (Parte 9).
- **Estudante ativo**: estudante **vinculado à academia** (vínculo atual; desvinculado ou de outra academia não conta) e com pelo menos um dos status por nível (`status_escolar_fundamental`, `status_escolar_medio`, `status_superior`) em `em_andamento`. `inativo` e `finalizado` não contam. Nomes e valores conferidos em `main` @ `ffc13e2`; a Parte 9 confirma a regra no código.
- **Limite de estudantes**: número que a academia define ao contratar ou expandir a **Gestão Acadêmica**; é o máximo de estudantes ativos que ela pode cadastrar no período, e os outros módulos cobrados por estudante herdam-no. **Excedente** = quantos a mais ela quer cadastrar (Parte 9; alterado em 2026-12-27 pela Parte 41 do Plano 2).
- **Pagamento manual**: cobrança paga **fora do sistema** e marcada como paga por quem tem permissão (Parte 11). Gera os mesmos efeitos de um pagamento confirmado pelo provedor.

## Regras que valem para todas as partes

1. **O back-end decide.** Permissão, assinatura e preço são validados no servidor; o front só esconde ou mostra.
2. **Isolamento.** Nenhuma academia acessa dados de outra.
3. **Dinheiro** em Kwanza (AOA/Kz), calculado no servidor, nunca recebido do cliente. **Convenção de valor monetário** (Tarefa 26): `NUMERIC(14,2)` no banco; `float64` no Go por causa do contrato do provedor (a AppyPay define `amount` como `number<double>`), sempre com `roundAmount` (2 casas, arredondando meio para longe do zero), somas arredondadas depois de acumular e **nunca `==` em valores monetários** (usar `amountsEqual`). Todo campo monetário novo passa pelo **validador único** da Parte 8 (finito, maior que zero, no máximo 2 casas, dentro do limite do `NUMERIC(14,2)`); entrada inválida é **rejeitada**, nunca arredondada em silêncio. Não se migra o tipo no Go (ver "Fora do escopo").
4. **Datas** no fuso de Luanda (UTC+1). Plano: 1 mês = 30 dias, calendário civil.
5. **Segredos** criptografados, nunca devolvidos em texto claro, nunca em log.
6. **Auditoria** em ação sensível: quem, quando, o quê. No que está em event sourcing, o ledger e `SaveWithAudit` já fazem isso; no que está em CRUD, a tabela de auditoria da Parte 2B (regra 17).
7. **Nada de histórico apagado:** pagamentos, notas, documentos fiscais e matrículas são arquivados ou anulados.
8. **Sem duplicidade:** repetir uma operação não gera cobrança, SMS, e-mail ou recibo em dobro.
9. **Menor de idade:** contato de estudante do nível escolar é sempre o do encarregado (regra única, Parte 5).
10. **Mensagens sensíveis são genéricas** quando o assunto é assinatura (Parte 9). Exceção: o aviso (CTA) de contratação do módulo, mostrado à academia.
11. **Todo recurso novo declara o módulo que o protege** (Parte 9). Depois da Parte 9, nada nasce sem proteção.
12. **Notificação de SMS paga pela academia nasce desligada.** O que o sistema "recomenda" não vem ligado por padrão (evita gasto indesejado).
13. **Cada parte atualiza a Documentação da API.md** (e a sua versão, no formato de Versionamento Semântico) e entrega migrations que rodam do zero.
14. **Cada parte atualiza este plano** (ver "Como acompanhar o andamento").
15. **Módulos que cobram por número de estudantes cobram pelo limite da Gestão Acadêmica** (alterado em 2026-12-27, Partes 39 e 41 do Plano 2): só a Gestão Acadêmica define o limite (o **máximo de estudantes ativos** que a academia pode cadastrar no período); Finanças, Facturação e Serviços herdam-no, só se contratam com a Gestão paga em curso, e nenhum fica a cobrir menos do que ela. Passar do limite exige pagar o **excedente** (Parte 9). A contagem de estudantes ativos serve só para conferir o limite.
16. **Toda cobrança pode ser marcada como paga manualmente** (estudante → academia e academia → Spuri), com a mesma sequência de efeitos de um pagamento por provedor (Parte 11).
17. **Event sourcing só no que é sensível** (Parte 2B). Só entra em event sourcing o que (a) **serve de prova de um fato** e é **base para reconstruir outros dados** (dinheiro, nota, falta, avaliação, ano letivo, identidade e trajetória do estudante) e (b) precisa responder "qual era o estado em tal data e quem mudou". O resto é CRUD, com a auditoria da Parte 2B (`auditoria_crud`: só inserção, hash encadeado, na mesma transação). Contas, acesso e permissões são CRUD: a auditoria dá a história e a alteração vale na hora. Nenhum agregado nem evento novo entra em event sourcing fora da lista aprovada (teste-guarda), e um evento que depende de dado em CRUD grava o valor do momento (snapshot). Vale para todas as partes.
18. **Uma tabela é do ledger ou é CRUD, nunca as duas.** Tabela reconstruída a partir do ledger não recebe coluna escrita por handler, e tabela CRUD não é esvaziada por reconstrução. Exceção declarada: a **projeção de efeito** (Tarefa 134), que continua registrada só para aplicar o efeito de um evento do ledger numa tabela CRUD, com auditoria e `Rebuild()` vazio.
19. **Credenciais ficam numa tabela própria** (`credenciais_conta`, 2B-2). Hash de senha, senha temporária e código de verificação **nunca** entram em evento, em payload de auditoria nem em log; a auditoria diz quem fez a ação e quando. O ledger também recusa esses campos (validador na gravação), como a `auditoria_crud` já recusa por trigger.
20. **Conta nunca é apagada de verdade.** Os fatos do ledger apontam para academia, admin, professor, secretário, encarregado e estudante por id ou código; a exclusão é lógica (`status = 'deletado'`) e a auditoria registra o motivo.

---

# Fase 1 — Fundações

### Parte 1 — Remover a matrícula pública ✅

**Estado:** Implementado ✅ (Tarefa 128 no back-end, Tarefa 38 no front-end) · **Depende de:** —

**Já existe (a remover):** rotas públicas `/solicitacao-matricula` (criar, busca, status, pagamento da matrícula); rotas de academia (aprovar, reprovar, cancelar, listar) e de admin; download de documentos da solicitação; agregado e projeção `SolicitacaoMatricula`; taxa de matrícula no módulo financeiro (`finance/matricula.go`, configurações em `/financeiro/matriculas/configuracoes`, efeitos de pagamento). Cerca de 2,5 mil linhas, fora os testes.

**Regras**
- Remover tudo isso, **sem flag, sem "desativado", sem código morto**. A partir daqui, estudante só é cadastrado pela academia (`/academia/estudante/register`) e, depois da Parte 4, pelo secretário.
- **Não confundir:** o cadastro público da **academia** (`/academia/cadastro`) continua. Só sai a matrícula pública de **estudante**.
- **Cuidado:** os documentos extra (`/academia/documentos-extra`) e parte das validações (`services/matricula_validation.go`) também servem ao cadastro feito pela academia. Separar o que é só da solicitação pública do que o cadastro reaproveita; o que o cadastro usa fica.
- Sem academias cadastradas, não há dados de produção a preservar. A tarefa deve conferir se o ledger tem eventos de teste da solicitação antes de tirar os tipos de evento da lista permitida (`safe_queries.go`) e do replay.

**Entregas**
- [x] Rotas públicas, de academia e de admin da solicitação removidas (Tarefa 128)
- [x] Agregado, projeção e eventos da solicitação removidos (Tarefa 128)
- [x] Taxa de matrícula removida do módulo financeiro (Tarefa 128)
- [x] Documentos extra e validações usadas pelo cadastro da academia preservados e testados (Tarefa 128)
- [x] Front-end: telas públicas e de gestão da solicitação removidas (Tarefa 38)
- [x] Documentação da API atualizada (Tarefa 128)

---

### Parte 2 — Back-end em pacotes ✅

**Estado:** Implementado ✅ (Tarefa 129: os módulos; Tarefa 169: o pacote `finance`) · **Depende de:** 1

**Já existe:** `internal/handlers` é **um único pacote com 61 arquivos** (fora testes). `finance`, `projections`, `domain/aggregates`, `services`, `middleware`, `storage` já são pacotes. `finance` é a camada de serviço do financeiro e fica **fora** da pasta dos módulos (`internal/finance`); o HTTP do financeiro (`financeiro_*.go`, `mensalidade_handlers.go`, `efeitos_pagamento.go`) ainda está solto em `internal/handlers`. `internal/finance` é importado por `cmd/server`, por `internal/handlers`, por `apoio` e por `servicosextras` (conferido em `main` @ `7f9b70e`).

**Regras**
- Refatoração pura: mesmas rotas, respostas, regras e tabelas.
- Um pacote por módulo: Notas, Faltas, Estudantes, Turmas, Avaliações, Comunicação e os demais que o código mostrar (cursos, matérias, serviços extras, sumários...).
- Pacotes de módulo **não importam uns aos outros**. O que é comum vai para um pacote de apoio.
- Uma entrega por pacote; a suíte completa dá o mesmo resultado antes e depois.
- **Pacote `finance` no mesmo diretório dos outros (2026-11-21):** `internal/finance` (serviço) e o HTTP do financeiro viram **um só pacote**, `internal/handlers/finance/`, ao lado de `notas/`, `turmas/` etc. Interpretação adotada: nome do pacote `finance`, um pacote só (ver ponto 31 de "Interpretações").
- **Cuidado com os imports:** `apoio` e `servicosextras` já importam `finance`, e a regra "pacotes de módulo não se importam" tem teste (`TestPacotesDeModuloNaoSeImportam`). A tarefa lê esses imports e decide: mover para `apoio` o que for comum, ou tratar `finance` como pacote de base permitido no teste, com o motivo escrito.
- **Ordem:** o financeiro agora entra **antes das Partes 6 e 7** (PayPay e serviços mexem em `finance`), para não escrever código novo no caminho antigo e mover depois. As Partes 4 e 5 já foram aplicadas, então a mudança pode começar já.

**Entregas**
- [x] Pacote de apoio (helpers comuns de `handlers/helpers.go`) (Tarefa 129: `internal/handlers/apoio` e, para helpers de teste, `internal/handlers/testsupport`)
- [x] Notas · [x] Faltas · [x] Estudantes · [x] Turmas · [x] Avaliações · [x] Comunicação (Tarefa 129)
- [x] Demais módulos (cursos, matérias, sumários, serviços extras, documentos) (Tarefa 129; também academias, administradores, autenticação, lotes e registros)
- [x] ✅ Financeiro (Tarefa 169): `internal/finance` e o HTTP do financeiro viram `internal/handlers/finance/` (antes das Partes 6 e 7; mesmas rotas, respostas, regras e tabelas; suíte idêntica antes e depois)

**Como ficou (Tarefa 129)**
- `internal/handlers/<módulo>/` para academias, administradores, autenticacao, avaliacoes, comunicacao, cursos, documentos, estudantes, faltas, lotes, materias, notas, registros, servicosextras, sumarios e turmas. `internal/handlers` guarda só o HTTP do financeiro.
- `apoio` guarda o que mais de um módulo usa (helpers HTTP, o motor da avaliação final, a infraestrutura de lotes, o cadastro de estudante reaproveitado pelo cadastro em lote). Cada módulo ficou com os seus próprios wrappers de lote e itens de job (`CriarCursoBatch`, `AtivarAcademiaJobItem`...); só a infraestrutura genérica é compartilhada.
- A regra "módulos não se importam" tem teste: `TestPacotesDeModuloNaoSeImportam` (pacote `apoio`).
- Para efeito da regra 4 de "Como acompanhar", as Partes 3 e 4 estão liberadas.

**Como ficou o pacote `finance` (Tarefa 169)**
- `internal/handlers/finance/` é o financeiro inteiro (serviço e HTTP). `internal/finance` e o pacote `internal/handlers` (raiz) deixaram de existir.
- **Ciclo `apoio` ↔ financeiro:** o que em `apoio` usava o financeiro saiu: `FinanceiroService`, `FinanceError` e `SolicitacaoServicoExtraParaPagador` vieram para `finance`; o catálogo de serviços extras do pagador foi para `servicosextras` (`apoio.CatalogoParaPagador` recebe o filtro de métodos como parâmetro).
- **Ciclo `modulos` ↔ financeiro:** `modulos` deixou de importar o financeiro; os tipos, erros e a validação que os dois trocam estão em `internal/modulos/contrato_financeiro.go` e `finance` expõe-nos como aliases. Era obrigatório: `apoio`, `middleware` e `notificacoes` importam `modulos`, e o HTTP do financeiro precisa deles.
- `finance` é **pacote de base**: `assinaturas`, `comunicacao` e `servicosextras` importam-no (`TestPacotesDeModuloNaoSeImportam` permite só ele além de `apoio`).
- Refatoração pura: os mesmos 1.666 testes pelo nome, cada um com o mesmo resultado (1.663 passam, 3 saltados), e as mesmas 388 rotas com as mesmas cadeias de middlewares.

---

### Parte 2B — Modelo híbrido: event sourcing só no que é sensível

**Estado:** Parcial (2B-1: regra 17 e auditoria, Tarefa 132; cursos e matérias, 133; turmas e sumários, 134; configuração de faltas, 135; 2B-0, Tarefa 138; documentos extra, configuração do sistema e categorias de nota, Tarefa 139. 2B-2 (credenciais), Tarefa 144. 2B-4 (contas e academia fora do ledger), Tarefa 145. 2B-5 (cadastro do estudante), Tarefa 146. Falta só a 2B-3, condicional, e a comunicação, que a Parte 21 converte) · **Depende de:** 2; 8 (entrega 2B-3, condicional)

**Por quê (2026-11-23):** a whitelist do ledger tem hoje 22 tipos de agregado e 165 tipos de evento (`internal/db/safe_queries.go`, `main` @ `86ef281`), e cada funcionalidade exige evento, agregado, whitelist e projeção. O custo aparece no código: três vezes o evento faltou na whitelist e a rota devolveu 500 sempre (`NotaCorrigida`/`FaltaCorrigida`, alteração de NIF e Sumário). Os eventos de senha de estudante, admin, academia e contas de pessoa gravam o hash bcrypt num ledger imutável. A confiabilidade do que fica já existe: cadeia de hash (`verify_hash_chain`) e proteção contra truncate (migration 029). Pela planilha de custo operacional, o banco custa 4,0% (cenário 1) e 0,5% (cenário 5) da receita na modalidade Preço fixo; o argumento é **manutenção, segurança e a janela sem academias** (depois da primeira academia real, os tipos de evento ficam para sempre), não a fatura. O que mais pesa na planilha é e-mail e SMS (83% do custo no cenário 5), definido pelas Partes 21 a 27.

**Critério (revisto em 2026-11-26, por você):** só entra em event sourcing o que (a) **serve de prova de um fato** e é **base para reconstruir outros dados** (dinheiro, nota, falta, avaliação, ano letivo, identidade e trajetória do estudante) e (b) precisa responder "qual era o estado em tal data e quem mudou". O resto é CRUD, com auditoria. Contas, acesso e permissões são CRUD porque a mudança vale na hora (o middleware lê o status em tabela) e a `auditoria_crud` já dá a cadeia de hash e a história. A versão de 2026-11-23 mantinha identidade, permissões e contas no ledger.

**Fica em event sourcing** (lista aprovada em 2026-11-23 e **revista em 2026-11-26**)
- **Dinheiro:** cobranças e pagamentos (solicitada, criada, falhou, cancelada, conflito pós-cancelamento, pagamento externo e manual registrado, `MensalidadePaga`, `MensalidadesCobrancaConfirmada`, `ServicoExtraLancamentoPago`); obrigações de mensalidade e de serviço extra anuladas e reativadas; configuração de mensalidade e mês de início de cobrança; solicitações de serviço extra (criada, aprovada, vinculada, reprovada, cancelada); períodos de assinatura de módulo e cobranças do Spuri (Partes 9 a 11).
- **Notas, faltas e resultados:** notas registradas e corrigidas; faltas registradas, corrigidas e eliminadas; avaliação final (escolar e superior), aprovação e reprovação e o recálculo da Parte 2 do Plano 2 (antiga 13).
- **Estudante, identidade e trajetória:** criação com vínculo, desvinculação, reintegração, interrupção, abandono e retoma (fundamental, médio e superior), equivalências, ingresso no superior, alteração de curso, eliminação e refazer matrícula (Parte 7 do Plano 2, antiga 18); dados críticos (nome, BI do estudante e do encarregado, data de nascimento, passaporte da Parte 9 do Plano 2, antiga 20) e as solicitações de edição (criada, aprovada, reprovada). **Na 2B-5**, o evento de criação passa a levar só a identidade e o vínculo: sem hash de senha e sem contato; o cadastro (contato, endereço e dados não críticos) fica em tabela própria.
- **Ano letivo:** `AnoLetivoAcademiaDefinido` e `AnoLetivoAcademiaFinalizado`. Condicionam a validade das notas e das faltas, e finalizar fecha as contas do ano. Hoje estão dentro do agregado `Academia`; quando a academia sair do ledger (2B-4) eles ficam num agregado próprio. **Desenho (decidido na 2B-0, Tarefa 138):** tipo de agregado `AnoLetivoAcademia`, com ID determinístico derivado do ID da academia (como era o da configuração de faltas), mesmos nomes de evento e mesmo conteúdo, incluindo o `CodigoAcademia` do momento. Os eventos antigos ficam congelados dentro dos streams de `Academia` (não há academias: nada se migra) e a projeção do ano letivo consome os dois tipos de agregado. Como pela regra 18 nenhuma projeção reconstruível escreve em tabela CRUD, o ano letivo ganha **tabela de projeção própria** (reconstruível), e as colunas de ano letivo que hoje estão em `projection_academias` saem de lá; as leituras (`AcademiaDTO`) passam a juntar as duas tabelas. A 2B-4 não precisa de nada além disto para separar o ano letivo.
- **Solicitações aprovadas:** de alteração de NIF da academia e de edição de dado crítico do estudante (criada, aprovada, reprovada). A mudança aprovada é gravada em CRUD, com a auditoria apontando para o código da solicitação.

**Vai para CRUD** (lista aprovada por você em 2026-11-23)
- **Catálogos e estrutura:** cursos, matérias (período e pendência), turmas (incluindo adicionar e remover estudante e encerrar), grupos do 4º ano (mentor, descrição, estado), serviços extra e categorias de serviço, documentos extra, Transporte e atividades (rotas, veículos, horários), horários das turmas e material de apoio.
- **Configurações:** configuração de faltas, configuração do sistema, categorias de nota, lista de anos que a academia oferece (`anos_academicos`; **não** é o ano letivo definido e finalizado, que fica em event sourcing), documentos obrigatórios da academia, "aceitar passaporte", remetente de comunicação e provedor de pagamento escolhido.
- **Dados cadastrais não críticos:** dados gerais de academia e admin, dados das contas de secretário, professor e encarregado, dados pessoais do estudante fora os críticos, relação do encarregado, vínculo professor↔turma+disciplina (com início e fim) e metadados de documentos. Na 2B-5, o cadastro do estudante (contato, endereço e dados não críticos) em tabela própria.
- **Contas e acesso (2B-4):** academia (criada, ativada, desativada com motivo, eliminada, dados, cursos, documentos obrigatórios e anos que oferece), admin (criado, ativado, desativado, eliminado, role e dados), contas de secretário, professor e encarregado (criada, ativada, desativada, eliminada, dados), permissões do secretário, vínculo e desvínculo encarregado↔educando e vínculo professor↔turma+disciplina (com início e fim). `AcaoAdminRegistrada` vira ação de auditoria, salvo se o levantamento da 2B-0 achar uso que só o ledger atenda.
- **Conteúdo e comunicação:** sumários de aula (com número de ordem e histórico), eventos da Comunidade, mensagens de comunicação, histórico de notificações, agendamentos e regras automáticas.
- **Preços e cotas:** preços de módulos e pacotes (com versões) e cota de SMS (decremento atômico).
- **Documentos fiscais emitidos:** tabela imutável depois da emissão.
- **Autenticação e segurança (entrega 2B-2):** senha (alterada e temporária; estudante, admin, academia e contas de pessoa), 2FA e verificação de e-mail, tudo em `credenciais_conta` (regra 19).
- **Pagamentos, operacional (entrega 2B-3, condicional):** webhooks brutos, QR code, cobrança consultada e credenciais do provedor (configurar, remover, rotacionar segredo, arquivar e purgar).

**Auditoria do que fica em CRUD:** uma tabela de auditoria só de inserção (ator, tipo do ator, IP, ação, entidade, antes e depois, motivo), gravada **na mesma transação** da alteração. A tabela é `auditoria_crud` (migration 142): UPDATE, DELETE e TRUNCATE são bloqueados por trigger, como no ledger (a aplicação e as migrations usam a mesma role, então revogar permissão não bastaria), e o hash é encadeado por entidade como o do ledger. Onde se precisa do estado numa data (preços, vínculo professor↔turma+disciplina), a tabela guarda versões, ou início e fim, sem apagar as anteriores. A ação administrativa passa a ser uma ação de auditoria (2B-4).

**Regras**
- **Snapshot:** todo evento que fica em event sourcing e depende de dado em CRUD grava o valor do momento: preço do serviço, rótulo da categoria de nota, limite de faltas aplicado, nome do curso. Sem isso, editar o CRUD reescreve a explicação do passado.
- **Senhas:** o hash bcrypt fica só em `credenciais_conta` (regra 19). A auditoria diz quem alterou e quando, **sem o hash**, e o código de verificação nunca vai para a auditoria. O hash do admin FPP que já está em `AdminCriado` no ledger de produção **não pode ser apagado**; a 2B-2 força a troca da senha dele depois de aplicada, o que torna o hash antigo inútil.
- **Eventos antigos:** como não há academias, a tarefa confere se o ledger só tem dados de teste e **remove** os tipos de evento da whitelist e do replay (como a Parte 1). Se houver dado real, os tipos ficam aceitos e congelados, nunca apagados. Exceção conhecida: o admin FPP é real e já tem hash no ledger (ver Senhas).
- **Teste-guarda (negar por padrão):** a lista aprovada de agregados e eventos fica em código, e um teste percorre a whitelist e os agregados e falha se surgir um fora dela (mesmo padrão de `internal/permissoes` e de `TestPacotesDeModuloNaoSeImportam`). A tarefa prova o teste desfazendo a regra. **Feito na Tarefa 132** (`politica_eventsourcing.go` e `politica_eventsourcing_test.go`): todo tipo da whitelist e do código tem de estar aprovado, pendente de conversão (com a entrega 2B-1, 2B-2, 2B-3 ou Parte 7) ou convertido histórico (congelado); fora disso o teste falha. Conversão concluída = o tipo sai da lista de pendentes (e da whitelist, ou vai para convertidos se ficar congelado).
- **Conversão por agregado:** uma entrega interna por agregado ou grupo. O handler grava direto na tabela, em transação, com a auditoria; a projeção atual vira a tabela de registro (nada se migra, pois não há academias); saem o agregado, os eventos e o handler de projeção. Mesmas rotas, respostas, regras e permissões.
- **Tabelas CRUD e reconstrução (descoberto na Tarefa 133):** a reconstrução da projeção de academias faz `TRUNCATE ... CASCADE`, e cursos e matérias tinham chave estrangeira para ela, então reconstruir as academias apagaria todos eles, e, como deixaram de vir do ledger, sem volta. A migration 143 tirou essas chaves; a existência da academia passou a ser exigida pelo código, na mesma transação da gravação. **Regra para toda conversão:** tabela CRUD nenhuma pode ter chave estrangeira para uma tabela que o ledger reconstrói (apontar para outra tabela CRUD é permitido); o teste `TestTabelasCRUDNaoDependemDeProjecoesReconstruiveis` confere isso, e cada tarefa de conversão acrescenta as suas tabelas em `db.TabelasCRUD` (`internal/db/politica_eventsourcing.go`); o teste e a guarda do gestor leem a mesma lista. O inverso (projeções que apontam para tabelas CRUD, como notas e faltas para matérias) é seguro.
- **Guarda em tempo de execução (Tarefa 134):** `db.TabelasCRUD` lista as tabelas CRUD e o gestor de projeções (`executeRebuild`) recusa QUALQUER reconstrução se alguma delas tiver chave estrangeira para tabela reconstruível (`VerificarTabelasCRUDProtegidas`). Toda conversão acrescenta as suas tabelas a `TabelasCRUD`. O teste `TestReconstrucaoRealPreservaTabelasCRUD` (`cmd/server`) roda a reconstrução completa real num banco isolado e prova que cursos, matérias, turmas e sumários sobrevivem.
- **Regras 18 e 19 em teste e verificação global (Tarefa 138):** (a) toda projeção registrada declara as tabelas que o seu `Rebuild` apaga (`internal/projections/tabelas_declaradas.go`: `DeclaraTabelas` e `ProjecaoDeEfeito`); `cmd/server/projecoes_tabelas_test.go` lê o código de cada `Rebuild` e falha se a declaração divergir, se uma projeção reconstruível declarar ou esvaziar tabela de `TabelasCRUD` ou se aparecer outra projeção de efeito (a única é `turmas`). (b) `db.ValidarEventoParaLedger` roda nos dois `INSERT` de `event_store.go` e recusa campos de senha, hash e código de verificação no payload e no metadata; desde a 2B-2 (Tarefa 144) a lista de transição `EventosComCredencialNoPayload` está **vazia** (as 4 criações de conta não levam mais o hash e as alterações de senha saíram do ledger) e o teste que varre os structs de evento falha se qualquer evento novo carregar credencial; os tipos de credencial que já existem no ledger de produção são `EventosConvertidosHistoricos` (legíveis, mas `ValidarEventoParaLedger` recusa gravá-los: `ErrLedgerTipoConvertido`). (c) `VerificarTodasCadeiasAuditoria` e o `VerificadorAuditoria` conferem todas as cadeias da `auditoria_crud` na subida e depois de uma gravação auditada, no máximo a cada 24 h (`AUDITORIA_CRUD_VERIFICACAO_HORAS`), **sem temporizador, para não acordar o Neon**; alerta `[SECURITY][ALERTA]` no log e `integridade` em `GET /dominis/metrics`.
- **Auditoria "em nome de" (Tarefa 134):** `db.AuditContext.Ator` leva à `auditoria_crud` quem realmente agiu (secretário como a academia). Todo handler CRUD novo passa `Ator: apoio.AtorDaRequisicao(c)`. **Nomes das colunas (feito na Tarefa 138, migration 147):** `ator_*` guardava a conta em nome de quem se agiu e `em_nome_de_*` quem agiu de fato, o inverso do que os nomes sugerem; viraram `conta_*` (a conta dona da ação, `AuditContext.UserID/UserType`) e `executor_*` (quem executou, `AuditContext.Ator`, o mesmo "ator" que o ledger grava em `metadata.ator_id`), sem alterar dados nem hashes. Em Go só mudaram `LinhaAuditoria` e os testes; `AuditContext` e os handlers ficam como estão. Testado em 2026-11-29 (PostgreSQL 16) sobre dados reais do esquema antigo: 72 cadeias (179 linhas), mesma validade antes e depois (71 íntegras e a adulteração proposital do teste antigo) e o mesmo conjunto de hashes. A migration é idempotente.
- **Efeitos de eventos sobre tabelas CRUD (Tarefa 134):** quando um evento que continua em event sourcing precisa alterar uma tabela CRUD (ex.: avaliação final move o estudante de turma), a projeção permanece registrada só para aplicar o efeito, grava a auditoria na mesma transação e seu `Rebuild()` não faz nada (repetir o efeito desfaria correções).
- **Fora da 2B-1:** `ServicoExtra` e `CategoriaServico` não são convertidos antes; a Parte 7 os substitui já em CRUD. `Turma` e `Sumario` são convertidos na 2B-1, porque as Partes 5 e 8 do Plano 2 (antigas 16 e 19) se apoiam neles.
- **Endpoints de auditoria atuais:** `/eventos-estudante/:codigo`, `/eventos/:event_id` e `GET /dominis/auditoria/delecoes` leem o ledger. **Decisão da 2B-0 (Tarefa 138):** nenhuma rota é criada ou alterada agora. `/eventos-estudante/:codigo` e `/eventos/:event_id` continuam lendo o ledger, que segue guardando a identidade e a trajetória do estudante. A auditoria do CRUD ganha **rota própria**, só de leitura, para administradores (`GET /dominis/auditoria/crud?entidade_tipo=&entidade_id=`, em cima de `ListarAuditoria`), criada junto da primeira conversão que a precise na tela (2B-4, com o endpoint de deleções); até lá ela é consultada por `ListarAuditoria` e pelo SQL. Misturar as duas fontes nos endpoints atuais foi descartado: formatos e garantias diferentes (versão e cadeia por agregado no ledger, sequência por entidade na `auditoria_crud`), e o front-end não tem tela para isso. Achado de 2026-11-26: o endpoint de deleções lê `AcademiaDeletada`, `AdminDeletado` e `EstudanteDeletado` do ledger; depois da 2B-4 as duas primeiras estarão em `auditoria_crud`, e o endpoint terá de ler as duas fontes e juntar o resultado, com o mesmo contrato.
- **2B-3 (condicional):** só entra depois da Parte 8 (os testes das quatro garantias são a rede de segurança) e se a medição no Neon (tamanho do `spuri_ledger` e das projeções, horas ativas do mês) mostrar ganho. Antes de mover os webhooks, a tarefa confere se a idempotência deles depende do ledger.
- **Levantamento de 2026-11-26 (portão da 2B-4):** (a) os eventos de Academia, Admin e contas de pessoa são consumidos só pelas projeções `academia`, `admin`, `contas` e `categorias_nota` e pelo endpoint de deleções acima; nenhuma outra projeção os lê (conferido por leitura; a 2B-0 transforma isso em teste). (b) Os agregados `Academia` e `Admin` são carregados pelo ledger em 36 pontos de 12 arquivos de handlers e serviços (`administradores` 12, `academias` 11, `autenticacao` 8, `notas` 2, `apoio`, `credmigracao` e o bootstrap do admin). (c) O agregado `Academia` guarda também o ano letivo; só a projeção de academias o consome. (d) O ledger tem dois `INSERT` em `internal/db/event_store.go`: o validador da regra 19 entra neles. (e) O middleware lê `status`, `deve_alterar_senha` e `sessoes_validas_desde` de `projection_academias`, `projection_admins` e `projection_contas_pessoa`; em CRUD a mudança passa a valer na hora, sem esperar a projeção. (f) Credenciais: 31 arquivos de produção e 187 ocorrências de `senha_hash`, `deve_alterar_senha`, `sessoes_validas_desde`, `dois_fatores_ativo` e `email_verificado`, mais 25 arquivos de teste. **Se a 2B-0 achar projeção de outros dados que dependa dos eventos de conta além disto, a 2B-4 mantém só o evento mínimo de criação.**

**Resultado da 2B-0 (Tarefa 138) sobre o portão da 2B-4:** (1) **O portão está aberto.** `TestPortaoDa2B4ProjecoesRestantesNaoDependemDosEventosDeContaEAcademia` (`cmd/server`) monta um cenário com duas academias, admin, secretário, professor com vínculo, encarregado com educando, estudante, nota e falta; reconstrói tudo; depois reconstrói num banco novo com o mesmo ledger **sem** os 10 eventos que a 2B-4 tira (hash do ledger refeito) e com as tabelas de academias, admins e contas copiadas como a 2B-4 as deixa. As 24 tabelas das 15 projeções restantes reconstroem idênticas; **a 2B-4 não precisa manter o evento mínimo de criação**. (2) **Dependências reais que a 2B-4 tem de respeitar** (o controle negativo do teste as prova): `EstudanteProjection` lê `projection_academias` (a reconstrução percorre os `codigo_academia` e `EstudanteCriadoComVinculo` espera a academia estar na tabela, senão falha com "academia ainda não disponível na projeção"); logo a academia continua **tabela** e tem de estar gravada **antes** do estudante, e as chaves estrangeiras de `projection_inscricoes`, `projection_avaliacao_final`, `projection_regras_avaliacao_final` e `projection_materias_pendentes` para ela continuam válidas (apontar para tabela CRUD é permitido). (3) `projection_configuracao_sistema` fazia `LEFT JOIN` com `projection_admins` (nome de quem alterou): a Tarefa 139 manteve a consulta, que continua válida enquanto `projection_admins` existir como tabela. (4) `AcaoAdminRegistrada` só alimenta o contador `total_acoes_realizadas` de `projection_admins` (exposto na API de admins): nenhum uso exige o ledger; a 2B-4 o calcula da `auditoria_crud` (contagem por executor) ou o mantém como coluna incrementada. (5) Os handlers compartilhados de 2FA, e-mail e senha temporária (`dois_fatores.go` e vizinhos) escrevem nas tabelas de admin, academia e contas por eventos dessas contas; saem na 2B-2, antes da 2B-4.

**Como as outras partes se adaptam**
- As Partes **7, 9, 12, 16, 19, 21 e 23** têm uma nota de persistência no próprio texto. As Partes **15, 17, 26 e 27** e a Parte 1 do `Plano de Atualizações 2.md` (Eventos da Comunidade) nascem em CRUD, com tabelas e a auditoria da 2B, sem tarefa de conversão.
- A Parte **11** (pagamento manual) e, no Plano 2, as Partes **2** (notas, faltas e recálculo, antiga 13), **7** (refazer matrícula, antiga 18) e **9** (passaporte, dados críticos, antiga 20) seguem em event sourcing.
- A Parte **21** converte `RemetenteComunicacao` e `MensagemComunicacao` junto da migration de comunicação (ela já reescreve a tabela e os handlers). As Partes **5** e **8** do Plano 2 (antigas 16 e 19) dependiam da **2B-1** (turmas e sumários), **feita na Tarefa 134**. A Parte **9** do Plano 2 (antiga 20) depende da **2B-5**; a **22**, da **21**, da **2B-2** e da **2B-4**; a **28**, da **2B-2** e da **2B-4**.

**Entregas** (a ordem é a da trilha: 2B-0 → 2B-1 → 2B-2 → 2B-4 e 2B-5; o número da tarefa é reservado ao começar, ver "Outras orientações")
- [x] **2B-1 (feito):** regra 17 e lista aprovada em código, com teste-guarda (Tarefa 132: `internal/db/politica_eventsourcing.go`)
- [x] **2B-1 (feito):** tabela de auditoria e auxiliar transacional para o CRUD (Tarefa 132: migration 142, `internal/db/auditoria_crud.go`)
- [x] **2B-1 (feito):** guarda em tempo de execução contra chave estrangeira de tabela CRUD (`db.TabelasCRUD`, `VerificarTabelasCRUDProtegidas`), reconstrução real de ponta a ponta provada em teste, e ator "em nome de" na auditoria CRUD (Tarefa 134)
- [x] **2B-0 — política e auditoria (sem converter dados) — Tarefa 138 (migration 147):**
  - [x] política adaptada em `politica_eventsourcing.go` (lista aprovada revista; destinos 2B-4, 2B-5 e Parte 21) e na regra 17, com o teste-guarda provado desfazendo a regra
  - [x] colunas da `auditoria_crud` renomeadas (`conta_*`, `executor_*`) pelo procedimento testado, ajustando `AuditContext`, `ListarAuditoria` e os testes; as cadeias existentes seguem válidas
  - [x] verificação global das cadeias da `auditoria_crud` (rotina periódica e alerta), nos moldes da verificação do ledger
  - [x] validador no ledger que recusa campos de senha, hash e código de verificação (nos dois `INSERT` de `event_store.go`), com teste por reflexão sobre os eventos
  - [x] regra 18 em teste: nenhuma projeção reconstruível escreve em tabela de `TabelasCRUD` (fora a projeção de efeito declarada); cada projeção declara as tabelas que reconstrói
  - [x] teste do portão da 2B-4: as demais projeções, rodadas sem os eventos de Academia, Admin e conta, reconstroem iguais
  - [x] decisão documentada: auditoria do CRUD nos endpoints de auditoria atuais, e desenho do agregado de ano letivo
- [x] **2B-1 — fim:** conversão para CRUD, um grupo por tarefa (resta só a comunicação, da Parte 21):
  - [x] cursos e matérias (Tarefa 133: `internal/cadastros`, migration 143)
  - [x] turmas e sumários (Tarefa 134: migration 144; liberou as Partes 5 e 8 do Plano 2, antigas 16 e 19)
  - [x] configuração de faltas (Tarefa 135: migration 145)
  - [x] documentos extra (4 eventos), `ConfiguracaoSistema` (2) e categorias de nota (2; saem do agregado `Academia`) (Tarefa 139: migration 148)
  - [ ] comunicação (`RemetenteComunicacao`, `MensagemComunicacao`): feita **na Parte 21**
- [x] **2B-2 — credenciais (Tarefa 144):** tabela única `credenciais_conta` (tipo e id da conta; hash, senha temporária, `deve_alterar_senha`, `sessoes_validas_desde`, 2FA, e-mail verificado), gravada na mesma transação da criação da conta (repositório com gancho de transação); migration que copia as colunas atuais das quatro tabelas de conta e depois as remove; eventos de criação sem hash; os 9 tipos de evento de senha, 2FA e e-mail saem; todos os pontos de leitura migrados (31 arquivos de produção, 187 ocorrências); a auditoria registra a ação sem o valor; troca forçada da senha do admin FPP; testes que provam que a alteração e a auditoria entram juntas e que nenhum evento novo leva hash
  - **Resultado (Tarefa 144, migration 153):** (1) `credenciais_conta` (PK `conta_tipo` + `conta_id`, **sem chave estrangeira**; está em `TabelasCRUD`) guarda hash, `deve_alterar_senha`, `sessoes_validas_desde`, 2FA, e-mail verificado e `senha_alterada_em`; a migration copia as colunas das 4 tabelas de conta, remove-as e recria as 2 views `v_estudante_completo` e `v_estudantes_com_cursos` sem elas (as views vazavam `senha_hash` e ninguém as consulta). (2) **Os comandos de credencial continuam nos agregados** (`DefinirSenhaTemporaria`, `AlterarSenha`, `VerificarEmail`, `AtivarDoisFatores`, `DesativarDoisFatores`, e a troca de e-mail em `AtualizarDados`), mas registram uma `CredencialOp` em vez de um evento; `AggregateRepository` as grava **na mesma transação** dos eventos (`Save`, `SaveWithAudit`, `SaveManyWithAudit`), com a auditoria `CredenciaisConta` **sem o hash**, e o `Load` preenche o estado (campos `json:"-"`) a partir de `credenciais_conta`. Uma conta sem linha em `credenciais_conta` faz a operação falhar (não é no-op). (3) Os eventos de criação de academia, admin, conta de pessoa e estudante **não levam mais o hash**; os 9 tipos de evento de senha, 2FA e e-mail viram `EventosConvertidosHistoricos` (o admin FPP é real e os tem no ledger). (4) Leituras migradas por `db.JoinCredenciais*` (LEFT JOIN LATERAL) ou subconsulta; as 4 projeções e os 2 arquivos de projeção de senha e 2FA (`senha_temporaria.go`, `dois_fatores.go`) deixaram de tocar em credencial. (5) **A migration força a troca de senha do admin FPP** e derruba as sessões dele. (6) Provado por teste: criação sem hash no ledger, falha na credencial desfaz o evento, ciclo de e-mail e 2FA sem evento, semântica por motivo nos 6 `conta_tipo`, ausência de FK e de colunas de credencial nas projeções, e recusa de gravação dos tipos convertidos. **Antes de aplicar em produção:** rodar a consulta da seção "O que ainda preciso receber" para saber que tipos de credencial já estão no ledger.
- [x] **2B-4 — contas e academia fora do ledger (Tarefa 145, migration 154):** feita nos três grupos. (1) **Administrador** (`projection_admins`), (2) **secretário, professor e encarregado** com permissões e vínculos (`projection_contas_pessoa`, `projection_professor_vinculos`, `projection_encarregado_educandos`) e (3) **academia** (`projection_academias`) são gravados direto na tabela, **com a auditoria na mesma transação** e sem evento no ledger; exclusão sempre lógica (regra 20). O `AnoLetivoAcademia` ganhou **agregado próprio em event sourcing**, com ID derivado do ID da academia, e a projeção `anos_letivos_academia` (tabelas `projection_anos_letivos_academia` e `..._finalizacoes`) consome o agregado novo **e** os eventos antigos do fluxo da Academia; as colunas de ano letivo saíram de `projection_academias` (migration 154, com cópia dos dados). As leituras da academia juntam as duas tabelas. O endpoint de deleções lê o ledger e a `auditoria_crud`. As projeções `admins`, `academias` e `contas` deixaram de existir (a ordem de reconstrução e o gestor foram ajustados). **Como foi feito:** o agregado de conta continua sendo a entidade de domínio (regras num só lugar, mesmos pontos de carga nos handlers); o repositório (`internal/db/crud_agregados.go`, `crud_admin.go`, `crud_contas.go`, `crud_academia.go`) lê a linha e aplica o efeito de cada comando na transação. Dois efeitos de eventos do ledger sobre tabelas (estudante criado soma em `total_estudantes`; estudante deletado encerra o vínculo do encarregado) passaram a ser feitos **na transação do repositório**, não por projeção de efeito (interpretação 84). Provas: `AdminCicloDeVidaGravaTabelaEAuditoriaSemLedger`, `SecretarioGravaTabelaEAuditoriaSemLedger`, `ProfessorVinculosENaoReativarSoComVinculoAtivo`, `EncarregadoEducandosEmTabela`, `AcademiaCicloDeVidaGravaTabelaEAuditoriaSemLedger`, `AnoLetivoAcademiaEventSourcingProjecaoELeitura`, `Migration154CopiaOAnoLetivoERemoveAsColunas`, `PoliticaAcademiaSaiuDoLedgerEOAnoLetivoFicou`, `AdminDeletadoFicaForaDoLedgerEApareceNaAuditoriaDeDelecoes` e o portão da 2B-0 (agora com `omitido = 0`), todos com revert → falha → restauração. Sem ações da Parte 22 a mover (a Parte 22 ainda não existe e nenhuma projeção removida enviava mensagem).
- [x] **2B-5 — estudante (Tarefa 146, migration 155):** cadastro (contato, endereço, dados não críticos) em tabela própria; evento de criação só com identidade e vínculo; decidir no levantamento se `EstudanteDocumentosCompletados` (que muda o status) continua em event sourcing; leituras migradas (ou uma view só de leitura, se reescrever as consultas de listagem custar mais que o ganho)
  - **Resultado (Tarefa 146, migration 155):** (1) **`estudante_cadastro`** (PK `estudante_id`, **sem chave estrangeira**; está em `TabelasCRUD`) guarda e-mail, telefone, telefone do encarregado e a verificação dos dois telefones, com as duas constraints que a projeção tinha (ao menos um telefone; telefones diferentes). **Não existe endereço nem outro dado cadastral do estudante no código**: o contato é tudo o que há. A migration copia o contato de `projection_estudantes`, remove as 5 colunas de lá e recria as views `v_estudante_completo` e `v_estudantes_com_cursos` lendo da tabela nova. (2) **`EstudanteCriadoComVinculo` leva só identidade e vínculo** (sem e-mail e telefones); os eventos antigos que ainda os levam continuam legíveis e o contato é ignorado no replay. (3) **`DadosPessoaisAtualizados` e `TelefoneEncarregadoAlterado` viraram `EventosConvertidosHistoricos`** (`AtualizarDadosPessoais` só aceitava contato; nome, BI e data de nascimento já eram recusados e têm eventos próprios, que ficam). Alterar contato **não gera evento**: o agregado registra uma `CadastroOp` (mesmo desenho das credenciais), o repositório a grava **na mesma transação** do evento, com auditoria **só com os nomes dos campos**, nunca os valores (dados pessoais), e o `Load` hidrata o contato. (4) **Decisão do levantamento:** `EstudanteDocumentosCompletados` (muda o status e acrescenta os documentos de identidade da matrícula) e `DadosAcademicosAtualizados` (ano e curso, trajetória; **nenhum código de produção o chama hoje**, só o teste) **ficam em event sourcing**. (5) **Leituras:** `JoinCadastroEstudante` (LATERAL, alias `cad`) nas consultas da projeção, da listagem, da busca livre, do 2FA, da recuperação de senha e do contato para SMS; o login por e-mail consulta `estudante_cadastro` pelo índice do e-mail. Provas: `EstudanteCadastroCriacaoContatoForaDoLedger`, `EstudanteCadastroFalhaNoCadastroDesfazOEvento`, `EstudanteContatoAtualizadoSemEventoESobreviveAoRebuild`, `EstudanteCadastroEstruturaDoBanco`, `EstudanteCadastroEventoAntigoComContatoEhLidoEIgnorado`, `Migration155CopiaContatoRemoveColunasERecriaViews`, `EventoDeCriacaoDoEstudanteNaoTemCampoDeContato` e as do agregado, com revert → falha → restauração. **Efeito colateral aceito:** alterar só o contato já não incrementa `version` nem muda `updated_at` do estudante na projeção (não há evento).
- [ ] **2B-3 (condicional):** financeiro operacional (webhooks brutos, QR code, cobrança consultada, credenciais e provedor escolhido) em tabelas, depois da Parte 8 e da medição
- [ ] Suíte completa idêntica antes e depois e, por grupo convertido, um teste que prova que ele não grava evento no ledger (com revert, falha e reaplicação)
- [ ] Plano e Documentação da API atualizados (mesmas rotas e respostas; a versão só muda se algo do contrato mudar, pelo passo 9)
- [ ] Front-end: sem mudança prevista (2B-4 conferida: a resposta da auditoria de deleções tem o mesmo formato; nenhuma mudança no front)

---

### Parte 3 — Configurações do sistema (variáveis de ambiente → banco) ✅

**Estado:** Implementado ✅ (Tarefa 129 no back-end, Tarefa 39 no front-end) · **Depende de:** 2 (liberada)

**Já existe**
- [x] **Cofre de segredos** cifrado para credenciais de provedores (chave derivada do `JWT_SECRET`; Tarefas 101 e 120).
- [x] **Auditoria:** ledger append-only e `SaveWithAudit` (quem, IP, tipo de usuário).
- Tabela `projection_sistema_config` (chave/valor) já usada pelos anos letivos globais. O back-end lê hoje cerca de 36 variáveis de ambiente.

**Regras**
- Só variáveis de uma **lista aprovada** são editáveis pela tela; administradores autorizados alteram. Cada uma tem nome, tipo (texto, número, sim/não, segredo), valor, descrição, quem alterou e quando. O valor é validado pelo tipo antes de salvar.
- **Segredos:** mascarados na tela (só se pode substituir), nunca em log ou resposta.
- Leitura: banco → se vazio, variável de ambiente (compatibilidade). Cada configuração declara se vale **na hora** ou **só no próximo reinício** (ex.: duração do token só vale para novos logins).
- Toda alteração entra na auditoria; para segredos, o valor nunca é gravado.

**Proposta de lista (a aprovar)**
- *Podem ir para o banco:* `ALLOWED_ORIGINS`, `EMAIL_FROM`, `JWT_EXPIRY_HOURS`, `LOG_LEVEL`, `APPYPAY_RESOURCE`, `RECONCILIACAO_*` (5), e como segredos `BREVO_API_KEY`, `ZIETT_API_KEY`, `MEGA_EMAIL`, `MEGA_PASSWORD`, `MEGA_ROOT_FOLDER`.
- *Ficam no ambiente:* `DATABASE_URL` e `DB_*`, `JWT_SECRET`, `BOOTSTRAP_TOKEN*`, `PORT`, `ENV`, `STORAGE_PROVIDER`, `DB_FORCE_SINGLE_CONN`, e os sinalizadores de desenvolvimento e teste.
- Novos valores das próximas partes (limites de SMS, tamanho de arquivo...) já nascem nesta tela. Preços de módulos e pacotes de SMS **não** ficam aqui: têm tela própria do FPP, com versões e auditoria (Parte 9).

**Entregas**
- [x] Lista aprovada de variáveis (Tarefa 129: a proposta acima, em `internal/sysconfig`; lista confirmada por você em 2026-11-22)
- [x] API de leitura e escrita (só administradores) com validação por tipo (Tarefa 129: `GET/PUT/DELETE /admin/sistema/configuracoes`)
- [x] Leitura banco → ambiente, com cache e indicação "na hora / no reinício" (Tarefa 129)
- [x] Segredos mascarados e fora dos logs (Tarefa 129: cifrados em tabela própria; nunca no ledger, na projeção, em resposta ou em log)
- [x] Tela de administração (front) (Tarefa 39: `/configuracoes/sistema`)

**Como ficou (Tarefa 129 e Tarefa 39)**
- Quem pode: `adm` e `fpp` consultam; só `fpp` altera ou remove. Cada chave declara `aplicacao`: `imediato` (vale na próxima leitura nesta instância e em até 60 s nas outras) ou `reinicio` (lida uma vez no arranque: as cinco `RECONCILIACAO_*` e as três `MEGA_*`).
- `MEGA_ROOT_FOLDER` ficou como **texto visível**, não como segredo: é só o nome de uma pasta e esconder o valor impediria o administrador de conferi-lo. Confirmado por você.
- A tabela `projection_sistema_config` dos anos letivos **não** foi reaproveitada: a nova `projection_configuracao_sistema` (migration 139) tem lápide e guarda de versão, e os segredos vão para `configuracao_sistema_segredos`.
- Para entrar nesta tela, um novo valor das próximas partes só precisa de uma linha em `sysconfig.definicoes` e de ler a chave com `sysconfig.String`.

---

### Parte 4 — Usuários e permissões ✅

> **Acréscimo do Plano 2, Parte 15 (Tarefas 158 a 162):** há a página **Encarregados** (Estudantes → Encarregados) e a permissão `encarregados.ver`, que inclui `estudantes.ver`. O reenvio a partir dela continua a exigir `estudantes.credenciais`.

**Estado:** Implementado ✅ (Tarefas 130 e 40) · **Depende de:** 2, 3

**Já existia (antes da Tarefa 130):** só três tipos de login: **admin** (`gerente`/`adm`/`fpp`), **academia** e **estudante**. O **encarregado** era apenas o telefone e o BI dentro do cadastro do estudante (sem nome, sem login). Não existiam professor nem secretário. **Agora:** os três tipos existem (`secretario`, `professor`, `encarregado`); o BI do encarregado segue nos documentos de matrícula do estudante e o telefone passou a ser da conta do encarregado.

**Quem pode o quê** (— = o plano não altera)

| Ação | Academia | Secretário | Professor | Estudante | Encarregado | Admin |
|---|---|---|---|---|---|---|
| Cadastrar e matricular estudante | ✔ | ✔ | ✘ | ✘ | ✘ | — |
| Criar secretário | ✔ | ✘ | ✘ | ✘ | ✘ | — |
| Criar professor | ✔ | ✔ | ✘ | ✘ | ✘ | — |
| Lançar e corrigir notas e faltas | ✘ | ✘ | ✔ (só turmas/disciplinas vinculadas) | ✘ | ✘ | — |
| Consultar notas e faltas | ✔ | ✔ | ✔ (só as suas turmas) | ✔ (as próprias) | ✔ (educandos, nível escolar) | — |
| Pagar cobranças do estudante | ✘ | ✘ | ✘ | ✔ | ✔ (educandos, nível escolar) | ✘ |
| Resetar credenciais de estudante | ✔ (seus) | ✔ (seus) | ✘ | ✘ | ✘ | ✔ (só sem academia) |
| Gerir turmas, cursos, matérias, sumários, serviços extras, finanças, comunicação, ano letivo | ✔ | ✔ (**as que a academia conceder**) | ✘ | ✘ | ✘ | — |
| Gerir secretários; alterar dados, NIF, alvará e nível da academia; credenciais do provedor de pagamento | ✔ | ✘ (reservado à academia) | ✘ | ✘ | ✘ | — |
| Registrar pagamento manual de cobrança do Spuri (módulos e pacotes) | ✘ | ✘ | ✘ | ✘ | ✘ | ✔ (só FPP) |

_Nota (2026-11-21): a última linha mudou porque os planos agora são fixos no código (Parte 9). A regra é implementada na Parte 11, não aqui._

**Regras comuns:** criação segue a cadeia de credenciais temporárias que já existe (enviadas ao telefone **do próprio usuário**, troca obrigatória no primeiro acesso); telefone obrigatório (sugestão). Desativar não apaga o que a pessoa fez.

**Secretário**
- Criado pela academia; pertence a uma só academia.
- Mesmas funções da academia, **exceto lançar notas e faltas** e **o que é da própria conta da academia ou retroativo em relação a ele**: gerir secretários (criar, editar permissões, desativar, eliminar), alterar os dados/NIF/alvará/nível escolar da academia e as credenciais do provedor de pagamento. Estas ações são **reservadas à academia** e nenhuma permissão as concede.
- **Permissões escolhidas por secretário:** ao criar cada secretário, a academia marca quais permissões ele terá, num catálogo (estudantes, turmas, cursos, matérias, **sumários**, notas e faltas só para consulta, avaliações, serviços extras, financeiro, comunicação, ano letivo, professores). "Gerir" traz "ver" junto. O servidor recusa permissão fora do catálogo (por exemplo, lançar notas). Detalhe na seção 26 da Documentação da API.
- Campos: nome, data de nascimento, gênero, telefone, e-mail.

**Professor**
- Criado pela academia ou pelo secretário. Tem **um ou mais vínculos** (turma + disciplina); cada par tem **um professor por vez** (sugestão).
- Só lança/corrige notas e faltas dos pares a que está vinculado e vê os estudantes dessas turmas.
- A academia/secretário reatribui um par a outro professor; a permissão acompanha o vínculo, não a pessoa.
- Campos: nome, data de nascimento, gênero, telefone, e-mail + vínculos.

**Encarregado de educação**
- Pode tudo que o estudante pode, **só pelos seus educandos** e enquanto estiverem no nível escolar. Pode ter vários educandos, inclusive de academias diferentes.
- Campos: nome, data de nascimento, gênero, telefone, e-mail, educandos e a **relação** com cada um (pai, mãe, irmão/irmã, outro). A relação é opcional; **se for "outro", o texto é obrigatório**.
- Quando o educando **finaliza o nível escolar** (aprovado no último ano do médio ou matriculado no superior, o que vier primeiro), o encarregado deixa de pagar ou agir por ele; só consulta, em leitura, os dados **do período escolar**.
- O estudante do superior pode **se desvincular do encarregado**, só depois de finalizar o nível escolar; ao desvincular, o encarregado perde também a consulta do histórico. (Não confundir com a desvinculação estudante↔academia, que já existe.)
- Um educando tem **um encarregado por vez**; a academia pode trocá-lo (sugestão).

**Entregas**
- [x] Tipos de login `secretario`, `professor`, `encarregado` e middlewares de permissão (Tarefa 130)
- [x] Cadastro de secretário, com permissões escolhidas pela academia (Tarefa 130) · [x] Cadastro de professor com vínculos turma+disciplina (Tarefa 130)
- [x] Cadastro e vínculo de encarregado (migrando o telefone/BI hoje no estudante) (Tarefas 130 e 131)
- [x] Regra de acesso do encarregado (nível escolar, fim do período, desvinculação) (Tarefa 130)
- [x] Matriz de permissões aplicada às rotas existentes (Tarefa 130; negar por padrão, com teste de varredura do router)
- [x] Front-end: telas de cadastro e áreas de cada tipo (Tarefa 40)
- [x] Documentação da API atualizada (Tarefa 130; versão 4.0.0)

**Como ficou a implementação (resumo; o detalhe está na Documentação da API, seções 3.6 e 26 a 28)**
- O secretário age **como a academia** e o encarregado **como o educando** (cabeçalho `X-Educando`), depois de uma porta com *negar por padrão*: rota não classificada em `internal/permissoes/rotas.go` fica inacessível. Um teste percorre o router e falha se aparecer rota sem decisão.
- A auditoria grava **quem agiu** (`ator_id`, `ator_tipo`) e a conta em nome de quem se agiu.
- O professor tem **rotas próprias de consulta** (`/professor/*`), já filtradas pelos vínculos; lançar e corrigir notas e faltas é a Parte 2 do Plano 2 (antiga 13).
- O estudante e o encarregado novo são gravados **na mesma transação**.
- Uma só tabela (`projection_contas_pessoa`, migration 140) guarda os três tipos de conta. Códigos de login `SC`, `PF` e `EN` + 6 dígitos; e-mail único entre **todos** os tipos de conta.
- A Tarefa 130 e a 131 (e as 40 e 41 do front-end) entram no **mesmo pacote** e vão para produção **na mesma janela**, porque a Parte 5 é uma mudança incompatível (API 4.0.0).

---

# Fase 2 — Credenciais

### Parte 5 — Credenciais temporárias: ajustes do cadastro e do reset ✅

> **Correção do Plano 2, Parte 31 (Tarefa 158):** o e-mail do **secretário** é obrigatório e as credenciais vão por e-mail no cadastro e no reenvio (`apoio.CredenciaisPorEmail`). SMS só no reenvio a contas antigas sem e-mail. Professor e encarregado mantêm a regra desta Parte.

**Estado:** Implementado ✅ (Tarefas 131 e 41) · **Depende de:** 4

**Já existe (Tarefa 123 / SEC-04)**
- [x] Cadastro do estudante envia as credenciais por SMS ao telefone certo: **superior → estudante; escolar → encarregado** (`TelefoneDestinoCredenciaisEstudante`).
- [x] **Reset/reenvio** `POST /estudantes/:codigo/credenciais/reenviar`: gera nova senha temporária, invalida as sessões, exige troca no primeiro acesso, intervalo mínimo de 10 minutos, auditado.

**O que falta**
- O admin hoje é só `fpp` e pode resetar **qualquer** estudante. A regra é: **`adm` ou `fpp`, só estudante sem nenhuma academia**. A academia continua só com os seus; **secretário** entra com a mesma regra da academia.
- Cadastro do nível escolar: com a conta do encarregado (Parte 4), as credenciais do estudante **e do encarregado novo** vão só para o telefone do encarregado. Encarregado já existente é vinculado sem novas credenciais (identificado por telefone ou e-mail, como foi implementado; a identificação pelo bilhete de identidade é corrigida na Parte 9 do Plano 2, antiga 20). Se o envio falhar, **nunca** cai para o telefone do estudante; a academia vê o erro e reenvia.
- A função de destino tem um caminho em que, sem nível definido, usa o telefone do estudante. Para estudante do nível escolar isso não pode acontecer.
- Transformar na **regra única de contato**: dado um estudante, devolve telefone **e e-mail** certos (escolar → encarregado; superior → o próprio). É a única função usada pelas credenciais, pelas notificações (Parte 21) e pelos SMS (Partes 26 e 27).

**Entregas**
- [x] Destino das credenciais por nível (Tarefa 123)
- [x] Reset/reenvio com intervalo e auditoria (Tarefa 123)
- [x] Reset: admin `adm`/`fpp` só para estudante sem academia; secretário como a academia (Tarefa 131)
- [x] Cadastro escolar com conta do encarregado e credenciais só ao telefone dele (Tarefas 131 e 41)
- [x] Remover o caminho que cai no telefone do estudante no nível escolar (Tarefa 131)
- [x] Regra única de contato (telefone e e-mail) em função reutilizável: `services.ResolverContato` / `ResolverContatoDoEstudante` (Tarefa 131)
- [x] Testes por perfil e por nível (Tarefa 131)

**Como ficou a implementação**
- O encarregado novo e o estudante nascem juntos; as credenciais dos dois vão para o telefone do encarregado (as dele primeiro). Encarregado já existente (mesmo telefone ou e-mail) é só vinculado, sem novas credenciais. Dois estudantes cadastrados em sequência com o mesmo encarregado novo reaproveitam a mesma conta, mesmo antes de a projeção processar o primeiro.
- `PUT /estudante/encarregado/telefone` foi **removida** (o telefone é da conta do encarregado). A restrição única do telefone do encarregado no estudante saiu (migration 141): um encarregado pode ter vários educandos.
- Cadastro em massa: o modelo Excel ganhou as colunas I a N do encarregado.

---

# Fase 3 — Finanças

### Parte 6 — Provedor PayPay e troca de provedor ✅

**Estado:** Implementado ✅ (Tarefas 136 no back-end e 42 no front-end, 2026-11-26) · **Depende de:** 2 (inclusive o pacote `finance` na pasta nova), 4

**Já existe (Tarefas 119 a 121)**
- [x] Módulo financeiro dividido por provedores: interface `Provedor` (`finance/provedor.go`), AppyPay em `provedor_appypay.go`, **provedor novo = um arquivo `provedor_<nome>.go` + uma linha em `fabricasProvedores`**.
- [x] **Provedor ativo único por contexto** (`spuri` ou cada academia). Definir o provedor exige credenciais; as primeiras credenciais viram o ativo.
- [x] **Mecanismo retroativo:** cada cobrança guarda o provedor que a emitiu; consulta, cancelamento, webhook e pagamento externo usam o dele. **Remover credenciais com cobrança pendente é recusado (409).**
- [x] Credenciais cifradas por contexto/ambiente/provedor, snapshot ao editar ou remover, **job de reconciliação**, **métodos de pagamento filtrados por provedor e por pagador**.
- A interface já cobre o PayPay (chaves RSA, webhook sem segredo gerado pelo Spuri, resposta `success`). A documentação está em `docs/Integrações/PayPay API.md`.
- O "pacote Finanças" já existe como `internal/finance` (a Parte 2 o move para `internal/handlers/finance`). O PayPay segue o padrão atual: **`provedor_paypay.go`**, sem criar pacote novo; funções comuns já ficam em arquivos neutros do pacote.

**O que falta**
- Do PayPay entra só o necessário: **MULTICAIXA Express (§3.2 → método interno `GPO`)**, **MULTICAIXA Reference (§3.3 → `REF`)**, **consultar pedido (§3.6)**, **fechar pedido (§3.5)** e **notificações (§4)**. Fora: reembolso, transferências, Kwik, agente.
- **Tela de credenciais** (módulo de finanças): no topo, a escolha do provedor; cada um (PayPay, AppyPay) tem uma **subtela** com os campos de credenciais e o **manual**. Mostra qual está ativo. O PayPay ainda **não tem manual** (a subtela fica sem ele por enquanto); o AppyPay **mantém os textos atuais**.
- **Validar a troca de provedor** (o que você pediu verificar), por teste: pagador passa a ver só os métodos do novo provedor (academia: provedor da academia; academia pagando o Spuri: provedor do Spuri); cobranças novas nascem no novo; as pendentes seguem no antigo.
- Dois pontos que a leitura do código **não confirmou** e a tarefa deve testar: (a) gerar nova cobrança para uma dívida que já tem pendente em outro provedor **cancela a antiga** quando o provedor permite; (b) dois pagamentos confirmados para a mesma dívida: o primeiro quita e o segundo fica "pago em duplicidade", com aviso à academia, **sem abater em outra dívida**.
- Teste de conexão antes de ativar um provedor (sugestão).
- Estados comuns: pendente → pago | expirado | cancelado | falhou. **Só o provedor confirma pagamento**; valor diferente do cobrado fica "divergente" e não quita.

**Entregas**
- [x] Arquitetura multiprovedor, retroativo, cofre, snapshot, reconciliação, métodos por pagador (Tarefas 119–121)
- [x] `provedor_paypay.go`: Express, Reference, consultar, fechar pedido (Tarefa 136)
- [x] Fábrica registrada em `fabricasProvedores`; credenciais RSA; webhook por assinatura (Tarefa 136)
- [x] Reconciliação com política por método do PayPay (Tarefa 136)
- [x] Testes de troca AppyPay ↔ PayPay (métodos, cobrança nova, pendentes, duplicidade) (Tarefa 136)
- [x] Front-end: seletor de provedor e subtela do PayPay (campos; sem manual por enquanto) (Tarefa 42)
- [x] Documentação da API atualizada (versão 4.1.0)

**Atualização (2026-12-22, Plano 2, Parte 34, Tarefa 156):** todo provedor cumpre o mesmo bloco `referencia` (`entidade`, `numero`, `valido_ate`) nas cobranças `REF` (API 8.3.0, seção 19.32).

**Decisões (2026-11-22):** sem credenciais de teste do PayPay, ele é construído **a partir da documentação dele** (a tarefa a localiza em `docs/Integrações/`), com testes contra um servidor simulado do contrato (assinatura RSA, webhook). A validação no PayPay real só acontece quando houver credenciais. Manuais: o AppyPay mantém os textos atuais; o PayPay fica sem manual até existir um.

**Como ficou (Tarefas 136 e 42, 2026-11-26)**
- **Provedor:** `provedor_paypay.go` (Express `GPO` = banco `MUL`, Reference `REF`; consultar `trade_query`; fechar `trade_close`). Pedido com o objeto de negócio cifrado em blocos com a chave privada, assinatura SHA1withRSA e urlencode uma vez. Credenciais: `partner_id`, `sale_product_code`, `chave_privada`, `chave_publica_paypay`. O **Endereço da API** é a chave de sistema `PAYPAY_API_URL` (a mesma para todas as contas, como o `resource` da AppyPay), não um campo da credencial.
- **Contrato do provedor:** `AutenticarWebhook` passou a receber o **corpo** da notificação (o PayPay assina o conteúdo). Quatro extensões opcionais, que a AppyPay não usa: fechar a cobrança no provedor (`ProvedorCancelavel`), chave de idempotência por notificação (`ProvedorComChaveDeEvento`), pedido presente no corpo (`ProvedorComPedidoNoWebhook`) e validação do pedido antes de registar (`ProvedorValidaPedido`).
- **Webhook:** `POST /webhooks/paypay/notificacoes`, autenticado pela assinatura do PayPay; como a chave pública do PayPay pode ser igual em várias contas, só a credencial que **emitiu** a cobrança (achada por `out_trade_no`) é candidata. Resposta exata `success`.
- **Estados:** só `TRADE_FINISHED` quita (com consulta ao vivo a concordar); `TRADE_SUCCESS` é aviso; `TRADE_CLOSED` leva a `Expired` (ou `Failed`, com motivo).
- **Os dois pontos que a leitura não confirmou:** (a) **não existia** e foi implementado: a cobrança nova **fecha e cancela** a pendente de outro provedor quando ele sabe fechar (PayPay) e, se não sabe (AppyPay), a pendente **continua a bloquear** a nova **(regra a revisar na Garantia 5 da Parte 8: a troca deve proteger só o pagamento em andamento, não toda cobrança pendente)**; (b) **não existia** e foi implementado: a segunda cobrança paga da mesma dívida fica `pago_em_duplicidade`, não é aplicada a nenhuma dívida e aparece marcada na listagem e no detalhe.
- **Estados comuns:** pagamento com valor diferente do cobrado ficou **divergente** e não quita (campos `pagamento_divergente` e `valor_pago_provedor`); vale para provedores que informam o valor do pedido (PayPay).
- **Correção:** uma consulta a uma cobrança já **cancelada** no Spuri deixou de poder reabri-la ou reescrever o seu estado.
- **Front-end:** seletor de provedor no topo com a subtela de cada um (situação, métodos, endereço de notificação do PayPay, credenciais e ações); campos de chave em texto grande; referência e entidade do pagador em REF; selos de duplicidade e divergência. O PayPay ficou sem manual; o texto da AppyPay não mudou.

**Interpretações adotadas na Tarefa 136** (corrigir aqui se discordar)
- O **Endereço da API** do PayPay vem da configuração do sistema e não da credencial: um endereço escolhido pela academia faria o servidor enviar pedidos assinados para onde ela quisesse.
- `seller_actual_amount` (valor real pago) **não** entra na comparação de valores, porque pode vir líquido de taxas e daria divergências falsas; compara-se o `amount` (valor do pedido no PayPay) com o cobrado.
- A assinatura da **resposta síncrona** do PayPay não é verificada (o texto a assinar de um `biz_content` aninhado não está definido na documentação); a das **notificações** é, sempre.
- A rota de notificações é **uma só** (`notificacoes`) e o "método" gravado é `QUALQUER`, porque o portal do PayPay aceita um único endereço.
- **Teste de conexão** antes de ativar o provedor (sugestão): **não implementado** (cortado): sem credenciais reais não há como provar o que o PayPay responderia a uma consulta de um pedido inexistente.
- Sem credenciais do PayPay, tudo foi validado contra um servidor simulado do contrato, que verifica a assinatura e decifra o `biz_content` por código independente.

---

### Parte 7 — Serviços: catálogo fixo (Transporte e Atividade extracurricular) ✅

**Estado:** Implementada ✅ (back-end na Tarefa 137; front-end na Tarefa 43) · **Depende de:** 2 (inclusive o pacote `finance` na pasta nova)

**Substitui** a antiga Parte 7 ("mês de início da cobrança dos serviços extras"), que deixa de existir: o prazo agora é a lista de meses de cada serviço.

**Já existe:** serviço extra **criado e personalizado pela própria academia**: agregado `ServicoExtra` (`internal/domain/aggregates/servico_extra.go`: nome, preço, tipo de cobrança `unico`/`mensal`, `valor_taxa_inscricao`), cobrança em `finance/servico_extra.go` (a partir da data do vínculo, `vinculada_em`), handlers em `internal/handlers/servicosextras/` e o fluxo de solicitação, aprovação e vínculo (eventos 38 a 40 do Anexo A).

**Decisão (2026-11-21):** a academia **deixa de criar e personalizar serviços**. Nós criamos os serviços conforme a demanda e mantemos o controle de tudo: o catálogo fica no código. O módulo passa a se chamar **Serviços** (era "Serviços extras"). Por enquanto são dois: **Transporte** e **Atividade extracurricular**. A academia só configura e disponibiliza o que o catálogo oferece.

**Regras gerais**
- As rotas e telas em que a academia cria, edita e apaga serviço genérico são **removidas**, sem flag, sem código morto e sem legado (mesmo critério da Parte 1; não há academias). O nome visível passa a ser "Serviços"; se o pacote e as rotas de `servicosextras` serão renomeados, a tarefa decide e documenta (sugestão: manter o pacote e documentar as rotas novas).
- **Gratuito** pode ser definido em todo campo em que o pedido o prevê: preço geral, preço da rota, preço da atividade e prazo geral do Transporte. O que é gratuito não gera cobrança.
- **Prazo mensal:** a academia escolhe quais meses do ano civil (janeiro a dezembro) o serviço está disponível. **Esses meses são os cobrados** do estudante, um por vez, a preço × 1 por mês.
- **Adesão e taxa de inscrição permanecem** (confirmado por você): o fluxo atual (solicitação, aprovação, vínculo) continua, e a academia continua podendo cobrar uma **taxa de inscrição**, opcional (pode ser gratuita), cobrada uma vez na adesão aprovada; uma para o Transporte e uma por atividade (sugestão).
- **Adesão tardia:** cobra-se a partir do mês da adesão, só nos meses selecionados que faltam, sem meses retroativos (sugestão, herdada da antiga Parte 7).
- **Alterar preço ou meses** só afeta o que ainda não foi gerado: cobranças **não pagas** de meses removidos são canceladas; as **pagas** nunca são tocadas.
- **Validação de valor:** os campos de preço já nascem rejeitando mais de 2 casas e valor acima do teto do `NUMERIC(14,2)`, mesmo antes do validador único da Parte 8, que depois só consolida.
- Cada recurso declara o módulo `servicos` (Parte 9). Sem academias, não há migração.
- **Persistência (Parte 2B, regra 17):** o catálogo e a configuração de Serviços (Transporte, rotas, veículos, atividades, horários e preços) nascem em tabelas, em CRUD, com a auditoria da Parte 2B. `ServicoExtra` e `CategoriaServico` não são convertidos antes: esta Parte os substitui já em CRUD. A solicitação, a aprovação e o vínculo de serviço seguem em event sourcing, como hoje.

**Transporte**
- **Preço geral** (pode ser gratuito) e **prazo geral** (meses; pode ser definido como gratuito, e então nenhum mês é cobrado, em todas as rotas): opcionais. Se definidos, valem para **todas** as rotas e **nenhuma rota pode definir** o campo (a API recusa).
- Só se define o geral quando nenhuma rota tem valor próprio naquele campo; senão, erro 409 pedindo para limpar as rotas (sugestão).
- **Rotas:** nome (ex.: "Rota 1", "Talatona - Kilamba"); preço da rota (pode ser gratuito; só se não houver preço geral); prazo em meses (só se não houver prazo geral); **veículos** da rota (nome, ex.: "Autocarro 1"); **horário de embarque** (`hh:mm`) de cada rota.
- **Vínculo do estudante:** a **uma só rota** e a **pelo menos um veículo** dessa rota.

**Atividade extracurricular**
- Campos: nome ("Dança", "Jiu Jitsu"...); preço (pode ser gratuito); prazo (meses do ano civil, cobrados); instrutor ou responsável (nome); **horários**: lista de horários, cada um com **hora de início e de fim** (`hh:mm` a `hh:mm`), para cada um dos 7 dias da semana; **coletiva** (true/false).
- **Individual** (`false`): só o estudante vinculado.
- **Coletiva** (`true`): o estudante passa a fazer parte de uma **turma da atividade** (nome e lista de membros). Não é a `Turma` acadêmica e não se cruza com o horário acadêmico (Parte 4 do Plano 2, antiga 15) (sugestão).

**Entregas**
- [x] Catálogo fixo no código (Transporte, Atividade extracurricular) e remoção das rotas de criação genérica (Tarefa 137; as telas, na 43)
- [x] Transporte: preço e prazo gerais, rotas (com horário de embarque), veículos e vínculo (uma rota, pelo menos um veículo) (Tarefa 137)
- [x] Atividade: campos, horários (início e fim), individual e coletiva com turma da atividade (Tarefa 137)
- [x] Cobrança mensal nos meses selecionados e taxa de inscrição em `finance` (adesão tardia, alteração, cancelamento das não pagas) (Tarefa 137)
- [x] Testes: gratuito sem cobrança; geral bloqueia a rota; uma rota por estudante; meses; adesão tardia; valor com mais de 2 casas rejeitado (Tarefa 137)
- [x] Front-end: gestão do Transporte e da Atividade; remoção das telas de serviço genérico (nessa remoção, front-end primeiro) (Tarefa 43 do `rastreio-frontend`)
- [x] Documentação da API atualizada (5.0.0, Tarefa 137)

**Como ficou (Tarefa 137, back-end).** Migration 146: saem `projection_servicos_extras` e `projection_categorias_servico`; entram `servico_transporte` (um por academia, criado na primeira escrita), `servico_transporte_rotas`, `servico_transporte_veiculos`, `servico_atividades`, `servico_atividade_horarios`, `servico_atividade_turmas` e `servico_atividade_turma_membros`, todas em CRUD com auditoria na mesma transação, sem chave estrangeira para tabela reconstruível; a projeção da solicitação ganha `tipo_servico`, `rota_id`, `veiculo_ids` e `turma_id`. Saem os agregados `ServicoExtra` e `CategoriaServico`, 10 tipos de evento e as rotas genéricas (API 5.0.0).
- **Só mensalidade.** O tipo `unico` e o lançamento `preco_unico` deixam de existir; `documento_obrigatorio` e `detalhes_personalizados` saíram (o documento da inscrição é sempre opcional). A **disponibilidade por ano/curso** (Tarefas 87 e 112) e a **validação de métodos contra o provedor ativo** (Tarefa 121) foram **mantidas** nos dois serviços.
- **Preço e prazo definidos no geral do Transporte** bloqueiam o valor próprio da rota nos dois sentidos (409 ao definir o geral com rota própria; 400 ao definir rota própria com geral definido). Uma rota só é oferecida quando tem preço, prazo, métodos (se paga) e veículo ativo; a atividade coletiva só com turma ativa.
- **Turma da atividade:** escolhida **pela academia na aprovação** (`turma_id`, obrigatório na coletiva). O estudante entra na turma quando o vínculo é efetivado (também depois do pagamento da taxa) e sai quando a inscrição é cancelada ou ele sai da academia.
- **Meses removidos:** cancela as cobranças não pagas (e só as sem pagamento em andamento no provedor: a mesma guarda de anular/cancelar) das inscrições vinculadas daquele serviço ou rota.
- **Apagar** rota, veículo, atividade ou turma só é possível se nenhuma inscrição os usou; senão, 409 e desativar.
- **Corrigido de passagem:** `POST /financeiro/servicos-extras/obrigacao/pagamento` ignorava o `solicitacao_id` do corpo (campo `json:"-"`) e sempre respondia 400; nenhum teste o cobria.
- **Fica para depois:** o módulo `servicos` por recurso (Parte 9) e o validador único de dinheiro (Parte 8, que consolida o que a 137 já aplica nesses campos).

---

### Parte 8 — Validação do módulo financeiro ✅

**Estado:** Implementada ✅ · **Depende de:** 6, 7

**Já existe (a auditar, não refazer):** guarda de operação única (`unique_operation_guard.go`), idempotência em `aplicarEfeitosPagamento`, conferência ao vivo no provedor antes de confirmar (Tarefa 79), bloqueio de anular/reativar/cancelar cobrança paga (Tarefa 114), reconciliação (Tarefa 121), auditorias anteriores (Tarefas 40 a 46), convenção do valor monetário (Tarefa 26: `roundAmount`, rejeição de mais de 2 casas na cobrança, no QR Code e na mensalidade; coluna `NUMERIC(14,2)`).

**Atualização (2026-12-22, Plano 2, Parte 34, Tarefa 156):** a consulta ao provedor apagava a entidade e a referência de cobranças `REF`; corrigido, com migration `162` para as já criadas. O aviso assíncrono da AppyPay deixou de fazer descartar o aviso de pagamento.

**Objetivo:** provar com testes e corrigir o que faltar nas **cinco** garantias, valendo para os **dois provedores**, para estudante **e encarregado**, e para mensalidades **e serviços** (Transporte e Atividade extracurricular). Não muda regra de preço: só corrige desvio. A Garantia 4 endurece a validação de entrada: valor inválido passa a receber **erro 400** em vez de ser arredondado em silêncio. A Garantia 5 separa, com um vocabulário único, a **dívida não paga** do **pagamento em andamento** e fixa o que a troca de provedor (e todo cancelamento) pode ou não tocar.

**Garantia 1 — O estudante paga o que deve e a academia sabe:** só o provedor confirma; callback repetido não duplica; valor confirmado = valor cobrado; o "pago" aparece para academia, estudante e encarregado e não volta a pendente; pagamento sem dívida correspondente fica "não identificado".

**Garantia 2 — Valor certo:** o preço sai da configuração (tipo de estudante, características, ano/nível, curso), calculado só no servidor; fica **congelado na cobrança**; um teste por combinação de tipo/nível/serviço (preço geral ou da rota; atividade).

**Garantia 3 — Nunca cobrar o que já foi pago:** conferir "já pago" e "já pendente" antes de criar cobrança; restrição única por (estudante, item, período) no banco; criações simultâneas (duplo clique, dois aparelhos, estudante + encarregado) geram **uma** cobrança; pagar dívida paga é recusado.

**Garantia 4 — Dinheiro com o tipo e a validação certos** (verificado em `main` @ `ffc13e2`)
- **O que está certo:** o banco usa `NUMERIC(14,2)` (`valor` de mensalidade e de matrícula, `preco` e `valor_taxa_inscricao` de serviço extra). No Go, `float64` com `roundAmount` é decisão documentada (Tarefa 26) e as somas são arredondadas depois de acumular (`finance/mensalidade.go`, `finance/pagamento_externo.go`). Não há `==` direto em dinheiro em código de produção. **Manter `float64` no Go; não migrar o tipo.**
- **Falha 1:** `preco` e `valor_taxa_inscricao` do serviço extra (`validarCamposPagamentoServico` e `validarCamposTaxaInscricao`, em `internal/domain/aggregates/servico_extra.go`) só validam `> 0`. Aceitam 15,999 e o banco arredonda em silêncio, contra a regra da Tarefa 26. **Atualização (2026-11-21):** a Parte 7 substitui esse agregado (a taxa de inscrição permanece e continua validada). Os campos novos (preço geral e da rota do Transporte, preço da atividade) já nascem com 2 casas e teto na Parte 7; aqui o validador único passa a servir a todos.
- **Falha 2:** nenhuma validação de valor tem teto. Um valor a partir de 10¹² estoura o `NUMERIC(14,2)` na projeção, depois de o evento já estar no ledger. Vale também para o `valor` da mensalidade (`finance/mensalidade.go`).
- **Falha 3:** `amountsEqual` (`finance/servico.go`) só é usada em testes. Usá-la onde o valor esperado é comparado com o confirmado pelo provedor, ou removê-la.
- As falhas 1 e 2 foram identificadas por leitura do código; o teste da entrega abaixo deve reproduzi-las antes da correção.

**Garantia 5 — Cobrança pendente e pagamento pendente são coisas diferentes (regra universal, 2026-11-28)**

Na Parte 6 ficou escrito que, na troca de provedor, a cobrança nova fecha e cancela a "pendente" de outro provedor quando ele sabe fechar (PayPay) e que, na AppyPay, a "pendente" continua a bloquear a nova, porque cancelá-la só no Spuri deixaria o pagador a poder pagar uma dívida "cancelada". A palavra "pendente" está a servir para duas coisas. A regra passa a ser do sistema, igual para qualquer provedor, para estudante e encarregado, para mensalidade, serviço e avulsa:
- **Cobrança pendente** = uma **dívida não paga**: existe a obrigação e a cobrança está aberta, mas **nenhum pagamento está em andamento**. É nossa: o Spuri pode cancelá-la, substituí-la por outra ou tirá-la (mudança de provedor, mês removido do prazo de um serviço, anulação).
- **Pagamento pendente** = um **pagamento em andamento de verdade no sistema de pagamentos** (provedor ou banco) e **à espera de reconciliação** (confirmação). **Não é nosso para mexer:** não se cancela, não se anula, não se reativa, não se fecha e não se substitui até a reconciliação o resolver (pago, falhou ou expirou). **São estes, e só estes, que a troca de provedor protege.**
- **Quem decide se há pagamento em andamento** é uma única função do pacote `finance`, usada por **todos** os caminhos que cancelam, anulam, reativam, fecham ou substituem cobrança (troca de provedor, cancelar cobrança, anular e reativar obrigação, meses removidos da Parte 7). Hoje a regra existe em `garantirCobrancasSemPagamento` (mensagem "pagamento aguardando confirmação") e em pontos isolados da Parte 6; a entrega passa a ter um só critério, com a consulta ao vivo ao provedor quando ele a oferece.
- **Troca de provedor, então:** a cobrança nova substitui a **cobrança pendente** do outro provedor, seja qual for o provedor (fechando-a no provedor quando ele sabe fechar); se há **pagamento pendente**, a cobrança nova **espera** (é recusada com a mensagem "há um pagamento em andamento; aguarde a confirmação") até a reconciliação resolver.
- **Provedor que não sabe fechar (AppyPay):** o risco que a Parte 6 evitava (o pagador pagar uma dívida "cancelada") passa a ser tratado pela **reconciliação**, não por bloqueio: se uma cobrança substituída receber pagamento, ele é **aplicado à dívida** (a dívida é uma só), a cobrança nova ainda aberta é cancelada e, se a nova já foi paga, o segundo pagamento é tratado como pagamento em duplicidade (regra da Parte 6). Esta é a parte que muda o comportamento da Tarefa 136 e exige teste por provedor (**confirmado por você em 2026-11-30**, com um acréscimo: o estudante é avisado, na resposta da geração, para não pagar pela referência antiga).
- **Vocabulário:** "cobrança pendente" e "pagamento pendente" passam a ter **um** significado cada em código, estados, mensagens da API, front-end e documentação; nenhum texto usa "pendente" para o outro.

**Entregas**
- [x] Relatório do que já cumpre e do que foi corrigido (no documento da Tarefa 140)
- [x] Testes das quatro garantias (um que falha quando a regra é desfeita, por regra) (Tarefa 140: `garantias_1_a_3_integration_test.go`, `divida_unica_integration_test.go`, `validacao_dinheiro_integration_test.go`, `garantia5_troca_integration_test.go`)
- [x] Cobertura com AppyPay e PayPay, estudante e encarregado, mensalidade e serviço (Tarefa 140; o encarregado paga com a identidade efetiva do educando, então o serviço recebe o mesmo estudante; além disso, um teste no router real (`TestEncarregado06…`) prova que o encarregado chega à rota de pagamento do educando na fase de ação e é barrado com outro educando)
- [x] Validador único de valor monetário, usado por toda entrada de dinheiro: finito, maior que zero, no máximo 2 casas (rejeitar com erro claro, sem arredondar) e no máximo o limite do `NUMERIC(14,2)` (`internal/utils/dinheiro.go`, Tarefa 140)
- [x] Aplicar o validador no preço geral e no preço da rota do Transporte, no preço da atividade, na taxa de inscrição e em `valor` de mensalidade (e em qualquer validador de serviço antigo que sobreviva à Parte 7) (Tarefa 140; `amount` e `minAmount` da cobrança e do QR Code também)
- [x] Testes: 15,999 rejeitado; valor acima do teto rejeitado **sem gravar evento no ledger**; 19,99 e 0,10 aceitos (Tarefa 140; a falha 2 foi reproduzida antes da correção)
- [x] Usar `amountsEqual` na comparação com o valor confirmado pelo provedor, ou removê-la (Tarefa 140: usada em `divergencia_valor.go`; a tolerância duplicada saiu)
- [x] Garantia 5: função única "há pagamento em andamento?" usada por todos os caminhos que cancelam, anulam, reativam, fecham ou substituem cobrança; troca de provedor protegendo só o pagamento pendente (substitui a cobrança pendente de qualquer provedor); pagamento tardio em cobrança substituída aplicado à dívida (Tarefa 140: `pagamentoEmAndamento`)
- [x] Garantia 5: testes por provedor (AppyPay e PayPay): cobrança pendente é substituída; pagamento pendente bloqueia a nova até a reconciliação; pagamento tardio na cobrança substituída; mês removido de um serviço não cancela cobrança com pagamento em andamento (Tarefa 140)
- [x] Garantia 5: revisar mensagens e textos da API e do front-end para o vocabulário (cobrança pendente × pagamento pendente) (Tarefas 140 e 44 do `rastreio-frontend`)
- [x] Front-end: conferir se os formulários de preço validam 2 casas (Tarefa 44 do `rastreio-frontend`: Transporte e Atividade já validavam ao salvar; todos os campos de valor passam a ter máscara monetária e a regra única)
- [x] Documentação da API: limites e mensagens de erro desses campos (5.1.0, Tarefa 140)

**Como ficou (Tarefa 140, back-end · 44, front-end).** Migration 149. **API 5.1.0 (MINOR).** Só `finance`, `utils`, `cadastros` e o mapeamento de erro do handler mudaram.
- **Validador único** (`utils.ValidarValorMonetario`): finito, maior que zero, no máximo 2 casas (contadas pela representação decimal, sem o erro de ponto flutuante de `v*100`) e no máximo `999999999999.99`. A **falha 2 foi reproduzida**: um valor de 1e12 na mensalidade era recusado só pelo banco, **depois** de o evento estar no ledger, e esse evento depois quebrava o rebuild das projeções. A **falha 1** já estava resolvida pela Parte 7. A **falha 3**: `amountsEqual` passou a ser a única comparação do valor do provedor com o cobrado.
- **Garantia 3 tinha um defeito real:** não havia restrição no banco e 12 pedidos simultâneos geravam 10 cobranças para o mesmo mês. A migration 149 cria `financeiro_dividas_reservas` (chave primária = a dívida: mensalidade ou serviço extra); a reserva é tomada antes de gravar a cobrança (`CreateCharge` e `CreateGPOQRCode`) e se refaz sozinha quando a cobrança que a segurava terminou sem pagar ou nunca chegou a existir. O teste de duplicidade da Parte 6 passou a simular dados anteriores à migração (apagando a reserva).
- **Garantia 1 tinha um defeito real:** depois de paga, uma consulta em que o provedor voltava a dizer "pendente" rebaixava a **cobrança** para `aguardando_pagamento` (a mensalidade ficava paga). Pago passou a ser definitivo.
- **Garantia 5 implementada como no texto, para qualquer provedor:** `pagamentoEmAndamento` é a única regra; a troca de provedor substitui a cobrança pendente do outro provedor (marcas `substituida` e `referencia_pode_ser_paga`) mesmo quando ele não sabe fechar (AppyPay), recusa a nova com **409** `ErrPagamentoEmAndamento` se há pagamento em andamento, e o pagamento tardio da referência substituída quita a dívida e cancela a cobrança nova (também marcada como substituída, para um pagamento posterior dela virar duplicidade). A cobrança substituída continua no registro da reconciliação e mantém o snapshot das credenciais. **Acréscimo pedido por você:** a resposta da geração traz `cobranca.cobrancas_substituidas` e `cobranca.aviso_substituicao`, e o front-end mostra o aviso junto da referência nova.
- **Continuam a ser conflito** (`CobrancaConflitoPosCancelamento`, análise manual): pagamento de valor diferente, dívida anulada e cobrança cancelada por outro motivo que não a substituição.
- **Limitações conhecidas:** a AppyPay não devolve o valor na consulta, então "valor confirmado = valor cobrado" só é verificado no PayPay (como já era); o aviso ao estudante aparece **depois** de gerar a referência nova (o backend só sabe da antiga nesse momento), não antes; o webhook tardio foi testado nos dois provedores (AppyPay e PayPay com assinatura RSA) e a consulta, que é o mesmo caminho, nos dois sentidos.

---

# Fase 4 — Assinaturas e pagamento manual

### Parte 9 — Módulos e assinaturas: catálogo no código, preço por limite de estudantes, demonstração, bloqueio e ativação ✅

**Estado:** Implementada ✅ (Tarefa 141 no back-end e Tarefa 45 no front-end) · **Depende de:** 4

**Como o back-end ficou (Tarefa 141, API 6.0.0):** pacote `internal/modulos` (catálogo, cálculo, rotas declaradas, serviço) e `internal/handlers/assinaturas`; migration 150; eventos `ModuloPeriodoAtivado`, `ModuloExcedenteAplicado` e `ModuloPeriodoCancelado` no agregado `Financeiro` (projeção `modulos_periodos` e `modulos_excedentes`); preços, versões, pedido pendente e reservas de vaga em tabelas CRUD; bloqueio dentro do `AuthMiddleware`, depois da identidade efetiva; teste que percorre o router e exige o módulo (ou a isenção) de cada rota; reserva atómica de vaga por advisory lock de transação; alteração de preço com o código do 2FA (finalidade nova `alteracao_preco`). **Não existia** nesta parte (a cobrança e o pagamento do módulo, a ativação por pagamento e o excedente pago vieram na Parte 10, Tarefa 142): cancelamento e ativação manual pelo FPP com código (Parte 11) e a cota de SMS da Comunicação (Parte 23: até lá o módulo Comunicação fica inativo e `POST /comunicacao/mensagens` é recusado).

**Já existe:** nada de assinatura. Reaproveitar: papéis de admin (`RequireFPP`), o cadastro público de academia com **ativação por admin** (`AtivarAcademia`) e os **status por nível** do estudante (`status_escolar_fundamental`, `status_escolar_medio`, `status_superior`, com os valores `em_andamento`, `finalizado` e `inativo`) para contar estudantes ativos. O código por e-mail do 2FA (`dois_fatores_service`, Tarefa 122) é reaproveitado na Parte 11. Da Parte 4 vêm a **classificação de rotas** (`internal/permissoes/rotas.go`: livre, exige permissão, reservada, negada), com *negar por padrão* e um teste que percorre o router, e a **identidade efetiva** (`internal/middleware/identidade_efetiva.go`): o secretário age como a academia e o encarregado como o educando.

**Mudança de modelo (2026-11-21):** administradores **não criam** mais planos nem módulos. **Módulos, recursos e planos (prazos) são definidos no código**, num catálogo versionado. Os **preços** são dados que o administrador **FPP** pode alterar (ver "Preços editáveis pelo FPP"); os valores iniciais vêm do catálogo. Saem do plano: o CRUD de módulos e de planos e a tela de gestão de planos; fica só a edição de preços pelo FPP. **Gratuito** continua possível onde o pedido o descreve (preço geral, preço da rota e preço da atividade, e prazo geral do Transporte; Parte 7). O **único plano gratuito dos módulos** é a **demonstração** (ver abaixo).

**Catálogo** (1 mês = 30 dias, mês comercial)

| Módulo (`id`) | Recursos | Preço do módulo | Planos |
|---|---|---|---|
| Gestão Acadêmica (`gestao_academica`) | Gestão Acadêmica, Matrículas e Inscrições, Avaliação, Notas e Assiduidade, Sumários e tudo que envolve diretamente os processos acadêmicos (horários, grupos, material de apoio, refazer matrícula) | **30.000 Kz/mês** fixos se o limite contratado for de até **1.000 estudantes**; acima de 1.000, **30 Kz/mês por estudante** do limite (30 × limite) | Mensal (1 mês): preço × 1 · Semestral (6 meses): preço × 6 · Anual (12 meses): preço × 12 |
| Finanças (`financas`) | Receber pagamentos, configurar cobranças, gestão de propinas, credenciais dos provedores, pagamento manual etc. | **15 Kz/mês por estudante** do limite contratado (15 × limite) | Mensal × 1 · Semestral × 6 · Anual × 12 |
| Facturação (`facturacao`) | Todas as funcionalidades de facturação (Parte 12) | **10 Kz/mês por estudante** do limite da Gestão Acadêmica (desde 2026-12-27, Parte 47 do Plano 2; antes, preço fixo por plano) | Mensal × 1 · Trimestral × 3 · Semestral × 6 · Anual × 12 (os pacotes do Ulemo) |
| Comunicação (`comunicacao`) | Comunicação e Notificações (SMS manual, agendado e automático, configuração de notificações da academia; Partes 23 a 27) | Pacotes de SMS (não é por prazo) | Pacotes na tabela abaixo |
| Serviços (`servicos`) | Transporte e Atividade extracurricular (Parte 7) | **15 Kz/mês por estudante** do limite contratado (15 × limite) | Mensal × 1 · Semestral × 6 · Anual × 12 |

O módulo **Comunidade** e seus recursos ficam no `Plano de Atualizações 2.md`; ele entra neste catálogo, por código, quando aquele plano for executado.

**Pacotes do módulo Comunicação** (os planos do provedor de SMS; só definem quantas mensagens a academia pode enviar, Parte 23; valores iniciais)

| Pacote | Quantidade | Preço/SMS | Total do pacote |
|---|---|---|---|
| SMS Básico | 1.000 | 8,80 Kz | 8.800 Kz |
| SMS Start | 10.000 | 8,80 Kz | 88.000 Kz |
| SMS Pro | 30.000 | 7,98 Kz | 239.400 Kz |
| SMS Pro Max | 50.000 | 7,98 Kz | 399.000 Kz |
| SMS Ultra | 500.000 | 7,80 Kz | 3.900.000 Kz |

**Preços editáveis pelo FPP** (2026-11-22)
- Um administrador **FPP** pode alterar os **preços dos módulos**: os **fixos** (30.000 Kz da Gestão Acadêmica até 1.000 estudantes; os quatro planos da Facturação) e os **por estudante** (30 Kz da Gestão Acadêmica acima de 1.000; 15 Kz de Finanças e de Serviços). Nos pacotes de SMS, o preço por SMS (a quantidade de cada pacote é do código) (sugestão). Continuam no código: módulos, recursos, prazos dos planos e as regras (o corte de 1.000 estudantes, por exemplo).
- Os **valores iniciais** são os do catálogo acima, carregados no banco; depois disso, o banco é a fonte dos preços vigentes.
- **A alteração vale só para academia que não tem o módulo contratado.** Quem já contratou e pagou não é afetado: cada período guarda os **preços vigentes na contratação** (valor fixo e preço unitário). O **excedente** daquele período usa esses preços congelados, **nunca o preço novo**. Quando o período acaba e a academia contrata de novo, vale o preço então vigente.
- Cobrança já criada e ainda não paga mantém o preço da criação; se expirar, a nova nasce com o preço vigente (sugestão).
- **Renovação antecipada** (novo período comprado antes de o atual acabar): o período atual mantém o seu preço e o novo usa o preço vigente (confirmado por você; ponto 54).
- **Registro:** cada alteração cria uma **versão** do preço (valor anterior, valor novo, quem, quando e motivo), sem apagar as anteriores, em tabelas (CRUD, Parte 2B, regra 17; os períodos de assinatura e as cobranças do Spuri seguem em event sourcing). Só o `fpp` altera, com o validador monetário da Parte 8 (2 casas e teto) e **confirmação por código por e-mail**, como na Parte 11 (mantida por você). A demonstração não tem preço.
- **Avisos de alteração de preço** (confirmado por você), enviados só depois que a alteração é confirmada pelo código e salva, um por alteração e por destinatário:
  - Os **outros administradores FPP** (todos, menos o que alterou) recebem um aviso informando que o administrador **[nome]** alterou o preço do plano de um módulo (módulo, plano, valor anterior e novo, data). Evento 42 do Anexo A.
  - As **academias que têm o módulo contratado** (período em curso) recebem um aviso sobre a atualização dos preços, **sem dizer quem alterou**; o texto deixa claro que o período em curso não muda e que o novo preço vale na próxima contratação (sugestão). Evento 43 do Anexo A. Academia sem o módulo contratado não recebe aviso (sugestão).
  - Por e-mail (e-mail verificado do administrador e da academia), pelo envio existente (`brevo_mailer`) até o núcleo de notificações (Parte 21) existir (sugestão).

**Preço por limite de estudantes** (novo modelo, 2026-11-22; vale para Gestão Acadêmica, Finanças e Serviços)
- Ao contratar, a academia **define quantos estudantes tem** (o limite, N). **N é o máximo de estudantes que ela pode cadastrar durante o período do plano.**
- **Gestão Acadêmica:** valor mensal = **30.000 Kz** fixos se N ≤ 1.000; se N > 1.000, **30 × N**. **Finanças e Serviços:** valor mensal = **15 × N**. Total do plano = valor mensal × meses do plano.
- O limite, o valor e os **preços unitários vigentes na contratação** ficam **congelados** no período contratado (e na cobrança).
- Cada módulo guarda o limite do seu período; o front sugere, ao contratar, o limite vigente da Gestão Acadêmica (sugestão). O limite de cadastro, porém, é um só: o da Gestão Acadêmica.

**Limite de cadastro e histórico (Gestão Acadêmica)**
- O recurso **cadastro de estudantes** só deixa cadastrar enquanto os estudantes **ativos vinculados à academia** (ver "Termos usados") forem menos que o limite vigente. A checagem é **atômica**: dois cadastros ao mesmo tempo não passam do limite, e um lote que ultrapassaria é recusado inteiro, informando quantas vagas restam (sugestão).
- Ao atingir o limite, o cadastro é recusado com mensagem clara e um aviso (CTA) para comprar o excedente. Estudante finalizado, inativo ou desvinculado libera vaga (sugestão).
- **Mecanismo de histórico:** cada período da Gestão Acadêmica guarda seu **limite** (o contratado mais os excedentes pagos). Assim o módulo sabe **quantos estudantes poderiam ser cadastrados em um contrato anterior**: o limite do contrato anterior vem como valor sugerido na renovação e fica visível à academia e ao FPP. Um limite novo não pode ser menor que o número de estudantes ativos já cadastrados (sugestão).

**Excedente: cadastrar mais estudantes com contrato em curso** *(regra atual desde 2026-12-27, Partes 39, 41 e 47 do Plano 2)*
- A academia define o **excedente** (E: quantos estudantes a mais quer cadastrar). Ele aumenta o **limite da Gestão Acadêmica** paga em curso **e o das renovações já pagas** (cada período fica com o maior entre o limite dele e o novo; decidido em 2026-12-28).
- **Na Gestão Acadêmica só se cobra o que passar de 1.000** (os primeiros 1.000 são o valor fixo mensal): por período de Gestão, `máx(0, novo limite − máx(limite desse período, 1.000)) × preço unitário congelado dele × meses dele que faltam`. De 600 para 800 não paga; de 600 para 1.200 paga 200; de 1.500 para 1.700 paga 200.
- **Finanças, Facturação e Serviços** pagam, ao preço unitário congelado de cada período e pelos meses que faltam dele, **cada estudante que ainda não cobrem**: `máx(0, novo limite − cobertura atual)`, intervalo a intervalo (um acréscimo pago por uma renovação futura só cobre a partir da data dela). Módulo terminado não paga.
- **Meses que faltam** = dias restantes do período ÷ 30, arredondando para cima (mês comercial).
- Uma **única cobrança**, com uma linha por módulo e período; o limite só sobe depois de **todo o pagamento** confirmado (pelo provedor ou marcado como pago manualmente, Parte 11). Se o total for **0 Kz**, o limite sobe na hora, sem pedido de pagamento, com registo de quem pediu.
- Com a Gestão Acadêmica paga sem período em curso não há excedente: é preciso contratar um plano novo (Parte 10).

**Exemplos**

| Caso | Contratação inicial | Excedente |
|---|---|---|
| Gestão Acadêmica e Finanças, anuais, em janeiro, N = 500 | Gestão: 30.000 × 12 = **360.000 Kz**; Finanças: 15 × 500 × 12 = **90.000 Kz** | Em junho, E = 100: Gestão 30 × 100 × 6 = **18.000 Kz**; Finanças 15 × 100 × 6 = **9.000 Kz** |
| Gestão Acadêmica anual e Finanças mensal, em janeiro, N = 1.200 | Gestão: 30 × 1.200 × 12 = **432.000 Kz**; Finanças: 15 × 1.200 × 1 = **18.000 Kz** | Em fevereiro, E = 100: Gestão 30 × 100 × 11 = **33.000 Kz**; Finanças **não paga**, o plano já terminou |

Nos exemplos, os meses que faltam (6 e 11) são os dados de cada cenário; no sistema vale a regra dos dias restantes ÷ 30, arredondando para cima. **Os exemplos acima são anteriores a 2026-12-27:** hoje, no primeiro, a Gestão Acadêmica não pagaria nada (600 não passa de 1.000) e Finanças pagaria os mesmos 9.000 Kz.

**Plano de demonstração gratuita**
- Plano `demonstracao`: **15 dias** (dias corridos, não mês comercial), **sem preço**, para os módulos **Gestão Acadêmica e Finanças**.
- **Só configuração**: a academia não terá nenhum estudante cadastrado (limite 0). Fica **de fora o recurso de cadastro de estudantes** (individual e em lote), porque ele emite SMS sistemáticos, como as credenciais, por conta do Spuri, e nada entrou no caixa para pagá-los. Em Finanças, só a configuração (provedores e cobranças).
- Regra geral: **nenhum recurso que emita SMS por conta do Spuri** entra na demonstração. Além do cadastro de estudantes, fica de fora o **cadastro de encarregado** e o reset das credenciais dele (tratamento semelhante ao do estudante). **Secretário e professor** podem ser criados e ter as credenciais resetadas, e as credenciais vão por **e-mail** em vez de SMS (confirmado por você). Fora da demonstração, voltam a ir por SMS. É uma exceção à regra de nunca enviar senha por e-mail (Partes 4 e 28 passam a consultar se a academia está em demonstração).
- Quem ativa: a própria academia, **uma única vez**, depois de aprovada (sugestão). Origem `demonstracao`; sem cobrança e sem recibo.
- Fim automático em 15 dias; depois os módulos ficam inativos (a consulta continua). Não renova: para continuar, contrata plano pago (Parte 10). Contratar um plano pago durante a demonstração substitui a demonstração daquele módulo (o período pago começa na confirmação do pagamento) (sugestão).
- **Só para quem ainda não paga (Tarefa 152, Parte 30 do Plano 2):** com plano ou módulo **pago** em curso (plataforma ou manual, vigente, em qualquer módulo) a ativação é recusada (409 `demonstracao_indisponivel_com_plano_pago`) e `disponivel` é `false`; plano vencido ou cancelado não bloqueia.
- No catálogo, cada plano lista os **recursos excluídos**. As rotas declaram o **módulo e o recurso** (ex.: `cadastro_estudantes`) e o middleware recusa a ação de recurso excluído do plano ativo, com um código estável (`recurso_indisponivel`) e o id do módulo, para o front mostrar o aviso de contratação.

**Assinatura da academia (por módulo)**
- **Módulo ativado/desativado para a academia** indica se ela pode usar os recursos do módulo. Estado **calculado pelas datas**: fim = início + meses × 30 dias. Sem botão manual de "inativar"; cancelar manualmente só pelo FPP, com a validação por código da Parte 11 (sugestão).
- **Comunicação** é exceção: não tem prazo; o módulo está **ativo enquanto houver cota de SMS**; esgotada, ele desativa (Parte 23).
- Um período ativo por módulo; renovar com período ativo **soma** o prazo ao fim atual (sugestão).
- Cada período guarda a **origem** (`plataforma`: pago pelo provedor; `manual`: pago por fora, marcado pelo FPP; `demonstracao`: demonstração gratuita, sem cobrança) e a cobrança que o gerou.
- **Academia nova nasce sem assinatura.** Quando o cadastro é aprovado, ela mesma paga os módulos escolhidos ou ativa a demonstração gratuita; o administrador só entra para definir que foi pago por fora (Parte 11). Sem academias hoje, **não há migração**.
- **Todo módulo é independente:** cada recurso depende só do próprio módulo, e nenhum módulo exige outro ativo.

**Ativação e desativação automáticas**
- **Ativar:** só depois de **pagamento confirmado**, seja pelo provedor (Parte 10) seja marcado como pago manualmente por um administrador FPP (Parte 11). As duas entradas chamam a **mesma função de ativação, idempotente**: repetir não soma o prazo duas vezes.
- **Desativar:** automático no fim do período, por data, sem ação de ninguém. Avisos de vencimento ficam para o catálogo de notificações (a definir).

**Bloqueio (back-end, em middleware)**
- O bloqueio é feito **no back-end, na camada de middleware**, antes de o handler rodar; o front só reflete (regra 1). Um middleware `RequireModulo(<id>)` é aplicado por grupo de rotas (ou por rota) e confere se o módulo está ativo para a academia do usuário (cache curto, invalidado quando o módulo é ativado ou desativado; sugestão). Roda **depois da identidade efetiva**, para consultar o módulo da academia certa quando quem age é o secretário ou o encarregado.
- **Módulo inativo: a consulta continua e a ação é bloqueada.** Leitura (GET e HEAD) passa. Criar, editar, remover, pagar, enviar e qualquer ação que mude dado ou mexa em dinheiro (POST, PUT, PATCH, DELETE, inclusive as rotas `/async`) é recusada. Rota POST que é só consulta (ex.: uma busca) se declara como consulta, explicitamente (sugestão).
- Cada rota **declara o seu módulo** e se é consulta ou ação. Um **teste de cobertura**, no mesmo padrão do teste de `internal/permissoes` (negar por padrão), percorre as rotas registradas e falha se alguma não declarar módulo ou isenção (regra 11). Isentas: autenticação, "Minha assinatura / Módulos", pagamento de módulos, webhooks e consulta de pagamento, rotas de admin e rotas do sistema.
- Vale para **todos os perfis** da academia (secretário, professor, estudante, encarregado), pelo módulo da academia onde atuam. Na Gestão Acadêmica inativa, todos só consultam; estudantes e encarregados não pagam mensalidades.
- Ação recusada responde com o texto genérico **"Serviço indisponível no momento"** (regra 10), mas traz um **código estável (`modulo_inativo`) e o id do módulo**, para o front montar o aviso de contratação (sugestão).
- A academia **sempre** entra, vê "Minha assinatura / Módulos" (mostra o estado real, porque é onde ela renova; a confirmar) e **paga módulos**. Confirmações de pagamentos já iniciados continuam sendo registradas.
- SMS e e-mail do próprio sistema (credenciais, segurança) não dependem de módulo.
- O back-end expõe a **lista de módulos ativos** da academia do usuário, para o front.

**Navegação (front-end)**
- O front **permite a navegação** por todas as rotas, inclusive as de módulos inativos, e **bloqueia a ação**: botões e formulários de ação ficam desativados (o middleware continua sendo a garantia).
- Em toda tela de um módulo inativo aparece **sempre** um **aviso (CTA)** informando que o módulo precisa ser contratado, com um **botão que leva à página de assinatura daquele módulo** (planos, preços e contratação, Parte 10).
- O botão aparece para quem contrata, a **academia**. Para secretário, professor, estudante e encarregado, que não contratam, o aviso é o genérico "Serviço indisponível no momento", sem botão (sugestão; regra 10).
- A barra lateral mostra os módulos conforme o perfil e as permissões, já que a navegação é permitida; marcar visualmente os inativos é sugestão.
- Quem decide continua sendo o back-end; o front só esconde, mostra e avisa.

**Entregas**
- [x] Catálogo de módulos, recursos e planos no código e tabela de preços (valores iniciais do catálogo), com um teste por preço
- [x] Tela e API do FPP para alterar preços: versões auditadas, validador da Parte 8 e código por e-mail; o período contratado guarda os preços vigentes na contratação
- [x] Avisos de alteração de preço: aos outros FPP (com o nome de quem alterou) e às academias com o módulo contratado (sem o nome)
- [x] Cálculo de preço por limite (Gestão: 30.000 fixos se N ≤ 1.000, senão 30 × N; Finanças e Serviços: 15 × N) e limite congelado no período
- [x] Limite de cadastro de estudantes (atômico, individual e em lote) e histórico do limite por período da Gestão Acadêmica
- [x] Cálculo do excedente por módulo, com os meses que faltam de cada período, e testes com os dois exemplos
- [x] Plano de demonstração (15 dias, Gestão Acadêmica e Finanças, sem cadastro de estudantes nem de encarregado) e exclusão de recursos por plano no middleware
- [x] Credenciais de secretário e professor por e-mail, só enquanto a academia estiver em demonstração
- [x] Assinatura por módulo (períodos, estado por datas, origem, renovação soma prazo) e função de ativação idempotente
- [x] Middleware `RequireModulo` em **todas** as rotas existentes (consulta passa, ação é bloqueada), com teste de cobertura das rotas
- [x] Endpoint de módulos ativos da academia
- [x] Front-end: navegação livre com ação bloqueada e aviso (CTA) com botão para a página de assinatura do módulo; tela "Minha assinatura / Módulos" e página de assinatura de cada módulo
- [x] Documentação da API atualizada

---

### Parte 10 — Contratação paga de módulos e de excedente de estudantes ✅

**Estado:** Implementada ✅ (Tarefa 142 no back-end e Tarefa 46 no front-end) · **Depende de:** 8, 9


**Como o back-end ficou (Tarefa 142, API 6.1.0 MINOR):** `internal/finance/cobranca_modulo.go` é a única porta do pacote `modulos` no financeiro (emitir, consultar e cancelar a cobrança do contexto `spuri`, estado lido do payload, métodos do provedor do Spuri); `gerarCobranca` passou a aceitar o contexto e a academia pagadora, e o payload ganhou `academia_pagadora` e `modulo_pedido_id` (campos `json:"-"`, que só o servidor preenche). `internal/modulos/pedidos.go` guarda o pedido em `modulos_pedidos` (migration 151, CRUD com auditoria `ModuloPedido`) com a cotação congelada, e faz criar, reaproveitar, consultar, cancelar e **aplicar o pagamento** (chama `Ativar` ou `AplicarExcedente` com o id da cobrança como chave). O gancho `aplicarEfeitosPagamento` chama a aplicação, então webhook, consulta e reconciliação ativam o módulo pelo mesmo caminho. Rotas novas em `internal/handlers/assinaturas/pedidos_handlers.go` (seção 29.10 da API), todas só da academia e isentas do bloqueio.

**Decisões desta parte:** (1) **o pedido é uma tabela CRUD** e a cobrança e a ativação continuam no ledger (o pedido só liga uma cobrança ao que ela compra); (2) a regra "uma cobrança pendente por (academia, módulo)" virou **reserva de dívida no banco** (`financeiro_divida_reservas`) mais uma trava por (academia, tipo, módulo): o mesmo pedido devolve o existente, um pedido diferente recebe `409 pedido_pendente` com o pedido aberto; (3) cobrança expirada, falhada ou cancelada encerra o pedido e libera o módulo; (4) **a consulta continua a perguntar ao provedor por cobrança expirada ou falhada**, porque o núcleo promove para paga: pagamento depois de expirar ativa mesmo assim; pagamento depois de a academia cancelar **não** ativa (o núcleo regista o conflito para o FPP, como nas cobranças de estudante); (5) valor confirmado que não bate com o do pedido não ativa; (6) excedente cujo módulo perdeu o período entre o pedido e o pagamento fica em `resultado.linhas_sem_periodo`; (7) acrescentada a rota de **cancelar o pedido**, que o plano não listava mas que a regra de uma cobrança por módulo exige (sem ela, um plano escolhido errado travaria o módulo até a cobrança expirar).

**Regras**
- A academia escolhe **módulo + plano** (ou um pacote de SMS, Parte 23). Nos módulos que cobram por estudante, **define também o limite de estudantes** (Parte 9). A cobrança sai no **provedor ativo do Spuri** (Parte 6), com o preço **calculado naquele momento**: preço vigente × limite × meses. O período contratado **congela** esses preços (Parte 9).
- O módulo só ativa **depois do pagamento confirmado pelo provedor** (regras da Parte 8), pela função idempotente da Parte 9.
- Pagamento confirmado depois de a cobrança expirar: ativa mesmo assim, o dinheiro entrou.
- Renovação soma ao fim atual; o limite novo vale para o período novo. Mudar o preço no catálogo depois não afeta cobrança já criada.
- **Excedente de estudantes** (Parte 9): a academia define quantos a mais quer; o sistema calcula o que falta pagar em cada módulo (regra atual na Parte 9), numa **única cobrança**. O limite só sobe depois do pagamento, salvo quando não há nada a pagar. Paga pelo mesmo caminho.
- A **demonstração gratuita** (Parte 9) se ativa sem cobrança e sem passar por aqui.
- Uma cobrança pendente por (academia, módulo) de cada vez, para não duplicar (sugestão).
- Pagamento de módulo (Academia → Spuri) nunca se mistura com pagamentos de estudantes (Estudante → Academia).
- Origem do período: `plataforma`. Se o pagamento for feito por fora, vale a Parte 11.

**Entregas**
- [x] Cobrança do módulo, com o limite informado, no provedor do Spuri e ativação após confirmação
- [x] Cobrança única de excedente (uma linha por módulo) e aumento do limite só após o pagamento
- [x] Renovação e idempotência
- [x] Front-end: informar o limite, contratar, comprar excedente e acompanhar pagamento na página de assinatura de cada módulo (destino do aviso CTA da Parte 9)
- [x] Documentação da API atualizada

---

### Parte 11 — Pagamento manual (fora do sistema) ✅

**Estado:** Implementada ✅ (Tarefa 143 no back-end; 47 no front-end). Os pacotes de SMS (Parte 23) e o recibo (Parte 12) ligam-se ao mesmo gancho quando essas partes existirem · **Depende de:** 4, 8, 10

**Já existe:** o **pagamento externo** das cobranças do estudante: a academia marca pendências como pagas fora da plataforma (`finance/pagamento_externo.go`, método `EXTERNO`, com observação e referência; handlers em `financeiro_pagamento_externo_handlers.go`; evento 31 do Anexo A). Não existe nada do lado do Spuri. A tarefa começa lendo o que o mecanismo atual cobre (mensalidades, serviços) e o **generaliza**.

**Regra:** **toda cobrança** pode ser marcada como **paga manualmente**, nas duas direções.

| Cobrança | Quem marca | Validação |
|---|---|---|
| Estudante/encarregado → academia (mensalidade, serviços) | Academia e secretário, só da própria academia | Motivo obrigatório e auditoria |
| Academia → Spuri (módulos, excedente de estudantes, pacotes de SMS) | Só administrador `fpp` | Motivo obrigatório, auditoria e **código por e-mail** |

**Efeito: a mesma sequência de um pagamento por provedor.** A marcação chama o **mesmo gancho idempotente** (`aplicarEfeitosPagamento`, hoje usado pelo webhook, pela consulta manual e pela reconciliação), com origem `manual`. Resultado: a cobrança fica "paga" e não volta a pendente; a dívida é abatida; o **módulo é ativado** (Parte 9) ou a **cota de SMS é atualizada** (Parte 23); o **recibo** é emitido (Parte 12); as notificações financeiras saem (Parte 25).

**Dados da marcação:** motivo (obrigatório); forma do pagamento (dinheiro, depósito, transferência, outro) e referência ou número do comprovativo (opcionais, como o pagamento externo de hoje); data do pagamento (não futura, fuso de Luanda); valor igual ao cobrado, ou seja, **pagamento total** (parcial fora do escopo) (sugestão).

**Atribuição manual de módulo (negociação fora do sistema)** — substitui a antiga "atribuição manual sem cobrança nem recibo". No caminho normal a academia já gerou a cobrança (Parte 10) e o administrador **só a marca como paga por fora**. Os passos abaixo valem quando a academia pagou por fora **sem ter gerado a cobrança**: o administrador a gera em nome dela e marca:
1. O administrador FPP escolhe academia, módulo e plano (ou pacote de SMS), data de início e escreve o motivo.
2. O sistema **calcula e cria a cobrança** (catálogo, plano e o limite de estudantes informados pelo administrador, onde o módulo cobra por estudante), sem emitir no provedor.
3. Envia um código ao **e-mail do próprio administrador**: válido por 10 min, uso único, até 5 tentativas, vale só para essa operação (valores sugeridos).
4. Com o código válido, a cobrança é marcada como paga manualmente: o módulo ativa com origem `manual` e a auditoria é gravada.
- Módulo concedido **sem cobrança** (cortesia) fica fora do escopo (a confirmar).

**Regras de segurança**
- Só cobrança em aberto (pendente, expirada ou que falhou); cobrança já paga ou anulada é recusada.
- Se houver cobrança **pendente no provedor**, ela é cancelada quando o provedor permitir. Se o provedor confirmar depois, vale a regra de duplicidade da Parte 6 (b): "pago em duplicidade", com aviso, **sem abater outra dívida**.
- Repetir a marcação não duplica efeitos (regra 8).
- **Não há "desfazer"** (regra 7: nada é apagado). Correção de marcação errada é ajuste de administração e fica fora deste plano; devolução automática também.
- Auditoria: quem, quando, motivo, IP. Para as cobranças do estudante, a marcação é um recurso do módulo Finanças (`financas`); a do Spuri é de administrador e não depende de módulo.

**Quem pode o quê**

| Ação | Academia | Secretário | Professor | Estudante | Encarregado | Admin |
|---|---|---|---|---|---|---|
| Marcar cobrança de estudante como paga manualmente | ✔ (suas) | ✔ (suas) | ✘ | ✘ | ✘ | ✘ |
| Marcar cobrança do Spuri (academia) como paga manualmente | ✘ | ✘ | ✘ | ✘ | ✘ | ✔ (só FPP, com código) |

**Entregas**
- [x] Generalizar o pagamento externo para toda cobrança de estudante (mensalidade e serviços), com motivo e auditoria (Tarefa 143 · 47)
- [x] Marcação manual das cobranças do Spuri (módulos e excedente de estudantes), só FPP, com código por e-mail (Tarefa 143 · 47). **Pacotes de SMS: ficam para a Parte 23**, que reutiliza a mesma rota e o mesmo gancho
- [x] Atribuição manual de módulo (cria a cobrança já paga e ativa o módulo; só módulos, sem pacote de SMS) (Tarefa 143 · 47)
- [x] Mesmo gancho `aplicarEfeitosPagamento` com origem `manual`; testes de que os efeitos são idênticos aos do provedor (ativação do módulo e soma do excedente, uma só vez) (Tarefa 143). **Créditos de SMS (Parte 23) e recibo (Parte 12): entram com essas partes**
- [x] Regras de duplicidade e idempotência (Tarefa 143)
- [x] Front-end: botão "Marcar como paga" (academia e secretário; cobranças, pendências de mensalidade e mensalidades de serviço extra) e tela do FPP em `/configuracoes/pagamentos-manuais` (Tarefa 47)
- [x] Documentação da API atualizada (7.0.0, seções 19 e 29.11)

**Como ficou (Tarefa 143)**
- **Estudante → academia:** `motivo` obrigatório (até 300 caracteres); `forma_pagamento`, `referencia_externa`, `data_pagamento` (não futura, fuso de Luanda) e `valor` (conferência: tem de ser o cobrado) opcionais. Rota nova para o lançamento de serviço extra sem cobrança. O ator real (secretário) fica no payload da cobrança.
- **Academia → Spuri:** `GET /admin/modulos/pagamentos-manuais/pedidos`, `POST .../solicitacoes` (valida e envia o código, finalidade `pagamento_manual`) e `POST .../solicitacoes/:id/confirmar`. Tabela CRUD `modulos_pagamentos_manuais` (migration 152). A cobrança da **atribuição manual** só nasce na confirmação, já paga e sem provedor, para nunca sobrar uma cobrança pendente sem dono.
- **Duplicidade:** se o provedor sabe fechar a cobrança (PayPay), ela é fechada antes de marcar; se não sabe (AppyPay), fica `referencia_pode_ser_paga` e um pagamento posterior marca `pago_em_duplicidade` (aviso, nada é abatido).
- **Interpretações adotadas:** `data_inicio` da atribuição só vale sem período pago em curso, nunca futura e até 30 dias atrás; cobrança **expirada ou falhada** do Spuri pode ser marcada, **cancelada** nunca; mudou o contrato (motivo obrigatório, `observacao` removida), por isso **API 7.0.0 (MAJOR)**.

---

# Fase 5 — Facturação

### Parte 12 — Facturação com Ulemo ✅

> **Revisão de 2027-01-02 (substitui a de 2026-12-15).** O que está descrito abaixo é **o implementado**; onde diferir, vale o seguinte, ainda **por fazer**:
> - só **FR** e **NC**; saem a **FT**, o **RC** e o botão "Emitir factura" (**Plano 2, Parte 19**);
> - o Spuri é **Distribuidor IBA**: a instituição **deixa de informar** a chave de distribuidor, e o sistema cria o comerciante e renova a licença (**Plano 3, Parte 2**);
> - pedidos, limites, cêntimo, NC, isenções, erros e estado fiscal conforme a documentação de 30/12/2026 (**Plano 3, Parte 2**);
> - estudante e encarregado saem como **"Consumidor final"** (`999999999`); a instituição só contrata com **NIF confirmado** (**Plano 2, Parte 20**);
> - IVA por cobrança, preço final com IVA, sem descontos (**Plano 2, Parte 21**);
> - **não emitir documentos reais de ensino** até confirmar o motivo de isenção (**Plano 3, ponto 1**).

**Estado:** Implementada ✅ (Tarefa 147 no back-end; 51 no front-end). Os pacotes de SMS (Parte 23) geram recibo do Spuri quando a cobrança deles levar `academia_pagadora`, como a dos módulos. A **primeira emissão real deve ser acompanhada** e as perguntas da seção "Parte 12 — perguntas para o suporte do Ulemo e para o contabilista" respondidas · **Depende de:** 8, 9, 10, 11

**Posição (2026-11-21):** subiu para logo depois das Partes 8 a 11, de que depende (estava no fim do plano). A Parte 11 entra porque o recibo também vale para pagamento manual.

**Já existe:** só a documentação (`docs/Integrações/Ulemo IBA API - Documentação.md`). A Tarefa 119 definiu: **Ulemo é provedor de faturas e recibos, não de pagamento**. Sem código de facturação. Para a cópia de segurança já existem a camada de armazenamento (`internal/storage`, Mega ou local; ver `docs/Configuracao_Storage_Mega.md`) e as credenciais `MEGA_*` da Parte 3.

**Regras**
- Documentos: **factura, recibo e nota de crédito**, emitidos pelo Ulemo; o sistema guarda número, data, estado e o arquivo (PDF).
- **Quem emite:** o Spuri (para academias, nos pagamentos de módulo e de pacote de SMS) e cada academia (para estudantes/encarregados). Cada um com **suas credenciais Ulemo**, por contexto, no cofre existente (mesmo padrão das credenciais de pagamento).
- Configuração na página **`/facturacao`**, que também lista os documentos emitidos.
- **Recibo:** emitido **automaticamente** quando o pagamento está **comprovadamente concluído** (confirmado pelo provedor, regras da Parte 8, ou marcado como pago manualmente, Parte 11). Um por pagamento, nunca em dobro. Se o Ulemo estiver indisponível, o pagamento continua pago e o recibo fica "pendente de emissão" com nova tentativa automática; **o pagamento nunca falha por causa do recibo.**
- **Visualizar e baixar** o recibo na tela de visualização de cada pagamento (estudante, encarregado, academia, secretário).
- **Envio do recibo por e-mail:** depois de emitido, o recibo é **enviado ao e-mail verificado** do pagador. O destinatário vem da regra única de contato (Parte 5): estudante do nível escolar → e-mail verificado do **encarregado**; academia pagando o Spuri → e-mail verificado da academia. Sem e-mail verificado, **não envia** (fica registrado; nunca cai num e-mail não verificado). Um envio por recibo (chave de idempotência: recibo + destinatário). Falha no e-mail não afeta o recibo; há nova tentativa. É o e-mail do **evento 30** do Anexo A: fica na Facturação e não se duplica na Parte 25. Usa o envio de e-mail existente (`brevo_mailer`) até o núcleo de notificações (Parte 21) existir.
- **Cópia de segurança no Mega:** o Ulemo já permite baixar os documentos emitidos; por segurança, **em segundo plano**, cada documento emitido (PDF) também é guardado no **Mega**, pela camada `internal/storage` e com as credenciais `MEGA_*` da Parte 3. Caminho montado só por identificadores internos: `/Facturacao/{identificador do emissor}/{ano}/{tipo do documento}/{identificador do documento}.pdf` (sugestão). Tarefa em segundo plano com nova tentativa, **uma cópia por documento** (idempotente), com hash e estado (pendente, guardado, falhou). **Nunca atrasa nem derruba a emissão.** Sem credenciais do Mega, a cópia fica "pendente" e os administradores são alertados (sugestão). Acesso só pela API autenticada, sem link público.
- **Factura:** emitida pelo emissor a partir de uma cobrança, por ação dele (sugestão).
- **Nota de crédito:** só sobre documento emitido, referencia o original, exige motivo, e a soma das notas nunca passa do valor original.
- Documento emitido **nunca é editado nem apagado**; correção = nota de crédito + novo documento. Os documentos ficam numa tabela imutável depois da emissão (CRUD, Parte 2B, regra 17); o pagamento que os origina segue em event sourcing.
- Cliente sem NIF → "consumidor final" (sugestão). Estudante do nível escolar: documento **em nome do encarregado**, com o estudante na descrição (a confirmar).
- Com o módulo Facturação inativo a academia não emite (consultar e baixar o que já foi emitido continua); pagamentos seguem registrados e **não** se emitem recibos retroativos ao reativar (a confirmar). A emissão do Spuri não depende de módulo.

**Entregas**
- [x] Credenciais Ulemo por contexto no cofre
- [x] Recibo automático após pagamento confirmado, com reemissão segura
- [x] Factura e nota de crédito
- [x] Página `/facturacao` e visualização/baixa no pagamento
- [x] Recibo também para pagamento marcado como manual (Parte 11)
- [x] Envio do recibo por e-mail ao e-mail verificado, idempotente
- [x] Cópia de segurança dos documentos no Mega, em segundo plano (tarefa com repetição, hash e estado)
- [x] Documentação da API atualizada

**Decisões (2026-11-22):** o Ulemo **não tem ambiente de testes**: a construção usa um **cliente simulado do contrato** documentado, e toda emissão real em produção é fiscal (a primeira deve ser acompanhada). **Regras fiscais** (NIF, séries, IVA ou isenção por tipo de serviço): a tarefa lê a documentação do Ulemo para ver o que ele já resolve (por exemplo, séries e numeração) e devolve a lista do que sobrar para você decidir.

**Implementação e decisões (2026-12-12):**
- **Que documento sai no pagamento:** a **FR (factura/recibo)**, um só documento, no momento em que o pagamento é confirmado. Não depende de nenhum outro documento. O recibo **RC** só existe quando a cobrança já tem uma **factura FT** emitida por ação do emissor (botão "Emitir factura" no detalhe da cobrança em aberto); então o pagamento gera o RC ligado a ela, para não facturar duas vezes. A FR/RC saem do mesmo gancho de efeitos de pagamento da Parte 8 (webhook, consulta, reconciliação) e da Parte 11 (pagamento manual).
- **Um por cobrança:** índice único no banco; pagamento em duplicidade, com valor divergente, sem valor, ou cobrança não paga **não geram** documento. O pagamento nunca falha por causa do documento.
- **Credenciais:** uma linha por emissor (`facturacao_emissores`), cifradas e amarradas ao emissor e ao campo; só valem no **ambiente** em que foram guardadas (chaves de teste nunca emitem em produção). São verificadas no Ulemo antes de guardadas. O Spuri configura as dele em `/admin/facturacao` (FPP); cada academia, em `/facturacao`.
- **Quando faltam credenciais (configurável, pedido de 2026-12-12):** cada emissor escolhe **manual** (padrão: o documento fica `sem_credenciais` e o emissor emite quando quiser) ou **automático** (emite sozinho ao guardar as credenciais). Exemplo: hoje a mãe paga e a escola ainda não configurou o Ulemo; no manual o recibo espera pelo botão «Emitir», no automático sai sozinho quando a escola guardar as chaves (com a data de então).
- **Falha na emissão:** recusa do conteúdo → `falhou` (não repete sozinho); chaves ou licença erradas → espera 1 hora ou mais; falha **depois** de enviar (500, corte, tempo esgotado) → `incerto`: o sistema **nunca reenvia às cegas**, consulta a listagem do Ulemo e só adota o documento se houver exatamente um igual (tipo, valor, NIF e dia).
- **Imutável:** trigger no banco; corrigir = nota de crédito (só sobre FT ou FR emitida; soma ≤ original, mesmo em paralelo). A nota de crédito, as credenciais e as regras fiscais são **reservadas à conta da academia** (o secretário consulta com `financeiro.ver` e emite factura e reemite com `financeiro.gerir`).
- **Módulo:** a academia sem o módulo Facturação não gera recibo e **não há retroativo** ao reativar; o Spuri emite sem depender de módulo (o código fica no pacote `internal/facturacao`).
- **Cliente:** sem NIF de estudante ou de encarregado no sistema, o cliente é **consumidor final** (NIF `999999999`) com o nome do pagador (o encarregado, no nível escolar) e o estudante na descrição do artigo. Nos módulos do Spuri, o cliente é a academia com o NIF dela.
- **Regras fiscais iniciais (a confirmar):** academia isenta (`ISE`, motivo `M11`, grupo `SE`); Spuri com imposto normal (`NOR` 14 %, grupo `SG`). Cada emissor pode mudá-las em `/facturacao` > Configuração.
- **Entrega do PDF:** e-mail ao endereço **verificado** (um por documento), cópia única no Mega (`/Facturacao/{spuri|código da academia}/{ano}/{tipo}/{id}.pdf`, com hash) e download só pela API autenticada. Falha de e-mail ou de cópia repete com recuo e nunca afeta o documento. Sem fila por polling (NeonDB): tarefas em memória que dormem até a próxima data.
- **Não coberto (ficou por fazer):** alertar os administradores por notificação quando a cópia no Mega falha (hoje: `[ALERTA]` no log e filtro `backup_estado=falhou` do FPP); reconstruir recibos de pagamentos feitos antes desta entrega ou com o processo caído no instante da confirmação; seguir o estado fiscal na AGT depois de `SUBMETIDO`.

---

# Fase 6 — Gestão acadêmica (movida para o Plano de Atualizações 2)

A Fase 6 inteira (as antigas Partes 13 a 20) foi transferida em 2026-12-05 para o `Plano de Atualizações 2.md`, onde passa a ser as **Partes 2 a 9**. A numeração das Partes 21 a 28 **não mudou**: a falta das Partes 13 a 20 neste plano é proposital, para que tarefas, commits e documentos já escritos continuem a citar o número certo.

| Antiga (Plano 1) | Nova (Plano 2) | O que é |
|---|---|---|
| 13 | Parte 2 | Notas e faltas só por professores + recálculo da avaliação final |
| 14 | Parte 3 | Avaliação final do ensino superior fixa no código |
| 15 | Parte 4 | Horários das turmas |
| 16 | Parte 5 | Grupos do 4º ano de cursos técnicos |
| 17 | Parte 6 | Material de apoio |
| 18 | Parte 7 | Refazer matrícula |
| 19 | Parte 8 | Sumários sequenciais |
| 20 | Parte 9 | Documento de identificação alternativo: passaporte |

Onde este plano dependia de uma dessas partes, a dependência aponta para a Parte do Plano 2 (por exemplo, a Parte 24 depende da **Parte 2 do Plano 2**, a antiga 13).

---

# Fase 7 — Comunicação e notificações

**Já existe no módulo de comunicação (Tarefa 93):** envio de **um SMS por vez** para um número (`POST /comunicacao/mensagens`) por **admin ou academia**, com provedores **GoSMS e Ziett** e fallback entre eles; remetentes (admin); provedor padrão (admin); listagem. **Não existem:** canal e-mail no histórico, créditos/saldo, envio em lote ou por usuário/filtro, citação, agendamento, regras automáticas, configuração por evento. O e-mail do sistema já funciona por Brevo (`services/brevo_mailer.go`).

**Política de canais** (do arquivo de notificações)

| Canal | Quem paga | Para quê |
|---|---|---|
| E-mail (Brevo) | Spuri | Canal padrão de tudo. O plano Free cobre 300 e-mails/dia; por isso notas e faltas vão em **resumo**, nunca uma mensagem por lançamento |
| SMS Spuri (sistêmico) | Spuri | Só segurança da conta e comunicação da Spuri com a academia. **Lista fechada** (Parte 22) |
| SMS Academia (configurável) | A academia, com créditos | Todo o resto. A academia liga ou desliga cada evento |

O catálogo completo de eventos está no **Anexo A**.

### Parte 21 — Núcleo de notificações (e-mail e SMS) ✅

**Estado:** Implementado ✅ · **Depende de:** 3, 5

**Regras**
- **Disparo pós-commit com chave de idempotência** (evento + canal + destinatário). **Não** usar Projection: um `rebuild` reenviaria tudo.
- **Disparar no handler, não só pelo ledger:** algumas decisões não geram evento (ex.: reprovação de solicitação de status acadêmico faz `UPDATE` direto na projeção).
- **Migration de comunicação:** a tabela só aceita `enviado_por_tipo` `admin`/`academia`, `status` `enviada`/`falhou` e `destinatario` de 20 caracteres. Faltam o tipo `sistema`, o **canal**, o destinatário de e-mail, o **custo** e estados de fila.
- **Contato:** sempre pela regra única da Parte 5 (escolar → encarregado).
- **SMS Spuri = lista fechada** em código (Parte 22); todo o resto é **SMS Academia**.
- **SMS Academia, configurado por academia:** liga/desliga **cada evento** (**nasce desligado**; os marcados ✱ no anexo são só recomendação); destinatário (estudante ou encarregado; no escolar o telefone do encarregado é obrigatório e o do estudante é opcional); modo **imediato ou resumo** (notas e faltas); **teto diário** e **limite por destinatário**; mensagens de até **160 caracteres**.
- **Módulo:** a configuração de notificações da academia e o **SMS Academia** só funcionam com o módulo **Comunicação** ativo (ativo = com cota de SMS, Parte 23). As notificações do sistema (segurança, credenciais) e os e-mails automáticos pagos pelo Spuri **não** dependem de módulo (interpretação adotada).
- **Sem cota de SMS** (ou sem saldo no provedor), o SMS não sai; usa-se o e-mail quando o evento já o permite, e a academia é avisada por e-mail da cota (evento 14, Parte 23).
- **Resumos** (diário/semanal) exigem um **executor de tarefas agendadas** que nunca roda a mesma tarefa duas vezes (mesmo com mais de uma instância ou reinício). Esse executor é reaproveitado na Parte 27.
- **Limitadores de requisição:** os "no-op" antigos já foram removidos (Tarefa 123), mas **login e e-mail seguem sem limite** (risco D1 declarado). **Antes de ligar qualquer SMS por rota pública** (recuperação de senha, verificação de telefone, reenvio de 2FA), implementar limitadores reais por rota e por destinatário.
- **Histórico** de toda notificação: quem/o quê, canal, destinatário, estado, custo. A academia vê só as suas. Histórico, agendamentos e regras automáticas ficam em tabelas (CRUD, Parte 2B, regra 17).
- **Persistência da comunicação (2B):** esta Parte converte `RemetenteComunicacao` e `MensagemComunicacao` para CRUD (regra 17) junto da migration de comunicação, porque ela já reescreve a tabela e os handlers. A tarefa atualiza `politica_eventsourcing.go` (a entrega desses tipos passa a ser a Parte 21) e tira os dois agregados e seus eventos da whitelist.

**Entregas**
- [x] Envio de SMS com GoSMS/Ziett e fallback; histórico básico (Tarefa 93). **Desde 2026-12-28 só a GoSMS** (a Ziett não tem rota de saldo; Parte 23)
- [x] ✅ Migration de comunicação (tipo `sistema`, canal, e-mail, custo, estados); remetente e mensagens passam a CRUD (2B) (Tarefa 160)
- [x] ✅ Disparo pós-commit com chave de idempotência e fila (Tarefa 160)
- [x] ✅ Lista fechada de SMS do Spuri em código (Tarefa 160)
- [x] ✅ Configuração por academia (liga/desliga por evento, destinatário, modo, tetos, 160 caracteres, alternativa por e-mail) (Tarefa 160). A cota que libera o SMS é da Parte 23; sem ela não sai SMS Academia
- [x] ✅ Executor de tarefas agendadas e resumos (Tarefa 160)
- [x] ✅ Limitadores reais nas rotas públicas que disparam e-mail/SMS (Tarefa 160)
- [x] ✅ Front-end: tela de configuração de notificações da academia (Tarefa 65 do front-end). Só aparece com o módulo Comunicação ativo (Parte 23)
- [x] ✅ Documentação da API atualizada (11.1.0)

---

### Parte 22 — Notificações de segurança e conta

**Estado:** Implementada ✅ (Tarefa 161 no back-end; 66 no front-end). O login suspeito foi **descartado** (2026-12-28) e não conta como pendência · **Depende de:** 21, 2B (2B-2 e 2B-4, já feitas)

Eventos **1 a 14** do Anexo A. Rodam por e-mail; o SMS é pago pelo Spuri **só** nesta lista fechada e **exige saldo no provedor** (Parte 23):

| Evento | Quando o SMS sai |
|---|---|
| 1 Código de recuperação de senha | Só com telefone verificado |
| 2 Código de 2FA por SMS | Só se for implementado e o usuário escolher SMS |
| 4 Desativação do 2FA | Sempre |
| 5 Código de verificação de telefone | Uma vez por número |
| 6 Senha alterada | Só sem e-mail verificado |
| 7 e 8 Troca de e-mail ou de telefone | Para o contato **antigo** |
| 12 e 13 Academia ativada ou desativada | Sempre (comunicação da Spuri com a sua cliente) |

**Já existe:** eventos `SenhaAlterada`, `AcademiaSenhaAlterada`, `AdminSenhaAlterada`, `DoisFatoresAtivados`, `DoisFatoresDesativados`; e-mail de verificação, boas-vindas de admin, 2FA por e-mail; **recuperação de senha por link** (Tarefa 123). Desde a 2B-2 (Tarefa 144) esses eventos não são mais gravados (a auditoria é `auditoria_crud`, entidade `CredenciaisConta`); com a 2B-4: o disparo sai do handler (regra de disparo da Parte 21) e a `auditoria_crud` é o registro.

**Gatilhos novos (†) a criar**
- **Verificação de telefone** (evento 5): o campo `telefone_verificado` existe, mas nada o marca como verdadeiro. Sem isso qualquer SMS vai a número não confirmado.
- ~~**Login suspeito** (evento 9)~~: **descartado** em 2026-12-28.
- **Recuperação de senha por SMS** (evento 1): o link/código já existe por e-mail; falta o canal SMS com telefone verificado. **Nunca enviar a senha por SMS.**
- **Troca de e-mail/telefone** (eventos 7 e 8): o sistema envia um **código de confirmação ao contato antigo** e a troca só vale depois de o código ser informado (padrão de grandes empresas; código de uso único, validade curta e número limitado de tentativas, valores sugeridos como os da Parte 11). Depois da troca, o contato antigo também é avisado.
- O evento 14 (cota de SMS baixa ou esgotada) fica na Parte 23.

**Entregas**
- [x] ✅ Notificações dos eventos 3, 4, 6, 10, 11, 12, 13 (e-mail e SMS conforme a tabela) (Tarefa 161; o 10 já existia)
- [x] ✅ Verificação de telefone (código de 6 dígitos) e marcação de `telefone_verificado` (Tarefa 161; telas na 66 do front-end)
- [x] ✅ Recuperação de senha com canal SMS (telefone verificado) (Tarefa 161 / 66)
- [x] ✅ Avisos de troca de e-mail e de telefone ao contato antigo, com código de confirmação quando ele está verificado (Tarefa 161 / 66)
- ~~Login suspeito~~ — **descartado** (2026-12-28): não será implementado
- SMS do código de 2FA: opcional e não criado; não é pendência desta Parte
- [x] ✅ Testes e Documentação da API (12.0.0)

---

### Parte 23 — Pacotes de SMS: cota de envio da academia e do Spuri

**Estado:** Implementada ✅ (Tarefa 164 no back-end; 69 no front-end) · **Depende de:** 8, 9, 10, 11, 21

**Complementa as Partes 26 (SMS manual) e 27 (SMS agendado e automático).** Os pacotes dizem apenas **quantas mensagens se podem enviar**. Substitui a antiga Parte 19 ("Créditos de SMS da academia").

**Regras**
- **Pacotes** no catálogo do código (Parte 9): SMS Básico (1.000), SMS Start (10.000), SMS Pro (30.000), SMS Pro Max (50.000) e SMS Ultra (500.000). Preço = quantidade × preço por SMS.
- **Só as academias compram pacotes.** Pagam pelo provedor (Parte 10) ou por pagamento manual (Parte 11).
- **A unidade é o SMS** (decidido em 2026-12-28): 1 por mensagem e por destinatário, seja qual for o tamanho. Não há cálculo de segmentos; `parts` e `total_pdus` do provedor não descontam.
- **Todo SMS pago pelo Spuri exige saldo** (decidido em 2026-12-28): os sistemáticos (segurança, verificação, recuperação, 2FA, credenciais, avisos) e os escritos por administradores. Sem saldo, não sai; não há envio "sem bloqueio" nem excedente (os movimentos antigos continuam legíveis). Usa-se o e-mail quando o evento já o permite; **credenciais não entregues ficam pendentes para reenvio**; a tela diz que o SMS não foi enviado, sem detalhes internos; nas rotas públicas a resposta não revela se a conta existe. Dois envios simultâneos não gastam o mesmo saldo. A rota de teste da Ziett fica desativada enquanto a Ziett não tiver rota de saldo.
- **O saldo vem do provedor** (GoSMS: `GET /v1/credits` e `GET /v1/recharges`). A conta é uma só: **disponível do Spuri = `available_sms` − soma do que as academias ainda não usaram**. A academia continua com o que comprou menos o que enviou, e o envio dela também exige saldo no provedor. Se a consulta falhar, vale a última leitura menos os envios feitos depois; sem leitura, não se envia. Se a conta vier com `postpaid: true`, o envio para e o FPP é avisado, até haver decisão. O registo manual de pacotes do Spuri foi retirado.
- **GoSMS é o provedor padrão.** A Ziett não tem rota de saldo na documentação oficial: não é alternativa automática nem pode ser escolhida.
- **Cota esgotada:** a academia não envia e o módulo Comunicação fica desativado (a consulta continua). Pagar um pacote reativa.
- **Comprar exige Gestão Acadêmica paga** (Parte 39 do Plano 2).
- **Evento 14:** só e-mail. Academia: ao chegar a 10% do total creditado desde a última vez que zerou, e ao zerar. FPP: quando o disponível do Spuri chega a 10% do que havia depois do último carregamento, quando zera, e quando as academias têm mais SMS por usar do que o saldo no provedor.
- **Dinheiro:** os preços são os do **Intelize**. A academia paga ao Spuri; o Spuri carrega a conta no provedor fora do sistema.

**Entregas**
- [x] ✅ Cota por academia, com decremento atômico (Tarefa 164)
- [x] ✅ Compra de pacote (provedor, pagamento manual e atribuição manual) somando à cota uma só vez (Tarefa 164)
- [x] ✅ Módulo Comunicação desativa ao zerar e reativa com novo pacote (Tarefa 164)
- [x] ✅ Evento 14 por e-mail (Tarefa 164)
- [x] ✅ Front-end: ver a cota, comprar pacote e extrato (Tarefa 69 do front-end)
- [x] ✅ Correções de 2026-12-28: saldo obrigatório para todo SMS, saldo lido no provedor, unidade por SMS, GoSMS padrão, credenciais não entregues pendentes, tela do FPP e avisos; testes com provedor simulado (migration 171)
- [x] ✅ Documentação da API (16.0.0)

---

### Parte 24 — Notificações acadêmicas

**Estado:** Implementada ✅ (Tarefa 164) · **Depende de:** 4, Parte 2 do Plano 2, 21

Eventos **21 a 29** do Anexo A. Destinatário de estudante do nível escolar é **o encarregado**.

**Regras** (as de notas e faltas mudaram em 2026-12-28)
- **Notas e faltas vão no mesmo resumo, semanal** (sexta, 18h de Luanda), **só quando houve lançamentos na semana**. Correções e remoções entram no mesmo resumo.
- **Notas e faltas só por e-mail, nunca por SMS** (inclui o limite de faltas, evento 24).
- **Limite de faltas (24):** e-mail ao atingir e ao ultrapassar, um de cada por disciplina, período e ano.
- Avaliação final (25) e decisões de situação (27): e-mail na hora e SMS Academia opcional.
- Eventos 26, 28 e 29 (ano letivo finalizado, solicitações e decisões): só e-mail.
- O aviso é gravado na mesma transação do facto (vale para rotas, lotes e recálculo).

**Entregas**
- [x] ✅ Resumo semanal único de notas e faltas por e-mail (Tarefa 164)
- [x] ✅ Avisos por evento (24 a 29) por e-mail (Tarefa 164)
- [x] ✅ SMS Academia configurável para 25 e 27; retirado de 21 a 24 (Tarefa 164)
- [x] ✅ Limite de faltas ao lançar a falta (Tarefa 164)
- [x] ✅ Testes e Documentação da API (15.0.0)

---

### Parte 25 — Notificações financeiras e de serviços

**Estado:** Parcial (Tarefa 164; falta fechar o e-mail do evento 30 com a Parte 19 do Plano 2) · **Depende de:** 7, 8, 21, 23

Eventos **30 a 40** do Anexo A.

**Regras**
- O aviso é gravado na mesma transação do facto financeiro e não se repete.
- **E-mail do evento 30** (revisto em 2027-01-02): é o da **FR** que a Facturação já envia (Parte 12). Deixa de haver factura e recibo separados; fecha-se com a Parte 19 do Plano 2. Aqui fica só o SMS Academia opcional.
- Referência REF (33): só e-mail e só REF.
- Cobrança substituída por troca de provedor ou que falhou na própria emissão não avisa.
- Evento 36 (pagamento depois do cancelamento): academia e administradores.
- **Evento 34: retirado do plano.**
- Serviços (38 a 40): pedido criado vai em resumo diário para a academia.

**Entregas**
- [x] ✅ Notificações 31 a 33 e 35 a 37; SMS Academia do 30 (Tarefa 164)
- [x] ✅ Notificações de serviços (38 a 40) (Tarefa 164)
- [x] ✅ SMS Academia configurável para 30 a 32 e 39 (Tarefa 164)
- [ ] E-mail do evento 30 com a FR, sem factura nem recibo separados (Parte 19 do Plano 2)
- [x] ✅ Testes e Documentação da API (15.0.0)

---

### Parte 26 — SMS manual da academia (individual, coletivo e citação) ✅

**Estado:** Implementado ✅ em 2026-12-29 (Tarefa 167 no back-end, 72 no front-end) · **Depende de:** 9, 17, 19

**Regras**
- **Quem envia:** academia e secretário (professor não, a confirmar). Exige o módulo Comunicação ativo (com cota de SMS, Parte 23); cada SMS enviado consome a cota.
- **Destinatários:** só usuários **vinculados à academia** (encarregados, estudantes, professores, secretários).
- **Individual:** um usuário. **Coletivo:** vários, por **filtros combináveis**: tipo de usuário, nível, curso, ano, turma, disciplina, situação financeira (em dia/em atraso), serviço, gênero, situação (ativo/inativo), grupo do 4º ano (sugestão). Novos filtros devem ser fáceis de acrescentar.
- **Contato:** regra única da Parte 5. Estudante do nível escolar → SMS vai ao **encarregado**.
- **Sem duplicar:** o mesmo telefone recebendo o mesmo texto final é enviado uma vez; textos finais diferentes são separados. Usuário sem telefone válido é pulado e listado no relatório.
- **Citação de usuário:** o remetente insere no texto uma citação ("Bom dia [usuario.nome]...") e o back-end troca pelo **primeiro nome**, sempre. Duas formas: o **próprio destinatário** (padrão no coletivo) ou **um usuário específico** escolhido na tela. O citado precisa ser vinculado à mesma academia. A troca ocorre **no envio**; se não der para resolver, aquele SMS **não sai** e fica como falha com motivo (nunca sai "[usuario.nome]" cru). O limite de tamanho conta **depois** da troca.
- **Controle:** **prévia** (destinatários, SMS, texto resolvido) e confirmação explícita; limite diário; fila; histórico completo.

**Adotado em 2026-12-29** (onde o texto dizia "sugestão" ou "a confirmar", e onde não dizia)
- Professor não envia; academia e secretário com a permissão de enviar comunicação.
- O grupo do 4º ano é filtrado pelo mesmo seletor de "turma ou grupo".
- "Em atraso" = tem mensalidade por pagar de um mês anterior ao atual.
- 160 caracteres, contados depois de trocar o nome; acima disso aquele SMS não sai e é listado.
- O limite diário é o teto da configuração de notificações da academia, partilhado com os automáticos.
- Um filtro que não se aplica a um tipo exclui esse tipo (por exemplo, "curso" não devolve secretários).
- Sem cota ou acima do limite diário, o envio inteiro é recusado (nada sai pela metade).

**Entregas**
- [x] Envio de um SMS por número (Tarefa 93)
- [x] Envio individual por usuário e coletivo por filtros
- [x] Regra de contato aplicada e deduplicação
- [x] Citação de usuário
- [x] Prévia, créditos, módulo e limites
- [x] Front-end: envio, filtros, editor com citação, prévia e histórico
- [x] Documentação da API atualizada (16.0.0)

---

### Parte 27 — SMS agendado e automático (academia e Spuri)

**Estado:** Parcial (Tarefa 170 no back-end e 75 no front-end; faltam só os gatilhos por evento do sistema, que ficaram para depois e ainda não foram definidos) · **Depende de:** 22 e 26 (feitas)

Usa o executor de tarefas agendadas da Parte 21. **Nunca envia duas vezes.**

**Agendado**
- Data e hora no fuso de Luanda, sempre no futuro. A academia **edita ou cancela até a hora do envio**.
- Estados: agendado → enviando → enviado | cancelado | falhou | expirado.
- Filtros e citações resolvidos **no envio**; a prévia do agendamento é indicativa.
- No envio confere o módulo Comunicação (ativo = com cota de SMS) e os limites; se inativo ou sem cota de SMS, não envia e marca "não enviado" (mensagem genérica).
- Se o sistema ficou fora e o envio passou de uma tolerância (sugestão: 1 hora), **não envia**, marca "expirado" e avisa o autor.

**Automático da academia**
- A academia define **mensagens automáticas** enviadas aos **encarregados** (estudantes do nível escolar) ou ao **próprio estudante** (ensino superior), sempre pela regra única de contato. Não vai a professores nem secretários.
- Uma regra tem: **gatilho**, **público** (mesmos filtros da Parte 26), **texto** (com citação) e ativa/inativa; a academia pode pausar e apagar.
- Gatilhos: por **data/recorrência** (diária, semanal, mensal, data fixa, ex.: aniversário) e por **evento do sistema**. Primeira entrega só com data/recorrência; os eventos do sistema vêm depois.
- Nunca envia duas vezes pelo mesmo gatilho para o mesmo destinatário (registro de execuções).
- Com o módulo Comunicação inativo (sem cota de SMS), as regras param; ao reativar, retomam **sem reenviar** o que foi perdido (sugestão).

**Automático do Spuri (administrador FPP)**
- O FPP define mensagens automáticas **para as academias** (destino: o contato da academia, telefone cadastrado, de preferência verificado) **e para qualquer estudante que o administrador FPP definir** (destino pela regra única de contato, Parte 5). Só o `fpp` define (confirmado por você).
- Público por filtros (estado ativa/desativada, nível; módulo ativo/inativo, sugestão) ou por estudantes escolhidos pelo administrador. Mesmas regras de agendamento e de idempotência.
- É **pago pelo Spuri**: não consome créditos de academia nem depende de módulo. Tem teto diário próprio (Parte 3). Só `fpp` cria e edita; fica na auditoria.

**Como ficou (2027-01-02)**
- Agendado: `/academia/comunicacao/sms/agendamentos`; regras: `…/regras` (instituição) e `/admin/comunicacao/sms/regras` (`fpp`). Contrato na `Documentação da API.md` §29.14; migration 173.
- «Data fixa» repete todos os anos; «aniversário» é o do estudante; um envio único é o agendamento (no Spuri, o gatilho `uma_vez`).
- «Não enviado» é o estado `falhou` com motivo `nao_enviado` no agendamento, e `nao_enviado` na execução de uma regra.
- Regras automáticas da instituição só pela **conta** dela; o secretário com permissão agenda.
- Não feito: o filtro de público do Spuri por módulo ativo ou inativo (era sugestão).

**Entregas**
- [x] Agendamento: criar, editar, cancelar, estados e tolerância
- [x] Regras automáticas da academia (recorrência) e registro de execuções
- [x] Regras automáticas do Spuri para academias (FPP)
- [ ] Gatilhos por evento do sistema
- [x] Front-end: agendamento e gestão de regras (academia e FPP)
- [x] Documentação da API atualizada

---

# Fase 8 — Credenciais complementares

### Parte 28 — Reset de credenciais de encarregado, professor e secretário ✅

**Estado:** Implementado ✅ (Tarefa 152 no back-end e 55 no front-end; a tela do encarregado, da Parte 15 do Plano 2, conferida em 2026-12-29) · **Depende de:** 4, 5, 2B (2B-2 e 2B-4, já feitas) — liberada

Vem depois da Parte 5 (implementada), que trata só do reset do **estudante**. Esta parte estende o mesmo mecanismo aos outros três perfis.

**Já existe:** o reset/reenvio do estudante (`POST /estudantes/:codigo/credenciais/reenviar`, Tarefa 123) e, com a Parte 4, as contas de encarregado, professor e secretário, criadas com credenciais temporárias. Não há reset para esses perfis: a Tarefa 131 os deixou fora do escopo (se o SMS falhar, a academia elimina a conta e a recria; ponto 64). **Isto é um defeito de processo, não uma regra:** ver a correção urgente abaixo. O reenvio do estudante (`internal/handlers/autenticacao/credenciais_reenvio_handlers.go`) e a regra única de contato (`services.ResolverContato`) são o ponto de partida.

**Correção urgente (2026-11-28): a conta nunca é eliminada porque um SMS falhou**
- **Regra:** **em hipótese alguma** a conta de uma pessoa (estudante, encarregado, professor ou secretário) é deletada, desativada ou recriada porque o **envio de credenciais por SMS falhou**. A falha de envio é um **estado da conta** ("credenciais não entregues"), nunca um motivo para desfazer o cadastro. O que se resolve com **reenvio**, não com eliminar e recriar.
- **O que existe hoje** (verificado em `main` @ `452b3e3`): nenhum código desfaz a conta quando o SMS falha; o cadastro termina e a resposta traz o resultado do envio (`ResultadoCredenciais`). O estudante já tem o reenvio (`POST /estudantes/:codigo/credenciais/reenviar`, que gera **nova senha temporária**). O **defeito** está nos outros três perfis: sem reenvio, a única saída da academia para um SMS que não chegou é **eliminar a conta e recriá-la**, o que quebra a identidade (código da pessoa, vínculos, histórico, regra 7) e, no encarregado, afeta todos os educandos dele.
- **Método de reenvio para todos os perfis:** um método único, o mesmo do estudante, que **gera nova senha temporária** a cada reenvio (a anterior deixa de valer), invalida as sessões, exige a troca no primeiro acesso e respeita o intervalo mínimo e a auditoria abaixo. A conta e o código da pessoa **não mudam**.
- **Guarda e teste:** os caminhos de cadastro e de reenvio têm **teste que prova que falha de SMS (provedor recusa, telefone inválido, saldo zero) não apaga nem desativa conta nenhuma** e deixa o reenvio disponível; e a eliminação de conta de pessoa por quem a cadastrou (Tarefa 98) continua só para o que a regra dela já permite (conta sem uso), nunca como atalho para "reenviar".
- **Urgência e ordem:** o reenvio para encarregado, professor e secretário **não espera** a 2B-2 e a 2B-4 (a conta já existe e o mecanismo do estudante já está pronto): vira **tarefa própria, a ser feita antes das demais entregas da Parte 28**; a parte desta Parte que depende da 2B (persistência final) segue depois. Rota nova e compatível: **MINOR**.

**Regras** (as mesmas do reset do estudante)
- Gera **nova senha temporária**, invalida as sessões, exige troca no primeiro acesso, tem **intervalo mínimo de 10 minutos** e é auditado. Nunca envia a senha por e-mail, **exceto** para secretário e professor de academia em demonstração (Parte 9).
- A senha vai por **SMS ao telefone da própria pessoa** (encarregado, professor ou secretário); para secretário e professor de academia em demonstração, vai por **e-mail**. Se o envio falhar, **nunca** cai para outro telefone; quem resetou vê o erro e reenvia.
- **Quem reseta:** a **academia** reseta os seus encarregados, professores e secretários; o **secretário** reseta professores e encarregados da academia, mas não outros secretários, já que gerir secretários é reservado à academia (Parte 4); `adm` ou `fpp` resetam só contas **sem nenhuma academia**, como na Parte 5.
- **Encarregado com educandos em mais de uma academia:** o reset invalidaria as sessões dele nas outras. A academia só pode resetar o encarregado se **todos os educandos dele estiverem vinculados a ela** (confirmado por você); senão, ele segue o caminho padrão de recuperação de senha.
- Não depende de módulo: SMS de credenciais é do sistema (Parte 9).

**Entregas**
- [x] **Urgente:** método de reenvio de credenciais (com **nova senha temporária**) para encarregado, professor e secretário, reaproveitando o do estudante; teste e guarda de que falha de SMS nunca elimina, desativa nem recria conta; front-end (botão "reenviar credenciais" e estado "credenciais pendentes") e documentação da API (Tarefa 152 e 55; o botão do **encarregado** fica para a tela dele, Parte 15 do Plano 2)
- [x] Reset/reenvio para encarregado, professor e secretário, reaproveitando o mecanismo do estudante (Tarefa 152)
- [x] Regras de quem pode resetar cada perfil (inclusive o encarregado de várias academias) (Tarefa 152)
- [x] Testes por perfil, por papel de quem reseta e por falha de envio (`ReenvioContas01…13`, Tarefa 152)
- [x] Front-end: botão de reset nas telas desses perfis (professores e secretários, Tarefa 55; encarregado na lista, para credenciais pendentes, e no detalhe, em `/estudantes/encarregados`, Parte 15 do Plano 2)
- [x] Documentação da API atualizada (7.6.0)

**Resultado (Tarefa 152, 2026-12-19) e desvios do texto acima**
- **Rotas:** `POST /secretarios/:id/credenciais/reenviar` (reservada à academia), `POST /professores/:id/credenciais/reenviar` (`professores.gerir`) e `POST /encarregados/:id/credenciais/reenviar` (`estudantes.credenciais`), todas com `RequireAcademiaOuAdmin`. Sem permissão nova: o contrato das permissões não mudou.
- **Secretário por e-mail:** por decisão sua (2026-12-19), para reduzir custo, o secretário (usuário administrativo) recebe por **e-mail** sempre que a conta tem e-mail, **mesmo não verificado**; sem e-mail, por SMS ao telefone dele. Isto **substitui** o "nunca envia por e-mail, exceto na demonstração" para o secretário. O professor segue por SMS (e-mail só na demonstração). *Risco aceito:* um e-mail digitado errado entrega a senha temporária e o código a um desconhecido; o cadastro de secretário continua enviando por SMS (a mudança do canal no **cadastro** não foi feita aqui).
- **Encarregado não é "sem módulo":** o SMS é por conta do Spuri e a demonstração o exclui, então a rota fica na **Gestão Acadêmica** com o recurso `envio_credenciais_estudantes` (como o reenvio do estudante). Secretário e professor seguem sem depender de módulo.
- **Academia do educando pelo ledger:** `projection_encarregado_educandos` não guarda a academia e `projection_estudantes` é assíncrona; a decisão de "todos os educandos são dela" lê o agregado `Estudante` no ledger (síncrono). Educando acabado de cadastrar já conta. Falha ao ler um educando recusa (falha fechada).
- **Resposta genérica:** encarregado com educando em outra academia dá `403` `reenvio_indisponivel` com mensagem que não revela a outra academia.
- **"Credenciais não entregues":** é o indicador `deve_alterar_senha` (o mesmo "credenciais pendentes" do estudante, em `ContaDTO`); o servidor não guarda o resultado do último envio (sem migration).
- **Conta desativada** não recebe reenvio (`409` `conta_inativa`); recusas de canal (telefone inválido, e-mail ausente onde ele é o canal) vêm **antes** de trocar a senha.

---

### Parte 29 ✅ — Documentação de trabalho para o Claude (`CLAUDE.md`) e correção da página de assinatura

**Estado:** Implementado ✅ (Tarefa 145 no back-end, Tarefa 49 no front-end) · **Depende de:** — (a entrega 29-1 deve ser atualizada junto da conversão da 2B-5 e de cada Parte que mude onde as regras são aplicadas; a 2B-4 já está refletida)

Pedido de 2026-12-06. Tira do chat as instruções que hoje só existem nas instruções do projeto Claude e cria uma **fonte fixa e confiável** para conferir se o código continua de acordo com o planejado. Não muda API nem banco.

**Entregas**
- [x] **29-1 — `CLAUDE.md` do back-end: regras e processos de negócio.** Lista, **por módulo e por recurso**, as regras e os processos de negócio vigentes, para validar sempre que nada quebra o sistema. Módulos: autenticação e contas (login, senha temporária, recuperação, 2FA, e-mail verificado, sessões), usuários e permissões, academias, estudantes, gestão acadêmica (cursos, matérias, turmas, inscrições, notas, faltas, avaliação final, ano letivo), financeiro (cobranças, mensalidades, provedores, pagamento manual), módulos e assinaturas, serviços extras, comunicação (e-mail e SMS), administração (FPP, configurações, auditoria). Para cada recurso: a regra em uma frase, **quem pode**, estados e transições, invariantes e **o teste que a prova** (nome do teste). A fonte é o código, os documentos de tarefa, a `Documentação da API.md` e este plano; o que o código faz e o plano não diz **não é inventado**: vai para uma lista \"a confirmar\". Inclui também as regras transversais (regras 1 a 20 deste plano, em resumo e com o ponteiro para o texto completo).
- [x] **29-1 (parte 2) — como criar ou atualizar um plano de atualizações.** Instruções no mesmo `CLAUDE.md`: estrutura do arquivo (cabeçalho com base verificada, \"O que mudou\", \"Como acompanhar\", Visão geral, Ordem de execução, Termos, Regras, Partes, Interpretações, \"O que ainda preciso receber\", \"Fora do escopo\", Registro de andamento); **divisão em seções e em Partes**; como numerar (Partes e entregas `NN-n`); **ordem por prioridade** (segurança e perda de dado primeiro; depois o que destrava outras Partes; depois o que o usuário vê; por último melhoria); como escrever **Estado**, **Depende de**, **Já existe** (sempre conferido no código, com o commit), **Regras**, **Entregas** em `[ ]`/`[x]` com a tarefa, e como atualizar a tabela da Visão geral e o Registro; quando separar em outro plano (como a Gestão acadêmica no Plano 2); o que fazer com uma decisão pendente (**(a confirmar)** com padrão).
- [x] **29-2 — instruções de criação de tarefa nos `CLAUDE.md` do back-end e do front-end.** Passar para os dois arquivos o conteúdo que hoje está nas instruções do projeto Claude (análise antes de implementar; documento de tarefa pelo modelo de \"Tarefas feitas\"; numeração; pendente e feito; commit base e divergência; ordem de deploy; fora de escopo; o que apagar, renomear ou mover; bloco único de comandos git), **em dois modos**: **(A) pelo site do Claude** (sem acesso ao repositório vivo: entrega **pacote zip por repositório** com os arquivos completos, o documento da tarefa e o bloco git que roda depois de copiar o zip) e **(B) pelo Claude Code no CLI** (altera o código **direto**, roda a validação, **não gera zip**; o documento da tarefa e o plano são editados no repositório e o commit é feito pelo próprio Claude Code, com o mesmo texto de commit). Cada arquivo diz como reconhecer o modo em que está rodando e o que muda em cada passo.
- [x] **29-3 — front-end: erro na página de assinatura.** Corrigir `Uncaught TypeError: Cannot read properties of null (reading 'length')`. **Ponto de partida (hipótese, a confirmar na análise):** o back-end é em Go e serializa slice vazio sem inicializar como `null`; em `src/components/paineis` há `.length` sem tratamento de `null` em `MinhaAssinaturaPainel.tsx` (`dados.periodos.length`), `modulosPagamento.tsx` (`metodos.length`) e `ModuloAssinaturaPainel.tsx` (`cotacoes.length`). A tarefa reproduz o erro, acha o campo que chega `null`, corrige **nos dois lados** (o front tolera `null` com valor padrão e o back-end devolve `[]` nessas respostas, o que não muda o contrato) e acrescenta teste (front: componente com resposta `null`; back: o JSON traz `[]`). Se a causa estiver em outro lugar, a tarefa a documenta. **Feito (Tarefa 145 e 49):** a hipótese estava certa para `dados.periodos.length`: `PeriodosDaAcademia` devolvia slice `nil` (JSON `null`) para academia sem períodos de módulo; o back-end passou a devolver `[]` (teste `PeriodosDaAcademiaSemPeriodoSerializaComoListaVazia`, com revert) e o front ganhou `src/lib/api/modulos-normalizar.ts`, aplicado no serviço (um ponto só, cobre também `metodos`, `cotacoes`, `planos` e `pedidos`). O front não tem framework de testes: o normalizador foi verificado por script (10 verificações) e ficou registrado em "A confirmar" do `CLAUDE.md` do front. A API ganhou o PATCH 7.0.2.
- [x] Plano atualizado e, se a 29-3 mexer na API, `Documentação da API.md` e versão (PATCH).

**Interpretações:** pontos 80 a 83 da tabela.


---

# Anexo A — Catálogo de notificações

Fonte: `notificacoes_eventos_spuri.md` (base `4759474`, ancestral do `main` atual). **† = gatilho que ainda não existe.** **Config. ✱** = a academia decide; o ✱ é só recomendação, **não vem ligado**. O arquivo de origem **não tem os itens 15 a 20** (seção 2 ausente).

| # | Evento | Para | E-mail | SMS Spuri | SMS Academia | Parte |
|---|---|---|---|---|---|---|
| 1 | Recuperação de senha † (hoje por link; falta SMS) | Usuário | Sim | Sim (tel. verificado) | — | 22 |
| 2 | Código de 2FA no login | Usuário | Sim (existe) | Opcional | — | 22 |
| 3 | 2FA ativado | Usuário | Sim | — | — | 22 |
| 4 | 2FA desativado | Usuário | Sim | Sim | — | 22 |
| 5 | Verificação de telefone (6 dígitos) † | Usuário | — | Sim | — | 22 |
| 6 | Senha alterada (usuário, academia, admin) | Usuário | Sim | Fallback | — | 22 |
| 7 | E-mail alterado | Endereço antigo e telefone | Sim | Sim | — | 22 |
| 8 | Telefone alterado | Número antigo e e-mail | Sim | Sim (número antigo) | — | 22 |
| 9 | ~~Login suspeito~~ (descartado em 2026-12-28) | — | — | — | — | 22 |
| 10 | Verificação de e-mail e boas-vindas de admin | Usuário | Sim (existem) | — | — | 22 |
| 11 | Admin criado, role alterada, desativado ou deletado | Admin | Sim | — | — | 22 |
| 12 | Academia ativada | Academia | Sim | Sim | — | 22 |
| 13 | Academia desativada (com motivo) | Academia | Sim | Sim | — | 22 |
| 14 | Saldo de SMS baixo ou esgotado † | Academia | Sim | — | — | 23 |
| 21 | Notas registradas | Estudante/encarregado | Sim (resumo semanal com as faltas) | — | **Nunca** | 24 |
| 22 | Nota corrigida ou removida | Estudante/encarregado | Sim (no resumo semanal) | — | **Nunca** | 24 |
| 23 | Faltas registradas, corrigidas ou removidas | Estudante/encarregado | Sim (no resumo semanal com as notas) | — | **Nunca** | 24 |
| 24 | Limite de faltas atingido ou ultrapassado † | Estudante/encarregado | Sim | — | **Nunca** | 24 |
| 25 | Avaliação final (escolar e superior) | Estudante/encarregado | Sim | — | Config. ✱ | 24 |
| 26 | Ano letivo da academia finalizado | Academia | Sim | — | — | 24 |
| 27 | Decisão de interrupção, desvinculação ou revinculação | Estudante | Sim | — | Config. | 24 |
| 28 | Solicitação de status, edição de dados ou NIF criada | Academia (NIF: admins) | Sim | — | — | 24 |
| 29 | Decisão sobre edição de dados ou NIF | Solicitante | Sim | — | — | 24 |
| 30 | Pagamento confirmado (mensalidade, serviço) | Pagador | Sim (recibo, enviado pela Facturação: Parte 12) | — | Config. ✱ | 25 |
| 31 | Pagamento manual registrado (fora do sistema) | Pagador (estudante, encarregado ou academia) | Sim | — | Config. | 25 |
| 32 | Cobrança falhou, expirou ou foi cancelada | Pagador | Sim | — | Config. | 25 |
| 33 | Cobrança criada com referência REF | Pagador | Sim (só REF) | — | — | 25 |
| 34 | **Retirado:** lembrete de mensalidade em aberto (não existe data de vencimento; o evento não deve existir) | — | — | — | — | 25 |
| 35 | Obrigação de mensalidade anulada ou reativada | Estudante | Sim | — | — | 25 |
| 36 | Conflito de pagamento pós-cancelamento | Academia e admins | Sim | — | — | 25 |
| 37 | Credenciais do provedor alteradas ou webhook rotacionado | Academia | Sim | — | — | 25 |
| 38 | Solicitação de serviço criada | Academia | Sim (resumo) | — | — | 25 |
| 39 | Serviço aprovado (pendente de pagamento), reprovado ou cancelado | Estudante | Sim | — | Config. | 25 |
| 40 | Serviço vinculado | Estudante | Sim | — | — | 25 |
| 41 | Comunicado escrito pela academia (já existe) | Escolhido pela academia | — | — | Sim (debita créditos) | 26 |
| 42 | Preço de módulo alterado, com o nome de quem alterou † (novo) | Demais administradores FPP | Sim | — | — | 9 |
| 43 | Preço de módulo atualizado, sem dizer quem alterou † (novo) | Academias com o módulo contratado | Sim | — | — | 9 |
| 44 | Academia pagou ou comprou algo do Spuri (novo) | Administradores | Sim | — | — | Plano 2, Parte 25 |
| 45 | SMS automático escrito pelo FPP (novo) | Instituições e estudantes escolhidos | — | Sim | — | 27 |
| 46 | SMS agendado expirou sem ser enviado (novo) | Autor do agendamento | Sim | — | — | 27 |

Itens 15–20: removidos por você do arquivo de origem; fora do plano.

---

# Interpretações adotadas e pontos a confirmar

Onde a lista original ou o arquivo de notificações deixava dúvida, usei o padrão abaixo. Se algum estiver errado, é aqui que se corrige.

| # | Ponto | Padrão adotado | Parte |
|---|---|---|---|
| 1 | "Um canal" no cadastro de estudante | O canal único é o cadastro feito pela academia (e secretário) | 1 |
| 2 | Secretário "menos a dos professores" | Menos **lançar notas e faltas**, que passa a ser só dos professores (vale também para a academia) | 4, 13 |
| 3 | Relação com o educando "opcional" | A relação é opcional; se "outro", o texto é obrigatório | 4 |
| 4 | Encarregado: "não pode consultar" x "consultas limitadas ao período escolar" | Sem ações e sem dados do período posterior; leitura do período escolar | 4 |
| 5 | Marco de "finalizar o nível escolar" | Aprovado no último ano do médio ou matriculado no superior, o que vier primeiro | 4 |
| 6 | Encarregados por estudante | Um por vez (trocável pela academia); um encarregado pode ter vários educandos | 4, 5 |
| 7 | Como achar encarregado já existente | Hoje (Parte 5 implementada): telefone ou e-mail. **Correção na Parte 9 do Plano 2 (antiga 20):** pelo **bilhete de identidade do encarregado** e, com o passaporte, pelo **código do passaporte** | 5, Plano 2 (Parte 9) |
| 8 | Papéis de admin | "ADMIN ou FPP" = papéis `adm` e `fpp` da hierarquia existente | 5, 9 |
| 9 | "Pacote Finanças + paypay.go" | O pacote já existe (`internal/finance`; a Parte 2 o move para `internal/handlers/finance`); o PayPay entra como `provedor_paypay.go`, padrão do AppyPay | 6 |
| 10 | Módulo inativo | **Confirmado por você:** o **bloqueio é no middleware do back-end** e vale só para **ações**; a **consulta continua**. O **front permite navegar** e bloqueia a ação, sempre com um **aviso (CTA)** que informa a contratação do módulo e leva, por um botão, à **página de assinatura daquele módulo**. Estudantes e encarregados só consultam e não pagam; na Gestão Acadêmica, academia, secretário e professores só consultam. A academia sempre entra e paga; pagamentos já iniciados continuam sendo registrados. Para quem não contrata (secretário, professor, estudante, encarregado), o aviso é o genérico, sem botão (sugestão) | 9 |
| 11 | Academias novas | Nascem **sem assinatura**. Quando o cadastro é aprovado, **ela mesma paga os módulos escolhidos** (Parte 10). O administrador só entra no processo para definir que foi **pago por fora** do sistema (Parte 11). Sem migração | 9, 10, 11 |
| 12 | Plano gratuito | **Mudou em 2026-11-22:** fora a **demonstração gratuita** (15 dias, só Gestão Acadêmica e Finanças, sem cadastro de estudantes), não existem módulos gratuitos do Spuri → academias. O gratuito também existe nos preços que a academia define em Serviços e no prazo geral do Transporte (Parte 7) | 7, 9 |
| 13 | Tela "Minha assinatura" | Mostra o estado real; só as mensagens operacionais são genéricas | 9 |
| 14 | Recálculo da avaliação final | Notas: sempre. Faltas: só com reprovação por faltas ativa. Só dentro do ano letivo do registro. **Hoje não existe**, é implementação | 13 |
| 15 | Refazer matrícula com pagamentos e notas | Pagas ficam sem devolução automática; notas/faltas ficam na matrícula antiga; avaliação antiga anulada | 18 |
| 16 | Assinatura `comunicacao_sms` **e** créditos | **Mudou:** os pacotes de SMS são só a **cota de envio**, complemento das Partes 26 e 27. Pagar o pacote soma à cota; esgotada, nada é enviado e o módulo Comunicação desativa | 9, 23, 26, 27 |
| 17 | Quem envia SMS manual | Academia e secretário; professor não | 26 |
| 18 | "Envios automáticos de SMS" | Academia → encarregados/estudantes (confirmado antes). **Spuri (FPP) → academias e qualquer estudante que o administrador FPP definir**; só o `fpp` (confirmado por você) | 27 |
| 19 | Facturação inativa | Sem emissão e sem recibos retroativos | 12 |
| 20 | Documento de estudante do nível escolar | Em nome do encarregado | 12 |
| 21 | Módulo da Comunidade | **Módulo independente**, como todo módulo (Parte 9). Tudo sobre ele e seus recursos fica no `Plano de Atualizações 2.md` | — |
| 22 | **Contradição no arquivo de notificações:** a legenda diz que os ✱ **não** vêm ligados; o fim do arquivo diz que vêm "já ligados por padrão" | Adotei a legenda (você a escreveu depois): **nascem desligados**, só recomendados | 21, 24, 25 |
| 23 | **Frase incompleta** no início da seção 1 ("Quando o telefone tá verificado e 2FA tá ativada, em vez de") | **Ignorar** (decisão sua): não muda nenhum evento, inclusive o 2 | 22 |
| 24 | **Itens 15 a 20** (seção 2) | **Removidos por você** do arquivo; fora do plano | 22 a 25 |
| 25 | Evento 7 ("confirmação para o e-mail recente...") | **Esclarecido por você:** envia-se um **código de confirmação ao contato antigo** e a troca só vale depois de ele ser informado (padrão de grandes empresas). O contato antigo também é avisado da troca. Adotei o mesmo para o telefone (evento 8) | 22 |
| 26 | Evento 34 (lembrete de mensalidade) | **Confirmado por você:** não deveria existir; **retirado do plano** (não há data de vencimento) | 25 |
| 27 | Item 1 do arquivo (recuperação "troca a senha na hora") | **Desatualizado:** a Tarefa 123 já trocou por link. Resta o canal SMS | 22 |
| 28 | Item 5 do arquivo (limitadores "no-op") | **Desatualizado:** foram removidos; login e e-mail seguem sem limite. Virou pré-requisito | 21 |
| 29 | Tipo do valor monetário | Banco `NUMERIC(14,2)` e Go `float64` com `roundAmount`, como na Tarefa 26. **Não migrar** para inteiro em cêntimos nem para decimal; corrigir só a validação de entrada (erro 400 para mais de 2 casas ou acima do teto, em vez de arredondar em silêncio) | 8 |
| 30 | Código morto da avaliação final manual | **Confirmado por você:** eliminar de vez, sem suporte a legado (sem rota 410, sem stub). Ficam o método do agregado e os eventos antigos | 13 |
| 31 | Onde mora o pacote `finance` | Um só pacote, `internal/handlers/finance/` (serviço + HTTP), antes das Partes 6 e 7; os imports de `apoio` e `servicosextras` a tarefa resolve | 2 |
| 32 | "Estudante ativo" | **Vinculado à academia** (vínculo atual; desvinculado ou de outra academia não conta) e com pelo menos um dos status por nível (`status_escolar_fundamental`, `status_escolar_medio`, `status_superior`) em `em_andamento`; `inativo` e `finalizado` não contam | 9 |
| 33 | Preço da Gestão Acadêmica | **Confirmado por você (2026-11-22):** 30.000 Kz/mês fixos para limite de até 1.000 estudantes; acima de 1.000, 30 Kz por estudante do limite (30 × limite). São valores iniciais: o FPP pode alterá-los | 9 |
| 34 | Estudantes além do limite | **Alterado em 2026-12-27 (Plano 2, Parte 41):** o limite é o da Gestão Acadêmica; o excedente cobra na Gestão só o que passa de 1.000 e nos outros módulos cada estudante ainda não coberto, numa só cobrança | 9, 10 |
| 35 | Preços dos pacotes de SMS | **Confirmado por você:** são os preços do **Intelize**; o Spuri recebe da academia e depois paga ao Intelize. A cota conta SMS enviados | 9, 23 |
| 36 | Pagamento manual | Total (sem parcial), motivo obrigatório, sem "desfazer"; academia e secretário nas cobranças do estudante, só FPP com código nas do Spuri | 11 |
| 37 | Atribuição manual de módulo | Cria a cobrança e a marca como paga (recibo emitido como em qualquer pagamento); substitui a "atribuição sem cobrança nem recibo" | 11, 12 |
| 38 | Recibo por e-mail | Só para e-mail **verificado**; estudante do nível escolar → encarregado; sem e-mail verificado não envia | 12 |
| 39 | Cópia no Mega | Tarefa em segundo plano; falha ou ausência do Mega nunca afeta a emissão | 12 |
| 40 | Passaporte | **Confirmado por você:** mesma coisa que o BI: campo para o número e **documento em PDF**; único equivalente; BI **ou** passaporte; a academia liga/desliga (padrão ligada); cadastros antigos continuam válidos | 20 |
| 41 | Sumários sequenciais | Sequência opcional por (academia, matéria, curso, nível, ano, período), com histórico de reordenação | 19 |
| 42 | "Prazo geral (pode ser definido como gratuito)" do Transporte | Como você escreveu: gratuito no prazo geral = nenhum mês é cobrado, em todas as rotas, e nenhuma rota define prazo | 7 |
| 43 | Meses do ano civil x ano letivo (Serviços) | Cobra-se nos meses selecionados dentro do ano letivo corrente; a tarefa confirma como os dois calendários se cruzam | 7 |
| 44 | Taxa de inscrição e fluxo de adesão dos Serviços | **Confirmado por você:** os dois permanecem (taxa opcional; solicitação → aprovação → vínculo) | 7, 25 |
| 45 | Independência dos módulos | Todo módulo é independente: cada recurso depende só do próprio módulo. Pagar mensalidades e serviços pelo sistema é recurso de Finanças; configurar e vincular serviços é recurso de Serviços | 9 |
| 46 | Notificações e módulos | Segurança, credenciais e e-mails automáticos: sem módulo; SMS Academia e configuração de notificações: Comunicação | 21 |
| 47 | Reset de credenciais dos outros perfis | Entra na Parte 28, depois da Parte 5; mesmo mecanismo do estudante | 28 |
| 48 | Horário de embarque do Transporte | Um horário `hh:mm` por rota (se variar por dia da semana, é só dizer) | 7 |
| 49 | Demonstração gratuita | 15 dias corridos, Gestão Acadêmica e Finanças, sem cadastro de estudantes nem de encarregado; credenciais de secretário e professor por e-mail durante a demonstração (confirmado por você); a academia ativa uma vez; não renova | 9 |
| 50 | Meses que faltam no excedente | **Confirmado por você:** dias restantes ÷ 30, arredondando para cima; os 6 e 11 dos exemplos são os dados daqueles cenários | 9 |
| 51 | Preço da Gestão Acadêmica e a faixa de 501 a 1.000 | **Confirmado por você:** o fixo de 30.000 vale até 1.000, para uma escola de 501 não pagar menos que uma de 500 | 9 |
| 52 | Preços editáveis pelo FPP | **Confirmado por você:** preços fixos e por estudante; a alteração vale só para academia sem o módulo contratado; o excedente usa os preços congelados do período. Módulos, recursos e planos seguem no código | 9, 10 |
| 53 | Finanças e Serviços | **Confirmado por você:** 15 Kz por estudante por mês (era 20) | 9 |
| 54 | Renovação antecipada | **Confirmado por você:** o período atual mantém o preço; o período novo usa o preço vigente | 9 |
| 55 | Avisos de alteração de preço | **Confirmado por você:** o código por e-mail é mantido; aviso aos outros administradores FPP (com o nome de quem alterou) e às academias com o módulo contratado (sem o nome) | 9 |
| 56 | Permissões do secretário | A academia escolhe, ao criar cada secretário, entre um catálogo fechado (`GET /academia/permissoes`). Reservado à academia: gerir secretários, dados/NIF/alvará/nível da academia, credenciais do provedor de pagamento. Negado a todos os secretários: lançar notas/faltas e pagar | 4 |
| 57 | E-mail e idade dos novos tipos | E-mail opcional e único entre **todos** os tipos de conta; idade mínima de 18 anos para secretário, professor e encarregado | 4 |
| 58 | Código de login dos novos tipos | `SC`, `PF` e `EN` + 6 dígitos (não colide com o do estudante nem o da academia) | 4 |
| 59 | Relação do encarregado | `pai`, `mae`, `irmao`, `irma`, `outro` (texto obrigatório se `outro`) | 4 |
| 60 | Vínculo de professor | A turma e a matéria têm de existir na academia, estar ativas e ser do mesmo nível (e do mesmo curso, quando ambas têm) | 4 |
| 61 | Encarregado em "leitura" | Só `GET` de notas e faltas, com o ano acadêmico forçado ao período escolar; todo o resto devolve `ENCARREGADO_SOMENTE_LEITURA` | 4 |
| 62 | Telefone do encarregado | É o identificador do encarregado (único entre encarregados). O estudante guarda um retrato dele no cadastro (exigido por uma restrição da tabela), mas a fonte do contacto é a conta do encarregado | 5 |
| 63 | Estudante que concluiu o escolar e se desvinculou do encarregado | Passa a responder por si na regra única de contato (adulto) | 5 |
| 64 | Credenciais de secretário, professor e encarregado | A Tarefa 131 não fez reenvio para esses tipos: se o SMS falhar, a academia elimina a conta e a recria. O reenvio entra na Parte 28 | 4, 5, 28 |
| 65 | Numeração da Parte 2B | Proposta minha: "2B", logo depois da Parte 2, para não renumerar as outras partes nem as referências cruzadas. Se preferir número próprio, é só dizer | 2B |
| 66 | O que fica em event sourcing | Só o sensível (dinheiro, nota, falta, identidade, permissões, trajetória), na lista da Parte 2B; o resto é CRUD com auditoria. **Listas aprovadas por você em 2026-11-23** | 2B |
| 67 | Eventos antigos dos agregados convertidos | Como não há academias, a tarefa confere o ledger e **remove** os tipos de evento (como na Parte 1); se houver dado real, congela e nunca apaga | 2B |
| 68 | 2B-3 (financeiro operacional) | Condicional: só depois da Parte 8 e se a medição do Neon (tamanho das tabelas e horas ativas) mostrar ganho. Pela planilha, o banco custa 4,0% (cenário 1) e 0,5% (cenário 5) da receita | 2B |
| 69 | `ServicoExtra`, `CategoriaServico`, `Turma` e `Sumario` | `ServicoExtra` e `CategoriaServico` não são convertidos na 2B-1: a Parte 7 os substitui já em CRUD. `Turma` e `Sumario` são convertidos na 2B-1 porque as Partes 5 e 8 do Plano 2 (antigas 16 e 19) se apoiam neles | 2B, 7, Plano 2 (Partes 5 e 8) |
| 70 | **Critério do ledger revisto (2026-11-26)** | Só o que é prova de um fato e base para reconstruir outros dados fica em event sourcing: dinheiro, nota, falta, avaliação, ano letivo e identidade e trajetória do estudante. **Revisão pedida por você:** contas, acesso e permissões passam a CRUD com `auditoria_crud` (só inserção, hash encadeado, mesma transação) | 2B |
| 71 | **Contas fora do ledger** | Academia, admin, secretário, professor, encarregado, permissões e vínculos (2B-4), com exclusão sempre lógica (regra 20). Decidido por segurança (a desativação vale na hora, sem esperar a projeção, e é atômica com a auditoria), convenção de mercado e simplicidade. Portão: se a 2B-0 achar projeção de outros dados que dependa desses eventos, fica só o evento mínimo de criação | 2B |
| 72 | **Credenciais em tabela única** | `credenciais_conta` para todos os tipos de conta (inclusive o estudante), gravada na mesma transação da criação; o hash sai dos eventos de criação; o hash do admin FPP que já está no ledger é neutralizado com a troca forçada da senha | 2B |
| 73 | **Estudante: identidade no ledger, cadastro em CRUD** | Ficam no ledger a identidade (nome, BI, data de nascimento, passaporte), o vínculo e a trajetória; contato e dados não críticos vão para tabela própria (2B-5). **A confirmar com o jurídico:** que registros acadêmicos têm retenção legal que justifica manter a identidade em registro imutável | 2B |
| 74 | **Ano letivo e "lista de anos letivos"** | Não são a mesma coisa. `AnoLetivoAcademiaDefinido` e `AnoLetivoAcademiaFinalizado` ficam no ledger (condicionam a validade de notas e faltas). A "lista de anos letivos" da lista de CRUD é o campo `anos_academicos` (anos do fundamental que a academia oferece), que vai com os dados da academia na 2B-4 | 2B |
| 75 | **Comunicação** | `RemetenteComunicacao` e `MensagemComunicacao` são convertidos dentro da Parte 21, que já reescreve a tabela e os handlers | 2B, 21 |
| 76 | **Colunas da auditoria** | Renomear `ator_*` para `conta_*` e `em_nome_de_*` para `executor_*` na 2B-0 (os nomes atuais são o inverso do que sugerem). Testado: as cadeias de hash continuam válidas | 2B |
| 77 | **Vários chats em paralelo** | A Parte 6 corre em outro chat. Número de tarefa e de migration não são pré-atribuídos: cada tarefa reserva o seu ao começar e confere `origin/main`; os arquivos compartilhados (este plano, `safe_queries.go`, `politica_eventsourcing.go`, `main.go`, a API) exigem conferir divergência antes de substituir | 2B, 6 |
| 78 | **Dependências conferidas contra o plano** | A Parte 9 trata bloqueio de **módulo**, não do ciclo de vida da academia, e a Parte 7 do Plano 2 (antiga 18) usa vínculo e trajetória (que ficam no ledger): nenhuma das duas espera a 2B-4 ou a 2B-5. Ficam as dependências reais: Parte 9 do Plano 2 (antiga 20) ← 2B-5; 22 ← 21, 2B-2, 2B-4; 28 ← 2B-2, 2B-4. O cabeçalho da Parte 22 dizia "17"; a tabela e a ordem diziam 21, e foi corrigido | 2B, Plano 2 (Parte 9), 22, 28 |
| 79 | **2B-2: os comandos de credencial ficam nos agregados** | Os agregados continuam decidindo as regras (2FA só com e-mail verificado; troca de e-mail bloqueada com 2FA ativo), mas registram uma operação de credencial em vez de um evento; o repositório a grava na mesma transação. Menos arquivos tocados e some sozinho quando a 2B-4 tirar as contas do ledger. A alternativa (cada handler chamar um repositório de credenciais) foi descartada. Você aprovou em 2026-12-06 | 2B-2 |
| 80 | **2B-2: tipos de evento de credencial ficam congelados, não são apagados** | O admin FPP é real e tem esses eventos no ledger (e o ledger não se apaga): viram `EventosConvertidosHistoricos` (lidos e ignorados no replay, recusados na gravação). A premissa \"não há dado real\" não vale para esse admin | 2B-2 |
| 81 | **2B-2: troca de senha forçada do FPP** | A migration 153 liga `deve_alterar_senha` e derruba as sessões do admin FPP já existente, como o plano previa; o hash que ficou em `AdminCriado` no ledger passa a ser inútil depois da troca | 2B-2 |
| 82 | **2B-2: API em 7.0.1 (PATCH)** | Rotas, campos e respostas não mudam; só o texto da documentação (auditoria do 2FA e origem da flag de senha temporária) | 2B-2 |
| 83 | **Parte 29: `CLAUDE.md` com as regras de negócio (a confirmar)** | O pedido é listar as regras no `CLAUDE.md`. Como ele é lido em toda conversa, a lista completa pode ficar num arquivo `docs/Regras de Negócio.md` importado pelo `CLAUDE.md` (`@docs/Regras de Negócio.md`); padrão: **dentro do próprio `CLAUDE.md`**, a menos que você prefira separar | 29 |
| 84 | **2B-4: agregado de conta continua como entidade de domínio** | Em vez de apagar os agregados e reescrever dezenas de pontos de carga, o tipo continua com as regras de transição e o repositório o grava em tabela (`crud_*.go`), na mesma transação da auditoria, sem evento no ledger. Efeitos de eventos do ledger sobre tabelas (estudante criado soma em `total_estudantes`; estudante deletado encerra o vínculo do encarregado) são feitos na transação do repositório, e não por \"projeção de efeito\" da regra 18 (mais forte: atômico com o evento). **(a confirmar)** | 2B-4 |
| 85 | **2B-4: conflitos que a projeção descartava agora são erro** | E-mail de conta em uso e vínculo (professor, encarregado) em conflito eram ignorados em silêncio pela projeção; agora o comando falha e nada é gravado (por segurança). **(a confirmar)** se algum fluxo dependia do silêncio | 2B-4 |
| 86 | **2B-4: `AnoLetivoAcademia` sem migração de eventos antigos** | Como não há academias, os eventos antigos de ano letivo ficam congelados no fluxo da `Academia` (a projeção os entende) e o agregado novo começa vazio; a migration 154 copia o ano letivo das colunas antigas para a tabela nova | 2B-4 |
| 87 | **API 7.0.2 (PATCH)** | Conversões a CRUD sem mudar rotas, campos nem permissões (precedente: 4.0.1, 4.0.2, 5.0.1) e `periodos: []` em vez de `null`. Muda para quem usava: reconstruir `admins`, `academias` ou `contas` (agora \"projeção não encontrada\") | 2B-4, 29 |
| 88 | **`Apply`/replay dos agregados convertidos fica por limpar** | O admin FPP real tem eventos no ledger, então o replay segue válido; testes de agregado que \"recarregam do ledger\" exercitam um caminho que não é mais o de produção. Limpeza candidata depois da 2B-5 | 2B-4 |
| 89 | **Que documento sai no pagamento** | FR (factura/recibo), sem depender de outro documento; RC só se a cobrança já tem uma FT emitida por ação do emissor (assim não se factura duas vezes). Ver as perguntas 1 e 2 | 12 |
| 90 | **Sem credenciais Ulemo no momento do pagamento** | Configuração de cada emissor: `manual` (padrão, o emissor emite por ação própria) ou `automatico` (emite ao guardar as credenciais). Pedido do usuário em 2026-12-12 | 12 |
| 91 | **Quem emite a nota de crédito** | Só a conta da academia (e o FPP no Spuri); o secretário não, por ser um documento fiscal que não se desfaz | 12 |
| 92 | **Cliente de uma cobrança da academia** | Consumidor final (`999999999`), com o nome do pagador e o estudante na descrição (não há NIF de estudante nem de encarregado no sistema). Ver a pergunta 3 | 12 |
| 93 | **Regras fiscais iniciais** | Academia: `ISE`/`M11`/grupo `SE`. Spuri: `NOR` 14 %/grupo `SG`, tratando o valor pago como total com imposto. Editáveis por emissor. Ver as perguntas 4 e 5 | 12 |
| 94 | **Pacotes de SMS** | Geram recibo do Spuri só quando a cobrança deles levar `academia_pagadora` (como a dos módulos); isso é da Parte 23 | 12, 23 |
| 95 | **Pagamento em duplicidade ou com valor divergente** | Não geram documento (a cobrança não está "comprovadamente concluída" para aquele valor) | 12 |
| 96 | **Data do documento** | É a da emissão no Ulemo, não a do pagamento (na emissão automática depois das credenciais, é a data em que forem guardadas). Ver a pergunta 11 | 12 |
| 97 | **Falha depois de enviar ao Ulemo** | `incerto`: consulta a listagem e adota um documento igual único; se não há, reenvia só passados 3 minutos; se há vários, uma pessoa decide. Ver a pergunta 7 | 12 |
| 98 | **Pagamentos feitos antes desta entrega** | Sem recibo retroativo (como nos módulos inativos); só valem os pagamentos confirmados depois | 12 |
| 99 | **Documento do pagamento** (2027-01-02) | Só FR; saem a FT, o RC e a decisão FT → RC. Substitui o que 12 e 94 chamam «recibo» | 12 |
| 100 | **Credenciais Ulemo** (2027-01-02) | A chave de distribuidor é do Spuri (variável de ambiente); a instituição é um comerciante criado pelo sistema. Substitui o par de chaves por emissor | 12 |
| 101 | **Consumidor final** (2027-01-02) | Nome «Consumidor final», NIF `999999999`, mesmo quando o nome do pagador é conhecido | 12 |
| 102 | **Data fixa e aniversário** (Parte 27) | «Data fixa» é dia e mês, todos os anos; «aniversário» é a data de nascimento do estudante | 27 |
| 103 | **Quem gere as regras** (Parte 27) | Uma regra gasta cota sem ninguém a enviar: só a conta da instituição; o secretário consulta e agenda | 27 |
| 104 | **SMS automático do Spuri** (Parte 27) | Entra na lista fechada de SMS do Spuri (evento 45), com teto diário próprio nas configurações do sistema (padrão 500) | 27 |
| 105 | **Dependência da Parte 27** | A Parte dizia «22» e a visão geral «26»: as duas estavam feitas | 27 |


## O que ainda preciso receber

- **Parte 2B:** a medição no Neon (tamanho do `spuri_ledger` e das projeções, horas ativas do mês) decide a 2B-3; sem ela, a 2B-3 fica de fora. Confirmar também a numeração "2B" (ponto 65).
- **Parte 2B (revisão de 2026-11-26):** confirmar com o jurídico a retenção legal dos dados do estudante (ponto 73) e, antes de aplicar a **2B-2 (Tarefa 144)** em produção, rodar `SELECT aggregate_type, event_type, count(*) FROM spuri_ledger WHERE aggregate_type IN ('Academia','Admin','ContaPessoa','Estudante') GROUP BY 1, 2` para saber que contas reais já têm hash e outros eventos de credencial no ledger (a 2B-4 repete a conferência).
- **Partes 4 e 5:** confirmar ou corrigir os pontos 56 a 64 da tabela acima. O que mais pesa: o ponto 56 (que ações são reservadas à academia) e o ponto 64 (reenvio de credenciais dos novos tipos, tratado agora na Parte 28).
- **Parte 12:** decidido em 2027-01-02 (só FR, NIF, IVA por cobrança). Continuam em aberto os **"Pontos a confirmar" do Plano 3** e a documentação do Ulemo de 30/12/2026 no repositório.
- **`Plano de Atualizações 2.md`:** preço e planos do módulo Comunidade e, na Gestão acadêmica de lá, as regras de avaliação de cada instituição de ensino superior (Parte 3, antiga 14), **sempre que uma for integrada** (você as entrega no momento; nada pendente agora).

## Fora do escopo deste plano

- **Pesquisa e Estatística** (retirada do plano por enquanto).
- Módulo Comunidade e seus recursos (tratados no `Plano de Atualizações 2.md`).
- Devolução automática de pagamentos.
- Migrar os valores monetários do Go de `float64` para inteiro em cêntimos ou decimal (decisão: manter `float64`, ver ponto 29).
- Criação e personalização de serviços pela academia (removida); serviços além de Transporte e Atividade extracurricular (criados por nós, sob demanda).
- Criação de módulos e planos por administradores (o catálogo é código).
- Módulo concedido sem cobrança (cortesia), que o pedido não descreve.
- Pagamento manual parcial e "desfazer" pagamento manual.
- Converter para CRUD o financeiro principal (cobranças e pagamentos), notas, faltas, avaliações, ano letivo e a identidade e trajetória do estudante: ficam em event sourcing (Parte 2B). Contas e permissões passam a CRUD na 2B-4, por decisão de 2026-11-26.

## Parte 12 — perguntas para o suporte do Ulemo e para o contabilista

### Estado das perguntas em 2027-01-02

A documentação de 30/12/2026 e as decisões tomadas sobre ela respondem a parte das perguntas. O texto de cada uma fica como estava.

| # | Estado | Resposta ou destino |
|---|---|---|
| 1 | Respondida | A FR emite-se sozinha, sem factura, e sem `dataVencimento` |
| 2 | Decidida | Só FR em cada pagamento |
| 3 | Parcial | «Consumidor final» e `999999999`; testar a reutilização do cliente pelo NIF (Plano 3, ponto 2) |
| 4 | **Aberta** | Plano 3, ponto 1 (M21) |
| 5 | Decidida | O preço é o final, com IVA; regra do cêntimo (Plano 3, Parte 2 e ponto 9) |
| 6 | Parcial | A gestão é sempre real; os testes usam o simulador. NC no Development: Plano 3, ponto 5i |
| 7 | **Aberta** | Plano 3, ponto 8 |
| 8 | **Aberta** | — |
| 9 | Parcial | Limites no Plano 3, Parte 2; formato do NIF no ponto 6; número de pedidos por minuto em aberto |
| 10 | **Aberta** | — |
| 11 | **Aberta** | — |
| 12 | Respondida | O Spuri é o Distribuidor IBA |
| 13 | Parcial | Mesmo `codigoArtigo`, cada artigo uma vez; linha única no Plano 3, ponto 7 |
| 14 | Parcial | Estados `SUBMETIDO`, `PENDENTE`, `NA`; anulação pela AGT no Plano 3, ponto 4 |

Cada pergunta traz **um exemplo simples**, **como o sistema está agora** e **o que muda conforme a resposta**. As que dizem "contabilista" são fiscais; as outras são do contrato técnico do Ulemo. Enquanto não houver resposta, o Ulemo **não tem ambiente de testes**: a primeira emissão real em produção é fiscal e deve ser acompanhada.

**1. A FR pode ser emitida sozinha, sem factura antes? (Ulemo)**
- *Exemplo:* a mãe da Maria paga a propina de março, 15 000 Kz, por referência. O sistema quer emitir **um** documento, "Factura/Recibo", no instante em que o pagamento chega.
- *Agora:* envia a FR em `POST /documento/emitir` com `tipoDoc: "FR"`, os mesmos campos da factura (sem `dataVencimento`) e `valorEntregueDinheiro` e `valorEntregueBanco`. A documentação só detalha FT e RC; **a FR foi montada por dedução**.
- *Perguntar:* a FR é aceite por esse endpoint? Que campos ela exige? Os valores entregues são obrigatórios nela?
- *Se não:* muda só a montagem do pedido (`internal/facturacao/pedido.go`).

**2. Quando basta a FR e quando é preciso factura e recibo? (contabilista)**
- *Exemplo:* a escola cria a cobrança da propina no dia 1; a mãe paga no dia 20. Basta uma FR no dia 20? Ou a escola devia ter emitido a factura no dia 1 e o recibo no dia 20?
- *Agora:* sai uma FR no dia 20. Se a escola emitiu a factura antes (botão "Emitir factura" no detalhe da cobrança em aberto), sai um RC ligado a ela.
- *Se a lei exigir os dois sempre:* o sistema passa a emitir a FT quando a cobrança é criada e o RC no pagamento; é uma mudança de regra, não de estrutura.

**3. Que NIF e nome usar para consumidor final? (Ulemo e contabilista)**
- *Exemplo:* a mãe não dá NIF. O sistema envia NIF `999999999` e o nome da mãe. O Ulemo "cria ou reutiliza clientes pelo NIF".
- *Perguntar:* `999999999` é o NIF aceite? O Ulemo guarda o primeiro nome e ignora os seguintes (todos os consumidores finais ficam com o mesmo cliente)? O nome pode ser outro, ou tem de ser "Consumidor Final"?
- *Mesmo caso no ensino superior:* o estudante é maior de idade; o documento sai com o nome dele. Está certo?

**4. Qual a isenção de IVA do ensino? (contabilista)**
- *Exemplo:* propina de 15 000 Kz. O sistema envia `codigoImposto: ISE`, `codigoMotivoIsencao: M11`, grupo `SE`.
- *Perguntar:* `M11` é o motivo correto para serviços de educação? O grupo `SE` serve? Uma instituição de ensino superior privada também é isenta? E os serviços extras (transporte, atividades)?
- *Como mudar:* cada academia altera em Facturação > Configuração > Regras fiscais; o padrão do código está em `FiscalPadrao`.

**5. O preço dos módulos do Spuri já inclui o IVA? (contabilista e Ulemo)**
- *Exemplo:* a academia paga 11 400 Kz pelo módulo. O sistema trata 11 400 como o **total com IVA de 14 %**: envia preço unitário 10 000 e o imposto 1 400.
- *Perguntar:* o preço de venda dos módulos é com IVA ou sem? Se for sem, o total pago teria de ser 11 400 e não 10 000. O Ulemo recalcula o total? Pode haver diferença de cêntimos entre o total que enviamos e o que ele calcula?

**6. Como testar a emissão? (Ulemo)**
- *Exemplo:* a documentação diz que recibos e notas de crédito só funcionam em `Production`.
- *Perguntar:* existe um comerciante de teste (ou um modo de teste) para FR, FT, RC e NC? Os documentos de teste são fiscais? Pode-se anular a primeira emissão real se sair errada?

**7. Como evitar um documento duplicado quando a resposta se perde? (Ulemo)**
- *Exemplo:* o Ulemo emite a FR, mas a resposta não chega ao Spuri (a rede caiu). Se o Spuri reenviar, a mãe fica com dois recibos.
- *Agora:* o sistema consulta a listagem do posto (`list-by-estabeleciment-and-group`, página 0) e procura um documento igual (tipo, valor, NIF e dia). Se há exatamente um, adota-o; se não há, só reenvia passados 3 minutos; se há vários, uma pessoa decide.
- *Perguntar:* a listagem devolve a `referenciaInterna`? O Ulemo recusa uma `referenciaInterna` repetida? Existe consulta por `referenciaInterna`? A listagem mostra o documento logo após a emissão? (Se sim a qualquer das três primeiras, a verificação fica exata.)

**8. O link do PDF é permanente e seguro? (Ulemo)**
- *Exemplo:* o sistema baixa o PDF de `link_pdf_A4` logo após a emissão, para guardar no Mega e anexar ao e-mail.
- *Perguntar:* o link expira? Precisa de autenticação? O domínio é sempre `*.ulemo.ao`? (Por segurança o sistema só baixa de `ulemo.ao`.)

**9. Limites e validações dos campos (Ulemo)**
- *Exemplo:* o NIF de uma academia tem 10 dígitos (`5000123456`); a documentação fala em 9 ou 14.
- *Perguntar:* o NIF de 10 dígitos é aceite como NIF de cliente? Limites do nome do cliente (enviamos até 120), do nome do artigo (150), da observação (60) e do número de pedidos por minuto?

**10. Séries e numeração (Ulemo)**
- *Exemplo:* o Ulemo devolve `FR/00123`.
- *Perguntar:* a numeração é por estabelecimento e por tipo? Reinicia todo ano? Duas séries (uma por escola, no caso do Spuri) são necessárias? O sistema só guarda o número que o Ulemo devolve.

**11. Pode-se informar a data do documento? (Ulemo e contabilista)**
- *Exemplo:* a mãe paga no dia 5, mas a escola só configura o Ulemo no dia 9 (modo automático). O recibo sai com a data 9.
- *Perguntar:* o Ulemo aceita a data do pagamento? Ou a lei exige que o recibo tenha a data da emissão? Se for esta, o modo automático "emitir depois" fica como está (com aviso); se for a do pagamento, o sistema passa a enviá-la.

**12. Quem é o distribuidor? (Ulemo)**
- *Exemplo:* cada escola contrata o Ulemo diretamente e recebe duas chaves: a do **distribuidor** e a do **comerciante**; hoje a escola digita as duas.
- *Perguntar:* o Spuri pode ser o **distribuidor** de todas as escolas? Se sim, o Spuri guardaria uma chave de distribuidor e cada escola só digitaria a do comerciante.

**13. Como emitir uma nota de crédito parcial? (Ulemo e contabilista)**
- *Exemplo:* a FR é de 15 000 Kz e a escola concede 5 000 Kz de desconto depois.
- *Agora:* a nota de crédito leva **um artigo** "Crédito: <descrição>" de 5 000 Kz. A documentação diz que as quantidades devolvidas não podem passar das do original.
- *Perguntar:* um artigo novo, com outro nome, é aceite? Ou a nota tem de repetir os artigos do original, com quantidade e preço?

**14. O que acontece com o documento depois de SUBMETIDO? (Ulemo)**
- *Exemplo:* o Ulemo devolve `estado_fe_Agt: SUBMETIDO`. Mais tarde a AGT pode aceitar ou rejeitar.
- *Perguntar:* há consulta ou aviso (webhook) quando muda? Se a AGT rejeitar, o que acontece ao número do documento? Hoje o sistema só guarda o estado que o Ulemo devolve na emissão.

---

# Registro de andamento

Preencher a cada entrega (ver "Como acompanhar o andamento").

| Data | Parte / item | Tarefa | Commit | Observação |
|---|---|---|---|---|
| 2026-11-17 | Plano v2: itens já existentes marcados `[x]` | — | — | Verificado em `main` @ `d9c47fd` |
| 2026-11-18 | Parte 1 (todos os itens) | 128 (back) · 38 (front) | `673be19` (back) · `740ce90` (front) | Marcada só em 2026-11-19, junto com a Tarefa 129 |
| 2026-11-19 | Parte 2 (menos o HTTP do financeiro) | 129 (back) | ver o texto do commit da Tarefa 129 | 273 rotas e handlers idênticos antes e depois; suíte: mesmos 1057 testes passam + 38 novos |
| 2026-11-19 | Parte 3 (todos os itens) | 129 (back) · 39 (front) | ver o texto do commit da Tarefa 129 | Migration 139. Regra nova em "Como acompanhar": o plano atualizado vai em toda entrega |
| 2026-11-21 | Plano atualizado: Parte 8 (Garantia 4) e Parte 13 (faltas sem alterar nota; recálculo sem gravar nota; eliminação do código morto) | — | — | Só análise e planejamento, nada implementado. Verificado em `main` @ `ffc13e2` com a suíte executada |
| 2026-11-21 | Plano atualizado: módulos no código e bloqueio por módulo (Parte 9), contratação (10), pagamento manual (11, nova), Serviços (7 reescrita, 8 ajustada), Facturação subiu para a Parte 12, sumários (19) e passaporte (20) novos, pacote `finance` (2), Comunicação (23); renumeração das partes depois da 10 | — | — | Só análise e planejamento, nada implementado. Verificado por leitura em `main` @ `ffc13e2`; suíte não executada; front-end não reanalisado. Partes 4 e 5 não alteradas (em andamento em outro chat). Revisado no mesmo dia: bloqueio em middleware com consulta mantida, gratuito onde descrito, estudantes vinculados, professor fora dos sumários, pacotes de SMS como cota de envio, front que permite navegar com aviso (CTA), Comunidade como módulo, Parte 28 (reset de credenciais), evento 34 retirado e respostas às interpretações |
| 2026-11-22 | Plano atualizado com as respostas às pendências: Parte 5 sem alteração (correção do encarregado na Parte 20), Parte 3 aceita, PayPay sem credenciais e sem manual, Parte 14 com aviso enquanto desabilitada, cota baixa = 10%, Ulemo sem ambiente de testes, taxa de inscrição e adesão mantidas, embarque e horários com início e fim, complementar para todo módulo por estudante, reset do encarregado, Comunidade movida para o `Plano de Atualizações 2.md`; e, no mesmo dia, demonstração gratuita e cobrança por limite de estudantes com excedente por módulo (Partes 9, 10 e 11), com o preço fixo da Gestão Acadêmica até 1.000 estudantes e e-mail para secretário e professor na demonstração; preços editáveis pelo FPP (só para quem não tem o módulo contratado) e Finanças e Serviços a 15 Kz por estudante, com avisos de alteração de preço | — | — | Só análise e planejamento, nada implementado. Sem nova verificação do repositório |
| 2026-11-23 | Parte 4 (todos os itens) | 130 (back) · 40 (front) | `7f9b70e` (back) | Migration 140. API 4.0.0. Back-end validado com PostgreSQL real; front-end com `tsc`, `eslint` e `next build` (sem teste em navegador) |
| 2026-11-23 | Parte 5 (todos os itens) | 131 (back) · 41 (front) | `7f9b70e` (back) | Migration 141. Mudança incompatível: cadastro escolar exige o encarregado e `PUT /estudante/encarregado/telefone` saiu. Versão da API da Tarefa 129 corrigida para 3.1.0 |
| 2026-11-23 | Plano final: detalhes das Partes 4 e 5 integrados (Como ficou, matriz, passo 9, interpretações 56 a 64); seção de renumeração removida | — | — | Só análise e planejamento. Lido o repositório em `main` @ `7f9b70e`. Achado: no repositório, a linha `Versão atual` do topo da `Documentação da API.md` diz 3.0.2, mas a tabela de versões e as Tarefas 130 e 131 dizem 4.0.0; corrigir na próxima entrega que mexer na API |
| 2026-11-23 | Parte 2B adicionada (modelo híbrido: event sourcing só no que é sensível), regra 17 e ajustes nas Partes 7, 9, 12, 16, 19, 21, 23 e 28 | — | — | Só análise e planejamento, nada implementado. Lido o repositório em `main` @ `86ef281` (22 tipos de agregado e 165 tipos de evento na whitelist); planilha de custo operacional analisada; listas aprovadas por você. Suíte não executada; front-end não lido |
| 2026-11-23 | Parte 2B, entrega 2B-1, itens 1 e 2 (regra 17 com teste-guarda; tabela de auditoria e auxiliar transacional) | 132 (back) | ver o texto do commit da Tarefa 132 | Migration 142. Nenhuma rota, handler ou agregado mudou (API sem alteração, sem nova versão). Regra mudada: a proteção da `auditoria_crud` é por trigger (mesma role da aplicação e das migrations), não por permissão. A conversão dos agregados (item 3 da 2B-1), a 2B-2 e a 2B-3 seguem pendentes; a Parte 2 ainda não está Implementada (falta o pacote `finance`), mas a Tarefa 132 não toca `handlers`, `safe_queries.go` nem `main.go`, os arquivos em conflito |
| 2026-11-24 | Parte 2B, entrega 2B-1: cursos e matérias convertidos para CRUD | 133 (back) | ver o texto do commit da Tarefa 133 | Migration 143. Pacote novo `internal/cadastros` (regras puras e persistência com auditoria na mesma transação). Mesmas rotas, respostas e permissões; a API não muda de versão. Saem os agregados, os eventos e a projeção de cursos e matérias (os tipos saíram da whitelist). Descoberta: o `TRUNCATE ... CASCADE` da reconstrução de academias apagaria cursos e matérias por causa das chaves estrangeiras; elas foram removidas (nova regra acima). Ajustes de comportamento: validação das turmas passou a vir antes de qualquer gravação em `DeletarCurso`; cascata de matérias e curso numa só transação; trocar o curso de uma matéria agora exige curso da mesma academia. Antes de aplicar em produção, rodar a conferência do ledger descrita no documento da tarefa |
| 2026-11-25 | Parte 2B, entrega 2B-1: turmas e sumários (134) e configuração de faltas (135) convertidos para CRUD | 134 e 135 (back) | ver o texto do commit | Migrations 144 e 145. API 4.0.2 (PATCH). Saem os agregados `Turma`, `Sumario` e `ConfiguracaoFaltas` e 12 tipos de evento; a projeção de turmas continua só para o efeito da avaliação final (agora com auditoria e filtro por academia). Corrigido defeito da 133: o ator "em nome de" não ia para a auditoria CRUD. Nova guarda em tempo de execução contra FK de tabela CRUD para tabela reconstruível, e teste de reconstrução real de ponta a ponta. Falta da 2B-1: documentos extra, categorias de nota, `ConfiguracaoSistema`, comunicação, dados cadastrais e contas de pessoa; falta toda a 2B-2. |
| 2026-11-26 | Parte 2B revista: critério do ledger mais estreito; entregas 2B-0, 2B-4 e 2B-5 novas; 2B-2 com tabela única de credenciais; comunicação na Parte 21; ajustes nas Partes 16, 19, 20, 21, 22 e 28 | — | ver o texto do commit | Só análise e planejamento; nada implementado em código. `main` @ `14ff9dd`. **Executado:** o renome das colunas da `auditoria_crud` numa transação desfeita (46 cadeias válidas). **Lido:** consumidores dos eventos de conta, 36 pontos que carregam os agregados, 31 arquivos de credenciais (187 ocorrências). Partes 6 e 7 não alteradas (a 6 está em outro chat). Cabeçalho da Parte 22 corrigido (17 → 21) |
| 2026-11-26 | Parte 6 (todos os itens) | 136 (back) · 42 (front) | ver o texto do commit da Tarefa 136 | Sem migration. API 4.1.0 (MINOR). Provedor PayPay (Express e Reference), webhook por assinatura RSA, fecho de pedido, política de reconciliação própria, troca de provedor, pagamento em duplicidade e pagamento divergente (os dois pontos "não confirmados" não existiam e foram implementados). Corrigido: consulta a cobrança cancelada já não a reabre. Validado com PostgreSQL real e servidor PayPay simulado; front-end com `tsc`, `eslint` e `next build` (sem teste em navegador). Sem credenciais reais do PayPay |
| 2026-11-28 | Parte 7 (catálogo fixo, Transporte, Atividade, cobrança mensal por meses, taxa de inscrição; telas de gestão, catálogo e inscrições) | 137 (back) · 43 (front) | ver o texto do commit da Tarefa 137 | Migration 146. **API 5.0.0 (MAJOR)**: saem as rotas genéricas de serviço e de categoria. Deploy: **Tarefa 43 (front) primeiro**, depois a 137 (remoção de funcionalidade). Corrigido de passagem: o pagamento da mensalidade de serviço ignorava o `solicitacao_id` do corpo. Validado com PostgreSQL real (29 pacotes) |
| 2026-11-28 | Plano atualizado: correção urgente na Parte 20 (documentos do encarregado na conta dele), correção urgente na Parte 28 (conta nunca eliminada por falha de SMS; reenvio com nova senha para os quatro perfis) e Garantia 5 na Parte 8 (cobrança pendente × pagamento pendente) | — | — | Só análise e planejamento nas três correções, nada implementado. Verificado por leitura em `main` @ `452b3e3` |
| 2026-11-30 | Parte 8 (todos os itens) | 140 (back) · 44 (front) | ver o texto do commit da Tarefa 140 | Migration 149. **API 5.1.0 (MINOR)**: o que passou a ser negado nunca funcionou (valor acima do teto só falhava no banco, depois de gravar no ledger; pedidos simultâneos geravam várias cobranças), por isso não é MAJOR. Defeitos reais corrigidos: duplicidade de cobrança em pedidos simultâneos (restrição no banco), valor acima do teto gravado no ledger, cobrança paga rebaixada por consulta posterior. Garantia 5 implementada com a confirmação do dia (AppyPay deixa de bloquear a cobrança nova; pagamento tardio da referência substituída quita a dívida) e com o aviso ao estudante. Deploy: **Tarefa 140 (back) primeiro**, depois a 44 (front). Validado com PostgreSQL real; front-end com `tsc` e `eslint` (sem `next build` por limitação de rede do ambiente e sem teste em navegador) |
| 2026-12-02 | Parte 9 (back-end: catálogo, preços do FPP, demonstração, bloqueio por módulo, limite de estudantes, credenciais por e-mail na demonstração) | 141 (back) | ver o texto do commit da Tarefa 141 | Migration 150. **API 6.0.0 (MAJOR)**: toda ação passa a exigir o módulo ativo e o cadastro de estudantes respeita o limite. O front-end da Parte 9 (Tarefa 45) vai logo a seguir; até lá o front atual mostra o erro 403 genérico nas ações bloqueadas |
| 2026-12-04 | Parte 10 (cobrança do módulo e do excedente no provedor do Spuri, ativação após confirmação, renovação e idempotência, pedidos, cancelamento; front-end na página de assinatura) | 142 (back) · 46 (front) | ver o texto do commit da Tarefa 142 | Migration 151. **API 6.1.0 (MINOR)**: só rotas novas, todas da academia (seção 29.10). Parte 9 marcada como implementada (Tarefas 141 e 45 confirmadas). Deploy: back-end primeiro, front-end logo a seguir. Fica de fora: pacotes de SMS (Parte 23), pagamento e cancelamento manuais pelo FPP (Parte 11) e a tela do FPP para ver pedidos |
| 2026-12-05 | Parte 11 (estudante → academia e academia → Spuri: marcação manual, atribuição manual de módulo, duplicidade e idempotência; front-end com botão e tela do FPP) | 143 (back) · 47 (front) | ver o texto do commit da Tarefa 143 | Migration 152. **API 7.0.0 (MAJOR)**: `motivo` passa a ser obrigatório e `observacao` sai das rotas de pagamento externo. Pacotes de SMS e recibo ficam com as Partes 23 e 12. Validado com PostgreSQL 16 (suíte completa do back-end verde; front-end com `tsc` e `eslint`) |
| 2026-12-05 | Fase 6 (antigas Partes 13 a 20) transferida para o `Plano de Atualizações 2.md` (Partes 2 a 9 de lá); Parte 24 e referências ajustadas | — | — | Só plano. As Partes 21 a 28 mantêm o número. Na antiga Parte 14, o cabeçalho dizia "Depende de: 2, 11" e a tabela "2, 13": prevaleceu a tabela (13). Idem na antiga Parte 18 ("8, 11" × "8, 13") |
| 2026-12-06 | Parte 2B, entrega 2B-2 (credenciais fora do ledger: `credenciais_conta`, gancho de transação no repositório, eventos de criação sem hash, 9 tipos de evento convertidos, leituras migradas, troca forçada da senha do FPP); nova Parte 29 | 144 (back) | ver o texto do commit da Tarefa 144 | Migration 153. API 7.0.1 (PATCH). Sem mudança no front-end. `main` @ `19f6b9c`. Falta da 2B: 2B-4 e 2B-5 (e a comunicação, na Parte 21). Validado com Go 1.22.2 e PostgreSQL 16.15; o CI confirma com Go 1.24.12 |
| 2026-12-08 | Parte 2B, entrega 2B-4 (administradores, secretários, professores, encarregados e academias fora do ledger; agregado próprio `AnoLetivoAcademia` e projeção `anos_letivos_academia`; deleções lendo as duas fontes); Parte 29 (`CLAUDE.md` do back-end e do front-end; erro `null.length` da página de assinatura) | 145 (back) · 49 (front) | ver o texto do commit da Tarefa 145 | Migration 154. **API 7.0.2 (PATCH)**. Provadas com revert: gravação em tabela sem evento no ledger, auditoria na mesma transação, atomicidade, efeitos entre ledger e tabelas, migration sobre dados reais. O portão da 2B-0 passa a exigir `omitido = 0`. |
| 2026-12-09 | Parte 2B, entrega 2B-5 (cadastro do estudante fora do ledger: `estudante_cadastro`, evento de criação só com identidade e vínculo, `DadosPessoaisAtualizados` e `TelefoneEncarregadoAlterado` convertidos, leituras migradas); front-end: módulo Auditoria na landing, seção "Porquê o Spuri" no FAQ, Instagram, textos sem detalhe da tecnologia, cadastro público de instituição desabilitado | 146 (back) · 50 (front) | ver o texto do commit da Tarefa 146 | Migration 155. **API 7.0.3 (PATCH)**. Provadas com revert: criação sem contato no ledger, atomicidade evento + cadastro, contato sem evento, `Rebuild` preservando o contato, migration sobre dados reais, replay de evento antigo. A rota pública de cadastro de academia segue aberta no back-end (decisão). A 2B fica feita, exceto a 2B-3 (condicional). |
| 2026-12-12 | Parte 12 (Facturação com Ulemo: credenciais cifradas por emissor, FR/RC automático no pagamento confirmado, factura, nota de crédito, reemissão segura com verificação de falha incerta, e-mail ao endereço verificado, cópia no Mega, fila sem polling); front-end: página `/facturacao`, recibo e factura no detalhe do pagamento | 147 (back) · 51 (front) | ver o texto do commit da Tarefa 147 | Migration 156. **API 7.1.0 (MINOR)**. Ulemo simulado do contrato (`ulemosim`): o Ulemo não tem ambiente de testes. Provadas com revert: comprovativo único em simultâneo, nunca reenviar às cegas, nota de crédito sem passar do original, módulo inativo sem recibo, isolamento entre emissores, imutabilidade, gancho do pagamento. **Pendente:** responder às 14 perguntas (FR sem factura, NIF de consumidor final, isenção do ensino, IVA dos módulos) e acompanhar a primeira emissão real |
| 2026-12-17 | — | 148 a 150 | 52 e 53 | Sincronização com o `main`: tarefas do Plano 2, sem Parte deste plano fechada. API em 7.4.0. Ver o `Plano de Atualizações 2.md` |
| 2026-12-19 | Parte 28 (reenvio de credenciais de secretário, professor e encarregado; tela do encarregado fica na Parte 15 do Plano 2) | 152 (back) · 55 (front) | ver o texto do commit da Tarefa 152 | API 7.6.0 (MINOR, só rotas novas). Secretário por e-mail quando tem e-mail; academia do educando lida do ledger. Na mesma tarefa, Parte 30 do Plano 2. Sem migration |
| 2026-12-25 | Parte 21 (núcleo de notificações: fila idempotente, histórico, SMS por academia, tarefas agendadas, limites; remetentes e mensagens em CRUD; correção da senha temporária gravada no histórico) e Parte 22 sem o login suspeito (avisos de segurança, verificação de telefone, recuperação por SMS, troca de contacto confirmada no antigo) | 160 e 161 (back) · 65 e 66 (front) | ver o texto do commit | API 12.0.0; migrations 167 e 168. **Decisões a confirmar:** o código no contacto antigo só é exigido quando ele está verificado; estudante do nível escolar não verifica o próprio telefone; administrador não recupera por SMS; SMS do 2FA não foi criado |
| 2026-12-28 | Partes 23, 24 e 25 (pacotes de SMS para academias e Spuri; resumo semanal único de notas e faltas, sem SMS; avisos financeiros e de serviços) e Parte 22 marcada como implementada (login suspeito descartado) | 164 (back) · 69 (front) | ver o texto do commit da Tarefa 164 | API 15.0.0; migration 169. Recibo e factura por e-mail ficam para a Parte 19 do Plano 2. **Decisões a confirmar:** SMS de segurança do Spuri sai mesmo sem cota; o limite de faltas também deixou de ter SMS; consumo por segmento |
| 2027-01-02 | Plano: Parte 12 (revisão: só FR e NC, Distribuidor IBA) e Parte 25 (evento 30), perguntas ao Ulemo atualizadas; Partes 2 e 3 novas no Plano 3 (só plano) | — | — | Sem código, API nem migration. Base: `612ad29` e `91532d0`. A documentação do Ulemo no repositório é a de 12/06/2026 |
| 2027-01-02 | Parte 27 (agendado, regras da instituição e do Spuri; faltam os gatilhos por evento) | 170 (back) · 75 (front) | 18.1.0 | 173 |

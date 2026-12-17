# Plano de Atualizações 2 — Módulo Comunidade e Gestão acadêmica

Atualizado em 2026-12-06. Este plano reúne **tudo sobre o módulo Comunidade e seus recursos** (Parte 1) e a **Gestão acadêmica** (Partes 2 a 9), que veio do plano principal em 2026-12-05 (eram as Partes 13 a 20 da Fase 6), e a **Parte 10**, um complemento da Parte 11 do plano principal (pagamento manual) que deve ser feito logo depois da Parte 1. O resto das atualizações está em `Plano de Atualizações 1.md` (o "plano principal"). Aqui as partes têm numeração própria; as partes do plano principal são sempre citadas como "Parte N do plano principal".

Só análise e planejamento, com uma exceção: a **Parte 5** (grupos do 4º ano de cursos técnicos, antiga 16) já tem itens implementados (Tarefas 116, 117 e 134).

---

## Como usar este plano

- Valem as **regras 1 a 17 do plano principal** ("Regras que valem para todas as partes"), em especial: o back-end decide (regra 1), todo recurso declara o módulo que o protege (regra 11), o preço por número de estudantes conta só estudantes ativos vinculados à academia (regra 15) e a persistência segue a regra 17 (os eventos da Comunidade ficam em CRUD, não em event sourcing).
- Tarefas, enumeração, documentos de tarefa, ordem de deploy e atualização deste arquivo seguem o mesmo método do plano principal ("Como acompanhar o andamento").
- **(sugestão)** = regra acrescentada por mim para fechar lacuna; pode ser cortada. **(a confirmar)** = decisão pendente.

---

## Visão geral

| Parte | O que é | Depende de | Estado | Tarefa |
|---|---|---|---|---|
| 1 | Módulo Comunidade: Eventos | Partes 4 e 9 do plano principal | Pendente | |
| 10 | Complemento da Parte 11 do plano principal: bloquear a data de início na atribuição manual (só front-end). **Segunda a fazer** | Parte 11 do plano principal (Tarefas 143 e 47) | Pendente | |
| 2 | Notas e faltas só por professores + recálculo da avaliação final *(antiga 13)* | Parte 4 do plano principal | Pendente | |
| 3 | Avaliação final do ensino superior fixa no código *(antiga 14)* | Parte 2 do plano principal; Parte 2 deste plano | Pendente | |
| 4 | Horários das turmas *(antiga 15)* | Parte 4 do plano principal | Pendente | |
| 5 | Grupos do 4º ano de cursos técnicos *(antiga 16)* | Parte 4 e 2B (2B-1 feita) do plano principal | Parcial | |
| 6 | Material de apoio *(antiga 17)* | Partes 4 e 9 do plano principal | Pendente | |
| 7 | Refazer matrícula *(antiga 18)* | Parte 8 do plano principal; Parte 2 deste plano | Pendente | |
| 8 | Sumários sequenciais *(antiga 19)* | Parte 4 e 2B (2B-1 feita) do plano principal | Pendente | |
| 9 | Documento de identificação alternativo: passaporte *(antiga 20)* | Partes 4 e 5 e 2B-5 do plano principal | Pendente | |
| 11 | Remoção total do suporte a upload e armazenamento de documento do NIF (o NIF fica só como código no campo) | Tarefas 149 e 150 (back-end) e 53 (front-end) | Pendente | |
| 12 | Revisão das regras de anulação, cancelamento e afins de cobrança pela academia e pelo secretário | Tarefa 53 (front-end desativou os botões) | Pendente | |
| 13 | Pendências da Tarefa 53 (front-end): revisão visual, modais que sobraram, ajustes de tela e testes automatizados | Tarefa 53 | Pendente | |

**Partes 11 e 12 (criadas em 2026-12-14, fora da ordem das outras):** a Parte 11 depende só das Tarefas 149, 150 e 53; a Parte 12 depende da Tarefa 53 e de decisão do dono do produto sobre as regras; a Parte 13 reúne o que ficou pendente na Tarefa 53.

**Ordem dentro deste plano:** a **Parte 10** é a segunda a fazer, logo depois da Parte 1 (não depende de nenhuma das outras e só mexe no front-end). A Parte 3 e a Parte 7 esperam a Parte 2; a Parte 9 espera a 2B-5 do plano principal (a correção do encarregado, dentro dela, não espera). As demais não dependem uma da outra e podem andar em paralelo, uma tarefa de cada vez nos arquivos disputados (`main.go`, `Documentação da API.md` e os dois planos). No plano principal, a Parte 24 depende da **Parte 2 deste plano**.

**Numeração:** estas partes foram as Partes 13 a 20 do plano principal (13→2, 14→3, 15→4, 16→5, 17→6, 18→7, 19→8, 20→9). A Parte 10 é nova, criada em 2026-12-06 com o número livre seguinte para não renumerar as outras. Tarefas e commits anteriores a 2026-12-05 citam os números antigos.

---

## Módulo Comunidade no catálogo

- **Id:** `comunidade`. É um **módulo independente**, como todo módulo: só depende da própria assinatura e nenhum outro módulo precisa estar ativo.
- **Recursos:** Eventos (Parte 1 deste plano); as demais funcionalidades ainda não estão definidas.
- **Preço e planos:** **a definir** (entrada que preciso de você). Sem plano contratável, o módulo fica inativo para todas as academias.
- **Catálogo:** quando este plano for executado, o módulo entra no catálogo da Parte 9 do plano principal, por código (módulos não são criados por administradores).
- **Bloqueio:** o mesmo dos outros módulos. Com `comunidade` inativo, o middleware do back-end bloqueia só as **ações** e a **consulta continua**; o front permite navegar e mostra o aviso (CTA) com o botão para a página de assinatura do módulo (Parte 9 do plano principal).

---

### Parte 1 — Módulo Comunidade: Eventos

**Estado:** Pendente · **Depende de:** Partes 4 e 9 do plano principal

**Já existe:** nada. Cuidado com o nome: o back-end já tem rotas `/eventos-estudante/:codigo` e `/eventos/:event_id`, que são **eventos de auditoria do ledger**. Os da Comunidade usam **`/comunidade/eventos`**.

**Regras**
- **Eventos** é a primeira funcionalidade do módulo.
- A academia e o secretário criam, editam, cancelam e **agendam** eventos: título, descrição, início e fim, local, **público-alvo** (todos, ou por tipo de usuário, nível, curso, turma) e estado (agendado, cancelado, realizado).
- Só vê quem é vinculado à academia **dentro do público-alvo**. Estudante do nível escolar: visível ao estudante e ao encarregado.
- Evento cancelado continua aparecendo como "cancelado"; mudança de data/hora marca "alterado"; o passado vira histórico só de leitura.
- Aviso por SMS (sugestão) usa a Parte 26 do plano principal e só aparece com o módulo Comunicação ativo (com cota de SMS). Avisos automáticos de evento aguardam o catálogo de notificações.
- Fora do escopo: confirmação de presença.

**Entregas**
- [ ] Módulo Comunidade (`comunidade`; rotas `/comunidade/...`) e permissões, declarando o módulo em todas as rotas
- [ ] Eventos: criar, editar, cancelar, agendar, público-alvo e visibilidade
- [ ] Front-end e Documentação da API

---

# Gestão acadêmica (vinda do plano principal)

### Parte 2 — Notas e faltas só por professores + recálculo da avaliação final   *(antiga Parte 13 do plano principal)*

**Estado:** Pendente · **Depende de:** Parte 4 do plano principal

**Já existe**
- Hoje **só a academia** lança e corrige (`/academia/notas-aluno`, `/faltas-aluno`, `PATCH` e rotas `/async`). O **secretário já está impedido** de lançar (rota `Negada` em `internal/permissoes/rotas.go`, Tarefa 130). O professor já tem **rotas próprias de consulta** (`/professor/*`), filtradas pelos vínculos turma + matéria, mas ainda **não lança** nada.
- [x] Configuração de limite de faltas e **reprovação por faltas** por academia (Tarefa 117).
- **A regra de recálculo NÃO está em vigor** (você pediu para verificar). Corrigir uma nota só dispara a avaliação final se **ainda não existir** avaliação gravada; registrar ou corrigir **faltas não dispara nada**; depois de gravada, a avaliação **nunca é recalculada** (documento da Tarefa 117 diz isso expressamente).
- [x] **Zerar por faltas só lê como 0; não altera a nota registrada** (verificado em `main` @ `ffc13e2`). O zero é aplicado num mapa em memória (`AplicarZeroPorFaltas`, em `internal/handlers/apoio/avaliacoes.go`, chamado por `CalcularResultadoMateriasAvaliacaoFinal`), montado a cada cálculo por um `SELECT` em `projection_notas`. A soma de faltas é só leitura. Só `Estudante.RegistrarNota` e `Estudante.CorrigirNota` escrevem em `projection_notas`, e só por ação explícita. O zero fica registrado no resultado (`notas_zeradas_por_faltas`), nunca na nota. **Falta um teste que prove isso:** hoje nenhum teste afirma que a nota registrada continua intacta.
- **Código morto da avaliação final manual:** `RegistrarAvaliacaoFinal`, `RegistrarAvaliacaoFinalBatch`, `RegistrarAvaliacaoFinalBatchAsync` e o tipo de job `registrar_avaliacao_final_batch` não têm rota nem worker (já apontado no item 3.1 do `Manual avaliacao final ensino superior.md`). O `RegistrarAvaliacaoFinal` calcula a nota sem aplicar a regra de faltas. **Decisão: eliminar, sem suporte a legado.**

**Registro de notas e faltas**
- Lançar, corrigir e remover: **só o professor vinculado** à turma+disciplina. Academia e secretário apenas consultam. Os caminhos de escrita da academia (inclusive `/async`) são removidos ou fechados.
- Cada nota/falta guarda **quem lançou**. Se o professor sai, a academia/secretário reatribui o vínculo e o novo professor passa a poder corrigir.

**Recálculo da avaliação final (a implementar)**
- Nota lançada ou corrigida → o resultado final é **recalculado**.
- Falta adicionada, alterada ou removida → recalcula **somente se a academia ativou a reprovação por faltas**.
- Só recalcula **enquanto o ano letivo do registro está em andamento** para a academia (`FinalizarAnoLetivoAcademia` ainda não aconteceu). Depois, o resultado fica fechado.
- Como o ledger é imutável, o recálculo grava um **novo evento** com valor anterior, novo valor e motivo. Dois professores ao mesmo tempo: o resultado reflete sempre os dados atuais.
- O recálculo **nunca grava nota**. A nota zerada por faltas continua sendo só leitura em memória: o evento de recálculo guarda o resultado novo e o motivo, e as notas registradas ficam como o professor lançou. Se as faltas deixarem de ultrapassar o limite, o recálculo volta a usar a nota original.

**Entregas**
- [ ] Rotas de professor para lançar/corrigir/remover notas e faltas (inclusive em lote)
- [ ] Escrita da academia/secretário nessas rotas removida
- [ ] Autor registrado em cada nota/falta
- [ ] Recálculo ao corrigir nota e ao mudar falta, dentro do ano letivo, com evento de histórico
- [ ] Testes: dentro e fora do período; falta com e sem reprovação por faltas
- [ ] Teste de integração: com o limite de faltas excedido, o cálculo usa 0, mas `projection_notas` (nota, version, event_id, valor_anterior) e a contagem de eventos `NotasRegistradas`/`NotaCorrigida` no `spuri_ledger` ficam idênticos antes e depois; ao subir o limite, o cálculo volta a usar a nota original. Provar o teste desfazendo a regra (fazer o cálculo gravar 0 e ver o teste cair)
- [ ] Mesmo teste depois do recálculo (faltas adicionadas, alteradas e removidas)
- [ ] Eliminar o código morto da avaliação final manual, sem substituto (sem rota 410, sem stub, sem alias): `RegistrarAvaliacaoFinal` e `validarNotasParaAprovacao` (`internal/handlers/avaliacoes/avaliacao_final_handler.go`); `RegistrarAvaliacaoFinalBatch` (`batch_handlers.go`, arquivo inteiro); `RegistrarAvaliacaoFinalBatchAsync` (`async_batch_handlers.go`, arquivo inteiro); `JobTypeRegistrarAvaliacaoFinalBatch` (`internal/jobs/job.go`); `getRegraAvaliacaoFinal` e `carregarNotasFormula` (`avaliacao_final_regras.go`). **Manter** o resto de `avaliacao_final_handler.go` (`ListarAvaliacoes`, `GetAvaliacoesFinaisEstudante`, `ListarAprovacoes`, `ListarReprovacoes` e os filtros), o método `Estudante.RegistrarAvaliacaoFinal` do agregado (o cálculo automático o usa) e os eventos antigos do ledger
- [ ] Prova de que nada mudou para quem usa a API depois da eliminação: lista de rotas registrada idêntica antes e depois; `go build`, `go vet` e `go test ./...` limpos
- [ ] Atualizar o `Manual avaliacao final ensino superior.md` (nota de auditoria no início, achado do código morto e item 3.1): marcar como removido
- [ ] Front-end: telas do professor; academia só consulta
- [ ] Documentação da API atualizada

---

### Parte 3 — Avaliação final do ensino superior fixa no código   *(antiga Parte 14 do plano principal)*

**Estado:** Pendente · **Depende de:** Parte 2 do plano principal e Parte 2 deste plano (antiga 13)

**Já existe:** o modelo do **escolar já é fixo** (`regraAvaliacaoFinalEscolarFixa`). O **superior é configurável** pela academia (`POST/PUT/DELETE /academia/avaliacao-final/regras` com fórmula, e `/academia/categorias-nota`); há um manual em `docs/`. O código morto do registro manual da avaliação final (`RegistrarAvaliacaoFinal` e afins) **sai na Parte 2 deste plano (antiga 13)**; aqui só sobram as rotas e a lógica de regras configuráveis (`avaliacao_final_regras.go`, incluindo `getRegraAvaliacaoFinalPorID`).

**Adiantado pela Tarefa 148 (back) e Tarefa 52 (front), fora do plano (urgência: demonstração gratuita a uma instituição de ensino superior):** o **novo modelo** já tem suporte. Cada instituição envia um **guia de avaliação final em PDF** (só leitura, versionado, tabela `guias_avaliacao_final`, rotas em `/academia/avaliacao-final/guia` e `/dominis/avaliacao-final/guias`; páginas "Avaliações Finais" e "Guias de avaliação final"), e o Guia de Configuração do superior **já não tem** os passos de categorias de nota e de regras. **Pendente para esta Parte (a próxima tarefa a implementar, junto da Parte 2):** remover **todo** o código da configuração por academia: rotas `POST/PUT/DELETE /academia/avaliacao-final/regras`, `GET /academia/avaliacao-final/regras`, `/academia/categorias-nota` (e as `async`), `avaliacao_final_regras.go`, os campos `categorias-superiores` e `regras-superiores` de `GET /academia/configuracao-status`, as permissões `avaliacoes.configurar` que só serviam a isso, as páginas `/configuracoes/regras-avaliacao-final` e `/configuracoes/categorias-nota` do front e o manual em `docs/`.

**Regras**
- A estrutura atual vira **só a base**: o contrato do que um mecanismo recebe e devolve. Deixa de ser configurável.
- Cada academia de ensino superior tem **seu mecanismo no código**, ligado à academia por identificador estável. Removem-se as rotas e telas de configuração do superior.
- Academia superior **sem mecanismo**: o recurso fica **desabilitado** e a avaliação final **não é calculada** (nunca um padrão silencioso). Enquanto uma academia de ensino superior estiver com o recurso desabilitado: (a) os **administradores** recebem **aviso** (alerta que persiste, não só uma vez, e a lista de academias superiores sem mecanismo fica visível a eles); (b) a **própria academia** é avisada de que o recurso está desabilitado, com texto genérico e **sem detalhes da tecnologia do Spuri** (ex.: "Avaliação final indisponível no momento"; regra 10).
- Como não há academias, **nada a reproduzir hoje**. Academia superior nova só tem avaliação final depois que o mecanismo dela for implementado e publicado (consequência de fixar tudo no código).
- O nível escolar não muda.

**Entregas**
- [ ] Contrato do mecanismo e registro por academia
- [ ] Rotas de configuração do superior removidas
- [ ] Aviso aos administradores e à academia (texto genérico) enquanto o recurso estiver desabilitado
- [ ] Front-end: telas de configuração removidas
- [ ] Documentação da API atualizada

**Como entra cada academia:** sempre que uma instituição de ensino superior for integrada, **você entrega as regras de avaliação dela** e isso habilita o recurso (cada mecanismo é uma tarefa pequena). Não há entrada pendente agora.

---

### Parte 4 — Horários das turmas   *(antiga Parte 15 do plano principal)*

**Estado:** Pendente · **Depende de:** Parte 4 do plano principal

**Já existe:** nada (os "sumários de aula" da Tarefa 75 são outra coisa).

**Regras**
- O horário é uma lista de aulas: turma, disciplina, professor, dia da semana, hora de início e fim (sala opcional).
- O professor vem do vínculo turma+disciplina (Parte 4 do plano principal); não se agenda aula sem professor vinculado.
- **Conflito bloqueia salvar:** mesma turma com duas aulas ao mesmo tempo; mesmo professor em duas turmas ao mesmo tempo; mesma sala, se usada.
- Pertence ao período letivo da turma. Se o professor do vínculo muda, as aulas passam ao novo e os conflitos são revalidados.
- **Gerencia:** academia e secretário. **Vê:** professor (o seu), estudante e encarregado (o da turma), academia e secretário (todos). Módulo Gestão Académica (`gestao_academica`).

**Entregas**
- [ ] Modelo, regras de conflito e rotas
- [ ] Visões por perfil
- [ ] Front-end: montagem e consulta do horário
- [ ] Documentação da API atualizada

---

### Parte 5 — Grupos do 4º ano de cursos técnicos   *(antiga Parte 16 do plano principal)*

**Estado:** Parcial · **Depende de:** Parte 4 e 2B (2B-1, feita na Tarefa 134) do plano principal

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

### Parte 6 — Material de apoio   *(antiga Parte 17 do plano principal)*

**Estado:** Pendente · **Depende de:** Partes 4 e 9 do plano principal

**Já existe:** nada de material de apoio. Há camada de armazenamento (`internal/storage`, Mega ou local) e padrões de upload/download autenticado para reaproveitar.

**Regras**
- Tipos: **PDF, JPG e documentos do pacote Office** (Word, Excel, PowerPoint). Confere a extensão **e** o conteúdo real; outros são recusados.
- Limite por arquivo e cota por academia, ajustáveis na Parte 3 do plano principal (sugestão).
- Caminho montado **só por identificadores internos**, nome do arquivo higienizado (impede acessar outras pastas). Cada academia só enxerga a sua pasta.

| Nível | Caminho (dentro do diretório da academia) |
|---|---|
| Primário e Iº Ciclo | `/Material de Apoio/{N_ano_fundamental}/{identificador da matéria}/` |
| Ensino Médio | `/Material de Apoio/{identificador do curso}/{N_ano_medio}/{identificador da matéria}/` |
| Ensino Superior | `/Material de Apoio/{identificador do curso}/{identificador da matéria}/` |

- **Envia e remove:** academia, secretário e professor da disciplina, só na sua matéria (sugestão). **Baixa:** estudantes matriculados naquele ano/curso/matéria (o ano atual), seus encarregados, o professor da disciplina, academia e secretário.
- Download sempre pela API com verificação de acesso; sem link público permanente. Com o módulo Gestão Académica inativo: só consultar e baixar (Parte 9 do plano principal).

**Entregas**
- [ ] Upload com validação de tipo e conteúdo
- [ ] Estrutura de pastas por nível e controle de acesso
- [ ] Download autenticado
- [ ] Front-end e Documentação da API

---

### Parte 7 — Refazer matrícula   *(antiga Parte 18 do plano principal)*

**Estado:** Pendente · **Depende de:** Parte 8 do plano principal e Parte 2 deste plano (antiga 13)

**Já existe:** não há rota dedicada para corrigir nível, ano ou curso da matrícula de um estudante (a Tarefa 94 só valida dependências ao trocar o nível escolar da academia).

**Regras**
- **Quem:** academia e secretário, só estudantes da própria academia; exige **motivo** e fica na auditoria.
- Mesma pessoa e mesma conta (credenciais não mudam). Muda a matrícula: nível, ano, curso e turma. Refazer para a mesma situação é recusado.
- A matrícula antiga fica no histórico como **"refeita"**, nunca apagada.
- **Cobranças não pagas** da antiga são canceladas e **recalculadas** pelo preço da nova (Parte 8 do plano principal). **Cobranças pagas** não são apagadas nem devolvidas pelo sistema; a academia é avisada da diferença (a confirmar).
- **Notas e faltas** da matrícula errada ficam no histórico dela; a avaliação final antiga fica "anulada" e a nova começa do zero (a confirmar).
- Sai da turma e do grupo antigos. Horário e material de apoio seguem sozinhos a nova matrícula. O acesso do encarregado segue o novo nível (Parte 4 do plano principal).

**Entregas**
- [ ] Rota e agregado de refazer matrícula, com motivo e histórico
- [ ] Efeitos em cobranças, notas/faltas, turma e grupo
- [ ] Front-end e Documentação da API

---

### Parte 8 — Sumários sequenciais   *(antiga Parte 19 do plano principal)*

**Estado:** Pendente · **Depende de:** Parte 4 e 2B (2B-1, feita na Tarefa 134) do plano principal

**Já existe (Tarefa 75; `internal/handlers/sumarios`; CRUD desde a Tarefa 134, em `internal/cadastros`):** o sumário pertence a uma academia e tem título, descrição, período, ano acadêmico, nível, curso (opcional) e **matéria**. **Não tem número de ordem**; a auditoria registra criado, dados atualizados e deletado. A tarefa confere como a listagem ordena hoje.

**Regras**
- Os sumários de uma **disciplina** (matéria) passam a poder ser **sequenciais**: cada um tem um **número de ordem** (1, 2, 3...) que define a ordem em que a matéria é dada. A sequência vale por (academia, matéria, curso quando houver, nível, ano acadêmico, período), a mesma chave que o sumário já usa (interpretação adotada).
- A sequência é **opcional** por disciplina; sem ela, o comportamento atual continua (a confirmar).
- Quem define e reordena: **só academia e secretário** (o secretário, com a permissão `sumarios.gerir` do catálogo da Parte 4 do plano principal, que a academia concede). **O professor não gerencia sumários**: só os visualiza, na ordem.
- Numeração **sem lacunas e sem repetição**. O sumário novo nasce no fim (próximo número) ou numa posição escolhida, empurrando os seguintes.
- **Reordenar** = mover um sumário para outra posição, renumerando os afetados **numa só operação**. Duas pessoas ao mesmo tempo nunca geram número repetido (guarda de versão).
- Remover um sumário faz os seguintes subirem uma posição (a confirmar). O removido continua no histórico (regra 7).
- **Persistência (Parte 2B do plano principal, regra 17):** o sumário já é CRUD (Tarefa 134). O número de ordem é uma coluna da tabela do sumário, e cada criação com posição, reordenação e remoção grava um registro de histórico (ordem anterior, nova e autor) na mesma transação.
- Estudantes, encarregados e professores veem os sumários **na ordem**. Módulo Gestão Académica (`gestao_academica`).

**Entregas**
- [ ] Número de ordem na tabela do sumário, com unicidade por escopo (migration que roda do zero)
- [ ] Criar com posição, reordenar e remover renumerando, com registro de histórico
- [ ] Listagens ordenadas pela sequência
- [ ] Testes: sem lacuna e sem repetição, concorrência e histórico
- [ ] Front-end: ordenar (arrastar) e exibir a sequência
- [ ] Documentação da API atualizada

---

### Parte 9 — Documento de identificação alternativo: passaporte   *(antiga Parte 20 do plano principal)*

**Estado:** Pendente · **Depende de:** Partes 4 e 5 e 2B (2B-5) do plano principal

**Persistência (2B-5):** o passaporte e o BI são dados críticos do estudante e ficam em event sourcing; o arquivo e os metadados do documento ficam no cadastro, em CRUD. Por isso a Parte 9 deste plano (antiga 20) começa depois da 2B-5, que separa o cadastro do estudante.

Fica **fora das Partes 4 e 5 do plano principal de propósito**: elas estão em implementação em outro chat; esta só começa depois de ambas.

**Já existe:** o cadastro do estudante guarda o **BI do estudante** (`bilhete_identidade`) e o **BI do encarregado** (`bilhete_identidade_encarregado`), cada um com o arquivo do documento (`bi_estudante`, `bi_encarregado`). As regras estão em `internal/domain/aggregates/documentos_matricula.go`: o BI é obrigatório no ensino superior e o número exige o arquivo. A Parte 4 do plano principal criou a conta do encarregado (código `EN`, identificado por telefone), mas o **BI do encarregado continuou nos documentos de matrícula do estudante**, não na conta dele.

**Regras**
- O cadastro passa a aceitar **passaporte** no lugar do BI, para o **estudante** e para o **encarregado**. São dois dados, como no BI: um campo para o **número do passaporte** e o armazenamento do **documento em PDF**. Número sem documento, ou o contrário, é recusado, como no BI.
- O passaporte é **o único documento equivalente** ao BI: nenhum outro (cartão de residente etc.) o substitui.
- **A academia ativa ou desativa** a aceitação do passaporte, numa configuração da própria academia. **Padrão: ativada.** Desativada, cadastros novos e edições que passem a usar passaporte são recusados com mensagem clara; os **cadastros já feitos com passaporte continuam válidos** (nada é invalidado, regra 7).
- **Achar encarregado já existente (correção da Parte 5 do plano principal):** a Parte 5 do plano principal foi implementada identificando por telefone ou e-mail. Aqui passa a ser pelo **bilhete de identidade do encarregado** e, com o passaporte, também pelo **código do passaporte** (confirmado por você). O BI do encarregado **fica na conta do encarregado** (decidido em 2026-11-28; ver a correção urgente abaixo).
- Cada pessoa tem **BI ou passaporte**, nunca os dois no mesmo papel (sugestão). Onde hoje se exige BI (ex.: ensino superior), o passaporte cumpre a exigência.
- Validação de formato do código: mínima, para não recusar passaporte estrangeiro válido (sugestão). A unicidade segue o que o BI já faz hoje; a tarefa confere.
- Vale em todo lugar onde o BI aparece: cadastro individual e em lote (`/academia/estudante/register`), edição, lista de documentos faltantes, consulta e detalhes.

**Correção urgente (2026-11-28): os documentos do encarregado ficam na conta do encarregado**
- **O defeito** (verificado em `main` @ `452b3e3`): o BI do encarregado (`bilhete_identidade_encarregado` e o arquivo `bi_encarregado`) continua nos documentos de matrícula **do estudante** (`documentos_matricula.go`, projeção do estudante, `matricula_validation.go`), e `GET /academia/encarregados/buscar` acha o encarregado só por telefone ou e-mail. Como um encarregado pode ter **mais de um educando**, os documentos dele ficam, na prática, **no primeiro estudante cadastrado** com ele; um segundo educando procura os dados do encarregado nos dados de outro estudante, e o BI se repete (ou diverge) a cada educando.
- **Ponto de referência = a conta do encarregado** (código `EN`). O **número do BI ou do passaporte e o PDF** pertencem à conta do encarregado, **uma vez só**, não importa quantos educandos ele tenha. Todo estudante chega aos dados do encarregado **pela relação estudante → conta do encarregado**, nunca pelos documentos de outro estudante.
- **Sem repetição:** cadastrar um novo educando com um encarregado que já existe (achado por BI, passaporte ou telefone) **reaproveita a conta e os documentos** dele: não se pede nem se guarda o BI de novo. Se o cadastro trouxer um número diferente do guardado, **não sobrescreve em silêncio**: recusa com mensagem clara, e a troca do número e do arquivo se faz **na conta do encarregado** (por ele ou pela academia, auditada), nunca por um cadastro de estudante.
- **O que sai do estudante:** `bilhete_identidade_encarregado`, `bi_encarregado` e o passaporte do encarregado deixam de existir nos documentos de matrícula do estudante (e na lista de documentos faltantes dele); a exigência "encarregado com documento" passa a ser lida da conta do encarregado. Sem academias, **sem migração de dados e sem legado** (mesmo critério da Parte 1 do plano principal).
- **Urgência e ordem:** esta correção é uma **tarefa própria, antes das demais entregas da Parte 9 deste plano (antiga 20)** e **sem esperar a 2B-5** (depende só das Partes 4 e 5 do plano principal, já implementadas); o formato final de persistência (CRUD ou event sourcing) segue o que a 2B-5 e a 2B-4 decidirem para a conta de pessoa. Mudança incompatível na API (campos do encarregado saem do cadastro e da consulta do estudante e passam a vir da conta): **MAJOR**.

**Entregas**
- [ ] **Urgente:** documentos do encarregado (BI e arquivo) na conta do encarregado; saem dos documentos do estudante; busca do encarregado por BI; sem repetição entre educandos; testes com encarregado de dois educandos (segundo cadastro reaproveita, divergência recusada); front-end e documentação da API
- [ ] Número e documento em PDF do passaporte para estudante e encarregado (migration, agregado, eventos, projeção)
- [ ] Achar o encarregado já existente pelo BI e pelo passaporte (correção da Parte 5 do plano principal)
- [ ] `documentos_matricula` aceitando BI ou passaporte
- [ ] Configuração "aceitar passaporte" por academia (padrão ativada), com auditoria
- [ ] Cadastro individual e em lote, edição e consulta
- [ ] Front-end: escolha BI/passaporte nos formulários e chave na configuração da academia
- [ ] Testes (academia com a opção ligada e desligada; cadastro antigo continua válido) e Documentação da API atualizada

---

---

### Parte 10 — Complemento da Parte 11 do plano principal: bloquear a data de início na atribuição manual (só front-end)

**Estado:** Pendente · **Depende de:** Parte 11 do plano principal (Tarefas 143 e 47). **Prioridade:** logo depois da Parte 1; não depende de nenhuma das Partes 2 a 9.

Hoje a tela `/configuracoes/pagamentos-manuais` deixa o campo "Data de início" sempre editável. O servidor já recusa a data quando a academia tem plano pago em curso do módulo (409 `periodo_pago_em_curso`), mas só depois de o FPP clicar em "Enviar código". O ajuste faz o front-end avisar antes.

- Ao preencher o código da academia, a tela consulta os módulos dela (`GET /admin/academias/:codigo/modulos`, que já existe).
- Se a academia já tem **plano pago em vigor do módulo escolhido**, o campo "Data de início" fica **desativado e vazio**, com a frase "Esta academia já tem este módulo em vigor até DD/MM/AAAA; a renovação começa nessa data".
- Ao trocar de módulo, a verificação é refeita, porque cada módulo tem os seus períodos.
- **Demonstração gratuita** em curso não bloqueia o campo (o servidor também não a trata como plano pago).
- O campo ganha `min` de 30 dias atrás (hoje só tem `max` igual a hoje) e o front-end valida o intervalo antes de enviar.
- Se a consulta dos módulos falhar, o campo continua editável e o servidor decide (o front-end sozinho não é segurança).

**Fora de escopo:** qualquer mudança no back-end (as regras de `data_inicio` ficam como na Tarefa 143), aceitar data futura e alterar a janela de 30 dias.

**Entregas**
- [ ] Consulta dos módulos da academia na tela do FPP e desativação do campo "Data de início" com a frase
- [ ] `min` e validação do intervalo da data no front-end
- [ ] Teste do comportamento: com plano pago em curso o campo fica desativado; com demonstração ou sem período fica editável; troca de módulo refaz a verificação

---

### Parte 11 — Remoção total do suporte a upload e armazenamento de documento do NIF

**Estado:** Pendente · **Depende de:** Tarefas 149 e 150 (back-end) e Tarefa 53 (front-end). **Pedido em 2026-12-14.**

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
- [ ] Levantamento final do que existe e relatório de PDFs guardados no armazenamento
- [ ] Decisão sobre os PDFs já guardados (**a confirmar**)
- [ ] Remoção no back-end (rotas, código, tabelas por migration nova) com os testes ajustados
- [ ] Remoção no front-end e na documentação
- [ ] Teste: cadastro de academia (FPP e independente) sem nenhum campo de documento; `nif` continua obrigatório e validado

---

### Parte 12 — Revisão das regras de anulação, cancelamento e afins de cobrança

**Estado:** Pendente · **Depende de:** Tarefa 53 (front-end). **Pedido em 2026-12-14.**

Estamos **revendo as melhores regras** para a academia ou o secretário **anular, cancelar e executar operações parecidas** sobre uma cobrança (hoje existem as rotas de anulação e de cancelamento no back-end). Enquanto não houver regra nova, o **front-end deixou os botões desativados** (sem clique) e mostra o aviso de que as regras estão em revisão (Tarefa 53). O back-end continua como está até esta parte.

**A decidir (a confirmar):** quem pode (academia, secretário com permissão, só administrador), em que situações e prazos, se exige motivo e aprovação, o que acontece com pagamento já recebido e com o recibo ou a factura já emitidos (Parte 12 do plano principal, Facturação), e o que fica registrado.

**Entregas**
- [ ] Definir as regras (**a confirmar** com o dono do produto)
- [ ] Ajustar o back-end às regras e decidir o destino das rotas atuais
- [ ] Reativar os botões no front-end conforme as regras e retirar o aviso de revisão
- [ ] Testes das regras novas (quem pode, quando pode, o que fica registrado)

---

### Parte 13 — Pendências da Tarefa 53 (front-end)

**Estado:** Pendente · **Depende de:** Tarefa 53 (front-end). **Registrada em 2026-12-14**, na entrega da Tarefa 53, que foi fechada antes de tudo estar completo por pedido do dono do produto ("entregue o que já foi feito, e o que falta deixe documentado"). O que **está** feito e validado está no documento da Tarefa 53; aqui está o que **falta ou não foi verificado**.

**O que não foi validado (nenhuma destas verificações foi possível no ambiente de desenvolvimento):**
- **Revisão visual em navegador** de todas as telas mexidas: espaçamentos, **modo escuro**, **celular**, e o comportamento da subtela (a página escondida volta com a rolagem certa?), da barra lateral por seções (recolhida, em hover e no celular) e do cartão de assinatura clicável. Só foram validados tipos, ESLint, o build de produção e testes de interface em jsdom (renderização e cliques dos componentes novos).
- **Fluxo ponta a ponta com o back-end real** (frontend falando com o servidor): só se conferiu que cada rota usada pelo frontend novo existe no servidor.

**O que falta fazer:**
- **Modais que sobraram.** Ficaram como modal só as **confirmações sem campo** ("tem certeza?") e as janelas de **progresso ou resultado** de operações em lote (cursos, matérias, turmas, academias) e de **consulta** (histórico de preços, membros de atividade). Decidir se alguma delas também deve virar subtela. Conferir também se há **formulário que usa outro tipo de janela** (por exemplo, um componente de terceiros) que o levantamento não pegou.
- **Cadastro de academia pelo FPP** (`AcademiaCadastroForm`): o telefone continua obrigatório no formulário embora o servidor o aceite vazio, e o campo do PDF continua lá (sai na Parte 11).
- **Estado "anexação do documento NIF pendente"** não aparece em tela nenhuma (decisão: a Parte 11 remove o documento); o servidor ainda devolve `documento_nif_status` até lá.
- **Botão "reenviar credenciais"** nas telas de estudante: na demonstração o servidor responde 403 e a tela mostra a mensagem de erro genérica; falta um aviso próprio apontando para Estudantes > Credenciais.
- **Cancelar pedido de módulo** (Assinatura) ficou **ativo**: foi entendido como o pedido da própria academia, não como "cobrança" de estudante. Confirmar com o dono do produto.
- **Secretários e professores:** o formulário de secretário ganhou subtela e caixas de seleção em cartão, mas **não foi reescrito** (só o seletor de permissões). Rever a tela inteira (ordem dos campos, mensagens).
- **Textos de ajuda e landing** que ainda falem de "cadastro público desabilitado" ou da demonstração antiga: varrer.
- **Testes automatizados no front-end:** o repositório não tem nenhum. Os testes de interface desta entrega rodaram fora do repositório. Adotar uma ferramenta (por exemplo, vitest com jsdom) e trazer para o repositório os testes de `BotaoVoltar`, `Subtela`, `SeletorDisciplinas`, `PermissoesPicker`, `CaixaDeSelecao` e das páginas de assinatura.
- **Back-end:** nenhum item novo. A Parte 11 (documento de NIF) e a Parte 12 (regras de cobrança) continuam pendentes.

**Entregas**
- [ ] Revisão visual completa (claro, escuro, celular) e correções
- [ ] Teste do frontend contra o back-end real nas telas novas
- [ ] Decisão e conversão dos modais restantes
- [ ] Itens de tela listados acima
- [ ] Testes automatizados no repositório

---

## O que ainda preciso receber

- **Preço e planos do módulo Comunidade.**
- **Parte 3 (antiga 14):** as regras de avaliação de cada instituição de ensino superior, **sempre que uma for integrada** (você as entrega no momento; nada pendente agora).
- **Duas confirmações sobre o provedor PayPay** (Parte 6 do plano principal, já implementada), detalhadas na seção seguinte: (1) se os pagamentos Express e Reference chegam sempre ao estado `TRADE_FINISHED`; (2) se o `seller_actual_amount` é o valor bruto pago ou já descontado das taxas.

## Dúvidas em aberto sobre o PayPay (Parte 6 do plano principal)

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

---

# Registro de andamento

Preencher a cada entrega.

| Data | Parte | Tarefa back | Tarefa front | Observação |
|---|---|---|---|---|
| 2026-11-22 | — | — | — | Plano criado: a Parte 28 (Módulo Comunidade: Eventos) do plano principal passou para cá. Só análise e planejamento |
| 2026-11-27 | — | — | — | Registadas aqui, por pedido, duas dúvidas em aberto sobre o PayPay (Parte 6 do plano principal), com hipóteses. Sem relação com o módulo Comunidade; sem alteração de código |
| 2026-12-05 | — | — | — | A **Fase 6 — Gestão acadêmica** do plano principal (antigas Partes 13 a 20) passou para cá como **Partes 2 a 9**, com as dependências reescritas ("do plano principal" / "deste plano"). Texto preservado; no cabeçalho das antigas Partes 14 e 18 a dependência "11" era engano de numeração e vale a da tabela (13, hoje Parte 2 deste plano). Só plano; sem alteração de código |
| 2026-12-06 | 10 (nova) | — | — | Criada a **Parte 10**, complemento da Parte 11 do plano principal: bloquear a "Data de início" na atribuição manual quando a academia já tem plano pago em curso. Só front-end, a fazer logo depois da Parte 1. Só plano; sem alteração de código |
| 2026-12-12 | 3 (adiantada em parte) | 148 | 52 | Urgência fora do plano (demonstração a uma instituição de ensino superior): guia de avaliação final em PDF no lugar dos passos de categorias e regras no Guia de Configuração; **a remoção do código da configuração por academia continua pendente na Parte 3** (nota na própria Parte). Também: demonstração com cadastro de estudantes e credenciais pendentes |
| 2026-12-14 | — | 149 | — | Fora do plano: professor por disciplina e vínculo de turma na gestão de turma; cadastro de academia por solicitação → aprovação; documento NIF opcional com estado pendente; encarregado mais velho que o estudante; guia de avaliação final em arquivo único. **A remoção da configuração de avaliação final (Parte 3) continua pendente.** |
| 2026-12-14 | — | 150 | 53 | Correção do cadastro independente de academia (quem pede define a senha, guardada só como hash), disciplina obrigatória, aprovações simultâneas e frontend completo (subtelas no lugar de modais, botão Voltar único, assinatura em subtelas, /modulos, sidebar por módulos, professor por disciplina, solicitações de cadastro). Partes 11, 12 e 13 criadas para o que ficou pendente. |
| | | | | |

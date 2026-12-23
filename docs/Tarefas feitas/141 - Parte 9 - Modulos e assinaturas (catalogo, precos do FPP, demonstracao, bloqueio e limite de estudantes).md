# (feito) Tarefa 141 — Parte 9: módulos e assinaturas — catálogo, preços do FPP, demonstração, bloqueio por módulo e limite de estudantes (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `4dcd597`
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** backend **primeiro**, frontend (Tarefa 45 do `rastreio-frontend`) logo a seguir. Esta tarefa é **incompatível** (API 6.0.0): toda ação passa a exigir o módulo ativo. O frontend atual continua a funcionar, mas mostra o erro genérico nas ações bloqueadas até a Tarefa 45 entrar. Antes de publicar, confirme que não há academia real em produção (ver "Cuidados no deploy").

---

## Contexto

Parte 9 do `Plano de Atualizações 1.md`: a academia passa a contratar **módulos** (Gestão Acadêmica, Finanças, Facturação, Comunicação, Serviços), cada um com o seu prazo. Esta tarefa entrega o que a Parte 9 pede **sem a cobrança**: o catálogo no código, os preços editáveis pelo FPP, o cálculo de preço por limite e de excedente, o limite de cadastro de estudantes, a demonstração gratuita de 15 dias, os períodos de assinatura (com a função de ativação idempotente), o bloqueio por módulo em todas as rotas, a lista de módulos ativos e as credenciais de secretário e professor por e-mail durante a demonstração. A **contratação por pagamento**, o excedente pago e a ativação por pagamento confirmado são a Parte 10 (Tarefa 142); o cancelamento e a ativação manual pelo FPP com código são a Parte 11.

## Decisões de design

1. **Catálogo no código, preços no banco.** Módulos, recursos, planos e prazos vivem em `internal/modulos/catalogo.go`. Só os 13 preços ficam na tabela `modulos_precos` (valores iniciais carregados na subida do servidor, sem sobrescrever o que já existe). Prazos: mês comercial de 30 dias (anual = 360); demonstração = 15 dias corridos.
2. **Períodos e excedentes em event sourcing (como o plano manda), preços em CRUD.** Três eventos novos no agregado `Financeiro` (`ModuloPeriodoAtivado`, `ModuloExcedenteAplicado`, `ModuloPeriodoCancelado`), tratados pela `FinanceiroProjection` (mesmo ledger e mesma reconstrução). Preços, versões, pedido pendente e reservas de vaga são tabelas CRUD, com a auditoria `auditoria_crud` na mesma transação (regras 17 e 18 da Parte 2B).
3. **Estado calculado pelas datas.** O módulo está ativo enquanto houver período não cancelado com `inicio ≤ agora < fim`. Desativar ao passar o fim não depende de job. Cache de 10 segundos por processo, nunca além do fim do período, invalidado na ativação e no cancelamento do mesmo processo.
4. **Bloqueio dentro do `AuthMiddleware`, depois da identidade efetiva**, consultando uma **tabela explícita de rotas** (`internal/modulos/rotas.go`), no molde de `permissoes/rotas.go`. Um teste percorre o router e falha se alguma rota não declarar módulo ou isenção, ou se houver declaração de rota inexistente. Consulta (GET/HEAD) passa; ação é recusada; ação em rota sem declaração é recusada (negar por padrão). Administradores e rotas isentas não são bloqueados.
5. **Limite de estudantes com reserva atómica de vaga.** A vaga é tomada antes de gravar o estudante, sob um *advisory lock* de transação por academia (funciona atrás do pooler da Neon), contando estudantes ativos + reservas ainda não refletidas na projeção. Vale para o cadastro individual e para cada item do lote; o lote que ultrapassa as vagas é recusado inteiro na pré-verificação.
6. **Ativação idempotente sem depender do repositório de agregados.** O `SaveWithAudit` acrescenta eventos a um agregado que já existe em vez de falhar, então a idempotência é garantida por: *advisory lock* da chave de pagamento + verificação do id determinístico do período no ledger. Repetir a mesma chave devolve o período já criado e não soma prazo.
7. **Renovar soma ao fim atual; plano pago substitui a demonstração do módulo.** O período novo começa quando o atual acaba (o limite novo vale a partir daí) e a demonstração do módulo é cancelada e substituída pelo período pago, que começa na hora.
8. **Alteração de preço com o código do 2FA.** Finalidade nova `alteracao_preco` no serviço de duas etapas (Tarefa 122). O pedido guarda `{chave, valor anterior, valor novo, motivo}` e só vira versão depois do código certo. O valor passa pelo validador monetário único da Parte 8. Cada alteração cria uma linha em `modulos_precos_versoes` (nunca apagada) e uma entrada na `auditoria_crud`. Os avisos (Evento 42 aos outros FPP, com o nome de quem alterou; Evento 43 às academias com o módulo contratado, sem o nome) saem só depois do commit.
9. **Preço congelado no período.** O período guarda preço fixo, preço unitário, valor e limite da contratação; o excedente usa o preço **congelado**, nunca o novo.
10. **Costura de teste (`modulos.EstadoParaTestes`).** Os testes de integração antigos do `cmd/server` agem como academia sem assinatura; um arquivo `_test.go` dá a eles todos os módulos ativos com limite alto, mantendo o bloqueio ligado. Os testes novos restauram o estado real. Mesmo padrão de `doisFatoresSenderFactory`; nunca é atribuída fora de arquivos de teste.

### Interpretações adotadas (reveja se alguma não for a sua)

- **Comunicação fica inativa até a Parte 23** (cota de SMS): `POST /comunicacao/mensagens` passa a ser recusado com `modulo_inativo`. Não existe cota ainda e o plano diz que o módulo só está ativo com cota.
- **Rotas isentas** (a decisão pode ser revista na tabela `internal/modulos/rotas.go`): dados e documentos da própria academia, solicitações de NIF, gestão de secretários e permissões (conta e acesso), `DELETE /estudante/conta`, `/jobs/*` (incluindo `retry-failed`), `/encarregado/*`, remetentes de SMS, webhooks, `/admin` e `/dominis`.
- **Recursos excluídos na demonstração:** `cadastro_estudantes` (`POST /academia/estudante/register`, `…/register/async`, `POST /estudantes/:codigo/credenciais/reenviar`) e `cadastro_encarregado` (`PUT /academia/estudante/:codigo/encarregado`). Como a demonstração tem limite 0, o recurso de estudantes já seria barrado pelo limite; fica declarado nos dois lugares.
- **Estudante ativo** = vínculo atual (`status` `ativo` ou `pendente_documentos`) e pelo menos um status por nível em `em_andamento`. O limite barra o **cadastro**, não a reativação nem a revinculação de quem já existe.
- **Demonstração:** só para academia **aprovada** (`status = ativo`), uma única vez por academia, Gestão Acadêmica e Finanças juntas; secretário não a ativa.
- **Credenciais na demonstração:** o `email` passa a ser **obrigatório** ao criar secretário ou professor (recusado antes de gravar), porque sem SMS o e-mail é o único canal.
- **Versão da API 6.0.0 (MAJOR)** pela regra do próprio documento: rota que passa a negar o que antes era permitido.

## O que foi atualizado e onde

**18 arquivos alterados + 18 novos** (12 de código, 5 de testes e este documento).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/150_modulos_assinaturas.sql` (**novo**) | — | Alarga a restrição de finalidades do 2FA (`alteracao_preco`); cria `modulos_precos`, `modulos_precos_versoes`, `modulos_precos_alteracoes`, `modulos_periodos` (índice único da demonstração por academia e módulo), `modulos_excedentes` e `cadastro_vagas_reservas` |
| `internal/modulos/catalogo.go` (**novo**) | `Catalogo`, `PrecosIniciais`, `PacotesSMS`, `DescricaoChave` | Módulos, planos, prazos, recursos excluídos pela demonstração e os 13 preços iniciais |
| `internal/modulos/calculo.go` (**novo**) | `ValorMensal`, `CotarPlano`, `MesesRestantes`, `CotarExcedente` | Funções puras de preço por limite (fixo até 1.000, unitário × N acima), meses restantes (dias ÷ 30, para cima) e excedente por módulo com preço congelado |
| `internal/modulos/rotas.go` (**novo**) | `tabelaRotas`, `RegraDaRota`, `RotasDeclaradas` | Declaração explícita de módulo/recurso/isenção das 322 rotas |
| `internal/modulos/servico.go` (**novo**) | `Estado`, `ReservarVaga`, `Ativar`, `AtivarDemonstracao`, `CancelarPeriodo`, `AplicarExcedente`, `ParaCliente`, `EstadoParaTestes` | Estado por datas com cache, limite e vagas, reserva atómica, ativação idempotente, demonstração, cancelamento e aplicação do excedente |
| `internal/modulos/precos.go` (**novo**) | `GarantirPrecosIniciais`, `RegistrarAlteracaoPendente`, `ConfirmarAlteracao`, `OutrosFPP`, `AcademiasComModuloContratado` | Preços vigentes, versões, pedido pendente, aplicação com auditoria e destinatários dos avisos |
| `internal/middleware/modulo_gate.go` (**novo**) | `aplicarModulo`, `CodigoAcademiaDoUsuario` | O bloqueio: consulta passa, ação exige módulo ativo e recurso permitido; resposta `403` com `code`, `modulo`, `pode_contratar` |
| `internal/middleware/auth.go` | `AuthMiddleware` (linha 302) | Chama `aplicarModulo` logo depois de `aplicarIdentidade` |
| `internal/handlers/assinaturas/assinaturas_handlers.go` (**novo**) | `ModulosAtivos`, `MinhaAssinatura`, `CotarPlano`, `CotarExcedente`, `AtivarDemonstracao`, `ListarPrecos`, `ListarVersoesPreco`, `SolicitarAlteracaoPreco`, `ConfirmarAlteracaoPreco`, `AssinaturaDaAcademiaAdmin` | Os handlers da seção 29 da documentação |
| `cmd/server/main.go` | linhas 142, 453, 653 e 837 | Carrega os preços iniciais depois das migrations; registra `GET /modulos/ativos`, as quatro rotas da academia e as cinco rotas de admin |
| `internal/permissoes/rotas.go` | bloco "Módulos e assinatura" (linha 261) | As quatro rotas da academia são reservadas; `GET /modulos/ativos` é livre para o secretário |
| `internal/handlers/estudantes/limite_estudantes.go` (**novo**) | `reservarVagaEstudante`, `verificarVagasDoLote`, `responderLimiteEstudantes` | Reserva de vaga e recusa `409` com `code: "limite_estudantes"` |
| `internal/handlers/estudantes/estudante_handlers.go` | cadastro por academia (linhas 126 e 432) | Reserva a vaga antes de gravar; libera se falhar; confirma depois de gravar |
| `internal/handlers/estudantes/batch_handlers.go` | dois pontos de enfileiramento (linha 55 e o seguinte) | Recusa o lote inteiro se ultrapassa as vagas |
| `internal/handlers/contas/contas_handlers.go` | `enviarCredenciais` (78), `exigirEmailNaDemonstracao` (101), criação de secretário (153) e de professor | Na demonstração, e-mail obrigatório e credenciais por e-mail; fora dela, SMS como antes |
| `internal/handlers/apoio/autenticacao.go` | `EnviarEmailCredenciais` (135), `EnviarCredenciaisEmail` (143) | Canal de e-mail das credenciais (só com `ENV=production`, falha nunca desfaz a criação) |
| `internal/handlers/apoio/dois_fatores_erros.go` (**novo**) | `ResponderErroDoisFatores` | Tradução dos erros do 2FA movida para o `apoio` (a regra de arquitetura só deixa o pacote de módulo importar o `apoio`) |
| `internal/handlers/autenticacao/dois_fatores_handlers.go` | `respondDoisFatoresError` (161) | Passa a delegar ao `apoio`; comportamento igual |
| `internal/services/dois_fatores_service.go` | constante e validação da finalidade (49) | Finalidade `alteracao_preco` |
| `internal/services/email_dois_fatores.go` | assunto e texto (58) | Texto do e-mail do código de alteração de preço |
| `internal/services/email_modulos.go` (**novo**) | `EnviarAvisoPrecoModuloAdmin`, `EnviarAvisoPrecoModuloAcademia`, `EnviarCredenciaisDemonstracao` | Eventos 42 e 43 e as credenciais por e-mail da demonstração |
| `internal/domain/aggregates/financeiro.go` | constantes (107) | Os três eventos de período |
| `internal/projections/financeiro_modulos.go` (**novo**) | `moduloPeriodoAtivado`, `moduloExcedenteAplicado`, `moduloPeriodoCancelado` | Aplicação idempotente dos eventos (o limite é recalculado, não somado às cegas) |
| `internal/projections/financeiro_projection.go` | `Handle` (349) e `Rebuild` (362) | Despacha os três eventos; o rebuild limpa `modulos_excedentes` e `modulos_periodos` |
| `internal/projections/tabelas_declaradas.go` | linha 90 | Declara as duas tabelas do ledger |
| `internal/db/safe_queries.go` | whitelist (123) | Os três eventos |
| `internal/db/politica_eventsourcing.go` | eventos aprovados (117) e `TabelasCRUD` (273) | Classifica os três eventos como prova e as quatro tabelas CRUD |
| `Dockerfile` | linha 50 | `LABEL version="6.0.0"` |
| `Documentação da API.md` | topo, tabela de versões (116) e nova seção 29 (9749) | Versão 6.0.0 e o contrato completo |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | Estado da Parte 9 e Registro de andamento | Marca o back-end da Parte 9 e registra a Tarefa 141 |
| `cmd/server/modulos_bloqueio_test.go`, `cmd/server/modulos_precos_test.go`, `cmd/server/zz_contorno_modulos_test.go`, `internal/modulos/calculo_test.go`, `internal/modulos/servico_integration_test.go` (**novos**) | — | Testes (ver Validação) |

### Contrato resumido (completo na seção 29 da `Documentação da API.md`)

| Rota | Quem | O que faz |
| --- | --- | --- |
| `GET /modulos/ativos` | qualquer perfil | Estado dos módulos da academia onde o usuário atua + `pode_contratar` + `em_demonstracao` |
| `GET /academia/modulos` | academia | Minha assinatura: limite, vagas, demonstração, estados, períodos e catálogo com preços |
| `GET /academia/modulos/cotacao` | academia | Preço de um plano ao preço vigente |
| `GET /academia/modulos/excedente/cotacao` | academia | Excedente com preços congelados |
| `POST /academia/modulos/demonstracao` | academia | 15 dias gratuitos, uma vez |
| `GET /admin/modulos/precos` e `/:chave/versoes` | FPP | Preços e histórico |
| `POST /admin/modulos/precos/alteracoes` e `/:id/confirmar` | FPP | Pedido com código por e-mail e confirmação |
| `GET /admin/academias/:codigo/modulos` | FPP | Assinatura de qualquer academia |

Erros novos: `403 modulo_inativo`, `403 recurso_indisponivel`, `403 rota_sem_modulo`, `409 limite_estudantes`, `409 demonstracao_ja_usada`, `409 sem_gestao_em_curso`, `409 preco_mudou`.

## Validação realizada

**Ambiente:** Go 1.24.13, PostgreSQL 16.15 (banco novo para cada suíte completa), `RUN_POSTGRES_INTEGRATION=1` e `SPURI_RUN_DB_INTEGRITY_TESTS=1`. Dependências resolvidas por um espelho local dos módulos (a rede do sandbox só alcança o GitHub); o `go.sum` do repositório **não** foi alterado nem é entregue.

**Baseline (`main` @ `4dcd597`, banco novo):** `go vet` limpo; 934 testes passam, 2 ignorados, 0 falhas; 30 pacotes `ok`.

**Com a mudança (banco novo):** `gofmt -l .` vazio; `go build ./...` e `go vet ./...` limpos; `go test ./... -count=1 -p 1`: **970 passam, 2 ignorados, 0 falhas; 30 pacotes `ok`** (+36 testes). Os 2 ignorados são os mesmos da baseline.

**Os testes novos, por regra:**

- *Preços (`calculo_test.go`):* um teste por preço do catálogo (os 13: valor inicial e efeito de alterá-lo na contratação), os dois exemplos do plano (contratação 360.000 + 90.000 e excedente 27.000; contratação 432.000 + 18.000 e excedente 33.000 com a Finanças já terminada), meses restantes, preço congelado, excedente sem Gestão paga, demonstração sem preço.
- *Serviço com PostgreSQL real (`servico_integration_test.go`):* ativação idempotente (3 repetições = 1 período e 1 evento no ledger), 8 ativações simultâneas = 1 evento, renovação soma ao fim atual, expiração pela data, demonstração uma só vez e exige academia aprovada, plano pago substitui a demonstração, 10 reservas simultâneas com 2 vagas = 2 passam e 8 são recusadas, vaga liberada e confirmada, finalizado/inativo/desvinculado liberam vaga, excedente soma uma vez, cancelamento, **replay do ledger reconstrói os mesmos períodos e excedentes** (aplicar duas vezes não muda nada).
- *Bloqueio pelo router real (`modulos_bloqueio_test.go`):* toda rota declara módulo; sem assinatura a consulta passa e a ação é recusada; cada módulo é independente; o secretário herda o módulo da academia e não vê o botão de contratar; a demonstração libera o resto e barra cadastro de estudante e de encarregado; expira pela data; limite individual e em lote (409 com as vagas); o excedente pago libera o cadastro; credenciais de secretário por e-mail na demonstração (sem SMS, e-mail obrigatório).
- *Preços pelo router real (`modulos_precos_test.go`):* só o FPP; pedidos inválidos (negativo, zero, 3 casas, acima do teto, motivo vazio, valor igual, chave desconhecida) não enviam código; código errado não altera; pedido de outro administrador não confirma; versão com valor anterior, novo, motivo e autor; auditoria; pedido não se reusa; Evento 42 só aos outros FPP com o nome, Evento 43 só às academias com o módulo e sem o nome; o excedente usa o preço congelado.
- *Repetibilidade:* os testes novos passam 3 vezes seguidas no mesmo banco.

**Regra desfeita → teste que falhou (ciclo reverter → falhar → restaurar):**

| Regra desfeita | Teste que falhou |
| --- | --- |
| Bloqueio desligado no `AuthMiddleware` | `TestModulosSemAssinaturaBloqueiaAcaoEPermiteConsulta`, `TestModulosDemonstracaoUmaVez…`, `TestModulosExpiramPelaData…` |
| Reserva de vaga sem o *advisory lock* | `TestLimiteDeCadastroAtomicoSobConcorrencia` |
| Ativação sem a verificação de idempotência | `TestAtivarIdempotenteECongelaPrecosELimite`, `TestAtivarConcorrenteGravaUmEventoSo` |
| Rota removida da tabela de módulos | `TestModulosTodaRotaDeclaraModuloOuIsencao` |
| Lote sem a pré-verificação de vagas | `TestModulosLimiteDeEstudantesIndividualELote` |

Depois de cada reversão o arquivo foi restaurado e a compilação conferida.

**Sem validar de ponta a ponta:** o envio real pelo Brevo (os testes capturam as mensagens por costura, como nos testes do 2FA) e o comportamento atrás do pooler da Neon (o *advisory lock* é de transação, que é o modo compatível, mas só foi provado em PostgreSQL direto).

## Falha antiga que não é desta tarefa

Rodar `go test ./cmd/server` **uma segunda vez no mesmo banco**, depois de uma suíte completa, falha em `TestHTTPIntegrationCorrigirNotaEFalta`, `TestIntegrationRebuildNotasEFaltasMantemRegistrosCorrigidos` e nos `TestFaltasPeriodo…`. Causa: `internal/db/repository_concurrency_test.go` grava no ledger compartilhado eventos `NotasRegistradas` com payload arbitrário, e o rebuild de notas depois falha neles. **Reproduzida em `main` puro (`4dcd597`), sem esta tarefa.** Em banco novo tudo passa. Os testes novos desta tarefa não dependem desse estado.

## Cuidados no deploy

- **Academias já cadastradas ficam sem módulo** até contratarem (Parte 10) ou usarem a demonstração. O plano diz que ainda não há academias reais em produção; **confirme** com `SELECT count(*) FROM projection_academias WHERE deleted_at IS NULL`. Se houver academias reais, avise antes de aplicar: é preciso dar-lhes um período manual (a ativação manual é a Parte 11).
- A API é MAJOR: aplique o backend e, logo a seguir, a Tarefa 45 do `rastreio-frontend`.
- O primeiro arranque grava os 13 preços iniciais (migration 150 já aplicada); se faltar a migration, o servidor não sobe (erro explícito).

## Como aplicar

1. **Confirme que a base não mudou:** `git fetch origin && git diff --stat 4dcd597 origin/main`. Vazio = pode substituir; se aparecer algum arquivo que esta tarefa também altera (principalmente `cmd/server/main.go`, `internal/db/safe_queries.go`, `internal/db/politica_eventsourcing.go`, `Documentação da API.md`, `Dockerfile` e o plano), não substitua e avise.
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos. Nenhum arquivo é apagado, movido ou renomeado.
3. **Verifique** (abaixo) e rode o bloco git.
4. **Marque como feito** (abaixo) quando os testes forem confirmados.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=postgres://… go test ./... -count=1 -p 1
```

Esperado: `gofmt` sem saída; `build` e `vet` limpos; `go test` com todos os pacotes `ok` (970 passam e 2 ignorados). Use um banco descartável novo (ver "Falha antiga").

## Fora de escopo

- **Cobrança e pagamento do módulo, ativação por pagamento confirmado, aumento de limite e excedente pago:** Parte 10 (Tarefa 142). A função de ativação idempotente e o cálculo do excedente já existem e estão testados.
- **Cancelamento e ativação manual pelo FPP com código, histórico de períodos para o FPP:** Parte 11.
- **Cota de SMS e compra de pacotes da Comunicação:** Parte 23. **Emissão de facturação:** Parte 14.
- **Telas do front** (Minha assinatura, aviso de módulo inativo, tela de preços do FPP): Tarefa 45 do `rastreio-frontend`.
- **Revinculação e reativação de estudantes** não passam pelo limite; **trabalhos assíncronos já criados** seguem até o fim mesmo que o módulo expire.
- Notificações de fim de período e de limite próximo (Parte 12, eventos de assinatura).

## Marcar como feito

1. `**Estado:** feito`, `(feito)` no título.
2. Secção **Resultado** no fim: um parágrafo curto do que foi efetivamente feito e qualquer desvio.
3. Mover para `docs/Tarefas feitas/`, mesmo nome.

## Checklist

- [x] Base conferida
- [x] Arquivos copiados (18 alterados, 18 novos); migration 150 sem conflito de número
- [x] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [x] `go test ./...` — todos `ok`
- [x] Contagem de academias em produção conferida
- [x] Estado trocado para **feito**, secção **Resultado** adicionada, documento movido para `docs/Tarefas feitas/`

## Resultado

Implementada e aplicada em `main` (commit `b81e4b1`): catálogo de módulos no código, preços do FPP com versões e código por e-mail, demonstração gratuita de 15 dias, bloqueio por módulo e limite de estudantes. Documento movido para "Tarefas feitas" na entrega da Tarefa 142 (Parte 10), a pedido, junto com o da Tarefa 45 do `rastreio-frontend`: a Parte 9 passa a constar como implementada no `Plano de Atualizações 1.md`. A cobrança e o pagamento do módulo, que esta tarefa deixou "ainda sem rota", vieram na Tarefa 142.

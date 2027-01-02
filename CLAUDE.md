# CLAUDE.md — `rastreio-backend` (Spuri)

> Fonte fixa para conferir se o código continua de acordo com o planejado. É lido em toda conversa e **vale mais do que a memória do chat**. Criado na Tarefa 145 (Parte 29 do Plano de Atualizações 1). **Atualize-o na mesma entrega** que mudar uma regra, um módulo, onde uma regra é aplicada ou o processo de entrega (a 29-1 acompanha cada conversão da 2B-4 e da 2B-5).

Como usar: **(1)** antes de mexer em qualquer coisa, leia a seção do módulo tocado (seção 5) e as regras transversais (seção 3); **(2)** depois de mexer, rode a validação (seção 9) e confira que **o teste que prova cada regra continua passando**; **(3)** se o código fizer algo que o plano não diz, **não invente a regra**: acrescente-a à lista "a confirmar" (seção 6).

---

## 1. Ordem de verdade (qual fonte vale quando divergem)

1. O **código** e os **testes** dizem o que o sistema faz hoje.
2. A **`Documentação da API.md`** (raiz) diz o contrato das rotas (versão no topo, seção 1.2).
3. Os **planos** (`docs/Planos de Atualização/Plano de Atualizações 1.md`, `…2.md` e `…3.md`, planos irmãos) dizem o que **deve** acontecer e o que ainda falta; as 20 regras transversais vivem no Plano 1.
4. Os **documentos de tarefa** (`docs/Tarefas feitas/`) dizem **por que** cada mudança foi feita e como foi validada.

Se o código faz algo que o plano não diz: vai para a seção 6. Se o código contradiz o plano: o plano vence, e a divergência é reportada ao usuário antes de qualquer correção.

## 2. Mapa do repositório

| Caminho | O que é |
| --- | --- |
| `cmd/server/main.go` | rotas, middlewares, registro de projeções e jobs; testes de ponta a ponta (`cmd/server/*_integration_test.go`) |
| `internal/db/` | cliente, ledger (`spuri_ledger`), `AggregateRepository`, **política de event sourcing** (`politica_eventsourcing.go`), whitelist (`safe_queries.go`), auditoria (`auditoria_crud.go`), credenciais (`credenciais_conta.go`) e o armazenamento em tabela dos agregados de conta (`crud_*.go`) |
| `internal/domain/aggregates/` | regras de domínio (estados, transições, validações). Os de event sourcing geram eventos; os de conta (Admin, Academia, Secretário, Professor, Encarregado) são **entidades de domínio gravadas em tabela** |
| `internal/projections/` | projeções reconstruíveis a partir do ledger e consultas (DTOs) |
| `internal/handlers/<modulo>/` | HTTP por módulo; `apoio/` tem helpers compartilhados; `testsupport/` tem semeadores de teste |
| `internal/handlers/finance/` | o financeiro inteiro (serviço, provedores, reconciliação **e** HTTP), um só pacote e a única base que outros módulos importam; `apoio` e `modulos` **não** o podem importar (`doc.go` explica os ciclos) |
| `internal/modulos/`, `internal/cadastros/` | módulos e assinaturas (com o contrato que trocam com o financeiro, `modulos/contrato_financeiro.go`), cadastros em CRUD (cursos, matérias, turmas, sumários, serviços…) |
| `internal/facturacao/` | Facturação com o Ulemo (Parte 12): cliente HTTP, pedidos, serviço, fila em memória sem polling, cópia no Mega, e-mail; `ulemosim/` é o Ulemo **simulado** dos testes. HTTP em `internal/handlers/facturacao/` |
| `internal/services/` | e-mail (Brevo), SMS (GoSMS; cliente Ziett sem uso no envio), 2FA, senha temporária, link de ativação, contato do estudante |
| `internal/notificacoes/` | núcleo de notificações (Parte 21): fila idempotente, SMS, tarefas agendadas, resumos, SMS por academia e avisos de segurança (Parte 22) |
| `internal/permissoes/`, `internal/middleware/`, `internal/sysconfig/` | catálogo de permissões do secretário, autenticação e sessão, configurações editáveis do sistema |
| `migrations/` | SQL numerado; **rodam do zero** em banco vazio |
| `docs/` | plano, tarefas, modelo de tarefa, depurações, integrações |

**Modelo híbrido (Parte 2B).** Event sourcing só no que é **prova de um fato** e base para reconstruir outros dados: dinheiro, nota, falta, avaliação final, **ano letivo**, identidade e trajetória do estudante. O resto é CRUD, com `auditoria_crud`. A lista aprovada está em `internal/db/politica_eventsourcing.go` e é imposta por teste (`PoliticaGuardaReprovaTipoNovoForaDaLista`). Hoje:

- **Em tabela, sem evento no ledger:** cursos, matérias, turmas, sumários, configuração de faltas, documentos extra, categorias de nota (tabela histórica, sem escrita), configuração do sistema, **credenciais** (`credenciais_conta`), **contato do estudante** (`estudante_cadastro`), **administradores** (`projection_admins`), **academias** (`projection_academias`), **secretários, professores e encarregados** com permissões e vínculos (`projection_contas_pessoa`, `projection_professor_vinculos`, `projection_encarregado_educandos`). Os nomes `projection_*` são **históricos**: são tabelas de registro, nunca reconstruídas (`db.TabelasCRUD`).
- **Em event sourcing:** identidade e trajetória do estudante (o **contato não**: vive em `estudante_cadastro`), notas, faltas, avaliação final, financeiro (cobranças, mensalidades, módulos e períodos), **`AnoLetivoAcademia`** (ID derivado do ID da academia), solicitações de edição e de NIF, serviços extras.
- **Como o agregado de conta é gravado** (2B-4): o handler continua fazendo `repository.Load(id, "Admin")`, chamando o comando e `SaveWithAudit`. O repositório (`db/crud_agregados.go`) lê a linha, aplica o efeito de cada comando como `UPDATE/INSERT` **na mesma transação** da auditoria e das credenciais, e **não escreve no ledger**. Os "eventos" levantados pelo agregado só descrevem o comando (viram a ação da auditoria). Eventos antigos seguem legíveis no ledger (o admin FPP real os tem).
- **Como o contato do estudante é gravado** (2B-5): o agregado `Estudante` segue decidindo as regras (telefones diferentes, e-mail bloqueado com 2FA), mas os comandos de contato registram uma `CadastroOp` em vez de levantar evento; o repositório (`db/estudante_cadastro.go`) as grava **na mesma transação** do evento, com a auditoria só com os **nomes** dos campos, e o `Load` preenche o contato (campos `json:"-"`). Leituras usam `db.JoinCadastroEstudante` (alias `cad`). `DadosPessoaisAtualizados` e `TelefoneEncarregadoAlterado` são tipos convertidos (só leitura); `EstudanteDocumentosCompletados` e `DadosAcademicosAtualizados` ficam em event sourcing.
- **Efeitos de eventos do ledger sobre tabelas** (`efeitosEmTabelaDoEventoTx`, mesma transação do evento): `EstudanteCriadoComVinculo` soma 1 em `total_estudantes` da academia; `EstudanteDeletado` encerra o vínculo do estudante com o encarregado (motivo `conta_do_estudante_excluida`) e audita.
- **Projeções reconstruíveis que restam:** `anos_letivos_academia`, `estudantes`, `estudante_vinculos`, `turmas` (só leitura), `solicitacoes_edicao_dados_estudante`, `notas`, `faltas`, `avaliacao_final`, financeiro, módulos. Rebuild: `POST /dominis/projections/rebuild/:name` (só `fpp`).

## 3. Regras transversais (resumo; o texto completo está em "Regras que valem para todas as partes" do Plano 1)

| # | Regra em uma frase | Onde é imposta / prova |
| --- | --- | --- |
| 1 | O back-end decide permissão, assinatura e preço; o front só mostra ou esconde | `PermissoesTodaRotaTemDecisaoParaOSecretario`, `ModulosTodaRotaDeclaraModuloOuIsencao` |
| 2 | Nenhuma academia acessa dados de outra | `Seguranca15IsolamentoEntreAcademiasAposTransferencia`, `Contas05SecretarioNaoAlcancaOutraAcademia…`, `IntegrationConsultarCobrancasEstudanteRejeitaOutroEstudante` |
| 3 | Dinheiro em Kwanza, calculado no servidor, `NUMERIC(14,2)`, validador único, nunca `==` | `ValidarValorMonetario`, `ChargeValidationRejectsInvalidMonetaryAmounts`, `AmountContractRoundingComparisonAndJSONRoundTrip`, `IntegrationMensalidadeRecusaValorInvalidoSemGravarNoLedger` |
| 4 | Datas no fuso de Luanda (UTC+1); plano = 30 dias | `MensalidadeAnoLetivoEMesesRespeitamPeriodosFixos` |
| 5 | Segredos criptografados, nunca devolvidos nem logados | `IntegrationConfiguracaoSistemaSegredoNuncaApareceEmLugarNenhum`, `SegurancaLogsNaoEscrevemSegredos`, `SanitizeNeverKeepsSecrets`, `EncryptionRoundTripAndNoFallbackKey` |
| 6 | Ação sensível é auditada (quem, quando, o quê) | ledger + `SaveWithAudit`; em tabela, `auditoria_crud` (`ComAuditoriaAlteracaoEAuditoriaEntramJuntas`) |
| 7 | Histórico nunca apagado: pagamentos, notas, documentos fiscais e matrículas são arquivados ou anulados | `IntegrationHandlersRemoverCredencialComCobrancaPendenteArquivaEAvisa`, `CorrigirNotaPreservaEventoOriginal` |
| 8 | Repetir uma operação não duplica cobrança, SMS, e-mail ou recibo | `IntegrationCriacoesSimultaneasGeramUmaSoCobranca`, `IntegrationAcceptWebhookIsIdempotent`, `PagamentoConfirmadoAtivaUmaVezSoComOPrecoCongeladoNoPedido`, guarda de operação única (`unique_operation_guard_test.go`) |
| 9 | Menor de idade: contato do estudante do nível escolar é o do encarregado | `ResolverContatoPorNivel`, `ResolverContatoTelefoneInvalidoDoEncarregadoNaoCaiNoDoEstudante` |
| 10 | Mensagens sensíveis de assinatura são genéricas (exceção: o aviso de contratação à academia) | `ModulosSemAssinaturaBloqueiaAcaoEPermiteConsulta` |
| 11 | Todo recurso novo declara o módulo que o protege | `ModulosTodaRotaDeclaraModuloOuIsencao` |
| 12 | SMS pago pela academia nasce desligado | `Parte21ConfiguracaoExigeModuloEValida`, `Parte21SMSDaAcademiaRespeitaCotaELimites` (a cota em si é da Parte 23) |
| 13 | Toda parte atualiza a `Documentação da API.md` e a versão (SemVer) e entrega migrations que rodam do zero | processo (seção 8) |
| 14 | Toda parte atualiza o plano | processo (seção 8) |
| 15 | Módulos por estudante cobram pelo **limite da Gestão Acadêmica** (que só se define nela); nenhum complementar cobre menos do que ele; passar dele exige expandir (na Gestão só se cobra o que passa de 1.000) | `LimiteDeCadastroAtomicoSobConcorrencia`, `ExcedenteDaGestaoSoCobraAcimaDeMil`, `Parte41ComplementarHerdaOLimite`, `ModulosLimiteDeEstudantesIndividualELote` |
| 16 | Toda cobrança pode ser marcada como paga manualmente, com a mesma sequência de efeitos | `IntegrationPagamentoExternoCobrancaAbertaSegueMesmoPipeline`, `PagamentoManualMarcaCobrancaDoPedidoEAtivaComOrigemManualUmaSo` |
| 17 | Event sourcing só no que é prova de fato; o resto é CRUD com `auditoria_crud` (inserção apenas, hash encadeado, mesma transação); nenhum agregado ou evento novo fora da lista aprovada | `PoliticaEventSourcingRespeitadaPeloCodigo`, `PoliticaGuardaReprovaTipoNovoForaDaLista`, `AuditoriaCrudEhSomenteInsercao`, `AuditoriaCrudCadeiaDeHashEOrdem` |
| 18 | Uma tabela é do ledger **ou** é CRUD, nunca as duas; reconstrução não esvazia tabela CRUD | `NenhumaProjecaoReconstruivelDeclaraTabelaCRUD`, `NenhumRebuildEsvaziaTabelaCRUDNoCodigo`, `TabelasCRUDNaoDependemDeProjecoesReconstruiveis`, `ReconstrucaoRealPreservaTabelasCRUD`, `PortaoDa2B4ProjecoesRestantesNaoDependemDosEventosDeContaEAcademia` |
| 19 | Credenciais ficam em `credenciais_conta`; hash, senha temporária e código nunca entram em evento, auditoria ou log | `CredenciaisCriacaoGravaHashSoEmCredenciaisConta`, `ValidadorLedgerRecusaCamposProibidos`, `AuditoriaCrudBancoRecusaChaveProibida`, `SerializarAuditoriaRecusaChavesProibidas` |
| 20 | Conta nunca é apagada de verdade: exclusão lógica (`status = 'deletado'`) com motivo | `AcademiaCicloDeVidaGravaTabelaEAuditoriaSemLedger`, `AdminCicloDeVidaGravaTabelaEAuditoriaSemLedger`, `SecretarioGravaTabelaEAuditoriaSemLedger` |
| 21 | Acesso por **período de vínculo**: a academia só acessa os dados de uma pessoa (estudante, encarregado, professor, secretário) nos intervalos em que ela esteve vinculada e no que foi registrado com o código dela; **o secretário tem o mesmo limite da academia**; administradores ficam fora por papel (e são auditados). Estudante: `AcessoAcademiaAoEstudante`; encarregado: `AcessoDaAcademiaAoEncarregado` (interseção encarregado↔educando e educando↔academia); professor e secretário: `AcessoDaAcademiaAConta` (`vinculos_conta_academia`). Cada consulta nova de pessoa declara como aplica a regra | `Seguranca15IsolamentoEntreAcademiasAposTransferencia`, `Regra21EncarregadoSoPeloPeriodoDoEducandoNaAcademia`, `Regra21VinculoDeSecretarioAbreFechaEReabre`, `Regra21CobrancasDaAcademiaSeguemVisiveisDepoisDaSaidaDoEstudante`, `Regra21SecretarioTemOMesmoLimiteDaAcademiaAposTransferencia` |
| 22 | Todo fato registra a **academia e as partes envolvidas** (ator, conta, sujeito, estudante/encarregado/professor/secretário e o vínculo do momento) em `metadata.envoltorio` do ledger e em `auditoria_crud.envoltorio` (protegido pelo hash; linhas anteriores à migration 161 ficam sem envoltório e com o hash antigo); eventos antigos não se reescrevem | `Regra22LedgerGravaAcademiaAtorSujeitoEPartes`, `Regra22AuditoriaCrudGravaEnvoltorioEOHashAntigoNaoMuda`, `Migration147IdempotenteEMantemAsCadeiasValidas` |


**Termos do sistema (Plano 2, Parte 12).** Todo texto que a API devolve (mensagens de erro, catálogo de permissões, mensagens de sucesso) usa **"Disciplina"** (escola) ou **"Cadeira"** (ensino superior), pelo **nível da academia** da requisição; sem academia (administrador) usa "Disciplina/Cadeira"; plural "Disciplinas"/"Cadeiras". É só exibição: campos, rotas e identificadores (`materia_id`, `/academia/materia`) não mudam. Um ponto único aplica o glossário: `internal/termos` (chamado pelos responders de `internal/utils/errors.go`; mensagem de sucesso nova usa `termos.Para(c, …)`). **"Sistema de gestão"**, nunca "plataforma de gestão". Prova: `Parte12GlossarioPorNivelDaAcademia`, `termos_test.go` e o teste-guarda `internal/termos/guarda_test.go` (reprova "matéria disciplinar" e "plataforma de gestão" em texto do código).

**"Instituição", nunca "academia", no que se lê (Plano 2, Parte 36).** Toda frase que chega a uma pessoa (erros, avisos de sucesso, descrições, e-mails, SMS) diz **"instituição"**. "academia" é o termo técnico: tipo de conta, campos (`codigo_academia`), rotas, agregado do ledger e nomes no código. O guarda é `internal/termos/guarda_instituicao_test.go`; a única frase isenta é a que cita `academia` como valor aceite por um campo.

**Segredo em claro só para o dono do contexto.** O segredo de webhook de uma instituição é lido e rodado só por ela; o do Spuri, só pelo `fpp`. O administrador consulta credenciais de instituições **mascaradas** (`cmd/server/financeiro_segredo_instituicao_integration_test.go`).
---

## 4. Papéis

`fpp` (máximo: cria admins e academias, rebuilds, preços de módulos) · `adm` (ativa e desativa academias e admins de nível inferior) · `gerente` (consultas e ações básicas) · `academia` · `secretario` (trabalha **em nome da academia**, só com as permissões concedidas) · `professor` (só as turmas e matérias a que está vinculado) · `encarregado` (responde pelos educandos do nível escolar) · `estudante`. Detalhe das proteções por rota: API, seções 1 e 16 a 28. A hierarquia entre admins é estrita (`AdminValidatePermissionAplicaHierarquiaEstrita`).

## 5. Regras e processos de negócio por módulo

Formato: **regra** · quem pode · estados e transições · invariantes · **prova** (nome do teste). "API §N" aponta a seção da `Documentação da API.md`.

### 5.1 Autenticação e contas (API §3, §4, §5)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Login | Oito tipos de conta. Conta desativada ou academia inativa **perde o acesso na hora**; o middleware **falha fechado** se o banco falhar | `Contas04SecretarioDesativadoOuAcademiaInativaPerdeOAcessoNaHora`, `AuthMiddlewareFalhaFechadoQuandoOBancoFalha`, `VarreduraDeRotasPorEstadoDaConta` |
| Rotas de segurança | Não existe rota que gere token fora do login; os limitadores desativados foram removidos | `Seguranca01RotasGerarTokenNaoExistem`, `Seguranca02LimitadoresDesativadosForamRemovidos` |
| Senha temporária | Toda conta criada por terceiros nasce com **senha aleatória** que passa na validação de senha; **não existe senha padrão** nem canal de e-mail fora do Brevo; a primeira ação é trocar a senha | `GenerateTempPasswordFormato`, `GenerateTempPasswordPassaNaValidacaoDeSenha`, `SegurancaNaoExisteSenhaPadraoNemCanalDeEmailForaDoBrevo`, `SegurancaPontosDeCriacaoUsamSenhaTemporaria` |
| Troca forçada | Com senha temporária só vale uma allowlist exata de rotas; trocar a senha **encerra as sessões anteriores** e devolve novo token | `RotaTrocaSenhaObrigatoriaAllowlistExata`, `TrocaSenhaTemporariaEncerraSessoesAnterioresEDevolveNovoToken`, `SessaoInvalidadaPorReset` |
| Link de ativação (Parte 48) | **Nenhum e-mail leva senha** (nenhuma função de envio a recebe). Por e-mail vai `/ativar-conta#<chave>` como texto, sem `<a>` (o Brevo reescreve links). Chave: só o hash, uso único, 72 h; morre com novo envio, troca de senha, desativação, exclusão ou troca de e-mail (**gatilhos** da migration 172; tabela nova de conta precisa do seu). Criar o link **não** conta como redefinição: quem redefine troca antes a senha com motivo de reenvio. Ativar define a senha, verifica o e-mail e não dá token | `TestParte48…`, `NenhumaFuncaoDeEmailRecebeSenha`, `EmailDeAtivacaoLevaNomeCodigoELinkSemAncora` |
| Envio das credenciais | Por SMS ao telefone de destino (regra única de contato). Telefone inválido **não cria** a conta; falha de SMS **não desfaz** a criação; fora de produção só há log de desenvolvimento, nunca em produção | `CredenciaisTemporarias01…`, `CredenciaisTemporarias02TelefoneDeDestinoInvalidoNaoCriaConta`, `CredenciaisTemporarias03FalhaDeSMSNaoDesfazACriacao`, `CredenciaisLogDevNuncaEmProducao` |
| Reenvio de credenciais | Academia reenvia a estudante (invalida sessões, exige troca); secretário só com a permissão e como a academia; academia e admin só pelo FPP; estudante escolar sem encarregado nunca cai no telefone dele | `CredenciaisReenvio01…03`, `CredenciaisReset01…03` |
| Reenvio de credenciais de secretário, professor e encarregado | Mesmo desenho do estudante (senha trocada, invalida sessões, 10 min entre reenvios; por SMS vai a temporária, por e-mail o link de ativação, executor real na auditoria). **Quem:** a academia (os seus); o secretário só **professor** (`professores.gerir`) e **encarregado** (`estudantes.credenciais`), **nunca outro secretário**; adm/fpp só encarregado **sem educando em nenhuma academia**. A academia só redefine o encarregado se **todos** os educandos dele são dela, lido do **ledger** (não da projeção assíncrona); com educando em outra academia a resposta é genérica e não a revela. **Canal:** para o contato da própria conta, nunca outro; secretário por **e-mail** se tiver (senão SMS, só contas antigas: o e-mail é **obrigatório** no cadastro desde a Tarefa 158, e o cadastro usa a mesma regra, `apoio.CredenciaisPorEmail`); professor e encarregado por SMS (professor por e-mail na demonstração; encarregado barrado na demonstração pelo módulo); sem canal válido a recusa vem **antes** de trocar a senha. **Falha de envio nunca apaga nem desativa conta** (o estado é `deve_alterar_senha`) | `ReenvioContas01…13` |
| Recuperação de senha | Pedido **não altera** a senha e responde **igual para qualquer conta** (não revela existência); novo pedido invalida o link anterior; link de **uso único**, mesmo sob concorrência; sem Brevo responde 503 | `IntegrationSolicitarRecuperacaoSenhaNaoAlteraSenhaEEnviaLink`, `…RespostaIdenticaParaQualquerConta`, `IntegrationRecuperacaoNovoPedidoInvalidaOLinkAnterior`, `IntegrationRecuperacaoTokenDeUsoUnicoSobConcorrencia`, `IntegrationSolicitarRecuperacaoSenhaSemBrevoDevolve503` |
| E-mail verificado | Token persistido; sem Brevo 503 e **sem registrar o link em log** | `IntegrationSolicitarVerificacaoEmailGeraTokenPersistido`, `SendVerificationEmailSemBrevoFalhaFechadoSemLogarLink` |
| 2FA (código por e-mail) | Ativar exige **e-mail verificado**. Código de 6 dígitos, guardado só como hash amarrado ao desafio, usuário e tipo; expira; limite de tentativas; intervalo mínimo e teto por hora entre envios; **novo código invalida o anterior**; uso único, mesmo sob concorrência | `IntegrationDoisFatoresAtivacaoExigeEmailVerificado`, `…CodigoNaoFicaEmTextoPuro`, `…Expiracao`, `…LimiteDeTentativas`, `…IntervaloMinimoEntreEnvios`, `…TetoDeEnviosPorHoraNaoContaSucessos`, `…NovoCodigoInvalidaOAnterior`, `…VerificacaoConcorrenteSoUmSucesso`, `HashCodigoDoisFatoresAmarraDesafioUsuarioETipo` |
| 2FA no login | Senha errada **não envia** código; falha de envio **não emite token**; login sem e-mail verificado falha fechado; conta desativada entre as etapas não recebe token; desativar o 2FA limita tentativas de senha | `IntegrationDoisFatoresSenhaErradaNaoEnviaCodigo`, `…FalhaDeEnvioNoLoginNaoEmiteToken`, `…LoginSemEmailVerificadoFalhaFechado`, `…ContaDesativadaEntreAsEtapasNaoRecebeToken`, `…DesativacaoLimitaTentativasDeSenha` |
| E-mail e telefone | Mudar o e-mail **zera a verificação e o 2FA**; com 2FA ativo o e-mail não muda; o reset só acontece quando o valor realmente muda | `MudarEmailZeraVerificacaoEDoisFatores`, `AdminNaoAlteraEmailComDoisFatoresAtivo` (e os de academia e estudante), `AdminAtualizarDadosResetaVerificacoesApenasQuandoValorMuda` |
| Credenciais fora do ledger | O comando de credencial vira uma operação gravada em `credenciais_conta` na mesma transação; eventos antigos de credencial são ignorados no replay | `CredenciaisFalhaNaCredencialDesfazOEvento`, `DoisFatoresRegistraOperacaoDeCredencialSemEvento`, `EventosDeCredencialLegadosSaoIgnoradosNoReplay` |
| Bootstrap do FPP | Sem token configurado no servidor: 403; token ausente ou errado: 401; senha fraca recusada; token de desenvolvimento só fora de produção; o FPP inicial é obrigado a trocar a senha | `BootstrapSemTokenConfiguradoNoServidorDevolve403`, `BootstrapTokenAusenteOuErradoDevolve401`, `BootstrapSenhaFracaERecusadaComTokenCorreto`, `BootstrapTokenDevSoForaDeProducao`, `Migration153CopiaCredenciaisForcaTrocaDoFPPERemoveColunas` |

### 5.2 Usuários e permissões (API §16.4, §26, §27, §28)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Administrador | Criado com **e-mail e telefone** em qualquer role; só um admin sem criador por role (`idx_bootstrap_fpp_unique`); ciclo ativo ↔ inativo → **deletado (terminal, lógico, com motivo)**; quem pode agir sobre quem segue a hierarquia estrita; cada ação administrativa vira linha de auditoria e soma em `total_acoes_realizadas` | `AdminCriarExigeEmailETelefoneParaQualquerRole`, `AdminValidatePermissionAplicaHierarquiaEstrita`, `AdminCicloDeVidaGravaTabelaEAuditoriaSemLedger`, `AdminDeletadoFicaForaDoLedgerEApareceNaAuditoriaDeDelecoes`, `AdminEmailDuplicadoNaoGravaNemAudita` |
| Secretário | Trabalha **em nome da academia**, só com as permissões concedidas; permissões validadas pelo catálogo (com implicações, sem chaves fora do catálogo, nunca vazio); não alcança outra academia nem gere outros secretários; **lançar notas e faltas é só dos professores** (interpretação 2 do plano); herda o módulo da academia e não pode contratar | `Contas01…Contas05`, `NormalizarRecusaChavesForaDoCatalogo`, `SecretarioNaoAceitaPermissaoInvalidaNemVazia`, `PermissoesTodaRotaTemDecisaoParaOSecretario`, `ModulosSecretarioHerdaOModuloDaAcademiaSemPoderContratar`, `SecretarioGravaTabelaEAuditoriaSemLedger` |
| Professor | Vínculo professor↔turma+disciplina é **único por par ativo**, com início e fim; vê só as suas turmas; eliminar o professor encerra os vínculos (`conta_eliminada`) | `ProfessorVinculosSaoUnicosPorPar`, `Contas06ProfessorTemVinculosEVeSoAsSuasTurmas`, `ProfessorVinculosENaoReativarSoComVinculoAtivo` |
| Encarregado | Um estudante tem **um encarregado ativo** por vez (a academia troca, na mesma transação); um encarregado pode ter vários educandos; relação opcional e, se "outro", o texto é obrigatório; age em nome do educando só o vinculado e só no nível escolar; o estudante só desvincula depois do nível escolar; excluir o estudante encerra o vínculo | `Encarregado01…06`, `RelacaoDoEncarregado`, `EncarregadoUmEducandoNaoSeVinculaDuasVezesERecarrega`, `EncarregadoEducandosEmTabela`, `DeletarContaEstudanteEncerraOVinculoDoEncarregadoComAuditoria` |
| Documento de identificação | Cada pessoa tem **BI ou passaporte** (6 a 9 letras/números), nunca os dois; número e PDF andam juntos. O do **encarregado é da conta dele** (nunca dos documentos do estudante), achado por documento/telefone/e-mail, **só o próprio encarregado altera** (a academia apenas preenche o que falta) e **número diferente nunca sobrescreve** (409). Passaporte desativável por academia (só recusa o que é novo) | `Parte9PassaporteDoEstudanteEDoEncarregado`, `Parte9e15DocumentoNaContaEPaginaDeEncarregados`, `Migration164MoveDocumentoDoEncarregadoSemEscolherNoConflito`, `EncarregadoDocumentoExigeNumeroEArquivo` |
| Página de encarregados | A academia vê só os ligados a ela por período de vínculo (regra 21); anterior só identificação e períodos; documento e PDF só com educando atual; secretário com `encarregados.ver` | `Parte9e15DocumentoNaContaEPaginaDeEncarregados` |
| Nada interno para o cliente | Resposta e tela nunca dizem ambiente, provedor, variável, armazenamento ou erro cru: motivo interno vai para o log; o cliente recebe `falha_envio` ou uma frase neutra | `ResultadoCredenciaisNaoExpoeMotivoInterno`, `TentativasVisiveisEscondemOErroDoProvedor` |
| Conta de pessoa (comum) | E-mail não pode repetir entre contas ativas; exclusão lógica; auditoria na mesma transação | `ContaPessoaValidaCamposComuns`, `ContaPessoaCicloDeVida`, `ContaDePessoaEmailEmUsoNaoGravaNemAudita` |

### 5.3 Academias (API §6)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Cadastro público | Rota **pública**; força `criado_por` nulo; exige senha própria; a academia nasce **inativa** e os admins elegíveis (`adm`/`fpp`, ativos, e-mail verificado) são avisados; o cadastro por admin não aceita senha | `AcademiaCadastroPublicoRouteIsPublic`, `RegisterAcademiaPublicaForcesNilCriadoPor`, `RegisterAcademiaPublicaRequiresCustomPassword`, `RegisterAcademiaDoesNotAcceptCustomPassword`, `GetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` |
| Ciclo de vida | inativa → ativa ↔ inativa (com motivo) → **deletada (terminal, lógica)**; uma academia deletada não é reativada nem aparece nas listagens | `AcademiaCicloDeVidaGravaTabelaEAuditoriaSemLedger`, `AcademiaCodigoDuplicadoNaoGravaNemAudita` |
| Dados | Escola exige nível escolar; mudar o nível é **bloqueado com dependências ativas**; e-mail e telefone só por rotas dedicadas; NIF de 10 dígitos e **só muda por solicitação** aprovada (solicitação é terminal, reprovar exige motivo, NIF igual é rejeitado) | `AcademiaCriarExigeNivelEscolarParaEscola`, `AtualizarNivelEscolarBloqueiaComDependenciasAtivas`, `RejectAcademiaDadosRestrictedFieldsRejectsDedicatedAndSensitiveFields`, `RejectDedicatedContactFieldsRejectsEmailAndPreservesAtomicity`, `AcademiaAlterarNIFPorSolicitacao`, `SolicitacaoAlteracaoNIFAcademiaTerminal`, `SolicitacaoAlteracaoNIFAcademiaReprovarExigeMotivo` |
| `total_estudantes` | Soma 1 a cada estudante criado com vínculo, na transação que grava o evento | `EstudanteCriadoComVinculoSomaTotalEstudantesDaAcademia` |
| Ano letivo | Formato `YYYY_YYYY` com anos consecutivos; tipo `escolar` ou `superior`; **agregado `AnoLetivoAcademia`** (event sourcing, ID derivado da academia) com histórico dos anos; finalizar só na janela permitida; sem ano letivo ativo, o registro de notas e faltas é **bloqueado**; o ano global do FPP é por tipo | `AnoLetivoAcademiaEventSourcingProjecaoELeitura`, `ProjecaoDoAnoLetivoEntendeEventosAntigosDoFluxoDaAcademia`, `AnoLetivoValidacaoComparacaoEProximo`, `MesPermiteFinalizacaoAnoLetivo`, `PeriodoFixoPorTipoAnoLetivo`, `Migration154CopiaOAnoLetivoERemoveAsColunas` |

### 5.4 Estudantes (API §8)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Cadastro | O canal único é o cadastro pela academia (e secretário). Status derivado do nível (fundamental, médio, superior); mais de um nível é rejeitado; **bilhetes iguais** (estudante e encarregado) rejeitados; nível escolar **exige encarregado**; turma opcional no cadastro (vínculo na mesma operação, com retry em conflito) | `CriarComVinculoDerivaStatusPorNivel*`, `CriarComVinculoRejeitaMaisDeUmNivelInformado`, `EstudanteCriarComVinculoRejeitaBilhetesIguais`, `Encarregado02CadastroEscolarSemDadosDoEncarregadoNaoCriaNada`, `TurmaVinculo01…11` |
| Documentos de matrícula | Obrigatórios por nível e ano (declaração do ano anterior, certificados, BI ou passaporte do estudante no superior; no escolar, identificação e **conta do encarregado com documento completo**); documento incompleto **não ativa** | `ValidarDocumentosMatricula*`, `CompletarDocumentosPendentesNaoAtivaComDocumentosIncompletos`, `DocumentosMatriculaFaltantesSegueNivelEAnoAtual` |
| Unicidade | BI e solicitações pendentes têm guarda de operação única (409 enquanto outra equivalente está em andamento) | `StudentCreationHandlersReserveBIUniquenessGuard`, `SolicitacaoEdicaoHandlersReserveAndReleasePendingGuard`, `unique_operation_guard_integration_test.go` |
| Dados pessoais | Campos imutáveis (ex.: data de nascimento) recusados; estudante vinculado só **solicita com aprovação**, o desvinculado usa a rota direta; aprovar a edição de BI promove o documento a oficial | `EstudanteAtualizarDadosPessoaisRejeitaCamposImutaveis`, `EstudanteVinculadoNaoPodeUsarRotaDireta`, `EstudanteDesvinculadoPodeUsarRotaDiretaMasNaoSolicitacao`, `AprovarSolicitacaoEdicaoBI*` |
| Percurso | Interromper exige exatamente uma etapa em andamento; reintegrar exige status inativo e preserva ou reinicia curso/ano/semestre conforme o curso; desvincular deixa o status inativo e preserva o histórico | `InterromperPercursoAcademicoInterrompeNivelCorretoAposCadastroMedio`, `Reintegrar*`, `DebugReintegracaoExigeStatusInativo`, `DebugDesvinculacaoDefineStatusInativoEPreservaHistorico` |
| Exclusão da conta | Pela academia que o cadastrou, **com motivo**, só se ainda vinculado a ela; exclusão lógica | `DeletarContaEstudantePorAcademia*`, `DeletarPorAcademiaFalha*` |
| Auditoria do estudante | Só admin, a própria academia (mesmo código) ou o próprio estudante | `PodeAuditarEstudante*` |
| Acesso da academia por período (regra 21) | Perfil, eventos, notas, faltas e avaliação final: pelos períodos de vínculo (`SemAcesso`, `AcessoAnterior` com perfil reduzido, `AcessoAtual`); **cobranças e documentos fiscais** que a academia emitiu seguem visíveis depois da saída (código dela); turmas, integridade, reenvio de credenciais, documentos e ações só da academia **atual**; o secretário recebe exatamente o que a academia recebe | `Regra21SecretarioTemOMesmoLimiteDaAcademiaAposTransferencia`, `Regra21CobrancasDaAcademiaSeguemVisiveisDepoisDaSaidaDoEstudante` |

### 5.5 Gestão acadêmica (API §10 a §15, §22)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Cursos | Médio nasce de um **modelo** (anos derivados, nunca manuais, nunca períodos); superior tem períodos sequenciais e anos derivados; campos obrigatórios; ciclo de status; apagar um curso valida as turmas antes e é **atômico** | `CursoMedioModeloObrigatorioEValido`, `CursoMedioRejeitaAnosAcademicosManuais`, `CursoSuperiorPeriodosPrecisamSerSequenciais`, `CursoCicloDeStatus`, `DeletarCursoEmCascataEhAtomico`, `CursosMaterias133FluxoCompletoPorHTTP` |
| Matérias | Superior só ativa com período; "pendência permitida" só no superior; médio pode ter mais de um ano e a PAP só no curso técnico; não muda para curso de outra academia | `MateriaSuperiorSoAtivaComPeriodo`, `MateriaEscolarNaoPermiteCriarPendenciaMesmoFalse`, `ValidarAnosAcademicosMateriaMedioBloqueiaQuartoAno`, `ValidarAnosAcademicosMateriaPermitePAPSomenteTecnico`, `MateriaNaoPodeMudarParaCursoDeOutraAcademia` |
| Turmas | Código normalizado e único por academia (também sob concorrência); compatibilidade turma×estudantes (nível e curso); identidade só muda sem histórico; **grupo do 4º ano médio** aceita tema, o resto não; apagar exige turma **inativa e sem estudantes**; alteração recusada não grava nem audita | `NormalizarCodigoTurma`, `TurmaCodigoRepetidoConcorrenteCriaSoUma`, `ValidarCompatibilidadeTurmaComEstudantes_*`, `TurmaAtualizarDadosBloqueiaIdentidadeComHistorico`, `TurmaTemaDeTrabalhoRejeitadoForaDoQuartoAnoMedio`, `TurmaDeletarExigeInativaESemEstudantes` |
| Notas | Escala por ano acadêmico; ano inferido pelo ano do estudante e da matéria; **correção preserva o evento original** (e sobrevive à reconstrução); **só o professor lança, corrige e remove** (`/professor/notas...`), com vínculo ativo turma + matéria (vale também para quem esteve na turma durante o ano letivo do registro); remover grava `NotaRemovida` e o evento original fica; a academia e o secretário só consultam | `ValidarEscalaNotaPorAnoAcademico`, `InferirAnoAcademicoParaNota_*`, `CorrigirNotaPreservaEventoOriginal`, `IntegrationRebuildNotasEFaltasMantemRegistrosCorrigidos`, `ProfessorLancaCorrigeERemoveNota`, `ProfessorSoLancaOndeTemVinculo` |
| Faltas | Escolar **exige período válido**; superior usa o período da matéria; corrigir e remover exigem motivo (remover grava `FaltaRemovida`); só o professor lança (`/professor/faltas...`); a mesma chave com período diferente é aceita; reconstruir preserva o período | `FaltasPeriodo02…14`, `CorrigirFaltaExigeMotivo`, `RegistrarFaltaTipoEscolarComPeriodoValido` |
| Limite de faltas | Configuração por academia, isolada entre academias; **zerar por faltas é só leitura em memória** (nunca grava nota): no limite exato não zera; escolar zera só a nota do professor do período excedido; superior zera só o exame final; o limite é um inteiro a partir de 1, **sem teto de negócio** (Parte 35) | `IntegrationConfiguracaoFaltasIsoladaPorAcademia`, `AplicarZeroPorFaltasNoLimiteExatoNaoZera`, `AplicarZeroPorFaltasEscolarZeraSoANotaDoProfessorDoPeriodoExce…`, `AplicarZeroPorFaltasSuperiorZeraSoOExameFinal`, `IntegrationAvaliacaoFinalZeraNotaDoProfessorPorFaltas` |
| Avaliação final | **Fixa no código nos dois níveis** (Parte 3 do Plano 2): escolar por ano e categoria; superior pelo **mecanismo de cada instituição** (`internal/avaliacaosuperior`, ligado pelo `codigo_academia`), com fórmula textual (precedência, parênteses, pesos, divisão por zero tratada); **sem mecanismo não se calcula** (nunca padrão silencioso), o admin vê a lista e a instituição vê só um texto genérico; **duplicidade bloqueada** no mesmo ano letivo e nível; ausente vira zero quando a regra manda; progressão do fundamental diferencia promoção, finalização e repetência; **recálculo automático** (Plano 2, Parte 2): nota ou falta que muda refaz a cadeia **desde o primeiro cálculo** (escolar e superior) só com o ano letivo em andamento, grava **um** evento `AvaliacaoFinalRecalculada` (anteriores, novas, motivo, autor) e, se aprovado/reprovado mudar, desfaz ou refaz a progressão (ano ou semestre, estado, turmas); sem mudança não grava; o cálculo nunca grava nota; roda por fila durável (`recalculo_avaliacao_final_pendente`) e worker que espera as projeções de notas e faltas | `SuperiorSemMecanismo`, `SuperiorReprovacaoSoEDefinitivaNoFimDaCadeia`, `AcademiaSemMecanismoNaoTemPadraoSilencioso`, `MecanismosSuperioresTemFormulasValidas`, `RegraAvaliacaoFinalEscolarFixaPorAno`, `FormulaTextualValidaPrecedenciaParentesesPesos`, `RegistrarAvaliacaoFinalBloqueiaDuplicidadeNoMesmoAnoLetivo`, `SubstituirNotasAusentesPorZero*`, `RecalculoRefazAAvaliacaoFinalDesdeOPrimeiroCalculo`, `RecalculoNoEnsinoSuperior`, `RecalculoPorFaltasCorrigidasERemovidas`, `ZeroPorFaltasNaoAlteraANotaRegistrada`, `CalcularProximoAnoFundamentalDiferenciaPromocaoFinalizacaoERep…`, `MotivoProgressaoFundamentalSemOferta` |
| Sumários | CRUD com auditoria | `SumarioCicloCompletoComAuditoria` |
| Categorias de nota | **Fixas no código, só leitura**: no superior `pp1`, `pp2`, `exame_final`, `exame_recurso` em todos os semestres, mais as do mecanismo | `AcademiaSemMecanismoNaoTemPadraoSilencioso`, `RegistrarAcrescentaCategoriasEDependencias`, `SuperiorSemMecanismo` |
| Documentos extra | Rótulo único entre os ativos; anos ordenados sem duplicados; auditoria com versão e "antes" | `DocumentoExtraRegrasDeCriacao`, `DocumentosExtraRotuloUnicoEntreOsAtivos`, `DocumentosExtraCriarAuditaEAlteraComVersaoEAntes` |
| Registros em lote | Importação e cadastro em massa por job assíncrono, com reprocesso só dos itens que falharam; a academia nunca consulta código de terceiro | `BuildRetryFailedPayload`, `ParseFiltrosRegistros_AcademiaBloqueiaCodigoAcademiaDeTerceiro` |

### 5.6 Financeiro (API §19)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Provedores | Catálogo com AppyPay e PayPay; **um provedor ativo por academia**, definido com credenciais; cobrança nova usa o provedor ativo e um método que ele suporta; cobrança pendente segue o provedor original; o webhook nunca autentica entre provedores; credenciais cifradas, e editar com pendentes cria **snapshot** | `IntegrationDefinirProvedorExigeCredenciaisEUnicoAtivo`, `IntegrationCobrancaNovaUsaProvedorAtivoEMetodoSuportado`, `IntegrationRetroativoCobrancaPendenteSegueProvedorOriginal`, `IntegrationWebhookNaoAutenticaEntreProvedores`, `IntegrationEditarCredenciaisComPendentesCriaSnapshotQueCon…` |
| Troca de provedor | Troca **fecha a cobrança aberta** no provedor antigo e emite a nova; se o fecho for recusado não cria nova; pagamento em andamento recusa a troca; pagamento tardio da cobrança substituída **quita a dívida** sem cobrar duas vezes | `IntegrationTrocaAppyPayParaPayPaySubstituiACobrancaPendent…`, `IntegrationTrocaComPagamentoEmAndamentoRecusaACobrancaNova`, `IntegrationPagamentoTardioDaReferenciaSubstituidaQuitaADiv…` |
| Mensalidade | Configurada por academia, nível, ano e curso; **valor sai da configuração e congela na cobrança**; histórico de preço, ano e curso preservado; mês de início de cobrança respeita o ano letivo; anular e reativar; meses removidos só cancelam cobrança pendente; **não existe data de vencimento nem lembrete** | `IntegrationG2ValorSaiDaConfiguracaoECongelaNaCobranca`, `IntegrationMensalidadeResolvePrecoHistorico`, `IntegrationMensalidadeAnularEReativar`, `IntegrationMesesRemovidosSoCancelamCobrancaPendente`, `IntegrationMensalidadeValidaGranularidade` |
| Cobrança e pagamento | Pago nunca volta a pendente; o webhook exige confirmação ao vivo e é idempotente; pagamento duplicado e divergente **não quita** a segunda; cancelada manualmente e paga depois vira **conflito** registrado; REF criada nunca é lida como pago | `IntegrationG1ProvedorConfirmaUmaVezEPagoNaoVoltaAPendente`, `IntegrationAcceptWebhookIsIdempotent`, `IntegrationPagamentoEmDuplicidadeNaoAplicaASegundaCobranca`, `IntegrationWebhookTardioMantemCancelamentoERegistraConflito`, `IntegrationCreateChargeREFNuncaEClassificadaComoPagamentoSucedidoNaCriacao` |
| Pagamento por referência | Toda cobrança `REF` tem o bloco `referencia` (`entidade`, `numero`, `valido_ate`), igual em todos os provedores, campo próprio que **nenhuma resposta sem esses dados apaga** (consulta, webhook, reconciliação, cancelamento, rebuild); devolvido onde a cobrança é devolvida; sem o bloco, `referencia_situacao` (`a_gerar` ou `indisponivel`); **a tela nunca usa o `response` bruto**; um provedor novo cumpre o mesmo bloco (`utils.ExtrairReferenciaPagamento`); aviso pendente da AppyPay tem chave de idempotência própria | `IntegrationReferenciaPayPaySobreviveAConsultaECancelamento`, `IntegrationReferenciaAppyPaySobreviveAConsulta`, `IntegrationReferenciaAssincronaChegaPorWebhookEDepoisEPaga`, `IntegrationReferenciaProjecaoDerivaENuncaApaga`, `IntegrationReferenciaAntigaERecuperadaDoLedger` |
| Pendências e lista unificada | Mensalidades em aberto sem cobrança aparecem como **pendência sintética** na lista unificada e paginada; meses pagos ou anulados saem; exige escopo (academia) | `ListarPagamentosUnificado*`, `IntegrationPendenciasSemCobranca*`, `PendenciaParaPagamentoResumoIDDeterministico` |
| Pagamento manual | Toda cobrança (estudante→academia e academia→Spuri) pode ser marcada paga fora; **motivo obrigatório**; só a academia dona (o FPP não anula nem reativa mensalidade); valor, se informado, deve conferir; se depois pagar no provedor fica em duplicidade; cobrança cancelada é recusada, expirada é aceita | `IntegrationPagamentoExternoSoAcademiaDona`, `IntegrationFPPAdminNaoPodeAnularOuReativarMensalidade`, `IntegrationPagamentoManualGravaAuditoriaERecusaValorDiferente`, `IntegrationPagamentoManualDepoisPagoNoProvedorFicaEmDuplicidade`, `PagamentoManualAceitaCobrancaExpiradaERecusaCancelada` |
| Reconciliação | Consulta periódica das cobranças pendentes com recuo exponencial, disjuntor, limitador e cache de credenciais; erro do provedor **não muda o estado**; desiste na idade máxima sem mudar o estado | `RecuoExponencialComTeto`, `DisjuntorAbreAposErrosSeguidosEFechaNoSucesso`, `IntegrationReconciliacaoErroDoProvedorNaoMudaEstadoEAbreDi…`, `IntegrationReconciliacaoDesisteNaIdadeMaximaSemMudarEstado` |
| Escopo | Academia só vê o seu; admin sem papel FPP não mexe em cobrança de academia; estudante só vê as suas | `IntegrationFinanceRejectsAcademyChargeOutsideScope`, `IntegrationFinanceRejectsNonFPPAdmins`, `IntegrationConsultarCobrancasEstudanteRejeitaOutroEstudante` |

### 5.7 Módulos e assinaturas (API §29)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Catálogo e preços | Módulos, recursos e planos definidos no código; **preços editáveis só pelo FPP**, com código, versões, auditoria e aviso; demonstração só de Gestão e Finanças | `PrecosIniciaisCarregadosNoBanco`, `CatalogoDemonstracaoSoGestaoEFinancas`, `ModulosPrecosAlteracaoComCodigoVersoesAuditoriaEAvisos` |
| Bloqueio | Toda **ação** (POST, PUT, PATCH, DELETE) exige o módulo ativo e responde 403 (`modulo_inativo` ou `recurso_indisponivel`); **a consulta continua** se o módulo já foi usado (situação `consulta`); módulo **nunca usado** (`oculto`: a academia nunca teve período dele) recusa **também a consulta** (403 `modulo_inativo`), salvo `GET /academia/configuracao-status` (`modulos.ConsultaLivreComModuloOculto`); toda rota declara módulo ou isenção; expira pela data sem ação de ninguém | `ModulosSemAssinaturaBloqueiaAcaoEPermiteConsulta`, `ModulosTodaRotaDeclaraModuloOuIsencao`, `ModulosExpiramPelaDataSemAcaoDeNinguem`, `EstadoDeSituacao` |
| Contrato das permissões do secretário | `docs/Contratos/permissoes-do-secretario.json` é a cópia do catálogo (`internal/permissoes`) que o front-end consome (`src/lib/permissoes-contrato.json`). Mudou o catálogo: `ATUALIZAR_CONTRATOS=1 go test ./internal/permissoes -run Contrato` e copie o arquivo para o front-end | `ContratoPermissoesComOFrontEndEstaAtualizado` |
| Demonstração | **Uma vez só**, dois módulos, 15 dias, exige academia aprovada; substituída pelo pago; permite o cadastro de estudante e de encarregado (teto de **500** estudantes) mas **exclui o envio de credenciais** (`envio_credenciais_estudantes`): ficam pendentes em `credenciais_envio_pendente` (sem senha) e a academia as envia depois de pagar a Gestão (`/academia/credenciais-pendentes`); secretário e professor continuam com credencial por e-mail. **Só para quem ainda não paga:** com período **pago** (plataforma ou manual) vigente em qualquer módulo a ativação é recusada (409 `demonstracao_indisponivel_com_plano_pago`) e `disponivel` é `false`; a conferência roda **dentro da trava** `demonstracao:<codigo>`, que o `Ativar` (pagamento) também toma, na mesma ordem das travas | `DemonstracaoUmaVezSoDoisModulosQuinzeDiasESubstituidaPorPago`, `DemonstracaoExigeAcademiaAprovada`, `ModulosDemonstracaoUmaVezSoEPermiteCadastroMasNaoEnviaCredenciais`, `DemonstracaoCadastroDeixaCredenciaisPendentesESoPagoEnvia`, `CredenciaisPendentesDoisEnviosAoMesmoTempoNaoDuplicamSMS`, `CredenciaisPendentesContaAindaForaDaProjecaoContinuaPendente`, `DemonstracaoParte30…` |
| Guia de avaliação final (superior) | PDF só de leitura, **um arquivo por academia** (um envio novo substitui o anterior; `versao` é só o contador e a auditoria guarda cada envio), só academia de nível superior; qualquer administrador baixa; não afeta o cálculo. Tem página própria (não é passo do Guia de Configuração); é dela que se escreve o mecanismo da instituição | `GuiaAvaliacaoFinalSuperiorSubstituiDownloadEAdmin` |
| Professor por disciplina | O que o professor **pode** lecionar é a disciplina (matéria + ano acadêmico; o curso vem da matéria), **obrigatória (ao menos uma) no cadastro** e depois em `/academia/professores/:id/disciplinas`. O vínculo com a **turma** só se faz na gestão de turma (`PUT /academia/turma/:codigo/professores/:materia_id`) e só para professor ativo que tem a disciplina; o cadastro com `vinculos` é recusado; não se retira disciplina enquanto o professor leciona a matéria naquele ano | `Contas06ProfessorTemVinculosEVeSoAsSuasTurmas` |
| Cadastro de academia | O cadastro independente (`POST /academia/cadastro`; o frontend não o expõe, o link é enviado direto ao cliente) só grava uma **solicitação**, e **quem pede define a senha** (guardada só como hash bcrypt, apagado na decisão); um admin **fpp** aprova (cria a academia já ativa com essa senha, sem troca obrigatória) ou reprova (com motivo); duas decisões ao mesmo tempo: a segunda recebe 409. Só o cadastro **feito por administrador** não tem senha definida por ninguém: o sistema gera a temporária e a envia por **e-mail** (exige e-mail). **Não há documento de academia** (o alvará saiu na Tarefa 158; o NIF é só o campo `nif`;) | `SolicitacaoCadastroAcademiaAprovaEReprova`, `SolicitacaoAntigaSemSenhaAprovaComSenhaTemporaria`, `SolicitacaoCadastroAprovacoesSimultaneasCriamUmaAcademia`, `CadastroDeAcademiaPeloFPPNaoTemSenhaEEnviaPorEmail`, `Parte27CadastroDeAcademiaSemDocumento` |
| Encarregado mais velho | O encarregado nasce sempre antes de cada educando (data igual é recusada): no cadastro do estudante, na troca de encarregado e ao aprovar nova data de nascimento do estudante | `EncarregadoDeveSerMaisVelhoQueOEstudante`, `ValidarEncarregadoMaisVelho` |
| Contratação | Cria pedido e cobrança e **não ativa antes do pagamento**; pedido igual é reaproveitado, diferente conflita até cancelar; o preço fica **congelado** no pedido; pagamento tardio ainda ativa; cobrança cancelada por nós não ativa; valor que não confere não ativa; pedido pago não cancela | `ContratacaoCriaPedidoECobrancaENaoAtivaAntesDoPagamento`, `PedidoIgualEReaproveitadoEDiferenteEConflitoAteCancelar`, `PagamentoConfirmadoAtivaUmaVezSoComOPrecoCongeladoNoPedido`, `PagamentoDepoisDeExpirarAindaAtiva`, `ValorDaCobrancaQueNaoConfereComOPedidoNaoAtiva`, `PedidoJaPagoNaoSeCancela` |
| Limite e excedente | Limite de estudantes ativos **atômico sob concorrência** (individual e em lote); vaga liberada por estudante inativo; o excedente aumenta o limite da Gestão **paga em curso e das renovações já pagas**, com preço congelado: **por período**, a Gestão cobra `máx(0, novo − máx(limite do período, 1.000))` e cada complementar só o que não cobre, intervalo a intervalo (acréscimo com data: `vale_desde`/`vale_ate`, migration 170; nunca cobrar duas vezes); renovação da Gestão por pagar e excedente não coexistem; aumento de 0 Kz sobe sem pedido (`limite_atual` obrigatório, uma vez só) | `LimiteDeCadastroAtomicoSobConcorrencia`, `ExcedenteCadaComplementarPagaSoOQueFaltaCobrir`, `Parte41AumentoSemCobranca`, `Parte41Concorrencia`, `ExcedenteSemGestaoPagaEmCursoNaoExiste` |
| Gestão Acadêmica é a base (Partes 39 e 41) | Sem período **pago** de Gestão em curso (demonstração e pedido por pagar não contam) não se contrata, cota, renova nem atribui outro módulo (também o `fpp`, conferido de novo na trava); se a Gestão acabar entre o pedido e o pagamento, ativa e marca `sem_gestao_academica`; `limite` é recusado nos outros; diferença de cobertura no **mesmo pedido**, aplicada **antes** da Gestão; um complementar por pagar e um pedido que eleve o limite não coexistem | `Parte39NenhumModuloSemGestaoAcademica`, `Parte39GestaoAcabaEntreOPedidoEOPagamento`, `Parte41RenovacaoMaiorCobraADiferencaNoMesmoPedido`, `Parte41FalhaAMeioNaoDeixaModuloDescoberto`, `Parte41PedidosQueSeAtravessam` |
| Facturação por estudante (Parte 47) | 10 Kz × limite × meses (`facturacao.por_estudante`), planos mensal a anual; período antigo de preço fixo não tem limite, vale até ao fim e não entra no excedente; pedido antigo por pagar ativa como foi feito | `PrecoFacturacaoPorEstudanteNosQuatroPrazos`, `FacturacaoHerdaOLimiteDaGestao`, `Parte47FacturacaoDePrecoFixoAntiga` |
| Efeitos do pagamento | Rodam fora da requisição, uma vez só, e podem ser reaplicados sem somar prazo de novo | `IntegrationEfeitosPagamentoAtivamOModuloDoPedidoUmaVezSo`, `ReaplicarDepoisDeQuedaAntesDoMarcadorNaoSomaPrazoDeNovo` |
| Atribuição manual (FPP) | Cria pedido, cobrança paga e ativa uma só vez; com data de início só sem período pago em curso, não futura e até 30 dias atrás; solicitação expirada não executa | `AtribuicaoManualCriaPedidoCobrancaPagaEAtivaUmaSoVez`, `AtribuicaoManualComDataDeInicioEBloqueios`, `SolicitacaoManualExpiradaNaoExecuta` |
| Leitura da assinatura | A lista de períodos **nunca é `null`** (`[]` quando vazia) | `PeriodosDaAcademiaSemPeriodoSerializaComoListaVazia` |

### 5.8 Serviços extras (API §23)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Catálogo | **Fixo**: Transporte e Atividade extracurricular. Transporte geral e rota não definem a mesma coisa; atividade coletiva exige turma ativa e guarda de membro; atividade usada não apaga nem troca de modalidade | `TransporteGeralBloqueiaRotaComValorProprio`, `AtividadeColetivaExigeTurmaAtiva`, `ServicosAtividadeUsadaNaoApagaNemTrocaDeModalidade`, `IntegrationServicosAtividadeColetivaExigeTurmaEGuardaMembro` |
| Solicitação | Criar → aprovar (sem taxa vincula; com taxa fica **aguardando pagamento**) → vincular após o pagamento; reprovar e cancelar; elegibilidade por nível | `SolicitacaoServicoExtraAprovarSemTaxaVincula`, `SolicitacaoServicoExtraAprovarComTaxaAguardaPagamento`, `SolicitacaoServicoExtraVincularAposPagamento`, `ElegivelParaServicoExtra` |
| Cobrança | Os métodos oferecidos ao pagador são os do provedor ativo; anular cancela cobrança aberta e **não** cancela a paga | `IntegrationServicosFiltramMetodosParaOPagadorEMantemAVisaoDaAcademia`, `IntegrationServicoExtraAnularCancelaCobrancaAbertaNaoPaga` |

### 5.9 Comunicação (API §21, §25)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| E-mail | Só pelo **Brevo**, falhando fechado sem configuração e sem logar segredo ou link; HTML escapa o nome do usuário; envio rejeita destinatário vazio | `SendAdminWelcomeEmailSemBrevoNaoLogaSenha`, `EnviosRejeitamEmailVazio`, `RenderVerificationEmailHTML_EscapesUserName`, `SendBrevoEmailWithBCCEnviaUmSoPedidoComBcc` |
| SMS | Telefone no formato nacional de 9 dígitos, convertido para E.164; mensagem de credenciais curta e em ASCII; remetente e chave guardados cifrados | `ValidatePhoneStrictNationalAcceptsOnlyNineNationalDigits`, `FormatAngolanMobileE164`, `MensagemCredenciaisSMSAsciiEUmSegmento`, `ComunicacaoCryptoRoundTrip` |
| Remetente e mensagem | Remetentes e histórico em **tabela** (CRUD com `auditoria_crud`); texto com segredo usa `EnviarSMSProtegido` e **nunca** fica no histórico | `Parte21SenhaTemporariaNuncaFicaNoHistorico` |
| Núcleo de notificações (Parte 21) | `internal/notificacoes`: disparo **pós-commit** no handler ou pela **caixa de saída** (`db/outbox.go`: tarefa gravada na transação do evento; a reconstrução não passa por ela), nunca por projeção, chave evento+canal+destinatário+ocorrência, corpo cifrado só na fila, sem polling; interrompido **não** se repete; e-mail só repete quando o Brevo recusa (429/5xx) | `Parte21FilaIdempotente…`, `Parte21EnvioInterrompido…`, `Parte21EmailSoRepete…` |
| SMS do Spuri | **Lista fechada** (`smsSpuri`: 1, 4, 5, 6, 7, 8, 12, 13, 45); o resto é SMS Academia: nasce desligado, exige módulo Comunicação, cota (Parte 23), saldo no provedor, teto diário e limite por destinatário | `Parte21SMSDoSpuriSoNaListaFechada`, `Parte21SMSDaAcademiaRespeitaCotaELimites` |
| Tarefas agendadas | Reivindicação, trabalho e conclusão na mesma transação (corre uma vez); notas e faltas num só resumo semanal (sexta, 18h) | `Parte21TarefaAgendadaCorreUmaVez…` |
| Avisos de segurança (Parte 22) | Sem segredo nem o novo contacto; falha do aviso não desfaz a ação; troca de contacto **verificado** exige código no antigo; recuperação por SMS só com telefone próprio verificado, **nunca** para administrador, resposta sempre igual | `Parte22…` |
| Limites | Rotas públicas por origem; login 10 falhas/15 min; recuperação 3 links/h por conta | `Parte21LimitesNasRotasPublicas` |
| Cota e saldo de SMS (Parte 23) | `internal/cotasms` (cota e saldo), CRUD com extrato. **Todo SMS pago pelo Spuri exige saldo**: a reserva é feita em `notificacoes.EnviarSMS`, o **único** caminho até ao provedor, sob trava (envios simultâneos não gastam o mesmo saldo); não existe envio sem saldo nem excedente. **Unidade = 1 SMS** por mensagem e destinatário (sem segmentos). Disponível do Spuri = `available_sms` da GoSMS − o que as academias têm por usar; consulta falhou = última leitura menos os envios depois; sem leitura ou conta `postpaid` = não envia. **GoSMS é o único provedor** (a Ziett não tem rota de saldo). Academia: comprado menos enviado, e também exige saldo no provedor; o que não sai devolve. Credenciais de estudante/encarregado não entregues ficam em `credenciais_envio_pendente` | `Parte23…`, `GoSMSCreditosECarregamentos` |
| SMS manual da academia (Parte 26) | `handlers/comunicacao/campanha_handlers.go` + `notificacoes/campanha.go`. Só usuários vinculados; filtros nunca alargam o público; contacto pela regra única; mesmo telefone e texto = 1 SMS; citação só `[usuario.nome]` (1.º nome), nunca crua; 160 depois da troca; envio exige a confirmação da prévia e `envio_id`; cota e teto diário tudo ou nada | `Parte26EnvioColetivo…` |
| Avisos académicos e financeiros (Partes 24 e 25) | `notificacoes/factos.go`; **notas e faltas nunca por SMS**; um resumo semanal só quando há registos; contacto em falta = não envia (sem repetir a tarefa); recibo e factura por e-mail ficam para a Parte 19 do Plano 2 | `Parte24…`, `Parte25…` |
| SMS agendado e automático (Parte 27) | `handlers/comunicacao/{agendamento,regras}_handlers.go` + `executores.go`; disparo pelo executor de tarefas; público resolvido **no envio** pelo mesmo caminho da Parte 26. Tabelas CRUD `sms_agendamentos`, `sms_regras`, `sms_regra_execucoes` (uma execução por ocorrência). Tolerância de **1 h**: depois expira e não se reenvia. Regra automática da instituição é **reservada à conta** dela. Spuri: só `fpp`, eventos 45 (na lista fechada) e teto `SMS_SPURI_AUTOMATICO_TETO_DIARIO`. Gatilhos por evento do sistema **não existem** | `Parte27…` |
| Compra da academia (Plano 2, Parte 25, evento 44) | `notificacoes/compras.go`: sai do **facto do ledger** que confirma o pagamento (nunca da criação da cobrança; cobre o pagamento manual, que não passa por `aplicarEfeitosPagamento`); só e-mail, a **todos** os administradores ativos com e-mail verificado; chave = cobrança + destinatário; sem motivo, referência ou telefone; divergente não conta | `Parte25AdministradoresSaoAvisadosDaCompraPaga`, `Parte25PagamentoManualDizQuemRegistou` |
| Contactos das contas-pessoa (Plano 2, Parte 50) | Secretário, professor e encarregado verificam o **próprio** e-mail (link) e telefone (SMS): as rotas são de conta (`rotaDeContaPropria`); trocar o contacto anula a verificação | `Parte50ContasPessoaVerificamEmailETelefone` |

### 5.10 Administração, auditoria e sistema (API §16, §17, §18, §20)

| Recurso | Regra · quem · estados · invariantes | Prova |
| --- | --- | --- |
| Ledger | Só inserção, com **hash encadeado**; o verificador roda por intervalo e alerta cadeia quebrada; o rebuild **aborta** se a integridade falhar; só **1 rebuild por vez** | `LedgerAppendOnlyTriggersAndIntegrityIfDatabaseAvailable`, `VerificarTodasCadeiasAcusaSoAAdulterada`, `VerificadorAlertaQuandoHaCadeiaQuebrada`, `RebuildLockRejectsConcurrentRebuildAndReleasesAfterFailure` |
| `auditoria_crud` | Só inserção, hash encadeado, na mesma transação da alteração; o banco **recusa chave proibida**; falha da auditoria desfaz a alteração | `AuditoriaCrudEhSomenteInsercao`, `AuditoriaCrudDetectaAdulteracao`, `ComAuditoriaFalhaDepoisDaAlteracaoDesfazTudo`, `AuditoriaCrudBancoRecusaChaveProibida` |
| Reconstrução | Reconstruir nunca apaga tabela CRUD; toda projeção declara suas tabelas; a ordem padrão cobre todas as registradas | `ReconstrucaoRealPreservaTabelasCRUD`, `TodaProjecaoRegistradaDeclaraSuasTabelas`, `DefaultRebuildOrderCoversAllRegisteredProjections` |
| Deleções (`GET /dominis/auditoria/delecoes`) | Exige papel `adm` ou superior (`RequireAdm`); junta **ledger** (antigas e de estudante) e **`auditoria_crud`** (administrador e academia); mais recentes primeiro | `AdminDeletadoFicaForaDoLedgerEApareceNaAuditoriaDeDelecoes` |
| Configurações do sistema | Lista aprovada de chaves, segredos mascarados, banco vence o ambiente e remover volta ao ambiente; mudança auditada "de X para Y"; algumas só valem no reinício (avisa) | `IntegrationConfiguracaoSistemaDefineEAuditaDeXParaY`, `IntegrationConfiguracaoSistemaRemoverVoltaAoAmbiente`, `IntegrationConfiguracaoSistemaAvisaQuandoSoValeNoReinicio`, `BancoVenceSobreOAmbienteEORemocaoVoltaAoAmbiente` |
| Armazenamento | Mega obrigatório (sem queda para disco local em produção); credenciais do Mega nunca aparecem em erro | `NewStorageProviderRequiresMegaCredentials`, `SanitizeMegaErrorRedigeCredenciaisDoBanco`, `InitStorageDoesNotFallbackToLocalWhenMegaConfigurationFails` |
- **Partes 21 e 22 (a confirmar):** código no contacto antigo só quando verificado; estudante escolar não verifica o próprio telefone; administrador não recupera por SMS; `ClientIP` confia em qualquer proxy, por isso os limites por origem podem ser contornados (os por conta não).

---

### 5.11 Facturação com Ulemo (API §30)

O Ulemo emite **facturas e recibos** (não é provedor de pagamento). O Spuri (para as academias) e cada academia (para estudante ou encarregado) têm **credenciais próprias**, cifradas (`sysconfig.Cifrar`, amarradas ao emissor e ao campo) e **só válidas no ambiente em que foram guardadas**. Tabelas CRUD `facturacao_emissores`, `facturacao_documentos` (trigger: emitido é imutável e nada se apaga) e `facturacao_envios_email`; o dinheiro segue em event sourcing.

| Regra | O que garante | Testes (`internal/facturacao`, `internal/handlers/finance`, `cmd/server`) |
| --- | --- | --- |
| Um comprovativo por cobrança | O gancho `aplicarEfeitosPagamento` regista **uma** FR (RC se há factura) e a reivindicação `pendente → emitindo` é atómica: webhook, consulta e reconciliação juntos não duplicam | `RegistrarEEmitirDuasVezesNuncaDuplica`, `IntegrationPagamentoConfirmadoRegistraOReciboUmaSoVez` |
| O pagamento nunca falha por causa do documento | O gancho só regista o erro; sem serviço, módulo inativo ou erro, o pagamento passa | `IntegrationFalhaOuModuloInativoDaFacturacaoNaoDesfazOPagamento`, `IntegrationSemServicoDeFacturacaoOPagamentoSegue` |
| Nunca reenviar às cegas | Falha **depois** de enviar (500, corte, tempo esgotado) = `incerto`: consulta a listagem do Ulemo e só adota um candidato único; sem candidato, só reenvia passados 3 min; vários = decisão humana | `FalhaDepoisDeProcessarAdotaODocumentoSemReenviar`, `RecusaDoUlemoAntesDeProcessar...`, `VariosCandidatosIguaisNoUlemoFicamParaDecisaoHumana`, `ProcessoQueParouDuranteAEmissaoDeixaDocumentoIncerto` |
| Recusa definitiva não repete | 400 de conteúdo = `falhou`; erro de chaves ou licença espera 1 h; só o emissor reemite | `RecusaDefinitivaNaoRepeteSozinha...`, `ErroDeConfiguracaoEsperaUmaHora...` |
| Emitido é imutável | Trigger no banco; índices únicos por cobrança e por número | `DocumentoEmitidoEImutavelENuncaEApagado` |
| Nota de crédito | Só FT ou FR emitida; soma ≤ original, mesmo em paralelo (isolamento serializável **e** `FOR UPDATE`) | `NotaDeCreditoNuncaPassaDoValorDoOriginalNemEmParalelo` |
| Módulo | Academia sem módulo não gera recibo e **não há retroativo**; o Spuri não depende de módulo | `AcademiaSemModuloNaoCriaRecibo...` |
| Sem credenciais | `manual` (padrão): fica `sem_credenciais` até o emissor emitir; `automatico`: emite ao configurar | `SemCredenciaisModoManual...`, `SemCredenciaisModoAutomatico...`, `CredenciaisDeOutroAmbienteNaoValem...` |
| Isolamento | A academia vê o que é dela; o Spuri o que emitiu; quem paga só o seu recibo; outros recebem `404` | `EscoposSoVeemEOperamOQueELesPertence`, `ReciboDoPagamentoSoParaQuemPagou`, `FacturacaoHTTP*` |
| E-mail e Mega | E-mail só ao endereço **verificado**, um por documento; PDF no Mega, uma cópia, com hash; falhas repetem e nunca afetam o documento | `SemEmailVerificado...`, `FalhaDeEmailRepete...`, `BackupFalhaRepete...` |

**Fila sem polling** (`fila.go`): tarefas em memória, carregadas por uma consulta no arranque, que dormem até a data da próxima. Quem muda o estado agenda a seguinte. Uma instância ativa, como a reconciliação.

**O Ulemo não tem ambiente de testes e a emissão real é fiscal.** Os testes usam `ulemosim`, que segue o contrato documentado e sabe falhar. As regras fiscais iniciais (isenção `M11`, grupo `SE`/`SG`, FR sem factura, preço sem imposto) e as dúvidas para o suporte do Ulemo estão no Plano de Atualizações 1, Parte 12: **não as tratar como confirmadas**.

## 6. A confirmar (o código faz, o plano não diz — não foi inventado)

1. **Quem pode cada ação do financeiro** (alguns recursos têm a proteção só na API §19; os testes provam o isolamento por escopo, não a matriz completa de papéis).
2. **SMS por academia** (regra 12): o envio automático e a cota são das Partes 23 e 27, ainda não implementadas.
3. **Catálogo exato de permissões do secretário**: está em `internal/permissoes`; este arquivo não o reproduz. Conferir lá antes de afirmar uma permissão.
4. **E-mail em conflito e vínculo em conflito**: a projeção antiga descartava em silêncio; na 2B-4 passaram a **ser recusados com erro** (decisão de segurança desta tarefa). Confirmar se algum fluxo dependia do silêncio.
5. **Agregados convertidos ainda têm `Apply`/replay** para ler eventos antigos (o admin FPP real tem eventos no ledger). Os testes de agregado que "recarregam do ledger" (ex.: `SecretarioCriarNormalizaPermissoesERecarregaDoLedger`) exercitam esse caminho, que **não é mais o de produção**. Limpeza candidata (a 2B-5 também deixou `DadosPessoaisAtualizadosEvent` e `TelefoneEncarregadoAlteradoEvent` só para ler o ledger antigo).
6. **Efeito de evento sobre tabela por gancho do repositório**: o plano (regra 18) previa uma "projeção de efeito" registrada; a 2B-4 usou um gancho na transação do repositório (mais forte: atômico com o evento). Confirmar a escolha.
7. **Isolamento de academia na leitura de `/eventos/:event_id`** e outras rotas de auditoria do ledger: provado só para o estudante (`PodeAuditarEstudante*`).
8. **Retenção legal dos dados do estudante** (ponto 73 do plano): depende do jurídico.
9. ~~Correção de nota recalcular a avaliação final sozinha~~ — **resolvido** na Parte 2 do Plano 2 (Tarefa 153): o recálculo está em vigor, para escolar e superior, e provado por `RecalculoRefazAAvaliacaoFinalDesdeOPrimeiroCalculo` e `RecalculoNoEnsinoSuperior`. O teste saltado `HTTPIntegrationCorrigirNotaRecalculaAvaliacaoFinal` ficou superado por eles.
10. **Falta histórica sem período continuar listável e corrigível**: o teste `FaltasPeriodo15HistoricaSemPeriodoListavelECorrigivel` está **saltado** ("ver Tarefa 50, Seção 3.1 — requer decisão de design"). Mesma observação.

## 7. Estados e decisões que quebram fácil (leia antes de mexer)

- **Nunca** reabilitar escrita de evento para um tipo convertido: `ValidarEventoParaLedger` recusa (`ErrLedgerTipoConvertido`) e há teste.
- **Nunca** pôr `senha_hash`, código ou token em payload de auditoria ou de evento; chaves proibidas são recusadas na gravação e **por trigger**. A chave `codigo` é proibida (ela é o código de verificação): o código da conta vai como `codigo_conta`.
- `projection_*` convertidas **não** entram em `TRUNCATE`. Uma FK de tabela CRUD para tabela reconstruível é recusada pelo gestor de rebuild.
- `AnoLetivoAcademia` precisa do **ID derivado** (`aggregates.AnoLetivoAcademiaID`). Use `apoio.CarregarAnoLetivoDaAcademia`; em teste, `testsupport.DefinirAnoLetivoParaTeste`.
- Os testes de integração só rodam de verdade com PostgreSQL descartável: `RUN_POSTGRES_INTEGRATION=1` e `SPURI_RUN_DB_INTEGRITY_TESTS=1` com `DATABASE_URL`. Vários testes **assumem banco vazio** (códigos fixos): recrie o banco entre execuções completas. Isto é uma fragilidade antiga, não de uma tarefa.

---

## 8. Como criar ou atualizar um plano de atualizações (29-1, parte 2)

**Estrutura do arquivo** (`docs/Planos de Atualização/Plano de Atualizações N.md`), nesta ordem: (1) título e **cabeçalho com a base verificada** (repositório, `main` @ commit, o que foi executado e o que **não** foi); (2) **O que mudou nesta versão** (lista numerada, uma entrada por atualização, com data); (3) **Como acompanhar o andamento**; (4) **Visão geral** (tabela: Parte · nome · depende de · Estado · Tarefa) e **Ordem de execução**; (5) **Termos usados**; (6) **Regras que valem para todas as partes**; (7) as **Partes**, agrupadas em **Fases**; (8) **Anexos**; (9) **Interpretações adotadas e pontos a confirmar** (tabela numerada); (10) **O que ainda preciso receber**; (11) **Fora do escopo**; (12) **Registro de andamento** (última seção, uma linha por entrega).

**Divisão.** Fase = tema; Parte = unidade que cabe em uma ou duas tarefas. Quando uma Fase cresce a ponto de atrapalhar a leitura ou tem ritmo próprio, **separe em outro plano** (a Gestão acadêmica foi para o Plano 2) e deixe no plano de origem um ponteiro e a explicação.

**Numeração.** Partes numeradas em sequência (`1, 2, 2B, 3…`); entregas de uma Parte `NN-n` (ex.: `2B-4`, `29-1`). **Número de tarefa e de migration não são pré-atribuídos**: cada tarefa os reserva ao começar, conferindo o último em `origin/main` (`ls "docs/Tarefas feitas"`, `ls migrations | tail`).

**Ordem por prioridade:** (1) segurança e perda de dado; (2) o que **destrava** outras Partes; (3) o que o usuário **vê**; (4) melhoria.

**Cada Parte escreve:**
- **Estado:** `Pendente` · `Parcial` · `Implementado ✅` (✅ no fim do título quando implementada).
- **Depende de:** Partes ou entregas específicas; só está liberada quando a dependência está `Implementado` (ou o item específico está `[x]`).
- **Já existe:** o que o código **já faz**, **sempre conferido no código, com o commit** — nunca de memória.
- **Regras:** o comportamento pedido, em frases verificáveis.
- **Entregas:** `[ ]` / `[x]` com `(Tarefa N)`; ao fechar todas, mude o Estado e a linha da Visão geral.

**Ao atualizar:** corrija a regra no texto se a implementação a mudou; acrescente linha ao Registro de andamento (data, o que foi feito, tarefa, versão da API, migration); renove a base verificada no cabeçalho; **o plano atualizado vai em toda entrega de back-end**, no zip, junto da tarefa e da `Documentação da API.md`. Uma entrega **só de plano** também termina com o bloco git de 9.4.

**Decisão pendente:** escreva o padrão adotado marcado **(a confirmar)**, registre na tabela de Interpretações e pergunte ao usuário só o que muda o resultado.

---

## 9. Como criar uma tarefa (29-2)

### 9.1 Princípios (valem nos dois modos)

1. **Analise antes de implementar.** Backend: `db/`, `aggregates`, `models.go`, `handlers`, `projections` e a `Documentação da API.md`. Leia **todos** os arquivos relevantes, não só o que parece óbvio. Para tudo o que o usuário não instruiu, escolha **a melhor opção para a segurança do sistema** e deixe claro que escolheu.
2. **Ambiguidade:** escolha a interpretação mais razoável, diga qual foi e pergunte **no fim, só o que muda o resultado**.
3. **Valide de verdade** o que puder: PostgreSQL real, migrations do zero, testes de integração ligados. O que não foi possível validar é dito, com o motivo. Documente falhas que **já existiam** em `main` para não serem atribuídas à tarefa.
4. **Cada regra crítica tem teste e ciclo reverter → falhar → restaurar.** Reverta a regra, veja o teste falhar, restaure e veja passar.
5. **Documento de tarefa** pelo `docs/Tarefas feitas/Modelo de Tarefa - Backend.md`: só **explica o que foi atualizado e onde** (arquivo → função ou trecho e linha → o que mudou), **sem código de implementação**, com a evidência real da validação, a ordem de deploy e o **fora de escopo**.
6. **Numeração:** continue a sequência do repositório (última em `docs/Tarefas feitas/`). **Pendente** nasce em `docs/Lista de Tarefas/` com `Estado: pendente`; tarefa já implementada nasce em `docs/Tarefas feitas/` com `Estado: feito` e a seção Resultado.
7. **Base e divergência:** diga o commit de `main` usado como base e dê o comando para detectar divergência antes de substituir (`git fetch origin && git diff --stat <hash> origin/main -- <arquivos>`).
8. **Ordem de deploy** entre backend e frontend, dita explicitamente; **fora de escopo** listado.
9. **Apagar, renomear ou mover** arquivo: liste **cada caminho**, e confira com `git ls-tree` que existe na base.
10. **Atualize junto:** `Documentação da API.md` (e a versão no topo, na tabela 1.2 e no `LABEL version` do `Dockerfile`), este `CLAUDE.md` se uma regra mudou, e o plano.
11. **Termine com UM bloco de comandos git por repositório**, na ordem de deploy (formato em 9.4).

### 9.2 Modo A — pelo site do Claude (sem acesso ao repositório vivo)

Reconheça: você recebeu **zips** do repositório (ou links), tem um sandbox e **não** tem o repositório como diretório de trabalho com `git` remoto autenticado.
- Trabalhe numa cópia; `git fetch origin main` pode falhar em repositório privado: diga a base que usou e **dê o comando** para o usuário conferir.
- Entregue **um pacote zip por repositório** com os **arquivos completos e atualizados** (nunca patches), na **mesma estrutura de pastas** do repositório, para o usuário **copiar por cima da raiz**. Cada arquivo substitui o existente por inteiro.
- Entregue o documento da tarefa e o plano **dentro do zip**.
- O bloco git **assume que o zip já foi copiado por cima da raiz**: só faz a parte do git.

### 9.3 Modo B — Claude Code no CLI (com o repositório)

Reconheça: o diretório de trabalho **é** o repositório e você tem `git`.
- **Altere o código direto**, rode a validação (seção 10) e **não gere zip**.
- Edite no repositório o **documento da tarefa** e o **plano**; atualize a `Documentação da API.md`.
- Antes de começar, `git fetch origin main` e confira se a base mudou; reserve número de tarefa e de migration conferindo `origin/main`.
- **Faça o commit você mesmo**, com **o mesmo texto de commit** do modo A (formato em 9.4). Só faça `git push` se o usuário pedir.
- Apagar, renomear e mover: use `git rm` e `git mv` direto.

### 9.4 Bloco git (modo A) e texto de commit (os dois modos)

Um único bloco por repositório, na ordem de deploy, **só comandos git**, encadeados com `\` e `&&` (se um passo falhar, nenhum seguinte roda; o `git push` entra **na mesma linha do `git commit`**, porque uma linha que comece por `&&` depois do `EOF` é erro de sintaxe), caminhos relativos à raiz entre aspas se tiverem espaço:

```
git rm -q -- <caminhos> \          # omita se não houver o que apagar
&& git mv <origem> <destino> \     # omita se não houver o que renomear ou mover
&& git add -A \
&& git commit -F - <<'EOF' && git push origin main
tipo(escopo): resumo (tarefa N)

- item
- item
EOF
```

**Vale para toda entrega de pacote**, com ou sem tarefa (só plano ou só documentação incluídos): o bloco vem em ```` ```bash ````, precedido de **"Back-end:"** ou **"Front-end:"**. Sem tarefa, o título não leva `(tarefa N)`.

Mensagem em **ASCII, sem acentos**: título `tipo(escopo): resumo (tarefa N)`, linha em branco e linhas `- item`. Se não houver o que apagar, renomear ou mover, **diga isso** e comece o bloco em `git add -A`.

## 10. Validação mínima antes de entregar

```bash
gofmt -l .                      # nada além de arquivos com fim de linha CRLF antigos
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=postgres://… \
  JWT_SECRET=<qualquer valor de teste com 32+ caracteres> go test -p 1 -count=1 ./...
```

Banco **novo** para cada execução completa (ver seção 7). Migrations aplicadas do zero. Para cada regra crítica: reverter → falhar → restaurar.

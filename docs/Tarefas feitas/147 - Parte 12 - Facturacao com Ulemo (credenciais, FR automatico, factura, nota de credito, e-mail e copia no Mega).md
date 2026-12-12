# (feito) Tarefa 147 — Parte 12 — Facturação com Ulemo: credenciais, comprovativo automático, factura, nota de crédito, e-mail e cópia no Mega (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `10186cf` (Tarefa 146)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** **este backend vai antes da Tarefa 51 do `rastreio-frontend`.** O frontend atual **não é afetado** (só se acrescentam rotas e um gancho; nenhum campo ou rota existente muda). Sem esta tarefa em produção, a página `/facturacao` e o recibo no detalhe do pagamento (Tarefa 51) mostrariam erro de rede.

---

## Contexto

Parte 12 do `Plano de Atualizações 1.md`: **Facturação com o Ulemo**. O Ulemo é provedor de **facturas e recibos** (não de pagamento). Quem emite: o **Spuri** (para a academia que paga um módulo) e **cada academia** (para estudante ou encarregado), cada um com as suas credenciais Ulemo. O comprovativo sai sozinho quando o pagamento é confirmado, inclusive o marcado como pago fora da plataforma (Parte 11).

**Decisões do usuário nesta entrega (2026-12-12):** (1) usar a **FR (factura/recibo)** em vez de factura mais recibo, desde que o Ulemo a emita sem depender de outros documentos; (2) o que fazer **quando faltam credenciais** é uma **configuração de cada emissor** (academia e Spuri), com `manual` por omissão; (3) a emissão do Spuri **não depende** de o módulo ser pago, mas o código fica no pacote do módulo; (4) nota de crédito **reservada à conta da academia**; (5) as dúvidas ficam no plano, com um exemplo simples cada, para o usuário perguntar ao suporte do Ulemo.

## Decisões de design

- **Pacote novo `internal/facturacao`** (regra) + `internal/handlers/facturacao` (HTTP) + `internal/facturacao/ulemosim` (Ulemo **simulado** do contrato, só para testes). O Ulemo não tem ambiente de testes e a emissão real é fiscal; por isso toda a prova corre contra o simulador, que também sabe falhar de formas controladas (recusa, 500 antes e depois de processar, corte da ligação).
- **O que sai no pagamento:** **FR**, um só documento, sem depender de outro. Só se a cobrança já tem uma **FT** emitida por ação do emissor sai um **RC** ligado a ela (senão facturava-se duas vezes). O contrato do Ulemo para a FR **não está detalhado** na documentação: foi montada com os campos da FT (sem vencimento) mais os valores entregues. **É a primeira pergunta ao suporte** (plano, Parte 12).
- **Gancho único e idempotente:** `aplicarEfeitosPagamento` (o mesmo que aplica os efeitos de webhook, consulta, reconciliação e pagamento manual) regista o documento **depois** dos efeitos de negócio e **só regista o erro**: o pagamento nunca falha por causa do documento. Índice único por cobrança (`FR`/`RC`) e reivindicação atómica `pendente → emitindo` garantem **um** documento mesmo com chamadas simultâneas.
- **Falha classificada, nunca reenvio às cegas** (`ErroUlemo`): *não enviado* (ligação recusada, 429) repete com recuo; *configuração* (chaves, licença, assinatura) espera pelo menos 1 hora; *validação* (o Ulemo recusou o conteúdo) vira `falhou` e só o emissor reemite; *incerto* (500, tempo esgotado, corte depois de enviar) vira `incerto`: consulta a listagem do posto e **adota** um documento igual (tipo, valor, NIF, dia) se houver **exatamente um** ainda não ligado a outro nosso, só reenvia se não houver nenhum passados 3 minutos, e se houver vários deixa para uma pessoa. A listagem não traz `referenciaInterna` (pergunta 7 do plano).
- **Credenciais:** uma linha por emissor em `facturacao_emissores`; as chaves são cifradas com `sysconfig.Cifrar` **amarradas ao emissor e ao campo** (copiar o texto cifrado para outro campo não decifra), verificadas no Ulemo (consulta de leitura) antes de guardar, e **só valem no ambiente em que foram guardadas** (chaves de teste nunca emitem em produção). A resposta devolve só a ponta mascarada; a auditoria também.
- **Sem polling (NeonDB):** fila em memória carregada por uma consulta no arranque; o laço dorme sem timer enquanto está vazia e até à data da próxima tarefa quando não está; quem muda um estado agenda a tarefa seguinte. Mesmo padrão da reconciliação de cobranças. Uma instância ativa.
- **Imutável no banco:** trigger em `facturacao_documentos` (emitido não muda nos campos fiscais; nada se apaga); índices únicos por cobrança e por número do emissor. Tabelas CRUD novas registadas em `TabelasCRUD` (regras 17 e 18 da Parte 2B); auditoria na mesma transação.
- **Quem vê o quê:** a academia vê o que é dela (emitido por ela ou pelo Spuri para ela), mas do que o **Spuri** emitiu só vê o resultado (nada de estado interno, erro ou tentativas); o FPP vê a emissão do Spuri; quem pagou vê só o seu recibo (outros recebem `404`, e o erro interno de emissão nunca chega ao pagador).
- **Permissões do secretário:** `financeiro.ver` consulta; `financeiro.gerir` emite factura e reemite; **credenciais, configuração fiscal e nota de crédito são reservadas** à conta da academia.
- **Módulo:** rotas da academia declaradas em `rotasFacturacao` (consultar passa com o módulo inativo); recibos de pagamento e rotas `/admin/facturacao` isentas. Academia sem módulo **não gera recibo e não há retroativo** ao reativar; o Spuri emite sem módulo.
- **Cliente:** não há NIF de estudante nem de encarregado no sistema, então "consumidor final" (`999999999`) com o nome do pagador (o encarregado, no nível escolar) e o estudante na descrição; nos módulos do Spuri, a academia com o NIF dela.
- **Cópia no Mega e e-mail:** uma cópia por documento (caminho determinístico, `List` antes de enviar), hash SHA-256 conferido ao ler; e-mail ao endereço **verificado** (regra única de contato), um por documento e destinatário, com o PDF em anexo (função nova `SendBrevoEmailComAnexo`; as de envio existentes não mudam). Falhas repetem com recuo (1 min a 6 h, até 12 tentativas) e nunca afetam o documento.

## O que foi atualizado e onde

**9 arquivos alterados + 20 novos (incluindo este documento).**

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/156_facturacao.sql` (**novo**) | `facturacao_emissores` (l. 17), `facturacao_documentos` (l. 56), trigger `facturacao_documentos_proteger` (l. 136), `facturacao_envios_email` (l. 176) | Três tabelas CRUD, checagens de coerência, trigger de imutabilidade e índices únicos (um comprovativo por cobrança, uma factura por cobrança, número por emissor) |
| `internal/facturacao/tipos.go` (**novo**) | `Escopo` (l. 91), `AmbienteAtual` (l. 108), `Emissor` (l. 116), `Documento` (l. 151), `ReciboDoPagamento` (l. 200) | Constantes, erros de negócio e tipos públicos |
| `internal/facturacao/ulemo.go` (**novo**) | `Cliente` (l. 83), `Emitir` (l. 150), `Listar` (l. 192), `linkConfiavel` (l. 240), `BaixarPDF` (l. 253), `classificarFalhaDeRede` (l. 285), `classificarResposta` (l. 309) | Cliente HTTP do contrato do Ulemo; classificação das falhas; só baixa PDF de `ulemo.ao` por HTTPS (ou da base configurada) |
| `internal/facturacao/pedido.go` (**novo**) | `Fiscal.Validar` (l. 49), `FiscalPadrao` (l. 69), `artigoJSON` (l. 125), `MontarPedido` (l. 170) | Pedidos de FT, FR, RC e NC; regras fiscais; preço unitário sem imposto |
| `internal/facturacao/servico.go` (**novo**) | `NovoServico` (l. 52), `credenciaisDoEmissor` (l. 158), `SalvarConfiguracao` (l. 190), `SalvarCredenciais` (l. 277), `RemoverCredenciais` (l. 372), `liberarSemCredenciais` (l. 406) | Configuração e credenciais por emissor, cifra, verificação no Ulemo e auditoria |
| `internal/facturacao/documentos.go` (**novo**) | `escopoEnxerga` (l. 122), `RegistrarPagamento` (l. 158), `EmitirFactura` (l. 283), `ReemitirDocumento` (l. 360), `EmitirNotaCredito` (l. 416), `tentarEmissao` (l. 505), `registrarFalha` (l. 575), `pedidoParaEnvio` (l. 601), `concluirEmissao` (l. 628), `verificarIncerto` (l. 652) | Registro do comprovativo, emissão com reivindicação atómica, política de falhas, verificação de documentos incertos, factura, reemissão e nota de crédito |
| `internal/facturacao/cobranca.go` (**novo**) | `dadosDoDocumento` (l. 113), `descreverCobranca` (l. 173) | Leitura da cobrança do ledger; cliente, artigo e forma de pagamento |
| `internal/facturacao/fila.go` (**novo**) | `novaFila` (l. 52), `PrepararFila` (l. 106), `Executar` (l. 165), `executarTarefa` (l. 198), `recuo` (l. 230) | Fila em memória sem polling; recuo; teto de 12 tentativas |
| `internal/facturacao/copia_envio.go` (**novo**) | `caminhoBackup` (l. 29), `pdfDoDocumento` (l. 39), `guardarCopia` (l. 68), `destinatarioEmail` (l. 134), `criarEnvio` (l. 165), `enviarEnvio` (l. 190), `EmailPadrao` (l. 257) | Cópia única no Mega com hash; e-mail ao endereço verificado, idempotente |
| `internal/facturacao/consultas.go` (**novo**) | `Listar` (l. 15), `enriquecer` (l. 73), `Leitor.pertence` (l. 172), `ReciboDaCobranca` (l. 217), `RecibosDasCobrancas` (l. 227), `PDFDaCobranca` (l. 243), `vistaDeDocumentoAlheio` (l. 261) | Listagem por escopo, visão de quem pagou, PDF; o que uma academia não vê da emissão do Spuri |
| `internal/facturacao/ulemosim/ulemosim.go` (**novo**) | `Novo` (l. 63), `validarEEmitir` (l. 226), `listar` (l. 314) | Ulemo simulado do contrato (cabeçalhos, validações da secção 7, listagem, PDF) com injeção de falhas; só importado por testes |
| `internal/handlers/facturacao/handlers.go` (**novo**) | `NovoGrupoAcademia` (l. 31), `NovoGrupoAdmin` (l. 48), `responderErro` (l. 71), `SalvarCredenciais` (l. 139), `EmitirNotaCredito` (l. 304), `leitor` (l. 344), `ReciboDaCobranca` (l. 373), `RecibosEmLote` (l. 395), `PDFDoRecibo` (l. 426) | HTTP: emissor (academia ou FPP), documentos, PDF com cabeçalhos seguros e recibo de quem pagou |
| `internal/handlers/efeitos_pagamento.go` | `aplicarEfeitosPagamento` (l. 30), `registrarComprovativo` (l. 41), `aplicarEfeitosDeNegocio` (l. 56) | O corpo anterior passou para `aplicarEfeitosDeNegocio`; o novo `aplicarEfeitosPagamento` chama-o e depois regista o comprovativo, sem nunca falhar o pagamento |
| `internal/finance/identificador.go` (**novo**) | `Service.CobrancaIDDe` (l. 12) | Resolve o identificador do gancho para o id interno da cobrança (só leitura) |
| `internal/services/brevo_anexo.go` (**novo**) | `SendBrevoEmailComAnexo` (l. 32) | Envio com um PDF em anexo (limite de 3 MB); as funções de envio existentes não mudam |
| `internal/db/politica_eventsourcing.go` | `TabelasCRUD` (l. 317) | Registra `facturacao_emissores`, `facturacao_documentos` e `facturacao_envios_email` como CRUD |
| `internal/modulos/rotas.go` | `rotasFacturacao` (l. 219), isentas (l. 285), `add(rotasFacturacao, …)` (l. 447) | Declara as rotas da academia no módulo Facturação e isenta recibos e `/admin/facturacao` |
| `internal/permissoes/rotas.go` | bloco "Facturação (Parte 12)" (l. 224) | `financeiro.ver`, `financeiro.gerir` e rotas reservadas à academia |
| `cmd/server/main.go` | `initFacturacao` (l. 304), chamada (l. 99), rotas da academia (l. 521), rotas do FPP (l. 884) | Cria o serviço e a fila, e regista as 23 rotas novas |
| `Documentação da API.md` | cabeçalho, tabela de versões, índice, **seção 30** | **API 7.1.0 (MINOR)**: contrato completo da Facturação |
| `Dockerfile` | `LABEL version` | 7.0.3 → 7.1.0 |
| `CLAUDE.md` | mapa do repositório e seção 5.11 | Regras da Facturação, com o teste de cada uma |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | Parte 12, visão geral, interpretações 89 a 98, **perguntas 1 a 14 para o Ulemo e o contabilista**, registro | Parte 12 marcada como implementada, com decisões e as dúvidas com exemplo simples |
| `cmd/server/facturacao_http_integration_test.go`, `internal/facturacao/{unit,helpers,integracao}_test.go`, `internal/handlers/facturacao_gancho_integration_test.go` (**novos**) | — | 55 testes novos |
| `docs/Tarefas feitas/147 - …md` (**novo**) | — | Este documento |

### Contrato da API (resumo; completo na seção 30 da Documentação)

- **Academia** (módulo Facturação; consultar passa com o módulo inativo): `GET/PUT /facturacao/configuracao`, `PUT/DELETE /facturacao/credenciais`, `GET /facturacao/documentos` (filtros `tipo`, `estado`, `cobranca_id`, `backup_estado`, `limite`, `deslocamento`), `GET /facturacao/documentos/:id` e `/:id/pdf`, `POST /facturacao/facturas`, `POST /facturacao/documentos/:id/emitir`, `POST /facturacao/documentos/:id/notas-credito`.
- **Quem pagou** (estudante, encarregado, academia, secretário, FPP): `GET /facturacao/recibos?cobranca_ids=…` (até 50), `GET /facturacao/recibos/cobranca/:cobranca_id` e `/pdf`.
- **Spuri (só FPP):** os mesmos sob `/admin/facturacao/…`.
- **Erros:** `400` validação, `403` módulo inativo (`MODULO_INATIVO`) ou secretário sem permissão ou ação reservada, `404` não é de quem pergunta, `409` sem credenciais ou estado que não permite, `422` o Ulemo recusou as chaves, `503` Ulemo indisponível.
- **Configuração nova:** variável opcional `ULEMO_BASE_URL` (padrão `https://iba.ulemo.ao/api/integration/v1`).

## Validação realizada

**Ambiente:** Go 1.24.13 (pacote `golang-1.24-go`, o mesmo do CI) e PostgreSQL 16.16. O proxy de módulos do Go não é alcançável deste ambiente: usei uma **cópia** do `go.mod` fora do repositório com espelhos do GitHub para `golang.org/x/*`, `google.golang.org/protobuf` e `gopkg.in/yaml.v3`; `go.mod` e `go.sum` do repositório **não foram tocados**.

**Baseline de `main` @ `10186cf`** (sem a mudança), banco limpo: tudo `ok`, exceto uma falha que já existe (ver abaixo).

**Clone novo de `main` @ `10186cf` com a pasta `rastreio-backend/` copiada por cima:**

```
gofmt -l .        → (vazio)
go build ./...    → ok
go vet ./...      → ok
go test (todos os pacotes, bancos limpos):
  ok  spuri/internal/facturacao      (46 testes novos: 19 de unidade + 27 com PostgreSQL e o Ulemo simulado)
  ok  spuri/internal/handlers        (3 testes novos do gancho de pagamento)
  ok  spuri/cmd/server               (6 testes novos pela API, inclusive o encarregado a ver o recibo do educando; mais todos os de rotas, módulos e permissões)
  ok  todos os outros pacotes, exceto a falha antiga abaixo
2.ª execução no mesmo banco: facturacao, handlers e cmd/server → ok
go test -race ./internal/facturacao → ok
```

Migrations aplicadas do zero (banco recriado) e reaplicadas. **55 testes novos** no total; nenhum pulado.

**Regra desfeita → teste que caiu** (cada uma desfeita, o teste executado, e restaurada; no fim os pacotes passam):

| # | Regra desfeita | Teste que falhou |
| --- | --- | --- |
| 1 | Reivindicação atómica `pendente → emitindo` sem a condição de estado | `TestRegistrarEEmitirDuasVezesNuncaDuplica` |
| 2 | Falha incerta tratada como pendente (reenvio às cegas) | `TestFalhaDepoisDeProcessarAdotaODocumentoSemReenviar`, `TestRecusaDoUlemoAntesDeProcessarVoltaAPendenteSoDepoisDeVerificar` |
| 3 | Nota de crédito sem o limite de valor | `TestNotaDeCreditoNuncaPassaDoValorDoOriginalNemEmParalelo` |
| 4 | Nota de crédito sem `FOR UPDATE` no original | **nenhum caiu** (ver nota) |
| 5 | Sem a checagem de módulo inativo | `TestAcademiaSemModuloNaoCriaReciboENaoHaRetroativoAoReativar` |
| 6 | O escopo enxerga documentos de qualquer emissor | `TestEscoposSoVeemEOperamOQueELesPertence` |
| 7 | A academia vê os erros internos da emissão do Spuri | `TestEscoposSoVeemEOperamOQueELesPertence` |
| 8 | Credenciais de outro ambiente passam a valer | `TestCredenciaisDeOutroAmbienteNaoValemNemSaoUsadas` |
| 9 | Cópia adulterada aceita (sem conferir o hash) | `TestBackupFalhaRepeteSemAfetarODocumentoEDetectaCorrupcao` |
| 10 | E-mail para endereço não verificado | `TestSemEmailVerificadoRegistraENuncaEnviaParaOutroEndereco` |
| 11 | E-mail enviado sem respeitar a espera do recuo | `TestFalhaDeEmailRepeteComRecuoESoSaiUmaVez` |
| 12 | O pagamento deixa de registar o recibo | `TestIntegrationPagamentoConfirmadoRegistraOReciboUmaSoVez` |
| 13 | Falha da facturação passa a derrubar o pagamento | `TestIntegrationFalhaOuModuloInativoDaFacturacaoNaoDesfazOPagamento` |
| 14 | Credenciais e nota de crédito deixam de ser reservadas à academia | `TestFacturacaoHTTPSecretarioConformeAsPermissoes` |
| 15 | Sem o trigger de imutabilidade | `TestDocumentoEmitidoEImutavelENuncaEApagado` |
| 16 | Sem os índices únicos (comprovativo por cobrança; número) | `TestDocumentoEmitidoEImutavelENuncaEApagado` |

**Nota sobre o 4:** o limite da nota de crédito tem **duas** proteções: o `FOR UPDATE` e a transação **serializável** que o repositório já usa em toda escrita auditada. Tirando só a primeira, a segunda ainda impede a soma passar do original, por isso o teste continua a passar; o `FOR UPDATE` fica como defesa em profundidade (o teste em paralelo só cai se as duas forem desfeitas, como no ciclo 3).

**O que não foi possível validar:** a emissão **real** no Ulemo. Ele não tem ambiente de testes; o contrato da **FR** não está detalhado na documentação dele (foi montada por dedução) e as regras fiscais iniciais (`M11`, grupo `SE`, IVA do Spuri) são valores a confirmar. Tudo foi provado contra o simulador do contrato documentado. A primeira emissão em produção deve ser **acompanhada** (perguntas 1 a 14 do plano).

## Falha antiga que não é desta tarefa

1. **`internal/projections` — `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao`** falha em `main` @ `10186cf` **sem** esta mudança, num banco limpo: o teste insere o administrador FPP de arranque sem a linha de e-mail verificado em `credenciais_conta` (as credenciais saíram do ledger na 2B-2) e espera encontrá-lo na lista de notificação.
2. **Pacotes que partilham o mesmo banco, em sequência:** depois de `internal/handlers` e de outros pacotes terem corrido no mesmo banco, os testes `TestFaltasPeriodo*` e `TestHTTPIntegrationCorrigirNotaEFalta` de `cmd/server` falham no rebuild (`handleNotasRegistradas … uuid ""`) por eventos deixados por outros testes. Acontece igual em `main` sem esta mudança (mesma sequência) e **não acontece** com um banco limpo por grupo de pacotes. Corra `cmd/server` num banco limpo.

## Como aplicar

1. **Confirme que a base não mudou:** `git fetch origin && git diff --stat 10186cf origin/main -- CLAUDE.md Dockerfile "Documentação da API.md" cmd/server/main.go "docs/Planos de Atualização/Plano de Atualizações 1.md" internal/db/politica_eventsourcing.go internal/handlers/efeitos_pagamento.go internal/modulos/rotas.go internal/permissoes/rotas.go`. Vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base — não substitua e avise. Confirme também que `migrations/156_*` não existe em `origin/main` (`git ls-tree origin/main migrations/ | grep 156`).
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos.
3. **Verifique** (abaixo) e faça o commit com o bloco git entregue.
4. **Depois do deploy, antes da primeira emissão real:** o FPP configura as credenciais Ulemo **do Spuri** em `/facturacao` (menu do administrador) e cada academia as dela. Os pagamentos de módulo confirmados antes disso ficam `sem_credenciais` (modo manual) e o FPP os emite com «Emitir». **Acompanhe a primeira emissão** e confira o documento no painel do Ulemo. Confirme que `ENV=production` está definido (é ele que escolhe o ambiente `Production` do Ulemo).

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

`gofmt` vazio; `build` e `vet` limpos; `go test ./...` com **todos `ok`**, exceto a falha antiga nº 1 acima. Os testes de integração só correm com um PostgreSQL de teste descartável: `RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=postgres://… go test ./...` (um banco limpo por grupo de pacotes: ver a falha antiga nº 2).

## Fora de escopo

- **Frontend** (página `/facturacao`, recibo e factura no detalhe do pagamento): Tarefa 51 do `rastreio-frontend`.
- **Pacotes de SMS** (Parte 23): geram recibo do Spuri quando a cobrança deles levar `academia_pagadora`, como a dos módulos; isso é dessa parte.
- **Emissão real validada no Ulemo** e as regras fiscais definitivas: dependem das respostas às perguntas 1 a 14 do plano.
- **Alerta por notificação** quando a cópia no Mega falha (hoje: `[ALERTA]` no log e o filtro `backup_estado=falhou` do FPP).
- **Recibos de pagamentos anteriores a esta entrega** (não há retroativo), de pagamentos confirmados com o processo caído no instante exato, e o **acompanhamento do estado fiscal** na AGT depois de `SUBMETIDO`.
- Notificações do núcleo (Partes 21 e 25): o e-mail do recibo usa o `brevo_mailer` existente.

## Checklist

- [x] Base conferida (`main` @ `10186cf`, sem alterações em `origin/main` no momento da entrega)
- [x] Arquivos copiados (9 alterados, 20 novos); migration 156 sem conflito de número
- [x] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [x] `go test` — `ok` (exceto a falha antiga nº 1, que já existia em `main`)
- [x] Estado **feito**, secção **Resultado** adicionada, documento em `docs/Tarefas feitas/`

## Resultado

A Facturação do backend está implementada e provada contra o Ulemo simulado: o pagamento confirmado gera **um** comprovativo (FR, ou RC se havia factura), emitido com repetição segura (nunca reenvia às cegas), guardado no Mega, enviado por e-mail ao endereço verificado e disponível para quem pagou; a academia e o Spuri têm credenciais próprias, cifradas e por ambiente; factura, nota de crédito e reemissão funcionam por ação do emissor, com as permissões do secretário respeitadas. **Desvio do plano:** o recibo automático é a **FR**, e não um RC com factura automática, por decisão do usuário; o RC só existe quando a cobrança já tinha factura. Pendente fora do código: responder às 14 perguntas do plano e acompanhar a primeira emissão real.

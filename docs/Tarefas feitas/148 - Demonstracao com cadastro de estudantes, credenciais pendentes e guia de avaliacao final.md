# (feito) Tarefa 148 — Demonstração com cadastro de estudantes, credenciais pendentes e guia de avaliação final (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `23f2e71` (Tarefa 147)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** **este backend vai antes da Tarefa 52 do `rastreio-frontend`.** O frontend atual **não quebra** com ele (só se acrescentam rotas e um campo; a demonstração passa a deixar cadastrar estudantes, o que o frontend antigo ainda bloqueia na tela). Sem esta tarefa em produção, as páginas novas da Tarefa 52 (guia de avaliação final, guias para administradores e credenciais) recebem `404`.

---

## Contexto

Urgência **fora dos planos de atualização**: uma instituição de ensino superior quer agendar uma demonstração gratuita. Pedido nesta entrega (a 1ª de várias, combinadas por ordem): **credenciais pendentes da demonstração**, **guia de avaliação final** e o **passo do Guia de Configuração**. O restante do pedido (professor e vínculo de turma, solicitação de cadastro de academia, estado "anexação do documento NIF pendente", encarregado mais velho que os educandos, navegação por módulos e `/assinatura`) fica para as entregas seguintes (ver *Fora de escopo*).

O que o código real mostrou antes de mexer:

- A demonstração **bloqueava** o cadastro de estudante e de encarregado (recurso excluído) e o limite de estudantes dela era 0.
- O cadastro de secretário e de professor já exige e-mail e envia as credenciais por e-mail durante a demonstração (Tarefa 141); nada a mudar no backend.
- A avaliação final do superior **ainda é configurável** pela academia (é a Parte 3 do Plano de Atualizações 2, pendente). Esta tarefa só **acrescenta** o novo modelo (guia em PDF); a remoção do código da configuração é a próxima tarefa (nota no Plano 2).
- O PDF do alvará já era opcional no cadastro de academia; o estado "pendente" dele fica para a entrega da academia.

## Decisões de design

1. **Demonstração permite cadastrar, mas não envia.** O recurso excluído da demonstração passa a ser só `envio_credenciais_estudantes` (antes: `cadastro_estudantes` e `cadastro_encarregado`). O mesmo recurso barra o reenvio (`POST /estudantes/:codigo/credenciais/reenviar`) e o envio das pendentes.
2. **Teto de 500 estudantes na demonstração** (`LimiteEstudantesDemonstracao`). A demonstração não tem limite contratado; sem teto o cadastro seria sempre recusado.
3. **Pendência sem segredo (regra 19).** Tabela `credenciais_envio_pendente` guarda só conta, código e nome. Ao enviar, gera-se uma senha temporária **nova** (a do cadastro nunca foi entregue), como no reenvio atual. Troca obrigatória no primeiro acesso continua.
4. **SMS separados, para o telefone certo.** Decidido com o dono do produto: sem SMS combinado (limite de 160 caracteres). No nível escolar o SMS segue sempre para o telefone do **encarregado** (regra única de contato já existente); a conta do encarregado novo é enviada antes da do estudante.
5. **Reserva atómica antes de enviar** (regra 8): cada pendência é reservada com um `UPDATE … WHERE` antes do SMS; envios simultâneos ou repetidos não mandam duas vezes. Falha do provedor reabre a pendência. Reserva presa há mais de 10 minutos volta a ser elegível.
6. **Conta ainda fora da projeção não fecha a pendência.** A projeção de estudantes é assíncrona; "não encontrei" é falha temporária, não "conta indisponível" (isso fechava a pendência para sempre; foi achado e corrigido durante os testes). Só conta excluída ou de outra academia fecha com `conta_indisponivel`.
7. **Guia de avaliação final versionado** (resposta à dúvida "versões de quê?": **versões do próprio PDF**). Cada envio é uma versão nova; a de maior número vale e as antigas ficam guardadas (histórico nunca se apaga, regra 7). Arquivo idêntico à versão atual (`sha256`) não cria versão (`409`). Só academia de nível superior envia. O PDF é só para leitura e nunca afeta o cálculo.
8. **Número da versão sob trava** (`pg_advisory_xact_lock` por academia) e `UNIQUE (codigo_academia, versao)`: dois envios simultâneos não repetem número. Se a gravação falha depois do upload, o arquivo é removido do storage.
9. **Guia de Configuração:** `GET /academia/configuracao-status` ganha `steps["guia-avaliacao-final"]` para o superior. `categorias-superiores` e `regras-superiores` continuam na resposta até a Parte 3 do Plano 2 (o frontend deixou de usá-los).
10. **Permissões do secretário:** guia — ver (`avaliacoes.ver`) e enviar (`avaliacoes.configurar`); credenciais pendentes — listar (`estudantes.ver`) e enviar (`estudantes.credenciais`). Rotas de administrador seguem o grupo `/dominis`, qualquer papel de admin.

## O que foi atualizado e onde

**15 arquivos alterados + 6 novos** (5 de código, mais este documento).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/157_credenciais_pendentes_e_guias_avaliacao_final.sql` (**novo**) | — | Tabelas `credenciais_envio_pendente` (índice único parcial: uma pendência aberta por conta; coluna `resultado`) e `guias_avaliacao_final` (`UNIQUE (codigo_academia, versao)`) |
| `internal/db/politica_eventsourcing.go` | `TabelasCRUD` (linha 307) | As duas tabelas novas entram na lista de tabelas CRUD (regra 17) |
| `internal/modulos/catalogo.go` | constante `RecursoEnvioCredenciais` (39), `LimiteEstudantesDemonstracao` (45), `demonstracao()` (131) | Novo recurso excluído da demonstração; teto de 500; cadastro deixa de ser excluído |
| `internal/modulos/servico.go` | cálculo do estado (linha 176) | Gestão em demonstração devolve o limite de 500 |
| `internal/modulos/rotas.go` | `recursosDasRotas` (427) e listas de rotas da Gestão (53, 55, 110) e isentas (352) | Reenvio e envio das pendentes ligados ao novo recurso; rotas novas declaradas |
| `internal/permissoes/rotas.go` | linhas 126–127 e 162–165 | Decisão do secretário para as rotas novas |
| `cmd/server/main.go` | rotas (674–676, 778–779, 860–861) | Registro das 7 rotas novas |
| `internal/handlers/apoio/credenciais_pendentes.go` (**novo**) | `CredenciaisBloqueadasPelaDemonstracao` (39), `RegistrarCredencialPendente` (57), `ListarCredenciaisPendentes` (96), `ReivindicarCredencialPendente` (112), `ReabrirCredencialPendente` (124), `FecharCredencialPendente` (139) | Regras e persistência das pendências, com auditoria na mesma transação |
| `internal/handlers/estudantes/credenciais_pendentes_handlers.go` (**novo**) | `ListarCredenciaisPendentes` (56), `EnviarCredenciaisPendentes` (109), `enviarUmaPendente` (183) | `GET` e `POST` das pendências |
| `internal/handlers/estudantes/estudante_handlers.go` | cadastro do estudante (linha 447) | Na demonstração não envia SMS: registra pendência do estudante (e do encarregado novo) e responde `credenciais.enviada=false` |
| `internal/handlers/contas/encarregados_handlers.go` | vínculo de encarregado (linha 150) | Mesma regra para o encarregado novo |
| `internal/handlers/avaliacoes/guia_avaliacao_final_handlers.go` (**novo**) | `EnviarGuiaAvaliacaoFinal` (107), `ObterGuiaAvaliacaoFinal` (213), `BaixarGuiaAvaliacaoFinalAcademia` (237), `ListarGuiasAvaliacaoFinalAdmin` (259), `BaixarGuiaAvaliacaoFinalAdmin` (289) | Guia versionado: envio, consulta, download e lista para administradores |
| `internal/handlers/academias/configuracao_status_handlers.go` | passo do superior (linhas 36 e 292–301) | Acrescenta `guia-avaliacao-final` |
| `cmd/server/tarefa148_integration_test.go` (**novo**) | 5 testes | Demonstração e envio; envios simultâneos; conta fora da projeção; isolamento entre academias; guia (versões, download, administrador, passo do guia) |
| `cmd/server/modulos_bloqueio_test.go` | teste da demonstração | Reescrito: agora cadastra na demonstração e barra o reenvio |
| `internal/modulos/calculo_test.go`, `internal/modulos/servico_integration_test.go` | recursos e limite da demonstração | Ajustados à regra nova (limite 500) |
| `Documentação da API.md` | cabeçalho (7.2.0), tabela de versões, índice, seção 29, **seções 31 e 32 (novas)** | Contrato das rotas e do comportamento novo |
| `CLAUDE.md` | tabela de regras (linha da demonstração e linha nova do guia) | Regras e nomes de teste atualizados |
| `docs/Planos de Atualização/Plano de Atualizações 2.md` | Parte 3 e histórico | Marca o que foi adiantado e **deixa pendente a remoção de todo o código da configuração por academia** (próxima tarefa: Partes 2 e 3) |
| `docs/Tarefas feitas/148 - …md` (**este documento, novo**) | — | — |

### Contrato resumido

- `POST /academia/avaliacao-final/guia` (multipart, campo `guia`) → `201` versão criada; `400` não é superior ou não é PDF; `409` arquivo idêntico à versão atual.
- `GET /academia/avaliacao-final/guia` → `aplicavel`, `atual`, `versoes`. `GET …/guia/download[?versao=N]` → PDF.
- `GET /dominis/avaliacao-final/guias[?codigo_academia=]` → versão atual por academia (`nome_academia`, `total_versoes`). `GET …/guias/:codigo_academia/download[?versao=N]` → PDF.
- `GET /academia/credenciais-pendentes` → `total`, `itens`, `em_demonstracao`, `gestao_ativa`, `modulo_gestao_pago`, `pode_enviar`, `envio_bloqueado`, `demonstracao_fim`, `limite_demonstracao`. Vale **com ou sem módulo pago**.
- `POST /academia/credenciais-pendentes/enviar` (corpo opcional `{ "ids": [...] }`) → `enviadas`, `falhas`, `itens`. Na demonstração: `403` `recurso_indisponivel` (`recurso: envio_credenciais_estudantes`).
- Cadastro de estudante na demonstração → `201` com `credenciais: { canal: "sms", enviada: false, motivo: "demonstracao_credenciais_pendentes" }`.

Detalhes completos: `Documentação da API.md`, seções 29.7, 31 e 32.

## Validação realizada

Ambiente: Go 1.24.13, PostgreSQL 16.16, banco de teste descartável (`RUN_POSTGRES_INTEGRATION=1`). Dependências baixadas pelo GitHub (o proxy de módulos não era acessível); sem alteração de `go.mod` nem `go.sum`.

Num clone novo de `main` @ `23f2e71` com os arquivos aplicados, **banco limpo antes de cada suíte**:

- `gofmt -l .` → vazio; `go build ./...` e `go vet ./...` → sem saída.
- `go test -p 1 ./cmd/...` → `ok` (incluindo os guardas de rotas: toda rota declara módulo ou isenção, toda rota tem decisão para o secretário; migração 157 aplicada do zero e de novo sem erro).
- `go test -p 1 ./internal/...` → tudo `ok`, **exceto** `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` (pacote `internal/projections`), que **também falha em `main` sem a mudança** (ver abaixo).

Ciclo reverter → falhar → restaurar (cada regra desfeita fez o teste cair; depois restaurada e a suíte voltou a `ok`):

| Regra desfeita | Teste que falhou |
| --- | --- |
| Cadastro na demonstração não envia SMS | `DemonstracaoCadastroDeixaCredenciaisPendentesESoPagoEnvia` |
| Demonstração exclui o envio de credenciais | `DemonstracaoCadastroDeixaCredenciaisPendentesESoPagoEnvia` |
| Reserva atómica antes do SMS (sem duplicar) | `CredenciaisPendentesDoisEnviosAoMesmoTempoNaoDuplicamSMS` |
| Guia só para o ensino superior | `GuiaAvaliacaoFinalSuperiorVersoesDownloadEAdmin` |
| Arquivo idêntico não vira versão nova | `GuiaAvaliacaoFinalSuperiorVersoesDownloadEAdmin` |
| Conta fora da projeção não fecha a pendência | `CredenciaisPendentesContaAindaForaDaProjecaoContinuaPendente` |

Os testes de integração usam o roteador real e o PostgreSQL real, com SMS capturado (nada é enviado de verdade). O teste de envio confirma que **a senha do SMS entra de verdade** (login com ela devolve `200`) e que o SMS do estudante escolar vai para o telefone do encarregado. O teste do guia baixa o PDF de volta e compara os bytes (versão atual e versão 1), e confirma que outra academia não vê nem baixa o guia.

Não foi validado com o armazenamento real (Mega) nem com um provedor de SMS real: o upload usa o provedor de teste do ambiente.

## Falha antiga que não é desta tarefa

- `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` (`internal/projections`): falha em `main` @ `23f2e71` mesmo sem a mudança e com banco limpo.
- `TestIntegrationConfiguracaoSistemaDefineEAuditaDeXParaY` (`internal/handlers/administradores`) falhou em um banco **já usado** por outros testes (`idx_bootstrap_fpp_unique`), igual em `main` sem a mudança; não apareceu com banco limpo.
- Os testes de Facturação exigem `JWT_SECRET` no ambiente; sem ele falham com "JWT_SECRET é obrigatória" (igual em `main`).
- Em uma das execuções, `TestFaltasPeriodo02EscolarComPeriodoInvalidoRetorna400` falhou **uma vez** logo depois de recriar o banco e passou nas duas execuções seguintes (e isolado); não consegui reproduzir. Se aparecer no seu CI, suspeite de instabilidade antiga, não desta tarefa.

## Como aplicar

1. **Confirme que a base não mudou:** `git diff --stat 23f2e71 HEAD -- <arquivos que serão substituídos>`. Vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base — não substitua e avise.
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos. Nenhum arquivo a apagar, mover ou renomear.
3. **Verifique** (abaixo).
4. A migration `157` aplica sozinha na subida do servidor; confirme que `156` é a última em produção.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 DATABASE_URL=postgres://… JWT_SECRET=… go test -p 1 ./...
```

Esperado: `gofmt` vazio; build e vet sem saída; todos `ok`, salvo as falhas antigas listadas acima.

## Fora de escopo

Fica para as próximas entregas, na ordem combinada (cada uma com zip e bloco git próprios):

- **Backend, professor e academia:** professor sem vínculo de turma no cadastro (vínculo por matéria + ano acadêmico + curso no cadastro; turma na gestão de turma); cadastro de academia por solicitação → aprovação/reprovação pelo FPP, com credenciais temporárias por e-mail, e estado "anexação do documento NIF pendente"; encarregado obrigatoriamente mais velho que os educandos.
- **Frontend (Tarefa 52 cobre só a parte desta entrega):** barra lateral e navegação por módulos; melhorias de `/assinatura` e subtelas (título "Assinatura — Módulo de {nome}", cards clicáveis, regras de cobrança, excedente/histórico/pedidos como subtelas, recursos do módulo); gestão de módulos em `/modulos`; botão "voltar" no modelo único; formulários sem modal (cadastro de professor e secretário em subtela); desabilitar anulação/cancelamento de cobrança (com a pendência registrada no Plano 2).
- **Parte 3 do Plano 2:** remover todo o código da configuração de avaliação final por academia (próxima tarefa, junto da Parte 2).
- SMS único combinando encarregado e estudantes: **descartado** (limite de caracteres).

## Marcar como feito

Já feito: este documento nasce em `docs/Tarefas feitas/` com `Estado: feito`.

## Resultado

Demonstração agora aceita cadastro de estudantes e encarregados (teto de 500) sem enviar credenciais; as pendências podem ser listadas com ou sem módulo pago e enviadas só com a Gestão paga, sem duplicar SMS. O guia de avaliação final (PDF versionado) pode ser enviado pelas academias de ensino superior e baixado por qualquer administrador, e o status do Guia de Configuração traz o novo passo. Sem desvios do pedido, exceto o SMS combinado, descartado pelo limite de caracteres.

## Checklist

- [ ] Base conferida
- [ ] Arquivos copiados (15 alterados + 6 novos, contando este documento); migration 157 sem conflito de número
- [ ] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [ ] `go test ./...` — todos `ok`, salvo as falhas antigas listadas

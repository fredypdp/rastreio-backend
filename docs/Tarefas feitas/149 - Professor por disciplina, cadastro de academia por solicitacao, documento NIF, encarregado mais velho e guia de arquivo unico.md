# (feito) Tarefa 149 — Professor por disciplina, cadastro de academia por solicitação, documento NIF, encarregado mais velho e guia em arquivo único (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `edd7b55` (Tarefa 148)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** backend primeiro, mas **leia "Efeito no frontend atual" abaixo antes**: duas telas do frontend atual (`/professores`) dependem de rotas e de um campo que esta tarefa retira. O frontend que se ajusta a isto é a **próxima entrega** (Tarefa 53). Se puder, aplique as duas em sequência.

---

## Contexto

2ª entrega do pedido de urgência da demonstração gratuita. Esta entrega traz o **backend de professor e de academia**. O que o pedido dizia, e como ficou:

| Pedido | Resultado |
| --- | --- |
| Vínculo de turma do professor sai do cadastro e vai para a gestão de turma | Feito. Professor ganha **disciplinas** (matéria + ano acadêmico) no cadastro; o vínculo com a turma é escolhido por matéria na gestão de turma |
| "Combinação de matéria disciplinar + ano acadêmico (e talvez + curso)" | O **curso já vem da matéria** (no médio e no superior a matéria pertence a um só curso e tem um só ano; no fundamental tem vários anos). Por isso a disciplina é `matéria + ano` e o curso é derivado: não há campo de curso separado |
| Cadastro de academia por solicitação → aprovação/reprovação por admin FPP; rota oculta | Feito (`POST /academia/cadastro` grava a solicitação) |
| Cadastro pelo FPP sem definir senha; credenciais temporárias por e-mail | Feito (e-mail obrigatório; telefone opcional) |
| PDF do NIF deixa de ser obrigatório; estado "anexação do documento NIF pendente" | Feito: o PDF já era opcional; **faltava o estado**, agora existe |
| Todo encarregado mais velho que os educandos | Feito nos três pontos onde a relação ou a idade mudam |
| Guia de avaliação final: novo envio **substitui** (resposta da sua pergunta) | Feito (arquivo único por academia) |

## Decisões de design (e o que merece a sua confirmação)

1. **Disciplina = matéria + ano acadêmico.** `ano_academico` tem de estar entre os anos que a matéria oferece. Repetida é recusada (`409` ao atribuir; `400` no cadastro).
2. **Disciplinas são opcionais no cadastro do professor.** O pedido sugere que o vínculo com a disciplina "é no cadastro"; deixei **opcional** no servidor para não impedir o cadastro enquanto o frontend atual não envia o campo. O frontend da próxima entrega pode torná-lo obrigatório na tela. *Se quiser obrigatório já no servidor, é uma linha; diga.*
3. **Cadastro com `vinculos` preenchido é recusado (`400`)** com mensagem clara, em vez de ignorar em silêncio um pedido que não seria cumprido.
4. **Quem pode ser professor da turma:** professor **ativo** da academia que tem a disciplina (matéria + **ano da turma**), em turma **ativa**, e a matéria tem de pertencer à turma (mesmo nível, oferecida no ano da turma, mesmo curso, ativa). Um professor por turma + matéria. Troca e retirada na mesma rota. Grupos do 4º ano médio não têm professor por matéria.
5. **Não se retira uma disciplina em uso:** `409` enquanto o professor leciona a matéria naquele ano em alguma turma (a mensagem diz quais).
6. **Rotas removidas:** `POST /academia/professores/:id/vinculos` e `PUT /academia/vinculos-professor/:vinculo_id/reatribuir` (o vínculo passa à gestão de turma). `DELETE …/vinculos/:vinculo_id` continua.
7. **Solicitação não cria conta nem guarda senha.** Uma solicitação pendente por e-mail (índice único parcial; maiúsculas e minúsculas contam como o mesmo). Reprovada ou aprovada, o e-mail pode pedir de novo. Só o admin **fpp** lista, baixa o PDF, aprova e reprova.
8. **Aprovar = criar a academia já ativa**, com senha temporária gerada pelo sistema e enviada por e-mail; o PDF do NIF da solicitação é movido para a academia. Reprovar exige motivo (5 a 500 caracteres), apaga o PDF guardado e avisa a instituição por e-mail. A solicitação é lida com trava: duas decisões ao mesmo tempo não passam.
9. **O aviso aos administradores reaproveita a notificação existente** (texto "autocadastro… está inativa") com o rótulo "solicitação <início do id>" no lugar do código da academia. O texto fica um pouco impreciso; se quiser, ajusto na entrega seguinte.
10. **Documento NIF não é status da conta.** É uma tabela à parte (`academia_documento_nif`); a academia usa tudo normalmente. *As academias que já existiam foram marcadas como "anexado"*: o estado não era guardado e uma migration não consegue consultar o armazenamento. Uma academia antiga sem PDF **não** aparecerá como pendente. *Se preferir marcar todas como pendentes (e deixar cada uma anexar), diga.*
11. **Reenvio de credenciais da academia passa a ir por e-mail** quando ela tem e-mail (consequência de "credenciais por e-mail" com telefone opcional). Academia antiga sem e-mail continua por SMS.
12. **Encarregado mais velho é estrito** (nascido antes; data igual é recusada). Comparado por dia, sem horas. Vale: cadastro do estudante (encarregado novo ou já existente), troca de encarregado e aprovação de nova data de nascimento do estudante. Não existe rota de edição da data do encarregado, então não há quarto ponto.
13. **Guia de avaliação final em arquivo único:** o novo envio substitui (`200`; o primeiro é `201`); `versao` vira o contador de envios; o arquivo antigo sai do armazenamento depois da troca gravada; cada envio fica na auditoria com antes e depois. A migration remove as linhas das versões antigas, se houver, e **os PDFs delas ficam no armazenamento sem uso**. Provavelmente não há nenhum (a Tarefa 148 é de ontem). Para conferir antes de aplicar: `SELECT codigo_academia, count(*) FROM guias_avaliacao_final GROUP BY 1 HAVING count(*) > 1;`. Se devolver linhas, depois da migration apague no armazenamento os arquivos `<código>/Documentação formal/guia_avaliacao_final_v<N>_<código>.pdf` com `N` menor que o maior da academia.

## O que foi atualizado e onde

**23 arquivos alterados + 12 novos** (11 de código e testes, mais este documento).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/158_professor_disciplinas_solicitacao_academia_guia_unico.sql` (**novo**) | — | Tabela `projection_professor_disciplinas` (índice único das ativas); guia de avaliação final com `UNIQUE (codigo_academia)` (remove versões antigas); `solicitacoes_cadastro_academia` (índice único parcial por e-mail pendente); `academia_documento_nif` (academias existentes marcadas como anexadas) |
| `internal/db/politica_eventsourcing.go` | linhas 253–254, 311, 317 | Eventos e tabelas novos entram nas listas de política |
| `internal/db/safe_queries.go` | lista de eventos | Idem |
| `internal/db/crud_contas.go` | 27 e 37 (tabela), 161 (carga), 312 (eliminar conta), 342–354 (efeitos) | Disciplinas do professor: carga, efeitos e encerramento junto com a conta |
| `internal/domain/aggregates/contas_especificas.go` | 116 (tipo), 203–291 (eventos, `AtribuirDisciplina`, `RemoverDisciplina`) | Agregado Professor ganha as disciplinas |
| `internal/projections/contas_disciplinas.go` (**novo**) | linhas 22–106 | Consultas: disciplinas do professor, professor tem disciplina, candidatos, vínculos em uso, vínculo da turma+matéria |
| `internal/handlers/contas/contas_handlers.go` | 351–441 | `disciplinas` no cadastro; `vinculos` preenchido recusado; disciplinas na lista e na ficha; removidos `AtribuirVinculoProfessor` e `ReatribuirVinculo` |
| `internal/handlers/contas/professor_disciplinas_handlers.go` (**novo**) | `AtribuirDisciplinaProfessor` (24), `RemoverDisciplinaProfessor` (69) | Disciplinas depois do cadastro |
| `internal/handlers/contas/turma_professores_handlers.go` (**novo**) | `ListarProfessoresDaTurma` (75), `DefinirProfessorDaTurma` (125) | Professor da turma na gestão de turma |
| `internal/handlers/academias/cadastro_validacao.go` (**novo**) | `validarCadastroAcademia` (15), `emailObrigatorioDaAcademia` (55), `telefoneOpcionalDaAcademia` (68) | Regras de dados do cadastro, comuns ao FPP e à solicitação |
| `internal/handlers/academias/solicitacao_cadastro_handlers.go` (**novo**) | `SolicitarCadastroAcademia` (92), `ListarSolicitacoesCadastroAcademia` (198), `BaixarAlvaraSolicitacaoCadastro` (256), `ReprovarSolicitacaoCadastroAcademia` (273), `AprovarSolicitacaoCadastroAcademia` (348) | Fluxo de solicitação → aprovação/reprovação |
| `internal/handlers/academias/academia_handlers.go` | 79 e 200 (cadastro pelo FPP), 220, 786 e 867 (estado do NIF) | Cadastro direto: e-mail obrigatório, telefone opcional, credenciais por e-mail, estado do documento NIF; removido `RegisterAcademiaPublica`; estado do NIF na ficha e na lista |
| `internal/handlers/apoio/documento_nif.go` (**novo**) | 30–57 | Estado e registro do documento NIF |
| `internal/handlers/documentos/documento_download_handlers.go` | 336 | Enviar o PDF depois do cadastro marca o documento como anexado |
| `internal/handlers/autenticacao/credenciais_reenvio_handlers.go` | 226–274 | Reenvio de credenciais da academia por e-mail (SMS só sem e-mail) |
| `internal/services/email_solicitacao_cadastro.go` (**novo**) | — | E-mails de aprovação e de reprovação (a senha NÃO vai neles) |
| `internal/handlers/apoio/encarregado_idade.go` (**novo**) | `ValidarEncarregadoMaisVelho` (17), `ValidarMaisVelhoQue` (47) | Regra de idade |
| `internal/handlers/estudantes/estudante_handlers.go` | 239 | Aplica a regra no cadastro do estudante |
| `internal/handlers/contas/encarregados_handlers.go` | 110 | Aplica a regra na troca de encarregado |
| `internal/handlers/estudantes/solicitacao_edicao_dado_estudante_handlers.go` | 274 | Aplica a regra ao aprovar nova data de nascimento do estudante |
| `internal/handlers/avaliacoes/guia_avaliacao_final_handlers.go` | `EnviarGuiaAvaliacaoFinal` (112), `ObterGuiaAvaliacaoFinal` (253), `guiaPorVersao` (90), `caminhoGuia` (65) | Guia em arquivo único (substitui) |
| `cmd/server/main.go` | 670, 675, 726–728, 781, 863–866 | Rotas novas; `POST /academia/cadastro` aponta para a solicitação; rotas antigas de vínculo retiradas |
| `internal/modulos/rotas.go` | 42, 70, 136–137, 355–358 | Declaração de módulo das rotas novas |
| `internal/permissoes/rotas.go` | 261–269 | Decisão do secretário para as rotas novas |
| Testes | `cmd/server/tarefa149_integration_test.go` (**novo**), `internal/handlers/apoio/encarregado_idade_test.go` (**novo**), `cmd/server/contas_integration_test.go`, `cmd/server/tarefa148_integration_test.go`, `internal/handlers/academias/academia_register_publica_test.go`, `academia_notificacao_admins_test.go`, `internal/handlers/administradores/seguranca_codigo_test.go` | Novos e ajustados ao comportamento novo (os testes de código-fonte do cadastro público antigo foram trocados por equivalentes da solicitação) |
| `Documentação da API.md` | cabeçalho (7.3.0), tabela de versões, índice, cadastro de academia, solicitações, professores, encarregado, seção 31 (guia), **seção 33 (nova)** | Contrato |
| `CLAUDE.md` | tabela de regras | Quatro linhas novas ou revistas |
| `docs/Planos de Atualização/Plano de Atualizações 2.md` | histórico | Registra a entrega; a Parte 3 continua pendente |
| `docs/Tarefas feitas/149 - …md` (**este documento, novo**) | — | — |

## Efeito no frontend atual (leia)

Aplicando só este backend, com o frontend da Tarefa 52 em produção:

- **`/professores` (cadastro):** cadastrar professor **sem turmas** continua funcionando. Se o usuário escolher turmas no formulário, o servidor recusa com `400` e uma mensagem que explica a regra.
- **`/professores` (reatribuir vínculo):** a ação "reatribuir" falha (rota removida: `404`).
- **`/professores` (lista e ficha):** continuam a mostrar os vínculos; só não mostram disciplinas até o frontend novo.
- **Guia de avaliação final (academia):** continua funcionando; a tela ainda escreve "versão" e "Enviar nova versão" e lista no máximo uma versão. Corrigido na próxima entrega.
- **Cadastro público de academia:** a landing já o tem desabilitado (Tarefa 50); sem efeito visível.
- Nada mais muda para o usuário final.

## Validação realizada

Ambiente: Go 1.24.13, PostgreSQL 16.16, banco de teste descartável (`RUN_POSTGRES_INTEGRATION=1`). Sem alteração de `go.mod` nem `go.sum`.

Sobre `main` @ `edd7b55` com os arquivos aplicados, **banco limpo antes de cada suíte**:

- `gofmt -l .` → vazio; `go build ./...` e `go vet ./...` → sem saída.
- `go test -p 1 ./cmd/...` → `ok` (inclui os guardas: toda rota declara módulo ou isenção, toda rota tem decisão para o secretário, política de tabelas e eventos, migrations do zero).
- `go test -p 1 ./internal/...` → 29 pacotes `ok`; **uma** falha: `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` (`internal/projections`), que **também falha em `main` sem a mudança** (já registrada na Tarefa 148).

Ciclo reverter → falhar → restaurar (cada regra desfeita fez o teste cair; restaurada, voltou a `ok`):

| Regra desfeita | Teste que falhou |
| --- | --- |
| Encarregado mais velho no cadastro do estudante | `EncarregadoDeveSerMaisVelhoQueOEstudante` |
| Encarregado mais velho na troca de encarregado | `EncarregadoDeveSerMaisVelhoQueOEstudante` |
| Professor da turma só com a disciplina | `Contas06ProfessorTemVinculosEVeSoAsSuasTurmas` |
| Disciplina em uso não sai | `Contas06…` |
| Turma inativa não aceita professor | `Contas06…` |
| Vínculo de turma no cadastro é recusado | `Contas06…` |
| Aprovar = ativar a academia | `SolicitacaoCadastroAcademiaAprovaEReprova` |
| E-mail obrigatório na solicitação | `SolicitacaoCadastroAcademiaAprovaEReprova` |
| Credenciais da academia por e-mail (FPP) | `CadastroDeAcademiaPeloFPPNaoTemSenhaEEnviaPorEmail` |
| Anexar o PDF registra o documento NIF | `DocumentoNIFDaAcademiaPendenteDepoisAnexado` |

O que os testes provam de verdade (router real, PostgreSQL real, e-mail capturado): a solicitação não cria conta nem aceita a senha do pedido; a aprovação cria a academia ativa e o login funciona **com a senha do e-mail e não com a do pedido**; aprovar duas vezes não cria segunda academia nem manda segundo e-mail; reprovar libera o e-mail para novo pedido; só o `fpp` decide; o reenvio de credenciais da academia sai por e-mail com senha nova; o estado do NIF passa de pendente para anexado quando a academia envia o PDF; o professor antigo perde o acesso à turma depois da troca; a academia não vê nem baixa o guia de outra.

**Não validado:** o armazenamento real (Mega) nem o provedor real de e-mail, só os de teste; **a concorrência da aprovação** (a trava existe e a segunda aprovação é recusada, mas não rodei duas aprovações verdadeiramente simultâneas); a aprovação com PDF anexado (o caminho de mover o PDF só é exercido com o armazenamento de teste, e não há teste dele). Limite conhecido: se a gravação da academia der certo e a confirmação da solicitação falhar logo em seguida, a solicitação continua pendente e uma segunda aprovação criaria outra academia (raro; o FPP vê a duplicata na lista).

## Falhas antigas que não são desta tarefa

As mesmas da Tarefa 148: `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` falha em `main`; `TestIntegrationConfiguracaoSistemaDefineEAuditaDeXParaY` falha em banco já usado; os testes de Facturação exigem `JWT_SECRET`.

## Como aplicar

1. **Confirme que a base não mudou:** `git fetch origin && git diff --stat edd7b55 origin/main`. Vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base — não substitua e avise.
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos. **Nenhum arquivo a apagar, mover ou renomear** (as duas rotas retiradas saem de `main.go` e de `contas_handlers.go`, que são substituídos por inteiro).
3. **Verifique** (abaixo). A migration `158` aplica sozinha na subida; confirme que `157` é a última em produção.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 DATABASE_URL=postgres://… JWT_SECRET=… go test -p 1 ./...
```

Esperado: `gofmt` vazio; build e vet sem saída; todos `ok`, salvo as falhas antigas listadas.

## Fora de escopo

- **Frontend (próxima entrega, Tarefa 53):** barra lateral e navegação por módulos; `/assinatura` e subtelas; `/modulos`; botão "voltar" no modelo único; formulários sem modal (cadastro de professor e secretário em subtela, checkboxes melhores); desabilitar anulação/cancelamento (com a pendência no Plano 2); telas de disciplinas do professor e de professores da turma; tela do FPP para as solicitações de cadastro de academia; aviso "anexação do documento NIF pendente"; ajustes do guia de avaliação final ao arquivo único.
- **Parte 3 do Plano 2:** remover o código da configuração de avaliação final (próxima tarefa de backend, junto da Parte 2).
- Obrigar disciplina no cadastro do professor no servidor (decisão 2) e o texto do aviso aos administradores (decisão 9).
- Horário e gestão de horários (o ponto de gestão de turma já está pronto para recebê-la).

## Marcar como feito

Já feito: este documento nasce em `docs/Tarefas feitas/` com `Estado: feito`.

## Resultado

Professor tem disciplinas (matéria + ano) no cadastro e é vinculado à turma na gestão de turma, só se tiver a disciplina. O cadastro independente de academia virou solicitação aprovada ou reprovada por um FPP; a aprovação cria a academia ativa com credenciais temporárias por e-mail, e o cadastro direto pelo FPP também não tem senha. O PDF do NIF é opcional e a academia mostra "anexação do documento NIF pendente" até anexá-lo. O encarregado é sempre mais velho que o estudante. O guia de avaliação final passou a ser um arquivo por academia. Desvios do pedido: disciplina opcional no servidor (decisão 2), academias antigas contadas como "anexado" (decisão 10).

## Checklist

- [ ] Base conferida
- [ ] Arquivos copiados (23 alterados + 12 novos, contando este documento); migration 158 sem conflito de número
- [ ] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [ ] `go test ./...` — todos `ok`, salvo as falhas antigas listadas
- [ ] Lido "Efeito no frontend atual"

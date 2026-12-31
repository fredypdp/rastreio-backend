# (feito) Tarefa 168 — Segredo de webhook só para o dono, "instituição" nas mensagens e Plano 3 (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `3c3910e` (Tarefa 167)
**Entrega:** arquivos completos e atualizados, com os mesmos caminhos do repositório
**Ordem de deploy:** qualquer ordem em relação à Tarefa 73 do `rastreio-frontend`; recomendado back-end primeiro. A API passa a **17.0.0**. Sem migration.

---

## Contexto

Revisão da Parte 36 do Plano 2 (página de provedores) e criação do Plano de Atualizações 3 (só plano). A causa do ciclo de pedidos do secretário estava no front-end (Tarefa 73): o `/meu-perfil` não mudou.

## Decisões de design

- **Segredo de webhook em claro só para o dono do contexto.** A tela nova do administrador é só de consulta e "segredos nunca são mostrados"; como a API ainda o entregava ao `fpp` em claro, a regra passou a valer no servidor. Por negar o que era permitido, a versão sobe em MAJOR.
- **"instituição" nas frases, não nos identificadores.** Trocaram-se as frases que chegam a uma pessoa (erros, sucessos, descrições, e-mails, SMS). Não mudam campos, valores aceites, rotas, tipos de agregado, SQL, logs, comandos, apoio de testes, projeções e a frase que cita `academia` como valor aceite. Textos já gravados no ledger ficam como foram escritos.

## O que foi atualizado e onde

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/handlers/financeiro_provedores_handlers.go` | `ConsultarSegredoWebhook` (linha 199) | Usa a mesma autorização de quem pode alterar: o admin deixa de ler o segredo de uma instituição |
| `internal/handlers/financeiro_handlers.go` | `credentialScopeAuthorized` (linha 69) | Comentário alinhado à regra |
| `cmd/server/financeiro_segredo_instituicao_integration_test.go` (**novo**) | — | Instituição lê o seu; `fpp` recebe 403; `fpp` lê o do Spuri. Remove no fim as credenciais do Spuri que criou |
| `internal/termos/guarda_instituicao_test.go` (**novo**) | — | Reprova frases com "academia" |
| 76 arquivos em `internal/` | literais de texto | Só "academia" → "instituição" (lista em baixo) |
| `Documentação da API.md`, `Dockerfile` | §1.2, §19.12, §19.13; `LABEL version` | 17.0.0 |
| `CLAUDE.md` | §1 e §4 | Três planos; regras do termo e do segredo |
| `docs/Planos de Atualização/Plano de Atualizações 3.md` (**novo**) | — | Parte 1: homologação de pagamentos em produção (nada implementado) |
| `docs/Planos de Atualização/…1.md` e `…2.md` | cabeçalho; Partes 36, 42, 43; regras 25 e 26; registo | Referências ao Plano 3 e estado |

Testes com texto esperado atualizado: `cmd/server/parte25_compras_test.go`, `cmd/server/saldo_sms_integration_test.go`, `internal/cadastros/repo_integration_test.go`.

Arquivos só com a troca de texto:

- `internal/cadastros/cursos.go`
- `internal/cadastros/erros.go`
- `internal/cadastros/materias.go`
- `internal/cadastros/servicos.go`
- `internal/cadastros/turmas.go`
- `internal/domain/aggregates/academia.go`
- `internal/domain/aggregates/conta_pessoa.go`
- `internal/domain/aggregates/estudante.go`
- `internal/domain/aggregates/estudante_avaliacao.go`
- `internal/domain/aggregates/estudante_avaliacao_recalculo.go`
- `internal/domain/aggregates/estudante_falta.go`
- `internal/domain/aggregates/estudante_notas.go`
- `internal/finance/cobranca_modulo.go`
- `internal/finance/mensalidade.go`
- `internal/finance/pagamento_externo.go`
- `internal/finance/provedor_config.go`
- `internal/finance/servico_extra.go`
- `internal/handlers/academias/academia_handlers.go`
- `internal/handlers/academias/academia_status_escolar_handlers.go`
- `internal/handlers/academias/anos_academicos_handlers.go`
- `internal/handlers/academias/batch_handlers.go`
- `internal/handlers/academias/cadastro_validacao.go`
- `internal/handlers/academias/configuracao_passaporte_handlers.go`
- `internal/handlers/academias/nivel_escolar_handlers.go`
- `internal/handlers/academias/solicitacao_alteracao_nif_academia_handlers.go`
- `internal/handlers/academias/solicitacao_cadastro_handlers.go`
- `internal/handlers/administradores/admin_handlers.go`
- `internal/handlers/apoio/academias.go`
- `internal/handlers/apoio/autenticacao.go`
- `internal/handlers/apoio/lancador.go`
- `internal/handlers/apoio/matricula_cadastro_helpers.go`
- `internal/handlers/apoio/recalculo_avaliacao_final.go`
- `internal/handlers/apoio/servicosextras.go`
- `internal/handlers/apoio/turmas.go`
- `internal/handlers/autenticacao/auth_email_handlers.go`
- `internal/handlers/autenticacao/auth_handlers.go`
- `internal/handlers/autenticacao/credenciais_reenvio_contas_handlers.go`
- `internal/handlers/autenticacao/credenciais_reenvio_handlers.go`
- `internal/handlers/avaliacoes/avaliacao_final_handler.go`
- `internal/handlers/comunicacao/campanha_handlers.go`
- `internal/handlers/comunicacao/comunicacao_handlers.go`
- `internal/handlers/comunicacao/notificacoes_config_handlers.go`
- `internal/handlers/contas/contas_handlers.go`
- `internal/handlers/contas/professor_area_handlers.go`
- `internal/handlers/cursos/cursos_handlers.go`
- `internal/handlers/documentos/documento_download_handlers.go`
- `internal/handlers/documentos/documento_extra_handlers.go`
- `internal/handlers/estudantes/bilhete_identidade_sem_academia_handlers.go`
- `internal/handlers/estudantes/estudante_delecao_academia_handlers.go`
- `internal/handlers/estudantes/estudante_handlers.go`
- `internal/handlers/estudantes/limite_estudantes.go`
- `internal/handlers/estudantes/query_handlers.go`
- `internal/handlers/estudantes/solicitacao_edicao_dado_estudante_handlers.go`
- `internal/handlers/facturacao/handlers.go`
- `internal/handlers/faltas/faltas_handlers.go`
- `internal/handlers/financeiro_pagamento_externo_handlers.go`
- `internal/handlers/lotes/job_handlers.go`
- `internal/handlers/materias/materia_disciplinar_handlers.go`
- `internal/handlers/mensalidade_handlers.go`
- `internal/handlers/notas/notas_handlers.go`
- `internal/handlers/registros/registros_handlers.go`
- `internal/handlers/servicosextras/catalogo_handlers.go`
- `internal/handlers/servicosextras/servico_extra_solicitacao_handlers.go`
- `internal/handlers/sumarios/sumario_handlers.go`
- `internal/handlers/turmas/turmas_handler.go`
- `internal/middleware/academia_middleware.go`
- `internal/middleware/auth.go`
- `internal/middleware/identidade_efetiva.go`
- `internal/modulos/pagamento_manual.go`
- `internal/modulos/servico.go`
- `internal/notificacoes/campanha.go`
- `internal/notificacoes/compras.go`
- `internal/notificacoes/cota.go`
- `internal/notificacoes/factos.go`
- `internal/permissoes/permissoes.go`
- `internal/sysconfig/definicoes.go`

## Relação com a Tarefa 167 (entrou em `main` durante este trabalho)

Este trabalho foi feito **em cima** dela, pelo que nada foi sobreposto. Em comum: `CLAUDE.md`, `Dockerfile`, a documentação, os Planos 1 e 2, dois testes e oito arquivos de `internal/`. Efeitos entre as regras: o assunto do aviso novo dela passa a "**Instituições** com mais SMS do que o saldo no provedor" e o aviso de compra a "Compra de uma **instituição**"; o Plano 3 exige que a homologação não passe por `compras.go`.

## Validação realizada

Go 1.24.11 e PostgreSQL 16. Os módulos `golang.org/x/*`, `google.golang.org/protobuf`, `gopkg.in/*` e `go.opentelemetry.io/*` foram obtidos pelos espelhos do GitHub com um `go.mod` temporário fora do repositório (o ambiente não alcança o proxy de módulos).

- Base (`3c3910e` sem a mudança): 35 pacotes `ok`.
- Com a mudança: `gofmt -l .` vazio, `go build` e `go vet` limpos, `go test -p 1 ./...` com os testes de integração: **35 pacotes `ok`, 0 falhas**.

| Regra desfeita | Teste que falhou |
| --- | --- |
| Autorização antiga no segredo | `TestSegredoDeWebhookDaInstituicaoNaoEMostradoAoFPP` (o `fpp` recebia 200 com o segredo) |
| Frase com "academia" | `TestGuardaNenhumaFraseDizAcademia` |

## Falha antiga que não é desta tarefa

Nenhuma.

## Fora de escopo

Implementar o Plano 3. Reescrever textos antigos já gravados no ledger.

## Resultado

Feito como descrito. O servidor deixa de entregar ao administrador o segredo de webhook de uma instituição, as frases dizem "instituição" e o Plano 3 está criado.

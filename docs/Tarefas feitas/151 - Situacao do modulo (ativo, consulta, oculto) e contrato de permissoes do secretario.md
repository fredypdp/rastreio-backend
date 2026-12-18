# (feito) Tarefa 151 — Situação do módulo (ativo, consulta, oculto) e contrato das permissões do secretário (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `8e8f8f2`
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** deve ir para produção **depois** da Tarefa 54 do `rastreio-frontend`. O front-end novo tolera a ausência de `situacao` e esconde as páginas de módulo oculto; se o back-end for primeiro, uma academia que nunca usou um módulo passa a receber 403 nas telas dele com o front-end antigo, que ainda não as esconde.

---

## Contexto

Partes **14** do Plano de Atualizações 2 (lado do servidor). O front-end passa a ter três estados por módulo: **ativo**, **em consulta** (já contratado, hoje inativo) e **oculto** (nunca usado, some e fica bloqueado). Para isso o servidor precisa (1) informar a situação no estado do módulo, (2) recusar também a consulta de um módulo nunca usado, e (3) publicar o catálogo de permissões do secretário como contrato que o front-end consome.

## Decisões de design

- **Sem marcador gravado.** O plano sugeria um marcador de "primeiro uso" por academia e módulo. Usei **"a academia já teve período do módulo"** (qualquer origem, inclusive demonstração e cancelado). É equivalente: toda ação de módulo exige o módulo ativo, logo qualquer dado gravado nasceu com um período, e os períodos nunca são apagados. Evita migration e escrita extra em cada ação. *Limite:* dados gravados antes da Parte 9 do Plano 1 sem período não existem em produção (regra 23: só demonstração e teste).
- **Situação:** `ativo` (período vigente) · `consulta` (sem vigente, mas já teve) · `oculto` (nunca teve). Comunicação (sem períodos hoje) é sempre `oculto`.
- **A consulta de módulo oculto é recusada** com o mesmo 403 `modulo_inativo` e a mensagem genérica (regra 10). **Exceção** (`modulos.ConsultaLivreComModuloOculto`): `GET /academia/configuracao-status`, o guia de configuração inicial que o front chama antes de qualquer contratação.
- **Cache:** nada novo. O estado já tem cache de 10 s por academia e módulo, compartilhado por cliente; a ativação invalida. A consulta de módulo passou a pagar essa leitura (antes não pagava).
- **`EstadoParaTestes`** continua sem `Situacao` (vazia): nunca é tratada como oculta.
- **Contrato das permissões:** `docs/Contratos/permissoes-do-secretario.json` (chaves e implicações) gerado do catálogo; o teste reprova se o catálogo mudar sem o arquivo. O front-end guarda a cópia em `src/lib/permissoes-contrato.json`.

## O que foi atualizado e onde

**10 arquivos alterados + 3 novos** (além deste documento).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/modulos/catalogo.go` | constantes `SituacaoAtivo`, `SituacaoConsulta`, `SituacaoOculto` (linha 70) | situações do módulo e a regra em comentário |
| `internal/modulos/servico.go` | `EstadoModulo.Situacao` (59); `estadoDe` (157); `Estado` (221) | campo `situacao` no JSON; `estadoDe` calcula a situação; `Estado` passa a trazer também os períodos cancelados (provam o uso); Comunicação devolve `oculto` |
| `internal/modulos/rotas.go` | `consultasLivresComModuloOculto`, `ConsultaLivreComModuloOculto` (479–489) | a exceção do guia de configuração |
| `internal/middleware/modulo_gate.go` | `aplicarModulo` (36; bloco `regra.Consulta` na linha 77) | a consulta deixa de passar direto: só o módulo `oculto` a recusa |
| `internal/modulos/situacao_test.go` (**novo**) | — | `TestEstadoDeSituacao` (7 casos), `TestConsultaLivreComModuloOculto` |
| `internal/permissoes/contrato_test.go` (**novo**) | — | `TestContratoPermissoesComOFrontEndEstaAtualizado` (gera com `ATUALIZAR_CONTRATOS=1`) |
| `docs/Contratos/permissoes-do-secretario.json` (**novo**) | — | contrato gerado |
| `cmd/server/modulos_bloqueio_test.go` | `TestModulosSemAssinaturaBloqueiaAcaoEPermiteConsulta`, `TestModulosExpiramPelaDataSemAcaoDeNinguem` | consulta de módulo nunca usado é recusada; guia de configuração continua; situação `oculto` e depois `consulta` |
| `cmd/server/facturacao_http_integration_test.go` | `TestFacturacaoHTTPSemModuloConsultaPassaEAcaoBarra`; PDF de outra academia | Facturação nunca usada recusa a consulta; academia alheia: 403 do módulo ou 404 |
| `cmd/server/tarefa148_integration_test.go` | `TestCredenciaisPendentesNaoVazamEntreAcademias` | academia que nunca usou a Gestão recebe 403; se passar, tem de vir vazia |
| `Documentação da API.md` | versão, tabela de versões, `EstadoModulo`, regra de bloqueio | **7.5.0**; `situacao`; a nova recusa |
| `CLAUDE.md` | tabela de regras de módulos | consulta de módulo oculto e o contrato de permissões |
| `docs/Planos de Atualização/Plano de Atualizações 2.md` | cabeçalho, tabela de fases, Partes 14, 29 e **30 (nova)**, registro | estado das partes; nova Parte 30 (urgente) |

**Contrato resumido.** `situacao` aparece em `GET /academia/modulos`, `GET /academia/modulos/ativos` e no catálogo, dentro de cada estado de módulo: `"ativo" | "consulta" | "oculto"`. Sem migration. Sem rota nova.

## Validação realizada

**Ambiente (limites reais):** Go **1.22.2** (o projeto pede 1.24; o Go 1.24 não pôde ser instalado aqui). Num clone temporário, as dependências `golang.org/x/*`, `go-mega` e outras foram espelhadas do GitHub com a versão do `go` baixada para 1.22 e algumas dependências só de grafo substituídas por módulos vazios; o código do projeto não foi alterado para isso. PostgreSQL do repositório do Ubuntu 24.04; as **167 migrations aplicam do zero** sem erro.

- `gofmt -l .` → vazio.
- `go build ./...` → limpo.
- `go vet ./...` → só `t.Context undefined` em dois testes que esta tarefa não tocou (`administradores/configuracao_sistema_integration_test.go` e `servicosextras/catalogo_integration_test.go`), por causa do Go 1.22.
- `go test` com `RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=… JWT_SECRET=…`, banco recriado antes de cada execução:
  - `./cmd/server` (suíte inteira): **ok**, 44,8 s.
  - `./internal/modulos`, `./internal/middleware`, `./internal/permissoes`: **ok**.
  - A primeira execução da suíte inteira achou **uma** falha causada por esta mudança (`TestFacturacaoHTTPReciboDoPagamentoDocumentoEPDF`: a outra academia recebia 403 em vez de 404); o teste foi ajustado e a suíte repetida.
- **Não feito:** o baseline de `main` sem a mudança, o ciclo reverter → falhar → restaurar e a 2ª execução no mesmo banco. Os pacotes `administradores` e `servicosextras` não compilam os testes em Go 1.22 e **não rodaram**; `internal/projections` falha numa execução sem as variáveis de bootstrap, pacote que esta tarefa não tocou.

## Falha antiga que não é desta tarefa

Os testes de `internal/projections` e os que dependem de `t.Context` (Go 1.24) não puderam ser avaliados aqui; nenhum arquivo desses pacotes foi alterado. Rode a suíte completa no seu ambiente (Go 1.24) antes do deploy.

## Como aplicar

1. **Confirme que a base não mudou:** `git diff --stat 8e8f8f2 HEAD -- internal/modulos internal/middleware internal/permissoes cmd/server CLAUDE.md "Documentação da API.md" "docs/Planos de Atualização"`. Vazio = pode substituir.
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório, mantendo os caminhos.
3. **Verifique** (abaixo).
4. **Deploy depois** da Tarefa 54 do `rastreio-frontend`.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=postgres://… go test -p 1 -count=1 ./...
```

Banco recriado entre execuções completas. Se mudar o catálogo de permissões: `ATUALIZAR_CONTRATOS=1 go test ./internal/permissoes -run Contrato` e copie `docs/Contratos/permissoes-do-secretario.json` para o front-end.

## Fora de escopo

- **Parte 30** (demonstração gratuita não pode estar habilitada com plano pago em curso): só registrada no plano; a implementação é uma tarefa própria (urgente).
- Marcador gravado de primeiro uso (substituído por "já teve período").
- Partes 11, 12, 13, 15 a 28 do Plano 2.
- No front-end: Tarefa 54 do `rastreio-frontend`.

## Resultado

Estado do módulo com `situacao` (ativo, consulta, oculto), consulta de módulo nunca usado recusada (exceto o guia de configuração), contrato das permissões do secretário gerado e testado, API 7.5.0. Desvio do plano: sem marcador gravado.

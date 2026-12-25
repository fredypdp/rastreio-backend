# (feito) Tarefa 159 — Plano 2, Fase 3: só o encarregado altera o documento, fim das pendências de teste e correção do plano (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `d229db5`
**Versão da API:** 11.0.0 (**breaking**)
**Migration:** `166_remover_pendencias_de_teste_da_fase3.sql`
**Ordem de deploy:** junto com a Tarefa 64 do `rastreio-frontend`.

## Decisões (2026-12-25)

1. Não há academia em produção: nada a preservar nos PDFs de alvará.
2. Ninguém além do próprio encarregado altera os documentos dele.
3. Pela mesma razão do item 1, não há fila de conflitos da migração.

**Leitura adotada no item 2:** a academia continua a **ver** o documento e a **preencher o que a conta ainda não tem** (cadastro do estudante e "completar documentos"), sem o que um estudante escolar não seria cadastrado. Nunca substitui número ou PDF já guardados.

## O que mudou

- Removida `PUT /academia/encarregados/:codigo/documento` (rota, handler, módulo, permissão e contrato).
- Removidos o filtro `documento=conflito`, `sem_encarregado` e `documentos_a_resolver`.
- Migration 166: saem `encarregado_documentos_a_resolver` e `arquivos_alvara_sem_uso`. Nenhum arquivo é apagado do armazenamento.
- `Plano de Atualizações 2.md`: marcações das Partes 9, 15, 27 e 31 corrigidas item a item (15 e 31 ficam parciais).
- `Documentação da API.md`, `CLAUDE.md` e `Dockerfile`.

## Validação

`go build`, `go vet` e `go test -p 1 ./...` com PostgreSQL 16: tudo verde. Testado: a academia não tem rota para alterar o documento; o próprio encarregado altera; um cadastro com outro número é recusado; a migration 166 roda duas vezes.

## Fora de escopo

O que falta nas Partes 15 e 31 (listado no plano); Partes 44 e 45.

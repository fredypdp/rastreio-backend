# (feito) Tarefa 158 — Plano 2, Fase 3: documento do encarregado, passaporte, página de encarregados, fim do alvará e e-mail do secretário (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `95140bd`
**Versão da API:** 10.0.0 (**breaking**)
**Migrations:** `164_documento_identificacao_encarregado_e_passaporte.sql`, `165_remover_documento_alvara.sql`
**Ordem de deploy:** back-end e front-end (Tarefa 63 do `rastreio-frontend`) **juntos**. O front antigo não cadastra estudante escolar contra este back-end.

---

## Contexto

Partes 9, 15, 27 e 31 do Plano de Atualizações 2. As Partes 44 e 45 entraram na Fase 3 depois do pedido e **não** fazem parte desta tarefa.

## Decisões de design

- **E-mail do secretário obrigatório** (confirmado por quem pediu). Contas antigas sem e-mail continuam a receber o reenvio por SMS.
- **Passaporte:** 6 a 9 letras ou números, com ao menos um número (campo da zona de leitura ótica, ICAO 9303; a pesquisa de quem pediu aponta a mesma faixa). Espaços e hífens são retirados.
- **BI:** continua sem formato imposto pelo servidor, como antes.
- **PDF do encarregado:** abre para a academia **com educando atual** e para o administrador. É a leitura adotada do item "a confirmar" da Parte 15.
- **Troca do documento pela academia:** vale qualquer academia com educando atual, como o plano diz ("por ele ou pela academia"). O documento é único, então a troca vale também para as outras academias; fica auditada.
- **PDFs de alvará já guardados:** nada é apagado. Os caminhos ficam em `arquivos_alvara_sem_uso` para a decisão em aberto.
- **Solicitações pendentes do BI do encarregado:** reprovadas no arranque, pelo ledger, com o motivo.

## O que foi atualizado e onde

| Arquivo | O que mudou |
| --- | --- |
| `migrations/164_…` (novo) | Documento na conta; migração do BI; `encarregado_documentos_a_resolver`; passaporte; `academia_config_documentos`; view recriada |
| `migrations/165_…` (novo) | Inventário e remoção de `academia_documento_nif` e `alvara_path` |
| `internal/domain/aggregates/documento_identificacao.go` (novo) | Tipos, normalização e comando `EncarregadoDocumentoDefinido` |
| `internal/domain/aggregates/` (`estudante.go`, `documentos_matricula.go`, `contas_especificas.go`, solicitação) | Passaporte; sai o BI do encarregado; eventos `PassaporteEstudanteAlterado*`; e-mail do secretário |
| `internal/projections/` (`estudante_projection.go`, `contas_projection.go`) | Colunas novas; eventos antigos deixam de regravar o documento do encarregado |
| `internal/db/` (`crud_contas.go`, políticas) | Persistência e unicidade do documento |
| `internal/handlers/apoio/` | `documento_identificacao.go` e `canal_credenciais.go` (novos); planejamento do encarregado por documento |
| `internal/handlers/contas/` | `documento_encarregado_handlers.go` e `encarregados_listagem_handlers.go` (novos); busca, troca e secretário |
| `internal/handlers/estudantes/` | Cadastro, completar documentos, edições e rota direta com passaporte |
| `internal/handlers/academias/` | Configuração do passaporte (novo); fim do alvará |
| `internal/permissoes`, `internal/modulos`, `internal/middleware`, `cmd/server/main.go` | Rotas e permissão `encarregados.ver` |
| `internal/utils/` | Validação do passaporte; correções abaixo |

### Correções encontradas no caminho

- **E-mail com hífen era recusado** (`[';-]` incluía o `-`). Com o e-mail obrigatório, `maria-joao@…` não poderia ser secretário.
- **Toda mensagem de validação com a palavra "bilhete" virava** "BI inválido (12 números e 2 letras)", formato que o servidor nunca exigiu.

## Validação realizada

- `go build ./...`, `go vet ./...` e `go test -p 1 ./...` com PostgreSQL 16 real. Base antes da tarefa: tudo verde.
- Ciclo reverter → falhar → restaurar em: documento divergente não sobrescreve; outra academia não vê o documento; lista respeita a regra 21; e-mail do secretário obrigatório (as duas barreiras juntas); passaporte desativado recusa.
- Migration 164 testada com dados, incluindo os três tipos de conflito e a segunda execução.
- Neste ambiente o `proxy.golang.org` é bloqueado: os módulos vieram dos espelhos no GitHub por um `go.mod` temporário, fora do repositório.

## Como aplicar

1. Cópia de segurança do banco.
2. Copiar a pasta `rastreio-backend/` por cima da raiz e correr o bloco git da entrega (há um arquivo apagado).
3. Publicar junto com o front-end. As migrations correm no arranque.

## Verificação

- `GET /dominis/encarregados?documento=conflito` lista o que a migração não resolveu sozinha, incluindo `sem_encarregado`.
- `SELECT origem, COUNT(*) FROM arquivos_alvara_sem_uso GROUP BY origem;` é o relatório dos PDFs de alvará.

## Fora de escopo

Partes 44 e 45; apagar os PDFs de alvará; NIF do encarregado (Parte 20 do Plano).

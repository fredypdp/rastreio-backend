# (feito) Tarefa 163 — Plano 2, Partes 39, 41, 46 e 47: a Gestão Acadêmica é a base dos módulos (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `2a5829e`
**Entrega:** arquivos completos na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** backend e frontend (Tarefa 68 do `rastreio-frontend`) **juntos**, o backend primeiro. O front antigo envia `limite` nos complementares e passaria a receber `400`.

---

## Contexto

Os módulos complementares aceitavam um limite de estudantes próprio, diferente do da Gestão Acadêmica, e podiam ser contratados sem ela. A Facturação tinha preço fixo. O secretário via as chaves internas das permissões. Pedido: Partes 46, 39, 41 e 47 do Plano 2, marcar a Parte 3 como implementada e pôr ✅ onde só havia «implementado».

## Decisões de design

- **Uma só cotação** (`CotarContratacao`) para a tela, o pedido e a atribuição manual: a regra não pode divergir entre os três.
- **Diferença de cobertura aplicada antes da Gestão Acadêmica:** uma falha a meio nunca deixa um módulo a cobrir menos; a repetição é idempotente.
- **Pedidos que se atravessam são recusados** (`pedido_pendente`): sem isso, um complementar cotado com o limite antigo ficaria descoberto.
- **Aumento de 0 Kz** exige `limite_atual`, para um envio repetido não somar duas vezes.
- **Sem migration:** `facturacao.por_estudante` é semeada no arranque, como os outros preços.

## O que foi atualizado e onde

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/modulos/cobertura.go` (**novo**) | `DiferencasDeCobertura` (58), `GestaoContratada` (127), `CotarContratacao` (140), `pedidosQueSeAtravessam` (248), `ExpandirSemCobranca` (280) | Gestão obrigatória, limite herdado, diferenças, conflitos e aumento de 0 Kz |
| `internal/modulos/calculo.go` | `CotarExcedente` (169) | Gestão cobra só acima de 1.000; complementares só o que falta; `Cotacao.Diferencas` e `TotalAPagar`; sai o preço fixo |
| `internal/modulos/catalogo.go` | catálogo e `PrecosIniciais` | Facturação por estudante (`facturacao.por_estudante`, 10 Kz), quatro prazos |
| `internal/modulos/pedidos.go` | criação e aplicação do pedido | Conferência na trava da academia; diferenças antes e depois da ativação; `sem_gestao_academica` |
| `internal/modulos/servico.go` | `PeriodosPagos` (758), `AplicarExcedente` (801), `Ativar` (582) | Linhas por período, Gestão por último; pedido antigo de Facturação de preço fixo ainda ativa |
| `internal/modulos/pagamento_manual.go` | preparação e confirmação | Mesma cotação; conferência repetida na confirmação |
| `internal/handlers/assinaturas/*.go` (3 arquivos) | cotação, contratação, excedente, atribuição | Recusa de `limite`; `409 gestao_academica_obrigatoria` e `limite_mudou`; `gestao_academica_contratada`; resposta `sem_pagamento` |
| `internal/permissoes/permissoes.go` | `Detalhe`, `Detalhes` | Nomes das permissões concedidas |
| `internal/handlers/autenticacao/contas_pessoa_auth.go` | `perfilContaPessoa` (182; campo na 224) | `permissoes_detalhes` nos termos do nível |
| testes (`cobertura_integration_test.go` e `cmd/server/modulos_gestao_terminada_test.go` **novos**; 9 ajustados) | — | Regras novas e expectativas alteradas |
| `Documentação da API.md`, `Dockerfile`, `CLAUDE.md`, planos 1 e 2 | — | API **14.0.0** e regras |

**Contrato (14.0.0, breaking):** ver `Documentação da API.md`, secções 1.2, 29 e `GET /meu-perfil`.

## Validação realizada

Go 1.24.13 e PostgreSQL 16, integração ligada, banco novo. As dependências foram obtidas do GitHub com um `-modfile` temporário (sem acesso ao proxy Go); `go.mod` e `go.sum` não mudaram.

- Base `main` sem a mudança: suíte completa verde.
- Com a mudança: `gofmt -l cmd internal` vazio; `go build ./...` e `go vet ./...` limpos; `go test -p 1 -count=1 ./...` com 34 pacotes `ok`, nenhum `FAIL`.

| Regra desfeita | Teste que falhou |
| --- | --- |
| Exigir a Gestão Acadêmica | `Parte39NenhumModuloSemGestaoAcademica` |
| Recusar `limite` | `Parte41ComplementarHerdaOLimite` |
| Gestão aplicada por último | `Parte41FalhaAMeioNaoDeixaModuloDescoberto` |
| Pedidos que se atravessam | `Parte41PedidosQueSeAtravessam`, `Parte41Concorrencia` |
| Piso de 1.000 no excedente | `ExcedenteDaGestaoSoCobraAcimaDeMil` |
| Conferir `limite_atual` | `Parte41AumentoSemCobranca`, `Parte41Concorrencia` |
| Diferença na renovação | `Parte41RenovacaoMaiorCobraADiferencaNoMesmoPedido` |

Todas restauradas; o pacote voltou a passar.

## Falha antiga que não é desta tarefa

Nenhuma.

## Pontos a confirmar

1. O excedente sobe só o período da Gestão em curso: uma renovação já paga para depois conserva o limite dela.
2. A diferença cobrada por uma renovação futura soma ao período inteiro do complementar; uma expansão antes dessa data não volta a cobrar esses estudantes.

## Fora do escopo

Contratação conjunta (Parte 40) e pacotes de SMS (Parte 23). Dados antigos não são reescritos.

## Como aplicar e verificar

1. `git fetch origin && git diff --stat 2a5829e origin/main` (vazio = pode copiar).
2. Copiar a pasta `rastreio-backend/` por cima da raiz.
3. `gofmt -l cmd internal && go build ./... && go vet ./...` e, com PostgreSQL descartável, `go test -p 1 -count=1 ./...`.

## Resultado

Implementado e validado como acima.

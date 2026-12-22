# Tarefa 155 — Prefixo esperado nos campos de credencial do provedor (backend)

**Estado:** pendente (implementada e validada; passa a "feito" depois de aplicada)
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `b5e6918` (Tarefa 154: termos, acesso por período e envoltório da academia)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório. **Nenhum arquivo a apagar, mover ou renomear. Sem migration.**
**Ordem de deploy:** **qualquer uma.** O campo novo é opcional: o front-end antigo ignora-o e o novo (Tarefa 58) funciona sem ele, só deixa de avisar o prefixo antes do "Salvar". Publicar o back-end primeiro dá o aviso logo que o front-end entrar.

---

## Contexto

Parte 14 do Plano de Atualizações 2. A configuração do provedor de pagamento passou a ser um passo a passo (Tarefa 58), e cada etapa tem de ser validada **antes** de avançar. O servidor só recusa credenciais AppyPay no fim, com "credenciais AppyPay incompletas ou inválidas", e exige que o método GPO comece por `GPO_` e o REF por `REF_`. Contra o servidor real, com identificadores sem esses prefixos, o "Salvar" devolveu `400` e a pessoa só soube na última etapa.

## Decisões de design

- **O servidor continua a decidir.** O `prefixo` é só uma dica para o ecrã; `ValidarCredenciais` não mudou e continua a ser a única regra que aceita ou recusa.
- **Campo opcional** (`omitempty`): provedores e campos sem prefixo (PayPay, `client_id`, `client_secret`) não o enviam. É uma mudança compatível (MINOR, API 8.2.0).
- **Teste que amarra as duas metades:** o prefixo anunciado no catálogo tem de ser o que a validação exige. Se um mudar sem o outro, o teste falha.

## O que foi atualizado e onde

**3 arquivos alterados + 1 novo.**

| Arquivo | O que mudou |
|---|---|
| `internal/finance/provedor.go` | `CampoCredencial` ganha `Prefixo string` (`json:"prefixo,omitempty"`), com o comentário de que é só aviso antecipado |
| `internal/finance/provedor_appypay.go` | `gpo_method` anuncia `Prefixo: "GPO_"` e `ref_method` anuncia `Prefixo: "REF_"` |
| `internal/finance/provedor_prefixo_test.go` (novo) | Prova que cada prefixo anunciado coincide com `ValidarCredenciais` (com e sem prefixo) e que são exatamente dois campos |
| `Documentação da API.md` | Versão **8.2.0**; linha nova na tabela de versões; os dois campos do exemplo da seção 19.27 (`GET /financeiro/provedores`) mostram `prefixo` |
| `docs/Planos de Atualização/Plano de Atualizações 2.md` | Partes **14** e **29** com ✅ e as entregas explicadas; **Parte 33** passa a parcial (o "Cancelar" está corrigido); nota na Parte 36; linha no histórico |

## Validação realizada

PostgreSQL 16 real e Go 1.24.13 (dependências obtidas por espelhos do GitHub, sem alterar `go.mod`). `go build ./...` e `gofmt` limpos. `go test -p 1 ./...` em banco limpo, com `RUN_POSTGRES_INTEGRATION=1`, `SPURI_RUN_DB_INTEGRITY_TESTS=1` e `JWT_SECRET`: **32 pacotes `ok`, nenhum `FAIL`**, sobre o `main` já com a Tarefa 154 (a linha de base, antes das minhas alterações e sobre `12ebc53`, deu 31 `ok`; o 32.º é `internal/termos`, novo na Tarefa 154).

```
ok  	spuri/cmd/server	54.541s
ok  	spuri/internal/finance	10.737s
ok  	spuri/internal/termos	0.243s
... (32 linhas "ok" no total)
```

- **Mutação provada (reverter, falhar, repor):** com o prefixo do GPO trocado por `XPTO_` o teste falha com `o valor de exemplo de gpo_method não começa pelo prefixo anunciado "XPTO_"`; reposto, passa.
- **Ponta a ponta com o servidor real e o front-end da Tarefa 58:** na etapa "Credenciais", um método GPO sem prefixo não deixa avançar e mostra "Deve começar por GPO_."; com `GPO_...` e `REF_...` a gravação passou sem erro de rede e a rotação do segredo, que só existe depois de gravar, funcionou.

## Falha antiga que não é desta tarefa

Nenhuma nesta validação. Rode `go test` sempre em banco limpo e na ordem de `./...`.

## Como aplicar

1. **Confirme a base:** `git fetch origin && git diff --stat b5e6918 origin/main`. Vazio = pode substituir.
2. **Copie** a pasta `rastreio-backend/` por cima da raiz (nada a apagar).
3. **Verifique** (abaixo).

## Verificação

```bash
gofmt -l internal cmd
go build ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 JWT_SECRET=x DATABASE_URL=<banco limpo> go test -p 1 ./...
curl -s localhost:3333/financeiro/provedores -H "Authorization: Bearer <token>" | grep -o '"prefixo":"[A-Z_]*"'
```

Esperado: `gofmt` sem saída, tudo `ok`, e dois `prefixo` (`GPO_` e `REF_`).

## Fora de escopo

- Qualquer regra nova de validação: o servidor não ficou mais ou menos rígido.
- Prefixos para o PayPay e para o Intelize: não há regra de prefixo conhecida; entram, se existirem, nas Partes 36 e 37.
- A Parte 34 (referência, entidade) e a Parte 35 (limite de faltas) do plano.

## Marcar como feito

`**Estado:** feito`, `(feito)` no título, secção **Resultado** e mover para `docs/Tarefas feitas/`. A linha da versão 8.2.0 na tabela da API já está incluída.

## Checklist

- [x] ✅ `Prefixo` no catálogo (AppyPay) e teste que o amarra à validação
- [x] ✅ Mutação provada (reverter, falhar, repor)
- [x] ✅ API 8.2.0 e seção 19.27
- [x] ✅ Plano com ✅ (Partes 14 e 29) e Parte 33 parcial
- [x] ✅ `go test -p 1 ./...` completo: 32 pacotes `ok`

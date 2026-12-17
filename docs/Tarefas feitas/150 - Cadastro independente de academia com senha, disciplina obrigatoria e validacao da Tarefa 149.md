# (feito) Tarefa 150 — Cadastro independente de academia com a senha de quem pede, disciplina obrigatória e validação da Tarefa 149 (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `f42a677` (Tarefa 149)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** **backend primeiro, antes da Tarefa 53 do `rastreio-frontend`.** O frontend atual (Tarefa 52) continua funcionando com este backend; o frontend novo (Tarefa 53) precisa dele (cadastro independente com senha, disciplina obrigatória).

---

## Contexto: o que estava errado na Tarefa 149

1. **Cadastro independente de academia sem senha (erro meu).** Entendi "senha temporária por e-mail" como regra de **todos** os cadastros. O pedido era: **só o cadastro feito por administrador** gera senha temporária por e-mail; **no cadastro independente quem pede define a senha**. A 149 tirou a senha do cadastro independente. Esta tarefa a devolve.
2. **Falta de validação (confirmado).** A 149 foi entregue com lacunas que eu mesmo listei como "não validado": aprovação com PDF e aprovações simultâneas. Foram validadas agora, **e a validação achou dois defeitos reais**, corrigidos aqui (abaixo).
3. **"Rota oculta"** significava oculta **no frontend** (sem link na plataforma, endereço enviado direto aos clientes). No servidor a rota é pública e protegida por limite de taxa; o que muda está no frontend (Tarefa 53).

## O que mudou

| Item | Resultado |
| --- | --- |
| Cadastro independente com senha | `POST /academia/cadastro` exige `senha` (mesmas regras das outras contas: 8 a 128 caracteres, letra e número; `400` se faltar ou for fraca), em `multipart` (campo `senha`) ou JSON. A solicitação guarda só o **hash bcrypt** (`solicitacoes_cadastro_academia.senha_hash`, migration 159). Nunca sai na API (a lista do FPP é testada para não conter a senha nem o hash) |
| Aprovação | Cria a academia **ativa com a senha escolhida**, **sem troca obrigatória** e **sem e-mail de credenciais** (`credenciais: null`, `senha_definida_pela_academia: true`). O e-mail de aprovação diz para entrar com o código e a senha definida (nunca leva senha). Aprovação e reprovação **apagam o hash** |
| Solicitação antiga (da 149, sem senha) | Continua aprovando: o sistema gera a senha temporária e a envia por e-mail, com troca obrigatória (testado) |
| Cadastro pelo administrador | Igual à 149: sem senha no pedido (um campo `senha` é ignorado), senha temporária por e-mail, e-mail obrigatório |
| Disciplina obrigatória | `POST /academia/professores` exige **ao menos uma** `disciplinas` (`400` se vazio). Você decidiu que não precisa ser opcional |
| Plano de Atualizações 2 | Partes **11** (remoção total do suporte a documento do NIF), **12** (revisão das regras de anulação e cancelamento) e **13** (pendências da Tarefa 53) |

## Defeitos achados pela validação (e corrigidos)

1. **Aprovações simultâneas davam 500.** A transação de decisão roda em isolamento serializável; quem chegava depois recebia o erro do banco ("could not serialize access") e o código o transformava em `500` **dentro** da transação, o que impedia a repetição automática. Agora o erro volta para a rotina que repete a transação e, esgotadas as tentativas, vira **`409`**. Só uma academia é criada (testado com 4 aprovações ao mesmo tempo, em várias execuções seguidas sem falha).
2. **O PDF do NIF era movido antes da trava**, então duas aprovações disputavam o arquivo. Agora só é movido **depois** da decisão gravada. Se a mudança do arquivo falhar, a academia existe e o PDF continua guardado na solicitação. Além disso, a criação da academia dentro da decisão é **idempotente** (se o banco repetir a transação, não grava a academia duas vezes) e o caminho do PDF é limpo da solicitação depois de movido ou apagado.

## O que foi atualizado e onde

**11 arquivos alterados + 2 novos** (a migration e este documento).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `migrations/159_solicitacao_cadastro_academia_senha.sql` (**novo**) | — | Coluna `senha_hash` (nula nas solicitações antigas) |
| `internal/handlers/academias/academia_handlers.go` | `RegisterAcademiaRequest` (linha 61) e `bindRegisterAcademiaRequest` (1365) | Campo `Senha`, lido do formulário; o cadastro por administrador não o usa |
| `internal/handlers/academias/solicitacao_cadastro_handlers.go` | `SolicitarCadastroAcademia` (93, senha na 113), `conflitoDeConcorrencia` (242), `lerSolicitacao` (251), `ReprovarSolicitacaoCadastroAcademia` (311), `AprovarSolicitacaoCadastroAcademia` (386, senha própria na 426, criação idempotente na 480) | Senha escolhida, hash apagado na decisão, leitura sob trava devolve o erro, 409 em decisão concorrente, PDF movido depois da decisão |
| `internal/services/email_solicitacao_cadastro.go` | `EnviarSolicitacaoCadastroAprovada` (15) | Texto muda conforme a senha seja a escolhida ou temporária; nunca leva senha |
| `internal/handlers/contas/contas_handlers.go` | 411 | Disciplina obrigatória |
| `cmd/server/tarefa149_integration_test.go` | testes | Reescritos para a senha escolhida e ampliados (abaixo) |
| `cmd/server/contas_integration_test.go` | professor | Cadastro sem disciplina é recusado; o resto ajustado |
| `internal/handlers/academias/academia_register_publica_test.go`, `internal/handlers/administradores/seguranca_codigo_test.go` | testes de código-fonte | Passam a exigir senha com hash no cadastro independente, e continuam proibindo senha temporária ali |
| `Documentação da API.md` | cabeçalho (7.4.0), versões, cadastro independente, solicitações, professores, seção 33 | Contrato |
| `CLAUDE.md` | tabela de regras | Cadastro de academia e professor por disciplina atualizados, testes novos |
| `docs/Planos de Atualização/Plano de Atualizações 2.md` | tabela, Partes 11, 12 e 13, histórico | Pendências registradas |
| `docs/Tarefas feitas/150 - …md` (**este documento, novo**) | — | — |

## Validação realizada

Ambiente: Go 1.24.13, PostgreSQL 16.16, banco descartável. `go.mod` e `go.sum` intactos.

- `gofmt -l .` vazio; `go build ./...` e `go vet ./...` sem saída.
- `go test -p 1 ./cmd/...` → `ok`; `go test ./internal/...` → 29 pacotes `ok` e **uma** falha: `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` (`internal/projections`), que **também falha em `main` sem a mudança** (registrada nas Tarefas 148 e 149).
- **Testes novos ou ampliados** (router real, PostgreSQL real, e-mail capturado): senha ausente e fraca recusadas; hash guardado como bcrypt e fora da lista do FPP; login com a senha escolhida e **sem troca obrigatória**; senha errada não entra; nenhum e-mail de credenciais; hash apagado na aprovação e na reprovação; solicitação antiga sem senha aprova com temporária e exige troca; **pedido em `multipart` com PDF e senha** (a senha vale, o FPP baixa o PDF, a aprovação move o PDF para a academia e o download passa a funcionar, a reprovação apaga o PDF); **quatro aprovações simultâneas criam uma academia**; professor sem disciplina recusado.
- **Ciclo reverter → falhar → restaurar**, com cada regra desfeita fazendo o teste cair: senha fraca recusada, aprovação usa a senha escolhida, hash apagado na aprovação, hash apagado na reprovação, aprovação sem senha própria gera temporária, PDF só movido depois da decisão, disciplina obrigatória, e o par "leitura sob trava devolve o erro" + "conflito vira 409" (os dois **juntos** reproduzem o defeito original dos 500).
- Duas reversões **não** derrubaram teste, e digo por quê: (1) tirar a mensagem "senha é obrigatória" não muda o comportamento, porque a validação de senha já recusa o vazio (a mensagem é só mais clara); (2) tirar sozinho o mapeamento para `409` não muda nada, porque a repetição automática da transação já resolve a maioria dos casos. Cada uma das duas defesas só aparece quando a outra também falta.

**Não validado:** o armazenamento real (Mega) e o provedor real de e-mail (usei os de teste: armazenamento local e e-mail capturado).

## Falhas antigas que não são desta tarefa

As mesmas da 148 e da 149: `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` falha em `main`; `TestIntegrationConfiguracaoSistemaDefineEAuditaDeXParaY` falha em banco já usado; os testes de Facturação exigem `JWT_SECRET`.

## Como aplicar

1. **Confirme que a base não mudou:** `git fetch origin && git diff --stat f42a677 origin/main`. Vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base — não substitua e avise.
2. **Copie** a pasta `rastreio-backend/` para a raiz do repositório. **Nenhum arquivo a apagar, mover ou renomear.**
3. **Verifique** (abaixo). A migration `159` aplica sozinha na subida; confirme que `158` é a última em produção.

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 DATABASE_URL=postgres://… JWT_SECRET=… go test -p 1 ./...
```

Esperado: `gofmt` vazio; build e vet sem saída; todos `ok`, salvo as falhas antigas listadas.

## Fora de escopo

- Parte 11 do Plano 2: remoção total do suporte a upload e armazenamento de documento do NIF (o PDF é o alvará, o NIF é só o código). Até lá o servidor continua com o PDF opcional e o estado `documento_nif_status`.
- Parte 12: regras de anulação e cancelamento de cobrança (o frontend desativa os botões; o servidor não mudou).
- Parte 13: pendências do frontend.

## Marcar como feito

Já feito: este documento nasce em `docs/Tarefas feitas/` com `Estado: feito`.

## Resultado

O cadastro independente de academia volta a aceitar a senha definida por quem pede, guardada só como hash até a decisão, e a aprovação cria a academia ativa com essa senha. Só o cadastro feito por administrador gera senha temporária por e-mail. O professor passa a exigir ao menos uma disciplina. A validação que faltava achou e corrigiu dois defeitos da 149 (aprovações simultâneas dando erro 500 e disputa pelo PDF). Desvios: nenhum em relação ao pedido.

## Checklist

- [ ] Base conferida
- [ ] Arquivos copiados (11 alterados + 2 novos, contando este documento); migration 159 sem conflito de número
- [ ] `gofmt -l .` vazio; `go build` e `go vet` limpos
- [ ] `go test ./...` — todos `ok`, salvo as falhas antigas listadas

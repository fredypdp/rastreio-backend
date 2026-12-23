# (feito) Tarefa 152 — Reenvio de credenciais de secretário, professor e encarregado e demonstração só para quem não paga (backend)

**Estado:** feito
**Repositório:** https://github.com/fredypdp/rastreio-backend
**Gerado sobre:** `main` @ `d18ef35` (Tarefa 151)
**Entrega:** arquivos completos e atualizados na pasta `rastreio-backend/`, com os mesmos caminhos do repositório
**Ordem de deploy:** o `rastreio-backend` vai para produção **antes** da Tarefa 55 do `rastreio-frontend`. O front-end novo chama as três rotas de reenvio criadas aqui; sem elas, o botão "Reenviar credenciais" devolve 404. O inverso é seguro: o front-end antigo continua funcionando com este back-end (só se acrescentam rotas e campos).
**API:** 7.5.0 → **7.6.0** (MINOR: rotas novas e campos novos; nenhum campo removido)
**Migration:** nenhuma

---

## Contexto

Dois pedidos, no mesmo pacote:

1. **Parte 28 do `Plano de Atualizações 1.md` (reset de credenciais).** Só o estudante tinha "Reenviar credenciais" (Tarefa 123). Secretário, professor e encarregado criados com o SMS falhando ficavam sem saída: a tela mandava "excluir a conta e criá-la de novo". Agora a academia (e, com a permissão, o secretário) gera uma **nova senha temporária** e a envia, no mesmo desenho do estudante: invalida as sessões, liga `deve_alterar_senha`, respeita 10 minutos entre reenvios e audita o executor real.
2. **Parte 30 do `Plano de Atualizações 2.md` (demonstração só para quem não paga).** A demonstração só conferia "já foi usada". Uma academia que já pagava um módulo podia ativá-la; pior, a confirmação de um pagamento e o pedido da demonstração tomavam travas diferentes, então uma compra no meio do pedido deixava passar um período pago e uma demonstração vigentes no mesmo módulo (reproduzido por teste antes da correção).

## Decisões de design

- **Rotas fora de `/academia`, como a do estudante.** `POST /secretarios/:id/credenciais/reenviar`, `POST /professores/:id/credenciais/reenviar` e `POST /encarregados/:id/credenciais/reenviar`, todas com `RequireAcademiaOuAdmin`, para o admin alcançar o encarregado sem academia.
- **Sem permissão nova** (decisão sua). Secretário: reservada à academia; professor: `professores.gerir`; encarregado: `estudantes.credenciais` (a mesma que já cobre o envio das credenciais pendentes dos encarregados). O contrato das permissões do secretário **não mudou** (só lista ids e dependências).
- **Quem pode:** a academia reseta os seus três perfis; o secretário só professor e encarregado, **nunca outro secretário** (rota reservada + checagem no handler); `adm`/`fpp` só encarregado **sem educando em nenhuma academia**. Secretário e professor sempre têm academia, então o admin recebe 403.
- **Academia do educando lida do ledger.** `projection_encarregado_educandos` não guarda a academia e `projection_estudantes` é assíncrona. A decisão "todos os educandos são desta academia" carrega o agregado `Estudante` (síncrono): um educando acabado de cadastrar já conta (teste `ReenvioContas07`, que **não** espera a projeção). Se um educando não puder ser lido, a resposta é erro (falha fechada).
- **Resposta genérica.** Encarregado com educando em outra academia, ou sem academia, dá `403` `reenvio_indisponivel` com mensagem que não cita nenhuma outra academia (teste `ReenvioContas08` procura o código e o nome das duas academias na resposta). Conta de outra academia, ou inexistente: `404`.
- **Canal:** sempre para o contato **da própria conta**, nunca outro. **Secretário (usuário administrativo): e-mail** sempre que a conta tem e-mail, **mesmo não verificado** (decisão sua, para reduzir custo); sem e-mail, SMS. Professor: SMS (e-mail na demonstração). Encarregado: SMS, e a rota fica na Gestão Acadêmica com o recurso `envio_credenciais_estudantes`, então a demonstração a barra (o SMS é por conta do Spuri). Secretário e professor não dependem de módulo.
- **Risco aceito do e-mail sem verificação:** um e-mail digitado errado entrega a senha temporária e o código a um desconhecido. O **cadastro** do secretário continua enviando por SMS; mudar o canal do cadastro é a **Parte 31 do Plano 2**.
- **Estado "credenciais não entregues" = `deve_alterar_senha`** (o mesmo "credenciais pendentes" do estudante, já presente em `ContaDTO`). O servidor não guarda o resultado do último envio, então não há migration.
- **Recusa de canal antes da senha:** telefone inválido, ou e-mail ausente onde ele é o canal (demonstração), dá `400/422` **antes** de trocar a senha. Conta desativada: `409` `conta_inativa`. Falha do envio: `200` com `credenciais.enviada = false`; a conta nunca é apagada nem desativada.
- **E-mail próprio para reenvio.** O texto "a sua conta foi criada" seria falso num reenvio; há uma variante "as suas credenciais foram redefinidas".
- **Parte 30:** a conferência do plano pago roda **dentro** da trava `demonstracao:<codigo>`, e o `Ativar` passou a tomar também essa trava. As travas são tomadas em ordem alfabética (`ativacao:…` antes de `demonstracao:…`), então não há deadlock. "Pago" = período não cancelado, de origem diferente de `demonstracao` (plataforma ou manual), com início ≤ agora < fim, em qualquer módulo. Plano vencido ou cancelado não bloqueia. Se a academia já usou **e** paga, vale `ja_usada` (o fato mais específico).

## O que foi atualizado e onde

**13 arquivos alterados + 5 novos** (o 5º novo é este documento).

| Arquivo | Onde | O que mudou |
| --- | --- | --- |
| `internal/handlers/autenticacao/credenciais_reenvio_contas_handlers.go` (**novo**) | `ReenviarCredenciaisSecretario/Professor/Encarregado` (linhas 58–70); `educandosDoEncarregadoPorAcademia` (88); `reenviarCredenciaisConta` (124) | Handler único parametrizado pelo tipo: autorização por papel, leitura dos educandos pelo ledger, intervalo de 10 min, decisão e validação do canal antes de trocar a senha, nova senha com motivo `credenciais_reenviadas`, envio e auditoria com o executor real |
| `cmd/server/main.go` | `setupRouter`, linhas 496–499 | Registra as três rotas no grupo `protected` com `RequireAcademiaOuAdmin` |
| `internal/permissoes/rotas.go` | linhas 125–126, 268–269, 286–287 | Encarregado em `estudantes.credenciais`; professor em `professores.gerir`; secretário na lista **reservada** |
| `internal/modulos/rotas.go` | linhas 151, 397–400, 440 | Encarregado na Gestão Acadêmica com `RecursoEnvioCredenciais`; secretário e professor na lista de rotas isentas de módulo |
| `internal/handlers/apoio/autenticacao.go` | `EnviarEmailCredenciaisReenviadas` e `EnviarCredenciaisReenviadasEmail` (linhas 159–185) | Envio por e-mail das credenciais redefinidas, com as mesmas regras do envio existente (só em produção, falha nunca desfaz nada, senha fora do log) |
| `internal/services/email_modulos.go` | `EnviarCredenciaisReenviadas` (122) e `enviarCredenciaisPorEmail` (125+) | O envio existente passa a ter uma variante de reenvio: assunto e frase "credenciais redefinidas" |
| `internal/modulos/servico.go` | `ErrDemonstracaoComPlanoPago` (24–26); `comTravas` (506); `chaveTravaDemonstracao` (533); `PlanoPagoEmCurso` (538); `Ativar` (585); `AtivarDemonstracao` (704) | Trava com várias chaves em ordem; consulta de plano pago em curso; o `Ativar` toma a trava da demonstração; a demonstração recusa com plano pago, dentro da trava |
| `internal/handlers/assinaturas/assinaturas_handlers.go` | `montarAssinatura` (126–142); `AtivarDemonstracao` (337) | `demonstracao.disponivel = !usada && !plano_pago`, com `plano_pago_em_curso` e `motivo_indisponivel`; 409 com `code` `demonstracao_indisponivel_com_plano_pago` |
| `internal/projections/admin_notificar_nova_academia_test.go` | fixture do admin bootstrap (linhas 46–57) | **Correção do teste antigo** (ver "Falha antiga resolvida"): o admin bootstrap passa a ter a linha em `credenciais_conta` com `email_verificado = TRUE` (com `ON CONFLICT`, para rodar duas vezes no mesmo banco). Nenhum código de produção mudou |
| `internal/modulos/demonstracao_plano_pago_integration_test.go` (**novo**) | 8 testes `DemonstracaoParte30…` | PostgreSQL real: sem plano, pago vigente (plataforma e manual, qualquer módulo), vencido, cancelado, já usada, compra durante a demonstração, o `Ativar` esperando a trava, compra e pedido simultâneos |
| `cmd/server/demonstracao_plano_pago_test.go` (**novo**) | 2 testes `DemonstracaoParte30…` | Pela API: `disponivel`, `plano_pago_em_curso`, `motivo_indisponivel` e o 409 com código estável |
| `cmd/server/credenciais_reenvio_contas_integration_test.go` (**novo**) | 13 testes `ReenvioContas01…13` | Por perfil, por papel (academia, secretário com e sem permissão, outra academia, admin `adm`/`fpp`/gerente, professor logado), intervalo, sessões, canal, educando recém-cadastrado, encarregado de duas academias, falha de SMS no cadastro e no reenvio, telefone inválido, conta desativada, demonstração |
| `Documentação da API.md` | cabeçalho e tabela 1.2 (7.6.0); matriz de permissões; novas rotas após o reenvio do estudante; seção de módulos | Versão, rotas novas, regras de canal, `409` novo e campos novos de `demonstracao` |
| `Dockerfile` | `LABEL version` (linha 50) | `7.1.0` → `7.6.0` (estava desatualizado desde a 7.2.0) |
| `CLAUDE.md` | tabela de regras: reenvio de credenciais, demonstração, índice de testes | Regra do reenvio das três contas e da demonstração só para quem não paga |
| `docs/Planos de Atualização/Plano de Atualizações 1.md` | Parte 28 (estado **Parcial**, entregas, "Resultado"), Parte 9 (uma linha), tabela e registro | Falta só a tela do encarregado (Parte 15 do Plano 2) |
| `docs/Planos de Atualização/Plano de Atualizações 2.md` | Parte 30 (**Implementado**), Parte 15 (botão do encarregado), **Parte 31 nova**, tabela, ordem, sincronização e registro | A Parte 15 passa a incluir o botão "Reenviar credenciais"; a Parte 31 (credenciais do secretário por e-mail no cadastro) entra na Fase 3 |
| `docs/Tarefas feitas/152 - …md` (**novo**) | — | Este documento |

## Contratos (resumo; o detalhe está na Documentação da API 7.6.0)

`POST /secretarios|professores|encarregados/:id/credenciais/reenviar` → `200 { "message": "credenciais redefinidas", "credenciais": { "canal": "sms" | "email", "enviada": true | false, "motivo"? } }`. Erros: `400/422`, `403` (`reenvio_indisponivel` para o encarregado fora de alcance), `404`, `409` (`conta_inativa`), `429` (intervalo).

`POST /academia/modulos/demonstracao` → `409` `{ "code": "demonstracao_indisponivel_com_plano_pago" }`. `GET /academia/modulos` → `demonstracao: { disponivel, usada, em_curso, plano_pago_em_curso, motivo_indisponivel }`.

## Consulta para academias que já têm demonstração e plano pago ao mesmo tempo (somente leitura)

Esta tarefa **não corrige dados** (não há acesso ao banco de produção) e não apaga nada. Para listar o caso antes de decidir qualquer correção:

```sql
SELECT d.codigo_academia, d.modulo,
       d.inicio AS demo_inicio, d.fim AS demo_fim,
       p.origem AS pago_origem, p.inicio AS pago_inicio, p.fim AS pago_fim
FROM modulos_periodos d
JOIN modulos_periodos p
  ON p.codigo_academia = d.codigo_academia AND p.modulo = d.modulo
WHERE d.origem = 'demonstracao' AND d.cancelado_em IS NULL AND d.fim > now()
  AND p.origem <> 'demonstracao'  AND p.cancelado_em IS NULL AND p.fim > now()
ORDER BY d.codigo_academia, d.modulo;
```

Além do mesmo módulo, vale olhar academias com demonstração vigente em um módulo e plano pago vigente **no outro** (retire `AND p.modulo = d.modulo` da junção). Pelo código anterior, o primeiro caso só nasce da corrida descrita no Contexto; o segundo nasce de qualquer compra feita antes da demonstração.

## Validação realizada

Ambiente: PostgreSQL 16 real, Go 1.24.11, banco descartável. O proxy de módulos Go e o `golang.org` não eram alcançáveis, então usei uma cópia do `go.mod` fora do repositório com espelhos do GitHub para `golang.org/x/*` (o `go.mod` e o `go.sum` entregues **não** foram alterados).

- **Base limpa (`d18ef35`) × com a mudança:** `go build ./...` e `go vet ./...` limpos; `gofmt -l .` vazio.
- **`./cmd/...` em banco novo: 136 testes `ok`, 0 falhas, 2 pulados** (já eram pulados na base). Em `main` limpo eram 121 `ok`; os novos são 15 (13 do reenvio + 2 da API da demonstração). Repeti no **mesmo banco** e o resultado é o mesmo.
- **`./internal/...`: todos os pacotes `ok`**, inclusive `internal/projections` (que falhava em `main`; ver abaixo).
- **`./internal/modulos`:** os 8 testes novos passam.
- **Testes de reversão (provam que os testes pegam o defeito):** (a) tirando a trava da demonstração do `Ativar`, `DemonstracaoParte30CompraEPedidoSimultaneos…` falha **na primeira rodada** e `…AtivarEsperaATrava…` também; (b) desligando a conferência do plano pago, os testes de recusa falham; (c) deixando a academia redefinir encarregado com educando em outra academia, `ReenvioContas08` falha; (d) ignorando a regra "sem academia" do admin, `ReenvioContas04` e `08` falham; (e) deixando conta de outra academia alcançável, `ReenvioContas04` falha; (f) trocando a senha antes de validar o telefone, `ReenvioContas11` falha. Em todos o código foi restaurado e a suíte voltou a passar.
- **Achados durante a validação:** a troca de senha de contas de pessoa é auditada na entidade `CredenciaisConta` (não na do professor), com `Acao = SenhaAlterada` e o secretário como executor; o `iat` do JWT tem precisão de segundos, então o teste de sessão invalidada espera 1,1 s.

## Falha antiga resolvida nesta tarefa

`internal/projections` → `TestGetAdminsParaNotificarNovaAcademiaFiltraPorPermissao` **falhava em `main` limpo** (`d18ef35`), em banco novo: não achava o admin `fpp.bootstrap@example.com` na lista de quem recebe o aviso de nova academia. **Causa: o próprio teste estava desatualizado**, não o ambiente nem o código de produção. Desde a Tarefa 144 o e-mail verificado vive em `credenciais_conta`; os outros admins do teste têm essa linha, o "bootstrap" não tinha, e a consulta (que exige e-mail verificado) o excluía corretamente. **Correção:** o teste cria a linha de credenciais do bootstrap com e-mail verificado (`ON CONFLICT`, porque o `TRUNCATE` de `projection_admins` não limpa `credenciais_conta` e o banco pode ser reaproveitado). Rodado duas vezes no mesmo banco: `ok`. A consulta `GetAdminsParaNotificarNovaAcademia` não foi alterada.

## Como aplicar

1. **Confirme que a base não mudou** (vazio = pode substituir; se aparecer algum arquivo, ele mudou depois da base: não substitua e avise):

   ```bash
   git fetch origin main
   git rev-parse --short origin/main      # esperado: d18ef35
   git diff --stat d18ef35 origin/main -- CLAUDE.md Dockerfile "Documentação da API.md" cmd/server/main.go internal/handlers/apoio/autenticacao.go internal/handlers/assinaturas/assinaturas_handlers.go internal/modulos/rotas.go internal/modulos/servico.go internal/permissoes/rotas.go internal/services/email_modulos.go "docs/Planos de Atualização"
   ```

2. **Copie** a pasta `rastreio-backend/` do pacote para a raiz do repositório, mantendo os caminhos. Nenhum arquivo é apagado, renomeado ou movido.
3. **Verifique** (abaixo).
4. **Rode o bloco git** da resposta (ele só faz a parte do git).

## Verificação

```bash
gofmt -l .
go build ./...
go vet ./...
RUN_POSTGRES_INTEGRATION=1 SPURI_RUN_DB_INTEGRITY_TESTS=1 DATABASE_URL=postgres://… go test -p 1 -count=1 ./...
```

`gofmt -l .` vazio; `go build` e `go vet` sem saída. `go test` com PostgreSQL de teste descartável: tudo `ok`. Os testes novos usam `JWT_SECRET` (o CI já o define).

## Fora de escopo

- **Tela do encarregado** com o botão "Reenviar credenciais": a rota está pronta; a tela é a Parte 15 do `Plano de Atualizações 2.md` (já registrada lá). A Tarefa 55 do `rastreio-frontend` entrega os botões de **secretários** e **professores**.
- **Canal do cadastro** do secretário por e-mail (hoje o cadastro envia por SMS): registrado como **Parte 31 do `Plano de Atualizações 2.md`** (pedido em 2026-12-19), na Fase 3.
- **Correção de dados** de academias com demonstração e plano pago ao mesmo tempo (só a consulta acima).
- **Permissão nova** para o reenvio (reaproveitamos `professores.gerir` e `estudantes.credenciais`); verificação do e-mail do secretário antes de usá-lo como canal.
- Guardar o resultado do último envio (exigiria migration); reenvio em lote; aviso ao titular de que a senha foi redefinida.

## Resultado

Implementadas a Parte 28 do Plano 1 (back-end, completa; falta a tela do encarregado) e a Parte 30 do Plano 2. Desvios do texto dos planos: o secretário recebe por e-mail sempre que tem e-mail (decisão do produto); o encarregado depende da Gestão Acadêmica por causa do SMS por conta do Spuri; a academia do educando vem do ledger; o estado "credenciais não entregues" é `deve_alterar_senha`. API 7.6.0, sem migration.

---
modificado: 01-01-2027 12:00
criado: 05-04-2026 13:01
---
Versão atual: 18.1.0
## Índice

1. [Convenções Globais](#1-convenções-globais)
2. [Estruturas de Dados](#2-estruturas-de-dados)
3. [Autenticação](#3-autenticação)
4. [Perfil e Conta](#4-perfil-e-conta)
5. [Email](#5-email)
6. [Academias](#6-academias)
7. [Ano Letivo](#7-ano-letivo)
8. [Estudantes](#8-estudantes)
9. [Solicitação de Matrícula (removida)](#9-solicitação-de-matrícula-removida)
10. [Cursos](#10-cursos)
    - [10.1 `GET /academia/cursos`](#101-get-academiacursos)
    - [10.2 `GET /academia/curso/:id`](#102-get-academiacursoid)
    - [10.3 `POST /academia/curso`](#103-post-academiacurso)
    - [10.4 `PUT /academia/curso/:id/ativar`](#104-put-academiacursoidativar)
    - [10.5 `PUT /academia/curso/:id/desativar`](#105-put-academiacursoiddesativar)
    - [10.6 `PUT /academia/curso/:id/dados`](#106-put-academiacursoiddados)
    - [10.7 `DELETE /academia/curso/:id`](#107-delete-academiacursoid)
    - [10.8 `POST /academia/curso/async`](#108-post-academiacursoasync)
    - [10.9 `PUT /academia/curso/ativar/async`](#109-put-academiacursoativarasync)
    - [10.10 `PUT /academia/curso/desativar/async`](#1010-put-academiacursodesativarasync)
    - [10.11 `PUT /academia/curso/dados/async`](#1011-put-academiacursodadosasync)
    - [10.12 `DELETE /academia/curso/async`](#1012-delete-academiacursoasync)
11. [Matérias](#11-matérias)
12. [Turmas](#12-turmas)
13. [Notas](#13-notas)
14. [Faltas](#14-faltas)
15. [Avaliações Finais](#15-avaliações-finais)
16. [Admins](#16-admins)
17. [Jobs Assíncronos](#17-jobs-assíncronos)
18. [Batch Assíncrono](#18-batch-assíncrono)
19. [Financeiro / Provedores de pagamento](#19-financeiro--provedores-de-pagamento)
20. [Armazenamento](#20-armazenamento)
21. [Integrações Externas / Ziett (Teste)](#21-integrações-externas--ziett-teste)
22. [Sumários](#22-sumários)
23. [Serviços (catálogo fixo)](#23-serviços-catálogo-fixo-transporte-e-atividade-extracurricular)
24. [Documentos Extras](#24-documentos-extras)
25. [Comunicação](#25-comunicação)
26. [Secretários](#26-secretários)
27. [Professores](#27-professores)
28. [Encarregados](#28-encarregados)
29. [Módulos e assinatura](#29-módulos-e-assinatura-partes-9-e-10)
30. [Facturação (Ulemo)](#30-facturação-ulemo-parte-12)
31. [Guia de avaliação final (ensino superior)](#31-guia-de-avaliação-final-ensino-superior)
32. [Credenciais pendentes da demonstração](#32-credenciais-pendentes-da-demonstração)
33. [Professores por disciplina e gestão de turma](#33-professores-por-disciplina-e-gestão-de-turma)
22. [Sumários](#22-sumários)
23. [Serviços (catálogo fixo)](#23-serviços-catálogo-fixo-transporte-e-atividade-extracurricular)
24. [Documentos Extras](#24-documentos-extras)

---

## 1. Convenções Globais

### Atores do Sistema

| Ator              | Papel                                                              |
| ----------------- | ------------------------------------------------------------------ |
| **Admin FPP**     | Administrador máximo. Cria academias, outros admins, faz rebuilds. |
| **Admin ADM**     | Ativa/desativa academias e admins de nível inferior.               |
| **Admin Gerente** | Consultas e ações básicas administrativas.                         |
| **Academia**      | Gere estudantes, cursos, matérias, turmas, secretários e professores. |
| **Secretário**    | Trabalha **em nome da academia**, só com as permissões que ela lhe concedeu (seção 26). |
| **Professor**     | Consulta as turmas e matérias a que está vinculado (seção 27). |
| **Encarregado**   | Responde pelos estudantes do nível escolar (educandos) (seção 28). |
| **Estudante**     | Visualiza os próprios dados acadêmicos.                            |

---

### Envelope de Erro

Todas as rotas retornam erros exclusivamente neste envelope padronizado (`utils.RespondWithError`/`RespondWithDetailedError`):

```json
{
  "error": "VALIDATION_ERROR | UNAUTHORIZED | FORBIDDEN | NOT_FOUND | CONFLICT | RATE_LIMIT | INTERNAL_ERROR | ERROR",
  "message": "mensagem de erro para o cliente",
  "request_id": "identificador da requisição",
  "details": [
    {
      "field": "type",
      "code": "required",
      "message": "o campo 'type' é obrigatório"
    }
  ]
}
```

> `details` é opcional. Ele aparece quando a rota consegue apontar exatamente
> o campo, o código interno do problema e uma explicação acionável para o
> cliente corrigir a requisição. Em `/academia/anos-academicos`, `details`
> também pode aparecer em `409 Conflict` quando a alteração é bloqueada por
> estudantes ativos vinculados ao ano/período removido.

---

### 1.1.1 Conflito por operação única em andamento

Rotas que criam ou alteram dados com unicidade funcional usam uma guarda transacional no PostgreSQL antes de uploads, validações caras e gravação de eventos. Quando outra requisição equivalente ainda está em andamento, a API retorna `409 Conflict` com mensagem de operação pendente/em criação, mesmo antes de a projeção ficar consultável.

A proteção cobre explicitamente `POST /estudante/solicitacoes-edicao/nome`, `POST /estudante/solicitacoes-edicao/bilhete-identidade`, `POST /estudante/solicitacoes-edicao/bilhete-identidade-encarregado` e `POST /estudante/solicitacoes-edicao/data-nascimento` pela chave canônica `codigo_estudante + campo`; cobre solicitações de status acadêmico pendentes por `codigo_estudante + codigo_academia + tipo`; e cobre a criação efetiva de estudante por BI principal normalizado nos fluxos de cadastro direto e aprovação de matrícula. Reservas são liberadas em falhas antes da persistência e finalizadas/liberadas quando o fato único deixa de estar pendente.

---

### 1.2 Versionamento da API

A linha `Versão atual` no topo deste documento segue o **Versionamento Semântico** (`MAJOR.MINOR.PATCH`) e é atualizada **na mesma tarefa** que altera a API:

- **MAJOR** — mudança incompatível para quem já consome a API: rota removida ou renomeada, campo JSON removido ou com outro significado, campo novo **obrigatório** num pedido, regra de acesso que passa a negar o que antes era permitido.
- **MINOR** — acrescenta algo compatível: rota nova, campo novo opcional, permissão nova, código de erro novo em fluxo novo.
- **PATCH** — corrige o comportamento ou a documentação sem alterar o contrato.

| Versão | Tarefa | Resumo |
| --- | --- | --- |
| **18.1.0** | 170 | **SMS agendado e mensagens automáticas** (Parte 27 do Plano 1, §29.14): rotas novas em `/academia/comunicacao/sms/agendamentos`, `…/regras` e `/admin/comunicacao/sms/regras` (só `fpp`); configuração nova `SMS_SPURI_AUTOMATICO_TETO_DIARIO`. Nada do que existia muda. Migration 173 |
| **18.0.0** | 169 | **Link de ativação no lugar da senha por e-mail** (Parte 48 do Plano 2), **breaking**. (1) Nenhum e-mail leva senha: criação e reenvio por e-mail (administrador, instituição, secretário e professor na demonstração) enviam um link `{FRONTEND_URL}/ativar-conta#<chave>` (§3.3). (2) Rota nova e pública `POST /ativar-conta`. (3) Quem ativa pelo link fica com o e-mail verificado e sem troca obrigatória de senha. SMS não muda. Migration 172; o front-end com a página `/ativar-conta` tem de estar publicado antes ou ao mesmo tempo |
| **17.0.0** | 168 | **Segredo de webhook só para o dono do contexto** (Parte 36 do Plano 2), **breaking**. (1) `GET /financeiro/credenciais/:id/webhook-secret` passa a responder `403` ao administrador `fpp` quando a credencial é de uma instituição (§19.12); continua a responder ao `fpp` para o contexto `spuri` e à própria instituição. (2) Os textos devolvidos pela API (erros, avisos, descrições do catálogo de permissões e das configurações), e os e-mails e SMS, passam a dizer **"instituição"** em vez de "academia"; campos, valores, rotas e códigos não mudam. Sem migration |
| **16.0.0** | 167 | **Saldo de SMS e cobertura do excedente** (Parte 23 do Plano 1 e Parte 41 do Plano 2), **breaking**. (1) Todo SMS pago pelo Spuri exige saldo no provedor; não há envio sem saldo (§29.12). (2) Rotas retiradas: `POST /admin/comunicacao/cota-spuri/solicitacoes` e `…/:id/confirmar`. `GET /admin/comunicacao/cota-spuri` passa a devolver o saldo no provedor. (3) Uma mensagem consome 1 SMS; o campo `segmentos` sai do histórico. (4) Só a GoSMS: `ZIETT` como provedor padrão dá `400` e o teste da Ziett responde `503 ziett_sem_saldo`. (5) O excedente vale também para as renovações já pagas e os acréscimos podem ter data (`acrescimos`, `vale_desde`, `vale_ate`, `periodo_inicio`, `periodo_fim`). (6) Novo, sem quebrar: SMS manual da academia com filtros e citação (`/academia/comunicacao/sms/…`, §29.13). |
| **15.1.0** | 166 | **Aviso de compra aos administradores** (Parte 25 do Plano 2, evento 44): quando uma cobrança do Spuri é paga (módulo, excedente ou pacote de SMS, pelo provedor ou marcada à mão), todos os administradores ativos com e-mail verificado recebem um e-mail (§36). Sem rotas nem campos novos, sem migration. |
| **15.0.0** | 164 | **Pacotes de SMS e notificações académicas, financeiras e de serviços** (Partes 23, 24 e 25 do Plano 1), **breaking**. (1) O módulo `comunicacao` passa a contratar-se por pacote e fica ativo enquanto houver SMS (§29.12). (2) O SMS escrito por um **administrador** passa a consumir a cota **do Spuri**; sem cota dá `409 cota_sms_insuficiente` (§25.4). (3) Os eventos 21, 22, 23 e 24 deixam de ser configuráveis: **notas e faltas nunca saem por SMS** e `PUT /academia/notificacoes/configuracao` recusa-os (§25.6). (4) Novos e-mails automáticos (§36). Rotas novas: `GET /academia/comunicacao/cota`, `/admin/comunicacao/cota-spuri` (+ solicitações). |
| **14.0.0** | 163 | **A Gestão Acadêmica é a base dos módulos** (Partes 39, 41, 46 e 47 do Plano 2), **breaking**. (1) Nenhum outro módulo se contrata, cota, renova ou atribui sem período **pago** de Gestão Acadêmica em curso: `409 gestao_academica_obrigatoria`. (2) `limite` só na Gestão Acadêmica: enviá-lo nos outros módulos dá `400`. (3) A **Facturação** passa a custar 10 Kz por estudante e mês (chave `facturacao.por_estudante`; as quatro chaves de preço fixo saem). (4) Excedente: na Gestão só se cobra o que passa de 1.000; os outros módulos pagam o que ainda não cobrem; aumento de 0 Kz sobe na hora, sem pedido (`limite_atual` obrigatório). (5) A diferença de cobertura vai no mesmo pedido (`diferencas`, `total_a_pagar`). (6) `GET /meu-perfil` do secretário ganha `permissoes_detalhes`. Sem migration. |
| **13.0.0** | 162 | Nada de detalhe interno para o cliente, **breaking**: `credenciais.motivo` só tem `falha_envio`, `em_fila`, `telefone_invalido`, `conta_ainda_nao_disponivel` e `demonstracao_credenciais_pendentes`; falhas de armazenamento respondem uma frase neutra; o erro do provedor de SMS só vai para o administrador. Encarregados: `turma`, `ano`, `nome_academia`, `deve_alterar_senha` e `pode_reenviar_credenciais`. Sem migration. |
| **12.0.0** | 161 | **Notificações de segurança e conta** (Parte 22 do Plano 1), **breaking**: `PUT /me/email` e `PUT /me/telefone` passam a responder **`202`** (a troca não vale ainda) quando o contacto atual está **verificado**, e exigem `POST /me/contato/confirmar`. Novas: verificação de telefone (`/me/telefone/verificacao...`), recuperação de senha por SMS (`/telefone/recuperar-senha/...`) e avisos por e-mail/SMS (seção 35). Corrigido: o 2FA de secretário, professor e encarregado falhava. Migration `168`. |
| **11.1.0** | 160 | **Núcleo de notificações** (Parte 21 do Plano 1): fila com idempotência, histórico, SMS por evento configurável pela academia (`/academia/notificacoes/configuracao`, seção 25.6), tarefas agendadas e resumos, limites (`429`) nas rotas públicas e no login. Remetentes e mensagens passam a CRUD. **Corrigido (segurança):** o histórico de SMS guardava a senha temporária; agora guarda só "conteúdo protegido" e a migration `167` apaga o que estava na tabela. |
| **11.0.0** | 159 | Decisões sobre a Fase 3, **breaking**: **só o próprio encarregado altera o documento dele**. Removida `PUT /academia/encarregados/:codigo/documento`. Sem academias em produção, saem os conflitos de migração: o filtro `documento=conflito`, `sem_encarregado` e `documentos_a_resolver`. Migration `166`. |
| **10.0.0** | 158 | **Plano 2, Fase 3** (Partes 9, 15, 27 e 31), **breaking**. (1) O documento do encarregado passa para a **conta dele**: saem `bilhete_identidade_encarregado` (cadastro e consultas; agora `encarregado_bilhete_identidade` ou `encarregado_passaporte`), `bi_encarregado` dos documentos do estudante e as rotas de solicitação/decisão do BI do encarregado (404). (2) **Passaporte** como equivalente do BI (seção 34). (3) **Página de encarregados** e permissão `encarregados.ver` (seção 34). (4) Removido o envio/download do **alvará** e os campos `documentos`, `documento_nif_*` das academias. (5) **E-mail do secretário obrigatório**; as credenciais vão por e-mail. Corrigido: e-mail com hífen deixa de ser recusado; mensagens de validação que citavam "bilhete" deixam de ser trocadas por um texto genérico. Migrations `164` e `165`. |
| **9.0.0** | 157 | **Avaliação final do superior fixa no código** (Parte 3 do Plano 2), **breaking**. Removidas (404): `POST`/`GET`/`PUT`/`DELETE /academia/avaliacao-final/regras`, `POST`/`DELETE /academia/categorias-nota` e os `/async`. `configuracao-status` deixa de devolver `guia-avaliacao-final`, `categorias-superiores` e `regras-superiores`. Novas: `GET /academia/avaliacao-final/disponibilidade` e `GET /dominis/avaliacao-final/sem-mecanismo`. **Limite de faltas sem teto de 500** e passo opcional `limite-faltas` (Parte 35, migration `163`). **Recálculo visível** (Parte 32): `recalculo_pendente`, `so_recalculadas`, `avaliacoes_anuladas` e novo formato de `motivo_recalculo` |
| **8.3.0** | 156 | **Pagamento por referência** (Parte 34 do Plano 2), **compatível**: só acrescenta. Toda cobrança `REF` passa a ter o bloco `referencia` (`entidade`, `numero`, `valido_ate`), igual em todos os provedores, devolvido na criação, na repetição, no detalhe, no cancelamento, no histórico e nos pedidos de módulos; `referencia_situacao` (`a_gerar` ou `indisponivel`) e `valor` no resultado da cobrança. Corrigido: a consulta, o webhook, a reconciliação e o cancelamento já não apagam a entidade e a referência; o aviso assíncrono da AppyPay já não faz descartar o aviso de pagamento. Migration `162` recupera as cobranças antigas (seção 19.32) |
| **8.2.0** | 155 | **Prefixo esperado nos campos de credencial do provedor** (Parte 14 do Plano 2). `GET /financeiro/provedores` (seção 19.27) ganha, em cada item de `campos_credenciais`, o campo **opcional** `prefixo` (ex.: `"GPO_"` e `"REF_"` no AppyPay), omitido quando o campo não tem prefixo. É só um aviso antecipado para o ecrã validar a etapa de credenciais; **quem decide continua a ser a validação do provedor** no `POST`/`PUT` das credenciais. Compatível: só acrescenta. Sem migration. |
| **8.1.0** | 154 | **Termos do sistema, acesso por período de vínculo e envoltório da academia** (Partes 12 e 13 do Plano 2). **Sem rota removida nem campo renomeado.** (1) Todo texto devolvido pela API (`message` e `details[].message` de erro, mensagens de sucesso de matérias, rótulos do catálogo de permissões `GET /academia/permissoes`) usa **Disciplina** (escola) ou **Cadeira** (ensino superior) pelo nível da academia da requisição (o secretário recebe o termo da academia dele); sem academia (administrador) usa **Disciplina/Cadeira**; campos e rotas seguem `materia`. (2) `GET /academia/encarregados/buscar`: `encarregado.total_educandos` conta **só os educandos da academia que consulta** (antes somava todas as academias). (3) `GET /financeiro/cobrancas/estudante/:codigo` e `/financeiro/mensalidades/estudante/:codigo`: a academia que **já teve** o estudante vinculado (período encerrado) volta a consultar as cobranças que ela emitiu, mesmo sem ter posto o estudante numa turma. (4) Eventos novos do ledger e linhas novas de `auditoria_crud` levam o **envoltório** (academia, ator, conta, sujeito, partes e vínculo): `metadata.envoltorio` e `auditoria_crud.envoltorio`; as linhas anteriores ficam sem envoltório e com o mesmo hash. (5) Migration 161: `auditoria_crud.envoltorio` e tabela `vinculos_conta_academia` (períodos do professor e do secretário, com preenchimento dos existentes). |
| **8.0.0** | 153 | **Notas e faltas só por professores** (Parte 2 do Plano 2). **Rotas removidas (breaking, respondem 404):** `POST /academia/notas-aluno`, `PATCH /academia/notas-aluno/:id`, `POST /academia/notas-aluno/async`, `POST /academia/faltas-aluno`, `PATCH /academia/faltas-aluno/:id`, `PUT /academia/faltas-aluno/:id/desvincular-sumario`, `POST /academia/faltas-aluno/async`. **Rotas novas:** `POST /professor/notas`, `PATCH /professor/notas/:id`, `DELETE /professor/notas/:id`, `POST /professor/notas/async`, `POST /professor/faltas`, `PATCH /professor/faltas/:id`, `DELETE /professor/faltas/:id`, `PUT /professor/faltas/:id/desvincular-sumario`, `POST /professor/faltas/async`, `GET /professor/categorias-nota`, `GET /professor/sumarios`; o professor também acompanha os seus lotes em `/jobs`. A escrita exige vínculo ativo turma + matéria com o estudante. **Recálculo da avaliação final** (escolar e superior) quando uma nota ou falta muda. `GET /professor/turmas` deixou de responder 500. |
| **7.6.0** | 152 | **Reenvio de credenciais de secretário, professor e encarregado** (Parte 28 do Plano 1) e **demonstração só para quem não paga** (Parte 30 do Plano 2). **Rotas novas, só acrescentadas:** `POST /secretarios/:id/credenciais/reenviar`, `POST /professores/:id/credenciais/reenviar`, `POST /encarregados/:id/credenciais/reenviar` (logo após o reenvio do estudante, nesta documentação). **Muda comportamento (sem remover campo):** `POST /academia/modulos/demonstracao` passa a recusar com `409` e `code: "demonstracao_indisponivel_com_plano_pago"` a academia que tem plano ou módulo **pago** em curso; em `GET /academia/modulos`, `demonstracao.disponivel` passa a ser `false` com plano pago em curso e a resposta ganha `demonstracao.plano_pago_em_curso` (boolean) e `demonstracao.motivo_indisponivel` (`"ja_usada"`, `"plano_pago_em_curso"` ou `""`). A confirmação de um pagamento passa a tomar a mesma trava da ativação da demonstração. Sem migration. |
| **7.5.0** | 151 | **Situação do módulo para a academia** (Parte 14 do Plano 2). O estado de cada módulo (`GET /academia/modulos`, `GET /academia/modulos/ativos`, catálogo) ganha o campo `situacao`: `ativo`, `consulta` (a academia já teve período do módulo, de qualquer origem, inclusive demonstração e cancelado) ou `oculto` (nunca teve). **Mudança de comportamento:** a **consulta** (GET/HEAD) de um módulo `oculto` passa a ser recusada com 403 `modulo_inativo`, como a ação; a exceção é `GET /academia/configuracao-status` (guia de configuração inicial). Módulo `consulta` continua como antes (consulta passa, ação recusada). Sem migration. |
| **7.4.0** | 150 | Correção da Tarefa 149 e validação. **Cadastro independente de academia volta a aceitar a senha definida por quem pede:** `POST /academia/cadastro` exige `senha` (mesmas regras de senha das outras contas; `400` se ausente ou fraca); a solicitação a guarda só como **hash** (`solicitacoes_cadastro_academia.senha_hash`, migration 159) e a aprovação cria a academia ativa com essa senha, **sem troca obrigatória e sem e-mail de credenciais** (`credenciais: null`, `senha_definida_pela_academia: true`); aprovação e reprovação apagam o hash. Só o cadastro feito por administrador (`POST /dominis/academia/cadastro`) gera a senha temporária e a envia por e-mail. Solicitação criada na 149 (sem senha) continua aprovando com senha temporária por e-mail. **`disciplinas` passa a ser obrigatório** (ao menos uma) em `POST /academia/professores`. **Decisões concorrentes da mesma solicitação** dão `409` para a que chega depois (antes podiam dar `500`); o PDF do NIF só é movido para a academia depois da decisão gravada. |
| **7.3.0** | 149 | Professor por disciplina, cadastro de academia por solicitação, documento NIF opcional, encarregado mais velho e guia de avaliação final em arquivo único. **Rotas removidas:** `POST /academia/professores/:id/vinculos` e `PUT /academia/vinculos-professor/:vinculo_id/reatribuir` (o vínculo com a turma passa à gestão de turma). **Mudanças de contrato:** `POST /academia/professores` troca `vinculos` por `disciplinas` (`vinculos` preenchido dá `400`); `POST /academia/cadastro` deixa de criar conta e de aceitar `senha`: grava uma **solicitação** (`201 { id, status: "pendente" }`); `POST /dominis/academia/cadastro` exige `email` (telefone opcional) e envia as credenciais por **e-mail**; o reenvio de credenciais da academia também vai por e-mail; `GET /academia/avaliacao-final/guia`: `versoes` tem no máximo o guia atual e `POST` num guia existente devolve `200` (substitui). **Rotas novas:** `POST/DELETE /academia/professores/:id/disciplinas`, `GET /academia/turma/:codigo/professores`, `PUT /academia/turma/:codigo/professores/:materia_id`, `GET /dominis/solicitacoes-cadastro-academia`, `GET …/:id/alvara`, `PUT …/:id/aprovar`, `PUT …/:id/reprovar`. **Campos novos:** `documento_nif_status` e `documento_nif_rotulo` na ficha (`GET /consultar-academia/:codigo`) e na lista (`GET /academias`) de academias, só para autenticados. **Regra nova:** o encarregado é sempre mais velho do que o estudante. Migration 158. |
| **7.2.0** | 148 | Demonstração com cadastro, credenciais pendentes e guia de avaliação final do ensino superior. **Muda comportamento** (sem remover campo): (1) durante a demonstração o cadastro de estudantes e de encarregado **passa a funcionar** (limite `500` estudantes) mas as credenciais **não são enviadas**: `credenciais.enviada = false`, `credenciais.motivo = "demonstracao_credenciais_pendentes"`, e ficam pendentes (seção 32); o recurso excluído da demonstração passa a ser `envio_credenciais_estudantes` (em vez de `cadastro_estudantes` e `cadastro_encarregado`), que também barra `POST /estudantes/:codigo/credenciais/reenviar`. (2) Rotas novas, só acrescentadas: `GET/POST /academia/avaliacao-final/guia`, `GET /academia/avaliacao-final/guia/download`, `GET /dominis/avaliacao-final/guias`, `GET /dominis/avaliacao-final/guias/:codigo_academia/download` (seção 31); `GET /academia/credenciais-pendentes`, `POST /academia/credenciais-pendentes/enviar` (seção 32). (3) `GET /academia/configuracao-status` ganha o passo `guia-avaliacao-final` para o superior (`categorias-superiores` e `regras-superiores` continuam na resposta até a Parte 3 do Plano 2). Migration 157. |
| **7.1.0** | 147 | Parte 12: **Facturação com Ulemo** (seção 30). Rotas novas, sem mudar nenhuma existente: `GET/PUT /facturacao/configuracao`, `PUT/DELETE /facturacao/credenciais`, `GET /facturacao/documentos` (+ `/:id` e `/:id/pdf`), `POST /facturacao/facturas`, `POST /facturacao/documentos/:id/emitir`, `POST /facturacao/documentos/:id/notas-credito`, `GET /facturacao/recibos` e `GET /facturacao/recibos/cobranca/:cobranca_id` (+ `/pdf`), e o equivalente do Spuri em `/admin/facturacao/*` (só FPP). O pagamento confirmado passa a gerar sozinho um comprovativo (FR, ou RC se houver factura) emitido pelo Ulemo, guardado no Mega e enviado ao e-mail verificado de quem pagou. Tabelas CRUD novas (migration 156): `facturacao_emissores`, `facturacao_documentos`, `facturacao_envios_email`. |
| **7.0.3** | 146 | Correção, sem alterar o contrato das rotas. Parte 2B, entrega 2B-5: o contato do estudante (e-mail, telefone, telefone do encarregado e a verificação dos telefones) passa a ser gravado direto na tabela `estudante_cadastro`, na mesma transação do restante, com a auditoria em `auditoria_crud` (só com os nomes dos campos, sem os valores), em vez de eventos no ledger; o evento de criação do estudante leva só a identidade e o vínculo. Rotas, campos, permissões e respostas são os mesmos. Comportamento que muda: alterar só o contato já não incrementa `version` nem muda `updated_at` do estudante, porque não há mais evento. |
| **7.0.2** | 145 | Correção, sem alterar o contrato das rotas. (1) Parte 2B, entrega 2B-4: administradores, academias, secretários, professores e encarregados (com permissões e vínculos) passam a ser gravados direto nas tabelas, com a auditoria na mesma transação (`auditoria_crud`), em vez de passar pelo ledger; rotas, campos, permissões e respostas são os mesmos. O ano letivo da academia continua em event sourcing, agora no agregado próprio `AnoLetivoAcademia`, com tabela de projeção própria. Comportamentos que mudam: a leitura logo depois de gravar já devolve o dado novo; `GET /dominis/auditoria/delecoes` lê o ledger (deleções antigas e de estudante) e a `auditoria_crud` (deleções de administrador e de academia); as projeções `admins`, `academias` e `contas` deixam de existir, então `POST /dominis/projections/rebuild/:name` com esses nomes responde que a projeção não foi encontrada, e passa a existir a `anos_letivos_academia`; um e-mail ou vínculo em conflito, que a projeção antiga descartava em silêncio, agora é recusado com erro. (2) Parte 29-3: `GET /academia/modulos` devolve `"periodos": []` (e não `null`) para a academia sem períodos de módulo. |
| **7.0.1** | 144 | Correção, sem alterar o contrato. Parte 2B, entrega 2B-2: hash de senha, senha temporária, invalidação de sessões, 2FA e e-mail verificado passam a ficar na tabela `credenciais_conta`, gravada na mesma transação do comando e auditada em `auditoria_crud` (sem o hash), em vez de eventos no ledger. Rotas, campos, permissões e respostas são os mesmos. Efeito operacional: o admin FPP existente é obrigado a trocar a senha no primeiro acesso depois do deploy. |
| **7.0.0** | 143 | **Incompatível.** Parte 11 (pagamento manual). (1) `motivo` passa a ser **obrigatório** em `POST /financeiro/cobrancas/:id/pago-externamente` e `POST /financeiro/mensalidades/obrigacoes/pago-externamente`, e o campo `observacao` **deixa de existir** (o texto vai em `motivo`, até 300 caracteres). Campos novos opcionais: `forma_pagamento`, `data_pagamento` e `valor` (conferência). (2) Rota nova `POST /financeiro/servicos-extras/obrigacao/pago-externamente` (lançamento de serviço extra sem cobrança). (3) Rotas novas só do FPP, sempre com código por e-mail: `GET /admin/modulos/pagamentos-manuais/pedidos`, `POST /admin/modulos/pagamentos-manuais/solicitacoes` e `POST /admin/modulos/pagamentos-manuais/solicitacoes/:id/confirmar` (seção 29.11). (4) Código de erro novo `409 pedido_nao_marcavel` e finalidade nova `pagamento_manual` do código por e-mail. Os módulos ativados à mão têm `origem: "manual"` nos períodos. Detalhes na seção 19 (Pagamento fora da plataforma) e na seção 29.11. |
| **6.1.0** | 142 | Parte 10 (contratação paga de módulos e excedente), **compatível**: só acrescenta. Rotas novas (seção 29.10), todas reservadas à academia e isentas do bloqueio por módulo: `GET /academia/modulos/pagamento`, `POST /academia/modulos/contratacoes`, `POST /academia/modulos/excedente`, `GET /academia/modulos/pedidos`, `GET /academia/modulos/pedidos/:id` e `POST /academia/modulos/pedidos/:id/cancelar`. A cobrança sai no provedor ativo do Spuri (contexto `spuri`) e o módulo (ou o limite do excedente) só é ativado quando o pagamento é confirmado. Códigos de erro novos, só nas rotas novas: `pedido_pendente`, `pedido_ja_pago`, `pagamento_indisponivel`, `metodo_indisponivel`. Nenhuma rota existente mudou. |
| **6.0.0** | 141 | **Incompatível.** Parte 9 (módulos e assinaturas). Toda ação (POST, PUT, PATCH, DELETE) das academias, secretários, professores, estudantes e encarregados passa a exigir o módulo ativo e responde `403` com `code` `modulo_inativo` (ou `recurso_indisponivel`) quando não está; a consulta (GET) continua. O cadastro de estudantes (individual e em lote) passa a respeitar o limite da Gestão Acadêmica e responde `409` com `code` `limite_estudantes`. Rotas novas (seção 29): `GET /modulos/ativos`, `GET /academia/modulos`, `GET /academia/modulos/cotacao`, `GET /academia/modulos/excedente/cotacao`, `POST /academia/modulos/demonstracao`, `GET /admin/modulos/precos`, `GET /admin/modulos/precos/:chave/versoes`, `POST /admin/modulos/precos/alteracoes`, `POST /admin/modulos/precos/alteracoes/:id/confirmar`, `GET /admin/academias/:codigo/modulos`. Durante a demonstração gratuita, `POST /academia/secretarios` e `POST /academia/professores` exigem `email` e enviam as credenciais por e-mail (`credenciais.canal = "email"`). |
| **5.1.0** | 140 | Parte 8 (validação do módulo financeiro). Acrescenta, sem remover nada: (1) **validador único de valor monetário** em toda entrada de dinheiro (`amount`, `minAmount`, `valor` da mensalidade, preços e taxa dos serviços): número finito, maior que zero, no máximo 2 casas decimais e no máximo `999999999999.99`; fora disso é recusado com `400` e nada é gravado (antes, um valor acima do limite só era recusado pelo banco depois de o evento já estar no ledger, e `valor` da mensalidade aceitava infinito); (2) **uma dívida nunca tem duas cobranças abertas**, mesmo com pedidos simultâneos (antes, 12 pedidos ao mesmo tempo geravam 10 cobranças; a restrição passa a ser do banco, migration 149); o pedido perdedor recebe a mesma recusa `já possui cobrança em aberto`; (3) **troca de provedor** (19.31): a cobrança pendente do outro provedor passa a ser **substituída também quando o provedor não sabe fechá-la (AppyPay)**, em vez de bloquear a nova; a resposta de geração ganha `cobranca.cobrancas_substituidas` e `cobranca.aviso_substituicao` (o estudante é avisado para não pagar pela referência antiga); (4) **pagamento tardio** de uma referência substituída é aplicado à dívida e a cobrança nova ainda aberta é cancelada; (5) **código de erro novo `409`** quando há pagamento em andamento (`há um pagamento em andamento para esta dívida; aguarde a confirmação antes de gerar outra referência`); a mensagem do `409` de cancelar/anular/reativar passa a dizer `pagamento em andamento (aguardando confirmação)`. (6) **corrigido:** uma consulta em que o provedor deixa de dizer sucesso (pendente, falhada, fechada) já não rebaixa uma cobrança **paga** para `aguardando_pagamento` (a mensalidade já ficava paga; a cobrança regredia). Comportamentos que mudam: com a AppyPay como provedor anterior, a cobrança nova deixa de ser recusada (era `já possui cobrança em aberto`); pagamento tardio em cobrança substituída deixa de gerar só `CobrancaConflitoPosCancelamento` e passa a quitar a dívida (cobranças canceladas por outro motivo continuam a gerar conflito). |
| **5.0.1** | 138 e 139 | Correção, sem alterar o contrato das rotas. Documentos extra, categorias de nota e configurações do sistema passam a ser gravados direto na tabela, com a auditoria na mesma transação (`auditoria_crud`), em vez de passar pelo ledger; rotas, campos, permissões e respostas são os mesmos. Comportamentos que mudam: a leitura logo depois de gravar já devolve o dado novo; o rótulo repetido de documento extra passa a ser barrado pelo banco mesmo com duas requisições ao mesmo tempo (a resposta de erro é a mesma); recadastrar o código de uma categoria de nota removida agora a reativa (antes ela voltava inativa e o código ficava inutilizável); a gravação de um segredo de configuração e a sua auditoria entram na mesma transação. `GET /dominis/metrics` ganha o campo `integridade` (16.5). Parte interna: o ledger passa a recusar campos de senha, hash e código de verificação, e as colunas da `auditoria_crud` foram renomeadas (`conta_*` e `executor_*`). |
| **5.0.0** | 137 | **Incompatível.** Parte 7: o catálogo de serviços passa a ser fixo (Transporte e Atividade extracurricular). Saem as rotas `POST/PUT/DELETE /academia/servicos-extras[/:id[/desativar|/reativar]]`, `GET /academia/servicos-extras/:id` e todas as de `/academia/categorias-servico`, e os campos `categoria_servico_id`, `tipo_cobranca`, `preco_unico`, `documento_obrigatorio` e `detalhes_personalizados`. Entram as rotas de gestão do Transporte (rotas e veículos) e da Atividade (horários e turmas da atividade) em 23.2 e 23.3; a inscrição ganha `rota_id` e `veiculo_ids` (transporte) e `turma_id` na aprovação (atividade coletiva); a cobrança passa a ser só mensalidade nos meses escolhidos do ano civil (23). Corrige `POST /financeiro/servicos-extras/obrigacao/pagamento`, que ignorava o `solicitacao_id` do corpo. |
| **4.1.0** | 136 | Acrescenta o provedor **PayPay** (MULTICAIXA Express = `GPO` e MULTICAIXA Reference = `REF`) ao catálogo (19.27), com a rota pública `POST /webhooks/paypay/notificacoes` (19.30), autenticada pela assinatura RSA do PayPay. Campos novos e opcionais: `multilinha` nos campos de credencial; `pago_em_duplicidade`, `duplicidade_com`, `pagamento_divergente` e `valor_pago_provedor` nas cobranças. Passam a valer as regras de troca de provedor, pagamento em duplicidade e pagamento divergente (19.31). Cancelar uma cobrança de um provedor que sabe fechar pedidos (PayPay) fecha-a também no provedor. Nova chave de sistema `PAYPAY_API_URL` (16.7). |
| **4.0.2** | 134 e 135 | Correção, sem alterar o contrato. Turmas, sumários e a configuração de faltas passam a ser gravados direto na tabela, com a auditoria na mesma transação (`auditoria_crud`), em vez de passar pelo ledger; rotas, campos, permissões e respostas são os mesmos. Comportamentos que mudam: a leitura logo depois de gravar já devolve o dado novo; `DELETE /academia/curso/:id` agora apaga turmas inativas e vazias, matérias inativas e o curso numa única transação; a ação de um secretário "em nome da academia" passa a constar na auditoria de cursos, matérias, turmas, sumários e configuração de faltas. |
| **4.0.1** | 133 | Correção, sem alterar o contrato. Cursos e matérias passam a ser gravados direto na tabela, com a auditoria na mesma transação (`auditoria_crud`), em vez de passar pelo ledger; rotas, campos, permissões e respostas são os mesmos. Efeitos visíveis: a leitura logo depois de gravar já devolve o dado novo (sem esperar projeção); `DELETE /academia/curso/:id` valida as turmas antes de gravar qualquer coisa e deleta o curso e as matérias dele numa só transação; `PUT /academia/materia/:id/dados` passa a recusar de fato um `curso_id` de outra academia, como a documentação já dizia. |
| **4.0.0** | 130 e 131 | **Incompatível.** Três novos tipos de login (`secretario`, `professor`, `encarregado`). O cadastro de estudante do nível escolar passa a exigir o encarregado (bloco `encarregado`, ou os campos `encarregado_*`). `PUT /estudante/encarregado/telefone` removida. O telefone das credenciais de estudante do nível escolar é sempre o do encarregado (sem queda para o do estudante). Reenvio de credenciais pelo admin (`adm` ou `fpp`) só para estudante sem nenhuma academia. |
| 3.1.0 | 129 | Acrescenta as configurações do sistema editáveis por administradores (seção 16.7). A versão não tinha sido atualizada na entrega da Tarefa 129 e foi corrigida na entrega seguinte. |
| 3.0.1 | — | Estado anterior à correção acima. |

### Termos de exibição (Plano 2, Parte 12)

O sistema escreve **Disciplina** nas escolas e **Cadeira** no ensino superior, no lugar de "matéria" / "matéria disciplinar", e **"sistema de gestão"** no lugar de "plataforma de gestão". O termo vem do **nível da academia** da requisição (`escola` ou `superior`); sem academia no contexto (administradores): **Disciplina/Cadeira** (plural: Disciplinas/Cadeiras). É só exibição: **nomes de campo, rotas e identificadores não mudam** (`materia_id`, `/academia/materia`, `materias`). Vale para `message` e `details[].message` das respostas de erro, para as mensagens de sucesso de matérias e para os rótulos de `GET /academia/permissoes`. Quem consome a API **não deve** interpretar o texto de uma mensagem: o contrato são os campos e os códigos.

### Acesso por período de vínculo e envoltório do fato (Plano 2, Parte 13; regras 21 e 22)

- **Regra 21.** A academia só acessa os dados de uma pessoa (estudante, encarregado, professor, secretário) nos intervalos em que ela esteve vinculada a ela e no que foi registrado com o código dela. **O secretário tem o mesmo limite da academia em nome de quem trabalha** (mesmo status, mesmo `tipo_acesso`, mesmo recorte de dados). Administradores ficam fora por papel e são auditados. Estudante: períodos de `projection_estudante_vinculos` (`SemAcesso`, `AcessoAnterior` com perfil reduzido, `AcessoAtual`); encarregado: interseção dos períodos encarregado↔educando e educando↔academia; professor e secretário: períodos de `vinculos_conta_academia` (um por vínculo; reativar a conta abre outro). Cobranças e documentos fiscais que a academia emitiu seguem visíveis a ela depois da saída do estudante (item b: registrados com o código dela); turmas, verificação de integridade, reenvio de credenciais, documentos do estudante e ações de escrita sobre o estudante são só da academia **atual**.
- **Regra 22.** Todo fato novo registra o **envoltório**: `academia` (código), `ator` e `conta` (`tipo`, `id`), `sujeito` (`tipo`, `id`), `partes` (`estudante`, `encarregado`, `professor`, `secretario`) e `vinculo` (`tipo`, `id`, `desde`, quando existir). Vai em `metadata.envoltorio` no ledger e em `auditoria_crud.envoltorio` (JSONB, protegido pelo hash encadeado; chave de segredo é recusada). Eventos e linhas anteriores à versão 8.1.0 **não se reescrevem**: ficam sem envoltório e com o mesmo hash.

---

## 2. Estruturas de Dados

### 2.1 Tipos Base

```typescript
type UserType   = 'academia' | 'estudante' | 'admin'
type AdminRole  = 'fpp' | 'adm' | 'gerente'
type AcademiaNivel = 'escola' | 'superior'
type AcademiaType = 'public' | 'private'
type NivelEscolar = 'fundamental' | 'medio' | 'misto'
type StatusGeralEstudante = 'inativo' | 'ativo' | 'pendente_documentos'
type StatusEscolar = 'inativo' | 'em_andamento' | 'finalizado'
type TipoEnsino = 'fundamental' | 'medio' | 'superior'
type Turno = 'manha' | 'tarde' | 'noite'
type CursoType = 'medio' | 'superior'
type ModeloCursoMedio = 'liceu' | 'tecnico'
type MateriaType = 'fundamental' | 'medio' | 'superior'
type Genero = 'masculino' | 'feminino'
type TipoNota = 'escolar' | 'superior'
type JobStatus = 'pending' | 'processing' | 'done' | 'failed'
type JobEventType = 'job_enqueued' | 'job_progress' | 'job_done' | 'job_failed'
```

**Períodos de nota:**

- Escolar (fixos): `1_trimestre`, `2_trimestre`, `3_trimestre`
- Superior (dinâmicos): `1_semestre`, `2_semestre`, ..., `N_semestre`

**Categorias de nota:**

- Escolas (`nivel="escola"`) usam categorias fixas do sistema por ano acadêmico; podem consultá-las por `GET /academia/categorias-nota`, mas não podem criar/remover categorias.
- Academias superiores (`nivel="superior"`) usam quatro categorias fixas em todos os semestres (`pp1`, `pp2`, `exame_final`, `exame_recurso`), mais as que o mecanismo de avaliação da instituição acrescentar. Não há cadastro de categorias.

```typescript
type CategoriaNotaEscolarFixaCodigo =
  | 'nota_professor'
  | 'prova_trimestral'
  | 'exame_final'
  | 'exame_recurso'
  | 'nota_pap'
```

| Código fixo | Rótulo | Aplicação escolar |
| --- | --- | --- |
| `nota_professor` | Nota do professor/Avaliação contínua | Anos regulares do fundamental e médio; também aparece nos anos com exame. |
| `prova_trimestral` | Prova trimestral | Anos regulares do fundamental e médio; também aparece nos anos com exame. |
| `exame_final` | Exame final | Apenas `6_ano_fundamental`, `9_ano_fundamental` e `3_ano_medio`. |
| `exame_recurso` | Exame de recurso | Apenas `6_ano_fundamental`, `9_ano_fundamental` e `3_ano_medio`. |
| `nota_pap` | Prova de Aptidão Profissional | Apenas `4_ano_medio` de curso médio com `modelo="tecnico"`. |

**Formato do ano letivo:** `YYYY_YYYY` (ex: `2025_2026`)

---

### 2.2 Admin

```typescript
interface AdminDTO {
  id: string               // UUID
  nome: string
  email: string
  role: AdminRole          // 'fpp' | 'adm' | 'gerente'
  status: string           // 'ativo' | 'inativo'
  email_verificado: boolean
  telefone?: string
  telefone_verificado: boolean  // reservado; verificação ainda não implementada
  created_by?: string      // UUID do admin criador (null para o primeiro FPP)
  total_acoes_realizadas?: number
  created_at: string       // RFC3339
  updated_at: string       // RFC3339
  version: number
}
```

---

### 2.3 Academia

```typescript
interface AcademiaDTO {
  id: string
  nivel: AcademiaNivel            // 'escola' | 'superior'
  type: AcademiaType              // 'public' | 'private'
  nome: string
  codigo_academia: string         // ex: 'LDA20261'
  provincia: string               // código de 3 letras, ex: 'LDA'
  endereco: string
  telefone?: string              // 9 dígitos, sem DDI
  telefone_verificado: boolean   // reservado; verificação ainda não implementada
  email?: string
  email_verificado: boolean
  website?: string
  nivel_escolar?: NivelEscolar    // apenas para nivel='escola'
  anos_academicos?: string[]      // anos do fundamental (ex: ['1_ano_fundamental'])
  status: string                  // 'ativo' | 'inativo' | 'deletado'
  cursos: string[]                // lista de nomes de cursos
  motivo_desativacao?: string     // apenas para admin ver; também usado como motivo da deleção
  deleted_at?: string             // presente quando status='deletado'
  deletado_por?: string           // UUID do admin FPP executor
  total_estudantes: number
  ano_letivo?: string             // ex: '2025_2026'
  tipo_ano_letivo?: string        // 'escolar' | 'superior'
  ano_letivo_ativado_em?: string  // RFC3339
  anos_letivos_lista: AnoLetivoItem[]
  documentos?: Record<string, DocumentoDTO> // documentos de estudante
  created_at: string
  updated_at?: string
  version: number
}

interface AnoLetivoItem {
  ano_letivo: string              // ex: '2025_2026'
  tipo: 'escolar' | 'superior'
  definido_por: string            // UUID da academia
  definido_em: string             // RFC3339
}
```

---

### 2.4 Estudante

```typescript
interface EstudanteDTO {
  id: string
  nome: string
  codigo_estudante: string        // ex: 'ABC1234'
  email?: string
  telefone?: string              // 9 dígitos, sem DDI
  telefone_verificado: boolean   // reservado; verificação ainda não implementada
  telefone_encarregado?: string  // 9 dígitos, sem DDI
  telefone_encarregado_verificado: boolean // reservado
  email_verificado: boolean
  bilhete_identidade?: string
  passaporte?: string
  genero: Genero
  data_nascimento: string         // 'YYYY-MM-DD'
  codigo_academia?: string
  status: StatusGeralEstudante    // 'ativo' | 'inativo' | 'pendente_documentos'
  status_escolar_fundamental: StatusEscolar
  status_escolar_medio: StatusEscolar
  status_superior: StatusEscolar
  ano_escolar_fundamental?: string // ex: '3_ano_fundamental'
  ano_escolar_medio?: string      // ex: '2_ano_medio'
  ano_superior?: string           // ex: '1_ano_superior'
  semestre_atual?: number         // apenas superior; inteiro sequencial (1..N)
  curso_medio_id?: string         // UUID
  curso_superior_id?: string      // UUID
  total_notas?: number
  total_faltas?: number
  documentos?: Record<string, DocumentoDTO>
  created_at: string
  updated_at: string
  version: number
}
```

**Valores de `EstudanteDTO.status` (`StatusGeralEstudante`):**

- `ativo` — estudante com vínculo geral ativo e documentação completa.
- `inativo` — estudante desvinculado/inativo no vínculo geral.
- `pendente_documentos` — estudante criado textualmente por fluxo em lote/fallback, mas ainda bloqueado até concluir o envio dos documentos obrigatórios.

---


### 2.5 Documento (DocumentoDTO)

```typescript
interface DocumentoDTO {
  path: string
  file_url: string
  // Rota autenticada do backend para download inline do PDF no escopo da consulta.
  download_url: string
}

```

### 2.6 Curso

```typescript
interface CursoDTO {
  id: string
  nome: string
  type: CursoType            // preenchido automaticamente pelo backend e imutável
  modelo?: ModeloCursoMedio  // obrigatório e exposto apenas em cursos médios
  anos_academicos: string[]  // ex: ['1_ano_medio', '2_ano_medio', '3_ano_medio']
  periodos?: string[]        // ex: ['1_semestre', '2_semestre'] — apenas para superior
  codigo_academia: string
  status: string             // 'ativo' | 'inativo' | 'deletado'
  created_at: string
  updated_at: string
  version: number
}
```

---

### 2.7 Matéria

```typescript
interface MateriaDTO {
  id: string
  nome: string
  type: MateriaType          // preenchido automaticamente (exceto escola mista, que informa no create)
  anos_academicos?: string[]  // ex: ['2_ano_fundamental'] ou ['1_ano_medio', '2_ano_medio']; médio aceita múltiplos anos, exceto 4_ano_medio
  periodo?: string            // ex: '1_semestre' — obrigatório para superior
  pendencia_permitida: boolean // disponível apenas para superior; define se pode ficar pendente
  pendencia_nivel_conclusao?: string // ex: '2_semestre'; limite máximo com pendência superior
  codigo_academia: string
  curso_id?: string           // UUID — obrigatório para medio e superior
  status: string              // 'ativo' | 'inativo' | 'deletado'
  created_at: string
  updated_at: string
  version: number
}
```

---

### 2.8 Turma

```typescript
interface TurmaDTO {
  id: string
  codigo_turma: string
  codigo_academia: string
  nivel: string               // ex: '3_ano_fundamental'
  curso_id?: string           // UUID
  turno: Turno
  tipo_agrupamento: 'turma' | 'grupo' // derivado de nivel: 'grupo' quando nivel = '4_ano_medio', 'turma' nos demais; nunca é gravado
  tema_trabalho?: string      // tema do trabalho do grupo; só existe em grupos do 4º ano médio (máx. 200 caracteres)
  estudantes: string[]        // lista de codigo_estudante (estudante só pode estar em uma turma por vez)
  historico_estudantes_ano_letivo: Record<string, string[]> // ano_letivo -> estudantes que já passaram na turma
  status: string              // 'ativo' | 'inativo' | 'deletado'
  status_alterado_por?: string // UUID
  status_alterado_em?: string  // RFC3339
  created_at: string
  updated_at: string
  version: number
}
```

No `4_ano_medio` não existem turmas: os estudantes são separados em **grupos**, cada um com um trabalho de tema próprio (`tema_trabalho`). É o mesmo recurso e as mesmas rotas de turma (`/academia/turma…`); `codigo_turma` continua sendo o identificador do grupo.

---

### 2.9 Nota

```typescript
interface NotaDTO {
  id: string
  codigo_estudante: string
  codigo_academia: string
  ano_lectivo: string         // ex: '2025_2026'
  ano_academico: string       // ex: '3_ano_fundamental'
  periodo: string             // ex: '1_trimestre' ou '1_semestre'
  materia_disciplinar_id: string // UUID
  materia_nome?: string
  tipo: TipoNota
  categoria: string           // código de categoria cadastrada pela academia
  nota: number                // >= 0
  observacao?: string
  registered_at: string
  event_id: string
  version: number
}
```

---

### 2.10 Categoria de Nota

```typescript
interface CategoriaNotaDTO {
  codigo_academia: string
  codigo: string
  nome: string
  descricao: string
  anos_academicos: string[]   // superior: sempre vazio (vale para todos os semestres)
  source: "system"
  fixed: true
  readonly: true
  status: "ativo"
}
```

Usado em: `GET /academia/categorias-nota`, `GET /estudante/categorias-nota` e `GET /professor/categorias-nota`.

---

### 2.11 Falta

```typescript
interface FaltaDTO {
  id: string
  codigo_estudante: string
  codigo_academia: string
  ano_lectivo: string
  ano_academico: string
  periodo: string              // 1_trimestre, 2_trimestre, 3_trimestre, 1_semestre ou 2_semestre
  data: date                  // date-only (ISO: YYYY-MM-DD)
  materia_disciplinar_id: string
  materia_nome?: string
  quantidade: number
  observacao?: string
  sumario_id?: string          // UUID — vínculo opcional com o sumário/aula (ver 2.14 Sumário)
  sumario_titulo?: string      // snapshot do título do sumário no momento do vínculo; não muda se o sumário for renomeado depois
  registered_at: string
  event_id: string
  version: number
}
```

---

### 2.12 Registro de Nota (consulta global)

```typescript
interface NotaRegistroDTO {
  id: string
  codigo_estudante: string
  estudante_nome: string
  codigo_academia: string
  academia_nome: string
  ano_lectivo: string
  ano_academico: string
  periodo: string
  materia_disciplinar_id: string
  materia_nome: string
  tipo: TipoNota
  categoria: string
  nota: number
  observacao?: string
  registered_at: string
  event_id: string
  version: number
}
```

Usado em: `GET /notas`

---

### 2.13 Registro de Falta (consulta global)

```typescript
interface FaltaRegistroDTO {
  id: string
  codigo_estudante: string
  estudante_nome: string
  codigo_academia: string
  academia_nome: string
  ano_lectivo: string
  ano_academico: string
  periodo: string              // 1_trimestre, 2_trimestre, 3_trimestre, 1_semestre ou 2_semestre
  data: date
  materia_disciplinar_id: string
  materia_nome: string
  quantidade: number
  observacao?: string
  sumario_id?: string          // UUID — vínculo opcional com o sumário/aula (ver 2.14 Sumário)
  sumario_titulo?: string      // snapshot do título do sumário no momento do vínculo
  registered_at: string
  event_id: string
  version: number
}
```

Usado em: `GET /faltas`

---

### 2.13 Avaliação Final

```typescript
interface AvaliacaoFinalDTO {
  id: string
  event_id: string
  codigo_estudante: string
  codigo_academia: string
  ano_lectivo: string
  tipo_ensino: TipoEnsino
  ano_academico_atual: string    // ex: '2_ano_fundamental'
  proximo_ano_academico?: string // ex: '3_ano_fundamental'
  aprovado: boolean
  observacao?: string
  registered_at: string
  version: number
}
```

---

### 2.14 Sumário

```typescript
interface SumarioDTO {
  id: string
  codigo_academia: string
  sumario_titulo: string
  descricao?: string
  periodo: string              // 1_trimestre..3_trimestre (escolar) ou N_semestre (superior, igual ao período da matéria)
  ano_academico: string        // deve pertencer aos anos_academicos da matéria vinculada
  nivel: string                 // 'fundamental' | 'medio' | 'superior' — espelha MateriaDTO.type
  type: string                  // 'escolar' | 'superior' — derivado de nivel
  curso_id?: string             // UUID — inferido automaticamente da matéria, nunca aceito do cliente
  materia_id: string            // UUID
  criado_por?: string           // UUID
  status: string                 // 'ativo' | 'deletado' — não há estado 'inativo' para sumário
  created_at: string
  updated_at: string
  version: number
}
```

Representa o registro de uma aula (sumário). `curso_id`, `nivel` e `type` são sempre derivados de `materia_id` no momento da criação — o cliente nunca os envia diretamente. Usado em: seção 22 (Sumários) e opcionalmente referenciado por `FaltaDTO.sumario_id`/`sumario_titulo` (2.11).

---

### 2.15 Job

```typescript
interface JobSummary {
  id: string
  type: string
  status: JobStatus
  progress: number        // 0 a 100
  total_items: number
  done_items: number
  fail_items: number
  error?: string
  created_at: string
  started_at?: string
  completed_at?: string
}

interface JobDetail extends JobSummary {
  results: JobItemResult[]
}

interface JobItemResult {
  index: number
  sucesso: boolean
  dados?: any
  erro?: string
}
```

---

### 2.16 Resposta de Criação de Job Batch Assíncrono

```typescript
interface AsyncBatchAcceptedResponse {
  message: string
  job_id: string
  total_items: number
  status: JobStatus
  poll_url: string
}
```

---

## 3. Autenticação

### Segurança e Autenticação

### Consulta pública de academias

As rotas `GET /academias` e `GET /consultar-academia/:codigo` são públicas com autenticação opcional. Usuários não autenticados podem consultar a lista de academias ou uma academia específica pelo código, mas a resposta expõe somente os campos públicos: `nivel`, `type`, `nome`, `codigo_academia`, `provincia`, `endereco`, `nivel_escolar` e `anos_academicos`. Para escolas fundamentais ou mistas, `anos_academicos` informa os anos acadêmicos ofertados sem exigir sessão.

As rotas `GET /academia/cursos?codigo_academia=...` e `GET /academia/curso/:id` também são públicas com autenticação opcional para consulta dos cursos e dos anos desses cursos em escolas de nível `medio` ou `misto` e academias do nível superior. Academias autenticadas continuam consultando os próprios cursos sem informar `codigo_academia`; admins autenticados continuam informando `codigo_academia` na listagem.

Quando a requisição envia `Authorization: Bearer <jwt_token>` válido, a API preserva o contrato autenticado anterior, retornando também campos operacionais para usuários autenticados e campos administrativos adicionais para admins. Tokens enviados em formato inválido, expirados ou pertencentes a contas inativas devem ser rejeitados com `401`.

### 3.1 JWT

- Algoritmo: HS256
- Expiração configurável via `JWT_EXPIRY_HOURS` (padrão: 24h), no banco (seção 16.7) ou na variável de ambiente; vale para os tokens emitidos depois da alteração
- Secret configurável via `JWT_SECRET` (obrigatório em produção)
- Payload: `user_id` (UUID) e `user_type` (string)

### 3.2 Senhas

- Algoritmo: bcrypt com custo padrão
- Toda conta criada por terceiros (estudante, academia, administrador, secretário, professor, encarregado) nasce com uma **senha temporária** de 8 caracteres alfanuméricos sorteados com `crypto/rand` (sem os ambíguos `I l O o 0 1`), de **troca obrigatória** no primeiro acesso. Não existe senha padrão derivada do código nem senha fixa por perfil.
- A senha temporária chega ao titular **só por SMS** (estudante, academia, secretário, professor e encarregado, pelo envio padronizado de comunicação). **Por e-mail nunca vai senha**: vai um link de ativação (§3.3). Só o hash é gravado, em `credenciais_conta` (nunca no ledger); a senha em claro **nunca** aparece em resposta HTTP nem em log. SMS e e-mail só são enviados com `ENV=production` (o e-mail de administrador sai em qualquer ambiente, se o Brevo estiver configurado); fora disso ver `CREDENCIAIS_LOG_DEV` em `.env.example`.
- Enquanto a conta usa a senha temporária (`deve_alterar_senha = true`), o servidor responde `403` com `"code": "SENHA_TEMPORARIA"` em **todas** as rotas autenticadas, exceto `GET /meu-perfil`, `PUT /alterar-senha` e `POST /logout`. A flag vive em `credenciais_conta` (a senha temporária a liga; a troca de senha a desliga conforme o motivo) e não depende de reconstrução do ledger.
- Motivos da troca de senha: `alteracao_usuario` (o titular trocou; também é o valor assumido em eventos antigos sem motivo), `reset_senha` (recuperação por link; desliga a flag e invalida as sessões anteriores) `troca_senha_temporaria` (o titular trocou a senha ainda temporária; desliga a flag e invalida as sessões anteriores) e `credenciais_reenviadas` (reenvio; liga a flag e invalida as sessões anteriores).
- `sessoes_validas_desde`: tokens emitidos antes deste instante (comparação em segundos) passam a receber `401 "sessão encerrada: faça login novamente"`. É atualizada por `reset_senha`, `credenciais_reenviadas` e `troca_senha_temporaria`; a troca normal (`alteracao_usuario`) não a altera.
- Códigos de erro de autenticação: todo `401` do `AuthMiddleware` traz `"code": "SESSAO_INVALIDA"` (token ausente/inválido/expirado, conta bloqueada, sessão encerrada); o `401` de negócio (ex.: senha atual errada) não o traz. Se o estado da conta não puder ser consultado (erro de banco) o middleware **falha fechado** com `503`. Estudante **desvinculado** (`inativo`) lê tudo, paga e gere a conta, mas toda outra escrita responde `403` com `"code": "CONTA_DESVINCULADA"`. A academia só entra com a conta `ativa`.
- Todas as alterações de senha passam pelo ledger (evento)

### 3.3 Link de ativação (Parte 48)

Substitui todo envio de senha por e-mail.

- O e-mail leva o nome, o código (no administrador, o e-mail de entrada) e o endereço `{FRONTEND_URL}/ativar-conta#<chave>`. Vai como **texto**, sem `<a href>`, porque o Brevo reescreve os links `<a>` para medir cliques e não há opção por mensagem para o desligar.
- A chave tem 32 bytes aleatórios; o servidor guarda só o SHA-256 (`chaves_ativacao`). Vale **72 horas** e **uma vez**.
- Deixa de valer quando: é usada; um link novo é enviado; a senha muda; a conta é desativada ou excluída; o e-mail da conta muda.
- Até ativar, a conta tem uma senha aleatória que ninguém recebe, com `deve_alterar_senha = true`.
- Abrir o endereço não gasta a chave: só o `POST` abaixo.

#### POST /ativar-conta

**Proteção**: pública (limite por IP). **Request:** `{ "chave": "…", "nova_senha": "…" }` (regras de senha das outras contas).

**Response 200:** `{ "message": "Senha definida. Já pode entrar." }`. Não devolve token. Define a senha, marca o e-mail como verificado, invalida os links de recuperação pendentes e avisa da troca de senha.

**Erros:** `400` com a mesma resposta para chave desconhecida, usada, invalidada ou expirada; `400` para senha fraca (o link **não** é gasto); `429`.


### 3.3 Hash Chain do Ledger

Cada evento no ledger tem um hash SHA256 que inclui o hash do evento anterior:

```
hash(evento_N) = SHA256(conteúdo_N + hash(evento_N-1))
```

Qualquer adulteração de um evento invalida toda a cadeia a partir daquele ponto, tornando a adulteração detectável.

### 3.4 Whitelist de Eventos

Apenas eventos previamente autorizados podem ser gravados no ledger (`safe_queries.go`). Qualquer evento desconhecido é rejeitado antes de chegar ao banco.

### 3.5 Segurança das Queries

- Todas as queries SQL usam prepared statements com placeholders (`$1`, `$2`, ...)
- Nomes de tabelas interpolados dinamicamente só ocorrem em um switch fechado com valores constantes (sem input do usuário)
- Inputs validados e sanitizados antes de qualquer operação

### 3.6 Perfis de acesso: secretário, professor e encarregado

`POST /login` aceita três tipos novos além de `admin`, `academia` e `estudante`. O JWT traz o tipo **real** de quem entrou (`user_type`: `secretario`, `professor` ou `encarregado`). Código de login: duas letras + seis dígitos (`SC123456`, `PF123456`, `EN123456`), ou o e-mail depois de verificado. O e-mail é único entre **todos** os tipos de conta.

**Identidade efetiva.** Para trabalhar "em nome de" outra conta sem duplicar rotas, o servidor, depois de validar a conta real (estado, sessão, senha temporária), age assim:

| Quem chama | A requisição passa a valer como | Condição |
| --- | --- | --- |
| Secretário | a **academia** dele | a rota está liberada para o secretário e ele tem a permissão exigida (seção 26) |
| Encarregado | o **educando** indicado no cabeçalho `X-Educando` (código do estudante) | educando com vínculo ativo; fase de ação ou de leitura (seção 28) |
| Professor | ele mesmo | só rotas `/professor/*` (seção 27) |

As rotas **de conta** agem sempre sobre a conta real, nunca sobre a efetiva: `POST /logout`, `PUT /alterar-senha`, `GET /meu-perfil`, `PUT /me/email`, `PUT /me/telefone`, `GET /dois-fatores`, `POST /dois-fatores/{ativacao,desativacao}/{solicitar,confirmar}` e `POST /email/verificar-email/solicitar`. Em todas as demais, **rota não classificada é negada** para secretário, professor e encarregado.

**Auditoria.** Todo evento gravado em nome de outra conta leva no `metadata` do ledger `ator_id` e `ator_tipo` (quem agiu de fato), além de `user_id`/`user_type` (a conta em nome de quem se agiu). A resposta HTTP não muda.

**Erros da porta de identidade** (`403`; o campo `code` vai na raiz do envelope de erro, como `SENHA_TEMPORARIA`):

| `code` | Quando |
| --- | --- |
| `SECRETARIO_SEM_PERMISSAO` | secretário sem a permissão da rota (o envelope traz também `permissao_necessaria`) |
| `ACAO_RESERVADA_A_ACADEMIA` | gerir secretários, dados/NIF/nível da academia, credenciais do provedor de pagamento |
| `ACAO_NAO_PERMITIDA_AO_SECRETARIO` | lançar/corrigir notas e faltas (professores) e pagar cobranças (estudante/encarregado) |
| `ROTA_FORA_DO_PERFIL` | rota que o perfil nunca alcança |
| `ACADEMIA_INATIVA` | a academia do secretário ou do professor não está ativa |
| `EDUCANDO_OBRIGATORIO` | encarregado sem o cabeçalho `X-Educando` numa rota do estudante |
| `EDUCANDO_NAO_VINCULADO` | o estudante não é (mais) educando deste encarregado |
| `ENCARREGADO_SOMENTE_LEITURA` | o educando concluiu o nível escolar: só leitura de notas e faltas |

**Matriz de permissões** (✔ pode · ✘ não pode):

| Ação | Admin | Academia | Secretário | Professor | Encarregado | Estudante |
| --- | :-: | :-: | :-: | :-: | :-: | :-: |
| Cadastrar e matricular estudante | ✘ | ✔ | ✔ (`estudantes.cadastrar`) | ✘ | ✘ | ✘ |
| Reenviar credenciais de estudante | ✔ (`adm`/`fpp`, só sem academia) | ✔ (os seus) | ✔ (`estudantes.credenciais`) | ✘ | ✘ | ✘ |
| Reenviar credenciais de **secretário** | ✘ | ✔ (os seus) | ✘ (nunca outro secretário) | ✘ | ✘ | ✘ |
| Reenviar credenciais de **professor** | ✘ | ✔ (os seus) | ✔ (`professores.gerir`) | ✘ | ✘ | ✘ |
| Reenviar credenciais de **encarregado** | ✔ (`adm`/`fpp`, só sem educando em academia) | ✔ (se todos os educandos são seus) | ✔ (`estudantes.credenciais`) | ✘ | ✘ | ✘ |
| Gerir turmas, cursos, matérias, sumários | ✘ | ✔ | ✔ (permissão de cada módulo) | ✘ | ✘ | ✘ |
| **Lançar e corrigir notas e faltas** | ✘ | ✔ (até a Parte 11) | ✘ | ✔ (só as suas turmas e matérias; Parte 11) | ✘ | ✘ |
| Consultar notas e faltas | ✘ | ✔ | ✔ (`notas.ver`, `faltas.ver`) | ✔ (só as suas turmas) | ✔ (educandos) | ✔ (as próprias) |
| Pagar cobranças do estudante | ✘ | ✘ | ✘ | ✘ | ✔ (educando em fase de ação) | ✔ |
| Gerir secretários | ✘ | ✔ | ✘ | ✘ | ✘ | ✘ |
| Criar professores e atribuir vínculos | ✘ | ✔ | ✔ (`professores.gerir`) | ✘ | ✘ | ✘ |
| Alterar dados da academia, NIF, credenciais de pagamento | ✘ | ✔ | ✘ | ✘ | ✘ | ✘ |

---


### POST /login

Login unificado para todos os tipos de usuário. O tipo é inferido automaticamente.

**Proteção**: pública. Não há limitação de taxa (os limitadores globais estavam desativados e foram removidos; ver decisão D1 do documento de segurança).

**Request:**

```json
{
  "usuario": "string",  // email (admin); código ou email (academia, estudante, secretário, professor, encarregado)
  "senha": "string"
}
```

**Response 200:**

```json
{
  "token": "string",    // JWT
  "nome": "string",
  "type": "academia",   // 'admin' | 'academia' | 'estudante' | 'secretario' | 'professor' | 'encarregado'
  "deve_alterar_senha": false, // true enquanto a conta usa a senha temporária: ir direto para a troca obrigatória
  "codigo": "LDA20261", // academia, estudante, secretário, professor e encarregado
  "email": "x@y.com",  // apenas para admin
  "role": "fpp"         // apenas para admin
}
```

**Response 200 — conta com verificação em duas etapas ativa** (nenhum token é emitido nesta etapa; o código de 6 dígitos foi enviado ao e-mail do usuário):

```json
{
  "requer_dois_fatores": true,
  "desafio_id": "uuid",
  "metodo": "email",
  "email_mascarado": "a***a@exemplo.com",
  "expira_em_segundos": 600,
  "reenvio_em_segundos": 60,
  "message": "Enviámos um código de 6 dígitos para a***a@exemplo.com."
}
```

Para concluir o login, envie `desafio_id` e o código para [`POST /login/dois-fatores/verificar`](#post-logindois-fatoresverificar). Se o usuário repetir o login enquanto o código anterior ainda estiver vivo e enviado há menos de 60 s, a API reaproveita o mesmo desafio (sem novo e-mail) e acrescenta `"reutilizado": true`. A regra vale para todos os tipos de usuário, inclusive o estudante inativo que receberia o token restrito ao financeiro: nenhum token (restrito ou não) é emitido antes do código.

**Erros:**

- `400` — campos obrigatórios ausentes
- `401` — `"credenciais inválidas"`: resposta **única** para usuário inexistente e para senha errada (não permite enumerar contas)
- `401` — conta inativa (só depois de a senha estar correta)
- `401` — email não verificado (quando login é feito por email e não por código) — **só depois de a senha estar correta**; com senha errada a resposta é a genérica acima
- `403` — verificação em duas etapas ativa, mas a conta não tem e-mail verificado para receber o código (login recusado; contate o suporte)
- `429` — muitos códigos solicitados (ver regras abaixo); inclui `retry_after_segundos`
- `503` — não foi possível enviar o código por e-mail (nenhum token é emitido)

---

### POST /logout

Encerra a sessão do usuário autenticado no cliente.

> Observação: como a autenticação usa JWT stateless, este endpoint confirma o logout, mas a invalidação do token depende do cliente remover o token localmente.

**Proteção**: autenticado (qualquer tipo)

**Request:** sem payload

**Response 200:**

```json
{
  "message": "logout realizado com sucesso"
}
```

**Erros:**

- `401` — token ausente, inválido ou expirado

---

### POST /bootstrap

Cria o primeiro admin FPP do sistema. Bloqueado após o primeiro uso (retorna 403).

**Proteção**: header `X-Bootstrap-Token` (ou `BOOTSTRAP_TOKEN`) igual à variável de ambiente `BOOTSTRAP_TOKEN` (comparação em tempo constante; `BOOTSTRAP_TOKEN_DEV` só fora de produção) | Advisory lock PostgreSQL (impede race condition)

**Request:**

```json
{
  "nome": "string",
  "email": "string",
  "telefone": "923456789",
  "senha": "string"
}
```

**Response 201:**

```json
{
  "success": true,
  "message": "Admin FPP criado com sucesso!",
  "data": {
    "id": "uuid",
    "nome": "string",
    "email": "string",
    "telefone": "923456789",
    "role": "fpp"
  },
  "next_steps": ["string"]
}
```

**Erros:**

- `400` — campos obrigatórios ausentes
- `401` — token de bootstrap ausente ou inválido
- `403` — sistema já possui administradores, ou `BOOTSTRAP_TOKEN` não configurado no servidor (rota desativada)
- `422` — senha fora da regra comum (8 a 128 caracteres)
- `409` — email já cadastrado

---

---

### Verificação em duas etapas (2FA por e-mail)

Camada opcional de segurança para **admin, academia e estudante**. Funciona apenas por e-mail, com **código numérico de 6 dígitos**. As rotas de gestão exigem sessão; as duas de login são públicas (o `desafio_id` devolvido por `POST /login` prova que a senha estava correta).

**Como o código é controlado (desafios)**

- Cada envio cria um **desafio** com `desafio_id` próprio. O código nunca é usado como identificador e **não é guardado em texto puro** (guarda-se um HMAC-SHA256, com chave derivada de `JWT_SECRET`, amarrado ao `desafio_id`, ao usuário e à finalidade).
- O código vale pelo **estado do desafio**, não pelo valor: dois códigos iguais sorteados em momentos diferentes são desafios distintos e um não interfere no outro.
- **Uso único**: um desafio concluído não aceita mais nenhum código.
- **Validade**: 10 minutos (`expira_em_segundos`).
- **Substituição**: pedir um código novo invalida o anterior da mesma finalidade (`ativacao`, `desativacao` ou `login`).
- **Tentativas**: no máximo 5 códigos errados por desafio; depois o desafio é bloqueado e é preciso pedir outro código. Código com formato inválido (não tem 6 dígitos) não consome tentativa.
- **Envios**: intervalo mínimo de 60 s entre envios enquanto o desafio anterior ainda está vivo; no máximo 5 envios **não concluídos** por hora por usuário e finalidade (um código usado com sucesso não conta). Acima disso: `429` com `retry_after_segundos` e cabeçalho `Retry-After`.
- **Reenvio no login**: só dentro de 30 minutos a contar da senha correta; depois disso o usuário digita a senha de novo.
- O desafio é amarrado ao usuário: um desafio de outro usuário responde como inválido.

**Regras de negócio**

- **Ativação**: o e-mail precisa estar **verificado**. O usuário solicita o código, recebe no e-mail e, ao confirmar o código correto, o 2FA fica ativo.
- **Desativação**: o 2FA precisa estar ativo. Exige a **senha atual** e o código enviado ao e-mail (a senha é conferida antes de consumir o código; 5 senhas erradas em 15 minutos bloqueiam novas tentativas, `429`, por usuário e em memória do processo).
- **Login**: com credenciais corretas e 2FA ativo, nenhum token é emitido até o código ser confirmado; o status da conta é reavaliado na segunda etapa.
- **E-mail**: com o 2FA ativo, a troca de e-mail é bloqueada (ver `PUT /me/email`).
- **Falha fechada**: erro ao ler o estado do 2FA, falha no envio do e-mail ou ausência de e-mail verificado nunca resultam em token.
- **Auditoria**: ativar/desativar atualiza `dois_fatores_ativo` em `credenciais_conta` e grava a ação em `auditoria_crud` (`DoisFatoresAtivados` / `DoisFatoresDesativados`), na mesma transação; nada vai para o ledger.
- **Envio**: via Brevo (mesmo canal do e-mail de verificação). Sem Brevo configurado o envio falha (`503`). Somente em desenvolvimento, `DOIS_FATORES_LOG_CODIGO=true` registra o código no log do servidor; a opção é ignorada com `ENV=production`.

**Formato dos erros específicos**

- Código incorreto: `{ "error": "...", "message": "código incorreto. Restam 3 tentativas", "tentativas_restantes": 3 }`
- `429`: `{ "error": "...", "message": "...", "retry_after_segundos": 42, "desafio_id": "uuid" }` (`desafio_id` e `expira_em_segundos` aparecem quando há um desafio vivo para reaproveitar).

---

#### POST /login/dois-fatores/verificar

Conclui o login: confere o código do desafio e emite o JWT, com **exatamente a mesma resposta** do `POST /login` sem 2FA.

**Proteção**: pública

**Request:**

```json
{
  "desafio_id": "uuid",
  "codigo": "123456"
}
```

**Response 200:** igual à do `POST /login` (`token`, `nome`, `type`, `codigo` ou `email`/`role`). Estudante inativo recebe o token restrito ao financeiro, como no login normal.

**Erros:** `400` (campos ausentes ou código fora do formato de 6 dígitos), `401` (desafio inválido, código incorreto, expirado, já usado, substituído por um mais recente, tentativas esgotadas, conta inativa ou deletada).

---

#### POST /login/dois-fatores/reenviar

Envia um código novo para um login pendente; o código anterior deixa de valer.

**Proteção**: pública

**Request:**

```json
{
  "desafio_id": "uuid"
}
```

**Response 200:**

```json
{
  "requer_dois_fatores": true,
  "desafio_id": "uuid-do-novo-desafio",
  "metodo": "email",
  "email_mascarado": "a***a@exemplo.com",
  "expira_em_segundos": 600,
  "reenvio_em_segundos": 60,
  "message": "Enviámos um código de 6 dígitos para a***a@exemplo.com."
}
```

**Erros:** `400`, `401` (desafio inválido, já concluído ou fora da janela de 30 min), `403` (sem e-mail verificado), `429` (intervalo mínimo ou teto por hora), `503` (falha no envio).

---

#### GET /dois-fatores

Estado do 2FA do usuário autenticado.

**Proteção**: autenticado (qualquer tipo). Tokens restritos ao financeiro não acessam esta rota.

**Response 200:**

```json
{
  "ativo": false,
  "metodo": "email",
  "email_verificado": true,
  "pode_ativar": true,
  "email_mascarado": "a***a@exemplo.com"
}
```

`email_mascarado` é `null` quando a conta não tem e-mail. `pode_ativar` é `true` quando o 2FA está inativo e o e-mail está verificado. O estado vem da projeção (consistência eventual de milissegundos após ativar/desativar; a resposta das rotas de confirmação já traz o novo valor).

---

#### POST /dois-fatores/ativacao/solicitar

Envia o código de ativação para o e-mail verificado do usuário.

**Proteção**: autenticado. **Request:** sem payload.

**Response 200:** `desafio_id`, `metodo`, `email_mascarado`, `expira_em_segundos`, `reenvio_em_segundos`, `message`.

**Erros:** `400` (e-mail ausente ou não verificado), `409` (2FA já ativo), `429`, `503`.

---

#### POST /dois-fatores/ativacao/confirmar

**Proteção**: autenticado.

**Request:**

```json
{
  "desafio_id": "uuid",
  "codigo": "123456"
}
```

**Response 200:**

```json
{
  "message": "Verificação em duas etapas ativada com sucesso.",
  "dois_fatores_ativo": true
}
```

**Erros:** `400` (código/desafio inválido, expirado, usado, substituído, tentativas esgotadas ou formato inválido; códigos incorretos informam `tentativas_restantes`), `409` (2FA já ativo).

---

#### POST /dois-fatores/desativacao/solicitar

Exige a senha atual; envia o código de desativação.

**Proteção**: autenticado.

**Request:**

```json
{
  "senha": "senha atual"
}
```

**Response 200:** igual a `POST /dois-fatores/ativacao/solicitar`.

**Erros:** `400` (senha ausente), `401` (senha incorreta; nenhum código é enviado), `409` (2FA não está ativo), `429` (muitas senhas erradas, intervalo mínimo ou teto por hora), `503`.

---

#### POST /dois-fatores/desativacao/confirmar

Exige senha atual **e** código.

**Proteção**: autenticado.

**Request:**

```json
{
  "desafio_id": "uuid",
  "codigo": "123456",
  "senha": "senha atual"
}
```

**Response 200:**

```json
{
  "message": "Verificação em duas etapas desativada com sucesso.",
  "dois_fatores_ativo": false
}
```

**Erros:** `400` (senha ausente, código/desafio inválido, expirado, usado, substituído, tentativas esgotadas ou formato inválido), `401` (senha incorreta; o código **não** é consumido), `409` (2FA não está ativo), `429`.

---

## 4. Perfil e Conta

### GET /meu-perfil

Retorna os dados do usuário autenticado. O formato da resposta varia por tipo. Em qualquer tipo a resposta traz `deve_alterar_senha` (boolean) no nível raiz; esta rota continua acessível com a senha temporária.

**Proteção**: autenticado (qualquer tipo)


**Request:** sem payload
**Response 200 — Estudante:**

```json
{
  "tipo": "estudante",
  "estudante": {
    "id": "uuid",
    "nome": "string",
    "codigo_estudante": "ABC1234",
    "email": "string",
    "telefone": "string",
    "email_verificado": false,
    "bilhete_identidade": "string",
    "passaporte": "string",
    "genero": "masculino",
    "data_nascimento": "2000-03-15",
    "codigo_academia": "LDA20261",
    "academia_info": {
      "codigo": "LDA20261",
      "nome": "string",
      "nivel": "escola",
      "type": "public"
    },
    "status": "ativo",
    "status_escolar_fundamental": "em_andamento",
    "status_escolar_medio": "inativo",
    "status_superior": "inativo",
    "ano_escolar_fundamental": "3_ano_fundamental",
    "ano_escolar_medio": null,
    "ano_superior": null,
    "curso_medio": null,
    "curso_superior": null,
    "documentos": {
      "bi_estudante": {
        "path": "LDA20261/estudantes/ABC1234/documentos/bi_estudante_ABC1234.pdf",
        "file_url": "LDA20261/estudantes/ABC1234/documentos/bi_estudante_ABC1234.pdf",
        "download_url": "/documentos/estudantes/ABC1234/bi_estudante/download"
      }
    }
  }
}
```

**Response 200 — Academia:**

```json
{
  "tipo": "academia",
  "academia": {
    "id": "uuid",
    "nivel": "escola",
    "type": "public",
    "nome": "string",
    "codigo_academia": "LDA20261",
    "provincia": "LDA",
    "endereco": "string",
    "telefone": "string",
    "telefone_verificado": false,
    "email": "string",
    "nivel_escolar": "fundamental",
    "anos_academicos": ["1_ano_fundamental", "9_ano_fundamental"],
    "status": "ativo",
    "cursos": [],
    "email_verificado": true,
    "created_at": "2025-01-01T00:00:00Z",
    "total_estudantes": 120
  }
}
```

**Response 200 — Admin:**

```json
{
  "tipo": "admin",
  "admin": {
    "id": "uuid",
    "nome": "string",
    "email": "string",
    "role": "fpp",
    "status": "ativo",
    "email_verificado": true,
    "created_at": "2025-01-01T00:00:00Z"
  }
}
```


**Secretário: nomes das permissões** (14.0.0). Além de `permissoes` (chaves, de que o menu depende), vem `permissoes_detalhes`: uma entrada por permissão que ele tem, na ordem do catálogo, já com os termos do nível da academia (Disciplina ou Cadeira). Chaves fora do catálogo não entram. O front mostra `nome` e nunca a chave.

```json
"permissoes_detalhes": [
  { "chave": "turmas.ver", "nome": "…", "descricao": "…", "grupo": "…" }
]
```

---

### PUT /alterar-senha

Altera a senha do usuário autenticado. É também a troca obrigatória da senha temporária: continua acessível enquanto `deve_alterar_senha` for `true` e, depois de aceite, a flag é desligada.

**Proteção**: autenticado (qualquer tipo). Não exige estado `ativo` do estudante (um estudante recém-criado, pendente de documentos, precisa de trocar a senha temporária).

**Request:**

```json
{
  "senha_atual": "string",
  "nova_senha": "string"   // 8 a 128 caracteres; diferente de senha_atual
}
```

**Response 200:**

```json
{
  "message": "Senha alterada com sucesso!"
}
```

Quando a conta ainda usava a **senha temporária** (`deve_alterar_senha = true`), a troca encerra todas as sessões emitidas antes (motivo `troca_senha_temporaria`) e a resposta traz um token novo, a usar daí em diante:

```json
{
  "message": "Senha alterada com sucesso!",
  "token": "jwt"
}
```

**Erros:**

- `400` — campos obrigatórios ausentes
- `422` — nova senha inválida (menos de 8 caracteres) ou igual à senha atual
- `401` — senha atual incorreta (sem o código `SESSAO_INVALIDA`: não encerra a sessão local)

---

---

---

### POST /estudantes/:codigo/credenciais/reenviar

Redefine e reenvia as credenciais de um estudante: gera uma **nova senha temporária**, grava o evento de senha com motivo `credenciais_reenviadas` (liga `deve_alterar_senha` e invalida as sessões anteriores) e envia o SMS (texto "novas credenciais"). A senha em claro nunca volta na resposta.

**Proteção**: autenticado + uma destas três:

- a **academia dona** do estudante;
- o **secretário** dessa academia com a permissão `estudantes.credenciais` (age como a academia; a auditoria grava o secretário);
- um **admin `adm` ou `fpp`**, **somente** para estudante **sem nenhuma academia** (sem `codigo_academia` e sem vínculo ativo). Estudante que pertence a uma academia só é resetado por ela (ou pelo seu secretário): o admin recebe `403`.

Outra academia, um admin `gerente`, o próprio estudante ou o encarregado recebem `403`.

**Request:** sem payload

**Response 200:**

```json
{
  "message": "credenciais redefinidas",
  "credenciais": { "canal": "sms", "enviada": true }
}
```

**Regras:**

- Intervalo mínimo de **10 minutos por conta**, medido por `sessoes_validas_desde` (sem tabela nova). Antes disso: `429` com `retry_after_segundos`.
- O telefone de destino vem da **regra única de contato** (seção 28.7): nível escolar → telefone do **encarregado**; superior → o do próprio estudante. **Nunca** cai no telefone do estudante quando ele é do nível escolar: sem encarregado ativo ou com telefone inválido, a resposta é `400`/`422` e **nenhum SMS sai** nem a senha é alterada.
- A ação é auditada com o executor real. Fora de `ENV=production` o SMS não é enviado (`credenciais.motivo = "ambiente_nao_producao"`), mas a senha é redefinida.

**Erros:** `403`, `404` (estudante inexistente), `422`, `429`.

---

### POST /secretarios/:id/credenciais/reenviar · POST /professores/:id/credenciais/reenviar · POST /encarregados/:id/credenciais/reenviar

Tarefa 152. Gera uma **nova senha**, grava a troca com motivo `credenciais_reenviadas` (liga `deve_alterar_senha` e invalida as sessões anteriores) e envia as credenciais: por **SMS**, a senha temporária; por **e-mail**, um link de ativação novo, que invalida o anterior (§3.3). A senha em claro nunca volta na resposta. `:id` é o `id` da conta (UUID).

**Proteção**: autenticado + `RequireAcademiaOuAdmin`.

| Conta | Quem pode | Permissão do secretário |
| --- | --- | --- |
| secretário | a **academia** dona; nunca outro secretário (`403`) | reservada à academia |
| professor | a **academia** dona | `professores.gerir` |
| encarregado | a **academia**, se **todos** os educandos dele (não deletados) são dela; `adm`/`fpp`, só se ele **não tem educando em nenhuma academia** | `estudantes.credenciais` |

Conta de outra academia, ou inexistente: `404` (mesma resposta, não revela). Admin em secretário ou professor: `403` (eles sempre têm academia). A academia de cada educando do encarregado é lida do **ledger** (síncrono), não de `projection_estudantes`: um educando acabado de cadastrar já conta. Encarregado com educando em **outra academia** (ou sem academia) é inalcançável para a academia: `403` com `code: "reenvio_indisponivel"` e mensagem **genérica**, que não revela a outra academia; o encarregado usa a recuperação de senha. Conta desativada: `409` `code: "conta_inativa"`.

**Request:** sem payload. **Response 200:**

```json
{ "message": "credenciais redefinidas", "credenciais": { "canal": "sms", "enviada": true } }
```

`credenciais.canal` é `"sms"` ou `"email"`; `enviada = false` traz `motivo` (`ambiente_nao_producao`, `provedor_nao_configurado`, `canal_email_indisponivel` ou `falha_envio`). **A falha do envio nunca apaga nem desativa a conta**: a senha já foi trocada, a conta segue com `deve_alterar_senha = true` (o mesmo indicador de "credenciais pendentes" do estudante) e o reenvio continua disponível.

**Canal** (sempre para o contato **da própria conta**; nunca para outro telefone ou e-mail):

- **secretário** (usuário administrativo): **e-mail**, para reduzir custo, sempre que a conta tem e-mail (mesmo não verificado); sem e-mail, SMS ao telefone dele. Na demonstração sem e-mail: `400`/`422` (não há SMS).
- **professor**: SMS ao telefone dele; durante a **demonstração**, e-mail (sem e-mail: `400`/`422`).
- **encarregado**: SMS ao telefone dele. Na **demonstração** a rota é barrada pelo módulo: `403` `recurso_indisponivel` (`recurso: "envio_credenciais_estudantes"`).
- Telefone inválido, ou e-mail ausente onde ele é o canal: `400`/`422` **antes** de trocar a senha.

**Regras:** intervalo mínimo de **10 minutos por conta** (`429` com `retry_after_segundos`), contado só enquanto a senha temporária anterior não foi trocada. Auditoria com o executor real (o secretário aparece como executor, na entidade `CredenciaisConta`). Módulos: secretário e professor não dependem de módulo; encarregado pertence à Gestão Acadêmica com o recurso `envio_credenciais_estudantes`.

**Erros:** `400`/`422`, `403`, `404`, `409`, `429`.

---

### POST /dominis/academias/:codigo/credenciais/reenviar

Igual ao anterior para uma academia: **link de ativação por e-mail** se a instituição tem e-mail; senão, nova senha temporária por SMS ao `telefone` dela (em nome do admin).

**Proteção**: autenticado + admin `fpp`. **Response 200:** igual ao anterior. **Erros:** `403` (admin sem role `fpp`), `404`, `422` (academia sem telefone móvel válido — atualize-o antes), `429` (intervalo de 10 minutos).

---

### POST /dominis/administradores/:id/credenciais/reenviar

Igual para um administrador: **link de ativação** por **e-mail** (Brevo); a senha atual e as sessões deixam de valer.

**Proteção**: autenticado + admin `fpp`. Um admin não pode reenviar para si próprio (`422`: use a alteração de senha). **Response 200:** `{ "message": "credenciais redefinidas", "credenciais": { "canal": "email", "enviada": true } }`. **Erros:** `403`, `404`, `422`, `429`, `503` (Brevo não configurado — nada é redefinido).

---

## 5. Email

O **Brevo é o único canal de e-mail** (EmailJS e SMTP foram eliminados). Sem Brevo configurado (`BREVO_API_KEY` e `EMAIL_FROM`, gravadas no banco pela seção 16.7 ou lidas do ambiente) os envios falham de forma explícita (`503`) — nada é "fingido" e nenhum token, link ou senha é escrito em log. Não há limitação de taxa nestes endpoints.


### PUT /me/email

Atualiza o email do usuário autenticado (estudante, academia ou admin), identificado exclusivamente pelo token. Não envie identificadores ou tipo de usuário no body.

**Proteção**: autenticado.

**Request:**

```json
{
  "email": "novo.email@exemplo.com"
}
```

**Regras:** email válido e único no sistema. Se o valor mudar de fato, `email_verificado` volta para `false`; reenviar o mesmo email não altera a flag. **Com a verificação em duas etapas ativa, a troca de e-mail é recusada (`400`)**: o e-mail é o canal do código, então o titular deve desativar o 2FA antes (ver [Verificação em duas etapas](#verificação-em-duas-etapas-2fa-por-e-mail)). A mesma regra vale para qualquer edição de e-mail da conta feita por outro caminho (ex.: admin editando outro admin).

**Response 200** (contacto atual ausente, não verificado ou igual):

```json
{
  "message": "email atualizado com sucesso"
}
```

**Response 202** (o e-mail atual está verificado): nada mudou ainda. Um código de 6 dígitos foi enviado ao e-mail **atual**; conclua em `POST /me/contato/confirmar`.

```json
{
  "confirmacao_necessaria": true,
  "desafio_id": "uuid",
  "campo": "email",
  "canal": "email",
  "destino_mascarado": "j***@exemplo.com",
  "expira_em_segundos": 600,
  "reenvio_em_segundos": 60,
  "message": "Para concluir a troca, informe o código enviado para j***@exemplo.com."
}
```

`429` (intervalo entre envios ou teto por hora) e `503` (envio falhou) seguem o formato dos códigos do 2FA. Em toda troca efetiva o contacto **antigo** é avisado.

### PUT /me/telefone

Atualiza o telefone do usuário autenticado (estudante, academia ou admin), identificado exclusivamente pelo token.

**Proteção**: autenticado.

**Request:**

```json
{
  "telefone": "923456789"
}
```

**Regras:** telefone deve ser uma string com exatamente 9 dígitos do número nacional, sem DDI, sem `+`, sem espaços, sem hífens, sem parênteses e sem letras. Valores como `+244923456789`, `244923456789`, `923 456 789`, `923-456-789`, `(923)456789`, `923abc789` e número JSON sem aspas são rejeitados. Se o valor mudar de fato, `telefone_verificado` volta para `false`; reenviar o mesmo telefone não altera a flag. Quando o telefone atual está **verificado**, a resposta é `202` (mesmo formato de `PUT /me/email`, com `campo: "telefone"`, `canal: "sms"`): o código vai por SMS para o número **atual** e a troca só vale em `POST /me/contato/confirmar`.

**Response 200:**

```json
{
  "message": "telefone atualizado com sucesso"
}
```

### POST /email/verificar-email/:token

Verifica o email usando o token recebido no email. Funciona para admin, academia, estudante, secretário, professor e encarregado.

**Proteção**: pública

**Path Params:**

- `token` — token de verificação (hex de 64 caracteres)


**Request:** sem payload
**Response 200:**

```json
{
  "message": "Email verificado com sucesso!",
  "email": "usuario@exemplo.com"
}
```

**Erros:**

- `400` — token inválido, expirado ou já utilizado

---

### POST /email/verificar-email/solicitar

Envia email de verificação para o usuário autenticado (backend envia o email diretamente).

**Proteção**: autenticado (qualquer tipo) — exige `Authorization: Bearer <jwt>`; sem token a resposta é `401`. Vale para a **conta real** de quem está autenticado: o secretário, o professor e o encarregado verificam o **próprio** e-mail, nunca o da academia ou o do educando (o encarregado não precisa de `X-Educando`).


**Request:** sem payload
**Response 200:**

```json
{
  "success": true,
  "message": "Email de verificação enviado com sucesso!",
  "email": "usuario@exemplo.com"
}
```

**Erros:** `503` — canal de e-mail (Brevo) não configurado; nenhum token é gravado.

---

### POST /email/recuperar-senha/solicitar

Pede a recuperação de senha **por link**. O backend envia ao e-mail cadastrado e verificado um link de uso único, válido por 1 hora, para `{FRONTEND_URL}/recuperar-senha/<token>`. Este pedido **não altera a senha**, não gera senha e não confirma se a conta existe.

**Proteção**: pública

**Request:**

```json
{
  "identificador": "string",   // código ou e-mail
  "tipo": "estudante"          // opcional: 'estudante' | 'academia' | 'admin'. Omitido → tenta estudante, academia, admin
}
```

**Response 200** — sempre a mesma, exista a conta ou não, tenha ou não e-mail verificado:

```json
{
  "success": true,
  "message": "Se existir uma conta elegível, enviámos as instruções para o e-mail cadastrado."
}
```

O e-mail só é enviado a contas com e-mail cadastrado e verificado, em segundo plano (o tempo de resposta não revela nada). A senha só muda quando o titular abre o link e escolhe a nova senha (`POST /email/recuperar-senha/:token`).

**Erros:**

- `422` — `identificador` ausente ou `tipo` inválido
- `503` — canal de e-mail (Brevo) não configurado (independe da conta)

---

### POST /email/recuperar-senha/:token

Define nova senha usando o token de recuperação.

**Proteção**: pública

**Path Params:**

- `token` — token de recuperação

**Request:**

```json
{
  "nova_senha": "string"  // 8 a 128 caracteres
}
```

**Response 200:**

```json
{
  "message": "Senha redefinida com sucesso!",
  "email": "usuario@exemplo.com"
}
```

O evento de troca grava o motivo `reset_senha`: desliga `deve_alterar_senha` e invalida as sessões anteriores (`sessoes_validas_desde`). O token é de uso único.

**Erros:**

- `400` — token inválido/expirado ou senha muito curta
- `403` — email não verificado

---

---

## 6. Academias

> **Desde a 2B-4 (Tarefa 145):** a academia (ciclo de vida, dados, NIF, cursos e documentos obrigatórios) é gravada direto em `projection_academias`, com a auditoria na mesma transação (`auditoria_crud`); não há mais evento de academia no ledger e a exclusão continua sempre lógica (`status = deletado`). O ano letivo é tratado na seção 7. Rotas, campos, permissões e respostas não mudaram; `total_estudantes` continua somando 1 a cada estudante criado com vínculo, agora na transação que grava o evento do estudante.

### Processos de Negócio — Cadastro de Academia

### 6.1 Cadastro de Academia

**Quem faz**: Admin (FPP)

1. Admin envia dados da academia (nivel, type, nome, província, endereço, nível escolar, etc.)
2. Sistema gera o código único consultando o ledger (ex: `LDA20261`)
3. Sistema gera uma **senha temporária** aleatória de 8 caracteres e envia-a por SMS ao `telefone` da academia (obrigatório); a academia é obrigada a trocá-la no primeiro acesso
4. Academia é criada com **status `inativo`**
5. Um admin com role `adm` ou `fpp` deve ativar manualmente

**Regras de validação:**

- `nivel` deve ser `escola` ou `superior`
- `type` é obrigatório (campo textual) e deve ser `public` ou `private`
- Para `nivel=escola` com nível escolar `fundamental` ou `misto`: `anos_academicos` é obrigatório (formato `[1-9]_ano_fundamental`)
- Para `nivel=escola` com nível escolar `medio`: `anos_academicos` não deve ser informado
- Província deve ser um código válido de Angola (21 províncias):
	- `{ nome: 'BENGO', codigo: 'BGO' },
	  { nome: 'BENGUELA', codigo: 'BGU' },
	  { nome: 'BIE', codigo: 'BIE' },
	  { nome: 'CABINDA', codigo: 'CAB' },
	  { nome: 'CUANDO', codigo: 'CND' },
	  { nome: 'CUANZA NORTE', codigo: 'CNO' },
	  { nome: 'CUANZA SUL', codigo: 'CUS' },
	  { nome: 'CUBANGO', codigo: 'CBG' },
	  { nome: 'CUNENE', codigo: 'CNN' },
	  { nome: 'HUAMBO', codigo: 'HUA' },
	  { nome: 'HUILA', codigo: 'HUI' },
	  { nome: 'ICOLO E BENGO',  codigo: 'IBG' },
	  { nome: 'LUANDA', codigo: 'LUA' },
	  { nome: 'LUNDA NORTE', codigo: 'LNO' },
	  { nome: 'LUNDA SUL', codigo: 'LSU' },
	  { nome: 'MALANJE', codigo: 'MAL' },
	  { nome: 'MOXICO', codigo: 'MOX' },
	  { nome: 'MOXICO LESTE', codigo: 'MXL' },
	  { nome: 'NAMIBE', codigo: 'NAM' },
	  { nome: 'UIGE', codigo: 'UIG' },
	  { nome: 'ZAIRE', codigo: 'ZAI' },
	];`
### Regras de Negócio — Academia

### 6.2 Regras de Academia

| Regra                                                         | Detalhe                                                |
| ------------------------------------------------------------- | ------------------------------------------------------ |
| Academias nascem inativas                                     | Apenas um admin pode ativar                            |
| Escola com nível fundamental/misto deve ter `anos_academicos` | Sem anos, o cadastro é rejeitado                       |
| Escola com nível médio não deve ter `anos_academicos`         | Anos são do curso, não da academia                     |
| Apenas academias ativas podem operar                          | Middleware valida status em cada request               |
| Admin FPP define diretamente, por tipo, o ano letivo oficial global via `POST /admin/definir-ano-letivo-geral`; depois é atualizado automaticamente quando todas as academias ativas do mesmo tipo estiverem alinhadas | É a referência obrigatória para todo o sistema          |
| Academia só pode definir diretamente uma vez e sempre igual ao oficial global; avanços acontecem pela finalização do ano letivo | Divergência é bloqueada com erro de negócio             |
| Sem ano letivo na academia, notas/faltas/avaliações são bloqueadas | Pré-condição para registos acadêmicos               |
| Histórico `anos_letivos_lista` não duplica `ano_letivo`       | Atualizações repetidas do mesmo ano são ignoradas       |
| Histórico global `anos_letivos_lista` (admin) não duplica `ano_letivo` | Lista global de anos letivos mantém unicidade por ano |
| Senha temporária aleatória enviada por SMS                    | Troca obrigatória no primeiro acesso (`deve_alterar_senha`) |
| Desativação exige motivo                                      | Registado no ledger e na projeção para auditoria       |


### POST /dominis/academia/cadastro

Registra uma nova academia via `multipart/form-data`. Criada com status `inativo`. `nif` é obrigatório, string de exatamente 10 dígitos — **não é único**: a mesma entidade fiscal pode estar associada a mais de uma academia na plataforma (ver "Solicitações de alteração de NIF de academia" para como o NIF é alterado depois do cadastro). O cadastro **não recebe documento** (10.0.0): enviar o campo `alvara` devolve `400`.

**Proteção**: autenticado + admin com role `fpp`

**Acesso da instituição (Tarefa 149 e Parte 48):** ninguém define senha. A instituição recebe por **e-mail** um link de ativação (§3.3) e escolhe a senha, por isso `email` é **obrigatório**. `telefone` é opcional (se vier, móvel angolano de 9 dígitos iniciado por 9, aceita `+244` e espaços; é normalizado para `9XXXXXXXX`). O e-mail sai depois do commit; falha de envio nunca desfaz o cadastro. Um campo `senha` no pedido é ignorado.

**Documento:** o cadastro não recebe documento nenhum (10.0.0). Enviar o campo `alvara` devolve `400`. O NIF é apenas o campo `nif`.

**Request — Escola:**

```json
{
  "nivel": "escola",
  "type": "public",
  "nome": "Escola Primária Ngola Kiluanje",
  "nif": "0012345678",
  "provincia": "luanda",
  "endereco": "Rua Direita, 123",
  "telefone": "+244923000000",
  "email": "escola@exemplo.ao",
  "website": "https://escola.ao",
  "nivel_escolar": "fundamental",
  "anos_academicos": ["1_ano_fundamental", "2_ano_fundamental", "9_ano_fundamental"],
  "cursos": []
}
```

**Request — Universidade:**

```json
{
  "nivel": "superior",
  "type": "private",
  "nome": "Universidade Agostinho Neto",
  "nif": "0098765432",
  "provincia": "luanda",
  "endereco": "Av. 4 de Fevereiro",
  "email": "uan@uan.ao"
}
```

**Response 201:**

```json
{
  "message": "academia registada com sucesso",
  "codigo_academia": "LDA20261",
  "data": {
    "id": "uuid",
    "nome": "string",
    "nif": "0012345678",
    "provincia": "LDA",
    "codigo_academia": "LDA20261"
  },
  "credenciais": { "canal": "email", "enviada": true }
}
```

`credenciais.enviada = false` traz `motivo`: `ambiente_nao_producao`, `provedor_nao_configurado` ou `falha_envio`; nesses casos use [`POST /dominis/academias/:codigo/credenciais/reenviar`](#post-dominisacademiascodigocredenciaisreenviar).

**Erros:**

- `400` — `email` ausente ou inválido; `telefone` preenchido e inválido (precisa ser móvel de 9 dígitos iniciado por 9)
- `400` — `nivel` inválido, `type` inválido (`public`/`private`) ou ausente, `nif` ausente/inválido, campos obrigatórios ausentes ou anos_academicos inválidos

---

### POST /academia/cadastro

**Solicitação de cadastro independente de academia (Tarefas 149 e 150).** O cadastro independente **não cria a conta na hora**: grava uma **solicitação** que um administrador `fpp` aprova ou reprova. **Quem pede define a sua senha** (`senha`, obrigatória, com as mesmas regras de senha das outras contas: 8 a 128 caracteres, letra e número; `400` se faltar ou for fraca). A solicitação guarda só o **hash** (bcrypt); a senha nunca é guardada em texto, nunca sai na API e o hash é apagado na aprovação e na reprovação. A rota é **pública no servidor**; o frontend não a expõe (não há link na plataforma: o endereço da página é enviado diretamente aos clientes). `multipart/form-data` (senha no campo `senha`) ou JSON, com as mesmas regras de dados de `POST /dominis/academia/cadastro` (`nif` de 10 dígitos, não único; `alvara` PDF opcional de até 10 MB). `email` é **obrigatório** (é para ele que a decisão é avisada); `telefone`, opcional.

**Proteção**: nenhuma autenticação (rota pública) | limite de taxa por IP (rajada de 10, reposição de 1 a cada 3 minutos).

**Response 201:**

```json
{
  "message": "solicitação de cadastro recebida; você será avisado por e-mail quando for analisada",
  "data": { "id": "uuid", "status": "pendente" }
}
```

Os administradores com permissão de ativação são avisados por e-mail.

**Erros:**

- `400` — dados inválidos (mesmas regras do cadastro por admin), `email` ausente/inválido ou `senha` ausente/fraca
- `409` — já existe uma solicitação **pendente** para este e-mail (`lower(email)`); depois de aprovada ou reprovada, o e-mail pode pedir de novo
- `429` — limite de taxa por IP

### Solicitações de cadastro de academia (administrador `fpp`)

| Rota | O que faz |
| --- | --- |
| `GET /dominis/solicitacoes-cadastro-academia[?status=pendente\|aprovada\|reprovada]` | Lista (as mais recentes primeiro, até 500). Cada item traz os dados do pedido, `status`, `analisada_por`, `analisada_em`, `motivo_reprovacao`, `codigo_academia` e `academia_id` (depois de aprovada) |
| `PUT /dominis/solicitacoes-cadastro-academia/:id/aprovar` | Cria a academia **já ativa**, com a **senha que quem pediu escolheu** (sem troca obrigatória e sem e-mail de credenciais: `credenciais: null`, `senha_definida_pela_academia: true`) e avisa a instituição por e-mail (sem senha no e-mail). Solicitação antiga, sem senha (criada na Tarefa 149): senha temporária gerada pelo sistema e enviada por e-mail (`credenciais`, `senha_definida_pela_academia: false`). Move o PDF do NIF (se houver) para a academia **depois** da decisão gravada. `200` com `codigo_academia`, `documento_nif_status`. `409` se a solicitação já foi decidida **ou está sendo decidida em outro pedido** |
| `PUT /dominis/solicitacoes-cadastro-academia/:id/reprovar` | Corpo `{ "motivo": "..." }` (5 a 500 caracteres, obrigatório). Reprova e avisa a instituição com o motivo. `409` se já foi decidida |

Duas decisões ao mesmo tempo nunca passam: a solicitação é lida com trava e a segunda recebe `409`. Cada decisão fica na auditoria (`SolicitacaoCadastroAcademiaAprovada` / `Reprovada`). Tabela `solicitacoes_cadastro_academia` (migration 158); nunca guarda senha.

---

### PUT /dominis/academia/:codigo/ativar

Ativa uma academia inativa.

**Proteção**: autenticado + admin role `adm` ou `fpp`

**Path Params:**

- `codigo` — código da academia (ex: `LDA20261`)


**Request:** sem payload
**Response 200:**

```json
{
  "message": "academia ativada com sucesso"
}
```

**Erros:**

- `404` — academia não encontrada
- `409` — academia já está ativa

---

### PUT /dominis/academia/:codigo/desativar

Desativa uma academia ativa.

**Proteção**: autenticado + admin role `adm` ou `fpp`

**Path Params:**

- `codigo` — código da academia

**Request:**

```json
{
  "motivo": "string"  // obrigatório
}
```

**Response 200:**

```json
{
  "message": "academia desativada com sucesso"
}
```

**Erros:**

- `400` — motivo ausente
- `404` — academia não encontrada
- `409` — academia já está inativa

---

### PUT /academia/dados

Atualiza os dados cadastrais da academia autenticada.

**Proteção**: autenticado + academia ativa

**Request:** (todos os campos opcionais, enviar apenas o que deseja alterar)

```json
{
  "nome": "string",
  "provincia": "luanda",
  "endereco": "string",
  "website": "string"
}
```

**Response 200:**

```json
{
  "message": "dados atualizados com sucesso"
}
```

**Nota**: `telefone`, `email`, `anos_academicos`, `cursos`, `type`, `nivel_escolar` e `nif` não são aceitos nesta rota. Use `PUT /me/email` e `PUT /me/telefone` para contatos, `POST/DELETE /academia/anos-academicos` para anos acadêmicos e as rotas `/academia/curso` para cursos. Alterações de `type` e `nivel_escolar` exigem documento comprobativo pelo fluxo dedicado da tarefa 07 e ficam indisponíveis por este caminho. Alteração de `nif` exige aprovação de um Admin (role `adm` ou `fpp`) pelo fluxo abaixo. Se qualquer campo não permitido aparecer no payload, a requisição falha inteira com `400` e nenhum campo é alterado.

---

### Solicitações de alteração de NIF de academia

`nif` não é um dado único entre academias — a mesma entidade fiscal pode estar associada a mais de uma academia na plataforma. Ainda assim, a alteração do `nif` de uma academia já cadastrada exige aprovação: a academia solicita, e só um Admin (role `adm` ou `fpp`) pode aprovar ou reprovar. Aprovar aplica o novo `nif` imediatamente; reprovar não altera nenhum dado. Diferente das solicitações de edição de dados de estudante, este fluxo não exige documento comprobativo.

#### POST /academia/solicitacoes-nif

Cria uma solicitação de alteração de NIF para a academia autenticada. Nada é alterado em `nif` neste momento — apenas o pedido é registrado com status `pendente`.

**Proteção**: autenticado + academia ativa

**Request:**

```json
{
  "novo_nif": "0098765432"
}
```

**Response 201:**

```json
{
  "message": "solicitação de alteração de NIF criada com sucesso",
  "codigo_solicitacao": "SNF12345678",
  "nif_atual": "0012345678",
  "nif_solicitado": "0098765432",
  "status": "pendente"
}
```

**Regras de negócio:** `novo_nif` precisa ter exatamente 10 dígitos e ser diferente do `nif` atual da academia. Só pode existir uma solicitação `pendente` por academia — uma segunda tentativa retorna `409` mesmo sob concorrência (índice único parcial no banco, além da guarda de operação única).

**Erros:** `400` `novo_nif` ausente/inválido ou igual ao atual; `409` já existe solicitação pendente para esta academia.

---

#### GET /academia/solicitacoes-nif

Lista as solicitações de alteração de NIF da própria academia autenticada, em qualquer status.

**Proteção**: autenticado + academia ativa

**Query Params:** `status` — filtro opcional por `pendente`, `aprovada` ou `reprovada`; `limit` (padrão 50, teto 100); `offset` (padrão 0).

**Request:** sem payload

**Response 200:** mesmo formato de `GET /dominis/solicitacoes-nif-academia` abaixo, restrito à própria academia.

---

#### GET /dominis/solicitacoes-nif-academia

Lista solicitações de alteração de NIF de qualquer academia. Visível a qualquer admin autenticado; a decisão (aprovar/reprovar) exige role `adm` ou `fpp`.

**Proteção**: autenticado + admin

**Query Params:** `status`, `codigo_academia` — ambos opcionais; `limit` (padrão 50, teto 100); `offset` (padrão 0).

**Request:** sem payload

**Response 200:**

```json
{
  "solicitacoes": [
    {
      "codigo_solicitacao": "SNF12345678",
      "codigo_academia": "LDA20261",
      "nif_atual": "0012345678",
      "nif_solicitado": "0098765432",
      "status": "pendente",
      "motivo_reprovacao": null,
      "solicitado_por": "LDA20261",
      "decidido_por": null,
      "created_at": "2026-09-03T00:00:00Z",
      "updated_at": "2026-09-03T00:00:00Z",
      "version": 1
    }
  ],
  "limit": 50,
  "offset": 0,
  "total": 1
}
```

---

#### PUT /dominis/solicitacoes-nif-academia/:codigo/aprovar

Aprova uma solicitação pendente de alteração de NIF. Aplica o `nif_solicitado` na academia imediatamente.

**Proteção**: autenticado + admin com role `adm` ou `fpp`

**Path Params:** `codigo` — `codigo_solicitacao`

**Request:** sem payload

**Response 200:**

```json
{
  "message": "solicitação decidida com sucesso",
  "codigo_solicitacao": "SNF12345678",
  "status": "aprovada"
}
```

**Regras de negócio:** a solicitação precisa estar `pendente`. Grava `AcademiaNIFAlteradoPorSolicitacao` na academia (formato revalidado) e só então marca a solicitação como `aprovada`; se a alteração na academia falhar, a solicitação permanece `pendente` e nada é persistido.

**Erros:** `403` role insuficiente (`gerente` não pode decidir); `404` solicitação inexistente; `409` solicitação já decidida.

---

#### PUT /dominis/solicitacoes-nif-academia/:codigo/reprovar

Reprova uma solicitação pendente de alteração de NIF. Nenhum dado da academia é alterado.

**Proteção**: autenticado + admin com role `adm` ou `fpp`

**Path Params:** `codigo` — `codigo_solicitacao`

**Request:**

```json
{
  "motivo_reprovacao": "NIF não confere com o registro da AGT"
}
```

**Response 200:** igual ao endpoint de aprovação, com `status = "reprovada"`.

**Regras de negócio:** exige `motivo_reprovacao` não vazio. Grava `SolicitacaoAlteracaoNIFAcademiaReprovada`; `nif` da academia permanece inalterado.

**Erros:** `400` `motivo_reprovacao` ausente/vazio; `403` role insuficiente; `404` solicitação inexistente; `409` solicitação já decidida.
---

### Solicitações de edição de dados sensíveis de estudantes

Subsecção de operações da academia para consultar, aprovar ou reprovar solicitações documentadas feitas por estudantes vinculados. Cada rota de decisão é específica para um campo, valida o campo da URL contra a solicitação e não existe endpoint genérico com `campo` arbitrário.

#### GET /academia/solicitacoes-edicao-estudante

Lista solicitações documentadas de edição de dados sensíveis dos estudantes vinculados à academia autenticada.

Cada item retornado inclui `documento`, no mesmo formato dos documentos de matrícula, com `path`, `file_url` e `download_url` para que o cliente possa abrir/baixar o PDF pelo backend. No escopo da academia, o `download_url` aponta para `/academia/documentos/solicitacoes-edicao-estudante/{codigo_solicitacao}/documento/download`.

**Proteção**: autenticado + academia ativa

**Query Params:**

- `status` — filtro opcional por `pendente`, `aprovada` ou `reprovada`
- `campo` — filtro opcional por `nome`, `bilhete_identidade`, `passaporte` ou `data_nascimento`
- `codigo_estudante` — restringe a listagem a um estudante da própria academia
- `limit` — quantidade máxima por página (padrão 50, teto 100)
- `offset` — deslocamento da paginação (padrão 0)

**Request:** sem payload

**Response 200:**

```json
{
  "solicitacoes": [
    {
      "codigo_solicitacao": "SED12345678",
      "codigo_estudante": "EST12345678",
      "codigo_academia": "ACA12345678",
      "campo": "nome",
      "valor_atual": "Nome Atual",
      "valor_solicitado": "Nome Corrigido",
      "documento_temporario_path": "ACA12345678/estudantes/EST12345678/edicoes_dados_pendentes/nome_SED12345678.pdf",
      "documento_temporario_url": "string",
      "documento": {
        "tipo": "documento",
        "path": "ACA12345678/estudantes/EST12345678/edicoes_dados_pendentes/nome_SED12345678.pdf",
        "file_url": "string",
        "download_url": "/academia/documentos/solicitacoes-edicao-estudante/SED12345678/documento/download"
      },
      "status": "pendente",
      "motivo_reprovacao": null,
      "solicitado_por": "EST12345678",
      "decidido_por": null,
      "created_at": "2026-07-24T00:00:00Z",
      "updated_at": "2026-07-24T00:00:00Z",
      "version": 1
    }
  ],
  "limit": 50,
  "offset": 0,
  "total": 1
}
```

**Regras de negócio:** a academia só enxerga solicitações de estudantes vinculados a ela; admin não decide solicitações por estas rotas.

---

#### PUT /academia/solicitacoes-edicao-estudante/nome/:codigo/aprovar

Aprova uma solicitação pendente de alteração de `nome`.

**Proteção**: autenticado + academia ativa

**Path Params:**

- `codigo` — `codigo_solicitacao` da solicitação de edição de nome

**Request:** sem payload

**Response 200:**

```json
{
  "message": "solicitação decidida com sucesso",
  "codigo_solicitacao": "SED12345678",
  "status": "aprovada"
}
```

**Regras de negócio:** a solicitação precisa pertencer à academia autenticada, estar `pendente` e ter `campo = nome`. O valor solicitado é revalidado contra o estado atual antes da alteração. A aprovação grava `NomeEstudanteAlteradoPorSolicitacao`, marca a solicitação como `aprovada` e remove o PDF temporário.

**Erros:** `400` campo da rota incompatível ou valor inválido; `403` academia alheia; `404` solicitação inexistente; `409` solicitação já decidida.

---

#### PUT /academia/solicitacoes-edicao-estudante/nome/:codigo/reprovar

Reprova uma solicitação pendente de alteração de `nome`.

**Proteção**: autenticado + academia ativa

**Path Params:**

- `codigo` — `codigo_solicitacao` da solicitação de edição de nome

**Request:**

```json
{
  "motivo_reprovacao": "Documento não comprova a alteração solicitada"
}
```

**Response 200:** igual ao endpoint de aprovação, com `status = "reprovada"`.

**Regras de negócio:** exige `motivo_reprovacao` não vazio, preserva o nome vigente, grava `SolicitacaoEdicaoDadoEstudanteReprovada` e remove o PDF temporário.

---

#### PUT /academia/solicitacoes-edicao-estudante/bilhete-identidade/:codigo/aprovar

Aprova uma solicitação pendente de alteração de `bilhete_identidade`.

**Proteção**: autenticado + academia ativa

**Path Params:** `codigo` — `codigo_solicitacao` da solicitação de BI do estudante.

**Request:** sem payload

**Response 200:** igual ao endpoint de aprovação, com `status = "aprovada"`.

**Regras de negócio:** exige solicitação `pendente`, da própria academia e com `campo = bilhete_identidade`; revalida formato e duplicidade atual; grava `BilheteIdentidadeEstudanteAlteradoPorSolicitacao`; remove o PDF temporário.

---

#### PUT /academia/solicitacoes-edicao-estudante/bilhete-identidade/:codigo/reprovar

Reprova uma solicitação pendente de alteração de `bilhete_identidade`.

**Proteção**: autenticado + academia ativa

**Path Params:** `codigo` — `codigo_solicitacao` da solicitação de BI do estudante.

**Request:**

```json
{
  "motivo_reprovacao": "BI informado não confere com o PDF"
}
```

**Response 200:** igual ao endpoint de aprovação, com `status = "reprovada"`.

**Regras de negócio:** preserva o BI vigente, grava a reprovação terminal e remove o PDF temporário; decisões repetidas retornam `409`.

---

#### PUT /academia/solicitacoes-edicao-estudante/passaporte/:codigo/aprovar e /reprovar

Mesmo contrato das rotas de `bilhete-identidade`, para a solicitação de `passaporte`. Aprovar troca o BI pelo passaporte (ou atualiza o número) e substitui o PDF.


---

#### PUT /academia/solicitacoes-edicao-estudante/data-nascimento/:codigo/aprovar

Aprova uma solicitação pendente de alteração de `data_nascimento`.

**Proteção**: autenticado + academia ativa

**Path Params:** `codigo` — `codigo_solicitacao` da solicitação de data de nascimento.

**Request:** sem payload

**Response 200:** igual ao endpoint de aprovação, com `status = "aprovada"`.

**Regras de negócio:** exige solicitação `pendente`, da própria academia e com `campo = data_nascimento`; revalida formato, idade e coerência temporal; grava `DataNascimentoEstudanteAlteradaPorSolicitacao`; remove o PDF temporário.

---

#### PUT /academia/solicitacoes-edicao-estudante/data-nascimento/:codigo/reprovar

Reprova uma solicitação pendente de alteração de `data_nascimento`.

**Proteção**: autenticado + academia ativa

**Path Params:** `codigo` — `codigo_solicitacao` da solicitação de data de nascimento.

**Request:**

```json
{
  "motivo_reprovacao": "Certidão anexada não corresponde ao estudante"
}
```

**Response 200:** igual ao endpoint de aprovação, com `status = "reprovada"`.

**Regras de negócio:** preserva a data vigente, grava a reprovação terminal e remove o PDF temporário; decisões repetidas retornam `409`. Falhas de remoção do PDF temporário são registradas como log operacional sem desfazer a decisão já gravada.

---

### Regras automáticas de documentos de matrícula

A obrigatoriedade dos documentos e as validações cadastrais comuns são aplicadas por uma política única, usada pelo cadastro direto `POST /academia/estudante/register`. A rota normaliza os campos de estudante, encarregado, nível de ensino, telefones, bilhetes e documentos antes de qualquer gravação no ledger. A validação considera simultaneamente os campos textuais do request e os PDFs anexados:

- `1_ano_fundamental` não exige `declaracao` nem certificado acadêmico anterior.
- Todo ano escolar sequencial com ano anterior exige `declaracao` acompanhada do campo textual `declaracao_ano_academico`, e esse valor deve ser exatamente o ano acadêmico imediatamente anterior ao ano pretendido.
- `7_ano_fundamental` exige `certificado_6_ano_fundamental` ou `declaracao` com `declaracao_ano_academico=6_ano_fundamental`.
- `1_ano_medio` exige `certificado_9_ano_fundamental` ou `declaracao` com `declaracao_ano_academico=9_ano_fundamental`.
- `1_ano_superior` exige `certificado_ensino_medio` ou `declaracao` com `declaracao_ano_academico=3_ano_medio`.
- Declaração sem `declaracao_ano_academico`, do mesmo ano, de ano posterior ou de ano anterior não imediato é rejeitada quando ela é necessária para cumprir a regra acadêmica.
- Na persistência, a declaração deixa de ser documento acadêmico genérico: uploads e documentos informados no corpo JSON são normalizados para `tipo=declaracao_<ano_academico>` e chave `nivel.ano_academico.declaracao_<ano_academico>`, por exemplo `medio.3_ano_medio.declaracao_3_ano_medio`.
- Quando uma declaração opcional é enviada sem ano acadêmico e não participa da validação obrigatória, ela não é gravada como chave raiz `declaracao`; o backend isola o registro em `escopo_desconhecido.declaracao` até que o escopo possa ser corrigido.
- No ensino superior é obrigatório `bilhete_identidade` + `bi_estudante` **ou** `passaporte` + `passaporte_estudante`.
- No nível escolar, a conta do encarregado tem de ter o documento completo (seção 34).
- No nível escolar/fundamental/médio, o estudante deve ter `bilhete_identidade` + PDF `bi_estudante`, ou PDF `cedula_estudante` quando não tiver BI próprio.

**Telefone por nível de ensino:**

- No nível escolar/fundamental/médio o contato é o do **encarregado**: o pedido traz o bloco `encarregado` (ver seção 28.2); `telefone` do estudante é opcional e **nunca** recebe as credenciais.
- No ensino superior, `telefone` do estudante é obrigatório e o encarregado não existe.
- Quando `telefone` e o telefone do encarregado forem enviados, ambos devem ter formato válido de 9 dígitos locais e não podem ser iguais.

**Ordem operacional e atomicidade documental:**

- A rota valida dados cadastrais comuns, regras de telefone por nível, presença documental, tipo, extensão, assinatura PDF e tamanho máximo antes de gravar eventos no ledger.
- Os uploads obrigatórios são concluídos antes da criação de `EstudanteCriadoComVinculo`.
- Se validação ou upload falhar, nenhum estudante, matrícula, vínculo ou evento correlato é gravado no ledger.
- Se uma falha posterior ocorrer depois de upload parcial, o backend tenta remover o diretório de destino no storage e retorna o erro principal ao cliente.

---


### DELETE /dominis/academia/:codigo

Remove logicamente uma academia pelo padrão de event sourcing. A operação grava o evento `AcademiaDeletada` no ledger com contexto de auditoria (`user_id`, `user_type=admin`, IP, motivo e executor) e marca a projeção como `status=deletado`; os dados históricos permanecem auditáveis. Após a deleção, o backend também remove do armazenamento MEGA/local o diretório `{codigo_academia}/Documentação formal` com os documentos formais da academia e ignora/neutraliza chaves operacionais de cadastro da projeção, permitindo cadastrar outra academia com o mesmo NIF/e-mail e demais dados cadastrais sem bloqueio nas validações de unicidade.

A deleção só é permitida quando **nenhum estudante estiver vinculado à academia no momento** (`status` do estudante em `ativo` ou `pendente_documentos`) — estudantes já desvinculados (`status = inativo`) não contam, mesmo que ainda referenciem `codigo_academia` para fins históricos.

**Proteção**: autenticado + admin role `fpp`

**Path Params:**

- `codigo` — código da academia

**Request:**

```json
{
  "motivo": "string"  // obrigatório; deve justificar a deleção auditável
}
```

**Response 200:**

```json
{
  "message": "academia deletada com sucesso"
}
```

**Erros:**

- `400` — motivo ausente/vazio
- `403` — administrador executor não encontrado ou sem role `fpp`
- `404` — academia não encontrada ou já deletada
- `409` — a academia ainda possui um ou mais estudantes vinculados (mensagem inclui a quantidade)
- `500` — falha ao persistir o evento auditável ou ao deletar os documentos da academia no storage

---

### GET /academias

Lista todas as academias com paginação e filtro de status. Quando o chamador é admin, cada item traz também `deve_alterar_senha` (boolean).

**Proteção**: pública com autenticação opcional.

- Sem `Authorization`, a rota retorna apenas dados públicos de cada academia.
- Com `Authorization: Bearer <jwt_token>` válido, a rota mantém o contrato autenticado anterior.
- Se um header `Authorization` for enviado, ele deve ser um Bearer token válido; tokens inválidos/expirados retornam `401`.

**Query Params:**

- `limit` — quantidade máxima por página (padrão sem `limit`: 50, teto fixo: 100)
- `offset` — deslocamento (padrão: 0)
- `status` — `ativo` ou `inativo` (omitir = retorna ambos)

> Academias com `status = deletado` **nunca** aparecem nesta listagem, com ou sem filtro de `status` explícito. Para consultar academias deletadas (quem deletou, quando, por quê), use [`GET /dominis/auditoria/delecoes`](#get-dominisauditoriadelecoes).


**Request:** sem payload
**Response 200 — usuário não autenticado:**

```json
{
  "academias": [
    {
      "nivel": "escola",
      "type": "public",
      "nome": "Escola Exemplo",
      "codigo_academia": "LUA20261",
      "provincia": "Luanda",
      "endereco": "Rua Exemplo, 123",
      "nivel_escolar": "fundamental",
      "anos_academicos": ["1_ano_fundamental", "2_ano_fundamental"]
    }
  ],
  "total": 1,
  "total_geral": 25,
  "limit": 50,
  "offset": 0
}
```

**Campos públicos por academia:** `nivel`, `type`, `nome`, `codigo_academia`, `provincia`, `endereco`, `nivel_escolar`, `anos_academicos`. Para escolas fundamentais ou mistas, `anos_academicos` permite que usuários sem sessão recebam os anos acadêmicos ofertados.

**Response 200 — usuário autenticado:**

```json
{
  "academias": [
    {
      ... (AcademiaDTO) ...
    }
  ],
  "total": 25,
  "total_geral": 25,
  "limit": 50,
  "offset": 0
}
```

**Nota**: usuários autenticados veem os campos operacionais do `AcademiaDTO`; admins veem campos extras (`email`, `total_estudantes`, `version`). O backend nunca retorna mais de 100 academias por página, mesmo que o cliente envie `limit` maior. Em listagens paginadas, `total` indica a quantidade de itens retornados na página atual, enquanto `total_geral` indica a quantidade total de itens no escopo da consulta depois dos filtros e antes de aplicar `limit`/`offset`.

---

### GET /consultar-academia/:codigo

Retorna detalhes de uma academia pelo código.

**Proteção**: pública com autenticação opcional.

- Sem `Authorization`, a rota retorna somente os mesmos campos públicos usados em `GET /academias`.
- Com `Authorization: Bearer <jwt_token>` válido, a rota mantém o contrato autenticado anterior.
- Se um header `Authorization` for enviado, ele deve ser um Bearer token válido; tokens inválidos/expirados retornam `401`.


**Request:** sem payload
**Response 200 — usuário não autenticado:**

```json
{
  "nivel": "escola",
  "type": "public",
  "nome": "Escola Exemplo",
  "codigo_academia": "LDA20261",
  "provincia": "LDA",
  "endereco": "Rua Exemplo, 123",
  "nivel_escolar": "fundamental",
  "anos_academicos": ["1_ano_fundamental", "2_ano_fundamental"]
}
```

**Response 200 — usuário autenticado:**

```json
{
  "id": "uuid",
  "nivel": "escola",
  "type": "public",
  "nome": "string",
  "codigo_academia": "LDA20261",
  "provincia": "LDA",
  "endereco": "string",
  "telefone": "+244900000000",
  "telefone_verificado": false,
  "website": "https://exemplo.ao",
  "nivel_escolar": "fundamental",
  "anos_academicos": ["1_ano_fundamental"],
  "status": "ativo",
  "cursos": [],
  "email_verificado": true,
  "created_at": "2026-06-13T00:00:00Z",
  "total_estudantes": 10,
  "ano_letivo": "2026",
  "tipo_ano_letivo": "anual",
  "anos_letivos_lista": ["2026"]
}
```

**Campos públicos para usuário não autenticado:** `nivel`, `type`, `nome`, `codigo_academia`, `provincia`, `endereco`, `nivel_escolar`, `anos_academicos`.

**Nota**: admins veem também `email` e `motivo_desativacao`.


### 6.3 Categorias de Nota

As categorias de nota são **fixas no código** e só se consultam. No escolar dependem do ano acadêmico; no superior são `pp1`, `pp2`, `exame_final` e `exame_recurso` em todos os semestres, mais as do mecanismo da instituição (seção 15.2). O `codigo` é o valor do campo `categoria` das notas.

---

#### GET /academia/categorias-nota

Lista as categorias de nota da academia resolvida: configuráveis no ensino superior e fixas do sistema em escolas.

**Proteção:** autenticado.

**Escopo da rota:** leitura das categorias disponíveis para lançamento de notas na academia resolvida. Para `nivel="superior"`, lê categorias ativas configuradas pela academia. Para `nivel="escola"`, lê categorias fixas do sistema aplicáveis aos anos acadêmicos/cursos ativos da escola. Não cria, altera ou remove categorias.

**Autorização por tipo de usuário:**

- **Academia autenticada:** consulta automaticamente as categorias da própria academia, desde que esteja ativa. Se for escola, recebe categorias fixas; se for superior, recebe as categorias fixas (e as do mecanismo).
- **Estudante autenticado:** consulta as categorias da academia à qual pertence ou já pertenceu. Para consultar uma academia diferente da atual, deve informar `codigo_academia`; o backend autoriza a consulta se existir vínculo atual na projeção ou vínculo histórico no ledger de eventos do estudante.
- **Admin autenticado:** deve informar `codigo_academia` na query string para escolher a academia consultada.

**Request:** sem payload.

**Query params:**

| Campo | Obrigatório | Exemplo | Descrição |
| --- | --- | --- | --- |
| `codigo_academia` | Sim para admin; opcional para estudante; não usado para academia | `GET /academia/categorias-nota?codigo_academia=ACA-001` | Código público da academia consultada. Para estudante, omitir usa a academia atual; informar permite consultar uma academia à qual já esteve vinculado. |

**Response 200:**

```json
{
  "categorias": [
    {
      "id": "uuid",
      "codigo_academia": "ACA-001",
      "codigo": "prova_parcelar_1",
      "nome": "Prova Parcelar 1",
      "descricao": "Primeira prova parcelar",
      "anos_academicos": ["1_ano_superior", "2_ano_superior"],
      "adicionado_por": "uuid",
      "created_at": "2026-07-21T00:00:00Z",
      "version": 1
    }
  ],
  "total": 1
}
```

Para escolas, a resposta usa o mesmo envelope e retorna categorias fixas com metadados de leitura:

```json
{
  "categorias": [
    { "codigo_academia": "ACA-001", "codigo": "pp1", "nome": "Prova Parcelar 1", "descricao": "", "anos_academicos": [], "source": "system", "fixed": true, "readonly": true, "status": "ativo" }
  ],
  "total": 4
}
```

**Regras de negócio:**

- Para academias superiores, retorna as quatro categorias fixas e as adicionais do mecanismo, com `anos_academicos` vazio.
- Para escolas, retorna categorias fixas do sistema aplicáveis aos anos acadêmicos cadastrados na escola e aos cursos médios ativos quando houver diferenciação por modelo.
- Para estudante, a consulta pode usar vínculo atual ou vínculo histórico auditado no ledger.
- Ninguém cria, edita nem remove categorias: a rota é somente leitura.

**Erros comuns:**
- `400` se o admin não informar `codigo_academia`.
- `400` se o estudante omitir `codigo_academia` e não tiver academia atual associada.
- `403` se o estudante informar uma academia à qual nunca esteve vinculado.
- `403` se a academia autenticada estiver inativa.
- `404` se a academia ou estudante necessários para resolver o escopo não existirem.

---

### GET /academia/anos-academicos

Retorna uma visão unificada dos escopos acadêmicos habilitados da academia: anos do fundamental armazenados na própria academia e anos/períodos dos cursos médio ou superior pertencentes a ela.

**Proteção**: autenticado + academia ativa **ou** admin ativo.

**Funcionamento:**

- Quando o usuário autenticado é uma academia, a rota consulta automaticamente a academia do token.
- Quando o usuário autenticado é admin, a rota exige `codigo_academia` na query string para indicar qual academia será consultada.
- A resposta inclui todos os cursos da academia para que o cliente identifique quais escopos de médio/superior podem ser alterados nas rotas de escrita.
- Esta rota é somente leitura; não altera anos acadêmicos, períodos, cursos, estudantes nem histórico.

**Request:** sem payload.

**Query params:**

| Campo | Obrigatório | Quando usar | Descrição |
| --- | --- | --- | --- |
| `codigo_academia` | Sim para admin; não usado para academia | `GET /academia/anos-academicos?codigo_academia=ACA-001` | Código público da academia que o admin quer consultar. |

**Response 200:**

```json
{
  "academia": {
    "nivel": "escolar",
    "nivel_escolar": "misto",
    "anos_academicos": ["1_ano_fundamental", "2_ano_fundamental"]
  },
  "cursos": [
    {
      "id": "uuid-do-curso-medio",
      "codigo_academia": "ACA-001",
      "nome": "Ciências Económicas e Jurídicas",
      "type": "medio",
      "anos_academicos": ["1_ano_medio", "2_ano_medio", "3_ano_medio"],
      "periodos": null,
      "status": "ativo"
    },
    {
      "id": "uuid-do-curso-superior",
      "codigo_academia": "ACA-001",
      "nome": "Engenharia Informática",
      "type": "superior",
      "anos_academicos": ["1_ano_superior", "2_ano_superior"],
      "periodos": ["1_semestre", "2_semestre", "3_semestre", "4_semestre"],
      "status": "ativo"
    }
  ]
}
```

**Erros esperados:**

| Status | Quando ocorre | Response |
| --- | --- | --- |
| `400` | Admin não enviou `codigo_academia`. | Ver envelope detalhado abaixo com `field="codigo_academia"` e `code="campo_obrigatorio"`. |
| `401` | Token ausente ou inválido. | `{ "error": "UNAUTHORIZED", "message": "..." }` |
| `403` | Usuário não é academia nem admin autorizado, ou academia está inativa. | `{ "error": "FORBIDDEN", "message": "..." }` |
| `404` | Academia do token ou `codigo_academia` não encontrada. | `{ "error": "NOT_FOUND", "message": "academia não encontrado" }` |

**Exemplo 400 — admin sem `codigo_academia`:**

```json
{
  "error": "VALIDATION_ERROR",
  "message": "Administradores precisam informar o parâmetro de consulta 'codigo_academia' para o sistema saber de qual academia deve listar/alterar os anos acadêmicos. Exemplo: ?codigo_academia=ACA001",
  "request_id": "uuid-da-requisicao",
  "details": [
    {
      "field": "codigo_academia",
      "code": "campo_obrigatorio",
      "message": "Administradores precisam informar o parâmetro de consulta 'codigo_academia' para o sistema saber de qual academia deve listar/alterar os anos acadêmicos. Exemplo: ?codigo_academia=ACA001"
    }
  ]
}
```

### POST /academia/anos-academicos

Adiciona/habilita novos escopos acadêmicos sem remover os escopos existentes. Não existe mais operação de substituição em massa para anos acadêmicos.

**Proteção**: autenticado + academia ativa. Admins não escrevem por esta rota.

**Funcionamento por `type`:**

| `type` | Onde altera | Campos aceitos | Campos obrigatórios | Resultado |
| --- | --- | --- | --- | --- |
| `fundamental` | Academia autenticada (`projection_academias.anos_academicos`) | `type`, `anos_academicos` | `type`, `anos_academicos` | Une os anos enviados com os anos do Ensino Primário e Iº Ciclo já ativos. |
| `medio` | Não altera por esta rota | nenhum fluxo de escrita permitido | n/a | Retorna erro estruturado. Cursos médios têm anos fixos derivados de `modelo`. |
| `superior` | Não altera por esta rota | nenhum fluxo de escrita permitido | n/a | Retorna erro estruturado. Cursos superiores não aceitam adição direta de anos/períodos por `/academia/anos-academicos`. |

Payloads com `codigo_academia`, campos desconhecidos ou campos de substituição em massa como `substituir`, `replace`, `patch`, `set` e `update` são rejeitados.

**Request — fundamental/misto:**

```json
{
  "type": "fundamental",
  "anos_academicos": ["4_ano_fundamental"]
}
```

**Response 200 — fundamental/misto:**

```json
{
  "message": "anos acadêmicos atualizados com sucesso",
  "type": "fundamental",
  "anos_academicos": ["1_ano_fundamental", "2_ano_fundamental", "4_ano_fundamental"]
}
```

**Request — médio:** não suportado. Enviar `type="medio"` em `POST /academia/anos-academicos` retorna erro porque anos médios são fixos por modelo.

### DELETE /academia/anos-academicos

Desabilita/remover logicamente escopos acadêmicos da oferta futura, preservando histórico. Use esta rota para reduzir a oferta sem apagar dados já registrados.

**Proteção**: autenticado + academia ativa. Admins não escrevem por esta rota.

**Funcionamento por `type`:**

- `fundamental`: remove do cadastro da academia somente os anos enviados em `anos_academicos`.
- `medio`: não é permitido por esta rota. Cursos médios têm anos fixos derivados de `modelo` e não aceitam remoção manual.
- `superior`: não é permitido por esta rota. Cursos superiores não aceitam remoção direta de anos acadêmicos, períodos ou semestres por `/academia/anos-academicos`.
- A remoção é lógica/prospectiva: o backend não apaga eventos, ledger, estudantes, turmas, matérias, notas, faltas, avaliações finais já registrados.

**Request — fundamental/misto:**

```json
{
  "type": "fundamental",
  "anos_academicos": ["4_ano_fundamental"]
}
```

**Request — médio:** não suportado. Enviar `type="medio"` em `DELETE /academia/anos-academicos` retorna erro porque anos médios são fixos por modelo.

**Response 200 — fundamental/médio:**

```json
{
  "message": "anos acadêmicos atualizados com sucesso",
  "type": "fundamental",
  "anos_academicos": ["1_ano_fundamental", "2_ano_fundamental", "3_ano_fundamental"]
}
```

**Response 200 — superior:**

```json
{
  "message": "anos acadêmicos atualizados com sucesso",
  "type": "superior",
  "curso_id": "uuid-do-curso-superior",
  "anos_academicos": ["1_ano_superior", "2_ano_superior", "3_ano_superior"],
  "periodos": ["1_semestre", "2_semestre", "3_semestre", "4_semestre", "5_semestre", "6_semestre"]
}
```

### Validações e erros de `POST` e `DELETE /academia/anos-academicos`

**Validações comuns:**

- `type` é obrigatório e deve ser `fundamental`, `medio` ou `superior`.
- A academia só altera o próprio escopo.
- `curso_id` é obrigatório para `medio` e `superior` e precisa pertencer à academia autenticada.
- O `type` do payload precisa corresponder ao `type` do curso informado.
- `fundamental` só é permitido para academias escolares com `nivel_escolar` igual a `fundamental` ou `misto`.
- `fundamental` aceita somente códigos canônicos `[1-9]_ano_fundamental`.
- `medio` aceita somente anos médios compatíveis com o curso e mantém a lista final em ordem sequencial crescente contínua desde `1_ano_medio`.
- `superior` não possui fluxo de escrita por `/academia/anos-academicos`; tentativas de adicionar/remover anos acadêmicos, períodos ou semestres retornam erro estruturado.
- Academias fundamental/misto devem manter ao menos um ano acadêmico ativo após a operação.
- Reduções em `DELETE` são bloqueadas com `409 Conflict` quando existem estudantes ativos no ano removido (`status_escolar_fundamental` ou `status_escolar_medio` em andamento conforme o escopo operacional).

**Erros esperados:**

| Status | Quando ocorre | Response |
| --- | --- | --- |
| `400` | Payload JSON inválido. | Envelope detalhado com `field="payload"` e `code="json_invalido"`. |
| `400` | `type` ausente ou diferente de `fundamental`, `medio` e `superior`. | Envelope detalhado com `field="type"` e `code="valor_invalido"`. |
| `400` | `curso_id` ausente para médio/superior. | Envelope detalhado com `field="curso_id"` e `code="campo_obrigatorio"`. |
| `400` | Curso inexistente. | Envelope detalhado com `field="curso_id"` e `code="nao_encontrado"`. |
| `400` | Curso pertence a outra academia. | Envelope detalhado com `field="curso_id"` e `code="curso_de_outra_academia"`. |
| `400` | Curso está inativo. | Envelope detalhado com `field="curso_id"` e `code="curso_inativo"`. |
| `400` | `type` do payload não corresponde ao tipo do curso. | Envelope detalhado com `field="type"` e `code="tipo_diferente_do_curso"`. |
| `400` | Academia não pode gerenciar fundamental. | Envelope detalhado com `field="type"` e `code="nivel_incompativel"`. |
| `400` | `anos_academicos` ausente, vazio ou em formato inválido. | Envelope detalhado com `field="anos_academicos"` e `code="campo_obrigatorio"` ou `code="formato_invalido"`. |
| `400` | A operação deixaria academia fundamental/misto sem nenhum ano ativo. | Envelope detalhado com `field="anos_academicos"` e `code="remocao_invalida"`. |
| `400` | Curso médio ficaria sem anos ou com sequência inválida. | Envelope detalhado com `field="anos_academicos"` e `code="remocao_invalida"` ou `code="sequencia_invalida"`. |
| `400` | Tentativa de escrita direta em curso superior. | Envelope detalhado com `field="type"` e `code="operacao_nao_suportada"`. |
| `409` | Redução afetaria estudantes ativos. | Envelope detalhado com `field="anos_academicos"` e `code="estudantes_ativos_vinculados"`. |
| `401` | Token ausente ou inválido. | `{ "error": "UNAUTHORIZED", "message": "..." }` |
| `403` | Usuário não é academia ativa. | `{ "error": "FORBIDDEN", "message": "..." }` |
| `404` | Academia autenticada não encontrada. | `{ "error": "NOT_FOUND", "message": "academia não encontrado" }` |

**Formato detalhado dos erros de anos acadêmicos:**

As rotas `GET`, `POST` e `DELETE /academia/anos-academicos`
mantêm o envelope global de erro, mas agora retornam `details` com um único
item apontando o campo exato que deve ser corrigido.

```json
{
  "error": "VALIDATION_ERROR",
  "message": "O campo 'curso_id' é obrigatório quando type='medio', porque anos de médio/superior pertencem a um curso específico.",
  "request_id": "uuid-da-requisicao",
  "details": [
    {
      "field": "curso_id",
      "code": "campo_obrigatorio",
      "message": "O campo 'curso_id' é obrigatório quando type='medio', porque anos de médio/superior pertencem a um curso específico."
    }
  ]
}
```

**Exemplo 400 — `type` inválido ou ausente:**

```json
{
  "error": "VALIDATION_ERROR",
  "message": "O campo 'type' recebeu '', mas só aceita: 'fundamental', 'medio' ou 'superior'. Use 'fundamental' para anos do Ensino Primário e Iº Ciclo, 'medio' para cursos médios e 'superior' para cursos superiores.",
  "request_id": "uuid-da-requisicao",
  "details": [
    {
      "field": "type",
      "code": "valor_invalido",
      "message": "O campo 'type' recebeu '', mas só aceita: 'fundamental', 'medio' ou 'superior'. Use 'fundamental' para anos do Ensino Primário e Iº Ciclo, 'medio' para cursos médios e 'superior' para cursos superiores."
    }
  ]
}
```

**Exemplo 400 — curso superior com `anos_academicos`:**

```json
{
  "error": "VALIDATION_ERROR",
  "message": "Não envie 'anos_academicos' para curso superior. Para superior, envie apenas 'periodos'; o sistema calcula os anos automaticamente. Exemplo: periodos=8 gera anos como ['1_ano_superior', '2_ano_superior', ...].",
  "request_id": "uuid-da-requisicao",
  "details": [
    {
      "field": "anos_academicos",
      "code": "campo_nao_permitido",
      "message": "Não envie 'anos_academicos' para curso superior. Para superior, envie apenas 'periodos'; o sistema calcula os anos automaticamente. Exemplo: periodos=8 gera anos como ['1_ano_superior', '2_ano_superior', ...]."
    }
  ]
}
```

**Exemplo 409 — estudantes ativos bloqueando remoção/redução:**

```json
{
  "error": "CONFLICT",
  "message": "Não é possível desativar os anos [4_ano_fundamental] porque existem 3 estudante(s) ativo(s) vinculados a eles. Transfira, conclua ou inative esses estudantes antes de remover os anos.",
  "request_id": "uuid-da-requisicao",
  "details": [
    {
      "field": "anos_academicos",
      "code": "estudantes_ativos_vinculados",
      "message": "Não é possível desativar os anos [4_ano_fundamental] porque existem 3 estudante(s) ativo(s) vinculados a eles. Transfira, conclua ou inative esses estudantes antes de remover os anos."
    }
  ]
}
```

---

---

## 7. Ano Letivo

> **Desde a 2B-4 (Tarefa 145):** o ano letivo da academia é o agregado `AnoLetivoAcademia` (event sourcing: prova que condiciona a validade das notas e das faltas), com ID derivado do ID da academia, e a projeção `anos_letivos_academia` o guarda em `projection_anos_letivos_academia` (ano ativo e histórico) e `projection_anos_letivos_academia_finalizacoes` (anos finalizados). `GET /academias/:codigo` e as demais leituras da academia juntam as duas tabelas; os campos `ano_letivo`, `tipo_ano_letivo`, `ano_letivo_ativado_em` e `anos_letivos_lista` continuam na resposta. Rotas, regras e respostas desta seção não mudaram.

### Processos de Negócio — Configuração do Ano Letivo

### 7.1 Configuração do Ano Letivo

**Quem faz**:

- **Admin FPP** define o **ano letivo oficial global por tipo** via `POST /admin/definir-ano-letivo-geral`, informando `type=escolar` ou `type=superior` e o `ano_letivo` desejado no formato `YYYY_YYYY`, apenas enquanto não houver academia ativa daquele tipo com ano letivo definido
- **Academia** define o seu primeiro ano letivo ativo via `POST /academia/definir-ano-letivo`, sempre alinhado ao global do tipo inferido pelo próprio cadastro (`escola` → `escolar`, `superior` → `superior`); depois avança automaticamente ao finalizar o ano letivo

Antes de registar qualquer nota, falta ou avaliação, a academia deve definir o ano letivo ativo.

Os anos letivos oficiais globais são persistidos em `projection_sistema_config` com as chaves `ano_letivo_atual_escolar` e `ano_letivo_atual_superior`; essa projeção deve existir antes da chamada administrativa.

Além do valor atual, o sistema mantém `anos_letivos_lista` em `projection_sistema_config` como histórico global (sem duplicar `ano_letivo`). Esse histórico pode ser consultado por qualquer usuário autenticado na rota `GET /anos-letivos-lista?type=...` e o valor atual em `GET /ano-letivo?type=...`.

**Formato obrigatório**: `YYYY_YYYY` onde o segundo ano é exatamente o primeiro + 1 (ex: `2025_2026`)

**Tipo**: `escolar` ou `superior`; `escola` não é aceito como alias para tipo de ano letivo.

A academia só pode definir diretamente quando ainda não possui ano letivo. Depois disso, a evolução acontece pela finalização realizada pelas academias, que calcula o próximo período a partir do ano final do anterior. O ano letivo ativo é resolvido automaticamente em todos os novos registos de nota, falta e avaliação.

O período real aceito para faltas não é salvo como datas fixas em cada ano e não é configurável por academia, admin ou payload. O backend deriva sempre o `periodo` pelo tipo do ano letivo: `escolar -> 09_07` e `superior -> 10_07`. Em seguida combina esse período fixo com o `ano_letivo` ativo da academia para calcular o intervalo: com `ano_letivo=2025_2026`, escolar permite `2025-09-01` a `2026-07-31`, e superior permite `2025-10-01` a `2026-07-31`.

**Regra de alinhamento obrigatório**: se a academia tentar definir um ano letivo diferente do ano oficial global do seu tipo definido pelo admin FPP, a operação deve ser rejeitada com erro de negócio.

Sempre que o ano letivo for atualizado, ele é adicionado em `anos_letivos_lista` apenas se ainda não existir para aquela academia. Se já existir, o backend ignora a duplicação.


### POST /admin/definir-ano-letivo-geral

Define diretamente o **ano letivo oficial global por tipo** (`escolar` ou `superior`). O Admin FPP deve informar `type` e o `ano_letivo` desejado no payload, no formato `YYYY_YYYY` com segundo ano igual ao primeiro + 1 (ex.: `2026_2027`). O backend não calcula automaticamente o ano letivo nesta rota; o valor informado pelo admin é persistido para o tipo escolhido. A definição administrativa só é permitida quando nenhuma academia ativa daquele tipo possui ano letivo definido; depois disso, a evolução global daquele tipo passa a ser automática quando todas as academias ativas do mesmo tipo estiverem alinhadas no mesmo ano letivo.

Não há aliases de compatibilidade para esta operação.

**Proteção**: autenticado + admin role `fpp`

**Regras de negócio:**

- Apenas `fpp` pode definir diretamente o ano letivo global.
- O campo `ano_letivo` é obrigatório e deve usar `YYYY_YYYY` com segundo ano = primeiro + 1.
- Esse valor torna-se referência obrigatória para a rota `POST /academia/definir-ano-letivo`.
- A definição é bloqueada se existir qualquer academia ativa do tipo informado com `ano_letivo` já definido.

**Request:** informe o tipo do calendário global e o ano letivo que deve ser definido para esse tipo.

```json
{ "type": "escolar", "ano_letivo": "2026_2027" }
```

**Response 200:**

```json
{
  "message": "ano letivo global definido com sucesso",
  "type": "escolar",
  "ano_letivo": "2026_2027",
  "periodo": "09_07",
  "imutavel": true
}
```

**Erros:**

- `409` — existe academia ativa com ano letivo já definido; a evolução global será automática quando todas estiverem alinhadas
- `403` — usuário não é `fpp`

---

### GET /ano-letivo

Retorna o **ano letivo oficial global atual** da plataforma para o tipo informado em `?type=escolar` ou `?type=superior`.

**Proteção**: autenticado (qualquer usuário logado)


**Request:** sem payload
**Response 200:**

```json
{
  "ano_letivo": "2026_2027"
}
```

**Erros:**

- `404` — ano letivo global ainda não definido

---

### GET /anos-letivos-lista

Retorna a **lista histórica de anos letivos globais** já definidos pelo admin.

**Proteção**: autenticado (qualquer usuário logado)


**Request:** sem payload
**Response 200:**

```json
{
  "anos_letivos_lista": [
    {
      "ano_letivo": "2025_2026",
      "definido_por": "11111111-1111-1111-1111-111111111111",
      "definido_em": "2025-09-01T08:00:00Z"
    },
    {
      "ano_letivo": "2026_2027",
      "definido_por": "11111111-1111-1111-1111-111111111111",
      "definido_em": "2026-09-01T08:00:00Z"
    }
  ]
}
```

**Regra da lista histórica (`anos_letivos_lista`)**: cada ano letivo global é adicionado apenas uma vez; tentativas repetidas do mesmo `ano_letivo` não duplicam itens.

---

### POST /academia/definir-ano-letivo

Define o ano letivo ativo da academia apenas quando ela ainda não possui ano letivo, alinhado ao ano letivo global atual do tipo da própria academia. A academia não envia `type`: o backend infere `escolar` para academias `nivel=escola` e `superior` para academias `nivel=superior`. O campo `ano_letivo` é opcional; quando omitido, o backend usa o ano letivo global atual daquele tipo. A passagem para o ano seguinte não usa uma rota própria: acontece automaticamente ao finalizar o ano letivo.

Não há aliases de compatibilidade para esta operação.

**Request:** opcionalmente informe `ano_letivo`; não envie `tipo` nem `periodo`, pois o tipo é inferido da academia e o período é fixo/read-only.

```json
{
  "ano_letivo": "2026_2027"
}
```

**Response 200:**

```json
{
  "message": "ano letivo definido com sucesso",
  "ano_letivo": "2026_2027",
  "tipo": "escolar",
  "periodo": "09_07",
  "imutavel": true
}
```

**Erros principais:**

- `409` — ano letivo global ainda não definido pelo admin.
- `409` — ano letivo da academia já definido; finalize o ano letivo atual para avançar automaticamente.
- `400` — ano letivo informado diferente do global atual.


---

### GET /academia/ano-letivo

Retorna o ano letivo ativo da academia alvo. Academias continuam consultando o próprio ano letivo; admins e estudantes podem consultar qualquer academia informando o código da academia.

**Proteção**: autenticado. Se o usuário autenticado for uma academia, ela também precisa estar ativa.

**Query params:**

- `codigo_academia` (opcional para academia, obrigatório para admin e estudante): código da academia alvo.
  - Se o usuário for `academia`, o backend ignora o parâmetro e retorna o próprio ano letivo.
  - Se o usuário for `admin` ou `estudante`, deve informar `?codigo_academia=...`.


**Request:** sem payload
**Response 200:**

```json
{
  "ano_letivo": "2025_2026",
  "tipo": "escolar",
  "ativado_em": "2025-01-15T08:00:00Z"
}
```

**Erros:**

- `404` — ano letivo não configurado
- `404` — academia não encontrada (incluindo admin ou estudante sem `codigo_academia`)

---

### GET /academia/anos-letivos-lista

Retorna a lista histórica de anos letivos definidos pela academia alvo. Academias continuam consultando a própria lista; admins e estudantes podem consultar a lista de qualquer academia informando o código da academia.

**Proteção**: autenticado. Se o usuário autenticado for uma academia, ela também precisa estar ativa.

**Query params:**

- `codigo_academia` (opcional para academia, obrigatório para admin e estudante): código da academia alvo.
  - Se o usuário for `academia`, o backend ignora o parâmetro e retorna a própria lista.
  - Se o usuário for `admin` ou `estudante`, deve informar `?codigo_academia=...`.


**Request:** sem payload
**Response 200:**

```json
{
  "anos_letivos_lista": [
    {
      "ano_letivo": "2024_2025",
      "tipo": "escolar",
      "definido_por": "11111111-1111-1111-1111-111111111111",
      "definido_em": "2024-09-01T08:00:00Z"
    },
    {
      "ano_letivo": "2025_2026",
      "tipo": "escolar",
      "definido_por": "11111111-1111-1111-1111-111111111111",
      "definido_em": "2025-09-01T08:00:00Z"
    }
  ]
}
```

**Erros:**

- `404` — academia não encontrada (incluindo admin ou estudante sem `codigo_academia`)

---

### Configurações de período letivo

O backend separa duas coisas que o cliente deve tratar como conceitos diferentes:

1. **Ano letivo ativo** (`ano_letivo`, exemplo `2025_2026`) — valor evolutivo definido pelo Admin FPP no escopo global e pela academia no próprio escopo, sempre alinhado ao global.
2. **Período fixo por tipo** (`periodo`, exemplo `09_07`) — regra sistêmica imutável derivada exclusivamente do tipo de ensino para calcular o intervalo real de datas aceitas.

Cada tipo canônico de ano letivo possui exatamente um período fixo, não configurável por academia ou Admin FPP:

- `escolar` — usado para fundamental e médio, sempre com `periodo=09_07`. O alias legado `escola` não é mais aceito para `type` de ano letivo.
- `superior` — usado para ensino superior, sempre com `periodo=10_07`.

O `periodo` usa o formato `MM_MM`, em que o primeiro mês pertence ao ano inicial de `ano_letivo` e o segundo mês pertence ao ano final. Exemplo: `ano_letivo=2025_2026` com `type=escolar` usa `09_07` e permite datas de `2025-09-01` a `2026-07-31`; com `type=superior` usa `10_07` e permite datas de `2025-10-01` a `2026-07-31`. O cliente não precisa calcular esse intervalo para validar segurança; o backend recalcula e valida em operações sensíveis, especialmente faltas. A definição do ano letivo seguinte também respeita a mesma janela operacional da finalização: enquanto o mês atual ainda estiver dentro do ano letivo em curso delimitado pelo período fixo do tipo, o avanço para o próximo ano letivo é bloqueado.

#### GET `/anos-letivos/configuracoes`

Lista os períodos fixos vigentes, derivados da regra sistêmica imutável.

Request: não possui body.

Response:

```json
{
  "configuracoes": [
    {
      "type": "escolar",
      "periodo": "09_07",
      "imutavel": true
    },
    {
      "type": "superior",
      "periodo": "10_07",
      "imutavel": true
    }
  ]
}
```

#### GET `/admin/sistema/anos-letivos/configuracoes`

Lista as configurações vigentes para Admin FPP. A estrutura do retorno é a mesma de `GET /anos-letivos/configuracoes`; a diferença é a exigência de autenticação como Admin FPP.

Request: não possui body.

Response:

```json
{
  "configuracoes": [
    {
      "type": "escolar",
      "periodo": "09_07",
      "imutavel": true
    },
    {
      "type": "superior",
      "periodo": "10_07",
      "imutavel": true
    }
  ]
}
```

#### PUT `/admin/sistema/anos-letivos/configuracoes/:type`

Apenas Admin FPP. O período do tipo informado é fixo e imutável; este endpoint não transforma `escolar` em `10_07` nem `superior` em `09_07`. Para compatibilidade, payloads que repetem o valor fixo podem receber resposta de sucesso sem alterar a regra; payloads divergentes são rejeitados com erro de validação. O parâmetro `:type` aceita somente `escolar` ou `superior`.

Request params:

| Campo | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `type` | `string` | Sim | Tipo do ano letivo no path. Valores aceitos: `escolar` ou `superior`. |

Request body:

```json
{
  "periodo": "09_07"
}
```

Response para payload compatível com a regra fixa:

```json
{
  "message": "configuração de ano letivo mantida; periodo é fixo e imutável",
  "type": "escolar",
  "periodo": "09_07",
  "updated_by": "uuid-do-admin-fpp"
}
```

Exemplo rejeitado: `PUT /admin/sistema/anos-letivos/configuracoes/superior` com `{ "periodo": "09_07" }`, pois superior sempre usa `10_07`.

### Validação de faltas pelo período letivo

O registro e a atualização de faltas validam a data no backend usando o tipo inferido da matéria (`superior` ou `escolar` para fundamental/médio), o `ano_letivo` ativo da academia e o `periodo` fixo derivado do tipo. Datas fora do intervalo retornam `400` com mensagem indicando o intervalo permitido.

### Finalização de ano letivo por academia

#### POST `/academia/anos-letivos/finalizar`

A academia autenticada finaliza o ano letivo ativo no próprio escopo e, na mesma operação, avança automaticamente para o ano letivo seguinte. O cliente não envia `academia_id`; o backend obtém a academia pelo token, normaliza `type`, valida que o `ano_letivo` informado, quando presente, corresponde ao ano letivo ativo da academia, valida o formato `YYYY_YYYY` com segundo ano igual ao primeiro + 1, valida que o ano atual é exatamente o ano final desse `ano_letivo`, valida a janela mensal de finalização pelo `periodo` fixo derivado do tipo e grava um evento auditável `AnoLetivoAcademiaFinalizado`. As duas condições temporais precisam passar simultaneamente: para `ano_letivo=2025_2026`, a finalização só é aceita em 2026 e dentro da janela mensal do tipo. A janela mensal é inclusiva no mês final e exclusiva no mês inicial: o mês atual precisa ser maior ou igual ao mês de fim do período letivo e menor que o mês de início do período letivo. Exemplo: se `periodo=10_07`, a finalização de `2025_2026` é permitida somente em julho, agosto e setembro de 2026; em outubro o próximo período já começou, e de novembro a junho o período vigente ainda não chegou ao mês de encerramento.

Request:

```json
{
  "type": "escolar",
  "ano_letivo": "2025_2026",
  "observacao": "Ano letivo encerrado após fechamento de notas e faltas."
}
```

Response:

```json
{
  "message": "ano letivo finalizado com sucesso; academia avançada para o ano letivo seguinte",
  "academia_id": "uuid-da-academia",
  "type": "escolar",
  "ano_letivo_finalizado": "2025_2026",
  "ano_letivo": "2026_2027",
  "finalizado": true,
  "global_atualizado": false
}
```

A operação é auditada por `(academia_id, type, ano_letivo_finalizado)` e avança a academia para o próximo `YYYY_YYYY`. Se, após esse avanço, todas as academias ativas do mesmo tipo estiverem no mesmo ano letivo, o backend atualiza automaticamente o ano letivo global daquele tipo para esse ano. Se o ano atual for diferente do ano final do `ano_letivo` ou se o mês estiver fora da janela mensal permitida, o backend retorna `400` com mensagem específica para a condição que falhou e não grava novo evento.

#### GET `/academia/anos-letivos/finalizacoes`

Lista as finalizações da academia autenticada. O cliente não envia `academia_id`; o backend identifica a academia pelo token.

Request: não possui body nem query params.

Response:

```json
{
  "finalizacoes": [
    {
      "type": "escolar",
      "ano_letivo": "2025_2026",
      "finalizado": true,
      "finalizado_em": "2026-06-26T11:00:00Z",
      "observacao": "Ano letivo encerrado após fechamento de notas e faltas."
    },
    {
      "type": "superior",
      "ano_letivo": "2025_2026",
      "finalizado": true,
      "finalizado_em": "2026-06-26T11:05:00Z",
      "observacao": ""
    }
  ]
}
```

#### GET `/admin/academias/anos-letivos/finalizacoes`

Apenas Admin FPP. Consulta finalizações por academia, com filtros opcionais via query string. A rota registrada no backend é somente `/admin/academias/anos-letivos/finalizacoes`; `type` e `ano_letivo` são parâmetros de consulta opcionais e não fazem parte do path.

Request: não possui body.

Exemplo com filtros: `GET /admin/academias/anos-letivos/finalizacoes?type=escolar&ano_letivo=2025_2026`

Query params opcionais:

| Campo | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `type` | `string` | Não | Filtra pelo tipo. Valores aceitos: `escolar` ou `superior`. |
| `ano_letivo` | `string` | Não | Filtra pelo ano letivo no formato `YYYY_YYYY`, com o segundo ano igual ao primeiro + 1. |

Response:

```json
{
  "finalizacoes": [
    {
      "academia_id": "uuid-da-academia",
      "codigo_academia": "ACA1",
      "type": "escolar",
      "ano_letivo": "2025_2026",
      "finalizado": true,
      "finalizado_em": "2026-06-26T11:00:00Z",
      "observacao": "Ano letivo encerrado após fechamento de notas e faltas."
    }
  ]
}
```

#### GET `/admin/sistema/anos-letivos/finalizacao-limites`

Apenas Admin FPP. Retorna, por tipo, o maior ano letivo finalizado por todas as academias ativas aplicáveis e o mínimo global permitido.

Request: não possui body nem query params.

Response:

```json
{
  "limites": [
    {
      "type": "escolar",
      "ano_letivo_finalizado_por_todas": "2025_2026",
      "minimo_global_permitido": "2026_2027",
      "academias_total": 12,
      "academias_finalizadas": 12
    },
    {
      "type": "superior",
      "ano_letivo_finalizado_por_todas": "",
      "minimo_global_permitido": "",
      "academias_total": 8,
      "academias_finalizadas": 0
    }
  ]
}
```

### Bloqueio de retrocesso global

Ao definir inicialmente o ano letivo global, o backend bloqueia a operação se alguma academia ativa do tipo informado já tiver ano letivo. Depois da definição inicial, o avanço global não é manual: ele acontece automaticamente quando todas as academias ativas do mesmo tipo passam a estar no mesmo ano letivo após suas finalizações.

Para implementar o cliente de forma segura:

1. Admin FPP consulta `GET /admin/sistema/anos-letivos/configuracoes` para confirmar o `periodo` fixo por tipo; o `PUT` legado não deve ser usado para alterar a regra, pois valores divergentes são rejeitados.
2. Admin FPP define inicialmente o ano global com `POST /admin/definir-ano-letivo-geral`, enviando `type` e `ano_letivo`, desde que não exista academia ativa com ano letivo definido.
3. Cada academia sem ano letivo define o próprio ano letivo com `POST /academia/definir-ano-letivo` usando o ano global atual.
4. Ao encerrar notas/faltas/avaliações de um ciclo, a academia chama `POST /academia/anos-letivos/finalizar`; essa chamada finaliza o ano ativo e já avança para o seguinte.
5. Telas administrativas podem usar `GET /admin/sistema/anos-letivos/finalizacao-limites` para mostrar o marco finalizado por todas as academias e o mínimo global permitido antes de tentar avançar ou corrigir o global.

---

## 8. Estudantes

> **Desde a 2B-5 (Tarefa 146):** o contato do estudante (e-mail, telefone, telefone do encarregado e a verificação dos telefones) é gravado direto em `estudante_cadastro`, com a auditoria na mesma transação (`auditoria_crud`, só com os nomes dos campos); o evento de criação do estudante leva só a identidade e o vínculo, e `DadosPessoaisAtualizados` e `TelefoneEncarregadoAlterado` deixaram de ser gravados (os eventos antigos seguem legíveis). Rotas, campos e respostas não mudaram.

### Processos de Negócio — Cadastro de Estudante

### 8.1 Cadastro de Estudante

**Quem faz**: Academia (status ativo)

1. Academia envia os dados do estudante em `multipart/form-data`, com ou sem anexos.
2. Sistema mantém obrigatórias as validações cadastrais e acadêmicas, mas não bloqueia o cadastro direto pela ausência de PDFs.
3. Sistema valida que todos os arquivos enviados são PDF, respeitam o limite de 10MB e possuem assinatura `%PDF`.
4. Sistema gera código único (`AAA1234`), verificando ledger e projeção.
5. Quando enviados, os documentos são enviados ao storage definitivo em `{codigo_academia}/estudantes/{codigo_estudante}/documentos/`.
6. Sistema gera uma **senha temporária** aleatória de 8 caracteres e envia-a por SMS: ao telefone do estudante (ensino superior) ou do encarregado (ensino escolar); sem nível definido, ao que existir. O telefone de destino é validado (móvel de 9 dígitos iniciado por 9) **antes** de criar a conta.
7. Estudante é criado com **status `ativo`**, vinculado à academia e com o mapa `documentos` gravado no evento `EstudanteCriadoComVinculo` e na projeção.
8. Opcionalmente, se `codigo_turma` for informado, a turma é pré-validada antes de uploads/gravações e o vínculo é tentado após a persistência do estudante.
9. Se qualquer validação ou persistência falhar após upload parcial, o diretório de documentos do estudante é removido para evitar ficheiros órfãos.

**Regras de validação:**

- `genero` obrigatório: `masculino` ou `feminino`
- `data_nascimento` obrigatório: deve ser anterior à data atual
- JSON puro não é aceito no cadastro direto; o fluxo deve usar `multipart/form-data`, mesmo quando nenhum anexo for enviado
- Estudante escolar exige encarregado **com documento na conta dele** (BI ou passaporte, com PDF), ver seção 34
- O estudante usa `bilhete_identidade` **ou** `passaporte`, nunca os dois; número sem PDF (ou PDF sem número) é recusado
- O documento do estudante e o do encarregado não podem ser iguais
- `bi_estudante` é obrigatório no ensino superior e quando o estudante escolar informa BI próprio; sem BI próprio no escolar, `cedula_estudante` é obrigatória
- o documento do encarregado não pode ser o documento principal de um estudante escolar; irmãos reutilizam a mesma conta
- `declaracao`/certificados seguem a matriz automática por ano acadêmico: sem cobrança no `1_ano_fundamental`; `7_ano_fundamental`, `1_ano_medio` e `1_ano_superior` exigem certificado específico ou declaração
- `ano_escolar_fundamental` deve seguir o formato canônico para o tipo de ensino
- Se informar `curso_medio_id`, o curso deve existir, estar ativo, pertencer à academia e ser do tipo `medio`
- Se informar `curso_superior_id`, o curso deve existir, estar ativo, pertencer à academia e ser do tipo `superior`
- Status inicial padrão para fundamental: `em_andamento`
- Status inicial padrão para médio e superior: `inativo` até eventos específicos de matrícula/curso
### Regras de Negócio — Estudante

### 8.2 Regras de Estudante

| Regra                                                         | Detalhe                                 |
| ------------------------------------------------------------- | --------------------------------------- |
| Apenas academia pode cadastrar estudantes                     | Não existe auto-cadastro                |
| `genero` e `data_nascimento` são obrigatórios                 | Não podem ser omitidos                  |
| `data_nascimento` deve ser anterior a hoje                    | Validação no aggregate                  |
| Senha temporária aleatória enviada por SMS                    | Troca obrigatória no primeiro acesso; o código já não é senha |
| Status superior exige fundamntal e médio finalizados/inativos | Progressão lógica do ensino             |
| Notas e faltas são imutáveis após criação                     | Só podem ser criadas e consultadas      |


### POST /academia/estudante/register

Cadastra um novo estudante vinculado à academia autenticada. O cadastro direto usa `multipart/form-data` e aplica a política documental de matrícula (abaixo) para campos textuais e PDFs. JSON puro não é aceito. Para estudantes escolares/fundamental/médio, exige BI textual/PDF do encarregado e BI textual/PDF do estudante ou cédula; para ensino superior, exige BI textual/PDF do estudante e mantém o encarregado opcional.

**Proteção**: autenticado + academia ativa

**Content-Type:** `multipart/form-data`

**Campos de texto:**

| Campo | Obrigatório | Observações |
| --- | --- | --- |
| `nome` | sim | Nome completo válido. |
| `genero` | sim | `masculino` ou `feminino`. |
| `data_nascimento` | sim | Data simples `YYYY-MM-DD`, anterior à data atual. |
| `email` | não | Validado quando informado. |
| `telefone` | condicional | Obrigatório no ensino superior. Opcional para escolar/fundamental/médio. Quando enviado, deve ter 9 dígitos locais e não pode ser igual a `telefone_encarregado`. |
| `telefone_encarregado` | condicional | **Alias de `encarregado_telefone`** (continua aceito). Obrigatório para escolar/fundamental/médio (um dos dois). Opcional no ensino superior. Quando enviado, deve ter 9 dígitos locais e não pode ser igual a `telefone`. |
| `encarregado_nome`, `encarregado_genero`, `encarregado_data_nascimento`, `encarregado_telefone` | condicional | **Bloco do encarregado** (seção 28.2). Obrigatórios para escolar/fundamental/médio quando o encarregado ainda não tem conta; com um encarregado já existente (mesmo telefone ou e-mail) basta o telefone. |
| `encarregado_email`, `encarregado_relacao`, `encarregado_relacao_outro` | não | E-mail do encarregado; relação (`pai`, `mae`, `irmao`, `irma`, `outro`); descrição quando a relação é `outro`. |
| `bilhete_identidade` | condicional | Obrigatório no ensino superior; para escolar/fundamental/médio é obrigatório quando o estudante usa BI próprio em vez de cédula. Deve ser único entre estudantes. |
| `passaporte` | condicional | Alternativa a `bilhete_identidade` (6 a 9 letras ou números). Nunca os dois. |
| `encarregado_bilhete_identidade` ou `encarregado_passaporte` | condicional | Documento gravado na **conta do encarregado**. Obrigatório no escolar quando a conta ainda não o tem; se a conta já o tem, pode ser omitido e um número **diferente** recebe `409`. |
| `ano_escolar_fundamental` | condicional | Ano fundamental canônico, quando aplicável. |
| `ano_escolar_medio` | condicional | Ano médio canônico, quando aplicável. |
| `curso_medio_id` | condicional | UUID de curso médio ativo da academia, quando o ano médio for informado. |
| `ano_superior` | condicional | Ano superior canônico, quando aplicável. |
| `curso_superior_id` | condicional | UUID de curso superior ativo da academia, quando o ano superior for informado. |
| `codigo_turma` | não | Código da turma ativa da mesma academia para vincular o estudante imediatamente após o cadastro. A existência, status e compatibilidade com ano/curso são validadas antes de qualquer upload ou gravação. |

**Ficheiros PDF aceitos:**

| Campo de arquivo | Regra |
| --- | --- |
| `bi_encarregado` / `passaporte_encarregado` | PDF do documento da **conta** do encarregado; só é pedido quando a conta ainda não o tem. |
| `passaporte_estudante` | Obrigatório quando `passaporte` do estudante for informado. |
| `bi_estudante` | Obrigatório no ensino superior e obrigatório no escolar quando `bilhete_identidade` do estudante for informado. |
| `cedula_estudante` | Obrigatória para estudante escolar/fundamental/médio sem BI próprio. |
| `declaracao` | PDF da declaração acadêmica. Obrigatória nos anos escolares com ano anterior quando não houver certificado substitutivo válido; exige o campo textual `declaracao_ano_academico` com o ano imediatamente anterior. |
| `declaracao_ano_academico` | Campo textual obrigatório quando `declaracao` for enviada para cumprir comprovativo acadêmico; exemplos: `1_ano_fundamental` para ingresso no `2_ano_fundamental`, `6_ano_fundamental` para ingresso no `7_ano_fundamental`, `9_ano_fundamental` para ingresso no `1_ano_medio`, `3_ano_medio` para ingresso no `1_ano_superior`. O valor também define o `tipo`, `nivel`, `ano_academico`, chave lógica e path do documento persistido. |
| `certificado_6_ano_fundamental` | Exigido como alternativa à declaração somente para `7_ano_fundamental`. |
| `certificado_9_ano_fundamental` | Exigido como alternativa à declaração somente para `1_ano_medio`. |
| `certificado_ensino_medio` | Exigido como alternativa à declaração somente para `1_ano_superior`. |
| `documento_extra_<id>` | Documento configurado e ativo pela academia para o `ano_academico` do estudante. Substitua `<id>` pelo UUID retornado em `GET /academia/documentos-extra`; envie um campo por definição aplicável. É obrigatório somente quando o catálogo o define como `obrigatorio=true`. Aceita PDF ou JPG conforme o `tipo` configurado; ver seção 24. |

Os documentos fixos devem ter `Content-Type: application/pdf`, extensão `.pdf`, assinatura `%PDF` e tamanho máximo de 10MB. Cada `documento_extra_<id>` segue o mesmo limite de 10MB, mas deve respeitar o tipo configurado: PDF (`application/pdf`, `.pdf`, assinatura `%PDF`) ou JPG (`image/jpeg` ou `image/jpg`, `.jpg`/`.jpeg`, assinatura JPEG). O cadastro direto usa a validação compartilhada de matrícula para dados comuns e documentos. Os documentos obrigatórios são validados e enviados para `{codigo_academia}/estudantes/{codigo_estudante}/documentos/` antes de qualquer gravação no ledger; somente após sucesso total dos uploads o evento `EstudanteCriadoComVinculo` é persistido com metadados normalizados em `documentos.<chave>.documento_id`, `documentos.<chave>.tipo`, `documentos.<chave>.nivel`, `documentos.<chave>.ano_academico`, `documentos.<chave>.versao`, `documentos.<chave>.path`, `documentos.<chave>.file_url` e `documentos.<chave>.download_url`. Para identificação, a chave continua sendo o tipo do arquivo (`bi_estudante`, `bi_encarregado`, `cedula_estudante`); para documentos acadêmicos, a chave segue `nivel.ano_academico.tipo`, como `medio.3_ano_medio.declaracao_3_ano_medio`. Se validação/upload falhar, nenhum estudante/vínculo é gravado; se a criação falhar após upload parcial, o backend remove o diretório definitivo do estudante para evitar ficheiros órfãos.

**Request — campos de texto principais (exemplo escolar; requer anexar os PDFs obrigatórios do quadro acima):**

```text
nome=João Silva
genero=masculino
data_nascimento=2010-05-20
telefone=923000000
telefone_encarregado=924000000
bilhete_identidade=001234567LA089
encarregado_bilhete_identidade=009876543LA089
ano_escolar_fundamental=7_ano_fundamental
codigo_turma=TURMA-A
```

**Request — multipart/form-data com documentos obrigatórios:**

```text
nome=João Silva
genero=masculino
data_nascimento=2010-05-20
telefone=923000000
telefone_encarregado=924000000
bilhete_identidade=001234567LA089
encarregado_bilhete_identidade=009876543LA089
ano_escolar_fundamental=7_ano_fundamental
bi_estudante=@./bi_estudante.pdf;type=application/pdf
bi_encarregado=@./bi_encarregado.pdf;type=application/pdf
declaracao=@./declaracao.pdf;type=application/pdf
declaracao_ano_academico=6_ano_fundamental
```

**Exemplo cURL sem documentos:**

```bash
curl -X POST https://api.exemplo.ao/academia/estudante/register \
  -H "Authorization: Bearer <jwt_academia>" \
  -F "nome=João Silva" \
  -F "genero=masculino" \
  -F "data_nascimento=2010-05-20" \
  -F "telefone=923000000" \
  -F "telefone_encarregado=924000000" \
  -F "bilhete_identidade=001234567LA089" \
  -F "encarregado_bilhete_identidade=009876543LA089" \
  -F "ano_escolar_fundamental=1_ano_fundamental"
```

**Exemplo cURL com declaração do ano anterior:**

```bash
curl -X POST https://api.exemplo.ao/academia/estudante/register \
  -H "Authorization: Bearer <jwt_academia>" \
  -F "nome=João Silva" \
  -F "genero=masculino" \
  -F "data_nascimento=2010-05-20" \
  -F "telefone=923000000" \
  -F "telefone_encarregado=924000000" \
  -F "bilhete_identidade=001234567LA089" \
  -F "encarregado_bilhete_identidade=009876543LA089" \
  -F "ano_escolar_fundamental=7_ano_fundamental" \
  -F "bi_estudante=@./bi_estudante.pdf;type=application/pdf" \
  -F "declaracao=@./declaracao.pdf;type=application/pdf" \
  -F "declaracao_ano_academico=6_ano_fundamental"
```

**Status na criação:** o cadastro cria o vínculo ativo com a academia. Por padrão, `status = "ativo"`, `status_escolar_fundamental = "em_andamento"`, `status_escolar_medio = "inativo"` e `status_superior = "inativo"`. Depois do cadastro, alterações de status acontecem somente por endpoints de acontecimentos.

**Response 201:**

```json
{
  "message": "estudante registrado com sucesso",
  "data": {
    "id": "uuid",
    "codigo_estudante": "ABC1234",
    "codigo_academia": "LDA20261",
    "status": "ativo",
    "codigo_turma": "TURMA-A",
    "turma_vinculada": true,
    "documentos": {
    },
    "credenciais": { "canal": "sms", "enviada": true }
  }
}
```

Para o nível escolar a resposta traz também `data.encarregado`: `{ id, codigo, conta_nova, credenciais? }`. Quando `conta_nova` é `true`, as credenciais do encarregado **e** as do estudante vão por SMS, as duas para o telefone do encarregado (primeiro as dele); quando o encarregado já existia, só é vinculado e recebe apenas as credenciais do estudante novo.

`data.credenciais` informa o envio do SMS com as credenciais temporárias, feito depois do commit: `{ canal: "sms", enviada: boolean, motivo?: "ambiente_nao_producao" | "provedor_nao_configurado" | "falha_envio" }`. Falha de envio nunca desfaz o cadastro; a conta fica elegível a [`POST /estudantes/:codigo/credenciais/reenviar`](#post-estudantescodigocredenciaisreenviar). No cadastro em lote assíncrono (`/register/async`) cada item envia o seu SMS dentro do worker.

Quando `codigo_turma` é informado e a vinculação pós-criação falha por uma condição concorrente rara, a resposta continua `201` porque o estudante já foi persistido, mas `data.turma_vinculada` vem `false` e `data.turma_aviso` orienta tentar novamente via `POST /academia/turma/:codigo/estudante`. Se `codigo_turma` não for informado, os campos `codigo_turma`, `turma_vinculada` e `turma_aviso` não aparecem na resposta.

**Erros:**

- `400` — `Content-Type` diferente de `multipart/form-data`
- `400` — genero inválido, data_nascimento inválida ou no futuro
- `400` — ano acadêmico em formato incorreto ou incompatível com a academia/curso
- `400` — ficheiro não PDF, sem assinatura `%PDF`, com extensão diferente de `.pdf` ou acima de 10MB
- `400` — BI do estudante igual ao BI do encarregado, ou BI do estudante já cadastrado
- `400` — turma informada está inativa/deletada ou é incompatível com ano/curso do estudante
- `422` — não há telefone móvel válido para receber as credenciais (superior: telefone do estudante; escolar: telefone do encarregado)
- `404` — `codigo_turma` informado não existe ou não pertence à academia autenticada

---


### POST /academia/estudante/register/async

Cadastra estudantes em lote. O campo `com_arquivo` é obrigatório e define o contrato da requisição. O endpoint não aceita formatos legados: JSON usa `com_arquivo: false`; `multipart/form-data` usa `com_arquivo=true`.

**Modo JSON sem arquivos (`application/json`)**

```json
{
  "com_arquivo": false,
  "estudantes": [
    {
      "nome": "João Silva",
      "genero": "masculino",
      "data_nascimento": "2010-05-20",
      "telefone_encarregado": "924000000",
      "ano_escolar_fundamental": "1_ano_fundamental",
      "codigo_turma": "TURMA-A"
    }
  ]
}
```

Neste modo a requisição retorna imediatamente `202 Accepted` e cria um job de background, igual aos demais endpoints `/async` em lote. Use `poll_url` (`GET /jobs/:id`) ou `sse_url` (`GET /jobs/stream`) para acompanhar progresso, desempenho e resultados item a item. Durante o processamento são validados somente os campos textuais pelas mesmas regras de `POST /academia/estudante/register`, sem cobrança de PDFs. Cada estudante criado fica com `status = "pendente_documentos"` e não deve ser tratado como ativo até concluir a documentação pela rota posterior. Quando um item inclui `codigo_turma`, a validação e a vinculação acontecem independentemente para aquele item, sem depender da ordem de processamento dos demais estudantes do lote, e o resultado individual pode trazer `codigo_turma`, `turma_vinculada` e `turma_aviso`. Envio de arquivos com `com_arquivo: false` ou `com_arquivo` ausente/inválido é rejeitado.

**Modo com arquivos (`multipart/form-data`)**

Campos:

- `com_arquivo=true`;
- `estudantes`: JSON array com os mesmos campos textuais, `codigo_turma` opcional por item e um `codigo_temporario` único por estudante;
- arquivos nomeados como `<codigo_temporario>.<campo_documental>`, por exemplo `tmp-1.bi_estudante` e `tmp-1.bi_encarregado`.

```bash
curl -X POST https://api.exemplo.ao/academia/estudante/register/async \
  -H "Authorization: Bearer <jwt_academia>" \
  -F 'com_arquivo=true' \
  -F 'estudantes=[{"codigo_temporario":"tmp-1","nome":"João Silva","genero":"masculino","data_nascimento":"2010-05-20","telefone_encarregado":"924000000","bilhete_identidade_encarregado":"009876543LA089","ano_escolar_fundamental":"1_ano_fundamental"}]' \
  -F 'tmp-1.bi_encarregado=@./bi_encarregado.pdf;type=application/pdf' \
  -F 'tmp-1.cedula_estudante=@./cedula.pdf;type=application/pdf'
```

Arquivos órfãos, `codigo_temporario` duplicado, campos documentais desconhecidos, documentos ausentes obrigatórios e PDFs inválidos seguem as mesmas validações documentais do cadastro singular/solicitação de matrícula.

Se os dados textuais e os PDFs forem válidos, mas o armazenamento externo falhar durante o upload dos documentos (por exemplo erro transitório do Mega, timeout ou resposta JSON incompleta), o item do lote não é perdido. O backend remove a pasta parcial do estudante, conclui o cadastro textual com `status = "pendente_documentos"` e retorna o `codigo_estudante` no item correspondente para permitir repescagem. Nesse caso, a academia deve reenviar os documentos pela rota `POST /academia/estudante/{codigo_estudante}/documentos`; o estudante não deve ser tratado como ativo até a documentação ser concluída.

**Response:** nos modos JSON sem arquivos e multipart com arquivos retorna `202 Accepted` com `{job_id, total_items, status, poll_url, sse_url}`. Os resultados de cada estudante ficam disponíveis no acompanhamento do job. Itens salvos por fallback de falha de storage contam como sucesso de cadastro, mas aparecem com `status = "pendente_documentos"` e `documentos_faltantes` no resultado do item.

### POST /academia/estudante/{codigo_estudante}/documentos

Carrega posteriormente os documentos de estudante cadastrado em lote JSON com `status = "pendente_documentos"`. Aceita apenas `multipart/form-data` com os mesmos campos de arquivo de `POST /academia/estudante/register`. A rota valida documentos com a política compartilhada de matrícula/cadastro direto, armazena em `{codigo_academia}/estudantes/{codigo_estudante}/documentos/` e só grava o evento de conclusão quando todos os documentos obrigatórios estiverem válidos.

A cobrança de Bilhete de Identidade respeita os dados textuais já cadastrados: se houver somente BI textual do encarregado, exige somente `bi_encarregado`; se houver somente BI textual do estudante, exige somente `bi_estudante`; se ambos existirem, exige ambos; outras obrigatoriedades condicionais existentes continuam aplicáveis. Estudantes ativos, inativos, inexistentes ou de outra academia são rejeitados.

```bash
curl -X POST https://api.exemplo.ao/academia/estudante/ABC1234/documentos \
  -H "Authorization: Bearer <jwt_academia>" \
  -F 'bi_encarregado=@./bi_encarregado.pdf;type=application/pdf' \
  -F 'cedula_estudante=@./cedula.pdf;type=application/pdf'
```

**Response 200:** retorna `codigo_estudante`, `status: "ativo"` e o mapa `documentos`.

---

### GET /estudantes

Lista estudantes. Retorna apenas os da academia — atuais e anteriores, conforme `vinculo` — (para academia) ou todos (para admin). Cada item traz `deve_alterar_senha` (boolean): `true` enquanto o estudante ainda usa a senha temporária (indicador de "credenciais não confirmadas").

**Proteção**: autenticado + academia ou admin

**Query Params:**

- `genero` — filtro por gênero (`masculino`, `feminino`). Aceita múltiplos valores (`?genero=masculino,feminino` ou repetindo o parâmetro).
- `status` — filtro pelo status geral do estudante (`ativo`, `inativo`, `pendente_documentos`; aceita múltiplos). Corresponde ao campo `EstudanteDTO.status`.
- `idade_min` — idade mínima (inteiro >= 0).
- `idade_max` — idade máxima (inteiro >= 0).
- `ano_escolar_fundamental` — filtro por ano do fundamental (aceita múltiplos).
- `ano_escolar_medio` — filtro por ano do médio (aceita múltiplos).
- `ano_superior` — filtro por ano superior (aceita múltiplos).
- `semestre_atual` — filtro pelo semestre sequencial atual do estudante superior (inteiro >= 1; aceita múltiplos).
- `curso_id` — filtro por UUID de curso médio ou superior usando o mesmo parâmetro para os dois vínculos (`curso_medio_id` ou `curso_superior_id`; aceita múltiplos). Alias aceito: `curso`.
- `codigo_academia` — filtro por código da academia (aceita múltiplos; disponível para admin).
- `status_escolar_fundamental` — filtro por status escolar no fundamental (`inativo`, `em_andamento`, `finalizado`; aceita múltiplos).
- `status_escolar_medio` — filtro por status escolar no médio (`inativo`, `em_andamento`, `finalizado`; aceita múltiplos).
- `status_superior` — filtro por status no superior (`inativo`, `em_andamento`, `finalizado`; aceita múltiplos).
- `turno` — filtro por turno da turma (`manha`, `tarde`, `noite`; aceita múltiplos).
- `codigo_turma` — filtra estudantes de turma(s) específica(s) via código da turma (aceita múltiplos).
- `com_turma` — booleano (`true`/`false`) para filtrar estudantes com ou sem turma.
- `limit` — quantidade máxima por página (padrão: 50, teto fixo: 100).
- `offset` — deslocamento de paginação (padrão: 0).
- `vinculo` — `atual` (vinculado agora: `ativo`/`pendente_documentos`), `anterior` (já esteve vinculado e saiu) ou `todos` (padrão: atuais e anteriores). Para academia aplica-se à própria academia; para admin, com `codigo_academia` aplica-se a essas academias e sem ele distingue vinculados de desvinculados. Valor inválido: `422`.

> Os filtros acima são **combináveis** entre si (AND), permitindo consultas compostas.
> Exemplos:
> - `GET /estudantes?status=ativo,pendente_documentos&genero=feminino&idade_min=12&idade_max=15&turno=manha`
> - `GET /estudantes?status_escolar_medio=em_andamento&codigo_turma=TURMA-10A&com_turma=true`
> - `GET /estudantes?codigo_academia=LDA20261&semestre_atual=1,2&curso_id=550e8400-e29b-41d4-a716-446655440000`

> `status = deletado` não é um valor aceito pelo filtro `status` acima, e estudantes deletados **nunca** aparecem nesta listagem, com ou sem filtros. Para consultar autodeleções de estudante (quando, motivo), use [`GET /dominis/auditoria/delecoes`](#get-dominisauditoriadelecoes).


**Request:** sem payload
**Response 200:**

```json
{
  "estudantes": [EstudanteDTO],
  "total": 50,
  "total_geral": 375,
  "tipo_usuario": "academia",
  "codigo_academia": "LDA20261",
  "nome_academia": "string",
  "limit": 50,
  "offset": 0
}
```

`total` é a quantidade de estudantes retornados na página atual. `total_geral` é a contagem total de estudantes no escopo do usuário e filtros aplicados, ignorando `limit`/`offset`. O campo `vinculo` da resposta repete o filtro aplicado (`atual`, `anterior` ou `todos`); cada item traz `vinculo` com a relação **real** do estudante com a academia consultada (`atual` ou `anterior`).

**Estudantes que já seguiram para outra academia** (apenas na listagem de uma academia): aparecem só em `vinculo=todos`/`anterior`, **sem filtros nem busca**, e com apenas `nome`, `codigo_estudante`, `vinculo` e `acesso: "reduzido"` (os demais campos vão `null`). Filtros e `busca` nunca os alcançam, para não revelar dados da academia atual.

**Erros de validação (400):**

- `com_turma` inválido (deve ser `true` ou `false`).
- `semestre_atual` inválido (deve ser inteiro >= 1).
- `status` inválido (deve ser `ativo`, `inativo` ou `pendente_documentos`).
- `curso_id` inválido (deve ser UUID).
- `idade_min` inválida.
- `idade_max` inválida.

---

### GET /consultar-estudante/:codigo

Consulta um estudante por código. Quando o estudante possui documentos, a resposta inclui `documentos` com `path`, `file_url` e `download_url`; o `download_url` é sempre uma rota autenticada do backend (`/documentos/estudantes/{codigo_estudante}/{campo}/download`) para permitir que o cliente baixe o PDF sem depender de links diretos do storage.

**Proteção**: autenticado + academia (com vínculo atual ou anterior com o estudante) ou admin

**Tipos de acesso da academia (`tipo_acesso`)**: `atual` (estudante vinculado: perfil completo) ou `anterior` (já esteve vinculado e saiu: **perfil reduzido**). O perfil reduzido traz apenas `id`, `nome`, `codigo_estudante`, `status` (sempre `"desvinculado"`) e `periodos_vinculo` (`codigo_academia`, `vinculado_em`, `desvinculado_em`, `vinculo_ativo`) **só da academia que consulta**: não revela contactos, BI, documentos, estado escolar nem a academia onde o estudante está agora. Academia que nunca teve vínculo recebe `403`.

**Path Params:**

- `codigo` — código do estudante (ex: `ABC1234`)


**Request:** sem payload
**Response 200:**

```json
{
  "estudante": {
    ... (EstudanteDTO) ...,
    "academia": {
      "codigo": "LDA20261",
      "nome": "string",
      "nivel": "escola",
      "type": "public"
    },
    "curso_medio": {
      "id": "uuid",
      "nome": "string",
      "type": "medio",
      "status": "ativo"
    },
    "curso_superior": null,
    "documentos": {
      "bi_estudante": {
        "path": "LDA20261/estudantes/ABC1234/documentos/bi_estudante_ABC1234.pdf",
        "file_url": "LDA20261/estudantes/ABC1234/documentos/bi_estudante_ABC1234.pdf",
        "download_url": "/documentos/estudantes/ABC1234/bi_estudante/download"
      }
    }
  }
}
```

**Erros:**

- `403` — estudante não pertence à academia autenticada
- `404` — estudante não encontrado

---

### Solicitações de edição de dados sensíveis

A rota genérica `PUT /estudante/dados-pessoais` foi removida. Dados civis sensíveis do estudante não possuem endpoint genérico de edição: `nome`, `bilhete_identidade`, `bilhete_identidade_encarregado` e `data_nascimento` só podem ser solicitados pelas rotas dedicadas abaixo e aplicados pela academia vinculada após aprovação documentada.

A entidade `SolicitacaoEdicaoDadoEstudante` registra `codigo_solicitacao`, `codigo_estudante`, `codigo_academia`, `campo`, `valor_atual`, `valor_solicitado`, `documento_temporario_path`, `documento_temporario_url`, `status`, `motivo_reprovacao`, `solicitado_por`, `decidido_por`, `created_at`, `updated_at` e `version`. Nas respostas GET, o backend também monta o objeto derivado `documento`, com metadados e rota autenticada de download, para o cliente ler/baixar o PDF sem usar links diretos do storage. Existe no máximo uma solicitação `pendente` por estudante e campo.

Eventos gravados no ledger seguro para este fluxo:

- `SolicitacaoEdicaoDadoEstudanteCriada`
- `SolicitacaoEdicaoDadoEstudanteAprovada`
- `SolicitacaoEdicaoDadoEstudanteReprovada`
- `NomeEstudanteAlteradoPorSolicitacao`
- `BilheteIdentidadeEstudanteAlteradoPorSolicitacao`
- `BilheteIdentidadeEncarregadoAlteradoPorSolicitacao`
- `DataNascimentoEstudanteAlteradaPorSolicitacao`
- `TelefoneEncarregadoAlterado`

**Regras documentais comuns às solicitações:** o campo `documento` é obrigatório, deve ser PDF (`Content-Type: application/pdf`, extensão `.pdf`, assinatura `%PDF`) e ter no máximo 10MB por arquivo. O arquivo é salvo temporariamente em `{codigo_academia}/estudantes/{codigo_estudante}/edicoes_dados_pendentes/{campo}_{codigo_solicitacao}.pdf` e é removido depois de aprovação ou reprovação. Não há aliases, wrappers ou endpoint genérico que aceite `campo` arbitrário.

---

#### PUT /estudante/encarregado/telefone — removida

Removida na versão 4.0.0. O telefone do encarregado pertence à **conta do encarregado**: ele o altera em `PUT /me/telefone`, ou a academia (ou o secretário com `estudantes.dados`) troca o encarregado do estudante em [`PUT /academia/estudante/:codigo/encarregado`](#283-put-academiaestudantecodigoencarregado).

---

#### GET /estudante/solicitacoes-edicao

Lista as solicitações de edição de dados sensíveis criadas pelo estudante autenticado.

Cada item retornado inclui `documento`, no mesmo formato dos documentos de matrícula, com `path`, `file_url` e `download_url` para que o estudante possa abrir/baixar o PDF pelo backend. No escopo do estudante, o `download_url` aponta para `/estudante/solicitacoes-edicao/{codigo_solicitacao}/documento/download`.

**Proteção**: autenticado + estudante

**Query Params:**

- `status` — filtro opcional por `pendente`, `aprovada` ou `reprovada`
- `campo` — filtro opcional por `nome`, `bilhete_identidade`, `passaporte` ou `data_nascimento`
- `limit` — quantidade máxima por página (padrão 50, teto 100)
- `offset` — deslocamento da paginação (padrão 0)

**Request:** sem payload

**Response 200:**

```json
{
  "solicitacoes": [
    {
      "codigo_solicitacao": "SED12345678",
      "codigo_estudante": "EST12345678",
      "codigo_academia": "ACA12345678",
      "campo": "nome",
      "valor_atual": "Nome Atual",
      "valor_solicitado": "Nome Corrigido",
      "documento_temporario_path": "ACA12345678/estudantes/EST12345678/edicoes_dados_pendentes/nome_SED12345678.pdf",
      "documento_temporario_url": "string",
      "documento": {
        "tipo": "documento",
        "path": "ACA12345678/estudantes/EST12345678/edicoes_dados_pendentes/nome_SED12345678.pdf",
        "file_url": "string",
        "download_url": "/estudante/solicitacoes-edicao/SED12345678/documento/download"
      },
      "status": "pendente",
      "motivo_reprovacao": null,
      "solicitado_por": "EST12345678",
      "decidido_por": null,
      "created_at": "2026-07-24T00:00:00Z",
      "updated_at": "2026-07-24T00:00:00Z",
      "version": 1
    }
  ],
  "limit": 50,
  "offset": 0,
  "total": 1
}
```

**Regras de negócio:** a listagem nunca aceita seletor de outro estudante; o escopo é sempre o estudante autenticado.

---

#### POST /estudante/solicitacoes-edicao/nome

Cria solicitação documentada para alterar o nome do estudante autenticado.

**Proteção**: autenticado + estudante

**Request:** `multipart/form-data`

- `novo_valor` — nome pretendido, obrigatório, com trim e tamanho compatível com o padrão de nomes do sistema
- `documento` — PDF comprovativo obrigatório

**Response 201:**

```json
{
  "message": "solicitação criada com sucesso",
  "codigo_solicitacao": "SED12345678",
  "campo": "nome",
  "status": "pendente"
}
```

**Regras de negócio:** rejeita estudante sem academia vinculada, valor igual ao vigente e segunda solicitação pendente ou concorrente para `nome` com `409`. O payload não pode escolher estudante, academia ou campo diferente da rota.

---

#### POST /estudante/solicitacoes-edicao/bilhete-identidade

Cria solicitação documentada para alterar o bilhete de identidade do estudante autenticado.

**Proteção**: autenticado + estudante

**Request:** `multipart/form-data`

- `novo_valor` — novo `bilhete_identidade`, obrigatório e validado pelo validador atual de BI/NIF/identificadores aplicável ao estudante
- `documento` — PDF comprovativo obrigatório

**Response 201:** igual ao de criação, com `campo = "bilhete_identidade"`.

**Regras de negócio:** rejeita valor igual ao vigente, BI já usado por outro estudante, estudante sem academia vinculada, documento inválido e segunda solicitação pendente ou concorrente para o campo com `409`.

---

#### POST /estudante/solicitacoes-edicao/passaporte

`multipart/form-data` com `novo_valor` e `documento` (PDF), como a solicitação de BI. Passar a usar passaporte é recusado se a academia atual o desativou. Estudante **sem academia** usa `PUT /estudante/passaporte` (multipart `passaporte` + `documento`); `PUT /estudante/bilhete-identidade` aceita multipart para voltar do passaporte ao BI.

**Regras de negócio:** rejeita valor igual ao vigente, estudante sem academia vinculada, documento inválido e segunda solicitação pendente ou concorrente para o campo com `409`.

---

#### POST /estudante/solicitacoes-edicao/data-nascimento

Cria solicitação documentada para alterar a data de nascimento do estudante autenticado.

**Proteção**: autenticado + estudante

**Request:** `multipart/form-data`

- `novo_valor` — nova data no formato `YYYY-MM-DD`, obrigatória e validada pelas regras atuais de idade/coerência temporal
- `documento` — PDF comprovativo obrigatório

**Response 201:** igual ao de criação, com `campo = "data_nascimento"`.

**Regras de negócio:** rejeita data igual à vigente, formato inválido, estudante sem academia vinculada, documento inválido e segunda solicitação pendente ou concorrente para o campo com `409`.

---

### Endpoints de acontecimentos que alteram status do estudante

Os status do estudante não devem ser editados diretamente por payloads genéricos. Nesta API, eles são derivados de acontecimentos reais do domínio acadêmico e gravados no ledger do estudante, preservando auditoria, hash chain e histórico acadêmico. Use estas rotas quando a academia precisar registrar um fato operacional que altera a situação do vínculo ou da etapa acadêmica do estudante.

**Proteção de todas as rotas deste escopo:** autenticado + academia + academia ativa. O estudante informado em `:codigo` precisa existir e pertencer à academia autenticada; caso contrário, a API retorna erro de permissão ou de não encontrado.

**Regras gerais do escopo:**

- Cada operação registra um evento de domínio no ledger do estudante, com o usuário academia que executou a ação e o IP da requisição.
- Interrupções, desvinculações e reintegrações não apagam notas, faltas, avaliações, turmas, documentos ou demais registros históricos.
- `motivo` é obrigatório para interrupção, desvinculação e revinculação, e não pode ser vazio.
- `curso_id`, `curso_medio_id` e `curso_superior_id`, quando enviados, precisam ser UUIDs válidos de cursos existentes e do tipo correto (`medio` ou `superior`).
- Os anos escolares aceitos são validados pelo backend: fundamental usa `1_ano_fundamental` até `9_ano_fundamental`; médio usa o formato numérico `[n]_ano_medio`, como `1_ano_medio`.

#### Fluxo de solicitações para interrupção, desvinculação e revinculação

As operações sensíveis de status acadêmico exigem participação explícita do estudante. O estudante cria uma solicitação autenticada e a academia apenas decide uma solicitação pendente válida; a aprovação é o único momento em que eventos de alteração de status são gravados. Não há suporte legado para as rotas de matrícula de etapa, interrupção por nível ou trancamento superior porque o banco está vazio.

##### `GET /estudante/solicitacoes`

Lista as solicitações de status acadêmico criadas pelo estudante autenticado, permitindo acompanhar pedidos pendentes, aprovados ou reprovados.

**Autorização:** estudante autenticado.

**Response 200:**

```json
{
  "solicitacoes": [
    {
      "codigo_solicitacao": "SSA12345678",
      "codigo_estudante": "EST12345678",
      "codigo_academia": "ACA12345678",
      "tipo": "interrupcao",
      "status": "pendente",
      "motivo": "mudança temporária de cidade",
      "tipo_ensino": "fundamental",
      "motivo_reprovacao": null,
      "observacao_academia": null,
      "created_at": "2026-07-20T00:00:00Z",
      "updated_at": "2026-07-20T00:00:00Z",
      "decidida_at": null
    }
  ],
  "total": 1
}
```

##### `POST /estudante/solicitacoes-status/interrupcao`

Cria uma solicitação para interromper o percurso acadêmico atualmente em andamento do estudante autenticado na academia à qual ele está vinculado.

**Autorização:** estudante autenticado.

**Body:**

```json
{
  "motivo": "mudança temporária de cidade"
}
```

**Regras:**

- `motivo` é obrigatório e não pode ficar vazio após `trim`.
- A academia da solicitação é a academia atual do estudante.
- Só pode existir uma solicitação pendente de `interrupcao` para o mesmo estudante na mesma academia.
- A solicitação não altera status acadêmico por si só; o evento de interrupção só é emitido quando a academia aprova.

**Response 201:**

```json
{
  "message": "solicitação criada com sucesso",
  "codigo_solicitacao": "SSA12345678",
  "status": "pendente"
}
```

##### `POST /estudante/solicitacoes-status/desvinculacao`

Cria uma solicitação para desvincular o estudante autenticado da academia atual.

**Autorização:** estudante autenticado.

**Body:**

```json
{
  "motivo": "transferência solicitada pelo estudante"
}
```

**Regras:**

- `motivo` é obrigatório e não pode ficar vazio após `trim`.
- A academia da solicitação é a academia atual do estudante.
- Só pode existir uma solicitação pendente de `desvinculacao` para o mesmo estudante na mesma academia.
- A solicitação não desvincula o estudante; `EstudanteDesvinculadoDaAcademia` só é gravado na aprovação pela academia.

**Response 201:**

```json
{
  "message": "solicitação criada com sucesso",
  "codigo_solicitacao": "SSA12345678",
  "status": "pendente"
}
```

##### `POST /estudante/solicitacoes-status/revinculacao/:codigo_academia`

Cria uma solicitação para revincular o estudante autenticado à academia indicada em `:codigo_academia`.

**Autorização:** estudante autenticado.

**Path params:**

| Campo | Tipo | Obrigatório | Descrição |
|---|---:|:---:|---|
| `codigo_academia` | string | sim | Código público da academia que deverá decidir o pedido de retorno. |

**Body:**

```json
{
  "motivo": "retorno à instituição anterior",
  "tipo_ensino": "fundamental",
  "curso_medio_id": null,
  "curso_superior_id": null
}
```

**Regras:**

- `motivo` é obrigatório e não pode ficar vazio após `trim`.
- `tipo_ensino`, quando necessário para a retomada, deve ser `fundamental`, `medio` ou `superior`.
- Para médio, `curso_medio_id` pode indicar novo curso pretendido; se omitido, a aprovação deve reutilizar o curso médio anterior válido naquela academia.
- Para superior, `curso_superior_id` pode indicar novo curso pretendido; se omitido, a aprovação deve reutilizar o curso superior anterior válido naquela academia.
- Só pode existir uma solicitação pendente de `revinculacao` para o mesmo estudante na mesma academia.
- A solicitação não reativa o estudante; `EstudanteReintegrado` só é gravado na aprovação pela academia.

**Response 201:**

```json
{
  "message": "solicitação criada com sucesso",
  "codigo_solicitacao": "SSA12345678",
  "status": "pendente"
}
```

##### `GET /academia/solicitacoes`

Lista solicitações de status acadêmico recebidas pela academia autenticada. Administradores também podem consultar as solicitações de uma academia informando `codigo_academia` na query string.

**Autorização:** academia autenticada e ativa, ou administrador autenticado.

**Query params:**

| Campo | Tipo | Obrigatório | Descrição |
|---|---:|:---:|---|
| `codigo_academia` | string | somente admin | Código público da academia consultada pelo administrador. Academias autenticadas ignoram este parâmetro e sempre consultam a própria academia. |

**Response 200:**

```json
{
  "solicitacoes": [
    {
      "codigo_solicitacao": "SSA12345678",
      "codigo_estudante": "EST12345678",
      "codigo_academia": "ACA12345678",
      "tipo": "interrupcao",
      "status": "pendente",
      "motivo": "mudança temporária de cidade",
      "tipo_ensino": "fundamental",
      "motivo_reprovacao": null,
      "observacao_academia": null,
      "created_at": "2026-07-20T00:00:00Z",
      "updated_at": "2026-07-20T00:00:00Z",
      "decidida_at": null
    }
  ],
  "total": 1
}
```

##### `POST /academia/estudante/:codigo/interromper/percurso-academico`

Aprova uma solicitação pendente de interrupção de percurso acadêmico do estudante indicado em `:codigo`.

**Autorização:** academia autenticada e ativa.

**Path params:**

| Campo | Tipo | Obrigatório | Descrição |
|---|---:|:---:|---|
| `codigo` | string | sim | Código do estudante vinculado à academia e dono da solicitação. |

**Body:**

```json
{
  "solicitacao_id": "SSA12345678",
  "observacao_academia": "documentação conferida"
}
```

**Regras:**

- `solicitacao_id` é obrigatório e deve apontar para uma solicitação `interrupcao` pendente.
- A solicitação deve pertencer à academia autenticada e ao estudante informado na rota.
- Deve existir exatamente uma etapa acadêmica em andamento.
- A academia não altera o `motivo` original do estudante; `observacao_academia` é campo separado.
- Na aprovação, o backend identifica a etapa em andamento e emite `FundamentalInterrompido`, `MedioInterrompido` ou `SuperiorInterrompido`, incluindo referência da solicitação aprovada.

**Response 200:**

```json
{
  "message": "solicitação aprovada",
  "codigo_solicitacao": "SSA12345678"
}
```

##### `POST /academia/estudante/:codigo/interromper/percurso-academico/reprovar`

Reprova uma solicitação pendente de interrupção sem alterar o status acadêmico do estudante.

**Autorização:** academia autenticada e ativa.

**Body:**

```json
{
  "solicitacao_id": "SSA12345678",
  "motivo_reprovacao": "documentação insuficiente"
}
```

**Regras:**

- `solicitacao_id` e `motivo_reprovacao` são obrigatórios.
- A solicitação deve estar `pendente`, pertencer à academia autenticada e ao estudante informado na rota.
- A reprovação é terminal e não grava evento de alteração de status acadêmico.

**Response 200:**

```json
{
  "message": "solicitação reprovada"
}
```

##### `POST /academia/estudante/:codigo/desvincular`

Aprova uma solicitação pendente de desvinculação do estudante indicado em `:codigo`.

**Autorização:** academia autenticada e ativa.

**Body:**

```json
{
  "solicitacao_id": "SSA12345678",
  "observacao_academia": "pedido validado"
}
```

**Regras:**

- `solicitacao_id` é obrigatório e deve apontar para uma solicitação `desvinculacao` pendente.
- A solicitação deve pertencer à academia autenticada e ao estudante informado na rota.
- A academia não consegue desvincular sem solicitação pendente válida.
- A aprovação grava `EstudanteDesvinculadoDaAcademia`, preserva histórico acadêmico e define `status = "inativo"`.
- O evento registra o nível acadêmico calculado no momento da saída e a referência da solicitação aprovada.

**Response 200:**

```json
{
  "message": "solicitação aprovada",
  "codigo_solicitacao": "SSA12345678"
}
```

##### `POST /academia/estudante/:codigo/desvincular/reprovar`

Reprova uma solicitação pendente de desvinculação sem alterar vínculo ou status geral do estudante.

**Autorização:** academia autenticada e ativa.

**Body:**

```json
{
  "solicitacao_id": "SSA12345678",
  "motivo_reprovacao": "pedido não atende às regras internas"
}
```

**Regras:**

- `solicitacao_id` e `motivo_reprovacao` são obrigatórios.
- A solicitação deve estar `pendente`, pertencer à academia autenticada e ao estudante informado na rota.
- A reprovação é terminal e não grava `EstudanteDesvinculadoDaAcademia`.

**Response 200:**

```json
{
  "message": "solicitação reprovada"
}
```

##### `POST /academia/estudante/:codigo/revincular`

Aprova uma solicitação pendente de revinculação do estudante indicado em `:codigo`.

**Autorização:** academia autenticada e ativa.

**Body:**

```json
{
  "solicitacao_id": "SSA12345678",
  "observacao_academia": "retorno autorizado"
}
```

**Regras:**

- `solicitacao_id` é obrigatório e deve apontar para uma solicitação `revinculacao` pendente.
- A solicitação deve pertencer à academia autenticada e ao estudante informado na rota.
- A academia não consegue revincular sem solicitação pendente válida.
- Apenas estudante `inativo` por desvinculação pode ser revinculado.
- A aprovação grava `EstudanteReintegrado`, define `status = "ativo"` e reativa a etapa indicada/derivada.
- A retomada deve usar a última posição acadêmica do estudante naquela mesma academia: nível, ano fundamental, ano médio, curso médio, ano superior, semestre atual e curso superior conforme aplicável.
- No fundamental, a aprovação é bloqueada quando houver progressão posterior em outra academia; o retorno só é permitido no mesmo ano do Ensino Primário e Iº Ciclo da desvinculação.
- No médio e no superior, cursos informados precisam existir, estar ativos, pertencer à academia e ter tipo compatível; se omitidos, a aprovação reutiliza o curso anterior válido daquela academia.
- O evento final inclui referência da solicitação aprovada e snapshot da posição acadêmica retomada.

**Response 200:**

```json
{
  "message": "solicitação aprovada",
  "codigo_solicitacao": "SSA12345678"
}
```

##### `POST /academia/estudante/:codigo/revincular/reprovar`

Reprova uma solicitação pendente de revinculação sem reativar o estudante.

**Autorização:** academia autenticada e ativa.

**Body:**

```json
{
  "solicitacao_id": "SSA12345678",
  "motivo_reprovacao": "retorno não autorizado neste período"
}
```

**Regras:**

- `solicitacao_id` e `motivo_reprovacao` são obrigatórios.
- A solicitação deve estar `pendente`, pertencer à academia autenticada e ao estudante informado na rota.
- A reprovação é terminal e não grava `EstudanteReintegrado`.

**Response 200:**

```json
{
  "message": "solicitação reprovada"
}
```

### 8.3 Autodeleção de conta

#### `DELETE /estudante/conta`

Deleção lógica e auditável da própria conta do estudante autenticado (padrão de event sourcing, igual ao usado por Academia). Grava o evento `EstudanteDeletado` no ledger e marca a projeção como `status = "deletado"`; notas, faltas e avaliações já lançadas permanecem intactas e consultáveis. Após a deleção, o e-mail, o bilhete de identidade e o telefone do estudante deixam de bloquear novos cadastros (índices únicos passam a ignorar contas deletadas) — `codigo_estudante` permanece reservado permanentemente, por ser usado como chave em notas/faltas.

Só o próprio estudante pode deletar a própria conta — não há um caminho para um admin ou uma academia deletar a conta de um estudante por ele.

**Proteção**: autenticado + estudante (self-service; o alvo é sempre o próprio `user_id` do token, não há parâmetro de ID)

**Pré-condição:** o estudante **não pode estar vinculado a nenhuma academia no momento** (`status` diferente de `inativo`). "Vinculado" aqui é sempre o campo `status` (`ativo` ou `pendente_documentos`) — nunca `codigo_academia`, que permanece preenchido no estudante mesmo depois de uma desvinculação aprovada, só para fins históricos. Quem ainda está vinculado precisa primeiro solicitar e ter aprovada a desvinculação (`POST /estudante/solicitacoes-status/desvinculacao`, seção acima) antes de poder deletar a conta.

**Request:**

```json
{
  "motivo": "string"  // obrigatório
}
```

**Response 200:**

```json
{
  "message": "conta deletada com sucesso",
  "codigo_estudante": "EST0001234"
}
```

**Erros:**

- `400` — motivo ausente/vazio; ou estudante ainda vinculado a uma academia
- `404` — estudante não encontrado
- `500` — falha ao persistir o evento auditável

---

## 9. Solicitação de Matrícula (removida)

A matrícula pública (solicitação de matrícula feita pelo próprio estudante) foi removida (Plano de Atualizações, Parte 1). O estudante passa a ser cadastrado apenas pela academia, em `POST /academia/estudante/register` (e no cadastro em lote). As rotas abaixo deixaram de existir e respondem `404`:

- `POST /solicitacao-matricula`, `GET /solicitacao-matricula/busca`, `GET /solicitacao-matricula/:codigo/status`, `POST /solicitacao-matricula/:codigo/pagamento-matricula`
- `GET /solicitacoes-matricula`, `GET /dominis/solicitacoes-matricula`, `GET /academia/solicitacoes-matricula`, `GET /academia/solicitacao-matricula/:codigo`
- `PUT /academia/solicitacao-matricula/:codigo/aprovar`, `.../reprovar`, `.../cancelar`
- `GET /documentos/solicitacoes-matricula/:codigo/:campo/download` e `GET /academia/documentos/solicitacoes-matricula/:codigo/:campo/download`
- `GET /academia/documento/:codigo_academia/documentos-extra` (listagem pública do catálogo de documentos extra, que só existia para a tela pública de matrícula; a academia autenticada continua usando `GET /academia/documentos-extra`)
- `POST`, `PUT`, `GET` e `DELETE /financeiro/matriculas/configuracoes` (taxa de matrícula; ver 19.21, 19.22 e 19.26)

As solicitações de edição de dados do estudante, de alteração de NIF da academia e de serviço extra não foram afetadas.

---

## 10. Cursos

Cursos são cadastros próprios da academia e são a fonte de verdade para vínculo de estudantes, matérias, turmas e regras acadêmicas. Cursos médios existem para escolas de nível `medio` ou `misto`; em escolas mistas, eles representam o domínio do ensino médio, enquanto os anos do fundamental permanecem configurados na própria academia. Cursos superiores existem apenas para academias de nível `superior`. IDs são UUIDs e o tipo do curso é imutável.

### 10.1 `GET /academia/cursos`

Lista cursos de uma academia.

**Proteção:** pública com autenticação opcional.

**Query params:**

| Parâmetro | Tipo | Obrigatório | Observações |
| --- | --- | --- | --- |
| `codigo_academia` | string | sim para público/admin; não para academia autenticada | Ignorado para academia autenticada, que sempre usa a própria academia. |

**Exemplo de request:**

```http
GET /academia/cursos?codigo_academia=ACAD001 HTTP/1.1
```

**Response 200:**

```json
{
  "cursos": [CursoDTO],
  "total": 2
}
```

**Regras de negócio:** valida que a academia consultada existe quando o código é recebido por query. Academias autenticadas não podem listar cursos de outra academia por query string.

### 10.2 `GET /academia/curso/:id`

Consulta um curso pelo UUID.

**Proteção:** pública com autenticação opcional.

**Path params:**

| Parâmetro | Tipo | Obrigatório | Observações |
| --- | --- | --- | --- |
| `id` | UUID | sim | Identificador do curso. |

**Exemplo de request:**

```http
GET /academia/curso/7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55 HTTP/1.1
```

**Response 200:** `CursoDTO`.

**Regras de negócio:** academia autenticada só pode consultar curso da própria academia. Admin/público consultam pelo UUID existente; UUID inválido retorna erro de validação e curso inexistente retorna `404`.

### 10.3 `POST /academia/curso`

Cria um curso da academia autenticada.

**Proteção:** academia ativa.

**Request body:**

| Campo | Tipo | Obrigatório | Observações |
| --- | --- | --- | --- |
| `nome` | string | sim | Nome cadastral do curso. |
| `modelo` | enum | sim apenas para escola `medio` ou `misto` | Aceita `liceu` ou `tecnico`; proibido em academia `superior`. |
| `quantidade_semestres` | inteiro | sim apenas para academia `superior` | Define os períodos/semestres derivados; proibido em curso `medio`. |

**Request body — curso médio:**

```json
{
  "nome": "Ciências Físicas e Biológicas",
  "modelo": "liceu"
}
```

**Request body — curso superior:**

```json
{
  "nome": "Engenharia Informática",
  "quantidade_semestres": 8
}
```

**Exemplo de request — curso superior:**

```http
POST /academia/curso HTTP/1.1
Authorization: Bearer <token>
Content-Type: application/json

{
  "nome": "Engenharia Informática",
  "quantidade_semestres": 8
}
```

**Regras de negócio:**

- `nome` é obrigatório.
- O tipo é inferido da academia: escola `medio` ou `misto` cria curso `medio`; academia `superior` cria curso `superior`; outros níveis não criam cursos. Em uma escola `misto`, o curso médio não substitui os anos acadêmicos fundamentais configurados na academia.
- Curso médio exige `modelo` (`liceu` ou `tecnico`), rejeita `anos_academicos` e deriva anos fixos do modelo.
- Curso superior exige quantidade/períodos válidos, rejeita `modelo` e deriva `anos_academicos` a partir dos semestres/períodos.
- A academia deve estar `ativo`.
- Grava o curso na tabela de cursos e a auditoria da academia (`CursoCriado`) na mesma transação; não passa pelo ledger.

**Response 201:**

```json
{
  "message": "curso criado com sucesso",
  "data": {
    "id": "uuid-do-curso",
    "nome": "Engenharia Informática",
    "type": "superior",
    "anos_academicos": ["1_ano_superior", "2_ano_superior", "3_ano_superior", "4_ano_superior"],
    "periodos": ["1_semestre", "2_semestre", "3_semestre", "4_semestre", "5_semestre", "6_semestre", "7_semestre", "8_semestre"]
  }
}
```

### 10.4 `PUT /academia/curso/:id/ativar`

Ativa curso inativo da própria academia.

**Proteção:** academia ativa.

**Request body:** vazio; não envie campos.

**Exemplo de request:**

```http
PUT /academia/curso/7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55/ativar HTTP/1.1
Authorization: Bearer <token>
```

**Regras de negócio:** o `id` deve ser UUID válido, o curso deve existir e pertencer à academia autenticada. A transição é delegada ao aggregate `Curso`, que rejeita estados incompatíveis e grava `CursoAtivado`.

**Response 200:**

```json
{
  "message": "curso ativado com sucesso",
  "nome": "Engenharia Informática"
}
```

### 10.5 `PUT /academia/curso/:id/desativar`

Desativa curso da própria academia.

**Proteção:** academia ativa.

**Request body:** vazio; não envie campos.

**Exemplo de request:**

```http
PUT /academia/curso/7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55/desativar HTTP/1.1
Authorization: Bearer <token>
```

**Regras de negócio:** o curso deve existir, pertencer à academia e estar em estado compatível. A transição grava `CursoDesativado`; validações adicionais do aggregate impedem operações inválidas.

**Response 200:**

```json
{
  "message": "curso desativado com sucesso",
  "nome": "Engenharia Informática"
}
```

### 10.6 `PUT /academia/curso/:id/dados`

Atualiza dados cadastrais editáveis de um curso.

**Proteção:** academia ativa.

**Request body:**

| Campo | Tipo | Obrigatório | Observações |
| --- | --- | --- | --- |
| `nome` | string | sim | Novo nome cadastral do curso. |

```json
{
  "nome": "Engenharia Informática e Computadores"
}
```

**Exemplo de request:**

```http
PUT /academia/curso/7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55/dados HTTP/1.1
Authorization: Bearer <token>
Content-Type: application/json

{
  "nome": "Engenharia Informática e Computadores"
}
```

**Regras de negócio:**

- O curso deve existir e pertencer à academia autenticada.
- `type` é imutável.
- Esta rota altera apenas dados cadastrais; rejeita `anos_academicos`, `periodos`, `semestres`, `quantidade_semestres`, `anos`, `materias_chave` e `modelo`.
- Quando houver alteração que remova anos/períodos em fluxos internos compatíveis, a remoção é bloqueada se existirem estudantes ativos nesses anos/semestres.
- Grava `CursoDadosAtualizados` com auditoria.

**Response 200:**

```json
{
  "message": "curso atualizado com sucesso",
  "nome": "Engenharia Informática e Computadores",
  "type": "superior",
  "anos_academicos": ["1_ano_superior"],
  "periodos": ["1_semestre", "2_semestre"]
}
```

### 10.7 `DELETE /academia/curso/:id`

Remove logicamente um curso.

**Proteção:** academia ativa.

**Request body:**

| Campo | Tipo | Obrigatório | Observações |
| --- | --- | --- | --- |
| `motivo` | string | não | Justificativa de auditoria para a deleção lógica. |

```json
{
  "motivo": "curso substituído por nova matriz curricular"
}
```

**Exemplo de request:**

```http
DELETE /academia/curso/7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55 HTTP/1.1
Authorization: Bearer <token>
Content-Type: application/json

{
  "motivo": "curso substituído por nova matriz curricular"
}
```

**Regras de negócio:**

- O curso deve pertencer à academia autenticada e estar inativo; curso ativo deve ser desativado antes da deleção.
- Não pode haver estudantes matriculados no curso.
- Não pode haver matérias ativas vinculadas ao curso.
- Matérias inativas/deletáveis e turmas inativas, sem estudantes, podem ser deletadas em cascata antes da deleção do curso.
- Turma ativa ou turma ainda com estudantes bloqueia a operação.
- As turmas inativas e sem estudantes são validadas antes de qualquer gravação; depois, o curso e as matérias inativas dele são deletados **numa só transação**, cada um com a sua auditoria (`CursoDeletado`, `MateriaDeletada`). Se algo falhar, curso e matérias ficam como estavam; as turmas já deletadas continuam deletadas e uma nova tentativa segue de onde parou.

**Response 200:**

```json
{
  "message": "curso deletado com sucesso",
  "curso_id": "uuid-do-curso",
  "nome": "Engenharia Informática",
  "materias_deletadas": ["Algoritmos"],
  "turmas_deletadas": ["INF-1A"],
  "auditavel": true
}
```

### 10.8 `POST /academia/curso/async`

Cria cursos em lote por job assíncrono.

**Proteção:** academia ativa.

**Request body:** array JSON não vazio com até `200` itens, cada item com o mesmo payload aceito por `POST /academia/curso`.

```json
[
  {
    "nome": "Engenharia Informática",
    "quantidade_semestres": 8
  },
  {
    "nome": "Gestão",
    "quantidade_semestres": 6
  }
]
```

**Response 202:**

```json
{
  "message": "job criado com sucesso — use GET /jobs/:id ou GET /jobs/stream para acompanhar o progresso",
  "job_id": "uuid-do-job",
  "total_items": 2,
  "status": "pending",
  "poll_url": "/jobs/uuid-do-job",
  "sse_url": "/jobs/stream"
}
```

**Regras de negócio:** o body deve ser array JSON não vazio. Cada item é processado pelo mesmo conjunto de regras da criação unitária; sucessos e falhas são reportados nos resultados do job.

### 10.9 `PUT /academia/curso/ativar/async`

Ativa cursos em lote.

**Proteção:** academia ativa.

**Request body:** array JSON não vazio com até `500` itens; cada item deve identificar o curso por `id`.

```json
[
  { "id": "7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55" },
  { "id": "219d26c0-14b2-46a0-8f4f-ea4e07da2e36" }
]
```

**Response 202:** envelope assíncrono de `10.8`.

**Regras de negócio:** cada item segue as regras de `PUT /academia/curso/:id/ativar` e fica auditável no job.

### 10.10 `PUT /academia/curso/desativar/async`

Desativa cursos em lote.

**Proteção:** academia ativa.

**Request body:** array JSON não vazio com até `500` itens; cada item deve identificar o curso por `id`.

```json
[
  { "id": "7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55" },
  { "id": "219d26c0-14b2-46a0-8f4f-ea4e07da2e36" }
]
```

**Response 202:** envelope assíncrono de `10.8`.

**Regras de negócio:** cada item segue as regras de `PUT /academia/curso/:id/desativar`.

### 10.11 `PUT /academia/curso/dados/async`

Atualiza dados cadastrais de cursos em lote.

**Proteção:** academia ativa.

**Request body:** array JSON não vazio com até `500` itens; cada item deve identificar o curso e os campos de dados aceitos pela rota unitária.

```json
[
  {
    "id": "7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55",
    "nome": "Engenharia Informática e Computadores"
  }
]
```

**Response 202:** envelope assíncrono de `10.8`.

**Regras de negócio:** cada item segue as regras de `PUT /academia/curso/:id/dados`; campos acadêmicos proibidos continuam proibidos no lote.

### 10.12 `DELETE /academia/curso/async`

Remove cursos em lote por job assíncrono.

**Proteção:** academia ativa.

**Request body:** array JSON não vazio com até `500` itens; cada item deve identificar o curso por `id` e pode informar `motivo`.

```json
[
  {
    "id": "7f2f4d0e-6e2a-4c39-b7dd-12b63d9d5d55",
    "motivo": "curso substituído por nova matriz curricular"
  }
]
```

**Response 202:** envelope assíncrono de `10.8`.

**Regras de negócio:** cada item segue as regras de `DELETE /academia/curso/:id`, incluindo exigência de curso inativo, ausência de estudantes e bloqueios por matérias/turmas ativas.

---

## 11. Matérias

### Processos de negócio — Matérias

Matérias pertencem sempre a uma academia e são a base para notas, faltas, turmas e avaliações finais. Em academias escolares, o tipo é inferido pelo `nivel_escolar`; academias mistas devem informar `type` como `fundamental` ou `medio`; academias superiores criam apenas matérias `superior`, vinculadas a curso superior e a um `periodo` acadêmico. Uma matéria do médio pode declarar mais de um ano acadêmico em `anos_academicos`, mas o backend bloqueia `4_ano_medio` para matérias convencionais do médio. Campos de pendência (`pendencia_permitida` e `pendencia_nivel_conclusao`) são exclusivos do superior.

Todas as escritas exigem autenticação de academia ativa. Consultas de academia usam a própria instituição; admins podem consultar uma academia específica quando a rota aceitar `codigo_academia`. IDs de matéria são UUIDs.

### `GET /academia/materias`

Lista as matérias da academia alvo.

**Proteção:** academia ativa ou admin autenticado.

**Query params:**

- `codigo_academia` — obrigatório para admin; ignorado/derivado da sessão para academia.

**Response 200:**

```json
{
  "materias": [
    {
      "id": "uuid-da-materia",
      "nome": "Matemática",
      "type": "medio",
      "status": "ativa",
      "codigo_academia": "ACAD001",
      "anos_academicos": ["1_ano_medio", "2_ano_medio"],
      "curso_id": "uuid-do-curso",
      "periodo": null,
      "pendencia_permitida": null,
      "pendencia_nivel_conclusao": null
    }
  ],
  "total": 1
}
```

**Erros comuns:** `400` quando admin não informa `codigo_academia`; `403` quando a academia tenta consultar dados fora do próprio escopo; `500` para falha de projeção.

### `GET /academia/materia/:id`

Consulta uma matéria específica pelo UUID.

**Proteção:** academia ativa ou admin autenticado.

**Path params:**

- `id` — UUID da matéria.

**Query params:**

- `codigo_academia` — usado por admin para delimitar o escopo quando necessário.

**Response 200:** retorna o DTO completo da matéria, com os mesmos campos da listagem.

**Erros comuns:** `400` para UUID inválido; `404` quando a matéria não existe; `403` quando a matéria não pertence à academia autenticada.

### `POST /academia/materia`

Cria uma matéria disciplinar no escopo da academia autenticada.

**Proteção:** academia ativa.

**Request — fundamental/médio:**

```json
{
  "nome": "Matemática",
  "type": "medio",
  "anos_academicos": ["1_ano_medio", "2_ano_medio"],
  "curso_id": "uuid-do-curso-medio"
}
```

**Request — superior:**

```json
{
  "nome": "Algoritmos",
  "curso_id": "uuid-do-curso-superior",
  "anos_academicos": ["1_ano_superior"],
  "periodo": "1_semestre",
  "pendencia_permitida": true,
  "pendencia_nivel_conclusao": "2_semestre"
}
```

**Regras de validação:**

- `nome` e `anos_academicos` são obrigatórios.
- Matérias do médio podem informar múltiplos anos acadêmicos no mesmo array, desde que nenhum item seja `4_ano_medio`.
- Em academia mista, `type` é obrigatório e deve ser `fundamental` ou `medio`.
- Em ensino superior, `curso_id` e `periodo` são obrigatórios.
- Campos de pendência só são aceitos para matérias superiores.
- A matéria nasce ativa quando as validações de tipo, curso, período e anos acadêmicos passam.

**Response 201:**

```json
{
  "message": "matéria criada com sucesso",
  "data": {
    "id": "uuid-da-materia",
    "nome": "Algoritmos",
    "type": "superior",
    "status": "ativa",
    "periodo": "1_semestre",
    "pendencia_permitida": true,
    "pendencia_nivel_conclusao": "2_semestre"
  }
}
```

### `PUT /academia/materia/:id/ativar`

Ativa uma matéria da própria academia para novas operações acadêmicas.

**Proteção:** academia ativa.

**Path params:** `id` — UUID da matéria.

**Request:** sem payload.

**Response 200:**

```json
{
  "message": "matéria ativada com sucesso",
  "id": "uuid-da-materia"
}
```

**Erros comuns:** `400` para UUID inválido ou matéria incompatível com regras atuais; `404` quando não encontrada; `403` quando pertence a outra academia.

### `PUT /academia/materia/:id/desativar`

Desativa uma matéria da própria academia para impedir novos lançamentos, mantendo histórico de notas, faltas e avaliações.

**Proteção:** academia ativa.

**Path params:** `id` — UUID da matéria.

**Request:** sem payload.

**Response 200:**

```json
{
  "message": "matéria desativada com sucesso",
  "id": "uuid-da-materia"
}
```

### `PUT /academia/materia/:id/dados`

Atualiza dados editáveis da matéria.

**Proteção:** academia ativa.

**Path params:** `id` — UUID da matéria.

**Request:** pelo menos um campo editável deve ser enviado.

```json
{
  "nome": "Matemática Aplicada",
  "anos_academicos": ["1_ano_medio", "2_ano_medio"],
  "curso_id": "uuid-do-curso",
  "pendencia_permitida": false,
  "pendencia_nivel_conclusao": null
}
```

**Regras de validação:**

- `periodo` não é editável nesta rota.
- `curso_id` deve apontar para curso compatível com a academia e o tipo da matéria.
- Matérias do médio continuam podendo ter múltiplos anos acadêmicos, mas atualizações com `4_ano_medio` são rejeitadas.
- Pendência continua exclusiva de matérias superiores.
- A atualização preserva o mesmo ID e grava a alteração e a auditoria (`MateriaDadosAtualizados`, com antes e depois) na mesma transação, sem passar pelo ledger.
- Trocar o `curso_id` exige um curso existente e da mesma academia da matéria (`422` caso contrário).

**Response 200:**

```json
{
  "message": "dados da matéria atualizados com sucesso",
  "id": "uuid-da-materia"
}
```

### `DELETE /academia/materia/:id`

Remove logicamente uma matéria da própria academia.

**Proteção:** academia ativa.

**Path params:** `id` — UUID da matéria.

**Request:** sem payload.

**Response 200:**

```json
{
  "message": "matéria removida com sucesso",
  "id": "uuid-da-materia"
}
```

A operação é exclusão lógica (status `deletado`); os registros acadêmicos associados (notas, faltas) são preservados, e a auditoria (`MateriaDeletada`) fica em `auditoria_crud`.

### `POST /academia/materia/async`

Cria matérias em lote por job assíncrono.

**Proteção:** academia ativa.

**Request:** array de itens com o mesmo contrato de `POST /academia/materia`.

```json
[
  {
    "nome": "Algoritmos",
    "curso_id": "uuid-do-curso-superior",
    "anos_academicos": ["1_ano_superior"],
    "periodo": "1_semestre"
  }
]
```

**Response 202:** retorna `job_id`, `status`, `total_items`, `poll_url` e `sse_url`. Resultados individuais ficam disponíveis em `GET /jobs/:id?results=true`.

### `PUT /academia/materia/ativar/async`

Ativa matérias em lote.

**Proteção:** academia ativa.

**Request:**

```json
[
  { "id": "uuid-da-materia" }
]
```

**Response 202:** job assíncrono com acompanhamento por polling ou SSE.

### `PUT /academia/materia/desativar/async`

Desativa matérias em lote.

**Proteção:** academia ativa.

**Request:**

```json
[
  { "id": "uuid-da-materia" }
]
```

**Response 202:** job assíncrono com resultados por item.

### `PUT /academia/materia/dados/async`

Atualiza dados de matérias em lote.

**Proteção:** academia ativa.

**Request:** array de itens com `id` e campos aceitos por `PUT /academia/materia/:id/dados`.

```json
[
  {
    "id": "uuid-da-materia",
    "nome": "Matemática Aplicada",
    "anos_academicos": ["10_ano_medio"]
  }
]
```

**Response 202:** job assíncrono com resultados por item.

### `DELETE /academia/materia/async`

Remove logicamente matérias em lote.

**Proteção:** academia ativa.

**Request:**

```json
[
  { "id": "uuid-da-materia" }
]
```

**Response 202:** job assíncrono com preservação histórica igual à rota síncrona.

---

## 12. Turmas

### Processos de negócio — Turmas

Turmas organizam estudantes por `nivel`, `turno` e, quando aplicável, `curso_id`. O backend normaliza `codigo_turma`, valida compatibilidade de nível/curso e mantém histórico por ano letivo. Escritas exigem academia ativa; consultas são escopadas por academia ou por autorização do estudante.

**Grupos do 4º ano médio.** No `nivel = 4_ano_medio` (ano da PAP, curso técnico) não existem turmas: os estudantes são separados em grupos, cada um com um trabalho de tema próprio. O backend reutiliza o mesmo recurso (mesmas rotas, mesmo `codigo_turma`, mesmas regras de vínculo e histórico). As respostas passam a trazer `tipo_agrupamento` (`grupo` ou `turma`), as mensagens dizem "grupo" nesse nível e o campo opcional `tema_trabalho` só é aceito nele.

### `GET /academia/turmas`

Lista turmas da academia alvo.

**Proteção:** academia ativa ou admin autenticado.

**Query params:**

- `codigo_academia` — obrigatório para admin; derivado da sessão para academia.

**Response 200:**

```json
{
  "turmas": [
    {
      "id": "uuid-da-turma",
      "codigo_turma": "10A",
      "codigo_academia": "ACAD001",
      "nivel": "10_ano_medio",
      "curso_id": "uuid-do-curso",
      "turno": "manha",
      "status": "ativo",
      "tipo_agrupamento": "turma",
      "estudantes": ["EST-2026-0001"],
      "historico_estudantes_ano_letivo": {
        "2025_2026": ["EST-2026-0001"]
      }
    },
    {
      "id": "uuid-do-grupo",
      "codigo_turma": "G1",
      "codigo_academia": "ACAD001",
      "nivel": "4_ano_medio",
      "curso_id": "uuid-do-curso",
      "turno": "manha",
      "status": "ativo",
      "tipo_agrupamento": "grupo",
      "tema_trabalho": "Sistema de gestão escolar",
      "estudantes": ["EST-2026-0002"],
      "historico_estudantes_ano_letivo": {}
    }
  ]
}
```

`tipo_agrupamento` vem em todos os itens (`grupo` no `4_ano_medio`, `turma` nos demais). `tema_trabalho` só aparece em grupos do 4º ano médio que tenham tema. O mesmo vale para `GET /academia/turma/:codigo` e `GET /turmas-estudante/:codigo`.

### `GET /academia/turma/:codigo`

Consulta uma turma pelo código normalizado.

**Proteção:** academia ativa ou admin autenticado.

**Path params:** `codigo` — código da turma.

**Query params:** `codigo_academia` para admin.

**Response 200:** retorna o DTO da turma.

**Erros comuns:** `404` para turma inexistente; `403` quando academia tenta acessar turma de outra instituição.

### `GET /turmas-estudante/:codigo`

Lista turmas de um estudante.

**Proteção:** autenticado.

**Path params:** `codigo` — código do estudante.

**Autorização:** estudante consulta apenas o próprio código; academia consulta apenas estudantes da própria instituição; admin consulta qualquer estudante.

**Response 200:**

```json
{
  "codigo_estudante": "EST-2026-0001",
  "turmas": [
    {
      "codigo_turma": "10A",
      "nivel": "10_ano_medio",
      "curso_id": "uuid-do-curso",
      "turno": "manha",
      "ano_letivo": "2025_2026"
    }
  ],
  "total": 1
}
```

### `POST /academia/turma`

Cria uma turma na academia autenticada.

**Proteção:** academia ativa.

**Request:**

```json
{
  "codigo_turma": "10A",
  "nivel": "10_ano_medio",
  "curso_id": "uuid-do-curso-medio-ou-superior",
  "turno": "manha"
}
```

**Regras de validação:**

- `codigo_turma`, `nivel` e `turno` são obrigatórios.
- `curso_id` é obrigatório para médio e superior.
- Turmas fundamentais não usam `curso_id`.
- O código é normalizado e deve ser único dentro da academia.
- `tema_trabalho` é opcional e só é aceito quando `nivel = 4_ano_medio` (grupo). Em outro nível, enviar texto retorna `400` com `tema_trabalho só é permitido em grupos do 4º ano médio`. Espaços nas pontas são removidos, texto em branco equivale a sem tema e o máximo é 200 caracteres.

**Exemplo — grupo do 4º ano médio com tema do trabalho:**

```json
{
  "codigo_turma": "G1",
  "nivel": "4_ano_medio",
  "curso_id": "uuid-do-curso-tecnico",
  "turno": "manha",
  "tema_trabalho": "Sistema de gestão escolar"
}
```

**Response 201:**

```json
{
  "message": "turma criada com sucesso",
  "id": "uuid-da-turma",
  "codigo_turma": "10A",
  "tipo_agrupamento": "turma"
}
```

No `4_ano_medio` a mensagem é `"grupo criado com sucesso"` e `tipo_agrupamento` é `"grupo"`.

### `PUT /academia/turma/:codigo/ativar`

Ativa uma turma da própria academia.

**Proteção:** academia ativa.

**Path params:** `codigo` — código da turma.

**Request:** sem payload.

**Response 200:**

```json
{
  "message": "turma ativada com sucesso",
  "codigo_turma": "10A"
}
```

### `PUT /academia/turma/:codigo/desativar`

Desativa uma turma da própria academia para novas operações.

**Proteção:** academia ativa.

**Path params:** `codigo` — código da turma.

**Request:** sem payload.

**Response 200:**

```json
{
  "message": "turma desativada com sucesso",
  "codigo_turma": "10A"
}
```

### `PUT /academia/turma/:codigo/dados`

Atualiza dados operacionais da turma.

**Proteção:** academia ativa.

**Path params:** `codigo` — código da turma.

**Request:**

```json
{
  "nivel": "11_ano_medio",
  "curso_id": "uuid-do-curso",
  "turno": "tarde"
}
```

**Regras de validação:**

- Pelo menos um campo deve ser enviado.
- Estudantes já vinculados precisam continuar compatíveis com o novo `nivel` e `curso_id`.
- `curso_id` é obrigatório para médio/superior e não deve ser usado no fundamental.
- `tema_trabalho` (opcional, só em grupos do 4º ano médio): omitido = não altera; string vazia = remove o tema; texto com mais de 200 caracteres, ou em turma de outro nível, retorna `400`. Se o `nivel` de um grupo mudar para outro que não seja `4_ano_medio`, o tema existente é removido automaticamente.

Para alterar só o tema de um grupo: `{ "tema_trabalho": "Novo tema" }`. Para remover: `{ "tema_trabalho": "" }`.

**Response 200:**

```json
{
  "message": "turma atualizada com sucesso"
}
```

Quando o nível resultante é `4_ano_medio`, a mensagem é `"grupo atualizado com sucesso"`.

### `DELETE /academia/turma/:codigo`

Remove logicamente uma turma da própria academia.

**Proteção:** academia ativa.

**Path params:** `codigo` — código da turma.

**Request:** sem payload.

**Response 200:**

```json
{
  "message": "turma removida com sucesso",
  "codigo_turma": "10A"
}
```

Histórico por ano letivo e eventos permanecem disponíveis para auditoria.

### `POST /academia/turma/:codigo/estudante`

Adiciona estudante à turma. Esta rota continua existindo para vincular ou corrigir vínculos de estudantes já cadastrados; o cadastro de estudante também aceita vinculação direta quando recebe `codigo_turma`.

**Proteção:** academia ativa.

**Path params:** `codigo` — código da turma.

**Request:**

```json
{
  "codigo_estudante": "EST-2026-0001"
}
```

**Regras de validação:**

- Estudante deve existir e pertencer à academia autenticada.
- Turma deve existir, estar no escopo da academia e ser compatível com ano acadêmico e curso do estudante.
- O vínculo é registrado no ano letivo ativo da academia.

**Response 200:**

```json
{
  "message": "estudante adicionado à turma com sucesso",
  "codigo_turma": "10A",
  "codigo_estudante": "EST-2026-0001"
}
```

### `DELETE /academia/turma/:codigo/estudantes/:codigo_estudante`

Remove estudante da turma.

**Proteção:** academia ativa.

**Path params:**

- `codigo` — código da turma.
- `codigo_estudante` — código do estudante.

**Request:** sem payload.

**Response 200:**

```json
{
  "message": "estudante removido da turma com sucesso",
  "codigo_turma": "10A",
  "codigo_estudante": "EST-2026-0001"
}
```

### `POST /academia/turma/async`

Cria turmas em lote por job assíncrono.

**Proteção:** academia ativa.

**Request:** array de itens com o contrato de `POST /academia/turma`.

```json
[
  {
    "codigo_turma": "10A",
    "nivel": "10_ano_medio",
    "curso_id": "uuid-do-curso",
    "turno": "manha"
  }
]
```

**Response 202:** job assíncrono com `job_id`, `status`, `total_items`, `poll_url` e `sse_url`.

### `POST /academia/turma/estudante/async`

Adiciona estudantes a turmas em lote.

**Proteção:** academia ativa.

**Request:**

```json
[
  {
    "codigo_turma": "10A",
    "codigo_estudante": "EST-2026-0001"
  }
]
```

**Response 202:** job assíncrono; cada item aplica as mesmas validações da rota síncrona.

### `PUT /academia/turma/ativar/async`

Ativa turmas em lote.

**Proteção:** academia ativa.

**Request:**

```json
[
  { "codigo_turma": "10A" }
]
```

**Response 202:** job assíncrono.

### `PUT /academia/turma/desativar/async`

Desativa turmas em lote.

**Proteção:** academia ativa.

**Request:**

```json
[
  { "codigo_turma": "10A" }
]
```

**Response 202:** job assíncrono.

### `PUT /academia/turma/dados/async`

Atualiza dados de turmas em lote.

**Proteção:** academia ativa.

**Request:** array de itens com `codigo_turma` e campos aceitos por `PUT /academia/turma/:codigo/dados`.

```json
[
  {
    "codigo_turma": "10A",
    "turno": "tarde"
  }
]
```

**Response 202:** job assíncrono com resultados por item.

### `DELETE /academia/turma/async`

Remove logicamente turmas em lote.

**Proteção:** academia ativa.

**Request:**

```json
[
  { "codigo_turma": "10A" }
]
```

**Response 202:** job assíncrono.

### `DELETE /academia/turma/estudante/async`

Remove estudantes de turmas em lote.

**Proteção:** academia ativa.

**Request:**

```json
[
  {
    "codigo_turma": "10A",
    "codigo_estudante": "EST-2026-0001"
  }
]
```

**Response 202:** job assíncrono; histórico por ano letivo é preservado.

---

### `GET /eventos-estudante/:codigo`

Lista o histórico imutável de eventos de um estudante.

**Proteção:** autenticado.

**Autorização:** admin consulta qualquer estudante; estudante consulta apenas o próprio código; academia consulta apenas estudantes que tenham (ou tiveram) vínculo com ela e **só recebe os eventos ocorridos dentro dos seus períodos de vínculo** (a academia atual não vê o que outra academia registou antes; a anterior não vê o que se passou depois da saída). Sem vínculo, `403`. Hashes de senha são ocultados no payload (`[REDACTED]`).

**Path params:** `codigo` — código do estudante.

**Response 200:**

```json
{
  "codigo_estudante": "EST-2026-0001",
  "eventos": [
    {
      "event_id": "uuid-do-evento",
      "aggregate_id": "uuid-do-estudante",
      "event_type": "NotaCorrigida",
      "payload": { "NovaNota": 15.5, "Motivo": "Erro de digitacao" },
      "metadata": { "user_id": "uuid-da-academia", "user_type": "academia", "ip": "127.0.0.1" }
    }
  ],
  "total": 1
}
```

### `GET /eventos/:event_id`

Consulta um evento imutável específico do ledger, incluindo payload e metadados de auditoria.

**Proteção:** autenticado.

**Autorização:** admin consulta qualquer evento; estudante e academia só consultam eventos associados a estudante próprio/da própria instituição. A academia (atual ou anterior) só vê eventos ocorridos **dentro dos seus períodos de vínculo** com o estudante. Sem posse, ou fora do período, a resposta é `404` para não revelar a existência do evento. Hashes de senha são sempre ocultados no payload (`[REDACTED]`).

**Path params:** `event_id` — UUID do evento.

**Response 200:**

```json
{
  "evento": {
    "event_id": "uuid-do-evento",
    "aggregate_id": "uuid-do-estudante",
    "event_type": "FaltaCorrigida",
    "payload": { "NovaQuantidade": 2, "Motivo": "Quantidade confirmada" },
    "metadata": { "user_id": "uuid-da-academia", "user_type": "academia", "ip": "127.0.0.1" }
  }
}
```

## 13. Notas

> **Mudança breaking (Plano 2, Parte 2 — versão 8.0.0):** lançar, corrigir e remover **notas e faltas** passou a ser **só do professor**, nas rotas `/professor/notas...` e `/professor/faltas...` (antes `/academia/notas-aluno...` e `/academia/faltas-aluno...`, que **deixaram de existir**: respondem `404`, sem rota `410`). O contrato de cada corpo e de cada resposta é o mesmo; mudam o caminho, quem pode chamar e a regra de acesso. A academia e o secretário **só consultam** (`GET /notas`, `GET /faltas`, `GET /notas-estudante/:codigo`, `GET /faltas-estudante/:codigo`).
>
> **Regra de acesso do professor:** a conta do professor precisa ter **vínculo ativo** com uma turma da academia que contenha o estudante **e** com a matéria do registro (turma + matéria). Sem vínculo: `403` com a mensagem única `você não leciona esta matéria a este estudante` (não diz qual dos três falhou). A correção e a remoção valem para o professor com vínculo **atual** (se o professor sai e o vínculo é reatribuído, o novo professor passa a poder corrigir). Conta que não é de professor: `403`.
>
> **Autor:** `registrado_por` e `corrigido_por` guardam o id da conta do professor. A auditoria do ledger usa `user_type = "professor"`.
>
> **Lotes:** `POST /professor/notas/async` e `POST /professor/faltas/async` criam o job em nome do professor; ele acompanha o lote em `GET /jobs/:id`, `GET /jobs` e `GET /jobs/stream` (só enxerga os seus). Um item de lote de um job que não seja de professor responde `403`.

### Processos de negócio — Notas

Notas são registros acadêmicos imutáveis vinculados a estudante, academia, ano letivo ativo, ano acadêmico inferido pelo vínculo do estudante e matéria disciplinar. A correção é permitida exclusivamente por evento compensatório auditado, sem apagar o lançamento original. O professor autenticado registra notas apenas para estudantes das turmas e matérias a que está vinculado, na própria instituição, e apenas em matérias compatíveis com o nível, curso, ano acadêmico e tipo de ensino. Para academias escolares, `tipo` deve ser `escolar`; para academias superiores, `tipo` deve ser `superior`. O lançamento ou a correção pode acionar avaliações finais automáticas quando a categoria registrada é configurada como `nota_despertadora` de regra ativa.

### `POST /professor/notas`

Registra uma nota individual.

**Proteção:** professor com vínculo ativo (turma + matéria) com o estudante; academia ativa.

**Request:**

```json
{
  "codigo_estudante": "EST-2026-0001",
  "periodo": "1_trimestre",
  "materia_disciplinar_id": "uuid-da-materia",
  "tipo": "escolar",
  "categoria": "mac",
  "nota": 15.5,
  "observacao": "Bom desempenho"
}
```

**Campos obrigatórios:** `codigo_estudante`, `periodo`, `materia_disciplinar_id`, `tipo`, `categoria` e `nota`.

**Regras de validação:**

- A academia precisa ter ano letivo ativo.
- O estudante precisa pertencer à academia autenticada.
- A matéria precisa existir, pertencer à academia e ser compatível com o estudante.
- `tipo` deve ser `escolar` para escola e `superior` para academia superior.
- A nota é registrada no ano letivo ativo da academia e no ano acadêmico inferido do estudante/matéria.

**Response 201:**

```json
{
  "message": "nota registrada com sucesso",
  "estudante": "EST-2026-0001",
  "materia": "Matemática",
  "tipo": "escolar",
  "categoria": "mac",
  "nota": 15.5,
  "ano_academico": "10_ano_medio",
  "periodo": "1_trimestre",
  "periodos_validos": ["1_trimestre", "2_trimestre", "3_trimestre"],
  "avaliacoes_finais_automaticas": []
}
```

### `PATCH /professor/notas/:id`

Corrige uma nota por evento compensatório; o lançamento original permanece intacto no ledger. Uma correção pode disparar o recálculo de avaliação final.

**Proteção:** academia ativa e dona da nota.

**Path params:** `id` — UUID da nota retornado nas listagens.

**Request:**

```json
{
  "nota": 15.5,
  "observacao": "Valor confirmado após revisão",
  "motivo": "Erro de digitacao no lançamento original"
}
```

**Regras:** `motivo` é obrigatório; `nota` respeita a escala do ano acadêmico; `observacao` aceita no máximo 2000 caracteres. A chave acadêmica da nota é derivada do registro existente, nunca do corpo enviado.

**Response 200:**

```json
{ "message": "nota corrigida com sucesso", "id": "uuid-da-nota" }
```

**Erros:** `400` para motivo ausente, JSON inválido ou nota fora da escala; `403` quando a nota pertence a outra academia; `404` quando o ID não existe.

### `GET /notas`

Lista notas a partir da projeção global.

**Proteção:** admin ou academia ativa.

**Query params:**

- `limit`, `offset` — paginação.
- `ano_letivo`, `ano_academico`, `curso_id`, `codigo_turma`, `periodo`, `materia_disciplinar_id`, `codigo_academia`, `categoria` — filtros; aceitam repetição ou valores separados por vírgula.
- Para admin, `codigo_turma` exige `codigo_academia`.
- `corrigido=true|false` filtra registros que já receberam (ou não receberam) evento compensatório de correção.
- Para academia, `codigo_academia` é sempre forçado para a própria instituição.

**Response 200:**

```json
{
  "notas": [
    {
      "id": "uuid",
      "codigo_estudante": "EST-2026-0001",
      "estudante_nome": "Maria Silva",
      "codigo_academia": "ACAD001",
      "academia_nome": "Academia Exemplo",
      "ano_lectivo": "2025_2026",
      "ano_academico": "10_ano_medio",
      "periodo": "1_trimestre",
      "materia_disciplinar_id": "uuid-da-materia",
      "materia_nome": "Matemática",
      "tipo": "escolar",
      "categoria": "mac",
      "nota": 15.5,
      "observacao": "Bom desempenho",
      "registrado_por": "uuid-da-academia",
      "valor_anterior": 12.0,
      "motivo_correcao": "Erro de digitacao no lançamento original",
      "corrigido_por": "uuid-da-academia",
      "corrigido_em": "2026-07-22T11:00:00Z",
      "registered_at": "2026-07-21T10:30:00Z",
      "event_id": "event-uuid",
      "version": 1
    }
  ],
  "total": 1,
  "total_geral": 1,
  "limit": 50,
  "offset": 0
}
```

### `GET /notas-estudante/:codigo`

Retorna as notas de um estudante específico.

**Proteção:** autenticado.

**Path params:** `codigo` — código do estudante.

**Autorização:** estudante só consulta o próprio código; academia só consulta estudante da própria instituição; admin pode consultar qualquer estudante.

**Query params:** `ano_letivo`, `ano_academico`, `curso_id`, `periodo`, `materia_disciplinar_id`, `codigo_academia` e `categoria`.

**Response 200:**

```json
{
  "codigo_estudante": "EST-2026-0001",
  "nome": "Maria Silva",
  "notas": [
    {
      "id": "uuid",
      "nota": 15.5,
      "registrado_por": "uuid-da-academia",
      "valor_anterior": 12.0,
      "motivo_correcao": "Erro de digitacao no lançamento original",
      "corrigido_por": "uuid-da-academia",
      "corrigido_em": "2026-07-22T11:00:00Z"
    }
  ],
  "total": 0
}
```

### `DELETE /professor/notas/:id`

Remove uma nota lançada. O evento `NotasRegistradas` original **fica no ledger** (histórico nunca é apagado); a remoção grava o evento `NotaRemovida` com motivo e autor, a nota sai da projeção (e continua fora depois de reconstruir tudo do ledger) e a chave (estudante, período, matéria, tipo, categoria) fica livre para um novo lançamento.

**Proteção:** professor com vínculo ativo (turma + matéria) com o estudante da nota; academia ativa.

**Request:** `{ "motivo": "texto obrigatório" }`

**Response 200:** `{ "message": "nota removida com sucesso", "id": "uuid-da-nota" }`

**Erros:** `400` motivo ausente ou JSON inválido; `403` sem vínculo ou nota de outra academia; `404` nota inexistente (inclui já removida).

> A remoção ainda **não** recalcula a avaliação final (recálculo é a parte pendente da Parte 2 do Plano 2).

### `POST /professor/notas/async`

Registra notas em lote por job assíncrono.

**Proteção:** academia ativa.

**Request:** array de itens com o contrato de `POST /professor/notas`.

```json
[
  {
    "codigo_estudante": "EST-2026-0001",
    "periodo": "1_trimestre",
    "materia_disciplinar_id": "uuid-da-materia",
    "tipo": "escolar",
    "categoria": "mac",
    "nota": 15.5
  }
]
```

**Response 202:** job assíncrono com acompanhamento em `GET /jobs/:id` e `GET /jobs/stream`.

---

## 14. Faltas

### Processos de negócio — Faltas

Faltas são registros acadêmicos imutáveis vinculados a estudante, academia, ano letivo ativo, ano acadêmico inferido e matéria disciplinar. A correção é permitida exclusivamente por evento compensatório auditado, sem apagar o lançamento original. A academia autenticada registra faltas apenas para estudantes da própria instituição e matérias compatíveis. A data do lançamento é validada no intervalo do ano letivo ativo calculado a partir do tipo da academia e da matéria. Uma falta pode, opcionalmente, ser vinculada a um sumário/aula (ver seção 22) da mesma matéria, período e ano acadêmico — o vínculo grava um snapshot do título do sumário, que não muda se o sumário for renomeado depois.

**Limite de faltas e reprovação por faltas.** Cada academia pode definir um limite de faltas por período (trimestre/semestre), válido para qualquer matéria, e, separadamente, ligar a reprovação por faltas. Com as duas definidas, ao ultrapassar o limite numa matéria e período, a avaliação final automática lê uma nota como `0`: no escolar, a nota do professor (`nota_professor`) do período; no superior, o exame final (`exame_final`) (ver seção 15). Só o limite, sem a reprovação por faltas, é apenas guardado e não altera nenhum cálculo. A configuração é lida e gravada por `GET`/`PUT /academia/faltas/configuracao`.

### `POST /professor/faltas`

Registra faltas individuais.

**Proteção:** academia ativa.

**Request:**

```json
{
  "codigo_estudante": "EST-2026-0001",
  "data": "2026-03-15",
  "periodo": "1_trimestre",
  "materia_disciplinar_id": "uuid-da-materia",
  "quantidade": 2,
  "observacao": "Ausência justificada posteriormente",
  "sumario_id": "uuid-do-sumario"
}
```

**Campos obrigatórios:** `codigo_estudante`, `data`, `periodo`, `materia_disciplinar_id` e `quantidade`. `sumario_id` é opcional.

**Regras de validação:**

- `quantidade` deve ser maior que zero.
- `periodo` é obrigatório e deve ser um dos períodos válidos: para tipo escolar, `1_trimestre`, `2_trimestre` ou `3_trimestre`; para tipo superior, um período configurado no curso.
- Para matérias do tipo superior com período fixo, `periodo` deve ser exatamente igual ao período definido na matéria.
- A academia precisa ter ano letivo ativo.
- O estudante precisa pertencer à academia autenticada.
- A matéria precisa pertencer à academia e ser compatível com o estudante.
- `data` deve estar dentro do intervalo permitido para o ano letivo ativo.
- Se `sumario_id` for informado, o sumário precisa existir, pertencer à mesma academia e ter `materia_id`, `periodo` e `ano_academico` idênticos aos da falta sendo registrada — caso contrário, `400`. Se omitido, a falta é registrada normalmente sem vínculo.

**Response 201:**

```json
{
  "message": "faltas registradas com sucesso",
  "estudante": "EST-2026-0001",
  "materia": "Matemática",
  "quantidade": 2,
  "periodo": "1_trimestre",
  "periodos_validos": ["1_trimestre", "2_trimestre", "3_trimestre"],
  "ano_academico": "10_ano_medio"
}
```

### `PATCH /professor/faltas/:id`

Corrige uma falta por evento compensatório; o lançamento original permanece intacto no ledger.

**Proteção:** professor com vínculo ativo (turma + matéria) com o estudante da falta; academia ativa.

**Path params:** `id` — UUID da falta retornado nas listagens.

**Request:**

```json
{
  "quantidade": 2,
  "observacao": "Quantidade confirmada após revisão",
  "motivo": "Erro de digitacao no lançamento original",
  "sumario_id": "uuid-do-sumario"
}
```

**Regras:** `motivo` é obrigatório; `quantidade` deve estar entre 1 e 100; `observacao` aceita no máximo 2000 caracteres. A data, a matéria e o período são derivados do registro existente; `periodo` é imutável e não é aceito no corpo desta rota.

`sumario_id` é opcional e tem semântica própria (diferente de `observacao`, que é sempre substituída):

- **Omitido** — o vínculo de sumário atual (se houver) não é alterado.
- **Presente com um UUID válido e compatível** (mesma matéria/período/ano_academico da falta) — troca o vínculo e atualiza o snapshot `sumario_titulo`.
- **Presente como `null`** — rejeitado com `400`. Para remover o vínculo, use `PUT /professor/faltas/:id/desvincular-sumario` (não é possível fazer isso por este endpoint).

**Response 200:**

```json
{ "message": "falta corrigida com sucesso", "id": "uuid-da-falta" }
```

**Erros:** `400` para motivo ausente, JSON inválido, quantidade fora da escala, `sumario_id: null` ou sumário incompatível; `403` quando a falta pertence a outra academia; `404` quando o ID não existe.

### `PUT /professor/faltas/:id/desvincular-sumario`

Remove o vínculo de sumário de uma falta, preservando o registro original (mesmo mecanismo de evento compensatório usado pela correção — internamente reaproveita `CorrigirFalta` com quantidade e observação inalteradas).

**Proteção:** professor com vínculo ativo (turma + matéria) com o estudante da falta; academia ativa.

**Path params:** `id` — UUID da falta.

**Request:** corpo vazio (`{}`).

**Response 200:**

```json
{ "message": "sumário desvinculado com sucesso", "id": "uuid-da-falta" }
```

Se a falta já não tiver sumário vinculado, a rota responde `200` com `{ "message": "falta já não possui sumário vinculado", "id": "uuid-da-falta" }` em vez de erro — é idempotente.

**Erros:** `403` quando a falta pertence a outra academia; `404` quando o ID não existe.

### `GET /faltas`

Lista faltas a partir da projeção global.

**Proteção:** admin ou academia ativa.

**Query params:**

- `limit`, `offset` — paginação.
- `ano_letivo`, `ano_academico`, `curso_id`, `codigo_turma`, `periodo`, `materia_disciplinar_id`, `codigo_academia` — filtros; aceitam repetição ou valores separados por vírgula.
- Em faltas, `periodo` filtra o período do próprio registro de falta, no mesmo formato usado por notas.
- Para admin, `codigo_turma` exige `codigo_academia`.
- `corrigido=true|false` filtra registros que já receberam (ou não receberam) evento compensatório de correção.
- Para academia, `codigo_academia` é sempre forçado para a própria instituição.

**Response 200:**

```json
{
  "faltas": [
    {
      "id": "uuid",
      "codigo_estudante": "EST-2026-0001",
      "estudante_nome": "Maria Silva",
      "codigo_academia": "ACAD001",
      "academia_nome": "Academia Exemplo",
      "ano_lectivo": "2025_2026",
      "ano_academico": "10_ano_medio",
      "periodo": "1_trimestre",
      "data": "2026-03-15",
      "materia_disciplinar_id": "uuid-da-materia",
      "materia_nome": "Matemática",
      "quantidade": 2,
      "observacao": "Ausência justificada posteriormente",
      "sumario_id": "uuid-do-sumario",
      "sumario_titulo": "Introdução à Revolução Industrial",
      "registrado_por": "uuid-da-academia",
      "valor_anterior": 1,
      "motivo_correcao": "Quantidade corrigida após conferencia",
      "corrigido_por": "uuid-da-academia",
      "corrigido_em": "2026-07-22T11:00:00Z",
      "registered_at": "2026-07-21T10:30:00Z",
      "event_id": "event-uuid",
      "version": 1
    }
  ],
  "total": 1,
  "total_geral": 1,
  "limit": 50,
  "offset": 0
}
```

### `GET /faltas-estudante/:codigo`

Retorna as faltas de um estudante específico.

**Proteção:** autenticado.

**Path params:** `codigo` — código do estudante.

**Autorização:** estudante só consulta o próprio código; academia só consulta estudante da própria instituição; admin pode consultar qualquer estudante.

**Query params:** `ano_letivo`, `ano_academico`, `curso_id`, `periodo`, `materia_disciplinar_id` e `codigo_academia`. O filtro `periodo` usa o período do próprio registro de falta, não o período da matéria.

**Response 200:**

```json
{
  "codigo_estudante": "EST-2026-0001",
  "nome": "Maria Silva",
  "faltas": [
    {
      "id": "uuid",
      "periodo": "1_trimestre",
      "quantidade": 2,
      "sumario_id": "uuid-do-sumario",
      "sumario_titulo": "Introdução à Revolução Industrial",
      "registrado_por": "uuid-da-academia",
      "valor_anterior": 1,
      "motivo_correcao": "Quantidade corrigida após conferencia",
      "corrigido_por": "uuid-da-academia",
      "corrigido_em": "2026-07-22T11:00:00Z"
    }
  ],
  "total": 0
}
```

(este exemplo mostra apenas um subconjunto de campos, por brevidade — a resposta real inclui todos os campos de `FaltaDTO`, seção 2.11)

### `DELETE /professor/faltas/:id`

Remove uma falta lançada. O evento `FaltasRegistradas` original fica no ledger; a remoção grava `FaltaRemovida` com motivo e autor, a falta sai da projeção e a chave (estudante, data, matéria, período) fica livre.

**Proteção:** professor com vínculo ativo (turma + matéria) com o estudante da falta; academia ativa.

**Request:** `{ "motivo": "texto obrigatório" }`

**Response 200:** `{ "message": "falta removida com sucesso", "id": "uuid-da-falta" }`

**Erros:** `400` motivo ausente ou JSON inválido; `403` sem vínculo ou falta de outra academia; `404` falta inexistente (inclui já removida).

### `POST /professor/faltas/async`

Registra faltas em lote por job assíncrono.

**Proteção:** academia ativa.

**Request:** array de itens com o contrato de `POST /professor/faltas`.

```json
[
  {
    "codigo_estudante": "EST-2026-0001",
    "data": "2026-03-15",
    "periodo": "1_trimestre",
    "materia_disciplinar_id": "uuid-da-materia",
    "quantidade": 2
  }
]
```

**Nota de contrato:** esta é uma mudança breaking; `POST /professor/faltas` e `POST /professor/faltas/async` rejeitam itens sem `periodo`.

**Response 202:** job assíncrono com acompanhamento em `GET /jobs/:id` e `GET /jobs/stream`.

### `GET /academia/faltas/configuracao`

Consulta o limite de faltas e a reprovação por faltas da academia autenticada.

**Proteção:** academia ativa.

**Response 200 — academia que ainda não configurou nada (limite nulo, reprovação desligada, sem `atualizado_em`):**

```json
{
  "data": {
    "codigo_academia": "ACAD001",
    "limite_faltas_por_periodo": null,
    "reprovacao_por_faltas": false
  }
}
```

**Response 200 — configuração salva:**

```json
{
  "data": {
    "codigo_academia": "ACAD001",
    "limite_faltas_por_periodo": 5,
    "reprovacao_por_faltas": true,
    "atualizado_em": "2026-10-04T17:48:38.473556Z"
  }
}
```

Cada academia tem uma única configuração; ela vale para todas as matérias e todos os períodos (trimestre/semestre).

### `PUT /academia/faltas/configuracao`

Substitui a configuração de faltas da academia autenticada. Cada chamada válida grava um novo evento no mesmo registro da academia.

**Proteção:** academia ativa.

**Request:**

```json
{
  "limite_faltas_por_periodo": 5,
  "reprovacao_por_faltas": true
}
```

**Regras de validação:**

- `limite_faltas_por_periodo` é um inteiro a partir de `1`, sem teto de negócio (o máximo técnico é `2147483647`); `null` (ou omitido) significa sem limite.
- `reprovacao_por_faltas` só pode ser `true` se houver limite; caso contrário, `400` com `reprovacao_por_faltas exige limite_faltas_por_periodo definido`.
- Limite fora do intervalo retorna `400` com `limite_faltas_por_periodo deve estar entre 1 e 2147483647`.

**Regra de cálculo (quando as duas opções estão definidas):** numa matéria e período, o total de faltas do estudante no ano letivo é somado; se `total > limite` (igual ao limite não ultrapassa), a avaliação final automática lê como `0` a nota do período indicada abaixo. As outras notas não são afetadas.

| Ensino | Nota lida como `0` |
| --- | --- |
| Escolar (fundamental e médio) | `nota_professor` do período excedido |
| Superior | `exame_final` do período da matéria |

Faltas de outra matéria, de outro ano letivo ou sem período não entram na soma. A regra só atua no momento em que a avaliação final é calculada. Uma avaliação já gravada para o mesmo estudante, ano letivo e tipo de regra nunca é recalculada: nem ao registar ou corrigir faltas, nem ao corrigir uma nota, nem ao mudar esta configuração.

**Response 200** (devolve os valores gravados; a projeção é atualizada de forma assíncrona):

```json
{
  "message": "configuração de faltas salva com sucesso",
  "data": {
    "codigo_academia": "ACAD001",
    "limite_faltas_por_periodo": 5,
    "reprovacao_por_faltas": true,
    "atualizado_em": "2026-10-04T17:48:38.473556Z"
  }
}
```

---

## 15. Avaliações Finais

#### 15.1.0 Recálculo automático (Plano 2, Parte 2 — API 8.0.0)

A avaliação final **é refeita sozinha** quando uma nota ou uma falta muda e o estudante já tem avaliação final no ano letivo em andamento da academia. **Vale para o ensino escolar e para o superior.** Não há rota para pedir o recálculo: ele é consequência de lançar, corrigir ou remover nota ou falta (`/professor/notas...` e `/professor/faltas...`, seção 13 e 14).

| Ponto | Regra |
|---|---|
| Gatilho | Nota lançada, corrigida ou removida; falta lançada, corrigida ou removida (falta só muda o resultado se a academia ativou a reprovação por faltas). |
| Quando | Em segundo plano, até alguns segundos depois: cada mudança marca o estudante numa fila durável (`recalculo_avaliacao_final_pendente`) e um worker espera as projeções de notas e faltas alcançarem o ledger antes de recalcular. Várias mudanças seguidas viram um só recálculo. |
| Escopo | Só enquanto o ano letivo da avaliação é o ano letivo **em andamento** da academia. Depois de `FinalizarAnoLetivoAcademia` o resultado fica fechado. |
| O que refaz | Tudo, **como no primeiro cálculo**: a regra raiz e, enquanto o estudante reprovar, a regra que se aplica à reprovação anterior (por exemplo o exame de recurso), desde que a nota que a desperta exista. Se o resultado novo basta para passar, o estudante fica **aprovado direto** e um exame de recurso que já existia é anulado; se obriga ao exame de recurso, o estudante é **colocado lá**. |
| Se aprovado/reprovado muda | O estudante volta ao estado anterior à progressão (ano ou semestre, estado, turmas de origem) e a progressão do resultado novo é aplicada. No ensino superior volta o semestre e o ano superior; turmas não são tocadas. |
| Se nada muda | Nenhum evento é gravado. |
| Histórico | Um evento `AvaliacaoFinalRecalculada` (ledger) troca a cadeia de avaliações; os eventos antigos ficam. Cada avaliação recalculada devolve, nessas rotas, os campos `recalculada_em`, `nota_final_anterior`, `aprovado_anterior` e `motivo_recalculo` (ausentes quando nunca foi recalculada). |
| Notas | O recálculo **nunca grava nota**: a nota zerada por faltas continua sendo só leitura em memória. |

Campos novos em cada item de `GET /avaliacoes`, `GET /aprovacoes`, `GET /reprovacoes` e `GET /avaliacoes-estudante/:codigo`: `recalculada_em` (data), `nota_final_anterior` (número), `aprovado_anterior` (booleano), `motivo_recalculo` (texto, por exemplo `Recálculo automático (nota_corrigida): antes: normal aprovado (8.00); agora: normal reprovado (3.33)`; registos anteriores à 9.0.0 trazem o formato sem `antes:`/`agora:`) e `avaliacoes_anuladas` (lista de `type` que existiam antes e deixaram de se aplicar, por exemplo `["exame_recurso"]`).

`GET /avaliacoes-estudante/:codigo` e `GET /estudante/minhas-avaliacoes` devolvem também `recalculo_pendente` (booleano: há recálculo por processar; a academia só considera os seus). Todas as listas acima aceitam `so_recalculadas=true`.

#### 15.1.1 Conceitos funcionais

| Conceito | Significado funcional |
|---|---|
| Regra raiz | Regra ativa sem `aplica_se_reprovado_em_type`. É a primeira etapa da cadeia para uma academia, `nivel` e escopo. Deve existir no máximo uma raiz ativa por escopo aplicável. |
| Regra descendente | Regra ativa com `aplica_se_reprovado_em_type`, executada somente depois de reprovação no `type` indicado. Modela recuperação, exame, recurso ou outra nova chance. |
| `type` | Nome público da etapa (`avaliacao_final`, `avaliacao_final_com_exame`, `avaliacao_final_com_recurso`, etc.). É configurado na regra, não enviado para executar avaliação. |
| `nota_despertadora` | Código da categoria de nota que desperta a execução automática da regra raiz. É exclusivo de regras raízes; descendentes não aceitam o campo e continuam sendo acionadas por reprovação ancestral. |
| `nivel` | Campo público de escopo da regra: `fundamental`, `medio` ou `superior`. O contrato novo de regras não aceita `tipo_ensino`. |
| Fórmula | Expressão textual declarativa validada por parser próprio. Calcula a nota final de uma matéria usando notas existentes. Não há `eval`, script, template executável nem código dinâmico. |
| `nota_minima_aprovacao` | Nota mínima para aprovar cada matéria avaliada na etapa. |
| Matérias avaliadas | Matérias ativas da academia que pertencem ao nível/curso/ano/período do estudante e, se houver, ao filtro `materias_aplicaveis` da regra. |
| `materias_aplicaveis` | Lista opcional de matérias que restringe a execução da regra. É especialmente útil em descendentes para recalcular apenas matérias de recuperação/exame/recurso. |
| `limite_materias_pendentes` | Campo configurável apenas no Superior. Em escolas, regras/limites finais são fixos do sistema e não são cadastrados pela academia. |
| `pendencia_permitida` | Campo exclusivo de matéria do Superior. Somente matérias superiores com esse campo verdadeiro podem gerar aprovação com pendência. |
| `pendencia_nivel_conclusao` | Campo exclusivo de matéria do Superior que indica o semestre de conclusão usado para bloqueio funcional de progressão/conclusão quando há pendência aberta. |
| Matéria pendente | Registro persistente em `projection_materias_pendentes`, criado quando uma avaliação do Superior aprova com pendência. Mantém histórico aberto/baixado por estudante, matéria, curso, ano letivo e escopo. |

A avaliação registrada é idempotente no escopo suportado: o sistema evita gravar duas avaliações com o mesmo estudante, academia, ano letivo, nível interno da avaliação, ano/período acadêmico atual e `type`. Eventos e projeções preservam snapshots de fórmula, regra, matérias e pendências suficientes para auditoria.

#### 15.1.2 Montagem e criação de regras de avaliação final

Na versão 2.1.0, as regras configuráveis de avaliação final são exclusivas do ensino superior. Escolas não criam, editam nem removem regras por endpoint: o padrão avaliativo escolar é fixo do sistema, alinhado às categorias fixas e às etapas oficiais (`nota_professor`, `prova_trimestral`, exames quando aplicável e `nota_pap` no técnico). Na execução automática escolar, não há fallback para regras configuráveis ou legadas da projeção; uma categoria sem `nota_despertadora` fixa simplesmente não dispara avaliação final.

A academia monta uma cadeia declarando uma regra raiz e, opcionalmente, regras descendentes. O endpoint de criação usa `nivel` como campo público; `tipo_ensino` é legado e é rejeitado em criação/edição de regras.

**Preenchimento/validação de `nivel` pela academia autenticada:**

| Academia autenticada | Comportamento |
|---|---|
| Superior | O backend força `nivel="superior"`. Se o payload informar outro nível, falha. |
| Escola fundamental/média/mista | Regras escolares são fixas do sistema; endpoints de criação/edição/remoção rejeitam `fundamental` e `medio`. |

**Campos por nível:**

| Campo | Fundamental | Médio | Superior |
|---|---:|---:|---:|
| `nivel` | `fundamental` | `medio` | `superior` |
| `anos_academicos` | Obrigatório e não vazio; array simples de anos do Ensino Primário e Iº Ciclo | Obrigatório; lista de objetos `{curso_id, anos_academicos}` por curso médio | Rejeitado |
| `materias_aplicaveis` | Opcional; lista de itens `{ano_academico, materias}` | Opcional; lista de itens `{curso_id, ano_academico, materias}` | Opcional; lista de itens `{curso_id, ano_academico, materias}` com ano derivado dos semestres |
| `limite_materias_pendentes` | Regras fixas do sistema | Regras fixas do sistema; sem pendências escolares | Obrigatório, `>= 0` |
| `aplica_se_reprovado_em_type` | Ausente na raiz; presente em descendente | Ausente na raiz; presente em descendente | Ausente na raiz; presente em descendente |
| `nota_despertadora` | Fixo do sistema | Fixo do sistema | Opcional na raiz; rejeitado em descendente |

**Regras de cadeia e unicidade:**

- `type`, `nome`, `nivel`, `formula` e `nota_minima_aprovacao > 0` são obrigatórios na criação; `descricao` é opcional.
- `type` aceita letras, números, espaços e `_`; espaços internos são normalizados para `_`.
- `categorias_envolvidas` é extraído da `formula`; se enviado, deve bater exatamente com as categorias extraídas.
- Não pode haver duas regras ativas com o mesmo `codigo_academia`, `nivel`, `type` e escopo sobreposto. No Fundamental a sobreposição é por `ano_academico`; no Médio é por par `curso_id` + `ano_academico`. Superior continua sem `anos_academicos` nesta mudança.
- Deve haver no máximo uma raiz ativa por academia, `nivel` e escopo. Uma cadeia sem raiz ou com múltiplas raízes aplicáveis não é executável de forma determinística.
- `nota_despertadora` só pode ser configurado na regra raiz superior. Nas regras escolares fixas, a raiz é despertada por `prova_trimestral`, `exame_final` ou `nota_pap`, e a descendente fixa `exame_recurso` é despertada diretamente por `exame_recurso` apenas quando existe reprovação anterior. Regra superior raiz antiga sem `nota_despertadora` continua válida para compatibilidade, mas não é despertada automaticamente por lançamento de nota.
- Descendentes superiores devem apontar para regra ativa existente no mesmo `nivel`, não podem apontar para si mesmas, não podem criar ciclo e devem usar exatamente o mesmo escopo da raiz da cadeia: mesmos anos no Fundamental e mesmos pares `curso_id` + `ano_academico` no Médio. Descendentes não expõem, aceitam nem persistem `nota_despertadora`; payload com esse campo falha porque descendentes são ativadas pela reprovação na ancestral.
- Inativar uma regra inativa também suas dependentes diretas/indiretas para preservar a consistência da cadeia.

**Exemplos funcionais de configuração:**

| Cenário | Configuração típica |
|---|---|
| Raiz do Fundamental | Não configurável por endpoint na versão 2.1.0; o padrão escolar fundamental é fixo do sistema e exposto como regra `source="system"`, `fixed=true`, `readonly=true`. |
| Recuperação do Fundamental | Não configurável por endpoint; o sistema fornece as etapas fixas com `exame_final` e `exame_recurso` para os anos oficiais. |
| Raiz do Médio | Não configurável por endpoint na versão 2.1.0; o padrão escolar médio é fixo do sistema. Matérias removidas do modelo continuam sendo configuração curricular do curso médio/ano, não da regra. |
| Descendente do Médio | Não configurável por endpoint; o sistema fornece `exame_recurso` fixo para `6_ano_fundamental`, `9_ano_fundamental` e `3_ano_medio`, limitado às matérias reprovadas na avaliação final. |
| Raiz do Superior | `nivel=superior`, sem `anos_academicos`, fórmula com referências `[categoria]`, `limite_materias_pendentes` definido. |
| Superior com pendência | Mesma regra superior, matérias com `pendencia_permitida=true` e, quando aplicável, `pendencia_nivel_conclusao` indicando o semestre-limite. |

#### 15.1.3 Fórmulas por nível

A regra usa `formula` como texto declarativo. O parser valida referências, operadores, parênteses, constantes, categorias e períodos antes de persistir ou calcular. Erro de fórmula é erro de validação, não falha operacional inesperada.

| Nível | Formato da referência | Exemplo válido | Exemplo inválido |
|---|---|---|---|
| Fundamental | `[categoria,periodo]` | `([prova_trimestral,1_trimestre]+[prova_trimestral,2_trimestre]+[prova_trimestral,3_trimestre])/3` | `[prova_trimestral]` |
| Médio | `[categoria,periodo]` | `[prova_trimestral,1_trimestre]*0.4+[exame_final,3_trimestre]*0.6` | `[exame_final]` |
| Superior | `[categoria]`; período inferido pela matéria/semestre avaliado | `([prova_parcelar_1]+[prova_parcelar_2])/2` | `[prova_parcelar_1,1_semestre]` |

No Superior, o backend preenche o período no momento do cálculo usando a matéria/escopo avaliado (`periodo` da matéria e `semestre_atual` do estudante). Assim, a mesma regra superior pode calcular as matérias do semestre atual sem expor período explícito no payload da regra.

A execução automática só dispara quando a nota recém-lançada corresponde à categoria despertadora **e ao período de fechamento** dessa categoria na fórmula da regra. No escolar fixo, isso impede que `prova_trimestral` do 1º ou 2º trimestre feche indevidamente anos sem exame: o fechamento regular ocorre com `prova_trimestral` do `3_trimestre`; anos com exame fecham com `exame_final` do `3_trimestre`; recurso fecha com `exame_recurso` do `3_trimestre`; e o 4º ano médio técnico fecha com `nota_pap` do `3_trimestre`. Assim que esse gatilho de fechamento dispara para qualquer matéria aplicável, o backend calcula **todas** as matérias aplicáveis daquele ano/tipo em um único evento idempotente — não apenas a matéria que recebeu a nota-gatilho. Qualquer referência da fórmula que ainda não tenha nota registrada, em qualquer matéria aplicável, é calculada como `0` naquele momento (a substituição por zero não fica restrita à matéria despertadora); as lacunas preenchidas são registradas em `resultados_materias.notas_substituidas_zero`. Isso significa que a matéria/momento cujo lançamento efetivamente dispara o fechamento do ano determina, na prática, quais lacunas de outras matérias ainda pendentes são zeradas — comportamento intencional para evitar que o ano fique indefinidamente pendente por uma nota nunca lançada. A fórmula sempre lê notas do ano letivo atual, da mesma academia, do mesmo estudante, da matéria avaliada e de categorias extraídas da própria fórmula.

#### 15.1.4 Execução automática por lançamento de notas

1. A academia registra/atualiza nota; o backend valida ano letivo, estudante, matéria, categoria, período, escala numérica e pertencimento ao `ano_escolar_fundamental` ou `ano_escolar_medio` atual do estudante.
2. O backend infere o nível acadêmico do estudante para execução: Superior tem prioridade quando há vínculo/status superior; depois Médio; caso contrário Fundamental.
3. Para Superior, o backend transforma `semestre_atual` em `[n]_semestre` e valida esse período contra o curso.
4. O backend busca regras aplicáveis à academia, ao `nivel` e ao escopo acadêmico atual. Para `fundamental` e `medio`, essa busca é sempre resolvida pelo catálogo fixo do sistema; se a categoria lançada não despertar uma regra fixa, a execução termina sem consultar regras configuráveis/legadas. Para `superior`, a busca usa as regras configuráveis ativas da academia.
5. A execução automática da raiz continua quando a categoria da nota registrada é a `nota_despertadora` da raiz. No padrão escolar fixo, isso significa `prova_trimestral` no 3º trimestre para anos regulares, `exame_final` para anos com exame e `nota_pap` no `4_ano_medio` técnico.
6. Descendentes só são consideradas se a etapa anterior reprovou. A descendente escolar fixa `exame_recurso` também pode ser despertada diretamente por lançamento de `exame_recurso`, mas somente para matérias reprovadas na avaliação final anterior; notas ausentes exigidas pela fórmula dessa etapa e dessa matéria também são substituídas por zero no snapshot da avaliação.
7. Para cada regra executável, o backend resolve todas as matérias aplicáveis e só registra a avaliação automática quando o conjunto está completo para a fórmula da etapa.
8. O resultado de cada matéria compara `nota_final` com `nota_minima_aprovacao`; a primeira matéria que chega ao gatilho não fecha sozinha o ano/tipo.
9. A decisão geral, a `nota_final` agregada e a progressão/conclusão do estudante são derivadas do conjunto completo de resultados por matéria e, no Superior, das condições de pendência.
10. Se a avaliação já existir no escopo idempotente completo, o backend não duplica o registro.

#### 15.1.5 Modelos escolares fixos de avaliação final por ano

Para escolas (`fundamental` e `medio`), a avaliação final não é configurável pela academia. O backend monta regras fixas em `regraAvaliacaoFinalEscolarFixa`, calcula o resultado **por matéria** e grava a etapa pública indicada em `type`. Em todas as fórmulas abaixo, cada referência lê a nota daquela mesma matéria, no ano letivo atual, no estudante e academia avaliados.

Convenções usadas nas fórmulas:

- `NP1`, `NP2`, `NP3` = `[nota_professor,1_trimestre]`, `[nota_professor,2_trimestre]`, `[nota_professor,3_trimestre]`.
- `PT1`, `PT2`, `PT3` = `[prova_trimestral,1_trimestre]`, `[prova_trimestral,2_trimestre]`, `[prova_trimestral,3_trimestre]`.
- `EF3` = `[exame_final,3_trimestre]`.
- `ER3` = `[exame_recurso,3_trimestre]`.
- `PAP3` = `[nota_pap,3_trimestre]`.
- A média trimestral regular é sempre `(nota_professor + prova_trimestral) / 2` em cada trimestre.
- A avaliação com exame mantém o 1º e 2º trimestres regulares e substitui a prova trimestral do 3º trimestre pelo exame final, isto é, o 3º trimestre vira `(nota_professor_3 + exame_final_3) / 2`.
- O `exame_recurso` não é uma média com notas anteriores: quando permitido, a nota final da etapa de recurso é exatamente a nota `exame_recurso` do 3º trimestre.

Fórmulas textuais exatamente no formato usado pelo backend:

```text
Regular sem exame:
(((([nota_professor,1_trimestre]+[prova_trimestral,1_trimestre])/2)+(([nota_professor,2_trimestre]+[prova_trimestral,2_trimestre])/2)+(([nota_professor,3_trimestre]+[prova_trimestral,3_trimestre])/2))/3)

Com exame final:
(((([nota_professor,1_trimestre]+[prova_trimestral,1_trimestre])/2)+(([nota_professor,2_trimestre]+[prova_trimestral,2_trimestre])/2)+(([nota_professor,3_trimestre]+[exame_final,3_trimestre])/2))/3)

Com exame de recurso:
[exame_recurso,3_trimestre]

PAP do 4º ano médio técnico:
[nota_pap,3_trimestre]
```

As mesmas fórmulas, em notação didática:

```text
Regular sem exame = (((NP1 + PT1) / 2) + ((NP2 + PT2) / 2) + ((NP3 + PT3) / 2)) / 3
Com exame final   = (((NP1 + PT1) / 2) + ((NP2 + PT2) / 2) + ((NP3 + EF3) / 2)) / 3
Com recurso       = ER3
PAP técnico       = PAP3
```

Tabela completa dos modelos fixos por ano escolar:

| Nível | Ano acadêmico | Categorias aceitas para notas | Etapa raiz (`type`) | Gatilho da etapa raiz | Fórmula da etapa raiz | Mínima | Recurso? | Fórmula do recurso | Gatilho do recurso | Mínima do recurso |
|---|---|---|---|---|---|---:|---|---|---|---:|
| Fundamental | `1_ano_fundamental` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 5 | Não | — | — | — |
| Fundamental | `2_ano_fundamental` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 5 | Não | — | — | — |
| Fundamental | `3_ano_fundamental` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 5 | Não | — | — | — |
| Fundamental | `4_ano_fundamental` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 5 | Não | — | — | — |
| Fundamental | `5_ano_fundamental` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 5 | Não | — | — | — |
| Fundamental | `6_ano_fundamental` | `nota_professor`, `prova_trimestral`, `exame_final`, `exame_recurso` | `normal` | `exame_final` | Com exame final | 5 | Sim, apenas para matérias reprovadas na etapa `normal` | `ER3` | `exame_recurso` | 5 |
| Fundamental | `7_ano_fundamental` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 10 | Não | — | — | — |
| Fundamental | `8_ano_fundamental` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 10 | Não | — | — | — |
| Fundamental | `9_ano_fundamental` | `nota_professor`, `prova_trimestral`, `exame_final`, `exame_recurso` | `normal` | `exame_final` | Com exame final | 10 | Sim, apenas para matérias reprovadas na etapa `normal` | `ER3` | `exame_recurso` | 10 |
| Médio | `1_ano_medio` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 10 | Não | — | — | — |
| Médio | `2_ano_medio` | `nota_professor`, `prova_trimestral` | `normal` | `prova_trimestral` | Regular sem exame | 10 | Não | — | — | — |
| Médio | `3_ano_medio` | `nota_professor`, `prova_trimestral`, `exame_final`, `exame_recurso` | `normal` | `exame_final` | Com exame final | 10 | Sim, apenas para matérias reprovadas na etapa `normal` | `ER3` | `exame_recurso` | 10 |
| Médio técnico | `4_ano_medio` | `nota_pap` | `normal` | `nota_pap` | `PAP3` | 10 | Não | — | — | — |

Observações importantes que vêm diretamente do comportamento fixo do backend:

- Nos anos sem exame, somente a `prova_trimestral` do 3º trimestre é período de fechamento; lançamentos de `prova_trimestral` no 1º ou 2º trimestre não disparam avaliação final automática. Quando esse gatilho dispara para qualquer matéria aplicável, o backend fecha o conjunto inteiro de matérias aplicáveis naquele mesmo momento, zerando (`notas_substituidas_zero`) qualquer referência de fórmula ainda sem nota lançada em qualquer uma delas.
- Nos anos com exame (`6_ano_fundamental`, `9_ano_fundamental` e `3_ano_medio`), a etapa raiz usa `exame_final` no lugar da prova trimestral do 3º trimestre. A prova trimestral do 3º trimestre pode existir como categoria, mas não entra nessa fórmula com exame.
- O recurso existe somente para `6_ano_fundamental`, `9_ano_fundamental` e `3_ano_medio`, depende de reprovação anterior na etapa `normal` e recalcula somente as matérias reprovadas. Se a matéria já foi aprovada na etapa `normal`, lançar `exame_recurso` para ela é inválido.
- O `4_ano_medio` só tem modelo fixo de avaliação final quando o curso médio é técnico; nessa situação a etapa final é a Prova de Aptidão Profissional (`nota_pap`) e não há avaliação regular por trimestres, exame final nem recurso.
- A aprovação geral escolar exige aprovação em todas as matérias avaliadas pela etapa aplicável; escolas não usam aprovação com pendência.

#### 15.1.6 Fundamental

- O escopo é `ano_escolar_fundamental` atual do estudante (`1_ano_fundamental` a `9_ano_fundamental`).
- O catálogo avaliativo fundamental é fixo do sistema; rotas configuráveis de regras não aceitam criação/edição/remoção para Fundamental. Regras superiores não aceitam `anos_academicos`.
- O backend avalia cada matéria fundamental ativa aplicável ao ano do estudante, respeitando `materias_aplicaveis` se configurado.
- Cada matéria recebe `nota_final` própria; aprovação direta exige que todas as matérias avaliadas atinjam a mínima.
- Uma ou mais matérias abaixo da mínima reprovam a etapa e podem acionar regra descendente por matéria reprovada.
- Fundamental não permite aprovação com pendência: regra do Ensino Primário e Iº Ciclo não tem `limite_materias_pendentes` e matérias do Ensino Primário e Iº Ciclo não aceitam `pendencia_permitida`/`pendencia_nivel_conclusao`.
- Aprovado em ano intermediário progride para o próximo ano do Ensino Primário e Iº Ciclo. Se a academia não oferta o próximo ano, o evento registra o motivo `academia_sem_oferta_do_proximo_ano_academico_fundamental`, mantém o ciclo em andamento e não adiciona turma automaticamente.
- Aprovado no `9_ano_fundamental` finaliza o ciclo do Ensino Primário e Iº Ciclo. Reprovado permanece no mesmo ano.

#### 15.1.7 Médio

- O escopo é o `ano_escolar_medio` atual do estudante, validado contra o curso médio ativo vinculado.
- O backend avalia matérias médias ativas do curso e ano atual conforme o padrão fixo escolar.
- O `exame_recurso` fixo recalcula apenas matérias reprovadas na `avaliacao_final` anterior; matéria aprovada não pode receber recurso.
- Médio escolar não permite matérias dependentes nem aprovação com pendência: `pendencia_permitida` e `pendencia_nivel_conclusao` são exclusivos do Superior.
- O `4_ano_medio` técnico usa apenas `nota_pap` (`Prova de Aptidão Profissional`) como avaliação final, com aprovação por `nota_pap >= 10`, sem trimestres, prova trimestral, exame final ou recurso. Para lançar PAP, a academia deve ter uma matéria média vinculada ao curso técnico com `anos_academicos: ["4_ano_medio"]`; o backend permite esse caso somente para curso médio de modelo `tecnico` e rejeita `4_ano_medio` em cursos não técnicos ou misturado a outros anos.

Cenários típicos do Médio:

| Cenário | Resultado funcional |
|---|---|
| Matéria reprovada na avaliação final | Resultado por matéria fica reprovado e a decisão geral segue a regra escolar vigente, sem classificação curricular especial. |
| Matéria reprovada e aprovada em etapa descendente aplicável | A cadeia registra a nova etapa e a aprovação da descendente permite progressão/conclusão conforme a regra escolar vigente. |
| Matéria reprovada sem descendente aplicável | Reprovação no ano/etapa escolar conforme padrão fixo. |
| `4_ano_medio` técnico com `nota_pap >= 10` | Aprovação e conclusão do médio técnico. |
| `4_ano_medio` técnico com `nota_pap < 10` | Reprovação no ano final técnico. |

#### 15.1.8 Superior

- O escopo é o curso superior ativo e o `semestre_atual` do estudante, convertido para `1_semestre`, `2_semestre`, etc.
- O backend avalia matérias superiores ativas do curso cujo `periodo` corresponde ao semestre atual.
- Fórmulas superiores não declaram período; o período é preenchido automaticamente para cada matéria avaliada.
- Aprovação direta exige todas as matérias avaliadas com nota final maior ou igual à mínima.
- Reprovação em matéria aciona descendentes aplicáveis; descendentes também trabalham por matéria e podem ser restringidas por `materias_aplicaveis`.
- Após esgotar a cadeia superior, o estudante pode aprovar com pendência se o total de reprovações couber em `limite_materias_pendentes` e todas as matérias reprovadas permitirem pendência.
- Reprovação por limite excedido ou matéria sem pendência permitida mantém o estudante no mesmo `semestre_atual` e não altera o status superior.
- Aprovação em semestre intermediário incrementa `semestre_atual` e recalcula `ano_superior`; aprovação no último semestre finaliza o ciclo superior.
- Pendência de curso anterior permanece histórica e não bloqueia o curso atual.

#### 15.1.9 Regras descendentes por matéria

Regra descendente é qualquer regra com `aplica_se_reprovado_em_type`. Ela representa uma etapa posterior da cadeia e só roda quando a etapa ascendente indicada reprovou. A descendente herda a lógica por matéria: calcula notas para matérias aplicáveis, compara cada resultado com a mínima e grava `type`/regra/fórmula usados naquela etapa.

Pontos importantes:

- A descendente não é uma média global do estudante; ela recalcula matérias no escopo da regra.
- `materias_aplicaveis` funciona como filtro: matéria fora da lista não é recalculada naquela etapa.
- A cadeia termina quando não há descendente ativa aplicável, quando a etapa anterior aprovou ou quando faltam notas para calcular a próxima etapa.
- Ao final da última etapa reprovada, apenas o Superior avalia se a reprovação vira pendência; Fundamental e Médio escolar permanecem reprovados quando não atendem ao padrão fixo.
- Exemplo: raiz `avaliacao_final` reprova Matemática e Física; descendente `avaliacao_final_com_exame` com `materias_aplicaveis=[Matemática]` recalcula somente Matemática. Física continua com o resultado anterior para a decisão final/pendência.

#### 15.1.10 Resultados por matéria, eventos, projeções e auditoria

Cada avaliação final gravada deve ser explicada pelos itens de `resultados_materias`, não por média global única. Cada item contém, no mínimo, `materia_id`, `nota_final`, `aprovado`, `type`, `formula_snapshot`, `regra_avaliacao_final_id`, `pendencia_permitida` e, quando aplicável, `notas_substituidas_zero` com as referências calculadas como zero por ausência de lançamento no momento do gatilho e, quando a reprovação por faltas está ligada e o limite foi ultrapassado, `notas_zeradas_por_faltas` (lista de `categoria`, `periodo`, `total_faltas` e `limite_faltas`) com as notas lidas como zero por excesso de faltas. A projeção também mantém `nota_final` agregada como média dos itens calculados para compatibilidade/consulta resumida, mas a decisão funcional é por matéria.

Eventos `AvaliacaoFinalEscolar` e `AvaliacaoFinalSuperior` preservam snapshots de regra, fórmula, notas calculadas, progressão e pendências geradas. Alterações posteriores de regra, matéria ou nota não reescrevem silenciosamente decisões já registradas; ajustes exigem fluxo operacional próprio/rebuild controlado.

#### 15.1.11 Pendências de matérias

Pendências existem apenas para o Superior. Elas são consideradas depois de reprovação na cadeia aplicável e só são criadas quando a decisão final superior é aprovação com pendência. Se o estudante reprova totalmente, nenhuma nova pendência é criada.

A pendência carrega funcionalmente: estudante, matéria, academia, curso, `nivel`, ano letivo, escopo acadêmico (`periodo_superior`), regra/evento de origem, status `pendente`, dados de origem/snapshot e timestamps. Há proteção contra duplicidade aberta no mesmo estudante, matéria, curso, nível, ano letivo e escopo. A estrutura também possui campos de baixa (`baixada_por_event_id`, `updated_at`) para histórico, mas a documentação funcional reconhece uma limitação atual: **não há rota pública consolidada de regularização/baixa de pendência exposta nesta documentação de API**. Portanto, o sistema já persiste e consulta a base de pendências abertas/históricas, mas a regularização operacional precisa ser implementada ou conduzida por fluxo administrativo/evento específico antes de ser tratada como rotina pública.

#### 15.1.12 Bloqueio por `pendencia_nivel_conclusao` e regularização

`pendencia_nivel_conclusao` pertence à matéria e deve ser usado para identificar pendências bloqueantes do curso atual. Funcionalmente:

- No Superior, pendência aberta cujo limite coincide com semestre/período conclusivo bloqueia conclusão automática até baixa.
- Aprovação com pendência pode permitir progressão intermediária, mas não deve permitir conclusão com pendência bloqueante do curso atual.
- Pendências não bloqueantes permitem progressão conforme regra de avaliação, desde que pertençam a escopo anterior e dentro do limite funcional definido.
- Pendências de curso anterior são históricas e não bloqueiam o curso atual.
- Regularização de pendência é diferente de avaliação final normal: deve avaliar a matéria pendente, registrar evento próprio auditável, baixar a pendência se aprovada e manter aberta se reprovada. Como limitação atual, esse fluxo ainda não está exposto como endpoint público completo; ao ser implementado, deve reutilizar os dados de origem da pendência e retomar progressão/conclusão quando não restarem pendências relevantes abertas.

#### 15.1.13 Cenários de erro e validação

Devem falhar com erro de validação ou bloqueio funcional:

- Payload de regra com `tipo_ensino`; use `nivel`.
- Academia mista criando regra sem `nivel` ou tentando criar regra `superior`.
- Academia não mista criando regra de nível incompatível com sua configuração.
- `anos_academicos` ausente em regra do Ensino Primário e Iº Ciclo ou presente em Médio/Superior.
- `limite_materias_pendentes` enviado em regra escolar, ausente em regra superior ou negativo.
- `materias_aplicaveis` fora do escopo do curso/ano/período aplicável deve ser tratada como configuração inválida ou ineficaz operacionalmente; QA deve validar esse cenário contra a base de matérias da academia.
- Descendente órfã, descendente que aponta para si mesma, ciclo de dependências ou escopo do Ensino Primário e Iº Ciclo diferente da raiz.
- Fórmula Fundamental/Médio sem período explícito (`[categoria]`).
- Fórmula Superior com período explícito (`[categoria,periodo]`).
- Fórmula com categoria inexistente, período inválido, divisão por zero, caracteres fora da gramática ou categorias enviadas que não batem com a fórmula.
- Tentativa de criar pendência em matéria fundamental.
- Tentativa de criar duplicidade de pendência aberta no mesmo escopo.
- Tentativa de concluir/progredir em desacordo com pendência bloqueante do curso atual.

#### 15.1.14 Consultas

- `GET /avaliacoes` → registros de avaliação final, com filtros por `nivel`, ano letivo, ano/período acadêmico atual, turma, academia e `type`. O filtro legado `tipo_ensino` é rejeitado no handler atual.
- `GET /aprovacoes` → apenas aprovados (`aprovado = TRUE`) com os mesmos filtros.
- `GET /reprovacoes` → reprovações definitivas; reprovações intermediárias com descendente ativa posterior não aparecem como definitivas até a cadeia terminar.
- `GET /academia/avaliacao-final/disponibilidade` → se a avaliação final está disponível para a instituição (seção 15.2).

**Escopo por academia:** usuário autenticado como academia só consulta/gerencia dados da própria academia. Admin pode consultar de forma ampla com filtros.
### Regras de Negócio — Avaliação Final


#### 15.1.15 Decisão futura para correção de notas após avaliação final

Na versão atual do sistema, notas permanecem imutáveis: elas podem ser criadas e consultadas, mas não há endpoint público, administrativo, batch ou assíncrono para editar, eliminar, restaurar ou substituir notas já registradas. Portanto, esta seção é uma decisão de produto para uma funcionalidade futura de correção de notas; ela não descreve um comportamento já implementado.

Quando uma funcionalidade de correção/edição de notas for especificada no futuro, ela deve verificar se o ano letivo ativo da academia ainda é o mesmo ano letivo da nota corrigida e da avaliação final já registrada para aquele estudante, matéria e escopo. Se for o mesmo ano letivo, a avaliação daquela matéria deve ser recalculada com a nota corrigida, e o resultado deve ser persistido como um novo evento auditável de reavaliação, distinto do evento original de avaliação final. O evento original deve permanecer preservado para auditoria. Se o ano letivo ativo já tiver avançado, a reavaliação automática não deve ocorrer; esse cenário deve ser definido junto com a própria funcionalidade de edição de notas. Qualquer implementação futura de edição/correção de notas deve reutilizar esta regra em vez de introduzir comportamento divergente sem revisão de produto.

### 15.2 Regras de Avaliação Final

A avaliação final é **fixa no código** nos dois níveis. Ninguém cria, edita nem remove regras ou categorias.

| Regra | Detalhe |
| --- | --- |
| Escolar | Padrão único para todas as escolas |
| Superior | Cada instituição tem o seu **mecanismo** no código (`internal/avaliacaosuperior`), ligado pelo `codigo_academia` e feito a partir da guia de avaliação que ela enviou |
| Instituição sem mecanismo | A avaliação final **não é calculada** e não há padrão alternativo. As notas continuam a ser lançadas; avaliações já gravadas ficam como estão e não são recalculadas |
| Aprovação exige as notas da fórmula | Cada `[categoria]` exige nota no semestre da cadeira |
| Aprovação | `nota_final >= nota_minima_aprovacao`; `observacao` não altera o resultado |
| Superior progride por semestre | `ano_superior = ceil(semestre_atual / 2)`; reprovar mantém o nível; aprovar no último finaliza o ciclo |

#### GET /academia/avaliacao-final/disponibilidade

Academia e secretário com `avaliacoes.ver`. Resposta `200`: `{ "disponivel": true }` ou `{ "disponivel": false, "mensagem": "Avaliação final indisponível no momento." }`. Escolas recebem sempre `true`.

#### GET /dominis/avaliacao-final/sem-mecanismo

Qualquer administrador do Spuri. Resposta `200`: `{ "data": [ { "codigo_academia", "nome", "status" } ], "total" }` com as instituições superiores (não eliminadas) sem mecanismo.

### Progressão semestral do ensino superior na avaliação final

Para `tipo_ensino = "superior"`, a avaliação final automática usa `semestre_atual` como unidade de progressão. O backend converte o inteiro armazenado no estudante para o período `[n]_semestre` (por exemplo, `semestre_atual = 3` vira `3_semestre`) e esse período deve existir em `curso.periodos`.

Regras superiores usam `nivel = "superior"` e não recebem `anos_academicos`; o backend infere o período semestral (`1_semestre`, `2_semestre`, ...) pela matéria/curso avaliado. Fundamental continua declarando `anos_academicos` como array simples de anos (`[n]_ano_fundamental`), médio passa a declarar `anos_academicos` como lista de escopos por curso (`[{"curso_id":"...","anos_academicos":["1_ano_medio"]}]`) e superior continua sem aceitar `anos_academicos`. A unicidade da avaliação final superior considera estudante, academia, ano letivo, `tipo_ensino`, semestre avaliado e `type`, portanto uma avaliação de `1_semestre` não bloqueia a posterior avaliação de `2_semestre` no mesmo ano letivo.

Na aprovação superior, o backend incrementa `semestre_atual` quando ainda existe próximo semestre no curso e recalcula `ano_superior = ceil(semestre_atual / 2)`. Assim, `1_semestre → semestre_atual = 2` mantém `1_ano_superior`, enquanto `2_semestre → semestre_atual = 3` muda para `2_ano_superior`. Na aprovação no último semestre, `status_superior` passa para `finalizado`; na reprovação, `semestre_atual`, `ano_superior` e `status_superior` permanecem inalterados.

O cliente não envia `proximo_ano_academico`, `proximo_semestre_atual` nem resultado de aprovação: a fórmula da regra calcula `nota_final`, compara com `nota_minima_aprovacao` e emite o evento auditável com `semestre_atual`, `proximo_semestre_atual`, `ano_superior_antes` e `ano_superior_depois` para rebuild determinístico.

### Execução automática da avaliação final

Não existe rota pública/registrada para executar avaliação final manualmente. Em `cmd/server/main.go`, o professor registra notas (`POST /professor/notas`); a avaliação final é disparada automaticamente pelo backend quando uma nota é registrada.

**Por que o cliente não envia `type` para executar avaliação final:**

- O `type` da avaliação final executada (`avaliacao_final`, `avaliacao_final_com_exame`, `avaliacao_final_com_recurso`, etc.) vem da regra aplicável, não do payload de uma requisição manual.
- Ao registrar notas, o backend identifica o estudante, infere o `tipo_ensino`, descobre o ano acadêmico atual e busca todas as regras ativas aplicáveis àquele ano.
- A cadeia precisa ter exatamente uma regra raiz, isto é, a regra sem `aplica_se_reprovado_em_type`. A raiz pode declarar `nota_despertadora`, cujo valor é o `codigo` da categoria de nota que autoriza o disparo automático.
- O processamento automático começa na raiz somente quando a categoria da nota registrada é igual a `nota_despertadora`. Regras antigas sem esse campo não despertam automaticamente por nota.
- `nota_despertadora` é configurável apenas em regra raiz superior; regras dependentes/descendentes superiores rejeitam esse campo. No padrão escolar fixo, a descendente `exame_recurso` é despertada diretamente por `exame_recurso` quando já existe reprovação anterior na `avaliacao_final`.
- Cada regra dependente é alcançada pelo campo `aplica_se_reprovado_em_type`: por exemplo, `avaliacao_final_com_recurso` pode depender de reprovação em `avaliacao_final`, e `avaliacao_final_com_exame` pode depender de reprovação em `avaliacao_final_com_recurso`.
- O backend só executa uma dependente quando encontra reprovação no `type` pré-requisito. Se o pré-requisito aprovou, a dependente é encerrada e não executa. Se o pré-requisito ainda não existe, a dependente aguarda.
- Portanto, no Superior a ordem correta não é decidida pelo cliente nem pela categoria da nota recém-registrada; ela é calculada a partir da cadeia de regras configurada até a raiz. No escolar fixo, `prova_trimestral`, `exame_final`, `exame_recurso` e `nota_pap` seguem os gatilhos oficiais por ano acadêmico. Se uma categoria escolar não corresponder a um gatilho fixo, o backend não consulta regras configuráveis/legadas como fallback.

**Regras de execução automática:**

- Se não houver regra ativa aplicável no Superior, ou regra fixa despertada no escolar, nenhuma avaliação final é registrada.
- Se a regra raiz aplicável não tiver `nota_despertadora`, ou se a categoria da nota não corresponder ao código configurado, nenhuma avaliação final automática de raiz é registrada naquele lançamento. Exceção escolar: `exame_recurso` pode despertar a etapa fixa de recurso quando houver reprovação anterior.
- Se a cadeia aplicável não tiver exatamente uma raiz, o backend retorna erro para evitar ambiguidade.
- O backend evita duplicidade por `codigo_estudante`, `codigo_academia`, `ano_lectivo`, `tipo_ensino`, `ano_academico_atual` e `type`.
- Quando a categoria lançada é o gatilho da regra executada, notas exigidas pela fórmula e ausentes para a mesma matéria são substituídas por `0`, registradas em `resultados_materias.notas_substituidas_zero` e a avaliação não fica pendente indefinidamente.
- **Reprovação por faltas:** quando a academia definiu o limite de faltas e ligou a reprovação por faltas (seção 14), antes de preencher lacunas com `0` o backend soma as faltas do estudante, no ano letivo, por matéria e período. Se o total de um período ultrapassar o limite (`total > limite`), a nota desse período é lida como `0` no cálculo: no escolar, a categoria `nota_professor`; no superior, a categoria `exame_final`. As demais categorias não são afetadas, e cada nota zerada é registrada em `resultados_materias.notas_zeradas_por_faltas`. A regra atua no momento do cálculo de cada avaliação; como uma avaliação já gravada para o mesmo estudante, ano letivo e tipo de regra nunca é recalculada, registar ou corrigir faltas depois, corrigir uma nota ou ligar a regra depois não altera o resultado já gravado.
- O gatilho da raiz executa somente a raiz; regras descendentes aguardam o próprio gatilho aplicável (por exemplo, `exame_recurso` no escolar fixo) e só executam se a etapa anterior já registrou reprovação para a matéria.
- Quando uma regra é executada, o backend calcula `nota_final`, define `aprovado = nota_final >= nota_minima_aprovacao`, calcula o próximo ano acadêmico e persiste o evento com snapshot da regra.
- O registro de nota retorna o campo `avaliacoes_finais_automaticas` com os resultados automáticos disparados naquele request. Para fundamental aprovado com próximo ano global ainda não ofertado pela academia, o item inclui `motivo_progressao = "academia_sem_oferta_do_proximo_ano_academico_fundamental"` e `sem_oferta_do_proximo_ano_academico_na_academia = true`; o estudante permanece em andamento no próximo ano global e não recebe turma automática.

**Exemplo de resposta parcial de `POST /professor/notas` quando uma avaliação é disparada:**

```json
{
  "message": "nota registrada com sucesso",
  "estudante": "ABC1234",
  "categoria": "nota_exame_final",
  "periodo": "3_trimestre",
  "avaliacoes_finais_automaticas": [
    {
      "message": "avaliação final registrada automaticamente",
      "tipo_ensino": "fundamental",
      "type": "avaliacao_final",
      "aprovado": true,
      "nota_final": 12.5,
      "nota_minima_aprovacao": 10,
      "resultado": "aprovado → 4_ano_fundamental",
      "turmas_removidas": ["T1A"],
      "motivo_progressao": "academia_sem_oferta_do_proximo_ano_academico_fundamental",
      "sem_oferta_do_proximo_ano_academico_na_academia": true
    }
  ]
}
```

---
### Avaliação final por matéria e pendências

A avaliação final automática calcula uma `nota_final` independente por matéria (`materia_id`) quando uma nota é lançada. O backend resolve o escopo da regra (fixa no código), carrega somente as matérias aplicáveis ao estudante e filtra as notas por `materia_disciplinar_id`, em vez de usar uma massa única de notas do estudante.

**Regras por nível:**

- `nivel` é o campo oficial de escopo das regras (`fundamental`, `medio` ou `superior`).
- `tipo_ensino` é legado e não é aceito nos payloads de criação/edição de regra.
- `materias_aplicaveis` pode restringir uma regra descendente às matérias de recuperação/recurso.
- `limite_materias_pendentes` é obrigatório para Superior configurável e define quantas reprovações finais podem virar pendência; escolas usam padrão fixo do sistema.

**Fórmula e matérias:**

- Fundamental e médio usam referências no formato `[categoria,periodo]`.
- Superior pode usar `[categoria]`; o backend infere o período a partir da matéria avaliada.
- O resultado automático inclui `resultados_materias`, com `materia_id`, `nota_final`, `aprovado`, `type`, `formula_snapshot`, `regra_avaliacao_final_id` e `pendencia_permitida`.
- Para Superior, se todas as reprovações finais couberem em `limite_materias_pendentes` e todas as matérias reprovadas permitirem pendência, o evento é registrado com `aprovado=true` e `aprovado_com_pendencia=true`.
- Pendências geradas são projetadas em `projection_materias_pendentes`, com proteção contra duplicidade aberta para o mesmo estudante, matéria, curso, nível, ano letivo e escopo acadêmico.

**Exemplo de regra média com pendência:**

```json
{
  "type": "normal",
  "nome": "Fechamento anual do médio",
  "nivel": "medio",
  "limite_materias_pendentes": 2,
  "nota_minima_aprovacao": 10,
  "formula": "([prova,1_trimestre]+[prova,2_trimestre]+[prova,3_trimestre])/3"
}
```


```json
{
  "type": "normal",
  "nome": "Fechamento anual do médio",
  "nivel": "medio",
  "limite_materias_pendentes": 2,
  "nota_minima_aprovacao": 10,
  "formula": "([prova,1_trimestre]+[prova,2_trimestre]+[prova,3_trimestre])/3"
}
```


**Exemplo de regra superior com período inferido:**

```json
{
  "type": "normal",
  "nome": "Fechamento semestral superior",
  "nivel": "superior",
  "limite_materias_pendentes": 1,
  "nota_minima_aprovacao": 10,
  "formula": "([prova]+[trabalho])/2"
}
```

---

### GET /avaliacoes

Lista avaliações finais. Escopo varia por tipo de usuário.

**Proteção**: autenticado (qualquer tipo)

**Query Params:**

- `tipo_ensino` — filtro: `fundamental`, `medio`, `superior`
- `ano_letivo` — filtra por ano letivo
- `ano_academico_atual` — filtra pelo ano acadêmico em que o estudante foi re/aprovado
- `codigo_turma` — filtra por turma (requer `codigo_academia` em consultas admin)
- `codigo_academia` — filtro de academia (admin); para academia autenticada, este filtro é sempre forçado ao seu próprio código
- `type` — filtra o tipo de avaliação final (`avaliacao_final`, `avaliacao_final_com_exame`, `avaliacao_final_com_recurso`, etc.)
- `limit` — quantidade máxima de itens retornados (padrão: 50; máximo: 100)
- `offset` — deslocamento inicial para paginação (padrão: 0)


**Request:** sem payload
**Response 200:**

```json
{
  "avaliacoes": [AvaliacaoFinalDTO],
  "total": 50,
  "total_geral": 240,
  "limit": 50,
  "offset": 0
}
```

`total` é a quantidade de avaliações retornadas na página atual. `total_geral` é a contagem total de avaliações no escopo e filtros aplicados, ignorando `limit`/`offset`.

---

### GET /aprovacoes

Lista apenas avaliações com `aprovado = true`.

**Proteção**: autenticado (qualquer tipo)

**Query Params:**

- `tipo_ensino` — filtro: `fundamental`, `medio`, `superior`
- `ano_letivo` — filtra por ano letivo
- `ano_academico_atual` — filtra pelo ano acadêmico em que o estudante foi aprovado
- `codigo_turma` — filtra por turma (requer `codigo_academia` em consultas admin)
- `codigo_academia` — filtro de academia (admin); para academia autenticada, este filtro é sempre forçado ao seu próprio código
- `type` — filtra o tipo de avaliação final (`avaliacao_final`, `avaliacao_final_com_exame`, `avaliacao_final_com_recurso`, etc.)
- `limit` — quantidade máxima de itens retornados (padrão: 50; máximo: 100)
- `offset` — deslocamento inicial para paginação (padrão: 0)


**Request:** sem payload
**Response 200:**

```json
{
  "aprovacoes": [AvaliacaoFinalDTO],
  "total": 35,
  "total_geral": 180,
  "limit": 50,
  "offset": 0
}
```

`total` é a quantidade de aprovações retornadas na página atual. `total_geral` é a contagem total de aprovações no escopo e filtros aplicados, ignorando `limit`/`offset`.

---

### GET /reprovacoes

Lista apenas avaliações com `aprovado = false`.

**Proteção**: autenticado (qualquer tipo)

**Query Params:**

- `tipo_ensino` — filtro: `fundamental`, `medio`, `superior`
- `ano_letivo` — filtra por ano letivo
- `ano_academico_atual` — filtra pelo ano acadêmico em que o estudante foi reprovado
- `codigo_turma` — filtra por turma (requer `codigo_academia` em consultas admin)
- `codigo_academia` — filtro de academia (admin); para academia autenticada, este filtro é sempre forçado ao seu próprio código
- `type` — filtra o tipo de avaliação final (`avaliacao_final`, `avaliacao_final_com_exame`, `avaliacao_final_com_recurso`, etc.)
- `limit` — quantidade máxima de itens retornados (padrão: 50; máximo: 100)
- `offset` — deslocamento inicial para paginação (padrão: 0)


**Request:** sem payload
**Response 200:**

```json
{
  "reprovacoes": [AvaliacaoFinalDTO],
  "total": 15,
  "total_geral": 60,
  "limit": 50,
  "offset": 0
}
```

`total` é a quantidade de reprovações retornadas na página atual. `total_geral` é a contagem total de reprovações no escopo e filtros aplicados, ignorando `limit`/`offset`.

---


### GET /avaliacoes-estudante/:codigo

Retorna avaliações finais de um estudante específico.

**Proteção**: autenticado + academia ou admin

**Query Params:**

- `limit` — quantidade máxima de itens retornados (padrão: 50; máximo: 100)
- `offset` — deslocamento inicial para paginação (padrão: 0)

**Request:** sem payload
**Response 200:**

```json
{
  "codigo_estudante": "ABC1234",
  "nome": "string",
  "avaliacoes": [AvaliacaoFinalDTO],
  "total": 3,
  "total_geral": 9,
  "limit": 50,
  "offset": 0
}
```

`total` é a quantidade de avaliações retornadas na página atual. `total_geral` é a contagem total de avaliações desse estudante no escopo permitido ao usuário, ignorando `limit`/`offset`.

---

---

## 16. Admins

> **Desde a 2B-4 (Tarefa 145):** o administrador é gravado direto em `projection_admins`, com a auditoria na mesma transação (`auditoria_crud`); a ação administrativa (`AcaoAdminRegistrada`) vira ação de auditoria e incrementa `total_acoes_realizadas`. Os eventos antigos do admin FPP continuam legíveis no ledger.

### Processos de Negócio — Administração e Integridade

O escopo administrativo é dividido em dois prefixos reais do backend:

- `/dominis` — painel operacional; nesta seção ficam apenas as rotas administrativas que não pertencem a escopos funcionais próprios (gestão de admins, métricas e rebuild de projeções).
- `/admin` — configurações globais do sistema; as rotas de anos letivos permanecem documentadas no escopo próprio de anos letivos.

Todas as rotas abaixo exigem `Authorization: Bearer <token>` de um usuário com `user_type=admin`. Algumas rotas adicionam guards de role:

| Guard | Roles aceitas | Uso real |
| --- | --- | --- |
| `RequireAdmin()` | qualquer admin ativo e com e-mail verificado | Base dos grupos `/dominis` e `/admin` |
| `RequireAdm()` / permissão mínima `adm` | `adm` e `fpp` | Ativar/desativar admins; consultar admins |
| `RequireFPP()` | somente `fpp` | Criar admins, alterar roles e executar rebuilds |

### 16.1 Verificação de Integridade do Ledger

O sistema suporta verificação da cadeia de hashes do ledger para qualquer estudante:

```http
GET /verificar-integridade/:codigo
```

A função SQL `verify_hash_chain` verifica se todos os hashes encadeados são válidos. Se qualquer evento foi adulterado, a verificação retorna `integro = false` indicando a versão onde a cadeia foi quebrada.

> Observação: embora seja uma ferramenta importante para auditoria administrativa, esta rota está registrada no grupo autenticado geral (`/`) e não no grupo `/dominis`.

---

### 16.2 Rebuild de Projeções

Admins com role `fpp` podem reconstruir projeções a partir do ledger.

**Concorrência de rebuild**: o manager permite apenas **1 rebuild por vez** (lock global). Se outro rebuild já estiver em execução, o endpoint síncrono retorna `409 Conflict`.

**Antes de reconstruir**, o sistema verifica a integridade completa do ledger. Se qualquer aggregate estiver com hash chain inválida, o rebuild é abortado.

**Ordem de rebuild recomendada** (respeita dependências):

1. `anos_letivos_academia` (desde a 2B-4; `admins`, `academias` e `contas` deixaram de ser projeções e são tabelas de registro, nunca reconstruídas)

(O contato do estudante vive em `estudante_cadastro`, tabela de registro desde a 2B-5: reconstruir `estudantes` não o apaga.)

2. `estudantes`, `turmas`
3. `solicitacoes_edicao_dados_estudante`
4. `notas`, `faltas`
5. `avaliacao_final`

(`cursos`, `materias` e `categorias_nota` também são tabelas de registro desde a 2B-1.)

A ordem acima reflete a lista explícita usada por `RebuildAllProjections`; novas projeções registradas devem ser incluídas nessa lista para evitar reconstrução apenas pelo fallback alfabético.

#### POST /dominis/projections/rebuild/:name

Reconstrói uma projeção do zero a partir do ledger.

**Proteção**: autenticado + admin role `fpp`

**Path Params:**

- `name` — nome da projeção registrada no projection manager (ex.: `anos_letivos_academia`, `estudantes`, `notas`).

**Request:** sem payload

**Response 200:**

```json
{
  "message": "projeção reconstruída com sucesso",
  "projection": "estudantes"
}
```

**Erros principais:**

| Status | Quando ocorre |
| --- | --- |
| `400`/`422` | `name` vazio ou inválido conforme validação do manager |
| `409` | já existe outro rebuild em andamento |
| `500` | projeção indisponível, falha interna ou integridade do ledger comprometida |

#### POST /dominis/projections/rebuild/:name/async

Enfileira o rebuild de uma projeção para execução em background. Use quando o rebuild puder demorar vários minutos.

**Proteção**: autenticado + admin role `fpp`

**Path Params:**

- `name` — nome da projeção registrada no projection manager (ex.: `admins`, `estudantes`, `notas`).

**Request:** sem payload

**Response 202:**

```json
{
  "message": "rebuild enfileirado com sucesso — use GET /jobs/:id ou GET /jobs/stream para acompanhar o progresso",
  "projection": "admins",
  "job_id": "8a362f5e-cfcd-4968-ab0a-b6a1cfce8812",
  "status": "pending",
  "total_items": 1,
  "poll_url": "/jobs/8a362f5e-cfcd-4968-ab0a-b6a1cfce8812",
  "sse_url": "/jobs/stream"
}
```

**Acompanhamento:**

- `GET /jobs/:id`
- `GET /jobs/stream` (SSE)

---

### 16.3 Regras de Admin

| Regra | Detalhe |
| --- | --- |
| Hierarquia estrita | Um admin só gerencia admins com role estritamente inferior. |
| Email verificado obrigatório para operar | Sem verificação, o middleware bloqueia acesso ao painel. |
| Apenas FPP cria admins | A rota `POST /dominis/register` tem `RequireFPP()` e ainda valida o criador no handler. |
| Apenas FPP altera roles | A rota `PUT /dominis/admin/:id/role` tem `RequireFPP()`. |
| ADM/FPP ativam e desativam | Rotas de ativação/desativação usam `RequireAdm()` e validação hierárquica no aggregate. |
| Não pode desativar a si próprio | Prevenção de bloqueio acidental em `PUT /dominis/admin/:id/desativar`. |
| Não pode alterar o próprio role | Prevenção explícita em `PUT /dominis/admin/:id/role`. |
| Bootstrap único | Primeiro FPP é criado via `POST /bootstrap` com advisory lock. |
| Senha gerada automaticamente | Senha segura gerada com `crypto/rand`, persistida com bcrypt e enviada por email; a resposta HTTP nunca expõe a senha. |
| Falha de email não reverte criação | Se o email de boas-vindas falhar, a API retorna `201` com `aviso="email_nao_enviado"`. |
| Auditoria | Ações administrativas relevantes registram eventos de auditoria no aggregate Admin. |

---

### 16.4 Gestão de administradores

#### POST /dominis/register

Cria um novo admin. Ninguém define a senha: o administrador recebe por e-mail um link de ativação (§3.3).

**Proteção real**: autenticado + admin role `fpp`.

**Request:**

```json
{
  "nome": "string",
  "email": "admin.exemplo@dominio.com",
  "telefone": "923456789",
  "role": "gerente"
}
```

**Validações e regras reais:**

- `nome`, `email`, `telefone` e `role` são obrigatórios.
- `telefone` deve ser informado para qualquer role (`fpp`, `adm` ou `gerente`) e seguir o formato nativo de 9 dígitos, sem DDI.
- `role` deve ser `fpp`, `adm` ou `gerente`.
- O criador deve existir como admin e ter role `fpp`.
- O aggregate também valida hierarquia via `ValidatePermission(role)`.
- Email duplicado retorna conflito.
- A senha temporária não aparece na resposta.
- Se o envio de email falhar (inclusive Brevo não configurado), o admin continua criado e a resposta inclui `aviso="email_nao_enviado"`; use [`POST /dominis/administradores/:id/credenciais/reenviar`](#post-dominisadministradoresidcredenciaisreenviar).
- O e-mail é enviado pelo Brevo, com o link `{FRONTEND_URL}/login`.

**Response 201 — email enviado:**

```json
{
  "message": "administrador criado com sucesso. O link de ativação foi enviado por email.",
  "data": {
    "id": "uuid",
    "nome": "string",
    "email": "admin.exemplo@dominio.com",
    "telefone": "923456789",
    "role": "gerente"
  },
  "credenciais": { "canal": "email", "enviada": true }
}
```

**Response 201 — criado, mas email falhou:**

```json
{
  "message": "administrador criado com sucesso. ATENÇÃO: falha ao enviar o e-mail com as credenciais — use o reenvio de credenciais.",
  "data": {
    "id": "uuid",
    "nome": "string",
    "email": "admin.exemplo@dominio.com",
    "telefone": "923456789",
    "role": "gerente"
  },
  "aviso": "email_nao_enviado",
  "credenciais": { "canal": "email", "enviada": false, "motivo": "canal_indisponivel" }
}
```

#### GET /dominis/admin-lista

Lista todos os admins. Cada item traz `deve_alterar_senha` (boolean).

**Proteção real**: autenticado + admin; o handler exige permissão mínima `adm` (`adm` ou `fpp`).

**Request:** sem payload

**Response 200:**

```json
{
  "admins": [
    {
      "id": "uuid",
      "nome": "string",
      "email": "admin.exemplo@dominio.com",
      "email_verificado": true,
      "role": "adm",
      "status": "ativo",
      "telefone": "+244900000000",
      "telefone_verificado": false,
      "created_at": "2026-01-01T10:00:00Z",
      "updated_at": "2026-01-02T10:00:00Z",
      "created_by": "uuid",
      "total_acoes_realizadas": 12
    }
  ],
  "total": 1
}
```

> Cada item usa o `AdminDTO`, portanto inclui `email_verificado` para indicar se o e-mail do administrador foi confirmado. A serialização remove defensivamente `senha_hash`, embora o DTO já não exponha esse campo.

> Administradores com `status = deletado` **nunca** aparecem nesta listagem. Para consultar deleções de administrador (quem deletou, quando, por quê), use [`GET /dominis/auditoria/delecoes`](#get-dominisauditoriadelecoes).

#### GET /dominis/consultar-admin/:email

Busca um admin pelo email.

**Proteção real**: autenticado + admin; o handler exige permissão mínima `adm` (`adm` ou `fpp`).

**Path Params:**

- `email` — email do admin consultado.

**Response 200 — ADM:**

```json
{
  "admin": {
    "id": "uuid",
    "nome": "string",
    "email": "admin.exemplo@dominio.com",
    "email_verificado": true,
    "role": "adm",
    "status": "ativo",
    "created_at": "2026-01-01T10:00:00Z",
    "updated_at": "2026-01-02T10:00:00Z"
  }
}
```

**Response 200 — FPP inclui campos extras:**

```json
{
  "admin": {
    "id": "uuid",
    "nome": "string",
    "email": "admin.exemplo@dominio.com",
    "email_verificado": true,
    "role": "adm",
    "status": "ativo",
    "created_at": "2026-01-01T10:00:00Z",
    "updated_at": "2026-01-02T10:00:00Z",
    "created_by": "uuid",
    "total_acoes_realizadas": 12
  }
}
```

#### PUT /dominis/admin/:id/ativar

Ativa um admin inativo.

**Proteção real**: autenticado + admin role `adm` ou `fpp`, com validação hierárquica contra o role do admin alvo.

**Path Params:**

- `id` — UUID do admin alvo.

**Request:** sem payload

**Response 200:**

```json
{
  "message": "administrador ativado com sucesso",
  "email": "admin.exemplo@dominio.com"
}
```

#### PUT /dominis/admin/:id/desativar

Desativa um admin ativo.

**Proteção real**: autenticado + admin role `adm` ou `fpp`, com validação hierárquica contra o role do admin alvo.

**Path Params:**

- `id` — UUID do admin alvo.

**Request:**

```json
{
  "motivo": "string"
}
```

**Validações reais:**

- `motivo` é obrigatório.
- O admin autenticado não pode desativar a própria conta.

**Response 200:**

```json
{
  "message": "administrador desativado com sucesso",
  "email": "admin.exemplo@dominio.com"
}
```

#### DELETE /dominis/admin/:id

Deleção lógica e auditável de um administrador (padrão de event sourcing, igual ao usado por Academia). Grava o evento `AdminDeletado` no ledger e marca a projeção como `status = "deletado"`. Depois de deletado, o e-mail e o telefone do administrador deixam de bloquear novos cadastros (índices únicos passam a ignorar contas deletadas).

**Proteção real**: autenticado + admin role `adm` ou `fpp`, com validação hierárquica contra o role do admin alvo (mesma regra de `ValidatePermission` usada em ativar/desativar/role: `fpp` > `adm` > `gerente`; um role nunca gerencia outro do mesmo nível ou superior — em particular, `gerente` nunca consegue deletar ninguém).

**Path Params:**

- `id` — UUID do admin alvo.

**Request:**

```json
{
  "motivo": "string"
}
```

**Validações reais:**

- `motivo` é obrigatório.
- O admin autenticado não pode deletar a própria conta.
- O role do executor precisa ser estritamente superior ao role do alvo (ver `ValidatePermission`).

**Response 200:**

```json
{
  "message": "administrador deletado com sucesso",
  "email": "admin.exemplo@dominio.com"
}
```

**Erros:**

- `400` — motivo ausente/vazio; ou tentativa de deletar a própria conta
- `403` — hierarquia não permite (role do executor não é estritamente superior ao do alvo)
- `404` — admin alvo ou executor não encontrado
- `500` — falha ao persistir o evento auditável

#### PUT /dominis/admin/:id/role

Altera o role de um admin.

**Proteção real**: autenticado + admin role `fpp`, com validação hierárquica contra o role anterior do admin alvo.

**Path Params:**

- `id` — UUID do admin alvo.

**Request:**

```json
{
  "novo_role": "adm"
}
```

**Validações reais:**

- `novo_role` é obrigatório.
- `novo_role` deve obedecer às regras do aggregate Admin.
- O admin autenticado não pode alterar a própria role.

**Response 200:**

```json
{
  "message": "role atualizado com sucesso",
  "role_anterior": "gerente",
  "novo_role": "adm"
}
```

#### PUT /dominis/admin/:id/dados

Atualiza somente o nome de um admin. Email e telefone do próprio usuário autenticado usam rotas dedicadas.

**Proteção real**: autenticado + admin. Para editar outro admin, o executor deve ter role estritamente superior ao alvo; autoedição do próprio `nome` é permitida.

**Path Params:**

- `id` — UUID do admin alvo.

**Request:** pelo menos um campo deve ser informado.

```json
{
  "nome": "Novo Nome"
}
```

**Validações reais:**

- Body JSON deve ser válido.
- `nome` deve ser fornecido.
- `email` e `telefone` são rejeitados nesta rota; use `PUT /me/email` e `PUT /me/telefone` para o contato do admin autenticado. Nessas rotas dedicadas, mudanças efetivas resetam `email_verificado`/`telefone_verificado` para `false`; reenviar o mesmo valor não altera a flag.
- Ao editar outro admin, aplica-se a hierarquia estrita (`fpp` > `adm` > `gerente`); roles iguais ou superiores ao executor retornam `403`.

**Response 200:**

```json
{
  "message": "dados atualizados com sucesso"
}
```

---

### 16.5 Métricas administrativas

#### GET /dominis/metrics

Retorna métricas do sistema (requisições, erros, autenticação e latência por endpoint).

**Proteção real**: autenticado + admin. Para editar outro admin, o executor deve ter role estritamente superior ao alvo; autoedição do próprio `nome` é permitida.

**Request:** sem payload

**Response 200:**

```json
{
  "metrics": {
    "uptime_seconds": 3600,
    "total_requests": 1500,
    "total_errors": 12,
    "total_auth_failures": 3,
    "requests_per_second": 0.42,
    "error_rate": 0.8,
    "endpoints": [
      {
        "path": "/login",
        "requests": 200,
        "errors": 5,
        "avg_latency": 45000,
        "error_rate": 2.5
      }
    ],
    "integridade": {
      "auditoria_crud": {
        "ok": true,
        "detalhe": "todas as cadeias íntegras",
        "verificados": 46,
        "quebrados": 0,
        "verificado_em": "2026-11-28T10:00:00Z"
      }
    }
  }
}
```

`integridade` traz o resultado da última verificação das cadeias de hash da auditoria do CRUD (`auditoria_crud`) feita por este processo; fica vazio (`{}`) até a primeira verificação. Se `ok` for `false`, `quebrados` diz quantas entidades têm a cadeia adulterada ou interrompida e `detalhe` descreve a primeira; o mesmo alerta sai no log do servidor com a marca `[SECURITY][ALERTA]`. A verificação roda na subida do servidor e depois de uma gravação auditada, no máximo uma vez a cada 24 horas (variável `AUDITORIA_CRUD_VERIFICACAO_HORAS`; `0` desliga) — nunca por temporizador, para não acordar o banco só por isso.

#### GET /dominis/storage/quota

Retorna o uso de armazenamento da conta configurada no provider ativo, discriminando totais, uso gerenciado pela aplicação, uso fora das pastas de academias e arquivos/pastas encontrados na conta.

**Proteção real**: autenticado + admin. Para editar outro admin, o executor deve ter role estritamente superior ao alvo; autoedição do próprio `nome` é permitida.

**Request:** sem payload

**Response 200:**

`provider` identifica o backend efetivamente ativo nesta instância: `"mega"` quando é de fato o Mega remoto real, ou `"mega-local"` quando a instância está rodando em modo de fallback local (ver `STORAGE_PROVIDER` e `ENV` na seção "20. Armazenamento" mais abaixo) — nunca `"mega"` nesse segundo caso, para não mascarar o modo ativo.

```json
{
  "provider": "mega",
  "total_bytes": 53687091200,
  "used_bytes": 10737418240,
  "available_bytes": 42949672960,
  "managed_bytes": 8589934592,
  "outside_academias_bytes": 2147483648,
  "unmanaged_bytes": 2147483648,
  "total_human": "50.0 GB",
  "used_human": "10.0 GB",
  "available_human": "40.0 GB",
  "managed_human": "8.0 GB",
  "outside_academias_human": "2.0 GB",
  "unmanaged_human": "2.0 GB",
  "academias": [
    {
      "codigo_academia": "ACA-001",
      "used_bytes": 1048576,
      "used_human": "1.0 MB"
    }
  ],
  "account_files": [
    {
      "path": "/academias/ACA-001/documento.pdf",
      "name": "documento.pdf",
      "size_bytes": 1048576,
      "size_human": "1.0 MB",
      "managed": true
    }
  ],
  "account_folders": [
    {
      "path": "/academias/ACA-001",
      "name": "ACA-001",
      "size_bytes": 1048576,
      "size_human": "1.0 MB",
      "managed": true
    }
  ]
}
```

**Erros principais:**

| Status | Quando ocorre |
| --- | --- |
| `503` | provider de armazenamento indisponível ou falha ao obter quota |

#### POST /dominis/storage/migrar-local-para-mega

Ferramenta administrativa de recuperação: reenvia para o Mega remoto real qualquer arquivo que tenha ficado apenas no fallback local (`MEGA_LOCAL_ROOT`), preservando o caminho relativo. Não apaga nem sobrescreve nada — um arquivo já existente no mesmo caminho no destino é apenas reportado, nunca substituído, então é seguro chamar mais de uma vez. Existe para o cenário descrito em `docs/Debbugs/Depurar arquivos de alvara nao chegando ao Mega real.md`.

**Proteção real**: autenticado + admin com role `fpp`.

**Pré-condição**: só executa quando o provider ativo é de fato o Mega remoto (`ProviderName() == "mega"`); se a instância estiver rodando em `mega-local`, retorna `400` explicando que não há para onde migrar.

**Request:** sem payload

**Response 200 ou 207** (207 quando `falharam > 0`):

```json
{
  "local_root": "data/mega_storage",
  "total_encontrados": 2,
  "migrados": 1,
  "ja_existiam": 1,
  "falharam": 0,
  "arquivos": [
    {
      "path": "ACA001/Documentação formal/alvara_ACA001.pdf",
      "size_bytes": 48213,
      "status": "migrado"
    },
    {
      "path": "ACA002/alvara_ACA002.pdf",
      "size_bytes": 51022,
      "status": "ja_existia_no_destino"
    }
  ]
}
```

`status` de cada arquivo é `"migrado"`, `"ja_existia_no_destino"` ou `"falhou"` (com campo `erro` adicional nesse último caso).

**Erros principais:**

| Status | Quando ocorre |
| --- | --- |
| `400` | provider ativo não é o Mega remoto real (nada a migrar) |
| `503` | provider de armazenamento indisponível |

### 16.6 Auditoria de Deleções

#### GET /dominis/auditoria/delecoes

Lista deleções lógicas (Academia, Administrador, Estudante), mais recentes primeiro. Desde a 2B-4 a lista junta **duas fontes**: o ledger de eventos (deleções antigas e as de estudante) e a `auditoria_crud` (deleções de administrador e de academia, gravadas direto na tabela). O formato da resposta não mudou; `event_id` é o id do evento ou o da linha de auditoria. Este é o único endpoint pensado para consultar entidades deletadas — `GET /academias`, `GET /estudantes` e `GET /dominis/admin-lista` nunca retornam itens com `status = deletado` (ver notas nessas seções).

**Proteção**: autenticado + admin role `adm` ou `fpp` (mesma proteção de `GET /dominis/admin-lista`; `gerente` não tem acesso).

**Query Params:**

- `tipo` — opcional. Um de `academia`, `administrador`, `estudante`. Omitir retorna os 3 tipos juntos.
- `limit` — quantidade máxima por página (padrão: 50, teto fixo: 100).
- `offset` — deslocamento de paginação (padrão: 0).

**Request:** sem payload

**Response 200:**

```json
{
  "delecoes": [
    {
      "event_id": "uuid",
      "tipo_entidade": "academia",
      "entidade_id": "uuid",
      "identificador": "LDA20261",
      "nome": "Escola Exemplo",
      "motivo": "string",
      "deletado_por": "uuid",
      "deletado_por_nome": "string",
      "deletado_por_email": "admin.exemplo@dominio.com",
      "deletado_em": "2026-08-28T21:00:00Z"
    },
    {
      "event_id": "uuid",
      "tipo_entidade": "administrador",
      "entidade_id": "uuid",
      "identificador": "admin.deletado@dominio.com",
      "nome": "string",
      "role": "gerente",
      "motivo": "string",
      "deletado_por": "uuid",
      "deletado_por_nome": "string",
      "deletado_por_email": "admin.exemplo@dominio.com",
      "deletado_em": "2026-08-28T22:00:00Z"
    },
    {
      "event_id": "uuid",
      "tipo_entidade": "estudante",
      "entidade_id": "uuid",
      "identificador": "EST0001234",
      "nome": "string",
      "motivo": "string",
      "deletado_por": "uuid",
      "deletado_em": "2026-08-28T23:00:00Z"
    }
  ],
  "total": 3,
  "limit": 50,
  "offset": 0
}
```

> `identificador` é o código da academia, o e-mail do administrador ou o código do estudante, conforme `tipo_entidade`. `deletado_por_nome`/`deletado_por_email` só aparecem para deleções de Academia e Administrador (sempre executadas por um admin terceiro); deleções de Estudante são sempre autodeleção — `deletado_por` é igual a `entidade_id`, sem um segundo nome a resolver.

**Erros:**

- `400` — `tipo` com valor fora de `academia`/`administrador`/`estudante`
- `403` — sem role `adm` ou `fpp`
- `500` — falha ao consultar o ledger

### 16.7 Configurações do sistema

Configurações operacionais que antes só existiam como variável de ambiente e que o administrador `fpp` passa a poder alterar pela tela de administração, sem novo deploy.

**Ordem de leitura de cada chave:** valor gravado no banco → variável de ambiente com o mesmo nome. Quem já tem tudo no ambiente não precisa fazer nada: enquanto nada for gravado no banco, o comportamento é exatamente o de antes.

**Lista fechada.** Só as chaves abaixo podem ser lidas ou gravadas por estas rotas. O que o servidor precisa para chegar ao banco ou para proteger o cofre (`DATABASE_URL`, `JWT_SECRET`, `FINANCE_ENCRYPTION_KEY`, `ENV`, `PORT`, `STORAGE_PROVIDER`, `BOOTSTRAP_TOKEN`...) continua só no ambiente e responde `404` aqui.

| Chave | Grupo | Tipo | Vale | Regra do valor |
| --- | --- | --- | --- | --- |
| `ALLOWED_ORIGINS` | Segurança | texto | na hora | uma ou mais origens `http(s)://host[:porta]` separadas por vírgula, sem caminho (máx. 20). Sem nenhuma origem definida qualquer origem é aceita |
| `JWT_EXPIRY_HOURS` | Segurança | número | na hora, só para novos logins | inteiro de 1 a 720. Padrão 24 |
| `LOG_LEVEL` | Segurança | texto | na hora | `info` ou `debug` |
| `EMAIL_FROM` | E-mail (Brevo) | texto | na hora | só um endereço de e-mail, sem nome; precisa estar verificado no Brevo |
| `BREVO_API_KEY` | E-mail (Brevo) | **segredo** | na hora | texto |
| `ZIETT_API_KEY` | SMS (Ziett) | **segredo** | na hora | texto |
| `APPYPAY_RESOURCE` | Pagamentos (AppyPay) | texto | na hora | UUID |
| `PAYPAY_API_URL` | Pagamentos (PayPay) | texto | na hora | endereço `https` entregue pelo PayPay (um por ambiente), usado em todos os pedidos ao PayPay |
| `SMS_SPURI_AUTOMATICO_TETO_DIARIO` | SMS automático do Spuri | número | imediato | inteiro de 0 a 100000 (padrão 500; 0 desliga) |
| `RECONCILIACAO_ATIVA` | Reconciliação de pagamentos | booleano | **próximo reinício** | `true`/`false` (aceita também sim/não, 1/0) |
| `RECONCILIACAO_CONCORRENCIA` | Reconciliação de pagamentos | número | **próximo reinício** | inteiro de 1 a 20 |
| `RECONCILIACAO_CHAMADAS_POR_SEGUNDO` | Reconciliação de pagamentos | número | **próximo reinício** | de 0,1 a 50 |
| `RECONCILIACAO_CACHE_CREDENCIAIS_SEG` | Reconciliação de pagamentos | número | **próximo reinício** | inteiro de 1 a 604800 |
| `RECONCILIACAO_RESYNC_MIN` | Reconciliação de pagamentos | número | **próximo reinício** | inteiro de 0 a 10080 (0 = só no arranque) |
| `MEGA_EMAIL` | Armazenamento (Mega) | **segredo** | **próximo reinício** | texto |
| `MEGA_PASSWORD` | Armazenamento (Mega) | **segredo** | **próximo reinício** | texto |
| `MEGA_ROOT_FOLDER` | Armazenamento (Mega) | texto | **próximo reinício** | caminho de pasta, sem `..` |

"Na hora" quer dizer: vale na próxima leitura nesta instância e, nas outras instâncias, em até 60 segundos (o cache é renovado de forma preguiçosa, só quando alguém lê depois do vencimento; não há polling, então um servidor ocioso não acorda o banco por causa disto). "Próximo reinício" quer dizer que o valor é lido uma única vez no arranque do servidor.

**Segredos** (`tipo: "segredo"`) nunca saem em claro: a API devolve só `mascara` (`"********"`, sem nenhum pedaço do valor) e `valor: null`; só se pode substituir ou remover. O valor fica cifrado (AES-256-GCM, chave derivada de `JWT_SECRET`) numa tabela própria e **nunca** entra na tabela de configuração, na auditoria, em resposta ou em log. Se `JWT_SECRET` mudar, os segredos gravados deixam de decifrar e a chave volta a ser lida do ambiente (aparece `origem: "ambiente"` ou `"nao_definida"`).

**Auditoria.** Toda alteração e remoção é gravada na auditoria do CRUD (`auditoria_crud`, ações `ConfiguracaoSistemaDefinida` e `ConfiguracaoSistemaRemovida`), na mesma transação da alteração, com quem fez (conta `admin`), IP e quando, numa cadeia de hash que detecta adulteração. Para configurações que não são segredo a auditoria guarda o estado antes e depois ("de X para Y"); para segredo guarda só que é segredo (`e_segredo`) e se tem valor definido, nunca o valor.

#### GET /admin/sistema/configuracoes

Lista as configurações aprovadas, na ordem da tabela acima, com o valor efetivo e a origem.

**Proteção real**: autenticado + admin com role `adm` ou `fpp`.

**Request:** sem payload

**Response 200:**

```json
{
  "data": [
    {
      "chave": "EMAIL_FROM",
      "grupo": "E-mail (Brevo)",
      "descricao": "Endereço remetente dos e-mails do sistema.",
      "tipo": "texto",
      "aplicacao": "imediato",
      "observacao": "Precisa estar verificado em app.brevo.com/settings/senders, senão o Brevo recusa o envio.",
      "exemplo": "nao-responder@exemplo.ao",
      "segredo": false,
      "origem": "banco",
      "definida_no_banco": true,
      "valor": "nao-responder@exemplo.ao",
      "atualizado_em": "2026-11-19T10:00:00Z",
      "atualizado_por_id": "uuid",
      "atualizado_por_nome": "string"
    },
    {
      "chave": "BREVO_API_KEY",
      "grupo": "E-mail (Brevo)",
      "descricao": "Chave da API do Brevo usada para enviar e-mails.",
      "tipo": "segredo",
      "aplicacao": "imediato",
      "segredo": true,
      "origem": "ambiente",
      "definida_no_banco": false,
      "valor": null,
      "mascara": "********"
    },
    {
      "chave": "JWT_EXPIRY_HOURS",
      "grupo": "Segurança",
      "tipo": "numero",
      "aplicacao": "imediato",
      "inteiro": true,
      "min": 1,
      "max": 720,
      "segredo": false,
      "origem": "nao_definida",
      "definida_no_banco": false,
      "valor": null
    }
  ]
}
```

- `origem`: `"banco"` (gravada pela tela), `"ambiente"` (veio da variável de ambiente) ou `"nao_definida"` (não há valor em lugar nenhum; vale o padrão do código).
- `valor`: valor efetivo; `null` para segredo e para `nao_definida`.
- `mascara`: só em segredo que tem valor efetivo (do banco ou do ambiente).
- `aplicacao`: `"imediato"` ou `"reinicio"`.
- `opcoes`, `inteiro`, `min`, `max`, `exemplo`, `observacao` descrevem o que a tela deve validar e mostrar; só aparecem quando se aplicam.
- `atualizado_em`, `atualizado_por_id`, `atualizado_por_nome` só aparecem se a chave já foi alterada alguma vez.

**Erros:**

- `401` / `403` — sem token válido ou sem role `adm`/`fpp`
- `500` — falha ao consultar o banco

#### PUT /admin/sistema/configuracoes/:chave

Grava o valor de uma configuração aprovada. O valor é validado pela regra da tabela e gravado já normalizado (sem espaços nas pontas, booleano como `true`/`false`, origens sem barra final, UUID em minúsculas).

**Proteção real**: autenticado + admin com role `fpp`.

**Request:**

```json
{ "valor": "nao-responder@exemplo.ao" }
```

Para segredo, `valor` substitui o atual. Valor vazio não é aceito: para voltar ao ambiente use `DELETE`.

**Response 200:**

```json
{
  "message": "configuração salva",
  "data": { "chave": "EMAIL_FROM", "origem": "banco", "definida_no_banco": true, "valor": "nao-responder@exemplo.ao", "...": "mesmos campos do GET" }
}
```

Para configuração que só vale no próximo reinício, `message` termina com `"; vale a partir do próximo reinício do servidor"`. Para segredo, `data.valor` é `null` e vem só `mascara`.

**Erros:**

- `400` — valor vazio, fora da regra da chave ou corpo inválido (a mensagem diz qual regra falhou e nunca repete o valor de um segredo)
- `401` / `403` — sem token válido ou sem role `fpp`
- `404` — chave fora da lista aprovada
- `500` — falha ao gravar

#### DELETE /admin/sistema/configuracoes/:chave

Tira o valor do banco; a chave volta a ser lida da variável de ambiente (ou, sem ela, fica `nao_definida`). Para segredo, apaga também o texto cifrado.

**Proteção real**: autenticado + admin com role `fpp`.

**Request:** sem payload

**Response 200:** `{ "message": "configuração removida do banco; volta a valer a variável de ambiente", "data": { ... } }` com a configuração já na origem nova.

**Erros:**

- `401` / `403` — sem token válido ou sem role `fpp`
- `404` — chave fora da lista aprovada, ou sem valor gravado no banco para remover
- `500` — falha ao gravar

## 17. Jobs Assíncronos

### Processos de Negócio — Sistema de Jobs Assíncronos

### 17.1 Sistema de Jobs Assíncronos

Para operações em lote com muitos itens, o sistema oferece endpoints `/async` que criam um **job em background**:

```
POST /professor/notas/async  →  { "job_id": "uuid", "status": "pending", "poll_url": "/jobs/:id", "sse_url": "/jobs/stream" }
GET  /jobs/:id                    →  { "status": "done", "progress": 100, ... }
```

**Pool de workers**: 4 goroutines paralelas processam itens em background.

**Polling recomendado**: intervalo de 1.5s a 8s com backoff exponencial.

**Status do job**: `pending` → `processing` → `done` / `failed`

Se qualquer item falhar, o job fica como `failed` (não `done`), permitindo que o cliente identifique e retente apenas os itens com falha.

**Persistência resiliente de payload e progresso**:

- Cada item processado é persistido imediatamente em `async_jobs.results` (sem janela de 10 itens).
- O `payload` bruto do job é preservado integralmente em `async_jobs.payload`.
- Cada resultado individual inclui também o `payload` do item, permitindo replay exato dos itens que falharam.
- Em reinício/crash, o worker varre jobs `pending`/`processing` e retoma do ponto salvo (`done_items + fail_items`), evitando perda silenciosa de itens.
- O enqueue dos endpoints `/async` valida e conta itens no body bruto (sem dupla serialização do array), reduzindo consumo de CPU/memória e janelas de timeout em lotes grandes (ex.: notas/faltas).

**Erro sempre explícito em jobs assíncronos**:

- Jobs com falha parcial agora finalizam com `status=failed` e `error` contendo o motivo com amostras de itens.
- Rebuild de projeções retorna o erro real no body HTTP, não apenas log interno.
- Rebuild assíncrono de projeções usa o mesmo pipeline de integridade do rebuild síncrono, mas sem manter a conexão HTTP aberta por minutos.

---


### GET /jobs

Lista os jobs recentes do usuário autenticado.

**Proteção**: autenticado (qualquer tipo)


**Request:** sem payload
**Response 200:**

```json
{
  "jobs": [JobSummary],
  "total": 5
}
```

---

### GET /jobs/:id

Retorna o status de um job específico.

**Proteção**: autenticado (apenas o dono do job)

**Query Params:**

- `results=true` — inclui resultados por item (payload maior)


**Request:** sem payload
**Response 200 (sem results):** `JobSummary`

**Response 200 (com results=true):**

```json
{
  "job": JobSummary,
  "results": [JobItemResult]
}
```

**Observações importantes:**

- `results[i].payload` contém o item original enviado no batch.
- Em falha parcial, `job.error` sempre contém o motivo consolidado (com amostras de itens com erro).

---

### GET /jobs/stream

Canal de notificações em tempo real via **Server-Sent Events (SSE)**.

**Proteção**: autenticado (qualquer tipo)

**Headers:**

```
Authorization: Bearer <jwt_token>
Accept: text/event-stream
```

**Eventos enviados:**

- `job_enqueued`
- `job_progress`
- `job_done`
- `job_failed`

**Exemplo:**

```text
event: job_progress
data: {"type":"job_progress","job_id":"uuid","job_type":"register_estudante_batch","status":"processing","progress":56,"done_items":560,"fail_items":0,"total_items":1000}
```

**Heartbeat:** o servidor envia `: ping` periodicamente para manter a conexão ativa.

**Request:** sem payload

**Response 200:** stream `text/event-stream` com eventos SSE `job_enqueued`, `job_progress`, `job_done` e `job_failed`.

---

### DELETE /jobs/:id/sse

Oculta um job do stream SSE da academia autenticada.

**Proteção**: autenticado + academia (apenas o dono do job)


**Request:** sem payload
**Response 200:**

```json
{
  "message": "job ocultado do stream SSE com sucesso",
  "job_id": "uuid"
}
```

---

### POST /jobs/:id/retry-failed

Cria um novo job de retry reaproveitando **somente os itens que falharam** no job original.

**Proteção**: autenticado + academia (apenas o dono do job)

**Regras:**

- O job original deve ter `fail_items > 0`.
- O novo job mantém o mesmo `job_type` do original.
- O payload do retry contém somente os `results[i].payload` com `sucesso = false`.


**Request:** sem payload
**Response 202:**

```json
{
  "message": "job de retry criado com sucesso",
  "original_job_id": "uuid",
  "retry_job_id": "uuid",
  "retry_items": 42,
  "status": "pending",
  "poll_url": "/jobs/uuid",
  "sse_url": "/jobs/stream"
}
```

---

---

## 18. Batch Assíncrono

### Processos de Negócio — Operações em Lote

### 18.1 Batch Assíncrono

Endpoints `/async` criam um job e retornam imediatamente. O processamento ocorre em background.

**Limites:** até 1000-2000 itens (dependendo do endpoint).

**Formato de payload:** array JSON (não objeto com `items`).

```json
[
  {"...": "payload do endpoint síncrono equivalente"}
]
```

**Fluxo:**

```
POST /professor/notas/async  →  202 Accepted + { job_id }
(polling)
GET  /jobs/:id                    →  { status, progress, done_items, fail_items }
(quando status = "done" ou "failed")
GET  /jobs/:id?results=true       →  { ... resultados por item ... }
```

**Gestão de stream SSE por academia:**

- `DELETE /jobs/:id/sse`: remove/oculta um job específico do stream `GET /jobs/stream` da própria academia.

**Retry parcial de falhas:**

- `POST /jobs/:id/retry-failed`: cria um novo job com o mesmo tipo do original, reenviando apenas os itens com falha (`sucesso=false`).
- Isso evita reprocessar itens que já deram certo.

**Cobertura adicional em 1.0.9 (SSE padronizado em todas as respostas `/async` + novidades prévias):**
- Academia: `PUT /academia/dados/async` (as rotas em lote de categorias foram removidas na 9.0.0).
- Cursos: `PUT /academia/curso/ativar|desativar|dados/async`, `DELETE /academia/curso/async`.
- Matérias: `PUT /academia/materia/ativar|desativar|periodo|dados/async`, `DELETE /academia/materia/async`.
- Turmas: `PUT /academia/turma/ativar|desativar|dados/async`, `DELETE /academia/turma/async`, `DELETE /academia/turma/estudante/async`.
- Admin: `PUT /dominis/admin/ativar/async`, `PUT /dominis/admin/desativar/async`.
- Consulta única por papel: `GET /turmas-estudante/:codigo` (estudante: próprio, academia: da sua academia, admin: qualquer estudante).

---


Todos criam um job e retornam `202 Accepted` com URLs de acompanhamento por polling e por SSE.
Use `poll_url` (`GET /jobs/:id`) e/ou `sse_url` (`GET /jobs/stream`).

**Formato de payload (todos os endpoints `/async`):**

```json
[
  {"...": "objeto com o mesmo payload do endpoint síncrono equivalente"}
]
```

**Regras do payload:**

- O array é obrigatório e deve conter pelo menos 1 item.
- Cada objeto do array deve seguir exatamente o mesmo contrato de payload da versão síncrona da rota.
- O limite máximo de itens por requisição depende do endpoint (tabela abaixo).
- O servidor valida e conta itens diretamente no payload bruto do request (sem dupla serialização), reduzindo risco de timeout no enqueue de lotes grandes.

> Exceção de formato: `POST /academia/estudante/register/async` mantém o contrato específico de cadastro em massa com `com_arquivo` descrito na seção da rota. Tanto JSON sem arquivos (`com_arquivo:false`) quanto multipart com arquivos (`com_arquivo=true`) criam job de background e retornam `202`.

**Response 202 (para endpoints que criam job):**

```json
{
  "message": "job criado com sucesso — use GET /jobs/:id ou GET /jobs/stream para acompanhar o progresso",
  "job_id": "uuid",
  "total_items": 500,
  "status": "pending",
  "poll_url": "/jobs/uuid",
  "sse_url": "/jobs/stream"
}
```

|Endpoint|Payload por item|Resposta|Limite|
|---|---|---|---|
|`POST /academia/estudante/register/async`|`{com_arquivo:false, estudantes:[...]}` ou `multipart/form-data` com `com_arquivo=true`|`202` (job criado)|100|
|`POST /professor/notas/async`|igual ao `POST /professor/notas`|`202` (job criado)|2000|
|`POST /professor/faltas/async`|igual ao `POST /professor/faltas`|`202` (job criado)|2000|
|`POST /academia/curso/async`|igual ao `POST /academia/curso`|`202` (job criado)|200|
|`POST /academia/materia/async`|igual ao `POST /academia/materia`|`202` (job criado)|500|
|`POST /academia/turma/async`|igual ao `POST /academia/turma`|`202` (job criado)|200|
|`POST /academia/turma/estudante/async`|igual ao `POST /academia/turma/:codigo/estudante`|`202` (job criado)|1000|
|`PUT /academia/dados/async`|igual ao `PUT /academia/dados`|`202` (job criado)|200|
|`PUT /academia/curso/ativar/async`|igual ao `PUT /academia/curso/:id/ativar` (`id` vai no item)|`202` (job criado)|500|
|`PUT /academia/curso/desativar/async`|igual ao `PUT /academia/curso/:id/desativar` (`id` vai no item)|`202` (job criado)|500|
|`PUT /academia/curso/dados/async`|igual ao `PUT /academia/curso/:id/dados` (`id` vai no item)|`202` (job criado)|500|
|`DELETE /academia/curso/async`|igual ao `DELETE /academia/curso/:id` (`id` vai no item)|`202` (job criado)|500|
|`PUT /academia/materia/ativar/async`|igual ao `PUT /academia/materia/:id/ativar` (`id` vai no item)|`202` (job criado)|1000|
|`PUT /academia/materia/desativar/async`|igual ao `PUT /academia/materia/:id/desativar` (`id` vai no item)|`202` (job criado)|1000|
|`PUT /academia/materia/dados/async`|igual ao `PUT /academia/materia/:id/dados` (`id` vai no item)|`202` (job criado)|1000|
|`DELETE /academia/materia/async`|igual ao `DELETE /academia/materia/:id` (`id` vai no item)|`202` (job criado)|1000|
|`PUT /academia/turma/ativar/async`|igual ao `PUT /academia/turma/:codigo/ativar` (`codigo_turma` vai no item)|`202` (job criado)|500|
|`PUT /academia/turma/desativar/async`|igual ao `PUT /academia/turma/:codigo/desativar` (`codigo_turma` vai no item)|`202` (job criado)|500|
|`PUT /academia/turma/dados/async`|igual ao `PUT /academia/turma/:codigo/dados` (`codigo_turma` vai no item)|`202` (job criado)|500|
|`DELETE /academia/turma/async`|igual ao `DELETE /academia/turma/:codigo` (`codigo_turma` vai no item)|`202` (job criado)|500|
|`DELETE /academia/turma/estudante/async`|igual ao `DELETE /academia/turma/:codigo/estudantes/:codigo_estudante` (`codigo_turma` + `codigo_estudante` no item)|`202` (job criado)|1000|

---

**Formato de payload (todos os endpoints `/async`):**

```json
[
  {"...": "objeto com o mesmo payload do endpoint síncrono equivalente"}
]
```

**Response 202 (igual para todos):**

```json
{
  "message": "job criado com sucesso — use GET /jobs/:id ou GET /jobs/stream para acompanhar o progresso",
  "job_id": "uuid",
  "total_items": 500,
  "status": "pending",
  "poll_url": "/jobs/uuid",
  "sse_url": "/jobs/stream"
}
```

|Endpoint|Proteção|Payload por item|Resposta|Limite|
|---|---|---|---|---|
|`POST /dominis/academia/register/async`|admin|igual ao `POST /dominis/academia/cadastro`|`202` (job criado)|500|
|`PUT /dominis/academia/ativar/async`|admin role `adm`|igual ao `PUT /dominis/academia/:codigo/ativar`|`202` (job criado)|500|
|`PUT /dominis/academia/desativar/async`|admin role `adm`|igual ao `PUT /dominis/academia/:codigo/desativar`|`202` (job criado)|500|
|`PUT /dominis/admin/ativar/async`|admin role `adm`|igual ao `PUT /dominis/admin/:id/ativar` (`id` vai no item)|`202` (job criado)|500|
|`PUT /dominis/admin/desativar/async`|admin role `adm`|igual ao `PUT /dominis/admin/:id/desativar` (`id` + `motivo` no item)|`202` (job criado)|500|


---

---

---

### Inventário de cobertura das rotas ativas

A documentação cobre todas as rotas registradas em `cmd/server/main.go`: públicas (`/health`, `/login`, `/bootstrap`, `/email/*`, `/academias`, `/academia/cursos`, `/academia/curso/:id`, `/consultar-academia/:codigo`), jobs (`/jobs`, `/jobs/:id`, `/jobs/stream`, `/jobs/:id/sse`, `/jobs/:id/retry-failed`), autenticadas globais (`/logout`, `/alterar-senha`, `/meu-perfil`, `/eventos-estudante/:codigo`, `/verificar-integridade/:codigo`, `/consultar-estudante/:codigo`, `/estudantes`, `/avaliacoes`, `/aprovacoes`, `/reprovacoes`, `/notas`, `/faltas`, `/notas-estudante/:codigo`, `/faltas-estudante/:codigo`, `/ano-letivo`, `/anos-letivos-lista`, `/anos-letivos/configuracoes`, `/documentos/*`, `/avaliacoes-estudante/:codigo`, `/turmas-estudante/:codigo`), estudante (`/estudante/*`), academia (`/academia/*`), dominis/admin (`/dominis/*`, `/admin/*`) e todos os endpoints `/async`.



## 19. Financeiro / Provedores de pagamento

### Processos e Regras de Negócio — Financeiro / Provedores de pagamento e mensalidades

O módulo financeiro é dividido por **provedores de serviços de pagamento (PSP)**. O Spuri e cada academia definem **um único provedor** (sem padrão nem secundário) e as credenciais dele; criar cobranças GPO/REF, gerar QR Codes, consultar cobranças e receber webhooks seguem sempre o provedor da cobrança. Cada provedor vive no seu próprio arquivo do backend (`internal/handlers/finance/provedor_<nome>.go`) e implementa a interface `Provedor`; estão implementados a **AppyPay** (`APPYPAY`) e o **PayPay** (`PAYPAY`), e a **Intelize** está prevista (Parte 37 do Plano de Atualizações 2). As operações financeiras são auditadas no ledger com aggregate `Financeiro`; as tabelas `financeiro_*` funcionam como projeções/read models e índices operacionais de consulta e idempotência.

**Regras gerais do escopo financeiro:**

- Todas as rotas `/financeiro/*` exigem autenticação. As rotas de administração aceitam somente `academia` ou admin FPP; a consulta de mensalidades e a consulta do histórico de cobranças (seção 19.8) de um estudante também podem ser feitas pelo próprio estudante autenticado.
- Academia autenticada opera apenas no próprio contexto: o backend força `contexto_tipo="academia"` e `codigo_academia` igual ao código do token, mesmo que esses campos venham vazios no request.
- Admin FPP pode **consultar** o contexto global `spuri` e os contextos de academias específicas. Nas configurações financeiras de uma academia — provedor de pagamento e credenciais, mensalidades e mês de início de cobrança — somente a própria academia pode criar, atualizar, remover, definir ou rotacionar; tentativas de escrita por admin FPP retornam `403`. O admin FPP mantém escrita nessas configurações apenas no contexto global `spuri`. Essa restrição não se aplica às operações transacionais de cobrança e QR Code, cujo comportamento administrativo permanece o mesmo.
- Segredos de provedor (ex.: `client_secret` e os métodos de pagamento da AppyPay) nunca são devolvidos em resposta; a API retorna apenas máscaras (`credenciais_mascaradas`) e metadados, e campos marcados como `secreto` no catálogo (19.27) nem aparecem mascarados. A única exceção deliberada é o segredo de webhook (`webhook_secret`), nos provedores que autenticam webhooks por segredo (`usa_segredo_webhook=true`): como é gerado pelo servidor e o usuário precisa colá-lo no painel do provedor, ele é devolvido em texto plano apenas na criação da credencial (seção 19.1) e nas rotas dedicadas de consulta/rotação (seções 19.12 e 19.13) — nunca em `PUT`, listagem ou qualquer outra resposta.
- `ENV=development` ou `ENV=test` usa o ambiente de teste do provedor (AppyPay: gateway TEST); `ENV=production` usa o de produção. O ambiente persistido em credenciais e cobranças segue essa resolução do backend. No arranque, cada provedor valida a configuração de ambiente de que depende (AppyPay: `APPYPAY_RESOURCE`; PayPay: `PAYPAY_API_URL`, opcional, mas, se existir, tem de ser um endereço `https`; o PayPay não tem ambiente de teste separado no Spuri: o endereço entregue por ele para cada ambiente é o que vale).
- Cada cobrança ou QR Code **novo** exige, no contexto resolvido, um provedor ativo com credenciais configuradas e que suporte o método pedido, antes de chamar o provedor; caso contrário a resposta é `404` (sem provedor/credenciais) ou `400` (método indisponível no provedor ativo).
- Todo valor monetário do módulo usa `float64`, em conformidade com o `number<double>` da AppyPay. Valores de entrada passam pelo **validador único** (`utils.ValidarValorMonetario`): número finito, maior que zero, no máximo duas casas decimais e no máximo `999999999999.99` (o limite do `NUMERIC(14,2)`); entrada inválida é recusada com `400` e nunca arredondada nem gravada no ledger. Antes de chamar o gateway o backend aplica arredondamento *half away from zero* a duas casas, e comparações monetárias (inclusive a do valor confirmado pelo provedor com o cobrado) usam só `amountsEqual`, com tolerância de meio cêntimo. Os futuros campos `ValorMensalidade`, `ValorMatricula` e equivalentes devem reutilizar esse mesmo contrato.
- O cancelamento de uma cobrança REF, GPO ou QR Code depende do provedor que a emitiu. Na **AppyPay**, que não documenta endpoint de cancelamento, é exclusivamente interno ao Spuri: deixa de exibir/cobrar pela plataforma, mas não invalida tecnicamente uma referência ou QR já emitido no banco/gateway até a expiração; qualquer sucesso detectado depois dele é registrado como conflito para reconciliação manual FPP. No **PayPay**, que tem `trade_close`, o pedido é **fechado no provedor antes** de ser cancelado no Spuri: se o fecho falhar (por exemplo, o pagador acabou de pagar), nada é cancelado e a resposta é `502`; um pedido que o PayPay já fechou sozinho não é fechado de novo.
- Os webhooks são públicos por necessidade do provedor, mas autenticados pelo próprio provedor: na AppyPay, pelo segredo de webhook gerado automaticamente na criação da credencial, enviado num único cabeçalho HTTP fixo para toda a plataforma (`webhook_header_name`, sempre `X-Spuri-Webhook-Secret`). Só as credenciais **do provedor do webhook** são candidatas — o segredo de um provedor nunca autentica notificações de outro. No **PayPay**, a autenticação é pela **assinatura RSA** da própria notificação, conferida com a chave pública do PayPay guardada na credencial (sem segredo nem cabeçalho do Spuri; ver 19.30). As rotas são `/webhooks/<slug do provedor>/<caminho>` (AppyPay: `/webhooks/appypay/gpo` e `/webhooks/appypay/ref`, inalteradas; PayPay: `/webhooks/paypay/notificacoes`). Eventos aceitos ou duplicados respondem `200` e são tratados de forma idempotente por `(provedor, identificador do evento)`.
- **Provedor da cobrança, credencial emitente e mecanismo retroativo:** toda cobrança grava o provedor que a emitiu (campo `provedor` nas respostas e no ledger; `EXTERNO` para pagamentos registrados fora da plataforma) **e a credencial com que foi emitida** (`credencial_id` no evento; sem campo público). Trocar o provedor ativo (19.28) afeta só as cobranças **novas**: consulta, cancelamento, conferência ao vivo, webhook e pagamento externo de uma cobrança já emitida usam sempre o provedor e as credenciais da própria cobrança, mesmo que o contexto já tenha outro provedor ativo. As credenciais do provedor anterior são mantidas. **Remover as credenciais de um provedor nunca é bloqueado (19.23):** se ele ainda tem cobranças pendentes (não terminais) no contexto, as credenciais ficam **arquivadas (snapshot)** — saem da listagem e nunca servem para cobranças novas, mas os segredos continuam cifrados no cofre para concluir essas cobranças (consulta, cancelamento, autenticação dos webhooks) — e são descartadas quando a última pendente é resolvida.
- **Eventos do ledger:** os eventos de provedor têm nomes neutros (`CredenciaisProvedorConfiguradas`, `CredenciaisProvedorRemovidas`, `SegredoWebhookProvedorRotacionado`, `ProvedorPagamentoDefinido`, `CobrancaSolicitada`, `CobrancaCriada`, `CobrancaFalhou`, `CobrancaConsultada`, `CobrancaCancelada`, `CobrancaConflitoPosCancelamento`, `QRCodeSolicitado`, `QRCodeGerado`, `QRCodeFalhou`, `WebhookProvedorRecebido`, `CredenciaisArquivadasPurgadas`) e carregam o provedor no payload. Os nomes antigos com prefixo `AppyPay` continuam existindo no ledger (imutável) e são reprocessados normalmente pela projeção; eventos antigos sem o campo `provedor` são tratados como `APPYPAY`.
- Não existe taxa de matrícula: a matrícula pública e a cobrança de matrícula foram removidas (Plano de Atualizações, Parte 1). Os valores cobrados são mensalidade, serviço extra e cobrança avulsa.
- Erros das rotas autenticadas seguem o envelope global `{error, message, request_id, details?}`. Webhooks públicos retornam apenas status HTTP para reduzir acoplamento com o gateway.

| Método | Rota | Escopo resumido |
|---|---|---|
| `GET` | `/financeiro/provedores` | Catálogo dos provedores implementados: campos de credencial, métodos suportados, webhooks (19.27). |
| `GET` | `/financeiro/provedor` | Provedor ativo do contexto e estado de cada provedor (credenciais, cobranças pendentes) (19.28). |
| `PUT` | `/financeiro/provedor` | Define o provedor único das cobranças novas do contexto (19.28). |

Além das rotas acima, o servidor executa em segundo plano a **reconciliação automática de cobranças pendentes** (19.29): consulta o provedor das cobranças ainda pendentes e aplica o resultado pelo mesmo caminho do webhook, como rede de segurança.
| `POST` | `/financeiro/credenciais` | Cria credenciais de um provedor para a própria academia ou, para admin FPP, somente `spuri`. |
| `PUT` | `/financeiro/credenciais/:id` | Substitui credencial da própria academia ou, para admin FPP, somente do contexto `spuri`. |
| `GET` | `/financeiro/credenciais` | Lista credenciais mascaradas (de todos os provedores) por contexto autorizado. |
| `GET` | `/financeiro/credenciais/:id/webhook-secret` | Consulta o segredo de webhook atual (texto plano); só o dono do contexto (instituição, ou admin FPP em `spuri`). |
| `POST` | `/financeiro/credenciais/:id/webhook-secret/rotacionar` | Gera novo segredo da própria academia ou, para admin FPP, somente de `spuri`. |
| `POST` | `/financeiro/cobrancas` | Cria cobrança GPO ou REF genérica no provedor ativo. |
| `POST` | `/financeiro/qr-codes` | Gera QR Code (`GPO_QR`) no provedor ativo e devolve `qrCodeArr` em base64 quando enviado pelo provedor. |
| `GET` | `/financeiro/cobrancas/:id` | Consulta cobrança por id do provedor, id interno ou `merchantTransactionId`. |
| `GET` | `/financeiro/cobrancas` | Lista cobranças (mensalidade, serviço extra, avulsa) do contexto autorizado, com filtros e paginação. |
| `GET` | `/financeiro/cobrancas/estudante/:codigo` | Lista todas as cobranças de um estudante, em qualquer estado — acessível ao próprio estudante. |
| `POST` | `/financeiro/cobrancas/:id/cancelar` | Cancela localmente uma cobrança pendente do próprio contexto. |
| `POST` | `/financeiro/mensalidades/configuracoes` | A própria academia privada versiona valor e mês final de cobrança por ano/curso. |
| `GET` | `/financeiro/mensalidades/configuracoes` | Lista a configuração vigente de mensalidade de uma academia. |
| `POST` | `/financeiro/mensalidades/inicio-cobranca` | A própria academia define mês inicial excepcional ao entrar no ano letivo em curso. |
| `GET` | `/financeiro/mensalidades/estudante/:codigo` | Calcula sob consulta os meses devidos, pagos ou anulados, inclusive históricos. |
| `POST` | `/financeiro/mensalidades/obrigacoes/anular` | Anula, com evento por mês, obrigações de estudante da própria academia. |
| `POST` | `/financeiro/mensalidades/obrigacoes/reativar` | Reativa obrigações antes anuladas da própria academia. |
| `DELETE` | `/financeiro/credenciais` | Remove as credenciais de um provedor da própria academia ou, para admin FPP, somente de `spuri` (`409` com cobranças pendentes). |
| `DELETE` | `/financeiro/mensalidades/configuracoes` | A própria academia remove a configuração vigente sem apagar o histórico de preço cobrado. |
| `DELETE` | `/financeiro/mensalidades/inicio-cobranca` | A própria academia remove a exceção de início de cobrança, voltando ao mês natural. |
| `POST` | `/webhooks/appypay/gpo` | Recebe webhook público da AppyPay para eventos GPO. |
| `POST` | `/webhooks/appypay/ref` | Recebe webhook público da AppyPay para eventos REF. |
| `POST` | `/webhooks/paypay/notificacoes` | Recebe as notificações públicas do PayPay (assinadas com RSA), para qualquer método (19.30). |

#### 19.1 POST /financeiro/credenciais

**Escopo da rota:** configuração de credenciais de **um provedor** para um contexto financeiro. Use para cadastrar o contexto global `spuri` ou a credencial de uma academia. Não consulta saldos, não cria cobrança e não retorna segredos em claro. O formulário de credenciais deve ser montado a partir do catálogo (19.27): os campos variam por provedor.

**Proteção:** autenticado + academia dona do próprio contexto ou admin FPP exclusivamente para o contexto `spuri`. Para academia, `contexto_tipo` e `codigo_academia` são resolvidos pelo token. Admin FPP recebe `403` ao tentar configurar credenciais de uma academia.

**Request JSON (provedor `APPYPAY`):**

```json
{
  "contexto_tipo": "academia",
  "codigo_academia": "LDA20261",
  "provedor": "APPYPAY",
  "credenciais": {
    "client_id": "appy-client-id",
    "client_secret": "appy-client-secret",
    "gpo_method": "GPO_METHOD_ID",
    "ref_method": "REF_METHOD_ID"
  }
}
```

**Response 201:**

```json
{
  "id": "2f0f8d8f-27a1-4b2d-9a70-8e26d208f7e4",
  "contexto_tipo": "academia",
  "codigo_academia": "LDA20261",
  "ambiente": "test",
  "provedor": "APPYPAY",
  "credenciais_mascaradas": {
    "client_id": "****d-id",
    "gpo_method": "****D_ID",
    "ref_method": "****D_ID"
  },
  "ativo": true,
  "webhook_header_name": "X-Spuri-Webhook-Secret",
  "webhook_secret": "aB3xY9kLm2PqRtZ",
  "updated_at": "2026-08-08T12:00:00Z"
}
```

**Regras de negócio:**

- `provedor` é obrigatório e precisa existir no catálogo (`400` caso contrário). `credenciais` é indexado pelas chaves de `campos_credenciais` do provedor; o provedor valida presença e formato. Na AppyPay, `client_id`, `client_secret`, `gpo_method` (começa por `GPO_`) e `ref_method` (começa por `REF_`) são obrigatórios. `resource` não é enviado neste endpoint: é lido da variável de ambiente `APPYPAY_RESOURCE`, com o mesmo valor para todas as academias e para o Spuri no mesmo ambiente.
- Configurar credenciais **não** troca o provedor ativo, exceto quando o contexto ainda não tem nenhum provedor definido: nesse caso o provedor configurado passa a ser o ativo (`ativo: true`). Para trocar de provedor use `PUT /financeiro/provedor` (19.28). Um contexto pode ter credenciais de vários provedores ao mesmo tempo (uma por provedor e ambiente); só um é o ativo.
- No **PayPay**, `partner_id` (só dígitos), `sale_product_code` (9 caracteres), `chave_privada` (RSA, mínimo 1024 bits, PKCS#8 ou PKCS#1, em base64 ou PEM) e `chave_publica_paypay` (a chave pública **oficial do PayPay**, X.509, em base64 ou PEM) são obrigatórios. As chaves são validadas e guardadas normalizadas; a pública informada não pode ser a pública da chave privada (erro comum: colar a própria chave). O `Endereço da API` não é enviado aqui: vem da chave de sistema `PAYPAY_API_URL`.
- Nos provedores com `usa_segredo_webhook=true` (AppyPay), o segredo de webhook não é enviado pelo cliente: o backend gera automaticamente um valor alfanumérico de 15 caracteres na criação da credencial e devolve-o em texto plano apenas nesta resposta (campo `webhook_secret`), para o usuário colar no painel de webhooks do provedor. O nome do cabeçalho HTTP (`webhook_header_name`) é fixo para toda a plataforma (`X-Spuri-Webhook-Secret`) — a AppyPay confirmou que o painel deles só oferece um único par nome/valor de cabeçalho HTTP, por isso não existe modo de autenticação alternativo (ex.: Basic Auth). Provedores que não usam segredo não devolvem `webhook_secret` nem `webhook_header_name`.
- Uma academia não pode criar credenciais para `spuri` nem para outra academia.
- Admin FPP não pode criar credenciais de academia; pode configurar somente as credenciais do contexto global `spuri`.
- O backend cifra segredos em armazenamento próprio (`financeiro_segredos_provedor`) e grava no ledger apenas metadados/máscaras (`CredenciaisProvedorConfiguradas`).

#### 19.2 PUT /financeiro/credenciais/:id

**Escopo da rota:** atualização/substituição completa dos dados de conta do provedor (campos de `credenciais`) da credencial identificada por `:id`. Não altera o segredo de webhook — para isso, use `POST .../webhook-secret/rotacionar` (seção 19.13). O provedor de uma credencial existente não muda: o `provedor` do corpo tem de ser o da credencial.

**Proteção:** autenticado + academia dona do próprio contexto ou admin FPP exclusivamente quando a credencial pertence ao contexto `spuri`. O `id` precisa ser UUID válido; admin FPP recebe `403` para atualizar credencial de academia.

**Request JSON:** igual ao `POST /financeiro/credenciais`.

**Response 200:** igual ao `POST /financeiro/credenciais` (sem `webhook_secret`), com o mesmo `id` informado na URL e `updated_at` atualizado. Acrescenta dois campos que descrevem o efeito da edição sobre as cobranças pendentes (omitidos quando valem zero/`false`):

```json
{ "snapshot_criado": true, "cobrancas_pendentes": 2 }
```

- `cobrancas_pendentes`: quantas cobranças pendentes o provedor tem no contexto.
- `snapshot_criado`: `true` quando a edição alterou algum valor e havia pendentes que dependiam da credencial editada — as credenciais **anteriores** foram arquivadas (snapshot) para concluí-las.

**Regras de negócio:**

- A atualização revalida todas as regras do cadastro de credenciais; envie o conjunto completo de campos obrigatórios.
- A atualização é sempre uma substituição completa dos dados de conta; o segredo de webhook nunca é alterado por este endpoint — ele só muda por rotação explícita (`POST .../webhook-secret/rotacionar`, seção 19.13).
- A rota não expõe o valor antigo nem o novo valor dos segredos.
- **Snapshot ao editar (2.9.0).** Quando existem cobranças pendentes do provedor no contexto e a edição altera algum valor, o estado anterior das credenciais é arquivado (mesma estrutura do snapshot por remoção, com `motivo: "editada"`) e as pendentes passam a apontar para ele; a credencial ativa mantém o mesmo `id` e recebe os valores novos. As pendentes continuam a ser consultadas, canceladas e autenticadas por webhook com os segredos com que foram emitidas; o snapshot é descartado (com os segredos do cofre) quando a última pendente é resolvida. Cobranças criadas depois da edição usam as credenciais novas. Reenviar os mesmos valores, ou editar sem pendentes, não cria snapshot. Uma segunda edição com pendentes que já usam um snapshot não cria outro.
- O mesmo vale para o `POST /financeiro/credenciais` quando ele atualiza uma credencial já existente do mesmo contexto/ambiente/provedor.
- Academia só pode manter o escopo no próprio contexto; mudança para `spuri` ou outra academia é bloqueada por autorização.

#### 19.3 GET /financeiro/credenciais

**Escopo da rota:** leitura de credenciais mascaradas, de todos os provedores do contexto, para telas administrativas/operacionais. Não testa credenciais, não devolve segredos e não cria cobrança.

**Proteção:** autenticado + academia ou admin FPP.

**Query params:**

| Campo | Tipo | Obrigatório | Descrição |
|---|---|---|---|
| `contexto_tipo` | string | Não | `spuri` ou `academia`. Para academia autenticada é forçado para `academia`. |
| `codigo_academia` | string | Não | Código da academia. Para academia autenticada é forçado para o código do token. |
| `provedor` | string | Não | Restringe a um provedor (ex.: `APPYPAY`). |

**Response 200:**

```json
[
  {
    "id": "2f0f8d8f-27a1-4b2d-9a70-8e26d208f7e4",
    "contexto_tipo": "academia",
    "codigo_academia": "LDA20261",
    "ambiente": "test",
    "provedor": "APPYPAY",
    "credenciais_mascaradas": { "client_id": "****d-id", "gpo_method": "****D_ID", "ref_method": "****D_ID" },
    "ativo": true,
    "webhook_header_name": "X-Spuri-Webhook-Secret",
    "updated_at": "2026-08-08T12:00:00Z"
  }
]
```

**Regras de negócio:**

- Academias sempre recebem somente as próprias credenciais.
- Admin FPP pode filtrar por contexto; sem filtro, recebe as credenciais autorizadas pela consulta.
- `ativo` indica que aquele é o provedor definido para o contexto da credencial; o frontend usa-o para saber se o contexto já pode cobrar.
- Credenciais gravadas antes da Tarefa 119 (campos planos da AppyPay no ledger) são devolvidas já no formato neutro, com `provedor: "APPYPAY"`.
- Máscaras não devem ser usadas como segredos pelo cliente; rotação de segredos do provedor exige `PUT` com os valores reais. O segredo de webhook tem rotação própria (`POST .../credenciais/:id/webhook-secret/rotacionar`, seção 19.13) e nunca aparece mascarado aqui — só em texto pleno pelas rotas dedicadas (seções 19.1, 19.12 e 19.13).

#### 19.4 POST /financeiro/cobrancas

> Numa cobrança `REF` a resposta traz também `valor` e o bloco `referencia` (ou `referencia_situacao`): ver 19.32.

**Escopo da rota:** cria uma cobrança genérica para pagamento GPO ou REF no contexto autorizado, **pelo provedor ativo do contexto**. A rota encaminha ao provedor os campos de cobrança e persiste o resultado para idempotência e consulta posterior. Os objetos `paymentInfo`, `options` e `notify` são sacos de extensão interpretados pelo provedor (nomes e formato da AppyPay, hoje o único provedor implementado).

**Proteção:** autenticado + academia do próprio contexto ou admin FPP.

**Campos do request:**

| Campo | Tipo | Obrigatório | Descrição e regras |
|---|---|---|---|
| `contexto_tipo` | string | Sim para admin FPP; não efetivo para academia | Contexto financeiro: `spuri` ou `academia`. Para um usuário de academia, omita o campo ou envie `academia`; qualquer outro valor é recusado e o backend fixa o contexto como `academia`. |
| `codigo_academia` | string | Sim quando o contexto final for `academia` e o chamador for admin FPP | Código da academia dona da cobrança. Para usuário de academia, omita o campo ou envie o código presente no token; outro código é recusado e o backend usa o valor do token. Não se aplica ao contexto `spuri`. |
| `amount` | número (`float64`) | Sim | Valor da cobrança, estritamente maior que zero, com no máximo duas casas decimais e no máximo `999999999999.99`. O contrato segue `number<double>` da AppyPay. |
| `currency` | string | Não | Moeda da cobrança. Aceita somente `AOA`; se omitida, o backend usa `AOA`. |
| `description` | string | Sim | Descrição não vazia da cobrança, por exemplo a mensalidade ou o serviço cobrado. |
| `merchantTransactionId` | string | Não | Identificador externo da transação. Deve ser alfanumérico, sem espaços ou símbolos, com no máximo 15 caracteres. Se omitido, é gerado pelo backend. Reutilize o mesmo valor ao repetir uma tentativa: ele é a chave de idempotência global e também pode ser usado no `GET /financeiro/cobrancas/:id`. |
| `paymentMethod` | string | Sim | Método a usar: `GPO`, `REF`, ou o identificador configurado na credencial que comece por `GPO_` ou `REF_`. O backend resolve `GPO`/`REF` para o método efetivamente cadastrado nas credenciais do contexto. |
| `paymentInfo` | objeto | Condicional | Dados específicos do método. Para GPO, `paymentInfo.phoneNumber` é obrigatório e não pode estar vazio. Para REF, ele pode ser omitido ou vazio; se tiver qualquer campo, deve conter os três campos string não vazios: `referenceNumber`, `dueDate` e `nib`. O objeto é enviado ao gateway. |
| `options` | objeto | Não | Opções adicionais encaminhadas à AppyPay. Aceita no máximo duas chaves; os nomes e valores devem seguir o contrato do método AppyPay configurado. |
| `notify` | objeto | Não | Dados/instruções de notificação encaminhados à AppyPay. A API não impõe uma estrutura própria; use o formato aceito pelo gateway para o método configurado, por exemplo `{ "email": "..." }`. |
| `async` | booleano | Não | Define se a chamada ao gateway pode ser assíncrona. Quando omitido, vale `false`. |

**Exemplo — GPO com telefone e notificação:**

```json
{
  "contexto_tipo": "academia",
  "codigo_academia": "LDA20261",
  "amount": 12500,
  "currency": "AOA",
  "description": "Propina de agosto de 2026",
  "merchantTransactionId": "P2608LDA000001",
  "paymentMethod": "GPO",
  "paymentInfo": {
    "phoneNumber": "+244923000000"
  },
  "notify": {
    "email": "encarregado@example.com"
  },
  "async": false
}
```

**Exemplo — REF simples, sem `paymentInfo`:**

```json
{
  "contexto_tipo": "academia",
  "codigo_academia": "LDA20261",
  "amount": 12500,
  "description": "Propina de agosto de 2026",
  "merchantTransactionId": "P2608LDA000002",
  "paymentMethod": "REF"
}
```

Neste caso, `currency` assume `AOA` e a AppyPay gera os dados de referência segundo a configuração da credencial.

**Exemplo — REF com dados de referência e opções do gateway:**

```json
{
  "contexto_tipo": "spuri",
  "amount": 3500,
  "currency": "AOA",
  "description": "Taxa de inscrição",
  "merchantTransactionId": "TXINSCR260801",
  "paymentMethod": "REF",
  "paymentInfo": {
    "referenceNumber": "202608010001",
    "dueDate": "2026-08-31",
    "nib": "000400000000000000001"
  },
  "options": {
    "expiresIn": 86400
  },
  "async": true
}
```

`contexto_tipo: "spuri"` é destinado a admin FPP. Os nomes de `options` ilustram o encaminhamento ao gateway; confirme os campos aceitos pela configuração AppyPay em uso.

**Response 201:**

```json
{
  "id": "4d2bbf53-c8c0-4c9a-a3f4-5a0f0cf988d1",
  "provider_charge_id": "APPYPAY-987654",
  "merchant_transaction_id": "P2608LDA000001",
  "status": "pendente",
  "response": {
    "status": "Accepted"
  }
}
```

| Campo da resposta | Descrição |
|---|---|
| `id` | UUID interno da cobrança no Spuri. |
| `provedor` | Provedor (PSP) que emitiu a cobrança, ex.: `APPYPAY`. |
| `provider_charge_id` | Identificador retornado pelo provedor, quando ele o fornece. |
| `merchant_transaction_id` | Identificador enviado ou gerado para a cobrança. |
| `status` | Estado retornado pelo provedor, traduzido para o vocabulário da plataforma; se ele não retornar um estado, a API informa `criada`. |
| `response` | Resposta bruta sanitizada do provedor. Seus campos variam por provedor, método e versão. |

**Regras de negócio:**

- Exige um provedor ativo, com credenciais, no contexto resolvido, e que o provedor suporte o método (`404` sem provedor/credenciais; `400` com `método de pagamento indisponível no provedor do contexto`).
- A resposta traz `provedor`, o PSP que emitiu a cobrança; todas as operações seguintes sobre ela seguem esse provedor (mecanismo retroativo, regras gerais).
- `amount` deve ser positivo, ter no máximo duas casas decimais e não passar de `999999999999.99`; `currency`, `description` e `paymentMethod` devem ser coerentes com o método configurado na credencial.
- `merchantTransactionId` é a referência externa recomendada para idempotência e posterior consulta.
- O mesmo `merchantTransactionId` devolve o resultado já persistido e não cria uma nova cobrança. Enquanto a primeira requisição ainda estiver sendo processada, a repetição recebe `409` e pode ser tentada novamente.
- **PayPay:** `REF` exige valor **acima de 1000 Kz** e `GPO` (MULTICAIXA Express) exige em `paymentInfo.phoneNumber` os 9 dígitos do número registado no Express (aceita `+244`, `244` e espaços); `GPO_QR` não é suportado (`400`). Estas regras são validadas **antes** de qualquer registo: um pedido impossível devolve `400` e não deixa cobrança `Failed` nem chega ao PayPay. Em `REF`, a resposta traz em `response` a `entity_id` (entidade) e a `reference_id` (referência) para o pagador; o `trade_token` e o `dynamic_link` do PayPay nunca são guardados nem devolvidos. O IP de quem pediu o pagamento segue no pedido ao PayPay (`payer_ip`).
- A cobrança é registrada no ledger como solicitação e, conforme resposta da AppyPay, como criada ou `Failed` (se a própria chamada HTTP à AppyPay falhar, sem chegar a existir cobrança do lado do provedor).

#### 19.5 POST /financeiro/qr-codes

**Escopo da rota:** cria uma cobrança GPO com QR Code. Use quando o cliente precisa exibir um QR Code de pagamento gerado pelo gateway. O método GPO é obtido exclusivamente das credenciais do contexto, portanto esta rota não aceita `paymentMethod` nem `paymentInfo`.

**Proteção:** autenticado + academia do próprio contexto ou admin FPP.

**Campos do request:**

| Campo | Tipo | Obrigatório | Descrição e regras |
|---|---|---|---|
| `contexto_tipo` | string | Sim para admin FPP; não efetivo para academia | Contexto financeiro: `spuri` ou `academia`. Para uma academia autenticada, omita o campo ou envie `academia`; outro valor é recusado e o backend fixa o contexto como `academia`. |
| `codigo_academia` | string | Sim quando o contexto final for `academia` e o chamador for admin FPP | Academia dona do QR Code. Para uma academia autenticada, omita o campo ou envie o código do token; outro código é recusado e o backend usa o valor do token. Não se aplica a `spuri`. |
| `amount` | número (`float64`) | Sim | Valor do QR Code, estritamente maior que zero, com no máximo duas casas decimais e no máximo `999999999999.99`. |
| `currency` | string | Não | Moeda do QR Code. Se omitida, o backend usa `AOA`. |
| `description` | string | Sim | Descrição não vazia do pagamento. |
| `merchantTransactionId` | string | Não | Referência externa e chave de idempotência. Deve ser alfanumérica e ter no máximo 15 caracteres. Se omitida, é gerada pelo backend. |
| `qrCodeType` | string | Não | Tipo do QR Code: `SINGLE` (padrão) para uma utilização ou `MULTIPLE` para múltiplas utilizações dentro dos limites informados. O valor é normalizado para maiúsculas. |
| `minAmount` | número (`float64`) | Sim para `MULTIPLE` | Valor mínimo positivo, com no máximo duas casas decimais e no máximo `999999999999.99`, aceito em cada pagamento do QR Code múltiplo. Não é usado no tipo `SINGLE`. |
| `maxTransactions` | inteiro | Sim para `MULTIPLE` | Quantidade máxima de pagamentos permitidos pelo QR Code múltiplo. Não é usado no tipo `SINGLE`. |
| `startDate` | string | Sim para `MULTIPLE` | Início da validade do QR Code múltiplo, no formato esperado pela AppyPay. Não é usado no tipo `SINGLE`. |
| `endDate` | string | Sim para `MULTIPLE` | Fim da validade do QR Code múltiplo, no formato esperado pela AppyPay. Não é usado no tipo `SINGLE`. |

**Exemplo — QR Code `SINGLE`:**

```json
{
  "contexto_tipo": "academia",
  "codigo_academia": "LDA20261",
  "amount": 12500,
  "currency": "AOA",
  "description": "Pagamento com QR Code",
  "merchantTransactionId": "Q2608LDA000001",
  "qrCodeType": "SINGLE"
}
```

Neste caso, `currency` foi informada explicitamente; ela poderia ser omitida e assumiria `AOA`.

**Exemplo — QR Code `MULTIPLE`:**

```json
{
  "contexto_tipo": "academia",
  "codigo_academia": "LDA20261",
  "amount": 5000,
  "currency": "AOA",
  "description": "QR Code para pagamentos parciais da propina",
  "merchantTransactionId": "Q2608LDA000002",
  "qrCodeType": "MULTIPLE",
  "minAmount": 1000,
  "maxTransactions": 5,
  "startDate": "2026-08-08T00:00:00Z",
  "endDate": "2026-08-31T23:59:59Z"
}
```

Para `MULTIPLE`, os quatro campos adicionais são obrigatórios. Seus valores e formato são encaminhados à AppyPay; use os limites e o formato de datas aceitos pelo gateway configurado.

**Response 201:**

```json
{
  "id": "76f2971c-4a7d-48f7-92c2-f8d3b28e9a2d",
  "provider_charge_id": "APPYPAY-QR-123",
  "merchant_transaction_id": "Q2608LDA000001",
  "status": "pendente",
  "qrCodeArr": "iVBORw0KGgoAAAANSUhEUgAA...",
  "response": {
    "status": "Accepted"
  }
}
```

| Campo da resposta | Descrição |
|---|---|
| `id` | UUID interno do QR Code/cobrança no Spuri. |
| `provedor` | Provedor (PSP) que emitiu o QR Code. |
| `provider_charge_id` | Identificador retornado pelo provedor, quando disponível. |
| `merchant_transaction_id` | Referência enviada ou gerada pela API. |
| `status` | Estado retornado pelo provedor; quando ausente, a API usa `criada`. |
| `qrCodeArr` | Representação do QR Code retornada pelo provedor, normalmente em base64. O cliente deve decodificá-la/interpretá-la conforme o formato retornado pelo gateway antes de exibir. |
| `response` | Resposta bruta sanitizada do provedor, que pode conter campos adicionais próprios dele. |

**Regras de negócio:**

- Usa o método GPO configurado na credencial do contexto.
- `qrCodeType` aceita `SINGLE` (padrão) ou `MULTIPLE`; o segundo exige `minAmount`, `maxTransactions`, `startDate` e `endDate`.
- O mesmo `merchantTransactionId` devolve o QR Code já persistido e não faz uma segunda chamada ao gateway. Enquanto a primeira requisição estiver sendo processada, a repetição recebe `409` e pode ser tentada novamente.
- `qrCodeArr`, quando presente, vem em base64 e deve ser tratado pelo cliente como imagem/representação do QR Code.
- Datas e limites (`minAmount`, `maxTransactions`) são repassados ao gateway conforme suporte da AppyPay.
- O QR Code também gera histórico financeiro no ledger.

#### 19.6 GET /financeiro/cobrancas/:id

> A resposta traz `valor` e, numa cobrança `REF`, o bloco `referencia` gravado, mesmo que a consulta ao provedor não o devolva (19.32).

**Escopo da rota:** consulta uma cobrança financeira já criada, por `provider_charge_id` do provedor, id interno ou `merchantTransactionId`. A consulta ao vivo vai ao **provedor que emitiu a cobrança**, com as credenciais dele, mesmo que o contexto já tenha trocado de provedor ou removido as credenciais (nesse caso, com o snapshot delas).

**Proteção:** autenticado + academia do próprio contexto ou admin FPP.

**Query params:**

| Campo | Tipo | Obrigatório | Descrição |
|---|---|---|---|
| `contexto_tipo` | string | Não | Contexto financeiro consultado. Para academia autenticada é forçado para `academia`. |
| `codigo_academia` | string | Não | Academia dona da cobrança. Para academia autenticada é forçado para o código do token. |

**Response 200:**

```json
{
  "id": "4d2bbf53-c8c0-4c9a-a3f4-5a0f0cf988d1",
  "provider_charge_id": "APPYPAY-987654",
  "merchant_transaction_id": "P2608LDA000001",
  "status": "paga",
  "response": {
    "status": "Success",
    "paidAt": "2026-08-08T12:30:00Z"
  }
}
```

**Regras de negócio:**

- A consulta respeita isolamento por contexto: academia não consulta cobrança de outra academia nem do `spuri`.
- O `:id` pode ser o identificador retornado pelo provider ou o `merchantTransactionId` informado na criação.
- A consulta grava evento financeiro apenas quando o estado, identificador do provider ou resposta relevante mudar; consultas sem mudança não poluem o ledger.
- Se a consulta detectar `Success` da AppyPay depois de a cobrança ter sido cancelada localmente, grava `CobrancaConflitoPosCancelamento` e preserva o status local `cancelada`, para reconciliação manual por admin FPP.

#### 19.7 GET /financeiro/cobrancas

> Cada cobrança `REF` traz `referencia` (ou `referencia_situacao` enquanto pendente e sem o bloco), também na lista por estudante (19.8). Ver 19.32.

**Escopo da rota:** lista, numa única lista paginada, os pagamentos (mensalidade, serviço extra ou avulsa) do contexto autorizado — visão de academia/admin sobre pagamentos recebidos e pendentes. Quando filtrada por turma, curso, ano acadêmico ou ano letivo, a lista também inclui as pendências de mensalidade que ainda não foram pagas e não têm nenhuma cobrança real vinculada — ver as regras de negócio abaixo sobre `status: "pendente"`. Para o estudante consultar o próprio histórico de pagamentos, use 19.8.

**Proteção:** autenticado + academia do próprio contexto ou admin FPP. Estudantes recebem `403` nesta rota.

**Query params:**

| Campo | Tipo | Obrigatório | Descrição |
|---|---|---|---|
| `contexto_tipo` | string | Não | Contexto financeiro consultado. Para academia autenticada é forçado para `academia`. |
| `codigo_academia` | string | Não | Academia dona das cobranças. Para academia autenticada é forçado para o código do token. |
| `estado` | string, repetível | Não | Filtra pelo estado de uma cobrança real. Aceita o texto exato persistido em `status` — estados internos (`cancelada`) e estados crus da AppyPay (`Success`, `Failed`, `Cancelled`, `Expired`) — mais dois estados canônicos com equivalência histórica: `aguardando_pagamento` (cobrança gerada/tentada, ainda sem resolução do provedor; casa também com cobranças antigas gravadas antes desta forma existir) e `Failed` (casa também com `falhada`, o valor bruto que cobranças antigas usavam quando a própria chamada HTTP à AppyPay falhava, sem chegar a existir cobrança do lado do provedor — daqui pra frente gravado já como `Failed`; ver 19.4). Repita o parâmetro para casar mais de um valor (`?estado=Success&estado=aguardando_pagamento`). Também filtra os itens sintéticos: como toda pendência sintética tem sempre `status: "pendente"`, um filtro de `estado` que não inclua `"pendente"` exclui as pendências do resultado (ver regras de negócio). |
| `tipo` | string, repetível | Não | Filtra por origem: `mensalidade`, `servico_extra` ou `avulsa`. Mesma lógica de `estado`: como toda pendência sintética é sempre `origem: "mensalidade"`, um filtro de `tipo` que não inclua `"mensalidade"` exclui as pendências do resultado. |
| `turma_id` | UUID | Não | Restringe a pagamentos de mensalidade vinculados a esta turma. Só afeta cobranças reais de origem `mensalidade` — ver regras de negócio. |
| `curso_id` | UUID | Não | Restringe a pagamentos de mensalidade vinculados a este curso. Mesma ressalva de `turma_id`. |
| `ano_academico` | string | Não | Restringe a pagamentos de mensalidade deste ano/classe (ex.: `7_ano_fundamental`). Mesma ressalva de `turma_id`. |
| `ano_letivo` | string | Não | Restringe a pagamentos de mensalidade deste ano letivo (ex.: `2026_2027`). Mesma ressalva de `turma_id`. |
| `mes` | inteiro (1-12) | Não | Restringe a um mês de calendário específico. Só tem efeito quando combinado com pelo menos um dos quatro filtros acima; sozinho, é ignorado silenciosamente (não delimita o suficiente — um mês de calendário pode abranger estudantes de vários anos letivos diferentes). `400` se fora do intervalo 1-12. |
| `limit` | inteiro | Não | Itens por página. Padrão 50, mínimo 1, máximo 1000. |
| `offset` | inteiro | Não | Deslocamento de paginação. Padrão 0. |

**Response 200:**

```json
{
  "pagamentos": [
    {
      "codigo_academia": "ACA001",
      "origem": "mensalidade",
      "status": "pendente",
      "valor": 15000.00,
      "moeda": "AOA",
      "descricao": "Propinas ACA001: 1 mensalidade(s) — pendência sem cobrança gerada",
      "codigo_estudante": "EST0002",
      "mensalidades": [{"ano_letivo": "2025_2026", "mes": 9}],
      "id": "b6f2e6b1-3f1a-5e9c-8f2a-1a2b3c4d5e6f",
      "contexto_tipo": "academia"
    },
    {
      "id": "7c1a9e2d-...",
      "provider_charge_id": "APPYPAY-987655",
      "merchant_transaction_id": "P2608LDA000002",
      "contexto_tipo": "academia",
      "codigo_academia": "ACA001",
      "origem": "mensalidade",
      "status": "aguardando_pagamento",
      "valor": 1000.00,
      "moeda": "AOA",
      "descricao": "Mensalidade novembro/2025",
      "metodo_pagamento": "GPO",
      "codigo_estudante": "EST0003",
      "mensalidades": [{"ano_letivo": "2025_2026", "mes": 11}],
      "atualizado_em": "2026-08-25T09:10:00Z"
    },
    {
      "id": "4d2bbf53-c8c0-4c9a-a3f4-5a0f0cf988d1",
      "provider_charge_id": "APPYPAY-987654",
      "merchant_transaction_id": "P2608LDA000001",
      "contexto_tipo": "academia",
      "codigo_academia": "ACA001",
      "origem": "mensalidade",
      "status": "Success",
      "valor": 1000.00,
      "moeda": "AOA",
      "descricao": "Mensalidade outubro/2025",
      "metodo_pagamento": "GPO",
      "codigo_estudante": "EST0001",
      "mensalidades": [{"ano_letivo": "2025_2026", "mes": 10}],
      "atualizado_em": "2026-08-08T12:30:00Z"
    }
  ],
  "total": 3,
  "total_geral": 3,
  "limit": 50,
  "offset": 0
}
```

**Regras de negócio:**

- Cada item de `pagamentos` tem o mesmo formato, dos dois tipos possíveis — `status` sozinho já diz qual é:
  - Qualquer `status` diferente de `"pendente"` (incluindo `"aguardando_pagamento"`) — um pagamento real, com todos os campos vindos de uma cobrança de fato criada (`id` real, `atualizado_em` presente, e opcionalmente `provider_charge_id`/`merchant_transaction_id`/`metodo_pagamento` quando fizer sentido). Não devolve `payment_info`, `response` (resposta crua da AppyPay) nem `qrCodeArr`; para o detalhe completo de uma cobrança específica, use 19.6.
  - `status: "pendente"` — um mês de mensalidade que ainda não foi pago (nem anulado) e não tem **nenhuma** cobrança real vinculada (nem sequer uma tentativa falhada) — sintetizado a partir da mesma computação de 19.17 (`MensalidadeMesView`). `id` é determinístico (hash estável de academia+estudante+ano_letivo+mês — a mesma pendência sempre tem o mesmo `id` entre chamadas, útil como key de lista no cliente), `atualizado_em` é sempre ausente (não existe nenhuma atividade real para reportar), e `metodo_pagamento`/`provider_charge_id`/`merchant_transaction_id` também ficam ausentes.
- **`status` sozinho já diz se existe uma cobrança real por trás do item** — `"pendente"` é exclusivo das pendências sintéticas; uma cobrança real nunca usa esse valor. Assim que uma cobrança é gerada/tentada (mesmo antes de qualquer resposta do provedor), seu status passa a ser `"aguardando_pagamento"` — o estado canônico que substitui os antigos `"solicitada"`/`"criada"` (gravados localmente antes de qualquer resposta da AppyPay) e os estados crus `"Requested"`/`"Pending"` que a própria AppyPay documenta para essa mesma fase (cobrança gerada, ainda sem resolução). Cobranças criadas antes desta forma existir, se ainda não resolvidas, continuam sendo lidas e filtradas como `"aguardando_pagamento"` também (equivalência histórica, não é preciso reprocessar nada). Mesmo raciocínio para `"Failed"`: cobranças criadas antes de existir esse valor único, quando a própria chamada HTTP à AppyPay falhava (sem chegar a existir cobrança do lado do provedor), foram gravadas com o valor local `"falhada"` — continuam sendo lidas e filtradas como `"Failed"` (idem, equivalência histórica).
- Estados terminais de uma cobrança real (não mudam mais sozinhos): `"Success"` (paga), `"Failed"` (recusada no processador da AppyPay, ou — para cobranças antigas — a própria chamada HTTP à AppyPay falhou sem chegar a existir cobrança do lado do provedor), `"Cancelled"` (cancelada do lado da AppyPay), `"Expired"` (referência REF expirada sem pagamento) e `"cancelada"` (cancelamento feito pelo Spuri, 19.9).
- Um mês com uma cobrança real **falhada** aparece como item real (`status: "Failed"`) — **não** gera também um item sintético duplicado para o mesmo mês, mesmo continuando a valer como "ainda não pago" internamente (ver 19.17 e a tarefa que corrigiu esse critério). A cobrança real, com seu histórico verdadeiro, já é a representação desse mês na lista.
- `origem` é derivada do payload persistido para itens reais, nunca gravada separadamente: `servico_extra` quando a cobrança tem `codigo_inscricao_servico`, `mensalidade` quando tem `codigo_estudante` (e não tem `codigo_inscricao_servico`), `avulsa` nos demais casos. Itens sintéticos são sempre `origem: "mensalidade"`. Um valor de `tipo` fora de `mensalidade`, `servico_extra` e `avulsa` (incluindo o antigo `matricula`) é recusado com `400`.
- **Ordenação:** itens sintéticos (`status: "pendente"`) sempre vêm primeiro — representam ação pendente ("isto ainda precisa de uma cobrança"). Depois vêm os itens reais, por `updated_at DESC` (atividade mais recente primeiro). A paginação (`limit`/`offset`) percorre essa ordem combinada como uma lista única.
- `total` é o número de itens nesta página; `total_geral` é o total real (pendências sintéticas + cobranças reais) que casa com os filtros aplicados.
- `turma_id`, `curso_id`, `ano_academico` e `ano_letivo` só têm efeito sobre cobranças reais de origem `mensalidade`: usar qualquer um deles exclui automaticamente cobranças de `matricula` e `avulsa` do resultado, porque essas duas origens não têm um vínculo de turma/ano letivo resolvível (a cobrança de matrícula antecede a atribuição de turma do estudante). Pendências sintéticas só existem para `mensalidade`, então também dependem de pelo menos um desses quatro filtros — sem nenhum, nenhum item sintético é computado nem aparece na lista (evita varrer a academia inteira sem limite a cada chamada).
- **Marcas de cobrança paga com problema (opcionais, só aparecem quando verdadeiras):** `pago_em_duplicidade` e `duplicidade_com` (ids das outras cobranças já pagas da mesma dívida) e `pagamento_divergente` com `valor_pago_provedor` (o `valor` é o cobrado). Ver 19.31.
- **Itens sintéticos respeitam `estado` e `tipo`:** como toda pendência sintética é sempre `status: "pendente"` e `origem: "mensalidade"`, informar `estado` sem incluir `"pendente"`, ou `tipo` sem incluir `"mensalidade"`, exclui as pendências do resultado — mesmo dentro do escopo de turma/curso/ano onde elas normalmente apareceriam. Sem nenhum desses dois filtros, pendências continuam incluídas normalmente.

#### 19.8 GET /financeiro/cobrancas/estudante/:codigo

**Escopo da rota:** lista, numa única lista paginada, TODOS os pagamentos que um estudante já teve — cobranças reais, em qualquer estado, academia ou origem (incluindo a cobrança da matrícula original, mesmo que ela tenha sido paga antes de o estudante existir como tal), e pendências de mensalidade que ainda não têm nenhuma cobrança real vinculada. Mesmo formato de resposta de 19.7 — ver as regras de negócio ali sobre `status: "pendente"`. É a visão do próprio estudante sobre o seu histórico de pagamentos. Para a visão de academia/admin sobre cobranças recebidas, use 19.7.

**Proteção:** o próprio estudante (`:codigo` deve ser o código do token), academia à qual o estudante pertence ou pertenceu (mesmo vínculo histórico de `GET /financeiro/mensalidades/estudante/:codigo`), ou admin FPP.

**Query params:**

| Campo | Tipo | Obrigatório | Descrição |
|---|---|---|---|
| `estado` | string, repetível | Não | Mesmo filtro de 19.7 (inclusive a equivalência histórica de `aguardando_pagamento` e de `Failed`, e o efeito sobre itens sintéticos). Sem filtro, devolve todos os estados. |
| `tipo` | string, repetível | Não | Mesmo filtro de 19.7: `mensalidade`, `servico_extra` ou `avulsa`. |
| `turma_id` | UUID | Não | Mesmo filtro de 19.7. Só tem efeito quando quem consulta é a academia (isto é, quando o contexto de uma única academia já está resolvido) — ver regras de negócio. |
| `curso_id` | UUID | Não | Mesma ressalva de `turma_id`. |
| `ano_academico` | string | Não | Mesma ressalva de `turma_id`. |
| `ano_letivo` | string | Não | Mesma ressalva de `turma_id`. |
| `limit` | inteiro | Não | Itens por página. Padrão 50, mínimo 1, máximo 1000. |
| `offset` | inteiro | Não | Deslocamento de paginação. Padrão 0. |

**Response 200:** mesma estrutura de 19.7 — com uma diferença importante, ver regras de negócio.

**Regras de negócio:**

- Diferente de 19.7, esta consulta não aceita `contexto_tipo` nem `codigo_academia`: um estudante pode ter mensalidades e serviços extras em mais de uma academia (histórico), e o histórico mostra tudo — exceto quando quem consulta é uma academia, caso em que o resultado é restrito às cobranças feitas a essa academia especificamente (uma academia nunca vê pagamentos que o estudante fez a outra academia, mesmo com vínculo histórico com as duas).
- Sem filtro de `estado`, a listagem inclui cobranças reais pendentes, falhadas e canceladas, não só as pagas — intencional: o objetivo é o estudante conseguir ver tudo que já teve, não só os pagamentos concluídos.
- `turma_id`, `curso_id`, `ano_academico` e `ano_letivo` seguem a mesma restrição de 19.7 (só afetam cobranças reais de origem `mensalidade`), mas só têm efeito quando quem consulta é uma academia (o resultado já está então restrito a uma única academia); quando quem consulta é o próprio estudante ou admin FPP sem restringir a academia, esses quatro filtros são ignorados.
- **Diferença chave em relação a 19.7:** os itens sintéticos (`status: "pendente"`) aqui são **sempre** calculados, sem exigir nenhum dos quatro filtros de escopo — porque esta consulta já está inerentemente limitada a um único estudante, então não há o mesmo risco de varredura sem limite que existe em 19.7 (que precisa de pelo menos um filtro para computar pendências). Mesmo assim, um `estado`/`tipo` que exclua `"pendente"`/`"mensalidade"` continua excluindo-os, igual a 19.7.
- **Não aceita** o parâmetro `mes` — só disponível em 19.7 por enquanto.

**Erros comuns:** `404` estudante inexistente, `403` estudante tentando ver outro código, academia sem vínculo ou admin sem `fpp`.


#### 19.9 POST /financeiro/cobrancas/:id/cancelar

**Escopo da rota:** cancela uma cobrança REF, GPO ou QR Code ainda não paga. Numa cobrança da AppyPay o cancelamento é só local (a AppyPay não documenta endpoint de cancelamento); numa do PayPay o pedido é fechado no provedor (`trade_close`) antes de ser cancelado aqui. A reconsulta prévia vai ao provedor da cobrança.

**Proteção:** autenticado + academia dona da própria cobrança, ou admin FPP somente quando a cobrança pertence ao contexto `spuri`. Ao contrário das demais operações financeiras, admin FPP nunca pode cancelar cobrança de academia.

**Request JSON:**

```json
{
  "motivo": "cobrança emitida em duplicado"
}
```

`motivo` é opcional. O corpo não aceita contexto nem código de academia: eles são fixados pelo actor autenticado.

**Response 200:** a mesma estrutura da consulta, com `status: "cancelada"`.

**Regras de negócio:**

- Antes de registrar `CobrancaCancelada`, o backend reconsulta o provedor da cobrança. Se o estado mais recente já for `Success`, não cancela nem grava evento de cancelamento.
- Cobranças em qualquer estado terminal — `cancelada`, `falhada`, `Success`, `Failed`, `Cancelled` ou `Expired` — não podem ser canceladas novamente ou reabertas. Para cobrar de novo, crie uma nova cobrança com outro `merchantTransactionId`.
- O evento `CobrancaCancelada` é interno ao ledger Spuri. Numa cobrança da AppyPay, uma referência/QR já emitido pode continuar tecnicamente pagável fora da plataforma até expirar; sucesso tardio gera `CobrancaConflitoPosCancelamento`, sem alterar o status local cancelado. Numa cobrança do PayPay, o pedido fica fechado no provedor; se o PayPay recusar o fecho, a resposta é `502`, a cobrança **não** é cancelada e pode tentar de novo. Uma consulta posterior a uma cobrança `cancelada` nunca a reabre, qualquer que seja o estado que o provedor devolva.

#### 19.10 POST /webhooks/appypay/gpo

**Escopo da rota:** entrada pública para notificações da AppyPay do método GPO. As rotas de webhook de cada provedor são declaradas pelo próprio provedor (`/webhooks/<slug>/<caminho>`); as URLs da AppyPay não mudaram com a Tarefa 119.

**Proteção:** pública no roteamento HTTP, autenticada pelo segredo de webhook gerado pelo servidor, enviado no único cabeçalho HTTP fixo da plataforma (`webhook_header_name`, sempre `X-Spuri-Webhook-Secret`). A AppyPay confirmou que a autenticação do webhook sempre viaja por cabeçalho HTTP, nunca por query parameter — por isso este é o único método suportado.

**Request JSON:**

```json
{
  "id": "evt-gpo-0001",
  "merchantTransactionId": "QR-2026-08-LDA20261-0001",
  "status": "Paid",
  "paidAt": "2026-08-08T12:30:00Z"
}
```

**Response 200:** corpo vazio.

**Regras de negócio:** só são candidatas à autenticação as credenciais do provedor da rota (AppyPay); a cobrança é localizada dentro desse provedor e a conferência ao vivo antes de confirmar um sucesso também vai a ele. Evento sem autenticação válida retorna `401`; JSON inválido ou sem identificador retorna `400`; reentregas com o mesmo identificador respondem `200` e são idempotentes. O `status` reportado é refletido na cobrança correspondente sempre que ela ainda não estiver num estado terminal — não só em sucesso: um webhook de `Failed`, `Cancelled` ou `Expired` também atualiza `status` (ver 19.7), evitando que a cobrança fique presa em `aguardando_pagamento` até uma consulta manual (19.6).

#### 19.11 POST /webhooks/appypay/ref

**Escopo da rota:** entrada pública para notificações da AppyPay do método REF.

**Proteção:** igual ao webhook GPO: autenticação pelo segredo de webhook no único cabeçalho HTTP fixo da plataforma (`webhook_header_name`, sempre `X-Spuri-Webhook-Secret`).

**Request JSON:**

```json
{
  "id": "evt-ref-0001",
  "merchantTransactionId": "PROP-2026-08-LDA20261-0001",
  "status": "Paid",
  "reference": {
    "entity": "00348",
    "referenceNumber": "123456789",
    "dueDate": "2027-01-01T15:00:00"
  }
}
```

**Response 200:** corpo vazio.

**Regras de negócio:** aplica as mesmas regras de autenticação, validação mínima e idempotência do webhook GPO; o método interno é `REF`.

- O bloco `reference` é gravado na cobrança como `referencia` (19.32). Se o `id` ainda não for conhecido (envio assíncrono), a cobrança é encontrada pelo `merchantTransactionId`.
- Um aviso de estado **pendente** (por exemplo, referência gerada) tem chave de idempotência própria; o aviso de pagamento que chega depois, com o mesmo `id`, é processado.

#### 19.12 GET /financeiro/credenciais/:id/webhook-secret

**Escopo da rota:** consulta do segredo de webhook atual, em texto plano, de uma credencial já cadastrada.

**Proteção:** autenticado + dono do contexto da credencial, resolvido a partir do `id` da credencial: a própria instituição ou, no contexto `spuri`, o admin com permissão `fpp`. Desde a 17.0.0 o admin **não** lê o segredo de uma instituição (`403`).

**Response 200:**

```json
{
  "webhook_secret": "aB3xY9kLm2PqRtZ",
  "webhook_header_name": "X-Spuri-Webhook-Secret"
}
```

**Regras de negócio:** `webhook_header_name` é a constante fixa da plataforma; `id` inexistente ou fora do contexto autorizado retorna `404`, e falta de permissão retorna `403`.

#### 19.13 POST /financeiro/credenciais/:id/webhook-secret/rotacionar

**Escopo da rota:** gera um novo segredo de webhook para a credencial, invalidando o anterior imediatamente.

**Proteção:** academia dona da credencial ou admin FPP somente para credencial do contexto `spuri`. Admin FPP não consulta (seção 19.12) nem rotaciona o segredo de uma instituição.

**Request JSON:** corpo vazio.

**Response 200:** igual à seção 19.12, com o novo valor de `webhook_secret`.

**Regras de negócio:** a rotação é imediata e definitiva, e grava `SegredoWebhookProvedorRotacionado` no ledger sem expor o valor do segredo no payload do evento.

A obrigação mensal usa a chave estável `(codigo_estudante, codigo_academia, ano_letivo, mes)`. Só academias privadas (`type = "private"`) configuram e geram propinas. Cada mês é resolvido dinamicamente pelo preço vigente no primeiro dia daquele mês e pela turma/curso históricos do estudante no ano letivo; por isso meses antigos não mudam quando há troca posterior de turma, curso ou preço. `mes_fim_cobranca` só aceita `6` ou `7`; setembro é o início natural de fundamental/médio e outubro o de superior, e `POST /financeiro/mensalidades/inicio-cobranca` apenas encurta esse início para o par `(academia, ano_letivo)` informado. Valores seguem a regra financeira única do módulo: `float64`, duas casas, arredondamento *half away from zero*.

#### 19.14 POST e PUT /financeiro/mensalidades/configuracoes

**Escopo da rota:** versiona valor, mês final e métodos de pagamento da mensalidade/propina por nível, ano e curso de uma academia privada.

**Proteção:** exclusiva da academia dona; `codigo_academia` é forçado pelo token. Admin FPP recebe `403` para criar ou versionar configuração de mensalidade de academia.

**Campos do request:**

| Campo | Tipo | Obrigatório | Regras |
|---|---|---|---|
| `codigo_academia` | string | Sim | Deve existir e ser `private`; para academia é forçado pelo token. |
| `nivel` | string | Sim | `fundamental`, `medio` ou `superior`. |
| `ano_academico` | string | Sim | Deve ser oferecido pela academia/curso. |
| `curso_id` | UUID | Médio/superior | Obrigatório para `medio`/`superior` e proibido para `fundamental`; curso deve pertencer à academia, ter o mesmo `type` e oferecer o ano. |
| `valor` | número (`float64`) | Sim | Maior que zero, no máximo duas casas decimais e no máximo `999999999999.99`; fora disso `400`, sem gravar nada no ledger. |
| `mes_fim_cobranca` | inteiro | Sim | Apenas `6` ou `7`. |
| `metodos_pagamento` | array string | Não | Itens `GPO`, `REF` ou `GPO_QR`, sem duplicados; lista vazia desactiva pagamento de propina para a combinação. Se não vazia, exige provedor ativo com credenciais que suporte todos os métodos listados. |
| `modo_vigencia` | string | Sim | `cobrancas_pendentes` reprecifica toda obrigação pendente sem cobrança real, inclusive meses atrasados; `a_partir_da_atualizacao` preserva o comportamento histórico e só vale para cobranças posteriores. |

**Request JSON:**

```json
{
  "codigo_academia": "ACA001",
  "nivel": "medio",
  "ano_academico": "1_ano_medio",
  "curso_id": "550e8400-e29b-41d4-a716-446655440000",
  "valor": 25000.00,
  "mes_fim_cobranca": 7,
  "metodos_pagamento": ["REF", "GPO_QR"],
  "modo_vigencia": "cobrancas_pendentes"
}
```

**Response 201:**

```json
{
  "codigo_academia": "ACA001",
  "nivel": "medio",
  "ano_academico": "1_ano_medio",
  "curso_id": "550e8400-e29b-41d4-a716-446655440000",
  "valor": 25000.00,
  "mes_fim_cobranca": 7,
  "metodos_pagamento": ["REF", "GPO_QR"],
  "vigente_em": "2026-08-08T12:00:00Z",
  "modo_vigencia": "cobrancas_pendentes"
}
```

**Regras de negócio:** `POST` e `PUT` usam o mesmo handler e têm o mesmo efeito: não actualizam uma versão in-place nem recebem `:id`; cada chamada válida cria nova versão com `vigente_em` do servidor. `modo_vigencia` é obrigatório: `cobrancas_pendentes` aplica o novo valor a toda obrigação ainda pendente e sem cobrança real, de qualquer mês; `a_partir_da_atualizacao` mantém a resolução histórica por mês de referência.

**Erros comuns:** `400` payload/regra inválida, `404` academia/curso inexistente, `403` sem permissão.

#### 19.15 GET /financeiro/mensalidades/configuracoes

**Escopo da rota:** lista as configurações de mensalidade actualmente vigentes para uma academia.

**Proteção:** academia dona (código forçado pelo token) ou admin FPP em consulta; para admin, `codigo_academia` é obrigatório.

**Query params:** `codigo_academia` obrigatório para admin; forçado pelo token para academia.

**Response 200:**

```json
{
  "codigo_academia": "ACA001",
  "configuracoes": [
    {
      "codigo_academia": "ACA001",
      "nivel": "medio",
      "ano_academico": "1_ano_medio",
      "curso_id": "550e8400-e29b-41d4-a716-446655440000",
      "valor": 25000.00,
      "mes_fim_cobranca": 7,
      "metodos_pagamento": ["REF", "GPO_QR"],
      "vigente_em": "2026-08-08T12:00:00Z"
    }
  ]
}
```

**Regras de negócio:** devolve apenas a versão mais recente (`vigente_em` mais alto) de cada combinação `(nivel, ano_academico, curso_id)`, não um histórico. Para preço passado, consulte 19.17.

#### 19.16 POST /financeiro/mensalidades/inicio-cobranca

**Escopo da rota:** define uma exceção pontual de início de cobrança para academia privada que entrou no ano letivo fora do mês natural.

**Proteção:** exclusiva da academia dona. Admin FPP recebe `403` para definir início de cobrança de academia.

**Request JSON:**

```json
{ "codigo_academia": "ACA001", "ano_letivo": "2026_2027", "mes_inicio": 1 }
```

**Response 201:** corpo vazio.

**Regras de negócio:** `ano_letivo` segue `YYYY_YYYY` com segundo ano igual ao primeiro + 1; a academia deve ser `private`; `mes_inicio` é validado por posição no ano letivo, isto é, os meses contam desde setembro para fundamental/médio ou outubro para superior, de modo que a posição 1 é o mês inicial e julho do ano seguinte ocupa a última posição natural. Não pode ultrapassar o menor `mes_fim_cobranca` já configurado e vale apenas para o par `(academia, ano_letivo)`.

**Erros comuns:** `400` dados inválidos ou início posterior ao fim configurado, `404` academia inexistente, `403` sem permissão.

#### 19.17 GET /financeiro/mensalidades/estudante/:codigo

**Escopo da rota:** calcula sob consulta todos os meses devidos, pagos ou anulados de um estudante nas academias privadas com vínculo histórico ou actual.

**Proteção:** o próprio estudante, academia com vínculo histórico/actual restrita à própria chave, ou admin FPP.

**Response 200:**

```json
{
  "codigo_estudante": "EST0001",
  "mensalidades": [
    {
      "codigo_estudante": "EST0001",
      "codigo_academia": "ACA001",
      "ano_letivo": "2025_2026",
      "mes": 10,
      "data_referencia": "2025-10-01T00:00:00Z",
      "nivel": "medio",
      "ano_academico": "1_ano_medio",
      "curso_id": "550e8400-e29b-41d4-a716-446655440000",
      "valor": 25000.00,
      "mes_fim_cobranca": 7,
      "estado": "pendente",
      "eventos_auditoria": []
    }
  ],
  "metodos_pagamento_por_academia": {
    "ACA001": ["REF", "GPO_QR"]
  },
  "metodos_pagamento_avisos_por_academia": {}
}
```

`metodos_pagamento_avisos_por_academia` (2.9.0) existe sempre; traz, por academia, um aviso `{ "codigo", "mensagem" }` **somente** quando a lista de métodos dessa academia veio vazia, explicando por quê. Códigos: `PROVEDOR_NAO_CONFIGURADO` (a academia não tem provedor ativo com credenciais), `METODOS_NAO_SUPORTADOS_PELO_PROVEDOR` (há provedor, mas nenhum dos métodos habilitados é suportado por ele) e `NENHUM_METODO_HABILITADO`. Exemplo: `{ "ACA001": { "codigo": "PROVEDOR_NAO_CONFIGURADO", "mensagem": "A instituição ainda não definiu um provedor de pagamento, por isso não é possível pagar online neste momento. Contacte a secretaria da instituição." } }`. Clientes antigos podem ignorar o campo.

**Regras de negócio:** `estado` é `pendente`, `pago` ou `anulado`; pagamento real prevalece sobre anulação, e reativação só muda mês anulado. `eventos_auditoria` lista IDs de eventos aplicados ao mês. `metodos_pagamento_por_academia` reflecte a configuração vigente mais recente **restrita aos métodos que o provedor de pagamento ativo da academia suporta** (sem provedor ativo com credenciais a lista vem vazia: não há como pagar); lista vazia significa propina desactivada para pagamento. Academia vê só a própria academia; estudante e FPP vêem todas.

**Erros comuns:** `404` estudante inexistente, `403` estudante tentando ver outro código, academia sem vínculo ou admin sem `fpp`.

#### 19.18 POST /financeiro/mensalidades/pagamento

> Com `metodo_pagamento` `REF`, `cobranca` traz `valor` e o bloco `referencia` (19.32). O mesmo vale para os pagamentos de serviços extras.

**Escopo da rota:** único caminho pelo qual o estudante paga propina, criando uma cobrança única para os meses escolhidos.

**Proteção:** exclusivo de usuário `estudante`; academia e admin recebem `403`.

**Request JSON:**

```json
{
  "codigo_academia": "ACA001",
  "meses": [
    { "ano_letivo": "2025_2026", "mes": 10 },
    { "ano_letivo": "2025_2026", "mes": 1 }
  ],
  "metodo_pagamento": "REF"
}
```

`telefone` é aceite e obrigatório apenas quando `metodo_pagamento` é `GPO`.

**Response 201:**

```json
{
  "cobranca": {
    "id": "4d2bbf53-c8c0-4c9a-a3f4-5a0f0cf988d1",
    "provider_charge_id": "APPYPAY-987654",
    "merchant_transaction_id": "PROP2608LDA0001",
    "status": "pendente",
    "response": { "status": "Accepted" }
  },
  "meses": [
    { "ano_letivo": "2025_2026", "mes": 10 },
    { "ano_letivo": "2025_2026", "mes": 1 }
  ]
}
```

Quando `metodo_pagamento` é `GPO_QR`, `cobranca` inclui `qrCodeArr` em base64.

**Aviso de referência substituída (5.1.0).** Se a academia trocou de provedor e o mês tinha uma cobrança pendente no provedor anterior, essa cobrança é substituída pela nova (19.31) e a resposta traz, dentro de `cobranca`, os campos abaixo (ausentes quando nada foi substituído). O cliente deve mostrar `aviso_substituicao` de forma destacada junto da referência nova, para o estudante não pagar pela antiga.

```json
"cobrancas_substituidas": [
  { "id": "9b0f…", "provedor": "APPYPAY", "metodo": "REF", "merchant_transaction_id": "PROP2608LDA0000",
    "fechada_no_provedor": false, "referencia_pode_ser_paga": true }
],
"aviso_substituicao": "Esta nova referência substitui a anterior. Não pague pela referência antiga: use apenas a nova. Se já pagou pela antiga, aguarde a confirmação; o pagamento será reconhecido e não precisa pagar de novo."
```

`referencia_pode_ser_paga` é `true` quando o provedor anterior não sabe fechar o pedido (AppyPay): a referência antiga continua válida no banco. É `false` quando foi fechada no provedor (PayPay); nesse caso o aviso diz que a antiga já não pode ser paga. Os mesmos campos aparecem nas respostas de `POST /financeiro/servicos-extras/taxa-inscricao/pagamento` e `POST /financeiro/servicos-extras/obrigacao/pagamento`.

**Erros novos (5.1.0):** `409` com `há um pagamento em andamento para esta dívida; aguarde a confirmação antes de gerar outra referência` quando a cobrança anterior já tem pagamento confirmado no provedor e ainda não aplicado (nada é substituído e a cobrança nova não é criada); `400` com `já possui cobrança em aberto` também para o pedido que perde uma corrida contra outro pedido simultâneo para a mesma dívida.

**Regras de negócio:** método precisa estar habilitado para a academia; todos os meses são validados antes da AppyPay, precisam estar `pendente`, sem duplicados e sem cobrança aberta. A seleção deve incluir o mês pendente mais antigo daquela academia; outros meses pendentes não precisam ser consecutivos. O valor é a soma dos preços históricos, arredondada pela regra financeira única. A confirmação por consulta (19.6) ou webhook (19.10/19.11) grava todos os pagamentos da cobrança numa única transação idempotente.

**Erros comuns:** `400` para violação de regras, inclusive cobrança aberta; `403` para quem não é estudante.

#### 19.19 POST /financeiro/mensalidades/obrigacoes/anular

**Escopo da rota:** a academia isenta um ou mais meses específicos, registando evento imutável por mês.

**Proteção:** exclusiva da academia dona do vínculo; admin FPP recebe `403`.

**Request JSON:**

```json
{
  "codigo_estudante": "EST0001",
  "codigo_academia": "ACA001",
  "ano_letivo": "2026_2027",
  "meses": [1, 2],
  "motivo": "bolsa social"
}
```

**Response 201:** corpo vazio.

**Regras de negócio:** a academia precisa ter vínculo actual ou histórico com o estudante; `meses` deve conter inteiros distintos entre 1 e 12 e corresponder a meses devidos. Mês pago não pode ser anulado. Cada mês gera `ObrigacaoMensalidadeAnulada`. Se um mês estava em cobrança aberta, a cobrança inteira é cancelada localmente, mas os outros meses cobertos não são anulados. Falha best-effort no cancelamento não desfaz a anulação e pode gerar conflito para reconciliação FPP conforme 19.9.

**Erros comuns:** `400` mês pago/fora do período/dados inválidos, `403` academia sem vínculo ou admin FPP.

#### 19.20 POST /financeiro/mensalidades/obrigacoes/reativar

**Escopo da rota:** reverte uma anulação, voltando meses para `pendente`.

**Proteção:** idêntica à 19.19.

**Request JSON:** mesmo formato de 19.19.

**Response 201:** corpo vazio.

**Regras de negócio:** só é possível reativar mês actualmente `anulado`; tentar reativar `pendente` ou `pago` é erro de validação. Cada mês gera `ObrigacaoMensalidadeReativada`; não cria nem cancela cobranças.

**Erros comuns:** `400` mês não anulado, `403` academia sem vínculo ou admin FPP.

#### 19.21 e 19.22 (removidas)

`POST`, `PUT` e `GET /financeiro/matriculas/configuracoes` foram removidas junto com a taxa de matrícula (Plano de Atualizações, Parte 1). As rotas respondem `404`. Não existe mais cobrança de matrícula: o cadastro do estudante é feito pela própria academia (`POST /academia/estudante/register`) e os valores cobrados passam a ser mensalidade, serviço extra ou cobrança avulsa.

#### 19.23 DELETE /financeiro/credenciais

**Escopo da rota:** remove as credenciais vigentes de **um provedor** num contexto (`spuri` ou `academia`), respeitando event sourcing — nenhum evento é apagado do ledger, a remoção é registrada como um novo evento imutável. **Nunca é bloqueada:** havendo cobranças pendentes do provedor no contexto, as credenciais ficam arquivadas (snapshot) para concluí-las.

**Proteção:** academia dona do próprio contexto ou admin FPP exclusivamente para o contexto `spuri`. Admin FPP recebe `403` ao remover credenciais de academia.

**Request JSON:**

```json
{ "contexto_tipo": "academia", "codigo_academia": "LDA20261", "provedor": "APPYPAY" }
```

**Response 200:**

```json
{ "provedor": "APPYPAY", "cobrancas_pendentes": 2, "credenciais_arquivadas": true }
```

| Campo | Descrição |
|---|---|
| `provedor` | Provedor cujas credenciais foram removidas. |
| `cobrancas_pendentes` | Cobranças do provedor ainda em andamento no contexto no momento da remoção. |
| `credenciais_arquivadas` | `true` quando havia pendentes e as credenciais ficaram arquivadas (aviso para o usuário); `false` quando tudo foi apagado. |

**Regras de negócio:** grava `CredenciaisProvedorRemovidas` (com `arquivada`, `cobrancas_pendentes` e a visão mascarada das credenciais); o evento de configuração original permanece no ledger. Configurar novamente (19.1) funciona normalmente a qualquer momento depois.

- **Snapshot (credenciais arquivadas).** Com pendentes, a credencial deixa a tabela ativa e passa a `financeiro_credenciais_arquivadas`; os segredos continuam no cofre, cifrados. O snapshot: (a) **só** serve para cobranças já emitidas — consulta, conferência ao vivo, cancelamento e autenticação dos webhooks do provedor — nunca para cobranças novas, para definir provedor ou aparecer na listagem; (b) é o usado pelas cobranças emitidas com aquela credencial (`credencial_id`) e, para cobranças legadas sem esse vínculo, é o mais recente do contexto + provedor; (c) convive com credenciais novas do mesmo provedor: cobranças novas usam as novas, as antigas continuam com o snapshot (é assim que se troca de conta num provedor sem perder as pendentes: **remover e cadastrar de novo**, em vez de editar a credencial, que substitui os segredos usados pelas cobranças pendentes); (d) é **descartado** — evento `CredenciaisArquivadasPurgadas` no ledger e limpeza do cofre — assim que a última cobrança que dependia dele é resolvida (paga, falhada, expirada, cancelada ou registrada como paga fora). `GET /financeiro/provedor` (19.28) mostra `credenciais_arquivadas` e `cobrancas_pendentes` por provedor.
- Sem pendentes não há snapshot: as credenciais e os segredos são apagados de imediato.
- Se o provedor removido era o ativo, o contexto fica sem provedor ativo e qualquer tentativa de gerar cobrança nova (seções 19.4, 19.5, 19.18, 9.11) volta a ser bloqueada, exatamente como antes de haver provedor. Remover o provedor que **não** é o ativo não altera o ativo.
- Uma cobrança que nunca é resolvida (ex.: referência abandonada que o provedor não expira) mantém o snapshot indefinidamente; a academia pode cancelá-la (19.9) ou registrar o pagamento externo para liberá-lo.

**Erros comuns:** `404` nenhuma credencial ativa do provedor para o contexto no ambiente atual (inclusive ao tentar remover uma segunda vez), `403` sem permissão, `400` provedor desconhecido.

#### 19.24 DELETE /financeiro/mensalidades/configuracoes

**Escopo da rota:** remove a configuração vigente de mensalidade (valor, mês final, métodos de pagamento) de um escopo `(nivel, ano_academico, curso_id)`.

**Proteção:** igual à 19.14.

**Request JSON:**

```json
{
  "codigo_academia": "ACA001",
  "nivel": "medio",
  "ano_academico": "1_ano_medio",
  "curso_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

`curso_id` é opcional e segue as mesmas regras de presença/ausência por nível da 19.14.

**Response 204:** corpo vazio.

**Regras de negócio:** grava `MensalidadeConfiguracaoRemovida`; nunca apaga nem reescreve nenhuma linha de configuração anterior, então o preço de um mês já cobrado antes da remoção continua resolvendo normalmente em 19.17. A partir da remoção, o escopo deixa de aparecer em 19.15 e nenhum método de pagamento fica habilitado para essa combinação (novas tentativas de pagamento falham como se nunca tivesse existido configuração). Configurar novamente (19.14) cria uma nova versão normalmente, sem preencher retroativamente o intervalo em que o escopo ficou sem configuração.

**Erros comuns:** `404` nenhuma configuração ativa para o escopo (inclusive numa segunda remoção), `403` sem permissão.

#### 19.25 DELETE /financeiro/mensalidades/inicio-cobranca

**Escopo da rota:** remove a exceção de mês de início de cobrança de um ano letivo, revertendo ao mês natural (setembro para fundamental/médio, outubro para superior).

**Proteção:** igual à 19.16.

**Request JSON:**

```json
{ "codigo_academia": "ACA001", "ano_letivo": "2026_2027" }
```

**Response 204:** corpo vazio.

**Regras de negócio:** grava `MesInicioCobrancaRemovido`; o evento `MesInicioCobrancaDefinido` original permanece no ledger. A partir da remoção, a listagem de mensalidades do estudante (19.17) volta a considerar o mês natural do ano letivo para esse par `(academia, ano_letivo)`. Redefinir novamente (19.16) funciona normalmente.

**Erros comuns:** `404` nenhuma exceção definida para o ano letivo (inclusive numa segunda remoção), `403` sem permissão.

#### 19.26 (removida)

`DELETE /financeiro/matriculas/configuracoes` foi removida junto com a taxa de matrícula (Plano de Atualizações, Parte 1). A rota responde `404`.

---

#### 19.27 GET /financeiro/provedores

**Escopo da rota:** catálogo público (sem segredos) dos provedores de pagamento implementados no backend. É a fonte para o frontend montar o formulário de credenciais e saber os métodos suportados — o frontend não conhece os campos de nenhum provedor.

**Proteção:** autenticado + academia ou admin FPP.

**Response 200:**

```json
[
  {
    "id": "APPYPAY",
    "nome": "AppyPay",
    "slug": "appypay",
    "metodos": ["REF", "GPO", "GPO_QR"],
    "campos_credenciais": [
      { "chave": "client_id", "rotulo": "Client ID", "obrigatorio": true, "secreto": false },
      { "chave": "client_secret", "rotulo": "Client Secret", "obrigatorio": true, "secreto": true },
      { "chave": "gpo_method", "rotulo": "Método de pagamento GPO", "obrigatorio": true, "secreto": false, "ajuda": "Começa por GPO_ (ex.: GPO_xxxxxxxx-xxxx)", "prefixo": "GPO_" },
      { "chave": "ref_method", "rotulo": "Método de pagamento REF", "obrigatorio": true, "secreto": false, "ajuda": "Começa por REF_ (ex.: REF_xxxx)", "prefixo": "REF_" }
    ],
    "usa_segredo_webhook": true,
    "cabecalho_webhook": "X-Spuri-Webhook-Secret",
    "webhooks": ["/webhooks/appypay/gpo", "/webhooks/appypay/ref"]
  },
  {
    "id": "PAYPAY",
    "nome": "PayPay",
    "slug": "paypay",
    "metodos": ["REF", "GPO"],
    "campos_credenciais": [
      { "chave": "partner_id", "rotulo": "Partner ID", "obrigatorio": true, "secreto": false, "ajuda": "Entregue pela equipa comercial do PayPay (só dígitos)" },
      { "chave": "sale_product_code", "rotulo": "Sale Product Code", "obrigatorio": true, "secreto": false, "ajuda": "Entregue pela equipa comercial do PayPay (9 caracteres)" },
      { "chave": "chave_privada", "rotulo": "Chave privada RSA (1024 bits)", "obrigatorio": true, "secreto": true, "multilinha": true, "ajuda": "A que você gerou (formato PKCS#8, em base64 ou PEM). Nunca é mostrada de novo" },
      { "chave": "chave_publica_paypay", "rotulo": "Chave pública do PayPay", "obrigatorio": true, "secreto": false, "multilinha": true, "ajuda": "A chave pública oficial do PayPay, descarregada em API Setting do portal (base64 ou PEM). Não confunda com a sua" }
    ],
    "usa_segredo_webhook": false,
    "webhooks": ["/webhooks/paypay/notificacoes"]
  }
]
```

**Regras de negócio:** `metodos` usa os métodos canônicos da plataforma (`REF`, `GPO`, `GPO_QR`); cada provedor traduz para os códigos próprios dele. Campos com `secreto=true` nunca são devolvidos pela API, nem mascarados. `multilinha` (opcional) é só uma dica de apresentação (campo de texto grande, para chaves). Provedores previstos (Intelize) entram aqui quando forem implementados.

#### 19.28 GET e PUT /financeiro/provedor

**Escopo da rota:** consulta e definição do provedor de pagamento **único** de um contexto. Não existe provedor padrão nem secundário: só o provedor definido gera cobranças novas.

**Proteção:** autenticado + academia dona do próprio contexto ou admin FPP. `GET`: admin FPP consulta qualquer contexto. `PUT`: academia no próprio contexto; admin FPP exclusivamente no contexto `spuri` (`403` para academia).

**GET — query params:** `contexto_tipo` e `codigo_academia` (forçados pelo token para academia).

**GET — Response 200:**

```json
{
  "contexto_tipo": "academia",
  "codigo_academia": "LDA20261",
  "provedor_ativo": "APPYPAY",
  "definido_em": "2026-10-11T09:00:00Z",
  "provedores": [
    {
      "id": "APPYPAY", "nome": "AppyPay", "slug": "appypay", "metodos": ["REF", "GPO", "GPO_QR"],
      "campos_credenciais": [], "usa_segredo_webhook": true,
      "ativo": true, "credenciais_configuradas": true,
      "credencial_id": "2f0f8d8f-27a1-4b2d-9a70-8e26d208f7e4", "cobrancas_pendentes": 0,
      "credenciais_arquivadas": false
    }
  ]
}
```

`provedor_ativo` é `null` quando o contexto não definiu provedor. `cobrancas_pendentes` conta as cobranças ainda não terminais do provedor no contexto (mecanismo retroativo). `credenciais_arquivadas` é `true` quando as credenciais do provedor foram removidas com cobranças pendentes e continuam arquivadas (snapshot, 19.23) só para concluí-las; nesse caso `credenciais_configuradas` é `false`.

**PUT — Request JSON:**

```json
{ "contexto_tipo": "academia", "codigo_academia": "LDA20261", "provedor": "APPYPAY" }
```

**PUT — Response 200:** o mesmo corpo do `GET` mais `provedor_anterior` e `cobrancas_pendentes_no_anterior`.

**Regras de negócio:**

- As credenciais do provedor escolhido têm de já estar configuradas no ambiente atual (19.1); caso contrário `400` ("configure as credenciais … antes de o definir como provedor"). Provedor desconhecido: `400`.
- Definir o provedor que já é o ativo é idempotente (não grava novo evento). A troca grava `ProvedorPagamentoDefinido` no ledger.
- **Retroativo:** trocar de provedor nunca toca nas cobranças existentes nem nas credenciais do provedor anterior. As cobranças pendentes continuam sendo consultadas, confirmadas por webhook e canceladas junto ao provedor que as emitiu; `cobrancas_pendentes_no_anterior` diz quantas são.
- Os métodos habilitados na configuração de propina (19.14) são validados contra o provedor ativo no momento de salvar; um método que o provedor ativo não suporta é recusado (`400`). Se o provedor mudar depois para um que não suporta um método já habilitado, a geração de cobrança por esse método falha com `400` até a configuração ser ajustada.
- As primeiras credenciais configuradas num contexto sem provedor tornam esse provedor o ativo automaticamente. Contextos que já tinham credenciais AppyPay antes da Tarefa 119 passaram a ter `APPYPAY` como provedor ativo (migration 131).

#### 19.29 Reconciliação automática de cobranças pendentes (2.9.0)

Não é um endpoint: é um job em segundo plano do servidor, a rede de segurança dos webhooks. Para cada cobrança pendente de um provedor real, consulta o provedor ("como está esta cobrança agora?") e, se o estado mudou (paga, falhada, cancelada, expirada), aplica a resposta pelo **mesmo caminho** da consulta manual (`GET /financeiro/cobrancas/:id`) e dispara os **mesmos efeitos** do webhook: propina paga, vínculo/lançamento de serviço extra e liberação de snapshots de credenciais. Cobertura: webhook perdido ou atrasado, servidor fora do ar e provedores sem webhook.

**Funcionamento (pensado para banco cobrado por tempo de computação, como o NeonDB):**

- As pendentes ficam num registro em memória, carregado com **uma** consulta no arranque, recarregado **uma vez por dia** como rede de segurança e mantido pelos eventos já gravados (criação e resolução de cobranças). Não há polling de tabela.
- O laço dorme sem temporizador enquanto não há pendentes e, havendo, até a próxima data de verificação.
- Uma verificação cujo resultado é "continua pendente" **não lê nem grava no banco**: usa dados do registro e as credenciais decifradas em cache (TTL padrão de 6 h; invalidado ao editar/remover credenciais e a cada erro do provedor). Só uma mudança de estado toca o banco.
- Um erro do provedor **nunca** altera a cobrança: há recuo exponencial por cobrança (1 min até 1 h) e, após 5 erros seguidos de um provedor, um disjuntor pausa as consultas a ele (1 a 15 min). Há limite de taxa e de concorrência por provedor.
- Cobranças já pagas cujos efeitos de negócio falham são repetidas (os efeitos são idempotentes) sem reconsultar o provedor.
- Sem trava no banco: a aplicação é idempotente, então duas instâncias só duplicam consultas ao provedor. Em implantações com várias instâncias, desligue o job nas demais (`RECONCILIACAO_ATIVA=false`).
- Cobranças com pagamento externo registado e a credencial emitente de cada cobrança (ativa ou snapshot) são respeitadas.

**Política de reverificação por método** (padrão; um provedor pode declarar a sua, e cada cobrança usa o intervalo da faixa da sua idade; a última consulta acontece exatamente na idade máxima, depois a cobrança sai da reconciliação sem mudar de estado e continua consultável manualmente):

| Método | Intervalos por idade da cobrança | Idade máxima |
|---|---|---|
| `GPO` | 2 min até 15 min · 10 min até 2 h · 1 h até 24 h | 24 h |
| `GPO_QR` | 5 min até 1 h · 30 min até 12 h · 2 h até 3 dias · 12 h até 30 dias | 30 dias |
| `REF` e outros | 10 min até 1 h · 30 min até 6 h · 2 h até 2 dias · 6 h até 7 dias · 24 h até 30 dias | 30 dias |

**PayPay** (política própria, porque o webhook é o caminho principal e a reconciliação é só a rede de segurança): `GPO` — 3 min até 15 min · 15 min até 2 h · 1 h até 24 h (idade máxima 24 h); `REF` — 15 min até 1 h · 1 h até 24 h · 6 h até 7 dias · 24 h até 30 dias (idade máxima 30 dias); `GPO_QR` não existe no PayPay.

A idade vem de `financeiro_cobrancas.emitida_em` (migration 133), o momento do primeiro evento da cobrança. Depois de um arranque, a primeira verificação das pendentes acontece em até ~1 minuto, espalhada.

**Variáveis de ambiente (todas opcionais):**

| Variável | Padrão | Efeito |
|---|---|---|
| `RECONCILIACAO_ATIVA` | `true` | `false` ou `0` desliga o job. As cinco `RECONCILIACAO_*` podem ser gravadas no banco (seção 16.7) e valem no próximo reinício |
| `RECONCILIACAO_CONCORRENCIA` | `3` | consultas simultâneas por provedor |
| `RECONCILIACAO_CHAMADAS_POR_SEGUNDO` | `2` | taxa máxima por provedor |
| `RECONCILIACAO_CACHE_CREDENCIAIS_SEG` | `21600` | TTL do cache de credenciais |
| `RECONCILIACAO_RESYNC_MIN` | `1440` | recarrega as pendentes do banco a cada N min (padrão: diário); `0` = só no arranque |

Os eventos de ledger gravados pelo job usam o ator `sistema:reconciliacao` (tipo `sistema`). O token de acesso do provedor passa a ser guardado em cache por credencial **e** valores (`client_id`/`client_secret`), de modo que editar uma credencial deixa de reaproveitar o token do cliente anterior.

#### 19.30 POST /webhooks/paypay/notificacoes

**Escopo da rota:** entrada pública das notificações assíncronas do PayPay (`trade_status_sync`) para **todos** os métodos: o portal do PayPay aceita um único endereço de notificação por conta. O endereço a configurar no portal (API Setting) é o do servidor mais este caminho; o frontend mostra-o na subtela do PayPay.

**Proteção:** pública no roteamento, autenticada pela **assinatura RSA** (SHA1withRSA) que o PayPay põe em `sign`: o backend lê o corpo, monta o texto ordenado dos campos (sem `sign`, `sign_type` e valores vazios) e confere-o com a `chave_publica_paypay` da credencial. Como essa chave pode ser a mesma em várias contas, o backend primeiro localiza a cobrança por `out_trade_no` e só considera a credencial que **emitiu** essa cobrança (ativa ou arquivada), de modo que a notificação de uma academia nunca é atribuída a outra. Assinatura inválida, ausente ou corpo adulterado: `401`, sem efeito.

**Request:** `application/x-www-form-urlencoded`, com os campos do PayPay (`notify_id`, `notify_type`, `out_trade_no`, `inner_trade_no`, `status`, `amount`, `sign`, `sign_type`...).

**Response 200:** texto `success`, exatamente, sem espaços nem HTML (sem essa resposta o PayPay repete a notificação 7 vezes).

**Regras de negócio:**

- Só `status=TRADE_FINISHED` (pagamento liquidado) confirma o pagamento. `TRADE_SUCCESS` é registado e não altera a cobrança (o PayPay recomenda tratá-lo como aviso). `TRADE_CLOSED` leva a cobrança a `Expired` (ou `Failed`, se vier `failCode`/`failReason`). Notificações de reembolso (`orig_out_trade_no`) e de outros tipos são registadas sem efeito.
- Um sucesso só é definitivo depois de uma **consulta ao vivo** (`trade_query`) concordar; se a consulta discordar, a cobrança fica como estava.
- Idempotência por `notify_id` (por notificação, não por cobrança): o PayPay envia várias notificações por pedido e repete cada uma; repetições respondem `success` e não têm efeito.
- Pagamento com valor diferente do cobrado: ver 19.31.

#### 19.31 Troca de provedor, pagamento em duplicidade e pagamento divergente

Regras do módulo financeiro, sem rota própria.

- **Troca de provedor:** só o provedor ativo gera cobranças novas e o pagador só vê os métodos que a academia habilitou **e** que o provedor ativo suporta (por exemplo, `GPO_QR` desaparece com o PayPay ativo). As cobranças já emitidas continuam a ser acompanhadas no provedor que as emitiu.
- **Vocabulário.** *Cobrança pendente* é a dívida ainda **sem pagamento**: nada a proteger, pode ser substituída ou cancelada. *Pagamento em andamento* é o pagador já ter pago (ou o provedor já ter confirmado) com a confirmação ainda **não aplicada** à dívida: isto é protegido. Uma única regra decide o segundo caso (`pagamentoEmAndamento`) e é a mesma em cancelar, anular, reativar, remover meses de serviço e trocar de provedor: sinal local de pagamento (pago, pago fora da plataforma, sucesso observado depois de cancelar) ou sucesso ao vivo no provedor que emitiu a cobrança; falha de comunicação com o provedor bloqueia, porque sem consulta não se sabe se o pagador já pagou.
- **Cobrança nova para uma dívida que tem cobrança pendente noutro provedor (5.1.0):** a antiga é **substituída**, qualquer que seja o provedor: fechada no provedor quando ele sabe fechar (PayPay; se o fecho for recusado a nova **não** é criada e a antiga continua aberta) e **sempre cancelada no Spuri** (motivo `substituída por nova cobrança após a troca de provedor`, marcas `substituida=true` e `referencia_pode_ser_paga`). Quando o provedor não sabe fechar (AppyPay) a referência antiga continua válida no banco: por isso o estudante é avisado na resposta da geração (`aviso_substituicao`, 19.18) e a cobrança substituída continua a ser acompanhada pela reconciliação. Se a cobrança antiga tem **pagamento em andamento**, nada é substituído e a nova é recusada com `409`. Uma cobrança do **provedor ativo** continua a bloquear a nova (`já possui cobrança em aberto`). Vale para mensalidades e para os serviços extra (taxa de inscrição e obrigações).
- **Pagamento tardio de uma cobrança substituída (5.1.0):** se a referência antiga (AppyPay) for paga depois de substituída, o pagamento é da **mesma dívida** e é aplicado a ela: a cobrança substituída passa a `Success` (`pago_apos_substituicao=true`), os efeitos de sempre correm (propina paga, serviço extra pago) e a cobrança nova, se ainda aberta, é **cancelada** (e fechada no provedor quando ele sabe fechar). Se a nova já tinha sido paga, a deteção de duplicidade (abaixo) marca a segunda como `pago_em_duplicidade`. Continuam a gerar `CobrancaConflitoPosCancelamento` (análise manual) o pagamento de **valor diferente** do cobrado, o de uma dívida **anulada** pela academia e o de cobranças canceladas por **outro motivo** que não a substituição.
- **Uma dívida, uma cobrança aberta (5.1.0):** mensalidade (academia, estudante, ano letivo, mês) e serviço extra (inscrição, tipo, ano, mês) nunca têm duas cobranças abertas, mesmo com pedidos simultâneos. A restrição vive no banco (`financeiro_dividas_reservas`, chave primária = a dívida, migration 149) e é tomada antes de a cobrança ser gravada; refaz-se sozinha quando a cobrança que a segurava foi cancelada, falhou ou expirou (ou nunca chegou a existir). Cobranças pagas mantêm a reserva.
- **Pago é definitivo (5.1.0):** depois de `Success`, nenhuma consulta nem webhook posterior em que o provedor não diga sucesso altera a cobrança nem a mensalidade; a cobrança paga continua `Success` para a academia, para o estudante e para o encarregado.
- **Pagamento em duplicidade:** se duas cobranças confirmadas quitam a mesma dívida, a primeira quita e a segunda fica `pago_em_duplicidade=true` (com `duplicidade_com`), continua `Success` (o dinheiro entrou) mas **não é aplicada a nenhuma dívida**; a academia vê a marca na listagem (19.7) e no detalhe (19.6) para devolver o valor ao pagador.
- **Pagamento divergente:** se o provedor confirma o pagamento de um pedido cujo valor **não** é o cobrado (tolerância de meio cêntimo), a cobrança **não quita**: fica no estado em que estava, com `pagamento_divergente=true` e `valor_pago_provedor`. Se o provedor corrigir o valor, a cobrança passa a quitar e a marca desaparece. Só vale para provedores que informam o valor do pedido (PayPay: campo `amount`); a AppyPay não é verificada.

#### 19.32 Pagamento por referência (8.3.0)

Toda cobrança `REF` tem o **mesmo bloco**, seja qual for o provedor:

```json
"valor": 12500,
"referencia": {
  "entidade": "00348",
  "numero": "123456789",
  "valido_ate": "2027-01-01T15:00:00"
}
```

| Campo | Regra |
|---|---|
| `referencia.entidade`, `referencia.numero` | Sempre juntos. Sem os dois, o bloco não existe. |
| `referencia.valido_ate` | Só quando o provedor o dá, no formato em que ele o envia (sem fuso: hora de Angola). O PayPay não o devolve. |
| `referencia_situacao` | Só em cobrança `REF` pendente sem o bloco: `a_gerar` (envio assíncrono, chega por webhook ou consulta) ou `indisponivel` (o provedor respondeu sem os dados). |

| Provedor | De onde vem o bloco |
|---|---|
| PayPay | `entity_id` e `reference_id` da criação. A consulta (`trade_query`) não os devolve. |
| AppyPay | `reference` dentro de `responseStatus` (criação), na raiz (webhook) ou dentro de `payment` (consulta). |
| Intelize (prevista) | Cumprirá o mesmo bloco (Parte 37). |

**Regras de negócio:**

- O bloco é campo próprio da cobrança. Consulta, webhook, reconciliação e cancelamento substituem `response`, **nunca** `referencia`.
- Só o vê quem já pode ver a cobrança. Em pedidos de módulos vem em `data.pagamento.referencia` (29.10).
- A tela do pagador usa este bloco, nunca o `response` bruto. Sem o bloco, a cobrança não se apresenta como pronta.
- Cobranças criadas antes da 8.3.0 são recuperadas do ledger pela migration `162` (e por um rebuild da projeção).

### Pagamento fora da plataforma (Parte 11)

Qualquer cobrança de estudante (mensalidade ou serviço extra) pode ser marcada como **paga fora da plataforma** (numerário, depósito, transferência). Quem marca: a **academia** e o **secretário** (que age como a academia), só na própria academia, no recurso do módulo Finanças. O pagamento segue o **mesmo gancho** de um pagamento confirmado pelo provedor (mensalidade paga, vínculo do serviço efetivado), exatamente uma vez. A marcação é **definitiva**: não se cancela, anula nem reativa depois.

| Rota | O que faz |
| --- | --- |
| `POST /financeiro/cobrancas/:id/pago-externamente` | Marca uma cobrança real aguardando pagamento (mensalidade, taxa ou serviço) |
| `POST /financeiro/mensalidades/obrigacoes/pago-externamente` | `{ "codigo_estudante", "meses": [{ "ano_letivo", "mes" }] }` + os dados abaixo: marca pendências de mensalidade que ainda não têm cobrança (cria a cobrança já paga) |
| `POST /financeiro/servicos-extras/obrigacao/pago-externamente` | `{ "solicitacao_id", "tipo_lancamento": "mensalidade", "ano", "mes" }` + os dados abaixo: marca o lançamento de um serviço extra sem cobrança em aberto. O preço vem do serviço, nunca do pedido |

**Dados da marcação** (corpo, nas três rotas): `motivo` (**obrigatório**, até 300 caracteres), `forma_pagamento` (`dinheiro`, `deposito`, `transferencia` ou `outro`; opcional), `referencia_externa` (comprovativo, até 100 caracteres; opcional), `data_pagamento` (`AAAA-MM-DD`, fuso de Luanda, **não futura** e até 366 dias atrás; vazio = hoje) e `valor` (opcional, **só conferência**: tem de ser igual ao cobrado; só se aceita o pagamento total).

**Resposta:** `id`, `status` (`Success`), `valor` e `ja_registrado` (`true` quando a mesma cobrança já tinha sido marcada: a operação é idempotente e não grava outro evento).

**Auditoria:** a cobrança guarda `pagamento_externo_por` (quem marcou), `pagamento_manual_motivo`, `pagamento_manual_forma`, `pagamento_manual_data`, `pagamento_externo_referencia`, `origem_pagamento: "manual"` e, quando o ator real é um secretário, `pagamento_manual_ator_id` e `pagamento_manual_ator_tipo`.

**Regras:**

- Antes de marcar, o servidor pergunta ao provedor: se ele já confirma o pagamento, a cobrança é reconciliada pelo caminho normal e a resposta é `409` (`pagamento_existente`); nada é marcado à mão.
- Se a cobrança ainda está aberta no provedor e ele sabe fechá-la (PayPay), ela é **fechada** antes de marcar; se o fecho falhar, `503` e nada é marcado. Se o provedor não sabe fechar (AppyPay), a cobrança fica com `referencia_pode_ser_paga: true`.
- Se o provedor confirmar **depois** (webhook ou consulta), a cobrança continua paga uma só vez e fica com `pago_em_duplicidade: true` e `duplicidade_motivo: "pago_fora_e_no_provedor"`: o dinheiro entrou duas vezes e a devolução é tratada à parte. Nenhuma outra dívida é abatida.
- Erros: `400` (sem `motivo`, `forma_pagamento` inválida, `data_pagamento` inválida ou futura, `valor` diferente do cobrado); `403` fora da academia dona; `404` cobrança, inscrição ou serviço desconhecidos; `409` já paga, anulada ou com cobrança em aberto (marque essa cobrança); `503` provedor indisponível.

## 20. Armazenamento

### Processos e Regras de Negócio — Armazenamento de Arquivos

### Armazenamento de arquivos (Mega)

O backend usa a interface `storage.StorageProvider` para isolar handlers, domínio, projeções e contratos públicos dos detalhes do provedor externo. O provedor principal configurável é o Mega (`STORAGE_PROVIDER=mega`), implementado por `internal/storage` via MEGAcmd (`mega-login`, `mega-mkdir`, `mega-put`, `mega-ls`, `mega-get`, `mega-rm`, `mega-mv`). Essa escolha permite autenticação por e-mail e senha, criação/listagem de pastas, upload, leitura/download, deleção, movimentação e renomeação sem expor tipos ou IDs internos do Mega nas APIs.

Configuração de produção:

- `STORAGE_PROVIDER=mega`: seleciona o adapter Mega; quando a variável não é definida, o padrão também é `mega`.
- `MEGA_EMAIL`: e-mail da conta Mega, fornecido por segredo/variável de ambiente ou gravado (como segredo, mascarado) pela seção 16.7; vale no próximo reinício.
- `MEGA_PASSWORD`: senha da conta Mega, fornecida por segredo/variável de ambiente e sanitizada em erros.
- `MEGA_ROOT_FOLDER`: pasta raiz lógica no Mega usada pelo Spuri (ex.: `spuri`).

Configuração local/teste:

- `STORAGE_PROVIDER=local`: seleciona o provider local compatível com a mesma interface, sem conexão externa.
- `MEGA_LOCAL_ROOT`: diretório local usado pelo provider local (padrão `data/mega_storage`).
- `ENV`: **não tem nenhum efeito** sobre qual storage é usado (mesmo `ENV=test`, usado para o sandbox da AppyPay). O único jeito de ativar o storage local é `STORAGE_PROVIDER=local`, explícito — sem ele, um deploy sem `MEGA_EMAIL`/`MEGA_PASSWORD` válidos falha alto na inicialização em vez de cair, em silêncio, para o storage local. Ver `docs/Debbugs/Depurar arquivos de alvara nao chegando ao Mega real.md` para o incidente que motivou essa regra.

A cada inicialização, o backend registra em log qual backend está de fato ativo (`[INFO] armazenamento de arquivos: Mega remoto ativo ...` ou, em modo local, `[INFO]`/`[ALERTA] armazenamento de arquivos: modo local ...`) — não há mais inicialização silenciosa em nenhum dos dois modos.

Caso arquivos tenham ficado gravados apenas no fallback local por engano (`STORAGE_PROVIDER` mal configurado em algum deploy anterior), `POST /dominis/storage/migrar-local-para-mega` (role `fpp`, ver seção 16) reenvia para o Mega real tudo que ainda estiver em `MEGA_LOCAL_ROOT`, sem apagar nem sobrescrever nada.

Documentos de estudantes seguem `{codigo_academia}/Estudantes/{codigo_estudante}/`. `EnsureDir` cria a hierarquia de pastas de forma idempotente, `Upload` envia o conteúdo para o caminho lógico solicitado e retorna metadados internos do projeto (`path`, `file_url`, `download_url`). Nas respostas de consulta, o backend normaliza `download_url` para uma rota autenticada própria do escopo consultado, mesmo quando o metadado persistido contém link legado do storage. O front end deve baixar documentos pelas rotas autenticadas de download do backend (`/documentos/estudantes/{codigo_estudante}/{campo}/download`, `/estudante/solicitacoes-edicao/{codigo_solicitacao}/documento/download`, `/academia/documentos/solicitacoes-edicao-estudante/{codigo_solicitacao}/documento/download`, `/estudante/documentos/{campo}/download` ou `/academia/documentos/...`), e não por credenciais, links privados ou IDs internos do Mega. `Read` faz o download para arquivo temporário e entrega um stream fechado pelo handler; `Delete`, `Move` e `Rename` normalizam paths e erros externos. `GetQuota` é suportado no provider local; no Mega real, limitações do MEGAcmd para quota detalhada por diretório são expostas como operação não suportada em vez de simular sucesso.

Não há migração automática de arquivos do Google Drive para o Mega porque não existem arquivos remotos atuais a copiar. Referências antigas, se encontradas, devem ser tratadas como metadados legados; novos uploads, leituras/downloads, deleções, movimentações e renomeações usam Mega ou o fake local em testes.

Falhas de configuração retornam mensagens operacionais explícitas, sem vazar senha/token: credenciais Mega ausentes, MEGAcmd indisponível, caminho remoto inválido, arquivo/pasta inexistente, quota excedida, permissão/autenticação negada, timeout/rede e operação não suportada são convertidos para erros normalizados do pacote de storage.
### Permissões — Solicitação e Armazenamento

### Permissões

|Ação|Quem pode|
|---|---|
|Criar solicitação|Público|
|Listar/consultar solicitações da academia|Academia dona|
|Aprovar/reprovar|Academia dona|
|Listar todas|Admin|
|Configurar documentos obrigatórios|Academia dona|
|Consultar quota de storage|Admin|


### GET /documentos/estudantes/{codigo_estudante}/{campo}/download

Faz stream inline de um documento persistido no mapa `documentos` da projeção do estudante. Para documentos acadêmicos normalizados, o backend procura primeiro pela chave exata `nivel.ano_academico.tipo` e também aceita localizar por `campo`/`tipo` quando os query params `nivel` e `ano_academico` forem enviados. Exemplos de chaves atuais: `bi_estudante`, `bi_encarregado`, `cedula_estudante`, `medio.3_ano_medio.declaracao_3_ano_medio`, `fundamental.9_ano_fundamental.certificado_9_ano_fundamental` ou `medio.3_ano_medio.certificado_ensino_medio`.

**Escopo da rota**: global autenticado (`protected`), fora dos prefixos de perfil, para que a mesma URL salva em `download_url` funcione para admin, academia autorizada e estudante dono.

**Proteção**: autenticado. Permitido para admin, para o próprio estudante e para a academia dona do estudante. Outros perfis/escopos recebem `403 Forbidden`.

**Parâmetros de path:**

|Campo|Tipo|Obrigatório|Descrição|
|---|---|---|---|
|`codigo_estudante`|string|Sim|Código público do estudante.|
|`campo`|string|Sim|Chave exata do documento dentro do mapa `documentos` do estudante ou tipo do documento quando combinado com `nivel` e `ano_academico`.|

**Query params opcionais para documentos acadêmicos:**

|Campo|Tipo|Obrigatório|Descrição|
|---|---|---|---|
|`nivel`|string|Não|Escopo acadêmico do documento (`fundamental`, `medio`, `superior` ou `escopo_desconhecido`).|
|`ano_academico`|string|Não|Ano acadêmico esperado, por exemplo `3_ano_medio`. Quando informado, evita que uma rota com `campo=declaracao` baixe a declaração de outro ano.|

**Response 200:** `application/pdf`, com `Content-Disposition: inline; filename="{campo}.pdf"`.

**Erros:**

|Status|Quando ocorre|
|---|---|
|`401`|Token ausente ou inválido.|
|`403`|Usuário autenticado não tem permissão para o estudante informado.|
|`404`|Estudante, campo de documento ou arquivo remoto não encontrado.|
|`503`|Storage indisponível ou falha de leitura no provider configurado.|

### GET /estudante/solicitacoes-edicao/{codigo_solicitacao}/documento/download

Faz stream inline do PDF comprovativo anexado a uma solicitação de edição de dados sensíveis do estudante autenticado. Esse endpoint é o valor de `documento.download_url` retornado por `GET /estudante/solicitacoes-edicao`.

**Proteção**: autenticado + estudante. O estudante só pode baixar documentos de solicitações associadas ao seu próprio `codigo_estudante`.

**Parâmetros de path:**

|Campo|Tipo|Obrigatório|Descrição|
|---|---|---|---|
|`codigo_solicitacao`|string|Sim|Código público da solicitação de edição.|

**Response 200:** `application/pdf`, com `Content-Disposition: inline; filename="documento_{campo}.pdf"`.

**Erros:**

|Status|Quando ocorre|
|---|---|
|`401`|Token ausente ou inválido.|
|`403`|Usuário autenticado não é o estudante dono da solicitação.|
|`404`|Solicitação, metadado de documento ou arquivo remoto não encontrado.|
|`503`|Storage indisponível ou falha de leitura no provider configurado.|

### GET /academia/documentos/solicitacoes-edicao-estudante/{codigo_solicitacao}/documento/download

Faz stream inline do PDF comprovativo anexado a uma solicitação de edição de dados sensíveis em escopo de academia. Esse endpoint é o valor de `documento.download_url` retornado por `GET /academia/solicitacoes-edicao-estudante`.

**Proteção**: academia ativa ou admin. Academias só podem baixar documentos de solicitações vinculadas ao próprio `codigo_academia`; admins podem baixar qualquer solicitação.

**Parâmetros de path:**

|Campo|Tipo|Obrigatório|Descrição|
|---|---|---|---|
|`codigo_solicitacao`|string|Sim|Código público da solicitação de edição.|

**Response 200:** `application/pdf`, com `Content-Disposition: inline; filename="documento_{campo}.pdf"`.

**Erros:**

|Status|Quando ocorre|
|---|---|
|`401`|Token ausente ou inválido.|
|`403`|Academia autenticada não é dona da solicitação informada.|
|`404`|Solicitação, metadado de documento ou arquivo remoto não encontrado.|
|`503`|Storage indisponível ou falha de leitura no provider configurado.|

### GET /dominis/storage/quota

Retorna a distribuição conhecida dos arquivos gerenciados pelo provider ativo. Com `STORAGE_PROVIDER=local`, o backend contabiliza os arquivos dentro de `MEGA_LOCAL_ROOT` (padrão `data/mega_storage`) usando a mesma regra dos caminhos lógicos de academia. Com `STORAGE_PROVIDER=mega`, a implementação não simula quota detalhada quando o MEGAcmd não oferece dados suficientes por diretório; nesse caso, a operação retorna erro normalizado de operação não suportada/indisponível em vez de informar números incorretos.

Quando a configuração do Mega ou da quota estiver incompleta ou inválida, a rota retorna `503 Service Unavailable` com mensagem sanitizada. Exemplos de mensagens:

- `configuração de storage inválida: MEGA_EMAIL e MEGA_PASSWORD são obrigatórios quando STORAGE_PROVIDER=mega`
- `configuração de storage inválida: MEGAcmd não encontrado no PATH`
- `operação de storage não suportada`

**Proteção**: autenticado + admin


**Request:** sem payload
**Response 200:**

`provider` identifica o backend efetivamente ativo nesta instância: `"mega"` quando é de fato o Mega remoto real, ou `"mega-local"` quando a instância está rodando em modo de fallback local (ver `STORAGE_PROVIDER` e `ENV` logo acima) — nunca `"mega"` nesse segundo caso, para não mascarar o modo ativo.

```json
{
  "provider": "mega",
  "total_bytes": 108003328,
  "used_bytes": 108003328,
  "available_bytes": 0,
  "managed_bytes": 104857600,
  "outside_academias_bytes": 3145728,
  "unmanaged_bytes": 0,
  "total_human": "103.00 MB",
  "used_human": "103.00 MB",
  "available_human": "0 B",
  "managed_human": "100.00 MB",
  "outside_academias_human": "3.00 MB",
  "unmanaged_human": "0 B",
  "academias": [
    {
      "codigo_academia": "ACA001",
      "used_bytes": 104857600,
      "used_human": "100.00 MB"
    }
  ],
  "account_files": [
    {
      "path": "ACA001/matriculas/matricula_2026_0001/documento.pdf",
      "name": "documento.pdf",
      "size_bytes": 1048576,
      "size_human": "1.00 MB",
      "managed": true
    }
  ]
}
```

**Response 503:**

```json
{
  "error": "SERVICE_UNAVAILABLE",
  "message": "operação de storage não suportada",
  "request_id": "8c7e6a5d-9b9f-4fd2-a2d0-3a989a8c2d8b"
}
```


---

## 21. Integrações Externas / Ziett (Teste)

> **Desativada desde a 16.0.0:** a rota responde `503` com `code: "ziett_sem_saldo"` enquanto a Ziett não tiver consulta de saldo. O contrato abaixo fica para quando for reativada.

Esta seção documenta a rota isolada para validar conectividade com a API externa da Ziett por envio de SMS. A rota não grava eventos, não alimenta projeções, não usa `spuri_ledger` e não participa de fluxos de matrícula, estudante, academia ou financeiro.

### 21.1 `POST /integracoes/ziett/mensagens/teste`

Envia uma mensagem de teste através do endpoint `POST /messages` da Ziett, com `channel_type` sempre fixo em `SMS` no backend. Dependendo da API Key configurada, o disparo pode ser simulado (`zk_test_`) ou real e com custo (`zk_live_`).

**Proteção**: `Authorization: Bearer <token>` de admin FPP. Requisições sem token retornam `401`; tokens autenticados sem nível FPP retornam `403`.

**Configuração obrigatória**: `ZIETT_API_KEY` (gravada no banco como segredo pela seção 16.7 ou lida do ambiente). Se ausente ou vazia, a API retorna `503 Service Unavailable` sem contactar a Ziett.

**Request JSON:**

```json
{
  "remitter_id": "550e8400-e29b-41d4-a716-446655440000",
  "target_e164": "923456789",
  "content": "Mensagem de teste Spuri via Ziett"
}
```

| Campo | Tipo | Obrigatório | Validação |
| --- | --- | --- | --- |
| `remitter_id` | string | Sim | UUID válido do Sender ID cadastrado na Ziett. |
| `target_e164` | string | Sim | Número móvel angolano nacional com 9 dígitos, iniciado por `9`, sem `0` inicial e sem `+244`. O backend aceita defensivamente `0`, `244` ou `+244` recebidos por engano e envia à Ziett no formato `+244XXXXXXXXX`. |
| `content` | string | Sim | Não vazio; máximo de 1600 caracteres. |

> `channel_type` não é aceito no payload de entrada. O backend sempre envia `SMS` para a Ziett.

**Response 202:**

```json
{
  "message": "mensagem de teste enviada à Ziett com sucesso",
  "message_id": "msg_123",
  "target_e164": "+244923456789",
  "channel_type": "SMS"
}
```

**Erros:**

| Status | Quando ocorre | Observações |
| --- | --- | --- |
| `400` | JSON malformado, `remitter_id` ausente/não UUID, `target_e164` inválido, `content` vazio ou acima de 1600 caracteres. | Usa o envelope global `{error, message, request_id, details?}`. |
| `401` | Token ausente, inválido ou expirado. | Exige autenticação. |
| `403` | Usuário autenticado não é admin FPP. | A rota pode disparar SMS real com custo. |
| `503` | `ZIETT_API_KEY` não configurada. | A Ziett não é contactada. |
| `401`, `402`, `422`, `429` ou outro status da Ziett | A própria Ziett rejeitou o envio. | O envelope inclui `ziett_code`, `ziett_trace_id`, `ziett_status`, `ziett_message`, `ziett_service` e, quando enviado pela Ziett, `ziett_fields`. |
| `500` | Falha de rede/timeout ao contactar a Ziett. | Mensagem sanitizada, sem vazar detalhes internos de rede nem API Key. |

**Exemplo de erro repassado da Ziett:**

```json
{
  "error": "UNAUTHORIZED",
  "message": "A Ziett rejeitou o envio da mensagem de teste.",
  "request_id": "8c7e6a5d-9b9f-4fd2-a2d0-3a989a8c2d8b",
  "ziett_code": "AUTH_INVALID_API_KEY",
  "ziett_trace_id": "trace-1",
  "ziett_status": 401,
  "ziett_message": "The provided API key is invalid or has been revoked.",
  "ziett_service": "core"
}
```

---

## 22. Sumários

### Processos de negócio — Sumários

Um sumário representa o registro de uma aula: título, matéria, período e ano acadêmico. É sempre vinculado a uma matéria disciplinar (`materia_id`), da qual `curso_id`, `nivel` (fundamental/médio/superior) e `type` (escolar/superior) são derivados automaticamente — o cliente nunca envia esses três campos diretamente. `periodo` e `ano_academico` seguem as mesmas regras de compatibilidade já usadas por faltas e notas: para matéria superior, `periodo` deve ser igual ao período fixo da matéria; para fundamental/médio, um dos três trimestres; `ano_academico` deve pertencer a `anos_academicos` da matéria. `materia_id`, `periodo` e `ano_academico` são imutáveis após a criação — para corrigi-los, delete o sumário e crie outro. Diferente de Matéria/Curso, não existe estado `inativo`: apenas `ativo` e `deletado` (soft delete). Deletar um sumário nunca é bloqueado por já ter faltas vinculadas — a falta preserva um snapshot do título (`sumario_titulo`, ver 2.11) mesmo depois que o sumário é deletado ou renomeado.

### `GET /academia/sumarios`

Lista os sumários ativos da academia.

**Proteção:** admin ou academia ativa.

**Query params:**

- `materia_id`, `periodo`, `ano_academico` — filtros opcionais, combináveis (todos como igualdade exata). Úteis para buscar sumários compatíveis com uma falta específica antes de vincular.
- `codigo_academia` — obrigatório quando o autenticado é admin; ignorado/forçado para a própria academia quando o autenticado é academia.

**Response 200:**

```json
{
  "sumarios": [
    {
      "id": "uuid-do-sumario",
      "codigo_academia": "ACAD001",
      "sumario_titulo": "Introdução à Revolução Industrial",
      "descricao": "Contexto histórico e principais transformações econômicas",
      "periodo": "1_trimestre",
      "ano_academico": "8_ano_fundamental",
      "nivel": "fundamental",
      "type": "escolar",
      "materia_id": "uuid-da-materia",
      "criado_por": "uuid-da-academia",
      "status": "ativo",
      "created_at": "2026-08-20T10:00:00Z",
      "updated_at": "2026-08-20T10:00:00Z",
      "version": 1
    }
  ]
}
```

### `GET /academia/sumario/:id`

Retorna um sumário específico.

**Proteção:** admin ou academia ativa, dona do sumário.

**Path params:** `id` — UUID do sumário.

**Response 200:** objeto `SumarioDTO` (ver 2.14).

**Erros:** `403` quando o sumário pertence a outra academia; `404` quando o ID não existe.

### `POST /academia/sumario`

Cria um sumário.

**Proteção:** academia ativa.

**Request:**

```json
{
  "sumario_titulo": "Introdução à Revolução Industrial",
  "descricao": "Contexto histórico e principais transformações econômicas",
  "materia_id": "uuid-da-materia",
  "periodo": "1_trimestre",
  "ano_academico": "8_ano_fundamental"
}
```

**Campos obrigatórios:** `sumario_titulo`, `materia_id`, `periodo`, `ano_academico`. `descricao` é opcional. `curso_id`, `nivel` e `type` **não são aceitos** — são sempre inferidos de `materia_id`.

**Regras de validação:**

- `sumario_titulo` deve ter entre 3 e 200 caracteres.
- `descricao`, se enviada, no máximo 2000 caracteres.
- `materia_id` precisa existir e pertencer à academia autenticada.
- `periodo`: se a matéria for do tipo superior, deve ser exatamente igual ao período definido na matéria; caso contrário, deve ser `1_trimestre`, `2_trimestre` ou `3_trimestre`.
- `ano_academico` deve pertencer a `anos_academicos` da matéria.

**Response 201:**

```json
{ "message": "sumário criado com sucesso", "id": "uuid-do-sumario" }
```

**Erros:** `400` para campos ausentes/fora de formato, período ou ano_academico incompatíveis com a matéria; `403` quando a matéria pertence a outra academia; `404` quando `materia_id` não existe.

### `PUT /academia/sumario/:id/dados`

Atualiza título e/ou descrição de um sumário. Não permite alterar `materia_id`, `periodo`, `ano_academico`, `curso_id`, `nivel` ou `type` — envie qualquer um desses campos e a rota responde `400` sem aplicar nenhuma mudança.

**Proteção:** academia ativa, dona do sumário.

**Path params:** `id` — UUID do sumário.

**Request:**

```json
{
  "sumario_titulo": "Revolução Industrial: causas e consequências",
  "descricao": "Descrição revisada"
}
```

Ambos os campos são opcionais e independentes — envie apenas o que quiser alterar.

**Response 200:**

```json
{ "message": "sumário atualizado com sucesso" }
```

**Erros:** `400` para título fora do tamanho permitido ou tentativa de alterar campo imutável; `403` quando o sumário pertence a outra academia; `404` quando o ID não existe.

### `DELETE /academia/sumario/:id`

Remove logicamente (soft delete) um sumário. Nunca é bloqueado por o sumário já estar vinculado a faltas — essas faltas preservam o snapshot `sumario_titulo` (2.11) e continuam válidas normalmente.

**Proteção:** academia ativa, dona do sumário.

**Path params:** `id` — UUID do sumário.

**Response 200:**

```json
{ "message": "sumário deletado com sucesso" }
```

**Erros:** `403` quando o sumário pertence a outra academia; `404` quando o ID não existe ou já está deletado.

## 23. Serviços (catálogo fixo: Transporte e Atividade extracurricular)

O catálogo de serviços é **fixo no código**: a academia não cria serviço genérico, só configura os dois que existem. Desde a 5.0.0 as rotas `POST/PUT/DELETE /academia/servicos-extras` (e `/:id`, `/:id/desativar`, `/:id/reativar`) e todas as de `/academia/categorias-servico` foram **removidas**, bem como os campos `categoria_servico_id`, `tipo_cobranca`, `preco_unico`, `documento_obrigatorio` e `detalhes_personalizados`. A configuração é CRUD com auditoria (regra 17); a solicitação, a aprovação e o vínculo continuam em event sourcing.

**Cobrança.** Só existe **mensalidade**: o valor de cada mês, nos **meses do ano civil** (1 a 12) que a academia marcou. O estudante paga um mês por vez, do mês do vínculo em diante (sem meses retroativos: quem entra em maio paga só os meses marcados de maio em diante). Mudar o prazo só afeta o que ainda não foi pago: as cobranças **não pagas** de meses removidos são canceladas; as pagas, ou com pagamento em andamento no provedor, nunca são tocadas. Serviço gratuito (preço gratuito, ou prazo geral gratuito no Transporte) nunca gera cobrança. A **taxa de inscrição** é opcional, única, paga na aprovação.

**Valores.** `preco`, `preco_geral` e `valor_taxa_inscricao` passam pelo validador único de dinheiro (7.x, 19.1): números maiores que zero, com no máximo 2 casas decimais e no máximo 999999999999.99; valor fora disso é recusado (`400`), nunca arredondado. Gratuito é um modo explícito, não o valor zero. Configurar cobrança exige provedor de pagamento configurado, e as listas de métodos enviadas precisam ser suportadas pelo provedor ativo (como na 2.9.0).

**Erros comuns.** `400` regra de negócio ou formato; `404` registro inexistente ou de outra academia; `409` conflito com o estado atual (nome repetido entre ativos, preço/prazo geral contra preço/prazo de rota, apagar o que já foi usado por inscrições).

### 23.1 Visão da academia
**Proteção:** academia (ou secretário com `servicos_extras.ver`). `GET /academia/servicos-extras` devolve `{ "transporte": {...}, "atividades": [...], "total_atividades": n }`; `GET /academia/servicos-extras/transporte` devolve `{ "data": {...} }`; `GET /academia/servicos-extras/atividades` é a mesma lista completa da primeira; `GET /academia/servicos-extras/atividades/:id` devolve `{ "data": {...} }`. Mostram **o que foi configurado**, sem filtrar métodos por provedor, e trazem `problemas` (o que falta configurar para o estudante poder pedir) e `configurado`.

### 23.2 Transporte
Um por academia, criado na primeira escrita. **Proteção de escrita:** academia (ou secretário com `servicos_extras.gerir`).

`PUT /academia/servicos-extras/transporte` — campo ausente não muda:
- `preco_geral_modo` (`nenhum` | `gratuito` | `valor`) e `preco_geral` (com `valor`): preço geral, **igual para todas as rotas**.
- `prazo_geral_modo` (`nenhum` | `gratuito` | `meses`) e `prazo_geral_meses`: prazo geral (`gratuito` = nenhum mês é cobrado em nenhuma rota).
- `valor_taxa_inscricao`, `metodos_pagamento`, `metodos_pagamento_taxa_inscricao`, `anos_academicos_disponiveis`, `cursos_disponiveis` (mesmas regras de disponibilidade de antes: listas vazias = todos; fundamental em `anos_academicos_disponiveis`, médio/superior em `cursos_disponiveis` como `"<curso_id>|<ano>"`), `ativo`.

Regra de exclusão mútua: definido o preço (ou o prazo) geral, **nenhuma rota pode ter preço (ou prazo) próprio**. Definir o geral com rota que já tem valor próprio responde `409` e não grava nada; criar/editar rota com valor próprio contra um geral definido responde `400`.

**Rotas.** `POST /academia/servicos-extras/transporte/rotas` e `PUT .../rotas/:id` com `nome`, `horario_embarque` (`hh:mm`), `preco_modo` (`nenhum` | `gratuito` | `valor`), `preco`, `prazo_meses`; `PUT .../rotas/:id/desativar` e `/reativar`; `DELETE .../rotas/:id` (só se nenhuma inscrição usou a rota; senão `409`, desative). **Veículos:** `POST .../rotas/:id/veiculos` (`nome`), `PUT /academia/servicos-extras/transporte/veiculos/:id` (`nome` e/ou `ativo`), `DELETE .../veiculos/:id` (mesma regra de uso). Nomes de rota (no transporte) e de veículo (na rota) não se repetem entre os ativos, ignorando maiúsculas. Toda escrita de rota ou veículo responde com o transporte inteiro em `data` (`rota_id` / `veiculo_id` no corpo quando algo foi criado).

Uma rota só é oferecida ao estudante quando tem preço e prazo (próprios ou gerais), métodos de pagamento (se for paga) e ao menos um veículo ativo.

### 23.3 Atividade extracurricular
Várias por academia. `POST /academia/servicos-extras/atividades` e `PUT .../atividades/:id` (na edição, campo ausente não muda) com: `nome`, `instrutor` (obrigatórios), `coletiva`, `gratuito`, `preco` e `prazo_meses` (obrigatórios se não gratuita; vazios se gratuita), `valor_taxa_inscricao`, `metodos_pagamento` (obrigatório se paga), `metodos_pagamento_taxa_inscricao`, disponibilidade (`anos_academicos_disponiveis`, `cursos_disponiveis`) e `horarios`: lista de `{ "dia_semana": 1-7 (1 = segunda), "hora_inicio": "hh:mm", "hora_fim": "hh:mm" }`, com o fim depois do início e sem cruzamento no mesmo dia (a lista enviada substitui a anterior). `PUT .../atividades/:id/desativar` e `/reativar`; `DELETE .../atividades/:id` (só se nunca teve inscrições). Uma atividade com inscrições não troca entre individual e coletiva (`409`). `201` na criação, com `{ "data": {...} }`.

**Turmas da atividade** (só atividade **coletiva**; não confundir com a Turma acadêmica): `POST /academia/servicos-extras/atividades/:id/turmas` (`nome`), `PUT /academia/servicos-extras/turmas-atividade/:turma_id` (`nome` e/ou `ativo`), `DELETE .../turmas-atividade/:turma_id` (só sem membros e sem uso), `GET .../turmas-atividade/:turma_id/membros` (`{ "membros": [{ "codigo_estudante", "solicitacao_id", "desde" }], "total" }`). A atividade coletiva só é oferecida ao estudante se tiver turma ativa.

### 23.4 Catálogo visto por quem paga
`GET /academia/servico/:codigo_academia/servicos-extras` (público) e `GET /estudante/servicos-extras/catalogo` (o segundo já filtrado pela elegibilidade do estudante) devolvem `{ "transporte": {...} | null, "atividades": [...], "total": n }` só com o que está **ativo e configurado**. O transporte traz `rotas` (`id`, `nome`, `horario_embarque`, `gratuito`, `preco`, `meses`, `veiculos` ativos) e, como cada atividade, `tem_taxa_inscricao`, `valor_taxa_inscricao`, `metodos_pagamento` e `metodos_pagamento_taxa_inscricao` já filtrados pelo provedor ativo, com `metodos_pagamento_aviso` / `metodos_pagamento_taxa_inscricao_aviso` quando uma lista de serviço pago fica vazia (códigos em 19.17).

### 23.5 Inscrição
- `POST /estudante/servicos-extras/:id/solicitacao` — `:id` é o `id` do `transporte` ou da atividade no catálogo. Corpo JSON ou `multipart/form-data` (com `documento` PDF opcional, sempre opcional agora). **Transporte:** `rota_id` e `veiculo_ids` (ao menos um veículo **ativo da rota escolhida**; em formulário, repetido ou separado por vírgula); o estudante fica em **uma só rota**. **Atividade:** sem rota nem veículo. `403` fora da elegibilidade; `409` se o serviço ainda não está configurado ou o estudante já tem inscrição ativa no serviço.
- `PUT /academia/servicos-extras/solicitacoes/:id/aprovar` — corpo opcional `{ "turma_id": uuid }`, **obrigatório** na atividade coletiva (turma ativa da própria atividade) e recusado nos demais; ao vincular, o estudante entra na turma. Cancelar a inscrição (ou o estudante sair da academia) o tira da turma.
- As inscrições (`GET /estudante/servicos-extras/minhas-inscricoes`, `GET /academia/servicos-extras/solicitacoes`) trazem `tipo_servico`, `rota_id`, `veiculo_ids` e `turma_id`. Demais rotas de aprovar, reprovar e cancelar não mudam.
- `POST /financeiro/servicos-extras/taxa-inscricao/pagamento?solicitacao_id={uuid}` (estudante) inicia o pagamento da taxa já aprovada (`metodo_pagamento`; `telefone` para GPO).

### 23.6 Pendências e pagamento
- `GET /estudante/servicos-extras/minhas-inscricoes/:id/pendencias` e `GET /academia/servicos-extras/inscricoes/:id/pendencias` listam **um lançamento por mês cobrado**, do mês do vínculo até o mês atual (`tipo_lancamento` é sempre `mensalidade`; lista vazia em serviço gratuito).
- `POST /financeiro/servicos-extras/obrigacao/pagamento` — corpo `{ "solicitacao_id", "tipo_lancamento": "mensalidade", "ano", "mes", "metodo_pagamento", "telefone"? }`. Recusa (`409`) mês que não é cobrado no serviço, anterior ao vínculo ou futuro. (Até a 4.1.0 o `solicitacao_id` do corpo era ignorado e a rota sempre respondia `400`; corrigido.)
- `POST /financeiro/servicos-extras/obrigacao/anular` e `/reativar` administram uma obrigação individual da inscrição.

## 24. Documentos Extras

A academia pode manter um catálogo de documentos adicionais para um ano acadêmico específico, além dos documentos fixos de identificação e percurso escolar. Cada definição tem UUID próprio, rótulo, tipo (`pdf` ou `jpg`), obrigatoriedade e `ano_academico`; o `nivel` é derivado pelo backend. Definições ativas são aplicadas no cadastro direto do estudante. Uma alteração é prospectiva: não modifica arquivos já enviados.

### 24.1 `GET /academia/documentos-extra`

Lista o catálogo da academia autenticada. Use `?ativos=true` para retornar apenas definições ativas.

**Proteção:** academia autenticada e ativa.

**Response 200:**

```json
{
  "documentos_extra": [
    {
      "id": "3f1e2c4a-7b1a-4e9d-9c2a-1a2b3c4d5e6f",
      "codigo_academia": "ACAD001",
      "rotulo": "Atestado médico",
      "tipo": "jpg",
      "obrigatorio": true,
      "nivel": "medio",
      "ano_academico": "2_ano_medio",
      "ativo": true,
      "created_at": "2026-09-12T10:00:00Z",
      "updated_at": "2026-09-12T10:00:00Z"
    }
  ],
  "total": 1
}
```

### 24.2 `POST /academia/documentos-extra`

Cria uma definição no catálogo da academia autenticada.

**Proteção:** academia autenticada e ativa.

**Request:**

```json
{
  "rotulo": "Atestado médico",
  "tipo": "jpg",
  "obrigatorio": true,
  "ano_academico": "2_ano_medio"
}
```

`rotulo` é obrigatório e tem até 150 caracteres; `tipo` aceita apenas `pdf` ou `jpg`; `ano_academico` deve ter o formato canónico de ano fundamental, médio ou superior. Não envie `nivel`: ele é derivado de `ano_academico`. Um rótulo ativo é único, sem distinguir maiúsculas/minúsculas, por academia e ano acadêmico.

**Response 201:**

```json
{
  "message": "documento extra criado com sucesso",
  "data": {
    "id": "3f1e2c4a-7b1a-4e9d-9c2a-1a2b3c4d5e6f",
    "codigo_academia": "ACAD001",
    "rotulo": "Atestado médico",
    "tipo": "jpg",
    "obrigatorio": true,
    "nivel": "medio",
    "ano_academico": "2_ano_medio",
    "ativo": true,
    "created_at": "2026-09-12T10:00:00Z",
    "updated_at": "2026-09-12T10:00:00Z"
  }
}
```

### 24.3 `PUT /academia/documentos-extra/:id`

Atualiza rótulo, tipo, obrigatoriedade e ano acadêmico de uma definição da própria academia. O corpo é exatamente o mesmo de criação e todos os campos são obrigatórios.

**Proteção:** academia autenticada e dona da definição.

**Request:**

```json
{
  "rotulo": "Atestado médico atualizado",
  "tipo": "pdf",
  "obrigatorio": false,
  "ano_academico": "2_ano_medio"
}
```

**Response 200:** `{ "message": "documento extra atualizado com sucesso", "data": { "...": "definição atualizada" } }`.

### 24.4 `PUT /academia/documentos-extra/:id/desativar`

Desativa logicamente a definição, preservando o histórico e os documentos já enviados. Ela deixa de ser oferecida ou exigida em novos cadastros e matrículas.

**Proteção:** academia autenticada e dona da definição.

**Response 200:**

```json
{
  "data": {
    "id": "3f1e2c4a-7b1a-4e9d-9c2a-1a2b3c4d5e6f",
    "ativo": false
  }
}
```

### 24.5 `PUT /academia/documentos-extra/:id/reativar`

Reativa uma definição previamente desativada. A mesma regra de unicidade de rótulo ativo por academia/ano acadêmico volta a ser validada.

**Proteção:** academia autenticada e dona da definição.

**Response 200:**

```json
{
  "data": {
    "id": "3f1e2c4a-7b1a-4e9d-9c2a-1a2b3c4d5e6f",
    "ativo": true
  }
}
```

### Envio, listagem e download

Em `POST /academia/estudante/register`, e `POST /academia/estudante/:codigo/documentos`, envie cada arquivo no campo multipart `documento_extra_<id>`, em que `<id>` é o UUID da definição ativa aplicável ao ano acadêmico do estudante. Campos de outra academia, definição inativa ou outro ano acadêmico são rejeitados.

O arquivo é armazenado em `{baseDir}/documento_extra/{id}/{documento_id}.{pdf|jpg}` e aparece no mapa `documentos` sob a chave `documento_extra.<id>`, com `download_url`. As rotas de listagem de documentos e as rotas genéricas já existentes de download de estudante expõem e baixam este item usando essa chave como `{campo}`; o backend retorna `application/pdf` para PDF e `image/jpeg` para JPG.

**Erros comuns (todas as rotas do catálogo):** `400` para JSON inválido, campos inválidos, rótulo duplicado, UUID inválido ou transição de estado inválida; `403` para definição de outra academia; `404` para UUID inexistente; `500` para falha interna.

## 25. Comunicação

Módulo de envio de SMS institucional via GoSMS. O remetente (Sender ID) e o token de API são configurados no Spuri — nenhuma chamada é feita à API do provedor para "criar" o remetente; o Spuri apenas grava o que já existe e está aprovado do lado do provedor. Remetente é sempre global (não pertence a nenhuma academia). A Ziett não tem rota de saldo, por isso não é usada no envio.

### 25.1 Cadastrar remetente
`POST /comunicacao/remetentes` (admin FPP). Rota única para GOSMS ou ZIETT. **Request body:** `provedor` (`GOSMS` ou `ZIETT`), `identificador` (nome do Sender ID de 1 a 11 caracteres alfanuméricos maiúsculos para GOSMS; UUID do remitter_id para ZIETT), `token_api` (texto plano — é cifrado antes de ser gravado e nunca é devolvido em nenhuma resposta).

Existe no máximo um remetente por provedor. Cadastrar novamente para um provedor que já tem remetente configurado **substitui** o remetente existente (mesmo registo; a alteração fica na `auditoria_crud`). Retorna `201` na primeira configuração de um provedor, `200` nas seguintes. A resposta nunca inclui o token — apenas `token_configurado: true`.

### 25.2 Listar remetentes
`GET /comunicacao/remetentes` (qualquer administrador). Devolve os remetentes configurados (no máximo dois — um por provedor), sem o token de API.

### 25.3 Provedor padrão
`GET /admin/comunicacao/provedor-padrao` e `PUT /admin/comunicacao/provedor-padrao` (admin FPP). Configuração única e global. **A GoSMS é o padrão** em instalações novas ou sem padrão definido. O `PUT` aceita só `GOSMS`; `ZIETT` responde `400` (sem consulta de saldo).

### 25.4 Enviar mensagem
`POST /comunicacao/mensagens` (administrador ou academia autenticada). Rota única — envia para **um** destinatário por chamada. **Request body:** `destinatario` (número móvel angolano; aceita com ou sem prefixo `+244`/`0`), `conteudo` (texto da SMS, até 1000 caracteres).

O envio vai pela GoSMS, sem provedor alternativo. A mensagem enviada ou falhada no provedor é registada em tabela, com auditoria e o detalhe em `detalhes_tentativas`. **Saldo (§29.12):** cada mensagem consome **1 SMS**, seja qual for o tamanho. A da academia consome a cota dela (devolvida se não sair) e exige saldo no provedor; a do administrador exige saldo disponível do Spuri. Sem cota da academia: `409 cota_sms_insuficiente`. Sem saldo: administrador `409 saldo_sms_insuficiente`; academia `503` sem detalhes. Responde `201` quando o envio tem sucesso e `502` quando falha.

### 25.5 Listar mensagens
`GET /comunicacao/mensagens` (administrador ou academia autenticada). Aceita paginação (`?limit=&offset=`, limite padrão e máximo iguais aos demais endpoints de listagem do sistema). Uma academia só vê as mensagens do código dela; um administrador vê todas, com filtro opcional `?codigo_academia=`. Filtro opcional `?canal=sms|email`. Desde a 11.1.0 a lista é o **histórico de todas as notificações** e cada item traz também `canal`, `evento` (número do Anexo A do Plano 1), `assunto`, `pagador` (`spuri` ou `academia`), `segmentos`, `custo` (`null` enquanto não houver preço por SMS) e `status` (`pendente`, `enviando`, `enviada`, `falhou`, `nao_enviada`; o motivo vai em `detalhes_tentativas[].erro_codigo`: `sem_cota_sms`, `teto_diario`, `limite_por_destinatario`, `canal_indisponivel`, `ambiente_nao_producao`, `envio_interrompido_nao_repetido`). Mensagens do sistema guardam só o assunto em `conteudo`; **senhas e códigos nunca são guardados**. Os avisos de segurança de utilizadores não têm `codigo_academia` (a academia não os vê).

**Protecção:** `/comunicacao/mensagens` (enviar e listar) exige autenticação de administrador (qualquer role) ou academia. `/comunicacao/remetentes` exige autenticação de administrador — cadastrar exige especificamente role FPP. `/admin/comunicacao/provedor-padrao` exige role FPP tanto para consultar quanto para definir.

### 25.6 SMS por evento da academia
`GET` e `PUT /academia/notificacoes/configuracao`. **Só a conta da academia** (o secretário recebe `403`) e **só com o módulo Comunicação ativo**, isto é, com SMS disponíveis (sem cota as rotas de ação respondem `403 modulo_inativo`; quem nunca comprou também não consulta).

**Response 200** (igual no PUT):
```json
{
  "eventos": [{"evento": 25, "nome": "Avaliação final ou recálculo", "permite_resumo": false, "ativo": false, "destinatario": "encarregado", "modo": "imediato"}],
  "teto_diario": 500,
  "limite_por_destinatario": 3,
  "destinatarios_permitidos": ["encarregado", "estudante"],
  "cota_disponivel": false
}
```
**PUT:** `eventos[]` (`evento`, `ativo`, `destinatario`, `modo`), `teto_diario` (1 a 100000), `limite_por_destinatario` (1 a 20). Eventos configuráveis: **25, 27, 30, 31, 32 e 39**, todos **desligados** de início. Notas, faltas e limite de faltas (21 a 24) saem **só por e-mail** e não se configuram. `modo` é sempre `"imediato"` (`permite_resumo` vem `false`); no ensino superior `destinatario` é sempre `estudante`. `cota_disponivel` é `true` quando a academia tem SMS. A alteração é auditada. Sem cota não sai SMS Academia (o e-mail continua) e a mensagem fica no histórico como `nao_enviada`.

---

## 26. Secretários

> **Desde a 2B-4 (Tarefa 145):** a conta, as permissões e os vínculos desta seção são gravados direto em `projection_contas_pessoa`, `projection_professor_vinculos` e `projection_encarregado_educandos`, com a auditoria na mesma transação (`auditoria_crud`); não há mais evento no ledger. Excluir a conta de um estudante continua encerrando o vínculo dele com o encarregado (motivo `conta_do_estudante_excluida`). Rotas, campos e permissões não mudaram.

Contas que trabalham **em nome da academia**, só com as permissões que a academia escolheu ao criá-los. O secretário tem as mesmas funções da academia, **exceto**: (1) lançar e corrigir notas e faltas; (2) o que é da própria conta da academia ou "retroativo" em relação a ele. **Todas as rotas desta seção são reservadas à academia** — o secretário recebe `403 ACAO_RESERVADA_A_ACADEMIA`, inclusive para editar as próprias permissões.

**Sempre fora do alcance do secretário** (nenhuma permissão as concede): gerir secretários; `PUT /academia/dados`, `PUT /academia/nivel-escolar`, solicitações de NIF e documentos da academia (alvará); credenciais e escolha do provedor de pagamento (`PUT /financeiro/provedor`, `/financeiro/credenciais*`); lançar/corrigir notas e faltas; pagar cobranças.

### 26.1 `GET /academia/permissoes`

Catálogo das permissões que a academia pode conceder.

**Proteção**: autenticado + academia.

**Response 200:** `{ "data": [ { "chave": "sumarios.gerir", "rotulo": "Gerir sumários", "descricao": "...", "grupo": "Sumários", "implica": ["sumarios.ver"] } ] }`

| Grupo | Permissões |
| --- | --- |
| Estudantes | `estudantes.ver`, `estudantes.cadastrar`, `estudantes.situacao` (interrupção, desvinculação, revinculação), `estudantes.dados` (edição de dados e troca de encarregado), `estudantes.excluir`, `estudantes.credenciais` |
| Turmas | `turmas.ver`, `turmas.gerir` |
| Cursos | `cursos.gerir` |
| Matérias | `materias.ver`, `materias.gerir` |
| **Sumários** | `sumarios.ver`, `sumarios.gerir` |
| Notas e faltas | `notas.ver`, `faltas.ver`, `faltas.configurar` (só consulta; lançar é dos professores) |
| Avaliações | `avaliacoes.ver`, `avaliacoes.configurar` |
| Serviços (Transporte e atividades) | `servicos_extras.ver`, `servicos_extras.gerir`, `servicos_extras.solicitacoes` |
| Financeiro | `financeiro.ver`, `financeiro.gerir` (sem credenciais do provedor) |
| Comunicação | `comunicacao.ver`, `comunicacao.enviar` |
| Ano letivo | `ano_letivo.gerir` |
| Professores | `professores.ver`, `professores.gerir` |

Permissões que **implicam** outras (`gerir` → `ver`, etc.) são completadas pelo servidor: o conjunto gravado é sempre o normalizado. Consultas básicas (ano letivo, anos acadêmicos, categorias de nota, estado dos jobs) não exigem permissão.

### 26.2 `POST /academia/secretarios`

**E-mail obrigatório (10.0.0).** `email` é obrigatório (`400` sem ele, antes de gravar) e as credenciais vão por **e-mail**, mesmo não verificado. A falha do envio não desfaz a conta (`credenciais.enviada = false`); use o reenvio. `PUT /academia/secretarios/:id` não permite esvaziar o e-mail. Contas antigas sem e-mail continuam a receber o reenvio por SMS.

Cria um secretário. Gera código `SCnnnnnn` e **senha temporária** enviada por SMS ao telefone dele (troca obrigatória no primeiro acesso).

**Request:**

```json
{
  "nome": "Maria da Silva",
  "genero": "feminino",
  "data_nascimento": "1990-05-10",
  "telefone": "923456789",
  "email": "maria@exemplo.ao",
  "permissoes": ["turmas.gerir", "sumarios.gerir"],
  "todas_permissoes": false
}
```

`email` é opcional. `permissoes` é obrigatória (≥ 1) a não ser que `todas_permissoes` seja `true`. Pelo menos 18 anos; telefone móvel nacional de 9 dígitos.

**Response 201:** `{ "message": "secretário criado com sucesso", "data": { "id", "codigo", "nome", "status", "permissoes": [...], "credenciais": { "canal": "sms", "enviada": true } } }`

**Erros:** `400/422` (campo inválido; permissão fora do catálogo, como `notas.lancar`; conjunto vazio), `403` (não é a academia), `409` (e-mail já usado por outra conta).

### 26.3 `GET /academia/secretarios` · `GET /academia/secretarios/:id`

Lista/consulta os secretários **da academia** (não eliminados). Secretário de outra academia: `404`. **Response 200:** `{ "data": [ ContaPessoa ], "total": n }`, em que cada item traz `id`, `codigo`, `nome`, `genero`, `data_nascimento`, `email`, `email_verificado`, `telefone`, `status`, `permissoes`, `created_at`.

### 26.4 `PUT /academia/secretarios/:id`

Altera dados e/ou permissões. Todos os campos são opcionais: `nome`, `genero`, `data_nascimento`, `telefone`, `email`, `permissoes`. Trocar o `email` zera a verificação e o 2FA.

**Response 200:** `{ "message": "secretário atualizado com sucesso", "data": {...} }`. **Erros:** `400/422`, `404`, `409`.

### 26.5 `PUT /academia/secretarios/:id/ativar` · `/desativar` · `DELETE /academia/secretarios/:id`

Ativar, desativar (bloqueia o acesso na hora, sem apagar) e eliminar (lógico; o ledger mantém o histórico). Corpo opcional `{ "motivo": "..." }`. **Response 200:** `{ "message": "...", "data": { "id", "status" } }`. **Erros:** `404`, `422` (estado inválido, como ativar quem já está ativo).

---

## 27. Professores

> **Desde a 2B-4 (Tarefa 145):** a conta, as permissões e os vínculos desta seção são gravados direto em `projection_contas_pessoa`, `projection_professor_vinculos` e `projection_encarregado_educandos`, com a auditoria na mesma transação (`auditoria_crud`); não há mais evento no ledger. Excluir a conta de um estudante continua encerrando o vínculo dele com o encarregado (motivo `conta_do_estudante_excluida`). Rotas, campos e permissões não mudaram.

Pertencem a uma academia e estão **vinculados a pares turma + matéria**. Um par tem no máximo **um professor ativo**. Lançar e corrigir notas e faltas pelo professor é a Parte 11; hoje o professor **consulta**.

### 27.1 Gestão pela academia (ou secretário com `professores.gerir`)

| Rota | Permissão do secretário | Descrição |
| --- | --- | --- |
| `POST /academia/professores` | `professores.gerir` | Cria o professor (mesmos campos do secretário, sem `permissoes`) e `disciplinas: [{ "materia_id": "uuid", "ano_academico": "1_ano_fundamental" }]` (**obrigatório: ao menos uma**; ver seção 33). **O vínculo com turmas não se faz aqui**: `vinculos` preenchido dá `400`. Gera `PFnnnnnn` e senha temporária (SMS; por e-mail na demonstração). |
| `GET /academia/professores` | `professores.ver` | Lista professores com os vínculos de turma e as `disciplinas` ativas. |
| `GET /academia/professores/:id` | `professores.ver` | Um professor e os vínculos. |
| `PUT /academia/professores/:id` | `professores.gerir` | Dados pessoais. |
| `PUT /academia/professores/:id/ativar` · `/desativar` · `DELETE /academia/professores/:id` | `professores.gerir` | Ciclo de vida. Eliminar encerra os vínculos. |
| `POST /academia/professores/:id/disciplinas` · `DELETE /academia/professores/:id/disciplinas/:disciplina_id` | `professores.gerir` | Disciplinas do professor (seção 33). |
| `DELETE /academia/professores/:id/vinculos/:vinculo_id` | `professores.gerir` | Remove o vínculo. |
| `GET /academia/turma/:codigo/professores` · `PUT /academia/turma/:codigo/professores/:materia_id` | `professores.ver` · `professores.gerir` | Gestão de turma: escolhe o professor de cada matéria (seção 33). |

**Validação do vínculo:** a turma existe na academia e está ativa; a matéria existe na academia e está ativa; turma e matéria são do mesmo nível e, quando ambas têm curso, do mesmo curso. Erros: `400/422` (validação), `409` (par já atribuído a um professor: use a reatribuição), `404`.

### 27.2 Área do professor

Rotas `/professor/*`, só para o professor autenticado. Cada consulta já nasce filtrada pelos **vínculos ativos**: turma sem vínculo responde `404` (não revela que existe) e `materia_id` que ele não leciona na turma, `403`.

| Rota | Resposta |
| --- | --- |
| `GET /professor/vinculos` | `{ "data": [ { id, codigo_turma, materia_id, materia_nome, nivel, turno, status_turma, materia_periodo, materia_tipo } ], "total" }` (`materia_periodo`: período fixo da matéria no superior, vazio na escola; `materia_tipo`: `escolar` ou `superior`) |
| `GET /professor/sumarios?materia_id=&periodo=&ano_academico=` | `{ "sumarios": [...] }`: os sumários da matéria, para ligar às faltas (e para o modelo de planilha de faltas). `materia_id` é obrigatório e a matéria tem de ser de um vínculo ativo do professor (`403` caso contrário) |
| `GET /professor/categorias-nota` | `{ "categorias": [ { codigo, nome, anos_academicos } ], "total" }`: as categorias que ele pode usar ao lançar (fixas na escola; configuradas pela academia no superior). Só professor (`403` para os outros perfis) |
| `GET /professor/turmas` | turmas dos vínculos, com `total_estudantes` |
| `GET /professor/turmas/:codigo/estudantes` | `{ codigo_estudante, nome, status }` dos estudantes da turma |
| `GET /professor/turmas/:codigo/notas?materia_id=&ano_lectivo=` | notas dos estudantes da turma nas matérias vinculadas (máx. 2000) |
| `GET /professor/turmas/:codigo/faltas?materia_id=&ano_lectivo=` | faltas dos estudantes da turma nas matérias vinculadas (máx. 2000) |
| `POST /professor/notas` · `PATCH /professor/notas/:id` · `DELETE /professor/notas/:id` · `POST /professor/notas/async` | lançar, corrigir, remover e lançar em lote notas (seção 13) |
| `POST /professor/faltas` · `PATCH /professor/faltas/:id` · `DELETE /professor/faltas/:id` · `PUT /professor/faltas/:id/desvincular-sumario` · `POST /professor/faltas/async` | lançar, corrigir, remover e lançar em lote faltas (seção 13) |
| `GET /jobs` · `GET /jobs/:id` · `GET /jobs/stream` | acompanhar os lotes que o próprio professor criou |

Qualquer outra rota responde `403 ROTA_FORA_DO_PERFIL`. As escritas de notas e faltas exigem, além disso, o vínculo turma + matéria com o estudante (seção 13). `GET /professor/turmas` deixou de responder `500` (a contagem de estudantes lia a coluna JSONB com função de array).

---

## 28. Encarregados

> **Desde a 2B-4 (Tarefa 145):** a conta, as permissões e os vínculos desta seção são gravados direto em `projection_contas_pessoa`, `projection_professor_vinculos` e `projection_encarregado_educandos`, com a auditoria na mesma transação (`auditoria_crud`); não há mais evento no ledger. Excluir a conta de um estudante continua encerrando o vínculo dele com o encarregado (motivo `conta_do_estudante_excluida`). Rotas, campos e permissões não mudaram.

O encarregado é uma **conta de login** (`EN123456`) que responde pelos estudantes do **nível escolar** (educandos). Um encarregado pode ter vários educandos, inclusive de academias diferentes; um estudante tem **um** encarregado ativo. Não existe encarregado para estudantes só do ensino superior.

### 28.1 Como a conta nasce

Só no cadastro do estudante do nível escolar pela academia ou pelo secretário (`POST /academia/estudante/register`, em lote ou individual) ou na troca de encarregado (28.3). Não há cadastro avulso.

### 28.2 Bloco do encarregado no cadastro

JSON (itens do lote): `"encarregado": { nome, genero, data_nascimento, telefone, email?, relacao?, relacao_outro? }` (também aceita a forma plana `encarregado_nome`, …). Multipart: campos `encarregado_*` (ver seção 8).

| Campo | Regras |
| --- | --- |
| `telefone` | Obrigatório. Móvel nacional de 9 dígitos. **É o identificador do encarregado** e o destino das credenciais. |
| `nome`, `genero`, `data_nascimento` | Obrigatórios quando o encarregado ainda **não** tem conta. Pelo menos 18 anos **e sempre mais velho do que o estudante** (nascido antes dele; data igual é recusada com `400`). Vale também para o encarregado que já existe. |
| `email` | Opcional; único entre todas as contas. |
| `relacao` | Opcional: `pai`, `mae`, `irmao`, `irma`, `outro`. Se `outro`, `relacao_outro` (até 60 caracteres) é obrigatório. |

**Encarregado já existente:** se o `telefone` (ou o `email`) pertence a um encarregado ativo, ele é **reutilizado**: vinculado sem novas credenciais e sem criar conta. Telefone e e-mail de encarregados diferentes → `409`.

**Atomicidade:** estudante e encarregado novo são gravados **na mesma transação**: ou nascem os dois, ou nenhum. Erros do bloco vêm prefixados (`"encarregado: ..."`).

### 28.3 `PUT /academia/estudante/:codigo/encarregado`

Troca o encarregado de um estudante do nível escolar (vínculo antigo encerrado e novo criado, na mesma transação). O encarregado novo tem de ser mais velho do que o estudante. A mesma regra vale quando uma solicitação de nova data de nascimento do estudante é aprovada: a data nova não pode igualar nem passar a do encarregado (`400`). Corpo: `{ "encarregado": { ...bloco 28.2 } }`. Só enquanto o estudante **não** concluiu o nível escolar.

**Proteção**: academia, ou secretário com `estudantes.dados`. **Response 200:** `{ "message", "data": { encarregado_id, codigo, conta_nova, credenciais? } }`. **Erros:** `400/422`, `404`, `409` (mesmo encarregado; estudante sem nível escolar ou que já o concluiu).

### 28.4 `GET /academia/encarregados/buscar?telefone=&email=`

Confirma se o encarregado já existe antes do cadastro. **Proteção**: academia, ou secretário com `estudantes.cadastrar`. **Response 200:** `{ "data": { "encontrado": false } }` ou `{ "data": { "encontrado": true, "encarregado": { id, nome, telefone_mascarado, total_educandos, status } } }`. **`total_educandos` conta só os educandos que, agora, estão vinculados à academia que consulta** (regra 21; um educando de outra academia não é informação dela).

### 28.5 Rotas do próprio encarregado

| Rota | Descrição |
| --- | --- |
| `GET /encarregado/educandos` | Educandos ativos: `codigo_estudante`, `nome`, `status`, `codigo_academia`, `nome_academia`, `relacao`, `relacao_outro` e `fase` (`acao` ou `leitura`). |
| `PUT /encarregado/educandos/:codigo/relacao` | `{ "relacao"?, "relacao_outro"? }` altera a relação com o educando. |
| `GET /meu-perfil` | Perfil do encarregado com a lista de `educandos`. |

### 28.6 Agir em nome do educando

Em qualquer rota do estudante (`/estudante/*`, notas, faltas, financeiro…), o encarregado envia o cabeçalho **`X-Educando: <codigo_estudante>`** e a requisição vale como a do educando.

| Fase do educando | O encarregado pode |
| --- | --- |
| **`acao`** — ainda no nível escolar | tudo o que o estudante faz, **exceto** o que é só do estudante: `DELETE /estudante/conta` e `DELETE /estudante/encarregado` (`403 ROTA_FORA_DO_PERFIL`). Educando desvinculado da academia segue as mesmas restrições de escrita do estudante inativo. |
| **`leitura`** — concluiu o nível escolar (`status_escolar_medio = finalizado`, ou matriculado no superior) | apenas `GET /notas-estudante/:codigo` e `GET /faltas-estudante/:codigo`, **restritos ao período escolar** (o servidor força `ano_academico` aos anos fundamentais e médios). Qualquer outra rota: `403 ENCARREGADO_SOMENTE_LEITURA`. |

Sem o cabeçalho: `403 EDUCANDO_OBRIGATORIO`. Educando que não é dele (ou já desvinculado): `403 EDUCANDO_NAO_VINCULADO`.

### 28.7 Regra única de contato

Dado um estudante, o telefone e o e-mail certos são: **nível escolar → os do encarregado; superior → os do próprio estudante**. É a única regra usada pelas credenciais e pelas notificações. Para o nível escolar **nunca** cai no telefone do estudante: sem encarregado ativo, ou com telefone inválido, devolve erro. Exceção declarada: o estudante que já **concluiu o nível escolar e se desvinculou** do encarregado passa a responder por si.

### 28.8 `DELETE /estudante/encarregado`

O **estudante** desvincula-se do encarregado, e só **depois de concluir o nível escolar**. **Proteção**: estudante. **Response 200:** `{ "message": "encarregado desvinculado com sucesso" }`. **Erros:** `404` (sem encarregado), `409` (nível escolar ainda não concluído). Depois disso o encarregado perde até a leitura (`EDUCANDO_NAO_VINCULADO`). A exclusão da conta do estudante também encerra o vínculo.


### 29.12 Pacotes e cota de SMS (Parte 23 do Plano 1)

A unidade é o **SMS**: 1 por mensagem e por destinatário. A **cota** é o que cada academia comprou e ainda não usou; não tem prazo. O módulo `comunicacao` fica `ativo` com saldo, em `consulta` quando a cota acaba e `oculto` para quem nunca comprou; o estado traz `sms_restantes` depois da primeira compra.

**Comprar** (academia): `POST /academia/modulos/contratacoes` com `{"modulo":"comunicacao","plano":"basico|start|pro|pro_max|ultra","metodo":...}`. `limite` não se envia (`400`); exige Gestão Acadêmica paga (`409 gestao_academica_obrigatoria`). `GET /academia/modulos/cotacao?modulo=comunicacao&plano=…` devolve `sms`, `preco_unitario` e `total`. A cota só entra quando o pagamento é confirmado, **uma vez por cobrança**; o resultado traz `sms_creditados`. Marcar a cobrança como paga e atribuir um pacote pago por fora usam as rotas da §29.11 (`modulo: "comunicacao"`, `plano`: o pacote, sem `data_inicio`).

`GET /academia/comunicacao/cota?limit=&offset=` (só a conta da academia; isento do bloqueio por módulo): `{"data":{"cota":{"saldo","total_do_ciclo","comprou"},"extrato":[{"id","tipo","quantidade","saldo_apos","pacote","valor","motivo","criado_em"}],"total","pacotes":[{"id","nome","quantidade","preco_por_sms","total"}]}}`. `tipo`: `credito`, `consumo`, `devolucao` (o SMS não saiu) e `excedente` (só em movimentos antigos).

**Saldo do Spuri** — `GET /admin/comunicacao/cota-spuri?limit=&offset=` (só FPP). A conta no provedor é uma só e é consultada na hora (`GET /v1/credits` e `/v1/recharges` da GoSMS):

```json
{ "data": { "tem_leitura": true, "saldo_provedor": 1000, "reservado_academias": 300, "disponivel_spuri": 700,
  "postpaid": false, "lido_em": "2026-12-29T10:00:00Z", "consulta_falhou": false,
  "carregamentos": [], "extrato": [], "total": 0 } }
```

`disponivel_spuri` = saldo no provedor − o que as academias têm por usar (pode ser negativo). `carregamentos` é o histórico como o provedor o devolve (forma não garantida). `extrato` são os movimentos antigos da cota do Spuri.

**Todo SMS pago pelo Spuri exige saldo** (segurança, verificação, recuperação, 2FA, credenciais, avisos e mensagens de administradores). Dois envios simultâneos não gastam o mesmo saldo. Se a consulta falhar, vale a última leitura menos os envios feitos depois dela; sem leitura, ou com a conta `postpaid`, nada é enviado. Credenciais de estudante ou encarregado não entregues ficam em `GET /academia/credenciais-pendentes`. A recuperação pública por SMS responde `503`, igual para qualquer identificador, quando não há saldo.

**Avisos por e-mail (evento 14):** à academia quando a cota chega a 10% ou menos do total creditado desde a última vez que zerou, e quando zera. Aos FPP quando o disponível do Spuri chega a 10% do que havia depois do último carregamento, quando zera, quando as academias têm mais por usar do que o saldo no provedor e quando a conta vem `postpaid`.


### 29.13 SMS manual da academia (Plano 1, Parte 26)

`POST /academia/comunicacao/sms/previa` e `POST /academia/comunicacao/sms/envios`. Academia, ou secretário com a permissão de enviar comunicação; módulo `comunicacao` ativo.

```json
{
  "texto": "Bom dia [usuario.nome], reunião amanhã.",
  "usuarios": [{ "tipo": "estudante", "id": "…" }],
  "filtros": { "tipos": ["encarregado"], "nivel": "medio", "curso_id": "…", "ano": "…", "turma_id": "…", "disciplina_id": "…",
    "financeiro": "em_atraso", "servico_id": "…", "genero": "feminino", "situacao": "ativo", "busca": "ana" },
  "citado": { "tipo": "professor", "id": "…" },
  "envio_id": "uuid",
  "confirmacao": "…"
}
```

- `usuarios` (pessoas escolhidas) ignora os filtros. Tipos: `estudante`, `encarregado`, `professor`, `secretario`. Todos têm de ser da academia.
- Os filtros combinam-se com E. Os de estudante aplicam-se ao encarregado pelos educandos; um filtro que não se aplica a um tipo exclui esse tipo. `em_atraso` = mensalidade por pagar de um mês anterior.
- Contacto: estudante do nível escolar → telefone do encarregado. O mesmo telefone com o mesmo texto final recebe uma vez.
- A única citação é `[usuario.nome]` (primeiro nome) do destinatário ou de `citado`. Máximo de 160 caracteres depois da troca; o texto sai sem acentos.

**Prévia** (não envia nada): `total_usuarios`, `total_sms`, `total_ignorados`, `usuarios`, `destinatarios` (`nome`, `telefone`, `texto`), `ignorados` (`motivo`), `cota_disponivel`, `limite_diario` (`teto`, `usados`, `restante`), `confirmacao`, `pode_enviar`, `motivo`. As listas trazem até 200 linhas; os totais contam todos.

**Envio:** exige `envio_id` (repetir não envia nem desconta outra vez) e a `confirmacao` da prévia. Responde `{ "data": { "envio_id", "enfileirados", "ignorados", "repetido" } }`. Tudo ou nada: `409 previa_desatualizada`, `409 cota_sms_insuficiente`, `409 limite_diario_sms`; `400` para texto, filtro ou usuário inválido. As mensagens aparecem em `GET /comunicacao/mensagens`; a que falhar (por exemplo, sem saldo no provedor) devolve a cota.

### 29.14 SMS agendado e mensagens automáticas (Plano 1, Parte 27)

Datas e horas são de **Luanda**. Módulo `comunicacao`. Quem recebe é resolvido **no envio** (filtros e citação), pela regra única de contacto.

#### Agendado (instituição)

| Rota | Quem |
| --- | --- |
| `GET /academia/comunicacao/sms/agendamentos` | instituição; secretário com ver comunicação |
| `POST /academia/comunicacao/sms/agendamentos` | instituição; secretário com enviar comunicação |
| `PUT` e `DELETE /academia/comunicacao/sms/agendamentos/:id` | idem |

Corpo de criar e alterar: `texto`, `executar_em` (`AAAA-MM-DDTHH:MM`, no futuro), `filtros` ou `usuarios`, e `citado` opcional, como em §29.13. Resposta: `{ "data": { "id", "executar_em", "destinatarios_agora" } }` (`201` ao criar). `destinatarios_agora` é indicativo.

Lista (até 200): `id`, `executar_em`, `texto`, `publico`, `estado`, `motivo`, `total_sms`, `ignorados`, `criado_em`.

- Estados: `agendado`, `enviando`, `enviado`, `cancelado`, `falhou`, `expirado`.
- `motivo` de `falhou`: `nao_enviado` (sem cota, teto diário ou instituição inativa), `sem_destinatarios`, `publico_invalido`; sem motivo, o provedor não enviou nenhum SMS.
- Alterar ou cancelar só até à hora: depois dá `409 agendamento_nao_alteravel`.
- Mais de **1 hora** sem o sistema conseguir enviar: não envia, fica `expirado` e o autor recebe um e-mail (se o tiver verificado).

#### Regras automáticas

| Rota | Quem |
| --- | --- |
| `GET /academia/comunicacao/sms/regras` e `…/:id/execucoes` | instituição; secretário com ver comunicação |
| `POST /academia/comunicacao/sms/regras`, `PUT …/:id`, `PUT …/:id/estado`, `DELETE …/:id` | **só a conta da instituição** |
| As mesmas sob `/admin/comunicacao/sms/regras` | **só o `fpp`** |

```json
{
  "nome": "Reunião semanal",
  "gatilho": "semanal",
  "quando": { "hora": "09:00", "dia_semana": 1 },
  "texto": "Bom dia [usuario.nome], …",
  "publico": { "filtros": { "tipos": ["estudante"], "nivel": "medio" } },
  "ativa": true
}
```

| `gatilho` | `quando` além de `hora` |
| --- | --- |
| `diaria` | — |
| `semanal` | `dia_semana` (0 = domingo) |
| `mensal` | `dia_mes` (1 a 31; em meses curtos, o último dia) |
| `data_fixa` | `dia_mes` e `mes`, todos os anos (29/2 sai a 28/2) |
| `aniversario` | — (corre todos os dias para quem faz anos) |
| `uma_vez` | `data` (`AAAA-MM-DD`); **só nas regras do Spuri** |

- **Instituição:** `publico.filtros` como em §29.13, com `tipos` só `estudante` e `encarregado` (no aniversário, só `estudante`). Estudante do nível escolar → telefone do encarregado. Usa a cota da instituição e o teto diário. Até 50 regras ativas.
- **Spuri:** `publico` = `{ "academias": { "status": "ativo|inativo", "nivel": "escola|superior" }, "estudantes": ["código"] }` (um dos dois, pelo menos; filtros vazios = todas). Telefone da instituição ou regra única do estudante. `[usuario.nome]` só quando o público é só de estudantes. Texto até 160. Não gasta cota nem depende de módulo; exige saldo no provedor e respeita `SMS_SPURI_AUTOMATICO_TETO_DIARIO` (padrão 500; `0` desliga).
- Criar ou alterar devolve `{ "data": { "id", "ativa", "proxima_execucao", "destinatarios_agora" } }`.
- `PUT …/:id/estado` com `{ "ativa": false }` pausa; `true` retoma na próxima ocorrência futura. `DELETE` é definitivo (as execuções ficam).
- Lista: `id`, `nome`, `gatilho`, `quando`, `texto`, `publico`, `ativa`, `proxima_execucao`, `ultima_execucao`. Execuções (até 100): `ocorrencia`, `estado`, `motivo`, `total_sms`, `ignorados`, `executado_em`.
- Estado de uma execução: `enviando`, `enviado`, `falhou`, `sem_destinatarios`, `nao_enviado` (`cota`, `limite_diario`, `instituicao_inativa`), `expirado`.
- Cada ocorrência corre **uma vez**. Ocorrências perdidas (pausa, falta de cota, sistema fora mais de 1 hora) **não são reenviadas**.

---

## 29. Módulos e assinatura (Partes 9 e 10)

A academia contrata **módulos**. Cada módulo tem o seu prazo. A **Gestão Acadêmica é a base**: os outros só se contratam, renovam ou atribuem com ela **paga** em curso, e usam o limite de estudantes dela. Esta seção descreve o catálogo, o estado de cada módulo, o bloqueio, o limite de estudantes, a demonstração gratuita e a edição de preços pelo FPP. A **contratação por pagamento** (cobrança do módulo, ativação e excedente pagos) é a Parte 10 e está descrita em 29.10: a academia cria um pedido, paga a cobrança do Spuri e o módulo ativa quando o pagamento é confirmado. A demonstração gratuita continua a ativar sem cobrança. O **pagamento manual** (o FPP marca como paga uma cobrança paga por fora, ou atribui o módulo) é a Parte 11 e está em 29.11.

### 29.1 Catálogo

| Módulo (`modulo`) | Como o preço é calculado | Planos |
| --- | --- | --- |
| `gestao_academica` | Valor mensal **fixo** (30.000 Kz) até 1.000 estudantes; acima disso, **30 Kz × limite** | mensal, semestral, anual, `demonstracao` |
| `financas` | **15 Kz × limite** por mês | mensal, semestral, anual, `demonstracao` |
| `facturacao` | **10 Kz × limite** por mês (os prazos são os pacotes do Ulemo) | mensal, trimestral, semestral, anual |
| `comunicacao` | Pacotes de SMS (Básico 1.000 · Start 10.000 · Pro 30.000 · Pro Max 50.000 · Ultra 500.000 SMS), preço por SMS (8,80 · 8,80 · 7,98 · 7,98 · 7,80 Kz) | pacotes (§29.12); ativo enquanto houver cota |
| `servicos` | **15 Kz × limite** por mês | mensal, semestral, anual |

- Prazos: um mês comercial tem **30 dias** (mensal 30, trimestral 90, semestral 180, anual 360). A demonstração dura **15 dias corridos**.
- O **limite** é o número de estudantes ativos que o contrato cobre (só nos módulos que cobram por estudante). **Estudante ativo** é o estudante com vínculo atual com a academia (status `ativo` ou `pendente_documentos`) e pelo menos um status por nível em `em_andamento`. Finalizado, inativo e desvinculado liberam a vaga.
- Os valores acima são os **iniciais**: ficam na tabela `modulos_precos` e o FPP os altera (29.7). O período contratado **congela** os preços da contratação.
- **Gestão Acadêmica obrigatória:** contratar, cotar, renovar ou atribuir `financas`, `facturacao` ou `servicos` exige um período **pago** (plataforma ou manual) de `gestao_academica` em curso e não cancelado; senão `409` com `code: "gestao_academica_obrigatoria"`. A **demonstração não conta**, nem um pedido por pagar. Se a Gestão acabar depois, os módulos já pagos continuam a funcionar (não entram estudantes novos). Se acabar **entre o pedido e o pagamento**, o pagamento ativa na mesma e o `resultado` traz `sem_gestao_academica: true`.
- **Limite:** só se informa na Gestão Acadêmica. Os complementares (`financas`, `facturacao`, `servicos`) herdam o limite da Gestão que valer **no início** do período novo (sem Gestão paga para essa data, o último contratado) e custam `preço unitário × limite × meses do seu plano`. Enviar `limite` para eles dá `400`.
- **Cobertura:** nenhum período complementar fica a cobrir menos estudantes do que o limite da Gestão na mesma data. Quando o limite sobe (excedente, contratação ou renovação maior), cada período complementar paga só o que não cobre, **intervalo a intervalo**: `falta × preço congelado × (meses que faltam desde o início do intervalo − meses que faltam desde o fim dele)`, **no mesmo pedido**. O excedente vale para a Gestão paga em curso **e para as renovações já pagas** (cada período fica com o maior entre o limite dele e o novo; a Gestão cobra `máx(0, novo − máx(limite do período, 1.000))` por período). Um acréscimo pago por uma renovação futura só cobre a partir dela. Renovar com limite menor não devolve nada.
- **Excedente:** na Gestão Acadêmica cobra-se `máx(0, novo limite − máx(limite atual, 1.000))`; meses que faltam = `dias restantes ÷ 30` arredondado para cima. Períodos terminados, a demonstração e períodos antigos de Facturação de preço fixo (sem limite) não pagam. Total de 0 Kz: o limite sobe sem pedido.

### 29.2 Estado de um módulo

O estado vem **das datas**: o módulo está ativo enquanto existir período não cancelado com `inicio ≤ agora < fim`. Ao passar o `fim`, o módulo desativa sozinho, sem ação de ninguém. Renovar com período pago em curso **soma** o prazo ao fim atual (o período novo começa quando o atual acaba; o limite novo vale a partir daí). Um plano pago do módulo **substitui** a demonstração dele e começa na hora.

```typescript
interface EstadoModulo {
  modulo: string;
  ativo: boolean;
  plano?: string;                 // 'mensal' | 'semestral' | 'anual' | 'trimestral' | 'demonstracao'
  origem?: 'plataforma' | 'manual' | 'demonstracao';
  inicio?: string; fim?: string;  // do período em curso (ISO 8601)
  fim_contratado?: string;        // fim do último período já comprado (renovação antecipada)
  limite: number;                 // contratado + excedentes pagos que valem hoje (ou no início, se ainda não começou); na demonstração, 500 (teto fixo)
  acrescimos?: { quantidade: number; vale_desde?: string; vale_ate?: string }[]; // cobertura com data (complementares)
  limite_contratado: number;
  situacao: 'ativo' | 'consulta' | 'oculto'; // ativo = período vigente; consulta = já teve período (qualquer origem, inclusive cancelado); oculto = nunca teve
  recursos_excluidos: string[];   // ex.: ['envio_credenciais_estudantes'] na demonstração
  periodo_id?: string;
}
```

### 29.3 Bloqueio por módulo

Cada rota declara o seu módulo (ou a isenção) em `internal/modulos/rotas.go`; um teste percorre o router e falha se uma rota não declarar. O bloqueio roda depois da identidade efetiva: o secretário age como a academia e o encarregado como o educando, então vale o módulo da academia certa.

- **Consulta** (GET/HEAD) passa com o módulo ativo ou em `consulta` (já usado). Com o módulo **`oculto`** (nunca usado pela academia) a consulta também é recusada, com 403 `modulo_inativo` e a mensagem genérica; a única exceção é `GET /academia/configuracao-status`.
- **Ação** (POST, PUT, PATCH, DELETE, inclusive `/async`) é recusada se o módulo da rota não está ativo:

```json
{ "error": "FORBIDDEN", "message": "Serviço indisponível no momento", "code": "modulo_inativo",
  "modulo": "gestao_academica", "pode_contratar": true }
```

  `pode_contratar` é `true` só para a conta da academia (não para secretário, professor, estudante ou encarregado); o front mostra o botão de contratar só nesse caso.
- **Recurso excluído** pelo plano ativo (o envio e o reenvio de credenciais de estudantes e encarregados na demonstração, porque emitem SMS por conta do Spuri): `403` com `code: "recurso_indisponivel"` e os campos `modulo`, `recurso` (`envio_credenciais_estudantes`) e `plano`.
- Ação numa rota **sem declaração** é recusada (`code: "rota_sem_modulo"`).
- **Isentos:** autenticação e conta, "Minha assinatura / Módulos", pagamento de módulos, webhooks, consulta de pagamento, rotas de admin (`/admin`, `/dominis`) e rotas do sistema. Os administradores não são bloqueados.
- Módulo por rota: Gestão Acadêmica = processos acadêmicos (estudantes, turmas, notas, faltas, avaliações, aprovações, anos letivos, professores, solicitações); Finanças = tudo de `/financeiro/*` exceto serviços extras; Serviços = `/academia/servicos-extras`, `/academia/servico/*`, `/financeiro/servicos-extras/*` e `/estudante/servicos-extras/*`; Comunicação = `/comunicacao/mensagens`.
- O estado fica em cache por até **10 segundos** por processo (e nunca passa do `fim` do período); a ativação e o cancelamento no mesmo processo invalidam o cache na hora.
- Trabalhos assíncronos (`/jobs`) criados com o módulo ativo seguem até o fim: o bloqueio acontece no pedido que os cria.

### 29.4 Limite de estudantes

O cadastro de estudantes só passa enquanto os **estudantes ativos + reservas em andamento** forem menos que o `limite` da Gestão Acadêmica. A vaga é reservada de forma atómica antes de gravar o estudante: dois cadastros ao mesmo tempo não passam do limite. Se o cadastro falha, a vaga volta.

- `POST /academia/estudante/register` (e cada item de `/register/async`) com o limite atingido: `409`

```json
{ "error": "CONFLICT", "message": "Limite de estudantes atingido (2). Compre o excedente para cadastrar mais estudantes.",
  "code": "limite_estudantes", "modulo": "gestao_academica", "limite": 2, "estudantes_ativos": 2,
  "vagas_restantes": 0, "pode_comprar_excedente": true }
```

- `POST /academia/estudante/register/async` (JSON e multipart): um lote que ultrapassa as vagas é **recusado inteiro** (`409`, mesmo `code`, com `pedidos` e `vagas_restantes`).
- O limite **não** barra reativar ou revincular um estudante já cadastrado (só o cadastro novo).
- Sem Gestão Acadêmica ativa o gate recusa antes (`modulo_inativo`); na demonstração o limite é 500 e o recurso `envio_credenciais_estudantes` está excluído (o cadastro funciona; as credenciais ficam pendentes: seção 32).
- Um limite novo (na contratação, seção 29.10) não pode ser menor que o número de estudantes ativos já cadastrados.

### 29.5 `GET /modulos/ativos`

Qualquer usuário autenticado (academia, secretário, professor, estudante, encarregado, admin). Devolve o estado dos módulos **da academia onde o usuário atua** (lista vazia se não houver).

```json
{ "data": { "codigo_academia": "AB123456", "modulos": [ /* EstadoModulo, um por módulo do catálogo */ ],
            "pode_contratar": false, "em_demonstracao": false } }
```

### 29.6 Minha assinatura (reservada à academia)

| Rota | O que faz |
| --- | --- |
| `GET /academia/modulos` | Tela "Minha assinatura / Módulos": `gestao_academica_contratada` (há Gestão paga em curso), `limite` (`vigente`, `anterior`, `estudantes_ativos`, `vagas_restantes`), `demonstracao` (`disponivel`, `usada`, `em_curso`, `plano_pago_em_curso`, `motivo_indisponivel`: `"ja_usada"` \| `"plano_pago_em_curso"` \| `""`; `disponivel` é `false` se já foi usada **ou** se há plano/módulo pago em curso), `estados`, `periodos` (histórico, com `limite`, `limite_contratado`, preços congelados, `valor`, `origem`, `cobranca_id`, `cancelado_em`) e `modulos` (catálogo com `planos`, `pacotes` e `precos` ao preço vigente) |
| `GET /academia/modulos/cotacao?modulo=&plano=&limite=` | Preço de um plano ao preço **vigente** (`data`: `valor_mensal`, `total`, `meses`, `dias`, `limite`, `preco_fixo`, `preco_unitario`, `diferencas[]` e `total_a_pagar`), mais `estudantes_ativos` e `limite_anterior`. `limite` só com `modulo=gestao_academica`; nos complementares vem o herdado. `400` se o limite for menor que os estudantes ativos, enviado num complementar, ou o plano for a demonstração; `409 gestao_academica_obrigatoria` |
| `GET /academia/modulos/excedente/cotacao?quantidade=` | Excedente com os preços **congelados**: `data` com `quantidade`, `limite_atual`, `limite_novo`, `linhas[]` (`modulo`, `plano`, `preco_unitario`, `quantidade` somada ao limite, `quantidade_cobrada`, `meses_restantes`, `valor`, `periodo_id`, `periodo_inicio`, `periodo_fim` e, quando a linha não cobre o período inteiro, `vale_desde`/`vale_ate`), **uma linha por módulo e período (ou intervalo)**, `total` e `requer_pagamento`. `409` com `code: "sem_gestao_em_curso"` sem Gestão paga em curso |
| `POST /academia/modulos/demonstracao` | Ativa **uma única vez** por academia aprovada os 15 dias gratuitos de Gestão Acadêmica e Finanças. `201`; `409` com `code: "demonstracao_ja_usada"` ou `"demonstracao_indisponivel_com_plano_pago"` (a demonstração é só para quem ainda não paga: período **pago** — plataforma ou manual — não cancelado e vigente em qualquer módulo bloqueia; plano vencido ou cancelado não); `403` se a academia não está aprovada |

### 29.7 Credenciais na demonstração

Enquanto a academia está em demonstração, a conta de **secretário** e a de **professor** podem ser criadas, mas a demonstração não emite SMS por conta do Spuri: `POST /academia/secretarios` e `POST /academia/professores` passam a **exigir `email`** (`400` sem ele, antes de gravar) e enviam o código e um link de ativação **por e-mail** (`credenciais.canal = "email"`, §3.3). Fora da demonstração o professor recebe por SMS.

### 29.8 Preços (só FPP)

| Rota | O que faz |
| --- | --- |
| `GET /admin/modulos/precos` | Os 10 preços editáveis: `chave`, `modulo`, `descricao`, `valor`, `versao`, `atualizado_em` |
| `GET /admin/modulos/precos/:chave/versoes?limit=&offset=` | Histórico do preço, da versão mais nova à mais antiga: `valor_anterior`, `valor_novo`, `motivo`, `alterado_por`, `alterado_por_nome`, `criado_em`. Nunca é apagado |
| `POST /admin/modulos/precos/alteracoes` | Pede a alteração: `{ "chave", "valor", "motivo" }`. Valida (validador monetário único: positivo, até 2 casas, no máximo `999999999999.99`; motivo obrigatório, até 500 caracteres; valor diferente do atual) e envia um **código de 6 dígitos por e-mail** ao FPP. O preço **não muda** ainda. Resposta: `alteracao_id`, `valor_anterior`, `valor_novo`, `email_mascarado`, `expira_em_segundos`, `reenvio_em_segundos`. `403` se o e-mail do administrador não está verificado |
| `POST /admin/modulos/precos/alteracoes/:id/confirmar` | `{ "codigo" }`. Com o código certo cria a nova versão e atualiza o preço, na mesma transação da auditoria (`auditoria_crud`, entidade `ModuloPreco`). Só então saem os avisos. Erros do código: os mesmos da verificação em duas etapas (400/429). `404` se o pedido já foi concluído ou é de outro administrador; `409` com `code: "preco_mudou"` se o preço mudou depois do pedido |
| `GET /admin/academias/:codigo/modulos` | Limite, estudantes ativos, demonstração, estados e períodos de qualquer academia |

Chaves: `gestao_academica.fixo_ate_1000`, `gestao_academica.por_estudante`, `financas.por_estudante`, `servicos.por_estudante`, `facturacao.por_estudante` (nasce com 10 Kz no arranque do servidor; as antigas `facturacao.mensal|trimestral|semestral|anual` ficam no banco como histórico), `comunicacao.sms.basico|start|pro|pro_max|ultra`.

**Avisos por e-mail** (um por alteração e por destinatário, de melhor esforço): os **outros FPP** recebem o aviso **com o nome de quem alterou**; as **academias com o módulo contratado** (período pago em curso, e-mail verificado) recebem o aviso **sem** dizer quem alterou. O preço novo vale só para quem ainda não contratou: o período em curso mantém o preço contratado, inclusive no excedente.

### 29.9 Eventos e tabelas

- Períodos e excedentes são **event sourcing** (agregado `Financeiro`): eventos `ModuloPeriodoAtivado`, `ModuloExcedenteAplicado` e `ModuloPeriodoCancelado`, projetados em `modulos_periodos` e `modulos_excedentes` e reconstruídos pela `FinanceiroProjection`. A ativação é **idempotente** (a mesma chave de pagamento não soma o prazo duas vezes).
- Preços, versões, alteração pendente e reservas de vaga são **CRUD** (`modulos_precos`, `modulos_precos_versoes`, `modulos_precos_alteracoes`, `cadastro_vagas_reservas`).
- O **pedido** de contratação ou de excedente é **CRUD** (`modulos_pedidos`, migration 151), com auditoria na mesma transação (`auditoria_crud`, entidade `ModuloPedido`; ações `ModuloPedidoCriado`, `ModuloPedidoCobrancaEmitida`, `ModuloPedidoAplicado`, `ModuloPedidoCancelado` e `ModuloPedidoEncerrado`). O dinheiro e os seus efeitos continuam no ledger: a cobrança é do agregado `Financeiro` (contexto `spuri`) e o período ativado ou o excedente aplicado são os eventos `ModuloPeriodoAtivado` e `ModuloExcedenteAplicado`.

### 29.10 Contratação paga e excedente (Parte 10)

A academia **paga o Spuri**. A cobrança nasce no contexto `spuri`, no **provedor ativo do Spuri** (credenciais que o FPP configura em `/financeiro/credenciais`), com os métodos `REF`, `GPO` e `GPO_QR` que esse provedor aceitar. Todas as rotas abaixo são **reservadas à academia** (o secretário recebe `403`) e **isentas** do bloqueio por módulo: a academia sempre entra para pagar.

| Rota | O que faz |
| --- | --- |
| `GET /academia/modulos/pagamento` | O que a academia pode usar para pagar: `data.configurado`, `data.provedor` e `data.metodos` (ordenados). Sem provedor do Spuri configurado, `configurado: false` e `metodos: []` |
| `POST /academia/modulos/contratacoes` | `{ "modulo", "plano", "limite", "metodo", "telefone" }`. Cria o pedido **ao preço vigente** (congelado nele) e emite a cobrança pelo `total_a_pagar` (plano mais diferenças de cobertura). `limite` é obrigatório na Gestão Acadêmica e **recusado** (`400`) nos outros módulos; `telefone` só é exigido no `GPO`. `201` com o pedido e como pagar; `200` com `reaproveitado: true` se o mesmo pedido já estava aberto; `409 gestao_academica_obrigatoria` |
| `POST /academia/modulos/excedente` | `{ "quantidade", "limite_atual", "metodo", "telefone" }`. Com valor a pagar: cobrança **única**, `201` ou `200` (`reaproveitado`) como acima. **Sem valor a pagar:** `200` com `sem_pagamento: true` e `data` (a cotação): o limite já subiu, sem pedido; `limite_atual` é **obrigatório** neste caso. `limite_atual` diferente do limite em vigor dá `409 limite_mudou` (repetir o envio não soma duas vezes) |
| `GET /academia/modulos/pedidos?limit=&offset=` | Pedidos da academia, do mais recente ao mais antigo: `data`, `total`, `limit`, `offset` (limite máximo 50) |
| `GET /academia/modulos/pedidos/:id?atualizar=true` | Um pedido. Com `atualizar=true` pergunta ao provedor o estado da cobrança (o mesmo caminho do webhook) e aplica o pagamento se já foi confirmado. `404` se o pedido não existe ou é de outra academia |
| `POST /academia/modulos/pedidos/:id/cancelar` | `{ "motivo" }` opcional (até 300 caracteres). Fecha a cobrança aberta e libera o módulo para um pedido novo. Idempotente. `409` com `code: "pedido_ja_pago"` se já foi pago ou tem pagamento em andamento |

**Pagamento por referência** (8.3.0): em `data.pagamento`, `referencia` e `referencia_situacao` seguem a seção 19.32.

**Pedido** (`data`): `id`, `tipo` (`contratacao` ou `excedente`), `modulo`, `plano`, `limite` (contratação), `quantidade` (excedente), `valor`, `metodo`, `estado`, `criado_em`, `aplicado_em`, `cancelado_em`, `encerrado_motivo`, `cotacao` (congelada na criação), `resultado` (depois de aplicado) e `pagamento` (`cobranca_id`, `provedor`, `status`, `metodo`, `merchant_transaction_id`, `qr_code` no `GPO_QR`, `response` do provedor com a referência e `mensagem` quando falhou).

**Estados:** `aguardando_pagamento`, `confirmando` (pago, ativação em curso: repetir a leitura aplica), `pago`, `cancelado`, `expirado` e `falhou`. O estado é derivado da cobrança e nunca gravado à parte.

**Regras:**

- O módulo **só ativa com o pagamento confirmado** (webhook, consulta ou reconciliação, o mesmo gancho dos outros pagamentos). A resposta de `POST` nunca ativa nada. O preço do pedido é o da criação: se o FPP muda o preço depois, o pedido paga o que foi cotado.
- **Uma cobrança aberta por academia e módulo** (e uma para o excedente). O mesmo pedido enquanto a cobrança está aberta devolve o existente; um pedido **diferente** (plano, limite, método ou quantidade) recebe `409` com `code: "pedido_pendente"` e `data` com o pedido aberto, para a tela oferecer pagar ou cancelar. Se a cobrança aberta já expirou, falhou ou foi cancelada, o pedido é encerrado e o novo nasce.
- **Renovação**: pagar com período pago em curso **soma** o prazo ao fim atual e o limite novo vale para o período novo. A demonstração do módulo é substituída pelo período pago. A ativação é idempotente pelo id da cobrança: repetir o webhook, a consulta ou a reconciliação não soma o prazo duas vezes.
- **Pedidos que se atravessam:** não coexistem um pedido por pagar de um módulo complementar e um que eleve o limite acima do que ele cobre (excedente ou Gestão maior): o segundo recebe `409 pedido_pendente` com o primeiro. Uma renovação da Gestão por pagar e um excedente também não coexistem, em nenhum dos sentidos.
- **Diferenças de cobertura:** aplicam-se antes da Gestão Acadêmica, de modo que uma falha a meio nunca deixa um módulo a cobrir menos; a repetição conclui sem somar duas vezes. O `resultado` lista `linhas_aplicadas` e `linhas_sem_periodo`.
- **Excedente**: o limite só sobe **depois do pagamento completo** (salvo aumento de 0 Kz) e só nos períodos da cotação. Um módulo cujo período acabou entre o pedido e o pagamento não recebe o limite e fica em `resultado.linhas_sem_periodo` (o dinheiro entrou; o FPP trata). Sem Gestão Acadêmica paga em curso o pedido falha com `409` e `code: "sem_gestao_em_curso"`.
- **Pagamento depois de a cobrança expirar** ativa mesmo assim (a consulta promove a cobrança para paga). **Pagamento depois de a academia cancelar** o pedido não ativa nada: o núcleo financeiro regista o conflito para o FPP.
- Valor confirmado que não bate com o do pedido não ativa nada (o núcleo financeiro também não quita a cobrança).

**Erros:** `400` método fora de `REF`/`GPO`/`GPO_QR`, `GPO` sem telefone, limite inválido ou menor que os estudantes ativos, plano gratuito, quantidade inválida e `code: "metodo_indisponivel"` (o provedor não aceita o método); `404` módulo, plano ou pedido desconhecido; `409` `pedido_pendente`, `pedido_ja_pago`, `sem_gestao_em_curso`, `gestao_academica_obrigatoria`, `limite_mudou`; `503` com `code: "pagamento_indisponivel"` (sem provedor do Spuri configurado ou provedor fora do ar).

**Cobrança:** o payload da cobrança do Spuri ganha `academia_pagadora` (código da academia) e `modulo_pedido_id`. Esses campos só o servidor preenche; `POST /financeiro/cobrancas` não os aceita. O FPP vê estas cobranças na lista do contexto `spuri` (seção 19).

### 29.11 Pagamento manual de cobranças do Spuri (Parte 11)

Só o **FPP**. O FPP marca como paga, fora do sistema, a cobrança de um pedido de módulo ou de excedente, ou **atribui um módulo** que a academia pagou por fora. Rotas de admin, isentas do bloqueio por módulo e sempre em dois passos: **pedir o código** (nada muda) e **confirmar o código** (finalidade `pagamento_manual`, enviado ao e-mail verificado do próprio FPP, 6 dígitos, validade de 10 minutos; um pedido novo substitui o pendente do mesmo administrador).

| Rota | O que faz |
| --- | --- |
| `GET /admin/modulos/pagamentos-manuais/pedidos?codigo_academia=&limite=` | Pedidos de qualquer academia (mais recentes primeiro, até 200): o pedido (seção 29.10) mais `codigo_academia`, `marcavel_manualmente`, `pagamento_manual` e `pago_em_duplicidade` |
| `POST /admin/modulos/pagamentos-manuais/solicitacoes` | Valida e envia o código. Resposta: `data.solicitacao_id`, `data.previa`, `data.email_mascarado`, `data.expira_em_segundos`, `data.reenvio_em_segundos` |
| `POST /admin/modulos/pagamentos-manuais/solicitacoes/:id/confirmar` | `{ "codigo" }`. Executa. Resposta: `data.tipo`, `data.codigo_academia`, `data.pedido` e `data.ja_confirmada` |

**Solicitação, tipo `cobranca`:** `{ "tipo": "cobranca", "pedido_id" }` + os dados da marcação (seção 19, Pagamento fora da plataforma: `motivo` obrigatório, `forma_pagamento`, `referencia_externa`, `data_pagamento`, `valor`). Aceita a cobrança do pedido **pendente, expirada ou falhada**; recusa pedido já pago, cancelado ou sem cobrança (`409 pedido_nao_marcavel`).

**Solicitação, tipo `atribuicao`:** `{ "tipo": "atribuicao", "codigo_academia", "modulo", "plano", "limite", "data_inicio" }` + os dados da marcação. O servidor cota ao **preço vigente** (congelado na solicitação), exige academia **ativa** e plano pago. `limite` só na `gestao_academica` (não menor que os estudantes ativos; nos outros dá `400`). Os complementares exigem Gestão Acadêmica paga em curso (`409 gestao_academica_obrigatoria`, conferido no pedido e na confirmação). `data.previa.valor` é o total, com as `diferencas` de cobertura. `data_inicio` (`AAAA-MM-DD`) é opcional: **não futura**, no máximo **30 dias** atrás e dentro do prazo do plano; só vale **sem período pago em curso** (`409 periodo_pago_em_curso`; uma renovação soma sempre ao fim atual). Uma academia com pedido em aberto para o módulo recebe `409 pedido_aberto_do_modulo` (marque essa cobrança em vez de atribuir). Os pacotes de SMS ficam para a Parte do módulo Comunicação.

**O que a confirmação faz:**

- `cobranca`: marca a cobrança como paga (mesma lógica da seção 19: consulta o provedor, fecha a referência quando ele permite, regista a duplicidade se pagar depois) e aplica o pedido.
- `atribuicao`: cria o pedido (`metodo: "MANUAL"`) e a cobrança **já paga**, sem provedor e sem emitir nada, no contexto `spuri`, e aplica o pedido. A cobrança só nasce na confirmação, para nunca sobrar uma cobrança pendente sem dono.
- O módulo (ou o limite do excedente) é ativado pelo **mesmo gancho** do pagamento confirmado pelo provedor, só que com `origem: "manual"` e o administrador como autor do período.
- **Idempotente**: repetir a confirmação devolve `ja_confirmada: true`, sem novo código e sem somar o prazo outra vez.

**Auditoria:** `auditoria_crud`, entidade `ModuloPagamentoManual` (`PagamentoManualSolicitado` e `PagamentoManualConfirmado`, com o motivo) e `ModuloPedido` (`ModuloPedidoCriadoManualmente`). Tabela CRUD `modulos_pagamentos_manuais` (migration 152). O pedido ganha `inicio_manual` e o método `MANUAL`.

**Erros:** `400` motivo, forma, datas ou valor inválidos, código errado ou expirado, `data_inicio` inválida; `403` quem não é FPP e e-mail não verificado; `404` pedido, academia, módulo, plano ou solicitação desconhecidos (ou de outro administrador); `409` `pedido_nao_marcavel`, `pedido_aberto_do_modulo`, `gestao_academica_obrigatoria`, `pedido_pendente`, `periodo_pago_em_curso`, `pagamento_existente`; `503` `pagamento_indisponivel`.


## 30. Facturação (Ulemo) (Parte 12)

O **Ulemo** é o provedor de **facturas e recibos** (não de pagamento: o dinheiro continua no provedor de pagamento e no ledger). Documentos: **FR** (factura/recibo), **FT** (factura), **RC** (recibo de uma factura) e **NC** (nota de crédito). O sistema guarda número, estado, valor e cliente, guarda o PDF no Mega e envia o comprovativo por e-mail. Documento emitido **nunca é editado nem apagado**: corrigir é emitir uma nota de crédito.

### 30.1 Quem emite e para quem

| Emissor | Emite para | Quando | Credenciais Ulemo |
| --- | --- | --- | --- |
| **Spuri** (`emissor_tipo: "spuri"`) | a academia que pagou (cliente com o NIF da academia) | pagamento confirmado de uma cobrança do Spuri (módulos, excedente) | configuradas pelo FPP em `/admin/facturacao/credenciais` |
| **Academia** (`emissor_tipo: "academia"`) | o estudante, ou o encarregado no nível escolar | pagamento confirmado de uma cobrança da academia (propina, serviço extra, avulsa), inclusive **marcado como pago fora da plataforma** | configuradas pela academia em `/facturacao/credenciais` |

A emissão do Spuri **não depende** de módulo. A da academia exige o módulo **Facturação** ativo (seção 29); consultar e baixar o que já foi emitido continua com o módulo inativo.

### 30.2 O comprovativo automático do pagamento

Quando um pagamento passa a **confirmado** (webhook, consulta, reconciliação ou marcado como pago manualmente, seção 19), os mesmos efeitos de pagamento registam **um** documento:

- **FR (factura/recibo)**, por omissão: comprovativo do pagamento imediato, emitido sem depender de nenhum outro documento;
- **RC (recibo)**, só se a cobrança já tem uma **FT** emitida por ação do emissor (assim não se factura duas vezes);
- **nada**, se a cobrança não está paga, foi **paga em duplicidade** ou com **valor divergente**, não tem valor, ou (academia) o módulo está inativo. Pagamentos feitos com o módulo inativo **nunca** geram recibo depois, ao reativar.

Garantias: **um comprovativo por cobrança** (índice único; webhook, consulta e reconciliação em simultâneo não duplicam) e **o pagamento nunca falha por causa do documento**.

Dados do documento: o valor é o pago; o artigo descreve a cobrança (propina do mês, serviço extra, módulo). Sem NIF de estudante ou encarregado no sistema, o cliente é **consumidor final** (NIF `999999999`), com o nome do pagador (o encarregado, no nível escolar) e o estudante na descrição do artigo. Pagamento manual em dinheiro vai como valor entregue em dinheiro; os restantes, como valor entregue por banco. As regras fiscais (imposto, motivo de isenção, grupo do artigo) são configuráveis por emissor (30.4); o padrão da academia é isento (`ISE`, `M11`, grupo `SE`) e o do Spuri é imposto normal (`NOR` 14 %, grupo `SG`). **Valores iniciais a confirmar com o contabilista e o suporte do Ulemo** (ver o Plano de Atualizações 1, Parte 12).

### 30.3 Estados do documento

| Estado | Significado | Sai dele |
| --- | --- | --- |
| `pendente` | será emitido; o servidor tenta com recuo (1 min, 5 min, 15 min, 1 h, 3 h, 6 h; erro de chaves ou licença espera pelo menos 1 h; desiste ao fim de 12 tentativas) | emitido, falhou, incerto |
| `emitindo` | pedido em curso no Ulemo | emitido, pendente, falhou, incerto |
| `emitido` | emitido (tem `numero`); **imutável** | nunca |
| `falhou` | o Ulemo recusou o conteúdo, ou desistiu-se das tentativas; **não repete sozinho** | `POST .../emitir` depois de corrigir |
| `incerto` | o pedido pode ter sido processado (tempo esgotado, ligação cortada, erro 500): **nunca se reenvia às cegas**; o servidor consulta a listagem do Ulemo, e se há **exatamente um** documento igual (tipo, valor, NIF, dia) ainda não ligado a outro documento nosso, adota-o; se não há nenhum passados 3 minutos, volta a `pendente`; se há vários, fica `incerto` para decisão humana | emitido, pendente |
| `sem_credenciais` | o emissor não tem credenciais válidas **para o ambiente atual** (chaves de teste nunca valem em produção) | ver 30.4 |

Cópia de segurança (`backup_estado`): `na`, `pendente`, `guardado`, `falhou`. E-mail (`email_estado`): `pendente`, `enviado`, `falhou`, `sem_email_verificado`.

### 30.4 Configuração do emissor

**`GET /facturacao/configuracao`** (academia; `financeiro.ver`) · **`GET /admin/facturacao/configuracao`** (FPP, emissor Spuri) → `{ "emissor": { ... } }`:

```json
{
  "emissor": {
    "contexto_tipo": "academia",
    "codigo_academia": "ABC12345",
    "modo_sem_credenciais": "manual",
    "imposto_codigo": "ISE",
    "motivo_isencao": "M11",
    "grupo_artigo": "SE",
    "credenciais_configuradas": true,
    "credenciais_validas": true,
    "ambiente": "production",
    "chave_distribuidor": "****a1b2",
    "chave_comerciante": "****c3d4",
    "numero_estabelecimento": "SEDE",
    "id_utilizador": 0,
    "atualizado_em": "2026-12-10T10:00:00Z"
  }
}
```

As chaves **nunca** são devolvidas, só a ponta mascarada. `credenciais_validas` é `false` quando foram guardadas noutro ambiente (por exemplo, de teste, com o servidor em produção).

**`PUT /facturacao/configuracao`** · **`PUT /admin/facturacao/configuracao`** — reservadas à conta da academia (o secretário não altera) e ao FPP:

| Campo | Regra |
| --- | --- |
| `modo_sem_credenciais` | `manual` (padrão) ou `automatico`. **Manual:** sem credenciais, o documento do pagamento fica `sem_credenciais` e o emissor o emite por ação própria (`POST .../emitir`). **Automático:** o documento fica à espera e é emitido sozinho quando as credenciais forem configuradas. |
| `imposto_codigo` | `ISE`, `NOR`, `INT` ou `RED` |
| `motivo_isencao` | obrigatório com `ISE` (código da lista do Ulemo, ex.: `M11`); proibido nos outros |
| `grupo_artigo` | sigla do Ulemo (`SE`, `SG`, `SS`, ...) |

**`PUT /facturacao/credenciais`** · **`PUT /admin/facturacao/credenciais`** — corpo `{ "chave_distribuidor", "chave_comerciante", "numero_estabelecimento" (padrão "SEDE"), "id_utilizador" (padrão 0) }`. As chaves são **validadas no próprio Ulemo** (uma consulta de leitura) antes de guardadas, e guardadas **cifradas**, amarradas ao emissor e ao campo; `422` se o Ulemo as recusa, `503` se o Ulemo não responde (nada é guardado). **`DELETE .../credenciais`** apaga as chaves (o histórico de documentos fica). A auditoria (`FacturacaoCredenciaisConfiguradas`, `...Substituidas`, `...Removidas`, `FacturacaoConfiguracaoAlterada`) guarda só a ponta das chaves.

### 30.5 Documentos

**`GET /facturacao/documentos`** (academia; `financeiro.ver`) · **`GET /admin/facturacao/documentos`** (FPP). Filtros: `tipo` (`FT`, `FR`, `RC`, `NC`), `estado`, `cobranca_id`, `backup_estado`, `codigo_academia` (**só FPP**), `limite` (1 a 100, padrão 25), `deslocamento`. Resposta `{ "documentos": [...], "total": n }`. A academia vê o que é **dela** (emitido por ela ou pelo Spuri para ela); o FPP vê o que o Spuri emitiu.

Cada documento: `id`, `emissor_tipo`, `codigo_academia`, `tipo`, `origem` (`pagamento` ou `acao`), `cobranca_id`, `documento_origem_id`, `estado`, `referencia_interna`, `valor`, `cliente_nome`, `cliente_nif`, `descricao`, `motivo_nc`, `causa_nc`, `numero`, `estado_fiscal`, `ambiente`, `emitido_em`, `tentativas`, `proxima_tentativa`, `ultimo_erro`, `backup_estado`, `email_estado`, `email_destinatario` (mascarado), `criado_em`, `total_creditado` (soma das notas de crédito não falhadas).

**`GET /facturacao/documentos/:id`** → `{ "documento": {...} }`. **`GET /facturacao/documentos/:id/pdf`** → o PDF (`application/pdf`, `Content-Disposition: attachment`, `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`); vem da cópia no Mega (com o hash conferido) ou, se ainda não existir, do Ulemo. **Não há link público.** Documento de outro emissor ou academia: `404`.

**`POST /facturacao/facturas`** (`financeiro.gerir`) — `{ "cobranca_id", "data_vencimento"? (AAAA-MM-DD, padrão hoje + 30 dias, não pode estar no passado) }`. Emite uma **FT** de uma cobrança **em aberto** do emissor. `201` com o documento no estado em que ficou. `409` se a cobrança já tem factura ou faltam credenciais; `400` se está paga ou fechada; `404` se não é dele.

**`POST /facturacao/documentos/:id/emitir`** (`financeiro.gerir`) — emite agora um documento `sem_credenciais`, `falhou` ou `pendente` (depois de configurar ou corrigir). Documento `incerto`: primeiro verifica no Ulemo; se não consegue confirmar, `409` (confira no painel do Ulemo).

**`POST /facturacao/documentos/:id/notas-credito`** (**reservada à conta da academia**, FPP no Spuri) — `{ "valor", "motivo": "ANL"|"RTF", "causa" (máx. 60 caracteres) }`. Só sobre **FT ou FR emitida**; a soma das notas nunca passa do valor do original, nem em pedidos simultâneos (`400` `a soma das notas de crédito não pode passar do valor do documento original`). `201` com a nota.

### 30.6 O recibo de cada pagamento (quem pagou)

| Rota | Quem | Resposta |
| --- | --- | --- |
| `GET /facturacao/recibos/cobranca/:cobranca_id` | estudante, encarregado (como o educando), academia (dona da cobrança, ou que pagou o Spuri), secretário (`financeiro.ver`), FPP | `{ "recibo": { "disponivel", "id", "tipo", "numero", "estado", "emitido_em", "emissor" } }` |
| `GET /facturacao/recibos?cobranca_ids=a,b,c` (até 50) | os mesmos | `{ "recibos": { "<cobranca_id>": {...} } }`; cobrança que não é do leitor fica de fora |
| `GET /facturacao/recibos/cobranca/:cobranca_id/pdf` | os mesmos | o PDF (`404` enquanto não está emitido) |

`estado` para quem paga: `emitido`, `em_processamento` (a emitir, a repetir ou a verificar) ou `indisponivel`; **nunca** mostra erros internos. Cobrança de outra pessoa: `404`.

### 30.7 Facturação do Spuri (FPP)

`/admin/facturacao/configuracao` (GET e PUT), `/admin/facturacao/credenciais` (PUT e DELETE), `/admin/facturacao/documentos` (GET, `/:id`, `/:id/pdf`, `POST /:id/emitir`, `POST /:id/notas-credito`) e `POST /admin/facturacao/facturas`. Exigem o papel **FPP**; os outros administradores e as academias recebem `403`. O FPP filtra `backup_estado=falhou` para ver as cópias de segurança que não deram certo.

### 30.8 Entrega por e-mail e cópia de segurança

- **E-mail:** emitido o FR ou RC, o PDF segue em anexo para o e-mail **verificado** do pagador (regra única de contato, seção 28.7: estudante do nível escolar → encarregado; academia que paga o Spuri → a academia). Sem e-mail verificado, **não envia** e fica registado (`sem_email_verificado`). Um envio por documento e destinatário; falha repete com recuo e não afeta o documento.
- **Mega:** em segundo plano, o PDF vai para `/Facturacao/{spuri|código da academia}/{ano}/{tipo}/{id do documento}.pdf`, **uma cópia por documento**, com hash SHA-256 e estado. Falha repete com recuo e nunca atrasa a emissão; passadas 12 tentativas fica `falhou` e é registado um `[ALERTA]` no log.

### 30.9 Permissões do secretário

`financeiro.ver`: consultar configuração, documentos e recibos. `financeiro.gerir`: emitir factura e emitir/reemitir documentos. **Reservadas à conta da academia** (não delegáveis): credenciais, configuração fiscal e notas de crédito.

### 30.10 Erros

`400` dados inválidos; `403` módulo Facturação inativo (`MODULO_INATIVO`, `modulo: "facturacao"`), secretário sem permissão ou ação reservada; `404` documento ou cobrança que não é do leitor; `409` credenciais Ulemo em falta, estado que não permite a ação; `422` o Ulemo recusou as credenciais; `503` Ulemo ou banco indisponíveis.

### 30.11 Tabelas, auditoria e variáveis

Tabelas CRUD (migration 156): `facturacao_emissores` (configuração e credenciais cifradas), `facturacao_documentos` (trigger: depois de `emitido` os campos fiscais não mudam e nenhuma linha é apagada; índices únicos por cobrança e por número do emissor) e `facturacao_envios_email`. Auditoria em `auditoria_crud`, entidades `FacturacaoEmissor` e `FacturacaoDocumento`. Variável opcional `ULEMO_BASE_URL` (padrão `https://iba.ulemo.ao/api/integration/v1`). Recibos e notas de crédito só funcionam no ambiente `Production` do Ulemo, que **não tem ambiente de testes**: a primeira emissão real deve ser acompanhada.

## 31. Guia de avaliação final (ensino superior)

Tarefa 148, simplificada na Tarefa 149. Cada instituição de ensino superior anexa um **PDF** que explica como faz a avaliação final (provas parcelares, exame final, recurso, funcionamento das cadeiras). O documento é **só para leitura**: o conteúdo nunca afeta o cálculo. Qualquer administrador do Spuri pode baixá-lo. **É um arquivo por academia: um envio novo substitui o anterior** (o arquivo antigo sai do armazenamento depois da troca). `versao` é só o **contador de envios**; cada envio fica na auditoria (`GuiaAvaliacaoFinalEnviado` / `GuiaAvaliacaoFinalSubstituido`, com `antes` e `depois`). O PDF fica em `<código da academia>/Documentação formal/guia_avaliacao_final_<código>_<início do sha256>.pdf`; o caminho do storage nunca sai na API.

### 31.1 Academia (e secretário)

| Rota | Quem | O que faz |
| --- | --- | --- |
| `POST /academia/avaliacao-final/guia` | academia; secretário com `avaliacoes.configurar` | `multipart/form-data`, campo `guia` (PDF válido). `201` no primeiro envio e `200` quando substitui, com `data` (o guia atual). `400` se a academia não é do ensino superior ou o arquivo não é PDF; `409` se o arquivo é idêntico ao atual (`sha256` igual: repetir não substitui). Exige a Gestão Acadêmica ativa |
| `GET /academia/avaliacao-final/guia` | academia; secretário com `avaliacoes.ver` | `data`: `aplicavel` (`false` para escola), `atual` (ou `null`) e `versoes` (só por compatibilidade: no máximo o guia atual) |
| `GET /academia/avaliacao-final/guia/download[?versao=N]` | idem | O PDF atual. `?versao=N` só aceita o número do envio atual; envios antigos já não existem (`404`) |

Guia: `{ id, codigo_academia, versao, nome_arquivo, tamanho_bytes, sha256, enviado_por_id, enviado_por_tipo, enviado_em }`.

### 31.2 Administradores (qualquer papel)

| Rota | O que faz |
| --- | --- |
| `GET /dominis/avaliacao-final/guias[?codigo_academia=]` | `data`: o guia de cada academia, com `nome_academia` (`total_versoes` é sempre `1`), por ordem de nome. `total` |
| `GET /dominis/avaliacao-final/guias/:codigo_academia/download` | O PDF. `404` se não existe |

### 31.3 Guia de configuração

O guia tem página própria e **já não é passo** do Guia de Configuração. `GET /academia/configuracao-status` devolve, para escolas e superior, o passo opcional `steps["limite-faltas"] = { completed, opcional: true }` (`completed` quando há limite de faltas definido); ele não bloqueia outros passos.

### 31.4 Tabela

`guias_avaliacao_final` (migration 157; a 158 passou a `UNIQUE (codigo_academia)`, tabela CRUD com auditoria na mesma transação). O envio acontece sob trava por academia (`pg_advisory_xact_lock`): dois envios simultâneos nunca geram duas linhas.

## 32. Credenciais pendentes da demonstração

Tarefa 148. Na demonstração gratuita da Gestão Acadêmica o cadastro de **estudantes** e de **encarregados** funciona (até **500** estudantes), mas o Spuri não emite SMS por conta própria. A resposta do cadastro traz `credenciais: { canal: "sms", enviada: false, motivo: "demonstracao_credenciais_pendentes" }` (e o mesmo em `encarregado.credenciais`, quando a conta do encarregado é nova) e cada conta fica com uma **pendência** em `credenciais_envio_pendente` (sem senha nem código de acesso: regra 19). Depois de **pagar a Gestão Acadêmica**, a academia envia as credenciais:

| Rota | Quem | O que faz |
| --- | --- | --- |
| `GET /academia/credenciais-pendentes` | academia; secretário com `estudantes.ver` | **Com ou sem o módulo pago.** `data`: `total`, `itens` (`id`, `tipo` `estudante`\|`encarregado`, `conta_id`, `codigo`, `nome`, `criado_em`), `em_demonstracao`, `demonstracao_fim`, `gestao_ativa`, `modulo_gestao_pago`, `pode_enviar`, `envio_bloqueado`, `limite_demonstracao`, `mensagem_demonstracao` |
| `POST /academia/credenciais-pendentes/enviar` | academia; secretário com `estudantes.credenciais` | Corpo opcional `{ "ids": [...] }` (sem ele, todas). Na demonstração: `403` `recurso_indisponivel` (`recurso: envio_credenciais_estudantes`). `200` com `data`: `enviadas`, `falhas`, `itens` (`resultado`: `enviada`, `falha` ou `conta_indisponivel`) |

- **Senha nova:** a senha do cadastro nunca foi entregue, então cada conta recebe uma senha temporária **nova** (a regra de troca no primeiro acesso continua). O SMS vai para o telefone certo pela regra única de contato: no nível escolar, o do **encarregado** (a conta do encarregado primeiro, depois a de cada estudante, em mensagens separadas).
- **Falha de envio:** a pendência continua aberta e um novo envio tenta de novo. Conta ainda fora da projeção (assíncrona) também continua pendente. Conta excluída ou de outra academia fecha a pendência com `conta_indisponivel`.
- **Sem duplicar:** cada pendência é reservada de forma atómica antes do envio; dois envios ao mesmo tempo, ou repetir, nunca mandam o SMS duas vezes. Uma reserva presa há mais de 10 minutos (processo que caiu) volta a ser elegível.
- `PUT /academia/estudante/:codigo/encarregado` também deixa a credencial do encarregado **novo** pendente na demonstração.

## 33. Professores por disciplina e gestão de turma

Tarefa 149. O que o professor **pode** lecionar é a **disciplina**: uma **matéria** num **ano acadêmico**. O curso vem da própria matéria (no médio e no superior a matéria pertence a um curso e tem um ano só; no fundamental a matéria tem vários anos e o professor escolhe em quais leciona). O vínculo com a **turma** é outra coisa e é feito na **gestão de turma** (e, no futuro, junto da gestão de horários): só pode ser escolhido o professor que tem a disciplina (a matéria no ano acadêmico da turma).

### 33.1 Disciplinas

`disciplinas: [{ "materia_id": "uuid", "ano_academico": "1_ano_fundamental" }]` no `POST /academia/professores` (**obrigatório: ao menos uma**, sem repetidas; vazio dá `400`) e depois:

| Rota | Permissão | O que faz |
| --- | --- | --- |
| `POST /academia/professores/:id/disciplinas` | `professores.gerir` | `{ materia_id, ano_academico }`. `201` com o `id`. `400` matéria inexistente, de outra academia, inativa ou que não oferece o ano; `409` professor já tem esta disciplina |
| `DELETE /academia/professores/:id/disciplinas/:disciplina_id` | `professores.gerir` | Retira a disciplina (histórico preservado: `removido_em`). `409` enquanto o professor ainda leciona a matéria naquele ano em alguma turma (a mensagem lista as turmas): troque antes o professor da turma |

`GET /academia/professores` e `GET /academia/professores/:id` trazem `disciplinas`. Eliminar o professor encerra as suas disciplinas e vínculos.

### 33.2 Professor da turma

| Rota | Permissão | O que faz |
| --- | --- | --- |
| `GET /academia/turma/:codigo/professores` | `professores.ver` | `data.turma` e `data.materias`: cada matéria **da turma** (mesmo nível, oferecida no ano da turma e do mesmo curso, ativa) com o `professor` atual (ou `null`) e os `candidatos` (professores ativos que têm a disciplina). Grupos do 4º ano médio: `400` |
| `PUT /academia/turma/:codigo/professores/:materia_id` | `professores.gerir` | `{ "professor_id": "uuid" }` escolhe ou **troca** o professor (`201` na primeira escolha, `200` na troca); `{ "professor_id": null }` tira o professor (`200`). `400` professor sem a disciplina, turma inativa ou matéria que não é da turma; `404` turma de outra academia ou professor inativo/de outra academia |

Um professor por turma + matéria. A troca retira o vínculo do professor antigo e cria o do novo (se a segunda gravação falha, o vínculo volta ao antigo). O professor antigo perde o acesso à turma. As rotas `POST /academia/professores/:id/vinculos` e `PUT /academia/vinculos-professor/:vinculo_id/reatribuir` **foram removidas**; `DELETE /academia/professores/:id/vinculos/:vinculo_id` continua.

---

## 34. Documento de identificação e encarregados (Plano 2, Partes 9 e 15)

### 34.1 Regras do documento

- Cada pessoa usa **BI ou passaporte**, nunca os dois. O passaporte tem 6 a 9 letras ou números (campo da zona de leitura ótica, ICAO 9303); espaços e hífens digitados são retirados.
- O documento do **estudante** é estado do ledger (`bilhete_identidade`/`passaporte` + `bi_estudante`/`passaporte_estudante`). O do **encarregado** pertence à conta dele, uma vez só, com auditoria em `auditoria_crud` (`EncarregadoDocumentoDefinido`). O arquivo anterior não é apagado.
- O encarregado existente é achado pelo documento, telefone ou e-mail. Um número diferente do guardado recebe `409`, nunca sobrescreve.
- No cadastro em lote sem PDFs o número fica na conta como **incompleto** e o estudante fica `pendente_documentos`, com `documento_encarregado` em `documentos_faltantes`. O PDF pode ser enviado em `POST /academia/estudante/:codigo/documentos` (`encarregado_bilhete_identidade` ou `encarregado_passaporte` + arquivo) ou na conta; quem não tiver outra pendência é ativado.
- **Quem altera:** só o próprio encarregado. A academia consulta e, no cadastro do estudante ou ao completar documentos, apenas **preenche o que a conta ainda não tem**; número ou PDF já guardados nunca são substituídos por ela.

### 34.2 Configuração da academia

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /academia/configuracao/passaporte` | academia; secretário com `estudantes.ver` | `{ "aceita_passaporte": true }` (padrão) |
| `PUT /academia/configuracao/passaporte` | só a academia | `{ "aceita_passaporte": false }`. Não invalida cadastros feitos; recusa novos e edições que passem a usar passaporte |

### 34.3 Página de encarregados

| Rota | Quem | Observações |
| --- | --- | --- |
| `GET /academia/encarregados?busca=&vinculo=atuais\|anteriores\|todos&status=&page=&limit=` | academia; secretário com `encarregados.ver` | Só encarregados ligados à academia por período de vínculo (regra 21). Itens `anterior` trazem só `codigo` e `nome` |
| `GET /academia/encarregados/:codigo` | idem | Atual: contato, documento, estado e educandos desta academia. Anterior: identificação e períodos |
| `GET /academia/encarregados/:codigo/documento` | academia **com educando atual** (`estudantes.ver`) | PDF. `403` se o vínculo terminou; `404` se nunca houve |
| `GET /dominis/encarregados?busca=&status=&academia=&documento=completo\|incompleto` | admin | |
| `GET /dominis/encarregados/:codigo` e `/documento` | admin | Todos os educandos, inclusive vínculos encerrados |
| `GET /encarregado/documento-identificacao` e `PUT` | o próprio encarregado | `PUT`: multipart `tipo` (`bi`\|`passaporte`), `numero`, `documento`. **É a única forma de alterar o documento** |

`GET /academia/encarregados/buscar` passa a aceitar `bilhete_identidade` e `passaporte` e a devolver `documento: { tipo, completo }`, sem o número. `PUT /academia/estudante/:codigo/encarregado` aceita JSON (encarregado que já tem documento) ou multipart (`encarregado_*` e o PDF).

`educandos[]` traz `turma` e `ano` nos vínculos atuais e, na visão do administrador, `nome_academia`. Lista e detalhe trazem `deve_alterar_senha` e `pode_reenviar_credenciais` (a mesma regra da rota de reenvio, incluindo a permissão do secretário).

### 34.4 Migração (`164`)

O BI que estava no estudante vai para a conta do encarregado quando há **um só** número e ele não é de outro encarregado; nos outros casos (dados de teste) a conta fica sem documento, que é pedido no próximo cadastro ou enviado pelo encarregado. A migration `166` retira as tabelas de espera das `164` e `165`. Solicitações pendentes do BI do encarregado são reprovadas no arranque.

---

## 35. Segurança da conta (Plano 1, Partes 21 e 22)

### 35.1 Confirmar a troca de contacto
`POST /me/contato/confirmar` (autenticado; conta própria). Body: `{"desafio_id":"uuid","codigo":"123456"}`. O código vale só para o novo valor pedido, é de uso único, expira e tem limite de tentativas. `200` troca e avisa o contacto antigo; `400` código/desafio inválido; `409` o contacto mudou desde o pedido ou o e-mail passou a estar em uso.

### 35.2 Verificação de telefone
- `GET /me/telefone/verificacao` → `{"telefone_mascarado":"92*****89","verificado":false,"pode_verificar":true,"disponivel":true}`.
- `POST /me/telefone/verificacao/solicitar` → `200 {"desafio_id","telefone_mascarado","expira_em_segundos","reenvio_em_segundos","message"}`; `400` sem telefone válido ou estudante do nível escolar (o contacto é o do encarregado, que verifica o seu); `409` já verificado; `429`; `503`.
- `POST /me/telefone/verificacao/confirmar` `{"desafio_id","codigo"}` → `200` marca `telefone_verificado`; `409` o número mudou ou já está verificado noutra conta.

Mudar o telefone volta a `telefone_verificado: false`.

### 35.3 Recuperação de senha por SMS (pública)
Só para contas com o **próprio telefone verificado** (estudante do superior, academia, secretário, professor, encarregado). **Administradores não** (só e-mail).
- `POST /telefone/recuperar-senha/solicitar` `{"identificador","tipo"?}` → sempre `200` com a mesma mensagem, exista a conta ou não (`503`, igual para todos, se o ambiente não envia SMS ou não há saldo).
- `POST /telefone/recuperar-senha/confirmar` `{"identificador","tipo"?,"codigo","nova_senha"}` → `200`. Toda recusa é `400 "código inválido ou expirado. Peça um novo código"`. A troca encerra as sessões como na recuperação por e-mail e o 2FA continua a ser pedido no login.

A senha nunca vai por SMS.

### 35.4 Avisos enviados (e-mail; SMS do Spuri só nesta lista)
| Evento | E-mail | SMS |
| --- | --- | --- |
| 3 2FA ativado | sim | não |
| 4 2FA desativado | sim | sempre |
| 6 senha alterada ou redefinida | sim | só sem e-mail verificado |
| 7 e-mail trocado | ao endereço **antigo** | ao telefone |
| 8 telefone trocado | ao e-mail da conta | ao número **antigo** |
| 11 administrador: role mudada, desativado, eliminado | sim | não |
| 12 e 13 academia ativada/desativada (com o motivo) | sim | sempre |

Em estudantes do nível escolar os eventos 3, 4 e 6 vão ao contacto do **encarregado**; 7 e 8 vão aos contactos antigos da própria conta. A falha de um aviso nunca desfaz a alteração. SMS só sai em produção.

### 35.5 Limites de pedidos (`429`, com `Retry-After`)
- Por origem: `/login` (rajada 60, depois 1 por segundo), códigos do 2FA no login, verificação de e-mail, redefinição por token e os dois pedidos de recuperação (rajada 10, depois 1 a cada 30 s).
- Login: 10 falhas em 15 minutos por conta e origem (100 por conta, de qualquer origem).
- Recuperação por e-mail: no máximo 3 links por conta por hora (a resposta não muda).
- Códigos por SMS e por e-mail: 60 s entre envios e 5 não usados por hora.

---

## 36. Notificações académicas, financeiras e de serviços (Plano 1, Partes 24 e 25)

Sem rotas novas: os avisos saem sozinhos. A tarefa de cada aviso é gravada na mesma transação do facto e executada em segundo plano; repetir o facto não duplica a mensagem. E-mail só para contacto **verificado**; no nível escolar o destinatário é o encarregado. O histórico está em `GET /comunicacao/mensagens`.

| Evento | Quando | E-mail | SMS da academia |
| --- | --- | --- | --- |
| 21, 22, 23 notas e faltas (lançadas, corrigidas, removidas) | **um só resumo, sexta às 18h de Luanda, só se houve registos na semana** | estudante | **nunca** |
| 24 limite de faltas | ao atingir e ao ultrapassar (um de cada por disciplina, período e ano) | estudante | nunca |
| 25 avaliação final ou recálculo | na hora | estudante | configurável |
| 26 ano letivo finalizado | na hora | academia | não |
| 27 interrupção, desvinculação, reintegração ou recusa | na hora | estudante | configurável |
| 28 pedido de situação ou de dados / de NIF | na hora | academia / administradores | não |
| 29 decisão sobre dados / NIF | na hora | estudante / academia | não |
| 30 pagamento confirmado | o e-mail é o recibo da Facturação (§30) | — | configurável |
| 31 pagamento manual registado | na hora | pagador | configurável |
| 32 cobrança falhou, expirou ou foi cancelada | na hora (não na troca de provedor) | pagador | configurável |
| 33 referência (REF) criada | quando a referência existe | pagador | não |
| 35 mensalidade anulada ou reativada | junta os meses da mesma ação | estudante | não |
| 36 pagamento depois do cancelamento | na hora | academia e administradores | não |
| 37 credenciais ou segredo do webhook alterados | na hora | academia | não |
| 38 pedido de serviço | resumo às 18h | academia | não |
| 39 e 40 decisão do pedido e adesão ao serviço | na hora | estudante | 39 configurável |

O e-mail com o **recibo e a factura** juntos entra com a Parte 19 do Plano de Atualizações 2.

### 36.1 Aviso de compra aos administradores (evento 44, Plano 2, Parte 25)

Sai quando uma **cobrança do Spuri** fica paga (nunca na criação): contratação de módulo, excedente ou pacote de SMS, pelo webhook, pela consulta, pela reconciliação ou marcada à mão pelo FPP. Vai **só por e-mail** a **todos os administradores ativos com e-mail verificado**, **uma vez por cobrança e destinatário**. Traz o nome e o código da academia, o que foi comprado, o valor, o método, a data, o número da cobrança (`merchant_transaction_id`), quem registou (só no pagamento manual) e um botão para o painel (`{FRONTEND_URL}/modulos/pagamentos-manuais` para o FPP, `{FRONTEND_URL}/modulos` para os demais). Não vai referência, telefone, motivo nem outro dado de pagamento. Pagamento com valor divergente não conta como pago. Fica no histórico (`GET /comunicacao/mensagens`, `evento` 44), sem `codigo_academia`.

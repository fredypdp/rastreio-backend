# Ulemo - Integra Bwé APIs (IBA) — Documentação

> Fonte: https://app.api-facil.dev/tonibart/ulemo-integra-bwe-apis
> Publicada por Tonibart através de www.api-facil.dev
> Transcrito da página acima. Os exemplos incluem o pedido em cURL e a resposta visível na cópia usada; as versões em JavaScript, PHP e Python e as respostas alternativas (separadores ocultos) não constam dessa cópia.

- **Versão actual:** 1.0.0
- **Última actualização:** 30/12/2026
- **Autor:** Tonibart

API de facturação electrónica certificada pela AGT, para Distribuidores do Ulemo.

---

## Índice

1. Visão geral
2. Autenticação (2.1. Cabeçalho)
3. Dados constantes (3.1 a 3.8)
4. Comerciantes (4.1 a 4.6)
5. Estabelecimentos (5.1 a 5.5)
6. Utilizadores (6.1 a 6.5)
7. Documentos (7.1 a 7.6)
8. Erros & soluções

---

## 1. Visão geral

O **IBA — Integra Bwé APIs** é o plano de licença do **Ulemo**, o sistema de gestão e facturação electrónica **certificado pela AGT**, para Distribuidores. Com ele, integra a facturação certificada no seu próprio software, gere várias contas de comerciantes num só plano e revende o serviço com a sua marca.

Esta documentação acompanha toda a integração: criar e editar comerciantes, renovar licenças, configurar as chaves de facturação electrónica, gerir estabelecimentos e utilizadores, e emitir e consultar documentos.

### Uma parceria clara

| O Ulemo fornece | O Distribuidor assegura |
|---|---|
| API de facturação certificada pela AGT | Interface e módulos de gestão para os seus comerciantes |
| Emissão de documentos fiscais e não fiscais | Integração das APIs no seu software |
| Consulta de documentos emitidos | Criação de contas por API ou pelo painel |
| Documentação técnica e Painel do Distribuidor | Carteira carregada para os débitos automáticos |

A licença de cada comerciante é paga da **carteira do Distribuidor**, debitada automaticamente ao criar ou renovar a conta. Preços, carregamentos e condições: [Plano IBA — Integra Bwé APIs](https://ulemo.ao/parceiros/plano-iba-apis).

### Primeira factura em cinco passos

1. **Crie o comerciante** — `POST /comerciante/add`. Guarde o `id` e as chaves `apiKeyDevelopment` e `apiKeyProduction`; a **SEDE** e o utilizador **ADMIN** são criados automaticamente.
2. **Configure as chaves FE** — `POST /comerciante/configurar-chaves-fe`, com o par de chaves do Portal do Contribuinte (AGT).
3. **Emita em testes** — `POST /documento/emitir` com `Environment: Development` e a chave de testes do comerciante.
4. **Abra o PDF** — a resposta traz `link_pdf_A4`, `link_pdf_58mm` e `link_pdf_80mm`.
5. **Passe a produção** — `Environment: Production` com a chave de produção: os documentos passam a ter validade fiscal.

> **Validação de NIF — atenção!** Documentos fiscais emitidos com NIF inválido do cliente são anulados automaticamente após a validação da AGT, minutos depois da emissão. Use sempre NIFs verdadeiros ou emita para **Consumidor final** (`nome: "Consumidor final"`, `nif: "999999999"`) quando não houver certeza.

### Número do estabelecimento

O campo `numeroEstabelecimento` identifica a agência ou filial que emite o documento.

- **Uma só localização ou testes:** use `{ "numeroEstabelecimento": "SEDE" }`.
- **Mais de uma filial:** registe o estabelecimento no Portal do Contribuinte da AGT, depois no Ulemo (API ou Painel do Distribuidor), e só então use o seu número nos pedidos.

---

## 2. Autenticação

Todos os pedidos são autenticados por chaves enviadas no cabeçalho.

- **Gestão** — comerciantes, licenças, chaves de facturação electrónica, estabelecimentos e utilizadores: apenas `API-Key-Distribuidor`, que identifica o Distribuidor.
- **Documentos** — emissão e consulta: `API-Key-Distribuidor` e `API-Key-Comerciante`, que identificam o Distribuidor e o comerciante da operação, mais o ambiente em `Environment`.

> As chaves são suas e intransferíveis: guarde-as no servidor, em variáveis de ambiente, e nunca as partilhe com os comerciantes nem as inclua em aplicações móveis ou código do navegador.

### 2.1. Cabeçalho

**Endereço base**

```text
https://iba.ulemo.ao/api/integration/v1
```

**Gestão** (comerciantes, licenças, chaves FE, estabelecimentos e utilizadores)

| Cabeçalho | Valor | Descrição |
|---|---|---|
| `API-Key-Distribuidor` | `{chave_do_distribuidor}` | Chave única fornecida pela Ulemo |

Os campos seguem em **form-data** (`multipart/form-data`).

**Emissão e consulta de documentos**

| Cabeçalho | Valor | Descrição |
|---|---|---|
| `API-Key-Distribuidor` | `{chave_do_distribuidor}` | Chave única fornecida pela Ulemo |
| `API-Key-Comerciante` | `{chave_do_comerciante}` | `apiKeyDevelopment` ou `apiKeyProduction` do comerciante |
| `Environment` | `Development` ou `Production` | Define se os dados são de teste ou reais |
| `Content-Type` | `application/json` | Na emissão |

### Ambientes

Os ambientes aplicam-se apenas aos documentos; a gestão é sempre real.

| Ambiente | Finalidade | Validade dos documentos | Persistência |
|---|---|---|---|
| `Development` | Testes e integração | Sem validade fiscal ou comercial | Podem ser apagados sem aviso |
| `Production` | Operações reais | Válidos perante a AGT | Permanentes e irreversíveis |

- A chave do comerciante tem de corresponder ao ambiente: `ulemoiba_test_…` em `Development`, `ulemoiba_live_…` em `Production`.
- Os ambientes são isolados: clientes, artigos e documentos de um não aparecem no outro.
- Em `Production`, o NIF do cliente é validado junto da AGT e os documentos fiscais são submetidos automaticamente.

---

## 3. Dados constantes

Valores pré-definidos aceites nos campos da API.

### 3.1. Pacotes de licença

Pacotes para criar e renovar contas de comerciantes (`PACOTE`).

| ID | Prazo |
|---|---|
| `1` | Mensal |
| `2` | Trimestral |
| `3` | Semestral |
| `4` | Anual |

Quanto maior o prazo, menor o valor mensal. Preços em vigor no [Plano IBA](https://ulemo.ao/parceiros/plano-iba-apis) e no Painel do Distribuidor.

### 3.2. Tipos de documentos

| `tipoDoc` | Documento | Endpoint | Fiscal |
|---|---|---|---|
| `FT` | Factura | `/documento/emitir` | Sim |
| `FR` | Factura/Recibo | `/documento/emitir` | Sim |
| `FA` | Factura de Adiantamento | `/documento/emitir` | Sim |
| `AF` | Autofacturação | `/documento/emitir` | Sim |
| `PP` | Factura Pró-forma | `/documento/emitir` | Não |
| `OR` | Orçamento | `/documento/emitir` | Não |
| `RC` | Recibo | `/documento/emitir-recibo` | Sim |
| `NC` | Nota de Crédito | `/documento/emitir-nota-credito` | Sim |

### 3.3. Taxas & Imposto (IVA)

Cada artigo indica o código e a taxa do imposto, que têm de corresponder.

| `codigoImposto` | Imposto | `taxaImposto` (%) |
|---|---|---|
| `ISE` | Isento | `0` |
| `NOR` | IVA | `14` |
| `INT` | IVA | `7` |
| `RED` | IVA | `5` |

Comerciantes no **regime de exclusão** só podem usar `ISE`.

### 3.4. Isenções

Motivos de isenção para artigos com `codigoImposto: "ISE"`, indicados em `codigoMotivoIsencao`.

| Código | Motivo de isenção |
|---|---|
| `M00` | Regime transitório |
| `M02` | Transmissão de bens e serviços não sujeita |
| `M04` | IVA — Regime de não sujeição |
| `M11` | Isento ao abrigo do Artigo 12.º, alínea b) do CIVA |
| `M12` | Isento ao abrigo do Artigo 12.º, alínea c) do CIVA |
| `M13` | Isento ao abrigo do Artigo 12.º, alínea d) do CIVA |
| `M14` | Isento ao abrigo do Artigo 12.º, alínea e) do CIVA |
| `M15` | Isento ao abrigo do Artigo 12.º, alínea f) do CIVA |
| `M17` | Isento ao abrigo do Artigo 12.º, alínea h) do CIVA |
| `M18` | Isento ao abrigo do Artigo 12.º, alínea i) do CIVA |
| `M19` | Isento ao abrigo do Artigo 12.º, alínea j) do CIVA |
| `M20` | Isento ao abrigo do Artigo 12.º, alínea k) do CIVA |
| `M22` | Isento nos termos da alínea m) do nº1 do artigo 12.º do CIVA |
| `M30` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea a) do CIVA |
| `M31` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea b) do CIVA |
| `M32` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea c) do CIVA |
| `M33` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea d) do CIVA |
| `M34` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea e) do CIVA |
| `M35` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea f) do CIVA |
| `M36` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea g) do CIVA |
| `M37` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea h) do CIVA |
| `M38` | Isento ao abrigo do Artigo 15.º, n.º 1, alínea i) do CIVA |

### 3.5. Grupos de artigo

Tipo de incidência de cada artigo (`grupoArtigo`). Produtos (`tipo: "P"`) usam obrigatoriamente `TB`.

| Sigla | Tipo de incidência |
|---|---|
| `TB` | Transmissão de bens |
| `SG` | Serviço geral (outros) |
| `SE` | Prestação de serviços de educação |
| `SS` | Prestação de serviços de saúde |
| `STP` | Serviços de transporte de passageiros |
| `SR` | Serviços sujeitos a royalties |
| `SIF` | Intermediação financeira / seguros |
| `SHS` | Hotelaria e similares |
| `ST` | Telecomunicações |
| `AS` | Arrendamento e subarrendamento |
| `QT` | Quotas |
| `RD` | Repasse de despesas |

### 3.6. Tipos de descontos

Usados em `tipoDescontoGlobal` (obrigatório em todos os documentos, mesmo sem desconto) e `tipoDescontoArtigo`.

| Tipo | Descrição |
|---|---|
| `Percentagem` | Desconto em percentagem (máx. 100) |
| `Akz` | Desconto em valor (Kz), não superior ao valor da linha |

### 3.7. Motivo Nota de Crédito

Na Nota de Crédito, indique o motivo (`motivo`) e a causa em texto livre (`causa`, máx. 60 caracteres), por exemplo: "Cliente efectuou a compra por engano".

| Motivo | Descrição |
|---|---|
| `ANL` | Anulação total ou parcial da factura |
| `RTF` | Rectificação de valores ou devolução |

### 3.8. Retenção na Fonte

Taxas aceites em `infoDocument.retencaoFonte`:

| Taxa (%) | Descrição |
|---|---|
| `0` | Sem retenção |
| `6.5` | Retenção aplicável a serviços |
| `15` | Retenção aplicável a serviços |

**Regras de aplicação**

- Incide apenas sobre artigos do tipo **Serviço** (`tipo: "S"`) com `retencaoFonte: "Sujeito"`.
- Artigos com `retencaoFonte: "NA"` e produtos nunca sofrem retenção.
- Se indicar uma taxa sem nenhum serviço sujeito, o pedido é recusado: envie `0`.

---

## 4. Comerciantes

Um comerciante é a empresa ou o particular que emite documentos. Cada comerciante tem uma licença (paga da carteira do Distribuidor), um estabelecimento **SEDE**, um utilizador **ADMIN** e duas chaves de API (testes e produção).

**Regras de dados**

| Campo | Regra |
|---|---|
| `nif` | Empresa: 10 dígitos a começar por 5 (ex.: `5001234567`). Particular: 9 dígitos + 2 letras + 3 dígitos (ex.: `004567891LA042`). Único por Distribuidor. |
| `tipo` | `Empresa` ou `Particular` — tem de corresponder ao NIF |
| `telefone` | 9 dígitos, operadoras angolanas (91 a 97), sem indicativo |
| `dataNasc` | `yyyy-MM-dd`; obrigatório e maior de idade se `tipo = Particular` |

> As operações sobre comerciantes são **reais**: criar e renovar debitam a carteira do Distribuidor.

### 4.1. Criar comerciante

`POST /comerciante/add`

Cria a conta, paga a licença com a carteira e devolve as chaves do comerciante, o ID da **SEDE** e o ID do utilizador **ADMIN**.

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `nome` | texto | sim | Nome ou designação social |
| `nif` | texto | sim | NIF válido e coerente com `tipo` |
| `tipo` | texto | sim | `Empresa` ou `Particular` |
| `telefone` | texto | sim | 9 dígitos (91x a 97x) |
| `email` | texto | não | Email do comerciante |
| `endereco` | texto | não | Morada |
| `dataNasc` | data | se Particular | `yyyy-MM-dd`, maior de idade |
| `PACOTE` | inteiro | sim | `1` Mensal, `2` Trimestral, `3` Semestral, `4` Anual |
| `logoComerciante` | ficheiro | sim | Imagem do logótipo (envie sempre o campo) |

> Guarde `apiKeyDevelopment` e `apiKeyProduction`: são as chaves que vai usar no cabeçalho `API-Key-Comerciante`.

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/comerciante/add" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "nome=Empresa ABC, LDA" \
  -F "nif=5001234567" \
  -F "tipo=Empresa" \
  -F "telefone=923456789" \
  -F "email=geral@empresaabc.ao" \
  -F "endereco=Luanda, Maianga" \
  -F "PACOTE=1" \
  -F "logoComerciante=@logo.png"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Comerciante registado com êxito",
  "data": {
    "id": 12345,
    "nif": "5001234567",
    "apiKeyDevelopment": "ulemoiba_test_8f3a2e1b0uiba…",
    "apiKeyProduction": "ulemoiba_live_7d4g5h6juiba1…",
    "dataCriacao": "2026-11-25T10:15:00",
    "idEstabelecimentoSEDE": 67890,
    "idUserADMIN": 11111
  }
}
```

### 4.2. Editar comerciante

`POST /comerciante/edit`

Actualiza os dados de um comerciante com **licença activa**.

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `id` | inteiro | sim | ID do comerciante |
| `nome` | texto | sim | Nome |
| `nif` | texto | sim | NIF |
| `telefone` | texto | sim | 9 dígitos |
| `email` | texto | não | Email |
| `endereco` | texto | não | Morada |
| `dataNasc` | data | se Particular | `yyyy-MM-dd` |
| `logoComerciante` | ficheiro | sim | Novo logótipo (envie sempre o campo) |

- O `tipo` (Empresa/Particular) não pode ser alterado.
- Depois de emitir documentos, o NIF fica bloqueado e mantém-se o original.

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/comerciante/edit" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "id=12345" \
  -F "nome=Empresa ABC, LDA" \
  -F "nif=5001234567" \
  -F "telefone=923456789" \
  -F "email=financeiro@empresaabc.ao" \
  -F "endereco=Luanda, Talatona" \
  -F "logoComerciante=@logo.png"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Dados de comerciante alterados com êxito"
}
```

### 4.3. Listar Comerciantes

`GET /comerciante/list-comerciantes/{PAGE}`

Lista os comerciantes do Distribuidor, **100 por página**. A primeira página é `0`.

`data.total` indica quantos comerciantes vieram **nesta página**: se for inferior a 100, chegou à última.

```bash
curl -X GET "https://iba.ulemo.ao/api/integration/v1/comerciante/list-comerciantes/0" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Consulta realizada com sucesso",
  "data": {
    "page": 0,
    "total": 1,
    "comerciantes": [
      {
        "id": 12345,
        "nome": "Empresa ABC, LDA",
        "nif": "5001234567",
        "tipo": "Empresa",
        "telefone": "923456789",
        "dataCriacao": "2026-11-25"
      }
    ]
  }
}
```

### 4.4. Consultar por ID

`GET /comerciante/find-comerciante-by-id/{ID}`

Devolve os dados de um comerciante, o estado das chaves FE (`Activo` ou `Pendente`) e os dias de licença restantes. Requer licença activa.

```bash
curl -X GET "https://iba.ulemo.ao/api/integration/v1/comerciante/find-comerciante-by-id/12345" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Consulta realizada com sucesso",
  "data": {
    "nome": "Empresa ABC, LDA",
    "nif": "5001234567",
    "tipo": "Empresa",
    "telefone": "923456789",
    "dataCriacao": "2026-11-25T10:15:00",
    "logo": "logo-12345.png",
    "chavesFE": "Pendente",
    "diasRestantesLicenca": 30
  }
}
```

### 4.5. Renovar Licença

`POST /comerciante/renovar-licenca`

Renova a licença de um comerciante. O valor do pacote é debitado da carteira do Distribuidor.

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `ID_COMERCIANTE` | inteiro | sim | ID do comerciante |
| `PACOTE` | inteiro | sim | `1` Mensal, `2` Trimestral, `3` Semestral, `4` Anual |

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/comerciante/renovar-licenca" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "ID_COMERCIANTE=12345" \
  -F "PACOTE=4"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Licença renovada com êxito"
}
```

### 4.6. Chaves F. electrónica

`POST /comerciante/configurar-chaves-fe`

Guarda o par de chaves de **facturação electrónica** do comerciante, sem o qual não é possível emitir documentos. As chaves são obtidas no Portal do Contribuinte da AGT.

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `ID_COMERCIANTE` | inteiro | sim | ID do comerciante |
| `privada` | texto | sim | Chave privada, copiada sem alterações |
| `publica` | texto | sim | Chave pública, copiada sem alterações |

O Ulemo verifica que as duas chaves formam um par válido antes de as guardar (cifradas). Requer licença activa.

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/comerciante/configurar-chaves-fe" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "ID_COMERCIANTE=12345" \
  -F "privada=-----BEGIN PRIVATE KEY-----…" \
  -F "publica=-----BEGIN PUBLIC KEY-----…"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Chaves de facturação eletrónica configuradas com êxito"
}
```

---

## 5. Estabelecimentos

Estabelecimentos são as filiais, lojas ou postos de venda de um comerciante. Cada documento é emitido num estabelecimento, indicado pelo seu **número** em `infoDocument.numeroEstabelecimento`.

- A **SEDE** é criada automaticamente com o comerciante. Comerciantes com uma só localização usam sempre `"SEDE"`.
- Outros estabelecimentos têm de estar **previamente registados no Portal do Contribuinte da AGT**.
- O número tem até 9 caracteres, é guardado em maiúsculas e é único por comerciante; o nome também é único.
- Todas as operações exigem licença activa do comerciante e são reais.

### 5.1. Criar estabelecimento

`POST /estabelecimento/add`

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `ID_COMERCIANTE` | inteiro | sim | ID do comerciante |
| `nome` | texto | sim | Nome (único no comerciante) |
| `numero` | texto | sim | Identificador, até 9 caracteres (ex.: `LOJA01`) |
| `provincia` | texto | sim | Província |
| `municipio` | texto | sim | Município |
| `endereco` | texto | sim | Morada completa |

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/estabelecimento/add" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "ID_COMERCIANTE=12345" \
  -F "nome=Loja Talatona" \
  -F "numero=LOJA01" \
  -F "provincia=Luanda" \
  -F "municipio=Talatona" \
  -F "endereco=Rua do Talatona, n.º 10"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Estabelecimento registado com êxito!",
  "data": {
    "id": 67891,
    "dataCriacao": "2026-11-25T10:20:00",
    "numero": "LOJA01"
  }
}
```

### 5.2. Editar estabelecimento

`POST /estabelecimento/edit`

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `ID_COMERCIANTE` | inteiro | sim | ID do comerciante |
| `id` | inteiro | sim | ID do estabelecimento |
| `nome` | texto | sim | Nome |
| `numero` | texto | sim | Número (na SEDE envie `SEDE`; o número da SEDE não muda) |
| `provincia` | texto | sim | Província |
| `municipio` | texto | sim | Município |
| `endereco` | texto | sim | Morada |

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/estabelecimento/edit" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "ID_COMERCIANTE=12345" \
  -F "id=67891" \
  -F "nome=Loja Talatona" \
  -F "numero=LOJA01" \
  -F "provincia=Luanda" \
  -F "municipio=Talatona" \
  -F "endereco=Via AL-15, Talatona"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Estabelecimento actualizado com êxito!"
}
```

### 5.3. Apagar estabelecimento

`POST /estabelecimento/delete`

Remove um estabelecimento que **nunca emitiu documentos**.

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `ID_COMERCIANTE` | inteiro | sim | ID do comerciante |
| `id` | inteiro | sim | ID do estabelecimento |

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/estabelecimento/delete" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "ID_COMERCIANTE=12345" \
  -F "id=67891"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Estabelecimento excluído com êxito!"
}
```

### 5.4. Listar Estabelecimentos

`GET /estabelecimento/list-all-estabelecimentos-by-comerciante/{ID_COMERCIANTE}`

Lista todos os estabelecimentos de um comerciante.

```bash
curl -X GET "https://iba.ulemo.ao/api/integration/v1/estabelecimento/list-all-estabelecimentos-by-comerciante/12345" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Consulta realizada com sucesso",
  "data": {
    "total": 2,
    "estabelecimentos": [
      { "id": 67890, "nome": "Sede", "numero": "SEDE", "estado": "Activo" },
      { "id": 67891, "nome": "Loja Talatona", "numero": "LOJA01", "estado": "Activo" }
    ]
  }
}
```

### 5.5. Consultar por ID

`GET /estabelecimento/find-estabelecimento-by-id/{ID_ESTABELECIMENTO}/{ID_COMERCIANTE}`

Devolve os dados de um estabelecimento.

```bash
curl -X GET "https://iba.ulemo.ao/api/integration/v1/estabelecimento/find-estabelecimento-by-id/67891/12345" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Consulta realizada com sucesso",
  "data": {
    "id": 67891,
    "numero": "LOJA01",
    "nome": "Loja Talatona",
    "provincia": "Luanda",
    "municipio": "Talatona",
    "endereco": "Via AL-15, Talatona",
    "estado": "Activo",
    "dataCriacao": "2026-11-25T10:20:00"
  }
}
```

---

## 6. Utilizadores

Utilizadores são os operadores que emitem documentos em nome do comerciante. O ID do utilizador vai em `infoDocument.idUtilizador`; use `0` para emitir com o **ADMIN**.

- O **ADMIN** é criado com o comerciante e não pode ser apagado pela API.
- A API cria apenas utilizadores com perfil **OPERADOR**.
- O telefone (9 dígitos, 91x a 97x) é único por comerciante.
- Todas as operações exigem licença activa e são reais.

### 6.1. Criar utilizador

`POST /utilizador/add`

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `ID_COMERCIANTE` | inteiro | sim | ID do comerciante |
| `nome` | texto | sim | Nome do operador |
| `telefone` | texto | sim | 9 dígitos, único no comerciante |
| `email` | texto | não | Email |
| `genero` | texto | não | `Masculino`, `Feminino` ou `Indefinido` |

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/utilizador/add" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "ID_COMERCIANTE=12345" \
  -F "nome=Ana Silva" \
  -F "telefone=934567890" \
  -F "email=ana@empresaabc.ao" \
  -F "genero=Feminino"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Utilizador registado com êxito!",
  "data": {
    "id": 11112,
    "grupo": "OPERADOR",
    "dataCriacao": "2026-11-25T10:30:00"
  }
}
```

### 6.2. Editar utilizador

`POST /utilizador/edit`

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `ID_COMERCIANTE` | inteiro | sim | ID do comerciante |
| `id` | inteiro | sim | ID do utilizador |
| `nome` | texto | sim | Nome |
| `telefone` | texto | sim | 9 dígitos |
| `email` | texto | não | Email |
| `genero` | texto | não | `Masculino`, `Feminino` ou `Indefinido` |

O perfil (ADMIN/OPERADOR) mantém-se.

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/utilizador/edit" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "ID_COMERCIANTE=12345" \
  -F "id=11112" \
  -F "nome=Ana Silva Costa" \
  -F "telefone=934567890" \
  -F "genero=Feminino"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Utilizador actualizado com êxito!",
  "data": {
    "id": 11112,
    "grupo": "OPERADOR",
    "dataCriacao": "2026-11-25T10:30:00"
  }
}
```

### 6.3. Apagar utilizador

`POST /utilizador/delete`

Remove um operador sem registos importantes no sistema (por exemplo, documentos emitidos).

| Campo (form-data) | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `ID_COMERCIANTE` | inteiro | sim | ID do comerciante |
| `id` | inteiro | sim | ID do utilizador |

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/utilizador/delete" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -F "ID_COMERCIANTE=12345" \
  -F "id=11112"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Utilizador excluído com êxito!"
}
```

### 6.4. Listar Utilizadores

`GET /utilizador/list-all-utilizadores-by-comerciante/{ID_COMERCIANTE}`

Lista os utilizadores de um comerciante.

```bash
curl -X GET "https://iba.ulemo.ao/api/integration/v1/utilizador/list-all-utilizadores-by-comerciante/12345" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Consulta realizada com sucesso",
  "data": {
    "total": 2,
    "utilizadores": [
      { "id": 11111, "nome": "Empresa ABC", "grupo": "ADMIN" },
      { "id": 11112, "nome": "Ana Silva", "grupo": "OPERADOR" }
    ]
  }
}
```

### 6.5. Consultar por ID

`GET /utilizador/find-utilizador-by-id/{ID_UTILIZADOR}/{ID_COMERCIANTE}`

Devolve os dados de um utilizador.

```bash
curl -X GET "https://iba.ulemo.ao/api/integration/v1/utilizador/find-utilizador-by-id/11112/12345" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Consulta realizada com sucesso",
  "data": {
    "id": 11112,
    "nome": "Ana Silva",
    "telefone": "934567890",
    "grupo": "OPERADOR",
    "estado": "Autorizado",
    "dataCriacao": "2026-11-25T10:30:00"
  }
}
```

---

## 7. Documentos

Emissão, consulta e listagem de documentos de um comerciante. Todos os pedidos levam os três cabeçalhos: `API-Key-Distribuidor`, `API-Key-Comerciante` e `Environment`.

| Endpoint | Documentos |
|---|---|
| `POST /documento/emitir` | `FT`, `FR`, `FA`, `AF`, `PP`, `OR` |
| `POST /documento/emitir-recibo` | `RC` — liquida uma Factura |
| `POST /documento/emitir-nota-credito` | `NC` — anula ou rectifica uma Factura |

Antes de emitir, o comerciante precisa de licença activa e chaves FE configuradas. O estado na AGT vem em `estado_fe_Agt`: `SUBMETIDO` (enviado), `PENDENTE` (série em contingência) ou `NA` (documento não fiscal, ex.: PP e OR).

### 7.1. Parâmetros de entrada

O corpo tem três objectos: `infoDocument`, `infoCliente` e `artigosDoc`.

#### infoDocument

| Campo | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `tipoDoc` | texto | sim | Tipo de documento (ver **Dados constantes**) |
| `idUtilizador` | inteiro | sim | ID do operador; `0` = ADMIN |
| `numeroEstabelecimento` | texto | sim | `SEDE` ou número do estabelecimento |
| `totalFinal` | decimal | sim | Total a pagar, igual ao calculado pelo Ulemo |
| `tipoDescontoGlobal` | texto | sim | `Percentagem` ou `Akz` (mesmo sem desconto) |
| `descontoGlobal` | decimal | não | Desconto no total (máx. 100 se percentagem) |
| `dataVencimento` | data | FT, PP, OR | `yyyy-MM-dd`, hoje ou futura |
| `retencaoFonte` | decimal | não | `0`, `6.5` ou `15` (%) |
| `valorEntregueDinheiro` | decimal | FR, FA, AF, RC | Valor pago em numerário |
| `valorEntregueBanco` | decimal | FR, FA, AF, RC | Valor pago por banco/TPA |
| `referenciaInterna` | texto | não | Referência do seu sistema (máx. 25) |
| `obs` | texto | não | Observações (máx. 80) |
| `numeroDocOrigem` | texto | RC, NC | O `data.numero` devolvido na emissão da factura (ex.: `FT/00042`) |
| `motivo` / `causa` | texto | NC | `ANL` ou `RTF` / descrição (máx. 60) |
| `bancoConta1`, `numeroConta1`, `ibanConta1`, `titularConta1` | texto | não | Coordenadas bancárias impressas (envie os 4 campos) |
| `bancoConta2`, `numeroConta2`, `ibanConta2`, `titularConta2` | texto | não | Segunda conta (os 4 campos) |

#### infoCliente

| Campo | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `nome` | texto | sim | Máx. 50; `Consumidor final` exige o NIF `999999999` |
| `nif` | texto | sim | NIF válido (máx. 20) |
| `pais` | texto | novo cliente | Nome do país (ex.: `Angola`) |
| `tipo` | texto | não | `Empresa` ou `Particular` (deduzido do NIF) |
| `endereco` | texto | não | Morada |
| `telefone` | texto | não | Máx. 15 |
| `email` | texto | não | Máx. 50 |
| `provincia` | texto | não | Máx. 50 |
| `genero` | texto | não | `Masculino`, `Feminino` ou `Indefinido` |

O cliente é criado na primeira emissão e reutilizado pelo NIF nas seguintes.

#### artigosDoc (lista)

| Campo | Tipo | Obrig. | Descrição |
|---|---|---|---|
| `nome` | texto | sim | Máx. 50 |
| `codigoArtigo` | texto | sim | Código do seu sistema (máx. 9), único por comerciante |
| `nomeCategoria` | texto | sim | Categoria (máx. 50); criada se não existir |
| `tipo` | texto | sim | `P` produto ou `S` serviço |
| `grupoArtigo` | texto | sim | Sigla do grupo; produtos usam `TB` |
| `codigoImposto` | texto | sim | `NOR`, `INT`, `RED` ou `ISE` |
| `taxaImposto` | decimal | sim | Taxa do imposto: `14`, `7`, `5` ou `0` |
| `codigoMotivoIsencao` | texto | se `ISE` | Código de isenção (ex.: `M11`) |
| `retencaoFonte` | texto | não | `Sujeito` ou `NA`; produtos são sempre `NA` |
| `precoVendaUnitario` | decimal | sim | Maior que 0 |
| `qtd` | decimal | sim | Maior que 0 |
| `precoCompraUnitario` | decimal | não | Custo unitário |
| `descontoArtigo` | decimal | não | Desconto na linha |
| `tipoDescontoArtigo` | texto | não | `Percentagem` ou `Akz` (por omissão `Akz`) |

> O artigo é identificado pelo `codigoArtigo`: na primeira emissão é criado; nas seguintes, os dados enviados actualizam a sua configuração.

#### Como calcular o totalFinal

O Ulemo recalcula o documento e recusa-o se `totalFinal` não coincidir ao cêntimo (`PROBLEMA_DE_CÁLCULOS`). Calcule cada linha assim:

| Passo | Fórmula | Arredondamento |
|---|---|---|
| 1. Bruto | `precoVendaUnitario × qtd` | — |
| 2. Desconto da linha | Percentagem: `bruto × desconto / 100`; Akz: o valor | 2 casas (meio para cima) |
| 3. Desconto global | Percentagem: `(bruto − desc. linha) × descontoGlobal / 100`; Akz: repartido pelas linhas na proporção do seu valor | 2 casas |
| 4. Líquido | `bruto − desc. linha − desc. global` | 2 casas (para baixo) |
| 5. Imposto | `líquido × taxaImposto / 100` | 2 casas (**sempre para cima**) |
| 6. Total da linha | `líquido + imposto` | — |

Depois, no documento:

- **Retenção** = soma dos líquidos dos **serviços** com `retencaoFonte: "Sujeito"` × `retencaoFonte` / 100 (2 casas).
- **totalFinal** = soma dos totais das linhas − retenção.

**Exemplo** — desconto global de 5 % e retenção de 6,5 %:

| Artigo | Bruto | Desc. linha | Desc. global | Líquido | IVA 14 % | Total |
|---|---|---|---|---|---|---|
| Computador (P) 150 000 × 1 | 150 000,00 | 0,00 | 7 500,00 | 142 500,00 | 19 950,00 | 162 450,00 |
| Instalação (S, Sujeito) 20 000 × 2, desc. 10 % | 40 000,00 | 4 000,00 | 1 800,00 | 34 200,00 | 4 788,00 | 38 988,00 |

- Soma das linhas: **201 438,00**
- Retenção: 34 200,00 × 6,5 % = **2 223,00**
- `totalFinal` = 201 438,00 − 2 223,00 = **199 215,00**

> Se a retenção for maior que 0 mas não houver serviços sujeitos, o pedido é recusado (`RETENCAO_FONTE_DESNECESSARIA`). Envie `0`.

### 7.2. Criar factura

`POST /documento/emitir`

Emite Factura (`FT`), Factura/Recibo (`FR`), Factura de Adiantamento (`FA`), Autofacturação (`AF`), Pró-forma (`PP`) ou Orçamento (`OR`). Todos usam a mesma estrutura; muda apenas `tipoDoc`.

| Documento | Particularidades |
|---|---|
| `FT` | `dataVencimento` obrigatória; liquidada depois com Recibo |
| `FR`, `FA`, `AF` | Pronto pagamento: `valorEntregueDinheiro + valorEntregueBanco ≥ totalFinal` (o troco é calculado) |
| `PP`, `OR` | Não fiscais; `dataVencimento` obrigatória |

O exemplo emite uma factura com o cálculo explicado em **Parâmetros de entrada**. A resposta devolve o número do documento e as ligações para o PDF.

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/documento/emitir" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -H "API-Key-Comerciante: $ULEMO_COM_KEY" \
  -H "Environment: Development" \
  -H "Content-Type: application/json" \
  -d '{
    "infoDocument": {
        "tipoDoc": "FT",
        "idUtilizador": 0,
        "numeroEstabelecimento": "SEDE",
        "dataVencimento": "2026-12-31",
        "referenciaInterna": "ENC-2026-0042",
        "obs": "Equipamento e instalação",
        "descontoGlobal": 5,
        "tipoDescontoGlobal": "Percentagem",
        "retencaoFonte": 6.5,
        "totalFinal": 199215.0
    },
    "infoCliente": {
        "nome": "Empresa ABC, LDA",
        "nif": "5001234567",
        "pais": "Angola",
        "endereco": "Luanda, Maianga",
        "email": "geral@empresaabc.ao"
    },
    "artigosDoc": [
        {
            "nome": "Computador Desktop",
            "codigoArtigo": "PC-001",
            "nomeCategoria": "Informática",
            "tipo": "P",
            "grupoArtigo": "TB",
            "codigoImposto": "NOR",
            "taxaImposto": 14,
            "retencaoFonte": "NA",
            "precoVendaUnitario": 150000.0,
            "qtd": 1
        },
        {
            "nome": "Instalação e configuração",
            "codigoArtigo": "SRV-INST",
            "nomeCategoria": "Serviços",
            "tipo": "S",
            "grupoArtigo": "SG",
            "codigoImposto": "NOR",
            "taxaImposto": 14,
            "retencaoFonte": "Sujeito",
            "precoVendaUnitario": 20000.0,
            "qtd": 2,
            "descontoArtigo": 10,
            "tipoDescontoArtigo": "Percentagem"
        }
    ]
}'
```

Resposta 200:

```json
{
  "success": true,
  "message": "Factura emitido com sucesso",
  "data": {
    "id": 4521,
    "numero": "FT/00042",
    "estado_fe_Agt": "SUBMETIDO",
    "environment": "Development",
    "link_pdf_A4": "https://iba.ulemo.ao/api/integration/pre-viwer-doc-api/facturacao/documento/Development/FT0042/4/aB3d/x9Yz",
    "link_pdf_58mm": "https://iba.ulemo.ao/api/integration/pre-viwer-doc-api/facturacao/documento/Development/FT0042/58/aB3d/x9Yz",
    "link_pdf_80mm": "https://iba.ulemo.ao/api/integration/pre-viwer-doc-api/facturacao/documento/Development/FT0042/80/aB3d/x9Yz"
  }
}
```

### 7.3. Criar Recibo

`POST /documento/emitir-recibo`

Regista o pagamento, total ou parcial, de uma **Factura (FT)** emitida pela API.

- `tipoDoc` = `RC`, `artigosDoc` = `null`.
- `numeroDocOrigem` é o número da factura e `infoCliente.nif` o NIF do seu cliente.
- `totalFinal` não pode exceder o valor ainda por pagar da factura.
- `valorEntregueDinheiro + valorEntregueBanco` tem de ser igual ou superior a `totalFinal`.
- Pagamentos parciais são permitidos: emita vários recibos até liquidar a factura.

> Nesta versão, a mensagem de êxito do recibo refere "Nota de Crédito". Use `data.numero` para identificar o recibo emitido.

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/documento/emitir-recibo" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -H "API-Key-Comerciante: $ULEMO_COM_KEY" \
  -H "Environment: Development" \
  -H "Content-Type: application/json" \
  -d '{
    "infoDocument": {
        "tipoDoc": "RC",
        "idUtilizador": 0,
        "numeroEstabelecimento": "SEDE",
        "numeroDocOrigem": "FT/00042",
        "tipoDescontoGlobal": "Akz",
        "totalFinal": 100000.0,
        "valorEntregueDinheiro": 0,
        "valorEntregueBanco": 100000.0,
        "referenciaInterna": "PAG-0042-1"
    },
    "infoCliente": {
        "nif": "5001234567"
    },
    "artigosDoc": null
}'
```

Resposta 200:

```json
{
  "success": true,
  "message": "Nota de Crédito nº #RC/00018 emitida com sucesso.",
  "data": {
    "id": 4522,
    "numero": "RC/00018",
    "estado_fe_Agt": "SUBMETIDO",
    "environment": "Development",
    "link_pdf_A4": "…/4/aB3d/x9Yz",
    "link_pdf_58mm": "…/58/aB3d/x9Yz",
    "link_pdf_80mm": "…/80/aB3d/x9Yz"
  }
}
```

### 7.4. Criar Nota de Crédito

`POST /documento/emitir-nota-credito`

Anula (`ANL`) ou rectifica (`RTF`) uma **FT**, **FR** ou **AF** emitida pela API no mesmo estabelecimento.

- `numeroDocOrigem`, `motivo` e `causa` (máx. 60) são obrigatórios; `infoCliente.nif` é o do documento original.
- Em `artigosDoc` envie os artigos a creditar, com o mesmo `codigoArtigo` do original. Cada artigo só pode ser creditado uma vez por factura.
- `totalFinal` não pode exceder o valor pendente do documento original.
- Creditar todos os artigos gera uma nota **Completa**; menos artigos gera uma nota **Parcial** (`data.tipoNota`).

```bash
curl -X POST "https://iba.ulemo.ao/api/integration/v1/documento/emitir-nota-credito" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -H "API-Key-Comerciante: $ULEMO_COM_KEY" \
  -H "Environment: Development" \
  -H "Content-Type: application/json" \
  -d '{
    "infoDocument": {
        "tipoDoc": "NC",
        "idUtilizador": 0,
        "numeroEstabelecimento": "SEDE",
        "numeroDocOrigem": "FT/00042",
        "motivo": "RTF",
        "causa": "Instalação não realizada",
        "tipoDescontoGlobal": "Percentagem",
        "descontoGlobal": 5,
        "retencaoFonte": 6.5,
        "totalFinal": 36765.0
    },
    "infoCliente": {
        "nif": "5001234567"
    },
    "artigosDoc": [
        {
            "nome": "Instalação e configuração",
            "codigoArtigo": "SRV-INST",
            "tipo": "S",
            "retencaoFonte": "Sujeito",
            "precoVendaUnitario": 20000.0,
            "qtd": 2,
            "descontoArtigo": 10,
            "tipoDescontoArtigo": "Percentagem"
        }
    ]
}'
```

Resposta 200:

```json
{
  "success": true,
  "message": "Nota de Crédito nº #NC/00003 emitida com sucesso.",
  "data": {
    "id": 4523,
    "numero": "NC/00003",
    "tipoNota": "Parcial",
    "motivo": "RTF",
    "estado_fe_Agt": "SUBMETIDO",
    "environment": "Development",
    "link_pdf_A4": "…/4/aB3d/x9Yz"
  }
}
```

### 7.5. Consultar por ID

`GET /documento/find-by-estabeleciment-and-id/{STB}/{ID}`

Devolve um documento pelo número do estabelecimento (`STB`) e pelo ID devolvido na emissão: cliente, valores, impostos, estado na AGT e ligação para o PDF.

**PDF dos documentos** — as respostas de emissão e consulta trazem ligações públicas prontas a abrir, partilhar ou imprimir:

| Campo | Formato |
|---|---|
| `link_pdf_A4` | Folha A4 |
| `link_pdf_80mm` | Talão de impressora térmica de 80 mm |
| `link_pdf_58mm` | Talão de impressora térmica de 58 mm |

A Nota de Crédito devolve apenas `link_pdf_A4`. As ligações têm identificadores codificados e não exigem chaves, por isso pode enviá-las directamente ao cliente final.

```bash
curl -X GET "https://iba.ulemo.ao/api/integration/v1/documento/find-by-estabeleciment-and-id/SEDE/4521" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -H "API-Key-Comerciante: $ULEMO_COM_KEY" \
  -H "Environment: Development"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Documento obtido com sucesso",
  "data": {
    "id": 4521,
    "numero": "FT/00042",
    "tipo": "FT",
    "data": "25/11/2026",
    "hora": "10:45",
    "dataVencimento": "31/12/2026",
    "nomeCliente": "Empresa ABC, LDA",
    "nifCliente": "5001234567",
    "valorSubtotal": 176700,
    "valorTotalImposto": 24738,
    "valorTotalDesconto": 13300,
    "valorTotal": 201438,
    "retencaoFonte": 6.5,
    "estado_fe_Agt": "SUBMETIDO",
    "environment": "Development",
    "link_pdf_A4": "…/4/aB3d/x9Yz"
  }
}
```

### 7.6. Listagem por Posto

`GET /documento/list-by-estabeleciment-and-group/{STB}/{GRUPO}/{PAGE}`

Lista os documentos de um estabelecimento, do mais recente para o mais antigo, **50 por página** (a primeira é `0`).

| `GRUPO` | Documentos |
|---|---|
| `fiscais` | FT, FR, FA, AF, NC, RC |
| `propostas` | PP, OR |

Uma página vazia indica que não há mais documentos.

```bash
curl -X GET "https://iba.ulemo.ao/api/integration/v1/documento/list-by-estabeleciment-and-group/SEDE/fiscais/0" \
  -H "API-Key-Distribuidor: $ULEMO_DIST_KEY" \
  -H "API-Key-Comerciante: $ULEMO_COM_KEY" \
  -H "Environment: Development"
```

Resposta 200:

```json
{
  "success": true,
  "message": "Documentos listados com sucesso",
  "data": {
    "page": 0,
    "total": 1,
    "environment": "Development",
    "documentos": [
      {
        "id": 4521,
        "numero": "FT/00042",
        "tipo": "FT",
        "data": "25/11/2026",
        "nomeCliente": "Empresa ABC, LDA",
        "valorTotal": 201438,
        "estado_fe_Agt": "SUBMETIDO",
        "link_pdf_A4": "…/4/aB3d/x9Yz"
      }
    ]
  }
}
```

---

## 8. Erros & soluções

Todas as respostas são JSON com o campo `success`.

| HTTP | Significado |
|---|---|
| `200` | Pedido processado — confirme **sempre** `success` |
| `400` | Dados ou cabeçalhos inválidos: `error` (mensagem) e `field` (campo a corrigir) |
| `404` | Documento não encontrado |
| `500` | Erro interno — tente novamente ou contacte o suporte |

```json
{ "success": false, "error": "O campo 'idUtilizador' é obrigatório…", "field": "infoDocument.idUtilizador" }
```

> Os endpoints de **criação, edição, remoção, renovação e chaves FE** respondem com HTTP `200` mesmo quando falham: nesses casos `success` é `false` e o motivo vem em `message`. Nunca dependa apenas do código HTTP.

### Cabeçalhos e chaves

| Situação | Campo | Como resolver |
|---|---|---|
| Falta `API-Key-Distribuidor` | `API-Key-Distribuidor` | Envie a chave do Distribuidor |
| Falta `API-Key-Comerciante` | `API-Key-Comerciante` | Envie a chave do comerciante |
| `Environment` em falta ou inválido | `Environment` | Use `Development` ou `Production` |
| Chaves inválidas ou não coincidem | `API-Key` | Confirme que a chave do comerciante é a do ambiente escolhido e que o comerciante é seu |
| Comerciante suspenso | `COMERCIANTE_SUSPENSO` | Regularize a conta do comerciante |

### Licença e chaves FE

| Situação | Campo | Como resolver |
|---|---|---|
| Sem licença paga | `ASSINATURA` | Crie a licença ao criar o comerciante ou renove-a |
| Licença expirada | `licenca` | `POST /comerciante/renovar-licenca` |
| Chaves FE em falta | `CHAVES_FACTURAÇÃO_ELECTRÓNICA` | `POST /comerciante/configurar-chaves-fe` |
| Chaves FE inactivas | `chaveAssinatura` | Reconfigure as chaves |

### Documentos

| Situação | Campo | Como resolver |
|---|---|---|
| `idUtilizador` em falta | `infoDocument.idUtilizador` | Envie `0` para o ADMIN |
| `tipoDescontoGlobal` em falta | `infoDocument.tipoDescontoGlobal` | Envie `Akz` ou `Percentagem`, mesmo sem desconto |
| Tipo não permitido no endpoint | `infoDocument.tipoDoc` | RC e NC têm endpoints próprios |
| Estabelecimento não encontrado ou inactivo | `infoDocument.numeroEstabelecimento` | Use `SEDE` ou um número registado e activo |
| Data de vencimento em falta ou passada | `infoDocument.dataVencimento` | FT, PP e OR exigem data de hoje ou futura |
| Total não corresponde | `infoDoc.totalFinal` | Refaça o cálculo (ver **Parâmetros de entrada**) |
| Valor entregue insuficiente | `infoDoc.valorEntregueDinheiro` | Em FR, FA, AF e RC, dinheiro + banco ≥ total |
| Retenção desnecessária | `infoDocument.retencaoFonte` | Envie `0` sem serviços sujeitos |
| NIF inválido ou suspenso | `infoCliente.nif` | Corrija o NIF ou emita para Consumidor final |
| País não encontrado | `infoCliente.pais` | Use o nome do país, ex.: `Angola` |
| Imposto inválido | `artigosDoc[i].codigoImposto` | Combine código e taxa (`NOR`/14, `INT`/7, `RED`/5, `ISE`/0) |
| Isenção sem motivo | `artigosDoc[i].codigoImposto` | Indique `codigoMotivoIsencao` |
| Documento de origem inválido | `infoDocument.numeroDocOrigem` | Use uma FT/FR/AF emitida pela API e ainda não anulada |
| Falha na série junto da AGT | — | Tente novamente dentro de instantes |

---

© 2026 Tonibart. Versão 1.0.0.

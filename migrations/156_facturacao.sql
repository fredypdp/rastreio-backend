-- 156_facturacao.sql
-- Parte 12 do Plano de Atualizações 1: Facturação com Ulemo.
--
-- O Ulemo é provedor de facturas e recibos, não de pagamento. Cada emissor (o
-- Spuri, para as academias; cada academia, para estudantes e encarregados) tem
-- as suas credenciais, num cofre cifrado, e a sua preferência de emissão.
--
-- Regra 17/18 (Parte 2B): tudo aqui é CRUD com auditoria na mesma transação
-- (facturacao_emissores) ou registro fiscal imutável depois de emitido
-- (facturacao_documentos). O dinheiro que origina o documento continua em
-- event sourcing (cobrança do ledger); por isso NENHUMA chave estrangeira
-- aponta para tabelas reconstruíveis (cobranca_id é só um identificador).

-- ---------------------------------------------------------------------------
-- Emissor: configuração e credenciais Ulemo por contexto.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS facturacao_emissores (
    id                         UUID         PRIMARY KEY,
    contexto_tipo              VARCHAR(10)  NOT NULL CHECK (contexto_tipo IN ('spuri', 'academia')),
    codigo_academia            VARCHAR(50),
    -- O que fazer com documentos de pagamento quando faltam credenciais:
    -- manual (padrão, mais seguro) ou automatico (emite ao configurar).
    modo_sem_credenciais       VARCHAR(10)  NOT NULL DEFAULT 'manual'
                               CHECK (modo_sem_credenciais IN ('manual', 'automatico')),
    -- Imposto aplicado aos artigos (regras fiscais configuráveis por emissor).
    imposto_codigo             VARCHAR(3)   NOT NULL DEFAULT 'ISE'
                               CHECK (imposto_codigo IN ('ISE', 'NOR', 'INT', 'RED')),
    motivo_isencao             VARCHAR(3),
    grupo_artigo               VARCHAR(3)   NOT NULL DEFAULT 'SE',
    -- Credenciais Ulemo (cifradas, nunca devolvidas): só a ponta é guardada para mascarar.
    ambiente                   VARCHAR(12)  CHECK (ambiente IN ('development', 'production')),
    chave_distribuidor_cif     TEXT,
    chave_comerciante_cif      TEXT,
    chave_distribuidor_fim     VARCHAR(4),
    chave_comerciante_fim      VARCHAR(4),
    numero_estabelecimento     VARCHAR(30)  NOT NULL DEFAULT 'SEDE',
    id_utilizador              BIGINT       NOT NULL DEFAULT 0,
    criado_em                  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    atualizado_em              TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT facturacao_emissores_contexto_check CHECK (
        (contexto_tipo = 'spuri' AND codigo_academia IS NULL)
        OR (contexto_tipo = 'academia' AND codigo_academia IS NOT NULL)),
    CONSTRAINT facturacao_emissores_isencao_check CHECK (
        imposto_codigo <> 'ISE' OR motivo_isencao IS NOT NULL),
    CONSTRAINT facturacao_emissores_credenciais_check CHECK (
        (chave_distribuidor_cif IS NULL AND chave_comerciante_cif IS NULL AND ambiente IS NULL)
        OR (chave_distribuidor_cif IS NOT NULL AND chave_comerciante_cif IS NOT NULL AND ambiente IS NOT NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_facturacao_emissores_contexto
    ON facturacao_emissores (contexto_tipo, COALESCE(codigo_academia, ''));

-- ---------------------------------------------------------------------------
-- Documentos fiscais (FT, FR, RC, NC). Registro de emissão, imutável depois de emitido.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS facturacao_documentos (
    id                    UUID          PRIMARY KEY,
    -- Quem emite. Num documento do Spuri, codigo_academia é a academia CLIENTE.
    emissor_tipo          VARCHAR(10)   NOT NULL CHECK (emissor_tipo IN ('spuri', 'academia')),
    codigo_academia       VARCHAR(50)   NOT NULL,
    tipo                  VARCHAR(2)    NOT NULL CHECK (tipo IN ('FT', 'FR', 'RC', 'NC')),
    -- pagamento: nasceu de um pagamento confirmado; acao: pedido por quem emite.
    origem                VARCHAR(10)   NOT NULL CHECK (origem IN ('pagamento', 'acao')),
    -- Cobrança (financeiro_cobrancas) que originou o documento. Sem chave
    -- estrangeira: a tabela vem do ledger.
    cobranca_id           UUID,
    -- Documento de origem (RC e NC).
    documento_origem_id   UUID          REFERENCES facturacao_documentos (id),
    estado                VARCHAR(16)   NOT NULL DEFAULT 'pendente'
                          CHECK (estado IN ('pendente', 'emitindo', 'emitido', 'falhou', 'incerto', 'sem_credenciais')),
    referencia_interna    VARCHAR(60)   NOT NULL,
    valor                 NUMERIC(14,2) NOT NULL CHECK (valor > 0),
    -- Pedido enviado ao Ulemo, congelado no registro (sem segredos): o reenvio é idêntico.
    pedido                JSONB         NOT NULL,
    -- Quem paga, para resolver o destinatário do e-mail: {tipo, codigo_estudante|codigo_academia}.
    pagador               JSONB         NOT NULL DEFAULT '{}'::jsonb,
    cliente_nome          VARCHAR(255)  NOT NULL,
    cliente_nif           VARCHAR(20)   NOT NULL,
    descricao             VARCHAR(255)  NOT NULL DEFAULT '',
    motivo_nc             VARCHAR(3)    CHECK (motivo_nc IS NULL OR motivo_nc IN ('ANL', 'RTF')),
    causa_nc              VARCHAR(60),
    -- Resultado da emissão.
    ulemo_id              BIGINT,
    numero                VARCHAR(40),
    estado_fiscal         VARCHAR(30),
    ambiente              VARCHAR(12),
    link_pdf              TEXT,
    emitido_em            TIMESTAMPTZ,
    -- Controle da emissão.
    tentativas            INTEGER       NOT NULL DEFAULT 0,
    proxima_tentativa     TIMESTAMPTZ,
    ultima_tentativa_em   TIMESTAMPTZ,
    ultimo_erro           TEXT,
    -- Cópia de segurança no Mega.
    backup_estado         VARCHAR(10)   NOT NULL DEFAULT 'na'
                          CHECK (backup_estado IN ('na', 'pendente', 'guardado', 'falhou')),
    backup_caminho        TEXT,
    backup_hash           VARCHAR(64),
    backup_tentativas     INTEGER       NOT NULL DEFAULT 0,
    backup_proxima        TIMESTAMPTZ,
    backup_erro           TEXT,
    criado_por            JSONB         NOT NULL DEFAULT '{}'::jsonb,
    criado_em             TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    atualizado_em         TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT facturacao_documentos_emitido_check CHECK (
        estado <> 'emitido' OR (ulemo_id IS NOT NULL AND numero IS NOT NULL AND emitido_em IS NOT NULL)),
    CONSTRAINT facturacao_documentos_nc_check CHECK (
        tipo <> 'NC' OR (motivo_nc IS NOT NULL AND causa_nc IS NOT NULL AND documento_origem_id IS NOT NULL)),
    CONSTRAINT facturacao_documentos_documento_origem_check CHECK (
        tipo NOT IN ('RC', 'NC') OR documento_origem_id IS NOT NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_facturacao_documentos_referencia
    ON facturacao_documentos (referencia_interna);
-- Um comprovativo de pagamento (FR ou RC) por cobrança, e uma factura por cobrança.
CREATE UNIQUE INDEX IF NOT EXISTS idx_facturacao_documentos_comprovativo_cobranca
    ON facturacao_documentos (cobranca_id) WHERE tipo IN ('FR', 'RC') AND cobranca_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_facturacao_documentos_factura_cobranca
    ON facturacao_documentos (cobranca_id) WHERE tipo = 'FT' AND cobranca_id IS NOT NULL;
-- O número do Ulemo é único por emissor e ambiente. No Spuri o emissor é um só
-- (codigo_academia é o cliente); numa academia, o emissor é a própria academia.
CREATE UNIQUE INDEX IF NOT EXISTS idx_facturacao_documentos_numero
    ON facturacao_documentos (emissor_tipo, (CASE WHEN emissor_tipo = 'academia' THEN codigo_academia ELSE '' END), ambiente, tipo, numero)
    WHERE numero IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_facturacao_documentos_academia
    ON facturacao_documentos (codigo_academia, criado_em DESC);
CREATE INDEX IF NOT EXISTS idx_facturacao_documentos_estado
    ON facturacao_documentos (estado) WHERE estado IN ('pendente', 'emitindo', 'incerto', 'sem_credenciais');
CREATE INDEX IF NOT EXISTS idx_facturacao_documentos_backup
    ON facturacao_documentos (backup_estado) WHERE backup_estado = 'pendente';
CREATE INDEX IF NOT EXISTS idx_facturacao_documentos_origem
    ON facturacao_documentos (documento_origem_id) WHERE documento_origem_id IS NOT NULL;

-- Documento nunca é apagado. Depois de emitido, o que é fiscal nunca muda: só o
-- controle operacional (cópia de segurança, estado fiscal, anexos de e-mail) muda.
CREATE OR REPLACE FUNCTION facturacao_documentos_proteger() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'facturacao_documentos: documento fiscal nunca é apagado' USING ERRCODE = '23000';
    END IF;
    IF OLD.estado = 'emitido' THEN
        IF NEW.estado <> 'emitido'
           OR NEW.emissor_tipo IS DISTINCT FROM OLD.emissor_tipo
           OR NEW.codigo_academia IS DISTINCT FROM OLD.codigo_academia
           OR NEW.tipo IS DISTINCT FROM OLD.tipo
           OR NEW.origem IS DISTINCT FROM OLD.origem
           OR NEW.cobranca_id IS DISTINCT FROM OLD.cobranca_id
           OR NEW.documento_origem_id IS DISTINCT FROM OLD.documento_origem_id
           OR NEW.referencia_interna IS DISTINCT FROM OLD.referencia_interna
           OR NEW.valor IS DISTINCT FROM OLD.valor
           OR NEW.pedido IS DISTINCT FROM OLD.pedido
           OR NEW.cliente_nome IS DISTINCT FROM OLD.cliente_nome
           OR NEW.cliente_nif IS DISTINCT FROM OLD.cliente_nif
           OR NEW.motivo_nc IS DISTINCT FROM OLD.motivo_nc
           OR NEW.causa_nc IS DISTINCT FROM OLD.causa_nc
           OR NEW.ulemo_id IS DISTINCT FROM OLD.ulemo_id
           OR NEW.numero IS DISTINCT FROM OLD.numero
           OR NEW.ambiente IS DISTINCT FROM OLD.ambiente
           OR NEW.emitido_em IS DISTINCT FROM OLD.emitido_em
           OR NEW.link_pdf IS DISTINCT FROM OLD.link_pdf THEN
            RAISE EXCEPTION 'facturacao_documentos: documento emitido é imutável (corrigir = nota de crédito)' USING ERRCODE = '23000';
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_facturacao_documentos_proteger ON facturacao_documentos;
CREATE TRIGGER trg_facturacao_documentos_proteger
    BEFORE UPDATE OR DELETE ON facturacao_documentos
    FOR EACH ROW EXECUTE FUNCTION facturacao_documentos_proteger();

-- ---------------------------------------------------------------------------
-- Envio do documento por e-mail: um por documento e destinatário (idempotente).
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS facturacao_envios_email (
    id                 UUID         PRIMARY KEY,
    documento_id       UUID         NOT NULL REFERENCES facturacao_documentos (id),
    destinatario       VARCHAR(255) NOT NULL DEFAULT '',
    estado             VARCHAR(24)  NOT NULL DEFAULT 'pendente'
                       CHECK (estado IN ('pendente', 'enviado', 'falhou', 'sem_email_verificado')),
    tentativas         INTEGER      NOT NULL DEFAULT 0,
    proxima_tentativa  TIMESTAMPTZ,
    ultimo_erro        TEXT,
    enviado_em         TIMESTAMPTZ,
    criado_em          TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (documento_id, destinatario)
);

CREATE INDEX IF NOT EXISTS idx_facturacao_envios_pendentes
    ON facturacao_envios_email (estado) WHERE estado = 'pendente';

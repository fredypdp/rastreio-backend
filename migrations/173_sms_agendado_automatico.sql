-- 173_sms_agendado_automatico.sql
-- Plano de Atualizações 1, Parte 27 — SMS agendado e mensagens automáticas.
--
-- Três tabelas CRUD (db.TabelasCRUD), sem chave estrangeira para projeções:
-- um SMS agendado não é um facto de ledger (regras 17 e 18).

CREATE TABLE IF NOT EXISTS sms_agendamentos (
    id              UUID         PRIMARY KEY,
    codigo_academia VARCHAR(50)  NOT NULL,
    executar_em     TIMESTAMPTZ  NOT NULL,
    texto           TEXT         NOT NULL,
    -- {filtros, usuarios, citado}: resolvidos só no momento do envio.
    publico         JSONB        NOT NULL,
    estado          VARCHAR(20)  NOT NULL DEFAULT 'agendado'
        CHECK (estado IN ('agendado', 'enviando', 'cancelado', 'falhou', 'expirado')),
    motivo          VARCHAR(40),
    versao          INTEGER      NOT NULL DEFAULT 1,
    total_sms       INTEGER      NOT NULL DEFAULT 0,
    ignorados       INTEGER      NOT NULL DEFAULT 0,
    -- Chaves de idempotência das mensagens enfileiradas: dão o estado final.
    chaves          JSONB        NOT NULL DEFAULT '[]'::jsonb,
    autor_tipo      VARCHAR(20)  NOT NULL,
    autor_id        UUID         NOT NULL,
    criado_em       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    atualizado_em   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sms_agendamentos_academia
    ON sms_agendamentos (codigo_academia, executar_em DESC);

CREATE TABLE IF NOT EXISTS sms_regras (
    id               UUID         PRIMARY KEY,
    dono             VARCHAR(10)  NOT NULL CHECK (dono IN ('academia', 'spuri')),
    codigo_academia  VARCHAR(50),
    nome             VARCHAR(100) NOT NULL,
    gatilho          VARCHAR(20)  NOT NULL
        CHECK (gatilho IN ('diaria', 'semanal', 'mensal', 'data_fixa', 'aniversario', 'uma_vez')),
    quando           JSONB        NOT NULL,
    texto            TEXT         NOT NULL,
    publico          JSONB        NOT NULL,
    ativa            BOOLEAN      NOT NULL DEFAULT TRUE,
    versao           INTEGER      NOT NULL DEFAULT 1,
    proxima_execucao TIMESTAMPTZ,
    criado_por       UUID         NOT NULL,
    criado_em        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    atualizado_em    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    apagado_em       TIMESTAMPTZ,
    CONSTRAINT sms_regras_dono_academia CHECK ((dono = 'academia') = (codigo_academia IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS idx_sms_regras_dono
    ON sms_regras (dono, codigo_academia) WHERE apagado_em IS NULL;

-- Registo de execuções: a chave primária garante uma só execução por ocorrência.
CREATE TABLE IF NOT EXISTS sms_regra_execucoes (
    regra_id     UUID         NOT NULL REFERENCES sms_regras (id),
    ocorrencia   DATE         NOT NULL,
    estado       VARCHAR(20)  NOT NULL
        CHECK (estado IN ('enviando', 'sem_destinatarios', 'nao_enviado', 'expirado', 'falhou')),
    motivo       VARCHAR(40),
    total_sms    INTEGER      NOT NULL DEFAULT 0,
    ignorados    INTEGER      NOT NULL DEFAULT 0,
    chaves       JSONB        NOT NULL DEFAULT '[]'::jsonb,
    executado_em TIMESTAMPTZ  NOT NULL DEFAULT now(),
    PRIMARY KEY (regra_id, ocorrencia)
);

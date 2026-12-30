-- 171_saldo_sms_provedor.sql
-- Plano 1, Parte 23 (correções): o saldo do Spuri vem das mensagens restantes
-- no provedor (GoSMS). Guarda a última leitura, os envios feitos depois dela e
-- os envios em curso. GoSMS é o provedor padrão. CRUD: um SMS não é um facto
-- de ledger (regras 17 e 18).

CREATE TABLE IF NOT EXISTS sms_saldo_provedor (
    id               SMALLINT    PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    disponivel       BIGINT,                 -- NULL = nunca houve leitura
    postpaid         BOOLEAN     NOT NULL DEFAULT FALSE,
    lido_em          TIMESTAMPTZ,
    total_enviados   BIGINT      NOT NULL DEFAULT 0,
    marca_leitura    BIGINT      NOT NULL DEFAULT 0, -- total_enviados quando a leitura foi pedida
    carregamentos    JSONB       NOT NULL DEFAULT '[]'::jsonb,
    base_alerta      BIGINT      NOT NULL DEFAULT 0, -- disponível do Spuri após o último carregamento
    alerta_baixo     BOOLEAN     NOT NULL DEFAULT FALSE,
    alerta_zero      BOOLEAN     NOT NULL DEFAULT FALSE,
    alerta_cobertura BOOLEAN     NOT NULL DEFAULT FALSE,
    alerta_postpaid  BOOLEAN     NOT NULL DEFAULT FALSE
);
INSERT INTO sms_saldo_provedor (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

-- Um envio em curso ocupa uma unidade do saldo até ser confirmado ou libertado.
CREATE TABLE IF NOT EXISTS sms_reservas (
    id        UUID        PRIMARY KEY,
    dono      VARCHAR(50) NOT NULL,  -- 'spuri' ou o código da academia
    criada_em TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- A Ziett não tem rota de saldo: sem saldo não se envia.
UPDATE projection_comunicacao_config SET provedor_padrao = 'GOSMS'
 WHERE id = 1 AND (provedor_padrao IS NULL OR provedor_padrao = 'ZIETT');
ALTER TABLE projection_comunicacao_config ALTER COLUMN provedor_padrao SET DEFAULT 'GOSMS';

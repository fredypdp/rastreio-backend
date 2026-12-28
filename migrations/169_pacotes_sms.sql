-- 169_pacotes_sms.sql
-- Parte 23 do Plano de Atualizações 1: pacotes de SMS. A cota é quantas
-- mensagens (segmentos) ainda se podem enviar. Há uma cota por academia e uma
-- do Spuri (dono = 'spuri'). Regra 17/18 (Parte 2B): é CRUD, nunca event
-- sourcing (seria um evento por SMS); o dinheiro continua no ledger.

CREATE TABLE IF NOT EXISTS sms_cotas (
    dono          VARCHAR(50)  PRIMARY KEY,
    saldo         BIGINT       NOT NULL DEFAULT 0 CHECK (saldo >= 0),
    -- Total creditado desde a última vez que a cota zerou (base dos 10%).
    base_alerta   BIGINT       NOT NULL DEFAULT 0,
    alerta_baixo  BOOLEAN      NOT NULL DEFAULT FALSE,
    alerta_zero   BOOLEAN      NOT NULL DEFAULT FALSE,
    atualizado_em TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sms_cota_movimentos (
    id         UUID          PRIMARY KEY,
    dono       VARCHAR(50)   NOT NULL,
    -- excedente: SMS de segurança ou credenciais do Spuri enviado sem saldo.
    tipo       VARCHAR(12)   NOT NULL CHECK (tipo IN ('credito', 'consumo', 'devolucao', 'excedente')),
    quantidade INTEGER       NOT NULL CHECK (quantidade > 0),
    saldo_apos BIGINT        NOT NULL,
    referencia VARCHAR(80)   NOT NULL,
    pacote     VARCHAR(20),
    valor      NUMERIC(14,2),
    motivo     VARCHAR(300),
    criado_por VARCHAR(80),
    criado_em  TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Um pagamento (ou registo do Spuri) credita uma só vez.
CREATE UNIQUE INDEX IF NOT EXISTS uq_sms_cota_credito
    ON sms_cota_movimentos (referencia) WHERE tipo = 'credito';
-- Uma mensagem devolve a cota uma só vez.
CREATE UNIQUE INDEX IF NOT EXISTS uq_sms_cota_devolucao
    ON sms_cota_movimentos (referencia) WHERE tipo = 'devolucao';
CREATE INDEX IF NOT EXISTS idx_sms_cota_movimentos_dono
    ON sms_cota_movimentos (dono, criado_em DESC);

-- Registo de um pacote comprado pelo próprio Spuri (pago fora do sistema), com
-- o código de 6 dígitos por e-mail.
CREATE TABLE IF NOT EXISTS sms_cota_solicitacoes (
    id                 UUID          PRIMARY KEY,
    admin_id           UUID          NOT NULL,
    desafio_id         UUID          NOT NULL,
    pacote             VARCHAR(20)   NOT NULL,
    quantidade         INTEGER       NOT NULL CHECK (quantidade > 0),
    valor              NUMERIC(14,2) NOT NULL CHECK (valor > 0),
    motivo             VARCHAR(300)  NOT NULL,
    referencia_externa VARCHAR(100),
    criada_em          TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expira_em          TIMESTAMPTZ   NOT NULL,
    concluida_em       TIMESTAMPTZ
);

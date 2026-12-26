-- Plano 1, Parte 21: núcleo de notificações. Remetentes e mensagens passam a
-- CRUD (regra 17): as tabelas projection_* são históricas, nunca reconstruídas.
BEGIN;

ALTER TABLE projection_mensagens_comunicacao
    ADD COLUMN IF NOT EXISTS canal                VARCHAR(10)  NOT NULL DEFAULT 'sms',
    ADD COLUMN IF NOT EXISTS evento               SMALLINT,
    ADD COLUMN IF NOT EXISTS assunto              VARCHAR(200),
    ADD COLUMN IF NOT EXISTS conteudo_cifrado     TEXT,
    ADD COLUMN IF NOT EXISTS chave_idempotencia   CHAR(64),
    ADD COLUMN IF NOT EXISTS segmentos            SMALLINT     NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS custo                NUMERIC(14,2),
    ADD COLUMN IF NOT EXISTS pagador              VARCHAR(10)  NOT NULL DEFAULT 'spuri',
    ADD COLUMN IF NOT EXISTS usuario_id           UUID,
    ADD COLUMN IF NOT EXISTS usuario_tipo         VARCHAR(20),
    ADD COLUMN IF NOT EXISTS tentativas           SMALLINT     NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS proxima_tentativa_em TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS enviado_em           TIMESTAMPTZ;

ALTER TABLE projection_mensagens_comunicacao ALTER COLUMN destinatario TYPE VARCHAR(254);
ALTER TABLE projection_mensagens_comunicacao ALTER COLUMN provedor_tentado_1 DROP NOT NULL;

ALTER TABLE projection_mensagens_comunicacao
    DROP CONSTRAINT IF EXISTS chk_mensagens_comunicacao_status,
    DROP CONSTRAINT IF EXISTS chk_mensagens_comunicacao_enviado_por_tipo,
    DROP CONSTRAINT IF EXISTS chk_mensagens_comunicacao_codigo_academia,
    DROP CONSTRAINT IF EXISTS chk_mensagens_comunicacao_canal,
    DROP CONSTRAINT IF EXISTS chk_mensagens_comunicacao_pagador;
ALTER TABLE projection_mensagens_comunicacao
    ADD CONSTRAINT chk_mensagens_comunicacao_status
        CHECK (status IN ('pendente', 'enviando', 'enviada', 'falhou', 'nao_enviada')),
    ADD CONSTRAINT chk_mensagens_comunicacao_enviado_por_tipo
        CHECK (enviado_por_tipo IN ('admin', 'academia', 'sistema')),
    ADD CONSTRAINT chk_mensagens_comunicacao_codigo_academia CHECK (
        (enviado_por_tipo = 'academia' AND codigo_academia IS NOT NULL) OR
        (enviado_por_tipo = 'admin' AND codigo_academia IS NULL) OR
        enviado_por_tipo = 'sistema'),
    ADD CONSTRAINT chk_mensagens_comunicacao_canal CHECK (canal IN ('sms', 'email')),
    ADD CONSTRAINT chk_mensagens_comunicacao_pagador CHECK (pagador IN ('spuri', 'academia'));

UPDATE projection_mensagens_comunicacao SET pagador = 'academia' WHERE enviado_por_tipo = 'academia' AND pagador <> 'academia';

-- SEGURANÇA: o histórico guardava o texto do SMS de credenciais, COM a senha
-- temporária. Aqui apaga-se da tabela; os eventos antigos do ledger (só
-- inserção) não podem ser reescritos.
UPDATE projection_mensagens_comunicacao
   SET conteudo = 'Credenciais enviadas por SMS (conteúdo protegido)', assunto = 'Credenciais'
 WHERE conteudo ILIKE '%Senha temporaria:%';

CREATE UNIQUE INDEX IF NOT EXISTS uq_mensagens_comunicacao_chave
    ON projection_mensagens_comunicacao (chave_idempotencia);
CREATE INDEX IF NOT EXISTS idx_mensagens_comunicacao_fila
    ON projection_mensagens_comunicacao (proxima_tentativa_em) WHERE status = 'pendente';
CREATE INDEX IF NOT EXISTS idx_mensagens_comunicacao_academia_dia
    ON projection_mensagens_comunicacao (codigo_academia, created_at) WHERE pagador = 'academia';

DELETE FROM projection_checkpoints WHERE projection_name IN ('remetentes_comunicacao', 'mensagens_comunicacao');

CREATE TABLE IF NOT EXISTS notificacoes_config_academia (
    academia_id  UUID        NOT NULL,
    evento       SMALLINT    NOT NULL,
    ativo        BOOLEAN     NOT NULL DEFAULT FALSE,
    destinatario VARCHAR(12) NOT NULL CHECK (destinatario IN ('estudante', 'encarregado')),
    modo         VARCHAR(10) NOT NULL CHECK (modo IN ('imediato', 'resumo')),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (academia_id, evento)
);

CREATE TABLE IF NOT EXISTS notificacoes_limites_academia (
    academia_id             UUID        PRIMARY KEY,
    teto_diario             INTEGER     NOT NULL CHECK (teto_diario BETWEEN 1 AND 100000),
    limite_por_destinatario INTEGER     NOT NULL CHECK (limite_por_destinatario BETWEEN 1 AND 20),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notificacoes_tarefas (
    chave        VARCHAR(120) PRIMARY KEY,
    tipo         VARCHAR(30)  NOT NULL,
    parametros   JSONB        NOT NULL,
    executar_em  TIMESTAMPTZ  NOT NULL,
    estado       VARCHAR(10)  NOT NULL DEFAULT 'pendente' CHECK (estado IN ('pendente', 'concluida', 'falhou')),
    tentativas   SMALLINT     NOT NULL DEFAULT 0,
    ultimo_erro  TEXT,
    concluida_em TIMESTAMPTZ,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notificacoes_tarefas_devidas
    ON notificacoes_tarefas (executar_em) WHERE estado = 'pendente';

CREATE TABLE IF NOT EXISTS notificacoes_resumo_itens (
    id              UUID         PRIMARY KEY,
    tarefa_chave    VARCHAR(120) NOT NULL,
    chave_unica     CHAR(64)     NOT NULL UNIQUE,
    codigo_academia VARCHAR(50),
    destinatario    VARCHAR(254) NOT NULL,
    nome            VARCHAR(255) NOT NULL,
    linha_cifrada   TEXT         NOT NULL,
    pagador         VARCHAR(10)  NOT NULL CHECK (pagador IN ('spuri', 'academia')),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notificacoes_resumo_itens_tarefa ON notificacoes_resumo_itens (tarefa_chave);

COMMIT;

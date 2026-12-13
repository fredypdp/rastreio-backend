-- 157_credenciais_pendentes_e_guias_avaliacao_final.sql
-- Tarefa 148 — demonstração gratuita com cadastro de estudantes e guia de
-- avaliação final do ensino superior. Duas tabelas CRUD (db.TabelasCRUD, regra
-- 17), sem chave estrangeira para projeções reconstruíveis.

-- Credenciais que NÃO foram enviadas porque a academia estava em demonstração
-- (a demonstração não emite SMS por conta do Spuri). Não guarda senha nem
-- código (regra 19): ao enviar, gera-se uma senha temporária nova.
CREATE TABLE IF NOT EXISTS credenciais_envio_pendente (
    id              UUID PRIMARY KEY,
    codigo_academia VARCHAR(20)  NOT NULL,
    conta_tipo      VARCHAR(20)  NOT NULL CHECK (conta_tipo IN ('estudante', 'encarregado')),
    conta_id        UUID         NOT NULL,
    codigo_conta    VARCHAR(30)  NOT NULL,
    nome            VARCHAR(200) NOT NULL,
    motivo          VARCHAR(40)  NOT NULL DEFAULT 'demonstracao',
    criado_em       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    enviado_em      TIMESTAMPTZ,
    enviado_por     UUID,
    -- 'enviada' ou 'conta_indisponivel' (conta excluída ou sem contato); NULL enquanto pendente.
    resultado       VARCHAR(30)
);

-- Uma pendência aberta por conta.
CREATE UNIQUE INDEX IF NOT EXISTS ux_credenciais_envio_pendente_aberta
    ON credenciais_envio_pendente (conta_tipo, conta_id) WHERE enviado_em IS NULL;
CREATE INDEX IF NOT EXISTS idx_credenciais_envio_pendente_academia
    ON credenciais_envio_pendente (codigo_academia, criado_em) WHERE enviado_em IS NULL;

COMMENT ON TABLE credenciais_envio_pendente IS
    'Credenciais de estudante/encarregado ainda não enviadas (demonstração). Tabela CRUD; nunca guarda senha.';

-- Guia de avaliação final do ensino superior: PDF só para leitura (não afeta o
-- cálculo). Cada envio é uma versão nova; a de maior número vale e as
-- anteriores ficam guardadas (histórico nunca apagado, regra 7).
CREATE TABLE IF NOT EXISTS guias_avaliacao_final (
    id               UUID PRIMARY KEY,
    codigo_academia  VARCHAR(20)  NOT NULL,
    versao           INTEGER      NOT NULL CHECK (versao >= 1),
    nome_arquivo     VARCHAR(255) NOT NULL,
    caminho_storage  TEXT         NOT NULL,
    tamanho_bytes    BIGINT       NOT NULL CHECK (tamanho_bytes > 0),
    sha256           CHAR(64)     NOT NULL,
    enviado_por_id   UUID         NOT NULL,
    enviado_por_tipo VARCHAR(20)  NOT NULL,
    enviado_em       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    UNIQUE (codigo_academia, versao)
);

COMMENT ON TABLE guias_avaliacao_final IS
    'Guia (PDF) de como a instituição de ensino superior faz a avaliação final. Só leitura; versões preservadas. Tabela CRUD.';

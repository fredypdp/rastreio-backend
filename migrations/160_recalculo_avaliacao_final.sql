-- Plano 2, Parte 2 — recálculo da avaliação final.
--
-- 1) Corrige a unicidade de projection_avaliacao_final. Três índices/constraints antigos permitiam
--    UMA só avaliação por estudante e ano letivo (ou por nível), o que impedia a cadeia
--    normal -> exame_recurso de ser projetada (o segundo INSERT violava a unicidade). A unicidade
--    correta é por TIPO (uq_avaliacao_final_estudante_ano_tipo, mantida), que é também a chave de
--    idempotência do agregado.
DROP INDEX IF EXISTS idx_avf_unico_estudante_ano_letivo;
DROP INDEX IF EXISTS idx_avf_unico_estudante_ano_letivo_grupo_nivel;
ALTER TABLE projection_avaliacao_final DROP CONSTRAINT IF EXISTS projection_avaliacao_final_codigo_estudante_codigo_academia_key;
ALTER TABLE projection_avaliacao_final DROP CONSTRAINT IF EXISTS projection_avaliacao_final_codigo_estudante_codigo_academia_ano_lectivo_tipo_ens_key;

-- 2) O que o recálculo precisa guardar em cada avaliação.
ALTER TABLE projection_avaliacao_final
    ADD COLUMN IF NOT EXISTS codigos_turmas_removidas JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS recalculada_em TIMESTAMP,
    ADD COLUMN IF NOT EXISTS nota_final_anterior NUMERIC(10,2),
    ADD COLUMN IF NOT EXISTS aprovado_anterior BOOLEAN,
    ADD COLUMN IF NOT EXISTS motivo_recalculo TEXT;

-- As turmas de origem das avaliações já gravadas vêm do payload do ledger.
UPDATE projection_avaliacao_final a
   SET codigos_turmas_removidas = COALESCE(l.payload -> 'codigos_turmas_removidas', '[]'::jsonb)
  FROM spuri_ledger l
 WHERE l.event_id = a.event_id
   AND l.event_type IN ('AvaliacaoFinalEscolar', 'AvaliacaoFinalSuperior')
   AND jsonb_typeof(l.payload -> 'codigos_turmas_removidas') = 'array';

-- 3) Fila durável de recálculos: cada mudança de nota ou falta marca o estudante; um worker
--    espera as projeções alcançarem o ledger e só então recalcula (leitura consistente).
CREATE TABLE IF NOT EXISTS recalculo_avaliacao_final_pendente (
    id               BIGSERIAL PRIMARY KEY,
    codigo_estudante VARCHAR(7)   NOT NULL,
    codigo_academia  VARCHAR(50)  NOT NULL,
    ano_lectivo      VARCHAR(20)  NOT NULL,
    gatilho          TEXT         NOT NULL,
    criado_por       UUID         NOT NULL,
    criado_por_tipo  VARCHAR(20)  NOT NULL DEFAULT 'professor',
    ledger_ref       BIGINT       NOT NULL DEFAULT 0,
    tentativas       INTEGER      NOT NULL DEFAULT 0,
    ultimo_erro      TEXT,
    created_at       TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    processado_em    TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_recalculo_avf_pendente_aberto
    ON recalculo_avaliacao_final_pendente (codigo_estudante, codigo_academia, ano_lectivo)
    WHERE processado_em IS NULL;

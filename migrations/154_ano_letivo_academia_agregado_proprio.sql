-- 154_ano_letivo_academia_agregado_proprio.sql
-- Plano de Atualizações 1, Parte 2B, entrega 2B-4 — o ano letivo da academia
-- ganha agregado próprio (AnoLetivoAcademia, event sourcing) e tabela de
-- projeção própria. A academia sai do ledger e projection_academias passa a ser
-- tabela de registro (db.TabelasCRUD): pela regra 18, nenhuma projeção
-- reconstruível escreve nela, então as colunas de ano letivo saem de lá.

CREATE TABLE IF NOT EXISTS projection_anos_letivos_academia (
    academia_id            UUID PRIMARY KEY,
    codigo_academia        VARCHAR(50) NOT NULL,
    ano_letivo             VARCHAR(20) NOT NULL,
    tipo_ano_letivo        VARCHAR(20) NOT NULL,
    ano_letivo_ativado_em  TIMESTAMP,
    ano_letivo_ativado_por UUID,
    anos_letivos_lista     JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version                INTEGER NOT NULL DEFAULT 0,
    last_event_id          UUID,
    CONSTRAINT projection_anos_letivos_academia_ano_check CHECK (ano_letivo ~ '^\d{4}_\d{4}$'),
    CONSTRAINT projection_anos_letivos_academia_tipo_check CHECK (tipo_ano_letivo IN ('escolar', 'superior'))
);

CREATE INDEX IF NOT EXISTS idx_anos_letivos_academia_codigo
    ON projection_anos_letivos_academia (codigo_academia);
CREATE INDEX IF NOT EXISTS idx_anos_letivos_academia_tipo_ano
    ON projection_anos_letivos_academia (tipo_ano_letivo, ano_letivo);

COMMENT ON TABLE projection_anos_letivos_academia IS
    'Ano letivo ativo de cada academia (projeção reconstruível do agregado AnoLetivoAcademia e dos eventos antigos do agregado Academia).';

-- Preserva o que já estava em projection_academias até a primeira reconstrução.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_name = 'projection_academias' AND column_name = 'ano_letivo') THEN
        INSERT INTO projection_anos_letivos_academia
            (academia_id, codigo_academia, ano_letivo, tipo_ano_letivo, ano_letivo_ativado_em,
             ano_letivo_ativado_por, anos_letivos_lista)
        SELECT id, codigo_academia, ano_letivo,
               CASE WHEN tipo_ano_letivo IN ('escolar', 'superior') THEN tipo_ano_letivo
                    WHEN nivel = 'superior' THEN 'superior' ELSE 'escolar' END,
               ano_letivo_ativado_em, ano_letivo_ativado_por, COALESCE(anos_letivos_lista, '[]'::jsonb)
          FROM projection_academias
         WHERE ano_letivo IS NOT NULL AND ano_letivo ~ '^\d{4}_\d{4}$'
        ON CONFLICT (academia_id) DO NOTHING;
    END IF;
END $$;

-- As leituras passam a juntar as duas tabelas; as colunas saem da academia.
-- (As views v_notas_completas, v_faltas_completas e v_inscricoes_com_cursos
-- não usam estas colunas: conferido em pg_views.)
ALTER TABLE projection_academias
    DROP COLUMN IF EXISTS ano_letivo,
    DROP COLUMN IF EXISTS tipo_ano_letivo,
    DROP COLUMN IF EXISTS ano_letivo_ativado_em,
    DROP COLUMN IF EXISTS ano_letivo_ativado_por,
    DROP COLUMN IF EXISTS anos_letivos_lista;

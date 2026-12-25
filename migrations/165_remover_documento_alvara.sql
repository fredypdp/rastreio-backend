-- ============================================================================
-- MIGRATION 165 — remove o suporte ao documento (alvará) da academia
-- (Plano de Atualizações 2, Parte 27)
-- ============================================================================
--
-- O NIF continua apenas no campo `nif`. NENHUM arquivo é apagado do
-- armazenamento (decisão em aberto): antes de sair a tabela e a coluna, o
-- caminho de cada PDF é guardado em arquivos_alvara_sem_uso, que é o relatório
-- para decidir depois.
-- Roda do zero em banco vazio e em banco com dados.
-- ============================================================================

BEGIN;

CREATE TABLE IF NOT EXISTS arquivos_alvara_sem_uso (
    caminho       TEXT        PRIMARY KEY,
    origem        VARCHAR(20) NOT NULL CHECK (origem IN ('academia', 'solicitacao')),
    registrado_em TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

DO $$
BEGIN
    IF to_regclass('academia_documento_nif') IS NOT NULL THEN
        INSERT INTO arquivos_alvara_sem_uso (caminho, origem)
        SELECT codigo_academia || '/Documentação formal/alvara_' || codigo_academia || '.pdf', 'academia'
          FROM academia_documento_nif
        ON CONFLICT (caminho) DO NOTHING;
        DROP TABLE academia_documento_nif;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_name = 'solicitacoes_cadastro_academia' AND column_name = 'alvara_path') THEN
        INSERT INTO arquivos_alvara_sem_uso (caminho, origem)
        SELECT alvara_path, 'solicitacao' FROM solicitacoes_cadastro_academia
         WHERE alvara_path IS NOT NULL AND btrim(alvara_path) <> ''
        ON CONFLICT (caminho) DO NOTHING;
        ALTER TABLE solicitacoes_cadastro_academia DROP COLUMN alvara_path;
    END IF;
END $$;

COMMIT;

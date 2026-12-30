-- 170_cobertura_com_data.sql
-- Plano 2, Parte 41 (correções): um acréscimo de cobertura tem intervalo de
-- validade. vale_desde NULL = desde o início do período; vale_ate NULL = até ao
-- fim. Os registos anteriores ficam com os dois nulos (período inteiro).

ALTER TABLE modulos_excedentes
    ADD COLUMN IF NOT EXISTS vale_desde TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS vale_ate   TIMESTAMPTZ;

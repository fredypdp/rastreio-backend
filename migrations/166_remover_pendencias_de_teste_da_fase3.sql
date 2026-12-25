-- ============================================================================
-- MIGRATION 166 — encerra as pendências abertas pelas migrations 164 e 165
-- ============================================================================
--
-- Decisão de 2026-12-25: não há nenhuma academia em produção; os conflitos de
-- documento do encarregado e os PDFs de alvará são de dados de teste, sem nada a
-- preservar nem a resolver. As duas tabelas de espera deixam de existir.
-- Nenhum arquivo é apagado do armazenamento.
-- Roda do zero em banco vazio e em banco com dados.
-- ============================================================================

DROP TABLE IF EXISTS encarregado_documentos_a_resolver;
DROP TABLE IF EXISTS arquivos_alvara_sem_uso;

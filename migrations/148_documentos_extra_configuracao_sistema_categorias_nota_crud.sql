-- ============================================================================
-- MIGRATION 148 — Documentos extra, configuração do sistema e categorias de
-- nota passam a CRUD (Parte 2B, entrega 2B-1, Tarefa 139)
-- ============================================================================
--
-- projection_documentos_extra, projection_configuracao_sistema e
-- projection_categorias_nota deixam de ser projeções do ledger: viram tabelas
-- de registro (nada se migra: as linhas atuais continuam). Quem grava é
-- internal/cadastros, com auditoria em auditoria_crud (migrations 142 e 147).
--
-- O que muda no esquema:
--
-- 1) projection_categorias_nota tinha chave estrangeira para projection_academias
--    com ON DELETE CASCADE, e a reconstrução da projeção de academias faz
--    TRUNCATE ... CASCADE: reconstruir as academias APAGARIA todas as
--    categorias — que, agora, não vêm mais do ledger e não teriam como voltar.
--    A chave sai (mesma razão da migration 143). A existência da academia
--    passa a ser exigida pelo código, na gravação, na mesma transação.
--    As outras duas tabelas não tinham chave estrangeira.
--
-- 2) projection_categorias_nota.event_id deixa de ser obrigatória: a coluna
--    guardava o id do evento que criou a categoria e não há mais evento. A
--    coluna continua (as linhas antigas a mantêm).
--
-- 3) Os checkpoints das três projeções saem: o gestor de projeções não deve
--    mais listá-las.
-- ============================================================================

BEGIN;

ALTER TABLE projection_categorias_nota
    DROP CONSTRAINT IF EXISTS projection_categorias_nota_codigo_academia_fkey;

ALTER TABLE projection_categorias_nota
    ALTER COLUMN event_id DROP NOT NULL;

DELETE FROM projection_checkpoints
 WHERE projection_name IN ('documentos_extra', 'configuracao_sistema', 'categorias_nota');

COMMENT ON TABLE projection_documentos_extra IS
    'Tabela de registro dos documentos extra definidos pelas academias (CRUD, Tarefa 139). Gravada por internal/cadastros com auditoria em auditoria_crud. NÃO é reconstruída a partir do ledger.';
COMMENT ON TABLE projection_configuracao_sistema IS
    'Tabela de registro das configurações do sistema (CRUD, Tarefa 139). O valor de segredo fica cifrado em configuracao_sistema_segredos, gravado na mesma transação. NÃO é reconstruída a partir do ledger.';
COMMENT ON TABLE projection_categorias_nota IS
    'Tabela de registro das categorias de nota do ensino superior (CRUD, Tarefa 139). Gravada por internal/cadastros com auditoria em auditoria_crud. NÃO é reconstruída a partir do ledger.';

COMMIT;

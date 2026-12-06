-- 153_credenciais_conta.sql
-- Plano de Atualizações 1, Parte 2B, entrega 2B-2 — credenciais fora do ledger.
--
-- Hash de senha, senha temporária (flag), invalidação de sessões, 2FA e e-mail
-- verificado passam a viver numa tabela CRUD própria, `credenciais_conta`
-- (regra 19). O ledger deixa de receber qualquer segredo, e as quatro tabelas de
-- conta (projection_estudantes, projection_academias, projection_admins e
-- projection_contas_pessoa) perdem as colunas de credencial: pela regra 18,
-- tabela reconstruída pelo ledger não recebe coluna escrita por handler.
--
-- A tabela NÃO tem chave estrangeira para projeção alguma (uma reconstrução com
-- TRUNCATE ... CASCADE nunca a esvazia): a conta é identificada por
-- (conta_tipo, conta_id). Ela está em db.TabelasCRUD.
--
-- A migration é idempotente: se as colunas antigas já não existem, só garante a
-- tabela.

CREATE TABLE IF NOT EXISTS credenciais_conta (
    conta_tipo            VARCHAR(20)  NOT NULL
        CHECK (conta_tipo IN ('estudante', 'academia', 'admin', 'secretario', 'professor', 'encarregado')),
    conta_id              UUID         NOT NULL,
    senha_hash            VARCHAR(255) NOT NULL,
    -- TRUE enquanto a conta usa a senha temporária do sistema (SEC-04).
    deve_alterar_senha    BOOLEAN      NOT NULL DEFAULT FALSE,
    -- Tokens emitidos ANTES deste instante deixam de valer (SEC-10).
    sessoes_validas_desde TIMESTAMPTZ,
    dois_fatores_ativo    BOOLEAN      NOT NULL DEFAULT FALSE,
    email_verificado      BOOLEAN      NOT NULL DEFAULT FALSE,
    senha_alterada_em     TIMESTAMPTZ,
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (conta_tipo, conta_id)
);

COMMENT ON TABLE credenciais_conta IS
    'Credenciais das contas (regra 19, Parte 2B-2). CRUD: nunca reconstruída pelo ledger. Alterações auditadas em auditoria_crud, sem o hash.';

-- Procura por conta (middleware lê deve_alterar_senha e sessoes_validas_desde a cada pedido).
CREATE INDEX IF NOT EXISTS idx_credenciais_conta_id ON credenciais_conta (conta_id);

-- ---------------------------------------------------------------------------
-- Cópia dos dados atuais. Só roda enquanto as colunas antigas existirem.
-- ---------------------------------------------------------------------------
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_name = 'projection_admins' AND column_name = 'senha_hash') THEN
        INSERT INTO credenciais_conta
            (conta_tipo, conta_id, senha_hash, deve_alterar_senha, sessoes_validas_desde, dois_fatores_ativo, email_verificado)
        SELECT 'admin', id, senha_hash, COALESCE(deve_alterar_senha, FALSE), sessoes_validas_desde,
               COALESCE(dois_fatores_ativo, FALSE), COALESCE(email_verificado, FALSE)
          FROM projection_admins
         WHERE senha_hash IS NOT NULL
        ON CONFLICT (conta_tipo, conta_id) DO NOTHING;

        -- O hash do admin FPP já está em AdminCriado no ledger de produção e o
        -- ledger não se apaga: a troca de senha é forçada na primeira entrada
        -- depois desta migration, o que torna o hash antigo inútil. As sessões
        -- abertas também caem.
        UPDATE credenciais_conta c
           SET deve_alterar_senha = TRUE, sessoes_validas_desde = CURRENT_TIMESTAMP
          FROM projection_admins a
         WHERE c.conta_tipo = 'admin' AND c.conta_id = a.id AND a.role = 'fpp';
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_name = 'projection_academias' AND column_name = 'senha_hash') THEN
        INSERT INTO credenciais_conta
            (conta_tipo, conta_id, senha_hash, deve_alterar_senha, sessoes_validas_desde, dois_fatores_ativo, email_verificado)
        SELECT 'academia', id, senha_hash, COALESCE(deve_alterar_senha, FALSE), sessoes_validas_desde,
               COALESCE(dois_fatores_ativo, FALSE), COALESCE(email_verificado, FALSE)
          FROM projection_academias
         WHERE senha_hash IS NOT NULL
        ON CONFLICT (conta_tipo, conta_id) DO NOTHING;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_name = 'projection_estudantes' AND column_name = 'senha_hash') THEN
        INSERT INTO credenciais_conta
            (conta_tipo, conta_id, senha_hash, deve_alterar_senha, sessoes_validas_desde, dois_fatores_ativo, email_verificado)
        SELECT 'estudante', id, senha_hash, COALESCE(deve_alterar_senha, FALSE), sessoes_validas_desde,
               COALESCE(dois_fatores_ativo, FALSE), COALESCE(email_verificado, FALSE)
          FROM projection_estudantes
         WHERE senha_hash IS NOT NULL
        ON CONFLICT (conta_tipo, conta_id) DO NOTHING;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_name = 'projection_contas_pessoa' AND column_name = 'senha_hash') THEN
        INSERT INTO credenciais_conta
            (conta_tipo, conta_id, senha_hash, deve_alterar_senha, sessoes_validas_desde, dois_fatores_ativo, email_verificado)
        SELECT tipo, id, senha_hash, COALESCE(deve_alterar_senha, FALSE), sessoes_validas_desde,
               COALESCE(dois_fatores_ativo, FALSE), COALESCE(email_verificado, FALSE)
          FROM projection_contas_pessoa
         WHERE senha_hash IS NOT NULL
        ON CONFLICT (conta_tipo, conta_id) DO NOTHING;
    END IF;
END $$;

-- ---------------------------------------------------------------------------
-- As duas views vazavam senha_hash e dependem das colunas que saem. Ninguém as
-- consulta no código; são recriadas sem as colunas de credencial.
-- ---------------------------------------------------------------------------
DROP VIEW IF EXISTS v_estudante_completo;
DROP VIEW IF EXISTS v_estudantes_com_cursos;

ALTER TABLE projection_admins
    DROP COLUMN IF EXISTS senha_hash,
    DROP COLUMN IF EXISTS deve_alterar_senha,
    DROP COLUMN IF EXISTS sessoes_validas_desde,
    DROP COLUMN IF EXISTS dois_fatores_ativo,
    DROP COLUMN IF EXISTS email_verificado;

ALTER TABLE projection_academias
    DROP COLUMN IF EXISTS senha_hash,
    DROP COLUMN IF EXISTS deve_alterar_senha,
    DROP COLUMN IF EXISTS sessoes_validas_desde,
    DROP COLUMN IF EXISTS dois_fatores_ativo,
    DROP COLUMN IF EXISTS email_verificado;

ALTER TABLE projection_estudantes
    DROP COLUMN IF EXISTS senha_hash,
    DROP COLUMN IF EXISTS deve_alterar_senha,
    DROP COLUMN IF EXISTS sessoes_validas_desde,
    DROP COLUMN IF EXISTS dois_fatores_ativo,
    DROP COLUMN IF EXISTS email_verificado;

ALTER TABLE projection_contas_pessoa
    DROP COLUMN IF EXISTS senha_hash,
    DROP COLUMN IF EXISTS deve_alterar_senha,
    DROP COLUMN IF EXISTS sessoes_validas_desde,
    DROP COLUMN IF EXISTS dois_fatores_ativo,
    DROP COLUMN IF EXISTS email_verificado;

CREATE VIEW v_estudantes_com_cursos AS
SELECT e.id,
       e.nome,
       e.codigo_estudante,
       e.email,
       e.genero,
       e.codigo_academia,
       e.status,
       e.status_escolar_fundamental,
       e.status_escolar_medio,
       e.status_superior,
       e.ano_escolar_fundamental,
       e.ano_escolar_medio,
       e.ano_superior,
       cm.id   AS curso_medio_id,
       cm.nome AS curso_medio_nome,
       cm.type AS curso_medio_type,
       cs.id   AS curso_superior_id,
       cs.nome AS curso_superior_nome,
       cs.type AS curso_superior_type,
       e.created_at,
       e.updated_at
  FROM projection_estudantes e
  LEFT JOIN projection_cursos cm ON e.curso_medio_id = cm.id AND cm.deleted_at IS NULL
  LEFT JOIN projection_cursos cs ON e.curso_superior_id = cs.id AND cs.deleted_at IS NULL;

CREATE VIEW v_estudante_completo AS
SELECT id,
       nome,
       codigo_estudante,
       email,
       telefone,
       telefone_verificado,
       telefone_encarregado,
       telefone_encarregado_verificado,
       bilhete_identidade,
       bilhete_identidade_encarregado,
       codigo_academia,
       status,
       ano_superior,
       status_superior,
       version,
       created_at,
       updated_at,
       last_event_id,
       total_notas,
       total_faltas,
       total_inscricoes,
       curso_medio_id,
       curso_superior_id,
       genero,
       status_escolar_fundamental,
       status_escolar_medio,
       ano_escolar_medio,
       ano_escolar_fundamental,
       data_nascimento,
       semestre_atual,
       documentos,
       (SELECT json_agg(n.*) FROM projection_notas n WHERE n.codigo_estudante::text = e.codigo_estudante::text) AS notas,
       (SELECT json_agg(f.*) FROM projection_faltas f WHERE f.codigo_estudante::text = e.codigo_estudante::text) AS faltas,
       (SELECT json_agg(i.*) FROM projection_inscricoes i WHERE i.estudante_id = e.id) AS inscricoes
  FROM projection_estudantes e;

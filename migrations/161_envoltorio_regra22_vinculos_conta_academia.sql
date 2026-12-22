-- ============================================================================
-- MIGRATION 161 — Regras 21 e 22 (Plano de Atualizações 2, Parte 13)
-- ============================================================================
--
-- 1) REGRA 22 — envoltório do fato em auditoria_crud.
--    Toda linha nova leva, em `envoltorio` (JSONB), o código da academia, quem
--    agiu, o sujeito, cada pessoa envolvida e o vínculo que as ligava no ato.
--    O ledger já tem onde guardar (metadata, JSON); aqui só a tabela CRUD ganha
--    a coluna.
--
--    Compatibilidade do hash: concat_ws IGNORA argumentos NULL. As linhas
--    antigas têm envoltorio NULL, então a string que entra no digest é
--    idêntica à de antes e nenhum hash existente muda. Linhas novas incluem o
--    envoltório no hash (ele fica protegido como o resto).
--
-- 2) REGRA 21 — histórico de vínculo do professor e do secretário com a academia.
--    A conta tem uma única codigo_academia e um status; sem histórico, quem é
--    desativado ou eliminado perde o rastro de QUANDO esteve na academia. A
--    tabela guarda um período por vínculo (reativar abre outro). Migra o que já
--    existe (regra 23): vinculado_em = criação da conta; o fim, quando a conta
--    não está ativa, é a data da última alteração (ou da eliminação).
--
-- A migration roda do zero em banco vazio e em banco com dados.
-- ============================================================================

BEGIN;

-- ── 1) envoltório da regra 22 ───────────────────────────────────────────────

ALTER TABLE auditoria_crud ADD COLUMN IF NOT EXISTS envoltorio JSONB;

COMMENT ON COLUMN auditoria_crud.envoltorio IS
    'Regra 22: academia, ator, sujeito, partes envolvidas e vínculo no momento do fato. '
    'NULL nas linhas anteriores à migration 161 (nada se reescreve).';

DROP FUNCTION IF EXISTS auditoria_crud_calcular_hash(
    UUID, VARCHAR, VARCHAR, UUID, VARCHAR, VARCHAR, VARCHAR, VARCHAR, VARCHAR,
    VARCHAR, JSONB, JSONB, TEXT, TIMESTAMPTZ, INTEGER, VARCHAR);

CREATE OR REPLACE FUNCTION auditoria_crud_calcular_hash(
    p_audit_id        UUID,
    p_entidade_tipo   VARCHAR,
    p_entidade_id     VARCHAR,
    p_academia_id     UUID,
    p_acao            VARCHAR,
    p_conta_id        VARCHAR,
    p_conta_tipo      VARCHAR,
    p_executor_id     VARCHAR,
    p_executor_tipo   VARCHAR,
    p_ip              VARCHAR,
    p_antes           JSONB,
    p_depois          JSONB,
    p_motivo          TEXT,
    p_ocorrido_em     TIMESTAMPTZ,
    p_sequencia       INTEGER,
    p_hash_anterior   VARCHAR,
    p_envoltorio      JSONB
) RETURNS VARCHAR AS $$
BEGIN
    RETURN encode(
        digest(
            concat_ws('|',
                p_audit_id::text,
                p_entidade_tipo,
                p_entidade_id,
                COALESCE(p_academia_id::text, ''),
                p_acao,
                p_conta_id,
                p_conta_tipo,
                p_executor_id,
                p_executor_tipo,
                p_ip,
                COALESCE(p_antes::text, 'null'),
                COALESCE(p_depois::text, 'null'),
                p_motivo,
                (extract(epoch FROM p_ocorrido_em) * 1000000)::bigint::text,
                p_sequencia::text,
                COALESCE(p_hash_anterior, ''),
                -- NULL nas linhas antigas: concat_ws o ignora e o hash não muda.
                p_envoltorio::text
            ),
            'sha256'
        ),
        'hex'
    );
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION auditoria_crud_antes_de_inserir()
RETURNS TRIGGER AS $$
DECLARE
    v_chave    TEXT;
    v_ultimo   RECORD;
BEGIN
    v_chave := auditoria_crud_chave_proibida(NEW.antes);
    IF v_chave IS NULL THEN
        v_chave := auditoria_crud_chave_proibida(NEW.depois);
    END IF;
    IF v_chave IS NULL THEN
        v_chave := auditoria_crud_chave_proibida(NEW.envoltorio);
    END IF;
    IF v_chave IS NOT NULL THEN
        RAISE EXCEPTION
            'auditoria_crud não aceita a chave "%" (senha, hash de senha e código de verificação nunca entram na auditoria).', v_chave
            USING ERRCODE = '45001';
    END IF;

    PERFORM pg_advisory_xact_lock(
        hashtextextended('auditoria_crud:' || NEW.entidade_tipo || ':' || NEW.entidade_id, 0)
    );

    SELECT sequencia, hash INTO v_ultimo
    FROM auditoria_crud
    WHERE entidade_tipo = NEW.entidade_tipo
      AND entidade_id   = NEW.entidade_id
    ORDER BY sequencia DESC
    LIMIT 1;

    NEW.sequencia     := COALESCE(v_ultimo.sequencia, 0) + 1;
    NEW.hash_anterior := v_ultimo.hash;
    NEW.hash := auditoria_crud_calcular_hash(
        NEW.audit_id, NEW.entidade_tipo, NEW.entidade_id, NEW.academia_id,
        NEW.acao, NEW.conta_id, NEW.conta_tipo, NEW.executor_id,
        NEW.executor_tipo, NEW.ip, NEW.antes, NEW.depois, NEW.motivo,
        NEW.ocorrido_em, NEW.sequencia, NEW.hash_anterior, NEW.envoltorio
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION verificar_cadeia_auditoria_crud(
    p_entidade_tipo VARCHAR,
    p_entidade_id   VARCHAR
)
RETURNS TABLE(
    is_valid              BOOLEAN,
    quebrada_na_sequencia INTEGER,
    message               TEXT
) AS $$
DECLARE
    v_linha              RECORD;
    v_hash_atual         VARCHAR(64);
    v_sequencia_esperada INTEGER := 1;
    v_hash_esperado      VARCHAR(64);
BEGIN
    FOR v_linha IN
        SELECT *
        FROM auditoria_crud
        WHERE entidade_tipo = p_entidade_tipo
          AND entidade_id   = p_entidade_id
        ORDER BY sequencia ASC
    LOOP
        IF v_linha.sequencia <> v_sequencia_esperada THEN
            is_valid := FALSE;
            quebrada_na_sequencia := v_linha.sequencia;
            message := format('Sequência inválida: esperado %s, encontrado %s (audit_id=%s)',
                v_sequencia_esperada, v_linha.sequencia, v_linha.audit_id);
            RETURN NEXT;
            RETURN;
        END IF;

        IF v_sequencia_esperada = 1 AND v_linha.hash_anterior IS NOT NULL THEN
            is_valid := FALSE;
            quebrada_na_sequencia := v_linha.sequencia;
            message := format('A primeira linha deve ter hash_anterior NULL (audit_id=%s)', v_linha.audit_id);
            RETURN NEXT;
            RETURN;
        END IF;

        IF v_sequencia_esperada > 1 AND v_linha.hash_anterior IS DISTINCT FROM v_hash_atual THEN
            is_valid := FALSE;
            quebrada_na_sequencia := v_linha.sequencia;
            message := format('Cadeia quebrada na sequência %s (audit_id=%s)', v_linha.sequencia, v_linha.audit_id);
            RETURN NEXT;
            RETURN;
        END IF;

        v_hash_esperado := auditoria_crud_calcular_hash(
            v_linha.audit_id, v_linha.entidade_tipo, v_linha.entidade_id, v_linha.academia_id,
            v_linha.acao, v_linha.conta_id, v_linha.conta_tipo, v_linha.executor_id,
            v_linha.executor_tipo, v_linha.ip, v_linha.antes, v_linha.depois, v_linha.motivo,
            v_linha.ocorrido_em, v_linha.sequencia, v_linha.hash_anterior, v_linha.envoltorio
        );
        IF v_linha.hash <> v_hash_esperado THEN
            is_valid := FALSE;
            quebrada_na_sequencia := v_linha.sequencia;
            message := format('Hash inválido na sequência %s (audit_id=%s)', v_linha.sequencia, v_linha.audit_id);
            RETURN NEXT;
            RETURN;
        END IF;

        v_hash_atual := v_linha.hash;
        v_sequencia_esperada := v_sequencia_esperada + 1;
    END LOOP;

    is_valid := TRUE;
    quebrada_na_sequencia := NULL;
    message := 'Cadeia de auditoria íntegra';
    RETURN NEXT;
END;
$$ LANGUAGE plpgsql STABLE;

-- ── 2) histórico de vínculo do professor e do secretário com a academia ─────

CREATE TABLE IF NOT EXISTS vinculos_conta_academia (
    id                UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    conta_id          UUID         NOT NULL REFERENCES projection_contas_pessoa(id),
    tipo              VARCHAR(20)  NOT NULL CHECK (tipo IN ('secretario', 'professor')),
    codigo_academia   VARCHAR(50)  NOT NULL CHECK (btrim(codigo_academia) <> ''),
    vinculado_em      TIMESTAMPTZ  NOT NULL,
    desvinculado_em   TIMESTAMPTZ,
    motivo_desvinculo VARCHAR(40),
    CONSTRAINT vinculos_conta_academia_periodo CHECK (desvinculado_em IS NULL OR desvinculado_em >= vinculado_em)
);

-- No máximo um vínculo aberto por conta (secretário e professor têm uma só academia).
CREATE UNIQUE INDEX IF NOT EXISTS uq_vinculos_conta_academia_aberto
    ON vinculos_conta_academia (conta_id) WHERE desvinculado_em IS NULL;
CREATE INDEX IF NOT EXISTS idx_vinculos_conta_academia_academia
    ON vinculos_conta_academia (codigo_academia, tipo, vinculado_em);
CREATE INDEX IF NOT EXISTS idx_vinculos_conta_academia_conta
    ON vinculos_conta_academia (conta_id, vinculado_em);

COMMENT ON TABLE vinculos_conta_academia IS
    'Regra 21: períodos em que um professor ou secretário esteve vinculado à academia. '
    'Tabela CRUD (não é reconstruída). Reativar a conta abre um novo período.';

-- Migra o que já existe (regra 23).
INSERT INTO vinculos_conta_academia (conta_id, tipo, codigo_academia, vinculado_em, desvinculado_em, motivo_desvinculo)
SELECT c.id, c.tipo, c.codigo_academia, c.created_at,
       CASE c.status
            WHEN 'ativo'    THEN NULL
            WHEN 'deletado' THEN GREATEST(c.created_at, COALESCE(c.deleted_at, c.updated_at))
            ELSE GREATEST(c.created_at, c.updated_at)
       END,
       CASE c.status
            WHEN 'ativo'    THEN NULL
            WHEN 'deletado' THEN 'conta_eliminada'
            ELSE 'conta_desativada'
       END
  FROM projection_contas_pessoa c
 WHERE c.tipo IN ('secretario', 'professor')
   AND c.codigo_academia IS NOT NULL
   AND btrim(c.codigo_academia) <> ''
   AND NOT EXISTS (SELECT 1 FROM vinculos_conta_academia v WHERE v.conta_id = c.id);

COMMIT;

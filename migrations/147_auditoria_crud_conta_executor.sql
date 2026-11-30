-- ============================================================================
-- MIGRATION 147 — Auditoria do CRUD: nomes honestos e verificação global
-- (Parte 2B, entrega 2B-0, Tarefa 138)
-- ============================================================================
--
-- 1) Renome das quatro colunas de auditoria_crud. Desde a migration 142,
--    `ator_*` guardava a CONTA em nome de quem se agiu e `em_nome_de_*` quem
--    agiu de fato — o inverso do que os nomes sugerem (e do ledger, onde
--    `ator_id` no metadata é quem agiu). Passam a ser:
--
--        ator_id          -> conta_id         (a conta dona da ação)
--        ator_tipo        -> conta_tipo
--        em_nome_de_id    -> executor_id      (quem executou; vazio = a própria conta)
--        em_nome_de_tipo  -> executor_tipo
--
--    Nenhum dado muda e nenhum hash muda: a função de hash recebe os mesmos
--    valores, na mesma ordem (conta, executor), então as cadeias existentes
--    continuam válidas. Só os nomes mudam.
--
-- 2) As funções que citam as colunas são recriadas com os nomes novos
--    (auditoria_crud_calcular_hash, auditoria_crud_antes_de_inserir,
--    verificar_cadeia_auditoria_crud). A de hash precisa de DROP + CREATE
--    porque o PostgreSQL não permite renomear parâmetros com CREATE OR REPLACE.
--
-- 3) Nova função verificar_todas_cadeias_auditoria_crud(): confere TODAS as
--    cadeias (uma por entidade), nos moldes da verificação do ledger, para a
--    rotina de verificação periódica (internal/db/auditoria_verificacao.go).
--
-- Testado em 2026-11-29 (PostgreSQL 16) sobre dados reais do esquema ANTIGO: um
-- banco com as migrations até a 146 e 72 cadeias de auditoria (179 linhas)
-- geradas pelos testes do `main`. Depois da 147: as 72 cadeias têm a mesma
-- validade de antes (71 íntegras; a 72ª é a adulteração proposital deixada pelo
-- teste antigo de detecção), o conjunto de hashes é idêntico (mesmo md5 de
-- hash/sequência/id de todas as linhas) e uma gravação nova continua a cadeia.
-- Idempotente: se as colunas já tiverem os nomes novos, nada é renomeado.
-- ============================================================================

BEGIN;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'auditoria_crud' AND column_name = 'ator_id') THEN
        ALTER TABLE auditoria_crud RENAME COLUMN ator_id TO conta_id;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'auditoria_crud' AND column_name = 'ator_tipo') THEN
        ALTER TABLE auditoria_crud RENAME COLUMN ator_tipo TO conta_tipo;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'auditoria_crud' AND column_name = 'em_nome_de_id') THEN
        ALTER TABLE auditoria_crud RENAME COLUMN em_nome_de_id TO executor_id;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'auditoria_crud' AND column_name = 'em_nome_de_tipo') THEN
        ALTER TABLE auditoria_crud RENAME COLUMN em_nome_de_tipo TO executor_tipo;
    END IF;
END $$;

ALTER INDEX IF EXISTS idx_auditoria_crud_ator RENAME TO idx_auditoria_crud_conta;

COMMENT ON COLUMN auditoria_crud.conta_id IS
    'Conta dona da ação (a academia, mesmo quando um secretário agiu em nome dela).';
COMMENT ON COLUMN auditoria_crud.conta_tipo IS
    'Tipo da conta dona da ação (academia, admin, estudante, ...).';
COMMENT ON COLUMN auditoria_crud.executor_id IS
    'Quem executou de fato quando a ação foi feita em nome de outra conta (secretário, encarregado). Vazio = a própria conta.';
COMMENT ON COLUMN auditoria_crud.executor_tipo IS
    'Tipo de quem executou de fato. Vazio = a própria conta.';

-- Função de hash: mesmos valores, mesma ordem, só os parâmetros mudam de nome.
DROP FUNCTION IF EXISTS auditoria_crud_calcular_hash(
    UUID, VARCHAR, VARCHAR, UUID, VARCHAR, VARCHAR, VARCHAR, VARCHAR, VARCHAR,
    VARCHAR, JSONB, JSONB, TEXT, TIMESTAMPTZ, INTEGER, VARCHAR);

CREATE FUNCTION auditoria_crud_calcular_hash(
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
    p_hash_anterior   VARCHAR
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
                COALESCE(p_hash_anterior, '')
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
    IF v_chave IS NOT NULL THEN
        RAISE EXCEPTION
            'auditoria_crud não aceita a chave "%" (senha, hash de senha e código de verificação nunca entram na auditoria).', v_chave
            USING ERRCODE = '45001';
    END IF;

    -- Serializa as gravações da MESMA entidade até o fim da transação, para
    -- que duas concorrentes não leiam o mesmo "último" e bifurquem a cadeia.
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
        NEW.ocorrido_em, NEW.sequencia, NEW.hash_anterior
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Verificação da cadeia de UMA entidade (equivalente a verify_hash_chain).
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
            v_linha.ocorrido_em, v_linha.sequencia, v_linha.hash_anterior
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

-- Verificação de TODAS as cadeias: uma linha por entidade. Quem chama decide o
-- que fazer com as quebradas (alerta). Uma cadeia vazia não existe: entidade
-- só aparece se tiver ao menos uma linha de auditoria.
CREATE OR REPLACE FUNCTION verificar_todas_cadeias_auditoria_crud()
RETURNS TABLE(
    entidade_tipo         VARCHAR,
    entidade_id           VARCHAR,
    is_valid              BOOLEAN,
    quebrada_na_sequencia INTEGER,
    message               TEXT
) AS $$
DECLARE
    v_entidade RECORD;
    v_resultado RECORD;
BEGIN
    FOR v_entidade IN
        SELECT DISTINCT a.entidade_tipo AS tipo, a.entidade_id AS id
        FROM auditoria_crud a
        ORDER BY 1, 2
    LOOP
        SELECT v.is_valid AS ok, v.quebrada_na_sequencia AS seq, v.message AS msg
          INTO v_resultado
          FROM verificar_cadeia_auditoria_crud(v_entidade.tipo, v_entidade.id) v;

        entidade_tipo         := v_entidade.tipo;
        entidade_id           := v_entidade.id;
        is_valid              := v_resultado.ok;
        quebrada_na_sequencia := v_resultado.seq;
        message               := v_resultado.msg;
        RETURN NEXT;
    END LOOP;
END;
$$ LANGUAGE plpgsql STABLE;

COMMIT;

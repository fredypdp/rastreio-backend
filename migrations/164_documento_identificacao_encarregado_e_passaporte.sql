-- ============================================================================
-- MIGRATION 164 — Documento de identificação (Plano de Atualizações 2, Parte 9)
-- ============================================================================
--
-- 1) O BI (ou passaporte) do ENCARREGADO e o PDF passam a ser da CONTA dele
--    (projection_contas_pessoa), uma vez só, não importa quantos educandos tenha.
-- 2) Migra (regra 23) o que hoje está nos documentos de matrícula do estudante.
--    O que não se resolve sem escolher em silêncio fica em
--    encarregado_documentos_a_resolver (nada se perde).
-- 3) Remove do estudante bilhete_identidade_encarregado e documentos.bi_encarregado.
--    O ledger antigo não é reescrito: a projeção passa a ignorar esses campos.
-- 4) Passaporte do estudante e configuração "aceitar passaporte" por academia.
--
-- Roda do zero em banco vazio e em banco com dados.
-- ============================================================================

BEGIN;

-- ── 1) documento na conta do encarregado ────────────────────────────────────
ALTER TABLE projection_contas_pessoa ADD COLUMN IF NOT EXISTS documento_tipo VARCHAR(12);
ALTER TABLE projection_contas_pessoa ADD COLUMN IF NOT EXISTS documento_numero VARCHAR(50);
ALTER TABLE projection_contas_pessoa ADD COLUMN IF NOT EXISTS documento_arquivo JSONB;

ALTER TABLE projection_contas_pessoa DROP CONSTRAINT IF EXISTS contas_pessoa_documento_check;
ALTER TABLE projection_contas_pessoa ADD CONSTRAINT contas_pessoa_documento_check CHECK (
    (documento_tipo IS NULL AND documento_numero IS NULL AND documento_arquivo IS NULL)
    OR (tipo = 'encarregado' AND documento_tipo IN ('bi', 'passaporte')
        AND documento_numero IS NOT NULL AND btrim(documento_numero) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_encarregado_documento
    ON projection_contas_pessoa (documento_tipo, lower(btrim(documento_numero)))
    WHERE tipo = 'encarregado' AND status <> 'deletado' AND documento_numero IS NOT NULL;

CREATE TABLE IF NOT EXISTS encarregado_documentos_a_resolver (
    id               BIGSERIAL   PRIMARY KEY,
    encarregado_id   UUID,
    estudante_id     UUID        NOT NULL,
    codigo_estudante VARCHAR(50) NOT NULL,
    codigo_academia  VARCHAR(50),
    numero           VARCHAR(50),
    arquivo          JSONB,
    motivo           VARCHAR(40) NOT NULL CHECK (motivo IN
        ('numeros_diferentes', 'sem_encarregado', 'numero_de_outro_encarregado', 'sem_numero')),
    criado_em        TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resolvido_em     TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_encarregado_docs_resolver
    ON encarregado_documentos_a_resolver (encarregado_id) WHERE resolvido_em IS NULL;

ALTER TABLE projection_estudantes ADD COLUMN IF NOT EXISTS passaporte VARCHAR(50);
-- A view usa a coluna que vai sair: é recriada no fim.
DROP VIEW IF EXISTS v_estudante_completo;

-- ── 2) migração dos dados ───────────────────────────────────────────────────
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                    WHERE table_name = 'projection_estudantes' AND column_name = 'bilhete_identidade_encarregado') THEN
        RETURN;
    END IF;

    CREATE TEMP TABLE mig164 ON COMMIT DROP AS
    SELECT e.id AS estudante_id, e.codigo_estudante, e.codigo_academia, e.created_at,
           NULLIF(btrim(e.bilhete_identidade_encarregado), '') AS numero,
           e.documentos -> 'bi_encarregado' AS arquivo,
           (SELECT x.encarregado_id
              FROM projection_encarregado_educandos x
              JOIN projection_contas_pessoa c ON c.id = x.encarregado_id AND c.status <> 'deletado'
             WHERE x.estudante_id = e.id
             ORDER BY (x.desvinculado_em IS NULL) DESC, x.vinculado_em DESC
             LIMIT 1) AS encarregado_id
      FROM projection_estudantes e
     WHERE NULLIF(btrim(e.bilhete_identidade_encarregado), '') IS NOT NULL
        OR e.documentos ? 'bi_encarregado';

    -- Encarregados com UM só número, que nenhum outro encarregado reclama.
    CREATE TEMP TABLE mig164_ok ON COMMIT DROP AS
    WITH por_conta AS (
        SELECT encarregado_id, lower(numero) AS chave
          FROM mig164 WHERE encarregado_id IS NOT NULL AND numero IS NOT NULL
         GROUP BY encarregado_id, lower(numero)
    ), unicos AS (
        SELECT encarregado_id, min(chave) AS chave FROM por_conta
         GROUP BY encarregado_id HAVING count(*) = 1
    )
    SELECT u.encarregado_id, u.chave FROM unicos u
     WHERE (SELECT count(*) FROM por_conta p WHERE p.chave = u.chave) = 1;

    UPDATE projection_contas_pessoa c
       SET documento_tipo = 'bi',
           documento_numero = (SELECT m.numero FROM mig164 m
                                WHERE m.encarregado_id = ok.encarregado_id AND m.numero IS NOT NULL
                                ORDER BY m.created_at DESC LIMIT 1),
           documento_arquivo = (SELECT m.arquivo FROM mig164 m
                                 WHERE m.encarregado_id = ok.encarregado_id AND m.arquivo IS NOT NULL
                                   AND m.numero IS NOT NULL
                                 ORDER BY m.created_at DESC LIMIT 1),
           updated_at = CURRENT_TIMESTAMP
      FROM mig164_ok ok
     WHERE c.id = ok.encarregado_id AND c.tipo = 'encarregado' AND c.documento_numero IS NULL;

    INSERT INTO encarregado_documentos_a_resolver
        (encarregado_id, estudante_id, codigo_estudante, codigo_academia, numero, arquivo, motivo)
    SELECT m.encarregado_id, m.estudante_id, m.codigo_estudante, m.codigo_academia, m.numero, m.arquivo,
           CASE
               WHEN m.encarregado_id IS NULL THEN 'sem_encarregado'
               WHEN m.numero IS NULL THEN 'sem_numero'
               WHEN (SELECT count(DISTINCT lower(z.numero)) FROM mig164 z
                      WHERE z.encarregado_id = m.encarregado_id AND z.numero IS NOT NULL) > 1 THEN 'numeros_diferentes'
               ELSE 'numero_de_outro_encarregado'
           END
      FROM mig164 m
     WHERE NOT EXISTS (SELECT 1 FROM mig164_ok ok WHERE ok.encarregado_id = m.encarregado_id);

    -- ── 3) sai do estudante ─────────────────────────────────────────────────
    UPDATE projection_estudantes SET documentos = documentos - 'bi_encarregado'
     WHERE documentos ? 'bi_encarregado';
    ALTER TABLE projection_estudantes DROP CONSTRAINT IF EXISTS projection_estudantes_bilhetes_diferentes_check;
    ALTER TABLE projection_estudantes DROP COLUMN bilhete_identidade_encarregado;
END $$;

-- ── 4) passaporte do estudante e configuração da academia ───────────────────
CREATE VIEW v_estudante_completo AS
SELECT e.id,
       e.nome,
       e.codigo_estudante,
       cad.email AS email,
       cad.telefone AS telefone,
       cad.telefone_verificado AS telefone_verificado,
       cad.telefone_encarregado AS telefone_encarregado,
       cad.telefone_encarregado_verificado AS telefone_encarregado_verificado,
       e.bilhete_identidade,
       e.passaporte,
       e.codigo_academia,
       e.status,
       e.ano_superior,
       e.status_superior,
       e.version,
       e.created_at,
       e.updated_at,
       e.last_event_id,
       e.total_notas,
       e.total_faltas,
       e.total_inscricoes,
       e.curso_medio_id,
       e.curso_superior_id,
       e.genero,
       e.status_escolar_fundamental,
       e.status_escolar_medio,
       e.ano_escolar_medio,
       e.ano_escolar_fundamental,
       e.data_nascimento,
       e.semestre_atual,
       e.documentos,
       (SELECT json_agg(n.*) FROM projection_notas n WHERE n.codigo_estudante::text = e.codigo_estudante::text) AS notas,
       (SELECT json_agg(f.*) FROM projection_faltas f WHERE f.codigo_estudante::text = e.codigo_estudante::text) AS faltas,
       (SELECT json_agg(i.*) FROM projection_inscricoes i WHERE i.estudante_id = e.id) AS inscricoes
  FROM projection_estudantes e
  LEFT JOIN estudante_cadastro cad ON cad.estudante_id = e.id;

CREATE UNIQUE INDEX IF NOT EXISTS uq_estudante_passaporte_normalizado
    ON projection_estudantes (lower(btrim(passaporte)))
    WHERE passaporte IS NOT NULL AND btrim(passaporte) <> '';

ALTER TABLE projection_solicitacoes_edicao_dados_estudante
    DROP CONSTRAINT IF EXISTS projection_solicitacoes_edicao_dados_estudante_campo_check;
ALTER TABLE projection_solicitacoes_edicao_dados_estudante
    ADD CONSTRAINT projection_solicitacoes_edicao_dados_estudante_campo_check
    CHECK (campo IN ('nome', 'bilhete_identidade', 'passaporte', 'bilhete_identidade_encarregado', 'data_nascimento'));

CREATE TABLE IF NOT EXISTS academia_config_documentos (
    codigo_academia  VARCHAR(50) PRIMARY KEY,
    aceita_passaporte BOOLEAN    NOT NULL DEFAULT TRUE,
    atualizado_por   UUID,
    atualizado_em    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMIT;

-- 155_estudante_cadastro.sql
-- Plano de Atualizações 1, Parte 2B, entrega 2B-5 — o cadastro do estudante
-- (contato: e-mail, telefone, telefone do encarregado e as verificações dos
-- telefones) sai da projeção e do ledger e passa para `estudante_cadastro`,
-- tabela CRUD com auditoria (db.TabelasCRUD, regras 17 a 20). O evento de
-- criação do estudante passa a levar só a identidade e o vínculo.
--
-- Sem chave estrangeira para projection_estudantes: uma tabela CRUD nunca pode
-- depender de uma tabela reconstruível (o `rebuild` apaga a projeção).

CREATE TABLE IF NOT EXISTS estudante_cadastro (
    estudante_id                    UUID PRIMARY KEY,
    email                           VARCHAR(255),
    telefone                        VARCHAR(20),
    telefone_verificado             BOOLEAN NOT NULL DEFAULT FALSE,
    telefone_encarregado            VARCHAR(20),
    telefone_encarregado_verificado BOOLEAN NOT NULL DEFAULT FALSE,
    created_at                      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at                      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT estudante_cadastro_telefone_minimo_check CHECK (
        NULLIF(btrim(COALESCE(telefone, '')), '') IS NOT NULL
        OR NULLIF(btrim(COALESCE(telefone_encarregado, '')), '') IS NOT NULL
    ),
    CONSTRAINT estudante_cadastro_telefones_diferentes_check CHECK (
        telefone IS NULL OR telefone_encarregado IS NULL OR telefone <> telefone_encarregado
    )
);

CREATE INDEX IF NOT EXISTS idx_estudante_cadastro_email
    ON estudante_cadastro (email)
    WHERE email IS NOT NULL;

COMMENT ON TABLE estudante_cadastro IS
    'Contato do estudante (2B-5). Tabela CRUD: nunca é reconstruída pelo ledger; alterações são auditadas na auditoria_crud, só com os nomes dos campos.';

-- Copia o contato que existe hoje na projeção (única cópia dele: os eventos
-- antigos também o levam, mas a projeção tem o valor vigente).
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
         WHERE table_name = 'projection_estudantes' AND column_name = 'telefone'
    ) THEN
        INSERT INTO estudante_cadastro
            (estudante_id, email, telefone, telefone_verificado, telefone_encarregado, telefone_encarregado_verificado)
        SELECT id, email, telefone, COALESCE(telefone_verificado, FALSE),
               telefone_encarregado, COALESCE(telefone_encarregado_verificado, FALSE)
          FROM projection_estudantes
        ON CONFLICT (estudante_id) DO NOTHING;
    END IF;
END $$;

-- As duas views dependem das colunas que saem: recriadas lendo da tabela nova.
DROP VIEW IF EXISTS v_estudante_completo;
DROP VIEW IF EXISTS v_estudantes_com_cursos;

ALTER TABLE projection_estudantes
    DROP COLUMN IF EXISTS email,
    DROP COLUMN IF EXISTS telefone,
    DROP COLUMN IF EXISTS telefone_verificado,
    DROP COLUMN IF EXISTS telefone_encarregado,
    DROP COLUMN IF EXISTS telefone_encarregado_verificado;

CREATE VIEW v_estudantes_com_cursos AS
SELECT e.id,
       e.nome,
       e.codigo_estudante,
       cad.email,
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
  LEFT JOIN estudante_cadastro cad ON cad.estudante_id = e.id
  LEFT JOIN projection_cursos cm ON e.curso_medio_id = cm.id AND cm.deleted_at IS NULL
  LEFT JOIN projection_cursos cs ON e.curso_superior_id = cs.id AND cs.deleted_at IS NULL;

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
       e.bilhete_identidade_encarregado,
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

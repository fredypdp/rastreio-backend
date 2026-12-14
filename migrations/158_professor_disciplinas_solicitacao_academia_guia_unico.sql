-- 158_professor_disciplinas_solicitacao_academia_guia_unico.sql
-- Tarefa 149 — professor com disciplinas (matéria + ano acadêmico) no cadastro e vínculo
-- de turma na gestão de turma; cadastro de academia por solicitação -> aprovação;
-- controle do documento NIF; guia de avaliação final passa a ser um arquivo só.

-- ── 1. Disciplinas do professor ─────────────────────────────────────────────
-- O que o professor PODE lecionar: uma matéria disciplinar num ano acadêmico. O curso
-- vem da própria matéria (médio e superior: a matéria pertence a UM curso e tem UM ano;
-- fundamental: a matéria tem vários anos e o professor escolhe em quais leciona).
-- O vínculo com a turma (projection_professor_vinculos) só pode existir se o professor
-- tem a disciplina (matéria + ano da turma). Tabela CRUD, mesma família das contas.
CREATE TABLE IF NOT EXISTS projection_professor_disciplinas (
    id              UUID         PRIMARY KEY,
    professor_id    UUID         NOT NULL,
    codigo_academia VARCHAR(50)  NOT NULL,
    materia_id      UUID         NOT NULL,
    ano_academico   VARCHAR(40)  NOT NULL,
    atribuido_por   UUID,
    atribuido_em    TIMESTAMPTZ  NOT NULL,
    removido_em     TIMESTAMPTZ,
    removido_por    UUID,
    motivo_remocao  TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_professor_disciplina_ativa
    ON projection_professor_disciplinas (professor_id, materia_id, ano_academico) WHERE removido_em IS NULL;
CREATE INDEX IF NOT EXISTS idx_professor_disciplinas_habilitados
    ON projection_professor_disciplinas (codigo_academia, materia_id, ano_academico) WHERE removido_em IS NULL;

COMMENT ON TABLE projection_professor_disciplinas IS
    'Disciplinas (matéria + ano acadêmico) que o professor pode lecionar. Tabela CRUD; histórico preservado (removido_em).';

-- ── 2. Guia de avaliação final: um arquivo por academia ─────────────────────
-- A Tarefa 148 guardava versões; por decisão do dono do produto um novo envio SUBSTITUI o
-- arquivo. Fica a linha mais recente de cada academia; `versao` vira o contador de envios
-- (quantas vezes o guia foi enviado) e a auditoria guarda cada envio (regra 17). Arquivos
-- antigos no storage, se houver mais de uma versão, ficam sem uso (ver documento da tarefa).
DELETE FROM guias_avaliacao_final g
 WHERE g.versao < (SELECT MAX(x.versao) FROM guias_avaliacao_final x WHERE x.codigo_academia = g.codigo_academia);
ALTER TABLE guias_avaliacao_final DROP CONSTRAINT IF EXISTS guias_avaliacao_final_codigo_academia_versao_key;
CREATE UNIQUE INDEX IF NOT EXISTS ux_guias_avaliacao_final_academia ON guias_avaliacao_final (codigo_academia);

-- ── 3. Solicitação de cadastro de academia ──────────────────────────────────
-- O cadastro independente (rota oculta, link enviado diretamente) vira SOLICITAÇÃO que um
-- administrador FPP aprova ou reprova. A solicitação NÃO guarda senha nem cria conta; na
-- aprovação o sistema cria a academia com senha temporária gerada e a envia por e-mail.
CREATE TABLE IF NOT EXISTS solicitacoes_cadastro_academia (
    id                UUID         PRIMARY KEY,
    status            VARCHAR(12)  NOT NULL DEFAULT 'pendente' CHECK (status IN ('pendente', 'aprovada', 'reprovada')),
    nivel             VARCHAR(20)  NOT NULL,
    tipo              VARCHAR(10)  NOT NULL,
    nome              VARCHAR(255) NOT NULL,
    nif               VARCHAR(30)  NOT NULL,
    provincia         VARCHAR(60)  NOT NULL,
    endereco          VARCHAR(255) NOT NULL,
    telefone          VARCHAR(30),
    email             VARCHAR(255) NOT NULL,
    website           VARCHAR(255),
    nivel_escolar     VARCHAR(20),
    cursos            JSONB        NOT NULL DEFAULT '[]'::jsonb,
    anos_academicos   JSONB        NOT NULL DEFAULT '[]'::jsonb,
    alvara_path       TEXT,
    criada_em         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    criada_ip         VARCHAR(64),
    analisada_por     UUID,
    analisada_em      TIMESTAMPTZ,
    motivo_reprovacao TEXT,
    codigo_academia   VARCHAR(50),
    academia_id       UUID
);

CREATE INDEX IF NOT EXISTS idx_solicitacoes_cadastro_academia_status ON solicitacoes_cadastro_academia (status, criada_em);
-- Uma solicitação pendente por e-mail: evita enchente de pedidos iguais.
CREATE UNIQUE INDEX IF NOT EXISTS ux_solicitacao_cadastro_academia_pendente_email
    ON solicitacoes_cadastro_academia (lower(email)) WHERE status = 'pendente';

COMMENT ON TABLE solicitacoes_cadastro_academia IS
    'Pedido de cadastro de academia (rota pública oculta) aguardando aprovação do FPP. Tabela CRUD; nunca guarda senha.';

-- ── 4. Documento NIF da academia ────────────────────────────────────────────
-- O PDF do NIF (alvará) deixou de ser obrigatório quando o NIF é preenchido: a academia fica
-- com "anexação do documento NIF pendente" até anexá-lo. Esta tabela registra QUANDO foi
-- anexado (sem ela só o storage sabia). Sem linha + NIF preenchido = pendente.
-- As academias que já existem ficam como anexadas: antes desta tarefa o estado não era
-- guardado e não há como verificar o storage numa migration.
CREATE TABLE IF NOT EXISTS academia_documento_nif (
    codigo_academia VARCHAR(50)  PRIMARY KEY,
    anexado_em      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    anexado_por     VARCHAR(80)
);

INSERT INTO academia_documento_nif (codigo_academia, anexado_em, anexado_por)
SELECT codigo_academia, now(), 'migracao_158'
  FROM projection_academias
ON CONFLICT (codigo_academia) DO NOTHING;

COMMENT ON TABLE academia_documento_nif IS
    'Academias com o documento NIF (PDF) anexado. Tabela CRUD. Sem linha e com NIF preenchido: anexação pendente.';

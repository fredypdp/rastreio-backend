-- 150_modulos_assinaturas.sql
-- Parte 9 do Plano de Atualizações 1: módulos, preços editáveis, períodos de
-- assinatura, excedente de estudantes e reserva de vagas de cadastro.
--
-- Regra 17/18 (Parte 2B): o que é CRUD fica em tabelas próprias com auditoria
-- (preços, versões de preço, alteração pendente, reservas de vaga); os
-- períodos de assinatura e o excedente são derivados do ledger (agregado
-- "Financeiro") e são reconstruídos pela FinanceiroProjection.

-- 1) A confirmação por código por e-mail da alteração de preço reaproveita o
--    desafio de duas etapas (Tarefa 122) com uma finalidade nova.
ALTER TABLE dois_fatores_desafios DROP CONSTRAINT IF EXISTS chk_dois_fatores_finalidade;
ALTER TABLE dois_fatores_desafios
    ADD CONSTRAINT chk_dois_fatores_finalidade
    CHECK (finalidade IN ('ativacao', 'desativacao', 'login', 'alteracao_preco'));

-- 2) Preços vigentes (CRUD). Os valores iniciais vêm do catálogo no código e
--    são carregados na subida do servidor (INSERT ... ON CONFLICT DO NOTHING).
CREATE TABLE IF NOT EXISTS modulos_precos (
    chave          VARCHAR(80)   PRIMARY KEY,
    valor          NUMERIC(14,2) NOT NULL CHECK (valor > 0),
    versao         INTEGER       NOT NULL DEFAULT 1 CHECK (versao >= 1),
    atualizado_em  TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    atualizado_por UUID
);

-- 3) Versões de preço: uma linha por alteração, nunca apagada.
CREATE TABLE IF NOT EXISTS modulos_precos_versoes (
    id                BIGSERIAL     PRIMARY KEY,
    chave             VARCHAR(80)   NOT NULL REFERENCES modulos_precos(chave),
    versao            INTEGER       NOT NULL,
    valor_anterior    NUMERIC(14,2),
    valor_novo        NUMERIC(14,2) NOT NULL CHECK (valor_novo > 0),
    alterado_por      UUID,
    alterado_por_nome VARCHAR(255),
    motivo            TEXT          NOT NULL,
    criado_em         TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_modulos_precos_versoes UNIQUE (chave, versao)
);

-- 4) Alteração de preço aguardando o código por e-mail. Só vira versão depois
--    de o código ser confirmado.
CREATE TABLE IF NOT EXISTS modulos_precos_alteracoes (
    id             UUID          PRIMARY KEY,
    desafio_id     UUID          NOT NULL,
    admin_id       UUID          NOT NULL,
    chave          VARCHAR(80)   NOT NULL REFERENCES modulos_precos(chave),
    valor_anterior NUMERIC(14,2) NOT NULL,
    valor_novo     NUMERIC(14,2) NOT NULL CHECK (valor_novo > 0),
    motivo         TEXT          NOT NULL,
    criada_em      TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    concluida_em   TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_modulos_precos_alteracoes_admin
    ON modulos_precos_alteracoes (admin_id, criada_em DESC);

-- 5) Períodos de assinatura (projeção do ledger). Cada período congela os
--    preços vigentes na contratação e o limite de estudantes.
CREATE TABLE IF NOT EXISTS modulos_periodos (
    id                UUID          PRIMARY KEY,
    codigo_academia   VARCHAR(50)   NOT NULL,
    modulo            VARCHAR(30)   NOT NULL,
    plano             VARCHAR(30)   NOT NULL,
    origem            VARCHAR(20)   NOT NULL CHECK (origem IN ('plataforma', 'manual', 'demonstracao')),
    inicio            TIMESTAMPTZ   NOT NULL,
    fim               TIMESTAMPTZ   NOT NULL,
    limite_contratado INTEGER       NOT NULL DEFAULT 0 CHECK (limite_contratado >= 0),
    limite            INTEGER       NOT NULL DEFAULT 0 CHECK (limite >= 0),
    preco_fixo        NUMERIC(14,2),
    preco_unitario    NUMERIC(14,2),
    valor             NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (valor >= 0),
    cobranca_id       UUID,
    cancelado_em      TIMESTAMPTZ,
    cancelado_por     UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_event_id     UUID,
    CONSTRAINT chk_modulos_periodos_datas CHECK (fim > inicio)
);
CREATE INDEX IF NOT EXISTS idx_modulos_periodos_academia_modulo
    ON modulos_periodos (codigo_academia, modulo, fim);
-- A demonstração é ativada uma única vez por academia e módulo.
CREATE UNIQUE INDEX IF NOT EXISTS uq_modulos_periodos_demonstracao
    ON modulos_periodos (codigo_academia, modulo) WHERE origem = 'demonstracao';

-- 6) Excedente pago (projeção do ledger): quanto cada período ganhou de limite.
CREATE TABLE IF NOT EXISTS modulos_excedentes (
    id               UUID          PRIMARY KEY,
    periodo_id       UUID          NOT NULL REFERENCES modulos_periodos(id) ON DELETE CASCADE,
    codigo_academia  VARCHAR(50)   NOT NULL,
    modulo           VARCHAR(30)   NOT NULL,
    quantidade       INTEGER       NOT NULL CHECK (quantidade > 0),
    meses_restantes  INTEGER       NOT NULL CHECK (meses_restantes >= 0),
    valor            NUMERIC(14,2) NOT NULL CHECK (valor >= 0),
    cobranca_id      UUID,
    aplicado_em      TIMESTAMPTZ   NOT NULL,
    last_event_id    UUID
);
CREATE INDEX IF NOT EXISTS idx_modulos_excedentes_periodo ON modulos_excedentes (periodo_id);

-- 7) Reserva de vaga de cadastro (CRUD, curta duração). O cadastro reserva a
--    vaga ANTES de gravar o estudante; a reserva conta enquanto o estudante
--    ainda não aparece na projeção. Garante que dois cadastros ao mesmo tempo
--    não passem do limite.
CREATE TABLE IF NOT EXISTS cadastro_vagas_reservas (
    id              UUID         PRIMARY KEY,
    codigo_academia VARCHAR(50)  NOT NULL,
    estudante_id    UUID,
    criada_em       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    liberada_em     TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_cadastro_vagas_reservas_academia
    ON cadastro_vagas_reservas (codigo_academia) WHERE liberada_em IS NULL;

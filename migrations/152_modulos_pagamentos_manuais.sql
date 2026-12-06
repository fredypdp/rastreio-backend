-- 152_modulos_pagamentos_manuais.sql
-- Parte 11 do Plano de Atualizações 1: pagamento manual. O administrador FPP
-- marca como paga, fora do sistema, uma cobrança do Spuri (módulo ou excedente)
-- ou atribui um módulo que a academia pagou por fora. Cada marcação passa pelo
-- código de 6 dígitos enviado por e-mail (verificação de duas etapas, finalidade
-- "pagamento_manual").
--
-- Regra 17/18 (Parte 2B): a solicitação é CRUD (uma intenção com código de
-- confirmação) e tem auditoria. O dinheiro e os seus efeitos continuam no
-- ledger (cobrança do contexto Spuri e período ativado).

CREATE TABLE IF NOT EXISTS modulos_pagamentos_manuais (
    id              UUID          PRIMARY KEY,
    tipo            VARCHAR(20)   NOT NULL CHECK (tipo IN ('cobranca', 'atribuicao')),
    desafio_id      UUID          NOT NULL,
    admin_id        UUID          NOT NULL,
    academia_id     UUID          NOT NULL,
    codigo_academia VARCHAR(50)   NOT NULL,
    -- Pedido a que a marcação se refere (tipo cobranca) ou pedido a criar
    -- (tipo atribuicao): o id é reservado já na solicitação para que repetir a
    -- confirmação nunca crie um segundo pedido.
    pedido_id       UUID          NOT NULL,
    -- Cobrança a marcar (tipo cobranca) ou cobrança criada (atribuicao).
    cobranca_id     UUID,
    modulo          VARCHAR(30),
    plano           VARCHAR(30),
    limite          INTEGER       CHECK (limite IS NULL OR limite > 0),
    valor           NUMERIC(14,2) NOT NULL CHECK (valor > 0),
    -- Cotação congelada na solicitação (atribuição manual).
    cotacao         JSONB,
    -- Início combinado (atribuição manual), nunca no futuro.
    inicio          TIMESTAMPTZ,
    -- motivo, forma_pagamento, referencia_externa e data_pagamento.
    dados           JSONB         NOT NULL,
    criada_em       TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expira_em       TIMESTAMPTZ   NOT NULL,
    concluida_em    TIMESTAMPTZ,
    resultado       JSONB
);

CREATE INDEX IF NOT EXISTS idx_modulos_pagamentos_manuais_admin
    ON modulos_pagamentos_manuais (admin_id, criada_em DESC);
CREATE INDEX IF NOT EXISTS idx_modulos_pagamentos_manuais_academia
    ON modulos_pagamentos_manuais (codigo_academia, criada_em DESC);

-- Atribuição manual: o pedido nasce sem método de pagamento no provedor e com a
-- data de início combinada.
ALTER TABLE modulos_pedidos DROP CONSTRAINT IF EXISTS modulos_pedidos_metodo_check;
ALTER TABLE modulos_pedidos ADD CONSTRAINT modulos_pedidos_metodo_check
    CHECK (metodo IN ('REF', 'GPO', 'GPO_QR', 'MANUAL'));
ALTER TABLE modulos_pedidos ADD COLUMN IF NOT EXISTS inicio_manual TIMESTAMPTZ;

-- Nova finalidade do código por e-mail: confirmar uma marcação de pagamento manual.
ALTER TABLE dois_fatores_desafios DROP CONSTRAINT IF EXISTS chk_dois_fatores_finalidade;
ALTER TABLE dois_fatores_desafios
    ADD CONSTRAINT chk_dois_fatores_finalidade
    CHECK (finalidade IN ('ativacao', 'desativacao', 'login', 'alteracao_preco', 'pagamento_manual'));

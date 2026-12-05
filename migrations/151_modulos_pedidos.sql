-- 151_modulos_pedidos.sql
-- Parte 10 do Plano de Atualizações 1: contratação paga de módulos e compra de
-- excedente de estudantes.
--
-- Regra 17/18 (Parte 2B): o pedido é CRUD (a intenção de compra da academia,
-- com a cotação congelada na criação) e tem auditoria. O dinheiro e os seus
-- efeitos continuam no ledger: a cobrança é do agregado "Financeiro" (contexto
-- Spuri) e o período ativado ou o excedente aplicado são eventos desse mesmo
-- agregado. Esta tabela só liga uma cobrança ao que ela compra.

CREATE TABLE IF NOT EXISTS modulos_pedidos (
    id               UUID          PRIMARY KEY,
    academia_id      UUID          NOT NULL,
    codigo_academia  VARCHAR(50)   NOT NULL,
    tipo             VARCHAR(20)   NOT NULL CHECK (tipo IN ('contratacao', 'excedente')),
    modulo           VARCHAR(30),
    plano            VARCHAR(30),
    limite           INTEGER       CHECK (limite IS NULL OR limite > 0),
    quantidade       INTEGER       CHECK (quantidade IS NULL OR quantidade > 0),
    valor            NUMERIC(14,2) NOT NULL CHECK (valor > 0),
    metodo           VARCHAR(10)   NOT NULL CHECK (metodo IN ('REF', 'GPO', 'GPO_QR')),
    -- Cotação congelada no momento do pedido (Cotacao ou CotacaoExcedente).
    cotacao          JSONB         NOT NULL,
    -- Preenchida quando a cobrança é emitida no provedor do Spuri.
    cobranca_id      UUID,
    criado_por       UUID          NOT NULL,
    criado_em        TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- O efeito do pagamento (módulo ativado ou limite somado) foi aplicado.
    aplicado_em      TIMESTAMPTZ,
    resultado        JSONB,
    cancelado_em     TIMESTAMPTZ,
    cancelado_motivo VARCHAR(300),
    -- A emissão da cobrança falhou ou o pedido foi encerrado sem pagamento.
    encerrado_em     TIMESTAMPTZ,
    encerrado_motivo VARCHAR(300),
    CONSTRAINT chk_modulos_pedidos_contratacao CHECK (
        tipo <> 'contratacao' OR (modulo IS NOT NULL AND plano IS NOT NULL)),
    CONSTRAINT chk_modulos_pedidos_excedente CHECK (
        tipo <> 'excedente' OR quantidade IS NOT NULL)
);

-- Uma cobrança paga um único pedido.
CREATE UNIQUE INDEX IF NOT EXISTS uq_modulos_pedidos_cobranca
    ON modulos_pedidos (cobranca_id) WHERE cobranca_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_modulos_pedidos_academia
    ON modulos_pedidos (codigo_academia, criado_em DESC);

-- Pedidos ainda abertos da academia (nem aplicados, nem cancelados, nem encerrados).
CREATE INDEX IF NOT EXISTS idx_modulos_pedidos_abertos
    ON modulos_pedidos (codigo_academia, tipo, modulo)
    WHERE aplicado_em IS NULL AND cancelado_em IS NULL AND encerrado_em IS NULL;

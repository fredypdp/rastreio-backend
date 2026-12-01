-- 149: reserva de dívida (Parte 8 do Plano de Atualizações 1, Garantia 3).
--
-- Uma dívida (mensalidade: academia+estudante+ano letivo+mês; serviço extra:
-- inscrição+tipo+ano+mês) nunca pode ter duas cobranças abertas. Antes desta
-- migração a regra era só "consultar e depois criar", sem restrição no banco:
-- 12 pedidos simultâneos geravam 10 cobranças para o mesmo mês.
--
-- A chave primária é a própria dívida. A reserva é tomada antes de a cobrança
-- ser gravada e se refaz sozinha quando a cobrança que a segurava terminou sem
-- pagamento (cancelada, falhada, expirada) ou nunca chegou a existir (processo
-- caiu a meio) e a reserva já é antiga. Tabela OPERACIONAL: não é projeção, não
-- se reconstrói do ledger e não entra no rebuild.
CREATE TABLE IF NOT EXISTS financeiro_dividas_reservas (
    chave        TEXT        PRIMARY KEY,
    charge_id    UUID        NOT NULL,
    reservada_em TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fin_dividas_reservas_charge
    ON financeiro_dividas_reservas (charge_id);

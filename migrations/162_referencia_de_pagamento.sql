-- Plano 2, Parte 34: recupera a entidade e a referência das cobranças por
-- referência já criadas. A consulta ao provedor substituía a resposta guardada
-- na projeção, mas o ledger conserva a resposta original de cada evento. O
-- ledger não é alterado; só a projeção ganha o bloco payload.referencia.
-- Idempotente: cobranças que já têm o bloco não são tocadas.
WITH origem AS (
    SELECT DISTINCT ON (l.aggregate_id)
           l.aggregate_id,
           b.entidade,
           b.numero,
           b.valido_ate
    FROM spuri_ledger l
    CROSS JOIN LATERAL (VALUES
        (1, l.payload #>> '{response,entity_id}',
            l.payload #>> '{response,reference_id}',
            NULL::text),
        (2, l.payload #>> '{response,responseStatus,reference,entity}',
            l.payload #>> '{response,responseStatus,reference,referenceNumber}',
            l.payload #>> '{response,responseStatus,reference,dueDate}'),
        (3, l.payload #>> '{response,reference,entity}',
            l.payload #>> '{response,reference,referenceNumber}',
            l.payload #>> '{response,reference,dueDate}'),
        (4, l.payload #>> '{response,payment,reference,entity}',
            l.payload #>> '{response,payment,reference,referenceNumber}',
            l.payload #>> '{response,payment,reference,dueDate}'),
        (5, l.payload #>> '{response,payment,transactionEvents,-1,responseStatus,reference,entity}',
            l.payload #>> '{response,payment,transactionEvents,-1,responseStatus,reference,referenceNumber}',
            l.payload #>> '{response,payment,transactionEvents,-1,responseStatus,reference,dueDate}')
    ) AS b(ordem, entidade, numero, valido_ate)
    WHERE l.aggregate_type = 'Financeiro'
      AND upper(COALESCE(l.payload ->> 'payment_method', '')) LIKE 'REF%'
      AND COALESCE(b.entidade, '') <> ''
      AND COALESCE(b.numero, '') <> ''
    ORDER BY l.aggregate_id, l.id, b.ordem
)
UPDATE financeiro_cobrancas c
SET payload = c.payload || jsonb_build_object('referencia', jsonb_strip_nulls(jsonb_build_object(
        'entidade', o.entidade,
        'numero', o.numero,
        'valido_ate', NULLIF(o.valido_ate, ''))))
FROM origem o
WHERE c.id = o.aggregate_id
  AND NOT (c.payload ? 'referencia');

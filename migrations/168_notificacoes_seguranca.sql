-- Plano 1, Parte 22: códigos por SMS e troca de contacto confirmada no contacto antigo.
BEGIN;

ALTER TABLE dois_fatores_desafios DROP CONSTRAINT IF EXISTS chk_dois_fatores_finalidade;
ALTER TABLE dois_fatores_desafios
    ADD CONSTRAINT chk_dois_fatores_finalidade
    CHECK (finalidade IN ('ativacao', 'desativacao', 'login', 'alteracao_preco', 'pagamento_manual',
                          'verificacao_telefone', 'recuperacao_sms', 'troca_email', 'troca_telefone'));

-- A troca pedida fica presa ao desafio: o código só vale para ESTE novo valor.
CREATE TABLE IF NOT EXISTS contato_alteracoes_pendentes (
    desafio_id     UUID         PRIMARY KEY,
    user_id        UUID         NOT NULL,
    user_type      VARCHAR(20)  NOT NULL,
    campo          VARCHAR(10)  NOT NULL CHECK (campo IN ('email', 'telefone')),
    novo_valor     VARCHAR(254) NOT NULL,
    contato_antigo VARCHAR(254) NOT NULL,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    UNIQUE (user_id, user_type, campo)
);

COMMIT;

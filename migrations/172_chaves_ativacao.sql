-- 172_chaves_ativacao.sql
-- Plano de Atualizações 2, Parte 48 — link de ativação no lugar da senha por
-- e-mail.
--
-- Cada linha é um link enviado: guarda-se só o SHA-256 da chave (32 bytes
-- aleatórios), o e-mail para onde foi e o prazo (72 horas). Uma conta tem no
-- máximo uma chave em aberto.
--
-- A tabela é CRUD (db.TabelasCRUD) e não tem chave estrangeira para projeções.
--
-- A invalidação está em gatilhos para valer em TODOS os caminhos que mudam a
-- conta (os de hoje e os que vierem): trocar a senha, desativar ou excluir a
-- conta e trocar o e-mail matam a chave em aberto.

CREATE TABLE IF NOT EXISTS chaves_ativacao (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chave_hash        CHAR(64)     NOT NULL UNIQUE,
    conta_tipo        VARCHAR(20)  NOT NULL
        CHECK (conta_tipo IN ('admin', 'academia', 'secretario', 'professor')),
    conta_id          UUID         NOT NULL,
    email             VARCHAR(255) NOT NULL,
    criada_em         TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expira_em         TIMESTAMPTZ  NOT NULL,
    usada_em          TIMESTAMPTZ,
    invalidada_em     TIMESTAMPTZ,
    invalidada_motivo VARCHAR(40)
);

COMMENT ON TABLE chaves_ativacao IS
    'Links de ativação de conta (Plano 2, Parte 48). CRUD. Só o hash da chave; nunca a chave.';

CREATE UNIQUE INDEX IF NOT EXISTS uq_chaves_ativacao_em_aberto
    ON chaves_ativacao (conta_tipo, conta_id)
    WHERE usada_em IS NULL AND invalidada_em IS NULL;

CREATE INDEX IF NOT EXISTS idx_chaves_ativacao_conta ON chaves_ativacao (conta_id);

CREATE OR REPLACE FUNCTION invalidar_chaves_ativacao(p_conta UUID, p_motivo TEXT)
RETURNS VOID LANGUAGE sql AS $$
    UPDATE chaves_ativacao
       SET invalidada_em = CURRENT_TIMESTAMP, invalidada_motivo = p_motivo
     WHERE conta_id = p_conta AND usada_em IS NULL AND invalidada_em IS NULL;
$$;

CREATE OR REPLACE FUNCTION chaves_ativacao_senha_trocada()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    PERFORM invalidar_chaves_ativacao(NEW.conta_id, 'senha_alterada');
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION chaves_ativacao_conta_alterada()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        PERFORM invalidar_chaves_ativacao(OLD.id, 'conta_removida');
        RETURN OLD;
    END IF;
    IF NEW.status IS DISTINCT FROM OLD.status AND NEW.status <> 'ativo' THEN
        PERFORM invalidar_chaves_ativacao(NEW.id, 'conta_desativada');
    END IF;
    IF lower(COALESCE(NEW.email, '')) IS DISTINCT FROM lower(COALESCE(OLD.email, '')) THEN
        PERFORM invalidar_chaves_ativacao(NEW.id, 'email_alterado');
    END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS trg_chaves_ativacao_senha ON credenciais_conta;
CREATE TRIGGER trg_chaves_ativacao_senha
    AFTER UPDATE OF senha_hash ON credenciais_conta
    FOR EACH ROW WHEN (OLD.senha_hash IS DISTINCT FROM NEW.senha_hash)
    EXECUTE FUNCTION chaves_ativacao_senha_trocada();

DROP TRIGGER IF EXISTS trg_chaves_ativacao_admin ON projection_admins;
CREATE TRIGGER trg_chaves_ativacao_admin
    AFTER UPDATE OR DELETE ON projection_admins
    FOR EACH ROW EXECUTE FUNCTION chaves_ativacao_conta_alterada();

DROP TRIGGER IF EXISTS trg_chaves_ativacao_academia ON projection_academias;
CREATE TRIGGER trg_chaves_ativacao_academia
    AFTER UPDATE OR DELETE ON projection_academias
    FOR EACH ROW EXECUTE FUNCTION chaves_ativacao_conta_alterada();

DROP TRIGGER IF EXISTS trg_chaves_ativacao_conta_pessoa ON projection_contas_pessoa;
CREATE TRIGGER trg_chaves_ativacao_conta_pessoa
    AFTER UPDATE OR DELETE ON projection_contas_pessoa
    FOR EACH ROW EXECUTE FUNCTION chaves_ativacao_conta_alterada();

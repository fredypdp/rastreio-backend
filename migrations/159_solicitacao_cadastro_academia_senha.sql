-- 159_solicitacao_cadastro_academia_senha.sql
-- Tarefa 150 — corrige a Tarefa 149: no cadastro INDEPENDENTE de academia (rota oculta, link
-- enviado ao cliente) a senha é definida por quem pede. A solicitação guarda só o HASH
-- (bcrypt) até a decisão do FPP: na aprovação a academia nasce com essa senha (sem troca
-- obrigatória) e o hash é apagado da solicitação; na reprovação também. Só o cadastro feito por
-- um administrador gera senha temporária (enviada por e-mail).
--
-- Solicitações pendentes criadas pela Tarefa 149 (sem senha) continuam aprovando: o sistema
-- gera a senha temporária e a envia por e-mail.
ALTER TABLE solicitacoes_cadastro_academia ADD COLUMN IF NOT EXISTS senha_hash TEXT;

COMMENT ON COLUMN solicitacoes_cadastro_academia.senha_hash IS
    'Hash bcrypt da senha escolhida por quem pede; apagado na aprovação e na reprovação. Nunca sai na API.';

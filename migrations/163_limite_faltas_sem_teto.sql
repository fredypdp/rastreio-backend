-- Plano 2, Parte 35: a academia escolhe o limite de faltas; sai o teto de 500.
-- Continua a ser um inteiro a partir de 1.
ALTER TABLE projection_faltas_configuracao DROP CONSTRAINT IF EXISTS chk_faltas_cfg_limite;
ALTER TABLE projection_faltas_configuracao ADD CONSTRAINT chk_faltas_cfg_limite
    CHECK (limite_faltas_por_periodo IS NULL OR limite_faltas_por_periodo >= 1);

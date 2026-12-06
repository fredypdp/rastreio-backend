package aggregates

// Tarefa 123 (SEC-04) — troca obrigatória da senha temporária.
//
// Toda conta criada por terceiros (estudante, academia, administrador,
// secretário, professor, encarregado) nasce com uma senha temporária. Desde a
// 2B-2 a flag deve_alterar_senha vive em credenciais_conta (não há mais evento
// SenhaTemporariaDefinida: o comando DefinirSenhaTemporaria registra uma
// CredencialOp, gravada na transação da criação).
//
// Quem a desliga é a troca de senha (CredOpSenha), conforme o motivo:
//   - alteracao_usuario     → desliga (o titular trocou a própria senha);
//   - troca_senha_temporaria → desliga e invalida as sessões anteriores (Tarefa 127:
//     quem entrou com a senha temporária antes do titular perde o acesso);
//   - reset_senha           → desliga e invalida as sessões anteriores;
//   - credenciais_reenviadas → LIGA de novo e invalida as sessões anteriores.

const (
	// MotivoSenhaAlteracaoUsuario — o próprio titular trocou a senha. É também
	// o valor assumido para eventos antigos, sem motivo.
	MotivoSenhaAlteracaoUsuario = "alteracao_usuario"
	// MotivoSenhaTrocaTemporaria — o titular trocou a senha TEMPORÁRIA (a conta
	// tinha deve_alterar_senha ligado). Além de desligar a flag, encerra todas
	// as sessões emitidas antes: a senha antiga pode ter sido usada por terceiros.
	MotivoSenhaTrocaTemporaria = "troca_senha_temporaria"
	// MotivoSenhaResetSenha — o titular redefiniu a senha pelo link de recuperação.
	MotivoSenhaResetSenha = "reset_senha"
	// MotivoSenhaCredenciaisReenviadas — a entidade que gere a conta redefiniu a
	// senha e reenviou credenciais temporárias.
	MotivoSenhaCredenciaisReenviadas = "credenciais_reenviadas"
)

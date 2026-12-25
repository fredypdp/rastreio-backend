package apoio

import (
	"strings"

	"spuri/internal/domain/aggregates"
)

// CredenciaisPorEmail é a ÚNICA regra de canal das credenciais das contas de
// pessoa, usada pelo cadastro e pelo reenvio (Plano de Atualizações 2, Parte 31):
//   - secretário (usuário administrativo): e-mail sempre que a conta o tem, mesmo
//     não verificado; sem e-mail (contas anteriores à Parte 31), SMS;
//   - professor: SMS; na demonstração gratuita, e-mail;
//   - encarregado: sempre SMS.
func CredenciaisPorEmail(tipo, email string, emDemonstracao bool) bool {
	switch tipo {
	case aggregates.TipoContaSecretario:
		return strings.TrimSpace(email) != ""
	case aggregates.TipoContaProfessor:
		return emDemonstracao
	}
	return false
}

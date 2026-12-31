package academias

import (
	"fmt"
	"strings"

	"spuri/internal/handlers/apoio"
	"spuri/internal/utils"
)

// validarCadastroAcademia aplica as regras de dados do cadastro de academia, as mesmas para
// o cadastro direto pelo FPP (RegisterAcademia) e para a solicitação independente
// (SolicitarCadastroAcademia). Normaliza req.Type e devolve o código de 3 letras da província.
// Não trata o e-mail, o telefone nem o alvará: cada fluxo tem a sua regra.
func validarCadastroAcademia(req *RegisterAcademiaRequest) (codigoProvincia string, err error) {
	if req.Nivel != "escola" && req.Nivel != "superior" {
		return "", fmt.Errorf("nivel deve ser 'escola' ou 'superior'")
	}
	req.Type = strings.TrimSpace(strings.ToLower(req.Type))
	if req.Type != "public" && req.Type != "private" {
		return "", fmt.Errorf("type deve ser 'public' ou 'private'")
	}
	if err := utils.ValidateNome(req.Nome); err != nil {
		return "", err
	}
	if err := utils.ValidateEndereco(req.Endereco); err != nil {
		return "", err
	}
	if err := utils.ValidateNIF(req.NIF); err != nil {
		return "", err
	}
	codigoProvincia, err = validarProvincia(req.Provincia)
	if err != nil {
		return "", err
	}
	if req.NivelEscolar != nil {
		nivel := *req.NivelEscolar
		if nivel == "medio" && len(req.AnosAcademicos) > 0 {
			return "", fmt.Errorf("escolas de nivel_escolar 'medio' não devem definir anos_academicos")
		}
		if nivel == "fundamental" || nivel == "misto" {
			if len(req.AnosAcademicos) == 0 {
				return "", fmt.Errorf("escolas de nivel_escolar '%s' devem definir anos_academicos (ex: 1_ano_fundamental, 2_ano_fundamental, ...)", nivel)
			}
			if err := utils.ValidateAnosFundamental(req.AnosAcademicos); err != nil {
				return "", err
			}
		}
	}
	return codigoProvincia, nil
}

// emailObrigatorioDaAcademia valida o e-mail da academia e devolve-o normalizado. É
// obrigatório: as credenciais temporárias seguem por e-mail (Tarefa 149).
func emailObrigatorioDaAcademia(email *string) (string, error) {
	if email == nil || strings.TrimSpace(*email) == "" {
		return "", fmt.Errorf("email é obrigatório: é para ele que as credenciais temporárias da instituição são enviadas")
	}
	v := strings.TrimSpace(*email)
	if err := utils.ValidateEmail(v); err != nil {
		return "", err
	}
	return v, nil
}

// telefoneOpcionalDaAcademia normaliza o telefone quando vem preenchido (9XXXXXXXX); vazio é
// aceito: as credenciais já não usam SMS.
func telefoneOpcionalDaAcademia(telefone *string) (*string, error) {
	if telefone == nil || strings.TrimSpace(*telefone) == "" {
		return nil, nil
	}
	destino, err := apoio.TelefoneDestinoCredenciaisAcademia(telefone)
	if err != nil {
		return nil, err
	}
	return &destino, nil
}

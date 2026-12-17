package academias

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"spuri/internal/handlers/testsupport"
)

// Tarefa 149: o cadastro independente virou SOLICITAÇÃO (aprovada ou reprovada por um FPP).
// Estes testes guardam o formato do código; o comportamento está em
// cmd/server/tarefa149_integration_test.go.
func corpoSolicitar(t *testing.T) string {
	t.Helper()
	source, err := os.ReadFile("solicitacao_cadastro_handlers.go")
	if err != nil {
		t.Fatalf("read solicitacao handler source: %v", err)
	}
	return testsupport.ExtractFunctionSource(t, string(source), "func SolicitarCadastroAcademia(")
}

func TestSolicitarCadastroAcademiaNaoDependeDeAutenticacaoNemCriaConta(t *testing.T) {
	fn := corpoSolicitar(t)
	for _, term := range []string{"GetAdminProjection(", "middleware.GetUserID(", "executorAdmin", "SaveWithAudit(", "GenerateTempPassword", "DefinirSenhaTemporaria"} {
		if strings.Contains(fn, term) {
			t.Fatalf("SolicitarCadastroAcademia não deve conter %q: o pedido é público e não cria conta nem gera senha temporária", term)
		}
	}
}

func TestSolicitarCadastroAcademiaExigeEmailSenhaEValidaOsMesmosDadosDoFPP(t *testing.T) {
	fn := corpoSolicitar(t)
	for _, term := range []string{"validarCadastroAcademia(&req)", "emailObrigatorioDaAcademia(req.Email)", "req.Senha", "utils.ValidateSenha("} {
		if !strings.Contains(fn, term) {
			t.Fatalf("SolicitarCadastroAcademia deve usar %q (mesmas regras do cadastro pelo FPP)", term)
		}
	}
}

func TestRegisterAcademiaDoesNotAcceptCustomPassword(t *testing.T) {
	source, err := os.ReadFile("academia_handlers.go")
	if err != nil {
		t.Fatalf("read academia handler source: %v", err)
	}
	fn := testsupport.ExtractFunctionSource(t, string(source), "func RegisterAcademia(")

	if strings.Contains(fn, `c.PostForm("senha")`) {
		t.Fatal("RegisterAcademia (fluxo admin) não deve aceitar senha: a senha temporária é gerada pelo sistema")
	}
	if strings.Contains(fn, "EnviarCredenciaisSMS(") || !strings.Contains(fn, "EnviarCredenciaisEmail(") {
		t.Fatal("RegisterAcademia deve enviar as credenciais temporárias por e-mail (Tarefa 149), não por SMS")
	}
}

func TestAcademiaCadastroPublicoRouteIsPublic(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(testsupport.RaizDoRepositorio(t), "cmd/server/main.go"))
	if err != nil {
		t.Fatalf("read main.go source: %v", err)
	}

	var routeLine string
	for _, line := range strings.Split(string(source), "\n") {
		if strings.Contains(line, "/academia/cadastro") {
			routeLine = line
			break
		}
	}
	if routeLine == "" {
		t.Fatal("rota POST /academia/cadastro não encontrada em cmd/server/main.go")
	}
	// A rota é pública (sem autenticação); o limite de taxa por IP (SEC-08,
	// Tarefa 127) é o único middleware permitido.
	for _, proibido := range []string{"AuthMiddleware", "RequireAcademia", "RequireAdmin", "RequireEstudante", "RequireFPP"} {
		if strings.Contains(routeLine, proibido) {
			t.Fatalf("rota /academia/cadastro deve ser pública, sem middleware de autenticação (%s): %q", proibido, routeLine)
		}
	}
	if !strings.Contains(routeLine, "router.POST(") {
		t.Fatalf("rota /academia/cadastro deve ser registrada diretamente em router.POST, fora de grupos autenticados: %q", routeLine)
	}
}

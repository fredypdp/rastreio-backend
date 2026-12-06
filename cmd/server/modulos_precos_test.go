package main

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"spuri/internal/handlers/assinaturas"
	"spuri/internal/modulos"
	"spuri/internal/services"
)

type codigoCapturado struct{ destinatario, finalidade, codigo string }

type capturaPrecos struct {
	mu      sync.Mutex
	codigos []codigoCapturado
	admins  []avisoCapturado
	acads   []avisoCapturado
}
type avisoCapturado struct {
	email string
	aviso services.AvisoPrecoModulo
}

func (c *capturaPrecos) EnviarCodigoDoisFatores(dest, _ string, finalidade, codigo string, _ int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.codigos = append(c.codigos, codigoCapturado{dest, finalidade, codigo})
	return nil
}
func (c *capturaPrecos) EnviarAvisoPrecoModuloAdmin(dest, _ string, a services.AvisoPrecoModulo) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.admins = append(c.admins, avisoCapturado{dest, a})
	return nil
}
func (c *capturaPrecos) EnviarAvisoPrecoModuloAcademia(dest, _ string, a services.AvisoPrecoModulo) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.acads = append(c.acads, avisoCapturado{dest, a})
	return nil
}

func precoDe(t *testing.T, fx *turmaVinculoFixture, chave string) (float64, int) {
	t.Helper()
	var v float64
	var ver int
	if err := fx.client.DB().QueryRow(`SELECT valor::float8, versao FROM modulos_precos WHERE chave = $1`, chave).Scan(&v, &ver); err != nil {
		t.Fatal(err)
	}
	return v, ver
}

func TestModulosPrecosAlteracaoComCodigoVersoesAuditoriaEAvisos(t *testing.T) {
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	cap := &capturaPrecos{}
	t.Cleanup(assinaturas.SubstituirEnviosParaTestes(cap, cap))
	ctx := context.Background()
	s := svcModulos(fx)
	if err := s.GarantirPrecosIniciais(ctx); err != nil {
		t.Fatal(err)
	}
	chave := modulos.ChaveFinancasPorEstudante
	// Estado de partida controlado (o banco de teste é compartilhado): preço 15, versão atual qualquer.
	antes, versaoAntes := precoDe(t, fx, chave)
	if antes != 15 {
		if _, err := fx.client.DB().Exec(`UPDATE modulos_precos SET valor = 15 WHERE chave = $1`, chave); err != nil {
			t.Fatal(err)
		}
		antes = 15
	}
	t.Cleanup(func() { _, _ = fx.client.DB().Exec(`UPDATE modulos_precos SET valor = 15 WHERE chave = $1`, chave) })

	criador := criarAdminCriador(t, fx)
	fppID, fppEmail := criarAdminParaTeste(t, fx, criador, "fpp", "FppDeTeste#123")
	outroFPP, outroEmail := criarAdminParaTeste(t, fx, criador, "fpp", "FppDeTeste#456")
	gerenteID, _ := criarAdminParaTeste(t, fx, criador, "gerente", "GerenteTeste#123")
	tFPP, tGer := tokenDe(t, fppID, "admin"), tokenDe(t, gerenteID, "admin")
	_ = outroFPP

	// Academia A contratou Finanças (recebe o Evento 43); academia B não.
	if _, err := fx.client.DB().Exec(`UPDATE projection_academias SET email = $2 WHERE id = $1`, fx.academia.ID, "acad-a-"+uuid.NewString()[:6]+"@teste.local"); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET email_verificado = TRUE WHERE conta_tipo = 'academia' AND conta_id = $1`, fx.academia.ID); err != nil {
		t.Fatal(err)
	}
	var emailAcademiaA string
	_ = fx.client.DB().QueryRow(`SELECT email FROM projection_academias WHERE id = $1`, fx.academia.ID).Scan(&emailAcademiaA)
	if _, err := fx.client.DB().Exec(`UPDATE projection_academias SET email = $2 WHERE id = $1`, fx.outraAcademia.ID, "acad-b-"+uuid.NewString()[:6]+"@teste.local"); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.client.DB().Exec(`UPDATE credenciais_conta SET email_verificado = TRUE WHERE conta_tipo = 'academia' AND conta_id = $1`, fx.outraAcademia.ID); err != nil {
		t.Fatal(err)
	}
	ativarParaTeste(t, fx, modulos.Financas, modulos.PlanoMensal, 100) // congela 15 por estudante

	// Só o FPP altera preços (gerente é recusado nas quatro rotas).
	for _, rota := range []struct{ m, p string }{{"GET", "/admin/modulos/precos"}, {"GET", "/admin/modulos/precos/" + chave + "/versoes"}, {"POST", "/admin/modulos/precos/alteracoes"}} {
		if code, _ := statusDe(t, fx, rota.m, rota.p, tGer, map[string]any{}); code != http.StatusForbidden {
			t.Fatalf("%s %s para gerente: %d", rota.m, rota.p, code)
		}
	}
	// Pedidos inválidos não mudam nada nem enviam código.
	pedidos := []struct {
		corpo map[string]any
		code  int
	}{
		{map[string]any{"chave": chave, "valor": -5, "motivo": "x"}, 400},
		{map[string]any{"chave": chave, "valor": 0, "motivo": "x"}, 400},
		{map[string]any{"chave": chave, "valor": 16.123, "motivo": "x"}, 400},
		{map[string]any{"chave": chave, "valor": 10000000000000.0, "motivo": "x"}, 400},
		{map[string]any{"chave": chave, "valor": 16, "motivo": "  "}, 400},
		{map[string]any{"chave": chave, "valor": 15, "motivo": "igual ao atual"}, 400},
		{map[string]any{"chave": "inexistente", "valor": 16, "motivo": "x"}, 404},
		{map[string]any{"chave": chave, "motivo": "sem valor"}, 400},
	}
	for i, p := range pedidos {
		if code, resp := statusDe(t, fx, "POST", "/admin/modulos/precos/alteracoes", tFPP, p.corpo); code != p.code {
			t.Fatalf("pedido inválido %d: esperava %d, veio %d %v", i, p.code, code, resp)
		}
	}
	if len(cap.codigos) != 0 {
		t.Fatalf("pedidos inválidos não enviam código: %d", len(cap.codigos))
	}

	// Pedido válido: código por e-mail, preço ainda não muda.
	code, resp := statusDe(t, fx, "POST", "/admin/modulos/precos/alteracoes", tFPP, map[string]any{"chave": chave, "valor": 18.5, "motivo": "reajuste de custos"})
	if code != http.StatusOK {
		t.Fatalf("solicitar: %d %v", code, resp)
	}
	altID, _ := dataMap(resp)["alteracao_id"].(string)
	if len(cap.codigos) != 1 || cap.codigos[0].destinatario != fppEmail || cap.codigos[0].finalidade != services.DoisFatoresFinalidadeAlteracaoPreco {
		t.Fatalf("o código vai para o e-mail do FPP: %+v", cap.codigos)
	}
	if v, _ := precoDe(t, fx, chave); v != 15 {
		t.Fatalf("antes de confirmar o preço não muda: %v", v)
	}
	// Código errado: recusado e o preço continua.
	if code, _ := statusDe(t, fx, "POST", "/admin/modulos/precos/alteracoes/"+altID+"/confirmar", tFPP, map[string]any{"codigo": "000000"}); code != http.StatusBadRequest && code != http.StatusUnauthorized && code != http.StatusTooManyRequests {
		t.Fatalf("código errado: %d", code)
	}
	if v, _ := precoDe(t, fx, chave); v != 15 {
		t.Fatalf("código errado não altera o preço: %v", v)
	}
	// Outro administrador não confirma o pedido alheio.
	if code, _ := statusDe(t, fx, "POST", "/admin/modulos/precos/alteracoes/"+altID+"/confirmar", tokenDe(t, outroFPP, "admin"), map[string]any{"codigo": cap.codigos[0].codigo}); code != http.StatusNotFound {
		t.Fatalf("pedido de outro administrador: %d", code)
	}
	// Código certo: nova versão, auditoria e avisos.
	code, resp = statusDe(t, fx, "POST", "/admin/modulos/precos/alteracoes/"+altID+"/confirmar", tFPP, map[string]any{"codigo": cap.codigos[0].codigo})
	if code != http.StatusOK {
		t.Fatalf("confirmar: %d %v", code, resp)
	}
	if v, ver := precoDe(t, fx, chave); v != 18.5 || ver != versaoAntes+1 {
		t.Fatalf("preço novo: %v versão %d (antes %d)", v, ver, versaoAntes)
	}
	code, resp = statusDe(t, fx, "GET", "/admin/modulos/precos/"+chave+"/versoes?limit=5", tFPP, nil)
	vs, _ := resp["data"].([]any)
	if code != http.StatusOK || len(vs) < 2 {
		t.Fatalf("histórico: %d %v", code, resp)
	}
	ultima := vs[0].(map[string]any)
	if ultima["valor_anterior"] != float64(15) || ultima["valor_novo"] != 18.5 || ultima["motivo"] != "reajuste de custos" || ultima["alterado_por"] != fppID || ultima["alterado_por_nome"] == nil {
		t.Fatalf("a versão guarda anterior, novo, motivo e quem alterou: %v", ultima)
	}
	var n int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo = 'ModuloPreco' AND entidade_id = $1 AND acao = 'ModuloPrecoAlterado' AND motivo = 'reajuste de custos'`, chave).Scan(&n); err != nil || n < 1 {
		t.Fatalf("auditoria da alteração: %d %v", n, err)
	}
	// Reusar o mesmo pedido/código não funciona.
	if code, _ := statusDe(t, fx, "POST", "/admin/modulos/precos/alteracoes/"+altID+"/confirmar", tFPP, map[string]any{"codigo": cap.codigos[0].codigo}); code != http.StatusNotFound {
		t.Fatalf("pedido já concluído: %d", code)
	}
	// Avisos: Evento 42 aos OUTROS FPP (com o nome de quem alterou), Evento 43 só às
	// academias que contrataram o módulo (sem o nome).
	achouOutro, achouAutor := false, false
	for _, a := range cap.admins {
		if a.email == outroEmail {
			achouOutro = a.aviso.AlteradoPor != ""
		}
		if a.email == fppEmail {
			achouAutor = true
		}
	}
	if !achouOutro || achouAutor {
		t.Fatalf("Evento 42: o outro FPP recebe com o nome de quem alterou e o autor não recebe: %+v", cap.admins)
	}
	recebeuA, recebeuB := false, false
	for _, a := range cap.acads {
		if a.email == emailAcademiaA {
			recebeuA = a.aviso.AlteradoPor == "" && a.aviso.ValorNovo == 18.5 && a.aviso.ValorAnterior == 15
		}
		if strings.HasPrefix(a.email, "acad-b-") {
			recebeuB = true
		}
	}
	if !recebeuA || recebeuB {
		t.Fatalf("Evento 43: só a academia com o módulo, sem dizer quem alterou: %+v", cap.acads)
	}
	// Preço congelado: o período já contratado segue em 15; a contratação nova usa 18,50.
	exc, err := s.CotarExcedenteDaAcademia(ctx, fx.academia.CodigoAcademia, 1)
	if err == nil {
		t.Fatalf("sem Gestão paga em curso não há excedente: %+v", exc)
	}
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 10)
	exc, err = s.CotarExcedenteDaAcademia(ctx, fx.academia.CodigoAcademia, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range exc.Linhas {
		if l.Modulo == modulos.Financas && l.PrecoUnitario != 15 {
			t.Fatalf("o excedente de Finanças usa o preço congelado (15), não o novo: %+v", l)
		}
	}
	precos, _ := s.PrecosVigentes(ctx)
	nova, _ := modulos.CotarPlano(modulos.Financas, modulos.PlanoMensal, 100, precos)
	if nova.ValorMensal != 1850 {
		t.Fatalf("a contratação nova usa o preço novo: %+v", nova)
	}
}

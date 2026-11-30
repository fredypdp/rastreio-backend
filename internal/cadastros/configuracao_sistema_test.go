package cadastros

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"spuri/internal/db"
)

func auditoriaAdmin(admin uuid.UUID) db.AuditContext {
	return db.AuditContext{UserID: admin.String(), UserType: "admin", IP: "127.0.0.1"}
}

func chaveDeTeste() string {
	return "TESTE_" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:16]
}

func TestConfiguracaoSistemaValidaOsArgumentos(t *testing.T) {
	r := NovoConfiguracaoSistemaRepo(nil)
	admin := uuid.New()
	casos := map[string]func() error{
		"chave vazia": func() error {
			return r.Definir(context.Background(), db.AuditContext{}, " ", "texto", false, "x", "", admin)
		},
		"sem definido_por": func() error {
			return r.Definir(context.Background(), db.AuditContext{}, "K", "texto", false, "x", "", uuid.Nil)
		},
		"segredo com valor em claro": func() error {
			return r.Definir(context.Background(), db.AuditContext{}, "K", "texto", true, "claro", "cifrado", admin)
		},
		"segredo sem cifrado": func() error {
			return r.Definir(context.Background(), db.AuditContext{}, "K", "texto", true, "", "", admin)
		},
		"comum com cifrado": func() error {
			return r.Definir(context.Background(), db.AuditContext{}, "K", "texto", false, "x", "cifrado", admin)
		},
		"comum sem valor": func() error {
			return r.Definir(context.Background(), db.AuditContext{}, "K", "texto", false, "", "", admin)
		},
		"remover sem chave":        func() error { return r.Remover(context.Background(), db.AuditContext{}, "", admin) },
		"remover sem removido_por": func() error { return r.Remover(context.Background(), db.AuditContext{}, "K", uuid.Nil) },
	}
	for nome, f := range casos {
		t.Run(nome, func(t *testing.T) {
			if _, ok := EhErroRegra(f()); !ok {
				t.Fatal("deveria ser erro de regra (e nem chegar ao banco)")
			}
		})
	}
}

func TestConfiguracaoSistemaDefinirRemoverEAuditar(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	repo := NovoConfiguracaoSistemaRepo(client)
	admin, chave := uuid.New(), chaveDeTeste()
	audit := auditoriaAdmin(admin)

	if err := repo.Remover(ctx, audit, chave, admin); err != ErrConfiguracaoSemValor {
		t.Fatalf("remover o que não existe: %v", err)
	}
	if err := repo.Definir(ctx, audit, chave, "texto", false, "primeiro", "", admin); err != nil {
		t.Fatal(err)
	}
	if err := repo.Definir(ctx, audit, chave, "texto", false, "segundo", "", admin); err != nil {
		t.Fatal(err)
	}
	var valor string
	var version int
	var definida bool
	if err := client.DB().QueryRow(`SELECT valor, version, definida FROM projection_configuracao_sistema WHERE chave = $1`, chave).Scan(&valor, &version, &definida); err != nil {
		t.Fatal(err)
	}
	if valor != "segundo" || version != 2 || !definida {
		t.Fatalf("valor=%s version=%d definida=%v", valor, version, definida)
	}
	if err := repo.Remover(ctx, audit, chave, admin); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remover(ctx, audit, chave, admin); err != ErrConfiguracaoSemValor {
		t.Fatalf("remover duas vezes: %v", err)
	}
	if err := client.DB().QueryRow(`SELECT definida, version FROM projection_configuracao_sistema WHERE chave = $1`, chave).Scan(&definida, &version); err != nil || definida || version != 3 {
		t.Fatalf("depois de remover: definida=%v version=%d %v", definida, version, err)
	}
	linhas, _ := client.ListarAuditoria(ctx, EntidadeConfiguracaoSistema, chave, 10, 0)
	if len(linhas) != 3 || linhas[0].Acao != "ConfiguracaoSistemaRemovida" || linhas[2].Acao != "ConfiguracaoSistemaDefinida" {
		t.Fatalf("auditoria: %d linhas %+v", len(linhas), linhas)
	}
	if ok, msg, err := client.VerificarCadeiaAuditoria(ctx, EntidadeConfiguracaoSistema, chave); err != nil || !ok {
		t.Fatalf("cadeia: %v %s %v", ok, msg, err)
	}
}

// O ganho da conversão: valor/cofre/linha/auditoria na MESMA transação. Se a
// auditoria falhar, nada do que veio antes dela fica gravado — nem a linha,
// nem o segredo no cofre.
func TestConfiguracaoSistemaFalhaNaAuditoriaDesfazCofreELinha(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	repo := NovoConfiguracaoSistemaRepo(client)
	admin, chave := uuid.New(), chaveDeTeste()

	// A auditoria falha DEPOIS de a linha e o cofre terem sido gravados dentro da
	// transação: conta_id aceita no máximo 80 caracteres, e este id tem 200.
	auditoriaQueFalha := db.AuditContext{UserID: strings.Repeat("x", 200), UserType: "admin"}
	err := repo.Definir(ctx, auditoriaQueFalha, chave, "texto", true, "", "cifrado-que-nao-pode-ficar", admin)
	if err == nil {
		t.Fatal("a falha da auditoria deveria derrubar a gravação")
	}
	var linhas, cofre int
	_ = client.DB().Get(&linhas, `SELECT count(*) FROM projection_configuracao_sistema WHERE chave = $1`, chave)
	_ = client.DB().Get(&cofre, `SELECT count(*) FROM configuracao_sistema_segredos WHERE chave = $1`, chave)
	if linhas != 0 || cofre != 0 {
		t.Fatalf("sobrou rastro de uma gravação que falhou: linha=%d cofre=%d", linhas, cofre)
	}

	// Trocar um segredo existente e falhar na auditoria mantém o cifrado antigo.
	audit := auditoriaAdmin(admin)
	if err := repo.Definir(ctx, audit, chave, "texto", true, "", "cifrado-antigo", admin); err != nil {
		t.Fatal(err)
	}
	if err := repo.Definir(ctx, auditoriaQueFalha, chave, "texto", true, "", "cifrado-novo", admin); err == nil {
		t.Fatal("deveria falhar")
	}
	var cifrado string
	if err := client.DB().Get(&cifrado, `SELECT cifrado FROM configuracao_sistema_segredos WHERE chave = $1`, chave); err != nil || cifrado != "cifrado-antigo" {
		t.Fatalf("o cofre deveria manter o cifrado antigo: %q %v", cifrado, err)
	}
	// Remover com falha na auditoria mantém a linha e o cofre.
	if err := repo.Remover(ctx, auditoriaQueFalha, chave, admin); err == nil {
		t.Fatal("deveria falhar")
	}
	var definida bool
	_ = client.DB().Get(&definida, `SELECT definida FROM projection_configuracao_sistema WHERE chave = $1`, chave)
	_ = client.DB().Get(&cofre, `SELECT count(*) FROM configuracao_sistema_segredos WHERE chave = $1`, chave)
	if !definida || cofre != 1 {
		t.Fatalf("a remoção que falhou não pode ter apagado nada: definida=%v cofre=%d", definida, cofre)
	}
	_ = repo.Remover(ctx, audit, chave, admin)
}

func TestConfiguracaoSistemaSegredoNaoVazaParaAAuditoria(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	repo := NovoConfiguracaoSistemaRepo(client)
	admin, chave := uuid.New(), chaveDeTeste()
	audit := auditoriaAdmin(admin)
	cifrado := "CIFRADO-" + uuid.NewString()
	if err := repo.Definir(ctx, audit, chave, "texto", true, "", cifrado, admin); err != nil {
		t.Fatal(err)
	}
	if err := repo.Definir(ctx, audit, chave, "texto", true, "", cifrado+"-2", admin); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remover(ctx, audit, chave, admin); err != nil {
		t.Fatal(err)
	}
	linhas, err := client.ListarAuditoria(ctx, EntidadeConfiguracaoSistema, chave, 10, 0)
	if err != nil || len(linhas) != 3 {
		t.Fatalf("auditoria: %v (%d)", err, len(linhas))
	}
	for _, l := range linhas {
		corpo := string(l.Antes) + string(l.Depois)
		if strings.Contains(corpo, cifrado) || strings.Contains(corpo, `"valor"`) {
			t.Fatalf("a auditoria de segredo não pode trazer valor nem cifrado: %s", corpo)
		}
		if !strings.Contains(corpo, "e_segredo") {
			t.Fatalf("a auditoria deveria dizer que é segredo: %s", corpo)
		}
	}
	var cofre int
	_ = client.DB().Get(&cofre, `SELECT count(*) FROM configuracao_sistema_segredos WHERE chave = $1`, chave)
	if cofre != 0 {
		t.Fatal("remover deveria limpar o cofre na mesma transação")
	}
}

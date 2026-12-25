package db

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"spuri/internal/domain/aggregates"

	"github.com/google/uuid"
)

// 2B-2 — credenciais fora do ledger: gravação atômica com os eventos, auditoria
// sem o hash, estado carregado no Load e semântica por motivo de senha.

func hashDeTeste() string { return "$2a$10$" + strings.Repeat("h", 53) }

func novoAdminDeTeste(t *testing.T) *aggregates.Admin {
	t.Helper()
	tel := "923456789"
	a := aggregates.NewAdmin()
	if err := a.Criar("Admin Credenciais", "adm-"+uuid.NewString()[:8]+"@example.test", &tel, hashDeTeste(), "adm", nil); err != nil {
		t.Fatal(err)
	}
	return a
}

func contarEventosDoAgregado(t *testing.T, client *Client, id uuid.UUID) int {
	t.Helper()
	var n int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCredenciaisCriacaoGravaHashSoEmCredenciaisConta(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema", IP: "127.0.0.1"}

	admin := novoAdminDeTeste(t)
	if err := repo.SaveWithAudit(admin, audit); err != nil {
		t.Fatal(err)
	}
	if len(admin.CredenciaisPendentes()) != 0 {
		t.Fatal("as operações pendentes deveriam ser limpas no commit")
	}

	// O hash NÃO está no ledger.
	var noLedger int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1 AND payload::text LIKE '%$2a$%'`, admin.ID).Scan(&noLedger); err != nil {
		t.Fatal(err)
	}
	if noLedger != 0 {
		t.Fatal("o hash apareceu no ledger")
	}
	// Está em credenciais_conta.
	var hash string
	var deve bool
	if err := client.DB().QueryRow(`SELECT senha_hash, deve_alterar_senha FROM credenciais_conta WHERE conta_tipo = 'admin' AND conta_id = $1`, admin.ID).Scan(&hash, &deve); err != nil {
		t.Fatal(err)
	}
	if hash != hashDeTeste() || deve {
		t.Fatalf("credenciais gravadas: hash ok=%v deve=%v", hash == hashDeTeste(), deve)
	}
	// Auditoria sem o hash.
	var aud, vazou int
	_ = client.DB().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo = $1 AND entidade_id = $2`, EntidadeAuditoriaCredenciais, admin.ID.String()).Scan(&aud)
	_ = client.DB().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE entidade_id = $1 AND (COALESCE(antes::text,'') LIKE '%$2a$%' OR COALESCE(depois::text,'') LIKE '%$2a$%')`, admin.ID.String()).Scan(&vazou)
	if aud != 1 || vazou != 0 {
		t.Fatalf("auditoria: %d linhas (quer 1), vazamentos %d (quer 0)", aud, vazou)
	}

	// O Load devolve o estado de credencial (transitório) lido de credenciais_conta.
	agg, err := repo.Load(admin.ID, "Admin")
	if err != nil {
		t.Fatal(err)
	}
	carregado := agg.(*aggregates.Admin)
	if carregado.SenhaHash != hashDeTeste() || carregado.EmailVerificado || carregado.DoisFatoresAtivo {
		t.Fatalf("estado carregado inesperado: %+v", carregado)
	}
}

// A criação da conta e a das credenciais são UMA transação: se a gravação da
// credencial falha, o evento também não entra.
func TestCredenciaisFalhaNaCredencialDesfazOEvento(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema", IP: "127.0.0.1"}

	admin := novoAdminDeTeste(t)
	// Linha pré-existente com a mesma chave: o INSERT da operação de criação falha.
	if _, err := client.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash) VALUES ('admin', $1, 'x')`, admin.ID); err != nil {
		t.Fatal(err)
	}
	err := repo.SaveWithAudit(admin, audit)
	if err == nil {
		t.Fatal("a gravação deveria falhar")
	}
	if n := contarEventosDoAgregado(t, client, admin.ID); n != 0 {
		t.Fatalf("o evento ficou no ledger (%d) apesar da falha na credencial", n)
	}
	if len(admin.GetUncommittedEvents()) == 0 || len(admin.CredenciaisPendentes()) == 0 {
		t.Fatal("depois da falha o agregado deve manter eventos e operações pendentes")
	}
}

func TestCredenciaisCicloEmailEDoisFatoresPeloRepositorio(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "teste", UserType: "sistema", IP: "127.0.0.1"}

	admin := novoAdminDeTeste(t)
	if err := repo.SaveWithAudit(admin, audit); err != nil {
		t.Fatal(err)
	}
	eventos := contarEventosDoAgregado(t, client, admin.ID)

	recarregar := func() *aggregates.Admin {
		t.Helper()
		agg, err := repo.Load(admin.ID, "Admin")
		if err != nil {
			t.Fatal(err)
		}
		return agg.(*aggregates.Admin)
	}

	// 2FA sem e-mail verificado é recusado.
	a := recarregar()
	if err := a.AtivarDoisFatores(); !errors.Is(err, aggregates.ErrDoisFatoresEmailNaoVerificado) {
		t.Fatalf("esperava ErrDoisFatoresEmailNaoVerificado, obteve %v", err)
	}

	// Verifica o e-mail e liga o 2FA — só credenciais_conta muda, o ledger não cresce.
	a = recarregar()
	if err := a.VerificarEmail(); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(a, audit); err != nil {
		t.Fatal(err)
	}
	a = recarregar()
	if !a.EmailVerificado {
		t.Fatal("o e-mail deveria estar verificado")
	}
	if err := a.AtivarDoisFatores(); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(a, audit); err != nil {
		t.Fatal(err)
	}
	a = recarregar()
	if !a.DoisFatoresAtivo {
		t.Fatal("o 2FA deveria estar ativo")
	}
	if n := contarEventosDoAgregado(t, client, admin.ID); n != eventos {
		t.Fatalf("verificar e-mail e ligar o 2FA não podem gravar eventos: %d -> %d", eventos, n)
	}

	// Com o 2FA ativo a troca de e-mail é bloqueada (regra do agregado, estado de credenciais_conta).
	novo := "novo-" + uuid.NewString()[:8] + "@example.test"
	if err := a.AtualizarDados(nil, &novo, nil, uuid.New()); !errors.Is(err, aggregates.ErrEmailBloqueadoPorDoisFatores) {
		t.Fatalf("esperava ErrEmailBloqueadoPorDoisFatores, obteve %v", err)
	}

	// Desliga o 2FA, troca o e-mail: a verificação cai (mesma transação do evento).
	if err := a.DesativarDoisFatores(); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(a, audit); err != nil {
		t.Fatal(err)
	}
	a = recarregar()
	if err := a.AtualizarDados(nil, &novo, nil, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(a, audit); err != nil {
		t.Fatal(err)
	}
	a = recarregar()
	if a.EmailVerificado || a.DoisFatoresAtivo {
		t.Fatalf("a troca de e-mail deveria derrubar a verificação: %+v", a)
	}
	// 2B-4: o Admin não grava evento no ledger; a troca de e-mail vira uma
	// linha de auditoria (auditoria_crud), na mesma transação.
	if n := contarEventosDoAgregado(t, client, admin.ID); n != eventos {
		t.Fatalf("o Admin não pode gravar evento no ledger: %d -> %d", eventos, n)
	}
	var auditadas int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo = 'Admin' AND entidade_id = $1 AND acao = 'AdminDadosAtualizados'`, admin.ID.String()).Scan(&auditadas); err != nil {
		t.Fatal(err)
	}
	if auditadas != 1 {
		t.Fatalf("AdminDadosAtualizados deveria ter 1 linha em auditoria_crud, tem %d", auditadas)
	}
}

// Atualizar credencial de conta sem linha em credenciais_conta é erro, não no-op.
func TestCredenciaisOperacaoSemLinhaFalha(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	ctx := context.Background()
	tx, err := client.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	aud := NovoAuditor(tx, AuditContext{UserID: "teste", UserType: "sistema"}, nil)
	err = aplicarCredencialOp(ctx, tx, aud, aggregates.CredContaAdmin, uuid.New(), aggregates.CredencialOp{Tipo: aggregates.CredOpEmailVerificado})
	if !errors.Is(err, ErrCredenciaisNaoEncontradas) {
		t.Fatalf("esperava ErrCredenciaisNaoEncontradas, obteve %v", err)
	}
}

// A semântica por motivo vale para as seis contas (conta_tipo).
func TestCredenciaisSemanticaPorMotivoParaTodosOsTipos(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	ctx := context.Background()
	for _, tipo := range []string{
		aggregates.CredContaEstudante, aggregates.CredContaAcademia, aggregates.CredContaAdmin,
		aggregates.CredContaSecretario, aggregates.CredContaProfessor, aggregates.CredContaEncarregado,
	} {
		tipo := tipo
		t.Run(tipo, func(t *testing.T) {
			id := uuid.New()
			if _, err := client.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash) VALUES ($1, $2, 'x')`, tipo, id); err != nil {
				t.Fatal(err)
			}
			aplicar := func(op aggregates.CredencialOp) {
				t.Helper()
				tx, err := client.BeginTx(ctx)
				if err != nil {
					t.Fatal(err)
				}
				aud := NovoAuditor(tx, AuditContext{UserID: "teste", UserType: "sistema"}, nil)
				if err := aplicarCredencialOp(ctx, tx, aud, tipo, id, op); err != nil {
					_ = tx.Rollback()
					t.Fatal(err)
				}
				if err := tx.Commit(); err != nil {
					t.Fatal(err)
				}
			}
			estado := func() (deve bool, sessoes bool, hash string) {
				t.Helper()
				var desde *string
				if err := client.DB().QueryRow(`SELECT deve_alterar_senha, sessoes_validas_desde::text, senha_hash FROM credenciais_conta WHERE conta_tipo = $1 AND conta_id = $2`, tipo, id).Scan(&deve, &desde, &hash); err != nil {
					t.Fatal(err)
				}
				return deve, desde != nil, hash
			}

			aplicar(aggregates.CredencialOp{Tipo: aggregates.CredOpSenhaTemporaria})
			if deve, sess, _ := estado(); !deve || sess {
				t.Fatalf("senha temporária: deve=%v sessoes=%v", deve, sess)
			}
			aplicar(aggregates.CredencialOp{Tipo: aggregates.CredOpSenha, SenhaHash: "h1", Motivo: aggregates.MotivoSenhaAlteracaoUsuario})
			if deve, sess, h := estado(); deve || sess || h != "h1" {
				t.Fatalf("alteracao_usuario: deve=%v sessoes=%v hash=%s", deve, sess, h)
			}
			aplicar(aggregates.CredencialOp{Tipo: aggregates.CredOpSenha, SenhaHash: "h2", Motivo: aggregates.MotivoSenhaCredenciaisReenviadas})
			if deve, sess, _ := estado(); !deve || !sess {
				t.Fatalf("credenciais_reenviadas: deve=%v sessoes=%v (quer true/true)", deve, sess)
			}
			aplicar(aggregates.CredencialOp{Tipo: aggregates.CredOpSenha, SenhaHash: "h3", Motivo: aggregates.MotivoSenhaResetSenha})
			if deve, sess, _ := estado(); deve || !sess {
				t.Fatalf("reset_senha: deve=%v sessoes=%v (quer false/true)", deve, sess)
			}
		})
	}
}

func TestCredenciaisContaEhTabelaCRUDSemChaveEstrangeira(t *testing.T) {
	achou := false
	for _, tb := range TabelasCRUD {
		if tb == TabelaCredenciaisConta {
			achou = true
		}
	}
	if !achou {
		t.Fatal("credenciais_conta deveria estar em TabelasCRUD")
	}
	client := clienteIsoladoParaTeste(t)
	var fks int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM pg_constraint WHERE conrelid = 'credenciais_conta'::regclass AND contype = 'f'`).Scan(&fks); err != nil {
		t.Fatal(err)
	}
	if fks != 0 {
		t.Fatalf("credenciais_conta não pode ter chave estrangeira (uma reconstrução com CASCADE a esvaziaria): %d", fks)
	}
	// As quatro tabelas de conta já não têm colunas de credencial.
	var cols int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name IN ('projection_estudantes','projection_academias','projection_admins','projection_contas_pessoa')
		  AND column_name IN ('senha_hash','deve_alterar_senha','sessoes_validas_desde','dois_fatores_ativo','email_verificado')`).Scan(&cols); err != nil {
		t.Fatal(err)
	}
	if cols != 0 {
		t.Fatalf("restaram %d colunas de credencial nas projeções", cols)
	}
}

// Migration 153 sobre dados de verdade: reconstitui o estado ANTERIOR (colunas de
// credencial nas quatro tabelas de conta), roda o SQL da migration de novo e
// confere a cópia, a troca forçada do FPP, a remoção das colunas e as views.
func TestMigration153CopiaCredenciaisForcaTrocaDoFPPERemoveColunas(t *testing.T) {
	client := clienteIsoladoParaTeste(t) // o helper já fez chdir para a raiz
	db := client.DB()
	for _, tabela := range []string{"projection_admins", "projection_academias", "projection_estudantes", "projection_contas_pessoa"} {
		if _, err := db.Exec(`ALTER TABLE ` + tabela + `
			ADD COLUMN IF NOT EXISTS senha_hash VARCHAR(255),
			ADD COLUMN IF NOT EXISTS deve_alterar_senha BOOLEAN DEFAULT FALSE,
			ADD COLUMN IF NOT EXISTS sessoes_validas_desde TIMESTAMPTZ,
			ADD COLUMN IF NOT EXISTS dois_fatores_ativo BOOLEAN DEFAULT FALSE,
			ADD COLUMN IF NOT EXISTS email_verificado BOOLEAN DEFAULT FALSE`); err != nil {
			t.Fatalf("reconstituir colunas em %s: %v", tabela, err)
		}
	}
	// 2B-5: a migration 155 removeu o contato de projection_estudantes; a 153
	// (e as views que ela recria) ainda o referenciam, então o estado anterior
	// inclui essas colunas.
	if _, err := db.Exec(`ALTER TABLE projection_estudantes
		ADD COLUMN IF NOT EXISTS bilhete_identidade_encarregado VARCHAR(50),
		ADD COLUMN IF NOT EXISTS email VARCHAR(255),
		ADD COLUMN IF NOT EXISTS telefone VARCHAR(20),
		ADD COLUMN IF NOT EXISTS telefone_verificado BOOLEAN NOT NULL DEFAULT FALSE,
		ADD COLUMN IF NOT EXISTS telefone_encarregado VARCHAR(20),
		ADD COLUMN IF NOT EXISTS telefone_encarregado_verificado BOOLEAN NOT NULL DEFAULT FALSE`); err != nil {
		t.Fatalf("reconstituir o contato em projection_estudantes: %v", err)
	}
	// a cópia precisa de linhas com hash: as quatro tabelas
	fpp, adm, aca, est, sec := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	exec(`DELETE FROM credenciais_conta`)
	exec(`INSERT INTO projection_admins (id, nome, email, role, status, senha_hash, deve_alterar_senha, dois_fatores_ativo, email_verificado)
		VALUES ($1,'FPP','fpp@t.test','fpp','ativo','hash-fpp',FALSE,TRUE,TRUE), ($2,'ADM','adm@t.test','adm','ativo','hash-adm',FALSE,FALSE,TRUE)`, fpp, adm)
	exec(`INSERT INTO projection_academias (id, nivel, nome, nif, codigo_academia, provincia, endereco, nivel_escolar, status, cursos, anos_academicos, type, created_at, senha_hash, deve_alterar_senha, email_verificado)
		VALUES ($1,'escola','A','1234567890','MIG153','LUA','e','fundamental','ativo','[]'::jsonb,'["7_ano_fundamental"]'::jsonb,'private',now(),'hash-aca',TRUE,FALSE)`, aca)
	exec(`INSERT INTO projection_estudantes (id, nome, codigo_estudante, telefone, codigo_academia, status, senha_hash, deve_alterar_senha, email_verificado, created_at, updated_at)
		VALUES ($1,'E','E153','900000153','MIG153','ativo','hash-est',FALSE,TRUE, now(), now())`, est)
	exec(`INSERT INTO projection_contas_pessoa (id, tipo, codigo, nome, genero, data_nascimento, telefone, status, created_at, senha_hash, deve_alterar_senha)
		VALUES ($1,'secretario','S153','Sec','masculino','1990-01-01','900000153','ativo',now(),'hash-sec',TRUE)`, sec)

	bruto, err := os.ReadFile("migrations/153_credenciais_conta.sql")
	if err != nil {
		t.Fatalf("ler a migration: %v", err)
	}
	if _, err := db.Exec(string(bruto)); err != nil {
		t.Fatalf("rodar a migration 153: %v", err)
	}

	type linha struct {
		hash                     string
		deve, doisFatores, email bool
		sessoes                  bool
	}
	ler := func(tipo string, id uuid.UUID) linha {
		t.Helper()
		var l linha
		var desde *string
		if err := db.QueryRow(`SELECT senha_hash, deve_alterar_senha, dois_fatores_ativo, email_verificado, sessoes_validas_desde::text
			FROM credenciais_conta WHERE conta_tipo = $1 AND conta_id = $2`, tipo, id).Scan(&l.hash, &l.deve, &l.doisFatores, &l.email, &desde); err != nil {
			t.Fatalf("%s: %v", tipo, err)
		}
		l.sessoes = desde != nil
		return l
	}
	if l := ler("admin", fpp); l.hash != "hash-fpp" || !l.deve || !l.sessoes || !l.doisFatores || !l.email {
		t.Errorf("FPP: copia dos dados e troca forçada com sessões derrubadas — %+v", l)
	}
	if l := ler("admin", adm); l.hash != "hash-adm" || l.deve || l.sessoes || !l.email {
		t.Errorf("admin comum não deve ser forçado: %+v", l)
	}
	if l := ler("academia", aca); l.hash != "hash-aca" || !l.deve || l.email {
		t.Errorf("academia: %+v", l)
	}
	if l := ler("estudante", est); l.hash != "hash-est" || l.deve || !l.email {
		t.Errorf("estudante: %+v", l)
	}
	if l := ler("secretario", sec); l.hash != "hash-sec" || !l.deve {
		t.Errorf("conta de pessoa usa o próprio tipo como conta_tipo: %+v", l)
	}

	var cols, views int
	_ = db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name IN ('projection_estudantes','projection_academias','projection_admins','projection_contas_pessoa')
		  AND column_name IN ('senha_hash','deve_alterar_senha','sessoes_validas_desde','dois_fatores_ativo','email_verificado')`).Scan(&cols)
	_ = db.QueryRow(`SELECT COUNT(*) FROM pg_views WHERE viewname IN ('v_estudante_completo','v_estudantes_com_cursos')`).Scan(&views)
	if cols != 0 || views != 2 {
		t.Errorf("colunas restantes = %d (quer 0), views = %d (quer 2)", cols, views)
	}
	// As views recriadas não expõem credencial.
	var vazam int
	_ = db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_name IN ('v_estudante_completo','v_estudantes_com_cursos') AND column_name IN ('senha_hash','email_verificado')`).Scan(&vazam)
	if vazam != 0 {
		t.Errorf("as views ainda expõem credencial: %d colunas", vazam)
	}
	// Idempotente: rodar de novo (colunas já removidas) não falha nem duplica.
	if _, err := db.Exec(string(bruto)); err != nil {
		t.Fatalf("a migration 153 deveria ser idempotente: %v", err)
	}
	var n int
	_ = db.QueryRow(`SELECT COUNT(*) FROM credenciais_conta WHERE conta_id IN ($1,$2,$3,$4,$5)`, fpp, adm, aca, est, sec).Scan(&n)
	if n != 5 {
		t.Errorf("linhas em credenciais_conta = %d (quer 5)", n)
	}
}

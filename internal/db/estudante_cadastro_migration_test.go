package db

import (
	"os"
	"testing"

	"github.com/google/uuid"
)

// Migration 155 sobre dados de verdade: reconstitui o estado ANTERIOR (contato em
// projection_estudantes), roda o SQL da migration de novo e confere a cópia para
// estudante_cadastro, a remoção das colunas e as duas views.
func TestMigration155CopiaContatoRemoveColunasERecriaViews(t *testing.T) {
	client := clienteIsoladoParaTeste(t) // o helper já fez chdir para a raiz
	d := client.DB()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Exec(q, args...); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	// Estado anterior: tabela nova inexistente, views antigas e colunas de contato.
	exec(`DROP VIEW IF EXISTS v_estudante_completo`)
	exec(`DROP VIEW IF EXISTS v_estudantes_com_cursos`)
	exec(`DROP TABLE IF EXISTS estudante_cadastro`)
	exec(`ALTER TABLE projection_estudantes
		ADD COLUMN IF NOT EXISTS bilhete_identidade_encarregado VARCHAR(50),
		ADD COLUMN IF NOT EXISTS email VARCHAR(255),
		ADD COLUMN IF NOT EXISTS telefone VARCHAR(20),
		ADD COLUMN IF NOT EXISTS telefone_verificado BOOLEAN NOT NULL DEFAULT FALSE,
		ADD COLUMN IF NOT EXISTS telefone_encarregado VARCHAR(20),
		ADD COLUMN IF NOT EXISTS telefone_encarregado_verificado BOOLEAN NOT NULL DEFAULT FALSE`)

	a, b := uuid.New(), uuid.New()
	exec(`INSERT INTO projection_estudantes (id, nome, codigo_estudante, email, telefone, telefone_verificado, telefone_encarregado, telefone_encarregado_verificado, codigo_academia, status, created_at, updated_at)
		VALUES ($1,'A','E155A','a155@t.test','900000155',TRUE,'900000156',FALSE,'MIG155','ativo',now(),now()),
		       ($2,'B','E155B',NULL,NULL,FALSE,'900000157',TRUE,'MIG155','ativo',now(),now())`, a, b)

	bruto, err := os.ReadFile("migrations/155_estudante_cadastro.sql")
	if err != nil {
		t.Fatalf("ler a migration: %v", err)
	}
	for i := 0; i < 2; i++ { // a segunda execução prova a idempotência
		if _, err := d.Exec(string(bruto)); err != nil {
			t.Fatalf("rodar a migration 155 (execução %d): %v", i+1, err)
		}
	}

	var email, tel, telEnc *string
	var telV, telEncV bool
	if err := d.QueryRow(`SELECT email, telefone, telefone_verificado, telefone_encarregado, telefone_encarregado_verificado FROM estudante_cadastro WHERE estudante_id = $1`, a).
		Scan(&email, &tel, &telV, &telEnc, &telEncV); err != nil {
		t.Fatalf("linha de A: %v", err)
	}
	if email == nil || *email != "a155@t.test" || tel == nil || *tel != "900000155" || !telV || telEnc == nil || *telEnc != "900000156" || telEncV {
		t.Fatalf("A copiado errado: %v %v %v %v %v", email, tel, telV, telEnc, telEncV)
	}
	if err := d.QueryRow(`SELECT email, telefone, telefone_verificado, telefone_encarregado, telefone_encarregado_verificado FROM estudante_cadastro WHERE estudante_id = $1`, b).
		Scan(&email, &tel, &telV, &telEnc, &telEncV); err != nil {
		t.Fatalf("linha de B: %v", err)
	}
	if email != nil || tel != nil || telV || telEnc == nil || *telEnc != "900000157" || !telEncV {
		t.Fatalf("B copiado errado: %v %v %v %v %v", email, tel, telV, telEnc, telEncV)
	}

	var n int
	_ = d.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = 'projection_estudantes'
		AND column_name IN ('email','telefone','telefone_verificado','telefone_encarregado','telefone_encarregado_verificado')`).Scan(&n)
	if n != 0 {
		t.Fatalf("restaram %d colunas de contato na projeção", n)
	}
	var emailView string
	if err := d.QueryRow(`SELECT email FROM v_estudante_completo WHERE id = $1`, a).Scan(&emailView); err != nil || emailView != "a155@t.test" {
		t.Fatalf("v_estudante_completo = %q (%v)", emailView, err)
	}
	if err := d.QueryRow(`SELECT email FROM v_estudantes_com_cursos WHERE id = $1`, a).Scan(&emailView); err != nil || emailView != "a155@t.test" {
		t.Fatalf("v_estudantes_com_cursos = %q (%v)", emailView, err)
	}
	// Sem chave estrangeira e com as constraints de telefone.
	_ = d.QueryRow(`SELECT COUNT(*) FROM pg_constraint WHERE conrelid = 'estudante_cadastro'::regclass AND contype = 'f'`).Scan(&n)
	if n != 0 {
		t.Fatalf("estudante_cadastro não pode ter chave estrangeira: %d", n)
	}
	if _, err := d.Exec(`INSERT INTO estudante_cadastro (estudante_id, telefone, telefone_encarregado) VALUES ($1,'911','911')`, uuid.New()); err == nil {
		t.Fatal("telefones iguais deveriam ser recusados pelo banco")
	}
	if _, err := d.Exec(`INSERT INTO estudante_cadastro (estudante_id) VALUES ($1)`, uuid.New()); err == nil {
		t.Fatal("sem nenhum telefone deveria ser recusado pelo banco")
	}
}

package db

import (
	"os"
	"testing"

	"github.com/google/uuid"
)

// Migration 164 (Plano 2, Parte 9) sobre dados: reconstitui o estado anterior (BI
// do encarregado no estudante), roda a migration duas vezes e confere que o
// documento vai para a conta do encarregado e que nenhum conflito é escolhido em
// silêncio nem perdido.
func TestMigration164MoveDocumentoDoEncarregadoSemPerderConflitos(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	d := client.DB()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Exec(q, args...); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	exec(`ALTER TABLE projection_estudantes ADD COLUMN IF NOT EXISTS bilhete_identidade_encarregado VARCHAR(50)`)

	conta := func(codigo string) uuid.UUID {
		id := uuid.New()
		exec(`INSERT INTO projection_contas_pessoa (id, tipo, codigo, nome, genero, data_nascimento, telefone, status, created_at)
			VALUES ($1,'encarregado',$2,'Enc','feminino','1980-01-01',$3,'ativo',now())`, id, codigo, "9"+codigo[1:])
		return id
	}
	n := 0
	aluno := func(enc *uuid.UUID, numero string) uuid.UUID {
		id := uuid.New()
		n++
		codigo := "M163" + string(rune('A'+n))
		exec(`INSERT INTO projection_estudantes (id, nome, codigo_estudante, codigo_academia, status, bilhete_identidade_encarregado, documentos, created_at, updated_at)
			VALUES ($1,'A',$2,'MIG163','ativo',$3,'{"bi_encarregado":{"path":"p/bi.pdf"},"cedula_estudante":{"path":"c.pdf"}}',now(),now())`, id, codigo, numero)
		if enc != nil {
			exec(`INSERT INTO projection_encarregado_educandos (encarregado_id, estudante_id, codigo_estudante, vinculado_em) VALUES ($1,$2,$3,now())`, *enc, id, codigo)
		}
		return id
	}
	igual, diferente, repete1, repete2 := conta("E16300001"), conta("E16300002"), conta("E16300003"), conta("E16300004")
	aluno(&igual, "001LA001")
	aluno(&igual, "001la001") // o mesmo número, outra caixa
	aluno(&diferente, "002LA002")
	aluno(&diferente, "003LA003")
	aluno(&repete1, "004LA004")
	aluno(&repete2, "004LA004")
	aluno(nil, "005LA005")

	sqlMigration, err := os.ReadFile("migrations/164_documento_identificacao_encarregado_e_passaporte.sql")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // a segunda execução prova a idempotência
		if _, err := d.Exec(string(sqlMigration)); err != nil {
			t.Fatalf("migration 164 (execução %d): %v", i+1, err)
		}
	}

	numeroDe := func(id uuid.UUID) (numero, caminho string) {
		if err := d.QueryRow(`SELECT COALESCE(documento_numero,''), COALESCE(documento_arquivo->>'path','') FROM projection_contas_pessoa WHERE id=$1`, id).Scan(&numero, &caminho); err != nil {
			t.Fatal(err)
		}
		return numero, caminho
	}
	if numero, caminho := numeroDe(igual); (numero != "001LA001" && numero != "001la001") || caminho != "p/bi.pdf" {
		t.Fatalf("conta com um só número: %q %q", numero, caminho)
	}
	for _, id := range []uuid.UUID{diferente, repete1, repete2} {
		if numero, _ := numeroDe(id); numero != "" {
			t.Fatalf("conflito não pode ser resolvido em silêncio: %q", numero)
		}
	}
	for motivo, esperado := range map[string]int{"numeros_diferentes": 2, "numero_de_outro_encarregado": 2, "sem_encarregado": 1} {
		var total int
		if err := d.QueryRow(`SELECT COUNT(*) FROM encarregado_documentos_a_resolver WHERE motivo=$1 AND arquivo->>'path'='p/bi.pdf'`, motivo).Scan(&total); err != nil || total != esperado {
			t.Errorf("%s: %d, esperava %d (%v)", motivo, total, esperado, err)
		}
	}
	var sobrou int
	if err := d.QueryRow(`SELECT (SELECT COUNT(*) FROM projection_estudantes WHERE documentos ? 'bi_encarregado')
		+ (SELECT COUNT(*) FROM information_schema.columns WHERE table_name='projection_estudantes' AND column_name='bilhete_identidade_encarregado')`).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Fatalf("o documento do encarregado deveria ter saído do estudante: %d (%v)", sobrou, err)
	}
	exec(`SELECT passaporte FROM v_estudante_completo LIMIT 1`)
}

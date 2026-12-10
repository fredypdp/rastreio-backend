package testsupport

import (
	"testing"

	"github.com/google/uuid"
	"spuri/internal/db"
)

func SeedAcademiaParaCategoriaServico(t *testing.T, client *db.Client, codigo string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := client.DB().Exec(`INSERT INTO projection_academias
		(id,nivel,nome,nif,codigo_academia,provincia,endereco,nivel_escolar,status,cursos,anos_academicos,type,created_at)
		VALUES ($1,'escola','Academia categoria servico',$2,$3,'LUA','endereco','fundamental','ativo','[]'::jsonb,'["7_ano_fundamental"]'::jsonb,'private',CURRENT_TIMESTAMP)`,
		id, GeraDigitos(10), codigo)
	if err != nil {
		t.Fatal(err)
	}
	InserirAnoLetivoDaAcademiaParaTeste(t, client, id, codigo, "2026_2027", "escolar")
	if _, err := client.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash) VALUES ('academia', $1, 'hash')`, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func SeedEstudanteComAnoEscolar(t *testing.T, client *db.Client, codigoAcademia, anoEscolarFundamental string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := client.DB().Exec(`
		INSERT INTO projection_estudantes (id, nome, codigo_estudante, codigo_academia, status, genero, data_nascimento, ano_escolar_fundamental, created_at, updated_at)
		VALUES ($1, 'Estudante Catálogo', $2, $3, 'ativo', 'feminino', '2012-05-10', $4, now(), now())
	`, id, "E"+GeraDigitos(6), codigoAcademia, anoEscolarFundamental)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.DB().Exec(`INSERT INTO estudante_cadastro (estudante_id, telefone) VALUES ($1, $2)`, id, "9"+GeraDigitos(8)); err != nil {
		t.Fatal(err)
	}
	if _, err := client.DB().Exec(`INSERT INTO credenciais_conta (conta_tipo, conta_id, senha_hash) VALUES ('estudante', $1, 'hash')`, id); err != nil {
		t.Fatal(err)
	}
	return id
}

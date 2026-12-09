package testsupport

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/projections"
)

func ExtractFunctionSource(t *testing.T, source, funcSignature string) string {
	t.Helper()
	start := strings.Index(source, funcSignature)
	if start == -1 {
		t.Fatalf("função não encontrada no arquivo: %s", funcSignature)
	}
	rest := source[start:]
	end := strings.Index(rest[1:], "\nfunc ")
	if end == -1 {
		return rest
	}
	return rest[:end+1]
}

func CriarAcademiaEscolarParaTeste(t *testing.T, client *db.Client, codigo, nivelEscolar string, anos []string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	agg := &aggregates.Academia{}
	agg.SetID(id)
	nif := fmt.Sprintf("9%09d", time.Now().UnixNano()%1000000000)
	if err := agg.Criar("escola", "private", "Academia Teste "+codigo, nif, codigo, "hash", "LUA", "Rua Teste", nil, nil, nil, &nivelEscolar, nil, anos, nil); err != nil {
		t.Fatalf("erro ao criar academia de teste: %v", err)
	}
	repository := db.NewAggregateRepository(client)
	if err := repository.SaveWithAudit(agg, db.AuditContext{UserID: "integration-test", UserType: "sistema", IP: "127.0.0.1"}); err != nil {
		t.Fatalf("erro ao salvar academia de teste: %v", err)
	}
	return id
}

func NivelEscolarTestClient(t *testing.T) *db.Client {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL não definido — pulei teste de integração de nivel_escolar")
	}
	// RunMigrations() procura o diretório migrations/ relativo ao working
	// directory do processo — a partir de internal/handlers ele não é
	// encontrado, por isso o mesmo padrão de chdir usado em
	// integrationFinanceClient (financeiro_handlers_integration_test.go) é
	// replicado aqui.
	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(RaizDoRepositorio(t)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previousDir) })

	client, err := db.NewClient(db.DefaultConfig())
	if err != nil {
		t.Fatalf("erro ao conectar no banco de teste: %v", err)
	}
	// Sem isto, testes que usam este helper dependiam de outro teste (ex.:
	// integrationFinanceClient) já ter rodado as migrations antes, no MESMO
	// binário de teste — rodando isoladamente (ex.: `go test -run
	// TestAprovarSolicitacaoEdicaoBI...`), falhavam com 'relation
	// "spuri_ledger" does not exist'. RunMigrations() é idempotente (usa
	// IF NOT EXISTS), então é seguro chamar mesmo que outro teste já as
	// tenha aplicado nesta mesma conexão de banco.
	if err := client.RunMigrations(); err != nil {
		t.Fatalf("erro ao rodar migrations: %v", err)
	}
	return client
}

// DefinirAnoLetivoParaTeste define o ano letivo de uma academia pelo caminho
// real (agregado AnoLetivoAcademia, em event sourcing) e reconstrói a projeção
// do ano letivo, para o teste enxergar o resultado na hora (2B-4).
func DefinirAnoLetivoParaTeste(t *testing.T, client *db.Client, academiaID uuid.UUID, codigoAcademia, anoLetivo, tipo string, por uuid.UUID) {
	t.Helper()
	repo := db.NewAggregateRepository(client)
	a := aggregates.NovoAnoLetivoDaAcademia(academiaID, codigoAcademia)
	if existe, err := repo.Exists(a.ID); err != nil {
		t.Fatalf("ano letivo da academia: %v", err)
	} else if existe {
		agg, err := repo.Load(a.ID, aggregates.AggregateAnoLetivoAcademia)
		if err != nil {
			t.Fatalf("carregar ano letivo da academia: %v", err)
		}
		a = agg.(*aggregates.AnoLetivoAcademia)
	}
	if err := a.Definir(anoLetivo, tipo, por); err != nil {
		t.Fatalf("definir ano letivo da academia: %v", err)
	}
	if err := repo.SaveWithAudit(a, db.AuditContext{UserID: academiaID.String(), UserType: "academia", IP: "127.0.0.1"}); err != nil {
		t.Fatalf("salvar ano letivo da academia: %v", err)
	}
	if err := projections.NewAnoLetivoAcademiaProjection(client).Rebuild(); err != nil {
		t.Fatalf("reconstruir projeção do ano letivo: %v", err)
	}
}

// InserirAnoLetivoDaAcademiaParaTeste grava direto a linha do ano letivo da
// academia em projection_anos_letivos_academia (sem evento), para os testes que
// semeiam o banco por SQL (2B-4: as colunas de ano letivo saíram de
// projection_academias).
func InserirAnoLetivoDaAcademiaParaTeste(t *testing.T, client *db.Client, academiaID uuid.UUID, codigoAcademia, anoLetivo, tipo string) {
	t.Helper()
	if _, err := client.DB().Exec(`
		INSERT INTO projection_anos_letivos_academia (academia_id, codigo_academia, ano_letivo, tipo_ano_letivo, ano_letivo_ativado_em)
		VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP)
		ON CONFLICT (academia_id) DO UPDATE SET ano_letivo = EXCLUDED.ano_letivo, tipo_ano_letivo = EXCLUDED.tipo_ano_letivo`,
		academiaID, codigoAcademia, anoLetivo, tipo); err != nil {
		t.Fatalf("ano letivo da academia (teste): %v", err)
	}
}

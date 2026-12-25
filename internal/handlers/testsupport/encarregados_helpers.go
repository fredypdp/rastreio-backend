package testsupport

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
)

// VincularEncarregadoParaTeste cria a conta de um encarregado e vincula-o ao
// estudante. Com comDocumento, a conta já tem o BI e o PDF (Parte 9).
func VincularEncarregadoParaTeste(t *testing.T, client *db.Client, estudanteID uuid.UUID, codigoEstudante string, comDocumento bool) *aggregates.Encarregado {
	t.Helper()
	enc := aggregates.NewEncarregado()
	enc.SetID(uuid.New())
	if err := enc.Criar(aggregates.DadosContaPessoa{
		Codigo: "EN" + GeraDigitos(8), Nome: "Encarregado de Teste", Genero: "feminino",
		DataNascimento: time.Date(1980, 1, 2, 0, 0, 0, 0, time.UTC), Telefone: "9" + GeraDigitos(8), SenhaHash: strings.Repeat("h", 60),
	}, nil); err != nil {
		t.Fatalf("criar encarregado de teste: %v", err)
	}
	if comDocumento {
		if err := enc.DefinirDocumento(aggregates.TipoDocumentoBI, "ENC"+GeraDigitos(9), aggregates.DocumentoMatricula{Path: "teste/bi_encarregado.pdf"}, nil); err != nil {
			t.Fatalf("documento do encarregado de teste: %v", err)
		}
	}
	if err := enc.VincularEducando(estudanteID, codigoEstudante, nil, nil, nil); err != nil {
		t.Fatalf("vincular educando de teste: %v", err)
	}
	if err := db.NewAggregateRepository(client).SaveWithAudit(enc, db.AuditContext{UserID: "integration-test", UserType: "sistema", IP: "127.0.0.1"}); err != nil {
		t.Fatalf("salvar encarregado de teste: %v", err)
	}
	return enc
}

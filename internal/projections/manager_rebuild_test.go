package projections

import (
	"strings"
	"testing"
)

func TestRebuildLockRejectsConcurrentRebuildAndReleasesAfterFailure(t *testing.T) {
	manager := NewManager(nil)

	if err := manager.beginRebuild("projection:academias"); err != nil {
		t.Fatalf("begin first rebuild: %v", err)
	}

	if err := manager.beginRebuild("projection:estudantes"); err == nil || !strings.Contains(err.Error(), "rebuild já em andamento: projection:academias") {
		t.Fatalf("second begin error = %v, want rebuild-in-progress error", err)
	}

	manager.endRebuild()

	if err := manager.beginRebuild("projection:estudantes"); err != nil {
		t.Fatalf("begin after release: %v", err)
	}
	manager.endRebuild()
}

func TestRebuildProjectionUnknownNameReturnsControlledErrorAndReleasesLock(t *testing.T) {
	manager := NewManager(nil)
	maliciousName := "academias; DROP TABLE spuri_ledger"

	err := manager.RebuildProjection(maliciousName)
	if err == nil || !strings.Contains(err.Error(), "projeção não encontrada: "+maliciousName) {
		t.Fatalf("RebuildProjection(%q) error = %v, want controlled not-found error", maliciousName, err)
	}

	if err := manager.beginRebuild("projection:academias"); err != nil {
		t.Fatalf("lock was not released after unknown projection error: %v", err)
	}
	manager.endRebuild()
}

func TestDefaultRebuildOrderCoversAllRegisteredProjections(t *testing.T) {
	registeredInServer := []string{
		"anos_letivos_academia",
		"estudantes",
		"turmas",
		"notas",
		"faltas",
		"avaliacao_final",
		"solicitacoes_edicao_dados_estudante",
	}

	seen := make(map[string]bool, len(defaultRebuildOrder))
	for _, name := range defaultRebuildOrder {
		if seen[name] {
			t.Fatalf("defaultRebuildOrder contains duplicate projection %q", name)
		}
		seen[name] = true
	}

	for _, name := range registeredInServer {
		if !seen[name] {
			t.Fatalf("registered projection %q is missing from defaultRebuildOrder", name)
		}
	}
}

// Cursos e matérias são CRUD desde a Tarefa 133 (Parte 2B): suas tabelas são o
// registro oficial e não podem ser reconstruídas a partir do ledger.
func TestCursosEMateriasNaoSaoReconstruiveis(t *testing.T) {
	// 2B-4: administradores, contas de pessoa e academias também são CRUD.
	for _, name := range defaultRebuildOrder {
		if name == "admins" || name == "contas" || name == "academias" {
			t.Fatalf("%q está em defaultRebuildOrder, mas deixou de ser projeção na 2B-4", name)
		}
	}
	// Documentos extra, categorias de nota e configuração do sistema são CRUD
	// desde a Tarefa 139 (2B-1): também ficam fora da reconstrução.
	for _, name := range defaultRebuildOrder {
		if name == "cursos" || name == "materias" || name == "categorias_nota" ||
			name == "documentos_extra" || name == "configuracao_sistema" {
			t.Fatalf("%q está em defaultRebuildOrder, mas é CRUD e não pode ser reconstruído do ledger", name)
		}
	}
}

func TestOrderedRebuildProjectionNamesUsesDependencyOrderBeforeFallback(t *testing.T) {
	projections := map[string]Projection{
		"z_custom":                            nil,
		"notas":                               nil,
		"solicitacoes_edicao_dados_estudante": nil,
		"anos_letivos_academia":               nil,
		"a_custom":                            nil,
	}

	got := orderedRebuildProjectionNames(projections)
	want := []string{
		"anos_letivos_academia",
		"solicitacoes_edicao_dados_estudante",
		"notas",
		"a_custom",
		"z_custom",
	}

	if len(got) != len(want) {
		t.Fatalf("orderedRebuildProjectionNames len = %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("orderedRebuildProjectionNames[%d] = %q (%v), want %q (%v)", i, got[i], got, want[i], want)
		}
	}
}

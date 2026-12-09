package main

import (
	"net/http"
	"testing"
)

// 2B-4, grupo 1 — no router real, com PostgreSQL real: deletar um administrador
// não grava evento no ledger, grava a linha de auditoria e a deleção continua
// aparecendo no endpoint de auditoria de deleções (que passa a ler também
// auditoria_crud).
func TestAdminDeletadoFicaForaDoLedgerEApareceNaAuditoriaDeDelecoes(t *testing.T) {
	fx := setupTurmaVinculoIntegration(t)
	raiz := criarAdminCriador(t, fx)
	executorID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	vitimaID, vitimaEmail := criarAdminParaTeste(t, fx, raiz, "gerente", "SenhaGer#12345")
	tokenExecutor := tokenDe(t, executorID, "admin")

	var antes int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_type = 'Admin'`).Scan(&antes); err != nil {
		t.Fatal(err)
	}

	r, corpo := chamarJSON(fx, http.MethodDelete, "/dominis/admin/"+vitimaID, tokenExecutor, map[string]any{"motivo": "fim de contrato"})
	if r.Code != http.StatusOK {
		t.Fatalf("deletar admin: %d %v", r.Code, corpo)
	}

	// A linha da tabela foi marcada e o ledger não ganhou nenhum evento de Admin.
	var status string
	if err := fx.client.DB().QueryRow(`SELECT status FROM projection_admins WHERE id = $1`, vitimaID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "deletado" {
		t.Fatalf("status = %q, queria deletado", status)
	}
	var depois int
	if err := fx.client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_type = 'Admin'`).Scan(&depois); err != nil {
		t.Fatal(err)
	}
	if depois != antes {
		t.Fatalf("o ledger ganhou %d evento(s) de Admin; o Admin não pode gravar no ledger", depois-antes)
	}

	// A auditoria de deleções enxerga a deleção, com quem deletou e o motivo.
	r, corpo = chamarJSON(fx, http.MethodGet, "/dominis/auditoria/delecoes?tipo=administrador&limit=50", tokenExecutor, nil)
	if r.Code != http.StatusOK {
		t.Fatalf("auditoria de deleções: %d %v", r.Code, corpo)
	}
	itens, _ := corpo["delecoes"].([]any)
	var achado map[string]any
	for _, it := range itens {
		m, _ := it.(map[string]any)
		if m["entidade_id"] == vitimaID {
			achado = m
		}
	}
	if achado == nil {
		t.Fatalf("a deleção do admin %s não apareceu na auditoria: %v", vitimaID, corpo)
	}
	if achado["tipo_entidade"] != "administrador" || achado["motivo"] != "fim de contrato" ||
		achado["deletado_por"] != executorID || achado["identificador"] != vitimaEmail {
		t.Fatalf("item da auditoria incompleto: %v", achado)
	}
	if achado["deletado_por_nome"] == nil || achado["deletado_em"] == nil {
		t.Fatalf("faltam deletado_por_nome ou deletado_em: %v", achado)
	}
}

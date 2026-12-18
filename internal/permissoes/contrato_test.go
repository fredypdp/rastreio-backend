package permissoes

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// Contrato das permissões do secretário com o front-end (Parte 14 do Plano de Atualizações 2).
//
// O front-end tem um manifesto único de páginas e cada página que o secretário só abre com
// permissão cita a CHAVE do catálogo. O arquivo docs/Contratos/permissoes-do-secretario.json é a
// cópia do catálogo que o front-end consome: o teste abaixo REPROVA se o catálogo mudou e o
// arquivo não foi regenerado. Regenerar (e copiar para o front-end, em
// src/lib/permissoes-contrato.json):
//
//	ATUALIZAR_CONTRATOS=1 go test ./internal/permissoes -run Contrato
const caminhoContratoPermissoes = "../../docs/Contratos/permissoes-do-secretario.json"

type contratoPermissoes struct {
	Chaves  []string            `json:"chaves"`
	Implica map[string][]string `json:"implica"`
}

func contratoDoCatalogo() contratoPermissoes {
	c := contratoPermissoes{Chaves: Todas(), Implica: map[string][]string{}}
	for _, p := range Catalogo {
		if len(p.Implica) > 0 {
			impl := append([]string(nil), p.Implica...)
			sort.Strings(impl)
			c.Implica[p.Chave] = impl
		}
	}
	return c
}

func TestContratoPermissoesComOFrontEndEstaAtualizado(t *testing.T) {
	esperado := contratoDoCatalogo()
	if os.Getenv("ATUALIZAR_CONTRATOS") == "1" {
		dados, err := json.MarshalIndent(esperado, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(caminhoContratoPermissoes), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(caminhoContratoPermissoes, append(dados, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	dados, err := os.ReadFile(caminhoContratoPermissoes)
	if err != nil {
		t.Fatalf("contrato ausente (%v): rode ATUALIZAR_CONTRATOS=1 go test ./internal/permissoes -run Contrato", err)
	}
	var atual contratoPermissoes
	if err := json.Unmarshal(dados, &atual); err != nil {
		t.Fatalf("contrato ilegível: %v", err)
	}
	if !reflect.DeepEqual(atual, esperado) {
		t.Fatalf("o catálogo de permissões mudou e docs/Contratos/permissoes-do-secretario.json não: regenere com ATUALIZAR_CONTRATOS=1 go test ./internal/permissoes -run Contrato e copie para o front-end (src/lib/permissoes-contrato.json)")
	}
}

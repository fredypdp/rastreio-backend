package cadastros

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

func TestNormalizarCodigoCategoriaNota(t *testing.T) {
	validos := map[string]string{
		"  nota teste  ": "nota_teste", "nota   teste": "nota_teste",
		"Nota Teste 2": "nota_teste_2", "nota_teste": "nota_teste",
	}
	for in, want := range validos {
		got, err := NormalizarCodigoCategoriaNota(in)
		if err != nil || got != want {
			t.Errorf("NormalizarCodigoCategoriaNota(%q) = %q, %v — queria %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "   ", "nota-teste", "nota.teste", "nota/teste", "nota@teste", "___"} {
		if got, err := NormalizarCodigoCategoriaNota(in); err == nil {
			t.Errorf("NormalizarCodigoCategoriaNota(%q) = %q, queria erro", in, got)
		}
	}
}

func TestNovaCategoriaNotaValida(t *testing.T) {
	quem := uuid.New()
	for nome, c := range map[string]struct {
		codigo, nome string
		anos         []string
	}{
		"nome vazio":      {"p1", "  ", []string{"1_ano_superior"}},
		"sem anos":        {"p1", "Prova", nil},
		"ano em branco":   {"p1", "Prova", []string{"1_ano_superior", " "}},
		"código inválido": {"p-1", "Prova", []string{"1_ano_superior"}},
	} {
		t.Run(nome, func(t *testing.T) {
			if _, err := NovaCategoriaNota("ACA", c.codigo, c.nome, nil, c.anos, quem); err == nil {
				t.Fatal("aceitou")
			} else if _, ok := EhErroRegra(err); !ok {
				t.Fatalf("queria erro de regra: %v", err)
			}
		})
	}
	desc := "descrição"
	c, err := NovaCategoriaNota("ACA", " Prova Parcelar 1 ", " Prova parcelar ", &desc, []string{"1_ano_superior"}, quem)
	if err != nil {
		t.Fatal(err)
	}
	if c.Codigo != "prova_parcelar_1" || c.Nome != "Prova parcelar" || c.Status != CategoriaNotaAtiva || c.AdicionadoPor != quem {
		t.Fatalf("categoria: %+v", c)
	}
	// "codigo" é chave proibida na auditoria: o snapshot usa codigo_categoria.
	snap := c.snapshot()
	if _, tem := snap["codigo"]; tem {
		t.Fatal("o snapshot não pode usar a chave proibida \"codigo\"")
	}
	if snap["codigo_categoria"] != "prova_parcelar_1" {
		t.Fatalf("snapshot: %v", snap)
	}
}

func novaCategoria(t *testing.T, ac academiaTeste, codigo string, anos ...string) *CategoriaNota {
	t.Helper()
	if len(anos) == 0 {
		anos = []string{"1_ano_superior"}
	}
	c, err := NovaCategoriaNota(ac.Codigo, codigo, "Categoria "+codigo, nil, anos, ac.ID)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCategoriasNotaAdicionarRemoverEAuditar(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	a := novaAcademia(t, client)
	repo := NovoCategoriasNotaRepo(client)

	c := novaCategoria(t, a, "prova_1")
	if err := repo.Adicionar(ctx, a.Audit, c); err != nil {
		t.Fatalf("adicionar: %v", err)
	}
	if c.Version != 1 {
		t.Fatalf("version = %d", c.Version)
	}
	var evento *string
	if err := client.DB().Get(&evento, `SELECT event_id::text FROM projection_categorias_nota WHERE id = $1`, c.ID); err != nil || evento != nil {
		t.Fatalf("event_id deveria ser NULL (não há evento): %v %v", evento, err)
	}
	// duplicada ativa
	if err := repo.Adicionar(ctx, a.Audit, novaCategoria(t, a, "Prova 1")); err == nil {
		t.Fatal("categoria ativa duplicada aceita")
	} else if r, ok := EhErroRegra(err); !ok || !strings.Contains(r.Error(), "já existe nesta academia") {
		t.Fatalf("duplicada: %v", err)
	}
	if err := repo.Remover(ctx, a.Audit, a.Codigo, "  PROVA_1 "); err != nil {
		t.Fatalf("remover (com normalização): %v", err)
	}
	if err := repo.Remover(ctx, a.Audit, a.Codigo, "prova_1"); err == nil {
		t.Fatal("remover duas vezes aceito")
	} else if r, ok := EhErroRegra(err); !ok || !strings.Contains(r.Error(), "não existe nesta academia") {
		t.Fatalf("remover de novo: %v", err)
	}
	if err := repo.Remover(ctx, a.Audit, a.Codigo, "nunca_existiu"); err == nil {
		t.Fatal("remover inexistente aceito")
	}

	linhas, err := client.ListarAuditoria(ctx, EntidadeCategoriaNota, c.ID.String(), 20, 0)
	if err != nil || len(linhas) != 2 {
		t.Fatalf("auditoria: %v (%d)", err, len(linhas))
	}
	if linhas[1].Acao != "CategoriaNotaAdicionada" || linhas[0].Acao != "CategoriaNotaRemovida" {
		t.Fatalf("ações: %s, %s", linhas[1].Acao, linhas[0].Acao)
	}
	if !strings.Contains(string(linhas[0].Antes), "ativo") || !strings.Contains(string(linhas[0].Depois), "inativo") {
		t.Fatalf("antes/depois da remoção: %s / %s", linhas[0].Antes, linhas[0].Depois)
	}
}

// Antes (evento), recadastrar o código de uma categoria removida deixava a
// linha inativa para sempre (o ON CONFLICT não atualizava o status). Agora
// reativa com os dados novos.
func TestCategoriasNotaRecadastrarCodigoRemovidoReativa(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	a := novaAcademia(t, client)
	repo := NovoCategoriasNotaRepo(client)

	primeira := novaCategoria(t, a, "teste_final", "1_ano_superior")
	if err := repo.Adicionar(ctx, a.Audit, primeira); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remover(ctx, a.Audit, a.Codigo, "teste_final"); err != nil {
		t.Fatal(err)
	}
	segunda, err := NovaCategoriaNota(a.Codigo, "teste_final", "Teste final (novo)", nil, []string{"2_ano_superior", "3_ano_superior"}, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Adicionar(ctx, a.Audit, segunda); err != nil {
		t.Fatalf("recadastrar: %v", err)
	}
	if segunda.ID != primeira.ID {
		t.Fatalf("reativação deveria reaproveitar a mesma linha: %s != %s", segunda.ID, primeira.ID)
	}
	var status, nome string
	var anos string
	if err := client.DB().QueryRow(`SELECT status, nome, anos_academicos::text FROM projection_categorias_nota WHERE id = $1`, primeira.ID).Scan(&status, &nome, &anos); err != nil {
		t.Fatal(err)
	}
	if status != "ativo" || nome != "Teste final (novo)" || !strings.Contains(anos, "2_ano_superior") {
		t.Fatalf("status=%s nome=%s anos=%s", status, nome, anos)
	}
	if segunda.Version != 3 {
		t.Fatalf("version = %d, queria 3 (criar, remover, reativar)", segunda.Version)
	}
	linhas, _ := client.ListarAuditoria(ctx, EntidadeCategoriaNota, primeira.ID.String(), 20, 0)
	if len(linhas) != 3 || linhas[0].Acao != "CategoriaNotaAdicionada" || !strings.Contains(string(linhas[0].Antes), "inativo") {
		t.Fatalf("a reativação deveria auditar o estado anterior (inativo): %d linhas, %+v", len(linhas), linhas)
	}
}

func TestCategoriasNotaPorAcademiaEConcorrencia(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	a, b := novaAcademia(t, client), novaAcademia(t, client)
	repo := NovoCategoriasNotaRepo(client)

	if err := repo.Adicionar(ctx, a.Audit, novaCategoria(t, a, "prova")); err != nil {
		t.Fatal(err)
	}
	if err := repo.Adicionar(ctx, b.Audit, novaCategoria(t, b, "prova")); err != nil {
		t.Fatalf("o mesmo código em outra academia é permitido: %v", err)
	}
	if err := repo.Remover(ctx, b.Audit, b.Codigo, "prova"); err != nil {
		t.Fatal(err)
	}
	var ativaA int
	_ = client.DB().Get(&ativaA, `SELECT count(*) FROM projection_categorias_nota WHERE codigo_academia = $1 AND status = 'ativo'`, a.Codigo)
	if ativaA != 1 {
		t.Fatal("remover na academia B não pode afetar a academia A")
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	vencedoras, recusadas := 0, 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := repo.Adicionar(ctx, a.Audit, novaCategoria(t, a, "corrida"))
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				vencedoras++
			} else if _, ok := EhErroRegra(err); ok {
				recusadas++
			} else {
				t.Errorf("erro inesperado: %v", err)
			}
		}()
	}
	wg.Wait()
	if vencedoras != 1 || recusadas != 7 {
		t.Fatalf("concorrência: %d vencedoras e %d recusadas (queria 1 e 7)", vencedoras, recusadas)
	}
}

func TestCategoriasNotaAcademiaInexistente(t *testing.T) {
	client := clienteParaTeste(t)
	a := novaAcademia(t, client)
	c, _ := NovaCategoriaNota("NAOEXISTE-"+uuid.NewString()[:6], "prova", "Prova", nil, []string{"1_ano_superior"}, a.ID)
	err := NovoCategoriasNotaRepo(client).Adicionar(context.Background(), a.Audit, c)
	if _, ok := EhErroRegra(err); !ok {
		t.Fatalf("academia inexistente: %v", err)
	}
}

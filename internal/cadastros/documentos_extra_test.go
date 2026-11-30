package cadastros

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// ── Regras puras (portadas do antigo agregado DocumentoExtra) ────────────────

func TestDocumentoExtraRegrasDeCriacao(t *testing.T) {
	quem := uuid.New()
	invalidos := map[string]struct {
		rotulo, tipo string
		anos         []string
	}{
		"rótulo vazio":                      {"", "pdf", []string{"6_ano_fundamental"}},
		"rótulo só de espaços":              {"   ", "pdf", []string{"6_ano_fundamental"}},
		"rótulo com mais de 150 caracteres": {strings.Repeat("a", 151), "pdf", []string{"6_ano_fundamental"}},
		"tipo inválido":                     {"Foto 3x4", "png", []string{"6_ano_fundamental"}},
		"sem anos (nil)":                    {"Foto 3x4", "jpg", nil},
		"sem anos (vazio)":                  {"Foto 3x4", "jpg", []string{}},
		"só anos em branco":                 {"Foto 3x4", "jpg", []string{" ", ""}},
		"ano inválido":                      {"Foto 3x4", "jpg", []string{"99_ano_fundamental"}},
		"ano válido misturado com inválido": {"Foto 3x4", "jpg", []string{"6_ano_fundamental", "99_ano_fundamental"}},
		"ano sem sufixo reconhecido":        {"Foto 3x4", "jpg", []string{"fundamental"}},
	}
	for nome, c := range invalidos {
		t.Run(nome, func(t *testing.T) {
			_, err := NovoDocumentoExtra("ACA", c.rotulo, c.tipo, true, c.anos, quem)
			if _, ok := EhErroRegra(err); !ok {
				t.Fatalf("err = %v, queria erro de regra", err)
			}
		})
	}
	if _, err := NovoDocumentoExtra("  ", "Foto", "pdf", true, []string{"6_ano_fundamental"}, quem); err == nil {
		t.Fatal("codigo_academia vazio aceito")
	}

	d, err := NovoDocumentoExtra("ACA", " Foto 3x4 ", "JPG", true, []string{"6_ano_fundamental"}, quem)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Ativo || d.Rotulo != "Foto 3x4" || d.Tipo != "jpg" || !d.Obrigatorio ||
		!reflect.DeepEqual(d.AnosAcademicos, []string{"6_ano_fundamental"}) || d.CriadoPor != quem || d.ID == uuid.Nil {
		t.Fatalf("estado inesperado: %+v", d)
	}
}

func TestDocumentoExtraAnosOrdenadosSemDuplicadosEMultiNivel(t *testing.T) {
	d, err := NovoDocumentoExtra("ACA", "Atestado", "pdf", true,
		[]string{"1_ano_medio", "9_ano_fundamental", "1_ano_medio", " 9_ano_fundamental "}, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.AnosAcademicos, []string{"1_ano_medio", "9_ano_fundamental"}) {
		t.Fatalf("anos deveriam vir ordenados, sem duplicados e cruzando níveis: %v", d.AnosAcademicos)
	}
}

func TestDocumentoExtraAtualizarDesativarReativar(t *testing.T) {
	d, _ := NovoDocumentoExtra("ACA", "Foto", "jpg", false, []string{"6_ano_fundamental"}, uuid.New())
	if err := d.Atualizar("", "jpg", false, []string{"6_ano_fundamental"}); err == nil {
		t.Fatal("atualizar com rótulo vazio aceito")
	}
	if d.Rotulo != "Foto" {
		t.Fatal("atualização inválida não pode alterar o estado")
	}
	if err := d.Atualizar(" Nova foto ", "PDF", true, []string{"7_ano_fundamental", "6_ano_fundamental"}); err != nil {
		t.Fatal(err)
	}
	if d.Rotulo != "Nova foto" || d.Tipo != "pdf" || !d.Obrigatorio || !reflect.DeepEqual(d.AnosAcademicos, []string{"6_ano_fundamental", "7_ano_fundamental"}) {
		t.Fatalf("estado: %+v", d)
	}
	if err := d.Reativar(); err == nil {
		t.Fatal("reativar quem já está ativo")
	}
	if err := d.Desativar(); err != nil || d.Ativo {
		t.Fatalf("desativar: %v ativo=%v", err, d.Ativo)
	}
	if err := d.Desativar(); err == nil {
		t.Fatal("desativar duas vezes")
	}
	if err := d.Reativar(); err != nil || !d.Ativo {
		t.Fatalf("reativar: %v ativo=%v", err, d.Ativo)
	}
}

// ── Integração: banco real ───────────────────────────────────────────────────

func TestDocumentosExtraCriarAuditaEAlteraComVersaoEAntes(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	a := novaAcademia(t, client)
	repo := NovoDocumentosExtraRepo(client)

	d, err := NovoDocumentoExtra(a.Codigo, "Foto 3x4", "jpg", true, []string{"6_ano_fundamental"}, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Criar(ctx, a.Audit, d); err != nil {
		t.Fatalf("criar: %v", err)
	}
	if d.Version != 1 || d.CreatedAt.IsZero() {
		t.Fatalf("version=%d created=%v", d.Version, d.CreatedAt)
	}

	atualizado, err := repo.Alterar(ctx, a.Audit, d.ID, a.Codigo, "DocumentoExtraAtualizado", func(x *DocumentoExtra) error {
		return x.Atualizar("Foto 4x4", "pdf", false, []string{"7_ano_fundamental"})
	})
	if err != nil || atualizado.Version != 2 || atualizado.Rotulo != "Foto 4x4" {
		t.Fatalf("atualizar: %v %+v", err, atualizado)
	}
	if _, err := repo.Alterar(ctx, a.Audit, d.ID, a.Codigo, "DocumentoExtraDesativado", (*DocumentoExtra).Desativar); err != nil {
		t.Fatalf("desativar: %v", err)
	}
	if _, err := repo.Alterar(ctx, a.Audit, d.ID, a.Codigo, "DocumentoExtraDesativado", (*DocumentoExtra).Desativar); err == nil {
		t.Fatal("desativar duas vezes deveria falhar")
	}
	if _, err := repo.Alterar(ctx, a.Audit, d.ID, a.Codigo, "DocumentoExtraReativado", (*DocumentoExtra).Reativar); err != nil {
		t.Fatalf("reativar: %v", err)
	}

	linhas, err := client.ListarAuditoria(ctx, EntidadeDocumentoExtra, d.ID.String(), 20, 0)
	if err != nil || len(linhas) != 4 {
		t.Fatalf("auditoria: %v (%d linhas)", err, len(linhas))
	}
	acoes := []string{linhas[3].Acao, linhas[2].Acao, linhas[1].Acao, linhas[0].Acao}
	if !reflect.DeepEqual(acoes, []string{"DocumentoExtraCriado", "DocumentoExtraAtualizado", "DocumentoExtraDesativado", "DocumentoExtraReativado"}) {
		t.Fatalf("ações: %v", acoes)
	}
	// linhas[0] é a mais recente: o "antes" de cada uma é o estado anterior.
	if string(linhas[3].Antes) != "null" {
		t.Fatalf("criação não tem estado anterior: %s", linhas[3].Antes)
	}
	if !strings.Contains(string(linhas[2].Antes), "Foto 3x4") || !strings.Contains(string(linhas[2].Depois), "Foto 4x4") {
		t.Fatalf("atualização: antes=%s depois=%s", linhas[2].Antes, linhas[2].Depois)
	}
	if !strings.Contains(string(linhas[1].Antes), `"ativo": true`) || !strings.Contains(string(linhas[1].Depois), `"ativo": false`) {
		t.Fatalf("desativação: antes=%s depois=%s", linhas[1].Antes, linhas[1].Depois)
	}
	if !strings.Contains(string(linhas[0].Antes), `"ativo": false`) || !strings.Contains(string(linhas[0].Depois), `"ativo": true`) {
		t.Fatalf("reativação: antes=%s depois=%s", linhas[0].Antes, linhas[0].Depois)
	}
	if ok, msg, err := client.VerificarCadeiaAuditoria(ctx, EntidadeDocumentoExtra, d.ID.String()); err != nil || !ok {
		t.Fatalf("cadeia: %v %s %v", ok, msg, err)
	}
}

func TestDocumentosExtraNaoExisteEOutraAcademia(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	a, b := novaAcademia(t, client), novaAcademia(t, client)
	repo := NovoDocumentosExtraRepo(client)

	if _, err := repo.Alterar(ctx, a.Audit, uuid.New(), a.Codigo, "DocumentoExtraDesativado", (*DocumentoExtra).Desativar); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("inexistente: %v", err)
	}
	d, _ := NovoDocumentoExtra(a.Codigo, "Cédula", "pdf", true, []string{"1_ano_medio"}, a.ID)
	if err := repo.Criar(ctx, a.Audit, d); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Alterar(ctx, b.Audit, d.ID, b.Codigo, "DocumentoExtraDesativado", (*DocumentoExtra).Desativar); !errors.Is(err, ErrOutraAcademia) {
		t.Fatalf("de outra academia: %v", err)
	}
	got, err := repo.Obter(ctx, d.ID)
	if err != nil || !got.Ativo {
		t.Fatalf("o documento de outra academia não pode ter sido alterado: %v %+v", err, got)
	}
	// academia que não existe
	x, _ := NovoDocumentoExtra("NAOEXISTE-"+uuid.NewString()[:6], "Foto", "jpg", true, []string{"1_ano_medio"}, a.ID)
	if err := repo.Criar(ctx, a.Audit, x); err == nil {
		t.Fatal("documento para academia inexistente aceito")
	} else if _, ok := EhErroRegra(err); !ok {
		t.Fatalf("academia inexistente deveria ser erro de regra: %v", err)
	}
}

// O rótulo é único entre os ATIVOS da mesma academia, sem diferenciar
// maiúsculas — garantido pelo índice único, também sob concorrência.
func TestDocumentosExtraRotuloUnicoEntreOsAtivos(t *testing.T) {
	client := clienteParaTeste(t)
	ctx := context.Background()
	a, b := novaAcademia(t, client), novaAcademia(t, client)
	repo := NovoDocumentosExtraRepo(client)
	criar := func(ac academiaTeste, rotulo string) (*DocumentoExtra, error) {
		d, err := NovoDocumentoExtra(ac.Codigo, rotulo, "pdf", true, []string{"1_ano_medio"}, ac.ID)
		if err != nil {
			t.Fatal(err)
		}
		return d, repo.Criar(ctx, ac.Audit, d)
	}
	primeiro, err := criar(a, "Atestado médico")
	if err != nil {
		t.Fatal(err)
	}
	_, err = criar(a, "ATESTADO médico")
	regraErr, ok := EhErroRegra(err)
	if !ok || !strings.Contains(regraErr.Error(), MensagemRotuloDocumentoExtraRepetido) {
		t.Fatalf("rótulo repetido (outra caixa): %v", err)
	}
	if _, err := criar(b, "Atestado médico"); err != nil {
		t.Fatalf("outra academia pode usar o mesmo rótulo: %v", err)
	}
	// desativado libera o rótulo; reativar com o rótulo já ocupado falha
	if _, err := repo.Alterar(ctx, a.Audit, primeiro.ID, a.Codigo, "DocumentoExtraDesativado", (*DocumentoExtra).Desativar); err != nil {
		t.Fatal(err)
	}
	segundo, err := criar(a, "Atestado médico")
	if err != nil {
		t.Fatalf("rótulo de documento desativado deveria estar livre: %v", err)
	}
	_, err = repo.Alterar(ctx, a.Audit, primeiro.ID, a.Codigo, "DocumentoExtraReativado", (*DocumentoExtra).Reativar)
	if regraErr, ok := EhErroRegra(err); !ok || !strings.Contains(regraErr.Error(), MensagemRotuloDocumentoExtraRepetido) {
		t.Fatalf("reativar com rótulo ocupado: %v", err)
	}
	// e atualizar para o rótulo de outro ativo falha
	_, err = repo.Alterar(ctx, a.Audit, segundo.ID, a.Codigo, "DocumentoExtraAtualizado", func(x *DocumentoExtra) error {
		return x.Atualizar("Outro", "pdf", true, []string{"1_ano_medio"})
	})
	if err != nil {
		t.Fatal(err)
	}

	// Concorrência: 8 gravações simultâneas do mesmo rótulo — só uma vence.
	var wg sync.WaitGroup
	var mu sync.Mutex
	vencedoras, recusadas := 0, 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, _ := NovoDocumentoExtra(a.Codigo, "Corrida", "pdf", true, []string{"1_ano_medio"}, a.ID)
			err := repo.Criar(ctx, a.Audit, d)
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

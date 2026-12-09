package db

import (
	"testing"
	"time"

	"spuri/internal/domain/aggregates"

	"github.com/google/uuid"
)

// 2B-4, grupo 2 — secretário, professor e encarregado são gravados nas tabelas
// (projection_contas_pessoa, projection_professor_vinculos,
// projection_encarregado_educandos), auditados em auditoria_crud na mesma
// transação, e nunca entram no ledger.

func dadosContaDeTeste(prefixo string) aggregates.DadosContaPessoa {
	sufixo := uuid.NewString()[:8]
	email := prefixo + sufixo + "@example.com"
	return aggregates.DadosContaPessoa{
		Codigo: prefixo + sufixo, Nome: "Conta Teste", Genero: "masculino",
		DataNascimento: time.Date(1985, 3, 2, 0, 0, 0, 0, time.UTC),
		Email:          &email, Telefone: "9" + uuid.NewString()[:8],
		SenhaHash: hashDeTeste(),
	}
}

func telefoneAngolano() string {
	n := uuid.New().ID() % 100000000
	return "9" + padEsquerda(n, 8)
}

func padEsquerda(n uint32, tam int) string {
	s := ""
	for i := 0; i < tam; i++ {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

func contagemDe(t *testing.T, client *Client, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := client.DB().QueryRow(sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSecretarioGravaTabelaEAuditoriaSemLedger(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "academia", UserType: "academia"}
	academia := uuid.New()

	d := dadosContaDeTeste("sec")
	d.Telefone = telefoneAngolano()
	s := aggregates.NewSecretario()
	if err := s.Criar(d, academia, "ACAD1", []string{"turmas.ver"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(s, audit); err != nil {
		t.Fatal(err)
	}

	agg, err := repo.Load(s.ID, "Secretario")
	if err != nil {
		t.Fatal(err)
	}
	c := agg.(*aggregates.Secretario)
	if c.Nome != "Conta Teste" || c.Status != "ativo" || len(c.Permissoes) != 1 || c.Permissoes[0] != "turmas.ver" || c.CodigoAcademia != "ACAD1" {
		t.Fatalf("estado recarregado da tabela incorreto: %+v", c)
	}
	// O tipo errado não enxerga a linha: um secretário não carrega como professor.
	if _, err := repo.Load(s.ID, "Professor"); err == nil {
		t.Fatal("uma conta de secretário não pode ser carregada como professor")
	}

	if err := c.DefinirPermissoes([]string{"turmas.ver", "turmas.gerir"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(c, audit); err != nil {
		t.Fatal(err)
	}
	c2, _ := repo.Load(s.ID, "Secretario")
	sec := c2.(*aggregates.Secretario)
	if len(sec.Permissoes) != 2 {
		t.Fatalf("permissões = %v", sec.Permissoes)
	}
	if err := sec.Desativar(nil, "afastado"); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(sec, audit); err != nil {
		t.Fatal(err)
	}
	if st := contagemDe(t, client, `SELECT COUNT(*) FROM projection_contas_pessoa WHERE id = $1 AND status = 'inativo'`, s.ID); st != 1 {
		t.Fatal("o secretário deveria estar inativo na tabela")
	}

	if n := contagemDe(t, client, `SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1`, s.ID); n != 0 {
		t.Fatalf("o secretário não pode gravar evento no ledger: %d", n)
	}
	got := acoesAuditadas(t, client, "Secretario", s.ID)
	esperado := []string{"ContaPessoaCriada", "SecretarioPermissoesDefinidas", "ContaPessoaDesativada"}
	if len(got) != len(esperado) {
		t.Fatalf("auditoria = %v, queria %v", got, esperado)
	}
	for i := range esperado {
		if got[i] != esperado[i] {
			t.Fatalf("auditoria = %v, queria %v", got, esperado)
		}
	}
	// A auditoria registra a academia dona da ação.
	if n := contagemDe(t, client, `SELECT COUNT(*) FROM auditoria_crud WHERE entidade_id = $1 AND academia_id = $2`, s.ID.String(), academia.String()); n != 3 {
		t.Fatalf("a auditoria deveria apontar a academia dona (3 linhas), tem %d", n)
	}
}

func TestProfessorVinculosENaoReativarSoComVinculoAtivo(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "academia", UserType: "academia"}

	d := dadosContaDeTeste("prof")
	d.Telefone = telefoneAngolano()
	p := aggregates.NewProfessor()
	if err := p.Criar(d, uuid.New(), "ACAD2", nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(p, audit); err != nil {
		t.Fatal(err)
	}

	agg, _ := repo.Load(p.ID, "Professor")
	prof := agg.(*aggregates.Professor)
	materia := uuid.New()
	vid, err := prof.AtribuirVinculo("T-1A", materia, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(prof, audit); err != nil {
		t.Fatal(err)
	}
	// O vínculo ativo volta no Load.
	agg, _ = repo.Load(p.ID, "Professor")
	prof = agg.(*aggregates.Professor)
	if _, ok := prof.Vinculos[vid]; !ok || len(prof.Vinculos) != 1 {
		t.Fatalf("o vínculo %s deveria voltar da tabela: %v", vid, prof.Vinculos)
	}
	if err := prof.RemoverVinculo(vid, nil, "troca de turma"); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(prof, audit); err != nil {
		t.Fatal(err)
	}
	agg, _ = repo.Load(p.ID, "Professor")
	if len(agg.(*aggregates.Professor).Vinculos) != 0 {
		t.Fatal("o vínculo removido não pode voltar como ativo")
	}
	var motivo string
	if err := client.DB().QueryRow(`SELECT motivo_remocao FROM projection_professor_vinculos WHERE id = $1`, vid).Scan(&motivo); err != nil || motivo != "troca de turma" {
		t.Fatalf("motivo da remoção = %q (%v)", motivo, err)
	}

	// Deletar o professor encerra os vínculos que ainda estavam ativos.
	agg, _ = repo.Load(p.ID, "Professor")
	prof = agg.(*aggregates.Professor)
	v2, err := prof.AtribuirVinculo("T-2B", materia, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(prof, audit); err != nil {
		t.Fatal(err)
	}
	agg, _ = repo.Load(p.ID, "Professor")
	prof = agg.(*aggregates.Professor)
	if err := prof.Deletar(nil, "saiu"); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(prof, audit); err != nil {
		t.Fatal(err)
	}
	if n := contagemDe(t, client, `SELECT COUNT(*) FROM projection_professor_vinculos WHERE id = $1 AND removido_em IS NOT NULL AND motivo_remocao = 'conta_eliminada'`, v2); n != 1 {
		t.Fatal("deletar o professor deveria encerrar o vínculo ativo")
	}
	if n := contagemDe(t, client, `SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1`, p.ID); n != 0 {
		t.Fatalf("o professor não pode gravar evento no ledger: %d", n)
	}
}

func TestEncarregadoEducandosEmTabela(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "academia", UserType: "academia"}

	d := dadosContaDeTeste("enc")
	d.Telefone = telefoneAngolano()
	e := aggregates.NewEncarregado()
	if err := e.Criar(d, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(e, audit); err != nil {
		t.Fatal(err)
	}
	est := uuid.New()
	rel := "pai"
	agg, _ := repo.Load(e.ID, "Encarregado")
	enc := agg.(*aggregates.Encarregado)
	if err := enc.VincularEducando(est, "EST1", &rel, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(enc, audit); err != nil {
		t.Fatal(err)
	}
	agg, _ = repo.Load(e.ID, "Encarregado")
	enc = agg.(*aggregates.Encarregado)
	ed, ok := enc.Educandos[est]
	if !ok || ed.CodigoEstudante != "EST1" || ed.Relacao == nil || *ed.Relacao != "pai" {
		t.Fatalf("educando recarregado da tabela incorreto: %+v", enc.Educandos)
	}

	// Um estudante só pode ter um encarregado ativo: o segundo vínculo é recusado
	// e NÃO deixa auditoria nem efeito para trás (antes a projeção o descartava em silêncio).
	outro := aggregates.NewEncarregado()
	d2 := dadosContaDeTeste("encb")
	d2.Telefone = telefoneAngolano()
	if err := outro.Criar(d2, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(outro, audit); err != nil {
		t.Fatal(err)
	}
	agg, _ = repo.Load(outro.ID, "Encarregado")
	enc2 := agg.(*aggregates.Encarregado)
	if err := enc2.VincularEducando(est, "EST1", &rel, nil, nil); err != nil {
		t.Fatal(err)
	}
	antes := len(acoesAuditadas(t, client, "Encarregado", outro.ID))
	if err := repo.SaveWithAudit(enc2, audit); err == nil {
		t.Fatal("o estudante já tem encarregado ativo: o segundo vínculo deveria ser recusado")
	}
	if depois := len(acoesAuditadas(t, client, "Encarregado", outro.ID)); depois != antes {
		t.Fatalf("a falha deixou auditoria para trás: %d -> %d", antes, depois)
	}

	// Desvincular e relação.
	agg, _ = repo.Load(e.ID, "Encarregado")
	enc = agg.(*aggregates.Encarregado)
	if err := enc.DesvincularEducando(est, "pedido", nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(enc, audit); err != nil {
		t.Fatal(err)
	}
	agg, _ = repo.Load(e.ID, "Encarregado")
	if len(agg.(*aggregates.Encarregado).Educandos) != 0 {
		t.Fatal("o educando desvinculado não pode voltar como ativo")
	}
	if n := contagemDe(t, client, `SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1`, e.ID); n != 0 {
		t.Fatalf("o encarregado não pode gravar evento no ledger: %d", n)
	}
}

func TestContaDePessoaEmailEmUsoNaoGravaNemAudita(t *testing.T) {
	client := clienteIsoladoParaTeste(t)
	repo := NewAggregateRepository(client)
	audit := AuditContext{UserID: "academia", UserType: "academia"}

	d1 := dadosContaDeTeste("a")
	d1.Telefone = telefoneAngolano()
	um := aggregates.NewSecretario()
	if err := um.Criar(d1, uuid.New(), "AC", []string{"turmas.ver"}, nil); err != nil {
		t.Fatal(err)
	}
	d2 := dadosContaDeTeste("b")
	d2.Telefone = telefoneAngolano()
	outro := aggregates.NewSecretario()
	if err := outro.Criar(d2, uuid.New(), "AC", []string{"turmas.ver"}, nil); err != nil {
		t.Fatal(err)
	}
	for _, s := range []*aggregates.Secretario{um, outro} {
		if err := repo.SaveWithAudit(s, audit); err != nil {
			t.Fatal(err)
		}
	}
	agg, _ := repo.Load(outro.ID, "Secretario")
	c := agg.(*aggregates.Secretario)
	if err := c.AtualizarDados(nil, nil, nil, d1.Email, nil); err != nil {
		t.Fatal(err)
	}
	antes := len(acoesAuditadas(t, client, "Secretario", outro.ID))
	if err := repo.SaveWithAudit(c, audit); err == nil {
		t.Fatal("e-mail de outra conta deveria ser recusado")
	}
	if depois := len(acoesAuditadas(t, client, "Secretario", outro.ID)); depois != antes {
		t.Fatalf("a falha deixou auditoria: %d -> %d", antes, depois)
	}
}

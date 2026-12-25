package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"spuri/internal/handlers/testsupport"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/cadastros"
	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/projections"
)

// ============================================================================
// Portão da 2B-4 (Tarefa 138): as demais projeções não dependem dos eventos de
// conta e de academia.
// ============================================================================
//
// A 2B-4 tira Academia, Admin, Secretario, Professor e Encarregado do ledger.
// Antes disso é preciso provar que NENHUMA outra projeção precisa daqueles
// eventos para se reconstruir. A prova:
//
//  1. banco A: ledger com academias, admin, secretário, professor (com vínculo),
//     encarregado (com educando), estudantes, notas e faltas; reconstrução
//     completa; foto (hash das linhas) das tabelas de todas as outras projeções;
//  2. banco B: um banco novo com o MESMO ledger, menos os eventos que a 2B-4
//     tira (ConversaoPendenteEventos da 2B-4), com o hash do ledger refeito.
//     As tabelas do grupo (academias, admins, contas) entram como a 2B-4 as
//     deixa: tabelas CRUD, com as linhas como estão. Só as outras projeções
//     são registradas e reconstruídas;
//  3. a foto de B tem de ser igual à de A, tabela por tabela;
//  4. controle negativo: sem as linhas de projection_academias o resultado
//     muda — a dependência real (EstudanteProjection lê a tabela de academias)
//     e a razão pela qual a academia continua tabela na 2B-4.

type cenarioPortao struct {
	academiaA, academiaB *aggregates.Academia
}

func novoClienteEm(t *testing.T, url string) *db.Client {
	t.Helper()
	t.Setenv("DATABASE_URL", url)
	c, err := db.NewClient(db.DefaultConfig())
	if err != nil {
		t.Fatalf("conectar em %s: %v", url, err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if err := c.RunMigrations(); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return c
}

func montarCenarioPortao(t *testing.T, client *db.Client, repo *db.AggregateRepository) cenarioPortao {
	t.Helper()
	ctx := context.Background()
	seq := time.Now().UnixNano()
	acA := criarAcademiaCorrecao(t, repo, seq, "A")
	acB := criarAcademiaCorrecao(t, repo, seq, "B")
	audA := db.AuditContext{UserID: acA.ID.String(), UserType: "academia", IP: "127.0.0.1"}
	testsupport.DefinirAnoLetivoParaTeste(t, client, acA.ID, acA.CodigoAcademia, "2025_2026", "escolar", acA.ID)
	if err := repo.SaveWithAudit(acA, audA); err != nil {
		t.Fatal(err)
	}

	// As contas só aceitam uma academia que já está na projeção.

	// Admin
	admin := aggregates.NewAdmin()
	telAdmin := fmt.Sprintf("9%08d", (seq+9)%100_000_000)
	hashBcrypt := "$2a$10$" + strings.Repeat("a", 53) // 60 caracteres, como um bcrypt
	if err := admin.Criar("Admin do portão", fmt.Sprintf("portao%d@spuri.ao", seq%100000), &telAdmin, hashBcrypt, "adm", nil); err != nil {
		t.Fatalf("criar admin: %v", err)
	}
	if err := repo.SaveWithAudit(admin, db.AuditContext{UserID: uuid.NewString(), UserType: "admin", IP: "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}

	dados := func(cod, nome, genero string, n int64) aggregates.DadosContaPessoa {
		return aggregates.DadosContaPessoa{
			Codigo: cod, Nome: nome, Genero: genero,
			DataNascimento: time.Date(1985, 3, 4, 0, 0, 0, 0, time.UTC),
			Telefone:       fmt.Sprintf("9%08d", (seq+n)%100_000_000), SenhaHash: "$2a$10$" + strings.Repeat("b", 53),
		}
	}
	// Secretário
	sec := aggregates.NewSecretario()
	dadosSec, emailSec := dados(fmt.Sprintf("SEC%d", seq%100000), "Secretária do portão", "feminino", 1), fmt.Sprintf("sec%d@portao.test", seq)
	dadosSec.Email = &emailSec
	if err := sec.Criar(dadosSec, acA.ID, acA.CodigoAcademia, []string{"estudantes.ver"}, nil); err != nil {
		t.Fatalf("criar secretário: %v", err)
	}
	if err := repo.SaveWithAudit(sec, audA); err != nil {
		t.Fatal(err)
	}
	// Professor com vínculo
	prof := aggregates.NewProfessor()
	if err := prof.Criar(dados(fmt.Sprintf("PRF%d", seq%100000), "Professor do portão", "masculino", 2), acA.ID, acA.CodigoAcademia, nil); err != nil {
		t.Fatalf("criar professor: %v", err)
	}
	if _, err := prof.AtribuirVinculo("TURMA-PORTAO", uuid.New(), nil); err != nil {
		t.Fatalf("vínculo do professor: %v", err)
	}
	if err := repo.SaveWithAudit(prof, audA); err != nil {
		t.Fatal(err)
	}

	// Matéria (CRUD), estudante, nota e falta
	materia, err := cadastros.NovaMateria("Matemática portão", "fundamental", []string{"1_ano_fundamental"}, acA.CodigoAcademia, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := cadastros.NovoMateriasRepo(client).Criar(ctx, audA, materia); err != nil {
		t.Fatal(err)
	}
	ano := "1_ano_fundamental"
	codigoAluno := fmt.Sprintf("%07d", seq%10_000_000)
	tel := fmt.Sprintf("9%08d", seq%100_000_000)
	bi := fmt.Sprintf("BI%09d", seq%1_000_000_000)
	est := aggregates.NewEstudante()
	if err := est.CriarComVinculoComDocumentosOpcionais("Aluno do portão", codigoAluno, "hash", nil, nil, &tel, nil, &bi, "masculino",
		time.Date(2014, 1, 1, 0, 0, 0, 0, time.UTC), &ano, nil, nil, nil, nil, &acA.ID, acA.CodigoAcademia); err != nil {
		t.Fatalf("criar estudante: %v", err)
	}
	if err := repo.SaveWithAudit(est, audA); err != nil {
		t.Fatal(err)
	}
	if err := projections.NewEstudanteProjection(client).Rebuild(); err != nil {
		t.Fatalf("projetar estudantes: %v", err)
	}
	if err := est.RegistrarNota(acA.CodigoAcademia, "2026", ano, "1_trimestre", materia.ID, aggregates.TipoEscolar, "nota_professor", 8, nil,
		[]string{"nota_professor", "prova_trimestral"}, aggregates.PeriodosEscolar, acA.ID, 10); err != nil {
		t.Fatal(err)
	}
	if err := est.RegistrarFalta(acA.CodigoAcademia, "2026", ano, "1_trimestre", time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), materia.ID, 2, nil,
		acA.ID, aggregates.PeriodosEscolar, aggregates.MaxQuantidadeFaltasPadrao); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(est, audA); err != nil {
		t.Fatal(err)
	}

	// Encarregado com educando
	enc := aggregates.NewEncarregado()
	if err := enc.Criar(dados(fmt.Sprintf("ENC%d", seq%100000), "Encarregado do portão", "masculino", 3), nil); err != nil {
		t.Fatalf("criar encarregado: %v", err)
	}
	pai := "pai"
	if err := enc.VincularEducando(est.ID, codigoAluno, &pai, nil, nil); err != nil {
		t.Fatalf("vincular educando: %v", err)
	}
	if err := repo.SaveWithAudit(enc, audA); err != nil {
		t.Fatal(err)
	}
	return cenarioPortao{academiaA: acA, academiaB: acB}
}

// fotoTabelas devolve, por tabela, "<linhas>:<md5>". Ficam de fora as colunas
// que dizem COMO/QUANDO a linha foi escrita e não o que ela é: carimbos de
// manutenção (created_at, updated_at, ...) e chaves de sequência (bigserial
// com nextval, que avançam a cada reconstrução).
func fotoTabelas(t *testing.T, client *db.Client, tabelas []string) map[string]string {
	t.Helper()
	foto := map[string]string{}
	for _, tabela := range tabelas {
		var existe bool
		if err := client.DB().Get(&existe, `SELECT to_regclass($1) IS NOT NULL`, tabela); err != nil || !existe {
			t.Fatalf("tabela %s não existe (err=%v)", tabela, err)
		}
		var ignoradas []string
		rows, err := client.DB().Query(`SELECT column_name FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = $1
			  AND ((data_type LIKE 'timestamp%'
			        AND column_name IN ('created_at','updated_at','atualizado_em','criado_em','recorded_at','processed_at'))
			       OR column_default LIKE 'nextval(%')`, tabela)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var c string
			_ = rows.Scan(&c)
			ignoradas = append(ignoradas, c)
		}
		rows.Close()
		ignoradasSQL := "ARRAY[]::text[]"
		if len(ignoradas) > 0 {
			ignoradasSQL = "ARRAY['" + strings.Join(ignoradas, "','") + "']"
		}
		var n int
		var h string
		q := fmt.Sprintf(`SELECT count(*), COALESCE(md5(string_agg(j, '|' ORDER BY j)), 'vazio')
			FROM (SELECT (to_jsonb(x) - %s)::text AS j FROM %s x) s`, ignoradasSQL, tabela)
		if err := client.DB().QueryRow(q).Scan(&n, &h); err != nil {
			t.Fatalf("foto de %s: %v", tabela, err)
		}
		foto[tabela] = fmt.Sprintf("%d:%s", n, h)
	}
	return foto
}

func tabelasDeProjecoes(t *testing.T, regs map[string]projections.Projection, nomes ...string) []string {
	t.Helper()
	var out []string
	for _, n := range nomes {
		p, ok := regs[n].(projections.DeclaraTabelas)
		if !ok {
			t.Fatalf("projeção %q não declara tabelas", n)
		}
		out = append(out, p.TabelasReconstruidas()...)
	}
	return out
}

// copiaLedgerSemEventosDa2B4 copia o ledger de origem para o destino, sem os
// eventos que a 2B-4 tira, renumerando as versões por agregado, mantendo o
// recorded_at original (algumas projeções o usam, ex.: vinculado_em) e deixando
// o trigger do ledger refazer a cadeia de hash.
func copiaLedgerSemEventosDa2B4(t *testing.T, origem, destino *db.Client) (copiados, omitidos int) {
	t.Helper()
	rows, err := origem.DB().Query(`SELECT event_id, aggregate_id, aggregate_type, event_type, payload, metadata, occurred_at, recorded_at
		FROM spuri_ledger ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	versao := map[uuid.UUID]int{}
	for rows.Next() {
		var evID, aggID uuid.UUID
		var aggType, evType string
		var payload, metadata []byte
		var ocorrido, gravado time.Time
		if err := rows.Scan(&evID, &aggID, &aggType, &evType, &payload, &metadata, &ocorrido, &gravado); err != nil {
			t.Fatal(err)
		}
		if db.EntregaDeConversaoDoEvento(evType) == db.EntregaConversao2B4 {
			omitidos++
			continue
		}
		versao[aggID]++
		if _, err := destino.DB().Exec(`INSERT INTO spuri_ledger
			(event_id, aggregate_id, aggregate_type, event_type, event_version, payload, metadata, occurred_at, recorded_at)
			VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7::jsonb,$8,$9)`,
			evID, aggID, aggType, evType, versao[aggID], string(payload), string(metadata), ocorrido, gravado); err != nil {
			t.Fatalf("copiar evento %s/%s: %v", aggType, evType, err)
		}
		copiados++
	}
	return copiados, omitidos
}

func copiaLinhasDasTabelas(t *testing.T, origem, destino *db.Client, tabelas []string) {
	t.Helper()
	for _, tabela := range tabelas {
		var js string
		if err := origem.DB().Get(&js, fmt.Sprintf(`SELECT COALESCE(jsonb_agg(to_jsonb(x)), '[]'::jsonb)::text FROM %s x`, tabela)); err != nil {
			t.Fatalf("ler %s: %v", tabela, err)
		}
		if _, err := destino.DB().Exec(fmt.Sprintf(`INSERT INTO %s SELECT * FROM jsonb_populate_recordset(NULL::%s, $1::jsonb)`, tabela, tabela), js); err != nil {
			t.Fatalf("copiar linhas de %s: %v", tabela, err)
		}
	}
}

func linhasComoTexto(t *testing.T, c *db.Client, tabela string) string {
	t.Helper()
	var js string
	if err := c.DB().Get(&js, `SELECT COALESCE(jsonb_agg(to_jsonb(x))::text, '[]') FROM `+tabela+` x`); err != nil {
		return err.Error()
	}
	return js
}

func contaLinhasDe(t *testing.T, c *db.Client, tabela string) int {
	t.Helper()
	var n int
	if err := c.DB().Get(&n, `SELECT count(*) FROM `+tabela); err != nil {
		t.Fatalf("contar %s: %v", tabela, err)
	}
	return n
}

func TestPortaoDa2B4ProjecoesRestantesNaoDependemDosEventosDeContaEAcademia(t *testing.T) {
	if os.Getenv("SPURI_RUN_DB_INTEGRITY_TESTS") != "1" {
		t.Skip("set SPURI_RUN_DB_INTEGRITY_TESTS=1 with an isolated PostgreSQL database to run")
	}
	t.Setenv("ENV", "test")
	prev, _ := os.Getwd()
	_ = os.Chdir("../..")
	t.Cleanup(func() { _ = os.Chdir(prev) })

	// ── Banco A: o mundo de hoje ─────────────────────────────────────────
	bancoIsolado(t)
	urlA := os.Getenv("DATABASE_URL")
	clientA := novoClienteEm(t, urlA)
	repoA := db.NewAggregateRepository(clientA)
	montarCenarioPortao(t, clientA, repoA)

	pmA := projections.NewManager(clientA)
	registrarProjecoes(pmA, clientA)
	regsA := pmA.RegisteredProjections()
	if err := pmA.RebuildAllProjections(); err != nil {
		t.Fatalf("reconstrução completa em A: %v", err)
	}

	// 2B-4, grupos 1 e 2: "admins" e "contas" já não são projeções (as tabelas
	// são CRUD e vêm de db.TabelasCRUD). Resta a academia.
	// 2B-4, grupo 3: a academia também. Não resta projeção do grupo.
	grupo := []string{}
	tabelasDoGrupo := []string{}
	var outros []string
	for nome := range regsA {
		eGrupo := false
		for _, g := range grupo {
			if nome == g {
				eGrupo = true
			}
		}
		if !eGrupo {
			outros = append(outros, nome)
		}
	}
	sort.Strings(outros)
	tabelasOutros := tabelasDeProjecoes(t, regsA, outros...)
	sort.Strings(tabelasOutros)

	// Não-vacuidade: o cenário preencheu as tabelas que importam.
	for tabela, minimo := range map[string]int{
		"projection_academias": 2, "projection_admins": 1, "projection_contas_pessoa": 2,
		"projection_professor_vinculos": 1, "projection_encarregado_educandos": 1,
		"projection_estudantes": 1, "projection_notas": 1, "projection_faltas": 1,
	} {
		if n := contaLinhasDe(t, clientA, tabela); n < minimo {
			t.Fatalf("o cenário deixou %s com %d linha(s), queria pelo menos %d", tabela, n, minimo)
		}
	}

	// Controle de determinismo: reconstruir de novo em A dá a mesma foto.
	fotoA := fotoTabelas(t, clientA, tabelasOutros)
	if err := pmA.RebuildAllProjections(); err != nil {
		t.Fatalf("segunda reconstrução em A: %v", err)
	}
	if again := fotoTabelas(t, clientA, tabelasOutros); fmt.Sprint(again) != fmt.Sprint(fotoA) {
		t.Fatalf("a reconstrução não é determinística em A (o teste não pode concluir nada):\n%v\n%v", fotoA, again)
	}

	// ── Banco B: o mundo da 2B-4 ─────────────────────────────────────────
	montaB := func(copiarAcademias bool) (*db.Client, error) {
		bancoIsolado(t)
		clientB := novoClienteEm(t, os.Getenv("DATABASE_URL"))
		copiados, omitidos := copiaLedgerSemEventosDa2B4(t, clientA, clientB)
		// 2B-4 concluída: o sistema não grava mais NENHUM evento de conta, de
		// acesso ou de academia (o filtro não tem o que omitir). Se omitir, algum
		// caminho voltou a gravar um tipo já convertido no ledger.
		if copiados == 0 || omitidos != 0 {
			t.Fatalf("ledger copiado=%d omitido=%d: o cenário não deveria gerar evento de tipo convertido", copiados, omitidos)
		}
		t.Logf("ledger de B: %d eventos copiados, %d da 2B-4 omitidos", copiados, omitidos)
		copiaLinhasDasTabelas(t, clientA, clientB, tabelasDoGrupo)
		// As tabelas CRUD (academias, contas, cursos, matérias, turmas...) não vêm
		// do ledger: ficam como estão, e as projeções restantes dependem delas
		// (ex.: nota -> matéria). No controle negativo, as academias ficam de fora.
		crud := make([]string, 0, len(db.TabelasCRUD))
		for _, tb := range db.TabelasCRUD {
			if !copiarAcademias && tb == db.TabelaAcademias {
				continue
			}
			crud = append(crud, tb)
		}
		copiaLinhasDasTabelas(t, clientA, clientB, crud)

		pmB := projections.NewManager(clientB)
		registrarProjecoes(pmB, clientB)
		for _, g := range grupo { // a 2B-4 tira estas projeções
			pmB.UnregisterProjection(g)
		}
		return clientB, pmB.RebuildAllProjections()
	}

	clientB, err := montaB(true)
	if err != nil {
		t.Fatalf("reconstrução em B (sem os eventos da 2B-4) falhou: %v", err)
	}
	fotoB := fotoTabelas(t, clientB, tabelasOutros)
	var diferentes []string
	for _, tabela := range tabelasOutros {
		if fotoA[tabela] != fotoB[tabela] {
			diferentes = append(diferentes, fmt.Sprintf("%s (A=%s B=%s)", tabela, fotoA[tabela], fotoB[tabela]))
		}
	}
	if len(diferentes) > 0 {
		for _, tabela := range tabelasOutros {
			if fotoA[tabela] != fotoB[tabela] {
				t.Logf("linhas de %s em A: %s", tabela, linhasComoTexto(t, clientA, tabela))
				t.Logf("linhas de %s em B: %s", tabela, linhasComoTexto(t, clientB, tabela))
			}
		}
		t.Fatalf("PORTÃO FECHADO: %d tabela(s) reconstruem diferente sem os eventos da 2B-4:\n  %s",
			len(diferentes), strings.Join(diferentes, "\n  "))
	}
	t.Logf("portão aberto: %d tabelas de %d projeções reconstroem idênticas sem os eventos da 2B-4", len(tabelasOutros), len(outros))

	// ── Controle negativo: sem a tabela de academias o resultado muda ─────
	clientC, errC := montaB(false)
	if errC == nil {
		fotoC := fotoTabelas(t, clientC, tabelasOutros)
		igual := true
		for _, tabela := range tabelasOutros {
			if fotoA[tabela] != fotoC[tabela] {
				igual = false
			}
		}
		if igual {
			t.Fatal("controle negativo: sem projection_academias o resultado deveria mudar (o teste não enxerga a dependência)")
		}
	}
	t.Logf("controle negativo ok: sem as linhas de projection_academias a reconstrução falha ou muda (err=%v)", errC)
}

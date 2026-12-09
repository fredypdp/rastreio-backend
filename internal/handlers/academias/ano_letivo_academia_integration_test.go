package academias

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/testsupport"
	"spuri/internal/projections"
)

// 2B-4, grupo 3 — o ano letivo da academia é o agregado AnoLetivoAcademia (event
// sourcing, ID derivado da academia), projetado em projection_anos_letivos_academia
// e juntado à leitura da academia.

func anoLetivoDaLeitura(t *testing.T, client *db.Client, id uuid.UUID) (ano, tipo *string, historico int) {
	t.Helper()
	dto, err := projections.NewAcademiaProjection(client).GetByID(id)
	if err != nil || dto == nil {
		t.Fatalf("ler academia: %v", err)
	}
	return dto.AnoLetivo, dto.TipoAnoLetivo, len(dto.AnosLetivosLista)
}

func TestAnoLetivoAcademiaEventSourcingProjecaoELeitura(t *testing.T) {
	client := testsupport.NivelEscolarTestClient(t)
	codigo := "AL" + uuid.NewString()[:6]
	id := testsupport.CriarAcademiaEscolarParaTeste(t, client, codigo, "fundamental", []string{"7_ano_fundamental"})
	repo := db.NewAggregateRepository(client)
	audit := db.AuditContext{UserID: id.String(), UserType: "academia", IP: "127.0.0.1"}
	quem := uuid.New()

	// Sem ano letivo definido: a leitura devolve nil (e a academia continua legível).
	if ano, _, _ := anoLetivoDaLeitura(t, client, id); ano != nil {
		t.Fatalf("academia nova não tem ano letivo, veio %v", *ano)
	}

	al, err := apoio.CarregarAnoLetivoDaAcademia(repo, id, codigo)
	if err != nil {
		t.Fatal(err)
	}
	if al.ID != aggregates.AnoLetivoAcademiaID(id) {
		t.Fatal("o ID do agregado deve ser derivado do ID da academia")
	}
	if err := al.Definir("2025_2026", "escolar", quem); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(al, audit); err != nil {
		t.Fatal(err)
	}

	// Os eventos ficam no ledger, sob o agregado AnoLetivoAcademia (e não sob Academia).
	var sob, sobAcademia int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1 AND aggregate_type = 'AnoLetivoAcademia'`, al.ID).Scan(&sob); err != nil || sob != 1 {
		t.Fatalf("eventos de ano letivo no ledger = %d (%v), queria 1", sob, err)
	}
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1`, id).Scan(&sobAcademia); err != nil || sobAcademia != 0 {
		t.Fatalf("a academia não pode ter evento no ledger: %d (%v)", sobAcademia, err)
	}

	// A projeção traz o ano letivo para a leitura da academia.
	pj := projections.NewAnoLetivoAcademiaProjection(client)
	if err := pj.Rebuild(); err != nil {
		t.Fatal(err)
	}
	ano, tipo, hist := anoLetivoDaLeitura(t, client, id)
	if ano == nil || *ano != "2025_2026" || tipo == nil || *tipo != "escolar" || hist != 1 {
		t.Fatalf("leitura: ano=%v tipo=%v histórico=%d", ano, tipo, hist)
	}

	// Recarregar o agregado devolve o estado; finalizar e avançar mantém o histórico.
	al, err = apoio.CarregarAnoLetivoDaAcademia(repo, id, codigo)
	if err != nil {
		t.Fatal(err)
	}
	if al.AnoLetivo == nil || *al.AnoLetivo != "2025_2026" || al.CodigoAcademia != codigo || al.AcademiaID != id {
		t.Fatalf("estado recarregado do ledger incorreto: %+v", al)
	}
	if err := al.Finalizar("2025_2026", "escolar", quem, "fim do ano"); err != nil {
		t.Fatal(err)
	}
	if err := al.Definir("2026_2027", "escolar", quem); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveWithAudit(al, audit); err != nil {
		t.Fatal(err)
	}
	if err := pj.Rebuild(); err != nil {
		t.Fatal(err)
	}
	ano, _, hist = anoLetivoDaLeitura(t, client, id)
	if ano == nil || *ano != "2026_2027" || hist != 2 {
		t.Fatalf("depois de finalizar e avançar: ano=%v histórico=%d", ano, hist)
	}
	var finalizados int
	if err := client.DB().QueryRow(`SELECT COUNT(*) FROM projection_anos_letivos_academia_finalizacoes WHERE academia_id = $1 AND ano_letivo = '2025_2026' AND finalizado`, id).Scan(&finalizados); err != nil || finalizados != 1 {
		t.Fatalf("finalizações = %d (%v), queria 1", finalizados, err)
	}

	// Reconstruir de novo dá o mesmo resultado (determinismo) e não toca a academia.
	if err := pj.Rebuild(); err != nil {
		t.Fatal(err)
	}
	if a2, _, h2 := anoLetivoDaLeitura(t, client, id); a2 == nil || *a2 != "2026_2027" || h2 != 2 {
		t.Fatalf("a reconstrução não é determinística: ano=%v histórico=%d", a2, h2)
	}

	// Regras do agregado: formato e tipo.
	if err := al.Definir("2025-2026", "escolar", quem); err == nil {
		t.Fatal("formato inválido deveria ser recusado")
	}
	if err := al.Definir("2025_2027", "escolar", quem); err == nil {
		t.Fatal("anos não consecutivos deveriam ser recusados")
	}
	if err := al.Definir("2027_2028", "outro", quem); err == nil {
		t.Fatal("tipo inválido deveria ser recusado")
	}
}

// Os eventos antigos de ano letivo, congelados dentro do fluxo do agregado
// "Academia", continuam sendo entendidos pela projeção nova.
func TestProjecaoDoAnoLetivoEntendeEventosAntigosDoFluxoDaAcademia(t *testing.T) {
	client := testsupport.NivelEscolarTestClient(t)
	codigo := "AN" + uuid.NewString()[:6]
	id := testsupport.CriarAcademiaEscolarParaTeste(t, client, codigo, "fundamental", []string{"7_ano_fundamental"})
	quem := uuid.New()
	agora := time.Now()

	antigo, _ := json.Marshal(map[string]any{
		"CodigoAcademia": codigo, "AnoLetivo": "2024_2025", "Tipo": "escolar",
		"DefinidoPor": quem, "DefinidoEm": agora,
		"AnosLetivoLista": []map[string]any{{"ano_letivo": "2024_2025", "tipo": "escolar", "definido_por": quem, "definido_em": agora}},
	})
	pj := projections.NewAnoLetivoAcademiaProjection(client)
	ev := db.Event{AggregateID: id, AggregateType: "Academia", EventType: "AnoLetivoAcademiaDefinido", EventID: uuid.New(), EventVersion: 2, Payload: antigo}
	if err := pj.Handle(ev); err != nil {
		t.Fatal(err)
	}
	if ano, _, hist := anoLetivoDaLeitura(t, client, id); ano == nil || *ano != "2024_2025" || hist != 1 {
		t.Fatalf("evento antigo: ano=%v histórico=%d", ano, hist)
	}

	// Eventos de outros agregados e de outros tipos são ignorados.
	if err := pj.Handle(db.Event{AggregateID: id, AggregateType: "Estudante", EventType: "AnoLetivoAcademiaDefinido", Payload: antigo}); err != nil {
		t.Fatal(err)
	}
	if err := pj.Handle(db.Event{AggregateID: id, AggregateType: "Academia", EventType: "AcademiaAtivada", Payload: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
}

// Migration 154 sobre dados de verdade: reconstitui o estado ANTERIOR (colunas de
// ano letivo em projection_academias), roda o SQL de novo e confere a cópia e a
// remoção das colunas.
func TestMigration154CopiaOAnoLetivoERemoveAsColunas(t *testing.T) {
	client := testsupport.NivelEscolarTestClient(t) // o helper já fez chdir para a raiz
	conn := client.DB()
	if _, err := conn.Exec(`ALTER TABLE projection_academias
		ADD COLUMN IF NOT EXISTS ano_letivo VARCHAR(20),
		ADD COLUMN IF NOT EXISTS tipo_ano_letivo VARCHAR(20),
		ADD COLUMN IF NOT EXISTS ano_letivo_ativado_em TIMESTAMP,
		ADD COLUMN IF NOT EXISTS ano_letivo_ativado_por UUID,
		ADD COLUMN IF NOT EXISTS anos_letivos_lista JSONB`); err != nil {
		t.Fatal(err)
	}
	id := testsupport.CriarAcademiaEscolarParaTeste(t, client, "M154"+uuid.NewString()[:5], "fundamental", []string{"7_ano_fundamental"})
	if _, err := conn.Exec(`UPDATE projection_academias SET ano_letivo = '2025_2026', tipo_ano_letivo = 'escolar',
		ano_letivo_ativado_em = NOW(), anos_letivos_lista = '[{"ano_letivo":"2025_2026"}]'::jsonb WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`DELETE FROM projection_anos_letivos_academia WHERE academia_id = $1`, id); err != nil {
		t.Fatal(err)
	}

	bruto, err := os.ReadFile("migrations/154_ano_letivo_academia_agregado_proprio.sql")
	if err != nil {
		t.Fatalf("ler a migration: %v", err)
	}
	if _, err := conn.Exec(string(bruto)); err != nil {
		t.Fatalf("rodar a migration 154: %v", err)
	}

	var ano, tipo string
	var lista string
	if err := conn.QueryRow(`SELECT ano_letivo, tipo_ano_letivo, anos_letivos_lista::text FROM projection_anos_letivos_academia WHERE academia_id = $1`, id).Scan(&ano, &tipo, &lista); err != nil {
		t.Fatalf("a migration deveria copiar o ano letivo: %v", err)
	}
	if ano != "2025_2026" || tipo != "escolar" || lista == "[]" {
		t.Fatalf("cópia incorreta: ano=%q tipo=%q lista=%s", ano, tipo, lista)
	}
	var colunas int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = 'projection_academias'
		AND column_name IN ('ano_letivo','tipo_ano_letivo','ano_letivo_ativado_em','ano_letivo_ativado_por','anos_letivos_lista')`).Scan(&colunas); err != nil || colunas != 0 {
		t.Fatalf("restaram %d colunas de ano letivo em projection_academias (%v)", colunas, err)
	}
	// As views que dependem da tabela continuam de pé.
	var views int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM pg_views WHERE viewname IN ('v_notas_completas','v_faltas_completas','v_inscricoes_com_cursos')`).Scan(&views); err != nil || views != 3 {
		t.Fatalf("as views deveriam continuar existindo: %d (%v)", views, err)
	}
	// Idempotente: rodar de novo não falha nem duplica.
	if _, err := conn.Exec(string(bruto)); err != nil {
		t.Fatalf("a migration 154 deveria ser idempotente: %v", err)
	}
}

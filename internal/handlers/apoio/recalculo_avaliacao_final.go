package apoio

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
)

// Plano 2, Parte 2 — recálculo da avaliação final.
//
// Toda mudança de nota ou de falta (lançada, corrigida ou removida) marca o estudante numa fila
// durável (recalculo_avaliacao_final_pendente). Um worker espera as projeções de notas e faltas
// alcançarem o ledger e então refaz a avaliação final DESDE O PRIMEIRO CÁLCULO, para o escolar e o
// superior. Se o resultado muda, grava um evento AvaliacaoFinalRecalculada que troca a cadeia de
// avaliações (normal, exame de recurso...) e, se o aprovado/reprovado mudou, desfaz ou refaz a
// progressão do estudante. Só vale com o ano letivo da avaliação em andamento.

const ctxResultadoAnterior = "recalculo_resultado_anterior"

// resultadoAnteriorOverride devolve os resultados por matéria da avaliação "tipo" da cadeia NOVA
// (ainda não está na projeção) para a avaliação seguinte (exame de recurso) partir dela.
func resultadoAnteriorOverride(c *gin.Context, tipo string) ([]aggregates.ResultadoMateriaAvaliacaoFinal, bool) {
	v, ok := c.Get(ctxResultadoAnterior)
	if !ok {
		return nil, false
	}
	m, ok := v.(map[string][]aggregates.ResultadoMateriaAvaliacaoFinal)
	if !ok {
		return nil, false
	}
	r, ok := m[tipo]
	return r, ok
}

// EnfileirarRecalculoAvaliacaoFinal marca o estudante para recálculo, se ele já tem avaliação final
// no ano letivo atual da academia. Falha só por erro de banco (o chamador registra e segue: a nota
// ou a falta já foram gravadas).
func EnfileirarRecalculoAvaliacaoFinal(c *gin.Context, codigoEstudante, codigoAcademia, gatilho string, autor uuid.UUID, autorTipo string) error {
	client := GetDbClient(c)
	academia, err := GetAcademiaProjection(c).GetByCodigo(codigoAcademia)
	if err != nil || academia == nil || academia.AnoLetivo == nil || strings.TrimSpace(*academia.AnoLetivo) == "" {
		return nil
	}
	var existe bool
	if err := client.DB().QueryRow(`SELECT EXISTS (SELECT 1 FROM projection_avaliacao_final WHERE codigo_estudante=$1 AND codigo_academia=$2 AND ano_lectivo=$3)`,
		codigoEstudante, codigoAcademia, *academia.AnoLetivo).Scan(&existe); err != nil {
		return err
	}
	if !existe {
		// Sem avaliação final ainda: quem decide é o gatilho normal (nota-despertadora).
		return nil
	}
	var ref int64
	if err := client.DB().QueryRow(`SELECT COALESCE(MAX(id), 0) FROM spuri_ledger`).Scan(&ref); err != nil {
		return err
	}
	_, err = client.DB().Exec(`
		INSERT INTO recalculo_avaliacao_final_pendente (codigo_estudante, codigo_academia, ano_lectivo, gatilho, criado_por, criado_por_tipo, ledger_ref)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (codigo_estudante, codigo_academia, ano_lectivo) WHERE processado_em IS NULL
		DO UPDATE SET ledger_ref = GREATEST(recalculo_avaliacao_final_pendente.ledger_ref, EXCLUDED.ledger_ref),
		              gatilho = CASE WHEN position(EXCLUDED.gatilho IN recalculo_avaliacao_final_pendente.gatilho) > 0 THEN recalculo_avaliacao_final_pendente.gatilho
		                             ELSE recalculo_avaliacao_final_pendente.gatilho || ', ' || EXCLUDED.gatilho END,
		              criado_por = EXCLUDED.criado_por, criado_por_tipo = EXCLUDED.criado_por_tipo`,
		codigoEstudante, codigoAcademia, *academia.AnoLetivo, gatilho, autor, autorTipo, ref)
	return err
}

type avaliacaoDaCadeia struct {
	EventID             uuid.UUID
	Type                string
	TipoEnsino          string
	AnoAcademicoAtual   string
	ProximoAnoAcademico sql.NullString
	Aprovado            bool
	NotaFinal           float64
	AprovadoComPend     bool
	SemestreAtual       sql.NullInt64
	AnoSuperiorAntes    sql.NullString
	Resultados          []aggregates.ResultadoMateriaAvaliacaoFinal
	TurmasRemovidas     []string
}

func carregarCadeiaMaisRecente(c *gin.Context, codigoEstudante, codigoAcademia, anoLectivo string) ([]avaliacaoDaCadeia, error) {
	rows, err := GetDbClient(c).DB().Query(`
		SELECT event_id, type, tipo_ensino, ano_academico_atual, proximo_ano_academico, aprovado, COALESCE(nota_final,0)::float8,
		       aprovado_com_pendencia, semestre_atual, ano_superior_antes, resultados_materias, codigos_turmas_removidas, registered_at
		  FROM projection_avaliacao_final
		 WHERE codigo_estudante=$1 AND codigo_academia=$2 AND ano_lectivo=$3
		 ORDER BY registered_at ASC, id ASC`, codigoEstudante, codigoAcademia, anoLectivo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var todas []avaliacaoDaCadeia
	for rows.Next() {
		var a avaliacaoDaCadeia
		var resultados, turmas []byte
		var quando interface{}
		if err := rows.Scan(&a.EventID, &a.Type, &a.TipoEnsino, &a.AnoAcademicoAtual, &a.ProximoAnoAcademico, &a.Aprovado, &a.NotaFinal,
			&a.AprovadoComPend, &a.SemestreAtual, &a.AnoSuperiorAntes, &resultados, &turmas, &quando); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(resultados, &a.Resultados)
		_ = json.Unmarshal(turmas, &a.TurmasRemovidas)
		todas = append(todas, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(todas) == 0 {
		return nil, nil
	}
	// A cadeia que vale é a da última avaliação gravada (mesmo nível e mesmo ano letivo).
	ultima := todas[len(todas)-1]
	var cadeia []avaliacaoDaCadeia
	for _, a := range todas {
		if a.TipoEnsino == ultima.TipoEnsino && a.AnoAcademicoAtual == ultima.AnoAcademicoAtual {
			cadeia = append(cadeia, a)
		}
	}
	return cadeia, nil
}

func resultadosIguais(a, b []aggregates.ResultadoMateriaAvaliacaoFinal) bool {
	if len(a) != len(b) {
		return false
	}
	porID := map[uuid.UUID]aggregates.ResultadoMateriaAvaliacaoFinal{}
	for _, r := range a {
		porID[r.MateriaID] = r
	}
	for _, r := range b {
		o, ok := porID[r.MateriaID]
		if !ok || o.Aprovado != r.Aprovado || math.Abs(o.NotaFinal-r.NotaFinal) > 0.005 {
			return false
		}
	}
	return true
}

func cadeiasIguais(antes []avaliacaoDaCadeia, depois []aggregates.ParametrosAvaliacaoFinal) bool {
	if len(antes) != len(depois) {
		return false
	}
	for i := range antes {
		a, d := antes[i], depois[i]
		if a.Type != d.Type || a.Aprovado != d.Aprovado || a.AprovadoComPend != d.AprovadoComPendencia ||
			math.Abs(a.NotaFinal-d.NotaFinal) > 0.005 || !resultadosIguais(a.Resultados, d.ResultadosMaterias) {
			return false
		}
	}
	return true
}

func descreverCadeiaAnterior(antes []avaliacaoDaCadeia) string {
	partes := make([]string, 0, len(antes))
	for _, a := range antes {
		partes = append(partes, fmt.Sprintf("%s %s (%.2f)", a.Type, aprovadoTexto(a.Aprovado), a.NotaFinal))
	}
	return strings.Join(partes, " → ")
}

func descreverCadeiaNova(depois []aggregates.ParametrosAvaliacaoFinal) string {
	partes := make([]string, 0, len(depois))
	for _, d := range depois {
		partes = append(partes, fmt.Sprintf("%s %s (%.2f)", d.Type, aprovadoTexto(d.Aprovado), d.NotaFinal))
	}
	return strings.Join(partes, " → ")
}

func aprovadoTexto(aprovado bool) string {
	if aprovado {
		return "aprovado"
	}
	return "reprovado"
}

// notaDespertadoraExiste diz se há nota lançada da categoria que desperta a avaliação (por exemplo, a
// nota do exame de recurso) para alguma das matérias reprovadas na avaliação anterior.
func notaDespertadoraExiste(c *gin.Context, codigoEstudante, codigoAcademia, anoLectivo, categoria string, materias []uuid.UUID) (bool, error) {
	if strings.TrimSpace(categoria) == "" {
		return true, nil
	}
	ids := make([]string, 0, len(materias))
	for _, m := range materias {
		ids = append(ids, m.String())
	}
	var existe bool
	err := GetDbClient(c).DB().QueryRow(`SELECT EXISTS (SELECT 1 FROM projection_notas WHERE codigo_estudante=$1 AND codigo_academia=$2 AND ano_lectivo=$3 AND categoria=$4 AND materia_disciplinar_id = ANY($5))`,
		codigoEstudante, codigoAcademia, anoLectivo, categoria, pq.Array(ids)).Scan(&existe)
	return existe, err
}

// ResultadoRecalculo diz o que o recálculo fez.
type ResultadoRecalculo struct {
	Alterou bool
	Motivo  string
	// Ignorado explica por que nada foi feito (ano letivo encerrado, sem avaliação etc.).
	Ignorado string
}

// RecalcularAvaliacaoFinalDoEstudante refaz a avaliação final do estudante no ano letivo em andamento.
// Não tem efeito se a academia não tem ano letivo ativo, se o ano letivo da avaliação não é o atual
// ou se o estudante não tem avaliação final.
func RecalcularAvaliacaoFinalDoEstudante(c *gin.Context, codigoEstudante, codigoAcademia, gatilho string, autor uuid.UUID, autorTipo string) (*ResultadoRecalculo, error) {
	academia, err := GetAcademiaProjection(c).GetByCodigo(codigoAcademia)
	if err != nil || academia == nil {
		return nil, fmt.Errorf("academia %s não encontrada", codigoAcademia)
	}
	if academia.AnoLetivo == nil || strings.TrimSpace(*academia.AnoLetivo) == "" {
		return &ResultadoRecalculo{Ignorado: "a academia não tem ano letivo em andamento"}, nil
	}
	anoLectivo := *academia.AnoLetivo
	cadeia, err := carregarCadeiaMaisRecente(c, codigoEstudante, codigoAcademia, anoLectivo)
	if err != nil {
		return nil, err
	}
	if len(cadeia) == 0 {
		return &ResultadoRecalculo{Ignorado: "o estudante não tem avaliação final no ano letivo em andamento"}, nil
	}
	estudanteDTO, err := GetEstudanteProjection(c).GetByCodigo(codigoEstudante)
	if err != nil || estudanteDTO == nil {
		return nil, fmt.Errorf("estudante %s não encontrado", codigoEstudante)
	}
	primeira, ultima := cadeia[0], cadeia[len(cadeia)-1]
	tipoEnsino, nivel := primeira.TipoEnsino, primeira.AnoAcademicoAtual
	progrediu := ultima.Aprovado

	// O estudante como ele estava ANTES da cadeia (o nível avaliado).
	rebase := *estudanteDTO
	antes := aggregates.EstadoProgressaoAntes{AnoAcademico: nivel}
	switch tipoEnsino {
	case "fundamental":
		ano := nivel
		rebase.AnoEscolar, rebase.StatusEscolarFundamental = &ano, "em_andamento"
	case "medio":
		ano := nivel
		rebase.AnoEscolarMedio, rebase.StatusEscolarMedio = &ano, "em_andamento"
	case "superior":
		if primeira.SemestreAtual.Valid {
			s := int(primeira.SemestreAtual.Int64)
			rebase.SemestreAtual, antes.SemestreAtual = &s, &s
		}
		if primeira.AnoSuperiorAntes.Valid {
			a := primeira.AnoSuperiorAntes.String
			rebase.AnoSuperior, antes.AnoSuperior = &a, &a
		}
		rebase.StatusSuperior = "em_andamento"
	}

	// Turmas: se a progressão anterior foi aplicada, o estudante está nas turmas do ano seguinte e as
	// de origem são as que a última avaliação registrou como removidas.
	var turmasRestaurar, turmasDestino, turmasOrigem []string
	turmasAgora := BuscarTurmasDoEstudante(c, codigoEstudante, codigoAcademia)
	if tipoEnsino != "superior" && progrediu {
		turmasRestaurar = ultima.TurmasRemovidas
		origem := map[string]bool{}
		for _, t := range turmasRestaurar {
			origem[t] = true
		}
		for _, t := range turmasAgora {
			if !origem[t] {
				turmasDestino = append(turmasDestino, t)
			}
		}
		turmasOrigem = turmasRestaurar
	} else if tipoEnsino != "superior" {
		turmasOrigem = turmasAgora
	}

	regras, err := ListarRegrasAvaliacaoFinalAplicaveis(c, codigoAcademia, tipoEnsino, nivel, nil, cursoIDEstudantePorNivel(tipoEnsino, &rebase))
	if err != nil {
		return nil, err
	}
	// Refaz a cadeia como no primeiro cálculo: a raiz sempre; cada avaliação seguinte só se a anterior
	// reprovou, a regra aplica-se a essa reprovação e já existe a nota que a desperta.
	prev := map[string][]aggregates.ResultadoMateriaAvaliacaoFinal{}
	c.Set(ctxResultadoAnterior, prev)
	defer c.Set(ctxResultadoAnterior, nil)
	// A cadeia é a das REGRAS (raiz e, enquanto reprovar, a regra que se aplica à reprovação anterior),
	// e não a das avaliações que já existiam: o recálculo é refazer tudo, e um exame de recurso passa a
	// existir (ou deixa de existir) conforme o resultado novo e a nota que o desperta.
	var raiz *RegraAvaliacaoFinalDTO
	for i := range regras {
		if regras[i].AplicaSeReprovadoEmType == nil || strings.TrimSpace(*regras[i].AplicaSeReprovadoEmType) == "" {
			raiz = &regras[i]
			break
		}
	}
	if raiz == nil {
		return &ResultadoRecalculo{Ignorado: "não há regra raiz de avaliação final aplicável"}, nil
	}
	var novas []aggregates.ParametrosAvaliacaoFinal
	regra := *raiz
	for passo := 0; passo < len(regras)+1; passo++ {
		if passo > 0 {
			ant := novas[len(novas)-1]
			if ant.Aprovado {
				break
			}
			seguinte, achou := RegraAvaliacaoFinalDTO{}, false
			for _, r := range regras {
				if r.AplicaSeReprovadoEmType != nil && *r.AplicaSeReprovadoEmType == ant.Type {
					seguinte, achou = r, true
					break
				}
			}
			if !achou {
				break
			}
			regra = seguinte
			var reprovadas []uuid.UUID
			for _, r := range ant.ResultadosMaterias {
				if !r.Aprovado {
					reprovadas = append(reprovadas, r.MateriaID)
				}
			}
			despertadora := ""
			if regra.NotaDespertadora != nil {
				despertadora = strings.TrimSpace(*regra.NotaDespertadora)
			}
			tem, err := notaDespertadoraExiste(c, codigoEstudante, codigoAcademia, anoLectivo, despertadora, reprovadas)
			if err != nil {
				return nil, err
			}
			if !tem {
				break
			}
		}
		params, err := ConstruirAvaliacaoFinal(c, &rebase, codigoAcademia, anoLectivo, tipoEnsino, nivel, regra, nil, turmasOrigem)
		if err != nil {
			if passo == 0 {
				return nil, err
			}
			break // a avaliação seguinte deixa de se aplicar (ex.: nenhuma matéria reprovada com nota de recurso)
		}
		novas = append(novas, *params)
		prev[regra.Type] = params.ResultadosMaterias
	}
	if len(novas) == 0 {
		return &ResultadoRecalculo{Ignorado: "nenhuma avaliação aplicável no recálculo"}, nil
	}
	if cadeiasIguais(cadeia, novas) {
		return &ResultadoRecalculo{Ignorado: "o resultado não mudou"}, nil
	}

	motivo := fmt.Sprintf("Recálculo automático (%s): %s → %s", gatilho, descreverCadeiaAnterior(cadeia), descreverCadeiaNova(novas))
	anteriores := make([]aggregates.AvaliacaoFinalAnterior, 0, len(cadeia))
	for _, a := range cadeia {
		ant := aggregates.AvaliacaoFinalAnterior{ID: a.EventID, Type: a.Type, Aprovado: a.Aprovado, NotaFinal: a.NotaFinal}
		if a.ProximoAnoAcademico.Valid {
			s := a.ProximoAnoAcademico.String
			ant.ProximoAnoAcademico = &s
		}
		anteriores = append(anteriores, ant)
	}
	agg, err := GetRepository(c).Load(estudanteDTO.ID, "Estudante")
	if err != nil {
		return nil, err
	}
	estudante, ok := agg.(*aggregates.Estudante)
	if !ok {
		return nil, fmt.Errorf("tipo de aggregate inesperado")
	}
	if err := estudante.RecalcularAvaliacaoFinal(aggregates.RecalculoAvaliacaoFinal{
		CodigoAcademia: codigoAcademia, AnoLectivo: anoLectivo, TipoEnsino: tipoEnsino, AnoAcademicoAtual: nivel,
		Gatilho: gatilho, Motivo: motivo, RecalculadoPor: autor, ProgressaoAnteriorAplicada: progrediu, EstadoAntes: antes,
		Anteriores: anteriores, Novas: novas, TurmasRestaurar: turmasRestaurar, TurmasDestinoRemover: turmasDestino,
	}); err != nil {
		return nil, err
	}
	if err := GetRepository(c).SaveWithAudit(estudante, db.AuditContext{UserID: autor.String(), UserType: autorTipo, IP: "recalculo"}); err != nil {
		return nil, err
	}
	return &ResultadoRecalculo{Alterou: true, Motivo: motivo}, nil
}

// ProjecoesAlcancaramLedger diz se as projeções que o cálculo lê (notas e faltas) já processaram o
// ledger até a referência da fila.
func ProjecoesAlcancaramLedger(client *db.Client, ledgerRef int64) (bool, error) {
	var atrasadas int
	err := client.DB().QueryRow(`
		SELECT COUNT(*) FROM (VALUES ('notas'), ('faltas')) AS p(nome)
		 WHERE COALESCE((SELECT last_processed_event_id FROM projection_checkpoints WHERE projection_name = p.nome), 0) < $1`, ledgerRef).Scan(&atrasadas)
	if err != nil {
		return false, err
	}
	return atrasadas == 0, nil
}

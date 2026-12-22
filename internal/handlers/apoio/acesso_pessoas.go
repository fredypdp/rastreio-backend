package apoio

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ============================================================================
// Regra 21 — acesso da academia aos dados de uma pessoa, por período de vínculo
// (Plano de Atualizações 2, Parte 13)
// ============================================================================
//
// A academia só acessa os dados de uma pessoa (a) nos intervalos em que a
// pessoa esteve vinculada a ela e (b) nas informações registradas com o código
// dela. O estudante tem AcessoAcademiaAoEstudante (SEC-15). Aqui estão as outras
// três pessoas:
//
//   - encarregado: não tem vínculo próprio com a academia; o vínculo é derivado
//     do estudante. A academia tem acesso nos períodos em que um educando do
//     encarregado esteve vinculado a ELA ao mesmo tempo em que o encarregado era
//     o dele (interseção dos dois períodos);
//   - professor e secretário: uma só academia, com períodos em
//     vinculos_conta_academia (reativar abre outro).
//
// O secretário trabalha em nome da academia (a identidade da requisição já vem
// trocada), então tem exatamente o mesmo limite que ela. Os administradores da
// plataforma ficam fora desta regra por papel (as ações deles são auditadas).

// PeriodoAcesso é um intervalo de vínculo. Fim nulo = vigente.
type PeriodoAcesso struct {
	Inicio time.Time
	Fim    *time.Time
}

// consultaSQL é o que os helpers precisam do banco (conexão ou transação).
type consultaSQL interface {
	sqlx.QueryerContext
}

// interseccao devolve a interseção de dois períodos (ok=false se não se tocam).
func interseccao(a, b PeriodoAcesso) (PeriodoAcesso, bool) {
	inicio := a.Inicio
	if b.Inicio.After(inicio) {
		inicio = b.Inicio
	}
	var fim *time.Time
	switch {
	case a.Fim == nil:
		fim = b.Fim
	case b.Fim == nil:
		fim = a.Fim
	case a.Fim.Before(*b.Fim):
		fim = a.Fim
	default:
		fim = b.Fim
	}
	if fim != nil && fim.Before(inicio) {
		return PeriodoAcesso{}, false
	}
	return PeriodoAcesso{Inicio: inicio, Fim: fim}, true
}

// nivelDosPeriodos traduz os períodos no nível de acesso: algum vigente =
// atual; só encerrados = anterior; nenhum = sem acesso.
func nivelDosPeriodos(periodos []PeriodoAcesso) AcessoAcademia {
	if len(periodos) == 0 {
		return SemAcesso
	}
	for _, p := range periodos {
		if p.Fim == nil {
			return AcessoAtual
		}
	}
	return AcessoAnterior
}

// PeriodosDaAcademiaComEncarregado devolve os períodos em que a academia teve
// acesso ao encarregado: a interseção de cada vínculo encarregado↔educando com
// cada vínculo educando↔academia.
func PeriodosDaAcademiaComEncarregado(ctx context.Context, q consultaSQL, encarregadoID uuid.UUID, codigoAcademia string) ([]PeriodoAcesso, error) {
	linhas, err := q.QueryxContext(ctx, `
		SELECT ee.vinculado_em, ee.desvinculado_em, ev.vinculado_em, ev.desvinculado_em
		  FROM projection_encarregado_educandos ee
		  JOIN projection_estudante_vinculos ev
		    ON ev.estudante_id = ee.estudante_id AND ev.codigo_academia = $2
		 WHERE ee.encarregado_id = $1`, encarregadoID, codigoAcademia)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var saida []PeriodoAcesso
	for linhas.Next() {
		var eeIni, evIni time.Time
		var eeFim, evFim sql.NullTime
		if err := linhas.Scan(&eeIni, &eeFim, &evIni, &evFim); err != nil {
			return nil, err
		}
		a := PeriodoAcesso{Inicio: eeIni}
		if eeFim.Valid {
			t := eeFim.Time
			a.Fim = &t
		}
		b := PeriodoAcesso{Inicio: evIni}
		if evFim.Valid {
			t := evFim.Time
			b.Fim = &t
		}
		if p, ok := interseccao(a, b); ok {
			saida = append(saida, p)
		}
	}
	return saida, linhas.Err()
}

// AcessoDaAcademiaAoEncarregado diz o nível de acesso da academia ao
// encarregado (regra 21) e os períodos que o sustentam.
func AcessoDaAcademiaAoEncarregado(ctx context.Context, q consultaSQL, encarregadoID uuid.UUID, codigoAcademia string) (AcessoAcademia, []PeriodoAcesso, error) {
	periodos, err := PeriodosDaAcademiaComEncarregado(ctx, q, encarregadoID, codigoAcademia)
	if err != nil {
		return SemAcesso, nil, err
	}
	return nivelDosPeriodos(periodos), periodos, nil
}

// EducandosAtuaisDaAcademia conta os educandos do encarregado que, agora,
// estão vinculados à academia. É a única contagem que a academia pode ver: um
// educando de outra academia não é dela (regra 21).
func EducandosAtuaisDaAcademia(ctx context.Context, q consultaSQL, encarregadoID uuid.UUID, codigoAcademia string) (int, error) {
	var n int
	err := sqlx.GetContext(ctx, q, &n, `
		SELECT COUNT(*)
		  FROM projection_encarregado_educandos ee
		  JOIN projection_estudantes e ON e.id = ee.estudante_id
		 WHERE ee.encarregado_id = $1 AND ee.desvinculado_em IS NULL
		   AND e.codigo_academia = $2 AND e.status IN ('ativo', 'pendente_documentos')`, encarregadoID, codigoAcademia)
	return n, err
}

// PeriodosDaAcademiaComConta devolve os períodos em que o professor ou o
// secretário esteve vinculado à academia.
func PeriodosDaAcademiaComConta(ctx context.Context, q consultaSQL, contaID uuid.UUID, codigoAcademia string) ([]PeriodoAcesso, error) {
	linhas, err := q.QueryxContext(ctx, `
		SELECT vinculado_em, desvinculado_em
		  FROM vinculos_conta_academia
		 WHERE conta_id = $1 AND codigo_academia = $2
		 ORDER BY vinculado_em`, contaID, codigoAcademia)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var saida []PeriodoAcesso
	for linhas.Next() {
		var ini time.Time
		var fim sql.NullTime
		if err := linhas.Scan(&ini, &fim); err != nil {
			return nil, err
		}
		p := PeriodoAcesso{Inicio: ini}
		if fim.Valid {
			t := fim.Time
			p.Fim = &t
		}
		saida = append(saida, p)
	}
	return saida, linhas.Err()
}

// AcessoDaAcademiaAConta diz o nível de acesso da academia à conta de um
// professor ou secretário. Uma conta de outra academia é SemAcesso.
func AcessoDaAcademiaAConta(ctx context.Context, q consultaSQL, contaID uuid.UUID, codigoAcademia string) (AcessoAcademia, []PeriodoAcesso, error) {
	periodos, err := PeriodosDaAcademiaComConta(ctx, q, contaID, codigoAcademia)
	if err != nil {
		return SemAcesso, nil, err
	}
	return nivelDosPeriodos(periodos), periodos, nil
}

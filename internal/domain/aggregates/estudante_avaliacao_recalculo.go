package aggregates

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Plano 2, Parte 2 — recálculo da avaliação final.
//
// Quando uma nota ou uma falta muda (lançada, corrigida ou removida) com o ano
// letivo em andamento, a avaliação final do estudante é refeita desde o primeiro
// cálculo. O resultado é UM evento, AvaliacaoFinalRecalculada, que troca a cadeia
// de avaliações anterior (normal, exame de recurso...) pela cadeia nova e, se o
// resultado aprovado/reprovado mudou, desfaz ou refaz a progressão do estudante.
// Os eventos antigos ficam no ledger (histórico nunca é apagado).

// ParametrosAvaliacaoFinal reúne tudo o que RegistrarAvaliacaoFinal recebe.
type ParametrosAvaliacaoFinal struct {
	CodigoAcademia          string
	AnoLectivo              string
	TipoEnsino              string
	AnoAcademicoAtual       string
	ProximoAnoAcademico     *string
	CodigoTurma             *string
	CodigosTurmasRemovidas  []string
	Aprovado                bool
	Observacao              *string
	Type                    string
	NotaFinal               float64
	NotaMinimaAprovacao     float64
	RegraAvaliacaoFinalID   *uuid.UUID
	FormulaSnapshot         string
	AplicaSeReprovadoEmType *string
	CursoIDSnapshot         *uuid.UUID
	MotivoProgressao        *string
	ResultadosMaterias      []ResultadoMateriaAvaliacaoFinal
	AprovadoComPendencia    bool
	PendenciasGeradas       []MateriaPendenteGerada
	Progressao              AvaliacaoFinalSuperiorProgressao
}

// RegistrarAvaliacaoFinalParametros é RegistrarAvaliacaoFinal com os argumentos em struct.
func (e *Estudante) RegistrarAvaliacaoFinalParametros(p ParametrosAvaliacaoFinal) error {
	return e.RegistrarAvaliacaoFinal(
		p.CodigoAcademia, p.AnoLectivo, p.TipoEnsino, p.AnoAcademicoAtual, p.ProximoAnoAcademico,
		p.CodigoTurma, p.CodigosTurmasRemovidas, p.Aprovado, p.Observacao, p.Type, p.NotaFinal,
		p.NotaMinimaAprovacao, p.RegraAvaliacaoFinalID, p.FormulaSnapshot, p.AplicaSeReprovadoEmType,
		p.CursoIDSnapshot, p.MotivoProgressao, p.ResultadosMaterias, p.AprovadoComPendencia,
		p.PendenciasGeradas, p.Progressao,
	)
}

// AvaliacaoFinalAnterior resume uma avaliação que o recálculo substitui.
type AvaliacaoFinalAnterior struct {
	ID                  uuid.UUID `json:"id"`
	Type                string    `json:"type"`
	Aprovado            bool      `json:"aprovado"`
	NotaFinal           float64   `json:"nota_final"`
	ProximoAnoAcademico *string   `json:"proximo_ano_academico,omitempty"`
}

// EstadoProgressaoAntes é o nível do estudante ANTES da cadeia de avaliações (o nível avaliado).
type EstadoProgressaoAntes struct {
	AnoAcademico  string  `json:"ano_academico"`
	SemestreAtual *int    `json:"semestre_atual,omitempty"`
	AnoSuperior   *string `json:"ano_superior,omitempty"`
}

type AvaliacaoFinalRecalculadaEvent struct {
	BaseEvent
	ID                         uuid.UUID                   `json:"id"`
	CodigoEstudante            string                      `json:"codigo_estudante"`
	CodigoAcademia             string                      `json:"codigo_academia"`
	AnoLectivo                 string                      `json:"ano_lectivo"`
	TipoEnsino                 string                      `json:"nivel"`
	AnoAcademicoAtual          string                      `json:"nivel_ano_academico_atual"`
	Gatilho                    string                      `json:"gatilho"`
	Motivo                     string                      `json:"motivo"`
	RecalculadoPor             uuid.UUID                   `json:"recalculado_por"`
	RecalculadoEm              time.Time                   `json:"recalculado_em"`
	ProgressaoAnteriorAplicada bool                        `json:"progressao_anterior_aplicada"`
	EstadoAntes                EstadoProgressaoAntes       `json:"estado_antes"`
	Anteriores                 []AvaliacaoFinalAnterior    `json:"anteriores"`
	Novas                      []AvaliacaoFinalBasePayload `json:"novas"`
	// TurmasRestaurar: turmas de onde o estudante saiu quando a progressão anterior foi aplicada.
	TurmasRestaurar []string `json:"turmas_restaurar,omitempty"`
	// TurmasDestinoRemover: turmas do ano seguinte em que a progressão anterior o colocou.
	TurmasDestinoRemover []string `json:"turmas_destino_remover,omitempty"`
}

func (e *AvaliacaoFinalRecalculadaEvent) GetPayload() interface{} { return e }
func (e *AvaliacaoFinalRecalculadaEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

// RecalculoAvaliacaoFinal são os dados de um recálculo.
type RecalculoAvaliacaoFinal struct {
	CodigoAcademia             string
	AnoLectivo                 string
	TipoEnsino                 string
	AnoAcademicoAtual          string
	Gatilho                    string
	Motivo                     string
	RecalculadoPor             uuid.UUID
	ProgressaoAnteriorAplicada bool
	EstadoAntes                EstadoProgressaoAntes
	Anteriores                 []AvaliacaoFinalAnterior
	Novas                      []ParametrosAvaliacaoFinal
	TurmasRestaurar            []string
	TurmasDestinoRemover       []string
}

// RecalcularAvaliacaoFinal troca a cadeia de avaliações anterior pela nova num único evento.
func (e *Estudante) RecalcularAvaliacaoFinal(r RecalculoAvaliacaoFinal) error {
	if e.CodigoAcademia == nil || *e.CodigoAcademia != r.CodigoAcademia {
		return fmt.Errorf("estudante não pertence a esta instituição")
	}
	if strings.TrimSpace(r.Motivo) == "" {
		return fmt.Errorf("motivo do recálculo é obrigatório")
	}
	if len(r.Anteriores) == 0 || len(r.Novas) == 0 {
		return fmt.Errorf("recálculo exige avaliações anteriores e novas")
	}
	for _, a := range r.Anteriores {
		if e.AvaliacoesPorAno == nil || !e.AvaliacoesPorAno[chaveAvaliacaoNivel(r.TipoEnsino, r.AnoLectivo, r.AnoAcademicoAtual, a.Type)] {
			return fmt.Errorf("avaliação '%s' a recalcular não existe no estudante", a.Type)
		}
	}
	bases := make([]AvaliacaoFinalBasePayload, 0, len(r.Novas))
	for _, p := range r.Novas {
		if p.TipoEnsino != r.TipoEnsino || p.AnoLectivo != r.AnoLectivo || p.AnoAcademicoAtual != r.AnoAcademicoAtual {
			return fmt.Errorf("avaliação nova fora do escopo do recálculo")
		}
		tipo := p.Type
		if tipo == "" {
			tipo = "normal"
		}
		base := AvaliacaoFinalBasePayload{
			BaseEvent: BaseEvent{AggregateID: e.ID}, ID: uuid.New(), CodigoEstudante: e.CodigoEstudante,
			CodigoAcademia: p.CodigoAcademia, AnoLectivo: p.AnoLectivo, TipoEnsino: p.TipoEnsino, AnoAcademicoAtual: p.AnoAcademicoAtual,
			ProximoAnoAcademico: p.ProximoAnoAcademico, CodigoTurma: p.CodigoTurma, CodigosTurmasRemovidas: p.CodigosTurmasRemovidas,
			Aprovado: p.Aprovado, Observacao: p.Observacao, Type: tipo, NotaFinal: p.NotaFinal, NotaMinimaAprovacao: p.NotaMinimaAprovacao,
			RegraAvaliacaoFinalID: p.RegraAvaliacaoFinalID, FormulaSnapshot: p.FormulaSnapshot, AplicaSeReprovadoEmType: p.AplicaSeReprovadoEmType,
			CursoIDSnapshot: p.CursoIDSnapshot, SemestreAtualAvaliado: p.Progressao.SemestreAtualAvaliado, ProximoSemestreAtual: p.Progressao.ProximoSemestreAtual,
			AnoSuperiorAntes: p.Progressao.AnoSuperiorAntes, AnoSuperiorDepois: p.Progressao.AnoSuperiorDepois, MotivoProgressao: p.MotivoProgressao,
			ResultadosMaterias: p.ResultadosMaterias, AprovadoComPendencia: p.AprovadoComPendencia, PendenciasGeradas: p.PendenciasGeradas,
			RegisteredAt: time.Now(),
		}
		if p.TipoEnsino == "superior" {
			base.EventType = "AvaliacaoFinalSuperior"
		} else {
			base.EventType = "AvaliacaoFinalEscolar"
		}
		bases = append(bases, base)
	}
	ev := &AvaliacaoFinalRecalculadaEvent{
		BaseEvent: BaseEvent{EventType: "AvaliacaoFinalRecalculada", AggregateID: e.ID},
		ID:        uuid.New(), CodigoEstudante: e.CodigoEstudante, CodigoAcademia: r.CodigoAcademia, AnoLectivo: r.AnoLectivo,
		TipoEnsino: r.TipoEnsino, AnoAcademicoAtual: r.AnoAcademicoAtual, Gatilho: r.Gatilho, Motivo: strings.TrimSpace(r.Motivo),
		RecalculadoPor: r.RecalculadoPor, RecalculadoEm: time.Now(), ProgressaoAnteriorAplicada: r.ProgressaoAnteriorAplicada,
		EstadoAntes: r.EstadoAntes, Anteriores: r.Anteriores, Novas: bases,
		TurmasRestaurar: r.TurmasRestaurar, TurmasDestinoRemover: r.TurmasDestinoRemover,
	}
	e.RaiseEvent(ev)
	return e.Apply(ev)
}

func (e *Estudante) applyAvaliacaoFinalRecalculada(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyAvaliacaoFinalRecalculada: marshal error: %w", err)
	}
	var ev AvaliacaoFinalRecalculadaEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyAvaliacaoFinalRecalculada: unmarshal error: %w", err)
	}
	// 1) a cadeia anterior deixa de existir: libera as chaves de idempotência.
	if e.AvaliacoesPorAno != nil {
		for _, a := range ev.Anteriores {
			delete(e.AvaliacoesPorAno, chaveAvaliacaoNivel(ev.TipoEnsino, ev.AnoLectivo, ev.AnoAcademicoAtual, a.Type))
			if ev.TipoEnsino != "superior" {
				delete(e.AvaliacoesPorAno, chaveAvaliacaoAnoLetivo(ev.AnoLectivo, a.Type))
			}
		}
	}
	// 2) se a cadeia anterior terminou aprovada, o estudante tinha progredido: volta ao nível avaliado.
	if ev.ProgressaoAnteriorAplicada {
		antes := ev.EstadoAntes
		switch ev.TipoEnsino {
		case "fundamental":
			ano := antes.AnoAcademico
			e.AnoEscolar = &ano
			e.StatusEscolarFundamental = "em_andamento"
		case "medio":
			ano := antes.AnoAcademico
			e.AnoEscolarMedio = &ano
			e.StatusEscolarMedio = "em_andamento"
		case "superior":
			e.SemestreAtual = antes.SemestreAtual
			e.AnoSuperior = antes.AnoSuperior
			e.StatusSuperior = "em_andamento"
		}
	}
	// 3) a cadeia nova vale como se fosse o primeiro cálculo.
	for _, n := range ev.Novas {
		if err := e.applyAvaliacaoFinalPayload(n); err != nil {
			return err
		}
	}
	return nil
}

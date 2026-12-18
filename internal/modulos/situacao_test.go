package modulos

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// Situação do módulo (Parte 14 do Plano de Atualizações 2): ativo, consulta ou oculto.
func TestEstadoDeSituacao(t *testing.T) {
	agora := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	cancelado := agora.Add(-48 * time.Hour)
	periodo := func(modulo, origem string, inicio, fim time.Time, canceladoEm *time.Time) Periodo {
		return Periodo{ID: uuid.New(), CodigoAcademia: "ACAD-1", Modulo: modulo, Plano: PlanoMensal, Origem: origem, Inicio: inicio, Fim: fim, CanceladoEm: canceladoEm}
	}
	casos := []struct {
		nome     string
		periodos []Periodo
		ativo    bool
		situacao string
	}{
		{"nunca teve período: oculto", nil, false, SituacaoOculto},
		{"período vigente: ativo", []Periodo{periodo(GestaoAcademica, OrigemPlataforma, agora.Add(-24*time.Hour), agora.Add(24*time.Hour), nil)}, true, SituacaoAtivo},
		{"período vencido: consulta", []Periodo{periodo(GestaoAcademica, OrigemPlataforma, agora.Add(-72*time.Hour), agora.Add(-time.Hour), nil)}, false, SituacaoConsulta},
		{"demonstração vencida conta como já usado: consulta", []Periodo{periodo(GestaoAcademica, OrigemDemonstracao, agora.Add(-72*time.Hour), agora.Add(-time.Hour), nil)}, false, SituacaoConsulta},
		{"período cancelado também prova o uso: consulta", []Periodo{periodo(GestaoAcademica, OrigemPlataforma, agora.Add(-72*time.Hour), agora.Add(72*time.Hour), &cancelado)}, false, SituacaoConsulta},
		{"período de OUTRO módulo não conta: oculto", []Periodo{periodo(Financas, OrigemPlataforma, agora.Add(-24*time.Hour), agora.Add(24*time.Hour), nil)}, false, SituacaoOculto},
		{"período futuro (ainda não começou) sem uso anterior: consulta", []Periodo{periodo(GestaoAcademica, OrigemPlataforma, agora.Add(24*time.Hour), agora.Add(48*time.Hour), nil)}, false, SituacaoConsulta},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := estadoDe(GestaoAcademica, c.periodos, agora)
			if e.Ativo != c.ativo || e.Situacao != c.situacao {
				t.Fatalf("esperava ativo=%v situacao=%s, veio ativo=%v situacao=%s", c.ativo, c.situacao, e.Ativo, e.Situacao)
			}
		})
	}
}

func TestConsultaLivreComModuloOculto(t *testing.T) {
	if !ConsultaLivreComModuloOculto("GET", "/academia/configuracao-status") {
		t.Fatal("o guia de configuração inicial tem de continuar consultável")
	}
	if ConsultaLivreComModuloOculto("GET", "/academia/turmas") || ConsultaLivreComModuloOculto("POST", "/academia/configuracao-status") {
		t.Fatal("só a consulta do guia é livre")
	}
}

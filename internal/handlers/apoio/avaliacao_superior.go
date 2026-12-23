package apoio

import (
	"strings"

	"github.com/google/uuid"
	"spuri/internal/avaliacaosuperior"
)

// RegrasAvaliacaoFinalSuperiores devolve a cadeia do mecanismo da academia, fixa
// no código. Sem mecanismo não há regras e nada é calculado. categoria, quando
// informada, deixa só as regras que essa nota desperta (igual ao escolar).
func RegrasAvaliacaoFinalSuperiores(codigoAcademia, anoAcademico string, categoria *string) []RegraAvaliacaoFinalDTO {
	mecanismo, ok := avaliacaosuperior.Obter(codigoAcademia)
	if !ok {
		return nil
	}
	filtro := ""
	if categoria != nil {
		filtro = strings.TrimSpace(*categoria)
	}
	var raizes, seguintes []RegraAvaliacaoFinalDTO
	for _, r := range mecanismo.Regras {
		if filtro != "" && r.NotaDespertadora != filtro {
			continue
		}
		despertadora := r.NotaDespertadora
		limite := r.LimiteMateriasPendentes
		dto := RegraAvaliacaoFinalDTO{
			ID:                      uuid.NewSHA1(uuid.NameSpaceOID, []byte("spuri:regra-superior:"+codigoAcademia+":"+r.Type)),
			CodigoAcademia:          codigoAcademia,
			Type:                    r.Type,
			Nome:                    r.Nome,
			Nivel:                   "superior",
			AnosAcademicos:          []string{anoAcademico},
			NotaMinimaAprovacao:     r.NotaMinimaAprovacao,
			CategoriasEnvolvidas:    append([]string(nil), r.CategoriasEnvolvidas...),
			Formula:                 r.Formula,
			LimiteMateriasPendentes: &limite,
			NotaDespertadora:        &despertadora,
			Status:                  "ativo",
			Version:                 1,
			Source:                  "system",
			Fixed:                   true,
			Readonly:                true,
		}
		if r.AplicaSeReprovadoEmType == "" {
			raizes = append(raizes, dto)
			continue
		}
		depende := r.AplicaSeReprovadoEmType
		dto.AplicaSeReprovadoEmType = &depende
		seguintes = append(seguintes, dto)
	}
	return append(raizes, seguintes...)
}

// CategoriasSuperioresDaAcademia devolve as categorias fixas do superior (mais as
// adicionais do mecanismo) no mesmo formato de resposta das escolares. A lista de
// anos vai vazia: as categorias valem para todos os semestres.
func CategoriasSuperioresDaAcademia(codigoAcademia string) []interface{} {
	categorias := avaliacaosuperior.Categorias(codigoAcademia)
	out := make([]interface{}, 0, len(categorias))
	for _, c := range categorias {
		out = append(out, map[string]interface{}{
			"codigo_academia": codigoAcademia,
			"codigo":          c.Codigo,
			"nome":            c.Nome,
			"descricao":       c.Descricao,
			"anos_academicos": []string{},
			"source":          "system",
			"fixed":           true,
			"readonly":        true,
			"status":          "ativo",
		})
	}
	return out
}

// CodigosCategoriasSuperiores são os códigos aceites no lançamento de notas.
func CodigosCategoriasSuperiores(codigoAcademia string) []string {
	categorias := avaliacaosuperior.Categorias(codigoAcademia)
	codigos := make([]string, len(categorias))
	for i, c := range categorias {
		codigos[i] = c.Codigo
	}
	return codigos
}

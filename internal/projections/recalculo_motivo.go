package projections

import (
	"fmt"
	"strings"
)

// O motivo de um recálculo tem o formato
//
//	Recálculo automático (<gatilhos>): antes: <cadeia>; agora: <cadeia>
//
// em que cada cadeia são passos "<type> aprovado|reprovado (<nota>)" separados
// por " → ". O front-end lê o mesmo formato para o mostrar em texto corrido.

// MontarMotivoRecalculo escreve o motivo a partir das duas cadeias.
func MontarMotivoRecalculo(gatilho string, antes, agora []string) string {
	return fmt.Sprintf("Recálculo automático (%s): antes: %s; agora: %s",
		gatilho, strings.Join(antes, " → "), strings.Join(agora, " → "))
}

// AvaliacoesAnuladasNoMotivo devolve os types presentes antes e ausentes agora.
// Motivos no formato antigo (sem "antes:") não dão para separar e devolvem nil.
func AvaliacoesAnuladasNoMotivo(motivo string) []string {
	_, resto, ok := strings.Cut(motivo, "): antes: ")
	if !ok {
		return nil
	}
	antes, agora, ok := strings.Cut(resto, "; agora: ")
	if !ok {
		return nil
	}
	types := func(cadeia string) []string {
		var out []string
		for _, passo := range strings.Split(cadeia, " → ") {
			if campos := strings.Fields(passo); len(campos) > 0 {
				out = append(out, campos[0])
			}
		}
		return out
	}
	presentes := map[string]bool{}
	for _, t := range types(agora) {
		presentes[t] = true
	}
	var anuladas []string
	for _, t := range types(antes) {
		if !presentes[t] {
			anuladas = append(anuladas, t)
		}
	}
	return anuladas
}

// RecalculoPendente diz se há recálculo do estudante por processar. Com
// codigoAcademia vazio considera todas as academias (o próprio estudante).
func (p *AvaliacaoFinalProjection) RecalculoPendente(codigoEstudante, codigoAcademia string) (bool, error) {
	var existe bool
	err := p.client.DB().QueryRow(`
		SELECT EXISTS (SELECT 1 FROM recalculo_avaliacao_final_pendente
		                WHERE processado_em IS NULL AND codigo_estudante = $1
		                  AND ($2 = '' OR codigo_academia = $2))`,
		codigoEstudante, codigoAcademia).Scan(&existe)
	return existe, err
}

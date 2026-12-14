package apoio

import (
	"fmt"
	"strings"
	"time"
)

// Tarefa 149 — o encarregado é SEMPRE mais velho do que os seus educandos.
//
// A regra vale quando o vínculo nasce (cadastro do estudante, troca de encarregado) e quando
// a data de nascimento do estudante muda (aprovação da solicitação). "Mais velho" é estrito:
// nasceu antes. Datas iguais ou o encarregado mais novo são recusadas.

// ValidarEncarregadoMaisVelho devolve um erro de validação (400) quando o encarregado não
// nasceu antes do educando.
func ValidarEncarregadoMaisVelho(nascEncarregado, nascEducando time.Time) error {
	if nascEncarregado.IsZero() || nascEducando.IsZero() {
		return nil // sem as duas datas não há como comparar; o cadastro já exige ambas
	}
	if !dia(nascEncarregado).Before(dia(nascEducando)) {
		return fmt.Errorf("o encarregado deve ser mais velho do que o estudante: a data de nascimento do encarregado (%s) tem de ser anterior à do estudante (%s)",
			nascEncarregado.Format("2006-01-02"), nascEducando.Format("2006-01-02"))
	}
	return nil
}

func dia(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// DataNascimento é a data de nascimento do encarregado do plano: a da conta que já existe ou
// a da conta que vai ser criada.
func (p *PlanoEncarregado) DataNascimento() (time.Time, error) {
	if p.Existente != nil {
		valor := strings.TrimSpace(p.Existente.DataNascimento)
		if len(valor) > 10 {
			valor = valor[:10]
		}
		return ParseDataNascimento(valor)
	}
	return p.prep.Dados.DataNascimento, nil
}

// ValidarMaisVelhoQue confere o plano contra a data de nascimento do educando.
func (p *PlanoEncarregado) ValidarMaisVelhoQue(nascEducando time.Time) error {
	nasc, err := p.DataNascimento()
	if err != nil {
		return err
	}
	return ValidarEncarregadoMaisVelho(nasc, nascEducando)
}

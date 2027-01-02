package notificacoes

// Parte 27 — quando é a próxima ocorrência de uma regra, no fuso de Luanda.

import (
	"errors"
	"fmt"
	"time"
)

const (
	GatilhoDiaria      = "diaria"
	GatilhoSemanal     = "semanal"
	GatilhoMensal      = "mensal"
	GatilhoDataFixa    = "data_fixa"   // todos os anos, no dia e mês
	GatilhoAniversario = "aniversario" // corre todos os dias; o público é quem faz anos
	GatilhoUmaVez      = "uma_vez"     // só nas regras do Spuri
)

// Quando descreve a hora e, conforme o gatilho, o dia.
type Quando struct {
	Hora      string `json:"hora"`                 // HH:MM
	DiaSemana *int   `json:"dia_semana,omitempty"` // 0 = domingo
	DiaMes    int    `json:"dia_mes,omitempty"`
	Mes       int    `json:"mes,omitempty"`
	Data      string `json:"data,omitempty"` // AAAA-MM-DD (uma_vez)
}

// FusoLuanda é o fuso em que as datas e horas das mensagens são lidas.
func FusoLuanda() *time.Location { return fusoLuanda }

// Validar confere que o gatilho tem o que precisa e só o formato certo.
func (q Quando) Validar(gatilho string) error {
	if _, err := time.Parse("15:04", q.Hora); err != nil || len(q.Hora) != 5 {
		return errors.New("hora inválida: use HH:MM")
	}
	switch gatilho {
	case GatilhoDiaria, GatilhoAniversario:
	case GatilhoSemanal:
		if q.DiaSemana == nil || *q.DiaSemana < 0 || *q.DiaSemana > 6 {
			return errors.New("dia_semana deve estar entre 0 (domingo) e 6")
		}
	case GatilhoMensal:
		if q.DiaMes < 1 || q.DiaMes > 31 {
			return errors.New("dia_mes deve estar entre 1 e 31")
		}
	case GatilhoDataFixa:
		// 2000 é bissexto: aceita 29 de fevereiro.
		if q.Mes < 1 || q.Mes > 12 || q.DiaMes < 1 || time.Date(2000, time.Month(q.Mes), q.DiaMes, 0, 0, 0, 0, time.UTC).Day() != q.DiaMes {
			return errors.New("dia_mes e mes não formam uma data")
		}
	case GatilhoUmaVez:
		if _, err := time.Parse("2006-01-02", q.Data); err != nil {
			return errors.New("data inválida: use AAAA-MM-DD")
		}
	default:
		return fmt.Errorf("gatilho inválido: %q", gatilho)
	}
	return nil
}

// diaNoMes limita o dia ao último do mês (31 → 30; 29/2 → 28 fora de bissexto).
func diaNoMes(ano int, mes time.Month, dia int) int {
	return min(dia, time.Date(ano, mes+1, 0, 0, 0, 0, 0, time.UTC).Day())
}

// Proxima devolve a primeira ocorrência depois de "depois". Falso quando não há
// mais nenhuma. Pressupõe um Quando válido.
func (q Quando) Proxima(gatilho string, depois time.Time) (time.Time, bool) {
	h, err := time.Parse("15:04", q.Hora)
	if err != nil {
		return time.Time{}, false
	}
	d := depois.In(fusoLuanda)
	em := func(ano int, mes time.Month, dia int) time.Time {
		return time.Date(ano, mes, dia, h.Hour(), h.Minute(), 0, 0, fusoLuanda)
	}
	var t time.Time
	switch gatilho {
	case GatilhoDiaria, GatilhoAniversario, GatilhoSemanal:
		t = em(d.Year(), d.Month(), d.Day())
		for !t.After(depois) || (gatilho == GatilhoSemanal && q.DiaSemana != nil && int(t.Weekday()) != *q.DiaSemana) {
			t = t.AddDate(0, 0, 1)
		}
	case GatilhoMensal:
		for i := 0; ; i++ {
			mes := time.Date(d.Year(), d.Month()+time.Month(i), 1, 0, 0, 0, 0, fusoLuanda)
			if t = em(mes.Year(), mes.Month(), diaNoMes(mes.Year(), mes.Month(), q.DiaMes)); t.After(depois) {
				break
			}
		}
	case GatilhoDataFixa:
		for ano := d.Year(); ; ano++ {
			mes := time.Month(q.Mes)
			if t = em(ano, mes, diaNoMes(ano, mes, q.DiaMes)); t.After(depois) {
				break
			}
		}
	case GatilhoUmaVez:
		dia, err := time.Parse("2006-01-02", q.Data)
		if err != nil {
			return time.Time{}, false
		}
		t = em(dia.Year(), dia.Month(), dia.Day())
		return t, t.After(depois)
	default:
		return time.Time{}, false
	}
	return t, true
}

// FazAnos diz se quem nasceu em "nascimento" faz anos no dia "hoje". Quem nasceu
// a 29 de fevereiro faz anos a 28 nos anos não bissextos.
func FazAnos(nascimento, hoje time.Time) bool {
	h := hoje.In(fusoLuanda)
	return h.Month() == nascimento.Month() && h.Day() == diaNoMes(h.Year(), nascimento.Month(), nascimento.Day())
}

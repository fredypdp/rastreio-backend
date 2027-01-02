package notificacoes

import (
	"testing"
	"time"
)

func TestParte27ProximaOcorrenciaNoFusoDeLuanda(t *testing.T) {
	em := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, fusoLuanda)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	segunda := 1
	for _, c := range []struct {
		gatilho       string
		q             Quando
		depois, quero string
	}{
		{GatilhoDiaria, Quando{Hora: "09:00"}, "2027-01-01 08:59", "2027-01-01 09:00"},
		{GatilhoDiaria, Quando{Hora: "09:00"}, "2027-01-01 09:00", "2027-01-02 09:00"},
		{GatilhoSemanal, Quando{Hora: "09:00", DiaSemana: &segunda}, "2027-01-01 10:00", "2027-01-04 09:00"},
		{GatilhoMensal, Quando{Hora: "09:00", DiaMes: 31}, "2027-01-31 09:00", "2027-02-28 09:00"},
		{GatilhoMensal, Quando{Hora: "09:00", DiaMes: 31}, "2027-02-28 09:00", "2027-03-31 09:00"},
		{GatilhoDataFixa, Quando{Hora: "09:00", DiaMes: 29, Mes: 2}, "2027-01-01 00:00", "2027-02-28 09:00"},
		{GatilhoDataFixa, Quando{Hora: "09:00", DiaMes: 29, Mes: 2}, "2027-03-01 00:00", "2028-02-29 09:00"},
		{GatilhoUmaVez, Quando{Hora: "09:00", Data: "2027-05-10"}, "2027-01-01 00:00", "2027-05-10 09:00"},
	} {
		if err := c.q.Validar(c.gatilho); err != nil {
			t.Fatalf("%s: %v", c.gatilho, err)
		}
		got, ok := c.q.Proxima(c.gatilho, em(c.depois))
		if !ok || !got.Equal(em(c.quero)) {
			t.Errorf("%s depois de %s: %v %v, quero %s", c.gatilho, c.depois, got, ok, c.quero)
		}
	}
	if _, ok := (Quando{Hora: "09:00", Data: "2026-01-01"}).Proxima(GatilhoUmaVez, em("2027-01-01 00:00")); ok {
		t.Error("uma_vez no passado não tem próxima")
	}
	for _, q := range []Quando{{Hora: "9:00"}, {Hora: "25:00"}} {
		if q.Validar(GatilhoDiaria) == nil {
			t.Errorf("hora %q devia ser recusada", q.Hora)
		}
	}
	if (Quando{Hora: "09:00", DiaMes: 31, Mes: 4}).Validar(GatilhoDataFixa) == nil {
		t.Error("31 de abril devia ser recusado")
	}
	nasceu := time.Date(2016, 2, 29, 0, 0, 0, 0, time.UTC)
	if !FazAnos(nasceu, em("2027-02-28 09:00")) || FazAnos(nasceu, em("2028-02-28 09:00")) || !FazAnos(nasceu, em("2028-02-29 09:00")) {
		t.Error("29 de fevereiro mal tratado")
	}
}

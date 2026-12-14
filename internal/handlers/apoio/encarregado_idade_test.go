package apoio

import (
	"testing"
	"time"
)

func TestValidarEncarregadoMaisVelho(t *testing.T) {
	d := func(s string) time.Time { v, _ := time.Parse("2006-01-02", s); return v }
	casos := []struct {
		nome    string
		enc     time.Time
		edu     time.Time
		recusar bool
	}{
		{"encarregado bem mais velho", d("1980-04-05"), d("2014-01-01"), false},
		{"nasceu um dia antes", d("2013-12-31"), d("2014-01-01"), false},
		{"mesma data", d("2014-01-01"), d("2014-01-01"), true},
		{"encarregado mais novo", d("2015-01-01"), d("2014-01-01"), true},
		{"hora diferente no mesmo dia conta como mesma data", d("2014-01-01").Add(5 * time.Hour), d("2014-01-01"), true},
		{"sem data do encarregado não compara", time.Time{}, d("2014-01-01"), false},
	}
	for _, c := range casos {
		err := ValidarEncarregadoMaisVelho(c.enc, c.edu)
		if (err != nil) != c.recusar {
			t.Errorf("%s: recusar=%v, erro=%v", c.nome, c.recusar, err)
		}
	}
}

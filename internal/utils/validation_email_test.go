package utils

import "testing"

// O hífen é válido em e-mail; antes a lista de caracteres o recusava.
func TestValidateEmailAceitaHifen(t *testing.T) {
	for _, ok := range []string{"maria-joao@escola.co.ao", "secretaria@colegio-luz.ao"} {
		if err := ValidateEmail(ok); err != nil {
			t.Errorf("%q deveria ser aceito: %v", ok, err)
		}
	}
	for _, ruim := range []string{"", "sem-arroba", "a--b@x.ao", "o'hara@x.ao", "a;b@x.ao"} {
		if err := ValidateEmail(ruim); err == nil {
			t.Errorf("%q deveria ser recusado", ruim)
		}
	}
}

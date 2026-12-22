package finance

import (
	"strings"
	"testing"
)

// O prefixo que o catálogo anuncia ao frontend TEM de coincidir com o que a validação do provedor
// exige: se um mudar sem o outro, o ecrã avisaria uma coisa e o servidor recusaria outra.
func TestPrefixoDoCatalogoCoincideComAValidacaoDoProvedor(t *testing.T) {
	p := &appyPayProvider{}
	valores := map[string]string{"client_id": "c", "client_secret": "s", "gpo_method": "GPO_1", "ref_method": "REF_1"}
	if _, err := p.ValidarCredenciais(valores); err != nil {
		t.Fatalf("valores válidos recusados: %v", err)
	}
	com := 0
	for _, c := range p.Campos() {
		if c.Prefixo == "" {
			continue
		}
		com++
		errado := map[string]string{}
		for k, v := range valores {
			errado[k] = v
		}
		errado[c.Chave] = strings.TrimPrefix(valores[c.Chave], c.Prefixo)
		if !strings.HasPrefix(valores[c.Chave], c.Prefixo) {
			t.Fatalf("o valor de exemplo de %s não começa pelo prefixo anunciado %q", c.Chave, c.Prefixo)
		}
		if _, err := p.ValidarCredenciais(errado); err == nil {
			t.Fatalf("o catálogo anuncia o prefixo %q para %s, mas a validação aceita sem ele", c.Prefixo, c.Chave)
		}
	}
	if com != 2 {
		t.Fatalf("esperava 2 campos com prefixo (GPO_ e REF_), vieram %d", com)
	}
}

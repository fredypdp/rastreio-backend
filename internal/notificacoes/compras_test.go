package notificacoes

import (
	"strings"
	"testing"
	"time"

	"spuri/internal/modulos"
)

// Parte 25 com a Parte 41: o e-mail de compra diz o intervalo de cada acréscimo
// e que o excedente vale nas renovações já pagas.
func TestParte25DescricaoDaCompraComIntervalos(t *testing.T) {
	desde := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	simples := modulos.LinhaExcedente{Modulo: modulos.Financas, Quantidade: 500}
	if got := descreverDiferenca(simples); !strings.HasPrefix(got, "+500 estudante(s) em ") || strings.Contains(got, "partir") {
		t.Fatalf("linha do período inteiro: %q", got)
	}
	comDatas := simples
	comDatas.ValeDesde = &desde
	if got := descreverDiferenca(comDatas); !strings.HasSuffix(got, " a partir de 01/03/2027") {
		t.Fatalf("com início: %q", got)
	}
	comDatas.ValeDesde, comDatas.ValeAte = nil, &desde
	if got := descreverDiferenca(comDatas); !strings.HasSuffix(got, " até 01/03/2027") {
		t.Fatalf("com fim: %q", got)
	}
	g := modulos.LinhaExcedente{Modulo: modulos.GestaoAcademica}
	c := modulos.CotacaoExcedente{Quantidade: 200, LimiteAtual: 1500, LimiteNovo: 1700, Linhas: []modulos.LinhaExcedente{g}}
	if got := descreverExcedente(c); got != "Excedente de 200 estudante(s): o limite passa de 1500 para 1700" {
		t.Fatalf("excedente: %q", got)
	}
	c.Linhas = append(c.Linhas, g)
	if got := descreverExcedente(c); !strings.HasSuffix(got, ", também nas renovações já pagas") {
		t.Fatalf("com renovação: %q", got)
	}
}

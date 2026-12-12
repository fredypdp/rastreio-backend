package facturacao

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// Montagem dos pedidos ao Ulemo (contrato da secção 7 da documentação). São
// funções puras: o pedido é montado uma vez, congelado no registro do
// documento e reenviado idêntico em qualquer nova tentativa.

// motivosIsencao são os códigos de motivo de isenção aceites (secção 3.5 da
// documentação do Ulemo).
var motivosIsencao = map[string]struct{}{
	"M00": {}, "M02": {}, "M04": {}, "M11": {}, "M12": {}, "M13": {}, "M14": {}, "M15": {}, "M17": {}, "M18": {}, "M19": {}, "M20": {},
	"M30": {}, "M31": {}, "M32": {}, "M33": {}, "M34": {}, "M35": {}, "M36": {}, "M37": {}, "M38": {},
}

// gruposArtigo são as siglas de incidência aceites para serviços (secção 3.6).
var gruposArtigo = map[string]struct{}{
	"SE": {}, "SS": {}, "STP": {}, "SR": {}, "SIF": {}, "SHS": {}, "ST": {}, "SG": {}, "AS": {}, "QT": {}, "RD": {},
}

// TaxaDoImposto devolve a taxa (%) do código de imposto (secção 3.4).
func TaxaDoImposto(codigo string) (float64, bool) {
	switch codigo {
	case "ISE":
		return 0, true
	case "NOR":
		return 14, true
	case "INT":
		return 7, true
	case "RED":
		return 5, true
	}
	return 0, false
}

// Fiscal reúne as regras fiscais do emissor aplicadas aos artigos.
type Fiscal struct {
	Imposto       string // ISE | NOR | INT | RED
	MotivoIsencao string // obrigatório com ISE
	Grupo         string // SE, SG, ...
}

// Validar confere a coerência das regras fiscais.
func (f Fiscal) Validar() error {
	if _, ok := TaxaDoImposto(f.Imposto); !ok {
		return fmt.Errorf("%w: imposto_codigo deve ser ISE, NOR, INT ou RED", ErrConfiguracaoInvalida)
	}
	if f.Imposto == "ISE" {
		if _, ok := motivosIsencao[f.MotivoIsencao]; !ok {
			return fmt.Errorf("%w: com imposto isento, motivo_isencao deve ser um código da lista do Ulemo (ex.: M11)", ErrConfiguracaoInvalida)
		}
	} else if f.MotivoIsencao != "" {
		return fmt.Errorf("%w: motivo_isencao só vale com imposto isento", ErrConfiguracaoInvalida)
	}
	if _, ok := gruposArtigo[f.Grupo]; !ok {
		return fmt.Errorf("%w: grupo_artigo inválido", ErrConfiguracaoInvalida)
	}
	return nil
}

// FiscalPadrao é a regra inicial de cada emissor. ATENÇÃO: os códigos de isenção
// e de grupo são pontos a confirmar com o contabilista e o suporte do Ulemo (ver
// o plano, Parte 12); o emissor pode alterá-los na configuração.
func FiscalPadrao(emissor string) Fiscal {
	if emissor == EmissorSpuri {
		return Fiscal{Imposto: "NOR", Grupo: "SG"}
	}
	return Fiscal{Imposto: "ISE", MotivoIsencao: "M11", Grupo: "SE"}
}

// Cliente do documento.
type ClientePedido struct {
	Nome     string
	NIF      string
	Tipo     string // Empresa | Particular
	Email    string
	Endereco string
}

// Artigo é uma linha do documento; Valor é o total pago por ela (com imposto).
type Artigo struct {
	Nome      string
	Codigo    string
	Categoria string
	Valor     float64
	Qtd       float64
}

// ParamsPedido reúne tudo o que o pedido precisa.
type ParamsPedido struct {
	Tipo            string
	Estabelecimento string
	IDUtilizador    int64
	Referencia      string
	Obs             string
	Total           float64
	Cliente         ClientePedido
	Artigos         []Artigo
	Fiscal          Fiscal
	DataVencimento  string // FT (yyyy-MM-dd)
	ValorDinheiro   float64
	ValorBanco      float64
	NumeroOrigem    string // RC e NC
	Motivo          string // NC
	Causa           string // NC
}

func arred(v float64) float64 { return math.Round(v*100) / 100 }

// TruncarTexto corta no limite de caracteres (não de bytes).
func TruncarTexto(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:max]))
}

func artigoJSON(a Artigo, f Fiscal) map[string]any {
	taxa, _ := TaxaDoImposto(f.Imposto)
	qtd := a.Qtd
	if qtd <= 0 {
		qtd = 1
	}
	// O Ulemo soma o imposto ao preço unitário: o unitário é o valor pago sem imposto.
	unit := arred(a.Valor / qtd / (1 + taxa/100))
	art := map[string]any{
		"nome":                TruncarTexto(a.Nome, maxNomeArtigo),
		"codigoArtigo":        a.Codigo,
		"codigoImposto":       f.Imposto,
		"taxaImposto":         taxa,
		"tipo":                "S",
		"grupoArtigo":         f.Grupo,
		"precoVendaUnitario":  unit,
		"precoCompraUnitario": 0,
		"qtd":                 qtd,
		"descontoArtigo":      0,
		"tipoDescontoArtigo":  "Akz",
		"nomeCategoria":       a.Categoria,
		"retencaoFonte":       "NA",
	}
	if f.Imposto == "ISE" {
		art["codigoMotivoIsencao"] = f.MotivoIsencao
	}
	return art
}

func clienteJSON(c ClientePedido) map[string]any {
	tipo := c.Tipo
	if tipo == "" {
		tipo = "Particular"
	}
	m := map[string]any{"nome": TruncarTexto(c.Nome, 120), "nif": c.NIF, "pais": "Angola", "tipo": tipo}
	if c.Email != "" {
		m["email"] = c.Email
	}
	if c.Endereco != "" {
		m["endereco"] = c.Endereco
	}
	return m
}

// MontarPedido monta o corpo JSON de FT, FR, RC e NC.
func MontarPedido(p ParamsPedido) (map[string]any, error) {
	if p.Total <= 0 || p.Total != arred(p.Total) {
		return nil, fmt.Errorf("valor do documento inválido")
	}
	if strings.TrimSpace(p.Estabelecimento) == "" || strings.TrimSpace(p.Referencia) == "" {
		return nil, fmt.Errorf("estabelecimento e referência interna são obrigatórios")
	}
	if err := p.Fiscal.Validar(); err != nil {
		return nil, err
	}
	info := map[string]any{
		"tipoDoc":               p.Tipo,
		"idUtilizador":          p.IDUtilizador,
		"numeroEstabelecimento": p.Estabelecimento,
		"referenciaInterna":     p.Referencia,
		"obs":                   TruncarTexto(p.Obs, maxObsDocumento),
		"totalFinal":            arred(p.Total),
	}
	out := map[string]any{"infoDocument": info}
	switch p.Tipo {
	case TipoFactura, TipoFacturaRecibo:
		info["descontoGlobal"] = 0
		info["tipoDescontoGlobal"] = "Akz"
		info["retencaoFonte"] = 0
		if p.Tipo == TipoFactura {
			if p.DataVencimento == "" {
				return nil, fmt.Errorf("data de vencimento obrigatória na factura")
			}
			info["dataVencimento"] = p.DataVencimento
		} else {
			// Os valores entregues são documentados no recibo; a documentação
			// do Ulemo não detalha a FR (ponto a confirmar com o suporte).
			info["valorEntregueDinheiro"] = arred(p.ValorDinheiro)
			info["valorEntregueBanco"] = arred(p.ValorBanco)
		}
		out["infoCliente"] = clienteJSON(p.Cliente)
		out["artigosDoc"] = artigosJSON(p.Artigos, p.Fiscal)
	case TipoRecibo:
		if p.NumeroOrigem == "" {
			return nil, fmt.Errorf("o recibo exige o número da factura de origem")
		}
		info["numeroDocOrigem"] = p.NumeroOrigem
		info["valorEntregueDinheiro"] = arred(p.ValorDinheiro)
		info["valorEntregueBanco"] = arred(p.ValorBanco)
		out["infoCliente"] = map[string]any{"nif": p.Cliente.NIF}
		out["artigosDoc"] = nil
	case TipoNotaCredito:
		if p.NumeroOrigem == "" || (p.Motivo != MotivoAnulacao && p.Motivo != MotivoRectificacao) {
			return nil, fmt.Errorf("a nota de crédito exige o documento de origem e o motivo (ANL ou RTF)")
		}
		causa := TruncarTexto(p.Causa, maxCausaNotaCredito)
		if causa == "" {
			return nil, fmt.Errorf("a nota de crédito exige a causa")
		}
		info["numeroDocOrigem"] = p.NumeroOrigem
		info["motivo"] = p.Motivo
		info["causa"] = causa
		out["infoCliente"] = map[string]any{"nif": p.Cliente.NIF}
		out["artigosDoc"] = artigosJSON(p.Artigos, p.Fiscal)
	default:
		return nil, fmt.Errorf("tipo de documento %q não suportado", p.Tipo)
	}
	if len(p.Artigos) == 0 && p.Tipo != TipoRecibo {
		return nil, fmt.Errorf("o documento precisa de pelo menos um artigo")
	}
	return out, nil
}

func artigosJSON(as []Artigo, f Fiscal) []map[string]any {
	out := make([]map[string]any, 0, len(as))
	for _, a := range as {
		out = append(out, artigoJSON(a, f))
	}
	return out
}

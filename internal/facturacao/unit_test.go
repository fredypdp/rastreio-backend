package facturacao

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func fiscalIsento() Fiscal { return Fiscal{Imposto: "ISE", MotivoIsencao: "M11", Grupo: "SE"} }

func paramsBase(tipo string) ParamsPedido {
	return ParamsPedido{
		Tipo: tipo, Estabelecimento: "SEDE", Referencia: "SP-" + tipo + "-X", Obs: "obs", Total: 15000,
		Cliente: ClientePedido{Nome: "Maria", NIF: NIFConsumidorFinal, Tipo: "Particular"},
		Artigos: []Artigo{{Nome: "Propina", Codigo: "PROPINA", Categoria: "Propinas", Valor: 15000, Qtd: 1}},
		Fiscal:  fiscalIsento(), DataVencimento: "2026-12-31", ValorBanco: 15000,
	}
}

func TestPedidoFacturaReciboTemOsCamposDoContrato(t *testing.T) {
	p, err := MontarPedido(paramsBase(TipoFacturaRecibo))
	if err != nil {
		t.Fatal(err)
	}
	info := p["infoDocument"].(map[string]any)
	if info["tipoDoc"] != "FR" || info["totalFinal"] != 15000.0 || info["valorEntregueBanco"] != 15000.0 || info["referenciaInterna"] != "SP-FR-X" {
		t.Fatalf("infoDocument inesperado: %v", info)
	}
	if _, ok := info["dataVencimento"]; ok {
		t.Fatal("a FR não leva data de vencimento")
	}
	art := p["artigosDoc"].([]map[string]any)[0]
	if art["codigoImposto"] != "ISE" || art["codigoMotivoIsencao"] != "M11" || art["precoVendaUnitario"] != 15000.0 || art["tipo"] != "S" || art["grupoArtigo"] != "SE" {
		t.Fatalf("artigo inesperado: %v", art)
	}
	if p["infoCliente"].(map[string]any)["nif"] != "999999999" {
		t.Fatal("sem NIF o cliente é consumidor final")
	}
}

func TestPedidoComImpostoNormalDescontaOImpostoDoUnitario(t *testing.T) {
	p := paramsBase(TipoFacturaRecibo)
	p.Fiscal = Fiscal{Imposto: "NOR", Grupo: "SG"}
	p.Total = 11400
	p.Artigos = []Artigo{{Nome: "Módulo", Codigo: "MODULO-SPURI", Categoria: "Software", Valor: 11400, Qtd: 1}}
	out, err := MontarPedido(p)
	if err != nil {
		t.Fatal(err)
	}
	art := out["artigosDoc"].([]map[string]any)[0]
	// 11400 pagos com IVA de 14% = 10000 + 1400 de imposto.
	if art["precoVendaUnitario"] != 10000.0 || art["taxaImposto"] != 14.0 {
		t.Fatalf("unitário sem imposto errado: %v", art)
	}
	if _, ok := art["codigoMotivoIsencao"]; ok {
		t.Fatal("imposto normal não leva motivo de isenção")
	}
}

func TestPedidoRejeitaRegrasFiscaisIncoerentes(t *testing.T) {
	casos := map[string]Fiscal{
		"isento sem motivo":    {Imposto: "ISE", Grupo: "SE"},
		"motivo inventado":     {Imposto: "ISE", MotivoIsencao: "XX", Grupo: "SE"},
		"normal com motivo":    {Imposto: "NOR", MotivoIsencao: "M11", Grupo: "SG"},
		"imposto desconhecido": {Imposto: "ZZZ", Grupo: "SE"},
		"grupo desconhecido":   {Imposto: "ISE", MotivoIsencao: "M11", Grupo: "??"},
	}
	for nome, f := range casos {
		p := paramsBase(TipoFacturaRecibo)
		p.Fiscal = f
		if _, err := MontarPedido(p); !errors.Is(err, ErrConfiguracaoInvalida) {
			t.Errorf("%s: esperava ErrConfiguracaoInvalida, recebi %v", nome, err)
		}
	}
}

func TestPedidoFacturaExigeVencimentoReciboExigeOrigemNotaCreditoExigeMotivoECausa(t *testing.T) {
	p := paramsBase(TipoFactura)
	p.DataVencimento = ""
	if _, err := MontarPedido(p); err == nil {
		t.Fatal("factura sem vencimento deve falhar")
	}
	p = paramsBase(TipoRecibo)
	if _, err := MontarPedido(p); err == nil {
		t.Fatal("recibo sem factura de origem deve falhar")
	}
	p.NumeroOrigem = "FT/00001"
	out, err := MontarPedido(p)
	if err != nil {
		t.Fatal(err)
	}
	if out["infoDocument"].(map[string]any)["numeroDocOrigem"] != "FT/00001" || out["artigosDoc"] != nil {
		t.Fatalf("recibo inesperado: %v", out)
	}
	p = paramsBase(TipoNotaCredito)
	p.NumeroOrigem = "FR/00002"
	for _, motivo := range []string{"", "XYZ"} {
		p.Motivo, p.Causa = motivo, "devolução"
		if _, err := MontarPedido(p); err == nil {
			t.Fatalf("motivo %q deve falhar", motivo)
		}
	}
	p.Motivo, p.Causa = "ANL", ""
	if _, err := MontarPedido(p); err == nil {
		t.Fatal("sem causa deve falhar")
	}
	p.Causa = strings.Repeat("x", 90)
	out, err = MontarPedido(p)
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(out["infoDocument"].(map[string]any)["causa"].(string))); n != 60 {
		t.Fatalf("a causa deve ser cortada em 60, ficou %d", n)
	}
}

func TestPedidoObsEArtigoRespeitamOsLimites(t *testing.T) {
	p := paramsBase(TipoFacturaRecibo)
	p.Obs = strings.Repeat("ã", 200)
	p.Artigos[0].Nome = strings.Repeat("n", 400)
	out, err := MontarPedido(p)
	if err != nil {
		t.Fatal(err)
	}
	if len([]rune(out["infoDocument"].(map[string]any)["obs"].(string))) != maxObsDocumento {
		t.Fatal("obs deve ter no máximo 60 caracteres")
	}
	if len([]rune(out["artigosDoc"].([]map[string]any)[0]["nome"].(string))) != maxNomeArtigo {
		t.Fatal("o nome do artigo deve ser cortado")
	}
	if _, err := MontarPedido(ParamsPedido{Tipo: "XX", Estabelecimento: "S", Referencia: "r", Total: 1, Fiscal: fiscalIsento(), Artigos: []Artigo{{Nome: "a", Valor: 1}}}); err == nil {
		t.Fatal("tipo desconhecido deve falhar")
	}
	p.Total = 0
	if _, err := MontarPedido(p); err == nil {
		t.Fatal("valor zero deve falhar")
	}
}

func TestRecuoCresceELimitaEConfiguracaoEsperaUmaHora(t *testing.T) {
	esperado := []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, 3 * time.Hour, 6 * time.Hour, 6 * time.Hour}
	for i, e := range esperado {
		if got := recuo(i+1, false); got != e {
			t.Errorf("tentativa %d: %v, esperava %v", i+1, got, e)
		}
	}
	if recuo(1, true) != time.Hour || recuo(9, true) != 6*time.Hour {
		t.Fatal("erro de configuração espera pelo menos 1 hora")
	}
}

func TestEscopoValido(t *testing.T) {
	ok := []Escopo{{Tipo: EmissorSpuri}, {Tipo: EmissorAcademia, Codigo: "A1"}}
	mau := []Escopo{{}, {Tipo: EmissorSpuri, Codigo: "A1"}, {Tipo: EmissorAcademia}, {Tipo: "x", Codigo: "A"}}
	for _, e := range ok {
		if !e.Valido() {
			t.Errorf("%v deveria ser válido", e)
		}
	}
	for _, e := range mau {
		if e.Valido() {
			t.Errorf("%v deveria ser inválido", e)
		}
	}
}

func TestMascaras(t *testing.T) {
	if mascararEmail("joao@escola.ao") != "j***@escola.ao" || mascararEmail("a@x.ao") != "a@x.ao" {
		t.Fatal("máscara de e-mail inesperada")
	}
	if mascara("abcd") != "****abcd" || mascara("") != "" || fimDe("abcdefgh") != "efgh" {
		t.Fatal("máscara de chave inesperada")
	}
}

func TestCaminhoDoBackupSoTemIdentificadoresInternos(t *testing.T) {
	id := uuid.New()
	r := docRow{ID: id, EmissorTipo: EmissorAcademia, CodigoAcademia: "../Esc Ola/1", Tipo: "FR"}
	c := caminhoBackup(r, time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC)) // 00:30 de 2027 em Luanda
	if c != "/Facturacao/___Esc_Ola_1/2027/FR/"+id.String()+".pdf" {
		t.Fatalf("caminho inesperado: %s", c)
	}
	r.EmissorTipo = EmissorSpuri
	if !strings.HasPrefix(caminhoBackup(r, time.Now()), "/Facturacao/spuri/") {
		t.Fatal("o Spuri tem pasta própria")
	}
}

func TestFilaGuardaADataMaisCedoEOrdenaSemTimerFixo(t *testing.T) {
	f := novaFila()
	a, b := Tarefa{TarefaEmitir, uuid.New()}, Tarefa{TarefaBackup, uuid.New()}
	t0 := time.Now()
	f.agendar(a, t0.Add(time.Hour))
	f.agendar(b, t0.Add(time.Minute))
	f.agendar(a, t0.Add(2*time.Hour)) // mais tarde: ignorado
	if f.Pendentes() != 2 {
		t.Fatal("a mesma tarefa não pode duplicar")
	}
	p, ok := f.proxima()
	if !ok || p.tarefa != b {
		t.Fatal("a próxima é a mais cedo")
	}
	f.agendar(a, t0) // mais cedo: substitui
	if p, _ := f.proxima(); p.tarefa != a {
		t.Fatal("reagendar mais cedo deve vencer")
	}
	f.retirar(a)
	f.retirar(b)
	if _, ok := f.proxima(); ok || f.Pendentes() != 0 {
		t.Fatal("fila deveria estar vazia")
	}
}

func TestTruncarTexto(t *testing.T) {
	if TruncarTexto("  olá  ", 10) != "olá" || TruncarTexto("ççççç", 3) != "ççç" {
		t.Fatal("truncagem por caracteres")
	}
}

// ─── Cliente HTTP: o que cada resposta do Ulemo significa ──────────────────

func servidorFixo(status int, corpo string) (*httptest.Server, *ClienteHTTP) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(corpo))
	}))
	return srv, &ClienteHTTP{BaseURL: srv.URL, HTTP: srv.Client()}
}

func classificar(t *testing.T, status int, corpo string) *ErroUlemo {
	t.Helper()
	srv, c := servidorFixo(status, corpo)
	defer srv.Close()
	_, err := c.Emitir(context.Background(), CredenciaisUlemo{Distribuidor: "d", Comerciante: "c", Ambiente: "development"}, TipoFacturaRecibo, map[string]any{})
	var eu *ErroUlemo
	if !errors.As(err, &eu) {
		t.Fatalf("esperava ErroUlemo, recebi %v", err)
	}
	return eu
}

func TestClienteClassificaAsRespostasDoUlemo(t *testing.T) {
	if e := classificar(t, 401, `{"success":false,"error":"As chaves de API informadas são inválidas","code":"API_KEY_INVALIDA"}`); !e.Configuracao || e.Incerto {
		t.Errorf("401 é configuração: %+v", e)
	}
	if e := classificar(t, 400, `{"success":false,"error":"A subscrição do comerciante expirou SUBSCRICAO_EXPIRADA"}`); !e.Configuracao {
		t.Errorf("subscrição expirada é configuração: %+v", e)
	}
	if e := classificar(t, 400, `{"success":false,"error":"NIF inválido","field":"infoCliente.nif"}`); !e.Validacao || e.Campo != "infoCliente.nif" {
		t.Errorf("400 de campo é validação: %+v", e)
	}
	if e := classificar(t, 500, `{"success":false}`); !e.Incerto {
		t.Errorf("500 é incerto: %+v", e)
	}
	if e := classificar(t, 429, `{"success":false,"error":"muitos pedidos"}`); !e.NaoEnviado {
		t.Errorf("429 não foi processado: %+v", e)
	}
	if e := classificar(t, 200, `{"success":false,"error":"recusado"}`); !e.Validacao {
		t.Errorf("200 sem sucesso é recusa: %+v", e)
	}
	if e := classificar(t, 200, `{"success":true,"data":{"id":0}}`); !e.Incerto {
		t.Errorf("sucesso sem número é incerto (o documento pode existir): %+v", e)
	}
}

func TestClienteRedeIndisponivelNaoFoiEnviado(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // ninguém escuta: a ligação é recusada antes de enviar
	c := &ClienteHTTP{BaseURL: url, HTTP: &http.Client{Timeout: time.Second}}
	_, err := c.Emitir(context.Background(), CredenciaisUlemo{}, TipoFacturaRecibo, map[string]any{})
	var eu *ErroUlemo
	if !errors.As(err, &eu) || !eu.NaoEnviado || eu.Incerto {
		t.Fatalf("ligação recusada deve ser seguro repetir: %v", err)
	}
}

func TestClienteEnviaCabecalhosEAmbiente(t *testing.T) {
	var visto http.Header
	var caminho string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visto, caminho = r.Header.Clone(), r.URL.Path
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":7,"numero":"FR/00007","estado_fe_Agt":"SUBMETIDO","link_pdf_A4":"x"}}`))
	}))
	defer srv.Close()
	c := &ClienteHTTP{BaseURL: srv.URL, HTTP: srv.Client()}
	for tipo, esperado := range map[string]string{TipoFacturaRecibo: "/documento/emitir", TipoFactura: "/documento/emitir", TipoRecibo: "/documento/emitir-recibo", TipoNotaCredito: "/documento/emitir-nota-credito"} {
		resp, err := c.Emitir(context.Background(), CredenciaisUlemo{Distribuidor: "D", Comerciante: "C", Ambiente: "production"}, tipo, map[string]any{})
		if err != nil || resp.Numero != "FR/00007" || resp.ID != 7 {
			t.Fatalf("%s: %v %+v", tipo, err, resp)
		}
		if caminho != esperado {
			t.Errorf("%s foi para %s, esperava %s", tipo, caminho, esperado)
		}
	}
	if visto.Get("API-Key-Distribuidor") != "D" || visto.Get("API-Key-Comerciante") != "C" || visto.Get("Environment") != "Production" {
		t.Fatalf("cabeçalhos errados: %v", visto)
	}
	if _, err := c.Emitir(context.Background(), CredenciaisUlemo{}, "XX", nil); err == nil {
		t.Fatal("tipo desconhecido deve falhar sem chamar a rede")
	}
}

func TestClienteSoBaixaPDFDoProprioUlemo(t *testing.T) {
	c := &ClienteHTTP{BaseURL: "https://iba.ulemo.ao/api/integration/v1"}
	for link, esperado := range map[string]bool{
		"https://iba.ulemo.ao/pdf/1":       true,
		"https://cdn.ulemo.ao/x.pdf":       true,
		"http://iba.ulemo.ao/pdf/1":        false, // sem TLS
		"https://ulemo.ao.malicioso.com/x": false,
		"https://evil.com/ulemo.ao":        false,
		"http://169.254.169.254/latest":    false,
		"file:///etc/passwd":               false,
		"":                                 false,
	} {
		if got := c.linkConfiavel(link); got != esperado {
			t.Errorf("linkConfiavel(%q) = %v, esperava %v", link, got, esperado)
		}
	}
	if _, err := c.BaixarPDF(context.Background(), "https://evil.com/x.pdf"); err == nil {
		t.Fatal("link fora do Ulemo deve ser recusado antes de qualquer pedido")
	}
}

func TestClienteRecusaPDFQueNaoEPDF(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("<html>não é pdf</html>")) }))
	defer srv.Close()
	c := &ClienteHTTP{BaseURL: srv.URL, HTTP: srv.Client()}
	if _, err := c.BaixarPDF(context.Background(), srv.URL+"/pdf/1"); err == nil {
		t.Fatal("conteúdo que não é PDF deve ser recusado")
	}
}

func TestDescreverCobranca(t *testing.T) {
	mens := cobrancaRow{Contexto: "academia", Payload: map[string]any{"mensalidades": []any{
		map[string]any{"ano_letivo": "2026_2027", "mes": 4.0}, map[string]any{"ano_letivo": "2026_2027", "mes": 3.0}}}}
	if d, c, _ := descreverCobranca(mens); d != "Propina(s) do mês 3, 4 (2026_2027)" || c != "PROPINA" {
		t.Fatalf("propinas: %q %q", d, c)
	}
	extra := cobrancaRow{Contexto: "academia", Payload: map[string]any{"codigo_inscricao_servico": "x", "tipo_lancamento_servico_extra": "mensalidade", "mes_referencia": 5.0, "ano_referencia": 2026.0}}
	if d, _, _ := descreverCobranca(extra); d != "Mensalidade de serviço extra 05/2026" {
		t.Fatalf("serviço extra: %q", d)
	}
	mod := cobrancaRow{Contexto: "spuri", Payload: map[string]any{"description": "Módulo Facturação (mensal)"}}
	if d, c, _ := descreverCobranca(mod); d != "Módulo Facturação (mensal)" || c != "MODULO-SPURI" {
		t.Fatalf("módulo: %q %q", d, c)
	}
	if d, _, _ := descreverCobranca(cobrancaRow{Contexto: "spuri", Payload: map[string]any{}}); d != "Subscrição de módulo Spuri" {
		t.Fatalf("módulo sem descrição: %q", d)
	}
}

func TestCobrancaEstadosEPertenca(t *testing.T) {
	c := cobrancaRow{Contexto: "spuri", Payload: map[string]any{"status": "Success", "academia_pagadora": "A1"}}
	if !c.paga() || !c.fechada() || c.academiaDoDocumento() != "A1" {
		t.Fatal("cobrança do Spuri paga pela academia A1")
	}
	if !c.doEmissor(Escopo{Tipo: EmissorSpuri}) || c.doEmissor(Escopo{Tipo: EmissorAcademia, Codigo: "A1"}) {
		t.Fatal("a cobrança do Spuri é emitida pelo Spuri, não pela academia")
	}
	a := cobrancaRow{Contexto: "academia", Academia: "A1", Payload: map[string]any{"status": "aguardando_pagamento", "codigo_estudante": "E1"}}
	if a.paga() || a.fechada() || !a.doEmissor(Escopo{Tipo: EmissorAcademia, Codigo: "A1"}) || a.doEmissor(Escopo{Tipo: EmissorAcademia, Codigo: "A2"}) {
		t.Fatal("cobrança de academia em aberto")
	}
	if !(Leitor{Tipo: "estudante", CodigoEstudante: "E1"}).pertence(a) || (Leitor{Tipo: "estudante", CodigoEstudante: "E2"}).pertence(a) {
		t.Fatal("o estudante só vê as suas cobranças")
	}
	if (Leitor{Tipo: "estudante"}).pertence(a) || (Leitor{Tipo: "academia"}).pertence(a) || (Leitor{Tipo: "x"}).pertence(a) {
		t.Fatal("leitor sem identificação não vê nada")
	}
	if !(Leitor{Tipo: "academia", CodigoAcademia: "A1"}).pertence(c) || (Leitor{Tipo: "academia", CodigoAcademia: "A2"}).pertence(c) {
		t.Fatal("a academia vê o que paga ao Spuri")
	}
	if !(Leitor{Tipo: "admin"}).pertence(c) {
		t.Fatal("o FPP vê tudo")
	}
}

func TestReciboDeNaoRevelaDetalhesInternos(t *testing.T) {
	agora := time.Now()
	for estado, esperado := range map[string]string{
		EstadoEmitido: "emitido", EstadoPendente: "em_processamento", EstadoEmitindo: "em_processamento", EstadoIncerto: "em_processamento",
		EstadoFalhou: "indisponivel", EstadoSemCredenciais: "indisponivel",
	} {
		r := &docRow{ID: uuid.New(), Tipo: "FR", Estado: estado, EmitidoEm: nullTime(agora)}
		got := reciboDe(r)
		if got.Estado != esperado || got.Disponivel != (estado == EstadoEmitido) {
			t.Errorf("%s → %+v", estado, got)
		}
		b, _ := json.Marshal(got)
		if strings.Contains(string(b), "erro") {
			t.Errorf("o pagador não vê erros internos: %s", b)
		}
	}
	if reciboDe(nil).Estado != "indisponivel" {
		t.Fatal("sem documento: indisponível")
	}
}

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/facturacao"
	"spuri/internal/facturacao/ulemosim"
	"spuri/internal/handlers/testsupport"
	"spuri/internal/modulos"
)

// Facturação (Parte 12) pela API: quem entra, quem é barrado, o que nunca sai nas respostas.

type factHTTP struct {
	fx  *turmaVinculoFixture
	sim *ulemosim.Servidor
	svc *facturacao.Servico
}

func prepararFacturacaoHTTP(t *testing.T) *factHTTP {
	t.Helper()
	comAssinaturasReais(t)
	fx := setupTurmaVinculoIntegration(t)
	sim := ulemosim.Novo()
	t.Cleanup(sim.Fechar)
	svc := facturacao.NovoServico(fx.client, &facturacao.ClienteHTTP{BaseURL: sim.URL(), HTTP: &http.Client{Timeout: 5 * time.Second}})
	anterior := facturacao.Padrao
	facturacao.Padrao = svc
	t.Cleanup(func() { facturacao.Padrao = anterior })
	return &factHTTP{fx: fx, sim: sim, svc: svc}
}

func (h *factHTTP) academiaEmitindo(t *testing.T) {
	t.Helper()
	ativarParaTeste(t, h.fx, modulos.Facturacao, modulos.PlanoMensal, 500)
	code, resp := statusDe(t, h.fx, http.MethodPut, "/facturacao/credenciais", h.fx.token, map[string]any{"chave_distribuidor": "dist-valida-1", "chave_comerciante": "com-valida-1"})
	if code != http.StatusOK {
		t.Fatalf("credenciais: %d %v", code, resp)
	}
}

func TestFacturacaoHTTPSemModuloConsultaPassaEAcaoBarra(t *testing.T) {
	h := prepararFacturacaoHTTP(t)
	fx := h.fx
	// Parte 14: Facturação nunca usada ("oculto") recusa até a consulta.
	for _, caminho := range []string{"/facturacao/configuracao", "/facturacao/documentos"} {
		if code, resp := statusDe(t, fx, http.MethodGet, caminho, fx.token, nil); code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo {
			t.Fatalf("consultar %s com o módulo nunca usado deve ser recusado: %d %v", caminho, code, resp)
		}
	}
	for _, tc := range []struct{ metodo, caminho string }{
		{http.MethodPut, "/facturacao/credenciais"}, {http.MethodPut, "/facturacao/configuracao"}, {http.MethodDelete, "/facturacao/credenciais"},
		{http.MethodPost, "/facturacao/facturas"}, {http.MethodPost, "/facturacao/documentos/" + uuid.NewString() + "/emitir"},
		{http.MethodPost, "/facturacao/documentos/" + uuid.NewString() + "/notas-credito"},
	} {
		code, resp := statusDe(t, fx, tc.metodo, tc.caminho, fx.token, map[string]any{})
		if code != http.StatusForbidden || codigoDeErro(resp) != modulos.CodigoModuloInativo || dadosDoErro(resp)["modulo"] != modulos.Facturacao {
			t.Errorf("%s %s sem o módulo: %d %v", tc.metodo, tc.caminho, code, resp)
		}
	}
}

func TestFacturacaoHTTPCredenciaisNuncaVoltamNaRespostaNemSaemParaOutros(t *testing.T) {
	h := prepararFacturacaoHTTP(t)
	fx := h.fx
	ativarParaTeste(t, fx, modulos.Facturacao, modulos.PlanoMensal, 500)

	// Chaves recusadas pelo Ulemo: 422 e nada guardado.
	code, resp := statusDe(t, fx, http.MethodPut, "/facturacao/credenciais", fx.token, map[string]any{"chave_distribuidor": "dist-errada-77", "chave_comerciante": "com-errada-77"})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("chaves erradas: %d %v", code, resp)
	}
	// Corpo inválido.
	if code, _ := statusDe(t, fx, http.MethodPut, "/facturacao/credenciais", fx.token, map[string]any{"chave_distribuidor": "x"}); code != http.StatusBadRequest && code != http.StatusUnprocessableEntity {
		t.Fatalf("corpo inválido: %d", code)
	}
	rec, resp := chamarJSON(fx, http.MethodPut, "/facturacao/credenciais", fx.token, map[string]any{"chave_distribuidor": "dist-valida-1", "chave_comerciante": "com-valida-1"})
	if rec.Code != http.StatusOK {
		t.Fatalf("credenciais válidas: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "dist-valida-1") || strings.Contains(rec.Body.String(), "com-valida-1") {
		t.Fatalf("a resposta nunca devolve as chaves: %s", rec.Body.String())
	}
	em, _ := resp["emissor"].(map[string]any)
	if em["credenciais_configuradas"] != true || em["chave_distribuidor"] != "****da-1" && em["chave_distribuidor"] != "****la-1" && !strings.HasPrefix(em["chave_distribuidor"].(string), "****") {
		t.Fatalf("visão do emissor: %v", em)
	}
	rec, _ = chamarJSON(fx, http.MethodGet, "/facturacao/configuracao", fx.token, nil)
	if strings.Contains(rec.Body.String(), "dist-valida") {
		t.Fatalf("o GET também não devolve chaves: %s", rec.Body.String())
	}
	// A outra academia tem a sua própria configuração, vazia.
	outraTok := tokenDe(t, fx.outraAcademia.ID.String(), "academia")
	_, outra := chamarJSON(fx, http.MethodGet, "/facturacao/configuracao", outraTok, nil)
	if e, _ := outra["emissor"].(map[string]any); e["credenciais_configuradas"] == true || e["codigo_academia"] == fx.academia.CodigoAcademia {
		t.Fatalf("a configuração não vaza entre academias: %v", outra)
	}
	// Sem token, ninguém entra.
	for _, c := range []string{"/facturacao/configuracao", "/facturacao/documentos", "/facturacao/recibos/cobranca/" + uuid.NewString()} {
		if code, _ := statusDe(t, fx, http.MethodGet, c, "", nil); code != http.StatusUnauthorized {
			t.Errorf("%s sem token: %d", c, code)
		}
	}
}

func TestFacturacaoHTTPSecretarioConformeAsPermissoes(t *testing.T) {
	h := prepararFacturacaoHTTP(t)
	fx := h.fx
	sms := prepararSMS(t, fx, true)
	_, _, tokVer := criarSecretario(t, fx, sms, []string{"financeiro.ver"})
	_, _, tokGerir := criarSecretario(t, fx, sms, []string{"financeiro.gerir"})
	_, _, tokOutro := criarSecretario(t, fx, sms, []string{"turmas.ver"})
	h.academiaEmitindo(t) // depois do ambiente do teste estar definido: as credenciais são do ambiente em que foram guardadas

	// financeiro.ver consulta, mas não emite.
	for _, c := range []string{"/facturacao/configuracao", "/facturacao/documentos"} {
		if code, resp := statusDe(t, fx, http.MethodGet, c, tokVer, nil); code != http.StatusOK {
			t.Errorf("financeiro.ver em %s: %d %v", c, code, resp)
		}
	}
	code, resp := statusDe(t, fx, http.MethodPost, "/facturacao/facturas", tokVer, map[string]any{"cobranca_id": uuid.NewString()})
	if code != http.StatusForbidden || codigoDeErro(resp) != "SECRETARIO_SEM_PERMISSAO" {
		t.Errorf("financeiro.ver não emite factura: %d %v", code, resp)
	}
	// financeiro.gerir emite factura (a cobrança não existe: 404, não 403) e reemite.
	if code, resp := statusDe(t, fx, http.MethodPost, "/facturacao/facturas", tokGerir, map[string]any{"cobranca_id": uuid.NewString()}); code != http.StatusNotFound {
		t.Errorf("financeiro.gerir passa a permissão: %d %v", code, resp)
	}
	// Credenciais, regras fiscais e nota de crédito: só a conta da academia, mesmo com tudo.
	for _, tc := range []struct{ metodo, caminho string }{
		{http.MethodPut, "/facturacao/credenciais"}, {http.MethodDelete, "/facturacao/credenciais"}, {http.MethodPut, "/facturacao/configuracao"},
		{http.MethodPost, "/facturacao/documentos/" + uuid.NewString() + "/notas-credito"},
	} {
		code, resp := statusDe(t, fx, tc.metodo, tc.caminho, tokGerir, map[string]any{})
		if code != http.StatusForbidden || codigoDeErro(resp) != "ACAO_RESERVADA_A_ACADEMIA" {
			t.Errorf("%s %s como secretário: %d %v", tc.metodo, tc.caminho, code, resp)
		}
	}
	// Sem permissão financeira, nem consulta.
	if code, resp := statusDe(t, fx, http.MethodGet, "/facturacao/documentos", tokOutro, nil); code != http.StatusForbidden || codigoDeErro(resp) != "SECRETARIO_SEM_PERMISSAO" {
		t.Errorf("secretário sem financeiro: %d %v", code, resp)
	}
	// O secretário vê a academia DELE.
	_, lista := chamarJSON(fx, http.MethodGet, "/facturacao/configuracao", tokVer, nil)
	if e, _ := lista["emissor"].(map[string]any); e["codigo_academia"] != fx.academia.CodigoAcademia {
		t.Fatalf("o secretário trabalha em nome da academia: %v", lista)
	}
}

func TestFacturacaoHTTPSoOFPPMexeNaFacturacaoDoSpuri(t *testing.T) {
	h := prepararFacturacaoHTTP(t)
	fx := h.fx
	raiz := criarAdminCriador(t, fx)
	fppID, _ := criarAdminParaTeste(t, fx, raiz, "fpp", "SenhaFpp#12345")
	admID, _ := criarAdminParaTeste(t, fx, raiz, "adm", "SenhaAdm#12345")
	fpp, adm := tokenDe(t, fppID, "admin"), tokenDe(t, admID, "admin")
	corpo := map[string]any{"chave_distribuidor": "dist-valida-1", "chave_comerciante": "com-valida-1"}

	for nome, tok := range map[string]string{"academia": fx.token, "administrador adm": adm, "sem token": ""} {
		for _, tc := range []struct{ metodo, caminho string }{
			{http.MethodGet, "/admin/facturacao/configuracao"}, {http.MethodPut, "/admin/facturacao/credenciais"},
			{http.MethodGet, "/admin/facturacao/documentos"}, {http.MethodPost, "/admin/facturacao/facturas"},
		} {
			if code, _ := statusDe(t, fx, tc.metodo, tc.caminho, tok, corpo); code != http.StatusForbidden && code != http.StatusUnauthorized {
				t.Errorf("%s em %s %s: %d (só o FPP entra)", nome, tc.metodo, tc.caminho, code)
			}
		}
	}
	if code, resp := statusDe(t, fx, http.MethodPut, "/admin/facturacao/credenciais", fpp, corpo); code != http.StatusOK {
		t.Fatalf("FPP configura o Spuri: %d %v", code, resp)
	}
	_, resp := chamarJSON(fx, http.MethodGet, "/admin/facturacao/configuracao", fpp, nil)
	e, _ := resp["emissor"].(map[string]any)
	if e["contexto_tipo"] != "spuri" || e["credenciais_configuradas"] != true || e["imposto_codigo"] != "NOR" {
		t.Fatalf("emissor do Spuri: %v", e)
	}
	// A academia continua sem credenciais próprias: a do Spuri não vaza.
	_, ac := chamarJSON(fx, http.MethodGet, "/facturacao/configuracao", fx.token, nil)
	if x, _ := ac["emissor"].(map[string]any); x["credenciais_configuradas"] == true {
		t.Fatalf("a academia não herda as credenciais do Spuri: %v", x)
	}
	// O FPP não emite pela academia: a rota de academia exige a conta da academia.
	if code, _ := statusDe(t, fx, http.MethodGet, "/facturacao/configuracao", fpp, nil); code != http.StatusForbidden {
		t.Errorf("FPP em rota de academia: %d", code)
	}
}

func TestFacturacaoHTTPReciboDoPagamentoDocumentoEPDF(t *testing.T) {
	h := prepararFacturacaoHTTP(t)
	fx := h.fx
	h.academiaEmitindo(t)
	ctx := context.Background()
	codAc := fx.academia.CodigoAcademia

	est := testsupport.SeedEstudanteComAnoEscolar(t, fx.client, codAc, "7_ano_fundamental")
	var codEst string
	_ = fx.client.DB().QueryRow(`SELECT codigo_estudante FROM projection_estudantes WHERE id = $1`, est).Scan(&codEst)
	outroEst := testsupport.SeedEstudanteComAnoEscolar(t, fx.client, codAc, "7_ano_fundamental")

	payload, _ := json.Marshal(map[string]any{"status": "Success", "amount": 15000.0, "description": "Propina", "codigo_estudante": codEst})
	cob := uuid.New()
	if _, err := fx.client.DB().Exec(`INSERT INTO financeiro_cobrancas (id, payload, contexto_tipo, codigo_academia, merchant_transaction_id) VALUES ($1, $2, 'academia', $3, $4)`,
		cob, payload, codAc, testsupport.GeraDigitos(12)); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.RegistrarPagamento(ctx, cob); err != nil {
		t.Fatal(err)
	}
	var docID uuid.UUID
	if err := fx.client.DB().QueryRow(`SELECT id FROM facturacao_documentos WHERE cobranca_id = $1`, cob).Scan(&docID); err != nil {
		t.Fatal(err)
	}
	tokEst, tokOutro := tokenDe(t, est.String(), "estudante"), tokenDe(t, outroEst.String(), "estudante")
	url := "/facturacao/recibos/cobranca/" + cob.String()

	// Antes de emitir: "em processamento", sem PDF e sem detalhes internos.
	rec, resp := chamarJSON(fx, http.MethodGet, url, tokEst, nil)
	rb, _ := resp["recibo"].(map[string]any)
	if rec.Code != http.StatusOK || rb["estado"] != "em_processamento" || rb["disponivel"] != false {
		t.Fatalf("antes da emissão: %d %s", rec.Code, rec.Body.String())
	}
	if rec, _ := chamarJSON(fx, http.MethodGet, url+"/pdf", tokEst, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("PDF antes de emitir: %d", rec.Code)
	}
	d, err := h.svc.ReemitirDocumento(ctx, facturacao.Escopo{Tipo: facturacao.EmissorAcademia, Codigo: codAc}, docID, auditDeTeste(fx), nil)
	if err != nil || d.Estado != facturacao.EstadoEmitido {
		t.Fatalf("emissão: %v %+v", err, d)
	}

	// O estudante dono baixa o PDF, com os cabeçalhos seguros.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url+"/pdf", nil)
	req.Header.Set("Authorization", "Bearer "+tokEst)
	fx.router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(rec.Body.String(), "%PDF") ||
		!strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment") || rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("PDF do estudante: %d %v", rec.Code, rec.Header())
	}
	// Outro estudante e outra academia: 404 (não revela que existe).
	for nome, tok := range map[string]string{"outro estudante": tokOutro, "outra academia": tokenDe(t, fx.outraAcademia.ID.String(), "academia")} {
		for _, u := range []string{url, url + "/pdf"} {
			if code, _ := statusDe(t, fx, http.MethodGet, u, tok, nil); code != http.StatusNotFound {
				t.Errorf("%s em %s: %d", nome, u, code)
			}
		}
	}
	// A academia dona e o lote.
	if code, resp := statusDe(t, fx, http.MethodGet, url, fx.token, nil); code != http.StatusOK || resp["recibo"].(map[string]any)["disponivel"] != true {
		t.Fatalf("academia dona: %d %v", code, resp)
	}
	_, lote := chamarJSON(fx, http.MethodGet, "/facturacao/recibos?cobranca_ids="+cob.String()+","+uuid.NewString(), tokEst, nil)
	if m, _ := lote["recibos"].(map[string]any); len(m) != 1 || m[cob.String()] == nil {
		t.Fatalf("lote só traz as cobranças do estudante: %v", lote)
	}
	if code, _ := statusDe(t, fx, http.MethodGet, "/facturacao/recibos?cobranca_ids=nao-e-uuid", tokEst, nil); code != http.StatusBadRequest && code != http.StatusUnprocessableEntity {
		t.Fatalf("lote com id inválido: %d", code)
	}
	if code, _ := statusDe(t, fx, http.MethodGet, "/facturacao/recibos/cobranca/xyz", tokEst, nil); code != http.StatusBadRequest && code != http.StatusUnprocessableEntity {
		t.Fatalf("id inválido: %d", code)
	}
	// O estudante nunca entra nas rotas da academia.
	for _, c := range []string{"/facturacao/documentos", "/facturacao/configuracao", "/facturacao/documentos/" + docID.String(), "/facturacao/documentos/" + docID.String() + "/pdf"} {
		if code, _ := statusDe(t, fx, http.MethodGet, c, tokEst, nil); code != http.StatusForbidden {
			t.Errorf("estudante em %s: %d", c, code)
		}
	}
	// A academia lista e baixa pelo documento; a outra não vê.
	if _, l := chamarJSON(fx, http.MethodGet, "/facturacao/documentos?cobranca_id="+cob.String(), fx.token, nil); l["total"] != float64(1) {
		t.Fatalf("listagem da academia: %v", l)
	}
	// A outra academia nunca usou a Facturação (Parte 14): o módulo oculto recusa com 403 antes mesmo
	// de procurar o documento; se um dia passar do módulo, o documento alheio continua sendo 404.
	if code, _ := statusDe(t, fx, http.MethodGet, "/facturacao/documentos/"+docID.String()+"/pdf", tokenDe(t, fx.outraAcademia.ID.String(), "academia"), nil); code != http.StatusNotFound && code != http.StatusForbidden {
		t.Fatalf("outra academia no PDF do documento: %d", code)
	}
}

func auditDeTeste(fx *turmaVinculoFixture) db.AuditContext {
	return db.AuditContext{UserID: fx.academia.ID.String(), UserType: "academia", IP: "127.0.0.1"}
}

// O encarregado (escolar) age em nome do educando: vê e baixa o recibo dos pagamentos
// DELE e de mais ninguém; sem indicar o educando, a porta não abre.
func TestFacturacaoHTTPEncarregadoVeOReciboDoEducando(t *testing.T) {
	h := prepararFacturacaoHTTP(t)
	fx := h.fx
	sms := prepararSMS(t, fx, true)
	ativarParaTeste(t, fx, modulos.GestaoAcademica, modulos.PlanoMensal, 10) // cadastrar estudantes exige a Gestão acadêmica
	h.academiaEmitindo(t)                                                    // depois de definir o ambiente do teste

	resp := cadastrarEscolar(t, fx, "Aluno Do Recibo", novoTelefone())
	estCodigo, estID := codigoEstudante(resp), dataMap(resp)["id"].(string)
	encCodigo := dataMap(resp)["encarregado"].(map[string]any)["codigo"].(string)
	aplicarEventosEstudante(t, fx, estID, 0)
	tokenEnc := entrarTrocandoSenha(t, fx, encCodigo, senhaDoSMSDe(t, sms, encCodigo))
	reconstruirContas(t, fx)
	outro := codigoEstudante(cadastrarEscolar(t, fx, "Aluno De Outro Encarregado", novoTelefone()))

	nova := func(codEst string) uuid.UUID {
		payload, _ := json.Marshal(map[string]any{"status": "Success", "amount": 15000.0, "description": "Propina", "codigo_estudante": codEst})
		id := uuid.New()
		if _, err := fx.client.DB().Exec(`INSERT INTO financeiro_cobrancas (id, payload, contexto_tipo, codigo_academia, merchant_transaction_id) VALUES ($1, $2, 'academia', $3, $4)`,
			id, payload, fx.academia.CodigoAcademia, testsupport.GeraDigitos(12)); err != nil {
			t.Fatal(err)
		}
		if err := h.svc.RegistrarPagamento(context.Background(), id); err != nil {
			t.Fatal(err)
		}
		var docID uuid.UUID
		if err := fx.client.DB().QueryRow(`SELECT id FROM facturacao_documentos WHERE cobranca_id = $1`, id).Scan(&docID); err != nil {
			t.Fatal(err)
		}
		if d, err := h.svc.ReemitirDocumento(context.Background(), facturacao.Escopo{Tipo: facturacao.EmissorAcademia, Codigo: fx.academia.CodigoAcademia}, docID, auditDeTeste(fx), nil); err != nil || d.Estado != facturacao.EstadoEmitido {
			t.Fatalf("emissão: %v %+v", err, d)
		}
		return id
	}
	doEducando, doOutro := nova(estCodigo), nova(outro)
	cab := map[string]string{"X-Educando": estCodigo}
	url := func(id uuid.UUID) string { return "/facturacao/recibos/cobranca/" + id.String() }

	// Sem indicar o educando, a porta não abre.
	if rec, r := chamarComCabecalho(fx, http.MethodGet, url(doEducando), tokenEnc, nil, nil); rec.Code != http.StatusForbidden || codigoDeErro(r) != "EDUCANDO_OBRIGATORIO" {
		t.Fatalf("sem X-Educando: %d %v", rec.Code, r)
	}
	// Com o educando dele: vê o recibo e baixa o PDF.
	rec, r := chamarComCabecalho(fx, http.MethodGet, url(doEducando), tokenEnc, cab, nil)
	if rb, _ := r["recibo"].(map[string]any); rec.Code != http.StatusOK || rb["disponivel"] != true {
		t.Fatalf("recibo do educando: %d %v", rec.Code, r)
	}
	pdf := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url(doEducando)+"/pdf", nil)
	req.Header.Set("Authorization", "Bearer "+tokenEnc)
	req.Header.Set("X-Educando", estCodigo)
	fx.router.ServeHTTP(pdf, req)
	if pdf.Code != http.StatusOK || !strings.HasPrefix(pdf.Body.String(), "%PDF") {
		t.Fatalf("PDF do educando: %d", pdf.Code)
	}
	// O pagamento de outro estudante, mesmo com um educando dele indicado: 404.
	for _, u := range []string{url(doOutro), url(doOutro) + "/pdf"} {
		if rec, _ := chamarComCabecalho(fx, http.MethodGet, u, tokenEnc, cab, nil); rec.Code != http.StatusNotFound {
			t.Errorf("recibo de outro estudante em %s: %d", u, rec.Code)
		}
	}
	// E um educando que não é dele nem chega à rota.
	if rec, r := chamarComCabecalho(fx, http.MethodGet, url(doOutro), tokenEnc, map[string]string{"X-Educando": outro}, nil); rec.Code != http.StatusForbidden || codigoDeErro(r) != "EDUCANDO_NAO_VINCULADO" {
		t.Fatalf("educando alheio: %d %v", rec.Code, r)
	}
}

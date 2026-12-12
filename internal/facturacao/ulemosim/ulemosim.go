// Package ulemosim é um servidor Ulemo SIMULADO, fiel ao contrato documentado
// (docs/Integrações/Ulemo IBA API - Documentação.md, secções 2, 7 e 8). O Ulemo
// não tem ambiente de testes: toda emissão real em produção é fiscal. Por isso
// os testes da Parte 12 correm contra este simulador, que também sabe falhar de
// formas controladas (recusa, 500 antes ou depois de processar, corte da
// ligação) para provar a política de repetição segura.
//
// Só é importado por testes.
package ulemosim

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Modos de falha para o PRÓXIMO pedido de emissão.
const (
	FalhaNenhuma        = ""
	FalhaValidacao      = "validacao"       // 400, nada emitido
	FalhaConfiguracao   = "configuracao"    // 401 API_KEY_INVALIDA, nada emitido
	FalhaServidorAntes  = "servidor_antes"  // 500, nada emitido
	FalhaServidorDepois = "servidor_depois" // emite e responde 500
	FalhaCorteDepois    = "corte_depois"    // emite e corta a ligação sem resposta
	FalhaCorteAntes     = "corte_antes"     // corta a ligação sem processar
)

// Documento é um documento emitido pelo simulador.
type Documento struct {
	ID        int64
	Numero    string
	Tipo      string
	NIF       string
	Valor     float64
	Data      string
	Pedido    map[string]any
	Anulado   bool
	Creditado float64
}

// Servidor é o simulador.
type Servidor struct {
	srv *httptest.Server

	mu        sync.Mutex
	chaves    map[string]string // distribuidor → comerciante válidos
	docs      []*Documento
	proximoID int64
	falhas    []string
	pedidos   int
	pdfs      int
	// RelogioLuanda permite fixar a data dos documentos nos testes.
	RelogioLuanda func() time.Time
}

// Novo cria e inicia o servidor. Aceita, por omissão, o par dist-ok / com-ok.
func Novo() *Servidor {
	s := &Servidor{chaves: map[string]string{"dist-valida-1": "com-valida-1"}, proximoID: time.Now().UnixNano() % 1000000000, RelogioLuanda: func() time.Time { return time.Now().In(time.FixedZone("WAT", 3600)) }}
	mux := http.NewServeMux()
	mux.HandleFunc("/documento/emitir", s.emitir("FT/FR"))
	mux.HandleFunc("/documento/emitir-recibo", s.emitir("RC"))
	mux.HandleFunc("/documento/emitir-nota-credito", s.emitir("NC"))
	mux.HandleFunc("/documento/list-by-estabeleciment-and-group/", s.listar)
	mux.HandleFunc("/pdf/", s.pdf)
	s.srv = httptest.NewServer(mux)
	return s
}

// URL é a base do contrato (sem o prefixo /api/integration/v1).
func (s *Servidor) URL() string { return s.srv.URL }

// Fechar encerra o servidor.
func (s *Servidor) Fechar() { s.srv.Close() }

// PermitirChaves acrescenta um par de chaves válido.
func (s *Servidor) PermitirChaves(dist, com string) {
	s.mu.Lock()
	s.chaves[dist] = com
	s.mu.Unlock()
}

// FalharProximo agenda uma falha para o próximo pedido de emissão.
func (s *Servidor) FalharProximo(modo string) {
	s.mu.Lock()
	s.falhas = append(s.falhas, modo)
	s.mu.Unlock()
}

// Documentos devolve cópia dos documentos emitidos.
func (s *Servidor) Documentos() []Documento {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Documento, 0, len(s.docs))
	for _, d := range s.docs {
		out = append(out, *d)
	}
	return out
}

// PedidosRecebidos conta os pedidos de emissão que chegaram (inclusive os recusados).
func (s *Servidor) PedidosRecebidos() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pedidos
}

// PDFsServidos conta os PDFs baixados.
func (s *Servidor) PDFsServidos() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pdfs
}

func escrever(w http.ResponseWriter, status int, corpo map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo)
}

func erro(w http.ResponseWriter, status int, codigo, msg, campo string) {
	escrever(w, status, map[string]any{"success": false, "code": codigo, "error": msg, "field": campo})
}

// autenticar confere os três cabeçalhos e as chaves (secção 2 e 8).
func (s *Servidor) autenticar(w http.ResponseWriter, r *http.Request) bool {
	dist, com, amb := r.Header.Get("API-Key-Distribuidor"), r.Header.Get("API-Key-Comerciante"), r.Header.Get("Environment")
	switch {
	case dist == "":
		erro(w, 400, "HEADER_API_KEY_DISTRIBUIDOR_OBRIGATORIO", "O header 'API-Key-Distribuidor' é obrigatório.", "API-Key-Distribuidor")
		return false
	case com == "":
		erro(w, 400, "HEADER_API_KEY_COMERCIANTE_OBRIGATORIO", "O header 'API-Key-Comerciante' é obrigatório.", "API-Key-Comerciante")
		return false
	case amb != "Production" && amb != "Development":
		erro(w, 400, "HEADER_ENVIRONMENT_INVALIDO", "O valor deve ser 'Production' ou 'Development'.", "Environment")
		return false
	}
	s.mu.Lock()
	ok := s.chaves[dist] == com
	s.mu.Unlock()
	if !ok {
		erro(w, 401, "API_KEY_INVALIDA", "As chaves de API informadas são inválidas ou não coincidem.", "API-Key")
		return false
	}
	return true
}

func texto(m map[string]any, k string) string   { v, _ := m[k].(string); return v }
func numero(m map[string]any, k string) float64 { v, _ := m[k].(float64); return v }

func (s *Servidor) emitir(familia string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "método", 405)
			return
		}
		s.mu.Lock()
		s.pedidos++
		falha := FalhaNenhuma
		if len(s.falhas) > 0 {
			falha, s.falhas = s.falhas[0], s.falhas[1:]
		}
		s.mu.Unlock()
		if !s.autenticar(w, r) {
			return
		}
		corpo, _ := io.ReadAll(r.Body)
		var pedido map[string]any
		if err := json.Unmarshal(corpo, &pedido); err != nil {
			erro(w, 400, "JSON_INVALIDO", "corpo inválido", "")
			return
		}
		switch falha {
		case FalhaValidacao:
			erro(w, 400, "", "Estabelecimento com número 'SEDE' não encontrado", "infoDocument.numeroEstabelecimento")
			return
		case FalhaConfiguracao:
			erro(w, 401, "API_KEY_INVALIDA", "As chaves de API informadas são inválidas ou não coincidem.", "API-Key")
			return
		case FalhaServidorAntes:
			erro(w, 500, "", "erro interno", "")
			return
		case FalhaCorteAntes:
			cortar(w)
			return
		}
		doc, status, msg, campo := s.validarEEmitir(familia, pedido)
		if doc == nil {
			erro(w, status, "", msg, campo)
			return
		}
		switch falha {
		case FalhaServidorDepois:
			erro(w, 500, "", "erro interno depois de processar", "")
			return
		case FalhaCorteDepois:
			cortar(w)
			return
		}
		estadoFe := "SUBMETIDO"
		if doc.Tipo == "RC" {
			estadoFe = "NA"
		}
		escrever(w, 200, map[string]any{"success": true, "message": "Documento emitido com sucesso", "data": map[string]any{
			"id": doc.ID, "numero": doc.Numero, "estado_fe_Agt": estadoFe, "environment": r.Header.Get("Environment"),
			"link_pdf_A4": fmt.Sprintf("%s/pdf/%d", s.srv.URL, doc.ID),
		}})
	}
}

func cortar(w http.ResponseWriter) {
	if h, ok := w.(http.Hijacker); ok {
		if c, _, err := h.Hijack(); err == nil {
			_ = c.Close()
		}
	}
}

// validarEEmitir aplica as regras da secção 7 e regista o documento.
func (s *Servidor) validarEEmitir(familia string, p map[string]any) (*Documento, int, string, string) {
	info, _ := p["infoDocument"].(map[string]any)
	cli, _ := p["infoCliente"].(map[string]any)
	if info == nil || cli == nil {
		return nil, 400, "infoDocument e infoCliente são obrigatórios", "infoDocument"
	}
	tipo := texto(info, "tipoDoc")
	ok := map[string][]string{"FT/FR": {"FT", "FR"}, "RC": {"RC"}, "NC": {"NC"}}[familia]
	valido := false
	for _, t := range ok {
		valido = valido || t == tipo
	}
	if !valido {
		return nil, 400, "tipoDoc inválido para este endpoint", "infoDocument.tipoDoc"
	}
	if texto(info, "numeroEstabelecimento") == "" {
		return nil, 400, "numeroEstabelecimento obrigatório", "infoDocument.numeroEstabelecimento"
	}
	total := numero(info, "totalFinal")
	if total <= 0 {
		return nil, 400, "totalFinal deve ser maior que zero", "infoDocument.totalFinal"
	}
	nif := texto(cli, "nif")
	if nif == "" {
		return nil, 400, "NIF do cliente obrigatório", "infoCliente.nif"
	}
	artigos, _ := p["artigosDoc"].([]any)
	if tipo == "FT" || tipo == "FR" || tipo == "NC" {
		if len(artigos) == 0 {
			return nil, 400, "artigosDoc obrigatório", "artigosDoc"
		}
		for _, a := range artigos {
			am, _ := a.(map[string]any)
			if texto(am, "codigoImposto") == "ISE" && texto(am, "codigoMotivoIsencao") == "" {
				return nil, 400, "codigoMotivoIsencao obrigatório com ISE", "artigosDoc.codigoMotivoIsencao"
			}
		}
	}
	if tipo == "FT" && texto(info, "dataVencimento") == "" {
		return nil, 400, "dataVencimento obrigatória na factura", "infoDocument.dataVencimento"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if tipo == "RC" || tipo == "NC" {
		origem := s.porNumero(texto(info, "numeroDocOrigem"))
		if origem == nil {
			return nil, 400, "Documento de origem não encontrado", "infoDocument.numeroDocOrigem"
		}
		if origem.Anulado {
			return nil, 400, "A Factura que pretende emitir já foi Anulada", "infoDocument.numeroDocOrigem"
		}
		if tipo == "RC" && origem.Tipo != "FT" {
			return nil, 400, "O recibo só pode ser emitido sobre uma factura (FT)", "infoDocument.numeroDocOrigem"
		}
		if tipo == "NC" {
			if origem.Tipo != "FT" && origem.Tipo != "FR" {
				return nil, 400, "A Nota de Crédito só pode ser emitida para Facturas (FT), Facturas/Recibo (FR) ou Autofacturas (AF)", "infoDocument.numeroDocOrigem"
			}
			if m := texto(info, "motivo"); m != "ANL" && m != "RTF" {
				return nil, 400, "motivo deve ser ANL ou RTF", "infoDocument.motivo"
			}
			if len([]rune(texto(info, "causa"))) == 0 || len([]rune(texto(info, "causa"))) > 60 {
				return nil, 400, "causa obrigatória (máx. 60 caracteres)", "infoDocument.causa"
			}
			if total > origem.Valor-origem.Creditado+0.005 {
				return nil, 400, fmt.Sprintf("O valor total da Nota de Crédito não deve ser superior ao valor pendente do documento original (Kz %.2f)", origem.Valor-origem.Creditado), "infoDocument.totalFinal"
			}
			origem.Creditado += total
		}
	}
	s.proximoID++
	prefixo := tipo
	doc := &Documento{ID: s.proximoID, Numero: fmt.Sprintf("%s/%05d", prefixo, s.proximoID), Tipo: tipo, NIF: nif, Valor: total,
		Data: s.RelogioLuanda().Format("02/01/2006"), Pedido: p}
	s.docs = append(s.docs, doc)
	return doc, 0, "", ""
}

func (s *Servidor) porNumero(n string) *Documento {
	for _, d := range s.docs {
		if d.Numero == n {
			return d
		}
	}
	return nil
}

// listar implementa GET .../list-by-estabeleciment-and-group/{STB}/{group}/{PAGE}.
func (s *Servidor) listar(w http.ResponseWriter, r *http.Request) {
	if !s.autenticar(w, r) {
		return
	}
	partes := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/documento/list-by-estabeleciment-and-group/"), "/"), "/")
	if len(partes) != 3 {
		erro(w, 400, "", "caminho inválido", "")
		return
	}
	if partes[0] != "SEDE" {
		erro(w, 400, "", fmt.Sprintf("Estabelecimento com número '%s' não encontrado", partes[0]), "numeroEstabelecimento")
		return
	}
	if partes[1] != "fiscais" && partes[1] != "propostas" {
		erro(w, 400, "", "O grupo deve ser 'fiscais' ou 'propostas'", "group")
		return
	}
	pagina, _ := strconv.Atoi(partes[2])
	s.mu.Lock()
	defer s.mu.Unlock()
	var docs []map[string]any
	for i := len(s.docs) - 1; i >= 0; i-- { // mais recente primeiro
		d := s.docs[i]
		docs = append(docs, map[string]any{"id": d.ID, "numero": d.Numero, "data": d.Data, "tipo": d.Tipo, "nifCliente": d.NIF,
			"valorTotal": d.Valor, "estado_fe_Agt": "SUBMETIDO", "link_pdf_A4": fmt.Sprintf("%s/pdf/%d", s.srv.URL, d.ID)})
	}
	ini, fim := pagina*50, pagina*50+50
	if ini > len(docs) {
		ini = len(docs)
	}
	if fim > len(docs) {
		fim = len(docs)
	}
	escrever(w, 200, map[string]any{"success": true, "message": "Documentos listados com sucesso",
		"data": map[string]any{"page": pagina, "total": len(docs), "documentos": docs[ini:fim], "environment": r.Header.Get("Environment")}})
}

func (s *Servidor) pdf(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.pdfs++
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/pdf")
	_, _ = w.Write([]byte("%PDF-1.4\n% documento simulado " + strings.TrimPrefix(r.URL.Path, "/pdf/") + "\n%%EOF\n"))
}

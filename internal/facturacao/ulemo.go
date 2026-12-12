package facturacao

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// BaseURLPadrao é a base documentada da API de integração do Ulemo (IBA).
const BaseURLPadrao = "https://iba.ulemo.ao/api/integration/v1"

const (
	limiteRespostaUlemo = 1 << 20  // 1 MiB
	limitePDF           = 10 << 20 // 10 MiB
)

// CredenciaisUlemo são as chaves usadas numa chamada de emissão ou consulta.
type CredenciaisUlemo struct {
	Distribuidor string
	Comerciante  string
	// Ambiente é "production" ou "development" (vira Production/Development no header).
	Ambiente string
}

// RespostaEmissao é o que o Ulemo devolve quando emite um documento.
type RespostaEmissao struct {
	ID           int64
	Numero       string
	EstadoFiscal string
	Ambiente     string
	LinkPDF      string
}

// ItemListagem é um documento da listagem por posto.
type ItemListagem struct {
	ID           int64
	Numero       string
	Tipo         string
	NIFCliente   string
	Valor        float64
	Data         string // dd/MM/yyyy
	EstadoFiscal string
	LinkPDF      string
}

// ErroUlemo classifica uma falha. A classificação decide o que fazer:
//
//   - NaoEnviado: o pedido nunca chegou ao Ulemo (ou foi recusado antes de
//     processar): repetir é seguro;
//   - Configuracao: chaves, licença ou chaves fiscais: repetir só depois de
//     alguém corrigir, por isso com recuo longo;
//   - Validacao: o Ulemo recusou o conteúdo: repetir igual nunca resolve;
//   - Incerto: o pedido pode ter sido processado (tempo esgotado, ligação
//     cortada, 5xx): não se reenvia sem verificar.
type ErroUlemo struct {
	Status       int
	Codigo       string
	Campo        string
	Mensagem     string
	NaoEnviado   bool
	Configuracao bool
	Validacao    bool
	Incerto      bool
}

func (e *ErroUlemo) Error() string {
	if e.Campo != "" {
		return fmt.Sprintf("ulemo: %s (campo %s)", e.Mensagem, e.Campo)
	}
	return "ulemo: " + e.Mensagem
}

// Cliente é a fronteira com o Ulemo. Os testes usam o servidor simulado do contrato.
type Cliente interface {
	// Emitir envia o pedido ao endpoint do tipo (FT/FR: emitir; RC: emitir-recibo; NC: emitir-nota-credito).
	Emitir(ctx context.Context, cred CredenciaisUlemo, tipo string, pedido map[string]any) (RespostaEmissao, error)
	// Listar devolve uma página (0 = mais recente) dos documentos fiscais do posto.
	Listar(ctx context.Context, cred CredenciaisUlemo, posto string, pagina int) ([]ItemListagem, error)
	// BaixarPDF baixa o PDF de um link devolvido pelo Ulemo (só de origem confiável).
	BaixarPDF(ctx context.Context, link string) ([]byte, error)
}

// ClienteHTTP fala com o Ulemo real.
type ClienteHTTP struct {
	BaseURL string
	HTTP    *http.Client
}

// NovoClienteHTTP cria o cliente com a base de ULEMO_BASE_URL (ou a documentada).
func NovoClienteHTTP() *ClienteHTTP {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("ULEMO_BASE_URL")), "/")
	if base == "" {
		base = BaseURLPadrao
	}
	return &ClienteHTTP{BaseURL: base, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

func (c *ClienteHTTP) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 30 * time.Second}
}

func nomeAmbienteHeader(ambiente string) string {
	if ambiente == ambienteProducao {
		return "Production"
	}
	return "Development"
}

func (c *ClienteHTTP) cabecalhos(req *http.Request, cred CredenciaisUlemo) {
	req.Header.Set("API-Key-Distribuidor", cred.Distribuidor)
	req.Header.Set("API-Key-Comerciante", cred.Comerciante)
	req.Header.Set("Environment", nomeAmbienteHeader(cred.Ambiente))
	req.Header.Set("Accept", "application/json")
}

func caminhoEmissao(tipo string) (string, error) {
	switch tipo {
	case TipoFactura, TipoFacturaRecibo:
		return "/documento/emitir", nil
	case TipoRecibo:
		return "/documento/emitir-recibo", nil
	case TipoNotaCredito:
		return "/documento/emitir-nota-credito", nil
	}
	return "", fmt.Errorf("tipo de documento %q não suportado", tipo)
}

type respostaUlemo struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Error   string          `json:"error"`
	Field   string          `json:"field"`
	Code    string          `json:"code"`
	Data    json.RawMessage `json:"data"`
}

// Emitir implementa Cliente.
func (c *ClienteHTTP) Emitir(ctx context.Context, cred CredenciaisUlemo, tipo string, pedido map[string]any) (RespostaEmissao, error) {
	caminho, err := caminhoEmissao(tipo)
	if err != nil {
		return RespostaEmissao{}, &ErroUlemo{Validacao: true, Mensagem: err.Error()}
	}
	corpo, err := json.Marshal(pedido)
	if err != nil {
		return RespostaEmissao{}, &ErroUlemo{Validacao: true, Mensagem: "pedido inválido"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+caminho, bytes.NewReader(corpo))
	if err != nil {
		return RespostaEmissao{}, &ErroUlemo{NaoEnviado: true, Mensagem: "não foi possível montar o pedido"}
	}
	c.cabecalhos(req, cred)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http().Do(req)
	if err != nil {
		return RespostaEmissao{}, classificarFalhaDeRede(err)
	}
	defer resp.Body.Close()
	bruto, _ := io.ReadAll(io.LimitReader(resp.Body, limiteRespostaUlemo))
	var r respostaUlemo
	_ = json.Unmarshal(bruto, &r)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 && r.Success {
		var d struct {
			ID           int64  `json:"id"`
			Numero       string `json:"numero"`
			EstadoFiscal string `json:"estado_fe_Agt"`
			Environment  string `json:"environment"`
			LinkPDFA4    string `json:"link_pdf_A4"`
		}
		if err := json.Unmarshal(r.Data, &d); err != nil || d.ID == 0 || strings.TrimSpace(d.Numero) == "" {
			// Resposta de sucesso sem identificação: o documento pode existir.
			return RespostaEmissao{}, &ErroUlemo{Status: resp.StatusCode, Incerto: true, Mensagem: "resposta de sucesso sem id ou número do documento"}
		}
		return RespostaEmissao{ID: d.ID, Numero: d.Numero, EstadoFiscal: d.EstadoFiscal, Ambiente: d.Environment, LinkPDF: d.LinkPDFA4}, nil
	}
	return RespostaEmissao{}, classificarResposta(resp.StatusCode, r)
}

// Listar implementa Cliente.
func (c *ClienteHTTP) Listar(ctx context.Context, cred CredenciaisUlemo, posto string, pagina int) ([]ItemListagem, error) {
	u := fmt.Sprintf("%s/documento/list-by-estabeleciment-and-group/%s/fiscais/%d", c.BaseURL, url.PathEscape(posto), pagina)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, &ErroUlemo{NaoEnviado: true, Mensagem: "não foi possível montar o pedido"}
	}
	c.cabecalhos(req, cred)
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, classificarFalhaDeRede(err)
	}
	defer resp.Body.Close()
	bruto, _ := io.ReadAll(io.LimitReader(resp.Body, limiteRespostaUlemo))
	var r respostaUlemo
	_ = json.Unmarshal(bruto, &r)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !r.Success {
		e := classificarResposta(resp.StatusCode, r)
		// Numa consulta nada foi alterado: falha de servidor é só indisponibilidade.
		e.Incerto = false
		if !e.Configuracao && !e.Validacao {
			e.NaoEnviado = true
		}
		return nil, e
	}
	var d struct {
		Documentos []struct {
			ID           int64   `json:"id"`
			Numero       string  `json:"numero"`
			Tipo         string  `json:"tipo"`
			Data         string  `json:"data"`
			NIFCliente   string  `json:"nifCliente"`
			ValorTotal   float64 `json:"valorTotal"`
			EstadoFiscal string  `json:"estado_fe_Agt"`
			LinkPDFA4    string  `json:"link_pdf_A4"`
		} `json:"documentos"`
	}
	if err := json.Unmarshal(r.Data, &d); err != nil {
		return nil, &ErroUlemo{NaoEnviado: true, Mensagem: "listagem ilegível"}
	}
	out := make([]ItemListagem, 0, len(d.Documentos))
	for _, x := range d.Documentos {
		out = append(out, ItemListagem{ID: x.ID, Numero: x.Numero, Tipo: x.Tipo, NIFCliente: x.NIFCliente, Valor: x.ValorTotal, Data: x.Data, EstadoFiscal: x.EstadoFiscal, LinkPDF: x.LinkPDFA4})
	}
	return out, nil
}

// linkConfiavel só aceita links do próprio Ulemo (a base configurada, ou https
// em ulemo.ao): o link vem de uma resposta externa e o servidor vai buscá-lo.
func (c *ClienteHTTP) linkConfiavel(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Host == "" {
		return false
	}
	if b, err := url.Parse(c.BaseURL); err == nil && b.Host != "" && strings.EqualFold(u.Host, b.Host) && u.Scheme == b.Scheme {
		return true
	}
	host := strings.ToLower(u.Hostname())
	return u.Scheme == "https" && (host == "ulemo.ao" || strings.HasSuffix(host, ".ulemo.ao"))
}

// BaixarPDF implementa Cliente.
func (c *ClienteHTTP) BaixarPDF(ctx context.Context, link string) ([]byte, error) {
	if !c.linkConfiavel(link) {
		return nil, &ErroUlemo{Validacao: true, Mensagem: "link de PDF fora do domínio do Ulemo"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, &ErroUlemo{NaoEnviado: true, Mensagem: "link de PDF inválido"}
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, classificarFalhaDeRede(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &ErroUlemo{Status: resp.StatusCode, NaoEnviado: true, Mensagem: fmt.Sprintf("o Ulemo devolveu %d ao baixar o PDF", resp.StatusCode)}
	}
	bruto, err := io.ReadAll(io.LimitReader(resp.Body, limitePDF+1))
	if err != nil {
		return nil, &ErroUlemo{NaoEnviado: true, Mensagem: "falha ao ler o PDF"}
	}
	if len(bruto) > limitePDF {
		return nil, &ErroUlemo{Validacao: true, Mensagem: "PDF maior que o limite"}
	}
	if !bytes.HasPrefix(bruto, []byte("%PDF")) {
		return nil, &ErroUlemo{Validacao: true, Mensagem: "o conteúdo baixado não é um PDF"}
	}
	return bruto, nil
}

// classificarFalhaDeRede distingue "não chegou a enviar" (conexão recusada,
// nome não resolvido: repetir é seguro) de "pode ter sido processado" (tempo
// esgotado ou corte depois do envio).
func classificarFalhaDeRede(err error) *ErroUlemo {
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "dial" {
		return &ErroUlemo{NaoEnviado: true, Mensagem: "o Ulemo não respondeu à ligação"}
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return &ErroUlemo{NaoEnviado: true, Mensagem: "não foi possível resolver o endereço do Ulemo"}
	}
	if errors.Is(err, context.Canceled) {
		return &ErroUlemo{Incerto: true, Mensagem: "pedido interrompido"}
	}
	return &ErroUlemo{Incerto: true, Mensagem: "ligação ao Ulemo interrompida depois do envio"}
}

// codigosConfiguracao são os erros da secção 8 da documentação do Ulemo que só
// se resolvem corrigindo chaves, licença ou chaves de facturação eletrónica.
var codigosConfiguracao = []string{
	"API_KEY_INVALIDA", "COMERCIANTE_SUSPENSO", "LICENCA_NAO_ENCONTRADA", "SUBSCRICAO_EXPIRADA",
	"CHAVES_FACTURACAO_ELECTRONICA_NAO_CONFIGURADAS", "CHAVES_FACTURAÇÃO_ELECTRÓNICA_NÃO_CONFIGURADAS", "CHAVES_ASSINATURA_INACTIVAS",
	"HEADER_API_KEY_DISTRIBUIDOR_OBRIGATORIO", "HEADER_API_KEY_COMERCIANTE_OBRIGATORIO",
	"ENVIRONMENT_OR_API_key_NULA",
}

func classificarResposta(status int, r respostaUlemo) *ErroUlemo {
	msg := strings.TrimSpace(r.Error)
	if msg == "" {
		msg = strings.TrimSpace(r.Message)
	}
	if msg == "" {
		msg = fmt.Sprintf("o Ulemo respondeu %d", status)
	}
	e := &ErroUlemo{Status: status, Codigo: r.Code, Campo: r.Field, Mensagem: msg}
	texto := strings.ToUpper(r.Code + " " + msg + " " + r.Field)
	for _, c := range codigosConfiguracao {
		if strings.Contains(texto, strings.ToUpper(c)) {
			e.Configuracao = true
			return e
		}
	}
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		e.Configuracao = true
	case status == http.StatusTooManyRequests:
		e.NaoEnviado = true
	case status >= 500:
		e.Incerto = true
	case status >= 400 || (status >= 200 && status < 300):
		e.Validacao = true
	default:
		e.Incerto = true
	}
	return e
}

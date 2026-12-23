package utils

import (
	"strconv"
	"strings"
)

// Plano 2, Parte 34 — toda cobrança por referência tem o mesmo bloco, seja qual
// for o provedor. Ele vive em payload["referencia"], separado da resposta bruta:
// consultas, webhooks, reconciliação e cancelamento substituem "response", nunca
// este bloco.

// ReferenciaPagamento é o que o pagador precisa para pagar por referência.
type ReferenciaPagamento struct {
	Entidade string `json:"entidade"`
	Numero   string `json:"numero"`
	// ValidoAte é o prazo como o provedor o envia; vazio quando ele não o dá.
	ValidoAte string `json:"valido_ate,omitempty"`
}

// Situações de uma cobrança por referência pendente que ainda não tem o bloco.
const (
	// ReferenciaAGerar: envio assíncrono, a referência chega depois.
	ReferenciaAGerar = "a_gerar"
	// ReferenciaIndisponivel: o provedor respondeu sem entidade ou sem número.
	ReferenciaIndisponivel = "indisponivel"
)

// MetodoEhReferencia aceita "REF" e o código do método no provedor ("REF_...").
func MetodoEhReferencia(metodo string) bool {
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(metodo)), "REF")
}

// ExtrairReferenciaPagamento lê entidade e referência de uma resposta ou
// notificação de provedor. Devolve nil se faltar qualquer um dos dois.
//   - PayPay: entity_id e reference_id na raiz.
//   - AppyPay: bloco reference em responseStatus (criação), na raiz
//     (notificação) ou dentro de payment (consulta).
func ExtrairReferenciaPagamento(resposta map[string]any) *ReferenciaPagamento {
	if r := novaReferencia(resposta["entity_id"], resposta["reference_id"], nil); r != nil {
		return r
	}
	payment, _ := resposta["payment"].(map[string]any)
	blocos := []map[string]any{objeto(resposta, "responseStatus"), resposta, payment}
	if eventos, _ := payment["transactionEvents"].([]any); len(eventos) > 0 {
		ultimo, _ := eventos[len(eventos)-1].(map[string]any)
		blocos = append(blocos, objeto(ultimo, "responseStatus"))
	}
	for _, b := range blocos {
		ref := objeto(b, "reference")
		if r := novaReferencia(ref["entity"], ref["referenceNumber"], ref["dueDate"]); r != nil {
			return r
		}
	}
	return nil
}

// ReferenciaDoPayload lê o bloco já gravado na cobrança.
func ReferenciaDoPayload(payload map[string]any) *ReferenciaPagamento {
	b := objeto(payload, "referencia")
	return novaReferencia(b["entidade"], b["numero"], b["valido_ate"])
}

// AnotarReferencia grava no payload o bloco encontrado na resposta. Só escreve
// em cobranças por referência e nunca apaga um bloco que já lá esteja.
func AnotarReferencia(payload, resposta map[string]any) {
	metodo, _ := payload["payment_method"].(string)
	if !MetodoEhReferencia(metodo) {
		return
	}
	nova := ExtrairReferenciaPagamento(resposta)
	if nova == nil {
		return
	}
	if antiga := ReferenciaDoPayload(payload); antiga != nil && nova.ValidoAte == "" && antiga.Entidade == nova.Entidade && antiga.Numero == nova.Numero {
		nova.ValidoAte = antiga.ValidoAte
	}
	bloco := map[string]any{"entidade": nova.Entidade, "numero": nova.Numero}
	if nova.ValidoAte != "" {
		bloco["valido_ate"] = nova.ValidoAte
	}
	payload["referencia"] = bloco
}

// SituacaoDaReferencia explica por que uma cobrança por referência pendente
// não tem o bloco. Vazio em qualquer outro caso.
func SituacaoDaReferencia(payload map[string]any, pendente bool) string {
	metodo, _ := payload["payment_method"].(string)
	if !pendente || !MetodoEhReferencia(metodo) || ReferenciaDoPayload(payload) != nil {
		return ""
	}
	if async, _ := payload["async"].(bool); async {
		return ReferenciaAGerar
	}
	return ReferenciaIndisponivel
}

func objeto(m map[string]any, chave string) map[string]any {
	o, _ := m[chave].(map[string]any)
	return o
}

func novaReferencia(entidade, numero, validoAte any) *ReferenciaPagamento {
	texto := func(v any) string {
		switch x := v.(type) {
		case string:
			return strings.TrimSpace(x)
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64)
		}
		return ""
	}
	r := &ReferenciaPagamento{Entidade: texto(entidade), Numero: texto(numero), ValidoAte: texto(validoAte)}
	if r.Entidade == "" || r.Numero == "" {
		return nil
	}
	return r
}

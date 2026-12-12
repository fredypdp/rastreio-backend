package facturacao

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Listar devolve os documentos que o escopo enxerga, do mais recente para o mais
// antigo. A academia vê o que é dela (emitido por ela ou pelo Spuri para ela); o
// Spuri vê o que emitiu.
func (s *Servico) Listar(ctx context.Context, esc Escopo, f FiltroDocumentos) (ListaDocumentos, error) {
	if !esc.Valido() {
		return ListaDocumentos{}, ErrNaoEncontrado
	}
	var onde []string
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if esc.Tipo == EmissorSpuri {
		onde = append(onde, "emissor_tipo = 'spuri'")
		if f.CodigoAcademia != "" {
			onde = append(onde, "codigo_academia = "+arg(f.CodigoAcademia))
		}
	} else {
		onde = append(onde, "codigo_academia = "+arg(esc.Codigo))
	}
	if f.Tipo != "" {
		onde = append(onde, "tipo = "+arg(strings.ToUpper(f.Tipo)))
	}
	if f.Estado != "" {
		onde = append(onde, "estado = "+arg(f.Estado))
	}
	if f.BackupEstado != "" {
		onde = append(onde, "backup_estado = "+arg(f.BackupEstado))
	}
	if f.CobrancaID != nil {
		onde = append(onde, "cobranca_id = "+arg(*f.CobrancaID))
	}
	filtro := " WHERE " + strings.Join(onde, " AND ")
	var total int
	if err := s.dbx().GetContext(ctx, &total, `SELECT COUNT(*) FROM facturacao_documentos`+filtro, args...); err != nil {
		return ListaDocumentos{}, err
	}
	limite := f.Limite
	if limite <= 0 || limite > 100 {
		limite = 25
	}
	if f.Deslocamento < 0 {
		f.Deslocamento = 0
	}
	var rows []docRow
	q := `SELECT ` + colunasDoc + ` FROM facturacao_documentos` + filtro + ` ORDER BY criado_em DESC, id DESC LIMIT ` + arg(limite) + ` OFFSET ` + arg(f.Deslocamento)
	if err := s.dbx().SelectContext(ctx, &rows, q, args...); err != nil {
		return ListaDocumentos{}, err
	}
	docs, err := s.enriquecer(ctx, esc, rows)
	if err != nil {
		return ListaDocumentos{}, err
	}
	return ListaDocumentos{Documentos: docs, Total: total}, nil
}

// enriquecer acrescenta o estado do e-mail e o total creditado e aplica o que o
// escopo pode ver: uma academia que lê um documento emitido PELO SPURI vê só o
// resultado (emitido ou "a emitir"), nunca os estados, erros e tentativas da
// emissão do Spuri.
func (s *Servico) enriquecer(ctx context.Context, esc Escopo, rows []docRow) ([]Documento, error) {
	docs := make([]Documento, 0, len(rows))
	if len(rows) == 0 {
		return docs, nil
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID.String())
	}
	envios := map[string][2]string{}
	er, err := s.dbx().QueryContext(ctx, `SELECT documento_id::text, estado, destinatario FROM facturacao_envios_email WHERE documento_id::text = ANY($1)`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	for er.Next() {
		var id, estado, dest string
		if err := er.Scan(&id, &estado, &dest); err != nil {
			er.Close()
			return nil, err
		}
		envios[id] = [2]string{estado, dest}
	}
	er.Close()
	creditos := map[string]float64{}
	cr, err := s.dbx().QueryContext(ctx, `SELECT documento_origem_id::text, SUM(valor) FROM facturacao_documentos
		WHERE tipo = 'NC' AND estado <> 'falhou' AND documento_origem_id::text = ANY($1) GROUP BY 1`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	for cr.Next() {
		var id string
		var v float64
		if err := cr.Scan(&id, &v); err != nil {
			cr.Close()
			return nil, err
		}
		creditos[id] = v
	}
	cr.Close()
	for _, r := range rows {
		d := r.visao()
		if e, ok := envios[r.ID.String()]; ok {
			d.EmailEstado, d.EmailDestinatario = e[0], mascararEmail(e[1])
		}
		d.TotalCreditado = creditos[r.ID.String()]
		if esc.Tipo == EmissorAcademia && r.EmissorTipo == EmissorSpuri {
			d = vistaDeDocumentoAlheio(d)
		}
		docs = append(docs, d)
	}
	return docs, nil
}

// mascararEmail esconde parte do endereço: j***@dominio.ao.
func mascararEmail(e string) string {
	i := strings.Index(e, "@")
	if i <= 1 {
		return e
	}
	return e[:1] + "***" + e[i:]
}

// ObterDocumento devolve um documento visível ao escopo.
func (s *Servico) ObterDocumento(ctx context.Context, esc Escopo, id uuid.UUID) (Documento, error) {
	r, err := s.docNoEscopo(ctx, esc, id)
	if err != nil {
		return Documento{}, err
	}
	docs, err := s.enriquecer(ctx, esc, []docRow{r})
	if err != nil {
		return Documento{}, err
	}
	return docs[0], nil
}

// PDFDoDocumento devolve o PDF de um documento visível ao escopo.
func (s *Servico) PDFDoDocumento(ctx context.Context, esc Escopo, id uuid.UUID) ([]byte, string, error) {
	r, err := s.docNoEscopo(ctx, esc, id)
	if err != nil {
		return nil, "", err
	}
	pdf, err := s.pdfDoDocumento(ctx, r)
	if err != nil {
		return nil, "", err
	}
	return pdf, nomeDeArquivo(r), nil
}

// ─── Visão do pagador ──────────────────────────────────────────────────────

// Leitor é quem consulta o recibo de um pagamento.
type Leitor struct {
	Tipo            string // estudante | academia | admin
	CodigoAcademia  string // academia (dona da cobrança ou que paga o Spuri)
	CodigoEstudante string // o estudante (ou o educando, vendo pelo encarregado)
}

// pertence diz se a cobrança é do leitor. Quem não é dono recebe "não
// encontrado" (não revela a existência).
func (l Leitor) pertence(c cobrancaRow) bool {
	switch l.Tipo {
	case "admin":
		return true
	case "estudante":
		return l.CodigoEstudante != "" && c.Contexto == "academia" && c.str("codigo_estudante") == l.CodigoEstudante
	case "academia":
		return l.CodigoAcademia != "" && c.academiaDoDocumento() == l.CodigoAcademia
	}
	return false
}

func (s *Servico) comprovativoDaCobranca(ctx context.Context, cobrancaID uuid.UUID, l Leitor) (*docRow, error) {
	c, err := s.carregarCobranca(ctx, cobrancaID)
	if err != nil || !l.pertence(c) {
		return nil, ErrNaoEncontrado
	}
	var r docRow
	err = s.dbx().GetContext(ctx, &r, `SELECT `+colunasDoc+` FROM facturacao_documentos WHERE cobranca_id = $1 AND tipo IN ('FR', 'RC')`, cobrancaID)
	if err != nil {
		return nil, nil // ainda não existe
	}
	return &r, nil
}

func reciboDe(r *docRow) ReciboDoPagamento {
	if r == nil {
		return ReciboDoPagamento{Estado: "indisponivel"}
	}
	out := ReciboDoPagamento{Tipo: r.Tipo}
	switch r.Estado {
	case EstadoEmitido:
		id := r.ID
		t := r.EmitidoEm.Time
		out.Disponivel, out.ID, out.Numero, out.Estado, out.EmitidoEm = true, &id, r.Numero.String, "emitido", &t
		out.Emissor = r.EmissorTipo
	case EstadoPendente, EstadoEmitindo, EstadoIncerto:
		out.Estado = "em_processamento"
	default:
		out.Estado = "indisponivel" // sem detalhes internos para quem paga
	}
	return out
}

// ReciboDaCobranca devolve o estado do recibo de um pagamento para quem o fez.
func (s *Servico) ReciboDaCobranca(ctx context.Context, cobrancaID uuid.UUID, l Leitor) (ReciboDoPagamento, error) {
	r, err := s.comprovativoDaCobranca(ctx, cobrancaID, l)
	if err != nil {
		return ReciboDoPagamento{}, err
	}
	return reciboDe(r), nil
}

// RecibosDasCobrancas é a consulta em lote (até 50) para as listas de pagamento.
// Cobrança que não é do leitor fica de fora.
func (s *Servico) RecibosDasCobrancas(ctx context.Context, ids []uuid.UUID, l Leitor) (map[string]ReciboDoPagamento, error) {
	if len(ids) > 50 {
		return nil, fmt.Errorf("no máximo 50 cobranças por consulta")
	}
	out := make(map[string]ReciboDoPagamento, len(ids))
	for _, id := range ids {
		r, err := s.comprovativoDaCobranca(ctx, id, l)
		if err != nil {
			continue
		}
		out[id.String()] = reciboDe(r)
	}
	return out, nil
}

// PDFDaCobranca devolve o PDF do recibo de um pagamento.
func (s *Servico) PDFDaCobranca(ctx context.Context, cobrancaID uuid.UUID, l Leitor) ([]byte, string, error) {
	r, err := s.comprovativoDaCobranca(ctx, cobrancaID, l)
	if err != nil {
		return nil, "", err
	}
	if r == nil || r.Estado != EstadoEmitido {
		return nil, "", ErrNaoEncontrado
	}
	pdf, err := s.pdfDoDocumento(ctx, *r)
	if err != nil {
		return nil, "", err
	}
	return pdf, nomeDeArquivo(*r), nil
}

// vistaDeDocumentoAlheio reduz um documento emitido por OUTRO emissor ao que o
// cliente precisa: o resultado e o estado do e-mail dele, sem detalhes internos
// da emissão nem da cópia de segurança.
func vistaDeDocumentoAlheio(d Documento) Documento {
	if d.Estado != EstadoEmitido {
		d.Estado = EstadoPendente
	}
	d.UltimoErro, d.Tentativas, d.ProximaTentativa = "", 0, nil
	// O e-mail é DELE (o pagador): saber que o recibo não foi enviado por falta de e-mail verificado é útil.
	d.BackupEstado = BackupNaoAplicavel
	d.ReferenciaInterna, d.Ambiente = "", ""
	return d
}

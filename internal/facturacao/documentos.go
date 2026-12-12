package facturacao

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"spuri/internal/db"
)

// luanda é o fuso das datas do plano (UTC+1, sem horário de verão).
var luanda = time.FixedZone("WAT", 3600)

var auditSistema = db.AuditContext{UserID: "sistema:facturacao", UserType: "sistema", IP: "facturacao"}

type docRow struct {
	ID                uuid.UUID       `db:"id"`
	EmissorTipo       string          `db:"emissor_tipo"`
	CodigoAcademia    string          `db:"codigo_academia"`
	Tipo              string          `db:"tipo"`
	Origem            string          `db:"origem"`
	CobrancaID        uuid.NullUUID   `db:"cobranca_id"`
	DocumentoOrigemID uuid.NullUUID   `db:"documento_origem_id"`
	Estado            string          `db:"estado"`
	Referencia        string          `db:"referencia_interna"`
	Valor             float64         `db:"valor"`
	Pedido            json.RawMessage `db:"pedido"`
	Pagador           json.RawMessage `db:"pagador"`
	ClienteNome       string          `db:"cliente_nome"`
	ClienteNIF        string          `db:"cliente_nif"`
	Descricao         string          `db:"descricao"`
	MotivoNC          sql.NullString  `db:"motivo_nc"`
	CausaNC           sql.NullString  `db:"causa_nc"`
	UlemoID           sql.NullInt64   `db:"ulemo_id"`
	Numero            sql.NullString  `db:"numero"`
	EstadoFiscal      sql.NullString  `db:"estado_fiscal"`
	Ambiente          sql.NullString  `db:"ambiente"`
	LinkPDF           sql.NullString  `db:"link_pdf"`
	EmitidoEm         sql.NullTime    `db:"emitido_em"`
	Tentativas        int             `db:"tentativas"`
	ProximaTentativa  sql.NullTime    `db:"proxima_tentativa"`
	UltimaTentativaEm sql.NullTime    `db:"ultima_tentativa_em"`
	UltimoErro        sql.NullString  `db:"ultimo_erro"`
	BackupEstado      string          `db:"backup_estado"`
	BackupCaminho     sql.NullString  `db:"backup_caminho"`
	BackupHash        sql.NullString  `db:"backup_hash"`
	BackupTentativas  int             `db:"backup_tentativas"`
	BackupProxima     sql.NullTime    `db:"backup_proxima"`
	BackupErro        sql.NullString  `db:"backup_erro"`
	CriadoEm          time.Time       `db:"criado_em"`
}

const colunasDoc = `id, emissor_tipo, codigo_academia, tipo, origem, cobranca_id, documento_origem_id, estado, referencia_interna, valor,
	pedido, pagador, cliente_nome, cliente_nif, descricao, motivo_nc, causa_nc, ulemo_id, numero, estado_fiscal, ambiente, link_pdf,
	emitido_em, tentativas, proxima_tentativa, ultima_tentativa_em, ultimo_erro, backup_estado, backup_caminho, backup_hash,
	backup_tentativas, backup_proxima, backup_erro, criado_em`

func (r docRow) escopoEmissor() Escopo {
	if r.EmissorTipo == EmissorSpuri {
		return Escopo{Tipo: EmissorSpuri}
	}
	return Escopo{Tipo: EmissorAcademia, Codigo: r.CodigoAcademia}
}

func (r docRow) visao() Documento {
	d := Documento{
		ID: r.ID, EmissorTipo: r.EmissorTipo, CodigoAcademia: r.CodigoAcademia, Tipo: r.Tipo, Origem: r.Origem, Estado: r.Estado,
		ReferenciaInterna: r.Referencia, Valor: r.Valor, ClienteNome: r.ClienteNome, ClienteNIF: r.ClienteNIF, Descricao: r.Descricao,
		MotivoNC: r.MotivoNC.String, CausaNC: r.CausaNC.String, Numero: r.Numero.String, EstadoFiscal: r.EstadoFiscal.String,
		Ambiente: r.Ambiente.String, Tentativas: r.Tentativas, UltimoErro: r.UltimoErro.String, BackupEstado: r.BackupEstado, CriadoEm: r.CriadoEm,
	}
	if r.CobrancaID.Valid {
		id := r.CobrancaID.UUID
		d.CobrancaID = &id
	}
	if r.DocumentoOrigemID.Valid {
		id := r.DocumentoOrigemID.UUID
		d.DocumentoOrigemID = &id
	}
	if r.EmitidoEm.Valid {
		t := r.EmitidoEm.Time
		d.EmitidoEm = &t
	}
	if r.ProximaTentativa.Valid && (r.Estado == EstadoPendente || r.Estado == EstadoIncerto) {
		t := r.ProximaTentativa.Time
		d.ProximaTentativa = &t
	}
	return d
}

func (s *Servico) carregarDoc(ctx context.Context, id uuid.UUID) (docRow, error) {
	var r docRow
	err := s.dbx().GetContext(ctx, &r, `SELECT `+colunasDoc+` FROM facturacao_documentos WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNaoEncontrado
	}
	return r, err
}

// docNoEscopo carrega o documento SÓ se o escopo o enxerga: a academia vê o que
// é dela (emitido por ela ou pelo Spuri para ela); o Spuri vê o que emitiu. Fora
// disso o documento "não existe" (não revela a existência).
func (s *Servico) docNoEscopo(ctx context.Context, esc Escopo, id uuid.UUID) (docRow, error) {
	r, err := s.carregarDoc(ctx, id)
	if err != nil {
		return r, err
	}
	if !escopoEnxerga(esc, r) {
		return docRow{}, ErrNaoEncontrado
	}
	return r, nil
}

func escopoEnxerga(esc Escopo, r docRow) bool {
	switch esc.Tipo {
	case EmissorSpuri:
		return r.EmissorTipo == EmissorSpuri
	case EmissorAcademia:
		return r.CodigoAcademia == esc.Codigo
	}
	return false
}

// escopoEmite diz se o escopo é o EMISSOR do documento (pode agir sobre ele).
func escopoEmite(esc Escopo, r docRow) bool {
	return esc.Valido() && esc.Tipo == r.EmissorTipo && (esc.Tipo == EmissorSpuri || esc.Codigo == r.CodigoAcademia)
}

func refInterna(tipo string, id uuid.UUID) string {
	return "SP-" + tipo + "-" + strings.ToUpper(strings.ReplaceAll(id.String(), "-", "")[:16])
}

func saneamentoErro(msg string) string {
	msg = strings.TrimSpace(msg)
	if len(msg) > 500 {
		msg = msg[:500]
	}
	return msg
}

// ─── Registro do documento de um pagamento confirmado ──────────────────────

// RegistrarPagamento cria (uma só vez) o comprovativo da cobrança paga: FR, ou
// RC se a cobrança já tem uma factura. É chamado pelo gancho de pagamento
// confirmado e é idempotente (índice único por cobrança). Nunca deve fazer o
// pagamento falhar: o chamador só regista o erro.
//
// Não cria nada quando: a cobrança não está paga, foi paga em duplicidade ou com
// valor divergente, ou a academia emissora está sem o módulo Facturação.
func (s *Servico) RegistrarPagamento(ctx context.Context, cobrancaID uuid.UUID) error {
	cob, err := s.carregarCobranca(ctx, cobrancaID)
	if err != nil {
		return err
	}
	if !cob.paga() || cob.bool("pago_em_duplicidade") || cob.bool("pagamento_divergente") {
		return nil
	}
	dados, err := s.dadosDoDocumento(ctx, cob)
	if err != nil {
		if errors.Is(err, ErrCobrancaInvalida) {
			return nil // contexto sem emissor (não é cobrança de academia nem do Spuri)
		}
		return err
	}
	if dados.Escopo.Tipo == EmissorAcademia {
		ativo, err := s.ModuloAtivo(ctx, dados.Escopo.Codigo)
		if err != nil {
			return err
		}
		if !ativo {
			return ErrModuloInativo // sem recibo retroativo ao reativar (plano)
		}
	}
	emissor, err := s.carregarEmissor(ctx, dados.Escopo)
	if err != nil {
		return err
	}
	estado := EstadoSemCredenciais
	if emissor.credenciaisValidas() {
		estado = EstadoPendente
	}
	fiscal := FiscalPadrao(dados.Escopo.Tipo)
	estab, idUtil := "SEDE", int64(0)
	if emissor != nil {
		fiscal, estab, idUtil = emissor.fiscal(), emissor.Estabelecimento, emissor.IDUtilizador
	}

	var novo uuid.UUID
	err = s.client.ComAuditoria(ctx, auditSistema, func(tx *sqlx.Tx, aud *db.Auditor) error {
		novo = uuid.Nil
		var existente int
		if err := tx.GetContext(ctx, &existente, `SELECT COUNT(*) FROM facturacao_documentos WHERE cobranca_id = $1 AND tipo IN ('FR', 'RC')`, cobrancaID); err != nil {
			return err
		}
		if existente > 0 {
			return nil
		}
		tipo := TipoFacturaRecibo
		var origem uuid.NullUUID
		var numeroOrigem string
		var ft struct {
			ID     uuid.UUID      `db:"id"`
			Numero sql.NullString `db:"numero"`
			Estado string         `db:"estado"`
		}
		err := tx.GetContext(ctx, &ft, `SELECT id, numero, estado FROM facturacao_documentos WHERE cobranca_id = $1 AND tipo = 'FT'`, cobrancaID)
		switch {
		case err == nil:
			tipo = TipoRecibo
			origem = uuid.NullUUID{UUID: ft.ID, Valid: true}
			numeroOrigem = ft.Numero.String
			if numeroOrigem == "" {
				numeroOrigem = "A-DEFINIR" // substituído pelo número real na emissão
			}
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}
		id := uuid.New()
		ref := refInterna(tipo, id)
		pedido, err := MontarPedido(ParamsPedido{
			Tipo: tipo, Estabelecimento: estab, IDUtilizador: idUtil, Referencia: ref, Obs: dados.Descricao, Total: dados.Valor,
			Cliente: dados.Cliente, Artigos: dados.Artigos, Fiscal: fiscal, ValorDinheiro: dados.Dinheiro, ValorBanco: dados.Banco, NumeroOrigem: numeroOrigem,
		})
		if err != nil {
			return err
		}
		pedidoJSON, _ := json.Marshal(pedido)
		pagadorJSON, _ := json.Marshal(dados.Pagador)
		criadoPor, _ := json.Marshal(map[string]any{"tipo": "sistema", "id": "sistema:facturacao"})
		var proxima any
		if estado == EstadoPendente {
			proxima = s.agora()
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO facturacao_documentos (id, emissor_tipo, codigo_academia, tipo, origem, cobranca_id, documento_origem_id, estado, referencia_interna,
				valor, pedido, pagador, cliente_nome, cliente_nif, descricao, proxima_tentativa, criado_por)
			VALUES ($1, $2, $3, $4, 'pagamento', $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
			ON CONFLICT DO NOTHING`,
			id, dados.Escopo.Tipo, dados.Academia, tipo, cobrancaID, origem, estado, ref, dados.Valor, pedidoJSON, pagadorJSON,
			dados.Cliente.Nome, dados.Cliente.NIF, dados.Descricao, proxima, criadoPor)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		novo = id
		academiaID, _ := s.academiaUUIDTx(ctx, tx, dados.Academia)
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeDocumento, EntidadeID: id.String(), AcademiaID: academiaID, Acao: "FacturacaoDocumentoRegistrado",
			Depois: map[string]any{"tipo": tipo, "origem": OrigemPagamento, "cobranca_id": cobrancaID.String(), "valor": dados.Valor, "estado": estado, "emissor": dados.Escopo.Tipo},
		})
	})
	if err != nil {
		return err
	}
	if novo != uuid.Nil && estado == EstadoPendente {
		s.agendar(TarefaEmitir, novo, s.agora())
	}
	return nil
}

func (s *Servico) academiaUUIDTx(ctx context.Context, tx *sqlx.Tx, codigo string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id::text FROM projection_academias WHERE codigo_academia = $1`, codigo).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// ─── Factura, reemissão e nota de crédito (por ação do emissor) ────────────

// EmitirFactura emite uma factura (FT) de uma cobrança em aberto do emissor.
func (s *Servico) EmitirFactura(ctx context.Context, esc Escopo, cobrancaID uuid.UUID, dataVencimento string, audit db.AuditContext, ator *db.AtorAuditoria) (Documento, error) {
	if !esc.Valido() {
		return Documento{}, ErrNaoEncontrado
	}
	emissor, err := s.carregarEmissor(ctx, esc)
	if err != nil {
		return Documento{}, err
	}
	if !emissor.credenciaisValidas() {
		return Documento{}, ErrSemCredenciais
	}
	cob, err := s.carregarCobranca(ctx, cobrancaID)
	if err != nil {
		return Documento{}, ErrNaoEncontrado
	}
	if !cob.doEmissor(esc) {
		return Documento{}, ErrNaoEncontrado
	}
	if cob.paga() || cob.fechada() {
		return Documento{}, fmt.Errorf("%w: só uma cobrança em aberto recebe factura (uma paga recebe o comprovativo automático)", ErrCobrancaInvalida)
	}
	venc := s.agora().In(luanda).AddDate(0, 0, 30).Format("2006-01-02")
	if v := strings.TrimSpace(dataVencimento); v != "" {
		d, err := time.ParseInLocation("2006-01-02", v, luanda)
		if err != nil || d.Before(s.agora().In(luanda).Truncate(24*time.Hour).AddDate(0, 0, -1)) {
			return Documento{}, fmt.Errorf("%w: data_vencimento deve ser AAAA-MM-DD e não pode estar no passado", ErrCobrancaInvalida)
		}
		venc = v
	}
	dados, err := s.dadosDoDocumento(ctx, cob)
	if err != nil {
		return Documento{}, err
	}
	var existente docRow
	if err := s.dbx().GetContext(ctx, &existente, `SELECT `+colunasDoc+` FROM facturacao_documentos WHERE cobranca_id = $1 AND tipo = 'FT'`, cobrancaID); err == nil {
		return Documento{}, fmt.Errorf("%w: a cobrança já tem uma factura (%s)", ErrEstadoInvalido, existente.Estado)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return Documento{}, err
	}
	id := uuid.New()
	ref := refInterna(TipoFactura, id)
	pedido, err := MontarPedido(ParamsPedido{
		Tipo: TipoFactura, Estabelecimento: emissor.Estabelecimento, IDUtilizador: emissor.IDUtilizador, Referencia: ref, Obs: dados.Descricao,
		Total: dados.Valor, Cliente: dados.Cliente, Artigos: dados.Artigos, Fiscal: emissor.fiscal(), DataVencimento: venc,
	})
	if err != nil {
		return Documento{}, err
	}
	pedidoJSON, _ := json.Marshal(pedido)
	pagadorJSON, _ := json.Marshal(dados.Pagador)
	criadoPor, _ := json.Marshal(map[string]any{"tipo": audit.UserType, "id": audit.UserID, "executor": ator})
	academiaID, _ := s.academiaUUID(ctx, dados.Academia)
	err = s.client.ComAuditoriaComAtor(ctx, audit, ator, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO facturacao_documentos (id, emissor_tipo, codigo_academia, tipo, origem, cobranca_id, estado, referencia_interna,
				valor, pedido, pagador, cliente_nome, cliente_nif, descricao, proxima_tentativa, criado_por)
			VALUES ($1, $2, $3, 'FT', 'acao', $4, 'pendente', $5, $6, $7, $8, $9, $10, $11, CURRENT_TIMESTAMP, $12)`,
			id, esc.Tipo, dados.Academia, cobrancaID, ref, dados.Valor, pedidoJSON, pagadorJSON, dados.Cliente.Nome, dados.Cliente.NIF, dados.Descricao, criadoPor); err != nil {
			var pe *pq.Error
			if errors.As(err, &pe) && pe.Code == "23505" {
				return fmt.Errorf("%w: a cobrança já tem uma factura", ErrEstadoInvalido)
			}
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeDocumento, EntidadeID: id.String(), AcademiaID: academiaID, Acao: "FacturacaoFacturaSolicitada",
			Depois: map[string]any{"tipo": TipoFactura, "cobranca_id": cobrancaID.String(), "valor": dados.Valor, "data_vencimento": venc},
		})
	})
	if err != nil {
		return Documento{}, err
	}
	return s.emitirAgora(ctx, id)
}

// ReemitirDocumento emite agora um documento que esperava credenciais (modo
// manual) ou que foi recusado de forma definitiva depois de corrigido.
func (s *Servico) ReemitirDocumento(ctx context.Context, esc Escopo, id uuid.UUID, audit db.AuditContext, ator *db.AtorAuditoria) (Documento, error) {
	r, err := s.docNoEscopo(ctx, esc, id)
	if err != nil {
		return Documento{}, err
	}
	if !escopoEmite(esc, r) {
		return Documento{}, ErrNaoEncontrado
	}
	if r.Estado == EstadoIncerto {
		// Antes de reenviar, descobrir se o Ulemo chegou a emitir.
		if err := s.verificarIncerto(ctx, id); err != nil {
			return Documento{}, err
		}
		r, err = s.carregarDoc(ctx, id)
		if err != nil {
			return Documento{}, err
		}
		if r.Estado != EstadoPendente {
			return r.visao(), fmt.Errorf("%w: não foi possível confirmar no Ulemo se o documento já foi emitido; confira no painel do Ulemo", ErrEstadoInvalido)
		}
	}
	if r.Estado != EstadoSemCredenciais && r.Estado != EstadoFalhou && r.Estado != EstadoPendente {
		return Documento{}, ErrEstadoInvalido
	}
	emissor, err := s.carregarEmissor(ctx, esc)
	if err != nil {
		return Documento{}, err
	}
	if !emissor.credenciaisValidas() {
		return Documento{}, ErrSemCredenciais
	}
	academiaID, _ := s.academiaUUID(ctx, r.CodigoAcademia)
	err = s.client.ComAuditoriaComAtor(ctx, audit, ator, func(tx *sqlx.Tx, aud *db.Auditor) error {
		res, err := tx.ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'pendente', tentativas = 0, ultimo_erro = NULL,
			proxima_tentativa = CURRENT_TIMESTAMP, atualizado_em = CURRENT_TIMESTAMP
			WHERE id = $1 AND estado IN ('sem_credenciais', 'falhou', 'pendente')`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrEstadoInvalido
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeDocumento, EntidadeID: id.String(), AcademiaID: academiaID, Acao: "FacturacaoEmissaoSolicitada",
			Antes: map[string]any{"estado": r.Estado}, Depois: map[string]any{"estado": EstadoPendente},
		})
	})
	if err != nil {
		return Documento{}, err
	}
	return s.emitirAgora(ctx, id)
}

// EmitirNotaCredito emite uma nota de crédito sobre um documento emitido (FT ou
// FR). A soma das notas nunca passa do valor do original, mesmo com pedidos
// simultâneos (o original fica travado durante a verificação).
func (s *Servico) EmitirNotaCredito(ctx context.Context, esc Escopo, origemID uuid.UUID, valor float64, motivo, causa string, audit db.AuditContext, ator *db.AtorAuditoria) (Documento, error) {
	motivo = strings.ToUpper(strings.TrimSpace(motivo))
	causa = strings.TrimSpace(causa)
	if motivo != MotivoAnulacao && motivo != MotivoRectificacao {
		return Documento{}, fmt.Errorf("%w: motivo deve ser ANL ou RTF", ErrNotaCreditoInvalida)
	}
	if causa == "" || len([]rune(causa)) > maxCausaNotaCredito {
		return Documento{}, fmt.Errorf("%w: a causa é obrigatória e tem no máximo %d caracteres", ErrNotaCreditoInvalida, maxCausaNotaCredito)
	}
	if valor <= 0 || valor != arred(valor) {
		return Documento{}, fmt.Errorf("%w: valor inválido (maior que zero, no máximo 2 casas)", ErrNotaCreditoInvalida)
	}
	origem, err := s.docNoEscopo(ctx, esc, origemID)
	if err != nil {
		return Documento{}, err
	}
	if !escopoEmite(esc, origem) {
		return Documento{}, ErrNaoEncontrado
	}
	emissor, err := s.carregarEmissor(ctx, esc)
	if err != nil {
		return Documento{}, err
	}
	if !emissor.credenciaisValidas() {
		return Documento{}, ErrSemCredenciais
	}
	id := uuid.New()
	ref := refInterna(TipoNotaCredito, id)
	academiaID, _ := s.academiaUUID(ctx, origem.CodigoAcademia)
	criadoPor, _ := json.Marshal(map[string]any{"tipo": audit.UserType, "id": audit.UserID, "executor": ator})
	err = s.client.ComAuditoriaComAtor(ctx, audit, ator, func(tx *sqlx.Tx, aud *db.Auditor) error {
		var o docRow
		if err := tx.GetContext(ctx, &o, `SELECT `+colunasDoc+` FROM facturacao_documentos WHERE id = $1 FOR UPDATE`, origemID); err != nil {
			return err
		}
		if (o.Tipo != TipoFactura && o.Tipo != TipoFacturaRecibo) || o.Estado != EstadoEmitido {
			return fmt.Errorf("%w: só uma factura ou factura/recibo já emitida recebe nota de crédito", ErrNotaCreditoInvalida)
		}
		var creditado float64
		if err := tx.GetContext(ctx, &creditado, `SELECT COALESCE(SUM(valor), 0) FROM facturacao_documentos WHERE documento_origem_id = $1 AND tipo = 'NC' AND estado <> 'falhou'`, origemID); err != nil {
			return err
		}
		if arred(creditado+valor) > arred(o.Valor) {
			return fmt.Errorf("%w (original %.2f, já creditado %.2f)", ErrValorNotaCredito, o.Valor, creditado)
		}
		fiscal := emissor.fiscal()
		artigo := Artigo{Nome: "Crédito: " + o.Descricao, Codigo: "CREDITO", Categoria: "Créditos", Valor: valor, Qtd: 1}
		pedido, err := MontarPedido(ParamsPedido{
			Tipo: TipoNotaCredito, Estabelecimento: emissor.Estabelecimento, IDUtilizador: emissor.IDUtilizador, Referencia: ref,
			Obs: "Nota de crédito de " + o.Numero.String, Total: valor, Cliente: ClientePedido{NIF: o.ClienteNIF}, Artigos: []Artigo{artigo},
			Fiscal: fiscal, NumeroOrigem: o.Numero.String, Motivo: motivo, Causa: causa,
		})
		if err != nil {
			return err
		}
		pedidoJSON, _ := json.Marshal(pedido)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO facturacao_documentos (id, emissor_tipo, codigo_academia, tipo, origem, cobranca_id, documento_origem_id, estado, referencia_interna,
				valor, pedido, pagador, cliente_nome, cliente_nif, descricao, motivo_nc, causa_nc, proxima_tentativa, criado_por)
			VALUES ($1, $2, $3, 'NC', 'acao', $4, $5, 'pendente', $6, $7, $8, $9, $10, $11, $12, $13, $14, CURRENT_TIMESTAMP, $15)`,
			id, o.EmissorTipo, o.CodigoAcademia, o.CobrancaID, o.ID, ref, valor, pedidoJSON, o.Pagador, o.ClienteNome, o.ClienteNIF,
			TruncarTexto("Nota de crédito: "+o.Descricao, 255), motivo, TruncarTexto(causa, maxCausaNotaCredito), criadoPor); err != nil {
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeDocumento, EntidadeID: id.String(), AcademiaID: academiaID, Acao: "FacturacaoNotaCreditoSolicitada",
			Depois: map[string]any{"documento_origem_id": origemID.String(), "valor": valor, "motivo": motivo}, Motivo: causa,
		})
	})
	if err != nil {
		return Documento{}, err
	}
	return s.emitirAgora(ctx, id)
}

// ─── Emissão ───────────────────────────────────────────────────────────────

// emitirAgora tenta emitir já e devolve o documento no estado em que ficou.
func (s *Servico) emitirAgora(ctx context.Context, id uuid.UUID) (Documento, error) {
	d, err := s.tentarEmissao(ctx, id)
	if err != nil {
		return d, err
	}
	return d, nil
}

// tentarEmissao faz UMA tentativa de emissão e atualiza o estado. Seguro sob
// concorrência: a reivindicação (pendente → emitindo) é atómica no banco, então
// só uma tentativa corre por vez e nunca duas emitem o mesmo documento.
func (s *Servico) tentarEmissao(ctx context.Context, id uuid.UUID) (Documento, error) {
	r, err := s.carregarDoc(ctx, id)
	if err != nil {
		return Documento{}, err
	}
	if r.Estado != EstadoPendente {
		return r.visao(), nil
	}
	emissor, err := s.carregarEmissor(ctx, r.escopoEmissor())
	if err != nil {
		return Documento{}, err
	}
	if !emissor.credenciaisValidas() {
		_, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'sem_credenciais', proxima_tentativa = NULL, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1 AND estado = 'pendente'`, id)
		if err != nil {
			return Documento{}, err
		}
		return s.obter(ctx, id)
	}
	cred, err := s.credenciaisDoEmissor(emissor)
	if err != nil {
		return Documento{}, err
	}
	pedido, adiar, err := s.pedidoParaEnvio(ctx, r)
	if err != nil {
		_ = s.registrarFalha(ctx, id, &ErroUlemo{Validacao: true, Mensagem: err.Error()}, r.Tentativas)
		return s.obter(ctx, id)
	}
	if adiar {
		// A factura de origem ainda não foi emitida: esperar sem gastar tentativa.
		quando := s.agora().Add(5 * time.Minute)
		_, _ = s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET proxima_tentativa = $2, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1 AND estado = 'pendente'`, id, quando)
		s.agendar(TarefaEmitir, id, quando)
		return s.obter(ctx, id)
	}
	var tentativas int
	err = s.dbx().GetContext(ctx, &tentativas, `UPDATE facturacao_documentos SET estado = 'emitindo', tentativas = tentativas + 1,
		ultima_tentativa_em = CURRENT_TIMESTAMP, proxima_tentativa = NULL, atualizado_em = CURRENT_TIMESTAMP
		WHERE id = $1 AND estado = 'pendente' RETURNING tentativas`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return s.obter(ctx, id) // outra tentativa já reivindicou
	}
	if err != nil {
		return Documento{}, err
	}
	resp, errU := s.ulemo.Emitir(ctx, cred, r.Tipo, pedido)
	if errU != nil {
		var eu *ErroUlemo
		if !errors.As(errU, &eu) {
			eu = &ErroUlemo{Incerto: true, Mensagem: errU.Error()}
		}
		return s.obterAposFalha(ctx, id, eu, tentativas)
	}
	return s.concluirEmissao(ctx, r, resp, cred.Ambiente)
}

func (s *Servico) obter(ctx context.Context, id uuid.UUID) (Documento, error) {
	r, err := s.carregarDoc(ctx, id)
	if err != nil {
		return Documento{}, err
	}
	return r.visao(), nil
}

func (s *Servico) obterAposFalha(ctx context.Context, id uuid.UUID, eu *ErroUlemo, tentativas int) (Documento, error) {
	_ = s.registrarFalha(ctx, id, eu, tentativas)
	return s.obter(ctx, id)
}

// registrarFalha aplica a política de cada tipo de falha (ver ErroUlemo).
func (s *Servico) registrarFalha(ctx context.Context, id uuid.UUID, eu *ErroUlemo, tentativas int) error {
	msg := saneamentoErro(eu.Mensagem)
	agora := s.agora()
	switch {
	case eu.Incerto:
		quando := agora.Add(2 * time.Minute)
		_, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'incerto', ultimo_erro = $2, proxima_tentativa = $3, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1`, id, msg, quando)
		s.agendar(TarefaVerificar, id, quando)
		return err
	case eu.Validacao:
		_, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'falhou', ultimo_erro = $2, proxima_tentativa = NULL, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1`, id, msg)
		return err
	default: // não enviado ou configuração: tentar de novo com recuo, até o teto
		if tentativas >= maxTentativas {
			_, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'falhou', ultimo_erro = $2, proxima_tentativa = NULL, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1`, id, msg)
			return err
		}
		quando := agora.Add(recuo(tentativas, eu.Configuracao))
		_, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'pendente', ultimo_erro = $2, proxima_tentativa = $3, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1`, id, msg, quando)
		s.agendar(TarefaEmitir, id, quando)
		return err
	}
}

// pedidoParaEnvio devolve o pedido congelado; no recibo, põe o número real da
// factura de origem. adiar=true quando a origem ainda não foi emitida.
func (s *Servico) pedidoParaEnvio(ctx context.Context, r docRow) (map[string]any, bool, error) {
	var pedido map[string]any
	if err := json.Unmarshal(r.Pedido, &pedido); err != nil {
		return nil, false, fmt.Errorf("pedido guardado ilegível")
	}
	if r.Tipo != TipoRecibo {
		return pedido, false, nil
	}
	if !r.DocumentoOrigemID.Valid {
		return nil, false, fmt.Errorf("recibo sem factura de origem")
	}
	o, err := s.carregarDoc(ctx, r.DocumentoOrigemID.UUID)
	if err != nil {
		return nil, false, err
	}
	switch o.Estado {
	case EstadoEmitido:
		if info, ok := pedido["infoDocument"].(map[string]any); ok {
			info["numeroDocOrigem"] = o.Numero.String
		}
		return pedido, false, nil
	case EstadoFalhou:
		return nil, false, fmt.Errorf("a factura de origem não foi emitida")
	}
	return pedido, true, nil
}

func (s *Servico) concluirEmissao(ctx context.Context, r docRow, resp RespostaEmissao, ambiente string) (Documento, error) {
	res, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'emitido', ulemo_id = $2, numero = $3, estado_fiscal = $4, ambiente = $5,
		link_pdf = $6, emitido_em = CURRENT_TIMESTAMP, ultimo_erro = NULL, proxima_tentativa = NULL,
		backup_estado = 'pendente', backup_proxima = CURRENT_TIMESTAMP, atualizado_em = CURRENT_TIMESTAMP
		WHERE id = $1 AND estado IN ('emitindo', 'incerto')`, r.ID, resp.ID, resp.Numero, resp.EstadoFiscal, ambiente, resp.LinkPDF)
	if err != nil {
		// O Ulemo emitiu mas não conseguimos gravar (ex.: número repetido): fica incerto, nunca reenvia.
		_, _ = s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'incerto', ultimo_erro = $2, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1 AND estado = 'emitindo'`,
			r.ID, saneamentoErro("emitido no Ulemo ("+resp.Numero+") mas o registro falhou: "+err.Error()))
		return Documento{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return s.obter(ctx, r.ID)
	}
	s.agendar(TarefaBackup, r.ID, s.agora())
	s.criarEnvio(ctx, r.ID)
	return s.obter(ctx, r.ID)
}

// verificarIncerto descobre, na listagem do Ulemo, se um documento incerto foi
// de facto emitido. Exatamente um candidato igual (tipo, valor, NIF, dia) e ainda
// não reivindicado por outro documento nosso → adota-o. Nenhum candidato,
// passados 3 minutos → seguro reenviar (volta a pendente). Vários → continua
// incerto: só uma pessoa decide.
func (s *Servico) verificarIncerto(ctx context.Context, id uuid.UUID) error {
	r, err := s.carregarDoc(ctx, id)
	if err != nil {
		return err
	}
	if r.Estado != EstadoIncerto {
		return nil
	}
	emissor, err := s.carregarEmissor(ctx, r.escopoEmissor())
	if err != nil {
		return err
	}
	if !emissor.credenciaisValidas() {
		return nil // sem credenciais não há como verificar
	}
	cred, err := s.credenciaisDoEmissor(emissor)
	if err != nil {
		return err
	}
	itens, err := s.ulemo.Listar(ctx, cred, emissor.Estabelecimento, 0)
	if err != nil {
		quando := s.agora().Add(5 * time.Minute)
		s.agendar(TarefaVerificar, id, quando)
		return err
	}
	hoje := s.agora().In(luanda)
	dias := map[string]bool{hoje.Format("02/01/2006"): true, hoje.AddDate(0, 0, -1).Format("02/01/2006"): true}
	var candidatos []ItemListagem
	for _, it := range itens {
		if it.Tipo != r.Tipo || !dias[it.Data] || it.Valor < r.Valor-0.005 || it.Valor > r.Valor+0.005 || strings.TrimSpace(it.NIFCliente) != r.ClienteNIF {
			continue
		}
		var reivindicado bool
		if err := s.dbx().GetContext(ctx, &reivindicado, `SELECT EXISTS (SELECT 1 FROM facturacao_documentos WHERE emissor_tipo = $1
			AND (CASE WHEN emissor_tipo = 'academia' THEN codigo_academia ELSE '' END) = $2 AND ambiente = $3 AND numero = $4)`,
			r.EmissorTipo, escopoCodigoParaNumero(r), cred.Ambiente, it.Numero); err != nil {
			return err
		}
		if !reivindicado {
			candidatos = append(candidatos, it)
		}
	}
	switch {
	case len(candidatos) == 1:
		c := candidatos[0]
		_, err := s.concluirEmissao(ctx, r, RespostaEmissao{ID: c.ID, Numero: c.Numero, EstadoFiscal: c.EstadoFiscal, LinkPDF: c.LinkPDF}, cred.Ambiente)
		return err
	case len(candidatos) == 0:
		if r.UltimaTentativaEm.Valid && s.agora().Sub(r.UltimaTentativaEm.Time) < 3*time.Minute {
			s.agendar(TarefaVerificar, id, r.UltimaTentativaEm.Time.Add(3*time.Minute+time.Second))
			return nil
		}
		_, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'pendente', proxima_tentativa = CURRENT_TIMESTAMP,
			ultimo_erro = 'o Ulemo não tem o documento: reenvio seguro', atualizado_em = CURRENT_TIMESTAMP WHERE id = $1 AND estado = 'incerto'`, id)
		if err == nil {
			s.agendar(TarefaEmitir, id, s.agora())
		}
		return err
	default:
		_, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET ultimo_erro = 'há vários documentos iguais no Ulemo: confira no painel do Ulemo e resolva à mão', atualizado_em = CURRENT_TIMESTAMP WHERE id = $1`, id)
		return err
	}
}

func escopoCodigoParaNumero(r docRow) string {
	if r.EmissorTipo == EmissorAcademia {
		return r.CodigoAcademia
	}
	return ""
}

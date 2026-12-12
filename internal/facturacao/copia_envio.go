package facturacao

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"spuri/internal/services"
)

var reNaoSeguro = regexp.MustCompile(`[^A-Za-z0-9_\-]`)

// caminhoBackup monta o caminho SÓ com identificadores internos:
// /Facturacao/{emissor}/{ano}/{tipo}/{id}.pdf. O emissor é "spuri" ou o código
// da academia (que não leva espaços nem barras).
func caminhoBackup(r docRow, emitidoEm time.Time) string {
	emissor := "spuri"
	if r.EmissorTipo == EmissorAcademia {
		emissor = reNaoSeguro.ReplaceAllString(r.CodigoAcademia, "_")
	}
	return fmt.Sprintf("%s/%s/%d/%s/%s.pdf", pastaRaizBackup, emissor, emitidoEm.In(luanda).Year(), r.Tipo, r.ID)
}

// pdfDoDocumento devolve o PDF: da cópia no Mega, se existir e conferir o hash,
// senão direto do Ulemo.
func (s *Servico) pdfDoDocumento(ctx context.Context, r docRow) ([]byte, error) {
	if r.Estado != EstadoEmitido {
		return nil, ErrEstadoInvalido
	}
	if r.BackupEstado == BackupGuardado && r.BackupCaminho.Valid && s.Armazenamento != nil {
		if prov := s.Armazenamento(); prov != nil {
			if rc, err := prov.Read(r.BackupCaminho.String); err == nil {
				bruto, errLer := io.ReadAll(io.LimitReader(rc, limitePDF+1))
				_ = rc.Close()
				if errLer == nil && len(bruto) <= limitePDF && hashHex(bruto) == r.BackupHash.String {
					return bruto, nil
				}
			}
		}
	}
	if !r.LinkPDF.Valid || r.LinkPDF.String == "" {
		return nil, fmt.Errorf("o documento não tem PDF disponível")
	}
	return s.ulemo.BaixarPDF(ctx, r.LinkPDF.String)
}

func hashHex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// guardarCopia guarda o PDF no Mega, em segundo plano. Uma cópia por documento:
// o caminho é determinístico e, se o arquivo já existe, não se envia outro.
// Falhas repetem com recuo e NUNCA afetam a emissão.
func (s *Servico) guardarCopia(ctx context.Context, id uuid.UUID) error {
	r, err := s.carregarDoc(ctx, id)
	if err != nil {
		return err
	}
	if r.Estado != EstadoEmitido || r.BackupEstado != BackupPendente {
		return nil
	}
	falhar := func(causa error) error {
		tentativas := r.BackupTentativas + 1
		estado, quando := BackupPendente, s.agora().Add(recuo(tentativas, false))
		var proxima any = quando
		if tentativas >= maxTentativas {
			estado, proxima = BackupFalhou, nil
			log.Printf("[ALERTA] facturação: a cópia de segurança do documento %s falhou %d vezes: %v", r.ID, tentativas, causa)
		}
		_, e := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET backup_estado = $2, backup_tentativas = $3, backup_proxima = $4, backup_erro = $5, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1`,
			id, estado, tentativas, proxima, saneamentoErro(causa.Error()))
		if estado == BackupPendente {
			s.agendar(TarefaBackup, id, quando)
		}
		if e != nil {
			return e
		}
		return causa
	}
	if s.Armazenamento == nil || s.Armazenamento() == nil {
		return falhar(errors.New("armazenamento de arquivos indisponível (credenciais do Mega?)"))
	}
	if !r.LinkPDF.Valid {
		return falhar(errors.New("sem link de PDF"))
	}
	pdf, err := s.ulemo.BaixarPDF(ctx, r.LinkPDF.String)
	if err != nil {
		return falhar(err)
	}
	h := hashHex(pdf)
	caminho := caminhoBackup(r, r.EmitidoEm.Time)
	dir := caminho[:strings.LastIndex(caminho, "/")]
	armazem := s.Armazenamento()
	if err := armazem.EnsureDir(dir); err != nil {
		return falhar(err)
	}
	existe := false
	if lista, err := armazem.List(dir); err == nil {
		for _, f := range lista {
			if strings.HasSuffix(f.Path, "/"+r.ID.String()+".pdf") {
				existe = true
				break
			}
		}
	}
	if !existe {
		if _, err := armazem.Upload(caminho, bytes.NewReader(pdf), int64(len(pdf))); err != nil {
			return falhar(err)
		}
	}
	_, err = s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET backup_estado = 'guardado', backup_caminho = $2, backup_hash = $3, backup_erro = NULL, backup_proxima = NULL, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1`, id, caminho, h)
	return err
}

// ─── Envio por e-mail ──────────────────────────────────────────────────────

// destinatarioEmail resolve o e-mail VERIFICADO do pagador (regra única de
// contato, Parte 5): estudante do nível escolar → encarregado; academia que
// paga o Spuri → a academia. Sem e-mail verificado, não há destinatário.
func (s *Servico) destinatarioEmail(ctx context.Context, r docRow) (string, bool) {
	var p map[string]any
	_ = json.Unmarshal(r.Pagador, &p)
	switch p["tipo"] {
	case "estudante":
		cod, _ := p["codigo_estudante"].(string)
		var id uuid.UUID
		if err := s.dbx().QueryRowContext(ctx, `SELECT id FROM projection_estudantes WHERE codigo_estudante = $1`, cod).Scan(&id); err != nil {
			return "", false
		}
		ct, err := services.ResolverContatoDoEstudante(s.dbx().DB, id)
		if err != nil || ct.Email == nil || !ct.EmailVerificado || strings.TrimSpace(*ct.Email) == "" {
			return "", false
		}
		return strings.TrimSpace(*ct.Email), true
	case "academia":
		cod, _ := p["codigo_academia"].(string)
		var email sql.NullString
		var verificado bool
		err := s.dbx().QueryRowContext(ctx, `SELECT a.email, COALESCE(cr.email_verificado, FALSE) FROM projection_academias a
			LEFT JOIN credenciais_conta cr ON cr.conta_tipo = 'academia' AND cr.conta_id = a.id WHERE a.codigo_academia = $1`, cod).Scan(&email, &verificado)
		if err != nil || !email.Valid || !verificado || strings.TrimSpace(email.String) == "" {
			return "", false
		}
		return strings.TrimSpace(email.String), true
	}
	return "", false
}

// criarEnvio registra o envio do comprovativo (um por documento e destinatário).
// Sem e-mail verificado fica registrado como tal e nunca cai noutro endereço.
func (s *Servico) criarEnvio(ctx context.Context, docID uuid.UUID) {
	r, err := s.carregarDoc(ctx, docID)
	if err != nil || (r.Tipo != TipoFacturaRecibo && r.Tipo != TipoRecibo) {
		return
	}
	email, ok := s.destinatarioEmail(ctx, r)
	estado := EnvioPendente
	var proxima any = s.agora()
	if !ok {
		estado, proxima = EnvioSemEmailVerif, nil
	}
	id := uuid.New()
	res, err := s.dbx().ExecContext(ctx, `INSERT INTO facturacao_envios_email (id, documento_id, destinatario, estado, proxima_tentativa)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT (documento_id, destinatario) DO NOTHING`, id, docID, email, estado, proxima)
	if err != nil {
		log.Printf("[facturacao] registrar envio do documento %s: %v", docID, err)
		return
	}
	if n, _ := res.RowsAffected(); n > 0 && estado == EnvioPendente {
		s.agendar(TarefaEmail, id, s.agora())
	}
}

// enviarEnvio envia o e-mail com o PDF em anexo. Idempotente: só um envio
// reivindica a linha; falhas repetem com recuo e nunca afetam o documento.
func (s *Servico) enviarEnvio(ctx context.Context, envioID uuid.UUID) error {
	var e struct {
		DocumentoID  uuid.UUID `db:"documento_id"`
		Destinatario string    `db:"destinatario"`
		Tentativas   int       `db:"tentativas"`
	}
	err := s.dbx().GetContext(ctx, &e, `UPDATE facturacao_envios_email SET tentativas = tentativas + 1, proxima_tentativa = NULL
		WHERE id = $1 AND estado = 'pendente' AND proxima_tentativa IS NOT NULL AND proxima_tentativa <= $2 RETURNING documento_id, destinatario, tentativas`, envioID, s.agora())
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	falhar := func(causa error) error {
		estado := EnvioPendente
		var proxima any = s.agora().Add(recuo(e.Tentativas, false))
		if e.Tentativas >= maxTentativas {
			estado, proxima = EnvioFalhou, nil
		}
		_, _ = s.dbx().ExecContext(ctx, `UPDATE facturacao_envios_email SET estado = $2, proxima_tentativa = $3, ultimo_erro = $4 WHERE id = $1`, envioID, estado, proxima, saneamentoErro(causa.Error()))
		if estado == EnvioPendente {
			s.agendar(TarefaEmail, envioID, s.agora().Add(recuo(e.Tentativas, false)))
		}
		return causa
	}
	if s.EnviarEmail == nil || (s.EmailConfigurado != nil && !s.EmailConfigurado()) {
		return falhar(errors.New("canal de e-mail indisponível"))
	}
	r, err := s.carregarDoc(ctx, e.DocumentoID)
	if err != nil {
		return falhar(err)
	}
	pdf, err := s.pdfDoDocumento(ctx, r)
	if err != nil {
		return falhar(err)
	}
	emissor := "Spuri"
	if r.EmissorTipo == EmissorAcademia {
		_ = s.dbx().QueryRowContext(ctx, `SELECT nome FROM projection_academias WHERE codigo_academia = $1`, r.CodigoAcademia).Scan(&emissor)
	}
	nomeTipo := "Factura/Recibo"
	if r.Tipo == TipoRecibo {
		nomeTipo = "Recibo"
	}
	assunto := fmt.Sprintf("%s %s - %s", nomeTipo, r.Numero.String, emissor)
	texto := fmt.Sprintf("Olá,\n\nSegue em anexo o comprovativo do seu pagamento (%s %s, no valor de %.2f Kz), emitido por %s.\n\nGuarde este documento.\n", nomeTipo, r.Numero.String, r.Valor, emissor)
	corpo := fmt.Sprintf("<p>Olá,</p><p>Segue em anexo o comprovativo do seu pagamento (<strong>%s %s</strong>, no valor de %.2f Kz), emitido por %s.</p><p>Guarde este documento.</p>",
		html.EscapeString(nomeTipo), html.EscapeString(r.Numero.String), r.Valor, html.EscapeString(emissor))
	nomeArquivo := nomeDeArquivo(r)
	if err := s.EnviarEmail(ctx, e.Destinatario, "", assunto, texto, corpo, nomeArquivo, pdf); err != nil {
		return falhar(err)
	}
	_, err = s.dbx().ExecContext(ctx, `UPDATE facturacao_envios_email SET estado = 'enviado', enviado_em = CURRENT_TIMESTAMP, ultimo_erro = NULL WHERE id = $1`, envioID)
	return err
}

func nomeDeArquivo(r docRow) string {
	n := strings.NewReplacer("/", "-", " ", "_").Replace(r.Numero.String)
	n = reNaoSeguro.ReplaceAllString(n, "_")
	if n == "" {
		n = r.ID.String()
	}
	return n + ".pdf"
}

// EmailPadrao liga o envio ao Brevo, com anexo.
func EmailPadrao() func(ctx context.Context, para, nome, assunto, texto, html, anexoNome string, anexo []byte) error {
	return func(ctx context.Context, para, nome, assunto, texto, html, anexoNome string, anexo []byte) error {
		cfg, ok := services.LoadBrevoConfigForAsync()
		if !ok {
			return errors.New("brevo não configurado")
		}
		return services.SendBrevoEmailComAnexo(cfg, para, nome, assunto, texto, html, anexoNome, anexo)
	}
}

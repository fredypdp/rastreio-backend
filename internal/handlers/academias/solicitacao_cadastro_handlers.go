package academias

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/services"
	"spuri/internal/storage"
	"spuri/internal/utils"
)

// Tarefa 149 — cadastro de academia por SOLICITAÇÃO -> aprovação/reprovação.
//
// O cadastro independente (POST /academia/cadastro; o link é enviado diretamente aos clientes e
// o frontend não o expõe) não cria conta na hora: grava uma SOLICITAÇÃO, e quem pede DEFINE A
// SUA SENHA (guardada só como hash bcrypt até a decisão; Tarefa 150). Um administrador FPP a
// aprova (o sistema cria a academia já ativa, com a senha escolhida) ou a reprova (com motivo).
// Só o cadastro feito direto por um FPP (POST /dominis/academia/cadastro) não tem senha
// definida por ninguém: o sistema gera a temporária e a envia por e-mail.
//
//	POST /academia/cadastro                                     (pública, oculta, com limite de taxa)
//	GET  /dominis/solicitacoes-cadastro-academia[?status=]      (FPP)
//	GET  /dominis/solicitacoes-cadastro-academia/:id/alvara     (FPP)
//	PUT  /dominis/solicitacoes-cadastro-academia/:id/aprovar    (FPP)
//	PUT  /dominis/solicitacoes-cadastro-academia/:id/reprovar   (FPP) { "motivo": "..." }

const (
	solicitacaoPendente  = "pendente"
	solicitacaoAprovada  = "aprovada"
	solicitacaoReprovada = "reprovada"

	entidadeSolicitacaoCadastro = "SolicitacaoCadastroAcademia"
	pastaSolicitacoesCadastro   = "Solicitações de cadastro"
)

// SolicitacaoCadastroAcademia é uma linha da tabela, como a API a devolve.
type SolicitacaoCadastroAcademia struct {
	ID               uuid.UUID       `db:"id" json:"id"`
	Status           string          `db:"status" json:"status"`
	Nivel            string          `db:"nivel" json:"nivel"`
	Tipo             string          `db:"tipo" json:"type"`
	Nome             string          `db:"nome" json:"nome"`
	NIF              string          `db:"nif" json:"nif"`
	Provincia        string          `db:"provincia" json:"provincia"`
	Endereco         string          `db:"endereco" json:"endereco"`
	Telefone         *string         `db:"telefone" json:"telefone"`
	Email            string          `db:"email" json:"email"`
	Website          *string         `db:"website" json:"website"`
	NivelEscolar     *string         `db:"nivel_escolar" json:"nivel_escolar"`
	Cursos           json.RawMessage `db:"cursos" json:"cursos"`
	AnosAcademicos   json.RawMessage `db:"anos_academicos" json:"anos_academicos"`
	AlvaraPath       *string         `db:"alvara_path" json:"-"`
	CriadaEm         time.Time       `db:"criada_em" json:"criada_em"`
	AnalisadaPor     *uuid.UUID      `db:"analisada_por" json:"analisada_por"`
	AnalisadaEm      *time.Time      `db:"analisada_em" json:"analisada_em"`
	MotivoReprovacao *string         `db:"motivo_reprovacao" json:"motivo_reprovacao"`
	CodigoAcademia   *string         `db:"codigo_academia" json:"codigo_academia"`
	AcademiaID       *uuid.UUID      `db:"academia_id" json:"academia_id"`
}

type solicitacaoComAlvara struct {
	SolicitacaoCadastroAcademia
	TemAlvara bool `json:"documento_nif_anexado"`
}

const colunasSolicitacao = `id, status, nivel, tipo, nome, nif, provincia, endereco, telefone, email, website, nivel_escolar,
	cursos, anos_academicos, alvara_path, criada_em, analisada_por, analisada_em, motivo_reprovacao, codigo_academia, academia_id`

func provedorDeStorage(c *gin.Context) (storage.StorageProvider, error) {
	if p := apoio.GetStorageProvider(c); p != nil {
		return p, nil
	}
	return storage.NewStorageProvider()
}

// SolicitarCadastroAcademia — POST /academia/cadastro (pública, oculta)
func SolicitarCadastroAcademia(c *gin.Context) {
	req, alvara, ok := bindRegisterAcademiaRequest(c)
	if !ok {
		return
	}
	if _, err := validarCadastroAcademia(&req); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	email, err := emailObrigatorioDaAcademia(req.Email)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	telefone, err := telefoneOpcionalDaAcademia(req.Telefone)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	// A senha é escolhida por quem pede (Tarefa 150): obrigatória e validada como em qualquer conta.
	senha := strings.TrimSpace(req.Senha)
	if senha == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("senha é obrigatória"))
		return
	}
	if err := utils.ValidateSenha(senha); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	senhaHash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	var alvaraPDF apoio.UploadedPDF
	if alvara != nil {
		if alvaraPDF, err = apoio.ReadAndValidatePDF("alvara", alvara); err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
	}

	client := apoio.GetDbClient(c)
	// Uma solicitação pendente por e-mail (também garantido pelo índice único parcial).
	var jaPendente bool
	if err := client.DB().QueryRowContext(c.Request.Context(), `SELECT EXISTS (SELECT 1 FROM solicitacoes_cadastro_academia WHERE lower(email) = lower($1) AND status = 'pendente')`, email).Scan(&jaPendente); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if jaPendente {
		utils.RespondWithConflictError(c, "já existe uma solicitação de cadastro pendente para este e-mail; aguarde a análise")
		return
	}

	id := uuid.New()
	var alvaraPath *string
	var provider storage.StorageProvider
	if alvara != nil {
		if provider, err = provedorDeStorage(c); err != nil {
			utils.RespondWithError(c, http.StatusServiceUnavailable, err.Error(), err)
			return
		}
		dir := fmt.Sprintf("%s/%s", pastaSolicitacoesCadastro, id)
		if err := provider.EnsureDir(dir); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		caminho := dir + "/alvara.pdf"
		if _, err := provider.Upload(caminho, bytes.NewReader(alvaraPDF.Data), alvaraPDF.Size); err != nil {
			utils.RespondWithInternalError(c, fmt.Errorf("falha no upload do alvara: %w", err))
			return
		}
		alvaraPath = &caminho
	}

	cursos, _ := json.Marshal(nonNilStrings(req.Cursos))
	anos, _ := json.Marshal(nonNilStrings(req.AnosAcademicos))
	audit := db.AuditContext{UserID: "publico", UserType: "publico", IP: c.ClientIP()}
	err = client.ComAuditoria(c.Request.Context(), audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if _, err := tx.ExecContext(c.Request.Context(), `
			INSERT INTO solicitacoes_cadastro_academia
				(id, nivel, tipo, nome, nif, provincia, endereco, telefone, email, website, nivel_escolar, cursos, anos_academicos, alvara_path, criada_ip, senha_hash)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
			id, req.Nivel, req.Type, req.Nome, req.NIF, req.Provincia, req.Endereco, telefone, email, req.Website, req.NivelEscolar,
			cursos, anos, alvaraPath, c.ClientIP(), string(senhaHash)); err != nil {
			return err
		}
		return aud.Registrar(c.Request.Context(), db.EntradaAuditoria{
			EntidadeTipo: entidadeSolicitacaoCadastro, EntidadeID: id.String(), Acao: "SolicitacaoCadastroAcademiaCriada",
			Depois: map[string]any{"nome": req.Nome, "nivel": req.Nivel, "type": req.Type, "com_documento_nif": alvaraPath != nil},
		})
	})
	if err != nil {
		if alvaraPath != nil && provider != nil {
			_ = provider.Delete(fmt.Sprintf("%s/%s", pastaSolicitacoesCadastro, id))
		}
		if strings.Contains(err.Error(), "ux_solicitacao_cadastro_academia_pendente_email") {
			utils.RespondWithConflictError(c, "já existe uma solicitação de cadastro pendente para este e-mail; aguarde a análise")
			return
		}
		utils.RespondWithInternalError(c, err)
		return
	}

	// Avisa os administradores com permissão de ativação (assíncrono; falha só é registada).
	notificarAdminsSobreNovaAcademiaPendente(c, req, "solicitação "+id.String()[:8], req.Provincia)

	c.JSON(http.StatusCreated, gin.H{
		"message": "solicitação de cadastro recebida; você será avisado por e-mail quando for analisada",
		"data":    gin.H{"id": id, "status": solicitacaoPendente},
	})
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

// ListarSolicitacoesCadastroAcademia — GET /dominis/solicitacoes-cadastro-academia (FPP)
func ListarSolicitacoesCadastroAcademia(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && status != solicitacaoPendente && status != solicitacaoAprovada && status != solicitacaoReprovada {
		utils.RespondWithValidationError(c, fmt.Errorf("status deve ser pendente, aprovada ou reprovada"))
		return
	}
	itens := []SolicitacaoCadastroAcademia{}
	consulta := `SELECT ` + colunasSolicitacao + ` FROM solicitacoes_cadastro_academia`
	args := []any{}
	if status != "" {
		consulta += ` WHERE status = $1`
		args = append(args, status)
	}
	consulta += ` ORDER BY criada_em DESC LIMIT 500`
	if err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &itens, consulta, args...); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	saida := make([]solicitacaoComAlvara, 0, len(itens))
	for _, s := range itens {
		saida = append(saida, solicitacaoComAlvara{SolicitacaoCadastroAcademia: s, TemAlvara: s.AlvaraPath != nil})
	}
	c.JSON(http.StatusOK, gin.H{"data": saida, "total": len(saida)})
}

// conflitoDeConcorrencia diz se o erro é o do banco para duas transações que disputaram a mesma
// linha (serialização). Na decisão da solicitação significa que OUTRA decisão chegou primeiro: a
// resposta certa é 409, não 500. (ComAuditoria já tenta de novo algumas vezes antes de devolver.)
func conflitoDeConcorrencia(err error) bool { return utils.IsSerializationFailure(err) }

// errRespondida sinaliza, dentro de uma transação, que a resposta HTTP já foi escrita e que
// só falta desfazer a transação.
var errRespondida = errors.New("resposta já enviada")

// lerSolicitacao lê a solicitação (travando a linha quando bloquear). Devolve o erro sem
// responder: dentro de uma transação, quem decide o que fazer com ele é o chamador (o conflito
// de serialização precisa chegar a ComAuditoria para a transação ser repetida).
func lerSolicitacao(c *gin.Context, tx sqlx.ExtContext, bloquear bool) (*SolicitacaoCadastroAcademia, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return nil, errIDInvalido
	}
	consulta := `SELECT ` + colunasSolicitacao + ` FROM solicitacoes_cadastro_academia WHERE id = $1`
	if bloquear {
		consulta += ` FOR UPDATE`
	}
	var s SolicitacaoCadastroAcademia
	if err := sqlx.GetContext(c.Request.Context(), tx, &s, consulta, id); err != nil {
		return nil, err
	}
	return &s, nil
}

var errIDInvalido = errors.New("id inválido")

// responderErroDeLeitura traduz o erro de lerSolicitacao em resposta HTTP.
func responderErroDeLeitura(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errIDInvalido):
		utils.RespondWithValidationError(c, fmt.Errorf("id inválido"))
	case errors.Is(err, sql.ErrNoRows):
		utils.RespondWithNotFoundError(c, "solicitação de cadastro")
	case conflitoDeConcorrencia(err):
		utils.RespondWithConflictError(c, "esta solicitação está sendo decidida em outro pedido; atualize a lista")
	default:
		utils.RespondWithInternalError(c, err)
	}
}

// carregarSolicitacao lê sem transação e responde em caso de erro.
func carregarSolicitacao(c *gin.Context, q sqlx.ExtContext, bloquear bool) (*SolicitacaoCadastroAcademia, bool) {
	s, err := lerSolicitacao(c, q, bloquear)
	if err != nil {
		responderErroDeLeitura(c, err)
		return nil, false
	}
	return s, true
}

// BaixarAlvaraSolicitacaoCadastro — GET /dominis/solicitacoes-cadastro-academia/:id/alvara (FPP)
func BaixarAlvaraSolicitacaoCadastro(c *gin.Context) {
	s, ok := carregarSolicitacao(c, apoio.GetDbClient(c).DB(), false)
	if !ok {
		return
	}
	if s.AlvaraPath == nil {
		utils.RespondWithNotFoundError(c, "documento NIF da solicitação")
		return
	}
	apoio.StreamDocumento(c, "alvara_solicitacao_"+s.ID.String()[:8], aggregates.DocumentoMatricula{Path: *s.AlvaraPath, Tipo: "pdf"})
}

type pedidoReprovarSolicitacao struct {
	Motivo string `json:"motivo"`
}

// ReprovarSolicitacaoCadastroAcademia — PUT /dominis/solicitacoes-cadastro-academia/:id/reprovar (FPP)
func ReprovarSolicitacaoCadastroAcademia(c *gin.Context) {
	adminID, _ := middleware.GetUserID(c)
	var req pedidoReprovarSolicitacao
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido: informe o motivo"))
		return
	}
	req.Motivo = strings.TrimSpace(req.Motivo)
	if len(req.Motivo) < 5 || len(req.Motivo) > 500 {
		utils.RespondWithValidationError(c, fmt.Errorf("o motivo da reprovação deve ter entre 5 e 500 caracteres"))
		return
	}
	client := apoio.GetDbClient(c)
	audit := db.AuditContext{UserID: adminID.String(), UserType: "admin", IP: c.ClientIP()}
	var reprovada *SolicitacaoCadastroAcademia
	var jaDecidida string
	err := client.ComAuditoria(c.Request.Context(), audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		s, err := lerSolicitacao(c, tx, true)
		if err != nil {
			return err
		}
		if s.Status != solicitacaoPendente {
			jaDecidida = s.Status
			return errRespondida
		}
		if _, err := tx.ExecContext(c.Request.Context(), `UPDATE solicitacoes_cadastro_academia
			SET status = 'reprovada', analisada_por = $2, analisada_em = now(), motivo_reprovacao = $3, senha_hash = NULL, alvara_path = NULL WHERE id = $1`, s.ID, adminID, req.Motivo); err != nil {
			return err
		}
		reprovada = s
		return aud.Registrar(c.Request.Context(), db.EntradaAuditoria{
			EntidadeTipo: entidadeSolicitacaoCadastro, EntidadeID: s.ID.String(), Acao: "SolicitacaoCadastroAcademiaReprovada",
			Antes: map[string]any{"status": solicitacaoPendente}, Depois: map[string]any{"status": solicitacaoReprovada}, Motivo: req.Motivo,
		})
	})
	if err != nil {
		if err == errRespondida && jaDecidida != "" {
			utils.RespondWithConflictError(c, "esta solicitação já foi "+jaDecidida)
		} else if err != errRespondida {
			responderErroDeLeitura(c, err)
		}
		return
	}
	// Remove o documento guardado (a solicitação reprovada não vira academia) e avisa o solicitante.
	removerDocumentoDaSolicitacao(c, reprovada)
	enviarEmailSolicitacao(c, reprovada.Email, reprovada.Nome, func(svc *services.EmailService) error {
		return svc.EnviarSolicitacaoCadastroReprovada(reprovada.Email, reprovada.Nome, req.Motivo)
	})
	apoio.RegistrarAcaoAdmin(c, adminID, "reprovar_solicitacao_cadastro_academia", map[string]interface{}{"solicitacao_id": reprovada.ID.String()})
	c.JSON(http.StatusOK, gin.H{"message": "solicitação reprovada"})
}

func removerDocumentoDaSolicitacao(c *gin.Context, s *SolicitacaoCadastroAcademia) {
	if s == nil || s.AlvaraPath == nil {
		return
	}
	provider, err := provedorDeStorage(c)
	if err != nil {
		log.Printf("[WARN] documento da solicitação %s não removido: %v", s.ID, err)
		return
	}
	if err := provider.Delete(fmt.Sprintf("%s/%s", pastaSolicitacoesCadastro, s.ID)); err != nil {
		log.Printf("[WARN] documento da solicitação %s não removido: %v", s.ID, err)
	}
}

// enviarEmailSolicitacao envia o e-mail sem nunca falhar o pedido (só registra).
func enviarEmailSolicitacao(c *gin.Context, email, nome string, envio func(svc *services.EmailService) error) {
	if err := envio(apoio.GetEmailService(c)); err != nil {
		log.Printf("[WARN] e-mail da solicitação de cadastro de %q não enviado: %v", nome, err)
	}
}

// AprovarSolicitacaoCadastroAcademia — PUT /dominis/solicitacoes-cadastro-academia/:id/aprovar (FPP)
// Cria a academia (já ativa), com senha temporária gerada pelo sistema, e a envia por e-mail.
func AprovarSolicitacaoCadastroAcademia(c *gin.Context) {
	adminID, _ := middleware.GetUserID(c)
	client := apoio.GetDbClient(c)
	ctx := c.Request.Context()

	// 1. A solicitação precisa estar pendente.
	s, ok := carregarSolicitacao(c, client.DB(), false)
	if !ok {
		return
	}
	if s.Status != solicitacaoPendente {
		utils.RespondWithConflictError(c, "esta solicitação já foi "+s.Status)
		return
	}
	var cursos, anos []string
	_ = json.Unmarshal(s.Cursos, &cursos)
	_ = json.Unmarshal(s.AnosAcademicos, &anos)
	req := RegisterAcademiaRequest{
		Nivel: s.Nivel, Type: s.Tipo, Nome: s.Nome, NIF: s.NIF, Provincia: s.Provincia, Endereco: s.Endereco,
		Telefone: s.Telefone, Email: &s.Email, Website: s.Website, NivelEscolar: s.NivelEscolar, Cursos: cursos, AnosAcademicos: anos,
	}
	codigoProvincia, err := validarCadastroAcademia(&req)
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("a solicitação não passa mais na validação: %w", err))
		return
	}

	// 2. Academia nova. Cadastro independente: com a senha que quem pediu escolheu (hash da
	// solicitação). Solicitação antiga, sem senha (Tarefa 149): senha temporária gerada pelo
	// sistema e enviada por e-mail.
	codigoAcademia, err := generateCodigoAcademia(codigoProvincia, client.DB())
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	var hashEscolhido sql.NullString
	if err := client.DB().QueryRowContext(ctx, `SELECT senha_hash FROM solicitacoes_cadastro_academia WHERE id = $1`, s.ID).Scan(&hashEscolhido); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	senhaPropria := hashEscolhido.Valid && hashEscolhido.String != ""
	var senhaTemporaria string
	var hash []byte
	if senhaPropria {
		hash = []byte(hashEscolhido.String)
	} else {
		if senhaTemporaria, err = services.GenerateTempPassword(); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if hash, err = bcrypt.GenerateFromPassword([]byte(senhaTemporaria), bcrypt.DefaultCost); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
	}
	academia := aggregates.NewAcademia()
	if err := academia.Criar(req.Nivel, req.Type, req.Nome, req.NIF, codigoAcademia, string(hash), codigoProvincia,
		req.Endereco, req.Telefone, req.Email, req.Website, req.NivelEscolar, req.Cursos, req.AnosAcademicos, &adminID); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	if !senhaPropria {
		if err := academia.DefinirSenhaTemporaria(); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
	}
	// Aprovar = ativar.
	if err := academia.AtivarComAutor(adminID); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}

	// 3. Grava a academia e fecha a solicitação (a academia primeiro; a solicitação só fecha se
	// ela existir). A trava da linha impede duas aprovações ao mesmo tempo.
	repository := apoio.GetRepository(c)
	audit := db.AuditContext{UserID: adminID.String(), UserType: "admin", IP: c.ClientIP()}
	var jaDecidida string
	err = client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		atual, err := lerSolicitacao(c, tx, true)
		if err != nil {
			return err
		}
		if atual.Status != solicitacaoPendente {
			jaDecidida = atual.Status
			return errRespondida
		}
		if _, err := tx.ExecContext(ctx, `UPDATE solicitacoes_cadastro_academia
			SET status = 'aprovada', analisada_por = $2, analisada_em = now(), codigo_academia = $3, academia_id = $4, senha_hash = NULL WHERE id = $1`,
			atual.ID, adminID, codigoAcademia, academia.ID); err != nil {
			return err
		}
		// A academia é gravada em transação própria. Se a transação da decisão for repetida pelo
		// banco (serialização), a academia já existe: não se grava de novo.
		var jaCriada bool
		if err := client.DB().QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM projection_academias WHERE id = $1)`, academia.ID).Scan(&jaCriada); err != nil {
			return err
		}
		if !jaCriada {
			if err := repository.SaveWithAudit(academia, audit); err != nil {
				return fmt.Errorf("criar academia: %w", err)
			}
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: entidadeSolicitacaoCadastro, EntidadeID: atual.ID.String(), AcademiaID: academia.ID.String(), CodigoAcademia: codigoAcademia,
			Acao: "SolicitacaoCadastroAcademiaAprovada", Antes: map[string]any{"status": solicitacaoPendente},
			Depois: map[string]any{"status": solicitacaoAprovada, "codigo_academia": codigoAcademia},
		})
	})
	if err != nil {
		if err == errRespondida && jaDecidida != "" {
			utils.RespondWithConflictError(c, "esta solicitação já foi "+jaDecidida)
		} else if err != errRespondida {
			responderErroDeLeitura(c, err)
		}
		return
	}
	// 5. O documento NIF da solicitação vira o da academia. Só DEPOIS da decisão gravada (sob
	// trava): assim duas aprovações ao mesmo tempo nunca disputam o arquivo. Se a mudança do
	// arquivo falhar, a academia já existe e o PDF continua guardado na solicitação (o
	// caminho dele fica registado) para o FPP resolver; a academia segue como "pendente".
	if s.AlvaraPath != nil {
		moveuDocumento := false
		if provider, errProv := provedorDeStorage(c); errProv != nil {
			log.Printf("[WARN] documento NIF da solicitação %s não movido: %v", s.ID, errProv)
		} else {
			dir := fmt.Sprintf("%s/Documentação formal", codigoAcademia)
			destino := fmt.Sprintf("%s/alvara_%s.pdf", dir, codigoAcademia)
			if err := provider.EnsureDir(dir); err == nil {
				if err := provider.Move(*s.AlvaraPath, destino); err == nil {
					moveuDocumento = true
				} else {
					log.Printf("[WARN] documento NIF da solicitação %s não movido para %s: %v", s.ID, codigoAcademia, err)
				}
			}
		}
		if moveuDocumento {
			if _, err := client.DB().ExecContext(ctx, `UPDATE solicitacoes_cadastro_academia SET alvara_path = NULL WHERE id = $1`, s.ID); err != nil {
				log.Printf("[WARN] solicitação %s: alvara_path não limpo: %v", s.ID, err)
			}
			if err := apoio.RegistrarDocumentoNIFAnexado(ctx, client, audit, academia.ID, codigoAcademia, "admin:"+adminID.String()); err != nil {
				log.Printf("[WARN] documento NIF de %s movido mas não registado como anexado: %v", codigoAcademia, err)
			}
		}
	}

	// 6. Avisa a instituição. Só a solicitação sem senha própria recebe credenciais temporárias
	// por e-mail (a falha não desfaz a aprovação: reenvio pelo FPP).
	var credenciais any
	if !senhaPropria {
		credenciais = apoio.EnviarCredenciaisEmail(c, s.Email, s.Nome, codigoAcademia, senhaTemporaria)
	}
	enviarEmailSolicitacao(c, s.Email, s.Nome, func(svc *services.EmailService) error {
		return svc.EnviarSolicitacaoCadastroAprovada(s.Email, s.Nome, codigoAcademia, senhaPropria)
	})
	apoio.RegistrarAcaoAdmin(c, adminID, "aprovar_solicitacao_cadastro_academia", map[string]interface{}{
		"solicitacao_id": s.ID.String(), "academia_id": academia.ID.String(), "codigo_academia": codigoAcademia,
	})
	statusNIF := apoio.DocumentoNIFStatus(ctx, client, codigoAcademia, req.NIF)
	resp := gin.H{
		"message": "solicitação aprovada; academia criada e ativa", "codigo_academia": codigoAcademia, "credenciais": credenciais, "senha_definida_pela_academia": senhaPropria,
		"data":                 gin.H{"id": academia.ID, "nome": req.Nome, "codigo_academia": codigoAcademia},
		"documento_nif_status": statusNIF,
	}
	if statusNIF == apoio.DocumentoNIFPendente {
		resp["documento_nif_rotulo"] = apoio.RotuloDocumentoNIFPendente
	}
	c.JSON(http.StatusOK, resp)
}

package estudantes

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/projections"
	"spuri/internal/utils"
)

func CriarSolicitacaoEdicaoDadoEstudanteHandler(campo string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := middleware.GetUserID(c)
		est, err := apoio.GetEstudanteProjection(c).GetByID(userID)
		if err != nil || est == nil {
			utils.RespondWithNotFoundError(c, "estudante")
			return
		}
		// "Vinculado a uma academia" é Status IN ('ativo', 'pendente_documentos')
		// — NUNCA est.CodigoAcademia == nil, porque codigo_academia permanece
		// preenchido para sempre em cada estudante mesmo após desvinculação
		// (ver comentário em Estudante.Deletar e EstudanteProjection.CountVinculadosAtivos).
		// Antes desta correção, esta checagem usava CodigoAcademia == nil, que
		// nunca é verdadeiro na prática: um estudante desvinculado (Status =
		// 'inativo') continuava passando por aqui e a solicitação ia parar na
		// fila de aprovação da academia da qual ele já tinha saído. Estudantes
		// não vinculados usam PUT /estudante/bilhete-identidade (sem aprovação)
		// em vez desta rota.
		if est.Status != "ativo" && est.Status != "pendente_documentos" {
			utils.RespondWithValidationError(c, fmt.Errorf("estudante sem instituição vinculada no momento (status atual: %s); use PUT /estudante/bilhete-identidade para autoatualizar sem aprovação", est.Status))
			return
		}
		if err := c.Request.ParseMultipartForm(apoio.MaxPDFUploadBytes + 1024); err != nil {
			utils.RespondWithValidationError(c, fmt.Errorf("multipart/form-data inválido"))
			return
		}
		novo := strings.TrimSpace(c.PostForm("novo_valor"))
		valorAtual, valorSolicitado, err := validarValorSolicitadoEdicao(c, est, campo, novo)
		if err != nil {
			return
		}
		guardKey := db.CanonicalGuardKey(est.CodigoEstudante, campo)
		guard, err := db.NewUniqueOperationGuard(apoio.GetDbClient(c)).WithContext(c.Request.Context()).Reserve(
			"solicitacao_edicao_dado_estudante:pendente",
			guardKey,
			db.UniqueGuardOptions{UserID: userID.String(), UserType: "estudante", Metadata: map[string]interface{}{"campo": campo}},
		)
		if errors.Is(err, db.ErrUniqueOperationInProgress) {
			log.Printf("⚠️ [UniqueGuard] conflito scope=solicitacao_edicao_dado_estudante:pendente key_hash=%s user=%s", db.MaskGuardKey(guardKey), userID.String())
			utils.RespondWithConflictError(c, "já existe solicitação pendente ou em criação para este campo")
			return
		}
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		guardConsumed := false
		defer func() {
			if !guardConsumed {
				_ = guard.Release()
			}
		}()

		pend, err := apoio.GetSolicitacaoEdicaoDadoEstudanteProjection(c).ExistePendente(est.CodigoEstudante, campo)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if pend {
			utils.RespondWithConflictError(c, "já existe solicitação pendente para este campo")
			return
		}
		fh, err := c.FormFile("documento")
		if err != nil {
			utils.RespondWithValidationError(c, fmt.Errorf("documento PDF é obrigatório"))
			return
		}
		pdf, err := apoio.ReadAndValidatePDF("documento", fh)
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
		codigo, err := generateUniqueCodigoSolicitacaoEdicao(apoio.GetDbClient(c))
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		path := fmt.Sprintf("%s/estudantes/%s/edicoes_dados_pendentes/%s_%s.pdf", *est.CodigoAcademia, est.CodigoEstudante, campo, codigo)
		provider := apoio.GetStorageProvider(c)
		if provider == nil {
			utils.RespondWithInternalError(c, fmt.Errorf("storage não configurado"))
			return
		}
		stored, err := provider.Upload(path, bytes.NewReader(pdf.Data), pdf.Size)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		agg := aggregates.NewSolicitacaoEdicaoDadoEstudante()
		if err := agg.Criar(codigo, est.CodigoEstudante, *est.CodigoAcademia, campo, valorAtual, valorSolicitado, stored.Path, stored.FileURL, est.CodigoEstudante); err != nil {
			_ = provider.Delete(stored.Path)
			utils.RespondWithValidationError(c, err)
			return
		}
		audit := db.AuditContext{UserID: userID.String(), UserType: "estudante", IP: c.ClientIP()}
		if err := apoio.GetRepository(c).SaveWithAudit(agg, audit); err != nil {
			_ = provider.Delete(stored.Path)
			utils.RespondWithInternalError(c, err)
			return
		}
		if err := guard.Consume(agg.GetID()); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		guardConsumed = true
		c.JSON(http.StatusCreated, gin.H{"message": "solicitação criada com sucesso", "codigo_solicitacao": codigo, "campo": campo, "status": aggregates.StatusSolicitacaoPendente})
	}
}

func DecidirSolicitacaoEdicaoDadoEstudanteHandler(campo string, aprovar bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		academiaID, _ := middleware.GetUserID(c)
		academia, err := apoio.GetAcademiaProjection(c).GetByID(academiaID)
		if err != nil || academia == nil {
			utils.RespondWithForbiddenError(c, "instituição inválida")
			return
		}
		sol, err := apoio.GetSolicitacaoEdicaoDadoEstudanteProjection(c).GetByCodigo(strings.TrimSpace(c.Param("codigo")))
		if err == sql.ErrNoRows {
			utils.RespondWithNotFoundError(c, "solicitação")
			return
		}
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		if sol.CodigoAcademia != academia.CodigoAcademia {
			utils.RespondWithForbiddenError(c, "solicitação pertence a outra instituição")
			return
		}
		if sol.Campo != campo {
			utils.RespondWithValidationError(c, fmt.Errorf("solicitação não pertence ao campo desta rota"))
			return
		}
		if sol.Status != aggregates.StatusSolicitacaoPendente {
			utils.RespondWithConflictError(c, "solicitação já decidida")
			return
		}
		loaded, err := apoio.GetRepository(c).WithContext(c.Request.Context()).Load(sol.ID, "SolicitacaoEdicaoDadoEstudante")
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		agg := loaded.(*aggregates.SolicitacaoEdicaoDadoEstudante)
		if aprovar {
			if err := aplicarEdicaoAprovada(c, sol, academiaID.String()); err != nil {
				return
			}
			err = agg.Aprovar(academiaID.String())
		} else {
			var req struct {
				MotivoReprovacao string `json:"motivo_reprovacao"`
			}
			_ = c.ShouldBindJSON(&req)
			err = agg.Reprovar(academiaID.String(), req.MotivoReprovacao)
		}
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
		audit := db.AuditContext{UserID: academiaID.String(), UserType: "academia", IP: c.ClientIP()}
		if err := apoio.GetRepository(c).SaveWithAudit(agg, audit); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		_ = db.NewUniqueOperationGuard(apoio.GetDbClient(c)).WithContext(c.Request.Context()).ReleaseKey("solicitacao_edicao_dado_estudante:pendente", db.CanonicalGuardKey(sol.CodigoEstudante, sol.Campo))
		if p := apoio.GetStorageProvider(c); p != nil {
			if err := p.Delete(sol.DocumentoTemporarioPath); err != nil {
				log.Printf("[WARN] falha ao deletar documento temporário da solicitação %s: %v", sol.CodigoSolicitacao, err)
			}
		}
		c.JSON(http.StatusOK, gin.H{"message": "solicitação decidida com sucesso", "codigo_solicitacao": sol.CodigoSolicitacao, "status": map[bool]string{true: aggregates.StatusSolicitacaoAprovada, false: aggregates.StatusSolicitacaoReprovada}[aprovar]})
	}
}

func aplicarEdicaoAprovada(c *gin.Context, sol *projections.SolicitacaoEdicaoDadoEstudanteDTO, decididoPor string) error {
	est, err := apoio.GetEstudanteProjection(c).GetByCodigo(sol.CodigoEstudante)
	if err != nil || est == nil {
		utils.RespondWithNotFoundError(c, "estudante")
		return fmt.Errorf("estudante não encontrado")
	}
	if _, _, err := validarValorSolicitadoEdicao(c, est, sol.Campo, sol.ValorSolicitado); err != nil {
		return err
	}
	loaded, err := apoio.GetRepository(c).WithContext(c.Request.Context()).Load(est.ID, "Estudante")
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return err
	}
	agg := loaded.(*aggregates.Estudante)

	// Tarefa 98: quando a solicitação aprovada é de bilhete_identidade, o
	// documento anexado a ela passa a ser o documento oficial do BI do
	// estudante (Estudante.Documentos["bi_estudante"]), substituindo
	// qualquer documento anterior — mesmo que não houvesse nenhum ainda.
	// Promove o documento ANTES de gravar o evento: se a promoção falhar,
	// nada no estudante é alterado e a solicitação continua pendente para
	// nova tentativa. promoverDocumentoBIParaOficial usa cópia (Read +
	// Upload), não Move — se a gravação do evento abaixo falhar depois, o
	// documento temporário original em sol.DocumentoTemporarioPath permanece
	// intacto e a aprovação pode ser refeita sem perda de dados.
	// Parte 9: BI e passaporte partilham o mesmo tratamento do documento anexado.
	campoArquivo := map[string]string{
		aggregates.CampoEdicaoBI:         aggregates.CampoArquivoBIEstudante,
		aggregates.CampoEdicaoPassaporte: aggregates.CampoArquivoPassaporteEstudante,
	}[sol.Campo]
	var documentoNovo *aggregates.DocumentoMatricula
	var antigos []aggregates.DocumentoMatricula
	if campoArquivo != "" {
		for _, campo := range []string{aggregates.CampoArquivoBIEstudante, aggregates.CampoArquivoPassaporteEstudante} {
			if d, ok := agg.Documentos[campo]; ok {
				antigos = append(antigos, d)
			}
		}
		doc, err := promoverDocumentoParaOficial(c, sol.CodigoAcademia, sol.CodigoEstudante, sol.DocumentoTemporarioPath, campoArquivo)
		if err != nil {
			utils.RespondWithInternalError(c, fmt.Errorf("falha ao promover o documento de identificação: %w", err))
			return err
		}
		documentoNovo = doc
	}

	switch sol.Campo {
	case aggregates.CampoEdicaoNome:
		err = agg.AlterarNomePorSolicitacao(sol.ValorSolicitado, sol.CodigoSolicitacao, decididoPor)
	case aggregates.CampoEdicaoBI:
		err = agg.AlterarBilheteIdentidadePorSolicitacao(sol.ValorSolicitado, sol.CodigoSolicitacao, decididoPor, documentoNovo)
	case aggregates.CampoEdicaoPassaporte:
		err = agg.AlterarPassaportePorSolicitacao(sol.ValorSolicitado, sol.CodigoSolicitacao, decididoPor, documentoNovo)
	case aggregates.CampoEdicaoDataNascimento:
		dt, _ := time.Parse("2006-01-02", sol.ValorSolicitado)
		// Tarefa 149: a nova data não pode deixar o estudante mais velho (ou da mesma idade)
		// que o encarregado.
		if enc, errEnc := apoio.GetContasProjection(c).EncarregadoDoEstudante(agg.ID); errEnc == nil && enc != nil {
			if nasc, errNasc := apoio.ParseDataNascimento(strings.TrimSpace(enc.DataNascimento)[:min(10, len(strings.TrimSpace(enc.DataNascimento)))]); errNasc == nil {
				err = apoio.ValidarEncarregadoMaisVelho(nasc, dt)
			}
		}
		if err == nil {
			err = agg.AlterarDataNascimentoPorSolicitacao(dt, sol.CodigoSolicitacao, decididoPor)
		}
	}
	if err != nil {
		limparDocumentoOrfao(c, documentoNovo, sol.CodigoSolicitacao, "erro de validação")
		utils.RespondWithValidationError(c, err)
		return err
	}
	// Bug: uma edição aprovada (ex.: bilhete_identidade ou bilhete_identidade_
	// encarregado, cujo documento acaba de ser promovido a oficial acima)
	// pode ser exatamente a pendência que faltava para um estudante
	// 'pendente_documentos'. Sem este passo, o
	// campo/documento era atualizado mas o status ficava 'pendente_documentos'
	// para sempre, mesmo com todos os documentos obrigatórios completos.
	// CompletarDocumentosPendentes já faz a verificação correta (só ativa se
	// TODOS os documentos exigidos por ValidarDocumentosMatricula estiverem
	// presentes) e é seguro chamar com um mapa vazio: reutiliza agg.Documentos
	// (já com o documento desta edição, se houver) sem sobrescrever nada. Se
	// ainda faltar algo, o método retorna erro e o estudante simplesmente
	// continua pendente — não é uma falha da aprovação em si, por isso o erro
	// é ignorado aqui (apenas logado) e não interrompe o fluxo.
	encPendente, errEnc := apoio.DocumentoDoEncarregadoPendente(c, est)
	if errEnc != nil {
		log.Printf("[WARN] documento do encarregado do estudante %s: %v", sol.CodigoEstudante, errEnc)
		encPendente = true
	}
	if agg.Status == "pendente_documentos" && !encPendente {
		if academiaUUID, parseErr := uuid.Parse(decididoPor); parseErr == nil {
			if err := agg.CompletarDocumentosPendentes(map[string]aggregates.DocumentoMatricula{}, academiaUUID); err != nil {
				log.Printf("[INFO] estudante %s segue pendente_documentos após edição de %s: %v", sol.CodigoEstudante, sol.Campo, err)
			}
		} else {
			log.Printf("[WARN] não foi possível verificar conclusão de documentos pendentes do estudante %s: decididoPor %q inválido: %v", sol.CodigoEstudante, decididoPor, parseErr)
		}
	}
	audit := db.AuditContext{UserID: decididoPor, UserType: "academia", IP: c.ClientIP()}
	if err := apoio.GetRepository(c).SaveWithAudit(agg, audit); err != nil {
		limparDocumentoOrfao(c, documentoNovo, sol.CodigoSolicitacao, "erro ao salvar solicitação")
		utils.RespondWithInternalError(c, err)
		return err
	}
	// Só remove o documento anterior DEPOIS do evento confirmado no ledger.
	if documentoNovo != nil {
		removerDocumentosSubstituidos(c, antigos, documentoNovo.Path, sol.CodigoEstudante)
	}
	return nil
}

func removerDocumentosSubstituidos(c *gin.Context, antigos []aggregates.DocumentoMatricula, novoPath, codigoEstudante string) {
	p := apoio.GetStorageProvider(c)
	if p == nil {
		return
	}
	for _, antigo := range antigos {
		if strings.TrimSpace(antigo.Path) == "" || antigo.Path == novoPath {
			continue
		}
		if err := p.Delete(antigo.Path); err != nil {
			log.Printf("[WARN] falha ao remover documento anterior %s do estudante %s: %v", antigo.Path, codigoEstudante, err)
		}
	}
}

// promoverDocumentoParaOficial copia (Read + Upload) o documento temporário
// de uma solicitação de edição de documento de identificação (tipoDocumento:
// "bi_estudante" ou "passaporte_estudante")
// para o caminho definitivo dos documentos de identificação do estudante —
// o mesmo padrão usado no cadastro (ver storagePathDocumentoEstudante), com
// um DocumentoID novo. Copia em vez de mover para que o documento temporário
// original só seja removido depois de o evento de aprovação ser gravado com
// sucesso (ver aplicarEdicaoAprovada); assim, uma falha após a cópia não
// perde o arquivo original nem deixa o estudante sem o documento de BI.
func promoverDocumentoParaOficial(c *gin.Context, codigoAcademia, codigoEstudante, tempPath, tipoDocumento string) (*aggregates.DocumentoMatricula, error) {
	provider := apoio.GetStorageProvider(c)
	if provider == nil {
		return nil, fmt.Errorf("storage não configurado")
	}
	rc, err := provider.Read(tempPath)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler documento temporário: %w", err)
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler documento temporário: %w", err)
	}
	downloadURL := apoio.EstudanteDocumentoDownloadURL(codigoEstudante, tipoDocumento)
	_, doc := apoio.DocumentoMatriculaNormalizado(tipoDocumento, "", downloadURL, "", "")
	destPath := fmt.Sprintf("%s/estudantes/%s/documentos/identificacao/%s/%s.pdf", codigoAcademia, codigoEstudante, doc.Tipo, doc.DocumentoID)
	stored, err := provider.Upload(destPath, bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("falha ao gravar documento definitivo: %w", err)
	}
	doc.Path = stored.Path
	doc.FileURL = stored.FileURL
	return &doc, nil
}

// limparDocumentoOrfao remove (best-effort) uma cópia de documento já
// promovida para o caminho definitivo quando um passo POSTERIOR falha (a
// alteração no aggregate ou a gravação do evento) — evita deixar um arquivo
// órfão sem nenhuma referência no ledger. Não fatal: falha aqui só gera log.
func limparDocumentoOrfao(c *gin.Context, documento *aggregates.DocumentoMatricula, codigoSolicitacao, motivo string) {
	if documento == nil {
		return
	}
	p := apoio.GetStorageProvider(c)
	if p == nil {
		return
	}
	if err := p.Delete(documento.Path); err != nil {
		log.Printf("[WARN] falha ao limpar documento de BI órfão %s (solicitação %s, %s): %v", documento.Path, codigoSolicitacao, motivo, err)
	}
}

// (Parte 5) PUT /estudante/encarregado/telefone foi removida: o telefone do
// encarregado pertence à CONTA do encarregado (PUT /me/telefone) ou é trocado
// pela academia (PUT /academia/estudante/:codigo/encarregado).

func ListarSolicitacoesEdicaoEstudante(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	est, err := apoio.GetEstudanteProjection(c).GetByID(userID)
	if err != nil || est == nil {
		utils.RespondWithNotFoundError(c, "estudante")
		return
	}
	listarSolicitacoesEdicao(c, "", "", est.CodigoEstudante)
}

func ListarSolicitacoesEdicaoAcademia(c *gin.Context) {
	academiaID, _ := middleware.GetUserID(c)
	ac, err := apoio.GetAcademiaProjection(c).GetByID(academiaID)
	if err != nil || ac == nil {
		utils.RespondWithForbiddenError(c, "instituição inválida")
		return
	}
	listarSolicitacoesEdicao(c, ac.CodigoAcademia, c.Query("codigo_estudante"), "")
}

func listarSolicitacoesEdicao(c *gin.Context, codigoAcademia, codigoEstudanteForcado, codigoEstudanteProprio string) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	codigoEstudante := codigoEstudanteForcado
	if codigoEstudanteProprio != "" {
		codigoEstudante = codigoEstudanteProprio
	}
	itens, err := apoio.GetSolicitacaoEdicaoDadoEstudanteProjection(c).List(c.Query("status"), c.Query("campo"), codigoEstudante, codigoAcademia, limit, offset)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	academiaURL := codigoAcademia != ""
	for i := range itens {
		itens[i].Documento = apoio.DocumentoSolicitacaoEdicao(itens[i], academiaURL)
	}
	c.JSON(http.StatusOK, gin.H{"solicitacoes": itens, "limit": limit, "offset": offset, "total": len(itens)})
}

func validarValorSolicitadoEdicao(c *gin.Context, est *projections.EstudanteDTO, campo, novo string) (string, string, error) {
	if novo == "" {
		err := fmt.Errorf("novo_valor é obrigatório")
		utils.RespondWithValidationError(c, err)
		return "", "", err
	}
	atual := ""
	switch campo {
	case aggregates.CampoEdicaoNome:
		atual = est.Nome
		if err := utils.ValidateNomeEstudante(novo); err != nil {
			utils.RespondWithValidationError(c, err)
			return "", "", err
		}
	case aggregates.CampoEdicaoBI, aggregates.CampoEdicaoPassaporte:
		tipo, existe := aggregates.TipoDocumentoBI, apoio.GetEstudanteProjection(c).BilheteIdentidadeExists
		if est.BilheteIdentidade != nil && campo == aggregates.CampoEdicaoBI {
			atual = *est.BilheteIdentidade
		}
		if campo == aggregates.CampoEdicaoPassaporte {
			tipo, existe = aggregates.TipoDocumentoPassaporte, apoio.GetEstudanteProjection(c).PassaporteExists
			if est.Passaporte != nil {
				atual = *est.Passaporte
			}
		}
		normalizado, err := aggregates.NormalizarNumeroDocumento(tipo, novo)
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return "", "", err
		}
		novo = normalizado
		// Passar a usar passaporte exige que a academia atual o aceite; quem já o
		// usa continua a poder atualizá-lo.
		vinculado := est.Status == "ativo" || est.Status == "pendente_documentos"
		if tipo == aggregates.TipoDocumentoPassaporte && est.Passaporte == nil && vinculado && est.CodigoAcademia != nil {
			aceita, err := apoio.AcademiaAceitaPassaporte(c.Request.Context(), apoio.GetDbClient(c), *est.CodigoAcademia)
			if err != nil {
				utils.RespondWithInternalError(c, err)
				return "", "", err
			}
			if !aceita {
				err := errors.New(apoio.MensagemPassaporteDesativado)
				utils.RespondWithValidationError(c, err)
				return "", "", err
			}
		}
		if ja, err := existe(novo, est.CodigoEstudante); err != nil {
			utils.RespondWithInternalError(c, err)
			return "", "", err
		} else if ja {
			err := fmt.Errorf("%s já usado por outro estudante", campo)
			utils.RespondWithValidationError(c, err)
			return "", "", err
		}
		enc, err := apoio.GetContasProjection(c).EncarregadoDoEstudante(est.ID)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return "", "", err
		}
		if enc != nil && enc.Documento != nil && enc.Documento.Tipo == tipo && strings.EqualFold(enc.Documento.Numero, novo) {
			err := fmt.Errorf("o documento do estudante e o do encarregado não podem ser iguais")
			utils.RespondWithValidationError(c, err)
			return "", "", err
		}
	case aggregates.CampoEdicaoDataNascimento:
		atual = est.DataNascimento.Format("2006-01-02")
		dt, err := time.Parse("2006-01-02", novo)
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return "", "", err
		}
		if err := aggregates.ValidarDataNascimentoPublic(dt); err != nil {
			utils.RespondWithValidationError(c, err)
			return "", "", err
		}
		novo = dt.Format("2006-01-02")
	default:
		err := fmt.Errorf("campo inválido")
		utils.RespondWithValidationError(c, err)
		return "", "", err
	}
	if strings.EqualFold(strings.TrimSpace(atual), strings.TrimSpace(novo)) {
		err := fmt.Errorf("novo_valor deve ser diferente do valor atual")
		utils.RespondWithValidationError(c, err)
		return "", "", err
	}
	return atual, novo, nil
}

func generateUniqueCodigoSolicitacaoEdicao(client *db.Client) (string, error) {
	for i := 0; i < 20; i++ {
		code, err := apoio.GerarCodigoSolicitacao()
		if err != nil {
			return "", err
		}
		var exists bool
		if err := client.DB().QueryRow(`SELECT EXISTS(SELECT 1 FROM projection_solicitacoes_edicao_dados_estudante WHERE codigo_solicitacao=$1)`, code).Scan(&exists); err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", fmt.Errorf("não foi possível gerar codigo_solicitacao único")
}

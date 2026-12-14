package avaliacoes

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/storage"
	"spuri/internal/utils"
)

// Tarefa 148 — Guia de avaliação final do ensino superior.
//
// Cada instituição de ensino superior envia um PDF que explica como faz a
// avaliação final (provas parcelares, exame final, recurso, funcionamento das
// cadeiras…). O documento é SÓ PARA LEITURA: o conteúdo nunca afeta o cálculo.
// Qualquer administrador do Spuri pode baixá-lo.
//
// Tarefa 149: é UM arquivo por academia — um envio novo SUBSTITUI o anterior (na Tarefa
// 148 guardavam-se versões; o dono do produto simplificou). `versao` é só o contador de
// envios; cada envio fica na auditoria (antes/depois, sha256). Tabela CRUD
// guias_avaliacao_final, com auditoria na mesma transação (regra 17).
//
//	POST /academia/avaliacao-final/guia                      (multipart, campo "guia")
//	GET  /academia/avaliacao-final/guia                      metadados do guia atual
//	GET  /academia/avaliacao-final/guia/download[?versao=N]
//	GET  /dominis/avaliacao-final/guias                      lista (qualquer admin)
//	GET  /dominis/avaliacao-final/guias/:codigo_academia/download[?versao=N]

const entidadeGuiaAvaliacaoFinal = "GuiaAvaliacaoFinal"

// GuiaAvaliacaoFinal é uma versão do guia.
type GuiaAvaliacaoFinal struct {
	ID             uuid.UUID `db:"id" json:"id"`
	CodigoAcademia string    `db:"codigo_academia" json:"codigo_academia"`
	Versao         int       `db:"versao" json:"versao"`
	NomeArquivo    string    `db:"nome_arquivo" json:"nome_arquivo"`
	CaminhoStorage string    `db:"caminho_storage" json:"-"`
	TamanhoBytes   int64     `db:"tamanho_bytes" json:"tamanho_bytes"`
	SHA256         string    `db:"sha256" json:"sha256"`
	EnviadoPorID   uuid.UUID `db:"enviado_por_id" json:"enviado_por_id"`
	EnviadoPorTipo string    `db:"enviado_por_tipo" json:"enviado_por_tipo"`
	EnviadoEm      time.Time `db:"enviado_em" json:"enviado_em"`
}

const colunasGuia = `id, codigo_academia, versao, nome_arquivo, caminho_storage, tamanho_bytes, sha256, enviado_por_id, enviado_por_tipo, enviado_em`

// caminhoGuia leva o início do hash no nome: o arquivo novo nunca colide com o que vai
// ser substituído, e só este é apagado depois da troca.
func caminhoGuia(codigoAcademia, sha256 string) string {
	return fmt.Sprintf("%s/Documentação formal/guia_avaliacao_final_%s_%s.pdf", codigoAcademia, codigoAcademia, sha256[:10])
}

func nomeArquivoSeguro(nome string) string {
	nome = strings.TrimSpace(nome)
	nome = strings.NewReplacer("/", "_", "\\", "_", "\x00", "_", "\"", "_", "'", "_").Replace(nome)
	if len(nome) > 200 {
		nome = nome[len(nome)-200:]
	}
	if nome == "" {
		return "guia.pdf"
	}
	return nome
}

func guiaAtual(c *gin.Context, codigo string) (*GuiaAvaliacaoFinal, error) {
	var g GuiaAvaliacaoFinal
	err := apoio.GetDbClient(c).DB().Get(&g, `SELECT `+colunasGuia+` FROM guias_avaliacao_final WHERE codigo_academia = $1 ORDER BY versao DESC LIMIT 1`, codigo)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &g, err
}

func guiaPorVersao(c *gin.Context, codigo string, versaoTxt string) (*GuiaAvaliacaoFinal, error) {
	if strings.TrimSpace(versaoTxt) == "" {
		return guiaAtual(c, codigo)
	}
	v, err := strconv.Atoi(versaoTxt)
	if err != nil || v < 1 {
		return nil, fmt.Errorf("versao inválida")
	}
	// Só existe o guia atual: um número de envio antigo já não tem arquivo.
	g, err := guiaAtual(c, codigo)
	if err != nil || g == nil || g.Versao != v {
		return nil, err
	}
	return g, nil
}

func streamGuia(c *gin.Context, g *GuiaAvaliacaoFinal) {
	campo := fmt.Sprintf("guia_avaliacao_final_%s_v%d", g.CodigoAcademia, g.Versao)
	apoio.StreamDocumento(c, campo, aggregates.DocumentoMatricula{Path: g.CaminhoStorage, Tipo: "pdf"})
}

// EnviarGuiaAvaliacaoFinal — POST /academia/avaliacao-final/guia
func EnviarGuiaAvaliacaoFinal(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	academia, err := apoio.GetAcademiaProjection(c).GetByID(userID)
	if err != nil || academia == nil {
		utils.RespondWithNotFoundError(c, "academia")
		return
	}
	if academia.Nivel != "superior" {
		utils.RespondWithValidationError(c, fmt.Errorf("o guia de avaliação final é só das instituições de ensino superior"))
		return
	}
	fh, err := c.FormFile("guia")
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("envie o PDF no campo 'guia' (multipart/form-data)"))
		return
	}
	pdf, err := apoio.ReadAndValidatePDF("guia", fh)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	soma := sha256.Sum256(pdf.Data)
	hash := hex.EncodeToString(soma[:])

	atual, err := guiaAtual(c, academia.CodigoAcademia)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if atual != nil && atual.SHA256 == hash {
		utils.RespondWithConflictError(c, "este arquivo já é a versão atual do guia")
		return
	}

	provider := apoio.GetStorageProvider(c)
	if provider == nil {
		p, errP := storage.NewStorageProvider()
		if errP != nil {
			utils.RespondWithError(c, http.StatusServiceUnavailable, errP.Error(), errP)
			return
		}
		provider = p
	}
	client := apoio.GetDbClient(c)
	audit := db.AuditContext{UserID: userID.String(), UserType: "academia", IP: c.ClientIP()}
	var ator *db.AtorAuditoria
	enviadoPorID, enviadoPorTipo := userID, "academia"
	if id, tipo, atua := middleware.GetAtor(c); atua {
		ator = &db.AtorAuditoria{ID: id.String(), Tipo: tipo}
		enviadoPorID, enviadoPorTipo = id, tipo
	}

	var criada GuiaAvaliacaoFinal
	var caminhoEnviado, caminhoAntigo string
	substituiu := false
	err = client.ComAuditoriaComAtor(c.Request.Context(), audit, ator, func(tx *sqlx.Tx, aud *db.Auditor) error {
		// Um envio por vez por academia.
		if _, err := tx.ExecContext(c.Request.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "guia_af:"+academia.CodigoAcademia); err != nil {
			return err
		}
		var anterior GuiaAvaliacaoFinal
		temAnterior := true
		if err := tx.GetContext(c.Request.Context(), &anterior, `SELECT `+colunasGuia+` FROM guias_avaliacao_final WHERE codigo_academia = $1`, academia.CodigoAcademia); err != nil {
			if err != sql.ErrNoRows {
				return err
			}
			temAnterior = false
		}
		envio := 1
		if temAnterior {
			envio = anterior.Versao + 1
			caminhoAntigo = anterior.CaminhoStorage
		}
		caminho := caminhoGuia(academia.CodigoAcademia, hash)
		dir := fmt.Sprintf("%s/Documentação formal", academia.CodigoAcademia)
		if err := provider.EnsureDir(dir); err != nil {
			return err
		}
		if _, err := provider.Upload(caminho, bytes.NewReader(pdf.Data), pdf.Size); err != nil {
			return fmt.Errorf("falha no upload do guia: %w", err)
		}
		caminhoEnviado = caminho
		criada = GuiaAvaliacaoFinal{
			ID: uuid.New(), CodigoAcademia: academia.CodigoAcademia, Versao: envio,
			NomeArquivo: nomeArquivoSeguro(fh.Filename), CaminhoStorage: caminho, TamanhoBytes: pdf.Size, SHA256: hash,
			EnviadoPorID: enviadoPorID, EnviadoPorTipo: enviadoPorTipo,
		}
		acao := "GuiaAvaliacaoFinalEnviado"
		var antes map[string]any
		if temAnterior {
			criada.ID = anterior.ID
			acao, substituiu = "GuiaAvaliacaoFinalSubstituido", true
			antes = map[string]any{"envio": anterior.Versao, "tamanho_bytes": anterior.TamanhoBytes, "sha256": anterior.SHA256, "nome_arquivo": anterior.NomeArquivo}
			if err := tx.GetContext(c.Request.Context(), &criada.EnviadoEm, `
				UPDATE guias_avaliacao_final SET versao = $2, nome_arquivo = $3, caminho_storage = $4, tamanho_bytes = $5, sha256 = $6,
				       enviado_por_id = $7, enviado_por_tipo = $8, enviado_em = now()
				 WHERE id = $1 RETURNING enviado_em`,
				criada.ID, criada.Versao, criada.NomeArquivo, criada.CaminhoStorage, criada.TamanhoBytes, criada.SHA256, criada.EnviadoPorID, criada.EnviadoPorTipo); err != nil {
				return err
			}
		} else if err := tx.GetContext(c.Request.Context(), &criada.EnviadoEm, `
			INSERT INTO guias_avaliacao_final (id, codigo_academia, versao, nome_arquivo, caminho_storage, tamanho_bytes, sha256, enviado_por_id, enviado_por_tipo)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING enviado_em`,
			criada.ID, criada.CodigoAcademia, criada.Versao, criada.NomeArquivo, criada.CaminhoStorage, criada.TamanhoBytes, criada.SHA256, criada.EnviadoPorID, criada.EnviadoPorTipo); err != nil {
			return err
		}
		return aud.Registrar(c.Request.Context(), db.EntradaAuditoria{
			EntidadeTipo: entidadeGuiaAvaliacaoFinal, EntidadeID: criada.ID.String(), AcademiaID: academia.ID.String(),
			Acao:   acao,
			Antes:  antes,
			Depois: map[string]any{"envio": criada.Versao, "tamanho_bytes": criada.TamanhoBytes, "sha256": criada.SHA256, "nome_arquivo": criada.NomeArquivo},
		})
	})
	if err != nil {
		if caminhoEnviado != "" {
			if errDel := provider.Delete(caminhoEnviado); errDel != nil {
				log.Printf("[WARN] guia órfão no storage (%s): %v", caminhoEnviado, errDel)
			}
		}
		utils.RespondWithInternalError(c, err)
		return
	}
	// O arquivo substituído sai do storage só depois de a troca estar gravada.
	if substituiu && caminhoAntigo != "" && caminhoAntigo != caminhoEnviado {
		if errDel := provider.Delete(caminhoAntigo); errDel != nil {
			log.Printf("[WARN] guia antigo não removido do storage (%s): %v", caminhoAntigo, errDel)
		}
	}
	mensagem := "guia de avaliação final enviado com sucesso"
	status := http.StatusCreated
	if substituiu {
		mensagem, status = "guia de avaliação final substituído com sucesso", http.StatusOK
	}
	c.JSON(status, gin.H{"message": mensagem, "data": criada})
}

// ObterGuiaAvaliacaoFinal — GET /academia/avaliacao-final/guia
func ObterGuiaAvaliacaoFinal(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	academia, err := apoio.GetAcademiaProjection(c).GetByID(userID)
	if err != nil || academia == nil {
		utils.RespondWithNotFoundError(c, "academia")
		return
	}
	atual, err := guiaAtual(c, academia.CodigoAcademia)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	// `versoes` fica na resposta só por compatibilidade com o front da Tarefa 52: agora tem
	// no máximo o guia atual (um arquivo por academia).
	versoes := []GuiaAvaliacaoFinal{}
	if atual != nil {
		versoes = append(versoes, *atual)
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"aplicavel": academia.Nivel == "superior",
		"atual":     atual,
		"versoes":   versoes,
	}})
}

// BaixarGuiaAvaliacaoFinalAcademia — GET /academia/avaliacao-final/guia/download
func BaixarGuiaAvaliacaoFinalAcademia(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	academia, err := apoio.GetAcademiaProjection(c).GetByID(userID)
	if err != nil || academia == nil {
		utils.RespondWithNotFoundError(c, "academia")
		return
	}
	g, err := guiaPorVersao(c, academia.CodigoAcademia, c.Query("versao"))
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	if g == nil {
		utils.RespondWithNotFoundError(c, "guia de avaliação final")
		return
	}
	streamGuia(c, g)
}

// ListarGuiasAvaliacaoFinalAdmin — GET /dominis/avaliacao-final/guias
// Qualquer administrador. Devolve, por academia, a versão atual do guia e a
// identificação da academia. Filtro opcional: ?codigo_academia=.
func ListarGuiasAvaliacaoFinalAdmin(c *gin.Context) {
	type linha struct {
		GuiaAvaliacaoFinal
		NomeAcademia string `db:"nome_academia" json:"nome_academia"`
		TotalVersoes int    `db:"total_versoes" json:"total_versoes"`
	}
	args := []any{}
	filtro := ""
	if cod := strings.TrimSpace(c.Query("codigo_academia")); cod != "" {
		filtro = ` AND g.codigo_academia = $1`
		args = append(args, cod)
	}
	itens := []linha{}
	err := apoio.GetDbClient(c).DB().Select(&itens, `
		SELECT g.id, g.codigo_academia, g.versao, g.nome_arquivo, g.caminho_storage, g.tamanho_bytes, g.sha256,
		       g.enviado_por_id, g.enviado_por_tipo, g.enviado_em,
		       COALESCE(a.nome, '') AS nome_academia,
		       1 AS total_versoes
		  FROM guias_avaliacao_final g
		  LEFT JOIN projection_academias a ON a.codigo_academia = g.codigo_academia
		 WHERE g.versao = (SELECT MAX(versao) FROM guias_avaliacao_final m WHERE m.codigo_academia = g.codigo_academia)`+filtro+`
		 ORDER BY a.nome NULLS LAST, g.codigo_academia`, args...)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": itens, "total": len(itens)})
}

// BaixarGuiaAvaliacaoFinalAdmin — GET /dominis/avaliacao-final/guias/:codigo_academia/download
func BaixarGuiaAvaliacaoFinalAdmin(c *gin.Context) {
	g, err := guiaPorVersao(c, strings.TrimSpace(c.Param("codigo_academia")), c.Query("versao"))
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	if g == nil {
		utils.RespondWithNotFoundError(c, "guia de avaliação final")
		return
	}
	streamGuia(c, g)
}

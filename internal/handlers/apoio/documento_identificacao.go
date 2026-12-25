package apoio

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/projections"
	"spuri/internal/storage"
)

// Plano de Atualizações 2, Parte 9 — documento de identificação (BI ou
// passaporte) do estudante e do encarregado.

const MensagemPassaporteDesativado = "esta instituição não aceita passaporte como documento de identificação: use o bilhete de identidade"

// CampoDocumentoEncarregadoFaltante é o item de documentos_faltantes quando a
// CONTA do encarregado ainda não tem o documento.
const CampoDocumentoEncarregadoFaltante = "documento_encarregado"

// AcademiaAceitaPassaporte lê a configuração da academia (padrão: aceita).
func AcademiaAceitaPassaporte(ctx context.Context, client *db.Client, codigoAcademia string) (bool, error) {
	var aceita bool
	err := client.DB().QueryRowContext(ctx, `SELECT aceita_passaporte FROM academia_config_documentos WHERE codigo_academia = $1`, codigoAcademia).Scan(&aceita)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return aceita, err
}

// StorageDaRequisicao devolve o provedor de armazenamento configurado.
func StorageDaRequisicao(c *gin.Context) (storage.StorageProvider, error) {
	if p := GetStorageProvider(c); p != nil {
		return p, nil
	}
	return storage.NewStorageProvider()
}

// ArmazenarDocumentoEncarregado grava o PDF na pasta da CONTA do encarregado.
// O download_url não é guardado: depende de quem consulta.
func ArmazenarDocumentoEncarregado(provider storage.StorageProvider, codigoEncarregado, tipo string, pdf UploadedPDF) (aggregates.DocumentoMatricula, error) {
	doc := aggregates.DocumentoMatricula{DocumentoID: uuid.NewString(), Tipo: tipo, Nivel: "identificacao", Versao: 1}
	dir := fmt.Sprintf("encarregados/%s/identificacao/%s", codigoEncarregado, tipo)
	if err := provider.EnsureDir(dir); err != nil {
		return doc, err
	}
	stored, err := provider.Upload(fmt.Sprintf("%s/%s.pdf", dir, doc.DocumentoID), bytes.NewReader(pdf.Data), pdf.Size)
	if err != nil {
		return doc, err
	}
	doc.Path, doc.FileURL = stored.Path, stored.FileURL
	return doc, nil
}

// ResumoDocumentoEncarregado é o que as respostas mostram do documento.
// downloadURL vazio = quem consulta não pode baixar o PDF.
func ResumoDocumentoEncarregado(d *aggregates.DocumentoIdentificacao, downloadURL string) gin.H {
	if d == nil {
		return gin.H{"tipo": nil, "numero": nil, "completo": false}
	}
	h := gin.H{"tipo": d.Tipo, "numero": d.Numero, "completo": d.Completo()}
	if downloadURL != "" && d.Completo() {
		h["download_url"] = downloadURL
	}
	return h
}

// DocumentoDoEncarregadoPendente diz se um estudante do nível escolar ainda não
// tem, pela conta do encarregado, o documento completo exigido na matrícula.
func DocumentoDoEncarregadoPendente(c *gin.Context, est *projections.EstudanteDTO) (bool, error) {
	escolar := (est.AnoEscolar != nil && *est.AnoEscolar != "") || (est.AnoEscolarMedio != nil && *est.AnoEscolarMedio != "")
	if !escolar || (est.AnoSuperior != nil && *est.AnoSuperior != "") {
		return false, nil
	}
	enc, err := GetContasProjection(c).EncarregadoDoEstudante(est.ID)
	if err != nil {
		return false, err
	}
	return enc == nil || !enc.Documento.Completo(), nil
}

// AtivarPendentesDoEncarregado reavalia os estudantes "pendente de documentos"
// desta academia cujo encarregado acaba de ganhar o documento. Só ativa quem não
// tem mais nada em falta. Devolve quantos foram ativados.
func AtivarPendentesDoEncarregado(c *gin.Context, encarregadoID, academiaID uuid.UUID, codigoAcademia string, audit db.AuditContext) int {
	var ids []uuid.UUID
	if err := GetDbClient(c).DB().Select(&ids, `
		SELECT e.id FROM projection_encarregado_educandos x
		  JOIN projection_estudantes e ON e.id = x.estudante_id
		 WHERE x.encarregado_id = $1 AND x.desvinculado_em IS NULL
		   AND e.codigo_academia = $2 AND e.status = 'pendente_documentos'`, encarregadoID, codigoAcademia); err != nil {
		log.Printf("[WARN] reavaliação de pendentes do encarregado %s: %v", encarregadoID, err)
		return 0
	}
	ativados := 0
	for _, id := range ids {
		agg, err := GetRepository(c).Load(id, "Estudante")
		if err != nil {
			log.Printf("[WARN] reavaliação do estudante %s: %v", id, err)
			continue
		}
		est, ok := agg.(*aggregates.Estudante)
		if !ok || est.CompletarDocumentosPendentes(map[string]aggregates.DocumentoMatricula{}, academiaID) != nil {
			continue // ainda falta outro documento do próprio estudante
		}
		if err := GetRepository(c).SaveWithAudit(est, audit); err != nil {
			log.Printf("[WARN] ativar estudante %s: %v", id, err)
			continue
		}
		ativados++
	}
	return ativados
}

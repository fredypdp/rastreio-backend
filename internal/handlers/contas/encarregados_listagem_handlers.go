package contas

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/handlers/apoio"
	"spuri/internal/utils"
)

// Plano de Atualizações 2, Parte 15 — página dos encarregados. Visão da academia
// (só os ligados a ela, por período de vínculo: regra 21) e da administração.

// periodosComAcademia: cada interseção vínculo encarregado↔educando ×
// educando↔academia ($1), a mesma conta de apoio.PeriodosDaAcademiaComEncarregado.
const periodosComAcademia = `
	SELECT ee.encarregado_id, ee.estudante_id, ee.relacao, ee.relacao_outro,
	       GREATEST(ee.vinculado_em, ev.vinculado_em) AS inicio,
	       CASE WHEN ee.desvinculado_em IS NULL THEN ev.desvinculado_em
	            WHEN ev.desvinculado_em IS NULL THEN ee.desvinculado_em
	            ELSE LEAST(ee.desvinculado_em, ev.desvinculado_em) END AS fim
	  FROM projection_encarregado_educandos ee
	  JOIN projection_estudante_vinculos ev ON ev.estudante_id = ee.estudante_id AND ev.codigo_academia = $1
	 WHERE GREATEST(ee.vinculado_em, ev.vinculado_em)
	       <= LEAST(COALESCE(ee.desvinculado_em, 'infinity'), COALESCE(ev.desvinculado_em, 'infinity'))`

func paginacao(c *gin.Context) (page, limit, offset int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit, (page - 1) * limit
}

type linhaEncarregado struct {
	ID              uuid.UUID      `db:"id"`
	Codigo          string         `db:"codigo"`
	Nome            string         `db:"nome"`
	Telefone        sql.NullString `db:"telefone"`
	Email           sql.NullString `db:"email"`
	Status          string         `db:"status"`
	DocumentoTipo   sql.NullString `db:"documento_tipo"`
	DocumentoNumero sql.NullString `db:"documento_numero"`
	DocumentoOk     bool           `db:"documento_ok"`
	Atual           bool           `db:"atual"`
	Educandos       int            `db:"total_educandos"`
	Total           int            `db:"total"`
}

func (l linhaEncarregado) documento() gin.H {
	if !l.DocumentoTipo.Valid {
		return gin.H{"tipo": nil, "numero": nil, "completo": false}
	}
	return gin.H{"tipo": l.DocumentoTipo.String, "numero": l.DocumentoNumero.String, "completo": l.DocumentoOk}
}

const colunasListagem = `c.id, c.codigo, c.nome, c.telefone, c.email, c.status, c.documento_tipo, c.documento_numero,
	(c.documento_numero IS NOT NULL AND c.documento_arquivo IS NOT NULL) AS documento_ok`

// ListarEncarregadosAcademia — GET /academia/encarregados?busca=&vinculo=atuais|anteriores|todos&status=
func ListarEncarregadosAcademia(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	page, limit, offset := paginacao(c)
	vinculo := c.DefaultQuery("vinculo", "atuais")
	filtroVinculo := map[string]string{"atuais": "g.atual", "anteriores": "NOT g.atual", "todos": "TRUE"}[vinculo]
	if filtroVinculo == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("vinculo deve ser atuais, anteriores ou todos"))
		return
	}
	args := []any{ac.Codigo}
	where := []string{filtroVinculo, "c.tipo = 'encarregado'", "c.status <> 'deletado'"}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		args = append(args, status)
		where = append(where, fmt.Sprintf("(g.atual AND c.status = $%d)", len(args)))
	}
	if busca := strings.TrimSpace(c.Query("busca")); busca != "" {
		args = append(args, "%"+busca+"%")
		// Contato e documento atuais só servem de busca enquanto o vínculo é atual.
		where = append(where, fmt.Sprintf("(c.nome ILIKE $%[1]d OR c.codigo ILIKE $%[1]d OR (g.atual AND (c.telefone ILIKE $%[1]d OR c.email ILIKE $%[1]d OR c.documento_numero ILIKE $%[1]d)))", len(args)))
	}
	args = append(args, limit, offset)
	var linhas []linhaEncarregado
	err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &linhas, `
		WITH p AS (`+periodosComAcademia+`),
		g AS (
			SELECT encarregado_id, bool_or(fim IS NULL) AS atual,
			       COUNT(DISTINCT estudante_id) FILTER (WHERE fim IS NULL) AS total_educandos
			  FROM p GROUP BY encarregado_id
		)
		SELECT `+colunasListagem+`, g.atual, g.total_educandos, COUNT(*) OVER() AS total
		  FROM g JOIN projection_contas_pessoa c ON c.id = g.encarregado_id
		 WHERE `+strings.Join(where, " AND ")+`
		 ORDER BY c.nome, c.codigo
		 LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	saida, total := []gin.H{}, 0
	for _, l := range linhas {
		total = l.Total
		item := gin.H{"codigo": l.Codigo, "nome": l.Nome, "vinculo": "anterior"}
		if l.Atual {
			item = gin.H{
				"id": l.ID, "codigo": l.Codigo, "nome": l.Nome, "vinculo": "atual",
				"telefone": l.Telefone.String, "email": l.Email.String, "status": l.Status,
				"documento": l.documento(), "total_educandos": l.Educandos,
			}
		}
		saida = append(saida, item)
	}
	c.JSON(http.StatusOK, gin.H{"data": saida, "total": total, "page": page, "limit": limit})
}

type linhaEducando struct {
	Codigo         string     `db:"codigo_estudante"`
	Nome           string     `db:"nome"`
	Status         string     `db:"status"`
	CodigoAcademia *string    `db:"codigo_academia"`
	Relacao        *string    `db:"relacao"`
	RelacaoOutro   *string    `db:"relacao_outro"`
	Inicio         time.Time  `db:"inicio"`
	Fim            *time.Time `db:"fim"`
}

type linhaAResolver struct {
	CodigoEstudante string  `db:"codigo_estudante" json:"codigo_estudante"`
	CodigoAcademia  *string `db:"codigo_academia" json:"codigo_academia,omitempty"`
	Numero          *string `db:"numero" json:"numero"`
	Motivo          string  `db:"motivo" json:"motivo"`
}

func documentosAResolver(c *gin.Context, encarregadoID *uuid.UUID, codigoAcademia string) ([]linhaAResolver, error) {
	lista := []linhaAResolver{}
	err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &lista, `
		SELECT codigo_estudante, codigo_academia, numero, motivo FROM encarregado_documentos_a_resolver
		 WHERE resolvido_em IS NULL AND encarregado_id IS NOT DISTINCT FROM $1
		   AND ($2 = '' OR codigo_academia = $2)
		 ORDER BY codigo_estudante LIMIT 200`, encarregadoID, codigoAcademia)
	return lista, err
}

// ObterEncarregadoAcademia — GET /academia/encarregados/:codigo
func ObterEncarregadoAcademia(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	conta, ok := encarregadoPorCodigo(c)
	if !ok {
		return
	}
	nivel, periodos, err := apoio.AcessoDaAcademiaAoEncarregado(c.Request.Context(), apoio.GetDbClient(c).DB(), conta.ID, ac.Codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if nivel == apoio.SemAcesso {
		utils.RespondWithNotFoundError(c, "encarregado")
		return
	}
	var linhas []linhaEducando
	if err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &linhas, `
		WITH p AS (`+periodosComAcademia+`)
		SELECT e.codigo_estudante, e.nome, e.status, e.codigo_academia, p.relacao, p.relacao_outro, p.inicio, p.fim
		  FROM p JOIN projection_estudantes e ON e.id = p.estudante_id
		 WHERE p.encarregado_id = $2
		 ORDER BY (p.fim IS NULL) DESC, e.nome, p.inicio`, ac.Codigo, conta.ID); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	educandos := []gin.H{}
	for _, l := range linhas {
		item := gin.H{"codigo_estudante": l.Codigo, "nome": l.Nome, "relacao": l.Relacao, "relacao_outro": l.RelacaoOutro,
			"vinculado_em": l.Inicio, "desvinculado_em": l.Fim, "atual": l.Fim == nil}
		if l.Fim == nil {
			item["status"] = l.Status
		}
		educandos = append(educandos, item)
	}
	intervalos := []gin.H{}
	for _, p := range periodos {
		intervalos = append(intervalos, gin.H{"inicio": p.Inicio, "fim": p.Fim})
	}
	data := gin.H{"codigo": conta.Codigo, "nome": conta.Nome, "vinculo": "anterior", "periodos": intervalos, "educandos": educandos}
	if nivel == apoio.AcessoAtual {
		pendentes, err := documentosAResolver(c, &conta.ID, ac.Codigo)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		data["vinculo"] = "atual"
		data["id"] = conta.ID
		data["telefone"], data["email"], data["email_verificado"] = conta.Telefone, conta.Email, conta.EmailVerificado
		data["data_nascimento"], data["status"] = conta.DataNascimento, conta.Status
		data["documento"] = apoio.ResumoDocumentoEncarregado(conta.Documento, "/academia/encarregados/"+conta.Codigo+"/documento")
		data["documentos_a_resolver"] = pendentes
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// ListarEncarregadosAdmin — GET /dominis/encarregados?busca=&status=&academia=&documento=completo|incompleto|conflito
func ListarEncarregadosAdmin(c *gin.Context) {
	page, limit, offset := paginacao(c)
	args := []any{}
	where := []string{"c.tipo = 'encarregado'", "c.status <> 'deletado'"}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if v := strings.TrimSpace(c.Query("status")); v != "" {
		add("c.status = $%d", v)
	}
	if v := strings.TrimSpace(c.Query("busca")); v != "" {
		add("(c.nome ILIKE $%[1]d OR c.codigo ILIKE $%[1]d OR c.telefone ILIKE $%[1]d OR c.email ILIKE $%[1]d OR c.documento_numero ILIKE $%[1]d)", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("academia")); v != "" {
		add(`EXISTS (SELECT 1 FROM projection_encarregado_educandos x JOIN projection_estudantes e ON e.id = x.estudante_id
			WHERE x.encarregado_id = c.id AND x.desvinculado_em IS NULL AND e.codigo_academia = $%d)`, v)
	}
	switch c.Query("documento") {
	case "":
	case "completo":
		where = append(where, "c.documento_numero IS NOT NULL AND c.documento_arquivo IS NOT NULL")
	case "incompleto":
		where = append(where, "(c.documento_numero IS NULL OR c.documento_arquivo IS NULL)")
	case "conflito":
		where = append(where, "EXISTS (SELECT 1 FROM encarregado_documentos_a_resolver r WHERE r.encarregado_id = c.id AND r.resolvido_em IS NULL)")
	default:
		utils.RespondWithValidationError(c, fmt.Errorf("documento deve ser completo, incompleto ou conflito"))
		return
	}
	args = append(args, limit, offset)
	var linhas []linhaEncarregado
	if err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &linhas, `
		SELECT `+colunasListagem+`, TRUE AS atual,
		       (SELECT COUNT(*) FROM projection_encarregado_educandos x WHERE x.encarregado_id = c.id AND x.desvinculado_em IS NULL) AS total_educandos,
		       COUNT(*) OVER() AS total
		  FROM projection_contas_pessoa c
		 WHERE `+strings.Join(where, " AND ")+`
		 ORDER BY c.nome, c.codigo
		 LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)), args...); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	saida, total := []gin.H{}, 0
	for _, l := range linhas {
		total = l.Total
		saida = append(saida, gin.H{
			"id": l.ID, "codigo": l.Codigo, "nome": l.Nome, "telefone": l.Telefone.String, "email": l.Email.String,
			"status": l.Status, "documento": l.documento(), "total_educandos": l.Educandos,
		})
	}
	resposta := gin.H{"data": saida, "total": total, "page": page, "limit": limit}
	if c.Query("documento") == "conflito" {
		// Documentos migrados de estudantes que não têm encarregado nenhum.
		orfaos, err := documentosAResolver(c, nil, "")
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		resposta["sem_encarregado"] = orfaos
	}
	c.JSON(http.StatusOK, resposta)
}

// ObterEncarregadoAdmin — GET /dominis/encarregados/:codigo
func ObterEncarregadoAdmin(c *gin.Context) {
	conta, ok := encarregadoPorCodigo(c)
	if !ok {
		return
	}
	var linhas []linhaEducando
	if err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &linhas, `
		SELECT e.codigo_estudante, e.nome, e.status, e.codigo_academia, x.relacao, x.relacao_outro,
		       x.vinculado_em AS inicio, x.desvinculado_em AS fim
		  FROM projection_encarregado_educandos x JOIN projection_estudantes e ON e.id = x.estudante_id
		 WHERE x.encarregado_id = $1
		 ORDER BY (x.desvinculado_em IS NULL) DESC, e.nome, x.vinculado_em`, conta.ID); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	educandos := []gin.H{}
	for _, l := range linhas {
		educandos = append(educandos, gin.H{"codigo_estudante": l.Codigo, "nome": l.Nome, "status": l.Status, "codigo_academia": l.CodigoAcademia,
			"relacao": l.Relacao, "relacao_outro": l.RelacaoOutro, "vinculado_em": l.Inicio, "desvinculado_em": l.Fim, "atual": l.Fim == nil})
	}
	pendentes, err := documentosAResolver(c, &conta.ID, "")
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"id": conta.ID, "codigo": conta.Codigo, "nome": conta.Nome, "telefone": conta.Telefone, "email": conta.Email,
		"email_verificado": conta.EmailVerificado, "data_nascimento": conta.DataNascimento, "status": conta.Status,
		"documento":             apoio.ResumoDocumentoEncarregado(conta.Documento, "/dominis/encarregados/"+conta.Codigo+"/documento"),
		"educandos":             educandos,
		"documentos_a_resolver": pendentes,
	}})
}

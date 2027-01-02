package comunicacao

// Parte 27 — mensagens automáticas: regras da academia (para encarregados e
// estudantes, pela regra única de contacto) e do Spuri (escritas pelo FPP, para
// instituições e estudantes escolhidos).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"spuri/internal/db"
	"spuri/internal/handlers/apoio"
	"spuri/internal/notificacoes"
	"spuri/internal/services"
	"spuri/internal/utils"
)

const (
	tipoTarefaRegra = "sms_regra"
	donoAcademia    = "academia"
	donoSpuri       = "spuri"

	maxRegrasAtivas       = 50
	maxEstudantesDaSpuri  = 2000
	tipoPessoaInstituicao = "academia"
)

// publicoSpuri é o público de uma regra do FPP.
type publicoSpuri struct {
	Academias  *filtroAcademias `json:"academias,omitempty"`
	Estudantes []string         `json:"estudantes,omitempty"` // códigos
}

type filtroAcademias struct {
	Status string `json:"status"` // "" | ativo | inativo
	Nivel  string `json:"nivel"`  // "" | escola | superior
}

type regraRequest struct {
	Nome    string              `json:"nome"`
	Gatilho string              `json:"gatilho"`
	Quando  notificacoes.Quando `json:"quando"`
	Texto   string              `json:"texto"`
	Publico json.RawMessage     `json:"publico"`
	Ativa   *bool               `json:"ativa"`
}

type regraLinha struct {
	ID              uuid.UUID        `db:"id" json:"id"`
	Nome            string           `db:"nome" json:"nome"`
	Gatilho         string           `db:"gatilho" json:"gatilho"`
	Quando          json.RawMessage  `db:"quando" json:"quando"`
	Texto           string           `db:"texto" json:"texto"`
	Publico         json.RawMessage  `db:"publico" json:"publico"`
	Ativa           bool             `db:"ativa" json:"ativa"`
	ProximaExecucao *time.Time       `db:"proxima_execucao" json:"proxima_execucao"`
	UltimaExecucao  *json.RawMessage `db:"ultima_execucao" json:"ultima_execucao"`
}

type execucaoLinha struct {
	Ocorrencia  string    `db:"ocorrencia" json:"ocorrencia"`
	Estado      string    `db:"estado" json:"estado"`
	Motivo      *string   `db:"motivo" json:"motivo"`
	TotalSMS    int       `db:"total_sms" json:"total_sms"`
	Ignorados   int       `db:"ignorados" json:"ignorados"`
	ExecutadoEm time.Time `db:"executado_em" json:"executado_em"`
}

// atorRegra diz de quem é a regra que o pedido mexe.
type atorRegra struct {
	dono, codigo string // codigo vazio nas regras do Spuri
	userID       uuid.UUID
	userType     string
}

func atorDaRegra(c *gin.Context, dono string) (atorRegra, bool) {
	userID, userType, codigo, ok := comunicacaoActor(c)
	if !ok {
		return atorRegra{}, false
	}
	if (dono == donoAcademia) != (userType == "academia") {
		utils.RespondWithForbiddenError(c, "sem acesso a estas regras")
		return atorRegra{}, false
	}
	if dono == donoSpuri {
		codigo = ""
	}
	return atorRegra{dono, codigo, userID, userType}, true
}

// condicao filtra as regras do ator; usa os parâmetros $1 e $2.
const condicaoDoDono = `dono = $1 AND COALESCE(codigo_academia, '') = $2 AND apagado_em IS NULL`

func validarTextoSpuri(texto string, p publicoSpuri) error {
	switch {
	case texto == "":
		return invalida("escreva a mensagem")
	case utf8.RuneCountInString(texto) > limiteTextoSMS:
		return invalida("a mensagem passa dos %d caracteres", limiteTextoSMS)
	case strings.Contains(strings.ReplaceAll(texto, citacaoNome, ""), "[usuario"):
		return invalida("a única citação aceite é %s", citacaoNome)
	case p.Academias != nil && strings.Contains(texto, citacaoNome):
		return invalida("%s só se usa quando o público são estudantes", citacaoNome)
	}
	return nil
}

// validarRegra confere o pedido e devolve o público normalizado.
func validarRegra(req *regraRequest, dono string) (any, error) {
	req.Nome, req.Texto = strings.TrimSpace(req.Nome), strings.TrimSpace(req.Texto)
	if req.Nome == "" || utf8.RuneCountInString(req.Nome) > 100 {
		return nil, invalida("dê um nome à regra (até 100 caracteres)")
	}
	if req.Gatilho == notificacoes.GatilhoUmaVez && dono != donoSpuri {
		return nil, invalida("para um envio único, use o agendamento")
	}
	if err := req.Quando.Validar(req.Gatilho); err != nil {
		return nil, invalida("%s", err.Error())
	}
	if dono == donoAcademia {
		var p publicoSMS
		if err := json.Unmarshal(req.Publico, &p); err != nil {
			return nil, invalida("público inválido")
		}
		if len(p.Usuarios) > 0 || p.Citado != nil {
			return nil, invalida("as regras automáticas escolhem o público por filtros")
		}
		for _, t := range p.Filtros.Tipos {
			if t != tipoEstudante && t != tipoEncarregado {
				return nil, invalida("as mensagens automáticas só vão para estudantes e encarregados")
			}
		}
		if req.Gatilho == notificacoes.GatilhoAniversario && (len(p.Filtros.Tipos) != 1 || p.Filtros.Tipos[0] != tipoEstudante) {
			return nil, invalida("no aniversário o público é o estudante (no nível escolar a mensagem vai ao encarregado)")
		}
		campanha := p.campanha(req.Texto)
		if err := campanha.validar(); err != nil {
			return nil, err
		}
		return p, nil
	}
	var p publicoSpuri
	if err := json.Unmarshal(req.Publico, &p); err != nil {
		return nil, invalida("público inválido")
	}
	if p.Academias == nil && len(p.Estudantes) == 0 {
		return nil, invalida("escolha instituições ou estudantes")
	}
	if a := p.Academias; a != nil {
		if (a.Status != "" && a.Status != "ativo" && a.Status != "inativo") || (a.Nivel != "" && a.Nivel != "escola" && a.Nivel != "superior") {
			return nil, invalida("filtro de instituições inválido")
		}
		if req.Gatilho == notificacoes.GatilhoAniversario {
			return nil, invalida("o aniversário só se aplica a estudantes")
		}
	}
	if len(p.Estudantes) > maxEstudantesDaSpuri {
		return nil, invalida("no máximo %d estudantes por regra", maxEstudantesDaSpuri)
	}
	return p, validarTextoSpuri(req.Texto, p)
}

// resolverSpuri junta o público de uma regra do FPP; com "aniversario" fica só
// quem faz anos em "hoje".
func resolverSpuri(ctx context.Context, dbx *sqlx.DB, p publicoSpuri, texto string, aniversario bool, hoje time.Time) (publico, error) {
	var pessoas []pessoa
	if a := p.Academias; a != nil {
		var linhas []contaLinha
		if err := dbx.SelectContext(ctx, &linhas, `SELECT id, nome, COALESCE(telefone,'') AS telefone, '' AS genero, status FROM projection_academias
			WHERE status <> 'deletado' AND ($1 = '' OR status = $1) AND ($2 = '' OR nivel = $2) ORDER BY nome, id`, a.Status, a.Nivel); err != nil {
			return publico{}, err
		}
		for _, l := range linhas {
			pessoas = append(pessoas, pessoaConta(tipoPessoaInstituicao, l))
		}
	}
	if len(p.Estudantes) > 0 {
		var linhas []struct {
			ID         uuid.UUID  `db:"id"`
			Nome       string     `db:"nome"`
			Nascimento *time.Time `db:"data_nascimento"`
		}
		if err := dbx.SelectContext(ctx, &linhas, `SELECT id, nome, data_nascimento FROM projection_estudantes
			WHERE codigo_estudante = ANY($1) AND status <> 'deletado' AND deleted_at IS NULL ORDER BY nome, id`, pq.Array(p.Estudantes)); err != nil {
			return publico{}, err
		}
		for _, l := range linhas {
			if aniversario && (l.Nascimento == nil || !notificacoes.FazAnos(*l.Nascimento, hoje)) {
				continue
			}
			pes := pessoa{usuarioRef: usuarioRef{tipoEstudante, l.ID}, Nome: l.Nome}
			contacto, err := services.ResolverContatoDoEstudante(dbx.DB, l.ID)
			if err != nil {
				pes.problema = err.Error()
			}
			pes.Telefone = contacto.Telefone
			pessoas = append(pessoas, pes)
		}
	}
	pub := publico{Usuarios: len(pessoas)}
	vistos := map[string]bool{}
	for _, pes := range pessoas {
		final := strings.ReplaceAll(texto, citacaoNome, primeiroNome(pes.Nome))
		if pes.Telefone == "" || utf8.RuneCountInString(final) > limiteTextoSMS {
			pub.Ignorados = append(pub.Ignorados, ignoradoPrevia{usuarioRef: pes.usuarioRef, Nome: pes.Nome})
			continue
		}
		final = notificacoes.TextoSMS(final)
		if chave := pes.Telefone + "\x00" + final; !vistos[chave] {
			vistos[chave] = true
			pub.Destinatarios = append(pub.Destinatarios, destinatarioPrevia{pes.usuarioRef, pes.Nome, pes.Telefone, final})
		}
	}
	return pub, nil
}

// indicacao diz quantos SMS a regra geraria agora (o aniversário não se antecipa).
func indicacao(ctx context.Context, client *db.Client, a atorRegra, req regraRequest, p any) (*int, error) {
	if req.Gatilho == notificacoes.GatilhoAniversario {
		return nil, nil
	}
	var pub publico
	var err error
	switch v := p.(type) {
	case publicoSMS:
		pub, err = resolvedor{ctx: ctx, dbx: client.DB(), client: client, codigo: a.codigo}.resolver(v.campanha(req.Texto))
	case publicoSpuri:
		pub, err = resolverSpuri(ctx, client.DB(), v, req.Texto, false, time.Now())
	}
	if err != nil {
		return nil, err
	}
	n := len(pub.Destinatarios)
	return &n, nil
}

var errRegraInexistente = errors.New("regra não encontrada")

func responderRegra(c *gin.Context, err error, sucesso func()) {
	var entrada erroCampanha
	switch {
	case errors.Is(err, errRegraInexistente):
		utils.RespondWithNotFoundError(c, "regra")
	case errors.As(err, &entrada):
		utils.RespondWithValidationError(c, err)
	case err != nil:
		utils.RespondWithInternalError(c, err)
	default:
		sucesso()
	}
}

// agendarRegra marca a tarefa da próxima ocorrência e grava-a na regra.
func agendarRegra(ctx context.Context, tx *sqlx.Tx, id uuid.UUID, versao int, gatilho string, q notificacoes.Quando, depois time.Time) (*time.Time, error) {
	proxima, ha := q.Proxima(gatilho, depois)
	var gravar *time.Time
	if ha {
		gravar = &proxima
		// "depois" entra na chave: a tarefa seguinte nunca colide com a que está a
		// correr (o registo de execuções é que impede repetir o envio).
		chave := fmt.Sprintf("sms-regra|%s|%d|%d|%d", id, versao, proxima.Unix(), depois.UnixMicro())
		if err := notificacoes.Agendar(ctx, tx, chave, tipoTarefaRegra, map[string]any{"id": id, "versao": versao}, proxima); err != nil {
			return nil, err
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE sms_regras SET proxima_execucao = $2 WHERE id = $1`, id, gravar)
	return gravar, err
}

func auditarRegra(ctx context.Context, aud *db.Auditor, codigo string, id uuid.UUID, acao string, depois any) error {
	return aud.Registrar(ctx, db.EntradaAuditoria{
		EntidadeTipo: "RegraSMSAutomatico", EntidadeID: id.String(), CodigoAcademia: codigo, Acao: acao, Depois: depois,
	})
}

func comAuditoria(c *gin.Context, a atorRegra, fn func(tx *sqlx.Tx, aud *db.Auditor) error) error {
	return apoio.GetDbClient(c).ComAuditoriaComAtor(c.Request.Context(),
		apoio.AuditoriaDaRequisicao(c, a.userID, a.userType), apoio.AtorDaRequisicao(c), fn)
}

func gravarRegra(c *gin.Context, dono string, id uuid.UUID) {
	a, ok := atorDaRegra(c, dono)
	if !ok {
		return
	}
	var req regraRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	p, err := validarRegra(&req, dono)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	ctx, client := c.Request.Context(), apoio.GetDbClient(c)
	agora, err := indicacao(ctx, client, a, req, p)
	if err != nil {
		responderRegra(c, err, nil)
		return
	}
	publicoJSON, err := json.Marshal(p)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	quandoJSON, err := json.Marshal(req.Quando)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	ativa := req.Ativa == nil || *req.Ativa
	novo := id == uuid.Nil
	if novo {
		id = uuid.New()
	}
	var proxima *time.Time
	err = comAuditoria(c, a, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if ativa {
			// Um limite por dono impede regras sem fim a gastar SMS.
			if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "sms-regras|"+a.codigo); err != nil {
				return err
			}
			var outras int
			if err := tx.GetContext(ctx, &outras, `SELECT COUNT(*) FROM sms_regras WHERE `+condicaoDoDono+` AND ativa AND id <> $3`, a.dono, a.codigo, id); err != nil {
				return err
			}
			if outras >= maxRegrasAtivas {
				return invalida("já tem %d regras ativas: pause ou apague uma", maxRegrasAtivas)
			}
		}
		versao := 1
		if novo {
			var codigo any
			if a.codigo != "" {
				codigo = a.codigo
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO sms_regras (id, dono, codigo_academia, nome, gatilho, quando, texto, publico, ativa, criado_por)
				VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7,$8::jsonb,$9,$10)`, id, a.dono, codigo, req.Nome, req.Gatilho, string(quandoJSON), req.Texto, string(publicoJSON), ativa, a.userID); err != nil {
				return err
			}
		} else {
			var versoes []int
			if err := tx.SelectContext(ctx, &versoes, `UPDATE sms_regras SET nome = $4, gatilho = $5, quando = $6::jsonb, texto = $7,
				publico = $8::jsonb, ativa = $9, versao = versao + 1, atualizado_em = now() WHERE id = $3 AND `+condicaoDoDono+` RETURNING versao`,
				a.dono, a.codigo, id, req.Nome, req.Gatilho, string(quandoJSON), req.Texto, string(publicoJSON), ativa); err != nil {
				return err
			}
			if len(versoes) == 0 {
				return errRegraInexistente
			}
			versao = versoes[0]
		}
		proxima = nil
		if ativa {
			var err error
			if proxima, err = agendarRegra(ctx, tx, id, versao, req.Gatilho, req.Quando, time.Now()); err != nil {
				return err
			}
			if proxima == nil {
				return invalida("a data já passou")
			}
		} else if _, err := tx.ExecContext(ctx, `UPDATE sms_regras SET proxima_execucao = NULL WHERE id = $1`, id); err != nil {
			return err
		}
		acao := "RegraSMSAlterada"
		if novo {
			acao = "RegraSMSCriada"
		}
		return auditarRegra(ctx, aud, a.codigo, id, acao, map[string]any{
			"nome": req.Nome, "gatilho": req.Gatilho, "quando": req.Quando, "texto": req.Texto, "publico": p, "ativa": ativa})
	})
	responderRegra(c, err, func() {
		notificacoes.Para(client).Acordar()
		status := http.StatusOK
		if novo {
			status = http.StatusCreated
		}
		c.JSON(status, gin.H{"data": gin.H{"id": id, "ativa": ativa, "proxima_execucao": proxima, "destinatarios_agora": agora}})
	})
}

func idDaRegra(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithValidationError(c, errors.New("id inválido"))
		return uuid.Nil, false
	}
	return id, true
}

func criarRegra(dono string) gin.HandlerFunc {
	return func(c *gin.Context) { gravarRegra(c, dono, uuid.Nil) }
}

func atualizarRegra(dono string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := idDaRegra(c); ok {
			gravarRegra(c, dono, id)
		}
	}
}

// mudarEstadoRegra pausa ou retoma sem validar o resto (pausar nunca falha por
// causa do público). Retomar marca a próxima ocorrência futura: nada do que se
// perdeu é reenviado.
func mudarEstadoRegra(dono string) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := atorDaRegra(c, dono)
		if !ok {
			return
		}
		id, ok := idDaRegra(c)
		if !ok {
			return
		}
		var req struct {
			Ativa *bool `json:"ativa"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.Ativa == nil {
			utils.RespondWithValidationError(c, errors.New("informe ativa: true ou false"))
			return
		}
		ctx := c.Request.Context()
		var proxima *time.Time
		err := comAuditoria(c, a, func(tx *sqlx.Tx, aud *db.Auditor) error {
			var linhas []struct {
				Versao  int             `db:"versao"`
				Gatilho string          `db:"gatilho"`
				Quando  json.RawMessage `db:"quando"`
			}
			if err := tx.SelectContext(ctx, &linhas, `UPDATE sms_regras SET ativa = $4, versao = versao + 1, proxima_execucao = NULL,
				atualizado_em = now() WHERE id = $3 AND `+condicaoDoDono+` RETURNING versao, gatilho, quando`, a.dono, a.codigo, id, *req.Ativa); err != nil {
				return err
			}
			if len(linhas) == 0 {
				return errRegraInexistente
			}
			acao := "RegraSMSPausada"
			proxima = nil
			if *req.Ativa {
				acao = "RegraSMSRetomada"
				var q notificacoes.Quando
				if err := json.Unmarshal(linhas[0].Quando, &q); err != nil {
					return err
				}
				var err error
				if proxima, err = agendarRegra(ctx, tx, id, linhas[0].Versao, linhas[0].Gatilho, q, time.Now()); err != nil {
					return err
				}
				if proxima == nil {
					return invalida("a data já passou: altere a regra")
				}
			}
			return auditarRegra(ctx, aud, a.codigo, id, acao, nil)
		})
		responderRegra(c, err, func() {
			notificacoes.Para(apoio.GetDbClient(c)).Acordar()
			c.JSON(http.StatusOK, gin.H{"data": gin.H{"id": id, "ativa": *req.Ativa, "proxima_execucao": proxima}})
		})
	}
}

// apagarRegra é uma eliminação lógica: as execuções ficam.
func apagarRegra(dono string) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := atorDaRegra(c, dono)
		if !ok {
			return
		}
		id, ok := idDaRegra(c)
		if !ok {
			return
		}
		ctx := c.Request.Context()
		err := comAuditoria(c, a, func(tx *sqlx.Tx, aud *db.Auditor) error {
			res, err := tx.ExecContext(ctx, `UPDATE sms_regras SET apagado_em = now(), ativa = FALSE, versao = versao + 1,
				proxima_execucao = NULL WHERE id = $3 AND `+condicaoDoDono, a.dono, a.codigo, id)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return errRegraInexistente
			}
			return auditarRegra(ctx, aud, a.codigo, id, "RegraSMSApagada", nil)
		})
		responderRegra(c, err, func() { c.JSON(http.StatusOK, gin.H{"data": gin.H{"id": id}}) })
	}
}

func listarRegras(dono string) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := atorDaRegra(c, dono)
		if !ok {
			return
		}
		linhas := []regraLinha{}
		if err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &linhas, `SELECT r.id, r.nome, r.gatilho, r.quando, r.texto,
			r.publico, r.ativa, r.proxima_execucao,
			(SELECT jsonb_build_object('ocorrencia', e.ocorrencia, 'estado', `+estadoDoEnvio("e")+`, 'motivo', e.motivo, 'total_sms', e.total_sms)
			   FROM sms_regra_execucoes e WHERE e.regra_id = r.id ORDER BY e.ocorrencia DESC LIMIT 1) AS ultima_execucao
			FROM sms_regras r WHERE `+condicaoDoDono+` ORDER BY r.criado_em, r.id`, a.dono, a.codigo); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": linhas})
	}
}

func listarExecucoes(dono string) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := atorDaRegra(c, dono)
		if !ok {
			return
		}
		id, ok := idDaRegra(c)
		if !ok {
			return
		}
		linhas := []execucaoLinha{}
		if err := apoio.GetDbClient(c).DB().SelectContext(c.Request.Context(), &linhas, `SELECT to_char(e.ocorrencia, 'YYYY-MM-DD') AS ocorrencia,
			`+estadoDoEnvio("e")+` AS estado, e.motivo, e.total_sms, e.ignorados, e.executado_em
			FROM sms_regra_execucoes e JOIN sms_regras r ON r.id = e.regra_id
			WHERE r.id = $3 AND r.dono = $1 AND COALESCE(r.codigo_academia, '') = $2 ORDER BY e.ocorrencia DESC LIMIT 100`, a.dono, a.codigo, id); err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": linhas})
	}
}

// Rotas das regras da academia (/academia/comunicacao/sms/regras).
var (
	ListarRegrasAcademia      = listarRegras(donoAcademia)
	CriarRegraAcademia        = criarRegra(donoAcademia)
	AtualizarRegraAcademia    = atualizarRegra(donoAcademia)
	EstadoRegraAcademia       = mudarEstadoRegra(donoAcademia)
	ApagarRegraAcademia       = apagarRegra(donoAcademia)
	ListarExecucoesAcademia   = listarExecucoes(donoAcademia)
	ListarRegrasSpuri         = listarRegras(donoSpuri)
	CriarRegraSpuri           = criarRegra(donoSpuri)
	AtualizarRegraSpuri       = atualizarRegra(donoSpuri)
	EstadoRegraSpuri          = mudarEstadoRegra(donoSpuri)
	ApagarRegraSpuri          = apagarRegra(donoSpuri)
	ListarExecucoesRegraSpuri = listarExecucoes(donoSpuri)
)

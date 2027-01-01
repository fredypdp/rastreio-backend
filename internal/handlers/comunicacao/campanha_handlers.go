package comunicacao

// Parte 26 — SMS manual da academia: individual, coletivo por filtros e com
// citação do primeiro nome. A prévia e o envio resolvem os destinatários pelo
// mesmo caminho; o envio só aceita a prévia que a academia confirmou.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"
	"spuri/internal/db"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/finance"
	"spuri/internal/notificacoes"
	"spuri/internal/services"
	"spuri/internal/utils"
)

const (
	citacaoNome        = "[usuario.nome]"
	limiteTextoSMS     = 160
	maxDestinatariosDe = 200 // linhas devolvidas na prévia; os totais contam todos

	tipoEstudante   = "estudante"
	tipoEncarregado = "encarregado"
	tipoProfessor   = "professor"
	tipoSecretario  = "secretario"
)

type usuarioRef struct {
	Tipo string    `json:"tipo"`
	ID   uuid.UUID `json:"id"`
}

// filtrosCampanha combina-se com E. Os filtros de estudante aplicam-se ao
// encarregado pelos educandos dele; um filtro que não se aplica a um tipo exclui
// esse tipo (nunca alarga o público).
type filtrosCampanha struct {
	Tipos        []string   `json:"tipos"`
	Nivel        string     `json:"nivel"`
	CursoID      *uuid.UUID `json:"curso_id"`
	Ano          string     `json:"ano"`
	TurmaID      *uuid.UUID `json:"turma_id"`
	DisciplinaID *uuid.UUID `json:"disciplina_id"`
	Financeiro   string     `json:"financeiro"` // em_dia | em_atraso
	ServicoID    *uuid.UUID `json:"servico_id"`
	Genero       string     `json:"genero"`
	Situacao     string     `json:"situacao"` // ativo | inativo
	Busca        string     `json:"busca"`
}

func (f filtrosCampanha) soDeEstudante() bool {
	return f.Nivel != "" || f.CursoID != nil || f.Ano != "" || f.Financeiro != "" || f.ServicoID != nil
}

type campanhaRequest struct {
	Texto       string          `json:"texto"`
	Usuarios    []usuarioRef    `json:"usuarios"` // envio a pessoas escolhidas; ignora os filtros
	Filtros     filtrosCampanha `json:"filtros"`
	Citado      *usuarioRef     `json:"citado"` // ausente: cita o próprio destinatário
	EnvioID     string          `json:"envio_id"`
	Confirmacao string          `json:"confirmacao"`
}

type pessoa struct {
	usuarioRef
	Nome, Telefone, Genero string
	Ativo                  bool
	problema               string // por que não há telefone
}

type destinatarioPrevia struct {
	usuarioRef
	Nome     string `json:"nome"`
	Telefone string `json:"telefone"`
	Texto    string `json:"texto"`
}

type ignoradoPrevia struct {
	usuarioRef
	Nome   string `json:"nome"`
	Motivo string `json:"motivo"`
}

type pessoaPrevia struct {
	usuarioRef
	Nome string `json:"nome"`
}

type publico struct {
	Destinatarios []destinatarioPrevia
	Ignorados     []ignoradoPrevia
	Pessoas       []pessoaPrevia // todos os que passam nos filtros, antes de juntar repetidos
	Usuarios      int
}

type erroCampanha struct{ msg string }

func (e erroCampanha) Error() string { return e.msg }

func invalida(format string, a ...any) error { return erroCampanha{fmt.Sprintf(format, a...)} }

func (r *campanhaRequest) validar() error {
	r.Texto = strings.TrimSpace(r.Texto)
	if r.Texto == "" {
		return invalida("escreva a mensagem")
	}
	if utf8.RuneCountInString(r.Texto) > 1000 {
		return invalida("a mensagem é demasiado longa")
	}
	// Nunca sai uma citação crua: só a conhecida é aceite.
	if strings.Contains(strings.ReplaceAll(r.Texto, citacaoNome, ""), "[usuario") {
		return invalida("a única citação aceite é %s", citacaoNome)
	}
	if len(r.Usuarios) == 0 {
		if len(r.Filtros.Tipos) == 0 {
			return invalida("escolha pelo menos um tipo de usuário")
		}
		for _, t := range r.Filtros.Tipos {
			if t != tipoEstudante && t != tipoEncarregado && t != tipoProfessor && t != tipoSecretario {
				return invalida("tipo de usuário inválido: %s", t)
			}
		}
	}
	for valor, aceites := range map[string]string{r.Filtros.Nivel: "fundamental medio superior", r.Filtros.Financeiro: "em_dia em_atraso", r.Filtros.Situacao: "ativo inativo"} {
		if valor != "" && !strings.Contains(" "+aceites+" ", " "+valor+" ") {
			return invalida("filtro inválido: %s", valor)
		}
	}
	return nil
}

type estudanteLinha struct {
	ID         uuid.UUID  `db:"id"`
	Codigo     string     `db:"codigo_estudante"`
	Nome       string     `db:"nome"`
	Genero     string     `db:"genero"`
	Status     string     `db:"status"`
	AnoFund    string     `db:"ano_fund"`
	AnoMedio   string     `db:"ano_medio"`
	AnoSup     string     `db:"ano_sup"`
	CursoMedio *uuid.UUID `db:"curso_medio_id"`
	CursoSup   *uuid.UUID `db:"curso_superior_id"`
	EmCurso    bool       `db:"em_curso"`
}

// nivelAtual devolve o nível, o ano e o curso em que o estudante está.
func (e estudanteLinha) nivelAtual() (nivel, ano string, curso *uuid.UUID) {
	switch {
	case e.AnoSup != "":
		return "superior", e.AnoSup, e.CursoSup
	case e.AnoMedio != "":
		return "medio", e.AnoMedio, e.CursoMedio
	}
	return "fundamental", e.AnoFund, nil
}

type resolvedor struct {
	ctx    context.Context
	dbx    *sqlx.DB
	client *db.Client
	codigo string
}

func (r resolvedor) conjunto(query string, args ...any) (map[string]bool, error) {
	var valores []string
	if err := r.dbx.SelectContext(r.ctx, &valores, query, args...); err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(valores))
	for _, v := range valores {
		out[v] = true
	}
	return out, nil
}

// estudantes devolve todos os da academia e os que passam nos filtros de estudante.
func (r resolvedor) estudantes(f filtrosCampanha) (todos, filtrados []estudanteLinha, err error) {
	if err = r.dbx.SelectContext(r.ctx, &todos, `SELECT id, codigo_estudante, nome, COALESCE(genero,'') AS genero, status,
		COALESCE(ano_escolar_fundamental,'') AS ano_fund, COALESCE(ano_escolar_medio,'') AS ano_medio, COALESCE(ano_superior,'') AS ano_sup,
		curso_medio_id, curso_superior_id,
		(COALESCE(status_escolar_fundamental,'') = 'em_andamento' OR COALESCE(status_escolar_medio,'') = 'em_andamento' OR COALESCE(status_superior,'') = 'em_andamento') AS em_curso
		FROM projection_estudantes WHERE codigo_academia = $1 AND status <> 'deletado' AND deleted_at IS NULL ORDER BY nome, id`, r.codigo); err != nil {
		return nil, nil, err
	}

	var naTurma, noServico, emAtraso map[string]bool
	if f.TurmaID != nil {
		if naTurma, err = r.conjunto(`SELECT jsonb_array_elements_text(COALESCE(estudantes, '[]'::jsonb)) FROM projection_turmas
			WHERE id = $1 AND codigo_academia = $2 AND deleted_at IS NULL`, *f.TurmaID, r.codigo); err != nil {
			return nil, nil, err
		}
	}
	if f.ServicoID != nil {
		if noServico, err = r.conjunto(`SELECT codigo_estudante FROM projection_solicitacoes_servico_extra
			WHERE servico_extra_id = $1 AND codigo_academia = $2 AND status = 'vinculada'`, *f.ServicoID, r.codigo); err != nil {
			return nil, nil, err
		}
	}
	if f.Financeiro != "" {
		// Em atraso: tem mensalidade por pagar de um mês anterior ao atual.
		// As pendências calculam-se por ano letivo: os que as turmas da academia conhecem.
		var anos []string
		if err = r.dbx.SelectContext(r.ctx, &anos, `SELECT jsonb_object_keys(COALESCE(historico_estudantes_ano_letivo, '{}'::jsonb))
			FROM projection_turmas WHERE codigo_academia = $1
			UNION SELECT ano_letivo FROM projection_anos_letivos_academia WHERE codigo_academia = $1 AND ano_letivo <> ''`, r.codigo); err != nil {
			return nil, nil, err
		}
		agora := time.Now()
		mes := time.Date(agora.Year(), agora.Month(), 1, 0, 0, 0, 0, time.UTC)
		emAtraso = map[string]bool{}
		for _, ano := range anos {
			pendentes, err := finance.NewService(r.client).PendenciasSemCobranca(r.ctx, r.codigo, nil, nil, "", ano, nil)
			if err != nil {
				return nil, nil, err
			}
			for _, p := range pendentes {
				if p.DataReferencia.Before(mes) {
					emAtraso[p.CodigoEstudante] = true
				}
			}
		}
	}
	var materia struct {
		Curso *uuid.UUID `db:"curso_id"`
		Anos  []byte     `db:"anos"`
	}
	anosDaMateria := map[string]bool{}
	if f.DisciplinaID != nil {
		if err = r.dbx.GetContext(r.ctx, &materia, `SELECT curso_id, COALESCE(anos_academicos, '[]'::jsonb) AS anos FROM projection_materias
			WHERE id = $1 AND codigo_academia = $2 AND deleted_at IS NULL`, *f.DisciplinaID, r.codigo); err != nil {
			return nil, nil, invalida("disciplina não encontrada na instituição")
		}
		var anos []string
		if err = json.Unmarshal(materia.Anos, &anos); err != nil {
			return nil, nil, err
		}
		for _, a := range anos {
			anosDaMateria[a] = true
		}
	}

	for _, e := range todos {
		nivel, ano, curso := e.nivelAtual()
		passa := (f.Nivel == "" || f.Nivel == nivel) &&
			(f.Ano == "" || f.Ano == ano) &&
			(f.CursoID == nil || (curso != nil && *curso == *f.CursoID)) &&
			(naTurma == nil || naTurma[e.Codigo]) &&
			(noServico == nil || noServico[e.Codigo]) &&
			(f.Financeiro == "" || emAtraso[e.Codigo] == (f.Financeiro == "em_atraso")) &&
			(f.DisciplinaID == nil || (anosDaMateria[ano] && (materia.Curso == nil || (curso != nil && *curso == *materia.Curso))))
		if passa {
			filtrados = append(filtrados, e)
		}
	}
	return todos, filtrados, nil
}

func (r resolvedor) pessoaEstudante(e estudanteLinha) pessoa {
	p := pessoa{usuarioRef: usuarioRef{tipoEstudante, e.ID}, Nome: e.Nome, Genero: e.Genero, Ativo: e.Status == "ativo" && e.EmCurso}
	// Regra única de contacto: estudante do nível escolar → encarregado.
	c, err := services.ResolverContatoDoEstudante(r.dbx.DB, e.ID)
	if err != nil {
		p.problema = err.Error()
	}
	p.Telefone = c.Telefone
	return p
}

type contaLinha struct {
	ID       uuid.UUID `db:"id"`
	Nome     string    `db:"nome"`
	Telefone string    `db:"telefone"`
	Genero   string    `db:"genero"`
	Status   string    `db:"status"`
}

func pessoaConta(tipo string, c contaLinha) pessoa {
	p := pessoa{usuarioRef: usuarioRef{tipo, c.ID}, Nome: c.Nome, Genero: c.Genero, Ativo: c.Status == "ativo", Telefone: c.Telefone}
	if utils.ValidatePhoneStrictNational(c.Telefone) != nil {
		p.Telefone, p.problema = "", "sem telefone válido"
	}
	return p
}

const colunasConta = `c.id, c.nome, COALESCE(c.telefone,'') AS telefone, COALESCE(c.genero,'') AS genero, c.status`

// pessoas devolve os usuários vinculados à academia dos tipos pedidos, já com os
// filtros. Com "usuarios" preenchido, devolve esses (todos têm de ser da academia).
func (r resolvedor) pessoas(req campanhaRequest) ([]pessoa, error) {
	f, tipos := req.Filtros, req.Filtros.Tipos
	if len(req.Usuarios) > 0 {
		f, tipos = filtrosCampanha{}, []string{tipoEstudante, tipoEncarregado, tipoProfessor, tipoSecretario}
	}
	quer := map[string]bool{}
	for _, t := range tipos {
		quer[t] = true
	}
	escolhidos := map[usuarioRef]bool{}
	for _, u := range req.Usuarios {
		escolhidos[u] = true
	}
	interessa := func(tipo string, id uuid.UUID) bool { return len(escolhidos) == 0 || escolhidos[usuarioRef{tipo, id}] }

	out := []pessoa{}
	if quer[tipoEstudante] || quer[tipoEncarregado] {
		todos, filtrados, err := r.estudantes(f)
		if err != nil {
			return nil, err
		}
		if quer[tipoEstudante] {
			for _, e := range filtrados {
				if interessa(tipoEstudante, e.ID) {
					out = append(out, r.pessoaEstudante(e))
				}
			}
		}
		if quer[tipoEncarregado] {
			porID := map[uuid.UUID]bool{}
			for _, e := range filtrados {
				porID[e.ID] = true
			}
			semFiltro := len(filtrados) == len(todos)
			var linhas []struct {
				contaLinha
				Estudante uuid.UUID `db:"estudante_id"`
			}
			if err := r.dbx.SelectContext(r.ctx, &linhas, `SELECT `+colunasConta+`, v.estudante_id FROM projection_contas_pessoa c
				JOIN projection_encarregado_educandos v ON v.encarregado_id = c.id AND v.desvinculado_em IS NULL
				JOIN projection_estudantes e ON e.id = v.estudante_id AND e.codigo_academia = $1 AND e.status <> 'deletado' AND e.deleted_at IS NULL
				WHERE c.tipo = 'encarregado' AND c.deleted_at IS NULL ORDER BY c.nome, c.id`, r.codigo); err != nil {
				return nil, err
			}
			visto := map[uuid.UUID]bool{}
			for _, l := range linhas {
				if !visto[l.ID] && (semFiltro || porID[l.Estudante]) && interessa(tipoEncarregado, l.ID) {
					visto[l.ID] = true
					out = append(out, pessoaConta(tipoEncarregado, l.contaLinha))
				}
			}
		}
	}
	for _, tipo := range []string{tipoProfessor, tipoSecretario} {
		if !quer[tipo] || f.soDeEstudante() || (tipo == tipoSecretario && (f.TurmaID != nil || f.DisciplinaID != nil)) {
			continue
		}
		query := `SELECT ` + colunasConta + ` FROM projection_contas_pessoa c WHERE c.tipo = $1 AND c.codigo_academia = $2 AND c.deleted_at IS NULL`
		args := []any{tipo, r.codigo}
		if f.TurmaID != nil {
			args = append(args, *f.TurmaID)
			query += fmt.Sprintf(` AND EXISTS (SELECT 1 FROM projection_professor_vinculos v JOIN projection_turmas t ON t.codigo_turma = v.codigo_turma
				AND t.codigo_academia = v.codigo_academia WHERE v.professor_id = c.id AND v.removido_em IS NULL AND t.id = $%d)`, len(args))
		}
		if f.DisciplinaID != nil {
			args = append(args, *f.DisciplinaID)
			query += fmt.Sprintf(` AND (EXISTS (SELECT 1 FROM projection_professor_vinculos v WHERE v.professor_id = c.id AND v.removido_em IS NULL AND v.materia_id = $%d)
				OR EXISTS (SELECT 1 FROM projection_professor_disciplinas d WHERE d.professor_id = c.id AND d.removido_em IS NULL AND d.materia_id = $%d))`, len(args), len(args))
		}
		var linhas []contaLinha
		if err := r.dbx.SelectContext(r.ctx, &linhas, query+` ORDER BY c.nome, c.id`, args...); err != nil {
			return nil, err
		}
		for _, l := range linhas {
			if interessa(tipo, l.ID) {
				out = append(out, pessoaConta(tipo, l))
			}
		}
	}

	busca := strings.ToLower(strings.TrimSpace(f.Busca))
	filtrado := out[:0]
	for _, p := range out {
		if (f.Genero == "" || strings.EqualFold(p.Genero, f.Genero)) &&
			(f.Situacao == "" || p.Ativo == (f.Situacao == "ativo")) &&
			(busca == "" || strings.Contains(strings.ToLower(p.Nome), busca)) {
			filtrado = append(filtrado, p)
		}
	}
	if len(escolhidos) > 0 && len(filtrado) != len(escolhidos) {
		return nil, invalida("há um usuário escolhido que não é desta instituição")
	}
	return filtrado, nil
}

func primeiroNome(nome string) string {
	if campos := strings.Fields(nome); len(campos) > 0 {
		return campos[0]
	}
	return ""
}

// resolver junta as pessoas, troca a citação e não repete o mesmo texto no mesmo telefone.
func (r resolvedor) resolver(req campanhaRequest) (publico, error) {
	pub := publico{Destinatarios: []destinatarioPrevia{}, Ignorados: []ignoradoPrevia{}, Pessoas: []pessoaPrevia{}}
	pessoas, err := r.pessoas(req)
	if err != nil {
		return pub, err
	}
	pub.Usuarios = len(pessoas)
	citado := ""
	if req.Citado != nil && strings.Contains(req.Texto, citacaoNome) {
		achado, err := r.pessoas(campanhaRequest{Usuarios: []usuarioRef{*req.Citado}})
		if err != nil {
			return pub, invalida("o usuário citado não é desta instituição")
		}
		if len(achado) == 1 {
			citado = primeiroNome(achado[0].Nome)
		}
	}
	vistos := map[string]bool{}
	for _, p := range pessoas {
		pub.Pessoas = append(pub.Pessoas, pessoaPrevia{p.usuarioRef, p.Nome})
		ignorar := func(motivo string) {
			pub.Ignorados = append(pub.Ignorados, ignoradoPrevia{p.usuarioRef, p.Nome, motivo})
		}
		if p.Telefone == "" {
			motivo := p.problema
			if motivo == "" {
				motivo = "sem telefone válido"
			}
			ignorar(motivo)
			continue
		}
		texto := req.Texto
		if strings.Contains(texto, citacaoNome) {
			nome := citado
			if req.Citado == nil {
				nome = primeiroNome(p.Nome)
			}
			if nome == "" {
				ignorar("não foi possível resolver a citação do nome")
				continue
			}
			texto = strings.ReplaceAll(texto, citacaoNome, nome)
		}
		// O limite conta depois da troca.
		if utf8.RuneCountInString(texto) > limiteTextoSMS {
			ignorar(fmt.Sprintf("a mensagem passa dos %d caracteres", limiteTextoSMS))
			continue
		}
		texto = notificacoes.TextoSMS(texto)
		if chave := p.Telefone + "\x00" + texto; !vistos[chave] {
			vistos[chave] = true
			pub.Destinatarios = append(pub.Destinatarios, destinatarioPrevia{p.usuarioRef, p.Nome, p.Telefone, texto})
		}
	}
	return pub, nil
}

// confirmacao identifica o que a academia viu: telefones e textos finais.
func (p publico) confirmacao() string {
	linhas := make([]string, len(p.Destinatarios))
	for i, d := range p.Destinatarios {
		linhas[i] = d.Telefone + "|" + d.Texto
	}
	sort.Strings(linhas)
	h := sha256.Sum256([]byte(strings.Join(linhas, "\n")))
	return hex.EncodeToString(h[:])
}

func prepararCampanha(c *gin.Context) (req campanhaRequest, pub publico, codigo string, userID uuid.UUID, ok bool) {
	userID, userType, codigo, ok := comunicacaoActor(c)
	if !ok {
		return req, pub, "", uuid.Nil, false
	}
	if userType != "academia" {
		utils.RespondWithForbiddenError(c, "este envio é da instituição")
		return req, pub, "", uuid.Nil, false
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, err)
		return req, pub, "", uuid.Nil, false
	}
	if err := req.validar(); err != nil {
		utils.RespondWithValidationError(c, err)
		return req, pub, "", uuid.Nil, false
	}
	client := apoio.GetDbClient(c)
	pub, err := resolvedor{ctx: c.Request.Context(), dbx: client.DB(), client: client, codigo: codigo}.resolver(req)
	if err != nil {
		var entrada erroCampanha
		if errors.As(err, &entrada) {
			utils.RespondWithValidationError(c, err)
		} else {
			utils.RespondWithInternalError(c, err)
		}
		return req, pub, "", uuid.Nil, false
	}
	return req, pub, codigo, userID, true
}

// PreviaCampanhaSMS — POST /academia/comunicacao/sms/previa. Nada é enviado.
func PreviaCampanhaSMS(c *gin.Context) {
	_, pub, codigo, _, ok := prepararCampanha(c)
	if !ok {
		return
	}
	ctx, client := c.Request.Context(), apoio.GetDbClient(c)
	cota, err := cotasms.Saldo(ctx, client.DB(), codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	teto, usados, err := notificacoes.UsoDiario(ctx, client.DB(), codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	n := len(pub.Destinatarios)
	motivo := ""
	switch {
	case n == 0:
		motivo = "nenhum destinatário"
	case int64(n) > cota.Saldo:
		motivo = "a cota de SMS não chega"
	case usados+n > teto:
		motivo = "o limite diário de SMS não chega"
	}
	ignorados := len(pub.Ignorados)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"total_usuarios": pub.Usuarios, "total_sms": n, "total_ignorados": ignorados,
		"usuarios":      pub.Pessoas[:min(len(pub.Pessoas), maxDestinatariosDe)],
		"destinatarios": pub.Destinatarios[:min(n, maxDestinatariosDe)], "ignorados": pub.Ignorados[:min(ignorados, maxDestinatariosDe)],
		"cota_disponivel": cota.Saldo, "limite_diario": gin.H{"teto": teto, "usados": usados, "restante": max(0, teto-usados)},
		"confirmacao": pub.confirmacao(), "pode_enviar": motivo == "", "motivo": motivo,
	}})
}

// EnviarCampanhaSMS — POST /academia/comunicacao/sms/envios. Exige o envio_id
// (repetir não envia duas vezes) e a confirmação devolvida pela prévia.
func EnviarCampanhaSMS(c *gin.Context) {
	req, pub, codigo, userID, ok := prepararCampanha(c)
	if !ok {
		return
	}
	envio, err := uuid.Parse(req.EnvioID)
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("envio_id deve ser um UUID"))
		return
	}
	if len(pub.Destinatarios) == 0 {
		utils.RespondWithValidationError(c, fmt.Errorf("não há destinatários para este envio"))
		return
	}
	if req.Confirmacao != pub.confirmacao() {
		utils.RespondWithErrorData(c, http.StatusConflict, "o público ou o texto mudou desde a prévia: confira e confirme outra vez",
			errors.New("previa_desatualizada"), gin.H{"code": "previa_desatualizada"})
		return
	}
	mensagens := make([]notificacoes.MensagemCampanha, len(pub.Destinatarios))
	for i, d := range pub.Destinatarios {
		mensagens[i] = notificacoes.MensagemCampanha{Destinatario: d.Telefone, Texto: d.Texto, UsuarioID: d.ID, UsuarioTipo: d.Tipo}
	}
	client := apoio.GetDbClient(c)
	audit := apoio.AuditoriaDaRequisicao(c, userID, "academia")
	n := 0
	err = client.ComAuditoriaComAtor(c.Request.Context(), audit, apoio.AtorDaRequisicao(c), func(tx *sqlx.Tx, aud *db.Auditor) error {
		var e error
		if n, e = notificacoes.EnfileirarCampanha(c.Request.Context(), tx, codigo, envio.String(), mensagens); e != nil || n == 0 {
			return e
		}
		return aud.Registrar(c.Request.Context(), db.EntradaAuditoria{
			EntidadeTipo: "EnvioSMS", EntidadeID: envio.String(), CodigoAcademia: codigo, Acao: "EnvioSMSConfirmado",
			Depois: map[string]any{"texto": req.Texto, "filtros": req.Filtros, "usuarios": req.Usuarios, "sms": n, "ignorados": len(pub.Ignorados)},
		})
	})
	switch {
	case errors.Is(err, notificacoes.ErrSemCotaSMS):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "cota_sms_insuficiente"})
	case errors.Is(err, notificacoes.ErrTetoDiario):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "limite_diario_sms"})
	case err != nil:
		utils.RespondWithInternalError(c, err)
	default:
		notificacoes.Para(client).Acordar()
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"envio_id": envio, "enfileirados": n, "ignorados": len(pub.Ignorados), "repetido": n == 0}})
	}
}

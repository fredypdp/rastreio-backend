// Package contas reúne os handlers das contas de secretário, professor e
// encarregado (Plano de Atualizações, Parte 4).
package contas

import (
	"fmt"
	"net/http"
	"spuri/internal/termos"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/permissoes"
	"spuri/internal/projections"
	"spuri/internal/utils"
)

// ── Contexto da academia ────────────────────────────────────────────────────

type academiaCtx struct {
	ID     uuid.UUID
	Codigo string
}

// academiaDaRequisicao devolve a academia EFETIVA (a própria academia, ou a do
// secretário que age em nome dela).
func academiaDaRequisicao(c *gin.Context) (*academiaCtx, bool) {
	id, ok := middleware.GetUserID(c)
	if !ok {
		utils.RespondWithUnauthorizedError(c)
		return nil, false
	}
	cod, _ := c.Get("codigo_academia")
	codigo, _ := cod.(string)
	if codigo == "" {
		a, err := apoio.GetAcademiaProjection(c).GetByID(id)
		if err != nil || a == nil {
			utils.RespondWithNotFoundError(c, "academia")
			return nil, false
		}
		codigo = a.CodigoAcademia
	}
	return &academiaCtx{ID: id, Codigo: codigo}, true
}

// contaDaAcademia carrega a conta do tipo indicado e garante que pertence à academia.
func contaDaAcademia(c *gin.Context, ac *academiaCtx, tipo string) (*projections.ContaDTO, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("id inválido"))
		return nil, false
	}
	conta, err := apoio.GetContasProjection(c).GetByID(id, tipo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	if conta == nil || conta.Status == aggregates.StatusContaDeletado ||
		conta.CodigoAcademia == nil || *conta.CodigoAcademia != ac.Codigo {
		// Mesma resposta para "não existe" e "é de outra academia": não revela existência.
		utils.RespondWithNotFoundError(c, tipo)
		return nil, false
	}
	return conta, true
}

// ── Criação comum ───────────────────────────────────────────────────────────

// enviarCredenciais envia as credenciais DEPOIS do commit (falha nunca desfaz a
// criação). O canal é o de apoio.CredenciaisPorEmail: secretário por e-mail;
// professor por SMS (por e-mail só na demonstração, que não emite SMS).
func enviarCredenciais(c *gin.Context, ac *academiaCtx, tipo string, contaID uuid.UUID, audit db.AuditContext, p *apoio.ContaPreparada) apoio.ResultadoCredenciais {
	email := ""
	if p.Dados.Email != nil {
		email = strings.TrimSpace(*p.Dados.Email)
	}
	demo := emDemonstracao(c, ac)
	if apoio.CredenciaisPorEmail(tipo, email, demo) {
		if email == "" {
			return apoio.ResultadoCredenciais{Canal: "email", Motivo: apoio.MotivoCanalEmailIndisponivel}
		}
		return apoio.EnviarAtivacaoEmail(c, audit, apoio.ContaAAtivar{
			Tipo: tipo, ID: contaID, Email: email, Nome: p.Dados.Nome, Identificador: p.Dados.Codigo,
		}, false)
	}
	ator := apoio.AtorComunicacao{ID: ac.ID, Tipo: "academia", CodigoAcademia: ac.Codigo}
	return apoio.EnviarCredenciaisSMS(c.Request.Context(), c, ator, audit, p.SMS, p.Dados.Nome, p.Dados.Codigo, p.Senha, false)
}

// emDemonstracao diz se a academia está com a demonstração gratuita vigente.
func emDemonstracao(c *gin.Context, ac *academiaCtx) bool {
	client := apoio.GetDbClient(c)
	if client == nil {
		return false
	}
	em, err := modulos.ParaCliente(client).EmDemonstracao(c.Request.Context(), ac.Codigo)
	return err == nil && em
}

// exigirEmailNaDemonstracao recusa, ANTES de gravar, a criação sem e-mail
// durante a demonstração: sem SMS, o e-mail é o único canal das credenciais.
func exigirEmailNaDemonstracao(c *gin.Context, ac *academiaCtx, p *apoio.ContaPreparada) bool {
	if !emDemonstracao(c, ac) {
		return true
	}
	if p.Dados.Email == nil || strings.TrimSpace(*p.Dados.Email) == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("durante a demonstração gratuita as credenciais são enviadas por e-mail: informe o e-mail"))
		return false
	}
	return true
}

func dtoDaConta(a *aggregates.ContaPessoa) gin.H {
	h := gin.H{
		"id": a.ID, "tipo": a.Tipo, "codigo": a.Codigo, "nome": a.Nome, "genero": a.Genero,
		"data_nascimento": a.DataNascimento.Format("2006-01-02"), "telefone": a.Telefone,
		"email": a.Email, "status": a.Status, "email_verificado": a.EmailVerificado,
		"codigo_academia": a.CodigoAcademia,
	}
	return h
}

// ============================================================================
// Secretários — ações RESERVADAS à academia (internal/permissoes/rotas.go)
// ============================================================================

type pedidoSecretario struct {
	apoio.PedidoConta
	Permissoes      []string `json:"permissoes"`
	TodasPermissoes bool     `json:"todas_permissoes"`
}

// ListarPermissoes — GET /academia/permissoes: catálogo para a tela de criação.
func ListarPermissoes(c *gin.Context) {
	// Parte 12: os rótulos falam "Disciplina" ou "Cadeira" conforme o nível da academia.
	catalogo := make([]permissoes.Permissao, len(permissoes.Catalogo))
	for i, p := range permissoes.Catalogo {
		p.Rotulo, p.Descricao, p.Grupo = termos.Para(c, p.Rotulo), termos.Para(c, p.Descricao), termos.Para(c, p.Grupo)
		catalogo[i] = p
	}
	c.JSON(http.StatusOK, gin.H{"data": catalogo})
}

// CriarSecretario — POST /academia/secretarios
func CriarSecretario(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	var req pedidoSecretario
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
		return
	}
	perms := req.Permissoes
	if req.TodasPermissoes {
		perms = permissoes.Todas()
	}
	// Parte 31: o e-mail do secretário é obrigatório (é o canal das credenciais).
	if req.Email == nil || strings.TrimSpace(*req.Email) == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("o e-mail do secretário é obrigatório: é para ele que as credenciais são enviadas"))
		return
	}
	prep, ok := apoio.PrepararConta(c, aggregates.TipoContaSecretario, "do secretário", req.PedidoConta)
	if !ok {
		return
	}
	sec := aggregates.NewSecretario()
	if err := sec.Criar(prep.Dados, ac.ID, ac.Codigo, perms, &ac.ID); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	if err := sec.DefinirSenhaTemporaria(); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	audit := apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")
	if err := apoio.GetRepository(c).SaveWithAudit(sec, audit); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	cred := enviarCredenciais(c, ac, aggregates.TipoContaSecretario, sec.ID, audit, prep)
	h := dtoDaConta(&sec.ContaPessoa)
	h["permissoes"] = sec.Permissoes
	h["credenciais"] = cred
	c.JSON(http.StatusCreated, gin.H{"message": "secretário criado com sucesso", "data": h})
}

// ListarSecretarios — GET /academia/secretarios
func ListarSecretarios(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	lista, err := apoio.GetContasProjection(c).ListarDaAcademia(aggregates.TipoContaSecretario, ac.Codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": lista, "total": len(lista)})
}

// ObterSecretario — GET /academia/secretarios/:id
func ObterSecretario(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	conta, ok := contaDaAcademia(c, ac, aggregates.TipoContaSecretario)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": conta})
}

type pedidoEdicao struct {
	Nome           *string  `json:"nome"`
	Genero         *string  `json:"genero"`
	DataNascimento *string  `json:"data_nascimento"`
	Telefone       *string  `json:"telefone"`
	Email          *string  `json:"email"`
	Permissoes     []string `json:"permissoes"`
}

// aplicarEdicaoDados valida unicidade de e-mail e aplica os dados comuns.
func aplicarEdicaoDados(c *gin.Context, conta *aggregates.ContaPessoa, req pedidoEdicao) bool {
	var dn *time.Time
	if req.DataNascimento != nil {
		t, err := apoio.ParseDataNascimento(*req.DataNascimento)
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return false
		}
		dn = &t
	}
	if req.Email != nil {
		if apoio.EmailEmUso(c, *req.Email, conta.ID.String()) {
			utils.RespondWithConflictError(c, "email já cadastrado no sistema")
			return false
		}
	}
	if err := conta.AtualizarDados(req.Nome, req.Genero, dn, req.Email, req.Telefone); err != nil {
		utils.RespondWithValidationError(c, err)
		return false
	}
	return true
}

// EditarSecretario — PUT /academia/secretarios/:id (dados e/ou permissões)
func EditarSecretario(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	dto, ok := contaDaAcademia(c, ac, aggregates.TipoContaSecretario)
	if !ok {
		return
	}
	var req pedidoEdicao
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
		return
	}
	repo := apoio.GetRepository(c)
	agg, err := repo.Load(dto.ID, aggregates.AggregateSecretario)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	sec, ok2 := agg.(*aggregates.Secretario)
	if !ok2 {
		utils.RespondWithInternalError(c, fmt.Errorf("tipo de aggregate inesperado"))
		return
	}
	antes := apoio.ContatoAntes(c, "secretario", dto.ID)
	if !aplicarEdicaoDados(c, &sec.ContaPessoa, req) {
		return
	}
	if req.Permissoes != nil {
		if err := sec.DefinirPermissoes(req.Permissoes, &ac.ID); err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
	}
	if err := repo.SaveWithAudit(sec, apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	apoio.AvisarContatosAlterados(c, antes, req.Email, req.Telefone)
	h := dtoDaConta(&sec.ContaPessoa)
	h["permissoes"] = sec.Permissoes
	c.JSON(http.StatusOK, gin.H{"message": "secretário atualizado com sucesso", "data": h})
}

// Ciclo de vida comum (ativar, desativar, eliminar) para secretário e professor.
func mudarEstado(c *gin.Context, tipo, aggType, acao string) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	dto, ok := contaDaAcademia(c, ac, tipo)
	if !ok {
		return
	}
	repo := apoio.GetRepository(c)
	agg, err := repo.Load(dto.ID, aggType)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	var base *aggregates.ContaPessoa
	switch a := agg.(type) {
	case *aggregates.Secretario:
		base = &a.ContaPessoa
	case *aggregates.Professor:
		base = &a.ContaPessoa
	default:
		utils.RespondWithInternalError(c, fmt.Errorf("tipo de aggregate inesperado"))
		return
	}
	var motivo struct {
		Motivo string `json:"motivo"`
	}
	_ = c.ShouldBindJSON(&motivo) // corpo opcional
	switch acao {
	case "ativar":
		err = base.Ativar(&ac.ID)
	case "desativar":
		err = base.Desativar(&ac.ID, motivo.Motivo)
	default:
		err = base.Deletar(&ac.ID, motivo.Motivo)
	}
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	if err := repo.SaveWithAudit(agg, apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("conta %s com sucesso", map[string]string{"ativar": "ativada", "desativar": "desativada", "eliminar": "eliminada"}[acao]), "data": gin.H{"id": dto.ID, "status": base.Status}})
}

func AtivarSecretario(c *gin.Context) {
	mudarEstado(c, aggregates.TipoContaSecretario, aggregates.AggregateSecretario, "ativar")
}
func DesativarSecretario(c *gin.Context) {
	mudarEstado(c, aggregates.TipoContaSecretario, aggregates.AggregateSecretario, "desativar")
}
func EliminarSecretario(c *gin.Context) {
	mudarEstado(c, aggregates.TipoContaSecretario, aggregates.AggregateSecretario, "eliminar")
}

// ============================================================================
// Professores — a academia E o secretário (com professores.gerir) criam
// ============================================================================

type pedidoVinculo struct {
	CodigoTurma string    `json:"codigo_turma"`
	MateriaID   uuid.UUID `json:"materia_id"`
}

// pedidoDisciplina é o que o professor pode lecionar: uma matéria num ano acadêmico (o curso
// vem da matéria). Tarefa 149.
type pedidoDisciplina struct {
	MateriaID    uuid.UUID `json:"materia_id"`
	AnoAcademico string    `json:"ano_academico"`
}

type pedidoProfessor struct {
	apoio.PedidoConta
	// Disciplinas (obrigatória, ao menos uma): matéria + ano acadêmico em que o professor pode lecionar. O vínculo com
	// turmas NÃO é feito no cadastro: é feito na gestão de turma (Tarefa 149).
	Disciplinas []pedidoDisciplina `json:"disciplinas"`
	// Vinculos foi retirado do cadastro; se vier preenchido a resposta é um erro claro (em vez
	// de ignorar em silêncio um pedido que não será cumprido).
	Vinculos []pedidoVinculo `json:"vinculos"`
}

// validarDisciplina garante que a matéria existe na academia, está ativa e oferece o ano
// acadêmico pedido (matéria do fundamental tem vários anos; médio e superior, um só).
func validarDisciplina(c *gin.Context, ac *academiaCtx, d pedidoDisciplina) error {
	if d.MateriaID == uuid.Nil || strings.TrimSpace(d.AnoAcademico) == "" {
		return fmt.Errorf("cada disciplina precisa de materia_id e ano_academico")
	}
	materia, err := apoio.GetMateriasProjection(c).GetByID(d.MateriaID)
	if err != nil {
		return err
	}
	if materia == nil || materia.CodigoAcademia != ac.Codigo {
		return fmt.Errorf("matéria não encontrada nesta instituição")
	}
	if materia.Status != "ativo" {
		return fmt.Errorf("a matéria '%s' está %s", materia.Nome, materia.Status)
	}
	oferece := false
	for _, ano := range materia.AnosAcademicos {
		if ano == strings.TrimSpace(d.AnoAcademico) {
			oferece = true
		}
	}
	if !oferece {
		return fmt.Errorf("a matéria '%s' não é oferecida no ano acadêmico '%s'", materia.Nome, d.AnoAcademico)
	}
	return nil
}

// CriarProfessor — POST /academia/professores
func CriarProfessor(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	var req pedidoProfessor
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
		return
	}
	if len(req.Vinculos) > 0 {
		utils.RespondWithValidationError(c, fmt.Errorf("o vínculo com turmas não é feito no cadastro do professor: use a gestão de turma (PUT /academia/turma/:codigo/professores/:materia_id)"))
		return
	}
	// Tarefa 150: o professor tem de ter ao menos uma disciplina (é o que permite escolhê-lo
	// para uma turma na gestão de turma).
	if len(req.Disciplinas) == 0 {
		utils.RespondWithValidationError(c, fmt.Errorf("informe ao menos uma disciplina (matéria e ano acadêmico) para o professor"))
		return
	}
	vistos := map[string]bool{}
	for _, d := range req.Disciplinas {
		chave := d.MateriaID.String() + "|" + strings.TrimSpace(d.AnoAcademico)
		if vistos[chave] {
			utils.RespondWithValidationError(c, fmt.Errorf("disciplina repetida: matéria %s no ano '%s'", d.MateriaID, d.AnoAcademico))
			return
		}
		vistos[chave] = true
		if err := validarDisciplina(c, ac, d); err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
	}
	prep, ok := apoio.PrepararConta(c, aggregates.TipoContaProfessor, "do professor", req.PedidoConta)
	if !ok || !exigirEmailNaDemonstracao(c, ac, prep) {
		return
	}
	criador := ac.ID
	if id, tipo, atua := middleware.GetAtor(c); atua && tipo == "secretario" {
		criador = id
	}
	prof := aggregates.NewProfessor()
	if err := prof.Criar(prep.Dados, ac.ID, ac.Codigo, &criador); err != nil {
		utils.RespondWithValidationError(c, err)
		return
	}
	if err := prof.DefinirSenhaTemporaria(); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	disciplinasCriadas := []gin.H{}
	for _, d := range req.Disciplinas {
		id, err := prof.AtribuirDisciplina(d.MateriaID, d.AnoAcademico, &criador)
		if err != nil {
			utils.RespondWithValidationError(c, err)
			return
		}
		disciplinasCriadas = append(disciplinasCriadas, gin.H{"id": id, "materia_id": d.MateriaID, "ano_academico": strings.TrimSpace(d.AnoAcademico)})
	}
	audit := apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")
	if err := apoio.GetRepository(c).SaveWithAudit(prof, audit); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	cred := enviarCredenciais(c, ac, aggregates.TipoContaProfessor, prof.ID, audit, prep)
	h := dtoDaConta(&prof.ContaPessoa)
	h["disciplinas"] = disciplinasCriadas
	h["vinculos"] = []gin.H{}
	h["credenciais"] = cred
	c.JSON(http.StatusCreated, gin.H{"message": "professor criado com sucesso", "data": h})
}

// ListarProfessores — GET /academia/professores
func ListarProfessores(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	proj := apoio.GetContasProjection(c)
	lista, err := proj.ListarDaAcademia(aggregates.TipoContaProfessor, ac.Codigo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	saida := make([]gin.H, 0, len(lista))
	for _, p := range lista {
		vs, err := proj.VinculosDoProfessor(p.ID)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		ds, err := proj.DisciplinasDoProfessor(p.ID)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		saida = append(saida, gin.H{"professor": p, "vinculos": vs, "disciplinas": ds})
	}
	c.JSON(http.StatusOK, gin.H{"data": saida, "total": len(saida)})
}

// ObterProfessor — GET /academia/professores/:id
func ObterProfessor(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	conta, ok := contaDaAcademia(c, ac, aggregates.TipoContaProfessor)
	if !ok {
		return
	}
	vs, err := apoio.GetContasProjection(c).VinculosDoProfessor(conta.ID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	ds, err := apoio.GetContasProjection(c).DisciplinasDoProfessor(conta.ID)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"professor": conta, "vinculos": vs, "disciplinas": ds}})
}

func carregarProfessor(c *gin.Context, id uuid.UUID) (*aggregates.Professor, bool) {
	agg, err := apoio.GetRepository(c).Load(id, aggregates.AggregateProfessor)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	p, ok := agg.(*aggregates.Professor)
	if !ok {
		utils.RespondWithInternalError(c, fmt.Errorf("tipo de aggregate inesperado"))
		return nil, false
	}
	return p, true
}

func atorProfessores(c *gin.Context, ac *academiaCtx) uuid.UUID {
	if id, tipo, ok := middleware.GetAtor(c); ok && tipo == "secretario" {
		return id
	}
	return ac.ID
}

// EditarProfessor — PUT /academia/professores/:id (dados pessoais)
func EditarProfessor(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	dto, ok := contaDaAcademia(c, ac, aggregates.TipoContaProfessor)
	if !ok {
		return
	}
	var req pedidoEdicao
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("body inválido"))
		return
	}
	prof, ok := carregarProfessor(c, dto.ID)
	if !ok {
		return
	}
	antes := apoio.ContatoAntes(c, "professor", dto.ID)
	if !aplicarEdicaoDados(c, &prof.ContaPessoa, req) {
		return
	}
	if err := apoio.GetRepository(c).SaveWithAudit(prof, apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	apoio.AvisarContatosAlterados(c, antes, req.Email, req.Telefone)
	c.JSON(http.StatusOK, gin.H{"message": "professor atualizado com sucesso", "data": dtoDaConta(&prof.ContaPessoa)})
}

func AtivarProfessor(c *gin.Context) {
	mudarEstado(c, aggregates.TipoContaProfessor, aggregates.AggregateProfessor, "ativar")
}
func DesativarProfessor(c *gin.Context) {
	mudarEstado(c, aggregates.TipoContaProfessor, aggregates.AggregateProfessor, "desativar")
}
func EliminarProfessor(c *gin.Context) {
	mudarEstado(c, aggregates.TipoContaProfessor, aggregates.AggregateProfessor, "eliminar")
}

// RemoverVinculoProfessor — DELETE /academia/professores/:id/vinculos/:vinculo_id
func RemoverVinculoProfessor(c *gin.Context) {
	ac, ok := academiaDaRequisicao(c)
	if !ok {
		return
	}
	dto, ok := contaDaAcademia(c, ac, aggregates.TipoContaProfessor)
	if !ok {
		return
	}
	vid, err := uuid.Parse(c.Param("vinculo_id"))
	if err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("vinculo_id inválido"))
		return
	}
	prof, ok := carregarProfessor(c, dto.ID)
	if !ok {
		return
	}
	por := atorProfessores(c, ac)
	if err := prof.RemoverVinculo(vid, &por, "removido_pela_academia"); err != nil {
		utils.RespondWithNotFoundError(c, "vínculo")
		return
	}
	if err := apoio.GetRepository(c).SaveWithAudit(prof, apoio.AuditoriaDaRequisicao(c, ac.ID, "academia")); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "vínculo removido com sucesso"})
}

func recarregarSilencioso(c *gin.Context, id uuid.UUID) (*aggregates.Professor, bool) {
	agg, err := apoio.GetRepository(c).Load(id, aggregates.AggregateProfessor)
	if err != nil {
		return nil, false
	}
	p, ok := agg.(*aggregates.Professor)
	return p, ok
}

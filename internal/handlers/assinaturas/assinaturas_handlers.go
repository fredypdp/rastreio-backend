// Package assinaturas expõe a API de módulos e assinaturas (Parte 9):
// "Minha assinatura / Módulos" da academia, cotações, demonstração gratuita,
// módulos ativos de qualquer perfil e a edição de preços pelo FPP.
//
// O bloqueio por módulo NÃO está aqui: está no AuthMiddleware
// (internal/middleware/modulo_gate.go). Estas rotas são isentas do bloqueio
// (a academia sempre entra, vê o estado real e contrata).
package assinaturas

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/handlers/apoio"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/services"
	"spuri/internal/utils"
)

func servico(c *gin.Context) *modulos.Servico {
	client := apoio.GetDbClient(c)
	if client == nil {
		return nil
	}
	return modulos.ParaCliente(client)
}

// ── Módulos ativos (qualquer perfil) ─────────────────────────────────────────

// ModulosAtivos — GET /modulos/ativos. A lista de módulos da academia onde o
// usuário atua (secretário e encarregado já agem como a academia e o educando),
// para o front reservar botões e avisos. Quem não tem academia recebe lista vazia.
func ModulosAtivos(c *gin.Context) {
	svc := servico(c)
	if svc == nil {
		utils.RespondWithInternalError(c, errors.New("cliente de banco ausente"))
		return
	}
	tipo, _ := middleware.GetUserType(c)
	_, temAtor := c.Get("ator_id")
	podeContratar := tipo == "academia" && !temAtor
	codigo, err := middleware.CodigoAcademiaDoUsuario(c)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	resp := gin.H{"codigo_academia": codigo, "modulos": []modulos.EstadoModulo{}, "pode_contratar": podeContratar, "em_demonstracao": false}
	if codigo != "" {
		estados, err := svc.Estados(c.Request.Context(), codigo)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return
		}
		resp["modulos"] = estados
		resp["em_demonstracao"], _ = svc.EmDemonstracao(c.Request.Context(), codigo)
	}
	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// ── Minha assinatura / Módulos (academia) ────────────────────────────────────

type moduloView struct {
	ID                string                 `json:"id"`
	Nome              string                 `json:"nome"`
	TipoPreco         modulos.TipoPreco      `json:"tipo_preco"`
	CobraPorEstudante bool                   `json:"cobra_por_estudante"`
	Estado            modulos.EstadoModulo   `json:"estado"`
	Planos            []planoView            `json:"planos"`
	Pacotes           []pacoteView           `json:"pacotes,omitempty"`
	Precos            []modulos.PrecoVigente `json:"precos"`
}

type planoView struct {
	modulos.Plano
	// Valor é o preço fixo do plano (Facturação) ao preço vigente; vazio nos demais.
	Valor *float64 `json:"valor,omitempty"`
}

type pacoteView struct {
	modulos.Pacote
	PrecoPorSMS float64 `json:"preco_por_sms"`
	Total       float64 `json:"total"`
}

// montarAssinatura reúne o que a tela "Minha assinatura / Módulos" precisa.
func montarAssinatura(ctx context.Context, svc *modulos.Servico, codigo string, comCatalogo bool) (gin.H, error) {
	estados, err := svc.Estados(ctx, codigo)
	if err != nil {
		return nil, err
	}
	periodos, err := svc.PeriodosDaAcademia(ctx, codigo)
	if err != nil {
		return nil, err
	}
	vagas, err := svc.Vagas(ctx, codigo)
	if err != nil {
		return nil, err
	}
	anterior, err := svc.LimiteAnterior(ctx, codigo)
	if err != nil {
		return nil, err
	}
	emDemo, err := svc.EmDemonstracao(ctx, codigo)
	if err != nil {
		return nil, err
	}
	usada := false
	for _, p := range periodos {
		if p.Origem == modulos.OrigemDemonstracao {
			usada = true
			break
		}
	}
	// Parte 30: a demonstração é para quem ainda não paga. Com plano ou módulo
	// pago em curso ela deixa de ser oferecida, sem dizer que "já foi usada" a quem
	// apenas paga (motivo_indisponivel separa os dois casos).
	planoPago, err := svc.PlanoPagoEmCurso(ctx, codigo)
	if err != nil {
		return nil, err
	}
	contratada, err := svc.GestaoContratada(ctx, codigo)
	if err != nil {
		return nil, err
	}
	motivoIndisponivel := ""
	switch {
	case usada:
		motivoIndisponivel = "ja_usada"
	case planoPago:
		motivoIndisponivel = "plano_pago_em_curso"
	}
	out := gin.H{
		"codigo_academia": codigo,
		"limite":          gin.H{"vigente": vagas.Limite, "anterior": anterior, "estudantes_ativos": vagas.Ativos, "vagas_restantes": vagas.Restam},
		"demonstracao": gin.H{
			"disponivel": !usada && !planoPago, "usada": usada, "em_curso": emDemo,
			"plano_pago_em_curso": planoPago, "motivo_indisponivel": motivoIndisponivel,
		},
		// Parte 39: sem Gestão Acadêmica paga em curso os outros módulos não se
		// contratam (a demonstração não conta).
		"gestao_academica_contratada": contratada,
		"estados":                     estados,
		"periodos":                    periodos,
	}
	if !comCatalogo {
		return out, nil
	}
	if err := svc.GarantirPrecosIniciais(ctx); err != nil {
		return nil, err
	}
	precos, err := svc.ListarPrecos(ctx)
	if err != nil {
		return nil, err
	}
	vigentes, err := svc.PrecosVigentes(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]moduloView, 0, len(modulos.Catalogo))
	for i, m := range modulos.Catalogo {
		v := moduloView{ID: m.ID, Nome: m.Nome, TipoPreco: m.Tipo, CobraPorEstudante: m.CobraPorEstudante, Estado: estados[i],
			Planos: []planoView{}, Precos: []modulos.PrecoVigente{}}
		for _, p := range precos {
			if p.Modulo == m.ID {
				v.Precos = append(v.Precos, p)
			}
		}
		for _, pl := range m.Planos {
			v.Planos = append(v.Planos, planoView{Plano: pl})
		}
		if m.ID == modulos.Comunicacao {
			for _, p := range modulos.PacotesSMS {
				por := vigentes[p.ChavePreco]
				v.Pacotes = append(v.Pacotes, pacoteView{Pacote: p, PrecoPorSMS: por, Total: float64(int(float64(p.Quantidade)*por*100+0.5)) / 100})
			}
		}
		views = append(views, v)
	}
	out["modulos"] = views
	return out, nil
}

// MinhaAssinatura — GET /academia/modulos (reservada à academia).
func MinhaAssinatura(c *gin.Context) {
	svc := servico(c)
	codigo, ok := codigoDaAcademia(c, svc)
	if !ok {
		return
	}
	data, err := montarAssinatura(c.Request.Context(), svc, codigo, true)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// AssinaturaDaAcademiaAdmin — GET /admin/academias/:codigo/modulos (só FPP): o
// limite e os períodos de qualquer academia, visíveis ao FPP.
func AssinaturaDaAcademiaAdmin(c *gin.Context) {
	svc := servico(c)
	if svc == nil {
		utils.RespondWithInternalError(c, errors.New("cliente de banco ausente"))
		return
	}
	codigo := strings.TrimSpace(c.Param("codigo"))
	var existe int
	if err := apoio.GetDbClient(c).DB().GetContext(c.Request.Context(), &existe, `SELECT COUNT(*) FROM projection_academias WHERE codigo_academia = $1`, codigo); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if existe == 0 {
		utils.RespondWithNotFoundError(c, "academia")
		return
	}
	data, err := montarAssinatura(c.Request.Context(), svc, codigo, false)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func codigoDaAcademia(c *gin.Context, svc *modulos.Servico) (string, bool) {
	if svc == nil {
		utils.RespondWithInternalError(c, errors.New("cliente de banco ausente"))
		return "", false
	}
	codigo, err := middleware.CodigoAcademiaDoUsuario(c)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return "", false
	}
	if codigo == "" {
		utils.RespondWithNotFoundError(c, "academia")
		return "", false
	}
	return codigo, true
}

// ── Cotações ─────────────────────────────────────────────────────────────────

func responderErroCotacao(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, modulos.ErrModuloDesconhecido), errors.Is(err, modulos.ErrPlanoDesconhecido):
		utils.RespondWithNotFoundError(c, "plano")
	case errors.Is(err, modulos.ErrPlanoGratuito), errors.Is(err, modulos.ErrLimiteInvalido),
		errors.Is(err, modulos.ErrQuantidadeInvalida), errors.Is(err, modulos.ErrLimiteAbaixoDosAtivos),
		errors.Is(err, modulos.ErrLimiteNaoSeInforma):
		utils.RespondWithValidationError(c, err)
	case errors.Is(err, modulos.ErrGestaoObrigatoria):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "gestao_academica_obrigatoria"})
	case errors.Is(err, modulos.ErrSemGestaoEmCurso):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "sem_gestao_em_curso"})
	default:
		utils.RespondWithInternalError(c, err)
	}
	return true
}

// CotarPlano — GET /academia/modulos/cotacao?modulo=&plano=&limite= (reservada
// à academia). Calcula o preço ao preço VIGENTE; o período contratado o congela.
func CotarPlano(c *gin.Context) {
	svc := servico(c)
	codigo, ok := codigoDaAcademia(c, svc)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	limiteTexto, informado := c.GetQuery("limite")
	limite, _ := strconv.Atoi(strings.TrimSpace(limiteTexto))
	modulo, plano := c.Query("modulo"), c.Query("plano")
	if informado && modulos.EhComplementar(modulo) {
		responderErroCotacao(c, modulos.ErrLimiteNaoSeInforma)
		return
	}
	cot, err := svc.CotarContratacao(ctx, codigo, modulo, plano, limite, nil)
	if responderErroCotacao(c, err) {
		return
	}
	ativos, _ := svc.EstudantesAtivos(ctx, codigo)
	anterior, _ := svc.LimiteAnterior(ctx, codigo)
	c.JSON(http.StatusOK, gin.H{"data": cot, "estudantes_ativos": ativos, "limite_anterior": anterior})
}

// CotarExcedente — GET /academia/modulos/excedente/cotacao?quantidade=
// (reservada à academia): uma linha por módulo com período pago em curso, com os
// preços congelados no período e os meses que faltam.
func CotarExcedente(c *gin.Context) {
	svc := servico(c)
	codigo, ok := codigoDaAcademia(c, svc)
	if !ok {
		return
	}
	qtd, _ := strconv.Atoi(strings.TrimSpace(c.Query("quantidade")))
	cot, err := svc.CotarExcedenteDaAcademia(c.Request.Context(), codigo, qtd)
	if responderErroCotacao(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cot})
}

// ── Demonstração gratuita ────────────────────────────────────────────────────

// AtivarDemonstracao — POST /academia/modulos/demonstracao (reservada à
// academia): ativa, uma única vez, os 15 dias gratuitos de Gestão Acadêmica e
// Finanças. Sem cobrança.
func AtivarDemonstracao(c *gin.Context) {
	svc := servico(c)
	codigo, ok := codigoDaAcademia(c, svc)
	if !ok {
		return
	}
	academiaID, _ := middleware.GetUserID(c)
	ps, err := svc.AtivarDemonstracao(c.Request.Context(), codigo, academiaID, c.ClientIP())
	switch {
	case errors.Is(err, modulos.ErrDemonstracaoJaUsada):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "demonstracao_ja_usada"})
		return
	case errors.Is(err, modulos.ErrDemonstracaoComPlanoPago):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "demonstracao_indisponivel_com_plano_pago"})
		return
	case errors.Is(err, modulos.ErrAcademiaNaoAprovada):
		utils.RespondWithError(c, http.StatusForbidden, err.Error(), err)
		return
	case err != nil:
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "demonstração gratuita ativada por 15 dias", "data": gin.H{"periodos": ps}})
}

// ── Preços (só FPP) ──────────────────────────────────────────────────────────

// ListarPrecos — GET /admin/modulos/precos.
func ListarPrecos(c *gin.Context) {
	svc := servico(c)
	if svc == nil {
		utils.RespondWithInternalError(c, errors.New("cliente de banco ausente"))
		return
	}
	if err := svc.GarantirPrecosIniciais(c.Request.Context()); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	ps, err := svc.ListarPrecos(c.Request.Context())
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ps})
}

// ListarVersoesPreco — GET /admin/modulos/precos/:chave/versoes?limit=&offset=.
func ListarVersoesPreco(c *gin.Context) {
	svc := servico(c)
	if svc == nil {
		utils.RespondWithInternalError(c, errors.New("cliente de banco ausente"))
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))
	vs, err := svc.ListarVersoes(c.Request.Context(), c.Param("chave"), limit, offset)
	if errors.Is(err, modulos.ErrChavePrecoDesconhecida) {
		utils.RespondWithNotFoundError(c, "preço")
		return
	}
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": vs})
}

type adminAtor struct {
	ID              uuid.UUID `db:"id"`
	Nome            string    `db:"nome"`
	Email           string    `db:"email"`
	EmailVerificado bool      `db:"email_verificado"`
}

func carregarAdmin(c *gin.Context, id uuid.UUID) (*adminAtor, error) {
	var a adminAtor
	err := apoio.GetDbClient(c).DB().GetContext(c.Request.Context(), &a, `SELECT id, nome, COALESCE(email,'') AS email, COALESCE((SELECT cr.email_verificado FROM credenciais_conta cr WHERE cr.conta_tipo = 'admin' AND cr.conta_id = projection_admins.id), false) AS email_verificado FROM projection_admins WHERE id = $1 AND status = 'ativo' AND deleted_at IS NULL`, id)
	return &a, err
}

func responderErroPreco(c *gin.Context, err error) bool {
	var ev *utils.ErroValorMonetario
	switch {
	case err == nil:
		return false
	case errors.As(err, &ev):
		utils.RespondWithValidationError(c, err)
	case errors.Is(err, modulos.ErrChavePrecoDesconhecida):
		utils.RespondWithNotFoundError(c, "preço")
	case errors.Is(err, modulos.ErrPrecoIgualAoAtual), errors.Is(err, modulos.ErrMotivoObrigatorio), errors.Is(err, modulos.ErrMotivoLongo):
		utils.RespondWithValidationError(c, err)
	case errors.Is(err, modulos.ErrAlteracaoNaoEncontrada):
		utils.RespondWithNotFoundError(c, "alteração de preço")
	case errors.Is(err, modulos.ErrPrecoMudouNoMeioTempo):
		utils.RespondWithErrorData(c, http.StatusConflict, err.Error(), err, gin.H{"code": "preco_mudou"})
	default:
		utils.RespondWithInternalError(c, err)
	}
	return true
}

// doisFatoresSenderFactory é o remetente do código por e-mail (variável para os testes).
var doisFatoresSenderFactory = func(c *gin.Context) services.DoisFatoresSender { return apoio.GetEmailService(c) }

func doisFatores(c *gin.Context) *services.DoisFatoresService {
	return services.NewDoisFatoresService(apoio.GetDbClient(c).DB(), doisFatoresSenderFactory(c))
}

// SolicitarAlteracaoPreco — POST /admin/modulos/precos/alteracoes (só FPP).
// Corpo: {chave, valor, motivo}. Valida (validador monetário da Parte 8), envia
// o código por e-mail e guarda o pedido. O preço NÃO muda até confirmar.
func SolicitarAlteracaoPreco(c *gin.Context) {
	svc := servico(c)
	adminID, ok := middleware.GetUserID(c)
	if svc == nil || !ok {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	var req struct {
		Chave  string   `json:"chave"`
		Valor  *float64 `json:"valor"`
		Motivo string   `json:"motivo"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Valor == nil {
		utils.RespondWithValidationError(c, fmt.Errorf("envie {chave, valor, motivo}"))
		return
	}
	ctx := c.Request.Context()
	if err := svc.GarantirPrecosIniciais(ctx); err != nil {
		utils.RespondWithInternalError(c, err)
		return
	}
	if _, err := svc.ValidarPedidoPreco(ctx, req.Chave, *req.Valor, req.Motivo); responderErroPreco(c, err) {
		return
	}
	admin, err := carregarAdmin(c, adminID)
	if err != nil {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	if !admin.EmailVerificado || admin.Email == "" {
		utils.RespondWithError(c, http.StatusForbidden, "verifique o seu e-mail antes de alterar preços: o código de confirmação é enviado para ele", nil)
		return
	}
	d, err := doisFatores(c).Criar(ctx, adminID, "admin", services.DoisFatoresFinalidadeAlteracaoPreco, admin.Email, admin.Nome, nil)
	if err != nil {
		apoio.ResponderErroDoisFatores(c, err, http.StatusBadRequest)
		return
	}
	alt, err := svc.RegistrarAlteracaoPendente(ctx, adminID, d.ID, req.Chave, *req.Valor, req.Motivo)
	if responderErroPreco(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Enviámos um código de 6 dígitos para %s.", apoio.MaskEmail(d.EmailDestino)), "data": gin.H{
		"alteracao_id": alt.ID, "chave": alt.Chave, "valor_anterior": alt.ValorAnterior, "valor_novo": alt.ValorNovo,
		"email_mascarado": apoio.MaskEmail(d.EmailDestino), "expira_em_segundos": d.ExpiraEmSegundos, "reenvio_em_segundos": d.ReenvioEmSegundos,
	}})
}

// AvisosPrecoSender envia os avisos dos eventos 42 e 43 (variável para os testes).
type AvisosPrecoSender interface {
	EnviarAvisoPrecoModuloAdmin(destinatario, nome string, a services.AvisoPrecoModulo) error
	EnviarAvisoPrecoModuloAcademia(destinatario, nome string, a services.AvisoPrecoModulo) error
}

var avisosPrecoSenderFactory = func(c *gin.Context) AvisosPrecoSender { return apoio.GetEmailService(c) }

// ConfirmarAlteracaoPreco — POST /admin/modulos/precos/alteracoes/:id/confirmar
// (só FPP). Corpo: {codigo}. Verifica o código, cria a nova versão do preço
// (sem apagar as anteriores), audita e SÓ DEPOIS envia os avisos.
func ConfirmarAlteracaoPreco(c *gin.Context) {
	svc := servico(c)
	adminID, ok := middleware.GetUserID(c)
	if svc == nil || !ok {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	altID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondWithNotFoundError(c, "alteração de preço")
		return
	}
	var req struct {
		Codigo string `json:"codigo"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithValidationError(c, fmt.Errorf("envie {codigo}"))
		return
	}
	ctx := c.Request.Context()
	desafio, err := svc.DesafioDaAlteracao(ctx, adminID, altID)
	if responderErroPreco(c, err) {
		return
	}
	if _, err := doisFatores(c).Verificar(ctx, desafio, req.Codigo, services.DoisFatoresFinalidadeAlteracaoPreco, &services.UsuarioDoisFatores{ID: adminID, Tipo: "admin"}); err != nil {
		apoio.ResponderErroDoisFatores(c, err, http.StatusBadRequest)
		return
	}
	admin, err := carregarAdmin(c, adminID)
	if err != nil {
		utils.RespondWithUnauthorizedError(c)
		return
	}
	audit := apoio.AuditoriaDaRequisicao(c, adminID, "admin")
	res, err := svc.ConfirmarAlteracao(ctx, audit, altID, adminID, admin.Nome)
	if responderErroPreco(c, err) {
		return
	}
	// Alteração salva: só agora saem os avisos (um por alteração e por destinatário).
	avisarAlteracao(ctx, c, svc, res)
	c.JSON(http.StatusOK, gin.H{"message": "preço alterado; vale só para quem ainda não contratou o módulo", "data": res})
}

func avisarAlteracao(ctx context.Context, c *gin.Context, svc *modulos.Servico, res *modulos.AlteracaoAplicada) {
	m, _ := modulos.BuscarModulo(res.Modulo)
	aviso := services.AvisoPrecoModulo{ModuloNome: m.Nome, Descricao: res.Descricao, ValorAnterior: res.ValorAnterior, ValorNovo: res.ValorNovo, Em: res.Em}
	sender := avisosPrecoSenderFactory(c)
	enviados := map[string]bool{}
	if fpps, err := svc.OutrosFPP(ctx, res.AlteradoPor); err != nil {
		log.Printf("[modulos] avisos aos FPP: %v", err)
	} else {
		a := aviso
		a.AlteradoPor = res.AlteradoPorNome
		for _, d := range fpps {
			k := strings.ToLower(d.Email)
			if enviados["admin|"+k] {
				continue
			}
			enviados["admin|"+k] = true
			if err := sender.EnviarAvisoPrecoModuloAdmin(d.Email, d.Nome, a); err != nil {
				log.Printf("[modulos] aviso de preço ao FPP não enviado: %v", err)
			}
		}
	}
	if academias, err := svc.AcademiasComModuloContratado(ctx, res.Modulo); err != nil {
		log.Printf("[modulos] avisos às academias: %v", err)
	} else {
		for _, d := range academias { // sem o nome de quem alterou
			k := strings.ToLower(d.Email)
			if enviados["academia|"+k] {
				continue
			}
			enviados["academia|"+k] = true
			if err := sender.EnviarAvisoPrecoModuloAcademia(d.Email, d.Nome, aviso); err != nil {
				log.Printf("[modulos] aviso de preço à academia não enviado: %v", err)
			}
		}
	}
}

// SubstituirEnviosParaTestes troca o remetente do código de confirmação e dos
// avisos de preço (só testes); devolve a função que restaura os originais.
func SubstituirEnviosParaTestes(codigo services.DoisFatoresSender, avisos AvisosPrecoSender) func() {
	a1, a2 := doisFatoresSenderFactory, avisosPrecoSenderFactory
	doisFatoresSenderFactory = func(*gin.Context) services.DoisFatoresSender { return codigo }
	avisosPrecoSenderFactory = func(*gin.Context) AvisosPrecoSender { return avisos }
	return func() { doisFatoresSenderFactory, avisosPrecoSenderFactory = a1, a2 }
}

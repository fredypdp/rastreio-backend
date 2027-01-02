package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"golang.org/x/time/rate"

	"spuri/internal/db"
	"spuri/internal/facturacao"
	"spuri/internal/handlers/academias"
	"spuri/internal/handlers/administradores"
	"spuri/internal/handlers/apoio"
	"spuri/internal/handlers/assinaturas"
	"spuri/internal/handlers/autenticacao"
	"spuri/internal/handlers/avaliacoes"
	"spuri/internal/handlers/comunicacao"
	"spuri/internal/handlers/contas"
	"spuri/internal/handlers/cursos"
	"spuri/internal/handlers/documentos"
	"spuri/internal/handlers/estudantes"
	facturacaohttp "spuri/internal/handlers/facturacao"
	"spuri/internal/handlers/faltas"
	"spuri/internal/handlers/finance"
	"spuri/internal/handlers/lotes"
	"spuri/internal/handlers/materias"
	"spuri/internal/handlers/notas"
	"spuri/internal/handlers/registros"
	"spuri/internal/handlers/servicosextras"
	"spuri/internal/handlers/sumarios"
	"spuri/internal/handlers/turmas"
	"spuri/internal/jobs"
	"spuri/internal/middleware"
	"spuri/internal/modulos"
	"spuri/internal/monitoring"
	"spuri/internal/notificacoes"
	"spuri/internal/projections"
	"spuri/internal/services"
	"spuri/internal/storage"
	"spuri/internal/sysconfig"
	"spuri/internal/termos"
	"spuri/internal/utils"
)

var (
	dbClient        *db.Client
	repository      *db.AggregateRepository
	projManager     *projections.Manager
	jobStore        *jobs.Store
	jobWorker       *jobs.Worker
	jobNotifier     *jobs.Notifier
	storageProvider storage.StorageProvider
)

// requestIDPattern define os caracteres permitidos num X-Request-ID externo.
var requestIDPattern = regexp.MustCompile(`^[a-zA-Z0-9\-]{1,64}$`)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	env := strings.ToLower(strings.TrimSpace(os.Getenv("ENV")))
	if env != "production" {
		if err := godotenv.Load(); err != nil {
			log.Println("[WARN] Arquivo .env não encontrado")
		}
	}
	if err := middleware.ValidateJWTConfig(); err != nil {
		log.Fatalf("[FATAL] configuração JWT inválida: %v", err)
	}

	if err := initDB(); err != nil {
		log.Fatalf("[ERROR] Erro ao conectar ao banco de dados: %v", err)
	}
	defer dbClient.Close()

	if err := initStorage(); err != nil {
		log.Fatalf("[ERROR] Erro ao inicializar armazenamento: %v", err)
	}

	if err := initProjections(); err != nil {
		log.Fatalf("[ERROR] Erro ao inicializar projeções: %v", err)
	}

	initVerificacaoAuditoria(dbClient)

	ctx, ctxCancel := context.WithCancel(context.Background())
	defer ctxCancel()
	initJobs(ctx)
	// Plano 2, Parte 2: recálculo da avaliação final quando uma nota ou falta muda.
	recalculoWorker := apoio.NewRecalculoWorker(dbClient, repository)
	recalculoWorker.Start()
	defer recalculoWorker.Stop()
	initReconciliacao(ctx)
	initFacturacao(ctx)
	// Parte 21: fila de notificações e tarefas agendadas (sem polling).
	comunicacao.RegistrarExecutores(dbClient) // Parte 27: SMS agendado e automático
	notificacoes.Para(dbClient).Iniciar(ctx)

	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := setupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := router.Run("0.0.0.0:" + port); err != nil {
		log.Fatalf("[ERROR] Erro ao iniciar servidor: %v", err)
	}
}

func initDB() error {
	if err := finance.ValidateEncryptionConfig(); err != nil {
		return fmt.Errorf("configuração de criptografia financeira inválida: %w", err)
	}
	if err := services.ValidateComunicacaoEncryptionConfig(); err != nil {
		return fmt.Errorf("configuração de criptografia de comunicação inválida: %w", err)
	}
	config := db.DefaultConfig()
	var err error
	dbClient, err = db.NewClient(config)
	if err != nil {
		return err
	}
	repository = db.NewAggregateRepository(dbClient)
	registrarResolvedorDeTermos(dbClient)
	finance.FinanceiroService = finance.NewService(dbClient)
	if err := dbClient.Health(); err != nil {
		return err
	}
	if err := dbClient.RunMigrations(); err != nil {
		return fmt.Errorf("erro ao rodar migrations: %w", err)
	}

	// Plano 2, Parte 9: solicitações pendentes do BI do encarregado não têm mais
	// rota de decisão; são encerradas (o documento passou para a conta dele).
	if err := estudantes.EncerrarSolicitacoesBIEncarregado(context.Background(), dbClient, repository); err != nil {
		return fmt.Errorf("erro ao encerrar solicitações do documento do encarregado: %w", err)
	}

	// Configurações editáveis pela tela de administração (Parte 3): daqui em
	// diante sysconfig.String lê o banco e, se não houver, a variável de ambiente.
	// Tem de vir depois das migrations (a tabela nasce na 139) e antes de tudo
	// que lê configuração: a validação dos provedores abaixo, o storage e os jobs.
	// Parte 9: preços dos módulos. Carrega os valores iniciais do catálogo nas
	// chaves que ainda não existem (depois disso o banco é a fonte).
	if err := modulos.ParaCliente(dbClient).GarantirPrecosIniciais(context.Background()); err != nil {
		return fmt.Errorf("erro ao carregar preços iniciais dos módulos: %w", err)
	}
	sysconfig.Iniciar(sysconfig.NovoResolver(sysconfig.FonteSQL{DB: dbClient.DB().DB}, sysconfig.TTLPadrao))
	if err := finance.ValidarConfiguracaoProvedores(); err != nil {
		return fmt.Errorf("configuração de provedor de pagamento inválida: %w", err)
	}
	log.Println("[INFO] Banco de dados inicializado com Event Sourcing")
	return nil
}

func initStorage() error {
	provider, err := storage.NewStorageProvider()
	if err != nil {
		return err
	}
	storageProvider = provider
	logStorageProviderStartup(provider)
	return nil
}

// logStorageProviderStartup registra, de forma bem visível, qual backend de
// armazenamento de arquivos está realmente ativo nesta instância. Existe
// porque um provider em modo de fallback local historicamente não deixava
// nenhum rastro nos logs de inicialização — ver
// docs/Debbugs/Depurar arquivos de alvara nao chegando ao Mega real.md.
func logStorageProviderStartup(provider storage.StorageProvider) {
	name := provider.ProviderName()
	if name != "mega-local" {
		rootFolder := strings.Trim(strings.TrimSpace(sysconfig.String("MEGA_ROOT_FOLDER")), "/")
		log.Printf("[INFO] armazenamento de arquivos: Mega remoto ativo (provider=%q, root_folder=%q)", name, rootFolder)
		return
	}

	localRoot := strings.TrimSpace(os.Getenv("MEGA_LOCAL_ROOT"))
	if localRoot == "" {
		localRoot = "data/mega_storage"
	}
	env := strings.ToLower(strings.TrimSpace(os.Getenv("ENV")))
	if env == "production" {
		log.Printf("[ALERTA] armazenamento de arquivos rodando em MODO LOCAL (provider=%q) com ENV=production — documentos NÃO estão sendo enviados ao Mega real, ficam em %q e podem ser perdidos em redeploys. Verifique a variável STORAGE_PROVIDER (deve ser \"mega\", nunca \"local\", em produção).", name, localRoot)
		return
	}
	log.Printf("[INFO] armazenamento de arquivos: modo local (provider=%q), diretório=%q, ambiente=%q", name, localRoot, env)
}

// registrarProjecoes registra todas as projeções reconstruíveis. É uma função à
// parte para que os testes de reconstrução usem exatamente a mesma lista da
// produção.
func registrarProjecoes(pm *projections.Manager, client *db.Client) {
	// ── Tier 1 — sem dependências externas ───────────────────────────────
	pm.RegisterProjection("anos_letivos_academia", projections.NewAnoLetivoAcademiaProjection(client)) // 2B-4
	pm.RegisterProjection("solicitacoes_servico_extra", projections.NewSolicitacaoServicoExtraProjection(client))

	// ── Tier 2 — dependem de academias/cursos ────────────────────────────
	pm.RegisterProjection("estudantes", projections.NewEstudanteProjection(client))
	pm.RegisterProjection("estudante_vinculos", projections.NewEstudanteVinculosProjection(client))
	pm.RegisterProjection("turmas", projections.NewTurmasProjection(client))

	// ── Tier 3 — dependem de estudantes e materias ───────────────────────
	pm.RegisterProjection("notas", projections.NewNotasProjection(client))
	pm.RegisterProjection("faltas", projections.NewFaltasProjection(client))

	// ── Tier 4 — avaliação final ──────────────────────────────────────────
	pm.RegisterProjection("avaliacao_final", projections.NewAvaliacaoFinalProjection(client))
	pm.RegisterProjection("solicitacoes_edicao_dados_estudante", projections.NewSolicitacaoEdicaoDadoEstudanteProjection(client))
	pm.RegisterProjection("solicitacoes_alteracao_nif_academia", projections.NewSolicitacaoAlteracaoNIFAcademiaProjection(client))
	pm.RegisterProjection("financeiro", projections.NewFinanceiroProjection(client))
}

func initProjections() error {
	projManager = projections.NewManager(dbClient)

	registrarProjecoes(projManager, dbClient)

	db.SetLedgerWriteHook(func() {
		projManager.Wake()
		notificacoes.Para(dbClient).Acordar()
	})

	go projManager.StartProcessing()
	return nil
}

// initJobs inicializa o sistema de jobs assíncronos.
// setupCtx injeta todas as dependências que os handlers individuais precisam.
func initJobs(ctx context.Context) {
	jobStore = jobs.NewStore(dbClient.DB())
	jobNotifier = jobs.NewNotifier()

	setupCtx := func(c *gin.Context, userID uuid.UUID, userType string) {
		c.Set("user_id", userID)
		c.Set("user_type", userType)
		c.Set("dbClient", dbClient)
		c.Set("repository", repository)
		c.Set("projManager", projManager)
		c.Set("jobStore", jobStore)
		c.Set("jobNotifier", jobNotifier)
		c.Set("storageProvider", storageProvider)
	}

	// 4 goroutines paralelas — ajustar conforme recursos do servidor
	jobWorker = jobs.NewWorker(jobStore, jobNotifier, setupCtx, 4)

	// ── Handlers de job por tipo ──────────────────────────────────────────
	jobWorker.RegisterHandler(jobs.JobTypeRegisterAcademiaBatch, academias.RegisterAcademia)
	jobWorker.RegisterHandler(jobs.JobTypeAtivarAcademiaBatch, academias.AtivarAcademiaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeDesativarAcademiaBatch, academias.DesativarAcademiaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeRegisterEstudanteBatch, estudantes.RegisterEstudantePorAcademiaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeRegistrarNotaBatch, notas.RegistrarNota)
	jobWorker.RegisterHandler(jobs.JobTypeRegistrarFaltasBatch, faltas.RegistrarFaltas)
	jobWorker.RegisterHandler(jobs.JobTypeCriarCursoBatch, cursos.CriarCurso)
	jobWorker.RegisterHandler(jobs.JobTypeCriarMateriaBatch, materias.CriarMateria)
	jobWorker.RegisterHandler(jobs.JobTypeCriarTurmaBatch, turmas.CriarTurma)
	jobWorker.RegisterHandler(jobs.JobTypeAdicionarEstudanteBatch, turmas.AdicionarEstudanteATurmaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeAtualizarDadosAcademiaBatch, academias.AtualizarDadosAcademiaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeAtivarCursoBatch, cursos.AtivarCursoJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeDesativarCursoBatch, cursos.DesativarCursoJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeAtualizarDadosCursoBatch, cursos.AtualizarDadosCursoJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeDeletarCursoBatch, cursos.DeletarCursoJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeAtivarMateriaBatch, materias.AtivarMateriaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeDesativarMateriaBatch, materias.DesativarMateriaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeAtualizarDadosMateriaBatch, materias.AtualizarDadosMateriaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeDeletarMateriaBatch, materias.DeletarMateriaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeAtivarTurmaBatch, turmas.AtivarTurmaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeDesativarTurmaBatch, turmas.DesativarTurmaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeAtualizarDadosTurmaBatch, turmas.AtualizarDadosTurmaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeDeletarTurmaBatch, turmas.DeletarTurmaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeRemoverEstudanteTurmaBatch, turmas.RemoverEstudanteTurmaJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeAtivarAdminBatch, administradores.AtivarAdminJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeDesativarAdminBatch, administradores.DesativarAdminJobItem)
	jobWorker.RegisterHandler(jobs.JobTypeRebuildProjection, administradores.RebuildProjectionJobItem)

	jobWorker.Start(ctx)
	log.Println("[INFO] Job worker iniciado com 4 goroutines")
}

// initReconciliacao inicia o job que reconcilia cobranças pendentes com o
// provedor (rede de segurança dos webhooks). Uma falha aqui não impede a API de
// subir: o webhook e a consulta manual continuam funcionando.
func initReconciliacao(ctx context.Context) {
	finance.FinanceiroService.SetEfeitosPagamento(finance.NovosEfeitosPagamento(dbClient, repository))
	cfg := finance.ConfigReconciliacaoDoAmbiente()
	if !cfg.Ativa {
		log.Println("[INFO] Reconciliação de cobranças desativada (RECONCILIACAO_ATIVA=false)")
		return
	}
	if err := finance.FinanceiroService.IniciarReconciliacao(ctx, cfg); err != nil {
		log.Printf("[ERROR] Reconciliação de cobranças não iniciou: %v", err)
		return
	}
	log.Println("[INFO] Reconciliação de cobranças iniciada")
}

// initFacturacao inicia o serviço de facturação (Ulemo) e a fila em segundo
// plano (emissão com nova tentativa, cópia no Mega e e-mail). Uma falha aqui
// não impede a API de subir: os pagamentos continuam e os documentos ficam
// registrados para serem emitidos depois.
func initFacturacao(ctx context.Context) {
	s := facturacao.NovoServico(dbClient, nil)
	s.Armazenamento = func() storage.StorageProvider { return storageProvider }
	s.EnviarEmail = facturacao.EmailPadrao()
	s.EmailConfigurado = func() bool { _, ok := services.LoadBrevoConfigForAsync(); return ok }
	facturacao.Padrao = s
	if err := s.PrepararFila(ctx); err != nil {
		log.Printf("[ERROR] Facturação: fila não preparada: %v", err)
		return
	}
	go s.Executar(ctx)
	log.Println("[INFO] Facturação (Ulemo) iniciada")
}

func setupRouter() *gin.Engine {
	router := gin.New()

	router.Use(gin.RecoveryWithWriter(gin.DefaultErrorWriter, func(c *gin.Context, recovered interface{}) {
		log.Printf("[PANIC] Recuperado: %v — IP: %s — Path: %s", recovered, c.ClientIP(), c.Request.URL.Path)
		utils.RespondWithInternalError(c, fmt.Errorf("panic recuperado"))
	}))

	router.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'none'")
		if strings.EqualFold(strings.TrimSpace(os.Getenv("ENV")), "production") {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	})

	router.Use(corsMiddleware())
	router.Use(requestIDMiddleware())
	router.Use(middleware.MonitoringMiddleware())

	// Injetar dependências no contexto de cada requisição
	router.Use(func(c *gin.Context) {
		c.Set("dbClient", dbClient)
		c.Set("repository", repository)
		c.Set("projManager", projManager)
		c.Set("jobStore", jobStore)
		c.Set("jobWorker", jobWorker)
		c.Set("jobNotifier", jobNotifier)
		c.Set("storageProvider", storageProvider)
		c.Next()
	})

	// ── Rotas públicas ─────────────────────────────────────────────────────
	router.GET("/health", func(c *gin.Context) {
		if err := dbClient.Health(); err != nil {
			utils.RespondWithServiceUnavailable(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	// Parte 21: limites reais por rota (por origem) nas rotas públicas que podem
	// disparar e-mail ou SMS. Os limites por conta estão nos próprios handlers.
	limite := func(intervalo time.Duration, rajada int) gin.HandlerFunc {
		return middleware.RateLimitMiddleware(middleware.NewRateLimiter(rate.Every(intervalo), rajada, time.Hour))
	}
	router.POST("/login", limite(time.Second, 60), autenticacao.Login)
	// Plano 2, Parte 48: define a senha a partir do link enviado por e-mail.
	router.POST("/ativar-conta", limite(5*time.Second, 20), autenticacao.AtivarConta)
	// Segunda etapa do login com verificação em duas etapas (tarefa 122). Públicas:
	// o desafio_id devolvido por POST /login é a prova de que a senha estava correta.
	router.POST("/login/dois-fatores/verificar", limite(3*time.Second, 30), autenticacao.VerificarLoginDoisFatores)
	router.POST("/login/dois-fatores/reenviar", limite(10*time.Second, 20), autenticacao.ReenviarLoginDoisFatores)
	// Parte 22: recuperação de senha por SMS (só telefone verificado).
	router.POST("/telefone/recuperar-senha/solicitar", limite(30*time.Second, 10), autenticacao.SolicitarRecuperacaoSenhaSMS)
	router.POST("/telefone/recuperar-senha/confirmar", limite(5*time.Second, 20), autenticacao.ConfirmarRecuperacaoSenhaSMS)
	router.POST("/bootstrap", administradores.BootstrapAdminFPP)
	// SEC-08 (Tarefa 127): cada cadastro público dispara um e-mail aos admins; o
	// limite por IP (rajada de 10, reposição de 1 a cada 3 min) trava o envio em
	// massa sem afetar o uso normal (cadastros de academias são raros).
	router.POST("/academia/cadastro", middleware.RateLimitMiddleware(middleware.NewRateLimiter(rate.Every(3*time.Minute), 10, time.Hour)), academias.SolicitarCadastroAcademia)
	// Webhooks são públicos por necessidade do gateway, mas autenticados pelo
	// próprio módulo antes de qualquer evento ser aceite.
	// As rotas de cada provedor vêm do próprio provedor (RotasWebhook), no
	// formato /webhooks/<slug>/<caminho>. Para a AppyPay continuam exatamente
	// as URLs já configuradas no painel deles (/webhooks/appypay/gpo e /ref).
	for _, p := range finance.FinanceiroService.Provedores() {
		for _, rota := range finance.FinanceiroService.RotasWebhookDoProvedor(p.ID) {
			router.POST("/webhooks/"+p.Slug+"/"+rota.Caminho, finance.ReceberWebhook(p.ID, rota.Metodo))
		}
	}

	// E-mail: verificação e recuperação de senha. Tarefa 123: desapareceram as
	// rotas gerar-token/* (devolviam o token em claro ao chamador) e o
	// "limitador de e-mail" desativado. A recuperação é por LINK enviado ao e-mail
	// (SEC-03); "/verificar-email/solicitar" passou a exigir autenticação (antes
	// estava fora do grupo autenticado e falhava sempre no handler).
	emailGroup := router.Group("/email")
	{
		emailGroup.POST("/verificar-email/:token", limite(5*time.Second, 20), autenticacao.VerificarEmail)
		emailGroup.POST("/recuperar-senha/solicitar", limite(30*time.Second, 10), autenticacao.SolicitarRecuperacaoSenha)
		emailGroup.POST("/recuperar-senha/:token", limite(5*time.Second, 20), autenticacao.ResetarSenha)

		emailAuthGroup := emailGroup.Group("/")
		emailAuthGroup.Use(middleware.AuthMiddleware())
		{
			emailAuthGroup.POST("/verificar-email/solicitar", autenticacao.SolicitarVerificacaoEmail)
		}
	}

	// ── Rotas públicas com autenticação opcional ─────────────────────────
	router.GET("/academias", middleware.OptionalAuthMiddleware(), academias.ListarTodasAcademias)
	router.GET("/academia/cursos", middleware.OptionalAuthMiddleware(), cursos.ListarCursos)
	router.GET("/academia/servico/:codigo_academia/servicos-extras", middleware.OptionalAuthMiddleware(), servicosextras.ListarServicosExtrasPublico)
	router.GET("/academia/curso/:id", middleware.OptionalAuthMiddleware(), cursos.GetCurso)
	router.GET("/consultar-academia/:codigo", middleware.OptionalAuthMiddleware(), academias.GetAcademiaPorCodigo)

	// ── Rotas de jobs assíncronos (qualquer usuário autenticado) ──────────
	// SEC-12: academia inativa não pode acessar jobs (envio de SMS, etc.)
	jobRoutes := router.Group("/jobs")
	jobRoutes.Use(middleware.AuthMiddleware())
	jobRoutes.Use(middleware.ValidarStatusAcademia())
	{
		jobRoutes.GET("", lotes.ListJobs)
		jobRoutes.GET("/stream", lotes.StreamJobs)
		jobRoutes.DELETE("/:id/sse", lotes.HideJobFromSSE)
		jobRoutes.POST("/:id/retry-failed", lotes.RetryFailedJob)
		jobRoutes.GET("/:id", lotes.GetJob)
	}

	// ── Rota isolada de integração Ziett (teste de SMS) ──────────────────
	integracoes := router.Group("/integracoes")
	integracoes.Use(middleware.AuthMiddleware())
	integracoes.Use(middleware.RequireFPP())
	{
		integracoes.POST("/ziett/mensagens/teste", comunicacao.EnviarMensagemTesteZiettSMS)
	}

	// ── Módulo de comunicação (base): enviar/listar mensagens ────────────
	// Disponível para administradores (qualquer role) e academias. Uma
	// academia só vê/envia em nome de si própria; um admin vê tudo, com
	// filtro opcional por codigo_academia na listagem.
	// SEC-12: academia inativa não pode enviar mensagens (custo da plataforma)
	comunicacaoMensagens := router.Group("/comunicacao")
	comunicacaoMensagens.Use(middleware.AuthMiddleware())
	comunicacaoMensagens.Use(middleware.RequireAcademiaOuAdmin())
	comunicacaoMensagens.Use(middleware.ValidarStatusAcademia())
	{
		comunicacaoMensagens.POST("/mensagens", comunicacao.EnviarMensagemComunicacao)
		comunicacaoMensagens.GET("/mensagens", comunicacao.ListarMensagensComunicacao)
	}

	// ── Módulo de comunicação (base): remetentes (apenas administradores) ─
	// Cadastrar exige role FPP (checado dentro do handler); listar aceita
	// qualquer role de administrador.
	comunicacaoAdmin := router.Group("/comunicacao")
	comunicacaoAdmin.Use(middleware.AuthMiddleware())
	comunicacaoAdmin.Use(middleware.RequireAdmin())
	{
		comunicacaoAdmin.POST("/remetentes", comunicacao.CriarRemetenteComunicacao)
		comunicacaoAdmin.GET("/remetentes", comunicacao.ListarRemetentesComunicacao)
	}

	// ── Módulo de comunicação (base): provedor padrão (apenas FPP) ───────
	adminComunicacao := router.Group("/admin/comunicacao")
	adminComunicacao.Use(middleware.AuthMiddleware())
	adminComunicacao.Use(middleware.RequireAdmin())
	{
		adminComunicacao.GET("/provedor-padrao", comunicacao.ConsultarProvedorPadraoComunicacao)
		adminComunicacao.PUT("/provedor-padrao", comunicacao.DefinirProvedorPadraoComunicacao)
	}

	// ── Rotas de conta (qualquer tipo, sem gate de estado da academia) ──────
	// Permitem que academia inativa acesse sua própria conta (logout, senha, perfil, 2FA).
	conta := router.Group("/")
	conta.Use(middleware.AuthMiddleware())
	{
		conta.POST("/logout", autenticacao.Logout)
		conta.PUT("/alterar-senha", autenticacao.AlterarSenha)
		conta.GET("/meu-perfil", autenticacao.GetMeuPerfil)
		// Parte 9: módulos ativos da academia onde o usuário atua (qualquer perfil).
		conta.GET("/modulos/ativos", assinaturas.ModulosAtivos)
		conta.PUT("/me/email", autenticacao.AtualizarMeuEmail)
		conta.PUT("/me/telefone", autenticacao.AtualizarMeuTelefone)
		// Parte 22: troca confirmada no contacto antigo e verificação de telefone.
		conta.POST("/me/contato/confirmar", autenticacao.ConfirmarTrocaContato)
		conta.GET("/me/telefone/verificacao", autenticacao.ObterVerificacaoTelefone)
		conta.POST("/me/telefone/verificacao/solicitar", autenticacao.SolicitarVerificacaoTelefone)
		conta.POST("/me/telefone/verificacao/confirmar", autenticacao.ConfirmarVerificacaoTelefone)
		// Verificação em duas etapas por e-mail (tarefa 122)
		conta.GET("/dois-fatores", autenticacao.ObterDoisFatores)
		conta.POST("/dois-fatores/ativacao/solicitar", autenticacao.SolicitarAtivacaoDoisFatores)
		conta.POST("/dois-fatores/ativacao/confirmar", autenticacao.ConfirmarAtivacaoDoisFatores)
		conta.POST("/dois-fatores/desativacao/solicitar", autenticacao.SolicitarDesativacaoDoisFatores)
		conta.POST("/dois-fatores/desativacao/confirmar", autenticacao.ConfirmarDesativacaoDoisFatores)
	}

	// ── Rotas autenticadas restantes (bloqueadas para academia inativa) ───
	// SEC-12: ValidarStatusAcademia aplica-se a tudo que não for rota de conta.
	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware())
	protected.Use(middleware.ValidarStatusAcademia())
	{
		protected.GET("/eventos-estudante/:codigo", estudantes.GetEventosEstudante)
		protected.GET("/eventos/:event_id", estudantes.GetEventoAuditoria)
		protected.GET("/verificar-integridade/:codigo", estudantes.VerificarIntegridade)
		protected.GET("/consultar-estudante/:codigo", estudantes.GetEstudantePorCodigo)
		protected.GET("/estudantes", middleware.RequireAcademiaOuAdmin(), estudantes.ListarEstudantes)
		// Tarefa 123 (SEC-04): reenvio de credenciais temporárias (academia dona ou admin fpp).
		protected.POST("/estudantes/:codigo/credenciais/reenviar", middleware.RequireAcademiaOuAdmin(), autenticacao.ReenviarCredenciaisEstudante)
		// Tarefa 152 (Plano 1, Parte 28): reenvio de credenciais de secretário, professor e encarregado.
		protected.POST("/secretarios/:id/credenciais/reenviar", middleware.RequireAcademiaOuAdmin(), autenticacao.ReenviarCredenciaisSecretario)
		protected.POST("/professores/:id/credenciais/reenviar", middleware.RequireAcademiaOuAdmin(), autenticacao.ReenviarCredenciaisProfessor)
		protected.POST("/encarregados/:id/credenciais/reenviar", middleware.RequireAcademiaOuAdmin(), autenticacao.ReenviarCredenciaisEncarregado)
		protected.GET("/avaliacoes", avaliacoes.ListarAvaliacoes)
		protected.GET("/aprovacoes", avaliacoes.ListarAprovacoes)
		protected.GET("/reprovacoes", avaliacoes.ListarReprovacoes)
		protected.GET("/notas", registros.ListarNotas)
		protected.GET("/faltas", registros.ListarFaltas)
		protected.GET("/notas-estudante/:codigo", notas.GetNotasEstudante)
		protected.GET("/faltas-estudante/:codigo", faltas.GetFaltasEstudante)
		protected.GET("/ano-letivo", administradores.GetAnoLetivoGlobalSistemaAtual)
		protected.GET("/anos-letivos-lista", administradores.GetAnosLetivosGlobaisLista)
		protected.GET("/anos-letivos/configuracoes", administradores.ListarConfiguracoesAnosLetivos)
		protected.GET("/documentos/estudantes/:codigo/:campo/download", documentos.DownloadDocumentoEstudante)
		protected.GET("/avaliacoes-estudante/:codigo", middleware.RequireAcademiaOuAdmin(), avaliacoes.GetAvaliacoesFinaisEstudante)
		protected.GET("/turmas-estudante/:codigo", turmas.GetTurmasEstudante)
		// Consulta de mensalidades também é acessível ao próprio estudante; as
		// demais ações financeiras ficam no grupo academia/admin abaixo.
		protected.GET("/financeiro/mensalidades/estudante/:codigo", finance.ConsultarMensalidadesEstudante)
		protected.POST("/financeiro/mensalidades/pagamento", finance.IniciarPagamentoMensalidades)
		protected.POST("/financeiro/servicos-extras/taxa-inscricao/pagamento", servicosextras.IniciarPagamentoTaxaInscricaoServicoExtra)
		protected.POST("/financeiro/servicos-extras/obrigacao/pagamento", servicosextras.IniciarPagamentoServicoExtraObrigacao)
		// Idem para o histórico de cobranças do estudante (mensalidade, matrícula
		// e avulsas, em qualquer estado) — ver tarefa 48.
		protected.GET("/financeiro/cobrancas/estudante/:codigo", finance.ConsultarCobrancasEstudante)

		// Parte 12 — Facturação (Ulemo). O recibo de cada pagamento é de quem
		// pagou (estudante, encarregado, academia, FPP); o resto é só da academia.
		protected.GET("/facturacao/recibos", facturacaohttp.RecibosEmLote)
		protected.GET("/facturacao/recibos/cobranca/:cobranca_id", facturacaohttp.ReciboDaCobranca)
		protected.GET("/facturacao/recibos/cobranca/:cobranca_id/pdf", facturacaohttp.PDFDoRecibo)
		fact := facturacaohttp.NovoGrupoAcademia()
		facturacaoAcademia := protected.Group("/facturacao", middleware.RequireAcademia())
		{
			facturacaoAcademia.GET("/configuracao", fact.ObterConfiguracao)
			facturacaoAcademia.PUT("/configuracao", fact.SalvarConfiguracao)
			facturacaoAcademia.PUT("/credenciais", fact.SalvarCredenciais)
			facturacaoAcademia.DELETE("/credenciais", fact.RemoverCredenciais)
			facturacaoAcademia.GET("/documentos", fact.ListarDocumentos)
			facturacaoAcademia.GET("/documentos/:id", fact.ObterDocumento)
			facturacaoAcademia.GET("/documentos/:id/pdf", fact.PDFDoDocumento)
			facturacaoAcademia.POST("/facturas", fact.EmitirFactura)
			facturacaoAcademia.POST("/documentos/:id/emitir", fact.ReemitirDocumento)
			facturacaoAcademia.POST("/documentos/:id/notas-credito", fact.EmitirNotaCredito)
		}

		financeiro := protected.Group("/financeiro")
		financeiro.Use(middleware.RequireAcademiaOuAdmin())
		{
			// Provedores de pagamento (PSP): catálogo, provedor ativo do
			// contexto e credenciais por provedor.
			financeiro.GET("/provedores", finance.ListarProvedores)
			financeiro.GET("/provedor", finance.ConsultarProvedorContexto)
			financeiro.PUT("/provedor", finance.DefinirProvedorContexto)
			financeiro.POST("/credenciais", finance.ConfigurarCredencial)
			financeiro.PUT("/credenciais/:id", finance.AtualizarCredencial)
			financeiro.GET("/credenciais", finance.ListarCredenciais)
			financeiro.DELETE("/credenciais", finance.RemoverCredencial)
			financeiro.GET("/credenciais/:id/webhook-secret", finance.ConsultarSegredoWebhook)
			financeiro.POST("/credenciais/:id/webhook-secret/rotacionar", finance.RotacionarSegredoWebhook)
			// Cobranças (independentes de provedor: o provedor de cada cobrança
			// é o que a emitiu).
			financeiro.POST("/cobrancas", finance.CriarCobranca)
			financeiro.POST("/qr-codes", finance.GerarQRCode)
			financeiro.GET("/cobrancas/:id", finance.ConsultarCobranca)
			financeiro.POST("/cobrancas/:id/cancelar", finance.CancelarCobranca)
			financeiro.POST("/cobrancas/:id/pago-externamente", finance.RegistrarPagamentoExternoCobranca)
			financeiro.GET("/cobrancas", finance.ListarCobrancas)
			financeiro.POST("/servicos-extras/obrigacao/pago-externamente", servicosextras.RegistrarPagamentoExternoServicoExtra)
			financeiro.POST("/servicos-extras/obrigacao/anular", servicosextras.AnularObrigacaoServicoExtra)
			financeiro.POST("/servicos-extras/obrigacao/reativar", servicosextras.ReativarObrigacaoServicoExtra)
			financeiro.POST("/mensalidades/configuracoes", finance.ConfigurarMensalidade)
			financeiro.PUT("/mensalidades/configuracoes", finance.ConfigurarMensalidade)
			financeiro.GET("/mensalidades/configuracoes", finance.ListarConfiguracoesMensalidade)
			financeiro.DELETE("/mensalidades/configuracoes", finance.RemoverConfiguracaoMensalidade)
			financeiro.POST("/mensalidades/inicio-cobranca", finance.DefinirMesInicioCobranca)
			financeiro.GET("/mensalidades/inicio-cobranca", finance.ConsultarMesInicioCobranca)
			financeiro.DELETE("/mensalidades/inicio-cobranca", finance.RemoverMesInicioCobranca)
			financeiro.POST("/mensalidades/obrigacoes/anular", finance.AnularObrigacoesMensalidade)
			financeiro.POST("/mensalidades/obrigacoes/reativar", finance.ReativarObrigacoesMensalidade)
			financeiro.POST("/mensalidades/obrigacoes/pago-externamente", finance.RegistrarPagamentoExternoMensalidades)
		}
	}

	// ── Rotas exclusivas do estudante ─────────────────────────────────────
	estudante := router.Group("/estudante")
	estudante.Use(middleware.AuthMiddleware())
	estudante.Use(middleware.RequireEstudante())
	{
		estudante.GET("/servicos-extras/catalogo", servicosextras.ListarServicosExtrasCatalogoEstudante)
		estudante.POST("/servicos-extras/:id/solicitacao", servicosextras.SolicitarServicoExtra)
		estudante.GET("/servicos-extras/minhas-inscricoes", servicosextras.ListarMinhasInscricoesServicoExtra)
		estudante.GET("/servicos-extras/minhas-inscricoes/:id/documento/download", servicosextras.DownloadDocumentoSolicitacaoServicoExtraEstudante)
		estudante.GET("/servicos-extras/minhas-inscricoes/:id/pendencias", servicosextras.MinhasPendenciasServicoExtra)
		estudante.PUT("/servicos-extras/minhas-inscricoes/:id/cancelar", servicosextras.CancelarSolicitacaoServicoExtraEstudante)
		estudante.GET("/solicitacoes-edicao", estudantes.ListarSolicitacoesEdicaoEstudante)
		estudante.GET("/solicitacoes-edicao/:codigo/documento/download", documentos.DownloadDocumentoSolicitacaoEdicaoEstudante)
		estudante.PUT("/bilhete-identidade", estudantes.AtualizarBilheteIdentidadeSemAcademia)
		estudante.POST("/solicitacoes-edicao/nome", estudantes.CriarSolicitacaoEdicaoDadoEstudanteHandler("nome"))
		estudante.POST("/solicitacoes-edicao/bilhete-identidade", estudantes.CriarSolicitacaoEdicaoDadoEstudanteHandler("bilhete_identidade"))
		estudante.PUT("/passaporte", estudantes.AtualizarPassaporteSemAcademia)
		estudante.POST("/solicitacoes-edicao/passaporte", estudantes.CriarSolicitacaoEdicaoDadoEstudanteHandler("passaporte"))
		estudante.POST("/solicitacoes-edicao/data-nascimento", estudantes.CriarSolicitacaoEdicaoDadoEstudanteHandler("data_nascimento"))
		estudante.GET("/minhas-avaliacoes", estudantes.GetMinhasAvaliacoes)
		estudante.GET("/documentos", documentos.ListarMeusDocumentosEstudante)
		estudante.GET("/documentos/:campo/download", documentos.DownloadMeuDocumentoEstudante)
		estudante.GET("/categorias-nota", notas.ListarCategoriasNota)
		estudante.GET("/solicitacoes", academias.ListarMinhasSolicitacoesStatusAcademicoHandler)
		estudante.POST("/solicitacoes-status/interrupcao", academias.CriarSolicitacaoStatusAcademicoHandler("interrupcao"))
		estudante.POST("/solicitacoes-status/desvinculacao", academias.CriarSolicitacaoStatusAcademicoHandler("desvinculacao"))
		estudante.POST("/solicitacoes-status/revinculacao/:codigo_academia", academias.CriarSolicitacaoStatusAcademicoHandler("revinculacao"))
		estudante.DELETE("/conta", estudantes.DeletarContaEstudante) // Tarefa 73
		// Parte 4: depois de concluir o nível escolar o estudante pode desvincular-se do encarregado.
		estudante.DELETE("/encarregado", contas.DesvincularEncarregado)
	}

	// ── Área do professor (Parte 4): consulta restrita aos seus vínculos; Plano 2, Parte 2: lançamento de notas e faltas ──
	professor := router.Group("/professor")
	professor.Use(middleware.AuthMiddleware())
	professor.Use(middleware.RequireProfessor())
	{
		professor.GET("/vinculos", contas.ListarMeusVinculos)
		professor.GET("/turmas", contas.ListarMinhasTurmas)
		professor.GET("/turmas/:codigo/estudantes", contas.ListarEstudantesDaTurma)
		professor.GET("/turmas/:codigo/notas", contas.ConsultarNotasDaTurma)
		professor.GET("/turmas/:codigo/faltas", contas.ConsultarFaltasDaTurma)

		// Plano 2, Parte 2: lançar e corrigir notas e faltas é só do professor vinculado à
		// turma + matéria do estudante. A academia e o secretário apenas consultam.
		professor.GET("/categorias-nota", notas.ListarCategoriasNotaDoProfessor)
		professor.GET("/sumarios", sumarios.ListarSumariosDoProfessor)
		professor.POST("/notas", notas.RegistrarNota)
		professor.PATCH("/notas/:id", notas.CorrigirNota)
		professor.DELETE("/notas/:id", notas.RemoverNota)
		professor.DELETE("/faltas/:id", faltas.RemoverFalta)
		professor.POST("/notas/async", notas.RegistrarNotaBatchAsync)
		professor.POST("/faltas", faltas.RegistrarFaltas)
		professor.PATCH("/faltas/:id", faltas.CorrigirFalta)
		professor.PUT("/faltas/:id/desvincular-sumario", faltas.DesvincularSumarioFalta)
		professor.POST("/faltas/async", faltas.RegistrarFaltasBatchAsync)
	}

	// ── Área do encarregado (Parte 4). Para agir em nome de um educando nas
	// rotas do estudante, o cabeçalho X-Educando indica o código do estudante.
	encarregado := router.Group("/encarregado")
	encarregado.Use(middleware.AuthMiddleware())
	encarregado.Use(middleware.RequireEncarregado())
	{
		encarregado.GET("/educandos", contas.ListarMeusEducandos)
		encarregado.GET("/documento-identificacao", contas.BaixarMeuDocumento)
		encarregado.PUT("/documento-identificacao", contas.DefinirMeuDocumento)
		encarregado.PUT("/educandos/:codigo/relacao", contas.AtualizarRelacaoEducando)
	}

	// ── Rotas de leitura compartilhadas de academia ────────────────────────
	academiaShared := router.Group("/academia")
	academiaShared.Use(middleware.AuthMiddleware())
	academiaShared.Use(middleware.ValidarStatusAcademia())
	{
		academiaShared.GET("/categorias-nota", notas.ListarCategoriasNota)
	}

	// ── Rotas de academia ─────────────────────────────────────────────────
	academiaAnoLetivoRead := router.Group("/academia")
	academiaAnoLetivoRead.Use(middleware.AuthMiddleware())
	academiaAnoLetivoRead.Use(middleware.ValidarStatusAcademia())
	{
		academiaAnoLetivoRead.GET("/ano-letivo", academias.GetAnoLetivoAcademia)
		academiaAnoLetivoRead.GET("/anos-letivos-lista", academias.GetAnosLetivosListaAcademia)
	}

	academiaRead := router.Group("/academia")
	academiaRead.Use(middleware.AuthMiddleware())
	academiaRead.Use(middleware.RequireAcademiaOuAdmin())
	academiaRead.Use(middleware.ValidarStatusAcademia())
	{
		academiaRead.GET("/materias", materias.ListarMaterias)
		academiaRead.GET("/servicos-extras", apoio.ListarServicosExtrasAcademia)
		academiaRead.GET("/documentos-extra", documentos.ListarDocumentosExtraAcademia)
		academiaRead.GET("/servicos-extras/transporte", servicosextras.GetTransporte)
		academiaRead.GET("/servicos-extras/atividades", servicosextras.ListarAtividades)
		academiaRead.GET("/servicos-extras/atividades/:id", servicosextras.GetAtividade)
		academiaRead.GET("/servicos-extras/turmas-atividade/:turma_id/membros", servicosextras.ListarMembrosTurmaAtividade)
		academiaRead.GET("/servicos-extras/solicitacoes", servicosextras.ListarSolicitacoesServicoExtraAcademia)
		academiaRead.GET("/servicos-extras/solicitacoes/:id/documento/download", servicosextras.DownloadDocumentoSolicitacaoServicoExtraAcademia)
		academiaRead.GET("/servicos-extras/solicitacoes/:id", servicosextras.GetSolicitacaoServicoExtraAcademia)
		academiaRead.GET("/servicos-extras/inscricoes/:id/pendencias", servicosextras.PendenciasServicoExtraAcademia)
		academiaRead.GET("/sumarios", sumarios.ListarSumarios)
		academiaRead.GET("/sumario/:id", sumarios.GetSumario)
		academiaRead.GET("/materia/:id", materias.GetMateria)
		academiaRead.GET("/turmas", turmas.ListarTurmasAcademia)
		academiaRead.GET("/turma/:codigo", turmas.GetTurma)
		academiaRead.GET("/turma/:codigo/professores", contas.ListarProfessoresDaTurma)
		academiaRead.GET("/anos-academicos", academias.ListarAnosAcademicos)
		academiaRead.GET("/anos-letivos/finalizacoes", academias.ListarFinalizacoesAnoLetivoAcademia)
		// Tarefa 148: guia de avaliação final (PDF, só leitura) e credenciais pendentes da demonstração.
		academiaRead.GET("/avaliacao-final/guia", avaliacoes.ObterGuiaAvaliacaoFinal)
		academiaRead.GET("/avaliacao-final/guia/download", avaliacoes.BaixarGuiaAvaliacaoFinalAcademia)
		academiaRead.GET("/avaliacao-final/disponibilidade", avaliacoes.DisponibilidadeAvaliacaoFinal)
		academiaRead.GET("/credenciais-pendentes", estudantes.ListarCredenciaisPendentes)
		academiaRead.GET("/configuracao-status", academias.GetConfiguracaoStatusAcademia)
		academiaRead.GET("/solicitacoes", academias.ListarSolicitacoesStatusAcademicoHandler)
		academiaRead.GET("/solicitacoes-edicao-estudante", estudantes.ListarSolicitacoesEdicaoAcademia)
		academiaRead.GET("/documentos", documentos.ListarDocumentosAcademia)
		academiaRead.GET("/documentos/estudantes/:codigo/:campo/download", documentos.DownloadDocumentoEstudanteAcademia)
		academiaRead.GET("/documentos/solicitacoes-edicao-estudante/:codigo/documento/download", documentos.DownloadDocumentoSolicitacaoEdicaoAcademia)
	}

	academia := router.Group("/academia")
	academia.Use(middleware.AuthMiddleware())
	academia.Use(middleware.RequireAcademia())
	academia.Use(middleware.ValidarStatusAcademia())
	{
		academia.PUT("/dados", academias.AtualizarDadosAcademia)
		academia.PUT("/nivel-escolar", academias.AtualizarNivelEscolarAcademia)

		// Parte 4 — secretários (RESERVADO à academia), professores e encarregados.
		academia.GET("/permissoes", contas.ListarPermissoes)
		// Parte 9 — "Minha assinatura / Módulos" (RESERVADO à academia): isento do bloqueio.
		academia.GET("/modulos", assinaturas.MinhaAssinatura)
		academia.GET("/modulos/cotacao", assinaturas.CotarPlano)
		academia.GET("/modulos/excedente/cotacao", assinaturas.CotarExcedente)
		academia.POST("/modulos/demonstracao", assinaturas.AtivarDemonstracao)
		// Parte 10 — contratação paga e excedente (RESERVADO à academia): isento do bloqueio.
		// Parte 23: saldo e extrato (isento do bloqueio: é daqui que se compra).
		academia.GET("/comunicacao/cota", assinaturas.CotaSMSDaAcademia)
		academia.GET("/modulos/pagamento", assinaturas.MetodosPagamentoModulos)
		academia.POST("/modulos/contratacoes", assinaturas.ContratarModulo)
		academia.POST("/modulos/excedente", assinaturas.ComprarExcedente)
		academia.GET("/modulos/pedidos", assinaturas.ListarPedidosModulos)
		academia.GET("/modulos/pedidos/:id", assinaturas.ObterPedidoModulo)
		academia.POST("/modulos/pedidos/:id/cancelar", assinaturas.CancelarPedidoModulo)

		// Parte 21: SMS por evento (módulo Comunicação; só a conta da academia).
		// Parte 26: SMS manual (individual e coletivo).
		academia.POST("/comunicacao/sms/previa", comunicacao.PreviaCampanhaSMS)
		academia.POST("/comunicacao/sms/envios", comunicacao.EnviarCampanhaSMS)
		// Parte 27: SMS agendado e regras automáticas.
		academia.GET("/comunicacao/sms/agendamentos", comunicacao.ListarSMSAgendados)
		academia.POST("/comunicacao/sms/agendamentos", comunicacao.CriarSMSAgendado)
		academia.PUT("/comunicacao/sms/agendamentos/:id", comunicacao.AtualizarSMSAgendado)
		academia.DELETE("/comunicacao/sms/agendamentos/:id", comunicacao.CancelarSMSAgendado)
		academia.GET("/comunicacao/sms/regras", comunicacao.ListarRegrasAcademia)
		academia.POST("/comunicacao/sms/regras", comunicacao.CriarRegraAcademia)
		academia.PUT("/comunicacao/sms/regras/:id", comunicacao.AtualizarRegraAcademia)
		academia.PUT("/comunicacao/sms/regras/:id/estado", comunicacao.EstadoRegraAcademia)
		academia.DELETE("/comunicacao/sms/regras/:id", comunicacao.ApagarRegraAcademia)
		academia.GET("/comunicacao/sms/regras/:id/execucoes", comunicacao.ListarExecucoesAcademia)
		academia.GET("/notificacoes/configuracao", comunicacao.ObterConfiguracaoNotificacoes)
		academia.PUT("/notificacoes/configuracao", comunicacao.AtualizarConfiguracaoNotificacoes)

		academia.POST("/secretarios", contas.CriarSecretario)
		academia.GET("/secretarios", contas.ListarSecretarios)
		academia.GET("/secretarios/:id", contas.ObterSecretario)
		academia.PUT("/secretarios/:id", contas.EditarSecretario)
		academia.PUT("/secretarios/:id/ativar", contas.AtivarSecretario)
		academia.PUT("/secretarios/:id/desativar", contas.DesativarSecretario)
		academia.DELETE("/secretarios/:id", contas.EliminarSecretario)
		academia.POST("/professores", contas.CriarProfessor)
		academia.GET("/professores", contas.ListarProfessores)
		academia.GET("/professores/:id", contas.ObterProfessor)
		academia.PUT("/professores/:id", contas.EditarProfessor)
		academia.PUT("/professores/:id/ativar", contas.AtivarProfessor)
		academia.PUT("/professores/:id/desativar", contas.DesativarProfessor)
		academia.DELETE("/professores/:id", contas.EliminarProfessor)
		// Tarefa 149: o vínculo com a turma saiu do cadastro e das rotas do professor; é feito na gestão de turma.
		academia.DELETE("/professores/:id/vinculos/:vinculo_id", contas.RemoverVinculoProfessor)
		academia.POST("/professores/:id/disciplinas", contas.AtribuirDisciplinaProfessor)
		academia.DELETE("/professores/:id/disciplinas/:disciplina_id", contas.RemoverDisciplinaProfessor)
		academia.PUT("/turma/:codigo/professores/:materia_id", contas.DefinirProfessorDaTurma)
		academia.GET("/encarregados/buscar", contas.BuscarEncarregado)
		// Plano 2, Partes 9 e 15: página de encarregados e documento da conta.
		academia.GET("/encarregados", contas.ListarEncarregadosAcademia)
		academia.GET("/encarregados/:codigo", contas.ObterEncarregadoAcademia)
		academia.GET("/encarregados/:codigo/documento", contas.BaixarDocumentoEncarregadoAcademia)
		academia.GET("/configuracao/passaporte", academias.GetConfiguracaoPassaporte)
		academia.PUT("/configuracao/passaporte", academias.AtualizarConfiguracaoPassaporte)
		academia.PUT("/estudante/:codigo/encarregado", contas.TrocarEncarregado)
		academia.POST("/documentos-extra", documentos.CriarDocumentoExtra)
		academia.PUT("/documentos-extra/:id", documentos.AtualizarDocumentoExtra)
		academia.PUT("/documentos-extra/:id/desativar", documentos.DesativarDocumentoExtra)
		academia.PUT("/documentos-extra/:id/reativar", documentos.ReativarDocumentoExtra)
		// Catálogo fixo de serviços (Parte 7): Transporte e Atividade extracurricular.
		academia.PUT("/servicos-extras/transporte", servicosextras.AtualizarTransporte)
		academia.POST("/servicos-extras/transporte/rotas", servicosextras.CriarRota)
		academia.PUT("/servicos-extras/transporte/rotas/:id", servicosextras.AtualizarRota)
		academia.PUT("/servicos-extras/transporte/rotas/:id/desativar", servicosextras.DesativarRota)
		academia.PUT("/servicos-extras/transporte/rotas/:id/reativar", servicosextras.ReativarRota)
		academia.DELETE("/servicos-extras/transporte/rotas/:id", servicosextras.ExcluirRota)
		academia.POST("/servicos-extras/transporte/rotas/:id/veiculos", servicosextras.CriarVeiculo)
		academia.PUT("/servicos-extras/transporte/veiculos/:id", servicosextras.AtualizarVeiculo)
		academia.DELETE("/servicos-extras/transporte/veiculos/:id", servicosextras.ExcluirVeiculo)
		academia.POST("/servicos-extras/atividades", servicosextras.CriarAtividade)
		academia.PUT("/servicos-extras/atividades/:id", servicosextras.AtualizarAtividade)
		academia.PUT("/servicos-extras/atividades/:id/desativar", servicosextras.DesativarAtividade)
		academia.PUT("/servicos-extras/atividades/:id/reativar", servicosextras.ReativarAtividade)
		academia.DELETE("/servicos-extras/atividades/:id", servicosextras.ExcluirAtividade)
		academia.POST("/servicos-extras/atividades/:id/turmas", servicosextras.CriarTurmaAtividade)
		academia.PUT("/servicos-extras/turmas-atividade/:turma_id", servicosextras.AtualizarTurmaAtividade)
		academia.DELETE("/servicos-extras/turmas-atividade/:turma_id", servicosextras.ExcluirTurmaAtividade)
		academia.PUT("/servicos-extras/solicitacoes/:id/aprovar", servicosextras.AprovarSolicitacaoServicoExtra)
		academia.PUT("/servicos-extras/solicitacoes/:id/reprovar", servicosextras.ReprovarSolicitacaoServicoExtra)
		academia.PUT("/servicos-extras/inscricoes/:id/cancelar", servicosextras.CancelarSolicitacaoServicoExtraAcademia)
		academia.POST("/solicitacoes-nif", academias.CriarSolicitacaoAlteracaoNIFAcademiaHandler)
		academia.GET("/solicitacoes-nif", academias.ListarSolicitacoesNIFAcademia)
		academia.POST("/definir-ano-letivo", academias.DefinirAnoLetivoAcademia)
		academia.POST("/anos-academicos", academias.AdicionarAnosAcademicos)
		academia.DELETE("/anos-academicos", academias.RemoverAnosAcademicos)
		academia.POST("/anos-letivos/finalizar", academias.FinalizarAnoLetivoAcademia)
		academia.PUT("/solicitacoes-edicao-estudante/nome/:codigo/aprovar", estudantes.DecidirSolicitacaoEdicaoDadoEstudanteHandler("nome", true))
		academia.PUT("/solicitacoes-edicao-estudante/nome/:codigo/reprovar", estudantes.DecidirSolicitacaoEdicaoDadoEstudanteHandler("nome", false))
		academia.PUT("/solicitacoes-edicao-estudante/bilhete-identidade/:codigo/aprovar", estudantes.DecidirSolicitacaoEdicaoDadoEstudanteHandler("bilhete_identidade", true))
		academia.PUT("/solicitacoes-edicao-estudante/bilhete-identidade/:codigo/reprovar", estudantes.DecidirSolicitacaoEdicaoDadoEstudanteHandler("bilhete_identidade", false))
		academia.PUT("/solicitacoes-edicao-estudante/passaporte/:codigo/aprovar", estudantes.DecidirSolicitacaoEdicaoDadoEstudanteHandler("passaporte", true))
		academia.PUT("/solicitacoes-edicao-estudante/passaporte/:codigo/reprovar", estudantes.DecidirSolicitacaoEdicaoDadoEstudanteHandler("passaporte", false))
		academia.PUT("/solicitacoes-edicao-estudante/data-nascimento/:codigo/aprovar", estudantes.DecidirSolicitacaoEdicaoDadoEstudanteHandler("data_nascimento", true))
		academia.PUT("/solicitacoes-edicao-estudante/data-nascimento/:codigo/reprovar", estudantes.DecidirSolicitacaoEdicaoDadoEstudanteHandler("data_nascimento", false))

		academia.POST("/estudante/register", estudantes.RegisterEstudantePorAcademia)
		academia.POST("/estudante/:codigo/documentos", estudantes.CompletarDocumentosEstudantePendente)
		academia.GET("/faltas/configuracao", faltas.GetConfiguracaoFaltas)
		academia.PUT("/faltas/configuracao", faltas.DefinirConfiguracaoFaltas)
		// Avaliação final é acionada automaticamente pelo registro de notas
		academia.POST("/avaliacao-final/guia", avaliacoes.EnviarGuiaAvaliacaoFinal)
		academia.POST("/credenciais-pendentes/enviar", estudantes.EnviarCredenciaisPendentes)
		academia.POST("/estudante/:codigo/interromper/percurso-academico", academias.AprovarSolicitacaoStatusAcademicoHandler("interrupcao"))
		academia.POST("/estudante/:codigo/interromper/percurso-academico/reprovar", academias.ReprovarSolicitacaoStatusAcademicoHandler("interrupcao"))
		academia.POST("/estudante/:codigo/desvincular", academias.AprovarSolicitacaoStatusAcademicoHandler("desvinculacao"))
		academia.POST("/estudante/:codigo/desvincular/reprovar", academias.ReprovarSolicitacaoStatusAcademicoHandler("desvinculacao"))
		academia.POST("/estudante/:codigo/revincular", academias.AprovarSolicitacaoStatusAcademicoHandler("revinculacao"))
		academia.POST("/estudante/:codigo/revincular/reprovar", academias.ReprovarSolicitacaoStatusAcademicoHandler("revinculacao"))
		academia.DELETE("/estudante/:codigo/conta", estudantes.DeletarContaEstudantePorAcademia) // Tarefa 98

		// ── Cursos ────────────────────────────────────────────────────────
		academia.POST("/curso", cursos.CriarCurso)
		academia.PUT("/curso/:id/ativar", cursos.AtivarCurso)
		academia.PUT("/curso/:id/desativar", cursos.DesativarCurso)
		academia.PUT("/curso/:id/dados", cursos.AtualizarDadosCurso)
		academia.DELETE("/curso/:id", cursos.DeletarCurso)

		// ── Matérias ──────────────────────────────────────────────────────
		academia.POST("/materia", materias.CriarMateria)
		academia.POST("/sumario", sumarios.CriarSumario)
		academia.PUT("/sumario/:id/dados", sumarios.AtualizarDadosSumario)
		academia.DELETE("/sumario/:id", sumarios.DeletarSumario)
		academia.PUT("/materia/:id/ativar", materias.AtivarMateria)
		academia.PUT("/materia/:id/desativar", materias.DesativarMateria)
		academia.PUT("/materia/:id/dados", materias.AtualizarDadosMateria)
		academia.DELETE("/materia/:id", materias.DeletarMateria)

		// ── Turmas ────────────────────────────────────────────────────────
		academia.POST("/turma", turmas.CriarTurma)
		academia.PUT("/turma/:codigo/ativar", turmas.AtivarTurma)
		academia.PUT("/turma/:codigo/desativar", turmas.DesativarTurma)
		academia.PUT("/turma/:codigo/dados", turmas.AtualizarDadosTurma)
		academia.DELETE("/turma/:codigo", turmas.DeletarTurma)
		academia.POST("/turma/:codigo/estudante", turmas.AdicionarEstudanteATurma)
		academia.DELETE("/turma/:codigo/estudantes/:codigo_estudante", turmas.RemoverEstudanteDaTurma)

		// ── Batch/async: estudantes usam resposta de lote; demais criam jobs ──
		academia.POST("/estudante/register/async", estudantes.RegisterEstudanteBatch)
		academia.POST("/curso/async", cursos.CriarCursoBatchAsync)
		academia.POST("/materia/async", materias.CriarMateriaBatchAsync)
		academia.POST("/turma/async", turmas.CriarTurmaBatchAsync)
		academia.POST("/turma/estudante/async", turmas.AdicionarEstudanteBatchAsync)
		academia.PUT("/dados/async", academias.AtualizarDadosAcademiaBatchAsync)
		academia.PUT("/curso/ativar/async", cursos.AtivarCursoBatchAsync)
		academia.PUT("/curso/desativar/async", cursos.DesativarCursoBatchAsync)
		academia.PUT("/curso/dados/async", cursos.AtualizarDadosCursoBatchAsync)
		academia.DELETE("/curso/async", cursos.DeletarCursoBatchAsync)
		academia.PUT("/materia/ativar/async", materias.AtivarMateriaBatchAsync)
		academia.PUT("/materia/desativar/async", materias.DesativarMateriaBatchAsync)
		academia.PUT("/materia/dados/async", materias.AtualizarDadosMateriaBatchAsync)
		academia.DELETE("/materia/async", materias.DeletarMateriaBatchAsync)
		academia.PUT("/turma/ativar/async", turmas.AtivarTurmaBatchAsync)
		academia.PUT("/turma/desativar/async", turmas.DesativarTurmaBatchAsync)
		academia.PUT("/turma/dados/async", turmas.AtualizarDadosTurmaBatchAsync)
		academia.DELETE("/turma/async", turmas.DeletarTurmaBatchAsync)
		academia.DELETE("/turma/estudante/async", turmas.RemoverEstudanteTurmaBatchAsync)
	}

	// ── Rotas de admin ────────────────────────────────────────────────────
	admin := router.Group("/dominis")
	admin.Use(middleware.AuthMiddleware())
	admin.Use(middleware.RequireAdmin())
	{
		admin.POST("/register", middleware.RequireFPP(), administradores.RegisterAdmin)
		admin.POST("/academia/cadastro", middleware.RequireFPP(), academias.RegisterAcademia)
		// Tarefa 123 (SEC-04): reenvio de credenciais temporárias (somente fpp).
		admin.POST("/academias/:codigo/credenciais/reenviar", middleware.RequireFPP(), autenticacao.ReenviarCredenciaisAcademia)
		admin.POST("/administradores/:id/credenciais/reenviar", middleware.RequireFPP(), autenticacao.ReenviarCredenciaisAdmin)
		admin.PUT("/academia/:codigo/ativar", middleware.RequireAdm(), academias.AtivarAcademia)
		admin.PUT("/academia/:codigo/desativar", middleware.RequireAdm(), academias.DesativarAcademia)
		admin.DELETE("/academia/:codigo", middleware.RequireFPP(), academias.DeletarAcademia)
		admin.GET("/solicitacoes-nif-academia", academias.ListarSolicitacoesNIFAdmin)
		// Tarefa 149: cadastro de academia por solicitação -> aprovação/reprovação (somente fpp).
		admin.GET("/solicitacoes-cadastro-academia", middleware.RequireFPP(), academias.ListarSolicitacoesCadastroAcademia)
		admin.PUT("/solicitacoes-cadastro-academia/:id/aprovar", middleware.RequireFPP(), academias.AprovarSolicitacaoCadastroAcademia)
		admin.PUT("/solicitacoes-cadastro-academia/:id/reprovar", middleware.RequireFPP(), academias.ReprovarSolicitacaoCadastroAcademia)
		// Tarefa 148: guias de avaliação final do ensino superior (qualquer administrador baixa).
		admin.GET("/avaliacao-final/guias", avaliacoes.ListarGuiasAvaliacaoFinalAdmin)
		admin.GET("/avaliacao-final/guias/:codigo_academia/download", avaliacoes.BaixarGuiaAvaliacaoFinalAdmin)
		admin.GET("/avaliacao-final/sem-mecanismo", avaliacoes.ListarAcademiasSemMecanismoAdmin)
		admin.PUT("/solicitacoes-nif-academia/:codigo/aprovar", middleware.RequireAdm(), academias.DecidirSolicitacaoAlteracaoNIFAcademiaHandler(true))
		admin.PUT("/solicitacoes-nif-academia/:codigo/reprovar", middleware.RequireAdm(), academias.DecidirSolicitacaoAlteracaoNIFAcademiaHandler(false))
		admin.PUT("/admin/:id/ativar", middleware.RequireAdm(), administradores.AtivarAdmin)
		admin.PUT("/admin/:id/desativar", middleware.RequireAdm(), administradores.DesativarAdmin)
		admin.DELETE("/admin/:id", middleware.RequireAdm(), administradores.DeletarAdmin)                  // Tarefa 73
		admin.GET("/auditoria/delecoes", middleware.RequireAdm(), administradores.ListarAuditoriaDelecoes) // Tarefa 73/2
		admin.GET("/admin-lista", administradores.ListarTodosAdmins)
		admin.GET("/metrics", administradores.GetSystemMetrics)
		// Plano 2, Parte 15: encarregados (visão da administração).
		admin.GET("/encarregados", contas.ListarEncarregadosAdmin)
		admin.GET("/encarregados/:codigo", contas.ObterEncarregadoAdmin)
		admin.GET("/encarregados/:codigo/documento", contas.BaixarDocumentoEncarregadoAdmin)
		admin.GET("/storage/quota", administradores.GetStorageQuota)
		admin.POST("/storage/migrar-local-para-mega", middleware.RequireFPP(), administradores.MigrarStorageLocalParaMega)
		admin.POST("/projections/rebuild/:name", middleware.RequireFPP(), administradores.RebuildProjection)
		admin.POST("/projections/rebuild/:name/async", middleware.RequireFPP(), administradores.RebuildProjectionAsync)
		admin.GET("/consultar-admin/:email", administradores.GetAdminPorEmail)
		admin.PUT("/admin/:id/role", middleware.RequireFPP(), administradores.AtualizarRoleAdmin)
		admin.PUT("/admin/:id/dados", administradores.AtualizarDadosAdmin)

		// ── Batch assíncronos (admin) ─────────────────────────────────────
		admin.POST("/academia/register/async", middleware.RequireFPP(), academias.RegisterAcademiaBatchAsync)
		admin.PUT("/academia/ativar/async", middleware.RequireAdm(), academias.AtivarAcademiaBatchAsync)
		admin.PUT("/academia/desativar/async", middleware.RequireAdm(), academias.DesativarAcademiaBatchAsync)
		admin.PUT("/admin/ativar/async", middleware.RequireAdm(), administradores.AtivarAdminBatchAsync)
		admin.PUT("/admin/desativar/async", middleware.RequireAdm(), administradores.DesativarAdminBatchAsync)
	}

	// Configurações globais do painel administrativo.
	adminSistema := router.Group("/admin")
	adminSistema.Use(middleware.AuthMiddleware())
	adminSistema.Use(middleware.RequireAdmin())
	{
		adminSistema.POST("/definir-ano-letivo-geral", middleware.RequireFPP(), administradores.DefinirAnoLetivoGlobalSistema)
		// Parte 9 — preços dos módulos (só FPP) e assinatura de qualquer academia.
		// Parte 12 — facturação do Spuri (emite às academias; não depende de módulo).
		factAdmin := facturacaohttp.NovoGrupoAdmin()
		adminSistema.GET("/facturacao/configuracao", middleware.RequireFPP(), factAdmin.ObterConfiguracao)
		adminSistema.PUT("/facturacao/configuracao", middleware.RequireFPP(), factAdmin.SalvarConfiguracao)
		adminSistema.PUT("/facturacao/credenciais", middleware.RequireFPP(), factAdmin.SalvarCredenciais)
		adminSistema.DELETE("/facturacao/credenciais", middleware.RequireFPP(), factAdmin.RemoverCredenciais)
		adminSistema.GET("/facturacao/documentos", middleware.RequireFPP(), factAdmin.ListarDocumentos)
		adminSistema.GET("/facturacao/documentos/:id", middleware.RequireFPP(), factAdmin.ObterDocumento)
		adminSistema.GET("/facturacao/documentos/:id/pdf", middleware.RequireFPP(), factAdmin.PDFDoDocumento)
		adminSistema.POST("/facturacao/facturas", middleware.RequireFPP(), factAdmin.EmitirFactura)
		adminSistema.POST("/facturacao/documentos/:id/emitir", middleware.RequireFPP(), factAdmin.ReemitirDocumento)
		adminSistema.POST("/facturacao/documentos/:id/notas-credito", middleware.RequireFPP(), factAdmin.EmitirNotaCredito)
		adminSistema.GET("/modulos/precos", middleware.RequireFPP(), assinaturas.ListarPrecos)
		adminSistema.GET("/modulos/precos/:chave/versoes", middleware.RequireFPP(), assinaturas.ListarVersoesPreco)
		adminSistema.POST("/modulos/precos/alteracoes", middleware.RequireFPP(), assinaturas.SolicitarAlteracaoPreco)
		adminSistema.POST("/modulos/precos/alteracoes/:id/confirmar", middleware.RequireFPP(), assinaturas.ConfirmarAlteracaoPreco)
		adminSistema.GET("/modulos/pagamentos-manuais/pedidos", middleware.RequireFPP(), assinaturas.ListarPedidosPagamentoManual)
		adminSistema.POST("/modulos/pagamentos-manuais/solicitacoes", middleware.RequireFPP(), assinaturas.SolicitarPagamentoManual)
		adminSistema.POST("/modulos/pagamentos-manuais/solicitacoes/:id/confirmar", middleware.RequireFPP(), assinaturas.ConfirmarPagamentoManual)
		// Parte 23: a cota de SMS do próprio Spuri.
		adminSistema.GET("/comunicacao/cota-spuri", middleware.RequireFPP(), assinaturas.SaldoSMSDoSpuri)
		// Parte 27: mensagens automáticas do Spuri (só o FPP).
		adminSistema.GET("/comunicacao/sms/regras", middleware.RequireFPP(), comunicacao.ListarRegrasSpuri)
		adminSistema.POST("/comunicacao/sms/regras", middleware.RequireFPP(), comunicacao.CriarRegraSpuri)
		adminSistema.PUT("/comunicacao/sms/regras/:id", middleware.RequireFPP(), comunicacao.AtualizarRegraSpuri)
		adminSistema.PUT("/comunicacao/sms/regras/:id/estado", middleware.RequireFPP(), comunicacao.EstadoRegraSpuri)
		adminSistema.DELETE("/comunicacao/sms/regras/:id", middleware.RequireFPP(), comunicacao.ApagarRegraSpuri)
		adminSistema.GET("/comunicacao/sms/regras/:id/execucoes", middleware.RequireFPP(), comunicacao.ListarExecucoesRegraSpuri)
		adminSistema.GET("/academias/:codigo/modulos", middleware.RequireFPP(), assinaturas.AssinaturaDaAcademiaAdmin)
		adminSistema.GET("/sistema/anos-letivos/configuracoes", middleware.RequireFPP(), administradores.ListarConfiguracoesAnosLetivos)
		adminSistema.PUT("/sistema/anos-letivos/configuracoes/:type", middleware.RequireFPP(), administradores.AtualizarConfiguracaoAnoLetivo)
		adminSistema.GET("/sistema/anos-letivos/finalizacao-limites", middleware.RequireFPP(), administradores.GetLimitesFinalizacaoAnosLetivos)
		adminSistema.GET("/academias/anos-letivos/finalizacoes", middleware.RequireFPP(), academias.ListarFinalizacoesAnoLetivoAdmin)

		// Configurações operacionais editáveis (Parte 3): leitura para adm e fpp,
		// alteração só fpp. Segredos nunca saem em claro.
		adminSistema.GET("/sistema/configuracoes", middleware.RequireAdm(), administradores.ListarConfiguracoesSistema)
		adminSistema.PUT("/sistema/configuracoes/:chave", middleware.RequireFPP(), administradores.DefinirConfiguracaoSistema)
		adminSistema.DELETE("/sistema/configuracoes/:chave", middleware.RequireFPP(), administradores.RemoverConfiguracaoSistema)
	}

	return router
}

// corsMiddleware — whitelist configurável via ALLOWED_ORIGINS.
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowedOriginsEnv := sysconfig.String("ALLOWED_ORIGINS")
		var allowedOrigins []string
		if allowedOriginsEnv != "" {
			for _, o := range strings.Split(allowedOriginsEnv, ",") {
				trimmed := strings.TrimSpace(o)
				if trimmed != "" {
					allowedOrigins = append(allowedOrigins, trimmed)
				}
			}
		}

		origin := c.Request.Header.Get("Origin")
		allowed := false

		if len(allowedOrigins) == 0 {
			allowed = true
		} else {
			for _, o := range allowedOrigins {
				if o == origin {
					allowed = true
					break
				}
			}
		}

		if allowed && origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Request-ID")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// requestIDMiddleware propaga ou gera um X-Request-ID para rastreamento.
func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")

		if requestID != "" && !requestIDPattern.MatchString(requestID) {
			requestID = ""
		}

		if requestID == "" {
			requestID = fmt.Sprintf("%d", time.Now().UnixNano())
		}

		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// ---------------------------------------------------------------------------
// Verificação global das cadeias da auditoria_crud (Tarefa 138).
// Fica neste arquivo porque o Dockerfile compila só cmd/server/main.go.
// ---------------------------------------------------------------------------

// auditoriaVerificador é a verificação global das cadeias da auditoria_crud
// (Parte 2B, entrega 2B-0). Ver internal/db/auditoria_verificacao.go.
var auditoriaVerificador *db.VerificadorAuditoria

// intervaloVerificacaoAuditoria lê AUDITORIA_CRUD_VERIFICACAO_HORAS (padrão 24).
// 0 ou negativo desliga a verificação automática; valor inválido usa o padrão.
func intervaloVerificacaoAuditoria() time.Duration {
	bruto := strings.TrimSpace(os.Getenv("AUDITORIA_CRUD_VERIFICACAO_HORAS"))
	if bruto == "" {
		return db.IntervaloVerificacaoAuditoriaPadrao
	}
	horas, err := strconv.Atoi(bruto)
	if err != nil {
		log.Printf("[WARN] AUDITORIA_CRUD_VERIFICACAO_HORAS inválida (%q): usando %s", bruto, db.IntervaloVerificacaoAuditoriaPadrao)
		return db.IntervaloVerificacaoAuditoriaPadrao
	}
	if horas <= 0 {
		return 0
	}
	return time.Duration(horas) * time.Hour
}

// initVerificacaoAuditoria liga o verificador: resultado nas métricas, gancho
// de escrita auditada e uma primeira verificação na subida (o banco já está
// acordado). Nunca impede o servidor de subir.
func initVerificacaoAuditoria(client *db.Client) {
	intervalo := intervaloVerificacaoAuditoria()
	v := db.NovoVerificadorAuditoria(client, intervalo)
	v.OnResultado = func(r db.ResultadoVerificacaoAuditoria) {
		monitoring.GetMetrics().RecordIntegrity("auditoria_crud", monitoring.IntegrityStatus{
			OK: r.Integra(), Detalhe: detalheIntegridade(r),
			Verificados: r.Cadeias, Quebrados: len(r.Quebradas), VerificadoEm: r.VerificadoEm,
		})
	}
	auditoriaVerificador = v
	if intervalo <= 0 {
		log.Printf("[INFO] auditoria_crud: verificação automática das cadeias desligada (AUDITORIA_CRUD_VERIFICACAO_HORAS <= 0)")
		return
	}
	db.SetAuditoriaWriteHook(v.Notificar)
	v.Notificar() // primeira verificação, em segundo plano
}

func detalheIntegridade(r db.ResultadoVerificacaoAuditoria) string {
	switch {
	case r.Erro != "":
		return "a verificação falhou: " + r.Erro
	case len(r.Quebradas) > 0:
		q := r.Quebradas[0]
		return q.EntidadeTipo + "/" + q.EntidadeID + ": " + q.Mensagem
	}
	return "todas as cadeias íntegras"
}

// registrarResolvedorDeTermos liga o glossário da Parte 12 ao banco: o termo
// (Disciplina ou Cadeira) vem do nível da academia da requisição.
func registrarResolvedorDeTermos(client *db.Client) {
	termos.RegistrarResolvedor(func(codigoAcademia string) (string, error) {
		var nivel string
		err := client.DB().QueryRow(`SELECT nivel FROM projection_academias WHERE codigo_academia = $1`, codigoAcademia).Scan(&nivel)
		return nivel, err
	})
}

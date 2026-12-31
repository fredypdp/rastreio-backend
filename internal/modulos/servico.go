package modulos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/projections"
)

// Erros de regra (o handler os traduz para 4xx).
var (
	ErrDemonstracaoJaUsada = errors.New("a demonstração gratuita já foi usada por esta instituição")
	// ErrDemonstracaoComPlanoPago: a demonstração é para quem ainda não paga. Com
	// plano ou módulo pago em curso ela não é oferecida (Plano 2, Parte 30).
	ErrDemonstracaoComPlanoPago = errors.New("a demonstração gratuita não está disponível enquanto houver plano ou módulo pago em curso")
	ErrAcademiaNaoAprovada      = errors.New("a instituição ainda não foi aprovada")
	ErrModuloSemDemonstracao    = errors.New("este módulo não tem demonstração")
	ErrLimiteAbaixoDosAtivos    = errors.New("o limite não pode ser menor que o número de estudantes ativos já cadastrados")
	ErrPeriodoNaoEncontrado     = errors.New("período não encontrado")
	ErrPeriodoJaCancelado       = errors.New("o período já foi cancelado")
	ErrLimiteDeEstudantes       = errors.New("limite de estudantes atingido")
	ErrEntradaAtivacaoInvalida  = errors.New("dados de ativação inválidos")
)

// Periodo é um período de assinatura de um módulo (projeção modulos_periodos).
type Periodo struct {
	ID               uuid.UUID  `db:"id" json:"id"`
	CodigoAcademia   string     `db:"codigo_academia" json:"codigo_academia"`
	Modulo           string     `db:"modulo" json:"modulo"`
	Plano            string     `db:"plano" json:"plano"`
	Origem           string     `db:"origem" json:"origem"`
	Inicio           time.Time  `db:"inicio" json:"inicio"`
	Fim              time.Time  `db:"fim" json:"fim"`
	LimiteContratado int        `db:"limite_contratado" json:"limite_contratado"`
	Limite           int        `db:"limite" json:"limite"`
	PrecoFixo        *float64   `db:"preco_fixo" json:"preco_fixo,omitempty"`
	PrecoUnitario    *float64   `db:"preco_unitario" json:"preco_unitario,omitempty"`
	Valor            float64    `db:"valor" json:"valor"`
	CobrancaID       *uuid.UUID `db:"cobranca_id" json:"cobranca_id,omitempty"`
	CanceladoEm      *time.Time `db:"cancelado_em" json:"cancelado_em,omitempty"`
	// Acrescimos são os aumentos com data; Limite já os conta na data de hoje
	// (ou no início do período, se ainda não começou).
	Acrescimos []Acrescimo `db:"-" json:"acrescimos,omitempty"`
}

// Vigente: período não cancelado em que agora cai entre início e fim.
func (p Periodo) Vigente(agora time.Time) bool {
	return p.CanceladoEm == nil && !agora.Before(p.Inicio) && agora.Before(p.Fim)
}

// EstadoModulo é o estado CALCULADO PELAS DATAS de um módulo para a academia.
type EstadoModulo struct {
	Modulo            string     `json:"modulo"`
	Ativo             bool       `json:"ativo"`
	Situacao          string     `json:"situacao"` // ativo | consulta | oculto (ver SituacaoAtivo)
	Plano             string     `json:"plano,omitempty"`
	Origem            string     `json:"origem,omitempty"`
	Inicio            *time.Time `json:"inicio,omitempty"`
	Fim               *time.Time `json:"fim,omitempty"`
	FimContratado     *time.Time `json:"fim_contratado,omitempty"` // fim do último período já comprado (renovação antecipada)
	Limite            int        `json:"limite"`
	LimiteContratado  int        `json:"limite_contratado"`
	RecursosExcluidos []string   `json:"recursos_excluidos"`
	PeriodoID         *uuid.UUID `json:"periodo_id,omitempty"`
	// SMSRestantes é a cota (só Comunicação, depois da primeira compra).
	SMSRestantes *int64 `json:"sms_restantes,omitempty"`
}

// Servico reúne as operações de módulos e assinaturas.
type Servico struct {
	client *db.Client
	repo   *db.AggregateRepository
	proj   *projections.FinanceiroProjection
	agora  func() time.Time

	mu    sync.Mutex
	cache map[string]entradaCache
	codig map[uuid.UUID]entradaCodigo
}

type entradaCache struct {
	estado EstadoModulo
	ate    time.Time
}
type entradaCodigo struct {
	codigo string
	ate    time.Time
}

const (
	ttlEstado = 10 * time.Second
	ttlCodigo = 60 * time.Second
	// validadeReserva: reserva de vaga que não virou estudante some da contagem.
	validadeReserva = 15 * time.Minute
)

// NovoServico cria o serviço. Com client nil (testes sem banco) só as funções
// puras ficam utilizáveis.
func NovoServico(client *db.Client) *Servico {
	s := &Servico{client: client, agora: func() time.Time { return time.Now().UTC() },
		cache: map[string]entradaCache{}, codig: map[uuid.UUID]entradaCodigo{}}
	if client != nil {
		s.repo = db.NewAggregateRepository(client)
		s.proj = projections.NewFinanceiroProjection(client)
	}
	return s
}

// DefinirRelogio troca o relógio (testes).
func (s *Servico) DefinirRelogio(f func() time.Time) { s.agora = f; s.InvalidarTudo() }

// Agora devolve o instante atual do serviço.
func (s *Servico) Agora() time.Time { return s.agora() }

func (s *Servico) dbx() *sqlx.DB { return s.client.DB() }

// InvalidarAcademia descarta o cache de estado da academia (ao ativar, cancelar
// ou aplicar excedente).
func (s *Servico) InvalidarAcademia(codigo string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.cache {
		if strings.HasPrefix(k, codigo+"|") {
			delete(s.cache, k)
		}
	}
}

// InvalidarTudo limpa os caches.
func (s *Servico) InvalidarTudo() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = map[string]entradaCache{}
	s.codig = map[uuid.UUID]entradaCodigo{}
}

// ─────────────────────────────── períodos e estado ───────────────────────────

const colunasPeriodo = `id, codigo_academia, modulo, plano, origem, inicio, fim, limite_contratado, limite,
	preco_fixo, preco_unitario, valor, cobranca_id, cancelado_em`

// PeriodosDaAcademia lista todos os períodos (histórico) do mais novo ao mais antigo.
// Nunca devolve nil: em Go, um slice nil vira `null` no JSON e o front quebrava
// com `Cannot read properties of null (reading 'length')` (Tarefa 29-3). Uma
// academia sem período recebe `[]`.
func (s *Servico) PeriodosDaAcademia(ctx context.Context, codigo string) ([]Periodo, error) {
	out := []Periodo{}
	err := s.dbx().SelectContext(ctx, &out, `SELECT `+colunasPeriodo+` FROM modulos_periodos WHERE codigo_academia = $1 ORDER BY modulo, inicio DESC`, codigo)
	if out == nil {
		out = []Periodo{}
	}
	if err == nil {
		err = s.aplicarAcrescimos(ctx, codigo, out)
	}
	return out, err
}

func estadoDe(m string, periodos []Periodo, agora time.Time) EstadoModulo {
	e := EstadoModulo{Modulo: m, RecursosExcluidos: []string{}}
	mod, _ := BuscarModulo(m)
	jaTeve := false
	for _, p := range periodos {
		if p.Modulo == m {
			jaTeve = true // inclusive cancelado: o módulo já foi usado por esta academia
		}
		if p.Modulo != m || p.CanceladoEm != nil {
			continue
		}
		if e.FimContratado == nil || p.Fim.After(*e.FimContratado) {
			f := p.Fim
			e.FimContratado = &f
		}
		if !p.Vigente(agora) {
			continue
		}
		i, f, id := p.Inicio, p.Fim, p.ID
		e.Ativo, e.Plano, e.Origem, e.Inicio, e.Fim, e.PeriodoID = true, p.Plano, p.Origem, &i, &f, &id
		e.Limite, e.LimiteContratado = p.Limite, p.LimiteContratado
		// A demonstração de Gestão não tem limite contratado: usa o teto fixo,
		// para o cadastro de estudantes funcionar durante a demonstração.
		if m == GestaoAcademica && p.Origem == OrigemDemonstracao && e.Limite == 0 {
			e.Limite = LimiteEstudantesDemonstracao
		}
		if pl, ok := mod.BuscarPlano(p.Plano); ok && pl.RecursosExcluidos != nil {
			e.RecursosExcluidos = pl.RecursosExcluidos
		}
	}
	switch {
	case e.Ativo:
		e.Situacao = SituacaoAtivo
	case jaTeve:
		e.Situacao = SituacaoConsulta
	default:
		e.Situacao = SituacaoOculto
	}
	return e
}

// Estados devolve o estado de TODOS os módulos do catálogo, na ordem do catálogo.
func (s *Servico) Estados(ctx context.Context, codigo string) ([]EstadoModulo, error) {
	ps, err := s.PeriodosDaAcademia(ctx, codigo)
	if err != nil {
		return nil, err
	}
	agora := s.agora()
	out := make([]EstadoModulo, 0, len(Catalogo))
	for _, m := range Catalogo {
		if m.ID == Comunicacao {
			e, err := s.estadoComunicacao(ctx, codigo)
			if err != nil {
				return nil, err
			}
			out = append(out, e)
			continue
		}
		out = append(out, estadoDe(m.ID, ps, agora))
	}
	return out, nil
}

// EstadoParaTestes, quando definida, substitui o estado calculado (mesmo padrão
// de doisFatoresSenderFactory). Só é atribuída em arquivos _test.go: os testes
// de integração escritos antes da Parte 9 agem como academia sem assinatura e
// recebem todos os módulos ativos, com limite alto. O bloqueio em si continua
// ligado; os testes do bloqueio a restauram com nil.
var EstadoParaTestes func(codigo, modulo string) (EstadoModulo, bool)

// Estado devolve o estado de um módulo, com cache curto. O cache nunca passa do
// fim do período (o módulo desativa por data, sem ação de ninguém).
func (s *Servico) Estado(ctx context.Context, codigo, modulo string) (EstadoModulo, error) {
	if EstadoParaTestes != nil {
		if e, ok := EstadoParaTestes(codigo, modulo); ok {
			return e, nil
		}
	}
	k := codigo + "|" + modulo
	agora := s.agora()
	s.mu.Lock()
	if e, ok := s.cache[k]; ok && agora.Before(e.ate) {
		s.mu.Unlock()
		return e.estado, nil
	}
	s.mu.Unlock()
	if modulo == Comunicacao {
		// Não tem prazo: ativo enquanto houver cota de SMS (Parte 23). Sem
		// cache, porque cada SMS a muda.
		return s.estadoComunicacao(ctx, codigo)
	}
	// Traz TAMBÉM os períodos cancelados: estadoDe ignora-os no cálculo do prazo, mas eles provam
	// que o módulo já foi usado (situação "consulta" em vez de "oculto").
	var ps []Periodo
	if err := s.dbx().SelectContext(ctx, &ps, `SELECT `+colunasPeriodo+` FROM modulos_periodos WHERE codigo_academia = $1 AND modulo = $2`, codigo, modulo); err != nil {
		return EstadoModulo{}, err
	}
	if err := s.aplicarAcrescimos(ctx, codigo, ps); err != nil {
		return EstadoModulo{}, err
	}
	est := estadoDe(modulo, ps, agora)
	ate := agora.Add(ttlEstado)
	if est.Fim != nil && est.Fim.Before(ate) {
		ate = *est.Fim
	}
	s.mu.Lock()
	s.cache[k] = entradaCache{estado: est, ate: ate}
	s.mu.Unlock()
	return est, nil
}

// ModuloAtivo é a consulta do bloqueio.
func (s *Servico) ModuloAtivo(ctx context.Context, codigo, modulo string) (bool, error) {
	e, err := s.Estado(ctx, codigo, modulo)
	return e.Ativo, err
}

// CodigoDaAcademia converte o id da academia no seu código (cache curto).
func (s *Servico) CodigoDaAcademia(ctx context.Context, id uuid.UUID) (string, error) {
	s.mu.Lock()
	if e, ok := s.codig[id]; ok && s.agora().Before(e.ate) {
		s.mu.Unlock()
		return e.codigo, nil
	}
	s.mu.Unlock()
	var codigo string
	err := s.dbx().GetContext(ctx, &codigo, `SELECT codigo_academia FROM projection_academias WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.codig[id] = entradaCodigo{codigo: codigo, ate: s.agora().Add(ttlCodigo)}
	s.mu.Unlock()
	return codigo, nil
}

// CodigoDoEstudante devolve a academia a que o estudante está vinculado
// (vazio se não houver vínculo atual).
func (s *Servico) CodigoDoEstudante(ctx context.Context, id uuid.UUID) (string, error) {
	var codigo sql.NullString
	err := s.dbx().GetContext(ctx, &codigo, `SELECT codigo_academia FROM projection_estudantes WHERE id = $1 AND status IN ('ativo','pendente_documentos')`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return codigo.String, err
}

// ─────────────────────────── estudantes ativos e limite ──────────────────────

// EstudantesAtivos conta os estudantes ativos vinculados à academia: vínculo
// atual (status ativo ou pendente_documentos) e pelo menos um status por nível
// em em_andamento. Inativo, finalizado e desvinculado liberam a vaga.
func (s *Servico) EstudantesAtivos(ctx context.Context, codigo string) (int, error) {
	return contarAtivos(ctx, s.dbx(), codigo)
}

type consultante interface {
	GetContext(ctx context.Context, dest any, query string, args ...any) error
}

const sqlContarAtivos = `SELECT COUNT(*) FROM projection_estudantes
	WHERE codigo_academia = $1 AND status IN ('ativo','pendente_documentos')
	  AND (status_escolar_fundamental = 'em_andamento' OR status_escolar_medio = 'em_andamento' OR status_superior = 'em_andamento')`

func contarAtivos(ctx context.Context, q consultante, codigo string) (int, error) {
	var n int
	err := q.GetContext(ctx, &n, sqlContarAtivos, codigo)
	return n, err
}

// LimiteVigente é o limite de cadastro: o do período em curso da Gestão
// Acadêmica (contratado + excedentes pagos). Zero sem período (e na demonstração).
func (s *Servico) LimiteVigente(ctx context.Context, codigo string) (int, error) {
	e, err := s.Estado(ctx, codigo, GestaoAcademica)
	return e.Limite, err
}

// LimiteAnterior é o limite do período mais recente da Gestão Acadêmica que já
// terminou (valor sugerido na renovação; visível à academia e ao FPP).
func (s *Servico) LimiteAnterior(ctx context.Context, codigo string) (int, error) {
	var n int
	err := s.dbx().GetContext(ctx, &n, `SELECT limite FROM modulos_periodos
		WHERE codigo_academia = $1 AND modulo = $2 AND origem <> 'demonstracao' AND cancelado_em IS NULL AND fim <= $3
		ORDER BY fim DESC LIMIT 1`, codigo, GestaoAcademica, s.agora())
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return n, err
}

// ValidarLimiteNovo recusa um limite menor que o número de estudantes ativos.
func (s *Servico) ValidarLimiteNovo(ctx context.Context, codigo string, limite int) error {
	if limite <= 0 {
		return ErrLimiteInvalido
	}
	n, err := s.EstudantesAtivos(ctx, codigo)
	if err != nil {
		return err
	}
	if limite < n {
		return fmt.Errorf("%w (%d ativos)", ErrLimiteAbaixoDosAtivos, n)
	}
	return nil
}

// Vagas descreve a situação do limite de cadastro.
type Vagas struct {
	Limite   int `json:"limite"`
	Ativos   int `json:"estudantes_ativos"`
	Reservas int `json:"reservas_em_andamento"`
	Restam   int `json:"vagas_restantes"`
}

const sqlContarReservas = `SELECT COUNT(*) FROM cadastro_vagas_reservas r
	WHERE r.codigo_academia = $1 AND r.liberada_em IS NULL AND r.criada_em > $2
	  AND (r.estudante_id IS NULL OR NOT EXISTS (SELECT 1 FROM projection_estudantes e WHERE e.id = r.estudante_id))`

// Vagas calcula o limite, os ativos, as reservas ainda não refletidas na
// projeção e quantas vagas restam (consulta; a reserva é a que garante).
func (s *Servico) Vagas(ctx context.Context, codigo string) (Vagas, error) {
	limite, err := s.LimiteVigente(ctx, codigo)
	if err != nil {
		return Vagas{}, err
	}
	return s.vagasCom(ctx, s.dbx(), codigo, limite)
}

func (s *Servico) vagasCom(ctx context.Context, q consultante, codigo string, limite int) (Vagas, error) {
	ativos, err := contarAtivos(ctx, q, codigo)
	if err != nil {
		return Vagas{}, err
	}
	var res int
	if err := q.GetContext(ctx, &res, sqlContarReservas, codigo, s.agora().Add(-validadeReserva)); err != nil {
		return Vagas{}, err
	}
	restam := limite - ativos - res
	if restam < 0 {
		restam = 0
	}
	return Vagas{Limite: limite, Ativos: ativos, Reservas: res, Restam: restam}, nil
}

// VagaReservada é uma vaga tomada antes de gravar o estudante.
type VagaReservada struct {
	s  *Servico
	ID uuid.UUID
}

// ReservarVaga toma UMA vaga de forma atômica: sob um bloqueio por academia
// (advisory lock de transação), conta ativos + reservas pendentes e só insere a
// reserva se ainda houver vaga. Dois cadastros ao mesmo tempo não passam do
// limite. Devolve ErrLimiteDeEstudantes (com as vagas) quando não há vaga.
// O chamador DEVE chamar Confirmar (estudante gravado) ou Liberar (falhou).
func (s *Servico) ReservarVaga(ctx context.Context, codigo string) (*VagaReservada, Vagas, error) {
	limite, err := s.LimiteVigente(ctx, codigo)
	if err != nil {
		return nil, Vagas{}, err
	}
	tx, err := s.dbx().BeginTxx(ctx, nil)
	if err != nil {
		return nil, Vagas{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "vaga:"+codigo); err != nil {
		return nil, Vagas{}, err
	}
	v, err := s.vagasCom(ctx, tx, codigo, limite)
	if err != nil {
		return nil, Vagas{}, err
	}
	if v.Restam <= 0 {
		return nil, v, ErrLimiteDeEstudantes
	}
	id := uuid.New()
	if _, err := tx.ExecContext(ctx, `INSERT INTO cadastro_vagas_reservas (id, codigo_academia, criada_em) VALUES ($1,$2,$3)`, id, codigo, s.agora()); err != nil {
		return nil, Vagas{}, err
	}
	if err := tx.Commit(); err != nil {
		return nil, Vagas{}, err
	}
	v.Reservas++
	v.Restam--
	return &VagaReservada{s: s, ID: id}, v, nil
}

// Confirmar liga a reserva ao estudante gravado (a reserva deixa de contar
// quando o estudante aparece na projeção).
func (v *VagaReservada) Confirmar(ctx context.Context, estudanteID uuid.UUID) {
	if v == nil {
		return
	}
	_, _ = v.s.dbx().ExecContext(ctx, `UPDATE cadastro_vagas_reservas SET estudante_id = $2 WHERE id = $1`, v.ID, estudanteID)
}

// Liberar devolve a vaga (o cadastro falhou antes de gravar).
func (v *VagaReservada) Liberar(ctx context.Context) {
	if v == nil {
		return
	}
	_, _ = v.s.dbx().ExecContext(ctx, `UPDATE cadastro_vagas_reservas SET liberada_em = CURRENT_TIMESTAMP WHERE id = $1 AND liberada_em IS NULL`, v.ID)
}

// ─────────────────────────────── ativação ────────────────────────────────────

// EntradaAtivacao é o pedido da função ÚNICA de ativação, chamada pelo
// pagamento confirmado pelo provedor (Parte 10) e pelo pagamento manual (Parte
// 11). Chave identifica o pagamento: repetir a mesma Chave não soma o prazo
// duas vezes.
type EntradaAtivacao struct {
	CodigoAcademia string
	Modulo         string
	Plano          string
	Origem         string // plataforma | manual
	Chave          string // idempotência (normalmente cobranca_id)
	CobrancaID     *uuid.UUID
	// Cotacao traz limite, valor e preços vigentes NA CONTRATAÇÃO (congelados).
	Cotacao                Cotacao
	AutorID, AutorTipo, IP string
	// Inicio é a data de início combinada numa atribuição manual (Parte 11). Só
	// vale quando a academia não tem período pago em curso do módulo (a
	// renovação continua a somar ao fim atual) e nunca no futuro.
	Inicio *time.Time
}

// ResultadoAtivacao informa o período e se esta chamada o criou.
type ResultadoAtivacao struct {
	Periodo Periodo `json:"periodo"`
	Criado  bool    `json:"criado"`
}

var nsAtivacao = uuid.MustParse("7d0b2f0e-5a41-4c35-9a0d-3f2f6c1b9e11")

// IDPeriodo é o id determinístico do período gerado por uma chave de pagamento.
func IDPeriodo(chave, modulo string) uuid.UUID {
	return uuid.NewSHA1(nsAtivacao, []byte("periodo|"+chave+"|"+modulo))
}

func (s *Servico) existeNoLedger(ctx context.Context, id uuid.UUID) (bool, error) {
	var n int
	err := s.dbx().GetContext(ctx, &n, `SELECT COUNT(*) FROM spuri_ledger WHERE aggregate_id = $1 AND aggregate_type = 'Financeiro'`, id)
	return n > 0, err
}

// comTrava executa fn sob um advisory lock de transação (uma chave).
func (s *Servico) comTrava(ctx context.Context, chave string, fn func() error) error {
	return s.comTravas(ctx, []string{chave}, fn)
}

// comTravas executa fn sob VÁRIOS advisory locks de transação. As chaves são
// tomadas sempre em ordem alfabética e sem repetição: dois fluxos que precisam
// das mesmas travas as pedem na mesma ordem e nunca ficam em deadlock.
func (s *Servico) comTravas(ctx context.Context, chaves []string, fn func() error) error {
	ordenadas := append([]string(nil), chaves...)
	sort.Strings(ordenadas)
	tx, err := s.dbx().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	anterior := ""
	for i, chave := range ordenadas {
		if i > 0 && chave == anterior {
			continue
		}
		anterior = chave
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, chave); err != nil {
			return err
		}
	}
	if err := fn(); err != nil {
		return err
	}
	return tx.Commit()
}

// chaveTravaDemonstracao é a trava da ativação da demonstração da academia. A
// confirmação de um pagamento também a toma (Ativar), para que uma compra feita
// no meio do pedido da demonstração não deixe as duas passarem (Parte 30).
func chaveTravaDemonstracao(codigo string) string { return "demonstracao:" + codigo }

// PlanoPagoEmCurso diz se a academia tem período PAGO (plataforma ou manual) em
// curso em qualquer módulo: não cancelado e com início <= agora < fim. Período
// vencido, cancelado ou ainda futuro não conta.
func (s *Servico) PlanoPagoEmCurso(ctx context.Context, codigo string) (bool, error) {
	var n int
	err := s.dbx().GetContext(ctx, &n, `SELECT COUNT(*) FROM modulos_periodos
		WHERE codigo_academia = $1 AND cancelado_em IS NULL AND origem <> 'demonstracao' AND inicio <= $2 AND fim > $2`,
		codigo, s.agora())
	return n > 0, err
}

func (s *Servico) gravar(ctx context.Context, id uuid.UUID, evento string, payload map[string]any, autorID, autorTipo, ip string) error {
	if strings.TrimSpace(autorID) == "" {
		return errors.New("autor do evento é obrigatório")
	}
	agg := aggregates.NewFinanceiroWithID(id)
	agg.Registrar(evento, payload)
	if err := s.repo.WithContext(ctx).SaveWithAudit(agg, db.AuditContext{UserID: autorID, UserType: autorTipo, IP: ip}); err != nil {
		return err
	}
	return s.proj.ApplyLatestForAggregate(id)
}

func (s *Servico) periodoPorID(ctx context.Context, id uuid.UUID) (*Periodo, error) {
	var p Periodo
	err := s.dbx().GetContext(ctx, &p, `SELECT `+colunasPeriodo+` FROM modulos_periodos WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

// Ativar é a função de ativação, IDEMPOTENTE: a mesma Chave devolve o período já
// criado (Criado=false) e não soma prazo de novo. Renovar com período pago em
// curso SOMA o prazo ao fim atual (o novo período começa quando o atual acaba).
// Um período de demonstração do módulo é substituído pelo pago, que começa agora.
func (s *Servico) Ativar(ctx context.Context, in EntradaAtivacao) (*ResultadoAtivacao, error) {
	mod, ok := BuscarModulo(in.Modulo)
	if !ok || strings.TrimSpace(in.CodigoAcademia) == "" || strings.TrimSpace(in.Chave) == "" {
		return nil, ErrEntradaAtivacaoInvalida
	}
	pl, ok := mod.BuscarPlano(in.Plano)
	if !ok || pl.Gratuito || (in.Origem != OrigemPlataforma && in.Origem != OrigemManual) {
		return nil, ErrEntradaAtivacaoInvalida
	}
	// Um pedido de Facturação feito antes da Parte 47 congelou um preço fixo,
	// sem limite: paga-se e ativa como foi pedido.
	precoFixoAntigo := in.Modulo == Facturacao && in.Cotacao.PrecoFixo != nil && in.Cotacao.PrecoUnitario == nil
	if mod.CobraPorEstudante && in.Cotacao.Limite <= 0 && !precoFixoAntigo {
		return nil, fmt.Errorf("%w: limite de estudantes", ErrEntradaAtivacaoInvalida)
	}
	id := IDPeriodo(in.Chave, in.Modulo)
	var res *ResultadoAtivacao
	err := s.comTravas(ctx, []string{"ativacao:" + in.Chave + "|" + in.Modulo, chaveTravaDemonstracao(in.CodigoAcademia)}, func() error {
		if existe, err := s.existeNoLedger(ctx, id); err != nil {
			return err
		} else if existe {
			// Já ativado (ou gravado e ainda sem refletir na projeção): só garante a projeção.
			if err := s.proj.ApplyLatestForAggregate(id); err != nil {
				return err
			}
			p, err := s.periodoPorID(ctx, id)
			if err != nil || p == nil {
				return fmt.Errorf("período %s gravado mas não encontrado na projeção: %v", id, err)
			}
			res = &ResultadoAtivacao{Periodo: *p, Criado: false}
			return nil
		}
		agora := s.agora()
		inicio := agora
		var ps []Periodo
		if err := s.dbx().SelectContext(ctx, &ps, `SELECT `+colunasPeriodo+` FROM modulos_periodos WHERE codigo_academia = $1 AND modulo = $2 AND cancelado_em IS NULL AND fim > $3`, in.CodigoAcademia, in.Modulo, agora); err != nil {
			return err
		}
		var demos []Periodo
		for _, p := range ps {
			if p.Origem == OrigemDemonstracao {
				demos = append(demos, p)
			} else if p.Fim.After(inicio) {
				inicio = p.Fim
			}
		}
		if in.Inicio != nil && in.Origem == OrigemManual && inicio.Equal(agora) && !in.Inicio.After(agora) {
			inicio = in.Inicio.UTC()
		}
		fim := inicio.Add(time.Duration(pl.Dias) * 24 * time.Hour)
		payload := map[string]any{
			"codigo_academia": in.CodigoAcademia, "modulo": in.Modulo, "plano": in.Plano, "origem": in.Origem,
			"inicio": inicio.Format(time.RFC3339Nano), "fim": fim.Format(time.RFC3339Nano),
			"limite_contratado": in.Cotacao.Limite, "preco_fixo": in.Cotacao.PrecoFixo, "preco_unitario": in.Cotacao.PrecoUnitario,
			"valor": in.Cotacao.Total,
		}
		if in.CobrancaID != nil {
			payload["cobranca_id"] = in.CobrancaID.String()
		}
		if err := s.gravar(ctx, id, aggregates.ModuloPeriodoAtivado, payload, in.AutorID, in.AutorTipo, in.IP); err != nil {
			return err
		}
		// A demonstração do módulo é substituída pelo período pago.
		for _, d := range demos {
			if err := s.cancelarPeriodoGravado(ctx, d.ID, in.AutorID, in.AutorID, in.AutorTipo, in.IP, "substituída por plano pago"); err != nil {
				return err
			}
		}
		p, err := s.periodoPorID(ctx, id)
		if err != nil || p == nil {
			return fmt.Errorf("período %s não encontrado após a ativação: %v", id, err)
		}
		res = &ResultadoAtivacao{Periodo: *p, Criado: true}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.InvalidarAcademia(in.CodigoAcademia)
	return res, nil
}

func (s *Servico) cancelarPeriodoGravado(ctx context.Context, periodoID uuid.UUID, por, autorID, autorTipo, ip, motivo string) error {
	idEvento := uuid.NewSHA1(nsAtivacao, []byte("cancelamento|"+periodoID.String()))
	if existe, err := s.existeNoLedger(ctx, idEvento); err != nil || existe {
		return err
	}
	return s.gravar(ctx, idEvento, aggregates.ModuloPeriodoCancelado,
		map[string]any{"periodo_id": periodoID.String(), "cancelado_por": por, "motivo": motivo}, autorID, autorTipo, ip)
}

// CancelarPeriodo é o cancelamento manual (só o FPP, com a validação por código
// da Parte 11, que chama esta função).
func (s *Servico) CancelarPeriodo(ctx context.Context, periodoID uuid.UUID, autorID uuid.UUID, motivo, ip string) error {
	p, err := s.periodoPorID(ctx, periodoID)
	if err != nil {
		return err
	}
	if p == nil {
		return ErrPeriodoNaoEncontrado
	}
	if p.CanceladoEm != nil {
		return ErrPeriodoJaCancelado
	}
	if err := s.cancelarPeriodoGravado(ctx, periodoID, autorID.String(), autorID.String(), "admin", ip, motivo); err != nil {
		return err
	}
	s.InvalidarAcademia(p.CodigoAcademia)
	return nil
}

// AtivarDemonstracao ativa, UMA ÚNICA VEZ por academia aprovada, a demonstração
// gratuita (15 dias) de Gestão Acadêmica e Finanças. Sem cobrança e sem recibo.
func (s *Servico) AtivarDemonstracao(ctx context.Context, codigo string, autorID uuid.UUID, ip string) ([]Periodo, error) {
	var status string
	err := s.dbx().GetContext(ctx, &status, `SELECT status FROM projection_academias WHERE codigo_academia = $1`, codigo)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && status != "ativo") {
		return nil, ErrAcademiaNaoAprovada
	}
	if err != nil {
		return nil, err
	}
	var criados []Periodo
	err = s.comTrava(ctx, chaveTravaDemonstracao(codigo), func() error {
		var n int
		if err := s.dbx().GetContext(ctx, &n, `SELECT COUNT(*) FROM modulos_periodos WHERE codigo_academia = $1 AND origem = 'demonstracao'`, codigo); err != nil {
			return err
		}
		if n > 0 {
			return ErrDemonstracaoJaUsada
		}
		// Parte 30: quem já paga não usa a demonstração. A conferência fica DENTRO
		// da trava, que o Ativar (pagamento) também toma.
		if pago, err := s.PlanoPagoEmCurso(ctx, codigo); err != nil {
			return err
		} else if pago {
			return ErrDemonstracaoComPlanoPago
		}
		agora := s.agora()
		fim := agora.Add(DiasDemonstracao * 24 * time.Hour)
		for _, m := range Catalogo {
			if !m.TemDemonstracao() {
				continue
			}
			id := IDPeriodo("demonstracao|"+codigo, m.ID)
			payload := map[string]any{
				"codigo_academia": codigo, "modulo": m.ID, "plano": PlanoDemonstracao, "origem": OrigemDemonstracao,
				"inicio": agora.Format(time.RFC3339Nano), "fim": fim.Format(time.RFC3339Nano),
				"limite_contratado": 0, "valor": 0,
			}
			if err := s.gravar(ctx, id, aggregates.ModuloPeriodoAtivado, payload, autorID.String(), "academia", ip); err != nil {
				return err
			}
			p, err := s.periodoPorID(ctx, id)
			if err != nil || p == nil {
				return fmt.Errorf("demonstração %s não encontrada após a ativação: %v", id, err)
			}
			criados = append(criados, *p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.InvalidarAcademia(codigo)
	return criados, nil
}

// EmDemonstracao diz se a academia está com a demonstração do módulo vigente
// (Partes 4 e 28: as credenciais de secretário e professor vão por e-mail).
func (s *Servico) EmDemonstracao(ctx context.Context, codigo string) (bool, error) {
	for _, m := range []string{GestaoAcademica, Financas} {
		e, err := s.Estado(ctx, codigo, m)
		if err != nil {
			return false, err
		}
		if e.Ativo && e.Origem == OrigemDemonstracao {
			return true, nil
		}
	}
	return false, nil
}

// ─────────────────────────────── excedente ───────────────────────────────────

// acrescimosDaAcademia lê os aumentos com data, por período.
func (s *Servico) acrescimosDaAcademia(ctx context.Context, codigo string) (map[uuid.UUID][]Acrescimo, error) {
	var linhas []struct {
		PeriodoID uuid.UUID `db:"periodo_id"`
		Acrescimo
	}
	if err := s.dbx().SelectContext(ctx, &linhas, `SELECT periodo_id, quantidade, vale_desde, vale_ate FROM modulos_excedentes
		WHERE codigo_academia = $1 AND (vale_desde IS NOT NULL OR vale_ate IS NOT NULL) ORDER BY periodo_id, vale_desde NULLS FIRST`, codigo); err != nil {
		return nil, err
	}
	out := map[uuid.UUID][]Acrescimo{}
	for _, l := range linhas {
		out[l.PeriodoID] = append(out[l.PeriodoID], l.Acrescimo)
	}
	return out, nil
}

// aplicarAcrescimos soma a cada período a cobertura com data que vale agora.
func (s *Servico) aplicarAcrescimos(ctx context.Context, codigo string, ps []Periodo) error {
	if len(ps) == 0 {
		return nil
	}
	acrescimos, err := s.acrescimosDaAcademia(ctx, codigo)
	if err != nil {
		return err
	}
	agora := s.agora()
	for i := range ps {
		ps[i].Acrescimos = acrescimos[ps[i].ID]
		t := maisTarde(agora, ps[i].Inicio)
		for _, a := range ps[i].Acrescimos {
			if a.ValeEm(t) {
				ps[i].Limite += a.Quantidade
			}
		}
	}
	return nil
}

// PeriodosPagos devolve os períodos PAGOS ainda não terminados (em curso e os
// já renovados para depois).
func (s *Servico) PeriodosPagos(ctx context.Context, codigo string) ([]PeriodoEmCurso, error) {
	var ps []Periodo
	if err := s.dbx().SelectContext(ctx, &ps, `SELECT `+colunasPeriodo+` FROM modulos_periodos
		WHERE codigo_academia = $1 AND cancelado_em IS NULL AND origem <> 'demonstracao' AND fim > $2 ORDER BY modulo, inicio`, codigo, s.agora()); err != nil {
		return nil, err
	}
	acrescimos, err := s.acrescimosDaAcademia(ctx, codigo)
	if err != nil {
		return nil, err
	}
	out := make([]PeriodoEmCurso, 0, len(ps))
	for _, p := range ps {
		u := 0.0
		if p.PrecoUnitario != nil {
			u = *p.PrecoUnitario
		}
		out = append(out, PeriodoEmCurso{ID: p.ID, Modulo: p.Modulo, Plano: p.Plano, Origem: p.Origem, Inicio: p.Inicio, Fim: p.Fim,
			Limite: p.Limite, PrecoUnitario: u, Acrescimos: acrescimos[p.ID]})
	}
	return out, nil
}

// CotarExcedenteDaAcademia calcula o excedente com os preços CONGELADOS nos
// períodos em curso (nunca o preço novo).
func (s *Servico) CotarExcedenteDaAcademia(ctx context.Context, codigo string, quantidade int) (CotacaoExcedente, error) {
	ps, err := s.PeriodosPagos(ctx, codigo)
	if err != nil {
		return CotacaoExcedente{}, err
	}
	return CotarExcedente(quantidade, ps, s.agora())
}

// idLinhaExcedente é o id determinístico do evento de uma linha paga. Linhas
// sem período (pedidos anteriores à Parte 41) usam só o módulo.
func idLinhaExcedente(chave string, l LinhaExcedente) uuid.UUID {
	alvo := l.Modulo
	if l.PeriodoID != "" {
		alvo += "|" + l.PeriodoID
	}
	// Um período pode levar mais de um intervalo na mesma cobrança.
	for _, t := range []*time.Time{l.ValeDesde, l.ValeAte} {
		if t != nil {
			alvo += "|" + t.UTC().Format(time.RFC3339Nano)
		} else if l.ValeDesde != nil || l.ValeAte != nil {
			alvo += "|-"
		}
	}
	return IDPeriodo("excedente|"+chave, alvo)
}

// AplicarExcedente soma a quantidade de cada linha ao limite do seu período,
// depois do PAGAMENTO COMPLETO da cobrança única (ou sem cobrança, quando o
// aumento vale 0 Kz). A Gestão Acadêmica é aplicada por ÚLTIMO: uma falha a meio
// nunca deixa um módulo a cobrir menos do que o limite de cadastro. Idempotente
// por Chave.
func (s *Servico) AplicarExcedente(ctx context.Context, codigo, chave string, cobrancaID *uuid.UUID, c CotacaoExcedente, autorID, autorTipo, ip string) (aplicados int, err error) {
	if strings.TrimSpace(chave) == "" || len(c.Linhas) == 0 {
		return 0, ErrEntradaAtivacaoInvalida
	}
	linhas := append([]LinhaExcedente(nil), c.Linhas...)
	sort.SliceStable(linhas, func(i, j int) bool { return linhas[i].Modulo != GestaoAcademica && linhas[j].Modulo == GestaoAcademica })
	err = s.comTrava(ctx, "excedente:"+chave, func() error {
		agora := s.agora()
		for _, l := range linhas {
			id := idLinhaExcedente(chave, l)
			if existe, e := s.existeNoLedger(ctx, id); e != nil {
				return e
			} else if existe {
				if e := s.proj.ApplyLatestForAggregate(id); e != nil {
					return e
				}
				continue
			}
			var p Periodo
			var e error
			if l.PeriodoID != "" {
				e = s.dbx().GetContext(ctx, &p, `SELECT `+colunasPeriodo+` FROM modulos_periodos
					WHERE codigo_academia = $1 AND modulo = $2 AND id = $3 AND cancelado_em IS NULL AND fim > $4`, codigo, l.Modulo, l.PeriodoID, agora)
			} else {
				e = s.dbx().GetContext(ctx, &p, `SELECT `+colunasPeriodo+` FROM modulos_periodos
					WHERE codigo_academia = $1 AND modulo = $2 AND cancelado_em IS NULL AND origem <> 'demonstracao' AND inicio <= $3 AND fim > $3`, codigo, l.Modulo, agora)
			}
			if errors.Is(e, sql.ErrNoRows) {
				// O período terminou entre a cotação e o pagamento: o dinheiro entrou e
				// não há onde somar. O resultado do pedido lista a linha para o FPP.
				continue
			}
			if e != nil {
				return e
			}
			payload := map[string]any{"periodo_id": p.ID.String(), "codigo_academia": codigo, "modulo": l.Modulo,
				"quantidade": l.Quantidade, "meses_restantes": l.MesesRestantes, "valor": l.Valor}
			if cobrancaID != nil {
				payload["cobranca_id"] = cobrancaID.String()
			}
			if l.ValeDesde != nil {
				payload["vale_desde"] = l.ValeDesde.UTC().Format(time.RFC3339Nano)
			}
			if l.ValeAte != nil {
				payload["vale_ate"] = l.ValeAte.UTC().Format(time.RFC3339Nano)
			}
			if e := s.gravar(ctx, id, aggregates.ModuloExcedenteAplicado, payload, autorID, autorTipo, ip); e != nil {
				return e
			}
			aplicados++
		}
		return nil
	})
	if err == nil {
		s.InvalidarAcademia(codigo)
	}
	return aplicados, err
}

var registroServicos sync.Map

// ParaCliente devolve o serviço único do cliente de banco (um por processo),
// para que o middleware e os handlers compartilhem o mesmo cache de estado e a
// invalidação de uma ativação valha para o bloqueio.
func ParaCliente(c *db.Client) *Servico {
	if v, ok := registroServicos.Load(c); ok {
		return v.(*Servico)
	}
	v, _ := registroServicos.LoadOrStore(c, NovoServico(c))
	return v.(*Servico)
}

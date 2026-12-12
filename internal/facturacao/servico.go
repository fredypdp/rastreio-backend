package facturacao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/modulos"
	"spuri/internal/storage"
	"spuri/internal/sysconfig"
)

// Padrao é o serviço da aplicação (definido em main). Nulo nos testes que não o
// usam: o gancho de pagamento ignora um serviço nulo.
var Padrao *Servico

// EntidadeEmissor e EntidadeDocumento são os tipos da auditoria CRUD.
const (
	EntidadeEmissor   = "FacturacaoEmissor"
	EntidadeDocumento = "FacturacaoDocumento"
)

// Servico concentra a facturação. As dependências externas são campos
// substituíveis para os testes (servidor Ulemo simulado, armazenamento local,
// e-mail falso).
type Servico struct {
	client *db.Client
	ulemo  Cliente
	agora  func() time.Time

	// Armazenamento devolve o provedor de arquivos (Mega) ou nulo.
	Armazenamento func() storage.StorageProvider
	// EnviarEmail envia um e-mail com um anexo. Nulo = canal indisponível.
	EnviarEmail func(ctx context.Context, para, nome, assunto, texto, html, anexoNome string, anexo []byte) error
	// EmailConfigurado diz se o canal de e-mail está utilizável.
	EmailConfigurado func() bool
	// ModuloAtivo diz se o módulo Facturação está ativo na academia.
	ModuloAtivo func(ctx context.Context, codigoAcademia string) (bool, error)

	fila *Fila
}

// NovoServico cria o serviço. ulemo nulo usa o cliente HTTP real.
func NovoServico(client *db.Client, ulemo Cliente) *Servico {
	if ulemo == nil {
		ulemo = NovoClienteHTTP()
	}
	s := &Servico{client: client, ulemo: ulemo, agora: time.Now}
	s.ModuloAtivo = func(ctx context.Context, codigo string) (bool, error) {
		est, err := modulos.ParaCliente(client).Estado(ctx, codigo, modulos.Facturacao)
		if err != nil {
			return false, err
		}
		return est.Ativo, nil
	}
	return s
}

func (s *Servico) dbx() *sqlx.DB { return s.client.DB() }

// ─── Emissor: configuração e credenciais ────────────────────────────────────

type emissorRow struct {
	ID              uuid.UUID      `db:"id"`
	ContextoTipo    string         `db:"contexto_tipo"`
	CodigoAcademia  sql.NullString `db:"codigo_academia"`
	Modo            string         `db:"modo_sem_credenciais"`
	Imposto         string         `db:"imposto_codigo"`
	Motivo          sql.NullString `db:"motivo_isencao"`
	Grupo           string         `db:"grupo_artigo"`
	Ambiente        sql.NullString `db:"ambiente"`
	DistCif         sql.NullString `db:"chave_distribuidor_cif"`
	ComCif          sql.NullString `db:"chave_comerciante_cif"`
	DistFim         sql.NullString `db:"chave_distribuidor_fim"`
	ComFim          sql.NullString `db:"chave_comerciante_fim"`
	Estabelecimento string         `db:"numero_estabelecimento"`
	IDUtilizador    int64          `db:"id_utilizador"`
	AtualizadoEm    time.Time      `db:"atualizado_em"`
}

const colunasEmissor = `id, contexto_tipo, codigo_academia, modo_sem_credenciais, imposto_codigo, motivo_isencao, grupo_artigo,
	ambiente, chave_distribuidor_cif, chave_comerciante_cif, chave_distribuidor_fim, chave_comerciante_fim,
	numero_estabelecimento, id_utilizador, atualizado_em`

func (e *emissorRow) credenciaisValidas() bool {
	return e != nil && e.DistCif.Valid && e.ComCif.Valid && e.Ambiente.String == AmbienteAtual()
}

func (e *emissorRow) fiscal() Fiscal {
	return Fiscal{Imposto: e.Imposto, MotivoIsencao: e.Motivo.String, Grupo: e.Grupo}
}

func (s *Servico) carregarEmissor(ctx context.Context, esc Escopo) (*emissorRow, error) {
	var r emissorRow
	err := s.dbx().GetContext(ctx, &r, `SELECT `+colunasEmissor+` FROM facturacao_emissores
		WHERE contexto_tipo = $1 AND COALESCE(codigo_academia, '') = $2`, esc.Tipo, esc.Codigo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func mascara(fim string) string {
	if fim == "" {
		return ""
	}
	return "****" + fim
}

func fimDe(v string) string {
	if len(v) <= 4 {
		return v
	}
	return v[len(v)-4:]
}

func (e *emissorRow) visao(esc Escopo) Emissor {
	if e == nil {
		f := FiscalPadrao(esc.Tipo)
		return Emissor{ContextoTipo: esc.Tipo, CodigoAcademia: esc.Codigo, ModoSemCredenciais: ModoManual,
			ImpostoCodigo: f.Imposto, MotivoIsencao: f.MotivoIsencao, GrupoArtigo: f.Grupo, NumeroEstabelecimento: "SEDE"}
	}
	t := e.AtualizadoEm
	return Emissor{
		ContextoTipo: e.ContextoTipo, CodigoAcademia: e.CodigoAcademia.String, ModoSemCredenciais: e.Modo,
		ImpostoCodigo: e.Imposto, MotivoIsencao: e.Motivo.String, GrupoArtigo: e.Grupo,
		CredenciaisConfiguradas: e.DistCif.Valid && e.ComCif.Valid, CredenciaisValidas: e.credenciaisValidas(),
		Ambiente: e.Ambiente.String, ChaveDistribuidor: mascara(e.DistFim.String), ChaveComerciante: mascara(e.ComFim.String),
		NumeroEstabelecimento: e.Estabelecimento, IDUtilizador: e.IDUtilizador, AtualizadoEm: &t,
	}
}

// ObterEmissor devolve a configuração pública (sem segredos) do emissor.
func (s *Servico) ObterEmissor(ctx context.Context, esc Escopo) (Emissor, error) {
	if !esc.Valido() {
		return Emissor{}, ErrNaoEncontrado
	}
	r, err := s.carregarEmissor(ctx, esc)
	if err != nil {
		return Emissor{}, err
	}
	return r.visao(esc), nil
}

// credenciaisDoEmissor decifra as chaves de um emissor com credenciais válidas
// para o ambiente atual.
func (s *Servico) credenciaisDoEmissor(e *emissorRow) (CredenciaisUlemo, error) {
	if !e.credenciaisValidas() {
		return CredenciaisUlemo{}, ErrSemCredenciais
	}
	dist, err := sysconfig.Decifrar(chaveCifra("distribuidor", e.ID), e.DistCif.String)
	if err != nil {
		return CredenciaisUlemo{}, fmt.Errorf("credenciais Ulemo ilegíveis: %w", err)
	}
	com, err := sysconfig.Decifrar(chaveCifra("comerciante", e.ID), e.ComCif.String)
	if err != nil {
		return CredenciaisUlemo{}, fmt.Errorf("credenciais Ulemo ilegíveis: %w", err)
	}
	return CredenciaisUlemo{Distribuidor: dist, Comerciante: com, Ambiente: e.Ambiente.String}, nil
}

// chaveCifra amarra o texto cifrado ao emissor e ao campo: copiado para outra
// linha ou outro campo, não decifra.
func chaveCifra(campo string, id uuid.UUID) string { return "facturacao:" + campo + ":" + id.String() }

func (s *Servico) academiaUUID(ctx context.Context, codigo string) (string, error) {
	if codigo == "" {
		return "", nil
	}
	var id string
	err := s.dbx().QueryRowContext(ctx, `SELECT id::text FROM projection_academias WHERE codigo_academia = $1`, codigo).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// SalvarConfiguracao altera o modo sem credenciais e as regras fiscais.
func (s *Servico) SalvarConfiguracao(ctx context.Context, esc Escopo, in ConfigInput, audit db.AuditContext, ator *db.AtorAuditoria) (Emissor, error) {
	if !esc.Valido() {
		return Emissor{}, ErrNaoEncontrado
	}
	in.ModoSemCredenciais = strings.ToLower(strings.TrimSpace(in.ModoSemCredenciais))
	in.ImpostoCodigo = strings.ToUpper(strings.TrimSpace(in.ImpostoCodigo))
	in.MotivoIsencao = strings.ToUpper(strings.TrimSpace(in.MotivoIsencao))
	in.GrupoArtigo = strings.ToUpper(strings.TrimSpace(in.GrupoArtigo))
	if in.ModoSemCredenciais != ModoManual && in.ModoSemCredenciais != ModoAutomatico {
		return Emissor{}, fmt.Errorf("%w: modo_sem_credenciais deve ser manual ou automatico", ErrConfiguracaoInvalida)
	}
	fiscal := Fiscal{Imposto: in.ImpostoCodigo, MotivoIsencao: in.MotivoIsencao, Grupo: in.GrupoArtigo}
	if err := fiscal.Validar(); err != nil {
		return Emissor{}, err
	}
	academiaID, err := s.academiaUUID(ctx, esc.Codigo)
	if err != nil {
		return Emissor{}, err
	}
	var motivo any
	if fiscal.MotivoIsencao != "" {
		motivo = fiscal.MotivoIsencao
	}
	err = s.client.ComAuditoriaComAtor(ctx, audit, ator, func(tx *sqlx.Tx, aud *db.Auditor) error {
		antes, err := carregarEmissorTx(ctx, tx, esc)
		if err != nil {
			return err
		}
		id := uuid.New()
		if antes != nil {
			id = antes.ID
		}
		var codigo any
		if esc.Codigo != "" {
			codigo = esc.Codigo
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO facturacao_emissores (id, contexto_tipo, codigo_academia, modo_sem_credenciais, imposto_codigo, motivo_isencao, grupo_artigo)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (contexto_tipo, (COALESCE(codigo_academia, ''))) DO UPDATE
			   SET modo_sem_credenciais = EXCLUDED.modo_sem_credenciais, imposto_codigo = EXCLUDED.imposto_codigo,
			       motivo_isencao = EXCLUDED.motivo_isencao, grupo_artigo = EXCLUDED.grupo_artigo, atualizado_em = CURRENT_TIMESTAMP`,
			id, esc.Tipo, codigo, in.ModoSemCredenciais, fiscal.Imposto, motivo, fiscal.Grupo); err != nil {
			return err
		}
		var a any
		if antes != nil {
			a = configAuditada(antes.Modo, antes.Imposto, antes.Motivo.String, antes.Grupo)
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeEmissor, EntidadeID: id.String(), AcademiaID: academiaID,
			Acao: "FacturacaoConfiguracaoAlterada", Antes: a,
			Depois: configAuditada(in.ModoSemCredenciais, fiscal.Imposto, fiscal.MotivoIsencao, fiscal.Grupo),
		})
	})
	if err != nil {
		return Emissor{}, err
	}
	if in.ModoSemCredenciais == ModoAutomatico {
		s.liberarSemCredenciais(ctx, esc)
	}
	return s.ObterEmissor(ctx, esc)
}

func configAuditada(modo, imposto, motivo, grupo string) map[string]any {
	return map[string]any{"modo_sem_credenciais": modo, "imposto_codigo": imposto, "motivo_isencao": motivo, "grupo_artigo": grupo}
}

func carregarEmissorTx(ctx context.Context, tx *sqlx.Tx, esc Escopo) (*emissorRow, error) {
	var r emissorRow
	err := tx.GetContext(ctx, &r, `SELECT `+colunasEmissor+` FROM facturacao_emissores
		WHERE contexto_tipo = $1 AND COALESCE(codigo_academia, '') = $2 FOR UPDATE`, esc.Tipo, esc.Codigo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

var (
	reChaveUlemo      = regexp.MustCompile(`^[A-Za-z0-9._\-]{8,200}$`)
	reEstabelecimento = regexp.MustCompile(`^[A-Za-z0-9_\-]{1,30}$`)
)

// SalvarCredenciais valida as chaves no próprio Ulemo e guarda-as cifradas.
func (s *Servico) SalvarCredenciais(ctx context.Context, esc Escopo, in CredenciaisInput, audit db.AuditContext, ator *db.AtorAuditoria) (Emissor, error) {
	if !esc.Valido() {
		return Emissor{}, ErrNaoEncontrado
	}
	in.ChaveDistribuidor = strings.TrimSpace(in.ChaveDistribuidor)
	in.ChaveComerciante = strings.TrimSpace(in.ChaveComerciante)
	in.NumeroEstabelecimento = strings.TrimSpace(in.NumeroEstabelecimento)
	if in.NumeroEstabelecimento == "" {
		in.NumeroEstabelecimento = "SEDE"
	}
	if !reChaveUlemo.MatchString(in.ChaveDistribuidor) || !reChaveUlemo.MatchString(in.ChaveComerciante) {
		return Emissor{}, fmt.Errorf("%w: as chaves Ulemo têm de ter entre 8 e 200 caracteres, sem espaços", ErrConfiguracaoInvalida)
	}
	if !reEstabelecimento.MatchString(in.NumeroEstabelecimento) {
		return Emissor{}, fmt.Errorf("%w: numero_estabelecimento inválido", ErrConfiguracaoInvalida)
	}
	if in.IDUtilizador < 0 {
		return Emissor{}, fmt.Errorf("%w: id_utilizador inválido", ErrConfiguracaoInvalida)
	}
	ambiente := AmbienteAtual()
	// Prova de vida: uma consulta de leitura confirma chaves e posto no Ulemo
	// antes de guardar qualquer coisa.
	if _, err := s.ulemo.Listar(ctx, CredenciaisUlemo{Distribuidor: in.ChaveDistribuidor, Comerciante: in.ChaveComerciante, Ambiente: ambiente}, in.NumeroEstabelecimento, 0); err != nil {
		var eu *ErroUlemo
		if errors.As(err, &eu) && (eu.Configuracao || eu.Validacao) {
			return Emissor{}, fmt.Errorf("%w: %s", ErrCredenciaisInvalidas, eu.Mensagem)
		}
		return Emissor{}, ErrUlemoIndisponivel
	}
	academiaID, err := s.academiaUUID(ctx, esc.Codigo)
	if err != nil {
		return Emissor{}, err
	}
	var modo string
	err = s.client.ComAuditoriaComAtor(ctx, audit, ator, func(tx *sqlx.Tx, aud *db.Auditor) error {
		atual, err := carregarEmissorTx(ctx, tx, esc)
		if err != nil {
			return err
		}
		id := uuid.New()
		f := FiscalPadrao(esc.Tipo)
		modo = ModoManual
		if atual != nil {
			id, f, modo = atual.ID, atual.fiscal(), atual.Modo
		}
		dist, err := sysconfig.Cifrar(chaveCifra("distribuidor", id), in.ChaveDistribuidor)
		if err != nil {
			return err
		}
		com, err := sysconfig.Cifrar(chaveCifra("comerciante", id), in.ChaveComerciante)
		if err != nil {
			return err
		}
		var codigo, motivo any
		if esc.Codigo != "" {
			codigo = esc.Codigo
		}
		if f.MotivoIsencao != "" {
			motivo = f.MotivoIsencao
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO facturacao_emissores (id, contexto_tipo, codigo_academia, modo_sem_credenciais, imposto_codigo, motivo_isencao, grupo_artigo,
				ambiente, chave_distribuidor_cif, chave_comerciante_cif, chave_distribuidor_fim, chave_comerciante_fim, numero_estabelecimento, id_utilizador)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			ON CONFLICT (contexto_tipo, (COALESCE(codigo_academia, ''))) DO UPDATE
			   SET ambiente = EXCLUDED.ambiente, chave_distribuidor_cif = EXCLUDED.chave_distribuidor_cif,
			       chave_comerciante_cif = EXCLUDED.chave_comerciante_cif, chave_distribuidor_fim = EXCLUDED.chave_distribuidor_fim,
			       chave_comerciante_fim = EXCLUDED.chave_comerciante_fim, numero_estabelecimento = EXCLUDED.numero_estabelecimento,
			       id_utilizador = EXCLUDED.id_utilizador, atualizado_em = CURRENT_TIMESTAMP`,
			id, esc.Tipo, codigo, modo, f.Imposto, motivo, f.Grupo, ambiente, dist, com,
			fimDe(in.ChaveDistribuidor), fimDe(in.ChaveComerciante), in.NumeroEstabelecimento, in.IDUtilizador); err != nil {
			return err
		}
		var antes any
		acao := "FacturacaoCredenciaisConfiguradas"
		if atual != nil && atual.DistCif.Valid {
			acao = "FacturacaoCredenciaisSubstituidas"
			antes = map[string]any{"chave_distribuidor_fim": atual.DistFim.String, "chave_comerciante_fim": atual.ComFim.String, "numero_estabelecimento": atual.Estabelecimento}
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeEmissor, EntidadeID: id.String(), AcademiaID: academiaID, Acao: acao, Antes: antes,
			Depois: map[string]any{"chave_distribuidor_fim": fimDe(in.ChaveDistribuidor), "chave_comerciante_fim": fimDe(in.ChaveComerciante),
				"numero_estabelecimento": in.NumeroEstabelecimento, "ambiente": ambiente},
		})
	})
	if err != nil {
		return Emissor{}, err
	}
	if modo == ModoAutomatico {
		s.liberarSemCredenciais(ctx, esc)
	}
	return s.ObterEmissor(ctx, esc)
}

// RemoverCredenciais apaga as chaves (o histórico de documentos fica).
func (s *Servico) RemoverCredenciais(ctx context.Context, esc Escopo, audit db.AuditContext, ator *db.AtorAuditoria) (Emissor, error) {
	if !esc.Valido() {
		return Emissor{}, ErrNaoEncontrado
	}
	academiaID, err := s.academiaUUID(ctx, esc.Codigo)
	if err != nil {
		return Emissor{}, err
	}
	err = s.client.ComAuditoriaComAtor(ctx, audit, ator, func(tx *sqlx.Tx, aud *db.Auditor) error {
		atual, err := carregarEmissorTx(ctx, tx, esc)
		if err != nil {
			return err
		}
		if atual == nil || !atual.DistCif.Valid {
			return ErrNaoEncontrado
		}
		if _, err := tx.ExecContext(ctx, `UPDATE facturacao_emissores SET ambiente = NULL, chave_distribuidor_cif = NULL, chave_comerciante_cif = NULL,
			chave_distribuidor_fim = NULL, chave_comerciante_fim = NULL, atualizado_em = CURRENT_TIMESTAMP WHERE id = $1`, atual.ID); err != nil {
			return err
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeEmissor, EntidadeID: atual.ID.String(), AcademiaID: academiaID, Acao: "FacturacaoCredenciaisRemovidas",
			Antes: map[string]any{"chave_distribuidor_fim": atual.DistFim.String, "chave_comerciante_fim": atual.ComFim.String},
		})
	})
	if err != nil {
		return Emissor{}, err
	}
	return s.ObterEmissor(ctx, esc)
}

// liberarSemCredenciais passa para "pendente" os documentos de pagamento que
// esperavam credenciais e os agenda. Só vale com credenciais válidas e modo
// automático (o chamador confere o modo).
func (s *Servico) liberarSemCredenciais(ctx context.Context, esc Escopo) {
	e, err := s.carregarEmissor(ctx, esc)
	if err != nil || !e.credenciaisValidas() || e.Modo != ModoAutomatico {
		return
	}
	rows, err := s.dbx().QueryxContext(ctx, `UPDATE facturacao_documentos SET estado = 'pendente', proxima_tentativa = CURRENT_TIMESTAMP, atualizado_em = CURRENT_TIMESTAMP
		WHERE estado = 'sem_credenciais' AND origem = 'pagamento' AND emissor_tipo = $1
		  AND ($1 = 'spuri' OR codigo_academia = $2) RETURNING id`, esc.Tipo, esc.Codigo)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			s.agendar(TarefaEmitir, id, s.agora())
		}
	}
}

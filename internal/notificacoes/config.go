package notificacoes

// Configuração de SMS por academia (Parte 21). Cada evento NASCE DESLIGADO; o
// SMS Academia só sai com o módulo Comunicação ativo, dentro do teto diário e do
// limite por destinatário, e consumindo a cota (Parte 23). Sem cota não há SMS:
// fica o e-mail, que o Spuri paga.

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/modulos"
	"spuri/internal/services"
	"spuri/internal/utils"
)

const (
	DestinatarioEstudante   = "estudante"
	DestinatarioEncarregado = "encarregado"
	ModoImediato            = "imediato"
	ModoResumo              = "resumo"

	TetoDiarioPadrao            = 500
	LimitePorDestinatarioPadrao = 3
	tetoDiarioMaximo            = 100000
	limitePorDestinatarioMaximo = 20

	MotivoSemCota = "sem_cota_sms"
	// MotivoSemSaldo: o Spuri não tem saldo no provedor.
	MotivoSemSaldo = "sem_saldo_sms"
)

// CotaSMS consome a cota de SMS da academia na transação do envio (Parte 23).
type CotaSMS interface {
	Consumir(ctx context.Context, tx *sqlx.Tx, codigoAcademia string, ref string) (bool, error)
}

// Cota é a cota em uso (os testes trocam-na).
var Cota CotaSMS = cotaPadrao{}

// ConfigEvento é a configuração de um evento numa academia.
type ConfigEvento struct {
	Evento        Evento `json:"evento"`
	Nome          string `json:"nome"`
	PermiteResumo bool   `json:"permite_resumo"`
	Ativo         bool   `json:"ativo"`
	Destinatario  string `json:"destinatario"`
	Modo          string `json:"modo"`
}

// ConfigAcademia é a configuração completa.
type ConfigAcademia struct {
	Eventos               []ConfigEvento `json:"eventos"`
	TetoDiario            int            `json:"teto_diario"`
	LimitePorDestinatario int            `json:"limite_por_destinatario"`
}

// ErrConfigInvalida marca os erros causados pela entrada.
var ErrConfigInvalida = errors.New("configuração de notificações inválida")

// DestinatariosPermitidos: no escolar escolhe-se; no superior só o estudante.
func DestinatariosPermitidos(escolar bool) []string {
	if escolar {
		return []string{DestinatarioEncarregado, DestinatarioEstudante}
	}
	return []string{DestinatarioEstudante}
}

// LerConfig devolve todos os eventos configuráveis, com o que a academia gravou.
func LerConfig(ctx context.Context, q sqlx.QueryerContext, academiaID uuid.UUID, escolar bool) (ConfigAcademia, error) {
	cfg := ConfigAcademia{TetoDiario: TetoDiarioPadrao, LimitePorDestinatario: LimitePorDestinatarioPadrao}
	var gravados []struct {
		Evento       int    `db:"evento"`
		Ativo        bool   `db:"ativo"`
		Destinatario string `db:"destinatario"`
		Modo         string `db:"modo"`
	}
	if err := sqlx.SelectContext(ctx, q, &gravados, `SELECT evento, ativo, destinatario, modo
		FROM notificacoes_config_academia WHERE academia_id = $1`, academiaID); err != nil {
		return cfg, err
	}
	var limites []struct {
		Teto    int `db:"teto_diario"`
		Destino int `db:"limite_por_destinatario"`
	}
	if err := sqlx.SelectContext(ctx, q, &limites, `SELECT teto_diario, limite_por_destinatario
		FROM notificacoes_limites_academia WHERE academia_id = $1`, academiaID); err != nil {
		return cfg, err
	}
	if len(limites) == 1 {
		cfg.TetoDiario, cfg.LimitePorDestinatario = limites[0].Teto, limites[0].Destino
	}
	padrao := DestinatariosPermitidos(escolar)[0]
	for _, e := range EventosConfiguraveis {
		c := ConfigEvento{Evento: e.Evento, Nome: e.Nome, PermiteResumo: e.PermiteResumo, Destinatario: padrao, Modo: ModoImediato}
		for _, g := range gravados {
			if Evento(g.Evento) == e.Evento {
				c.Ativo, c.Destinatario, c.Modo = g.Ativo, g.Destinatario, g.Modo
			}
		}
		if !escolar {
			c.Destinatario = DestinatarioEstudante
		}
		cfg.Eventos = append(cfg.Eventos, c)
	}
	return cfg, nil
}

// ValidarConfig confere o que a academia quer gravar.
func ValidarConfig(cfg ConfigAcademia, escolar bool) error {
	falha := func(format string, a ...any) error {
		return fmt.Errorf("%w: "+format, append([]any{ErrConfigInvalida}, a...)...)
	}
	if cfg.TetoDiario < 1 || cfg.TetoDiario > tetoDiarioMaximo {
		return falha("teto_diario deve estar entre 1 e %d", tetoDiarioMaximo)
	}
	if cfg.LimitePorDestinatario < 1 || cfg.LimitePorDestinatario > limitePorDestinatarioMaximo {
		return falha("limite_por_destinatario deve estar entre 1 e %d", limitePorDestinatarioMaximo)
	}
	vistos := map[Evento]bool{}
	for _, c := range cfg.Eventos {
		e, ok := eventoConfiguravel(c.Evento)
		if !ok {
			return falha("o evento %d não é configurável", c.Evento)
		}
		if vistos[c.Evento] {
			return falha("o evento %d está repetido", c.Evento)
		}
		vistos[c.Evento] = true
		permitido := false
		for _, d := range DestinatariosPermitidos(escolar) {
			permitido = permitido || d == c.Destinatario
		}
		if !permitido {
			return falha("destinatário não permitido no evento %d", c.Evento)
		}
		if c.Modo != ModoImediato && !(c.Modo == ModoResumo && e.PermiteResumo) {
			return falha("modo não permitido no evento %d", c.Evento)
		}
	}
	return nil
}

// GravarConfig substitui a configuração, na transação da auditoria.
func GravarConfig(ctx context.Context, tx *sqlx.Tx, academiaID uuid.UUID, cfg ConfigAcademia) error {
	for _, c := range cfg.Eventos {
		if _, err := tx.ExecContext(ctx, `INSERT INTO notificacoes_config_academia (academia_id, evento, ativo, destinatario, modo)
			VALUES ($1,$2,$3,$4,$5) ON CONFLICT (academia_id, evento) DO UPDATE
			SET ativo = $3, destinatario = $4, modo = $5, updated_at = now()`,
			academiaID, int(c.Evento), c.Ativo, c.Destinatario, c.Modo); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO notificacoes_limites_academia (academia_id, teto_diario, limite_por_destinatario)
		VALUES ($1,$2,$3) ON CONFLICT (academia_id) DO UPDATE SET teto_diario = $2, limite_por_destinatario = $3, updated_at = now()`,
		academiaID, cfg.TetoDiario, cfg.LimitePorDestinatario)
	return err
}

// despacharSMSAcademia aplica, sob trava da academia, o teto, o limite por
// destinatário e a cota; o que não pode sair fica no histórico com o motivo.
func despacharSMSAcademia(ctx context.Context, tx *sqlx.Tx, m Mensagem) error {
	m.Pagador = PagadorAcademia
	if err := validar(&m); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "sms-academia|"+m.CodigoAcademia); err != nil {
		return err
	}
	// Repetir a mesma ocorrência não consome a cota outra vez.
	chave := Chave(m.Evento, m.Canal, m.Destinatario, m.Ocorrencia)
	var repetida bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM projection_mensagens_comunicacao WHERE chave_idempotencia = $1)`, chave).Scan(&repetida); err != nil || repetida {
		return err
	}
	teto, porDestino := TetoDiarioPadrao, LimitePorDestinatarioPadrao
	var limites []struct {
		Teto    int `db:"teto_diario"`
		Destino int `db:"limite_por_destinatario"`
	}
	if err := tx.SelectContext(ctx, &limites, `SELECT l.teto_diario, l.limite_por_destinatario FROM notificacoes_limites_academia l
		JOIN projection_academias a ON a.id = l.academia_id WHERE a.codigo_academia = $1`, m.CodigoAcademia); err != nil {
		return err
	}
	if len(limites) == 1 {
		teto, porDestino = limites[0].Teto, limites[0].Destino
	}
	hoje := time.Now().In(fusoLuanda)
	inicio := time.Date(hoje.Year(), hoje.Month(), hoje.Day(), 0, 0, 0, 0, fusoLuanda)
	var total, destino int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE destinatario = $3)
		FROM projection_mensagens_comunicacao
		WHERE codigo_academia = $1 AND pagador = 'academia' AND canal = 'sms' AND evento IS NOT NULL
		  AND status IN ('pendente','enviando','enviada') AND created_at >= $2`,
		m.CodigoAcademia, inicio, m.Destinatario).Scan(&total, &destino); err != nil {
		return err
	}
	recusar := func(motivo string) error {
		_, _, err := inserir(ctx, tx, linha{m: m, status: StatusNaoEnviada, motivo: motivo})
		return err
	}
	switch {
	case total >= teto:
		return recusar(MotivoTetoDiario)
	case destino >= porDestino:
		return recusar(MotivoLimiteDestino)
	case Cota == nil:
		return recusar(MotivoSemCota)
	}
	ok, err := Cota.Consumir(ctx, tx, m.CodigoAcademia, chave)
	if err != nil {
		return err
	}
	if !ok {
		return recusar(MotivoSemCota)
	}
	return enfileirar(ctx, tx, m)
}

// EventoAcademico é um facto académico ou financeiro de um estudante (Partes 24
// e 25).
type EventoAcademico struct {
	Evento         Evento
	AcademiaID     uuid.UUID
	CodigoAcademia string
	EstudanteID    uuid.UUID
	Assunto        string
	TextoEmail     string
	TextoSMS       string // vazio = sem SMS
	LinhaResumo    string // vai para o resumo em vez de um e-mail próprio
	Ocorrencia     string // id estável do facto (ex.: id do evento)
}

// NotificarAcademico envia o e-mail (ao contacto da regra única, só se
// verificado) e, se a academia ligou o evento, o SMS Academia.
func (s *Servico) NotificarAcademico(ctx context.Context, ev EventoAcademico) error {
	tx, err := s.dbx().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.notificarEstudante(ctx, tx, ev); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.Acordar()
	return nil
}

func (s *Servico) notificarEstudante(ctx context.Context, tx *sqlx.Tx, ev EventoAcademico) error {
	if ev.Evento < EvNotasRegistradas {
		return fmt.Errorf("notificacoes: evento académico desconhecido %d", ev.Evento)
	}
	if ev.Ocorrencia == "" {
		return errors.New("notificacoes: o evento académico exige a ocorrência")
	}
	contato, err := services.ResolverContatoDoEstudante(tx, ev.EstudanteID)
	if services.SemContato(err) {
		return nil
	}
	if err != nil {
		return err
	}
	// O recibo do pagamento (evento 30) é enviado pela Facturação (Parte 12).
	if ev.Evento != EvPagamentoConfirmado && contato.Email != nil && contato.EmailVerificado {
		if ev.LinhaResumo != "" {
			err = adicionarAoResumo(ctx, tx, ItemResumo{Evento: ev.Evento, Canal: CanalEmail, Destinatario: *contato.Email,
				Nome: contato.Nome, Linha: ev.LinhaResumo, CodigoAcademia: ev.CodigoAcademia, Ocorrencia: ev.Ocorrencia}, time.Now())
		} else {
			err = enfileirar(ctx, tx, Mensagem{Evento: ev.Evento, Canal: CanalEmail, Destinatario: *contato.Email,
				Nome: contato.Nome, Assunto: ev.Assunto, Texto: ev.TextoEmail, CodigoAcademia: ev.CodigoAcademia, Ocorrencia: ev.Ocorrencia})
		}
		if err != nil {
			return err
		}
	}
	// Só os eventos configuráveis têm SMS Academia; notas e faltas nunca.
	if _, ok := eventoConfiguravel(ev.Evento); !ok || ev.TextoSMS == "" {
		return nil
	}
	escolar := contato.Origem == services.OrigemContatoEncarregado
	cfg, err := LerConfig(ctx, tx, ev.AcademiaID, escolar)
	if err != nil {
		return err
	}
	var c ConfigEvento
	for _, x := range cfg.Eventos {
		if x.Evento == ev.Evento {
			c = x
		}
	}
	if !c.Ativo {
		return nil
	}
	// Quem já comprou e ficou sem cota segue até ao despacho, para o histórico
	// registar "não enviada"; quem nunca teve o módulo não gera nada.
	estado, err := modulos.ParaCliente(s.client).Estado(ctx, ev.CodigoAcademia, modulos.Comunicacao)
	if err != nil || (!estado.Ativo && estado.Situacao != modulos.SituacaoConsulta) {
		return err
	}
	telefone := contato.Telefone
	if escolar && c.Destinatario == DestinatarioEstudante {
		// O telefone do estudante é opcional no escolar; sem ele fica o do encarregado.
		var proprio string
		if err := tx.GetContext(ctx, &proprio, `SELECT COALESCE((SELECT telefone FROM estudante_cadastro WHERE estudante_id = $1), '')`, ev.EstudanteID); err != nil {
			return err
		}
		if n, err := utils.NormalizarTelefoneNacional(proprio); err == nil {
			telefone = n
		}
	}
	if telefone == "" {
		return nil
	}
	return despacharSMSAcademia(ctx, tx, Mensagem{Evento: ev.Evento, Canal: CanalSMS, Destinatario: telefone, Nome: contato.Nome,
		Assunto: ev.Assunto, Texto: ev.TextoSMS, CodigoAcademia: ev.CodigoAcademia, Ocorrencia: ev.Ocorrencia})
}

package notificacoes

// Disparo pós-commit com chave de idempotência e fila (Parte 21).
//
//   - Quem altera o estado chama Enfileirar DEPOIS do commit. Não há Projection:
//     reconstruir o ledger nunca reenvia nada.
//   - A chave é evento + canal + destinatário + ocorrência.
//   - O corpo fica CIFRADO só enquanto está na fila e é apagado no fim; o
//     histórico guarda o assunto, nunca o corpo de mensagens do sistema.
//   - Sem polling (NeonDB): o laço dorme até ser acordado ou até à próxima data.
//   - "Nunca duas vezes": uma mensagem reivindicada e interrompida é dada como
//     falhada, nunca reenviada.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/services"
)

const (
	CanalSMS   = "sms"
	CanalEmail = "email"

	PagadorSpuri    = "spuri"
	PagadorAcademia = "academia"

	StatusPendente   = "pendente"
	StatusEnviando   = "enviando"
	StatusEnviada    = "enviada"
	StatusFalhou     = "falhou"
	StatusNaoEnviada = "nao_enviada"

	MotivoCanalIndisponivel = "canal_indisponivel"
	MotivoAmbiente          = "ambiente_nao_producao"
	MotivoTetoDiario        = "teto_diario"
	MotivoLimiteDestino     = "limite_por_destinatario"
	MotivoInterrompido      = "envio_interrompido_nao_repetido"

	maxTentativasEmail = 3
)

// ErrSMSForaDaLista: SMS do Spuri para um evento que não está na lista fechada.
var ErrSMSForaDaLista = errors.New("notificacoes: o Spuri não paga SMS para este evento")

// Mensagem é um pedido de notificação.
type Mensagem struct {
	Evento         Evento
	Canal          string
	Destinatario   string // e-mail ou telefone nacional (9XXXXXXXX)
	Nome           string
	Assunto        string
	Texto          string
	UsuarioID      uuid.UUID
	UsuarioTipo    string
	CodigoAcademia string // só quando a mensagem é visível à academia
	Pagador        string // vazio = spuri
	Ocorrencia     string // identifica o facto; vazio = gerada agora
	BotaoRotulo    string // só e-mail: botão para uma página do painel
	BotaoURL       string
}

type corpo struct {
	Nome    string `json:"n"`
	Assunto string `json:"a"`
	Texto   string `json:"t"`
	Botao   string `json:"br,omitempty"`
	URL     string `json:"bu,omitempty"`
}

func corpoDe(m Mensagem) corpo {
	return corpo{m.Nome, m.Assunto, m.Texto, m.BotaoRotulo, m.BotaoURL}
}

// Servico é o núcleo; um por cliente de banco.
type Servico struct {
	client  *db.Client
	acordar chan struct{}
}

var servicos sync.Map

// Para devolve o serviço do cliente de banco.
func Para(client *db.Client) *Servico {
	v, _ := servicos.LoadOrStore(client, &Servico{client: client, acordar: make(chan struct{}, 1)})
	return v.(*Servico)
}

func (s *Servico) dbx() *sqlx.DB { return s.client.DB() }

// Acordar faz o laço reavaliar a fila.
func (s *Servico) Acordar() {
	select {
	case s.acordar <- struct{}{}:
	default:
	}
}

// Chave calcula a chave de idempotência.
func Chave(e Evento, canal, destinatario, ocorrencia string) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%s", e, canal, strings.ToLower(destinatario), ocorrencia)))
	return hex.EncodeToString(h[:])
}

func validar(m *Mensagem) error {
	m.Destinatario = strings.TrimSpace(m.Destinatario)
	if m.Pagador == "" {
		m.Pagador = PagadorSpuri
	}
	if m.Ocorrencia == "" {
		m.Ocorrencia = uuid.NewString()
	}
	if m.Canal != CanalSMS && m.Canal != CanalEmail {
		return fmt.Errorf("notificacoes: canal inválido %q", m.Canal)
	}
	if m.Destinatario == "" {
		return errors.New("notificacoes: destinatário vazio")
	}
	if m.Canal == CanalSMS {
		if m.Pagador == PagadorSpuri && !PermiteSMSSpuri(m.Evento) {
			return ErrSMSForaDaLista
		}
		m.Texto = TextoSMS(m.Texto)
	}
	return nil
}

// linha descreve a linha do histórico a inserir.
type linha struct {
	m              Mensagem
	status, motivo string
	cifrado        any
}

func inserir(ctx context.Context, ext sqlx.ExtContext, l linha) (uuid.UUID, bool, error) {
	m := l.m
	id := uuid.New()
	conteudo := m.Assunto
	if m.Pagador == PagadorAcademia && m.Canal == CanalSMS {
		conteudo = m.Texto // texto académico, sem segredos: a academia vê o que pagou
	}
	if conteudo == "" {
		conteudo = "Mensagem do sistema"
	}
	detalhes := `[]`
	if l.motivo != "" {
		b, _ := json.Marshal([]Tentativa{{ErroCodigo: l.motivo}})
		detalhes = string(b)
	}
	var usuarioID, academia, assunto any
	if m.UsuarioID != uuid.Nil {
		usuarioID = m.UsuarioID
	}
	if m.CodigoAcademia != "" {
		academia = m.CodigoAcademia
	}
	if m.Assunto != "" {
		assunto = m.Assunto
	}
	res, err := ext.ExecContext(ctx, `
		INSERT INTO projection_mensagens_comunicacao
		       (id, canal, evento, destinatario, assunto, conteudo, conteudo_cifrado, status, detalhes_tentativas,
		        enviado_por, enviado_por_tipo, codigo_academia, usuario_id, usuario_tipo, pagador,
		        chave_idempotencia, proxima_tentativa_em, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb,$10,'sistema',$11,$12,$13,$14,$15,now(),now(),now())
		ON CONFLICT (chave_idempotencia) DO NOTHING`,
		id, m.Canal, int(m.Evento), m.Destinatario, assunto, conteudo, l.cifrado, l.status, detalhes,
		uuid.Nil, academia, usuarioID, nuloSeVazio(m.UsuarioTipo), m.Pagador,
		Chave(m.Evento, m.Canal, m.Destinatario, m.Ocorrencia))
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("notificacoes: registar: %w", err)
	}
	n, _ := res.RowsAffected()
	return id, n == 1, nil
}

func nuloSeVazio(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func cifrar(m Mensagem) (string, error) {
	b, err := json.Marshal(corpoDe(m))
	if err != nil {
		return "", err
	}
	return services.EncryptComunicacaoSegredo(string(b))
}

func enfileirar(ctx context.Context, ext sqlx.ExtContext, m Mensagem) error {
	if err := validar(&m); err != nil {
		return err
	}
	c, err := cifrar(m)
	if err != nil {
		return err
	}
	_, _, err = inserir(ctx, ext, linha{m: m, status: StatusPendente, cifrado: c})
	return err
}

// Enfileirar grava as mensagens na fila. Repetir a mesma ocorrência não duplica.
func (s *Servico) Enfileirar(ctx context.Context, msgs ...Mensagem) error {
	var erros []error
	for _, m := range msgs {
		if err := enfileirar(ctx, s.dbx(), m); err != nil {
			erros = append(erros, err)
		}
	}
	s.Acordar()
	return errors.Join(erros...)
}

// EnviarAgora envia dentro do pedido (códigos que o utilizador está à espera) e
// regista no histórico SEM o corpo: o código nunca é persistido.
func (s *Servico) EnviarAgora(ctx context.Context, m Mensagem) error {
	if err := validar(&m); err != nil {
		return err
	}
	id, novo, err := inserir(ctx, s.dbx(), linha{m: m, status: StatusEnviando})
	if err != nil || !novo {
		return err
	}
	res := s.entregar(ctx, m.Canal, Pagamento{m.Pagador, m.CodigoAcademia}, m.Destinatario, corpoDe(m))
	s.concluir(ctx, id, res)
	if res.status != StatusEnviada {
		return fmt.Errorf("notificacoes: envio não realizado (%s)", res.motivo)
	}
	return nil
}

// Registrar anota no histórico um envio feito por outro caminho.
func (s *Servico) Registrar(ctx context.Context, m Mensagem, enviada bool) {
	if err := validar(&m); err != nil {
		log.Printf("[notificacoes] registo ignorado: %v", err)
		return
	}
	l := linha{m: m, status: StatusEnviada}
	if !enviada {
		l.status, l.motivo = StatusFalhou, "falha_envio"
	}
	if _, _, err := inserir(ctx, s.dbx(), l); err != nil {
		log.Printf("[notificacoes] registo falhou: %v", err)
	}
}

type resultado struct {
	status, motivo string
	repetir        bool
	sms            ResultadoSMS
}

// entregar faz o envio real por um canal.
func (s *Servico) entregar(ctx context.Context, canal string, quem Pagamento, destinatario string, c corpo) resultado {
	if canal == CanalEmail {
		err := services.EnviarEmailNotificacaoComBotao(destinatario, c.Nome, c.Assunto, c.Texto, c.Botao, c.URL)
		switch {
		case err == nil:
			return resultado{status: StatusEnviada}
		case errors.Is(err, services.ErrEmailNaoConfigurado):
			return resultado{status: StatusNaoEnviada, motivo: MotivoCanalIndisponivel}
		}
		return resultado{status: StatusFalhou, motivo: "falha_envio", repetir: services.ErroBrevoRepetivel(err)}
	}
	// Mesma convenção das credenciais: SMS real só em produção.
	if !SMSDisponivel() {
		return resultado{status: StatusNaoEnviada, motivo: MotivoAmbiente}
	}
	res, err := EnviarSMS(ctx, s.client, quem, destinatario, c.Texto)
	switch {
	case errors.Is(err, ErrSemSaldoSMS):
		// A academia não recebe detalhes da conta do Spuri no provedor.
		if quem.Pagador == PagadorAcademia {
			return resultado{status: StatusNaoEnviada, motivo: MotivoCanalIndisponivel}
		}
		return resultado{status: StatusNaoEnviada, motivo: MotivoSemSaldo}
	case err != nil || !res.Enviada():
		return resultado{status: StatusFalhou, motivo: "falha_envio", sms: res}
	}
	return resultado{status: StatusEnviada, sms: res}
}

// SMSDisponivel diz se o ambiente envia SMS (produção, ou envio de teste).
func SMSDisponivel() bool {
	return envioSMSDeTeste != nil || strings.EqualFold(strings.TrimSpace(os.Getenv("ENV")), "production")
}

func (s *Servico) concluir(ctx context.Context, id uuid.UUID, r resultado) {
	detalhes := r.sms.Detalhes
	if len(detalhes) == 0 && r.motivo != "" {
		detalhes = []Tentativa{{ErroCodigo: r.motivo}}
	}
	if detalhes == nil {
		detalhes = []Tentativa{}
	}
	b, _ := json.Marshal(detalhes)
	var (
		canal, pagador string
		codigo, chave  sql.NullString
	)
	if err := s.dbx().QueryRowContext(context.WithoutCancel(ctx), `
		UPDATE projection_mensagens_comunicacao
		   SET status = $2::varchar, detalhes_tentativas = $3::jsonb, provedor_tentado_1 = $4, provedor_tentado_2 = $5,
		       provedor_utilizado = $6, mensagem_externa_id = $7, conteudo_cifrado = NULL,
		       enviado_em = CASE WHEN $2::varchar = 'enviada' THEN now() END, updated_at = now()
		 WHERE id = $1
		 RETURNING canal, COALESCE(pagador, 'spuri'), codigo_academia, chave_idempotencia`,
		id, r.status, string(b), nuloSeVazio(r.sms.ProvedorPadrao), nuloSeVazio(r.sms.ProvedorTentado2),
		nuloSeVazio(r.sms.ProvedorUtilizado), nuloSeVazio(r.sms.ExternalID)).Scan(&canal, &pagador, &codigo, &chave); err != nil {
		log.Printf("[notificacoes] não foi possível concluir %s: %v", id, err)
		return
	}
	if canal != CanalSMS {
		return
	}
	if err := s.acertarCota(context.WithoutCancel(ctx), pagador, codigo.String, chave.String, r.status == StatusEnviada); err != nil {
		log.Printf("[notificacoes] cota de SMS não acertada em %s: %v", id, err)
	}
}

// ProcessarPendentes envia tudo o que está devido e devolve quantas tratou.
func (s *Servico) ProcessarPendentes(ctx context.Context) (int, error) {
	total := 0
	for ctx.Err() == nil {
		var (
			id                  uuid.UUID
			canal, destinatario string
			cifrado             sql.NullString
			tentativas          int
			pagador, codigo     string
		)
		err := s.dbx().QueryRowContext(ctx, `
			UPDATE projection_mensagens_comunicacao SET status = 'enviando', tentativas = tentativas + 1, updated_at = now()
			 WHERE id = (SELECT id FROM projection_mensagens_comunicacao
			              WHERE status = 'pendente' AND proxima_tentativa_em <= now()
			              ORDER BY proxima_tentativa_em FOR UPDATE SKIP LOCKED LIMIT 1)
			RETURNING id, canal, destinatario, conteudo_cifrado, tentativas, COALESCE(pagador, 'spuri'), COALESCE(codigo_academia, '')`).Scan(&id, &canal, &destinatario, &cifrado, &tentativas, &pagador, &codigo)
		if errors.Is(err, sql.ErrNoRows) {
			return total, nil
		}
		if err != nil {
			return total, fmt.Errorf("notificacoes: reivindicar: %w", err)
		}
		total++
		var c corpo
		plano, err := services.DecryptComunicacaoSegredo(cifrado.String)
		if err == nil {
			err = json.Unmarshal([]byte(plano), &c)
		}
		if err != nil {
			s.concluir(ctx, id, resultado{status: StatusFalhou, motivo: "conteudo_ilegivel"})
			continue
		}
		r := s.entregar(ctx, canal, Pagamento{pagador, codigo}, destinatario, c)
		if r.repetir && tentativas < maxTentativasEmail {
			espera := time.Duration(tentativas*tentativas) * time.Minute
			if _, err := s.dbx().ExecContext(ctx, `UPDATE projection_mensagens_comunicacao
				SET status = 'pendente', proxima_tentativa_em = now() + make_interval(secs => $2), updated_at = now() WHERE id = $1`,
				id, espera.Seconds()); err != nil {
				return total, err
			}
			continue
		}
		s.concluir(ctx, id, r)
	}
	return total, ctx.Err()
}

// recuperarInterrompidas dá como falhado o que ficou a meio: não se sabe se
// saiu, por isso não se repete.
func (s *Servico) recuperarInterrompidas(ctx context.Context) error {
	_, err := s.dbx().ExecContext(ctx, `
		UPDATE projection_mensagens_comunicacao
		   SET status = 'falhou', conteudo_cifrado = NULL, updated_at = now(), detalhes_tentativas = $1::jsonb
		 WHERE status = 'enviando' AND updated_at < now() - INTERVAL '5 minutes'`,
		`[{"provedor":"","sucesso":false,"erro_codigo":"`+MotivoInterrompido+`"}]`)
	return err
}

func (s *Servico) proximoVencimento(ctx context.Context) (time.Time, bool, error) {
	var t sql.NullTime
	err := s.dbx().QueryRowContext(ctx, `
		SELECT MIN(q) FROM (
			SELECT MIN(proxima_tentativa_em) q FROM projection_mensagens_comunicacao WHERE status = 'pendente'
			UNION ALL
			SELECT MIN(executar_em) FROM notificacoes_tarefas WHERE estado = 'pendente') x`).Scan(&t)
	return t.Time, t.Valid, err
}

// Iniciar corre o laço até ctx terminar.
func (s *Servico) Iniciar(ctx context.Context) {
	go func() {
		if err := s.recuperarInterrompidas(ctx); err != nil {
			log.Printf("[notificacoes] recuperação no arranque: %v", err)
		}
		for ctx.Err() == nil {
			_, errTarefas := s.ExecutarTarefasDevidas(ctx)
			_, errFila := s.ProcessarPendentes(ctx)
			var timer <-chan time.Time
			prox, ha, errProx := s.proximoVencimento(ctx)
			switch {
			case errTarefas != nil || errFila != nil || errProx != nil:
				log.Printf("[notificacoes] %v", errors.Join(errTarefas, errFila, errProx))
				timer = time.After(time.Minute) // espera de erro, não é polling
			case ha:
				timer = time.After(max(time.Until(prox), time.Second))
			}
			select {
			case <-ctx.Done():
			case <-s.acordar:
			case <-timer:
			}
		}
	}()
}

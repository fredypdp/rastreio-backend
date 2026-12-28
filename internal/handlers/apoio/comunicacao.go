package apoio

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"
	"spuri/internal/db"
	"spuri/internal/notificacoes"
	"spuri/internal/utils"
)

// Envio de SMS pedido dentro de um pedido HTTP (rota manual e credenciais). O
// envio ao provedor é o do núcleo (notificacoes.EnviarSMS); aqui regista-se o
// histórico em CRUD, com auditoria (Parte 21).

// AtorComunicacao identifica quem figura como remetente da mensagem.
type AtorComunicacao struct {
	ID             uuid.UUID
	Tipo           string // "admin" | "academia"
	CodigoAcademia string // obrigatório se Tipo == "academia"; vazio se "admin"
}

// MensagemEnviada é o resultado registado de um envio.
type MensagemEnviada struct {
	ID                 uuid.UUID
	Destinatario       string
	Status             string
	ProvedorUtilizado  string
	MensagemExternaID  string
	DetalhesTentativas []notificacoes.Tentativa
	CreatedAt          time.Time
}

// ErroEntradaComunicacao marca os erros causados pela entrada.
type ErroEntradaComunicacao struct{ error }

func (e ErroEntradaComunicacao) Unwrap() error { return e.error }

// ErrProvedorPadraoNaoConfigurado — nenhum provedor padrão foi definido ainda.
var ErrProvedorPadraoNaoConfigurado = notificacoes.ErrProvedorPadraoNaoConfigurado

const conteudoMensagemComunicacaoMaxLen = 1000

// EnviarSMSComunicacao envia e regista o texto tal como foi escrito. NUNCA usar
// com segredos: para isso há EnviarSMSProtegido.
func EnviarSMSComunicacao(ctx context.Context, c *gin.Context, ator AtorComunicacao, destinatario, conteudo string, audit db.AuditContext) (*MensagemEnviada, error) {
	pagador := notificacoes.PagadorSpuri
	if ator.Tipo == "academia" {
		pagador = notificacoes.PagadorAcademia
	}
	return enviarSMS(ctx, c, ator, destinatario, conteudo, "", pagador, audit)
}

// EnviarSMSProtegido envia um texto com segredo (credenciais): no histórico fica
// só historico, nunca o texto.
func EnviarSMSProtegido(ctx context.Context, c *gin.Context, ator AtorComunicacao, destinatario, conteudo, historico string, audit db.AuditContext) (*MensagemEnviada, error) {
	return enviarSMS(ctx, c, ator, destinatario, conteudo, historico, notificacoes.PagadorSpuri, audit)
}

func enviarSMS(ctx context.Context, c *gin.Context, ator AtorComunicacao, destinatarioBruto, conteudoBruto, historico, pagador string, audit db.AuditContext) (*MensagemEnviada, error) {
	destinatario, err := normalizarDestinatarioComunicacao(destinatarioBruto)
	if err != nil {
		return nil, ErroEntradaComunicacao{err}
	}
	conteudo := strings.TrimSpace(conteudoBruto)
	if conteudo == "" {
		return nil, ErroEntradaComunicacao{fmt.Errorf("conteudo é obrigatório")}
	}
	if len(conteudo) > conteudoMensagemComunicacaoMaxLen {
		return nil, ErroEntradaComunicacao{fmt.Errorf("conteudo excede o limite de %d caracteres", conteudoMensagemComunicacaoMaxLen)}
	}

	client := GetDbClient(c)
	msgID := uuid.New()
	// Parte 23: a mensagem escrita por alguém reserva a cota ANTES de sair (a
	// academia a sua, o administrador a do Spuri). As credenciais (historico)
	// nunca são bloqueadas: consomem a do Spuri depois de sair.
	dono, reservada := ator.CodigoAcademia, historico == ""
	if pagador == notificacoes.PagadorSpuri {
		dono = cotasms.DonoSpuri
	}
	segmentos := notificacoes.Segmentos(conteudo)
	if reservada {
		if err := comCota(ctx, client, func(tx *sqlx.Tx) error {
			ok, err := cotasms.Consumir(ctx, tx, dono, segmentos, msgID.String())
			if err == nil && !ok {
				return notificacoes.ErrSemCotaSMS
			}
			return err
		}); err != nil {
			return nil, err
		}
	}
	res, err := notificacoes.EnviarSMS(ctx, client, destinatario, conteudo)
	if err != nil || !res.Enviada() {
		if reservada {
			if e := comCota(context.WithoutCancel(ctx), client, func(tx *sqlx.Tx) error {
				return cotasms.Devolver(ctx, tx, dono, msgID.String())
			}); e != nil {
				log.Printf("[comunicacao] cota não devolvida (mensagem %s): %v", msgID, e)
			}
		}
	} else if !reservada {
		if e := comCota(context.WithoutCancel(ctx), client, func(tx *sqlx.Tx) error {
			return cotasms.ConsumirSemBloqueio(ctx, tx, cotasms.DonoSpuri, segmentos, msgID.String())
		}); e != nil {
			log.Printf("[comunicacao] cota do Spuri não acertada (mensagem %s): %v", msgID, e)
		}
	}
	notificacoes.Para(client).Acordar()
	if err != nil {
		return nil, err
	}

	msg := &MensagemEnviada{
		ID: msgID, Destinatario: destinatario, Status: notificacoes.StatusFalhou,
		ProvedorUtilizado: res.ProvedorUtilizado, MensagemExternaID: res.ExternalID,
		DetalhesTentativas: res.Detalhes, CreatedAt: time.Now(),
	}
	if res.Enviada() {
		msg.Status = notificacoes.StatusEnviada
	}
	guardado, assunto := conteudo, ""
	if historico != "" {
		guardado, assunto = historico, historico
	}
	detalhes, err := json.Marshal(res.Detalhes)
	if err != nil {
		return nil, err
	}
	nulo := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	err = client.ComAuditoria(context.WithoutCancel(ctx), audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO projection_mensagens_comunicacao
			       (id, canal, destinatario, assunto, conteudo, provedor_tentado_1, provedor_tentado_2, provedor_utilizado,
			        status, mensagem_externa_id, detalhes_tentativas, enviado_por, enviado_por_tipo, codigo_academia,
			        pagador, segmentos, enviado_em, created_at, updated_at)
			VALUES ($1,'sms',$2,$3,$4,$5,$6,$7,$8::varchar,$9,$10::jsonb,$11,$12,$13,$14,$15,
			        CASE WHEN $8::varchar = 'enviada' THEN now() END,$16,$16)`,
			msg.ID, destinatario, nulo(assunto), guardado, nulo(res.ProvedorPadrao), nulo(res.ProvedorTentado2),
			nulo(res.ProvedorUtilizado), msg.Status, nulo(res.ExternalID), string(detalhes), ator.ID, ator.Tipo,
			nulo(ator.CodigoAcademia), pagador, notificacoes.Segmentos(conteudo), msg.CreatedAt); err != nil {
			return fmt.Errorf("registar mensagem: %w", err)
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: "MensagemComunicacao", EntidadeID: msg.ID.String(), CodigoAcademia: ator.CodigoAcademia,
			Acao: "MensagemComunicacaoRegistrada", Depois: map[string]any{"canal": "sms", "status": msg.Status, "provedor": res.ProvedorUtilizado},
		})
	})
	if err != nil {
		return nil, err
	}
	return msg, nil
}

func comCota(ctx context.Context, client *db.Client, fn func(tx *sqlx.Tx) error) error {
	tx, err := client.DB().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// SubstituirEnvioSMSParaTeste troca o envio efetivo ao provedor de SMS. Somente
// para testes.
func SubstituirEnvioSMSParaTeste(fn func(ctx context.Context, provedor, destinatario, conteudo string) (string, error)) (restaurar func()) {
	return notificacoes.SubstituirEnvioSMSParaTeste(fn)
}

// normalizarDestinatarioComunicacao aceita o número com ou sem prefixo
// "+244"/"244"/"0" e devolve sempre os 9 dígitos nacionais.
func normalizarDestinatarioComunicacao(v string) (string, error) {
	n, err := utils.NormalizarTelefoneNacional(v)
	if err != nil {
		return "", fmt.Errorf("destinatário %s", err.Error())
	}
	return n, nil
}

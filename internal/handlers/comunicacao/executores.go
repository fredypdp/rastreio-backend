package comunicacao

// Parte 27 — o que corre na hora marcada. Cada executor trabalha dentro da
// transação que reivindicou a tarefa e só grava na fila: quem envia é a fila.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/notificacoes"
)

const (
	estadoEnviando        = "enviando"
	estadoSemDestinatario = "sem_destinatarios"
	estadoNaoEnviado      = "nao_enviado"
	estadoExpirado        = "expirado"
	estadoFalhou          = "falhou"
)

// resultadoEnvio é o desfecho de um envio marcado.
type resultadoEnvio struct {
	estado, motivo   string
	total, ignorados int
	chaves           []string
}

func (r resultadoEnvio) chavesJSON() string {
	if r.chaves == nil {
		return "[]"
	}
	b, _ := json.Marshal(r.chaves)
	return string(b)
}

// RegistrarExecutores liga os envios marcados ao executor de tarefas e repõe as
// tarefas de regras ativas que tenham ficado sem próxima execução. Chamar no
// arranque, antes de iniciar o laço.
func RegistrarExecutores(client *db.Client) {
	notificacoes.RegistrarExecutor(tipoTarefaAgendado, func(ctx context.Context, tx *sqlx.Tx, _ string, p json.RawMessage) error {
		return executarAgendado(ctx, client, tx, p)
	})
	notificacoes.RegistrarExecutor(tipoTarefaRegra, func(ctx context.Context, tx *sqlx.Tx, _ string, p json.RawMessage) error {
		return executarRegra(ctx, client, tx, p)
	})
	if err := reporTarefasDasRegras(context.Background(), client); err != nil {
		log.Printf("[comunicacao] repor regras automáticas: %v", err)
	}
}

type parametrosTarefa struct {
	ID     uuid.UUID `json:"id"`
	Versao int       `json:"versao"`
}

func academiaAtiva(ctx context.Context, tx *sqlx.Tx, codigo string) (bool, error) {
	var n int
	err := tx.GetContext(ctx, &n, `SELECT COUNT(*) FROM projection_academias WHERE codigo_academia = $1 AND status = 'ativo'`, codigo)
	return n == 1, err
}

func mensagensDe(destinos []destinatarioPrevia) []notificacoes.MensagemCampanha {
	out := make([]notificacoes.MensagemCampanha, len(destinos))
	for i, d := range destinos {
		out[i] = notificacoes.MensagemCampanha{Destinatario: d.Telefone, Texto: d.Texto, UsuarioID: d.ID, UsuarioTipo: d.Tipo}
	}
	return out
}

// enfileirarOuRecusar tenta o envio inteiro; sem cota ou acima do teto nada
// fica gravado e o desfecho é "não enviado".
func enfileirarOuRecusar(ctx context.Context, tx *sqlx.Tx, envio func() ([]string, error)) (resultadoEnvio, error) {
	if _, err := tx.ExecContext(ctx, `SAVEPOINT envio_marcado`); err != nil {
		return resultadoEnvio{}, err
	}
	chaves, err := envio()
	if errors.Is(err, notificacoes.ErrSemCotaSMS) || errors.Is(err, notificacoes.ErrTetoDiario) {
		motivo := "cota"
		if errors.Is(err, notificacoes.ErrTetoDiario) {
			motivo = "limite_diario"
		}
		_, err = tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT envio_marcado`)
		return resultadoEnvio{estado: estadoNaoEnviado, motivo: motivo}, err
	}
	if err != nil {
		return resultadoEnvio{}, err
	}
	return resultadoEnvio{estado: estadoEnviando, total: len(chaves), chaves: chaves}, nil
}

// enviarDaAcademia resolve o público agora e enfileira. "ajustar" permite à
// regra de aniversário reduzir o público. O erro de resolução vem separado.
func enviarDaAcademia(ctx context.Context, client *db.Client, tx *sqlx.Tx, codigo, envioID, texto string, p publicoSMS,
	ajustar func(resolvedor, *campanhaRequest) (bool, error)) (res resultadoEnvio, erroDePublico, err error) {
	ativa, err := academiaAtiva(ctx, tx, codigo)
	if err != nil || !ativa {
		return resultadoEnvio{estado: estadoNaoEnviado, motivo: "instituicao_inativa"}, nil, err
	}
	r := resolvedor{ctx: ctx, dbx: client.DB(), client: client, codigo: codigo}
	req := p.campanha(texto)
	if ajustar != nil {
		ha, err := ajustar(r, &req)
		if err != nil {
			return res, err, nil
		}
		if !ha {
			return resultadoEnvio{estado: estadoSemDestinatario}, nil, nil
		}
	}
	pub, err := r.resolver(req)
	if err != nil {
		return res, err, nil
	}
	if len(pub.Destinatarios) == 0 {
		return resultadoEnvio{estado: estadoSemDestinatario, ignorados: len(pub.Ignorados)}, nil, nil
	}
	mensagens := mensagensDe(pub.Destinatarios)
	res, err = enfileirarOuRecusar(ctx, tx, func() ([]string, error) {
		if _, err := notificacoes.EnfileirarCampanha(ctx, tx, codigo, envioID, mensagens); err != nil {
			return nil, err
		}
		return notificacoes.ChavesDaCampanha(codigo, envioID, mensagens), nil
	})
	res.ignorados = len(pub.Ignorados)
	return res, nil, err
}

func executarAgendado(ctx context.Context, client *db.Client, tx *sqlx.Tx, raw json.RawMessage) error {
	var p parametrosTarefa
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	var a struct {
		Codigo    string          `db:"codigo_academia"`
		Quando    time.Time       `db:"executar_em"`
		Texto     string          `db:"texto"`
		Publico   json.RawMessage `db:"publico"`
		AutorTipo string          `db:"autor_tipo"`
		AutorID   uuid.UUID       `db:"autor_id"`
	}
	err := tx.GetContext(ctx, &a, `SELECT codigo_academia, executar_em, texto, publico, autor_tipo, autor_id FROM sms_agendamentos
		WHERE id = $1 AND versao = $2 AND estado = 'agendado' FOR UPDATE`, p.ID, p.Versao)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // cancelado ou alterado
	}
	if err != nil {
		return err
	}
	var res resultadoEnvio
	if time.Since(a.Quando) > toleranciaEnvio {
		res = resultadoEnvio{estado: estadoExpirado}
		if err := avisarExpirado(ctx, client, tx, p.ID, a.AutorTipo, a.AutorID, a.Quando); err != nil {
			return err
		}
	} else {
		var publicoGuardado publicoSMS
		if err := json.Unmarshal(a.Publico, &publicoGuardado); err != nil {
			return err
		}
		envioID := fmt.Sprintf("agendado|%s|%d", p.ID, p.Versao)
		var erroDePublico error
		res, erroDePublico, err = enviarDaAcademia(ctx, client, tx, a.Codigo, envioID, a.Texto, publicoGuardado, nil)
		if err != nil {
			return err
		}
		if erroDePublico != nil {
			var entrada erroCampanha
			if !errors.As(erroDePublico, &entrada) {
				return erroDePublico // falha passageira: o executor repete
			}
			res = resultadoEnvio{estado: estadoFalhou, motivo: "publico_invalido"}
		}
	}
	// No agendamento, "não enviado" e "sem destinatários" são falhas com motivo.
	estado, motivo := res.estado, res.motivo
	switch estado {
	case estadoNaoEnviado:
		estado, motivo = estadoFalhou, estadoNaoEnviado
	case estadoSemDestinatario:
		estado, motivo = estadoFalhou, estadoSemDestinatario
	}
	_, err = tx.ExecContext(ctx, `UPDATE sms_agendamentos SET estado = $2, motivo = NULLIF($3, ''), total_sms = $4, ignorados = $5,
		chaves = $6::jsonb, atualizado_em = now() WHERE id = $1`, p.ID, estado, motivo, res.total, res.ignorados, res.chavesJSON())
	return err
}

func avisarExpirado(ctx context.Context, client *db.Client, tx *sqlx.Tx, id uuid.UUID, autorTipo string, autorID uuid.UUID, quando time.Time) error {
	conta, err := notificacoes.Para(client).CarregarConta(ctx, autorTipo, autorID)
	if err != nil {
		// Sem conta para avisar, o agendamento expira na mesma.
		log.Printf("[comunicacao] SMS agendado %s expirou sem aviso: %v", id, err)
		return nil
	}
	if conta.Email == "" || !conta.EmailVerificado {
		return nil
	}
	return notificacoes.EnfileirarNaTx(ctx, tx, notificacoes.Mensagem{
		Evento: notificacoes.EvAgendamentoExpirado, Canal: notificacoes.CanalEmail, Destinatario: conta.Email, Nome: conta.Nome,
		Assunto: "SMS agendado não enviado",
		Texto: fmt.Sprintf("O SMS agendado para %s não foi enviado: passou o prazo de envio. Se ainda for útil, agende-o outra vez.",
			quando.In(notificacoes.FusoLuanda()).Format("02/01/2006 15:04")),
		Ocorrencia: "agendado-expirado|" + id.String(),
	})
}

// linhaRegra é o que o executor precisa de uma regra.
type linhaRegra struct {
	Dono    string          `db:"dono"`
	Codigo  string          `db:"codigo_academia"`
	Gatilho string          `db:"gatilho"`
	Quando  json.RawMessage `db:"quando"`
	Texto   string          `db:"texto"`
	Publico json.RawMessage `db:"publico"`
	Proxima *time.Time      `db:"proxima_execucao"`
}

func executarRegra(ctx context.Context, client *db.Client, tx *sqlx.Tx, raw json.RawMessage) error {
	var p parametrosTarefa
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	var r linhaRegra
	err := tx.GetContext(ctx, &r, `SELECT dono, COALESCE(codigo_academia, '') AS codigo_academia, gatilho, quando, texto, publico, proxima_execucao
		FROM sms_regras WHERE id = $1 AND versao = $2 AND ativa AND apagado_em IS NULL FOR UPDATE`, p.ID, p.Versao)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // pausada, apagada ou alterada
	}
	if err != nil {
		return err
	}
	var q notificacoes.Quando
	if err := json.Unmarshal(r.Quando, &q); err != nil {
		return err
	}
	if r.Proxima == nil {
		return nil
	}
	quando := *r.Proxima
	dia := quando.In(notificacoes.FusoLuanda()).Format("2006-01-02")
	// A chave primária garante uma só execução por ocorrência.
	nova, err := tx.ExecContext(ctx, `INSERT INTO sms_regra_execucoes (regra_id, ocorrencia, estado) VALUES ($1, $2, 'enviando')
		ON CONFLICT DO NOTHING`, p.ID, dia)
	if err != nil {
		return err
	}
	if n, _ := nova.RowsAffected(); n == 1 {
		res := resultadoEnvio{estado: estadoExpirado}
		if time.Since(quando) <= toleranciaEnvio {
			if res, err = enviarRegra(ctx, client, tx, p.ID, r, quando, dia); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sms_regra_execucoes SET estado = $3, motivo = NULLIF($4, ''), total_sms = $5,
			ignorados = $6, chaves = $7::jsonb WHERE regra_id = $1 AND ocorrencia = $2`,
			p.ID, dia, res.estado, res.motivo, res.total, res.ignorados, res.chavesJSON()); err != nil {
			return err
		}
	}
	// A próxima é sempre futura: o que se perdeu não se reenvia.
	depois := time.Now()
	if quando.After(depois) {
		depois = quando
	}
	proxima, err := agendarRegra(ctx, tx, p.ID, p.Versao, r.Gatilho, q, depois)
	if err == nil && proxima == nil {
		_, err = tx.ExecContext(ctx, `UPDATE sms_regras SET ativa = FALSE WHERE id = $1`, p.ID)
	}
	return err
}

// enviarRegra resolve o público e enfileira. Uma falha a resolver o público fica
// registada na execução, para a regra não parar.
func enviarRegra(ctx context.Context, client *db.Client, tx *sqlx.Tx, id uuid.UUID, r linhaRegra, quando time.Time, dia string) (resultadoEnvio, error) {
	falhou := func(err error) (resultadoEnvio, error) {
		log.Printf("[comunicacao] regra %s: público não resolvido: %v", id, err)
		return resultadoEnvio{estado: estadoFalhou, motivo: "publico_invalido"}, nil
	}
	envioID := fmt.Sprintf("regra|%s|%s", id, dia)
	aniversario := r.Gatilho == notificacoes.GatilhoAniversario
	if r.Dono == donoAcademia {
		var p publicoSMS
		if err := json.Unmarshal(r.Publico, &p); err != nil {
			return falhou(err)
		}
		var ajustar func(resolvedor, *campanhaRequest) (bool, error)
		if aniversario {
			ajustar = func(res resolvedor, req *campanhaRequest) (bool, error) { return soQuemFazAnos(res, req, quando) }
		}
		out, erroDePublico, err := enviarDaAcademia(ctx, client, tx, r.Codigo, envioID, r.Texto, p, ajustar)
		if err == nil && erroDePublico != nil {
			return falhou(erroDePublico)
		}
		return out, err
	}
	var p publicoSpuri
	if err := json.Unmarshal(r.Publico, &p); err != nil {
		return falhou(err)
	}
	pub, err := resolverSpuri(ctx, client.DB(), p, r.Texto, aniversario, quando)
	if err != nil {
		return falhou(err)
	}
	if len(pub.Destinatarios) == 0 {
		return resultadoEnvio{estado: estadoSemDestinatario, ignorados: len(pub.Ignorados)}, nil
	}
	res, err := enfileirarOuRecusar(ctx, tx, func() ([]string, error) {
		return notificacoes.EnfileirarSpuri(ctx, tx, envioID, mensagensDe(pub.Destinatarios))
	})
	res.ignorados = len(pub.Ignorados)
	return res, err
}

// soQuemFazAnos troca os filtros pela lista dos que passam neles e fazem anos.
func soQuemFazAnos(r resolvedor, req *campanhaRequest, dia time.Time) (bool, error) {
	pessoas, err := r.pessoas(*req)
	if err != nil {
		return false, err
	}
	var nascimentos []struct {
		ID         uuid.UUID `db:"id"`
		Nascimento time.Time `db:"data_nascimento"`
	}
	if err := r.dbx.SelectContext(r.ctx, &nascimentos, `SELECT id, data_nascimento FROM projection_estudantes
		WHERE codigo_academia = $1 AND data_nascimento IS NOT NULL AND status <> 'deletado' AND deleted_at IS NULL`, r.codigo); err != nil {
		return false, err
	}
	fazAnos := map[uuid.UUID]bool{}
	for _, n := range nascimentos {
		fazAnos[n.ID] = notificacoes.FazAnos(n.Nascimento, dia)
	}
	req.Usuarios = nil
	for _, p := range pessoas {
		if p.Tipo == tipoEstudante && fazAnos[p.ID] {
			req.Usuarios = append(req.Usuarios, p.usuarioRef)
		}
	}
	return len(req.Usuarios) > 0, nil
}

// reporTarefasDasRegras marca outra vez as regras ativas que ficaram sem tarefa
// pendente (por exemplo, uma tarefa que esgotou as tentativas).
func reporTarefasDasRegras(ctx context.Context, client *db.Client) error {
	var ids []uuid.UUID
	if err := client.DB().SelectContext(ctx, &ids, `SELECT r.id FROM sms_regras r WHERE r.ativa AND r.apagado_em IS NULL
		AND NOT EXISTS (SELECT 1 FROM notificacoes_tarefas t WHERE t.estado = 'pendente' AND t.tipo = $1
			AND t.parametros->>'id' = r.id::text AND (t.parametros->>'versao')::int = r.versao)`, tipoTarefaRegra); err != nil {
		return err
	}
	for _, id := range ids {
		tx, err := client.DB().BeginTxx(ctx, nil)
		if err != nil {
			return err
		}
		var linhas []struct {
			Versao  int             `db:"versao"`
			Gatilho string          `db:"gatilho"`
			Quando  json.RawMessage `db:"quando"`
		}
		err = tx.SelectContext(ctx, &linhas, `UPDATE sms_regras SET versao = versao + 1 WHERE id = $1 AND ativa AND apagado_em IS NULL
			RETURNING versao, gatilho, quando`, id)
		if err == nil && len(linhas) == 1 {
			var q notificacoes.Quando
			if err = json.Unmarshal(linhas[0].Quando, &q); err == nil {
				_, err = agendarRegra(ctx, tx, id, linhas[0].Versao, linhas[0].Gatilho, q, time.Now())
			}
		}
		if err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

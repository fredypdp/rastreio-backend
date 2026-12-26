package notificacoes

// Resumos diário (notas) e semanal (faltas): os lançamentos juntam-se e sai uma
// única mensagem por destinatário (o plano Free do Brevo tem 300 e-mails/dia).

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/services"
)

const TipoTarefaResumo = "resumo"

var fusoLuanda = time.FixedZone("WAT", 3600)

// ItemResumo é uma linha a juntar ao próximo resumo do destinatário.
type ItemResumo struct {
	Evento         Evento
	Canal          string
	Destinatario   string
	Nome           string
	Linha          string
	CodigoAcademia string
	Pagador        string
	Ocorrencia     string
}

type paramsResumo struct {
	Evento Evento `json:"evento"`
	Canal  string `json:"canal"`
}

// JanelaResumo devolve quando sai o resumo: notas às 18h do dia; faltas à
// sexta-feira às 18h (hora de Luanda).
func JanelaResumo(e Evento, agora time.Time) time.Time {
	a := agora.In(fusoLuanda)
	t := time.Date(a.Year(), a.Month(), a.Day(), 18, 0, 0, 0, fusoLuanda)
	if !t.After(a) {
		t = t.AddDate(0, 0, 1)
	}
	if e == EvFaltas {
		for t.Weekday() != time.Friday {
			t = t.AddDate(0, 0, 1)
		}
	}
	return t
}

func adicionarAoResumo(ctx context.Context, tx *sqlx.Tx, it ItemResumo, agora time.Time) error {
	quando := JanelaResumo(it.Evento, agora)
	chave := "resumo:" + Chave(it.Evento, it.Canal, it.Destinatario, it.CodigoAcademia+"|"+quando.Format(time.RFC3339))
	if err := Agendar(ctx, tx, chave, TipoTarefaResumo, paramsResumo{it.Evento, it.Canal}, quando); err != nil {
		return err
	}
	cifrada, err := services.EncryptComunicacaoSegredo(it.Linha)
	if err != nil {
		return err
	}
	pagador := it.Pagador
	if pagador == "" {
		pagador = PagadorSpuri
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO notificacoes_resumo_itens
		(id, tarefa_chave, chave_unica, codigo_academia, destinatario, nome, linha_cifrada, pagador)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (chave_unica) DO NOTHING`,
		uuid.New(), chave, Chave(it.Evento, it.Canal, it.Destinatario, it.Ocorrencia), nuloSeVazio(it.CodigoAcademia),
		it.Destinatario, it.Nome, cifrada, pagador)
	return err
}

// AdicionarAoResumo junta uma linha ao próximo resumo.
func (s *Servico) AdicionarAoResumo(ctx context.Context, it ItemResumo) error {
	tx, err := s.dbx().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := adicionarAoResumo(ctx, tx, it, time.Now()); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.Acordar()
	return nil
}

func executarResumo(ctx context.Context, tx *sqlx.Tx, chave string, raw json.RawMessage) error {
	var p paramsResumo
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	var itens []struct {
		Codigo       *string `db:"codigo_academia"`
		Destinatario string  `db:"destinatario"`
		Nome         string  `db:"nome"`
		Linha        string  `db:"linha_cifrada"`
		Pagador      string  `db:"pagador"`
	}
	if err := tx.SelectContext(ctx, &itens, `SELECT codigo_academia, destinatario, nome, linha_cifrada, pagador
		FROM notificacoes_resumo_itens WHERE tarefa_chave = $1 ORDER BY created_at, id`, chave); err != nil {
		return err
	}
	if len(itens) == 0 {
		return nil
	}
	linhas := make([]string, 0, len(itens))
	for _, it := range itens {
		l, err := services.DecryptComunicacaoSegredo(it.Linha)
		if err != nil {
			return err
		}
		linhas = append(linhas, "- "+l)
	}
	ultimo := itens[len(itens)-1]
	nomeResumo := "notas"
	if p.Evento == EvFaltas {
		nomeResumo = "faltas"
	}
	m := Mensagem{
		Evento: p.Evento, Canal: p.Canal, Destinatario: ultimo.Destinatario, Nome: ultimo.Nome,
		Assunto: "Resumo de " + nomeResumo + " - Spuri", Pagador: ultimo.Pagador, Ocorrencia: chave,
		Texto: strings.Join(linhas, "\n"),
	}
	if ultimo.Codigo != nil {
		m.CodigoAcademia = *ultimo.Codigo
	}
	if p.Canal == CanalSMS {
		m.Texto = fmt.Sprintf("Spuri: %d novos registos de %s de %s. Consulte o sistema.", len(itens), nomeResumo, ultimo.Nome)
	}
	despachar := func() error { return enfileirar(ctx, tx, m) }
	if p.Canal == CanalSMS && m.Pagador == PagadorAcademia {
		despachar = func() error { return despacharSMSAcademia(ctx, tx, m) }
	}
	if err := despachar(); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM notificacoes_resumo_itens WHERE tarefa_chave = $1`, chave)
	return err
}

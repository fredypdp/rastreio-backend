package notificacoes

// Resumos por e-mail: os factos juntam-se e sai uma única mensagem por
// destinatário (o plano Free do Brevo tem 300 e-mails/dia). Notas e faltas vão
// no MESMO resumo semanal, que só existe quando houve lançamentos na semana.

import (
	"context"
	"encoding/json"
	"sort"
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

// grupoResumo junta notas (21 e 22) e faltas (23) num só resumo.
func grupoResumo(e Evento) Evento {
	if e == EvNotaCorrigida || e == EvFaltas {
		return EvNotasRegistradas
	}
	return e
}

// JanelaResumo devolve quando sai o resumo, na hora de Luanda: notas e faltas à
// sexta-feira às 18h; as mensalidades anuladas ou reativadas poucos minutos
// depois (uma ação mexe em vários meses); o resto às 18h do dia.
func JanelaResumo(e Evento, agora time.Time) time.Time {
	a := agora.In(fusoLuanda)
	e = grupoResumo(e)
	if e == EvObrigacaoAlterada {
		return a.Truncate(2 * time.Minute).Add(2 * time.Minute)
	}
	t := time.Date(a.Year(), a.Month(), a.Day(), 18, 0, 0, 0, fusoLuanda)
	if !t.After(a) {
		t = t.AddDate(0, 0, 1)
	}
	if e == EvNotasRegistradas {
		for t.Weekday() != time.Friday {
			t = t.AddDate(0, 0, 1)
		}
	}
	return t
}

func adicionarAoResumo(ctx context.Context, tx *sqlx.Tx, it ItemResumo, agora time.Time) error {
	grupo := grupoResumo(it.Evento)
	quando := JanelaResumo(grupo, agora)
	chave := "resumo:" + Chave(grupo, it.Canal, it.Destinatario, it.CodigoAcademia+"|"+quando.Format(time.RFC3339))
	if err := Agendar(ctx, tx, chave, TipoTarefaResumo, paramsResumo{grupo, it.Canal}, quando); err != nil {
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
	assunto, intro := "Resumo de registos - Spuri", ""
	switch p.Evento {
	case EvNotasRegistradas:
		assunto, intro = "Resumo semanal de notas e faltas - Spuri", "Registos desta semana:\n"
		// Cada linha começa pelo nome do estudante: junta-os sem mudar a ordem
		// dos registos de cada um.
		estudante := func(l string) string { nome, _, _ := strings.Cut(l, " · "); return nome }
		sort.SliceStable(linhas, func(i, j int) bool { return estudante(linhas[i]) < estudante(linhas[j]) })
	case EvObrigacaoAlterada:
		assunto = "Mensalidades anuladas ou reativadas - Spuri"
	case EvServicoSolicitado:
		assunto, intro = "Novas solicitações de serviço - Spuri", "Solicitações por decidir:\n"
	}
	m := Mensagem{
		Evento: p.Evento, Canal: p.Canal, Destinatario: ultimo.Destinatario, Nome: ultimo.Nome,
		Assunto: assunto, Pagador: ultimo.Pagador, Ocorrencia: chave,
		Texto: intro + strings.Join(linhas, "\n"),
	}
	if ultimo.Codigo != nil {
		m.CodigoAcademia = *ultimo.Codigo
	}
	if err := enfileirar(ctx, tx, m); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM notificacoes_resumo_itens WHERE tarefa_chave = $1`, chave)
	return err
}

package notificacoes

// Factos do ledger que viram notificações (Plano 1, Partes 24 e 25). A tarefa é
// gravada com o evento (db/outbox.go); aqui monta-se a mensagem. Corre dentro
// da transação da tarefa: uma falha repete tudo, sem duplicar.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/utils"
)

// atrasoFaltas dá tempo à projeção das faltas antes de somar para o limite.
const atrasoFaltas = time.Minute

var tratadores = map[string]func(*facto) error{
	"NotasRegistradas": (*facto).nota, "NotaCorrigida": (*facto).nota, "NotaRemovida": (*facto).nota,
	"FaltasRegistradas": (*facto).falta, "FaltaCorrigida": (*facto).falta, "FaltaRemovida": (*facto).falta,
	"AvaliacaoFinalEscolar": (*facto).avaliacao, "AvaliacaoFinalSuperior": (*facto).avaliacao, "AvaliacaoFinalRecalculada": (*facto).avaliacao,
	"AnoLetivoAcademiaFinalizado": (*facto).anoLetivo,
	"FundamentalInterrompido":     (*facto).status, "MedioInterrompido": (*facto).status, "SuperiorInterrompido": (*facto).status,
	"EstudanteDesvinculadoDaAcademia": (*facto).status, "EstudanteReintegrado": (*facto).status,
	"SolicitacaoEdicaoDadoEstudanteCriada": (*facto).edicaoDado, "SolicitacaoEdicaoDadoEstudanteAprovada": (*facto).edicaoDado,
	"SolicitacaoEdicaoDadoEstudanteReprovada":           (*facto).edicaoDado,
	"SolicitacaoAlteracaoNIFAcademiaCriada":             (*facto).nif,
	"SolicitacaoAlteracaoNIFAcademiaAprovada":           (*facto).nif,
	"SolicitacaoAlteracaoNIFAcademiaReprovada":          (*facto).nif,
	"SolicitacaoServicoExtraCriada":                     (*facto).servico,
	"SolicitacaoServicoExtraAprovadaPendentePagamento":  (*facto).servico,
	"SolicitacaoServicoExtraVinculada":                  (*facto).servico,
	"SolicitacaoServicoExtraReprovada":                  (*facto).servico,
	"SolicitacaoServicoExtraCancelada":                  (*facto).servico,
	"SolicitacaoServicoExtraCanceladaAntesDaVinculacao": (*facto).servico,
	"CobrancaCriada":                                    (*facto).cobranca, "CobrancaConsultada": (*facto).cobranca, "CobrancaFalhou": (*facto).cobranca,
	"CobrancaCancelada": (*facto).cobranca, "CobrancaPagamentoExternoRegistrado": (*facto).cobranca,
	"CobrancaConflitoPosCancelamento": (*facto).conflito,
	"CredenciaisProvedorConfiguradas": (*facto).credenciais, "SegredoWebhookProvedorRotacionado": (*facto).credenciais,
	"ObrigacaoMensalidadeAnulada": (*facto).obrigacao, "ObrigacaoMensalidadeReativada": (*facto).obrigacao,
}

func init() {
	tipos := make(map[string]time.Duration, len(tratadores))
	for t := range tratadores {
		tipos[t] = 0
	}
	for _, t := range []string{"FaltasRegistradas", "FaltaCorrigida"} {
		tipos[t] = atrasoFaltas
	}
	db.RegistrarFactosNotificaveis(tipos)
}

type facto struct {
	s        *Servico
	ctx      context.Context
	tx       *sqlx.Tx
	id       string // id do evento: a ocorrência
	tipo     string
	agregado uuid.UUID
	dados    map[string]any
}

func (s *Servico) executarFacto(ctx context.Context, tx *sqlx.Tx, _ string, raw json.RawMessage) error {
	var p struct {
		ID string `json:"evento_id"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	f := &facto{s: s, ctx: ctx, tx: tx, id: p.ID}
	var payload []byte
	err := tx.QueryRowContext(ctx, `SELECT event_type, aggregate_id, payload FROM spuri_ledger WHERE event_id = $1`, p.ID).
		Scan(&f.tipo, &f.agregado, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(payload, &f.dados); err != nil {
		return err
	}
	if h := tratadores[f.tipo]; h != nil {
		return h(f)
	}
	return nil
}

// ───────────────────────────── utilitários ─────────────────────────────

func (f *facto) texto(chaves ...string) string {
	for _, k := range chaves {
		switch v := f.dados[k].(type) {
		case string:
			if v != "" {
				return v
			}
		case float64:
			return numero(v)
		}
	}
	return ""
}

func numero(v float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

// escalar lê uma única coluna de texto; sem linha devolve "".
func (f *facto) escalar(q string, args ...any) (string, error) {
	var v sql.NullString
	err := f.tx.QueryRowContext(f.ctx, q, args...).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v.String, err
}

type academia struct {
	ID    uuid.UUID `db:"id"`
	Nome  string    `db:"nome"`
	Email string    `db:"email"`
}

func (f *facto) academia(codigo string) (*academia, error) {
	var a academia
	err := f.tx.GetContext(f.ctx, &a, `SELECT id, nome, COALESCE(email, '') AS email FROM projection_academias WHERE codigo_academia = $1`, codigo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &a, err
}

// paraAcademia envia um e-mail à academia.
func (f *facto) paraAcademia(codigo string, e Evento, assunto, texto string) error {
	a, err := f.academia(codigo)
	if err != nil || a == nil || a.Email == "" {
		return err
	}
	return enfileirar(f.ctx, f.tx, Mensagem{Evento: e, Canal: CanalEmail, Destinatario: a.Email, Nome: a.Nome,
		Assunto: assunto, Texto: texto, CodigoAcademia: codigo, Ocorrencia: f.id})
}

// paraAdmins envia um e-mail aos administradores FPP e ADM com e-mail verificado.
func (f *facto) paraAdmins(e Evento, assunto, texto string) error {
	var ds []destinoAviso
	if err := f.tx.SelectContext(f.ctx, &ds, `SELECT x.nome, x.email FROM projection_admins x
		JOIN credenciais_conta cr ON cr.conta_tipo = 'admin' AND cr.conta_id = x.id
		WHERE x.status = 'ativo' AND x.role IN ('adm', 'fpp') AND cr.email_verificado AND COALESCE(x.email, '') <> ''`); err != nil {
		return err
	}
	for _, d := range ds {
		if err := enfileirar(f.ctx, f.tx, Mensagem{Evento: e, Canal: CanalEmail, Destinatario: d.Email, Nome: d.Nome,
			Assunto: assunto, Texto: texto, Ocorrencia: f.id}); err != nil {
			return err
		}
	}
	return nil
}

// paraEstudante aplica a regra de contacto (encarregado no escolar).
func (f *facto) paraEstudante(estudanteID uuid.UUID, codigo string, ev EventoAcademico) error {
	a, err := f.academia(codigo)
	if err != nil || a == nil {
		return err
	}
	ev.EstudanteID, ev.AcademiaID, ev.CodigoAcademia = estudanteID, a.ID, codigo
	if ev.Ocorrencia == "" {
		ev.Ocorrencia = f.id
	}
	return f.s.notificarEstudante(f.ctx, f.tx, ev)
}

type estudante struct {
	ID       uuid.UUID `db:"id"`
	Nome     string    `db:"nome"`
	Codigo   string    `db:"codigo_estudante"`
	Academia string    `db:"codigo_academia"`
}

// estudante procura pelo id ou pelo código; nil se não existir.
func (f *facto) estudante(id uuid.UUID, codigo string) (*estudante, error) {
	var e estudante
	err := f.tx.GetContext(f.ctx, &e, `SELECT id, nome, codigo_estudante, COALESCE(codigo_academia, '') AS codigo_academia
		FROM projection_estudantes WHERE id = $1 OR ($2 <> '' AND codigo_estudante = $2) LIMIT 1`, id, codigo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &e, err
}

func periodo(p string) string { return strings.Replace(p, "_", "º ", 1) }

func dia(v string) string {
	for _, formato := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(formato, v); err == nil {
			return t.Format("02/01/2006")
		}
	}
	return v
}

func kz(v float64) string { return fmt.Sprintf("%.2f Kz", v) }

// ───────────────────────────── Parte 24 ────────────────────────────────

// registo dá o estudante, a matéria e o período de uma nota ou falta.
func (f *facto) registo() (*estudante, string, error) {
	e, err := f.estudante(f.agregado, "")
	if err != nil || e == nil {
		return nil, "", err
	}
	materia, err := f.escalar(`SELECT nome FROM projection_materias WHERE id::text = $1`, f.texto("MateriaDisciplinarID"))
	if materia == "" {
		materia = "Matéria"
	}
	return e, materia + ", " + periodo(f.texto("Periodo")), err
}

func (f *facto) nota() error {
	e, onde, err := f.registo()
	if err != nil || e == nil {
		return err
	}
	evento, tipo := EvNotasRegistradas, strings.ReplaceAll(f.texto("Categoria"), "_", " ")
	linha := fmt.Sprintf("%s · %s, %s: %s", e.Nome, onde, tipo, f.texto("Nota"))
	switch f.tipo {
	case "NotaCorrigida":
		evento, linha = EvNotaCorrigida, fmt.Sprintf("%s · %s, %s: corrigida para %s", e.Nome, onde, tipo, f.texto("NovaNota"))
	case "NotaRemovida":
		evento, linha = EvNotaCorrigida, fmt.Sprintf("%s · %s, %s: nota removida (era %s)", e.Nome, onde, tipo, f.texto("NotaAnterior"))
	}
	return f.paraEstudante(e.ID, f.texto("CodigoAcademia"), EventoAcademico{Evento: evento, LinhaResumo: linha})
}

func (f *facto) falta() error {
	e, onde, err := f.registo()
	if err != nil || e == nil {
		return err
	}
	data := dia(f.texto("Data"))
	linha := fmt.Sprintf("%s · %s: %s falta(s) em %s", e.Nome, onde, f.texto("Quantidade"), data)
	switch f.tipo {
	case "FaltaCorrigida":
		linha = fmt.Sprintf("%s · %s: falta de %s corrigida para %s", e.Nome, onde, data, f.texto("NovaQuantidade"))
	case "FaltaRemovida":
		linha = fmt.Sprintf("%s · %s: falta de %s removida", e.Nome, onde, data)
	}
	codigo := f.texto("CodigoAcademia")
	if err := f.paraEstudante(e.ID, codigo, EventoAcademico{Evento: EvFaltas, LinhaResumo: linha}); err != nil {
		return err
	}
	if f.tipo == "FaltaRemovida" {
		return nil
	}
	return f.limiteDeFaltas(e, codigo, onde)
}

// limiteDeFaltas avisa (só e-mail) quando o limite é atingido e quando é
// ultrapassado: no máximo um aviso de cada por matéria, período e ano.
func (f *facto) limiteDeFaltas(e *estudante, codigo, onde string) error {
	var limite, total int
	err := f.tx.QueryRowContext(f.ctx, `SELECT limite_faltas_por_periodo FROM projection_faltas_configuracao
		WHERE codigo_academia = $1 AND limite_faltas_por_periodo IS NOT NULL`, codigo).Scan(&limite)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	ano, per, materia := f.texto("AnoLectivo"), f.texto("Periodo"), f.texto("MateriaDisciplinarID")
	if err := f.tx.QueryRowContext(f.ctx, `SELECT COALESCE(SUM(quantidade), 0) FROM projection_faltas
		WHERE codigo_estudante = $1 AND codigo_academia = $2 AND ano_lectivo = $3 AND periodo = $4 AND materia_disciplinar_id::text = $5`,
		e.Codigo, codigo, ano, per, materia).Scan(&total); err != nil {
		return err
	}
	estado := ""
	switch {
	case total > limite:
		estado = "ultrapassado"
	case total == limite:
		estado = "atingido"
	default:
		return nil
	}
	return f.paraEstudante(e.ID, codigo, EventoAcademico{Evento: EvLimiteFaltas,
		Ocorrencia: strings.Join([]string{"limite", e.Codigo, ano, per, materia, estado}, "|"),
		Assunto:    "Limite de faltas " + estado + " - Spuri",
		TextoEmail: fmt.Sprintf("%s: o limite de faltas foi %s em %s (%d de %d).", e.Nome, estado, onde, total, limite)})
}

func (f *facto) avaliacao() error {
	e, err := f.estudante(f.agregado, "")
	if err != nil || e == nil {
		return err
	}
	ano := strings.ReplaceAll(f.texto("ano_lectivo"), "_", "/")
	texto := ""
	if f.tipo == "AvaliacaoFinalRecalculada" {
		texto = fmt.Sprintf("%s: a avaliação final de %s foi recalculada. Consulte o resultado no sistema.", e.Nome, ano)
	} else {
		resultado := "não aprovado(a)"
		if ok, _ := f.dados["aprovado"].(bool); ok {
			resultado = "aprovado(a)"
		}
		texto = fmt.Sprintf("%s: avaliação final de %s registada. Resultado: %s, nota final %s.", e.Nome, ano, resultado, f.texto("nota_final"))
	}
	return f.paraEstudante(e.ID, f.texto("codigo_academia"), EventoAcademico{Evento: EvAvaliacaoFinal,
		Assunto: "Avaliação final - Spuri", TextoEmail: texto,
		TextoSMS: TextoSMS("Spuri: ha um resultado de avaliacao final de " + e.Nome + ". Consulte o sistema.")})
}

func (f *facto) anoLetivo() error {
	ano := strings.ReplaceAll(f.texto("AnoLetivo"), "_", "/")
	return f.paraAcademia(f.texto("CodigoAcademia"), EvAnoLetivoFinalizado, "Ano letivo finalizado - Spuri",
		"O ano letivo "+ano+" foi finalizado.")
}

func (f *facto) status() error {
	e, err := f.estudante(f.agregado, "")
	if err != nil || e == nil {
		return err
	}
	codigo := f.texto("CodigoAcademia")
	if codigo == "" {
		codigo = e.Academia
	}
	que := "os estudos foram interrompidos"
	switch f.tipo {
	case "EstudanteDesvinculadoDaAcademia":
		que = "o vínculo com a instituição terminou"
	case "EstudanteReintegrado":
		que = "o vínculo com a instituição foi reativado"
	}
	return f.paraEstudante(e.ID, codigo, EventoAcademico{Evento: EvDecisaoStatus, Assunto: "Alteração da situação escolar - Spuri",
		TextoEmail: e.Nome + ": " + que + ". Consulte o sistema para os detalhes.",
		TextoSMS:   TextoSMS("Spuri: a situacao de " + e.Nome + " mudou. Consulte o sistema.")})
}

func (f *facto) edicaoDado() error {
	var sol struct {
		Estudante string `db:"codigo_estudante"`
		Academia  string `db:"codigo_academia"`
		Campo     string `db:"campo"`
	}
	sol.Estudante, sol.Academia, sol.Campo = f.texto("CodigoEstudante"), f.texto("CodigoAcademia"), f.texto("Campo")
	if sol.Estudante == "" {
		if err := f.tx.GetContext(f.ctx, &sol, `SELECT codigo_estudante, COALESCE(codigo_academia, '') AS codigo_academia, campo
			FROM projection_solicitacoes_edicao_dados_estudante WHERE id = $1`, f.agregado); errors.Is(err, sql.ErrNoRows) {
			return nil
		} else if err != nil {
			return err
		}
	}
	campo := strings.ReplaceAll(sol.Campo, "_", " ")
	if f.tipo == "SolicitacaoEdicaoDadoEstudanteCriada" {
		return f.paraAcademia(sol.Academia, EvSolicitacaoCriada, "Solicitação de edição de dados - Spuri",
			"O estudante "+sol.Estudante+" pediu a alteração de "+campo+". Decida no sistema.")
	}
	e, err := f.estudante(uuid.Nil, sol.Estudante)
	if err != nil || e == nil {
		return err
	}
	decisao := "aprovado"
	if strings.HasSuffix(f.tipo, "Reprovada") {
		decisao = "recusado"
	}
	return f.paraEstudante(e.ID, sol.Academia, EventoAcademico{Evento: EvSolicitacaoDecidida, Assunto: "Pedido de edição de dados - Spuri",
		TextoEmail: fmt.Sprintf("%s: o pedido de alteração de %s foi %s.", e.Nome, campo, decisao)})
}

func (f *facto) nif() error {
	codigo := f.texto("CodigoAcademia")
	if codigo == "" {
		var err error
		if codigo, err = f.escalar(`SELECT codigo_academia FROM projection_solicitacoes_alteracao_nif_academia WHERE id = $1`, f.agregado); err != nil {
			return err
		}
	}
	if f.tipo == "SolicitacaoAlteracaoNIFAcademiaCriada" {
		return f.paraAdmins(EvSolicitacaoCriada, "Solicitação de alteração de NIF - Spuri",
			"A instituição "+codigo+" pediu a alteração do NIF. Decida no sistema.")
	}
	decisao := "aprovada"
	if strings.HasSuffix(f.tipo, "Reprovada") {
		decisao = "recusada"
	}
	return f.paraAcademia(codigo, EvSolicitacaoDecidida, "Alteração de NIF - Spuri", "A sua solicitação de alteração de NIF foi "+decisao+".")
}

// NotificarSolicitacaoStatus cobre o que não passa pelo ledger: a solicitação
// de interrupção, desvinculação ou revinculação criada (à academia) ou recusada
// (ao estudante). A aprovação sai do evento que ela grava.
func (s *Servico) NotificarSolicitacaoStatus(ctx context.Context, codigoSolicitacao string) error {
	var sol struct {
		Estudante string `db:"codigo_estudante"`
		Academia  string `db:"codigo_academia"`
		Status    string `db:"status"`
	}
	if err := s.dbx().GetContext(ctx, &sol, `SELECT codigo_estudante, codigo_academia, status
		FROM projection_solicitacoes_status_academico WHERE codigo_solicitacao = $1`, codigoSolicitacao); err != nil {
		return err
	}
	tx, err := s.dbx().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	f := &facto{s: s, ctx: ctx, tx: tx, id: "status|" + codigoSolicitacao + "|" + sol.Status}
	switch sol.Status {
	case "pendente":
		err = f.paraAcademia(sol.Academia, EvSolicitacaoCriada, "Solicitação de mudança de situação - Spuri",
			"O estudante "+sol.Estudante+" fez uma solicitação de situação escolar. Decida no sistema.")
	case "reprovada":
		var e *estudante
		if e, err = f.estudante(uuid.Nil, sol.Estudante); err == nil && e != nil {
			err = f.paraEstudante(e.ID, sol.Academia, EventoAcademico{Evento: EvDecisaoStatus, Assunto: "Solicitação recusada - Spuri",
				TextoEmail: e.Nome + ": a solicitação de mudança de situação escolar foi recusada.",
				TextoSMS:   TextoSMS("Spuri: a solicitacao de " + e.Nome + " foi recusada. Consulte o sistema.")})
		}
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.Acordar()
	return nil
}

// ───────────────────────────── Parte 25 ────────────────────────────────

func (f *facto) servico() error {
	var sol struct {
		Estudante string `db:"codigo_estudante"`
		Academia  string `db:"codigo_academia"`
		Servico   string `db:"servico"`
	}
	sol.Estudante, sol.Academia, sol.Servico = f.texto("CodigoEstudante"), f.texto("CodigoAcademia"), f.texto("ServicoExtraID")
	if sol.Estudante == "" {
		if err := f.tx.GetContext(f.ctx, &sol, `SELECT codigo_estudante, codigo_academia, servico_extra_id::text AS servico
			FROM projection_solicitacoes_servico_extra WHERE id = $1`, f.agregado); errors.Is(err, sql.ErrNoRows) {
			return nil
		} else if err != nil {
			return err
		}
	}
	nome, err := f.escalar(`SELECT nome FROM servico_atividades WHERE id::text = $1`, sol.Servico)
	if err != nil {
		return err
	}
	if nome == "" {
		nome = "serviço"
	}
	e, err := f.estudante(uuid.Nil, sol.Estudante)
	if err != nil || e == nil {
		return err
	}
	if f.tipo == "SolicitacaoServicoExtraCriada" {
		a, err := f.academia(sol.Academia)
		if err != nil || a == nil || a.Email == "" {
			return err
		}
		return adicionarAoResumo(f.ctx, f.tx, ItemResumo{Evento: EvServicoSolicitado, Canal: CanalEmail, Destinatario: a.Email,
			Nome: a.Nome, Linha: e.Nome + " (" + e.Codigo + "): " + nome, CodigoAcademia: sol.Academia, Ocorrencia: f.id}, time.Now())
	}
	ev := EventoAcademico{Evento: EvDecisaoServico, Assunto: "Serviço " + nome + " - Spuri"}
	switch f.tipo {
	case "SolicitacaoServicoExtraVinculada":
		ev.Evento, ev.TextoEmail = EvServicoVinculado, e.Nome+": adesão concluída ao serviço "+nome+"."
	case "SolicitacaoServicoExtraAprovadaPendentePagamento":
		ev.TextoEmail = e.Nome + ": o pedido do serviço " + nome + " foi aprovado. Falta pagar a taxa de inscrição."
	case "SolicitacaoServicoExtraReprovada":
		ev.TextoEmail = e.Nome + ": o pedido do serviço " + nome + " foi recusado."
	default:
		ev.TextoEmail = e.Nome + ": o pedido do serviço " + nome + " foi cancelado."
	}
	if ev.Evento == EvDecisaoServico {
		ev.TextoSMS = TextoSMS("Spuri: ha uma resposta ao pedido de servico de " + e.Nome + ". Consulte o sistema.")
	}
	return f.paraEstudante(e.ID, sol.Academia, ev)
}

// pagador resolve quem paga a cobrança: a academia, quando é uma assinatura do
// Spuri; senão o estudante.
func (f *facto) pagador(evento Evento, assunto, texto, sms string) error {
	ocorrencia := fmt.Sprintf("%d|%s", evento, f.texto("charge_id"))
	if codigo := f.texto("academia_pagadora"); codigo != "" {
		a, err := f.academia(codigo)
		if err != nil || a == nil || a.Email == "" || evento == EvPagamentoConfirmado {
			return err
		}
		return enfileirar(f.ctx, f.tx, Mensagem{Evento: evento, Canal: CanalEmail, Destinatario: a.Email, Nome: a.Nome,
			Assunto: assunto, Texto: texto, CodigoAcademia: codigo, Ocorrencia: ocorrencia})
	}
	if f.texto("codigo_estudante") == "" {
		return nil
	}
	e, err := f.estudante(uuid.Nil, f.texto("codigo_estudante"))
	if err != nil || e == nil {
		return err
	}
	if sms != "" {
		sms = TextoSMS(sms)
	}
	return f.paraEstudante(e.ID, f.texto("codigo_academia"), EventoAcademico{Evento: evento, Assunto: assunto,
		TextoEmail: e.Nome + ": " + texto, TextoSMS: sms, Ocorrencia: ocorrencia})
}

func (f *facto) cobranca() error {
	estado := strings.ToLower(f.texto("status"))
	valor, _ := f.dados["amount"].(float64)
	descricao := f.texto("description")
	if descricao == "" {
		descricao = "cobrança"
	}
	manual, _ := f.dados["pagamento_externo"].(bool)
	switch estado {
	case "success":
		// Plano 2, Parte 25: cobrança do Spuri paga → aviso aos administradores.
		if err := f.compraDaAcademia(); err != nil {
			return err
		}
		if manual || f.tipo == "CobrancaPagamentoExternoRegistrado" {
			return f.pagador(EvPagamentoManual, "Pagamento registado - Spuri",
				fmt.Sprintf("foi registado um pagamento feito fora do sistema: %s, %s.", descricao, kz(valor)),
				"Spuri: pagamento de "+kz(valor)+" registado.")
		}
		// Evento 30: o e-mail é o recibo da Facturação; aqui só o SMS Academia.
		return f.pagador(EvPagamentoConfirmado, "Pagamento confirmado - Spuri",
			fmt.Sprintf("pagamento confirmado: %s, %s.", descricao, kz(valor)), "Spuri: pagamento de "+kz(valor)+" confirmado.")
	case "failed", "falhada", "cancelada", "cancelled", "expired":
		// Substituição por troca de provedor e erro na própria emissão não são
		// notícia para quem paga.
		if sub, _ := f.dados["substituida"].(bool); sub || f.texto("error") == "provider_request_failed" {
			return nil
		}
		como := "falhou"
		switch estado {
		case "cancelada", "cancelled":
			como = "foi cancelada"
		case "expired":
			como = "expirou"
		}
		return f.pagador(EvCobrancaFalhou, "Cobrança não concluída - Spuri",
			fmt.Sprintf("a cobrança %s: %s, %s.", como, descricao, kz(valor)), "Spuri: a cobranca de "+kz(valor)+" nao foi concluida.")
	}
	// Evento 33: só REF, na primeira vez que a referência existe.
	if !strings.EqualFold(f.texto("payment_method"), "REF") {
		return nil
	}
	ref := utils.ReferenciaDoPayload(f.dados)
	if ref == nil {
		resposta, _ := f.dados["response"].(map[string]any)
		ref = utils.ExtrairReferenciaPagamento(resposta)
	}
	if ref == nil {
		return nil
	}
	texto := fmt.Sprintf("há um pagamento por referência: %s, %s.\nEntidade: %s\nReferência: %s", descricao, kz(valor), ref.Entidade, ref.Numero)
	if ref.ValidoAte != "" {
		texto += "\nVálida até: " + dia(ref.ValidoAte)
	}
	return f.pagador(EvReferenciaCriada, "Referência para pagamento - Spuri", texto, "")
}

func (f *facto) conflito() error {
	texto := fmt.Sprintf("Entrou um pagamento de uma cobrança já cancelada (%s, cobrança %s). É preciso conferir e devolver ou aproveitar o valor.",
		f.texto("description"), f.texto("charge_id"))
	codigo := f.texto("codigo_academia", "academia_pagadora")
	if codigo != "" {
		if err := f.paraAcademia(codigo, EvConflitoPagamento, "Pagamento depois do cancelamento - Spuri", texto); err != nil {
			return err
		}
	}
	return f.paraAdmins(EvConflitoPagamento, "Pagamento depois do cancelamento - Spuri", texto)
}

// credenciais avisa só a academia (as do Spuri não têm código).
func (f *facto) credenciais() error {
	codigo := f.texto("codigo_academia")
	if codigo == "" {
		return nil
	}
	que := "As credenciais do provedor de pagamento da sua instituição foram configuradas ou alteradas."
	if f.tipo == "SegredoWebhookProvedorRotacionado" {
		que = "O segredo do webhook de pagamentos da sua instituição foi trocado."
	}
	return f.paraAcademia(codigo, EvCredenciaisMudaram, "Credenciais de pagamento alteradas - Spuri",
		que+" Se não foi a sua equipa, altere a senha e contacte o suporte.")
}

func (f *facto) obrigacao() error {
	e, err := f.estudante(uuid.Nil, f.texto("codigo_estudante"))
	if err != nil || e == nil {
		return err
	}
	que := "anulada"
	if f.tipo == "ObrigacaoMensalidadeReativada" {
		que = "reativada"
	}
	return f.paraEstudante(e.ID, f.texto("codigo_academia"), EventoAcademico{Evento: EvObrigacaoAlterada,
		LinhaResumo: fmt.Sprintf("%s: mensalidade do mês %s (%s) %s.", e.Nome, f.texto("mes"), strings.ReplaceAll(f.texto("ano_letivo"), "_", "/"), que)})
}

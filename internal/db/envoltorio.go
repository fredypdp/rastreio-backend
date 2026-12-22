package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ============================================================================
// Regra 22 — todo fato registra a academia e as partes envolvidas
// (Plano de Atualizações 2, Parte 13)
// ============================================================================
//
// O envoltório acompanha cada fato gravado:
//
//   - no ledger, em metadata.envoltorio (eventos novos; os antigos não se
//     reescrevem e ficam "sem referência");
//   - na auditoria_crud, na coluna envoltorio (migration 161; o hash o protege
//     nas linhas novas e as antigas continuam com o mesmo hash).
//
// Conteúdo:
//
//	academia  código da academia dona do fato (vazio quando não se aplica,
//	          como numa ação de administrador sobre o sistema)
//	ator      quem EXECUTOU (o secretário que agiu como a academia, o
//	          encarregado que agiu como o educando, ou a própria conta)
//	conta     a conta em nome de quem se agiu (a academia, o educando…)
//	sujeito   o que foi alterado: tipo e id (agregado ou entidade)
//	partes    cada pessoa envolvida, por papel: estudante, encarregado,
//	          professor, secretario
//	vinculo   o vínculo que ligava as partes naquele momento, quando existe
//
// Nunca entra segredo, hash de senha, código de verificação ou token: as
// chaves proibidas da auditoria valem também para o envoltório (o trigger da
// auditoria_crud recusa).

// VersaoEnvoltorio é a versão do formato do envoltório.
const VersaoEnvoltorio = 1

// Papéis que podem aparecer em Envoltorio.Partes.
const (
	PapelEstudante   = "estudante"
	PapelEncarregado = "encarregado"
	PapelProfessor   = "professor"
	PapelSecretario  = "secretario"
)

// Tipos de vínculo registrados no envoltório.
const (
	VinculoEstudanteAcademia  = "estudante_academia"
	VinculoSecretarioAcademia = "secretario_academia"
	VinculoProfessorAcademia  = "professor_academia"
)

// PessoaEnvolvida identifica uma conta ou entidade pelo tipo e pelo id.
type PessoaEnvolvida struct {
	Tipo string `json:"tipo"`
	ID   string `json:"id"`
}

// VinculoEnvolvido é o vínculo vigente (ou o mais recente) entre as partes.
type VinculoEnvolvido struct {
	Tipo  string     `json:"tipo"`
	ID    string     `json:"id"`
	Desde *time.Time `json:"desde,omitempty"`
}

// Envoltorio é o envoltório da regra 22.
type Envoltorio struct {
	Versao   int               `json:"versao"`
	Academia string            `json:"academia,omitempty"`
	Ator     *PessoaEnvolvida  `json:"ator,omitempty"`
	Conta    *PessoaEnvolvida  `json:"conta,omitempty"`
	Sujeito  *PessoaEnvolvida  `json:"sujeito,omitempty"`
	Partes   map[string]string `json:"partes,omitempty"`
	Vinculo  *VinculoEnvolvido `json:"vinculo,omitempty"`
}

// papelDoTipoDeConta devolve o papel de partes que um tipo de conta ocupa.
func papelDoTipoDeConta(tipo string) string {
	switch strings.ToLower(strings.TrimSpace(tipo)) {
	case "estudante":
		return PapelEstudante
	case "encarregado":
		return PapelEncarregado
	case "professor":
		return PapelProfessor
	case "secretario", "secretário":
		return PapelSecretario
	}
	return ""
}

func (e *Envoltorio) definirParte(papel, valor string) {
	valor = strings.TrimSpace(valor)
	if papel == "" || valor == "" {
		return
	}
	if e.Partes == nil {
		e.Partes = map[string]string{}
	}
	if _, existe := e.Partes[papel]; !existe {
		e.Partes[papel] = valor
	}
}

// novoEnvoltorio monta a parte do envoltório que não depende do banco.
func novoEnvoltorio(academia string, conta, ator *PessoaEnvolvida, sujeito *PessoaEnvolvida) *Envoltorio {
	e := &Envoltorio{Versao: VersaoEnvoltorio, Academia: strings.TrimSpace(academia), Conta: conta, Ator: ator, Sujeito: sujeito}
	if e.Ator == nil && e.Conta != nil {
		copia := *e.Conta
		e.Ator = &copia
	}
	for _, p := range []*PessoaEnvolvida{e.Conta, e.Ator} {
		if p != nil {
			e.definirParte(papelDoTipoDeConta(p.Tipo), p.ID)
		}
	}
	return e
}

// normalizarChave deixa "codigo_academia", "CodigoAcademia" e "codigoAcademia"
// iguais para a comparação.
func normalizarChave(k string) string {
	k = strings.ToLower(k)
	return strings.ReplaceAll(k, "_", "")
}

// extrairDoPayload lê do payload de um evento o código da academia e as partes
// que ele cita. É deliberadamente tolerante: os eventos usam nomes de campo
// diferentes (codigo_academia, CodigoAcademia…). Payload ilegível = nada.
func extrairDoPayload(payload []byte) (academia string, partes map[string]string) {
	var campos map[string]any
	if len(payload) == 0 || json.Unmarshal(payload, &campos) != nil {
		return "", nil
	}
	partes = map[string]string{}
	for k, v := range campos {
		s, ok := v.(string)
		if !ok || strings.TrimSpace(s) == "" || s == uuid.Nil.String() {
			continue
		}
		switch normalizarChave(k) {
		case "codigoacademia":
			academia = s
		case "codigoestudante":
			partes[PapelEstudante] = s
		case "estudanteid":
			if _, ok := partes[PapelEstudante]; !ok {
				partes[PapelEstudante] = s
			}
		case "encarregadoid":
			partes[PapelEncarregado] = s
		case "professorid":
			partes[PapelProfessor] = s
		case "secretarioid":
			partes[PapelSecretario] = s
		}
	}
	return academia, partes
}

// consultaDeVinculo é o que o envoltório precisa do banco (uma transação ou
// uma conexão).
type consultaDeVinculo interface {
	QueryRowxContext(ctx context.Context, query string, args ...any) *sqlx.Row
}

// resolverVinculo procura o vínculo que ligava as partes no momento do fato.
// Ordem: o vínculo do estudante com a academia (quando o fato cita um
// estudante); senão o do professor ou do secretário que agiu. Sem vínculo
// conhecido (a projeção ainda não chegou, a conta não pertence a academia),
// devolve nil — o envoltório diz "quando existirem".
func resolverVinculo(ctx context.Context, q consultaDeVinculo, e *Envoltorio) (*VinculoEnvolvido, error) {
	if q == nil || e == nil {
		return nil, nil
	}
	if cod := e.Partes[PapelEstudante]; cod != "" && e.Academia != "" {
		var id string
		var desde time.Time
		err := q.QueryRowxContext(ctx, `
			SELECT id::text, vinculado_em
			  FROM projection_estudante_vinculos
			 WHERE codigo_estudante = $1 AND codigo_academia = $2
			 ORDER BY (desvinculado_em IS NULL) DESC, vinculado_em DESC
			 LIMIT 1`, cod, e.Academia).Scan(&id, &desde)
		if err == nil {
			return &VinculoEnvolvido{Tipo: VinculoEstudanteAcademia, ID: id, Desde: &desde}, nil
		}
		// Sem vínculo conhecido não é erro; qualquer outro erro (serialização,
		// conexão) PRECISA subir: a transação já está abortada e o chamador
		// decide (retentativa, 409). Engolir deixaria o INSERT seguinte falhar
		// com um erro genérico.
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	for _, papel := range []string{PapelSecretario, PapelProfessor} {
		conta := e.Partes[papel]
		if conta == "" {
			continue
		}
		if _, err := uuid.Parse(conta); err != nil {
			continue
		}
		var id string
		var desde time.Time
		err := q.QueryRowxContext(ctx, `
			SELECT id::text, vinculado_em
			  FROM vinculos_conta_academia
			 WHERE conta_id = $1
			 ORDER BY (desvinculado_em IS NULL) DESC, vinculado_em DESC
			 LIMIT 1`, conta).Scan(&id, &desde)
		if err == nil {
			tipo := VinculoSecretarioAcademia
			if papel == PapelProfessor {
				tipo = VinculoProfessorAcademia
			}
			return &VinculoEnvolvido{Tipo: tipo, ID: id, Desde: &desde}, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	return nil, nil
}

// ---------------------------------------------------------------------------
// Ledger
// ---------------------------------------------------------------------------

// envoltorioDoEvento monta o envoltório de um evento do ledger: o que o
// repositório sabe da requisição (academia, ator, conta), o que o payload cita
// e, se houver transação, o vínculo vigente.
func (r *AggregateRepository) envoltorioDoEvento(ctx context.Context, q consultaDeVinculo, aggregateType string, aggregateID uuid.UUID, payload []byte, audit AuditContext) (*Envoltorio, error) {
	var conta *PessoaEnvolvida
	if strings.TrimSpace(audit.UserID) != "" {
		conta = &PessoaEnvolvida{Tipo: audit.UserType, ID: audit.UserID}
	}
	var ator *PessoaEnvolvida
	if r.ator != nil {
		ator = &PessoaEnvolvida{Tipo: r.ator.Tipo, ID: r.ator.ID}
	}
	sujeito := &PessoaEnvolvida{Tipo: aggregateType, ID: aggregateID.String()}

	academiaPayload, partesPayload := extrairDoPayload(payload)
	academia := strings.TrimSpace(r.academia)
	if academia == "" {
		academia = academiaPayload
	}
	e := novoEnvoltorio(academia, conta, ator, sujeito)
	// A academia do fato é a do payload quando o ator não tem academia (um
	// administrador agindo sobre uma academia, o estudante em si).
	if e.Academia == "" {
		e.Academia = academiaPayload
	}
	for papel, valor := range partesPayload {
		e.definirParte(papel, valor)
	}
	var err error
	if e.Vinculo, err = resolverVinculo(ctx, q, e); err != nil {
		return nil, err
	}
	return e, nil
}

// ---------------------------------------------------------------------------
// auditoria_crud
// ---------------------------------------------------------------------------

// envoltorioDaAuditoria monta o envoltório de uma linha de auditoria_crud.
func (a *Auditor) envoltorioDaAuditoria(ctx context.Context, e EntradaAuditoria) (*Envoltorio, error) {
	var conta *PessoaEnvolvida
	if strings.TrimSpace(a.audit.UserID) != "" {
		conta = &PessoaEnvolvida{Tipo: a.audit.UserType, ID: a.audit.UserID}
	}
	var ator *PessoaEnvolvida
	if a.executor != nil && a.executor.ID != "" {
		ator = &PessoaEnvolvida{Tipo: a.executor.Tipo, ID: a.executor.ID}
	}
	sujeito := &PessoaEnvolvida{Tipo: e.EntidadeTipo, ID: e.EntidadeID}

	academia := strings.TrimSpace(e.CodigoAcademia)
	if academia == "" && strings.TrimSpace(e.AcademiaID) != "" {
		var cod sql.NullString
		err := a.tx.QueryRowxContext(ctx,
			`SELECT codigo_academia FROM `+TabelaAcademias+` WHERE id = $1`, e.AcademiaID).Scan(&cod)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if err == nil && cod.Valid {
			academia = cod.String
		}
	}
	// Sem academia na entrada (credenciais, contato…), ela vem da própria
	// entidade, se é uma conta, ou da conta em nome de quem se agiu, se é uma
	// conta de academia, secretário, professor ou estudante. Só nesses casos:
	// nas demais entidades (solicitações, cobranças, preços…) a consulta seria
	// leitura à toa dentro de uma transação serializável.
	var err error
	if academia == "" && entidadeEhConta(e.EntidadeTipo) {
		if academia, err = a.academiaDaConta(ctx, e.EntidadeID); err != nil {
			return nil, err
		}
	}
	if academia == "" && conta != nil && contaTemAcademia(conta.Tipo) {
		if academia, err = a.academiaDaConta(ctx, conta.ID); err != nil {
			return nil, err
		}
	}
	env := novoEnvoltorio(academia, conta, ator, sujeito)
	// Se a própria entidade é uma pessoa, ela é parte do fato.
	env.definirParte(papelDoTipoDeConta(e.EntidadeTipo), e.EntidadeID)
	for papel, valor := range e.Partes {
		env.definirParte(papel, valor)
	}
	if env.Vinculo, err = resolverVinculo(ctx, a.tx, env); err != nil {
		return nil, err
	}
	return env, nil
}

// jsonEnvoltorio serializa o envoltório para a coluna JSONB (nil → NULL).
func jsonEnvoltorio(e *Envoltorio) (any, error) {
	if e == nil {
		return nil, nil
	}
	b, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// academiaDaConta procura o código da academia a que uma conta pertence:
// secretário e professor (conta de pessoa), a própria academia, ou o estudante.
// Id que não é UUID ou conta desconhecida = vazio. Erro de banco sobe (a
// transação já está abortada; quem chamou decide).
func (a *Auditor) academiaDaConta(ctx context.Context, id string) (string, error) {
	if _, err := uuid.Parse(id); err != nil {
		return "", nil
	}
	for _, consulta := range []string{
		`SELECT codigo_academia FROM ` + tabelaContasPessoa + ` WHERE id = $1`,
		`SELECT codigo_academia FROM ` + TabelaAcademias + ` WHERE id = $1`,
		`SELECT codigo_academia FROM projection_estudantes WHERE id = $1`,
	} {
		var cod sql.NullString
		err := a.tx.QueryRowxContext(ctx, consulta, id).Scan(&cod)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
		if err == nil && cod.Valid && strings.TrimSpace(cod.String) != "" {
			return cod.String, nil
		}
	}
	return "", nil
}

// entidadeEhConta diz se a entidade auditada é uma conta (o id dela é o da conta).
func entidadeEhConta(tipo string) bool {
	switch tipo {
	case EntidadeAuditoriaCredenciais, EntidadeAuditoriaEstudanteCadastro,
		"Secretario", "Professor", "Encarregado", "Estudante", "Academia":
		return true
	}
	return false
}

// contaTemAcademia diz se o tipo de conta pertence a uma academia (o
// administrador da plataforma não pertence a nenhuma).
func contaTemAcademia(tipo string) bool {
	switch tipo {
	case "academia", "secretario", "professor", "estudante":
		return true
	}
	return false
}

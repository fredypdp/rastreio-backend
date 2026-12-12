package facturacao

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"

	"spuri/internal/services"
)

// A cobrança vem do ledger (financeiro_cobrancas): aqui só se lê.

type cobrancaRow struct {
	ID       uuid.UUID
	Contexto string
	Academia string
	Payload  map[string]any
}

func (s *Servico) carregarCobranca(ctx context.Context, id uuid.UUID) (cobrancaRow, error) {
	var c cobrancaRow
	var raw []byte
	err := s.dbx().QueryRowContext(ctx, `SELECT id, contexto_tipo, COALESCE(codigo_academia, ''), payload FROM financeiro_cobrancas WHERE id = $1`, id).
		Scan(&c.ID, &c.Contexto, &c.Academia, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNaoEncontrado
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(raw, &c.Payload); err != nil {
		return c, err
	}
	return c, nil
}

func (c cobrancaRow) str(k string) string {
	v, _ := c.Payload[k].(string)
	return strings.TrimSpace(v)
}

func (c cobrancaRow) bool(k string) bool {
	v, _ := c.Payload[k].(bool)
	return v
}

func (c cobrancaRow) valor() float64 {
	v, _ := c.Payload["amount"].(float64)
	return arred(v)
}

func (c cobrancaRow) paga() bool { return strings.EqualFold(c.str("status"), "Success") }

// fechada: já não está em aberto (paga, cancelada, falhada ou expirada).
func (c cobrancaRow) fechada() bool {
	switch strings.ToLower(c.str("status")) {
	case "success", "cancelada", "falhada", "failed", "cancelled", "expired":
		return true
	}
	return false
}

func (c cobrancaRow) manual() bool {
	return c.str("origem_pagamento") == "manual" || c.bool("pagamento_externo")
}

// academiaDoDocumento é a academia a que o documento pertence: a dona da
// cobrança (contexto academia) ou a que paga o Spuri (contexto spuri).
func (c cobrancaRow) academiaDoDocumento() string {
	if c.Contexto == "spuri" {
		return c.str("academia_pagadora")
	}
	return c.Academia
}

func (c cobrancaRow) doEmissor(esc Escopo) bool {
	switch esc.Tipo {
	case EmissorSpuri:
		return c.Contexto == "spuri" && c.academiaDoDocumento() != ""
	case EmissorAcademia:
		return c.Contexto == "academia" && c.Academia == esc.Codigo
	}
	return false
}

// dadosDocumento é tudo o que um documento de uma cobrança precisa.
type dadosDocumento struct {
	Escopo    Escopo
	Academia  string // codigo_academia da linha do documento
	Valor     float64
	Cliente   ClientePedido
	Artigos   []Artigo
	Descricao string
	Pagador   map[string]any
	Dinheiro  float64
	Banco     float64
}

// dadosDoDocumento monta cliente, artigos e valores a partir da cobrança.
//
//   - Cobrança do Spuri: o emissor é o Spuri e o cliente é a academia pagadora
//     (com o NIF dela).
//   - Cobrança de uma academia: o emissor é a academia; não há NIF de estudante
//     nem de encarregado no sistema, por isso o cliente é "consumidor final". O
//     nome é o do pagador (o encarregado, no nível escolar) e o estudante vai na
//     descrição do artigo.
func (s *Servico) dadosDoDocumento(ctx context.Context, c cobrancaRow) (dadosDocumento, error) {
	valor := c.valor()
	if valor <= 0 {
		return dadosDocumento{}, fmt.Errorf("%w: cobrança sem valor", ErrCobrancaInvalida)
	}
	d := dadosDocumento{Valor: valor, Academia: c.academiaDoDocumento()}
	desc, codigo, categoria := descreverCobranca(c)
	d.Dinheiro, d.Banco = 0, valor
	if c.manual() && c.str("pagamento_manual_forma") == "dinheiro" {
		d.Dinheiro, d.Banco = valor, 0
	}
	switch c.Contexto {
	case "spuri":
		if d.Academia == "" {
			return dadosDocumento{}, ErrCobrancaInvalida
		}
		d.Escopo = Escopo{Tipo: EmissorSpuri}
		var nome, nif, endereco string
		err := s.dbx().QueryRowContext(ctx, `SELECT nome, COALESCE(nif, ''), COALESCE(endereco, '') FROM projection_academias WHERE codigo_academia = $1`, d.Academia).Scan(&nome, &nif, &endereco)
		if errors.Is(err, sql.ErrNoRows) {
			return dadosDocumento{}, ErrCobrancaInvalida
		}
		if err != nil {
			return dadosDocumento{}, err
		}
		if nif == "" {
			nif = NIFConsumidorFinal
		}
		d.Cliente = ClientePedido{Nome: nome, NIF: nif, Tipo: "Empresa", Endereco: endereco}
		d.Pagador = map[string]any{"tipo": "academia", "codigo_academia": d.Academia}
		d.Artigos = []Artigo{{Nome: desc, Codigo: codigo, Categoria: categoria, Valor: valor, Qtd: 1}}
	case "academia":
		d.Escopo = Escopo{Tipo: EmissorAcademia, Codigo: c.Academia}
		d.Cliente = ClientePedido{Nome: "Consumidor final", NIF: NIFConsumidorFinal, Tipo: "Particular"}
		d.Pagador = map[string]any{"tipo": "academia_sem_estudante"}
		nomeArtigo := desc
		if cod := c.str("codigo_estudante"); cod != "" {
			var estID uuid.UUID
			var estNome string
			err := s.dbx().QueryRowContext(ctx, `SELECT id, nome FROM projection_estudantes WHERE codigo_estudante = $1`, cod).Scan(&estID, &estNome)
			if err == nil {
				nomeArtigo = desc + " - Aluno: " + estNome
				d.Pagador = map[string]any{"tipo": "estudante", "codigo_estudante": cod}
				d.Cliente.Nome = estNome
				if ct, err := services.ResolverContatoDoEstudante(s.dbx().DB, estID); err == nil && strings.TrimSpace(ct.Nome) != "" {
					d.Cliente.Nome = ct.Nome // o encarregado, no nível escolar
				}
			} else if !errors.Is(err, sql.ErrNoRows) {
				return dadosDocumento{}, err
			}
		}
		d.Artigos = []Artigo{{Nome: nomeArtigo, Codigo: codigo, Categoria: categoria, Valor: valor, Qtd: 1}}
	default:
		return dadosDocumento{}, ErrCobrancaInvalida
	}
	d.Descricao = TruncarTexto(desc, 255)
	return d, nil
}

// descreverCobranca devolve a descrição, o código do artigo e a categoria.
func descreverCobranca(c cobrancaRow) (descricao, codigo, categoria string) {
	if c.Contexto == "spuri" {
		d := c.str("description")
		if d == "" {
			d = "Subscrição de módulo Spuri"
		}
		return d, "MODULO-SPURI", "Software"
	}
	if cod := c.str("codigo_inscricao_servico"); cod != "" {
		switch c.str("tipo_lancamento_servico_extra") {
		case "taxa_inscricao":
			return "Taxa de inscrição de serviço extra", "SERVICO-EXTRA", "Serviços"
		case "mensalidade":
			mes, _ := c.Payload["mes_referencia"].(float64)
			ano, _ := c.Payload["ano_referencia"].(float64)
			if mes > 0 && ano > 0 {
				return fmt.Sprintf("Mensalidade de serviço extra %02d/%d", int(mes), int(ano)), "SERVICO-EXTRA", "Serviços"
			}
			return "Mensalidade de serviço extra", "SERVICO-EXTRA", "Serviços"
		}
		return "Serviço extra", "SERVICO-EXTRA", "Serviços"
	}
	if lista, ok := c.Payload["mensalidades"].([]any); ok && len(lista) > 0 {
		porAno := map[string][]int{}
		for _, it := range lista {
			m, _ := it.(map[string]any)
			ano, _ := m["ano_letivo"].(string)
			mes, _ := m["mes"].(float64)
			porAno[ano] = append(porAno[ano], int(mes))
		}
		anos := make([]string, 0, len(porAno))
		for a := range porAno {
			anos = append(anos, a)
		}
		sort.Strings(anos)
		partes := make([]string, 0, len(anos))
		for _, a := range anos {
			meses := porAno[a]
			sort.Ints(meses)
			txt := make([]string, 0, len(meses))
			for _, m := range meses {
				txt = append(txt, fmt.Sprintf("%d", m))
			}
			partes = append(partes, fmt.Sprintf("%s (%s)", strings.Join(txt, ", "), a))
		}
		return "Propina(s) do mês " + strings.Join(partes, "; "), "PROPINA", "Propinas"
	}
	if d := c.str("description"); d != "" {
		return d, "PAGAMENTO", "Outros"
	}
	return "Pagamento", "PAGAMENTO", "Outros"
}

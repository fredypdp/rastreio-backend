package modulos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/db"
	"spuri/internal/utils"
)

// EntidadeModuloPreco é a entidade da auditoria CRUD dos preços (EntidadeID = chave).
const EntidadeModuloPreco = "ModuloPreco"

// MaxMotivoPreco limita o motivo digitado pelo FPP.
const MaxMotivoPreco = 500

var (
	ErrChavePrecoDesconhecida = errors.New("preço desconhecido")
	ErrPrecoIgualAoAtual      = errors.New("o novo valor é igual ao preço vigente")
	ErrMotivoObrigatorio      = errors.New("o motivo da alteração é obrigatório")
	ErrMotivoLongo            = fmt.Errorf("o motivo aceita no máximo %d caracteres", MaxMotivoPreco)
	ErrAlteracaoNaoEncontrada = errors.New("alteração de preço não encontrada, já concluída ou de outro administrador")
	ErrPrecoMudouNoMeioTempo  = errors.New("o preço mudou depois do pedido: peça a alteração de novo")
)

// PrecoVigente é um preço editável com o seu estado atual.
type PrecoVigente struct {
	Chave        string    `json:"chave"`
	Modulo       string    `json:"modulo"`
	Descricao    string    `json:"descricao"`
	Valor        float64   `json:"valor"`
	Versao       int       `json:"versao"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

// VersaoPreco é uma linha do histórico de um preço (nunca apagada).
type VersaoPreco struct {
	ID              int64     `db:"id" json:"id"`
	Chave           string    `db:"chave" json:"chave"`
	Versao          int       `db:"versao" json:"versao"`
	ValorAnterior   *float64  `db:"valor_anterior" json:"valor_anterior"`
	ValorNovo       float64   `db:"valor_novo" json:"valor_novo"`
	AlteradoPor     *string   `db:"alterado_por" json:"alterado_por,omitempty"`
	AlteradoPorNome *string   `db:"alterado_por_nome" json:"alterado_por_nome,omitempty"`
	Motivo          string    `db:"motivo" json:"motivo"`
	CriadoEm        time.Time `db:"criado_em" json:"criado_em"`
}

// AlteracaoPendente é o pedido aguardando o código por e-mail.
type AlteracaoPendente struct {
	ID            uuid.UUID `json:"id"`
	Chave         string    `json:"chave"`
	ValorAnterior float64   `json:"valor_anterior"`
	ValorNovo     float64   `json:"valor_novo"`
}

// AlteracaoAplicada é o resultado de uma alteração confirmada e salva (base dos avisos).
type AlteracaoAplicada struct {
	Chave           string    `json:"chave"`
	Modulo          string    `json:"modulo"`
	Descricao       string    `json:"descricao"`
	ValorAnterior   float64   `json:"valor_anterior"`
	ValorNovo       float64   `json:"valor_novo"`
	Versao          int       `json:"versao"`
	AlteradoPor     uuid.UUID `json:"-"`
	AlteradoPorNome string    `json:"-"`
	Em              time.Time `json:"em"`
	Motivo          string    `json:"-"`
}

// GarantirPrecosIniciais carrega no banco os valores iniciais do catálogo,
// apenas das chaves que ainda não existem (depois disso o banco é a fonte dos
// preços vigentes). Cada chave nasce na versão 1, sem autor.
func (s *Servico) GarantirPrecosIniciais(ctx context.Context) error {
	tx, err := s.dbx().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, k := range ChavesDePreco() {
		var inserida string
		err := tx.QueryRowxContext(ctx, `INSERT INTO modulos_precos (chave, valor, versao) VALUES ($1,$2,1) ON CONFLICT (chave) DO NOTHING RETURNING chave`, k, PrecosIniciais[k]).Scan(&inserida)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO modulos_precos_versoes (chave, versao, valor_anterior, valor_novo, motivo) VALUES ($1,1,NULL,$2,'valor inicial do catálogo')`, k, PrecosIniciais[k]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PrecosVigentes lê os preços vigentes (o que as cotações e cobranças usam).
func (s *Servico) PrecosVigentes(ctx context.Context) (Precos, error) {
	rows, err := s.dbx().QueryxContext(ctx, `SELECT chave, valor::float8 FROM modulos_precos`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	p := Precos{}
	for rows.Next() {
		var k string
		var v float64
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		p[k] = v
	}
	return p, rows.Err()
}

// ListarPrecos devolve os preços editáveis com módulo e descrição (ordem do catálogo).
func (s *Servico) ListarPrecos(ctx context.Context) ([]PrecoVigente, error) {
	rows, err := s.dbx().QueryxContext(ctx, `SELECT chave, valor::float8, versao, atualizado_em FROM modulos_precos`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	porChave := map[string]PrecoVigente{}
	for rows.Next() {
		var p PrecoVigente
		if err := rows.Scan(&p.Chave, &p.Valor, &p.Versao, &p.AtualizadoEm); err != nil {
			return nil, err
		}
		p.Modulo, p.Descricao, _ = DescricaoChave(p.Chave)
		porChave[p.Chave] = p
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]PrecoVigente, 0, len(porChave))
	for _, k := range ChavesDePreco() {
		if p, ok := porChave[k]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// ListarVersoes devolve o histórico de um preço, da versão mais nova à mais antiga.
func (s *Servico) ListarVersoes(ctx context.Context, chave string, limit, offset int) ([]VersaoPreco, error) {
	if _, _, ok := DescricaoChave(chave); !ok {
		return nil, ErrChavePrecoDesconhecida
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	var out []VersaoPreco
	err := s.dbx().SelectContext(ctx, &out, `SELECT id, chave, versao, valor_anterior::float8 AS valor_anterior, valor_novo::float8 AS valor_novo,
		alterado_por::text AS alterado_por, alterado_por_nome, motivo, criado_em
		FROM modulos_precos_versoes WHERE chave = $1 ORDER BY versao DESC LIMIT $2 OFFSET $3`, chave, limit, offset)
	return out, err
}

// ValidarPedidoPreco confere chave, valor (validador monetário da Parte 8) e
// motivo, e devolve o preço atual.
func (s *Servico) ValidarPedidoPreco(ctx context.Context, chave string, valor float64, motivo string) (float64, error) {
	if _, _, ok := DescricaoChave(chave); !ok {
		return 0, ErrChavePrecoDesconhecida
	}
	if err := utils.ValidarValorMonetario("valor", valor); err != nil {
		return 0, err
	}
	motivo = strings.TrimSpace(motivo)
	if motivo == "" {
		return 0, ErrMotivoObrigatorio
	}
	if utf8.RuneCountInString(motivo) > MaxMotivoPreco {
		return 0, ErrMotivoLongo
	}
	var atual float64
	if err := s.dbx().GetContext(ctx, &atual, `SELECT valor::float8 FROM modulos_precos WHERE chave = $1`, chave); err != nil {
		return 0, err
	}
	if amountsIguais(atual, valor) {
		return 0, ErrPrecoIgualAoAtual
	}
	return atual, nil
}

func amountsIguais(a, b float64) bool { return arredondar(a) == arredondar(b) }

// RegistrarAlteracaoPendente guarda o pedido ligado ao desafio do código por
// e-mail. O preço NÃO muda aqui: só ConfirmarAlteracao o altera.
func (s *Servico) RegistrarAlteracaoPendente(ctx context.Context, adminID, desafioID uuid.UUID, chave string, valor float64, motivo string) (*AlteracaoPendente, error) {
	atual, err := s.ValidarPedidoPreco(ctx, chave, valor, motivo)
	if err != nil {
		return nil, err
	}
	a := &AlteracaoPendente{ID: uuid.New(), Chave: chave, ValorAnterior: atual, ValorNovo: arredondar(valor)}
	// Um pedido novo do mesmo administrador substitui o pendente anterior (o
	// código anterior já foi invalidado pelo desafio novo).
	if _, err := s.dbx().ExecContext(ctx, `DELETE FROM modulos_precos_alteracoes WHERE admin_id = $1 AND concluida_em IS NULL`, adminID); err != nil {
		return nil, err
	}
	_, err = s.dbx().ExecContext(ctx, `INSERT INTO modulos_precos_alteracoes (id, desafio_id, admin_id, chave, valor_anterior, valor_novo, motivo) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		a.ID, desafioID, adminID, chave, atual, a.ValorNovo, strings.TrimSpace(motivo))
	return a, err
}

// DesafioDaAlteracao devolve o desafio do código por e-mail do pedido pendente.
func (s *Servico) DesafioDaAlteracao(ctx context.Context, adminID, alteracaoID uuid.UUID) (uuid.UUID, error) {
	var d uuid.UUID
	err := s.dbx().GetContext(ctx, &d, `SELECT desafio_id FROM modulos_precos_alteracoes WHERE id = $1 AND admin_id = $2 AND concluida_em IS NULL`, alteracaoID, adminID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrAlteracaoNaoEncontrada
	}
	return d, err
}

// ConfirmarAlteracao aplica a alteração DEPOIS de o código ter sido verificado
// pelo chamador: cria a nova versão (sem apagar as anteriores), atualiza o preço
// vigente e audita, tudo numa transação. Os avisos só saem depois deste commit.
func (s *Servico) ConfirmarAlteracao(ctx context.Context, audit db.AuditContext, alteracaoID, adminID uuid.UUID, adminNome string) (*AlteracaoAplicada, error) {
	var res *AlteracaoAplicada
	err := s.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		var p struct {
			Chave         string  `db:"chave"`
			ValorAnterior float64 `db:"valor_anterior"`
			ValorNovo     float64 `db:"valor_novo"`
			Motivo        string  `db:"motivo"`
		}
		if err := tx.GetContext(ctx, &p, `SELECT chave, valor_anterior::float8 AS valor_anterior, valor_novo::float8 AS valor_novo, motivo
			FROM modulos_precos_alteracoes WHERE id = $1 AND admin_id = $2 AND concluida_em IS NULL FOR UPDATE`, alteracaoID, adminID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrAlteracaoNaoEncontrada
			}
			return err
		}
		var atual float64
		var versao int
		if err := tx.QueryRowxContext(ctx, `SELECT valor::float8, versao FROM modulos_precos WHERE chave = $1 FOR UPDATE`, p.Chave).Scan(&atual, &versao); err != nil {
			return err
		}
		if !amountsIguais(atual, p.ValorAnterior) {
			return ErrPrecoMudouNoMeioTempo
		}
		agora := s.agora()
		novaVersao := versao + 1
		if _, err := tx.ExecContext(ctx, `UPDATE modulos_precos SET valor = $2, versao = $3, atualizado_em = $4, atualizado_por = $5 WHERE chave = $1`,
			p.Chave, p.ValorNovo, novaVersao, agora, adminID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO modulos_precos_versoes (chave, versao, valor_anterior, valor_novo, alterado_por, alterado_por_nome, motivo, criado_em)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, p.Chave, novaVersao, atual, p.ValorNovo, adminID, adminNome, p.Motivo, agora); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE modulos_precos_alteracoes SET concluida_em = $2 WHERE id = $1`, alteracaoID, agora); err != nil {
			return err
		}
		mod, desc, _ := DescricaoChave(p.Chave)
		res = &AlteracaoAplicada{Chave: p.Chave, Modulo: mod, Descricao: desc, ValorAnterior: atual, ValorNovo: p.ValorNovo,
			Versao: novaVersao, AlteradoPor: adminID, AlteradoPorNome: adminNome, Em: agora, Motivo: p.Motivo}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeModuloPreco, EntidadeID: p.Chave, Acao: "ModuloPrecoAlterado",
			Antes:  map[string]any{"valor": atual, "versao": versao},
			Depois: map[string]any{"valor": p.ValorNovo, "versao": novaVersao},
			Motivo: p.Motivo,
		})
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// DestinatarioAviso é quem recebe um aviso de alteração de preço.
type DestinatarioAviso struct {
	ID     uuid.UUID `db:"id"`
	Nome   string    `db:"nome"`
	Email  string    `db:"email"`
	Codigo string    `db:"codigo"`
}

// OutrosFPP devolve os administradores FPP ativos, com e-mail verificado,
// exceto quem alterou o preço.
func (s *Servico) OutrosFPP(ctx context.Context, excetoID uuid.UUID) ([]DestinatarioAviso, error) {
	var out []DestinatarioAviso
	err := s.dbx().SelectContext(ctx, &out, `SELECT id, nome, email, '' AS codigo FROM projection_admins
		WHERE role = 'fpp' AND status = 'ativo' AND deleted_at IS NULL AND COALESCE(email,'') <> '' AND id <> $1
		  AND EXISTS (SELECT 1 FROM credenciais_conta cr WHERE cr.conta_tipo = 'admin' AND cr.conta_id = projection_admins.id AND cr.email_verificado)`, excetoID)
	return out, err
}

// AcademiasComModuloContratado devolve as academias com período PAGO em curso
// do módulo (demonstração não conta) e e-mail verificado.
func (s *Servico) AcademiasComModuloContratado(ctx context.Context, modulo string) ([]DestinatarioAviso, error) {
	var out []DestinatarioAviso
	err := s.dbx().SelectContext(ctx, &out, `SELECT DISTINCT a.id, a.nome, a.email, a.codigo_academia AS codigo
		FROM modulos_periodos p JOIN projection_academias a ON a.codigo_academia = p.codigo_academia
		WHERE p.modulo = $1 AND p.origem <> 'demonstracao' AND p.cancelado_em IS NULL AND p.inicio <= $2 AND p.fim > $2
		  AND a.deleted_at IS NULL AND COALESCE(a.email,'') <> ''
		  AND EXISTS (SELECT 1 FROM credenciais_conta cr WHERE cr.conta_tipo = 'academia' AND cr.conta_id = a.id AND cr.email_verificado)`, modulo, s.agora())
	return out, err
}

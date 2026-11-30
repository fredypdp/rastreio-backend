package cadastros

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"spuri/internal/db"
)

// Categorias de nota em CRUD (Tarefa 139, Parte 2B, entrega 2B-1; eram os
// eventos CategoriaNotaAdicionada e CategoriaNotaRemovida do agregado
// Academia). A tabela de registro é projection_categorias_nota, gravada aqui
// com auditoria em auditoria_crud na mesma transação.
//
// Só as academias do ensino superior criam categorias; as do ensino escolar
// usam as categorias fixas do sistema (quem confere é o handler).

const EntidadeCategoriaNota = "CategoriaNota"

const (
	CategoriaNotaAtiva   = "ativo"
	CategoriaNotaInativa = "inativo"
)

// CategoriaNota é uma categoria de nota configurada por uma academia superior.
// O Codigo é único por academia (UNIQUE codigo_academia + codigo).
type CategoriaNota struct {
	ID             uuid.UUID
	CodigoAcademia string
	Codigo         string
	Nome           string
	Descricao      *string
	AnosAcademicos []string
	Status         string
	AdicionadoPor  uuid.UUID
	Version        int
}

// NormalizarCodigoCategoriaNota deixa o código em minúsculas, com "_" no lugar
// de espaços, aceitando só letras minúsculas, números e "_".
func NormalizarCodigoCategoriaNota(codigo string) (string, error) {
	codigo = strings.TrimSpace(strings.ToLower(codigo))
	if codigo == "" {
		return "", regra("codigo da categoria não pode ser vazio")
	}
	var b strings.Builder
	ultimoUnderscore := false
	for _, r := range codigo {
		switch {
		case unicode.IsSpace(r):
			if !ultimoUnderscore {
				b.WriteRune('_')
				ultimoUnderscore = true
			}
		case unicode.IsLower(r) || unicode.IsNumber(r):
			b.WriteRune(r)
			ultimoUnderscore = false
		case r == '_':
			b.WriteRune(r)
			ultimoUnderscore = true
		default:
			return "", regra("codigo da categoria inválido: use apenas letras minúsculas, números, espaços ou underscore; espaços são convertidos para '_'")
		}
	}
	normalizado := strings.Trim(b.String(), "_")
	if normalizado == "" {
		return "", regra("codigo da categoria deve conter pelo menos uma letra ou número")
	}
	return normalizado, nil
}

// NovaCategoriaNota valida e monta a categoria (função pura).
func NovaCategoriaNota(codigoAcademia, codigo, nome string, descricao *string, anos []string, adicionadoPor uuid.UUID) (*CategoriaNota, error) {
	codigo, err := NormalizarCodigoCategoriaNota(codigo)
	if err != nil {
		return nil, err
	}
	nome = strings.TrimSpace(nome)
	if nome == "" {
		return nil, regra("nome da categoria não pode ser vazio")
	}
	if len(anos) == 0 {
		return nil, regra("anos_academicos da categoria não pode ser vazio")
	}
	for _, ano := range anos {
		if strings.TrimSpace(ano) == "" {
			return nil, regra("anos_academicos da categoria não pode conter valores vazios")
		}
	}
	if strings.TrimSpace(codigoAcademia) == "" {
		return nil, regra("codigo_academia é obrigatório")
	}
	return &CategoriaNota{
		ID: uuid.New(), CodigoAcademia: codigoAcademia, Codigo: codigo, Nome: nome, Descricao: descricao,
		AnosAcademicos: anos, Status: CategoriaNotaAtiva, AdicionadoPor: adicionadoPor,
	}, nil
}

// snapshot não usa a chave "codigo": ela é proibida na auditoria (pode ser
// código de verificação). O código da categoria vai como codigo_categoria.
func (c *CategoriaNota) snapshot() map[string]any {
	var descricao any
	if c.Descricao != nil {
		descricao = *c.Descricao
	}
	return map[string]any{
		"codigo_academia":  c.CodigoAcademia,
		"codigo_categoria": c.Codigo,
		"nome":             c.Nome,
		"descricao":        descricao,
		"anos_academicos":  c.AnosAcademicos,
		"status":           c.Status,
		"version":          c.Version,
	}
}

// CategoriasNotaRepo grava as categorias de nota, com auditoria na mesma
// transação.
type CategoriasNotaRepo struct{ client *db.Client }

func NovoCategoriasNotaRepo(client *db.Client) *CategoriasNotaRepo {
	return &CategoriasNotaRepo{client: client}
}

func categoriaJaExiste(codigo string) error {
	return regra("categoria '%s' já existe nesta academia", codigo)
}

// Adicionar cria a categoria e audita ("CategoriaNotaAdicionada").
//   - Código novo: insere.
//   - Código de uma categoria REMOVIDA: reativa com os dados novos (antes, o
//     evento deixava a linha inativa para sempre; ver o documento da Tarefa 139).
//   - Código de uma categoria ativa: erro de regra.
//
// Duas gravações simultâneas do mesmo código: a restrição UNIQUE
// (codigo_academia, codigo) garante que só uma vença.
func (r *CategoriasNotaRepo) Adicionar(ctx context.Context, audit db.AuditContext, c *CategoriaNota) error {
	return r.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if err := exigirAcademia(ctx, tx, c.CodigoAcademia); err != nil {
			return err
		}
		existente, err := carregarCategoriaNotaTx(ctx, tx, c.CodigoAcademia, c.Codigo)
		if err != nil && !errors.Is(err, ErrNaoEncontrado) {
			return err
		}
		anos, _ := json.Marshal(c.AnosAcademicos)
		var antes map[string]any
		switch {
		case existente != nil && existente.Status == CategoriaNotaAtiva:
			return categoriaJaExiste(c.Codigo)
		case existente != nil: // inativa: reativa
			antes = existente.snapshot()
			c.ID = existente.ID
			if err := tx.QueryRowxContext(ctx, `
				UPDATE projection_categorias_nota
				SET nome = $1, descricao = $2, anos_academicos = $3::jsonb, status = 'ativo', adicionado_por = $4,
				    version = version + 1
				WHERE id = $5 RETURNING version`,
				c.Nome, c.Descricao, string(anos), c.AdicionadoPor, c.ID).Scan(&c.Version); err != nil {
				return fmt.Errorf("reativar categoria de nota: %w", err)
			}
		default:
			if err := tx.QueryRowxContext(ctx, `
				INSERT INTO projection_categorias_nota
					(id, codigo_academia, codigo, nome, descricao, anos_academicos, status, adicionado_por, version)
				VALUES ($1, $2, $3, $4, $5, $6::jsonb, 'ativo', $7, 1) RETURNING version`,
				c.ID, c.CodigoAcademia, c.Codigo, c.Nome, c.Descricao, string(anos), c.AdicionadoPor).Scan(&c.Version); err != nil {
				var pgErr *pq.Error
				if errors.As(err, &pgErr) && pgErr.Code == "23505" {
					return categoriaJaExiste(c.Codigo)
				}
				return fmt.Errorf("inserir categoria de nota: %w", err)
			}
		}
		c.Status = CategoriaNotaAtiva
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeCategoriaNota, EntidadeID: c.ID.String(), AcademiaID: academiaDoAtor(audit),
			Acao: "CategoriaNotaAdicionada", Antes: antes, Depois: c.snapshot(),
		})
	})
}

// Remover inativa a categoria (remoção lógica) e audita ("CategoriaNotaRemovida").
// O código é normalizado como na criação. Categoria que não existe ou já foi
// removida: erro de regra.
func (r *CategoriasNotaRepo) Remover(ctx context.Context, audit db.AuditContext, codigoAcademia, codigo string) error {
	codigo, err := NormalizarCodigoCategoriaNota(codigo)
	if err != nil {
		return err
	}
	return r.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		c, err := carregarCategoriaNotaTx(ctx, tx, codigoAcademia, codigo)
		if errors.Is(err, ErrNaoEncontrado) || (err == nil && c.Status != CategoriaNotaAtiva) {
			return regra("categoria '%s' não existe nesta academia", codigo)
		}
		if err != nil {
			return err
		}
		antes := c.snapshot()
		if err := tx.QueryRowxContext(ctx, `
			UPDATE projection_categorias_nota SET status = 'inativo', version = version + 1
			WHERE id = $1 RETURNING version`, c.ID).Scan(&c.Version); err != nil {
			return fmt.Errorf("remover categoria de nota: %w", err)
		}
		c.Status = CategoriaNotaInativa
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeCategoriaNota, EntidadeID: c.ID.String(), AcademiaID: academiaDoAtor(audit),
			Acao: "CategoriaNotaRemovida", Antes: antes, Depois: c.snapshot(),
		})
	})
}

func carregarCategoriaNotaTx(ctx context.Context, tx *sqlx.Tx, codigoAcademia, codigo string) (*CategoriaNota, error) {
	var (
		c         CategoriaNota
		descricao *string
		anos      []byte
		por       uuid.NullUUID
	)
	err := tx.QueryRowxContext(ctx, `
		SELECT id, codigo_academia, codigo, nome, descricao, anos_academicos, status, adicionado_por, version
		FROM projection_categorias_nota
		WHERE codigo_academia = $1 AND codigo = $2 FOR UPDATE`, codigoAcademia, codigo).Scan(
		&c.ID, &c.CodigoAcademia, &c.Codigo, &c.Nome, &descricao, &anos, &c.Status, &por, &c.Version)
	if isNoRows(err) {
		return nil, ErrNaoEncontrado
	}
	if err != nil {
		return nil, fmt.Errorf("carregar categoria de nota: %w", err)
	}
	c.Descricao = descricao
	if por.Valid {
		c.AdicionadoPor = por.UUID
	}
	if err := json.Unmarshal(anos, &c.AnosAcademicos); err != nil {
		return nil, fmt.Errorf("decodificar anos_academicos: %w", err)
	}
	return &c, nil
}

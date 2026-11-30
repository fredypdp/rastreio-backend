package cadastros

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"spuri/internal/db"
	"spuri/internal/utils"
)

// Documentos extra em CRUD (Tarefa 139, Parte 2B, entrega 2B-1; era o agregado
// DocumentoExtra, com os eventos DocumentoExtraCriado/Atualizado/Desativado/
// Reativado). A tabela de registro é projection_documentos_extra, gravada aqui
// com auditoria em auditoria_crud na mesma transação.

const EntidadeDocumentoExtra = "DocumentoExtra"

// TiposDocumentoExtraPermitidos define os únicos valores aceitos para Tipo.
var TiposDocumentoExtraPermitidos = map[string]bool{"pdf": true, "jpg": true}

// MensagemRotuloDocumentoExtraRepetido é o erro de rótulo já usado por outro
// documento extra ATIVO da mesma academia (sem diferenciar maiúsculas).
const MensagemRotuloDocumentoExtraRepetido = "já existe um documento extra ativo com este rótulo"

// DocumentoExtra é a DEFINIÇÃO, mantida pela academia, de um documento
// adicional exigido (ou só oferecido) no cadastro do estudante, para um ou mais
// anos_academicos. Guarda só a definição, não os arquivos enviados pelos
// estudantes.
type DocumentoExtra struct {
	ID             uuid.UUID
	CodigoAcademia string
	Rotulo         string
	Tipo           string // "pdf" | "jpg"
	Obrigatorio    bool
	// AnosAcademicos: uma mesma definição pode valer para vários anos, de níveis
	// diferentes (ex.: 9_ano_fundamental e 1_ano_medio); o nível de cada ano é
	// derivado sob demanda, nunca guardado.
	AnosAcademicos []string
	Ativo          bool
	CriadoPor      uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Version        int
}

// NovoDocumentoExtra valida e monta a definição (função pura).
func NovoDocumentoExtra(codigoAcademia, rotulo, tipo string, obrigatorio bool, anos []string, criadoPor uuid.UUID) (*DocumentoExtra, error) {
	if strings.TrimSpace(codigoAcademia) == "" {
		return nil, regra("codigo_academia é obrigatório")
	}
	rotulo, tipo, anos, err := validarCamposDocumentoExtra(rotulo, tipo, anos)
	if err != nil {
		return nil, err
	}
	return &DocumentoExtra{
		ID: uuid.New(), CodigoAcademia: codigoAcademia, Rotulo: rotulo, Tipo: tipo,
		Obrigatorio: obrigatorio, AnosAcademicos: anos, Ativo: true, CriadoPor: criadoPor,
	}, nil
}

// Atualizar edita rótulo, tipo, obrigatoriedade e anos. Vale só daqui para
// frente: documentos já enviados mantêm o caminho e o tipo com que foram
// gravados.
func (d *DocumentoExtra) Atualizar(rotulo, tipo string, obrigatorio bool, anos []string) error {
	rotulo, tipo, anos, err := validarCamposDocumentoExtra(rotulo, tipo, anos)
	if err != nil {
		return err
	}
	d.Rotulo, d.Tipo, d.Obrigatorio, d.AnosAcademicos = rotulo, tipo, obrigatorio, anos
	return nil
}

// Desativar é remoção lógica: a definição continua existindo (documentos já
// enviados a referenciam) e só deixa de ser exigida em novos cadastros.
func (d *DocumentoExtra) Desativar() error {
	if !d.Ativo {
		return regra("documento extra já está inativo")
	}
	d.Ativo = false
	return nil
}

func (d *DocumentoExtra) Reativar() error {
	if d.Ativo {
		return regra("documento extra já está ativo")
	}
	d.Ativo = true
	return nil
}

func (d *DocumentoExtra) snapshot() map[string]any {
	return map[string]any{
		"codigo_academia": d.CodigoAcademia,
		"rotulo":          d.Rotulo,
		"tipo":            d.Tipo,
		"obrigatorio":     d.Obrigatorio,
		"anos_academicos": d.AnosAcademicos,
		"ativo":           d.Ativo,
		"version":         d.Version,
	}
}

// validarAnoAcademicoDocumentoExtra valida um ano_academico com os mesmos
// validadores por sufixo dos documentos fixos de matrícula.
func validarAnoAcademicoDocumentoExtra(ano string) error {
	switch {
	case strings.HasSuffix(ano, "_ano_fundamental"):
		return utils.ValidateAnoFundamental(ano)
	case strings.HasSuffix(ano, "_ano_medio"):
		return utils.ValidateAnoMedio(ano)
	case strings.HasSuffix(ano, "_ano_superior"):
		return utils.ValidateAnoSuperior(ano)
	default:
		return fmt.Errorf("use o formato N_ano_fundamental, N_ano_medio ou N_ano_superior")
	}
}

// validarCamposDocumentoExtra normaliza e valida rótulo, tipo e anos: pelo
// menos um ano, cada um validado, duplicados removidos e resultado ordenado
// (a comparação de dois conjuntos não depende da ordem enviada).
func validarCamposDocumentoExtra(rotulo, tipo string, anos []string) (string, string, []string, error) {
	rotulo = strings.TrimSpace(rotulo)
	if rotulo == "" {
		return "", "", nil, regra("rotulo é obrigatório")
	}
	if len(rotulo) > 150 {
		return "", "", nil, regra("rotulo deve ter no máximo 150 caracteres")
	}
	tipo = strings.TrimSpace(strings.ToLower(tipo))
	if !TiposDocumentoExtraPermitidos[tipo] {
		return "", "", nil, regra("tipo deve ser 'pdf' ou 'jpg'")
	}
	if len(anos) == 0 {
		return "", "", nil, regra("selecione ao menos um ano_academico")
	}
	vistos := make(map[string]bool, len(anos))
	normalizados := make([]string, 0, len(anos))
	for _, ano := range anos {
		ano = strings.TrimSpace(ano)
		if ano == "" {
			continue
		}
		if err := validarAnoAcademicoDocumentoExtra(ano); err != nil {
			return "", "", nil, regra("ano_academico inválido (%s): %v", ano, err)
		}
		if vistos[ano] {
			continue
		}
		vistos[ano] = true
		normalizados = append(normalizados, ano)
	}
	if len(normalizados) == 0 {
		return "", "", nil, regra("selecione ao menos um ano_academico")
	}
	sort.Strings(normalizados)
	return rotulo, tipo, normalizados, nil
}

// DocumentosExtraRepo grava os documentos extra, com auditoria na mesma
// transação.
type DocumentosExtraRepo struct{ client *db.Client }

func NovoDocumentosExtraRepo(client *db.Client) *DocumentosExtraRepo {
	return &DocumentosExtraRepo{client: client}
}

// traduzRotuloRepetido converte a violação do índice único de rótulo ativo
// (ux_documentos_extra_rotulo_ativo) no erro de regra que a API sempre devolveu.
// É a defesa de verdade contra duas gravações simultâneas com o mesmo rótulo.
func traduzRotuloRepetido(err error) error {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && strings.Contains(pgErr.Constraint, "ux_documentos_extra_rotulo_ativo") {
		return regra(MensagemRotuloDocumentoExtraRepetido)
	}
	return err
}

// Criar insere a definição e audita ("DocumentoExtraCriado"). A academia
// precisa existir. O rótulo repetido (entre os ativos) é recusado pelo índice
// único, mesmo com duas requisições ao mesmo tempo.
func (r *DocumentosExtraRepo) Criar(ctx context.Context, audit db.AuditContext, d *DocumentoExtra) error {
	return r.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		if err := exigirAcademia(ctx, tx, d.CodigoAcademia); err != nil {
			return err
		}
		anos, _ := json.Marshal(d.AnosAcademicos)
		err := tx.QueryRowxContext(ctx, `
			INSERT INTO projection_documentos_extra
				(id, codigo_academia, rotulo, tipo, obrigatorio, anos_academicos, ativo, criado_por, created_at, updated_at, version)
			VALUES ($1, $2, $3, $4, $5, $6::jsonb, true, $7, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1)
			RETURNING created_at, updated_at, version`,
			d.ID, d.CodigoAcademia, d.Rotulo, d.Tipo, d.Obrigatorio, string(anos), d.CriadoPor,
		).Scan(&d.CreatedAt, &d.UpdatedAt, &d.Version)
		if err != nil {
			return fmt.Errorf("inserir documento extra: %w", traduzRotuloRepetido(err))
		}
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeDocumentoExtra, EntidadeID: d.ID.String(), AcademiaID: academiaDoAtor(audit),
			Acao: "DocumentoExtraCriado", Depois: d.snapshot(),
		})
	})
}

// Alterar carrega a definição com bloqueio de linha, confere que é da academia
// informada, aplica fn (as regras de negócio), grava e audita com a ação dada
// ("DocumentoExtraAtualizado", "DocumentoExtraDesativado" ou
// "DocumentoExtraReativado"), com o estado anterior em "antes".
// Devolve ErrNaoEncontrado se não existir e ErrOutraAcademia se for de outra.
func (r *DocumentosExtraRepo) Alterar(ctx context.Context, audit db.AuditContext, id uuid.UUID, codigoAcademia, acao string,
	fn func(*DocumentoExtra) error) (*DocumentoExtra, error) {
	var resultado *DocumentoExtra
	err := r.client.ComAuditoria(ctx, audit, func(tx *sqlx.Tx, aud *db.Auditor) error {
		d, err := carregarDocumentoExtraTx(ctx, tx, id)
		if err != nil {
			return err
		}
		if d.CodigoAcademia != codigoAcademia {
			return ErrOutraAcademia
		}
		antes := d.snapshot()
		if err := fn(d); err != nil {
			return err
		}
		anos, _ := json.Marshal(d.AnosAcademicos)
		if err := tx.QueryRowxContext(ctx, `
			UPDATE projection_documentos_extra
			SET rotulo = $1, tipo = $2, obrigatorio = $3, anos_academicos = $4::jsonb, ativo = $5,
			    updated_at = CURRENT_TIMESTAMP, version = version + 1
			WHERE id = $6
			RETURNING updated_at, version`,
			d.Rotulo, d.Tipo, d.Obrigatorio, string(anos), d.Ativo, d.ID,
		).Scan(&d.UpdatedAt, &d.Version); err != nil {
			return fmt.Errorf("atualizar documento extra: %w", traduzRotuloRepetido(err))
		}
		resultado = d
		return aud.Registrar(ctx, db.EntradaAuditoria{
			EntidadeTipo: EntidadeDocumentoExtra, EntidadeID: d.ID.String(), AcademiaID: academiaDoAtor(audit),
			Acao: acao, Antes: antes, Depois: d.snapshot(),
		})
	})
	if err != nil {
		return nil, err
	}
	return resultado, nil
}

// Obter devolve a definição, ou ErrNaoEncontrado.
func (r *DocumentosExtraRepo) Obter(ctx context.Context, id uuid.UUID) (*DocumentoExtra, error) {
	tx, err := r.client.DB().BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	return carregarDocumentoExtraTx(ctx, tx, id)
}

func carregarDocumentoExtraTx(ctx context.Context, tx *sqlx.Tx, id uuid.UUID) (*DocumentoExtra, error) {
	var (
		d    DocumentoExtra
		anos []byte
	)
	err := tx.QueryRowxContext(ctx, `
		SELECT id, codigo_academia, rotulo, tipo, obrigatorio, anos_academicos, ativo, criado_por,
		       created_at, updated_at, version
		FROM projection_documentos_extra WHERE id = $1 FOR UPDATE`, id).Scan(
		&d.ID, &d.CodigoAcademia, &d.Rotulo, &d.Tipo, &d.Obrigatorio, &anos, &d.Ativo, &d.CriadoPor,
		&d.CreatedAt, &d.UpdatedAt, &d.Version)
	if isNoRows(err) {
		return nil, ErrNaoEncontrado
	}
	if err != nil {
		return nil, fmt.Errorf("carregar documento extra: %w", err)
	}
	if err := json.Unmarshal(anos, &d.AnosAcademicos); err != nil {
		return nil, fmt.Errorf("decodificar anos_academicos: %w", err)
	}
	return &d, nil
}

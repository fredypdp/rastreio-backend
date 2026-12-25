package projections

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// ContasProjection mantém projection_contas_pessoa (secretário, professor e
// encarregado) e as tabelas de vínculos: professor ↔ (turma, matéria) e
// encarregado ↔ educando. Plano de Atualizações, Parte 4.
type ContasProjection struct {
	client *db.Client
}

func NewContasProjection(client *db.Client) *ContasProjection {
	return &ContasProjection{client: client}
}

const tabelaContas = "projection_contas_pessoa"

// 2B-4, grupo 2: projection_contas_pessoa, projection_professor_vinculos e
// projection_encarregado_educandos deixaram de ser projeções. São o registro
// oficial das contas de pessoa (db.TabelasCRUD), gravado direto pelo repositório
// com auditoria (db/crud_contas.go). Esta struct ficou só com as consultas; não
// há mais Handle, Rebuild nem checkpoint.

// ============================================================================
// Consultas
// ============================================================================

// ContaDTO é a leitura de uma conta de secretário, professor ou encarregado.
type ContaDTO struct {
	ID               uuid.UUID  `json:"id"`
	Tipo             string     `json:"tipo"`
	Codigo           string     `json:"codigo"`
	Nome             string     `json:"nome"`
	Genero           string     `json:"genero"`
	DataNascimento   string     `json:"data_nascimento"`
	Email            *string    `json:"email,omitempty"`
	EmailVerificado  bool       `json:"email_verificado"`
	Telefone         string     `json:"telefone"`
	SenhaHash        string     `json:"-"`
	Status           string     `json:"status"`
	AcademiaID       *uuid.UUID `json:"academia_id,omitempty"`
	CodigoAcademia   *string    `json:"codigo_academia,omitempty"`
	Permissoes       []string   `json:"permissoes,omitempty"`
	DeveAlterarSenha bool       `json:"deve_alterar_senha"`
	DoisFatoresAtivo bool       `json:"dois_fatores_ativo"`
	CriadoPor        *uuid.UUID `json:"criado_por,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	// Parte 9: documento de identificação (só encarregado). Fora do JSON por
	// padrão: cada resposta decide o que mostra.
	Documento *aggregates.DocumentoIdentificacao `json:"-"`
}

// colunasConta lê as colunas de credencial de credenciais_conta (2B-2) através
// de fromContas (LEFT JOIN LATERAL), por isso o COALESCE.
const colunasConta = `id, tipo, codigo, nome, genero, to_char(data_nascimento,'YYYY-MM-DD'), email, COALESCE(email_verificado, FALSE), telefone,
	COALESCE(senha_hash, ''), status, academia_id, codigo_academia, permissoes, COALESCE(deve_alterar_senha, FALSE), COALESCE(dois_fatores_ativo, FALSE), criado_por, created_at,
	documento_tipo, documento_numero, documento_arquivo`

// fromContas é a tabela de contas com as credenciais anexadas.
var fromContas = tabelaContas + db.JoinCredenciais(tabelaContas+".tipo", tabelaContas+".id")

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanConta(row scanner) (*ContaDTO, error) {
	var c ContaDTO
	var email, codAcademia sql.NullString
	var academiaID, criadoPor, docTipo, docNumero sql.NullString
	var docArquivo []byte
	var perms pq.StringArray
	err := row.Scan(&c.ID, &c.Tipo, &c.Codigo, &c.Nome, &c.Genero, &c.DataNascimento, &email, &c.EmailVerificado, &c.Telefone,
		&c.SenhaHash, &c.Status, &academiaID, &codAcademia, &perms, &c.DeveAlterarSenha, &c.DoisFatoresAtivo, &criadoPor, &c.CreatedAt, &docTipo, &docNumero, &docArquivo)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if email.Valid {
		c.Email = &email.String
	}
	if codAcademia.Valid {
		c.CodigoAcademia = &codAcademia.String
	}
	if academiaID.Valid {
		if id, err := uuid.Parse(academiaID.String); err == nil {
			c.AcademiaID = &id
		}
	}
	if criadoPor.Valid {
		if id, err := uuid.Parse(criadoPor.String); err == nil {
			c.CriadoPor = &id
		}
	}
	c.Permissoes = []string(perms)
	if docTipo.Valid {
		c.Documento = &aggregates.DocumentoIdentificacao{Tipo: docTipo.String, Numero: docNumero.String}
		if len(docArquivo) > 0 {
			var a aggregates.DocumentoMatricula
			if err := json.Unmarshal(docArquivo, &a); err != nil {
				return nil, fmt.Errorf("documento do encarregado: %w", err)
			}
			if a.TemReferenciaArquivo() {
				c.Documento.Arquivo = &a
			}
		}
	}
	return &c, nil
}

// GetByID devolve a conta (qualquer status, inclusive deletada). tipo="" aceita qualquer tipo.
func (p *ContasProjection) GetByID(id uuid.UUID, tipo string) (*ContaDTO, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("UUID inválido")
	}
	q := `SELECT ` + colunasConta + ` FROM ` + fromContas + ` WHERE id = $1`
	args := []interface{}{id}
	if tipo != "" {
		q += ` AND tipo = $2`
		args = append(args, tipo)
	}
	return scanConta(p.client.DB().QueryRow(q, args...))
}

// GetByCodigoOrEmailParaLogin devolve a conta (não deletada) pelo código ou
// e-mail. Mesma regra das demais contas: o código vale sempre; o e-mail só
// depois de verificado (a decisão fica com o login, que sabe qual foi usado).
func (p *ContasProjection) GetByCodigoOrEmailParaLogin(identificador string) (*ContaDTO, error) {
	identificador = strings.TrimSpace(identificador)
	if identificador == "" {
		return nil, nil
	}
	return scanConta(p.client.DB().QueryRow(`SELECT `+colunasConta+` FROM `+fromContas+`
		WHERE status <> 'deletado' AND (UPPER(codigo) = UPPER($1) OR LOWER(email) = LOWER($1))
		ORDER BY (UPPER(codigo) = UPPER($1)) DESC LIMIT 1`, identificador))
}

// GetByEmail devolve a conta não deletada com o e-mail (qualquer tipo).
func (p *ContasProjection) GetByEmail(email string) (*ContaDTO, error) {
	return scanConta(p.client.DB().QueryRow(`SELECT `+colunasConta+` FROM `+fromContas+`
		WHERE LOWER(email) = LOWER($1) AND status <> 'deletado' LIMIT 1`, strings.TrimSpace(email)))
}

// GetEncarregadoPorContato procura um encarregado ativo pelo telefone OU e-mail
// (identificação do encarregado já existente no cadastro do estudante).
func (p *ContasProjection) GetEncarregadoPorContato(telefone, email string) (*ContaDTO, error) {
	telefone, email = strings.TrimSpace(telefone), strings.TrimSpace(email)
	if telefone == "" && email == "" {
		return nil, nil
	}
	return scanConta(p.client.DB().QueryRow(`SELECT `+colunasConta+` FROM `+fromContas+`
		WHERE tipo='encarregado' AND status <> 'deletado'
		  AND (($1 <> '' AND telefone = $1) OR ($2 <> '' AND LOWER(email) = LOWER($2)))
		ORDER BY created_at ASC LIMIT 1`, telefone, email))
}

// GetEncarregadoPorDocumento procura um encarregado (não deletado) pelo número
// do BI ou do passaporte.
func (p *ContasProjection) GetEncarregadoPorDocumento(tipo, numero string) (*ContaDTO, error) {
	if strings.TrimSpace(numero) == "" {
		return nil, nil
	}
	return scanConta(p.client.DB().QueryRow(`SELECT `+colunasConta+` FROM `+fromContas+`
		WHERE tipo='encarregado' AND status <> 'deletado'
		  AND documento_tipo = $1 AND lower(btrim(documento_numero)) = lower(btrim($2))
		LIMIT 1`, tipo, numero))
}

// GetEncarregadoPorCodigo acha um encarregado (não deletado) pelo código.
func (p *ContasProjection) GetEncarregadoPorCodigo(codigo string) (*ContaDTO, error) {
	return scanConta(p.client.DB().QueryRow(`SELECT `+colunasConta+` FROM `+fromContas+`
		WHERE tipo='encarregado' AND status <> 'deletado' AND codigo = $1`, codigo))
}

// ListarDaAcademia lista secretários ou professores (não deletados) da academia.
func (p *ContasProjection) ListarDaAcademia(tipo, codigoAcademia string) ([]ContaDTO, error) {
	rows, err := p.client.DB().Query(`SELECT `+colunasConta+` FROM `+fromContas+`
		WHERE tipo=$1 AND codigo_academia=$2 AND status <> 'deletado' ORDER BY nome ASC`, tipo, codigoAcademia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saida := []ContaDTO{}
	for rows.Next() {
		c, err := scanConta(rows)
		if err != nil {
			return nil, err
		}
		if c != nil {
			saida = append(saida, *c)
		}
	}
	return saida, rows.Err()
}

// ContaExiste diz se o código já existe (qualquer status), para a geração de códigos.
func (p *ContasProjection) CodigoExiste(codigo string) (bool, error) {
	var n int
	err := p.client.DB().QueryRow(`SELECT COUNT(*) FROM `+tabelaContas+` WHERE codigo=$1`, codigo).Scan(&n)
	return n > 0, err
}

// VinculoProfessorDTO é um vínculo ativo professor ↔ (turma, matéria).
type VinculoProfessorDTO struct {
	ID             uuid.UUID `json:"id"`
	ProfessorID    uuid.UUID `json:"professor_id"`
	CodigoAcademia string    `json:"codigo_academia"`
	CodigoTurma    string    `json:"codigo_turma"`
	MateriaID      uuid.UUID `json:"materia_id"`
	AtribuidoEm    time.Time `json:"atribuido_em"`
}

// VinculosDoProfessor lista os vínculos ATIVOS do professor.
func (p *ContasProjection) VinculosDoProfessor(professorID uuid.UUID) ([]VinculoProfessorDTO, error) {
	rows, err := p.client.DB().Query(`SELECT id, professor_id, codigo_academia, codigo_turma, materia_id, atribuido_em
		FROM projection_professor_vinculos WHERE professor_id=$1 AND removido_em IS NULL ORDER BY codigo_turma, atribuido_em`, professorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saida := []VinculoProfessorDTO{}
	for rows.Next() {
		var v VinculoProfessorDTO
		if err := rows.Scan(&v.ID, &v.ProfessorID, &v.CodigoAcademia, &v.CodigoTurma, &v.MateriaID, &v.AtribuidoEm); err != nil {
			return nil, err
		}
		saida = append(saida, v)
	}
	return saida, rows.Err()
}

// VinculoPorID devolve um vínculo ativo (nil se não existe ou já foi removido).
func (p *ContasProjection) VinculoPorID(id uuid.UUID) (*VinculoProfessorDTO, error) {
	var v VinculoProfessorDTO
	err := p.client.DB().QueryRow(`SELECT id, professor_id, codigo_academia, codigo_turma, materia_id, atribuido_em
		FROM projection_professor_vinculos WHERE id=$1 AND removido_em IS NULL`, id).
		Scan(&v.ID, &v.ProfessorID, &v.CodigoAcademia, &v.CodigoTurma, &v.MateriaID, &v.AtribuidoEm)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &v, err
}

// ProfessorDoPar devolve o professor ativo que tem o par (turma, matéria), ou uuid.Nil.
func (p *ContasProjection) ProfessorDoPar(codigoAcademia, codigoTurma string, materiaID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := p.client.DB().QueryRow(`SELECT professor_id FROM projection_professor_vinculos
		WHERE codigo_academia=$1 AND codigo_turma=$2 AND materia_id=$3 AND removido_em IS NULL`, codigoAcademia, codigoTurma, materiaID).Scan(&id)
	if err == sql.ErrNoRows {
		return uuid.Nil, nil
	}
	return id, err
}

// EducandoDTO é um vínculo ativo encarregado ↔ estudante.
type EducandoDTO struct {
	EstudanteID     uuid.UUID `json:"estudante_id"`
	CodigoEstudante string    `json:"codigo_estudante"`
	Relacao         *string   `json:"relacao,omitempty"`
	RelacaoOutro    *string   `json:"relacao_outro,omitempty"`
	VinculadoEm     time.Time `json:"vinculado_em"`
}

// EducandosDoEncarregado lista os educandos ativos.
func (p *ContasProjection) EducandosDoEncarregado(encarregadoID uuid.UUID) ([]EducandoDTO, error) {
	rows, err := p.client.DB().Query(`SELECT estudante_id, codigo_estudante, relacao, relacao_outro, vinculado_em
		FROM projection_encarregado_educandos WHERE encarregado_id=$1 AND desvinculado_em IS NULL ORDER BY vinculado_em`, encarregadoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saida := []EducandoDTO{}
	for rows.Next() {
		var e EducandoDTO
		var rel, relOutro sql.NullString
		if err := rows.Scan(&e.EstudanteID, &e.CodigoEstudante, &rel, &relOutro, &e.VinculadoEm); err != nil {
			return nil, err
		}
		if rel.Valid {
			e.Relacao = &rel.String
		}
		if relOutro.Valid {
			e.RelacaoOutro = &relOutro.String
		}
		saida = append(saida, e)
	}
	return saida, rows.Err()
}

// EducandoAtivo devolve o vínculo ativo (nil se o encarregado não é encarregado do estudante).
func (p *ContasProjection) EducandoAtivo(encarregadoID uuid.UUID, codigoEstudante string) (*EducandoDTO, error) {
	var e EducandoDTO
	var rel, relOutro sql.NullString
	err := p.client.DB().QueryRow(`SELECT estudante_id, codigo_estudante, relacao, relacao_outro, vinculado_em
		FROM projection_encarregado_educandos
		WHERE encarregado_id=$1 AND UPPER(codigo_estudante)=UPPER($2) AND desvinculado_em IS NULL`, encarregadoID, codigoEstudante).
		Scan(&e.EstudanteID, &e.CodigoEstudante, &rel, &relOutro, &e.VinculadoEm)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if rel.Valid {
		e.Relacao = &rel.String
	}
	if relOutro.Valid {
		e.RelacaoOutro = &relOutro.String
	}
	return &e, nil
}

// EncarregadoDoEstudante devolve o encarregado ATIVO do estudante, ou nil.
func (p *ContasProjection) EncarregadoDoEstudante(estudanteID uuid.UUID) (*ContaDTO, error) {
	return scanConta(p.client.DB().QueryRow(`SELECT `+colunasConta+` FROM `+fromContas+`
		WHERE status <> 'deletado' AND id = (
			SELECT encarregado_id FROM projection_encarregado_educandos
			WHERE estudante_id=$1 AND desvinculado_em IS NULL LIMIT 1)`, estudanteID))
}

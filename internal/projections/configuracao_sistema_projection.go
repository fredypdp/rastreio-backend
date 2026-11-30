package projections

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"spuri/internal/db"
)

// ConfiguracaoSistemaProjection LÊ as configurações do sistema gravadas no
// banco (Parte 3 do Plano de Atualizações). Uma linha por chave; remover uma
// configuração marca definida = FALSE em vez de apagar a linha. Desde a Tarefa
// 139 (Parte 2B, entrega 2B-1) a tabela é de registro, gravada por
// internal/cadastros com auditoria: esta estrutura não tem mais Handle nem
// Rebuild e não está registrada no gestor de projeções.
type ConfiguracaoSistemaProjection struct{ client *db.Client }

func NewConfiguracaoSistemaProjection(c *db.Client) *ConfiguracaoSistemaProjection {
	return &ConfiguracaoSistemaProjection{c}
}

// ConfiguracaoSistemaLinha é uma configuração gravada no banco, sem segredo
// (o valor de segredo nem passa por esta projeção).
type ConfiguracaoSistemaLinha struct {
	Chave        string
	Definida     bool
	Valor        *string
	AtualizadoEm time.Time
	PorID        *uuid.UUID
	PorNome      *string
}

// Listar devolve as linhas da projeção por chave, com o nome de quem alterou.
func (p *ConfiguracaoSistemaProjection) Listar() (map[string]ConfiguracaoSistemaLinha, error) {
	rows, err := p.client.DB().Query(`
		SELECT c.chave, c.definida, c.valor, c.atualizado_em, c.atualizado_por, a.nome
		FROM projection_configuracao_sistema c
		LEFT JOIN projection_admins a ON a.id = c.atualizado_por`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]ConfiguracaoSistemaLinha{}
	for rows.Next() {
		var l ConfiguracaoSistemaLinha
		var valor, nome sql.NullString
		var por uuid.NullUUID
		if err := rows.Scan(&l.Chave, &l.Definida, &valor, &l.AtualizadoEm, &por, &nome); err != nil {
			return nil, err
		}
		if valor.Valid {
			l.Valor = &valor.String
		}
		if por.Valid {
			l.PorID = &por.UUID
		}
		if nome.Valid {
			l.PorNome = &nome.String
		}
		out[l.Chave] = l
	}
	return out, rows.Err()
}

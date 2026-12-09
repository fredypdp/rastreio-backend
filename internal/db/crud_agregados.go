package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/domain/aggregates"
)

// ============================================================================
// Agregados de conta gravados em tabela (Parte 2B, entrega 2B-4)
// ============================================================================
//
// Admin, e depois as contas de pessoa e a academia, SAÍRAM do ledger: não há
// mais evento gravado em spuri_ledger para eles. A tabela (projection_admins,
// ...) é o registro oficial (db.TabelasCRUD) e toda alteração é auditada em
// auditoria_crud, na MESMA transação (regra 17).
//
// O tipo continua sendo um agregado de domínio (aggregates.Admin etc.) por uma
// razão prática: as regras de transição (não reativar admin deletado, quem pode
// gerir quem, 2FA só com e-mail verificado...) ficam num lugar só, e os pontos
// de carga e gravação dos handlers não mudam: apoio.GetRepository(c).Load(id,
// "Admin") e SaveWithAudit. O que mudou é o que o repositório faz por baixo:
//
//   - Load lê a linha da tabela (e as credenciais de credenciais_conta), não o
//     ledger;
//   - Save/SaveWithAudit/SaveManyWithAudit aplicam o efeito de cada comando
//     levantado (o "evento" em memória) como UPDATE/INSERT na tabela e gravam
//     uma linha de auditoria por comando, tudo numa transação. Nada vai para o
//     ledger e nenhuma projeção reconstrói esses dados.
//
// Os "eventos" levantados pelos agregados convertidos são só a descrição, em
// memória, do que o comando fez: o nome vira a ação da auditoria e o conteúdo
// (sem segredos) vira o `depois`.

// armazenamentoCRUD é a persistência em tabela de um tipo de agregado.
type armazenamentoCRUD interface {
	// Carregar devolve o agregado com o estado lido da tabela, ou (nil, nil)
	// se não existir. As credenciais são hidratadas pelo repositório.
	Carregar(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (aggregates.Aggregate, error)
	// Snapshot devolve a linha como mapa, sem segredos, para a auditoria
	// (antes/depois). (nil, nil) se a linha não existe.
	Snapshot(ctx context.Context, q sqlx.QueryerContext, id uuid.UUID) (map[string]any, error)
	// Efeito aplica na tabela, dentro da transação, o efeito de um comando.
	Efeito(ctx context.Context, tx *sqlx.Tx, agg aggregates.Aggregate, ev aggregates.DomainEvent) error
	// AcademiaDaEntidade devolve o id da academia dona do dado (vazio = não se
	// aplica), para a auditoria.
	AcademiaDaEntidade(agg aggregates.Aggregate) string
}

var armazenamentosCRUD = map[string]armazenamentoCRUD{}

func registrarArmazenamentoCRUD(tipo string, s armazenamentoCRUD) { armazenamentosCRUD[tipo] = s }

// AgregadoGravadoEmTabela diz se o tipo de agregado já saiu do ledger (2B-4).
func AgregadoGravadoEmTabela(tipo string) bool {
	_, ok := armazenamentosCRUD[tipo]
	return ok
}

// ErrAgregadoCRUDNaoEncontrado é devolvido pelo Load de um tipo gravado em
// tabela quando o id não existe (a mesma mensagem do ledger).
func erroAgregadoNaoEncontrado(id uuid.UUID) error {
	return fmt.Errorf("agregado não encontrado: %s", id)
}

// ErrAgregadoCRUDSemLinha: o efeito de um comando não achou a linha a alterar.
var ErrAgregadoCRUDSemLinha = errors.New("agregado em tabela: linha não encontrada")

// carregarEmTabela é o Load dos tipos gravados em tabela.
func (r *AggregateRepository) carregarEmTabela(st armazenamentoCRUD, id uuid.UUID, tipo string) (aggregates.Aggregate, error) {
	agg, err := st.Carregar(r.ctx, r.eventStore.client.DB(), id)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar %s: %w", tipo, err)
	}
	if agg == nil {
		return nil, erroAgregadoNaoEncontrado(id)
	}
	if err := r.hidratarCredenciais(agg, id); err != nil {
		return nil, err
	}
	return agg, nil
}

// gravarEmTabelaTx aplica, na transação, os comandos pendentes do agregado e
// a auditoria correspondente. As credenciais pendentes são gravadas pelo
// chamador (persistirCredenciaisTx), depois.
func (r *AggregateRepository) gravarEmTabelaTx(ctx context.Context, tx *sqlx.Tx, st armazenamentoCRUD, agg aggregates.Aggregate, audit AuditContext) error {
	eventos := agg.GetUncommittedEvents()
	if len(eventos) == 0 {
		return nil
	}
	ator := r.ator
	if ator == nil {
		ator = audit.Ator
	}
	aud := NovoAuditor(tx, audit, ator)
	id := agg.GetID()
	tipo := agg.GetType()

	// Estado anterior da linha (trava a linha: dois comandos simultâneos no
	// mesmo agregado se enfileiram em vez de se atropelarem).
	antes, err := st.Snapshot(ctx, tx, id)
	if err != nil {
		return fmt.Errorf("auditoria %s: estado anterior: %w", tipo, err)
	}

	for _, ev := range eventos {
		if err := st.Efeito(ctx, tx, agg, ev); err != nil {
			return fmt.Errorf("%s %s: %w", tipo, ev.GetEventType(), err)
		}
	}
	depois, err := st.Snapshot(ctx, tx, id)
	if err != nil {
		return fmt.Errorf("auditoria %s: estado novo: %w", tipo, err)
	}

	for _, ev := range eventos {
		detalhe, motivo, err := detalheDoComando(ev)
		if err != nil {
			return err
		}
		entrada := EntradaAuditoria{
			EntidadeTipo: tipo,
			EntidadeID:   id.String(),
			AcademiaID:   st.AcademiaDaEntidade(agg),
			Acao:         ev.GetEventType(),
			Antes:        antes,
			Depois:       depois,
			Motivo:       motivo,
		}
		if len(detalhe) > 0 {
			// O que o comando carregava (ex.: a ação administrativa e os seus
			// detalhes) entra no depois, junto do estado da linha.
			combinado := map[string]any{"comando": detalhe}
			for k, v := range depois {
				combinado[k] = v
			}
			entrada.Depois = combinado
		}
		if err := aud.Registrar(ctx, entrada); err != nil {
			return err
		}
	}
	return nil
}

// camposDoEnvelope são os campos de BaseEvent que não dizem nada sobre o comando.
var camposDoEnvelope = map[string]bool{"EventType": true, "AggregateID": true, "Payload": true}

// detalheDoComando extrai o conteúdo do "evento" levantado, sem o envelope e
// sem chaves proibidas na auditoria (segredos nunca entram).
func detalheDoComando(ev aggregates.DomainEvent) (map[string]any, string, error) {
	bruto, err := ev.ToJSON()
	if err != nil {
		return nil, "", fmt.Errorf("auditoria: serializar comando %s: %w", ev.GetEventType(), err)
	}
	var m map[string]any
	if err := json.Unmarshal(bruto, &m); err != nil {
		return nil, "", fmt.Errorf("auditoria: ler comando %s: %w", ev.GetEventType(), err)
	}
	for k := range camposDoEnvelope {
		delete(m, k)
	}
	motivo := ""
	for _, k := range []string{"Motivo", "motivo"} {
		if v, ok := m[k].(string); ok {
			motivo = v
		}
	}
	return removerChavesProibidas(m).(map[string]any), motivo, nil
}

// removerChavesProibidas tira qualquer chave de ChavesProibidasAuditoria, em
// qualquer nível. Os detalhes de uma ação
// administrativa são livres; um segredo ali não pode derrubar a gravação nem
// vazar para a auditoria.
func removerChavesProibidas(no any) any {
	switch v := no.(type) {
	case map[string]any:
		for k, filho := range v {
			proibida := false
			for _, p := range ChavesProibidasAuditoria {
				if strings.EqualFold(k, p) {
					proibida = true
					break
				}
			}
			if proibida {
				// O auditor recusa até a presença da chave: ela sai por inteiro.
				delete(v, k)
				continue
			}
			v[k] = removerChavesProibidas(filho)
		}
		return v
	case []any:
		for i, filho := range v {
			v[i] = removerChavesProibidas(filho)
		}
		return v
	default:
		return no
	}
}

// efeitosEmTabelaDoEventoTx: alguns eventos que continuam no ledger (event
// sourcing) têm efeito sobre dados que já são tabela (2B-4):
//   - EstudanteDeletado encerra o vínculo do estudante com o encarregado (grupo 2);
//   - EstudanteCriadoComVinculo soma 1 em total_estudantes da academia (grupo 3).
//
// Roda na mesma transação que grava o evento.
func (r *AggregateRepository) efeitosEmTabelaDoEventoTx(ctx context.Context, tx *sqlx.Tx, audit AuditContext, ev aggregates.DomainEvent) error {
	switch ev.GetEventType() {
	case "EstudanteCriadoComVinculo":
		return contarEstudanteCriadoNaAcademiaTx(ctx, tx, ev)
	case "EstudanteDeletado":
	default:
		return nil
	}
	ator := r.ator
	if ator == nil {
		ator = audit.Ator
	}
	return encerrarVinculosDoEstudanteTx(ctx, tx, NovoAuditor(tx, audit, ator), ev.GetAggregateID(), time.Now())
}

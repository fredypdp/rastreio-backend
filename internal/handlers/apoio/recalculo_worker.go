package apoio

import (
	"log"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"spuri/internal/db"
)

// RecalculoWorker processa a fila durável de recálculos da avaliação final (Plano 2, Parte 2).
// Cada item espera as projeções de notas e faltas alcançarem o ledger e só então recalcula, para
// que a leitura seja consistente com o que o professor acabou de gravar.
type RecalculoWorker struct {
	client   *db.Client
	repo     *db.AggregateRepository
	interval time.Duration
	stop     chan struct{}
	// Depois deste tempo o item é processado mesmo que alguma projeção esteja atrasada.
	maxEspera time.Duration
	// Depois desta quantidade de falhas o item é abandonado e o erro fica registrado na fila.
	maxTentativas int
}

func NewRecalculoWorker(client *db.Client, repo *db.AggregateRepository) *RecalculoWorker {
	return &RecalculoWorker{client: client, repo: repo, interval: 3 * time.Second, stop: make(chan struct{}), maxEspera: 2 * time.Minute, maxTentativas: 20}
}

func (w *RecalculoWorker) Start() {
	go func() {
		t := time.NewTicker(w.interval)
		defer t.Stop()
		for {
			select {
			case <-w.stop:
				return
			case <-t.C:
				if n, err := w.ProcessarPendentes(true); err != nil {
					log.Printf("[recalculo-avf] erro ao processar fila: %v", err)
				} else if n > 0 {
					log.Printf("[recalculo-avf] %d recálculo(s) processado(s)", n)
				}
			}
		}
	}()
}

func (w *RecalculoWorker) Stop() { close(w.stop) }

func (w *RecalculoWorker) novoContexto() *gin.Context {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Set("dbClient", w.client)
	c.Set("repository", w.repo)
	return c
}

// ProcessarPendentes recalcula os itens prontos da fila. esperarProjecoes=false ignora a espera (testes
// que reconstroem as projeções à mão). Devolve quantos itens foram concluídos.
func (w *RecalculoWorker) ProcessarPendentes(esperarProjecoes bool) (int, error) {
	tx, err := w.client.DB().Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`
		SELECT id, codigo_estudante, codigo_academia, gatilho, criado_por, criado_por_tipo, ledger_ref, tentativas,
		       EXTRACT(EPOCH FROM (CURRENT_TIMESTAMP - created_at))::float8
		  FROM recalculo_avaliacao_final_pendente
		 WHERE processado_em IS NULL
		 ORDER BY id
		 LIMIT 20
		 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	type item struct {
		id              int64
		estudante, acad string
		gatilho, tipo   string
		autor           uuid.UUID
		ref             int64
		tentativas      int
		idadeSeg        float64
	}
	var itens []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.estudante, &it.acad, &it.gatilho, &it.autor, &it.tipo, &it.ref, &it.tentativas, &it.idadeSeg); err != nil {
			rows.Close()
			return 0, err
		}
		itens = append(itens, it)
	}
	rows.Close()
	feitos := 0
	for _, it := range itens {
		if esperarProjecoes {
			ok, err := ProjecoesAlcancaramLedger(w.client, it.ref)
			if err != nil {
				return feitos, err
			}
			if !ok && it.idadeSeg < w.maxEspera.Seconds() {
				continue
			}
		}
		res, err := RecalcularAvaliacaoFinalDoEstudante(w.novoContexto(), it.estudante, it.acad, it.gatilho, it.autor, it.tipo)
		if err != nil {
			log.Printf("[recalculo-avf] estudante=%s academia=%s: %v", it.estudante, it.acad, err)
			if it.tentativas+1 >= w.maxTentativas {
				log.Printf("[recalculo-avf] ABANDONADO após %d tentativas: estudante=%s academia=%s", it.tentativas+1, it.estudante, it.acad)
				_, _ = tx.Exec(`UPDATE recalculo_avaliacao_final_pendente SET tentativas = tentativas + 1, ultimo_erro = $2, processado_em = CURRENT_TIMESTAMP WHERE id = $1`, it.id, err.Error())
			} else {
				_, _ = tx.Exec(`UPDATE recalculo_avaliacao_final_pendente SET tentativas = tentativas + 1, ultimo_erro = $2 WHERE id = $1`, it.id, err.Error())
			}
			continue
		}
		if res != nil && res.Alterou {
			log.Printf("[recalculo-avf] estudante=%s academia=%s: %s", it.estudante, it.acad, res.Motivo)
		}
		if _, err := tx.Exec(`UPDATE recalculo_avaliacao_final_pendente SET processado_em = CURRENT_TIMESTAMP, ultimo_erro = NULL WHERE id = $1`, it.id); err != nil {
			return feitos, err
		}
		feitos++
	}
	return feitos, tx.Commit()
}

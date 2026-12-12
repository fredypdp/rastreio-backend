package facturacao

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Tarefas em segundo plano. SEM POLLING (NeonDB cobra por tempo ativo):
//
//   - as tarefas pendentes são carregadas por UMA consulta no arranque e
//     mantidas em memória; quem muda o estado de um documento agenda a tarefa
//     seguinte (Agendar);
//   - o laço dorme sem timer enquanto não há tarefas e, havendo, dorme até a
//     data da próxima (nunca em intervalo fixo);
//   - só uma tarefa devida toca o banco.
//
// Como a reconciliação de cobranças, supõe uma instância ativa: duas instâncias
// só duplicam tentativas, que são idempotentes (a reivindicação do documento é
// atómica no banco).

// Tipos de tarefa.
const (
	TarefaEmitir    = "emitir"    // tenta emitir um documento pendente
	TarefaVerificar = "verificar" // confere no Ulemo um documento incerto
	TarefaBackup    = "backup"    // guarda o PDF no Mega
	TarefaEmail     = "email"     // envia o documento por e-mail
)

// Tarefa identifica o que fazer e sobre o quê.
type Tarefa struct {
	Tipo string
	ID   uuid.UUID
}

type entradaFila struct {
	tarefa Tarefa
	quando time.Time
}

// Fila é a fila em memória das tarefas devidas.
type Fila struct {
	mu       sync.Mutex
	entradas map[Tarefa]time.Time
	acordar  chan struct{}
}

func novaFila() *Fila {
	return &Fila{entradas: map[Tarefa]time.Time{}, acordar: make(chan struct{}, 1)}
}

// agendar guarda a tarefa; reagendar a mesma tarefa mantém a data mais cedo.
func (f *Fila) agendar(t Tarefa, quando time.Time) {
	f.mu.Lock()
	if atual, ok := f.entradas[t]; !ok || quando.Before(atual) {
		f.entradas[t] = quando
	}
	f.mu.Unlock()
	select {
	case f.acordar <- struct{}{}:
	default:
	}
}

// proxima devolve a tarefa mais cedo sem a retirar.
func (f *Fila) proxima() (entradaFila, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var melhor entradaFila
	achou := false
	for t, q := range f.entradas {
		if !achou || q.Before(melhor.quando) {
			melhor, achou = entradaFila{tarefa: t, quando: q}, true
		}
	}
	return melhor, achou
}

func (f *Fila) retirar(t Tarefa) {
	f.mu.Lock()
	delete(f.entradas, t)
	f.mu.Unlock()
}

// Pendentes devolve quantas tarefas esperam (para testes e diagnóstico).
func (f *Fila) Pendentes() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.entradas)
}

// agendar é seguro quando a fila não foi iniciada (testes): não faz nada.
func (s *Servico) agendar(tipo string, id uuid.UUID, quando time.Time) {
	if s.fila != nil {
		s.fila.agendar(Tarefa{Tipo: tipo, ID: id}, quando)
	}
}

// PrepararFila cria a fila e agenda o que ficou pendente no banco (uma consulta
// por tipo, uma só vez). Documentos que estavam "emitindo" quando o processo
// parou ficam incertos: não se sabe se o Ulemo chegou a emitir.
func (s *Servico) PrepararFila(ctx context.Context) error {
	if s.fila == nil {
		s.fila = novaFila()
	}
	if _, err := s.dbx().ExecContext(ctx, `UPDATE facturacao_documentos SET estado = 'incerto', ultimo_erro = 'o processo parou durante a emissão: verificar no Ulemo antes de reenviar', atualizado_em = CURRENT_TIMESTAMP
		WHERE estado = 'emitindo'`); err != nil {
		return err
	}
	agora := s.agora()
	rows, err := s.dbx().QueryxContext(ctx, `SELECT id, estado, COALESCE(proxima_tentativa, CURRENT_TIMESTAMP) AS quando FROM facturacao_documentos WHERE estado IN ('pendente', 'incerto')`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id uuid.UUID
		var estado string
		var quando time.Time
		if err := rows.Scan(&id, &estado, &quando); err != nil {
			rows.Close()
			return err
		}
		if estado == EstadoIncerto {
			s.fila.agendar(Tarefa{TarefaVerificar, id}, agora)
		} else {
			s.fila.agendar(Tarefa{TarefaEmitir, id}, quando)
		}
	}
	rows.Close()
	rows, err = s.dbx().QueryxContext(ctx, `SELECT id, COALESCE(backup_proxima, CURRENT_TIMESTAMP) FROM facturacao_documentos WHERE estado = 'emitido' AND backup_estado = 'pendente'`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id uuid.UUID
		var quando time.Time
		if err := rows.Scan(&id, &quando); err != nil {
			rows.Close()
			return err
		}
		s.fila.agendar(Tarefa{TarefaBackup, id}, quando)
	}
	rows.Close()
	rows, err = s.dbx().QueryxContext(ctx, `SELECT id, COALESCE(proxima_tentativa, CURRENT_TIMESTAMP) FROM facturacao_envios_email WHERE estado = 'pendente'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var quando time.Time
		if err := rows.Scan(&id, &quando); err != nil {
			return err
		}
		s.fila.agendar(Tarefa{TarefaEmail, id}, quando)
	}
	return rows.Err()
}

// Executar roda o laço até o contexto terminar. Chame PrepararFila antes.
func (s *Servico) Executar(ctx context.Context) {
	if s.fila == nil {
		return
	}
	for {
		prox, ok := s.fila.proxima()
		if !ok {
			select {
			case <-s.fila.acordar:
				continue
			case <-ctx.Done():
				return
			}
		}
		if espera := prox.quando.Sub(s.agora()); espera > 0 {
			t := time.NewTimer(espera)
			select {
			case <-t.C:
			case <-s.fila.acordar:
				t.Stop()
				continue
			case <-ctx.Done():
				t.Stop()
				return
			}
		}
		s.fila.retirar(prox.tarefa)
		s.executarTarefa(ctx, prox.tarefa)
	}
}

// executarTarefa roda uma tarefa; falhas são registradas e a própria tarefa
// agenda a nova tentativa.
func (s *Servico) executarTarefa(ctx context.Context, t Tarefa) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[facturacao] pânico na tarefa %s %s: %v", t.Tipo, t.ID, r)
		}
	}()
	tctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	var err error
	switch t.Tipo {
	case TarefaEmitir:
		// Respeita o recuo: uma entrada antiga ou duplicada não adianta a tentativa.
		var proxima sql.NullTime
		if e := s.dbx().GetContext(tctx, &proxima, `SELECT proxima_tentativa FROM facturacao_documentos WHERE id = $1 AND estado = 'pendente'`, t.ID); e == nil && proxima.Valid && proxima.Time.After(s.agora()) {
			s.fila.agendar(t, proxima.Time)
			return
		}
		_, err = s.tentarEmissao(tctx, t.ID)
	case TarefaVerificar:
		err = s.verificarIncerto(tctx, t.ID)
	case TarefaBackup:
		err = s.guardarCopia(tctx, t.ID)
	case TarefaEmail:
		err = s.enviarEnvio(tctx, t.ID)
	}
	if err != nil {
		log.Printf("[facturacao] tarefa %s %s: %v", t.Tipo, t.ID, err)
	}
}

// recuo é o tempo até a próxima tentativa: 1 min, 5 min, 15 min, 1 h, 3 h, 6 h.
// Erros de configuração (chaves, licença) esperam pelo menos 1 hora.
func recuo(tentativas int, configuracao bool) time.Duration {
	tabela := []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, 3 * time.Hour, 6 * time.Hour}
	i := tentativas - 1
	if i < 0 {
		i = 0
	}
	if i >= len(tabela) {
		i = len(tabela) - 1
	}
	d := tabela[i]
	if configuracao && d < time.Hour {
		d = time.Hour
	}
	return d
}

// maxTentativas é o teto de tentativas antes de desistir (o documento passa a
// "falhou" e só sai dali por ação de quem emite).
const maxTentativas = 12

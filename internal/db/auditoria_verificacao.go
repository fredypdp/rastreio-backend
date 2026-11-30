package db

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

// ============================================================================
// Verificação global da auditoria_crud (Parte 2B, entrega 2B-0, Tarefa 138)
// ============================================================================
//
// O ledger confere a sua cadeia de hash antes de cada reconstrução e por
// estudante, a pedido (verify_hash_chain). A auditoria_crud tem a mesma defesa
// por entidade (verificar_cadeia_auditoria_crud, migration 142) mas ninguém a
// chamava sozinho. Esta rotina confere TODAS as cadeias e dá o alerta.
//
// POR QUE NÃO UM TEMPORIZADOR: o banco de produção (Neon, plano gratuito)
// suspende em 5 minutos e conta horas ativas; um temporizador acordaria o
// banco só para verificar (polling é proibido neste sistema). Em vez disso a
// verificação roda só quando o banco JÁ está acordado e no máximo uma vez por
// intervalo (padrão 24 h):
//
//   - na subida do servidor (o banco está acordado, acabou de migrar);
//   - depois de uma gravação auditada confirmada (ComAuditoria), via
//     SetAuditoriaWriteHook — o mesmo desenho do gancho do ledger.
//
// Se uma cadeia estiver quebrada, o alerta sai no log com a marca
// [SECURITY][ALERTA] e o resultado fica em /admin/metrics (integridade).

// CadeiaAuditoriaQuebrada descreve uma cadeia de auditoria que não confere.
type CadeiaAuditoriaQuebrada struct {
	EntidadeTipo string `json:"entidade_tipo"`
	EntidadeID   string `json:"entidade_id"`
	Sequencia    *int   `json:"sequencia,omitempty"`
	Mensagem     string `json:"mensagem"`
}

// ResultadoVerificacaoAuditoria é o resultado de uma verificação global.
type ResultadoVerificacaoAuditoria struct {
	VerificadoEm time.Time                 `json:"verificado_em"`
	Cadeias      int                       `json:"cadeias"`
	Quebradas    []CadeiaAuditoriaQuebrada `json:"quebradas"`
	Duracao      time.Duration             `json:"duracao"`
	// Erro é preenchido quando a própria verificação falhou (banco fora do ar,
	// por exemplo). Nesse caso nada se afirma sobre as cadeias.
	Erro string `json:"erro,omitempty"`
}

// Integra diz se a verificação rodou e nenhuma cadeia está quebrada.
func (r ResultadoVerificacaoAuditoria) Integra() bool {
	return r.Erro == "" && len(r.Quebradas) == 0
}

// VerificarTodasCadeiasAuditoria confere todas as cadeias da auditoria_crud
// (verificar_todas_cadeias_auditoria_crud, migration 147).
func (c *Client) VerificarTodasCadeiasAuditoria(ctx context.Context) (ResultadoVerificacaoAuditoria, error) {
	inicio := time.Now()
	var linhas []struct {
		EntidadeTipo string `db:"entidade_tipo"`
		EntidadeID   string `db:"entidade_id"`
		IsValid      bool   `db:"is_valid"`
		Sequencia    *int   `db:"quebrada_na_sequencia"`
		Message      string `db:"message"`
	}
	if err := c.db.SelectContext(ctx, &linhas, `
		SELECT entidade_tipo, entidade_id, is_valid, quebrada_na_sequencia, message
		FROM verificar_todas_cadeias_auditoria_crud()`); err != nil {
		return ResultadoVerificacaoAuditoria{}, fmt.Errorf("auditoria: verificar todas as cadeias: %w", err)
	}
	res := ResultadoVerificacaoAuditoria{VerificadoEm: time.Now().UTC(), Cadeias: len(linhas)}
	for _, l := range linhas {
		if !l.IsValid {
			res.Quebradas = append(res.Quebradas, CadeiaAuditoriaQuebrada{
				EntidadeTipo: l.EntidadeTipo, EntidadeID: l.EntidadeID,
				Sequencia: l.Sequencia, Mensagem: l.Message,
			})
		}
	}
	res.Duracao = time.Since(inicio)
	return res, nil
}

// IntervaloVerificacaoAuditoriaPadrao é o intervalo mínimo entre verificações.
const IntervaloVerificacaoAuditoriaPadrao = 24 * time.Hour

// VerificadorAuditoria roda a verificação global no máximo uma vez por
// intervalo, só quando alguém o notifica (banco já acordado).
type VerificadorAuditoria struct {
	client    *Client
	intervalo time.Duration
	agora     func() time.Time

	// Alerta é chamado com o resultado de TODA verificação concluída (íntegra
	// ou não); o padrão escreve no log. OnResultado permite ligar métricas.
	Alerta      func(ResultadoVerificacaoAuditoria)
	OnResultado func(ResultadoVerificacaoAuditoria)

	mu        sync.Mutex
	rodando   bool
	ultimaEm  time.Time // quando a última verificação COMEÇOU
	ultimo    ResultadoVerificacaoAuditoria
	temUltimo bool
}

// NovoVerificadorAuditoria cria o verificador. intervalo <= 0 desliga a
// verificação automática (Notificar não faz nada; VerificarAgora continua
// disponível).
func NovoVerificadorAuditoria(client *Client, intervalo time.Duration) *VerificadorAuditoria {
	return &VerificadorAuditoria{
		client: client, intervalo: intervalo, agora: time.Now,
		Alerta: alertaPadraoAuditoria,
	}
}

// Notificar avisa que o banco está acordado. Se já passou o intervalo desde a
// última verificação e nenhuma está em andamento, dispara uma em segundo plano.
// Nunca bloqueia e nunca falha.
func (v *VerificadorAuditoria) Notificar() {
	if v == nil || v.intervalo <= 0 {
		return
	}
	v.mu.Lock()
	vencida := v.ultimaEm.IsZero() || v.agora().Sub(v.ultimaEm) >= v.intervalo
	if v.rodando || !vencida {
		v.mu.Unlock()
		return
	}
	v.rodando = true
	v.ultimaEm = v.agora()
	v.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		v.executar(ctx)
	}()
}

// VerificarAgora roda a verificação de forma síncrona (ignora o intervalo).
func (v *VerificadorAuditoria) VerificarAgora(ctx context.Context) ResultadoVerificacaoAuditoria {
	v.mu.Lock()
	v.rodando = true
	v.ultimaEm = v.agora()
	v.mu.Unlock()
	return v.executar(ctx)
}

func (v *VerificadorAuditoria) executar(ctx context.Context) ResultadoVerificacaoAuditoria {
	res, err := v.client.VerificarTodasCadeiasAuditoria(ctx)
	if err != nil {
		res = ResultadoVerificacaoAuditoria{VerificadoEm: time.Now().UTC(), Erro: err.Error()}
	}
	v.mu.Lock()
	v.rodando = false
	v.ultimo, v.temUltimo = res, true
	v.mu.Unlock()

	if v.OnResultado != nil {
		v.OnResultado(res)
	}
	if v.Alerta != nil {
		v.Alerta(res)
	}
	return res
}

// Ultimo devolve o resultado da última verificação concluída, se houver.
func (v *VerificadorAuditoria) Ultimo() (ResultadoVerificacaoAuditoria, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.ultimo, v.temUltimo
}

func alertaPadraoAuditoria(r ResultadoVerificacaoAuditoria) {
	switch {
	case r.Erro != "":
		log.Printf("[ERROR] auditoria_crud: a verificação das cadeias falhou: %s", r.Erro)
	case len(r.Quebradas) > 0:
		detalhes := make([]string, 0, len(r.Quebradas))
		for i, q := range r.Quebradas {
			if i == 5 {
				detalhes = append(detalhes, fmt.Sprintf("... e mais %d", len(r.Quebradas)-5))
				break
			}
			detalhes = append(detalhes, fmt.Sprintf("%s/%s: %s", q.EntidadeTipo, q.EntidadeID, q.Mensagem))
		}
		log.Printf("[SECURITY][ALERTA] auditoria_crud: %d de %d cadeia(s) quebrada(s) — %s",
			len(r.Quebradas), r.Cadeias, strings.Join(detalhes, "; "))
	default:
		log.Printf("[INFO] auditoria_crud: %d cadeia(s) verificada(s), todas íntegras (%s)", r.Cadeias, r.Duracao.Round(time.Millisecond))
	}
}

// ---------------------------------------------------------------------------
// Gancho de escrita auditada (mesmo desenho de SetLedgerWriteHook)
// ---------------------------------------------------------------------------

var auditoriaWriteHook func()

// SetAuditoriaWriteHook registra o callback chamado depois de cada gravação
// auditada confirmada (ComAuditoria). Deve ser chamado uma única vez na
// inicialização do servidor. Passar nil desativa.
func SetAuditoriaWriteHook(fn func()) { auditoriaWriteHook = fn }

func notifyAuditoriaWritten() {
	if auditoriaWriteHook != nil {
		auditoriaWriteHook()
	}
}

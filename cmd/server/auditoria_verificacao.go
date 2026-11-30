package main

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"spuri/internal/db"
	"spuri/internal/monitoring"
)

// auditoriaVerificador é a verificação global das cadeias da auditoria_crud
// (Parte 2B, entrega 2B-0). Ver internal/db/auditoria_verificacao.go.
var auditoriaVerificador *db.VerificadorAuditoria

// intervaloVerificacaoAuditoria lê AUDITORIA_CRUD_VERIFICACAO_HORAS (padrão 24).
// 0 ou negativo desliga a verificação automática; valor inválido usa o padrão.
func intervaloVerificacaoAuditoria() time.Duration {
	bruto := strings.TrimSpace(os.Getenv("AUDITORIA_CRUD_VERIFICACAO_HORAS"))
	if bruto == "" {
		return db.IntervaloVerificacaoAuditoriaPadrao
	}
	horas, err := strconv.Atoi(bruto)
	if err != nil {
		log.Printf("[WARN] AUDITORIA_CRUD_VERIFICACAO_HORAS inválida (%q): usando %s", bruto, db.IntervaloVerificacaoAuditoriaPadrao)
		return db.IntervaloVerificacaoAuditoriaPadrao
	}
	if horas <= 0 {
		return 0
	}
	return time.Duration(horas) * time.Hour
}

// initVerificacaoAuditoria liga o verificador: resultado nas métricas, gancho
// de escrita auditada e uma primeira verificação na subida (o banco já está
// acordado). Nunca impede o servidor de subir.
func initVerificacaoAuditoria(client *db.Client) {
	intervalo := intervaloVerificacaoAuditoria()
	v := db.NovoVerificadorAuditoria(client, intervalo)
	v.OnResultado = func(r db.ResultadoVerificacaoAuditoria) {
		monitoring.GetMetrics().RecordIntegrity("auditoria_crud", monitoring.IntegrityStatus{
			OK: r.Integra(), Detalhe: detalheIntegridade(r),
			Verificados: r.Cadeias, Quebrados: len(r.Quebradas), VerificadoEm: r.VerificadoEm,
		})
	}
	auditoriaVerificador = v
	if intervalo <= 0 {
		log.Printf("[INFO] auditoria_crud: verificação automática das cadeias desligada (AUDITORIA_CRUD_VERIFICACAO_HORAS <= 0)")
		return
	}
	db.SetAuditoriaWriteHook(v.Notificar)
	v.Notificar() // primeira verificação, em segundo plano
}

func detalheIntegridade(r db.ResultadoVerificacaoAuditoria) string {
	switch {
	case r.Erro != "":
		return "a verificação falhou: " + r.Erro
	case len(r.Quebradas) > 0:
		q := r.Quebradas[0]
		return q.EntidadeTipo + "/" + q.EntidadeID + ": " + q.Mensagem
	}
	return "todas as cadeias íntegras"
}

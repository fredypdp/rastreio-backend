package facturacao

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"spuri/internal/db"
	"spuri/internal/facturacao/ulemosim"
	"spuri/internal/handlers/testsupport"
	"spuri/internal/storage"
)

// Integração real: PostgreSQL + servidor Ulemo simulado do contrato documentado.

type ambiente struct {
	t        *testing.T
	svc      *Servico
	sim      *ulemosim.Servidor
	client   *db.Client
	emails   *capturaEmail
	moduloOn atomic.Bool
	relogio  atomic.Int64 // desvio em segundos somado ao relógio do serviço
}

type email struct {
	Para, Assunto, Anexo string
	Bytes                int
}

type capturaEmail struct {
	mu       sync.Mutex
	enviados []email
	falhas   int // quantas chamadas devem falhar antes de funcionar
}

func (c *capturaEmail) enviar(ctx context.Context, para, nome, assunto, texto, html, anexoNome string, anexo []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falhas > 0 {
		c.falhas--
		return errors.New("brevo indisponível")
	}
	c.enviados = append(c.enviados, email{Para: para, Assunto: assunto, Anexo: anexoNome, Bytes: len(anexo)})
	return nil
}

func (c *capturaEmail) total() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.enviados)
}

func novoAmbiente(t *testing.T) *ambiente {
	t.Helper()
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("requer RUN_POSTGRES_INTEGRATION=1 e PostgreSQL")
	}
	t.Setenv("ENV", "test")
	t.Setenv("STORAGE_PROVIDER", "local")
	t.Setenv("MEGA_LOCAL_ROOT", t.TempDir())
	client := testsupport.IntegrationFinanceClient(t)
	sim := ulemosim.Novo()
	t.Cleanup(sim.Fechar)
	a := &ambiente{t: t, sim: sim, client: client, emails: &capturaEmail{}}
	a.moduloOn.Store(true)
	svc := NovoServico(client, &ClienteHTTP{BaseURL: sim.URL(), HTTP: &http.Client{Timeout: 5 * time.Second}})
	prov, err := storage.NewStorageProvider()
	if err != nil {
		t.Fatal(err)
	}
	svc.Armazenamento = func() storage.StorageProvider { return prov }
	svc.EnviarEmail = a.emails.enviar
	svc.EmailConfigurado = func() bool { return true }
	svc.ModuloAtivo = func(ctx context.Context, codigo string) (bool, error) { return a.moduloOn.Load(), nil }
	svc.agora = func() time.Time { return time.Now().Add(time.Duration(a.relogio.Load()) * time.Second) }
	a.svc = svc
	return a
}

type academiaT struct {
	ID     uuid.UUID
	Codigo string
	NIF    string
}

// novaAcademia cria uma academia com e-mail verificado (ou não).
func (a *ambiente) novaAcademia(emailVerificado bool) academiaT {
	a.t.Helper()
	codigo := "FT" + testsupport.GeraDigitos(8)
	id := testsupport.SeedAcademiaParaCategoriaServico(a.t, a.client, codigo)
	mail := "escola" + testsupport.GeraDigitos(6) + "@exemplo.ao"
	if _, err := a.client.DB().Exec(`UPDATE projection_academias SET email = $2 WHERE id = $1`, id, mail); err != nil {
		a.t.Fatal(err)
	}
	if _, err := a.client.DB().Exec(`UPDATE credenciais_conta SET email_verificado = $2 WHERE conta_tipo = 'academia' AND conta_id = $1`, id, emailVerificado); err != nil {
		a.t.Fatal(err)
	}
	var nif string
	_ = a.client.DB().QueryRow(`SELECT nif FROM projection_academias WHERE id = $1`, id).Scan(&nif)
	return academiaT{ID: id, Codigo: codigo, NIF: nif}
}

func (a *ambiente) cobranca(contexto, academia string, payload map[string]any) uuid.UUID {
	a.t.Helper()
	id := uuid.New()
	raw, _ := json.Marshal(payload)
	var ac any
	if academia != "" {
		ac = academia
	}
	_, err := a.client.DB().Exec(`INSERT INTO financeiro_cobrancas (id, payload, contexto_tipo, codigo_academia, merchant_transaction_id)
		VALUES ($1, $2, $3, $4, $5)`, id, raw, contexto, ac, testsupport.GeraDigitos(12))
	if err != nil {
		a.t.Fatal(err)
	}
	return id
}

func (a *ambiente) cobrancaSpuriPaga(ac academiaT, valor float64) uuid.UUID {
	return a.cobranca("spuri", "", map[string]any{"status": "Success", "amount": valor, "description": "Módulo Facturação (mensal)", "academia_pagadora": ac.Codigo})
}

func (a *ambiente) cobrancaAcademia(ac academiaT, status string, valor float64, extra map[string]any) uuid.UUID {
	p := map[string]any{"status": status, "amount": valor, "description": "Propina", "mensalidades": []any{map[string]any{"ano_letivo": "2026_2027", "mes": 3}}}
	for k, v := range extra {
		p[k] = v
	}
	return a.cobranca("academia", ac.Codigo, p)
}

func (a *ambiente) marcarPaga(id uuid.UUID) {
	a.t.Helper()
	if _, err := a.client.DB().Exec(`UPDATE financeiro_cobrancas SET payload = jsonb_set(payload, '{status}', '"Success"') WHERE id = $1`, id); err != nil {
		a.t.Fatal(err)
	}
}

var (
	auditAcademia = func(ac academiaT) db.AuditContext {
		return db.AuditContext{UserID: ac.ID.String(), UserType: "academia", IP: "127.0.0.1"}
	}
	auditAdmin = db.AuditContext{UserID: uuid.NewString(), UserType: "admin", IP: "127.0.0.1"}
)

func escAcademia(ac academiaT) Escopo { return Escopo{Tipo: EmissorAcademia, Codigo: ac.Codigo} }

func (a *ambiente) credenciais(esc Escopo, audit db.AuditContext) {
	a.t.Helper()
	if _, err := a.svc.SalvarCredenciais(context.Background(), esc, CredenciaisInput{ChaveDistribuidor: "dist-valida-1", ChaveComerciante: "com-valida-1"}, audit, nil); err != nil {
		a.t.Fatalf("credenciais: %v", err)
	}
}

func (a *ambiente) doc(cobranca uuid.UUID, tipos ...string) docRow {
	a.t.Helper()
	var r docRow
	q := `SELECT ` + colunasDoc + ` FROM facturacao_documentos WHERE cobranca_id = $1`
	if len(tipos) > 0 {
		q += ` AND tipo = '` + tipos[0] + `'`
	}
	if err := a.svc.dbx().Get(&r, q, cobranca); err != nil {
		a.t.Fatalf("documento da cobrança %s: %v", cobranca, err)
	}
	return r
}

func (a *ambiente) contar(cobranca uuid.UUID) int {
	var n int
	if err := a.svc.dbx().Get(&n, `SELECT COUNT(*) FROM facturacao_documentos WHERE cobranca_id = $1`, cobranca); err != nil {
		a.t.Fatal(err)
	}
	return n
}

func ctx() context.Context { return context.Background() }

// ─── Spuri → academia: o caminho completo ──────────────────────────────────

func TestSpuriEmiteFRDoModuloEEntregaPorEmailEBackup(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	a.moduloOn.Store(false) // a emissão do Spuri não depende de módulo da academia
	cob := a.cobrancaSpuriPaga(ac, 5000)

	if err := a.svc.RegistrarPagamento(ctx(), cob); err != nil {
		t.Fatal(err)
	}
	d := a.doc(cob)
	if d.Tipo != TipoFacturaRecibo || d.Estado != EstadoPendente || d.EmissorTipo != EmissorSpuri || d.CodigoAcademia != ac.Codigo || d.ClienteNIF != ac.NIF || d.Valor != 5000 {
		t.Fatalf("registro inesperado: %+v", d)
	}
	if got, err := a.svc.tentarEmissao(ctx(), d.ID); err != nil || got.Estado != EstadoEmitido || !strings.HasPrefix(got.Numero, "FR/") {
		t.Fatalf("emissão: %v %+v", err, got)
	}
	docs := a.sim.Documentos()
	if len(docs) != 1 || docs[0].Tipo != "FR" || docs[0].NIF != ac.NIF || docs[0].Valor != 5000 {
		t.Fatalf("o Ulemo recebeu %+v", docs)
	}
	info := docs[0].Pedido["infoDocument"].(map[string]any)
	if info["referenciaInterna"] != d.Referencia {
		t.Fatalf("referência interna perdida: %v", info)
	}
	// NOR 14%: 5000 pagos = 4385,96 + imposto.
	art := docs[0].Pedido["artigosDoc"].([]any)[0].(map[string]any)
	if art["codigoImposto"] != "NOR" || art["grupoArtigo"] != "SG" {
		t.Fatalf("o Spuri emite com imposto normal: %v", art)
	}

	// Cópia de segurança.
	if err := a.svc.guardarCopia(ctx(), d.ID); err != nil {
		t.Fatal(err)
	}
	r := a.doc(cob)
	if r.BackupEstado != BackupGuardado || !strings.HasPrefix(r.BackupCaminho.String, "/Facturacao/spuri/") || len(r.BackupHash.String) != 64 {
		t.Fatalf("backup: %+v", r)
	}
	if pdf, err := a.svc.pdfDoDocumento(ctx(), r); err != nil || !strings.HasPrefix(string(pdf), "%PDF") {
		t.Fatalf("PDF do backup: %v", err)
	}
	baixados := a.sim.PDFsServidos()
	if _, err := a.svc.pdfDoDocumento(ctx(), r); err != nil || a.sim.PDFsServidos() != baixados {
		t.Fatal("com backup guardado o PDF vem do Mega, não do Ulemo")
	}

	// E-mail verificado da academia.
	var envio uuid.UUID
	if err := a.svc.dbx().Get(&envio, `SELECT id FROM facturacao_envios_email WHERE documento_id = $1 AND estado = 'pendente'`, d.ID); err != nil {
		t.Fatalf("envio pendente: %v", err)
	}
	if err := a.svc.enviarEnvio(ctx(), envio); err != nil {
		t.Fatal(err)
	}
	if a.emails.total() != 1 || !strings.Contains(a.emails.enviados[0].Assunto, r.Numero.String) || a.emails.enviados[0].Bytes == 0 || !strings.HasSuffix(a.emails.enviados[0].Anexo, ".pdf") {
		t.Fatalf("e-mail: %+v", a.emails.enviados)
	}
	// Reenviar o mesmo envio não duplica.
	_ = a.svc.enviarEnvio(ctx(), envio)
	if a.emails.total() != 1 {
		t.Fatal("um envio só sai uma vez")
	}
}

func TestRegistrarEEmitirDuasVezesNuncaDuplica(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	cob := a.cobrancaSpuriPaga(ac, 7000)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ { // o webhook, a consulta e a reconciliação podem chegar juntos
		wg.Add(1)
		go func() { defer wg.Done(); _ = a.svc.RegistrarPagamento(ctx(), cob) }()
	}
	wg.Wait()
	if a.contar(cob) != 1 {
		t.Fatalf("um comprovativo por cobrança, há %d", a.contar(cob))
	}
	d := a.doc(cob)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = a.svc.tentarEmissao(ctx(), d.ID) }()
	}
	wg.Wait()
	if n := len(a.sim.Documentos()); n != 1 {
		t.Fatalf("o Ulemo recebeu %d documentos para um pagamento", n)
	}
	if a.sim.PedidosRecebidos() != 1 {
		t.Fatalf("a reivindicação atómica deixa só uma tentativa chegar ao Ulemo, chegaram %d", a.sim.PedidosRecebidos())
	}
	_ = a.svc.RegistrarPagamento(ctx(), cob) // de novo, já emitido
	if a.contar(cob) != 1 || len(a.sim.Documentos()) != 1 {
		t.Fatal("registrar depois de emitido não cria outro")
	}
}

func TestSoUmPagamentoConfirmadoSemDuplicidadeGeraDocumento(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	casos := map[string]map[string]any{
		"em aberto":      {"status": "aguardando_pagamento", "amount": 5000.0, "academia_pagadora": ac.Codigo},
		"expirada":       {"status": "Expired", "amount": 5000.0, "academia_pagadora": ac.Codigo},
		"em duplicidade": {"status": "Success", "amount": 5000.0, "academia_pagadora": ac.Codigo, "pago_em_duplicidade": true},
		"divergente":     {"status": "Success", "amount": 5000.0, "academia_pagadora": ac.Codigo, "pagamento_divergente": true},
		"sem valor":      {"status": "Success", "amount": 0.0, "academia_pagadora": ac.Codigo},
		"sem academia":   {"status": "Success", "amount": 5000.0},
	}
	for nome, p := range casos {
		cob := a.cobranca("spuri", "", p)
		_ = a.svc.RegistrarPagamento(ctx(), cob)
		if a.contar(cob) != 0 {
			t.Errorf("%s: não devia gerar documento", nome)
		}
	}
	if len(a.sim.Documentos()) != 0 || a.sim.PedidosRecebidos() != 0 {
		t.Fatal("nada devia ir ao Ulemo")
	}
}

// ─── Módulo e credenciais da academia ──────────────────────────────────────

func TestAcademiaSemModuloNaoCriaReciboENaoHaRetroativoAoReativar(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	a.credenciais(escAcademia(ac), auditAcademia(ac))
	a.moduloOn.Store(false)
	cob := a.cobrancaAcademia(ac, "Success", 15000, nil)
	if err := a.svc.RegistrarPagamento(ctx(), cob); !errors.Is(err, ErrModuloInativo) {
		t.Fatalf("esperava ErrModuloInativo, recebi %v", err)
	}
	a.moduloOn.Store(true) // reativou depois: nada retroativo
	if a.contar(cob) != 0 || len(a.sim.Documentos()) != 0 {
		t.Fatal("pagamento feito com o módulo inativo nunca gera recibo depois")
	}
	nova := a.cobrancaAcademia(ac, "Success", 15000, nil)
	if err := a.svc.RegistrarPagamento(ctx(), nova); err != nil || a.contar(nova) != 1 {
		t.Fatalf("com o módulo ativo gera: %v", err)
	}
}

func TestSemCredenciaisModoManualEsperaAcaoDaAcademia(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	esc := escAcademia(ac)
	cob := a.cobrancaAcademia(ac, "Success", 15000, nil)
	_ = a.svc.RegistrarPagamento(ctx(), cob)
	d := a.doc(cob)
	if d.Estado != EstadoSemCredenciais {
		t.Fatalf("sem credenciais o documento espera: %s", d.Estado)
	}
	if got, _ := a.svc.tentarEmissao(ctx(), d.ID); got.Estado != EstadoSemCredenciais || a.sim.PedidosRecebidos() != 0 {
		t.Fatal("sem credenciais nada vai ao Ulemo")
	}
	if _, err := a.svc.ReemitirDocumento(ctx(), esc, d.ID, auditAcademia(ac), nil); !errors.Is(err, ErrSemCredenciais) {
		t.Fatalf("emitir sem credenciais: %v", err)
	}
	a.credenciais(esc, auditAcademia(ac)) // modo manual (padrão): configurar NÃO emite sozinho
	if a.doc(cob).Estado != EstadoSemCredenciais || a.sim.PedidosRecebidos() != 0 {
		t.Fatal("no modo manual configurar as credenciais não emite retroativamente")
	}
	em, err := a.svc.ReemitirDocumento(ctx(), esc, d.ID, auditAcademia(ac), nil)
	if err != nil || em.Estado != EstadoEmitido {
		t.Fatalf("emissão por ação da academia: %v %+v", err, em)
	}
	if len(a.sim.Documentos()) != 1 {
		t.Fatal("um documento no Ulemo")
	}
}

func TestSemCredenciaisModoAutomaticoEmiteAoConfigurar(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	esc := escAcademia(ac)
	if _, err := a.svc.SalvarConfiguracao(ctx(), esc, ConfigInput{ModoSemCredenciais: "automatico", ImpostoCodigo: "ISE", MotivoIsencao: "M11", GrupoArtigo: "SE"}, auditAcademia(ac), nil); err != nil {
		t.Fatal(err)
	}
	cob := a.cobrancaAcademia(ac, "Success", 15000, nil)
	_ = a.svc.RegistrarPagamento(ctx(), cob)
	d := a.doc(cob)
	if d.Estado != EstadoSemCredenciais {
		t.Fatalf("estado: %s", d.Estado)
	}
	a.credenciais(esc, auditAcademia(ac))
	if r := a.doc(cob); r.Estado != EstadoPendente {
		t.Fatalf("no modo automático configurar liberta o documento: %s", r.Estado)
	}
	if got, err := a.svc.tentarEmissao(ctx(), d.ID); err != nil || got.Estado != EstadoEmitido {
		t.Fatalf("%v %+v", err, got)
	}
	// Documento de origem "acao" nunca é libertado sozinho.
	f := a.cobrancaAcademia(ac, "aguardando_pagamento", 9000, nil)
	if _, err := a.svc.EmitirFactura(ctx(), esc, f, "", auditAcademia(ac), nil); err != nil {
		t.Fatal(err)
	}
}

func TestCredenciaisSaoValidadasNoUlemoCifradasEAuditadas(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	esc := escAcademia(ac)
	_, err := a.svc.SalvarCredenciais(ctx(), esc, CredenciaisInput{ChaveDistribuidor: "dist-errada-99", ChaveComerciante: "com-errada-99"}, auditAcademia(ac), nil)
	if !errors.Is(err, ErrCredenciaisInvalidas) {
		t.Fatalf("chaves recusadas pelo Ulemo: %v", err)
	}
	if e, _ := a.svc.ObterEmissor(ctx(), esc); e.CredenciaisConfiguradas {
		t.Fatal("chaves recusadas não são guardadas")
	}
	for _, in := range []CredenciaisInput{
		{ChaveDistribuidor: "curta", ChaveComerciante: "com-valida-1"},
		{ChaveDistribuidor: "tem espaço aqui", ChaveComerciante: "com-valida-1"},
		{ChaveDistribuidor: "dist-valida-1", ChaveComerciante: "com-valida-1", NumeroEstabelecimento: "../x"},
		{ChaveDistribuidor: "dist-valida-1", ChaveComerciante: "com-valida-1", IDUtilizador: -1},
	} {
		if _, err := a.svc.SalvarCredenciais(ctx(), esc, in, auditAcademia(ac), nil); !errors.Is(err, ErrConfiguracaoInvalida) {
			t.Errorf("%+v devia ser inválido: %v", in, err)
		}
	}
	a.sim.PermitirChaves("dist-NOVA-abcd1234", "com-NOVA-wxyz5678")
	e, err := a.svc.SalvarCredenciais(ctx(), esc, CredenciaisInput{ChaveDistribuidor: "dist-NOVA-abcd1234", ChaveComerciante: "com-NOVA-wxyz5678"}, auditAcademia(ac), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !e.CredenciaisConfiguradas || !e.CredenciaisValidas || e.ChaveDistribuidor != "****1234" || e.ChaveComerciante != "****5678" {
		t.Fatalf("visão pública: %+v", e)
	}
	b, _ := json.Marshal(e)
	if strings.Contains(string(b), "NOVA") {
		t.Fatalf("a resposta nunca devolve as chaves: %s", b)
	}
	// No banco só há texto cifrado, amarrado ao emissor e ao campo.
	var dist, com string
	var id uuid.UUID
	if err := a.svc.dbx().QueryRow(`SELECT id, chave_distribuidor_cif, chave_comerciante_cif FROM facturacao_emissores WHERE codigo_academia = $1`, ac.Codigo).Scan(&id, &dist, &com); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(dist+com, "NOVA") {
		t.Fatal("chaves em claro no banco")
	}
	row, _ := a.svc.carregarEmissor(ctx(), esc)
	if c, err := a.svc.credenciaisDoEmissor(row); err != nil || c.Distribuidor != "dist-NOVA-abcd1234" || c.Comerciante != "com-NOVA-wxyz5678" {
		t.Fatalf("decifrar: %v %+v", err, c)
	}
	// Trocar o texto cifrado entre campos não decifra (amarrado ao campo).
	row.DistCif.String = row.ComCif.String
	if _, err := a.svc.credenciaisDoEmissor(row); err == nil {
		t.Fatal("o texto cifrado de outro campo não pode decifrar")
	}
	// Auditoria: sem segredos.
	var depois string
	if err := a.svc.dbx().QueryRow(`SELECT COALESCE(depois::text,'') FROM auditoria_crud WHERE entidade_tipo = $1 AND entidade_id = $2 ORDER BY id DESC LIMIT 1`, EntidadeEmissor, id.String()).Scan(&depois); err != nil {
		t.Fatalf("auditoria: %v", err)
	}
	if strings.Contains(depois, "NOVA") || !strings.Contains(depois, "1234") {
		t.Fatalf("a auditoria guarda só a ponta da chave: %s", depois)
	}
	// Remover apaga as chaves e mantém o resto.
	e, err = a.svc.RemoverCredenciais(ctx(), esc, auditAcademia(ac), nil)
	if err != nil || e.CredenciaisConfiguradas {
		t.Fatalf("remover: %v %+v", err, e)
	}
	if _, err := a.svc.RemoverCredenciais(ctx(), esc, auditAcademia(ac), nil); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatal("remover duas vezes")
	}
}

func TestConfiguracaoFiscalValidadaEAuditada(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	esc := escAcademia(ac)
	e, err := a.svc.ObterEmissor(ctx(), esc)
	if err != nil || e.ModoSemCredenciais != ModoManual || e.ImpostoCodigo != "ISE" || e.MotivoIsencao == "" || e.GrupoArtigo != "SE" {
		t.Fatalf("padrão da academia: %v %+v", err, e)
	}
	sp, _ := a.svc.ObterEmissor(ctx(), Escopo{Tipo: EmissorSpuri})
	if sp.ImpostoCodigo != "NOR" || sp.GrupoArtigo != "SG" {
		t.Fatalf("padrão do Spuri: %+v", sp)
	}
	for _, in := range []ConfigInput{
		{ModoSemCredenciais: "talvez", ImpostoCodigo: "ISE", MotivoIsencao: "M11", GrupoArtigo: "SE"},
		{ModoSemCredenciais: "manual", ImpostoCodigo: "ISE", GrupoArtigo: "SE"},
		{ModoSemCredenciais: "manual", ImpostoCodigo: "NOR", MotivoIsencao: "M11", GrupoArtigo: "SG"},
	} {
		if _, err := a.svc.SalvarConfiguracao(ctx(), esc, in, auditAcademia(ac), nil); !errors.Is(err, ErrConfiguracaoInvalida) {
			t.Errorf("%+v: %v", in, err)
		}
	}
	e, err = a.svc.SalvarConfiguracao(ctx(), esc, ConfigInput{ModoSemCredenciais: "AUTOMATICO", ImpostoCodigo: "nor", GrupoArtigo: "se"}, auditAcademia(ac), nil)
	if err != nil || e.ModoSemCredenciais != ModoAutomatico || e.ImpostoCodigo != "NOR" || e.MotivoIsencao != "" {
		t.Fatalf("%v %+v", err, e)
	}
	var n int
	_ = a.svc.dbx().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo = $1 AND acao = 'FacturacaoConfiguracaoAlterada'`, EntidadeEmissor).Scan(&n)
	if n == 0 {
		t.Fatal("a alteração da configuração é auditada")
	}
	// Uma academia nunca mexe no emissor do Spuri nem em outra academia.
	outra := a.novaAcademia(true)
	if e2, _ := a.svc.ObterEmissor(ctx(), escAcademia(outra)); e2.ModoSemCredenciais != ModoManual {
		t.Fatal("a configuração de uma academia não vaza para outra")
	}
	if _, err := a.svc.SalvarConfiguracao(ctx(), Escopo{Tipo: EmissorAcademia}, ConfigInput{}, auditAcademia(ac), nil); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatal("escopo inválido")
	}
}

// ─── Falhas: nunca reenviar às cegas ───────────────────────────────────────

func (a *ambiente) pendenteDoSpuri(valor float64) (academiaT, uuid.UUID, uuid.UUID) {
	ac := a.novaAcademia(true)
	cob := a.cobrancaSpuriPaga(ac, valor)
	if err := a.svc.RegistrarPagamento(ctx(), cob); err != nil {
		a.t.Fatal(err)
	}
	return ac, cob, a.doc(cob).ID
}

func TestRecusaDefinitivaNaoRepeteSozinhaEReemiteDepoisDeCorrigida(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	_, cob, id := a.pendenteDoSpuri(6000)
	a.sim.FalharProximo(ulemosim.FalhaValidacao)
	got, _ := a.svc.tentarEmissao(ctx(), id)
	if got.Estado != EstadoFalhou || got.Tentativas != 1 || !strings.Contains(got.UltimoErro, "Estabelecimento") {
		t.Fatalf("recusa definitiva: %+v", got)
	}
	if again, _ := a.svc.tentarEmissao(ctx(), id); again.Estado != EstadoFalhou || a.sim.PedidosRecebidos() != 1 {
		t.Fatal("recusa definitiva não repete sozinha")
	}
	em, err := a.svc.ReemitirDocumento(ctx(), Escopo{Tipo: EmissorSpuri}, id, auditAdmin, nil)
	if err != nil || em.Estado != EstadoEmitido || len(a.sim.Documentos()) != 1 || a.doc(cob).Estado != EstadoEmitido {
		t.Fatalf("reemissão: %v %+v", err, em)
	}
}

func TestErroDeConfiguracaoEsperaUmaHoraSemDesistir(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	_, _, id := a.pendenteDoSpuri(6000)
	a.sim.FalharProximo(ulemosim.FalhaConfiguracao)
	got, _ := a.svc.tentarEmissao(ctx(), id)
	if got.Estado != EstadoPendente || got.ProximaTentativa == nil || time.Until(*got.ProximaTentativa) < 59*time.Minute {
		t.Fatalf("configuração errada espera pelo menos 1 hora: %+v", got)
	}
	// Antes da hora ninguém empurra: o laço só corre a tarefa na data.
	if a.sim.PedidosRecebidos() != 1 {
		t.Fatal("uma tentativa só")
	}
}

func TestRecusaDoUlemoAntesDeProcessarVoltaAPendenteSoDepoisDeVerificar(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	_, _, id := a.pendenteDoSpuri(6000)
	a.sim.FalharProximo(ulemosim.FalhaServidorAntes) // 500 sem processar
	got, _ := a.svc.tentarEmissao(ctx(), id)
	if got.Estado != EstadoIncerto {
		t.Fatalf("500 é incerto: %+v", got)
	}
	// Dentro dos 3 minutos ainda não se reenvia.
	if err := a.svc.verificarIncerto(ctx(), id); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.svc.obter(ctx(), id); r.Estado != EstadoIncerto {
		t.Fatal("cedo demais para concluir que não foi emitido")
	}
	a.relogio.Store(600) // passaram 10 minutos
	if err := a.svc.verificarIncerto(ctx(), id); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.svc.obter(ctx(), id); r.Estado != EstadoPendente || len(a.sim.Documentos()) != 0 {
		t.Fatalf("o Ulemo não tem o documento: reenvio seguro: %+v", r)
	}
	if got, _ := a.svc.tentarEmissao(ctx(), id); got.Estado != EstadoEmitido || len(a.sim.Documentos()) != 1 {
		t.Fatalf("segunda tentativa: %+v", got)
	}
}

func TestFalhaDepoisDeProcessarAdotaODocumentoSemReenviar(t *testing.T) {
	for _, falha := range []string{ulemosim.FalhaServidorDepois, ulemosim.FalhaCorteDepois} {
		t.Run(falha, func(t *testing.T) {
			a := novoAmbiente(t)
			a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
			_, _, id := a.pendenteDoSpuri(6500)
			a.sim.FalharProximo(falha)
			got, _ := a.svc.tentarEmissao(ctx(), id)
			if got.Estado != EstadoIncerto || len(a.sim.Documentos()) != 1 {
				t.Fatalf("o Ulemo emitiu mas a resposta perdeu-se: %+v", got)
			}
			a.relogio.Store(600)
			if err := a.svc.verificarIncerto(ctx(), id); err != nil {
				t.Fatal(err)
			}
			r, _ := a.svc.obter(ctx(), id)
			if r.Estado != EstadoEmitido || r.Numero != a.sim.Documentos()[0].Numero {
				t.Fatalf("adotar o documento que já existe no Ulemo: %+v", r)
			}
			if a.sim.PedidosRecebidos() != 1 || len(a.sim.Documentos()) != 1 {
				t.Fatalf("NUNCA reenviar: %d pedidos, %d documentos", a.sim.PedidosRecebidos(), len(a.sim.Documentos()))
			}
			var backup string
			_ = a.svc.dbx().QueryRow(`SELECT backup_estado FROM facturacao_documentos WHERE id = $1`, id).Scan(&backup)
			if backup != BackupPendente {
				t.Fatal("o documento adotado também vai para a cópia de segurança")
			}
		})
	}
}

func TestVariosCandidatosIguaisNoUlemoFicamParaDecisaoHumana(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	ac := a.novaAcademia(true)
	// Dois pagamentos iguais da mesma academia, ambos com a resposta perdida.
	var ids []uuid.UUID
	for i := 0; i < 2; i++ {
		cob := a.cobrancaSpuriPaga(ac, 4000)
		_ = a.svc.RegistrarPagamento(ctx(), cob)
		d := a.doc(cob)
		a.sim.FalharProximo(ulemosim.FalhaCorteDepois)
		_, _ = a.svc.tentarEmissao(ctx(), d.ID)
		ids = append(ids, d.ID)
	}
	a.relogio.Store(600)
	if err := a.svc.verificarIncerto(ctx(), ids[0]); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.svc.obter(ctx(), ids[0]); r.Estado != EstadoIncerto || !strings.Contains(r.UltimoErro, "vários") {
		t.Fatalf("dois candidatos iguais: só uma pessoa decide: %+v", r)
	}
	if len(a.sim.Documentos()) != 2 || a.sim.PedidosRecebidos() != 2 {
		t.Fatal("nada foi reenviado")
	}
	if _, err := a.svc.ReemitirDocumento(ctx(), Escopo{Tipo: EmissorSpuri}, ids[0], auditAdmin, nil); !errors.Is(err, ErrEstadoInvalido) {
		t.Fatalf("incerto sem confirmação não reemite: %v", err)
	}
}

func TestProcessoQueParouDuranteAEmissaoDeixaDocumentoIncerto(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	_, _, id := a.pendenteDoSpuri(6000)
	if _, err := a.svc.dbx().Exec(`UPDATE facturacao_documentos SET estado = 'emitindo' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if err := a.svc.PrepararFila(ctx()); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.svc.obter(ctx(), id); r.Estado != EstadoIncerto {
		t.Fatalf("emitindo no arranque = incerto: %s", r.Estado)
	}
	if a.sim.PedidosRecebidos() != 0 {
		t.Fatal("o arranque não envia nada")
	}
}

// ─── A fila (sem polling) faz o trabalho sozinha ───────────────────────────

// limparPendencias encerra o que testes anteriores deixaram pendente no banco
// compartilhado, para a fila deste teste só ver o seu próprio trabalho.
func (a *ambiente) limparPendencias() {
	a.t.Helper()
	for _, q := range []string{
		`UPDATE facturacao_documentos SET estado = 'falhou' WHERE estado IN ('pendente', 'incerto', 'sem_credenciais', 'emitindo')`,
		`UPDATE facturacao_documentos SET backup_estado = 'falhou' WHERE backup_estado = 'pendente'`,
		`UPDATE facturacao_envios_email SET estado = 'falhou' WHERE estado = 'pendente'`,
	} {
		if _, err := a.svc.dbx().Exec(q); err != nil {
			a.t.Fatal(err)
		}
	}
}

func TestFilaEmiteGuardaEEnviaSemNinguemPedir(t *testing.T) {
	a := novoAmbiente(t)
	a.limparPendencias()
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	if err := a.svc.PrepararFila(ctx()); err != nil {
		t.Fatal(err)
	}
	c, cancel := context.WithCancel(ctx())
	defer cancel()
	done := make(chan struct{})
	go func() { a.svc.Executar(c); close(done) }()
	ac := a.novaAcademia(true)
	cob := a.cobrancaSpuriPaga(ac, 8000)
	if err := a.svc.RegistrarPagamento(ctx(), cob); err != nil {
		t.Fatal(err)
	}
	esperar(t, 10*time.Second, func() bool {
		r := a.doc(cob)
		return r.Estado == EstadoEmitido && r.BackupEstado == BackupGuardado && a.emails.total() == 1
	}, "emitir, guardar a cópia e enviar o e-mail em segundo plano")
	if len(a.sim.Documentos()) != 1 {
		t.Fatal("um documento")
	}
	esperar(t, 2*time.Second, func() bool { return a.svc.fila.Pendentes() == 0 }, "fila vazia: o laço dorme sem timer")
	cancel()
	<-done
}

func esperar(t *testing.T, limite time.Duration, ok func() bool, o string) {
	t.Helper()
	fim := time.Now().Add(limite)
	for time.Now().Before(fim) {
		if ok() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("tempo esgotado a esperar: %s", o)
}

// ─── Factura, recibo com origem, nota de crédito ───────────────────────────

func TestFacturaDeUmaCobrancaEmAbertoDepoisOReciboLigadoAFactura(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	esc := escAcademia(ac)
	a.credenciais(esc, auditAcademia(ac))
	cob := a.cobrancaAcademia(ac, "aguardando_pagamento", 20000, nil)

	ft, err := a.svc.EmitirFactura(ctx(), esc, cob, "2027-01-31", auditAcademia(ac), nil)
	if err != nil || ft.Tipo != TipoFactura || ft.Estado != EstadoEmitido || !strings.HasPrefix(ft.Numero, "FT/") {
		t.Fatalf("factura: %v %+v", err, ft)
	}
	if info := a.sim.Documentos()[0].Pedido["infoDocument"].(map[string]any); info["dataVencimento"] != "2027-01-31" {
		t.Fatalf("vencimento: %v", info)
	}
	if _, err := a.svc.EmitirFactura(ctx(), esc, cob, "", auditAcademia(ac), nil); !errors.Is(err, ErrEstadoInvalido) {
		t.Fatalf("uma factura por cobrança: %v", err)
	}
	// Paga: o comprovativo passa a ser um RC ligado à factura, não uma FR (senão ficava em dobro).
	a.marcarPaga(cob)
	if err := a.svc.RegistrarPagamento(ctx(), cob); err != nil {
		t.Fatal(err)
	}
	rc := a.doc(cob, TipoRecibo)
	if !rc.DocumentoOrigemID.Valid || rc.DocumentoOrigemID.UUID != ft.ID {
		t.Fatalf("recibo sem origem: %+v", rc)
	}
	if got, err := a.svc.tentarEmissao(ctx(), rc.ID); err != nil || got.Estado != EstadoEmitido || !strings.HasPrefix(got.Numero, "RC/") {
		t.Fatalf("recibo: %v %+v", err, got)
	}
	docs := a.sim.Documentos()
	if len(docs) != 2 || docs[1].Pedido["infoDocument"].(map[string]any)["numeroDocOrigem"] != ft.Numero {
		t.Fatalf("o recibo cita a factura: %+v", docs)
	}
	var fr int
	_ = a.svc.dbx().QueryRow(`SELECT COUNT(*) FROM facturacao_documentos WHERE cobranca_id = $1 AND tipo = 'FR'`, cob).Scan(&fr)
	if fr != 0 {
		t.Fatal("com factura não há FR")
	}
	// Factura de uma cobrança paga ou de outra academia: recusada.
	paga := a.cobrancaAcademia(ac, "Success", 1000, nil)
	if _, err := a.svc.EmitirFactura(ctx(), esc, paga, "", auditAcademia(ac), nil); !errors.Is(err, ErrCobrancaInvalida) {
		t.Fatalf("cobrança paga: %v", err)
	}
	outra := a.novaAcademia(true)
	alheia := a.cobrancaAcademia(outra, "aguardando_pagamento", 1000, nil)
	if _, err := a.svc.EmitirFactura(ctx(), esc, alheia, "", auditAcademia(ac), nil); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("cobrança de outra academia: %v", err)
	}
	if _, err := a.svc.EmitirFactura(ctx(), esc, cob, "2020-01-01", auditAcademia(ac), nil); err == nil {
		t.Fatal("vencimento no passado")
	}
}

func TestReciboEsperaAFacturaDeOrigemSerEmitida(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	esc := escAcademia(ac)
	a.credenciais(esc, auditAcademia(ac))
	cob := a.cobrancaAcademia(ac, "aguardando_pagamento", 20000, nil)
	a.sim.FalharProximo(ulemosim.FalhaValidacao)
	ft, err := a.svc.EmitirFactura(ctx(), esc, cob, "", auditAcademia(ac), nil)
	if err != nil || ft.Estado != EstadoFalhou {
		t.Fatalf("a factura foi recusada: %v %+v", err, ft)
	}
	a.marcarPaga(cob)
	_ = a.svc.RegistrarPagamento(ctx(), cob)
	rc := a.doc(cob, TipoRecibo)
	got, _ := a.svc.tentarEmissao(ctx(), rc.ID)
	if got.Estado != EstadoFalhou || a.sim.PedidosRecebidos() != 1 {
		t.Fatalf("sem factura emitida não há recibo: %+v", got)
	}
	// Corrigida a factura, o recibo reemite com o número real.
	if _, err := a.svc.ReemitirDocumento(ctx(), esc, ft.ID, auditAcademia(ac), nil); err != nil {
		t.Fatal(err)
	}
	if got, err := a.svc.ReemitirDocumento(ctx(), esc, rc.ID, auditAcademia(ac), nil); err != nil || got.Estado != EstadoEmitido {
		t.Fatalf("%v %+v", err, got)
	}
}

func TestNotaDeCreditoNuncaPassaDoValorDoOriginalNemEmParalelo(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	ac := a.novaAcademia(true)
	esc := Escopo{Tipo: EmissorSpuri}
	emitirFR := func(v float64) Documento {
		cob := a.cobrancaSpuriPaga(ac, v)
		_ = a.svc.RegistrarPagamento(ctx(), cob)
		d, err := a.svc.tentarEmissao(ctx(), a.doc(cob).ID)
		if err != nil || d.Estado != EstadoEmitido {
			t.Fatalf("FR: %v %+v", err, d)
		}
		return d
	}
	fr := emitirFR(10000)
	nc, err := a.svc.EmitirNotaCredito(ctx(), esc, fr.ID, 4000, "RTF", "desconto concedido", auditAdmin, nil)
	if err != nil || nc.Tipo != TipoNotaCredito || nc.Estado != EstadoEmitido || !strings.HasPrefix(nc.Numero, "NC/") || nc.DocumentoOrigemID == nil || *nc.DocumentoOrigemID != fr.ID {
		t.Fatalf("NC parcial: %v %+v", err, nc)
	}
	if _, err := a.svc.EmitirNotaCredito(ctx(), esc, fr.ID, 6000.01, "RTF", "excesso", auditAdmin, nil); !errors.Is(err, ErrValorNotaCredito) {
		t.Fatalf("passa do que falta: %v", err)
	}
	if _, err := a.svc.EmitirNotaCredito(ctx(), esc, fr.ID, 6000, "ANL", "anulação do resto", auditAdmin, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := a.svc.EmitirNotaCredito(ctx(), esc, fr.ID, 0.01, "ANL", "mais um", auditAdmin, nil); !errors.Is(err, ErrValorNotaCredito) {
		t.Fatalf("tudo creditado: %v", err)
	}
	if d, _ := a.svc.ObterDocumento(ctx(), esc, fr.ID); d.TotalCreditado != 10000 {
		t.Fatalf("total creditado: %v", d.TotalCreditado)
	}
	// Em paralelo: dois pedidos de 8000 sobre 10000 — só um passa.
	fr2 := emitirFR(10000)
	var ok, recusadas int32
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := a.svc.EmitirNotaCredito(ctx(), esc, fr2.ID, 8000, "RTF", "paralelo", auditAdmin, nil); err == nil {
				atomic.AddInt32(&ok, 1)
			} else if errors.Is(err, ErrValorNotaCredito) {
				atomic.AddInt32(&recusadas, 1)
			}
		}()
	}
	wg.Wait()
	if ok != 1 || recusadas != 1 {
		t.Fatalf("o original fica travado: %d passaram, %d recusadas", ok, recusadas)
	}
	// Regras de entrada.
	for _, c := range []struct {
		v        float64
		m, causa string
	}{{100, "XX", "c"}, {100, "RTF", ""}, {100, "RTF", strings.Repeat("c", 61)}, {0, "RTF", "c"}, {-5, "RTF", "c"}, {10.123, "RTF", "c"}} {
		if _, err := a.svc.EmitirNotaCredito(ctx(), esc, fr2.ID, c.v, c.m, c.causa, auditAdmin, nil); !errors.Is(err, ErrNotaCreditoInvalida) {
			t.Errorf("%+v devia ser inválida: %v", c, err)
		}
	}
	// Nota de crédito sobre nota de crédito, ou sobre documento não emitido, não existe.
	if _, err := a.svc.EmitirNotaCredito(ctx(), esc, nc.ID, 1, "RTF", "c", auditAdmin, nil); !errors.Is(err, ErrNotaCreditoInvalida) {
		t.Fatalf("NC sobre NC: %v", err)
	}
}

// ─── Imutabilidade ─────────────────────────────────────────────────────────

func TestDocumentoEmitidoEImutavelENuncaEApagado(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	_, cob, id := a.pendenteDoSpuri(5000)
	if _, err := a.svc.tentarEmissao(ctx(), id); err != nil {
		t.Fatal(err)
	}
	_ = cob
	proibidos := []string{
		`UPDATE facturacao_documentos SET valor = 1 WHERE id = $1`,
		`UPDATE facturacao_documentos SET numero = 'FR/99999' WHERE id = $1`,
		`UPDATE facturacao_documentos SET cliente_nif = '123' WHERE id = $1`,
		`UPDATE facturacao_documentos SET estado = 'pendente' WHERE id = $1`,
		`UPDATE facturacao_documentos SET pedido = '{}'::jsonb WHERE id = $1`,
		`UPDATE facturacao_documentos SET link_pdf = 'http://x' WHERE id = $1`,
		`UPDATE facturacao_documentos SET codigo_academia = 'OUTRA' WHERE id = $1`,
		`DELETE FROM facturacao_documentos WHERE id = $1`,
	}
	for _, q := range proibidos {
		if _, err := a.svc.dbx().Exec(q, id); err == nil {
			t.Errorf("devia ser recusado: %s", q)
		}
	}
	// O que é operacional continua a mudar.
	if _, err := a.svc.dbx().Exec(`UPDATE facturacao_documentos SET backup_estado = 'guardado', estado_fiscal = 'ACEITE' WHERE id = $1`, id); err != nil {
		t.Fatalf("o controle operacional muda: %v", err)
	}
	// Antes de emitido ainda se corrige (pendente → falhou → pendente).
	_, _, id2 := a.pendenteDoSpuri(5000)
	if _, err := a.svc.dbx().Exec(`UPDATE facturacao_documentos SET estado = 'falhou' WHERE id = $1`, id2); err != nil {
		t.Fatalf("antes de emitir o estado muda: %v", err)
	}
	// Nunca dois comprovativos por cobrança, nem dois números iguais.
	if _, err := a.svc.dbx().Exec(`INSERT INTO facturacao_documentos (id, emissor_tipo, codigo_academia, tipo, origem, cobranca_id, referencia_interna, valor, pedido, cliente_nome, cliente_nif)
		SELECT gen_random_uuid(), emissor_tipo, codigo_academia, 'FR', 'pagamento', cobranca_id, 'OUTRA-REF', valor, pedido, cliente_nome, cliente_nif FROM facturacao_documentos WHERE id = $1`, id); err == nil {
		t.Fatal("um comprovativo por cobrança (índice único)")
	}
	if _, err := a.svc.dbx().Exec(`INSERT INTO facturacao_documentos (id, emissor_tipo, codigo_academia, tipo, origem, estado, referencia_interna, valor, pedido, cliente_nome, cliente_nif, ulemo_id, numero, emitido_em, ambiente)
		SELECT gen_random_uuid(), emissor_tipo, codigo_academia, tipo, 'acao', 'emitido', 'OUTRA-REF-2', valor, pedido, cliente_nome, cliente_nif, ulemo_id, numero, emitido_em, ambiente FROM facturacao_documentos WHERE id = $1`, id); err == nil {
		t.Fatal("número repetido para o mesmo emissor (índice único)")
	}
}

// ─── Isolamento: quem vê e quem emite ──────────────────────────────────────

func TestEscoposSoVeemEOperamOQueELesPertence(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	acA, acB := a.novaAcademia(true), a.novaAcademia(true)
	a.credenciais(escAcademia(acA), auditAcademia(acA))
	a.credenciais(escAcademia(acB), auditAcademia(acB))

	// Recibo do Spuri para A e recibo da academia A (consumidor final).
	cobSp := a.cobrancaSpuriPaga(acA, 5000)
	_ = a.svc.RegistrarPagamento(ctx(), cobSp)
	dSp, _ := a.svc.tentarEmissao(ctx(), a.doc(cobSp).ID)
	cobA := a.cobrancaAcademia(acA, "Success", 15000, nil)
	_ = a.svc.RegistrarPagamento(ctx(), cobA)
	dA, _ := a.svc.tentarEmissao(ctx(), a.doc(cobA).ID)
	if dA.Estado != EstadoEmitido || dSp.Estado != EstadoEmitido {
		t.Fatal("emissões")
	}
	var cn, nif string
	_ = a.svc.dbx().QueryRow(`SELECT cliente_nome, cliente_nif FROM facturacao_documentos WHERE id = $1`, dA.ID).Scan(&cn, &nif)
	if nif != NIFConsumidorFinal || cn != "Consumidor final" {
		t.Fatalf("sem estudante nem NIF: consumidor final, recebi %q %q", cn, nif)
	}

	// A vê os dois; B não vê nenhum; o Spuri vê só o que emitiu.
	l, _ := a.svc.Listar(ctx(), escAcademia(acA), FiltroDocumentos{})
	if l.Total != 2 {
		t.Fatalf("a academia A vê o seu e o do Spuri: %d", l.Total)
	}
	if l, _ := a.svc.Listar(ctx(), escAcademia(acB), FiltroDocumentos{}); l.Total != 0 {
		t.Fatalf("B não vê nada: %d", l.Total)
	}
	sp, _ := a.svc.Listar(ctx(), Escopo{Tipo: EmissorSpuri}, FiltroDocumentos{CodigoAcademia: acA.Codigo})
	if sp.Total != 1 || sp.Documentos[0].ID != dSp.ID {
		t.Fatalf("o Spuri vê só o que emitiu: %+v", sp)
	}
	for _, id := range []uuid.UUID{dA.ID, dSp.ID} {
		if _, err := a.svc.ObterDocumento(ctx(), escAcademia(acB), id); !errors.Is(err, ErrNaoEncontrado) {
			t.Errorf("B não obtém %s: %v", id, err)
		}
		if _, _, err := a.svc.PDFDoDocumento(ctx(), escAcademia(acB), id); !errors.Is(err, ErrNaoEncontrado) {
			t.Errorf("B não baixa %s: %v", id, err)
		}
	}
	if _, err := a.svc.ObterDocumento(ctx(), Escopo{Tipo: EmissorSpuri}, dA.ID); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatal("o Spuri não vê documentos que a academia emitiu")
	}
	// A não vê os detalhes internos da emissão do Spuri (estado, erro, tentativas, cópia de segurança).
	if _, err := a.svc.dbx().Exec(`UPDATE facturacao_documentos SET backup_estado = 'falhou', backup_erro = 'mega fora' WHERE id = $1`, dSp.ID); err != nil {
		t.Fatal(err)
	}
	vistaA, _ := a.svc.ObterDocumento(ctx(), escAcademia(acA), dSp.ID)
	if vistaA.Estado != EstadoEmitido || vistaA.BackupEstado != BackupNaoAplicavel || vistaA.ReferenciaInterna != "" || vistaA.Ambiente != "" {
		t.Fatalf("a academia vê só o resultado do documento do Spuri: %+v", vistaA)
	}
	// Documento do Spuri ainda por emitir (com erro): a academia vê "a emitir" e nenhum erro.
	cobFalha := a.cobrancaSpuriPaga(acA, 3000)
	_ = a.svc.RegistrarPagamento(ctx(), cobFalha)
	dFalha := a.doc(cobFalha)
	a.sim.FalharProximo(ulemosim.FalhaValidacao)
	_, _ = a.svc.tentarEmissao(ctx(), dFalha.ID)
	if r := a.doc(cobFalha); r.Estado != EstadoFalhou || !r.UltimoErro.Valid {
		t.Fatalf("preparação: %+v", r)
	}
	vf, _ := a.svc.ObterDocumento(ctx(), escAcademia(acA), dFalha.ID)
	if vf.Estado != EstadoPendente || vf.UltimoErro != "" || vf.Tentativas != 0 {
		t.Fatalf("a academia não vê o erro da emissão do Spuri: %+v", vf)
	}
	lst, _ := a.svc.Listar(ctx(), escAcademia(acA), FiltroDocumentos{})
	for _, d := range lst.Documentos {
		if d.EmissorTipo == EmissorSpuri && (d.UltimoErro != "" || d.Estado == EstadoFalhou || d.Estado == EstadoSemCredenciais || d.Estado == EstadoIncerto) {
			t.Fatalf("a listagem também não: %+v", d)
		}
	}
	// O Spuri (FPP) vê tudo da sua emissão.
	if vs, _ := a.svc.ObterDocumento(ctx(), Escopo{Tipo: EmissorSpuri}, dFalha.ID); vs.Estado != EstadoFalhou || vs.UltimoErro == "" {
		t.Fatalf("o FPP vê o estado real: %+v", vs)
	}
	// A vê o PDF do documento do Spuri, mas não age sobre ele.
	if pdf, _, err := a.svc.PDFDoDocumento(ctx(), escAcademia(acA), dSp.ID); err != nil || !strings.HasPrefix(string(pdf), "%PDF") {
		t.Fatalf("A baixa o recibo do Spuri: %v", err)
	}
	if _, err := a.svc.EmitirNotaCredito(ctx(), escAcademia(acA), dSp.ID, 100, "RTF", "c", auditAcademia(acA), nil); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("a academia não credita um documento do Spuri: %v", err)
	}
	if _, err := a.svc.EmitirNotaCredito(ctx(), escAcademia(acB), dA.ID, 100, "RTF", "c", auditAcademia(acB), nil); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("B não credita o de A: %v", err)
	}
	if _, err := a.svc.EmitirNotaCredito(ctx(), Escopo{Tipo: EmissorSpuri}, dA.ID, 100, "RTF", "c", auditAdmin, nil); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("o Spuri não credita documentos de academia: %v", err)
	}
	if _, err := a.svc.ReemitirDocumento(ctx(), escAcademia(acB), dA.ID, auditAcademia(acB), nil); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatal("B não reemite o de A")
	}
	// Filtro de academia só vale para o Spuri.
	if l, _ := a.svc.Listar(ctx(), escAcademia(acA), FiltroDocumentos{CodigoAcademia: acB.Codigo}); l.Total != 3 {
		t.Fatal("o filtro por academia é ignorado numa academia (não vaza)")
	}
	if l, _ := a.svc.Listar(ctx(), Escopo{Tipo: EmissorSpuri}, FiltroDocumentos{CodigoAcademia: acB.Codigo}); l.Total != 0 {
		t.Fatal("filtro por academia no Spuri")
	}
}

func TestReciboDoPagamentoSoParaQuemPagou(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	acA, acB := a.novaAcademia(true), a.novaAcademia(true)
	a.credenciais(escAcademia(acA), auditAcademia(acA))
	est := testsupport.SeedEstudanteComAnoEscolar(a.t, a.client, acA.Codigo, "7_ano_fundamental")
	var codEst, nomeEst string
	_ = a.client.DB().QueryRow(`SELECT codigo_estudante, nome FROM projection_estudantes WHERE id = $1`, est).Scan(&codEst, &nomeEst)
	cob := a.cobrancaAcademia(acA, "Success", 15000, map[string]any{"codigo_estudante": codEst})
	_ = a.svc.RegistrarPagamento(ctx(), cob)
	r := a.doc(cob)
	if r.ClienteNome == "" || !strings.Contains(string(r.Pagador), codEst) {
		t.Fatalf("o estudante é o pagador: %+v", r)
	}
	if string(r.Pedido) == "" || !strings.Contains(string(r.Pedido), "Aluno: "+nomeEst) {
		t.Fatalf("o estudante vai na descrição do artigo: %s", r.Pedido)
	}
	em := Leitor{Tipo: "estudante", CodigoEstudante: codEst}
	if rec, err := a.svc.ReciboDaCobranca(ctx(), cob, em); err != nil || rec.Estado != "em_processamento" || rec.Disponivel {
		t.Fatalf("antes da emissão: %v %+v", err, rec)
	}
	_, _ = a.svc.tentarEmissao(ctx(), r.ID)
	rec, err := a.svc.ReciboDaCobranca(ctx(), cob, em)
	if err != nil || !rec.Disponivel || rec.Estado != "emitido" || !strings.HasPrefix(rec.Numero, "FR/") {
		t.Fatalf("recibo do estudante: %v %+v", err, rec)
	}
	if pdf, nome, err := a.svc.PDFDaCobranca(ctx(), cob, em); err != nil || !strings.HasPrefix(string(pdf), "%PDF") || !strings.HasSuffix(nome, ".pdf") || strings.Contains(nome, "/") {
		t.Fatalf("PDF do estudante: %v %q", err, nome)
	}
	// Outros: não existe.
	for nome, l := range map[string]Leitor{
		"outro estudante":   {Tipo: "estudante", CodigoEstudante: "E-OUTRO"},
		"outra academia":    {Tipo: "academia", CodigoAcademia: acB.Codigo},
		"estudante vazio":   {Tipo: "estudante"},
		"tipo desconhecido": {Tipo: "professor"},
	} {
		if _, err := a.svc.ReciboDaCobranca(ctx(), cob, l); !errors.Is(err, ErrNaoEncontrado) {
			t.Errorf("%s: %v", nome, err)
		}
		if _, _, err := a.svc.PDFDaCobranca(ctx(), cob, l); !errors.Is(err, ErrNaoEncontrado) {
			t.Errorf("%s (pdf): %v", nome, err)
		}
	}
	if rec, err := a.svc.ReciboDaCobranca(ctx(), cob, Leitor{Tipo: "academia", CodigoAcademia: acA.Codigo}); err != nil || !rec.Disponivel {
		t.Fatalf("a academia dona vê: %v", err)
	}
	if rec, err := a.svc.ReciboDaCobranca(ctx(), cob, Leitor{Tipo: "admin"}); err != nil || !rec.Disponivel {
		t.Fatalf("o FPP vê: %v", err)
	}
	// Em lote: só as do leitor aparecem.
	outra := a.cobrancaAcademia(acA, "Success", 1000, map[string]any{"codigo_estudante": "E-DE-OUTRO"})
	m, err := a.svc.RecibosDasCobrancas(ctx(), []uuid.UUID{cob, outra, uuid.New()}, em)
	if err != nil || len(m) != 1 || !m[cob.String()].Disponivel {
		t.Fatalf("lote: %v %+v", err, m)
	}
	if _, err := a.svc.RecibosDasCobrancas(ctx(), make([]uuid.UUID, 51), em); err == nil {
		t.Fatal("limite de 50")
	}
	// Academia que paga o Spuri vê o recibo do Spuri.
	cs := a.cobrancaSpuriPaga(acB, 5000)
	_ = a.svc.RegistrarPagamento(ctx(), cs)
	_, _ = a.svc.tentarEmissao(ctx(), a.doc(cs).ID)
	if rec, err := a.svc.ReciboDaCobranca(ctx(), cs, Leitor{Tipo: "academia", CodigoAcademia: acB.Codigo}); err != nil || !rec.Disponivel || rec.Emissor != EmissorSpuri {
		t.Fatalf("a academia vê o recibo do módulo que pagou: %v %+v", err, rec)
	}
	if _, err := a.svc.ReciboDaCobranca(ctx(), cs, Leitor{Tipo: "academia", CodigoAcademia: acA.Codigo}); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatal("outra academia não vê")
	}
}

// ─── E-mail ────────────────────────────────────────────────────────────────

func TestSemEmailVerificadoRegistraENuncaEnviaParaOutroEndereco(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	ac := a.novaAcademia(false) // e-mail não verificado
	cob := a.cobrancaSpuriPaga(ac, 5000)
	_ = a.svc.RegistrarPagamento(ctx(), cob)
	d, _ := a.svc.tentarEmissao(ctx(), a.doc(cob).ID)
	var estado, dest string
	if err := a.svc.dbx().QueryRow(`SELECT estado, destinatario FROM facturacao_envios_email WHERE documento_id = $1`, d.ID).Scan(&estado, &dest); err != nil {
		t.Fatal(err)
	}
	if estado != EnvioSemEmailVerif || dest != "" || a.emails.total() != 0 {
		t.Fatalf("sem e-mail verificado: %s %q, %d enviados", estado, dest, a.emails.total())
	}
	if d2, _ := a.svc.ObterDocumento(ctx(), escAcademia(ac), d.ID); d2.EmailEstado != EnvioSemEmailVerif {
		t.Fatalf("a listagem mostra o estado do e-mail: %+v", d2)
	}
}

func TestFalhaDeEmailRepeteComRecuoESoSaiUmaVez(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	ac := a.novaAcademia(true)
	cob := a.cobrancaSpuriPaga(ac, 5000)
	_ = a.svc.RegistrarPagamento(ctx(), cob)
	d, _ := a.svc.tentarEmissao(ctx(), a.doc(cob).ID)
	var envio uuid.UUID
	_ = a.svc.dbx().QueryRow(`SELECT id FROM facturacao_envios_email WHERE documento_id = $1`, d.ID).Scan(&envio)
	a.emails.falhas = 1
	if err := a.svc.enviarEnvio(ctx(), envio); err == nil {
		t.Fatal("a primeira tentativa falha")
	}
	var estado string
	var prox *time.Time
	var tent int
	_ = a.svc.dbx().QueryRow(`SELECT estado, proxima_tentativa, tentativas FROM facturacao_envios_email WHERE id = $1`, envio).Scan(&estado, &prox, &tent)
	if estado != EnvioPendente || prox == nil || !prox.After(time.Now()) || tent != 1 {
		t.Fatalf("recuo: %s %v %d", estado, prox, tent)
	}
	if err := a.svc.enviarEnvio(ctx(), envio); err != nil || a.emails.total() != 0 {
		t.Fatalf("ainda não é a hora (%v)", err)
	}
	_, _ = a.svc.dbx().Exec(`UPDATE facturacao_envios_email SET proxima_tentativa = CURRENT_TIMESTAMP WHERE id = $1`, envio)
	if err := a.svc.enviarEnvio(ctx(), envio); err != nil || a.emails.total() != 1 {
		t.Fatalf("segunda tentativa: %v", err)
	}
	if err := a.svc.enviarEnvio(ctx(), envio); err != nil || a.emails.total() != 1 {
		t.Fatal("depois de enviado, nunca mais")
	}
}

// ─── Cópia de segurança ────────────────────────────────────────────────────

func TestBackupFalhaRepeteSemAfetarODocumentoEDetectaCorrupcao(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	_, cob, id := a.pendenteDoSpuri(5000)
	_, _ = a.svc.tentarEmissao(ctx(), id)
	semArmazem := a.svc.Armazenamento
	a.svc.Armazenamento = func() storage.StorageProvider { return nil }
	if err := a.svc.guardarCopia(ctx(), id); err == nil {
		t.Fatal("sem armazenamento falha")
	}
	r := a.doc(cob)
	if r.Estado != EstadoEmitido || r.BackupEstado != BackupPendente || r.BackupTentativas != 1 || !r.BackupProxima.Valid || !r.BackupProxima.Time.After(time.Now()) {
		t.Fatalf("o documento segue emitido e a cópia repete com recuo: %+v", r)
	}
	a.svc.Armazenamento = semArmazem
	if err := a.svc.guardarCopia(ctx(), id); err != nil {
		t.Fatal(err)
	}
	r = a.doc(cob)
	if r.BackupEstado != BackupGuardado || r.BackupErro.Valid {
		t.Fatalf("recuperou: %+v", r)
	}
	// Chamar de novo não envia outra cópia.
	if err := a.svc.guardarCopia(ctx(), id); err != nil {
		t.Fatal(err)
	}
	// Cópia adulterada no armazenamento: o hash não confere e o PDF volta a vir do Ulemo.
	if _, err := a.svc.dbx().Exec(`UPDATE facturacao_documentos SET backup_hash = repeat('0', 64) WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	antes := a.sim.PDFsServidos()
	if pdf, err := a.svc.pdfDoDocumento(ctx(), a.doc(cob)); err != nil || !strings.HasPrefix(string(pdf), "%PDF") || a.sim.PDFsServidos() != antes+1 {
		t.Fatalf("cópia que não confere é ignorada: %v", err)
	}
	// Desiste depois do teto, com alerta.
	ac2, cob2, id2 := a.pendenteDoSpuri(5000)
	_, _ = a.svc.tentarEmissao(ctx(), id2)
	a.svc.Armazenamento = func() storage.StorageProvider { return nil }
	_, _ = a.svc.dbx().Exec(`UPDATE facturacao_documentos SET backup_tentativas = $2 WHERE id = $1`, id2, maxTentativas-1)
	_ = a.svc.guardarCopia(ctx(), id2)
	if r2 := a.doc(cob2); r2.BackupEstado != BackupFalhou || r2.Estado != EstadoEmitido {
		t.Fatalf("depois do teto a cópia fica 'falhou' e visível: %+v", r2)
	}
	if l, _ := a.svc.Listar(ctx(), Escopo{Tipo: EmissorSpuri}, FiltroDocumentos{BackupEstado: BackupFalhou, CodigoAcademia: ac2.Codigo}); l.Total != 1 {
		t.Fatal("o FPP filtra as cópias que falharam")
	}
}

// ─── Auditoria dos documentos ──────────────────────────────────────────────

func TestAcoesSobreDocumentosSaoAuditadas(t *testing.T) {
	a := novoAmbiente(t)
	ac := a.novaAcademia(true)
	esc := escAcademia(ac)
	a.credenciais(esc, auditAcademia(ac))
	cob := a.cobrancaAcademia(ac, "aguardando_pagamento", 9000, nil)
	ft, err := a.svc.EmitirFactura(ctx(), esc, cob, "", auditAcademia(ac), &db.AtorAuditoria{ID: uuid.NewString(), Tipo: "secretario"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.svc.EmitirNotaCredito(ctx(), esc, ft.ID, 1000, "RTF", "ajuste", auditAcademia(ac), nil); err != nil {
		t.Fatal(err)
	}
	pago := a.cobrancaAcademia(ac, "Success", 5000, nil)
	_ = a.svc.RegistrarPagamento(ctx(), pago)
	for acao, min := range map[string]int{"FacturacaoFacturaSolicitada": 1, "FacturacaoNotaCreditoSolicitada": 1, "FacturacaoDocumentoRegistrado": 1} {
		var n int
		_ = a.svc.dbx().QueryRow(`SELECT COUNT(*) FROM auditoria_crud WHERE entidade_tipo = $1 AND acao = $2`, EntidadeDocumento, acao).Scan(&n)
		if n < min {
			t.Errorf("auditoria %s: %d", acao, n)
		}
	}
	var execTipo string
	if err := a.svc.dbx().QueryRow(`SELECT executor_tipo FROM auditoria_crud WHERE entidade_tipo = $1 AND acao = 'FacturacaoFacturaSolicitada' ORDER BY id DESC LIMIT 1`, EntidadeDocumento).Scan(&execTipo); err != nil || execTipo != "secretario" {
		t.Fatalf("o secretário que agiu fica registrado: %q %v", execTipo, err)
	}
	var bruto string
	_ = a.svc.dbx().QueryRow(`SELECT COALESCE(string_agg(depois::text, ' '), '') FROM auditoria_crud WHERE entidade_tipo = $1`, EntidadeDocumento).Scan(&bruto)
	if strings.Contains(bruto, "dist-valida") || strings.Contains(bruto, "com-valida") {
		t.Fatal("segredos na auditoria")
	}
}

// Chaves guardadas num ambiente nunca valem noutro: as de teste não emitem em produção.
func TestCredenciaisDeOutroAmbienteNaoValemNemSaoUsadas(t *testing.T) {
	a := novoAmbiente(t) // ENV=test → ambiente development
	ac := a.novaAcademia(true)
	esc := escAcademia(ac)
	a.credenciais(esc, auditAcademia(ac))
	if e, _ := a.svc.ObterEmissor(ctx(), esc); !e.CredenciaisValidas || e.Ambiente != "development" {
		t.Fatalf("válidas no ambiente em que foram guardadas: %+v", e)
	}
	cob := a.cobrancaAcademia(ac, "Success", 15000, nil)
	_ = a.svc.RegistrarPagamento(ctx(), cob)
	if a.doc(cob).Estado != EstadoPendente {
		t.Fatal("com credenciais válidas o documento fica pendente")
	}
	t.Setenv("ENV", "production")
	e, _ := a.svc.ObterEmissor(ctx(), esc)
	if !e.CredenciaisConfiguradas || e.CredenciaisValidas {
		t.Fatalf("em produção as chaves de teste não valem: %+v", e)
	}
	if got, _ := a.svc.tentarEmissao(ctx(), a.doc(cob).ID); got.Estado != EstadoSemCredenciais || a.sim.PedidosRecebidos() != 0 {
		t.Fatalf("nada vai ao Ulemo com chaves do outro ambiente: %+v", got)
	}
	if _, err := a.svc.EmitirFactura(ctx(), esc, a.cobrancaAcademia(ac, "aguardando_pagamento", 100, nil), "", auditAcademia(ac), nil); !errors.Is(err, ErrSemCredenciais) {
		t.Fatalf("factura em produção com chaves de teste: %v", err)
	}
}

// Ulemo fora do ar (ligação recusada): nada foi enviado, então repetir é seguro: volta a
// pendente com recuo que cresce, e só desiste no teto de tentativas.
func TestUlemoForaDoArRepeteComRecuoEDesisteNoTeto(t *testing.T) {
	a := novoAmbiente(t)
	a.credenciais(Escopo{Tipo: EmissorSpuri}, auditAdmin)
	_, cob, id := a.pendenteDoSpuri(6000)
	a.sim.Fechar() // a partir daqui a ligação é recusada
	got, _ := a.svc.tentarEmissao(ctx(), id)
	if got.Estado != EstadoPendente || got.Tentativas != 1 || got.ProximaTentativa == nil {
		t.Fatalf("ligação recusada: %+v", got)
	}
	d := time.Until(*got.ProximaTentativa)
	if d < 50*time.Second || d > 70*time.Second {
		t.Fatalf("a 1.ª espera é de cerca de 1 minuto, foi %v", d)
	}
	// 2.ª tentativa (forçada a ser devida): espera mais.
	_, _ = a.svc.dbx().Exec(`UPDATE facturacao_documentos SET proxima_tentativa = CURRENT_TIMESTAMP WHERE id = $1`, id)
	got, _ = a.svc.tentarEmissao(ctx(), id)
	if got.Tentativas != 2 || time.Until(*got.ProximaTentativa) < 4*time.Minute {
		t.Fatalf("a 2.ª espera é de cerca de 5 minutos: %+v", got)
	}
	// No teto, desiste: só o emissor reemite.
	_, _ = a.svc.dbx().Exec(`UPDATE facturacao_documentos SET tentativas = $2, proxima_tentativa = CURRENT_TIMESTAMP WHERE id = $1`, id, maxTentativas-1)
	got, _ = a.svc.tentarEmissao(ctx(), id)
	if got.Estado != EstadoFalhou || got.ProximaTentativa != nil || !strings.Contains(got.UltimoErro, "Ulemo") {
		t.Fatalf("no teto: %+v", got)
	}
	if a.doc(cob).Estado != EstadoFalhou {
		t.Fatal("estado no banco")
	}
}

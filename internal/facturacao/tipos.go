// Package facturacao implementa a Parte 12 do Plano de Atualizações 1:
// facturação com o Ulemo (factura/recibo, factura, recibo e nota de crédito).
//
// O Ulemo é provedor de facturas e recibos, NÃO de pagamento. Cada emissor tem
// as suas credenciais Ulemo (o Spuri, para as academias; cada academia, para
// estudantes e encarregados). O dinheiro continua no ledger; aqui vivem só os
// documentos fiscais (CRUD, imutáveis depois de emitidos), a cópia de segurança
// no Mega e o envio por e-mail.
//
// Princípios (ver o plano, Parte 12):
//   - o pagamento nunca falha por causa do documento;
//   - um comprovativo por cobrança, nunca em dobro (índice único no banco);
//   - documento emitido nunca é editado nem apagado (trigger); corrigir é nota
//     de crédito;
//   - sem polling: a fila vive em memória e dorme até a próxima data (NeonDB).
package facturacao

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Emissor do documento.
const (
	EmissorSpuri    = "spuri"
	EmissorAcademia = "academia"
)

// Tipos de documento do Ulemo usados aqui.
const (
	TipoFactura       = "FT" // factura (emitida por ação do emissor)
	TipoFacturaRecibo = "FR" // factura/recibo: comprovativo do pagamento imediato
	TipoRecibo        = "RC" // recibo de uma factura já emitida
	TipoNotaCredito   = "NC" // nota de crédito sobre FT ou FR
)

// Origem do documento.
const (
	OrigemPagamento = "pagamento"
	OrigemAcao      = "acao"
)

// Estados do documento.
const (
	EstadoPendente       = "pendente"        // será emitido (o worker tenta, com recuo)
	EstadoEmitindo       = "emitindo"        // pedido em curso no Ulemo
	EstadoEmitido        = "emitido"         // emitido: imutável
	EstadoFalhou         = "falhou"          // recusa definitiva: corrigir e reemitir à mão
	EstadoIncerto        = "incerto"         // não se sabe se o Ulemo emitiu: verificar antes de reenviar
	EstadoSemCredenciais = "sem_credenciais" // emissor sem credenciais válidas
	BackupNaoAplicavel   = "na"
	BackupPendente       = "pendente"
	BackupGuardado       = "guardado"
	BackupFalhou         = "falhou"
	EnvioPendente        = "pendente"
	EnvioEnviado         = "enviado"
	EnvioFalhou          = "falhou"
	EnvioSemEmailVerif   = "sem_email_verificado"
	ModoManual           = "manual"
	ModoAutomatico       = "automatico"
	MotivoAnulacao       = "ANL"
	MotivoRectificacao   = "RTF"
	NIFConsumidorFinal   = "999999999"
	maxCausaNotaCredito  = 60
	maxObsDocumento      = 60
	maxNomeArtigo        = 150
	ambienteProducao     = "production"
	ambienteDesenvolvido = "development"
	pastaRaizBackup      = "/Facturacao"
)

// Erros de negócio.
var (
	ErrNaoEncontrado        = errors.New("documento ou recurso de facturação não encontrado")
	ErrSemCredenciais       = errors.New("configure as credenciais Ulemo antes de emitir documentos")
	ErrCredenciaisInvalidas = errors.New("o Ulemo recusou as credenciais informadas")
	ErrUlemoIndisponivel    = errors.New("não foi possível falar com o Ulemo agora; tente novamente")
	ErrEstadoInvalido       = errors.New("o documento não está num estado que permita esta ação")
	ErrCobrancaInvalida     = errors.New("a cobrança não permite este documento")
	ErrNotaCreditoInvalida  = errors.New("nota de crédito inválida")
	ErrValorNotaCredito     = errors.New("a soma das notas de crédito não pode passar do valor do documento original")
	ErrModuloInativo        = errors.New("módulo Facturação inativo")
	ErrConfiguracaoInvalida = errors.New("configuração de facturação inválida")
)

// Escopo diz quem emite: o Spuri ou uma academia.
type Escopo struct {
	Tipo   string // EmissorSpuri | EmissorAcademia
	Codigo string // código da academia (só no escopo academia)
}

// Valido confere a coerência do escopo.
func (e Escopo) Valido() bool {
	switch e.Tipo {
	case EmissorSpuri:
		return e.Codigo == ""
	case EmissorAcademia:
		return strings.TrimSpace(e.Codigo) != ""
	}
	return false
}

// AmbienteAtual devolve o ambiente do servidor (production só com ENV=production).
func AmbienteAtual() string {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("ENV")), "production") {
		return ambienteProducao
	}
	return ambienteDesenvolvido
}

// Emissor é a visão pública da configuração e das credenciais (sem segredos).
type Emissor struct {
	ContextoTipo            string `json:"contexto_tipo"`
	CodigoAcademia          string `json:"codigo_academia,omitempty"`
	ModoSemCredenciais      string `json:"modo_sem_credenciais"`
	ImpostoCodigo           string `json:"imposto_codigo"`
	MotivoIsencao           string `json:"motivo_isencao,omitempty"`
	GrupoArtigo             string `json:"grupo_artigo"`
	CredenciaisConfiguradas bool   `json:"credenciais_configuradas"`
	// CredenciaisValidas é false quando foram guardadas noutro ambiente.
	CredenciaisValidas    bool       `json:"credenciais_validas"`
	Ambiente              string     `json:"ambiente,omitempty"`
	ChaveDistribuidor     string     `json:"chave_distribuidor,omitempty"` // mascarada
	ChaveComerciante      string     `json:"chave_comerciante,omitempty"`  // mascarada
	NumeroEstabelecimento string     `json:"numero_estabelecimento"`
	IDUtilizador          int64      `json:"id_utilizador"`
	AtualizadoEm          *time.Time `json:"atualizado_em,omitempty"`
}

// ConfigInput é o pedido de alteração da configuração do emissor.
type ConfigInput struct {
	ModoSemCredenciais string `json:"modo_sem_credenciais"`
	ImpostoCodigo      string `json:"imposto_codigo"`
	MotivoIsencao      string `json:"motivo_isencao"`
	GrupoArtigo        string `json:"grupo_artigo"`
}

// CredenciaisInput é o pedido de configuração das credenciais Ulemo.
type CredenciaisInput struct {
	ChaveDistribuidor     string `json:"chave_distribuidor"`
	ChaveComerciante      string `json:"chave_comerciante"`
	NumeroEstabelecimento string `json:"numero_estabelecimento"`
	IDUtilizador          int64  `json:"id_utilizador"`
}

// Documento é a visão de um documento fiscal.
type Documento struct {
	ID                uuid.UUID  `json:"id"`
	EmissorTipo       string     `json:"emissor_tipo"`
	CodigoAcademia    string     `json:"codigo_academia"`
	Tipo              string     `json:"tipo"`
	Origem            string     `json:"origem"`
	CobrancaID        *uuid.UUID `json:"cobranca_id,omitempty"`
	DocumentoOrigemID *uuid.UUID `json:"documento_origem_id,omitempty"`
	Estado            string     `json:"estado"`
	ReferenciaInterna string     `json:"referencia_interna"`
	Valor             float64    `json:"valor"`
	ClienteNome       string     `json:"cliente_nome"`
	ClienteNIF        string     `json:"cliente_nif"`
	Descricao         string     `json:"descricao"`
	MotivoNC          string     `json:"motivo_nc,omitempty"`
	CausaNC           string     `json:"causa_nc,omitempty"`
	Numero            string     `json:"numero,omitempty"`
	EstadoFiscal      string     `json:"estado_fiscal,omitempty"`
	Ambiente          string     `json:"ambiente,omitempty"`
	EmitidoEm         *time.Time `json:"emitido_em,omitempty"`
	Tentativas        int        `json:"tentativas"`
	ProximaTentativa  *time.Time `json:"proxima_tentativa,omitempty"`
	UltimoErro        string     `json:"ultimo_erro,omitempty"`
	BackupEstado      string     `json:"backup_estado"`
	EmailEstado       string     `json:"email_estado,omitempty"`
	EmailDestinatario string     `json:"email_destinatario,omitempty"`
	CriadoEm          time.Time  `json:"criado_em"`
	// NotasCredito é a soma já creditada (FT e FR emitidos).
	TotalCreditado float64 `json:"total_creditado,omitempty"`
}

// FiltroDocumentos filtra a listagem.
type FiltroDocumentos struct {
	Tipo           string
	Estado         string
	CobrancaID     *uuid.UUID
	CodigoAcademia string // só no escopo Spuri (filtra a academia cliente)
	BackupEstado   string
	Limite         int
	Deslocamento   int
}

// ListaDocumentos é a resposta paginada.
type ListaDocumentos struct {
	Documentos []Documento `json:"documentos"`
	Total      int         `json:"total"`
}

// ReciboDoPagamento é a visão que o pagador vê na tela do pagamento.
type ReciboDoPagamento struct {
	Disponivel bool       `json:"disponivel"`
	ID         *uuid.UUID `json:"id,omitempty"`
	Tipo       string     `json:"tipo,omitempty"`
	Numero     string     `json:"numero,omitempty"`
	Estado     string     `json:"estado"` // emitido | em_processamento | indisponivel
	EmitidoEm  *time.Time `json:"emitido_em,omitempty"`
	Emissor    string     `json:"emissor,omitempty"`
}

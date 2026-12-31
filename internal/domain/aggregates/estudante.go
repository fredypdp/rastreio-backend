package aggregates

import (
	"encoding/json"
	"fmt"
	"spuri/internal/utils"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// Aggregate
// ============================================================================

// Estudante — genero e data_nascimento são sempre preenchidos (obrigatórios no cadastro).
type Estudante struct {
	BaseAggregate

	Nome            string
	CodigoEstudante string
	// Contato (2B-5): lido de estudante_cadastro no Load, nunca vem de evento
	// nem entra em snapshot. Os eventos antigos que ainda o levam são ignorados.
	Email                         *string `json:"-"`
	Telefone                      *string `json:"-"`
	TelefoneVerificado            bool    `json:"-"`
	TelefoneEncarregado           *string `json:"-"`
	TelefoneEncarregadoVerificado bool    `json:"-"`
	BilheteIdentidade             *string
	Passaporte                    *string
	Genero                        string    // obrigatório
	DataNascimento                time.Time // obrigatório; valor zero indica aggregate não carregado
	CodigoAcademia                *string
	Status                        string
	StatusEscolarFundamental      string
	StatusEscolarMedio            string
	StatusSuperior                string
	SemestreAtual                 *int
	AnoEscolar                    *string
	AnoEscolarMedio               *string
	AnoSuperior                   *string
	CursoMedioID                  *uuid.UUID
	CursoSuperiorID               *uuid.UUID
	CreatedAt                     time.Time
	// Estado de credencial (2B-2): lido de credenciais_conta no Load, nunca vem
	// de evento nem entra em snapshot.
	SenhaHash        string `json:"-"`
	EmailVerificado  bool   `json:"-"`
	DoisFatoresAtivo bool   `json:"-"`
	Documentos       map[string]DocumentoMatricula

	// AvaliacoesPorAno previne double-submit de avaliações finais.
	// Chaves: "ano_letivo:<anoLectivo>" e "nivel:<escolar|superior>:<anoLectivo>:<anoAcademicoAtual>"
	AvaliacoesPorAno map[string]bool

	// Mapa de notas registradas por chave composta
	NotasRegistradasPorChave map[string]bool

	// Mapa de faltas registradas por chave composta
	FaltasRegistradasPorChave map[string]bool

	// Tarefa 73: campos de auditoria de deleção lógica (event sourcing),
	// espelham DeletadoPor/DeletadoEm de Academia (migration 110).
	DeletedAt   time.Time
	DeletadoPor uuid.UUID
}

func NewEstudante() *Estudante {
	return &Estudante{
		BaseAggregate: BaseAggregate{
			ID:                uuid.New(),
			Version:           0,
			UncommittedEvents: []DomainEvent{},
		},
		Status:                    "inativo",
		AvaliacoesPorAno:          make(map[string]bool),
		NotasRegistradasPorChave:  make(map[string]bool),
		FaltasRegistradasPorChave: make(map[string]bool),
	}
}

func (e *Estudante) GetType() string { return "Estudante" }

// ============================================================================
// Apply dispatcher
// ============================================================================

func (e *Estudante) Apply(event DomainEvent) error {
	switch event.GetEventType() {
	case "EstudanteCriadoComVinculo":
		return e.applyEstudanteCriadoComVinculo(event)
	case "EstudanteDocumentosCompletados":
		return e.applyEstudanteDocumentosCompletados(event)
	case "FaltasRegistradas":
		return e.applyFaltasRegistradas(event)
	case "FaltaCorrigida":
		return e.applyFaltaCorrigida(event)
	case "NotasRegistradas":
		return e.applyNotasRegistradas(event)
	case "NotaCorrigida":
		return e.applyNotaCorrigida(event)
	case "NotaRemovida":
		return e.applyNotaRemovida(event)
	case "AvaliacaoFinalRecalculada":
		return e.applyAvaliacaoFinalRecalculada(event)
	case "FaltaRemovida":
		return e.applyFaltaRemovida(event)
	case "FundamentalRetomado":
		return e.applyFundamentalEmAndamento(event)
	case "FundamentalInterrompido":
		return e.applyFundamentalInativo(event)
	case "EquivalenciaFundamentalReconhecida":
		return e.applyFundamentalFinalizado(event)
	case "MedioRetomado":
		return e.applyMedioEmAndamento(event)
	case "MedioInterrompido":
		return e.applyMedioInativo(event)
	case "EquivalenciaMedioReconhecida":
		return e.applyMedioFinalizado(event)
	case "MatriculaSuperiorReativada", "IngressoSuperiorPorEquivalenciaRegistrado":
		return e.applySuperiorEmAndamento(event)
	case "SuperiorInterrompido", "SuperiorAbandonado":
		return e.applySuperiorInativo(event)
	case "EstudanteDesvinculadoDaAcademia":
		return e.applyEstudanteDesvinculadoDaAcademia(event)
	case "EstudanteReintegrado":
		return e.applyEstudanteReintegrado(event)
	case "CursoAlterado":
		return e.applyCursoAlterado(event)
	case "AvaliacaoFinalEscolar":
		return e.applyAvaliacaoFinalEscolar(event)
	case "AvaliacaoFinalSuperior":
		return e.applyAvaliacaoFinalSuperior(event)
	case "DadosPessoaisAtualizados", "NomeEstudanteAlteradoPorSolicitacao", "BilheteIdentidadeEstudanteAlteradoPorSolicitacao", "BilheteIdentidadeEstudanteAlteradoDiretamente", "BilheteIdentidadeEncarregadoAlteradoPorSolicitacao", "PassaporteEstudanteAlteradoPorSolicitacao", "PassaporteEstudanteAlteradoDiretamente", "DataNascimentoEstudanteAlteradaPorSolicitacao", "TelefoneEncarregadoAlterado":
		return e.applyDadosPessoaisAtualizados(event)
	case "DadosAcademicosAtualizados":
		return e.applyDadosAcademicosAtualizados(event)
	case "SenhaAlterada", "SenhaTemporariaDefinida", "EmailVerificadoEstudante", "DoisFatoresAtivados", "DoisFatoresDesativados":
		// Eventos de credencial legados (antes da 2B-2): congelados no ledger e
		// ignorados na leitura. A credencial vive em credenciais_conta.
		return nil
	case "EstudanteDeletado":
		return e.applyEstudanteDeletado(event)
	default:
		return fmt.Errorf("tipo de evento desconhecido: %s", event.GetEventType())
	}
}

// ============================================================================
// Tipos de evento
// ============================================================================

// EstudanteCriadoComVinculoEvent — genero e data_nascimento são obrigatórios
// e gravados como valores não-nulos no ledger. Desde a 2B-5 o evento leva só a
// identidade e o vínculo: o contato (e-mail, telefones) vai para
// estudante_cadastro, na mesma transação. Eventos antigos que ainda trazem
// esses campos continuam legíveis (o JSON extra é ignorado).
type EstudanteCriadoComVinculoEvent struct {
	BaseEvent
	Nome                     string
	CodigoEstudante          string
	BilheteIdentidade        *string
	Passaporte               *string
	Genero                   string    // obrigatório
	DataNascimento           time.Time // obrigatório
	AnoEscolar               *string
	AnoEscolarMedio          *string
	AnoSuperior              *string
	SemestreAtual            *int
	CursoMedioID             *uuid.UUID
	CursoSuperiorID          *uuid.UUID
	StatusEscolarFundamental string
	StatusEscolarMedio       string
	StatusSuperior           string
	CodigoAcademia           string
	AcademiaID               *uuid.UUID
	CreatedAt                time.Time
	Documentos               map[string]DocumentoMatricula
	StatusGeral              string
}

func (e *EstudanteCriadoComVinculoEvent) GetPayload() interface{} { return e }
func (e *EstudanteCriadoComVinculoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type EstudanteDocumentosCompletadosEvent struct {
	BaseEvent
	CodigoEstudante string
	CodigoAcademia  string
	Documentos      map[string]DocumentoMatricula
	CompletedAt     time.Time
}

func (e *EstudanteDocumentosCompletadosEvent) GetPayload() interface{} { return e }
func (e *EstudanteDocumentosCompletadosEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type FundamentalRetomadoEvent struct {
	BaseEvent
	AnoEscolar string
}

func (e *FundamentalRetomadoEvent) GetPayload() interface{} { return e }
func (e *FundamentalRetomadoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type MedioRetomadoEvent struct {
	BaseEvent
	AnoEscolar string
	CursoID    uuid.UUID
}

func (e *MedioRetomadoEvent) GetPayload() interface{} { return e }
func (e *MedioRetomadoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type MatriculaSuperiorReativadaEvent struct {
	BaseEvent
	CursoID       uuid.UUID
	AnoSuperior   string
	SemestreAtual int
}

func (e *MatriculaSuperiorReativadaEvent) GetPayload() interface{} { return e }
func (e *MatriculaSuperiorReativadaEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type FundamentalInterrompidoEvent struct {
	BaseEvent
	Motivo          string
	InterrompidoPor uuid.UUID
	InterrompidoAt  time.Time
	SolicitacaoID   string
}

func (e *FundamentalInterrompidoEvent) GetPayload() interface{} { return e }
func (e *FundamentalInterrompidoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type MedioInterrompidoEvent struct {
	BaseEvent
	Motivo          string
	InterrompidoPor uuid.UUID
	InterrompidoAt  time.Time
	SolicitacaoID   string
}

func (e *MedioInterrompidoEvent) GetPayload() interface{} { return e }
func (e *MedioInterrompidoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type SuperiorInterrompidoEvent struct {
	BaseEvent
	Motivo          string
	InterrompidoPor uuid.UUID
	InterrompidoAt  time.Time
	SolicitacaoID   string
}

func (e *SuperiorInterrompidoEvent) GetPayload() interface{} { return e }
func (e *SuperiorInterrompidoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type EstudanteDesvinculadoDaAcademiaEvent struct {
	BaseEvent
	CodigoAcademia  string
	CodigoEstudante string
	Motivo          string
	Nivel           string
	DesvinculadoPor uuid.UUID
	DesvinculadoAt  time.Time
	SolicitacaoID   string
}

func (e *EstudanteDesvinculadoDaAcademiaEvent) GetPayload() interface{} { return e }
func (e *EstudanteDesvinculadoDaAcademiaEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

// EstudanteDeletadoEvent — Tarefa 73. Deleção lógica e auditável do
// estudante. Até a Tarefa 98, DeletadoPor era sempre igual ao AggregateID
// (só existia autodeleção via Estudante.Deletar). A Tarefa 98 introduziu
// Estudante.DeletarPorAcademia, então DeletadoPor agora também pode ser o ID
// da academia que cadastrou o estudante — para distinguir os dois casos,
// compare DeletadoPor com o AggregateID (iguais = autodeleção) ou consulte
// AuditContext.UserType gravado no metadata do evento no ledger.
type EstudanteDeletadoEvent struct {
	BaseEvent
	Motivo      string
	DeletadoPor uuid.UUID
	DeletedAt   time.Time
}

func (e *EstudanteDeletadoEvent) GetPayload() interface{} { return e }
func (e *EstudanteDeletadoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type EstudanteReintegradoEvent struct {
	BaseEvent
	CodigoAcademia  string
	CodigoEstudante string
	TipoEnsino      string
	AnoEscolar      *string
	AnoEscolarMedio *string
	AnoSuperior     *string
	SemestreAtual   *int
	CursoMedioID    *uuid.UUID
	CursoSuperiorID *uuid.UUID
	ReintegradoPor  uuid.UUID
	ReintegradoAt   time.Time
	SolicitacaoID   string
}

func (e *EstudanteReintegradoEvent) GetPayload() interface{} { return e }
func (e *EstudanteReintegradoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

// DadosPessoaisAtualizadosEvent — DataNascimento é ponteiro porque nil = "não alterar".
// Genero não pode ser atualizado após o cadastro.
type DadosPessoaisAtualizadosEvent struct {
	BaseEvent
	Nome                *string
	Email               *string
	Telefone            *string
	TelefoneEncarregado *string
	BilheteIdentidade   *string
	Passaporte          *string
	DataNascimento      *time.Time // ponteiro: nil = não alterar
	EmailAlterado       bool
	TelefoneAlterado    bool
	TelefoneEncAlterado bool
	UpdatedAt           time.Time
	// DocumentoBI (Tarefa 98): presente somente quando o evento de origem é
	// BilheteIdentidadeEstudanteAlteradoPorSolicitacao com documento anexo.
	// Ver applyDadosPessoaisAtualizados.
	DocumentoBI *DocumentoMatricula
	// DocumentoPassaporte: documento do passaporte anexado (Parte 9).
	DocumentoPassaporte *DocumentoMatricula
}

func (e *DadosPessoaisAtualizadosEvent) GetPayload() interface{} { return e }
func (e *DadosPessoaisAtualizadosEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type DadosAcademicosAtualizadosEvent struct {
	BaseEvent
	AnoEscolar      *string
	AnoEscolarMedio *string
	AnoSuperior     *string
	CursoMedioID    *uuid.UUID
	CursoSuperiorID *uuid.UUID
	UpdatedAt       time.Time
}

func (e *DadosAcademicosAtualizadosEvent) GetPayload() interface{} { return e }
func (e *DadosAcademicosAtualizadosEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

type CursoAlteradoEvent struct {
	BaseEvent
	CursoID    uuid.UUID
	TipoEnsino string
	UpdatedAt  time.Time
}

func (e *CursoAlteradoEvent) GetPayload() interface{} { return e }
func (e *CursoAlteradoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

// ============================================================================
// validarDataNascimento — regra central, compartilhada por CriarComVinculo
// e AtualizarDadosPessoais. A data deve ser estritamente no passado (antes
// de hoje); comparação feita apenas por data, sem componente de hora.
// ============================================================================

func ValidarBilhetesMatricula(bilhete, bilheteResp *string) error {
	if bilhete == nil || bilheteResp == nil {
		return nil
	}
	bi := strings.TrimSpace(*bilhete)
	biResp := strings.TrimSpace(*bilheteResp)
	if bi == "" || biResp == "" {
		return nil
	}
	if strings.EqualFold(bi, biResp) {
		return fmt.Errorf("bilhete_identidade e bilhete_identidade_encarregado não podem ser iguais")
	}
	return nil
}

// deriveStatusPorAnoAcademico determina o status_escolar_fundamental,
// status_escolar_medio e status_superior a partir de qual ano acadêmico foi
// informado no cadastro. Exatamente um nível fica "em_andamento"; os níveis
// anteriores ficam "finalizado" e os posteriores ficam "inativo".
func deriveStatusPorAnoAcademico(anoEscolar, anoEscolarMedio, anoSuperior *string) (fund, medio, sup string) {
	switch {
	case anoSuperior != nil && strings.TrimSpace(*anoSuperior) != "":
		return "finalizado", "finalizado", "em_andamento"
	case anoEscolarMedio != nil && strings.TrimSpace(*anoEscolarMedio) != "":
		return "finalizado", "em_andamento", "inativo"
	case anoEscolar != nil && strings.TrimSpace(*anoEscolar) != "":
		return "em_andamento", "inativo", "inativo"
	default:
		return "inativo", "inativo", "inativo"
	}
}

func validarDataNascimento(data time.Time) error {
	hoje := time.Now().UTC().Truncate(24 * time.Hour)
	dataNasc := data.UTC().Truncate(24 * time.Hour)
	if !dataNasc.Before(hoje) {
		return fmt.Errorf("data_nascimento deve ser anterior à data atual")
	}
	return nil
}

// ============================================================================
// Comandos
// ============================================================================

// CriarComVinculo cria o estudante com vínculo direto a uma academia.
// genero e dataNascimento são obrigatórios e validados no aggregate.
func (e *Estudante) CriarComVinculo(
	nome string,
	codigoEstudante string,
	senhaHash string,
	email *string,
	telefone *string,
	telefoneEncarregado *string,
	bilhete *string,
	passaporte *string,
	genero string,
	dataNascimento time.Time,
	anoEscolar *string,
	anoEscolarMedio *string,
	anoSuperior *string,
	cursoMedioID *uuid.UUID,
	cursoSuperiorID *uuid.UUID,
	academiaID *uuid.UUID,
	codigoAcademia string,
	documentosOpt ...map[string]DocumentoMatricula,
) error {
	return e.criarComVinculoComStatus(nome, codigoEstudante, senhaHash, email, telefone, telefoneEncarregado, bilhete, passaporte, genero, dataNascimento, anoEscolar, anoEscolarMedio, anoSuperior, cursoMedioID, cursoSuperiorID, academiaID, codigoAcademia, true, "ativo", documentosOpt...)
}

func (e *Estudante) CriarComVinculoComDocumentosOpcionais(
	nome string,
	codigoEstudante string,
	senhaHash string,
	email *string,
	telefone *string,
	telefoneEncarregado *string,
	bilhete *string,
	passaporte *string,
	genero string,
	dataNascimento time.Time,
	anoEscolar *string,
	anoEscolarMedio *string,
	anoSuperior *string,
	cursoMedioID *uuid.UUID,
	cursoSuperiorID *uuid.UUID,
	academiaID *uuid.UUID,
	codigoAcademia string,
	documentosOpt ...map[string]DocumentoMatricula,
) error {
	return e.criarComVinculoComStatus(nome, codigoEstudante, senhaHash, email, telefone, telefoneEncarregado, bilhete, passaporte, genero, dataNascimento, anoEscolar, anoEscolarMedio, anoSuperior, cursoMedioID, cursoSuperiorID, academiaID, codigoAcademia, false, "ativo", documentosOpt...)
}

func (e *Estudante) CriarComVinculoPendenteDocumentos(
	nome string, codigoEstudante string, senhaHash string, email *string, telefone *string, telefoneEncarregado *string, bilhete *string, passaporte *string, genero string, dataNascimento time.Time, anoEscolar *string, anoEscolarMedio *string, anoSuperior *string, cursoMedioID *uuid.UUID, cursoSuperiorID *uuid.UUID, academiaID *uuid.UUID, codigoAcademia string, documentosOpt ...map[string]DocumentoMatricula,
) error {
	return e.criarComVinculoComStatus(nome, codigoEstudante, senhaHash, email, telefone, telefoneEncarregado, bilhete, passaporte, genero, dataNascimento, anoEscolar, anoEscolarMedio, anoSuperior, cursoMedioID, cursoSuperiorID, academiaID, codigoAcademia, false, "pendente_documentos", documentosOpt...)
}

func (e *Estudante) criarComVinculoComStatus(
	nome string,
	codigoEstudante string,
	senhaHash string,
	email *string,
	telefone *string,
	telefoneEncarregado *string,
	bilhete *string,
	passaporte *string,
	genero string,
	dataNascimento time.Time,
	anoEscolar *string,
	anoEscolarMedio *string,
	anoSuperior *string,
	cursoMedioID *uuid.UUID,
	cursoSuperiorID *uuid.UUID,
	academiaID *uuid.UUID,
	codigoAcademia string,
	exigirDocumentosEscolares bool,
	statusGeral string,
	documentosOpt ...map[string]DocumentoMatricula,
) error {
	if nome == "" || codigoEstudante == "" || senhaHash == "" || codigoAcademia == "" {
		return fmt.Errorf("campos obrigatórios vazios")
	}
	if genero != "masculino" && genero != "feminino" {
		return fmt.Errorf("genero deve ser 'masculino' ou 'feminino'")
	}
	if err := validarDataNascimento(dataNascimento); err != nil {
		return err
	}
	if !isNilOrBlank(bilhete) && !isNilOrBlank(passaporte) {
		return fmt.Errorf("informe o bilhete de identidade OU o passaporte do estudante, nunca os dois")
	}
	if err := ValidarTelefonesMatricula(telefone, telefoneEncarregado, anoEscolar, anoEscolarMedio, anoSuperior); err != nil {
		return err
	}

	niveisInformados := 0
	if !isNilOrBlank(anoEscolar) {
		niveisInformados++
	}
	if !isNilOrBlank(anoEscolarMedio) {
		niveisInformados++
	}
	if !isNilOrBlank(anoSuperior) {
		niveisInformados++
	}
	if niveisInformados > 1 {
		return fmt.Errorf("apenas um nível acadêmico pode ser informado no cadastro: ano_escolar_fundamental, ano_escolar_medio ou ano_superior")
	}

	if anoEscolar != nil && *anoEscolar != "" {
		if err := utils.ValidateAnoFundamental(*anoEscolar); err != nil {
			return fmt.Errorf("ano_escolar_fundamental inválido: %w", err)
		}
	}
	if anoEscolarMedio != nil && *anoEscolarMedio != "" {
		if err := utils.ValidateAnoMedio(*anoEscolarMedio); err != nil {
			return fmt.Errorf("ano_escolar_medio inválido: %w", err)
		}
	}
	if anoSuperior != nil && *anoSuperior != "" {
		if err := utils.ValidateAnoSuperior(*anoSuperior); err != nil {
			return fmt.Errorf("ano_superior inválido: %w", err)
		}
	}

	documentos := map[string]DocumentoMatricula{}
	if len(documentosOpt) > 0 && documentosOpt[0] != nil {
		documentos = documentosOpt[0]
	}
	// Parte 9: documentos do encarregado pertencem à conta dele, nunca ao estudante.
	if temDocumentoDeEncarregado(documentos) {
		return fmt.Errorf("os documentos do encarregado pertencem à conta do encarregado, não ao estudante")
	}
	if exigirDocumentosEscolares {
		if err := ValidarDocumentosMatricula(bilhete, passaporte, anoEscolar, anoEscolarMedio, anoSuperior, documentos); err != nil {
			return err
		}
	}

	statusFund, statusMed, statusSup := deriveStatusPorAnoAcademico(anoEscolar, anoEscolarMedio, anoSuperior)

	event := &EstudanteCriadoComVinculoEvent{
		BaseEvent:                BaseEvent{EventType: "EstudanteCriadoComVinculo", AggregateID: e.ID},
		Nome:                     nome,
		CodigoEstudante:          codigoEstudante,
		BilheteIdentidade:        bilhete,
		Passaporte:               passaporte,
		Genero:                   genero,
		DataNascimento:           dataNascimento,
		AnoEscolar:               anoEscolar,
		AnoEscolarMedio:          anoEscolarMedio,
		AnoSuperior:              anoSuperior,
		SemestreAtual:            nil,
		CursoMedioID:             cursoMedioID,
		CursoSuperiorID:          cursoSuperiorID,
		StatusEscolarFundamental: statusFund,
		StatusEscolarMedio:       statusMed,
		StatusSuperior:           statusSup,
		CodigoAcademia:           codigoAcademia,
		AcademiaID:               academiaID,
		CreatedAt:                time.Now(),
		Documentos:               documentos,
		StatusGeral:              statusGeral,
	}
	// 2B-2: o hash não entra no evento; vai para credenciais_conta na mesma
	// transação da criação.
	e.levantarCredencial(CredencialOp{Tipo: CredOpCriar, SenhaHash: senhaHash})
	e.SenhaHash = senhaHash
	// 2B-5: o contato não entra no evento; vai para estudante_cadastro na mesma
	// transação da criação.
	e.levantarCadastro(CadastroOp{Tipo: CadOpCriar, Email: email, Telefone: telefone, TelefoneEncarregado: telefoneEncarregado})
	e.Email, e.Telefone, e.TelefoneEncarregado = email, telefone, telefoneEncarregado
	e.RaiseEvent(event)
	return e.Apply(event)
}

// AtivarDoisFatores ativa a verificação em duas etapas por e-mail.
// Exige e-mail verificado (o e-mail é o canal do código).
func (e *Estudante) AtivarDoisFatores() error {
	if err := validarAtivacaoDoisFatores(e.DoisFatoresAtivo, e.Email != nil && *e.Email != "", e.EmailVerificado); err != nil {
		return err
	}
	e.levantarCredencial(CredencialOp{Tipo: CredOpDoisFatores, Ativo: true})
	e.DoisFatoresAtivo = true
	return nil
}

// DesativarDoisFatores desativa a verificação em duas etapas (exige estar ativa).
func (e *Estudante) DesativarDoisFatores() error {
	if err := validarDesativacaoDoisFatores(e.DoisFatoresAtivo); err != nil {
		return err
	}
	e.levantarCredencial(CredencialOp{Tipo: CredOpDoisFatores, Ativo: false})
	e.DoisFatoresAtivo = false
	return nil
}

func (e *Estudante) VerificarEmail() error {
	if e.EmailVerificado {
		return fmt.Errorf("email já verificado")
	}
	e.levantarCredencial(CredencialOp{Tipo: CredOpEmailVerificado})
	e.EmailVerificado = true
	return nil
}

// TipoConta, CarregarCredenciais: ver CredenciaisCarregaveis.
func (e *Estudante) TipoConta() string { return CredContaEstudante }

func (e *Estudante) CarregarCredenciais(c EstadoCredenciais) {
	e.SenhaHash = c.SenhaHash
	e.EmailVerificado = c.EmailVerificado
	e.DoisFatoresAtivo = c.DoisFatoresAtivo
}

// CarregarCadastro — ver CadastroEstudanteCarregavel.
func (e *Estudante) CarregarCadastro(c EstadoCadastroEstudante) {
	e.Email = c.Email
	e.Telefone = c.Telefone
	e.TelefoneVerificado = c.TelefoneVerificado
	e.TelefoneEncarregado = c.TelefoneEncarregado
	e.TelefoneEncarregadoVerificado = c.TelefoneEncarregadoVerificado
}

// AlterarSenha troca a senha pelo próprio titular (motivo alteracao_usuario).
// A assinatura não mudou: delega para AlterarSenhaComMotivo.
func (e *Estudante) AlterarSenha(novaSenhaHash string) error {
	return e.AlterarSenhaComMotivo(novaSenhaHash, MotivoSenhaAlteracaoUsuario)
}

// AlterarSenhaComMotivo troca a senha em credenciais_conta (2B-2) registando o
// motivo (alteracao_usuario, reset_senha, troca_senha_temporaria ou
// credenciais_reenviadas), que decide o que acontece com deve_alterar_senha e
// sessoes_validas_desde.
func (e *Estudante) AlterarSenhaComMotivo(novaSenhaHash, motivo string) error {
	if len(novaSenhaHash) < 60 {
		return fmt.Errorf("senhaHash inválido: esperado hash bcrypt (mínimo 60 caracteres)")
	}
	e.levantarCredencial(CredencialOp{Tipo: CredOpSenha, SenhaHash: novaSenhaHash, Motivo: motivo})
	e.SenhaHash = novaSenhaHash
	return nil
}

// DefinirSenhaTemporaria registra que a conta nasceu (ou foi redefinida) com
// senha temporária de troca obrigatória (SEC-04).
func (e *Estudante) DefinirSenhaTemporaria() error {
	e.levantarCredencial(CredencialOp{Tipo: CredOpSenhaTemporaria})
	return nil
}

// AtualizarDadosPessoais — nome, genero, bilhetes de identidade e data_nascimento não podem ser alterados após o cadastro.
func (e *Estudante) AtualizarDadosPessoais(
	nome *string,
	email *string,
	telefone *string,
	telefoneEncarregado *string,
	bilheteIdentidade *string,
	passaporte *string,
	dataNascimento *time.Time,
) error {
	if nome == nil && email == nil && telefone == nil && telefoneEncarregado == nil &&
		bilheteIdentidade == nil && passaporte == nil && dataNascimento == nil {
		return fmt.Errorf("nenhum campo para atualizar")
	}
	if nome != nil {
		return fmt.Errorf("nome não pode ser alterado após o cadastro do estudante")
	}
	if bilheteIdentidade != nil {
		return fmt.Errorf("bilhete_identidade não pode ser alterado após o cadastro do estudante")
	}
	if passaporte != nil {
		return fmt.Errorf("passaporte não pode ser alterado após o cadastro do estudante")
	}
	if dataNascimento != nil {
		return fmt.Errorf("data_nascimento não pode ser alterado após o cadastro do estudante")
	}
	effectiveTelefone := e.Telefone
	if telefone != nil {
		effectiveTelefone = telefone
	}
	effectiveTelefoneResp := e.TelefoneEncarregado
	if telefoneEncarregado != nil {
		effectiveTelefoneResp = telefoneEncarregado
	}
	if effectiveTelefone == nil && effectiveTelefoneResp == nil {
		return fmt.Errorf("telefone ou telefone_encarregado deve ser informado")
	}
	if effectiveTelefone != nil {
		if err := utils.ValidatePhone(*effectiveTelefone); err != nil {
			return err
		}
	}
	if effectiveTelefoneResp != nil {
		if err := utils.ValidatePhone(*effectiveTelefoneResp); err != nil {
			return err
		}
	}
	if effectiveTelefone != nil && effectiveTelefoneResp != nil && *effectiveTelefone == *effectiveTelefoneResp {
		return fmt.Errorf("telefone e telefone_encarregado não podem ser iguais")
	}

	emailAlterado := email != nil && (e.Email == nil || *e.Email != *email)
	if emailAlterado && e.DoisFatoresAtivo {
		return ErrEmailBloqueadoPorDoisFatores
	}
	telefoneAlterado := telefone != nil && (e.Telefone == nil || *e.Telefone != *telefone)
	telefoneEncAlterado := telefoneEncarregado != nil && (e.TelefoneEncarregado == nil || *e.TelefoneEncarregado != *telefoneEncarregado)
	if emailAlterado {
		// Novo e-mail: a verificação anterior não vale (credenciais_conta).
		e.levantarCredencial(CredencialOp{Tipo: CredOpEmailInvalidado})
		e.EmailVerificado = false
	}
	// 2B-5: o contato não é prova de nada, então não gera evento: vira operação
	// de cadastro (estudante_cadastro), gravada com a auditoria.
	e.levantarCadastro(CadastroOp{
		Tipo: CadOpContato, Email: email, Telefone: telefone, TelefoneEncarregado: telefoneEncarregado,
		TelefoneAlterado: telefoneAlterado, TelefoneEncAlterado: telefoneEncAlterado,
	})
	e.aplicarContato(email, telefone, telefoneEncarregado, telefoneAlterado, telefoneEncAlterado)
	return nil
}

// aplicarContato reflete no estado transitório do agregado a mudança de contato
// (a gravação é feita pelo repositório a partir da CadastroOp).
func (e *Estudante) aplicarContato(email, telefone, telefoneEncarregado *string, telefoneAlterado, telefoneEncAlterado bool) {
	if email != nil {
		e.Email = email
	}
	if telefone != nil {
		e.Telefone = telefone
		if telefoneAlterado {
			e.TelefoneVerificado = false
		}
	}
	if telefoneEncarregado != nil {
		e.TelefoneEncarregado = telefoneEncarregado
		if telefoneEncAlterado {
			e.TelefoneEncarregadoVerificado = false
		}
	}
}

func (e *Estudante) AtualizarDadosAcademicos(
	anoEscolar *string,
	anoEscolarMedio *string,
	anoSuperior *string,
	cursoMedioID *uuid.UUID,
	cursoSuperiorID *uuid.UUID,
) error {
	if anoEscolar == nil && anoEscolarMedio == nil && anoSuperior == nil &&
		cursoMedioID == nil && cursoSuperiorID == nil {
		return fmt.Errorf("nenhum campo para atualizar")
	}

	if anoEscolar != nil && *anoEscolar != "" {
		if err := utils.ValidateAnoFundamental(*anoEscolar); err != nil {
			return fmt.Errorf("ano_escolar_fundamental inválido: %w", err)
		}
	}
	if anoEscolarMedio != nil && *anoEscolarMedio != "" {
		if err := utils.ValidateAnoMedio(*anoEscolarMedio); err != nil {
			return fmt.Errorf("ano_escolar_medio inválido: %w", err)
		}
	}
	if anoSuperior != nil && *anoSuperior != "" {
		if err := utils.ValidateAnoSuperior(*anoSuperior); err != nil {
			return fmt.Errorf("ano_superior inválido: %w", err)
		}
	}

	event := &DadosAcademicosAtualizadosEvent{
		BaseEvent:       BaseEvent{EventType: "DadosAcademicosAtualizados", AggregateID: e.ID},
		AnoEscolar:      anoEscolar,
		AnoEscolarMedio: anoEscolarMedio,
		AnoSuperior:     anoSuperior,
		CursoMedioID:    cursoMedioID,
		CursoSuperiorID: cursoSuperiorID,
		UpdatedAt:       time.Now(),
	}
	e.RaiseEvent(event)
	return e.Apply(event)
}

func (e *Estudante) InterromperFundamental(motivo string, interrompidoPor uuid.UUID) error {
	if strings.TrimSpace(motivo) == "" {
		return fmt.Errorf("motivo é obrigatório")
	}
	if e.StatusEscolarFundamental != "em_andamento" {
		return fmt.Errorf("só pode interromper o " + utils.RotuloEnsinoFundamentalGenerico + " em andamento")
	}
	event := &FundamentalInterrompidoEvent{BaseEvent: BaseEvent{EventType: "FundamentalInterrompido", AggregateID: e.ID}, Motivo: motivo, InterrompidoPor: interrompidoPor, InterrompidoAt: time.Now()}
	e.RaiseEvent(event)
	return e.Apply(event)
}

func (e *Estudante) InterromperMedio(motivo string, interrompidoPor uuid.UUID) error {
	if strings.TrimSpace(motivo) == "" {
		return fmt.Errorf("motivo é obrigatório")
	}
	if e.StatusEscolarMedio != "em_andamento" {
		return fmt.Errorf("só pode interromper médio em andamento")
	}
	event := &MedioInterrompidoEvent{BaseEvent: BaseEvent{EventType: "MedioInterrompido", AggregateID: e.ID}, Motivo: motivo, InterrompidoPor: interrompidoPor, InterrompidoAt: time.Now()}
	e.RaiseEvent(event)
	return e.Apply(event)
}

func (e *Estudante) InterromperSuperior(motivo string, interrompidoPor uuid.UUID) error {
	if strings.TrimSpace(motivo) == "" {
		return fmt.Errorf("motivo é obrigatório")
	}
	if e.StatusSuperior != "em_andamento" {
		return fmt.Errorf("só pode interromper superior em andamento")
	}
	event := &SuperiorInterrompidoEvent{BaseEvent: BaseEvent{EventType: "SuperiorInterrompido", AggregateID: e.ID}, Motivo: motivo, InterrompidoPor: interrompidoPor, InterrompidoAt: time.Now()}
	e.RaiseEvent(event)
	return e.Apply(event)
}

func (e *Estudante) InterromperPercursoAcademico(motivo string, aprovadoPor uuid.UUID) error {
	etapas := 0
	var exec func() error
	if e.StatusEscolarFundamental == "em_andamento" {
		etapas++
		exec = func() error { return e.InterromperFundamental(motivo, aprovadoPor) }
	}
	if e.StatusEscolarMedio == "em_andamento" {
		etapas++
		exec = func() error { return e.InterromperMedio(motivo, aprovadoPor) }
	}
	if e.StatusSuperior == "em_andamento" {
		etapas++
		exec = func() error { return e.InterromperSuperior(motivo, aprovadoPor) }
	}
	if etapas != 1 {
		return fmt.Errorf("deve existir exatamente uma etapa acadêmica em andamento para interrupção")
	}
	return exec()
}

func (e *Estudante) DesvincularDaAcademia(codigoAcademia, motivo string, desvinculadoPor uuid.UUID) error {
	if e.CodigoAcademia == nil || *e.CodigoAcademia != codigoAcademia {
		return fmt.Errorf("estudante não pertence a esta instituição")
	}
	if e.Status != "ativo" {
		return fmt.Errorf("apenas estudante ativo pode ser desvinculado")
	}
	if strings.TrimSpace(motivo) == "" {
		return fmt.Errorf("motivo é obrigatório")
	}
	nivel := e.nivelAcademicoAtual()
	event := &EstudanteDesvinculadoDaAcademiaEvent{BaseEvent: BaseEvent{EventType: "EstudanteDesvinculadoDaAcademia", AggregateID: e.ID}, CodigoAcademia: codigoAcademia, CodigoEstudante: e.CodigoEstudante, Motivo: motivo, Nivel: nivel, DesvinculadoPor: desvinculadoPor, DesvinculadoAt: time.Now()}
	e.RaiseEvent(event)
	return e.Apply(event)
}

func (e *Estudante) Reintegrar(codigoAcademia, tipoEnsino string, anoEscolar, anoEscolarMedio *string, cursoMedioID, cursoSuperiorID *uuid.UUID, reintegradoPor uuid.UUID) error {
	if e.Status != "inativo" {
		return fmt.Errorf("apenas estudante inativo pode ser reintegrado")
	}
	event := &EstudanteReintegradoEvent{BaseEvent: BaseEvent{EventType: "EstudanteReintegrado", AggregateID: e.ID}, CodigoAcademia: codigoAcademia, CodigoEstudante: e.CodigoEstudante, TipoEnsino: tipoEnsino, ReintegradoPor: reintegradoPor, ReintegradoAt: time.Now()}
	switch tipoEnsino {
	case "fundamental":
		anoEscolar = e.AnoEscolar
		if anoEscolar == nil {
			return fmt.Errorf("não foi possível determinar o ano_escolar_fundamental anterior do estudante para reingresso")
		}
		if err := utils.ValidateAnoFundamental(*anoEscolar); err != nil {
			return fmt.Errorf("ano_escolar_fundamental inválido: %w", err)
		}
		event.AnoEscolar = anoEscolar
	case "medio":
		if cursoMedioID == nil {
			cursoMedioID = e.CursoMedioID
		}
		if cursoMedioID == nil {
			return fmt.Errorf("não foi possível determinar o curso_medio_id anterior do estudante para reingresso")
		}
		if e.CursoMedioID != nil && *e.CursoMedioID == *cursoMedioID && e.AnoEscolarMedio != nil {
			anoEscolarMedio = e.AnoEscolarMedio
		} else {
			inicio := "1_ano_medio"
			anoEscolarMedio = &inicio
		}
		if anoEscolarMedio == nil {
			return fmt.Errorf("ano_escolar_medio é obrigatório")
		}
		if err := utils.ValidateAnoMedio(*anoEscolarMedio); err != nil {
			return fmt.Errorf("ano_escolar_medio inválido: %w", err)
		}
		event.AnoEscolarMedio = anoEscolarMedio
		event.CursoMedioID = cursoMedioID
	case "superior":
		if cursoSuperiorID == nil {
			cursoSuperiorID = e.CursoSuperiorID
		}
		if cursoSuperiorID == nil {
			return fmt.Errorf("não foi possível determinar o curso_superior_id anterior do estudante para reingresso")
		}
		ano := "1_ano_superior"
		semestre := 1
		if e.CursoSuperiorID != nil && *e.CursoSuperiorID == *cursoSuperiorID {
			if e.AnoSuperior != nil {
				ano = *e.AnoSuperior
			}
			if e.SemestreAtual != nil && *e.SemestreAtual > 0 {
				semestre = *e.SemestreAtual
			}
		}
		event.AnoSuperior = &ano
		event.SemestreAtual = &semestre
		event.CursoSuperiorID = cursoSuperiorID
	default:
		return fmt.Errorf("tipo_ensino deve ser fundamental, medio ou superior")
	}
	e.RaiseEvent(event)
	return e.Apply(event)
}

func (e *Estudante) nivelAcademicoAtual() string {
	if e.StatusSuperior == "em_andamento" {
		if e.AnoSuperior != nil && e.SemestreAtual != nil {
			return fmt.Sprintf("superior:%s:semestre_%d", *e.AnoSuperior, *e.SemestreAtual)
		}
		if e.AnoSuperior != nil {
			return "superior:" + *e.AnoSuperior
		}
		return "superior"
	}
	if e.StatusEscolarMedio == "em_andamento" {
		if e.AnoEscolarMedio != nil {
			return "medio:" + *e.AnoEscolarMedio
		}
		return "medio"
	}
	if e.StatusEscolarFundamental == "em_andamento" {
		if e.AnoEscolar != nil {
			return "fundamental:" + *e.AnoEscolar
		}
		return "fundamental"
	}
	return "sem_etapa_em_andamento"
}

func (e *Estudante) AlterarCurso(cursoID uuid.UUID, tipoEnsino string) error {
	if tipoEnsino != "medio" && tipoEnsino != "superior" {
		return fmt.Errorf("tipo_ensino deve ser 'medio' ou 'superior'")
	}
	if cursoID == uuid.Nil {
		return fmt.Errorf("curso_id inválido")
	}
	if e.CodigoAcademia == nil {
		return fmt.Errorf("estudante não está vinculado a nenhuma instituição")
	}
	if tipoEnsino == "medio" {
		if e.StatusEscolarFundamental != "finalizado" {
			return fmt.Errorf("só pode alterar curso médio se status_escolar_fundamental for 'finalizado'")
		}
		if e.CursoMedioID != nil && *e.CursoMedioID == cursoID {
			return nil
		}
	} else {
		if e.StatusSuperior != "em_andamento" {
			return fmt.Errorf("só pode alterar curso superior se status_superior for 'em_andamento'")
		}
		if e.CursoSuperiorID != nil && *e.CursoSuperiorID == cursoID {
			return nil
		}
	}
	event := &CursoAlteradoEvent{
		BaseEvent:  BaseEvent{EventType: "CursoAlterado", AggregateID: e.ID},
		CursoID:    cursoID,
		TipoEnsino: tipoEnsino,
		UpdatedAt:  time.Now(),
	}
	e.RaiseEvent(event)
	return e.Apply(event)
}

// Deletar executa a deleção lógica (soft delete) e auditável do estudante.
//
// Regra de negócio (Tarefa 73): autodeleção — só o próprio estudante pode
// deletar sua conta (validação de identidade é responsabilidade do handler,
// via middleware.RequireEstudante + GetUserID, igual a qualquer outra rota em
// /estudante/*). Só é permitida quando o estudante NÃO está vinculado a
// nenhuma academia no momento.
//
// IMPORTANTE: "vinculado" aqui significa e.Status IN ('ativo',
// 'pendente_documentos') — NUNCA e.CodigoAcademia == nil. CodigoAcademia
// permanece preenchido para sempre após o primeiro vínculo (ver
// applyEstudanteDesvinculadoDaAcademia, que só muda Status), então checar
// CodigoAcademia aqui bloquearia a autodeleção de qualquer estudante que já
// teve uma academia, mesmo depois de devidamente desvinculado.
//
// O registro nunca é fisicamente apagado — apenas marcado como 'deletado'.
// Notas, faltas e avaliações já lançadas permanecem intactas e consultáveis
// (nenhuma FK em cascata as remove).
//
// Ver também DeletarPorAcademia (Tarefa 98): via de deleção alternativa,
// acionada pela academia que cadastrou o estudante, enquanto ele ainda está
// vinculado — o caminho oposto deste método (que exige desvinculação prévia).
func (e *Estudante) Deletar(motivo string, deletadoPor uuid.UUID) error {
	if e.Status == "deletado" {
		return fmt.Errorf("estudante já está deletado")
	}
	if e.Status != "inativo" {
		return fmt.Errorf("estudante está vinculado a uma instituição — desvincule-se antes de deletar a conta")
	}
	if motivo == "" {
		return fmt.Errorf("motivo da deleção é obrigatório")
	}

	event := &EstudanteDeletadoEvent{
		BaseEvent:   BaseEvent{EventType: "EstudanteDeletado", AggregateID: e.ID},
		Motivo:      motivo,
		DeletadoPor: deletadoPor,
		DeletedAt:   time.Now(),
	}
	e.RaiseEvent(event)
	return e.Apply(event)
}

// DeletarPorAcademia executa a deleção lógica (soft delete) e auditável do
// estudante a pedido da academia à qual ele está atualmente vinculado.
//
// Regra de negócio (Tarefa 98): ao contrário de Deletar (autodeleção, que
// exige o estudante já desvinculado), esta via é acionada pela ACADEMIA
// enquanto o estudante ainda está vinculado a ela — mas só quando essa
// academia foi a que originalmente cadastrou o estudante no Spuri. Este
// método valida apenas os invariantes que o aggregate consegue checar
// sozinho a partir do seu próprio estado (vínculo atual com
// codigoAcademiaSolicitante); a confirmação de que codigoAcademiaSolicitante
// é de fato a academia de cadastro original depende do histórico de eventos
// no ledger (primeiro evento = EstudanteCriadoComVinculo) e por isso é
// responsabilidade do handler, ANTES de chamar este método — ver
// handlers.DeletarContaEstudantePorAcademia.
//
// "Vinculado" aqui é e.Status IN ('ativo', 'pendente_documentos') — o mesmo
// critério usado em todo o resto do código (ver comentário em Deletar acima).
//
// DeletadoPor recebe o ID da academia (não mais sempre o ID do próprio
// estudante) — ver comentário em EstudanteDeletadoEvent.
func (e *Estudante) DeletarPorAcademia(motivo, codigoAcademiaSolicitante string, deletadoPor uuid.UUID) error {
	if e.Status == "deletado" {
		return fmt.Errorf("estudante já está deletado")
	}
	if e.Status != "ativo" && e.Status != "pendente_documentos" {
		return fmt.Errorf("estudante não está vinculado a esta instituição no momento")
	}
	if e.CodigoAcademia == nil || *e.CodigoAcademia != codigoAcademiaSolicitante {
		return fmt.Errorf("estudante não pertence a esta instituição")
	}
	motivo = strings.TrimSpace(motivo)
	if motivo == "" {
		return fmt.Errorf("motivo da deleção é obrigatório")
	}

	event := &EstudanteDeletadoEvent{
		BaseEvent:   BaseEvent{EventType: "EstudanteDeletado", AggregateID: e.ID},
		Motivo:      motivo,
		DeletadoPor: deletadoPor,
		DeletedAt:   time.Now(),
	}
	e.RaiseEvent(event)
	return e.Apply(event)
}

// ============================================================================
// Apply handlers
// ============================================================================

func (e *Estudante) applyEstudanteCriadoComVinculo(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyEstudanteCriadoComVinculo: marshal error: %w", err)
	}
	var ev EstudanteCriadoComVinculoEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyEstudanteCriadoComVinculo: unmarshal error: %w", err)
	}
	e.Nome = ev.Nome
	e.CodigoEstudante = ev.CodigoEstudante
	e.BilheteIdentidade = ev.BilheteIdentidade
	e.Passaporte = ev.Passaporte
	e.Genero = ev.Genero
	e.DataNascimento = ev.DataNascimento
	e.AnoEscolar = ev.AnoEscolar
	e.AnoEscolarMedio = ev.AnoEscolarMedio
	e.AnoSuperior = ev.AnoSuperior
	e.SemestreAtual = ev.SemestreAtual
	e.CursoMedioID = ev.CursoMedioID
	e.CursoSuperiorID = ev.CursoSuperiorID
	e.StatusEscolarFundamental = ev.StatusEscolarFundamental
	e.StatusEscolarMedio = ev.StatusEscolarMedio
	e.StatusSuperior = ev.StatusSuperior
	e.CodigoAcademia = &ev.CodigoAcademia
	if ev.StatusGeral != "" {
		e.Status = ev.StatusGeral
	} else {
		e.Status = "ativo"
	}
	e.CreatedAt = ev.CreatedAt
	e.Documentos = ev.Documentos
	// Eventos antigos levavam o BI do encarregado: ele agora é da conta (Parte 9).
	delete(e.Documentos, CampoArquivoBIEncarregado)
	if e.AvaliacoesPorAno == nil {
		e.AvaliacoesPorAno = make(map[string]bool)
	}
	if e.NotasRegistradasPorChave == nil {
		e.NotasRegistradasPorChave = make(map[string]bool)
	}
	if e.FaltasRegistradasPorChave == nil {
		e.FaltasRegistradasPorChave = make(map[string]bool)
	}
	return nil
}

func (e *Estudante) applyFundamentalEmAndamento(event DomainEvent) error {
	data, _ := json.Marshal(event.GetPayload())
	var ev struct{ AnoEscolar string }
	_ = json.Unmarshal(data, &ev)
	e.StatusEscolarFundamental = "em_andamento"
	if event.GetEventType() == "FundamentalRetomado" && e.AnoEscolar != nil {
		return nil
	}
	if ev.AnoEscolar != "" {
		e.AnoEscolar = &ev.AnoEscolar
	}
	return nil
}

func (e *Estudante) applyFundamentalInativo(DomainEvent) error {
	e.StatusEscolarFundamental = "inativo"
	return nil
}
func (e *Estudante) applyFundamentalFinalizado(DomainEvent) error {
	e.StatusEscolarFundamental = "finalizado"
	return nil
}

func (e *Estudante) applyMedioEmAndamento(event DomainEvent) error {
	data, _ := json.Marshal(event.GetPayload())
	var ev struct {
		AnoEscolar string
		CursoID    uuid.UUID
	}
	_ = json.Unmarshal(data, &ev)
	e.StatusEscolarMedio = "em_andamento"
	if event.GetEventType() == "MedioRetomado" {
		if ev.CursoID != uuid.Nil && e.CursoMedioID != nil && *e.CursoMedioID == ev.CursoID && e.AnoEscolarMedio != nil {
			return nil
		}
		if ev.CursoID != uuid.Nil && (e.CursoMedioID == nil || *e.CursoMedioID != ev.CursoID) {
			inicio := "1_ano_medio"
			e.AnoEscolarMedio = &inicio
			e.CursoMedioID = &ev.CursoID
			return nil
		}
	}
	if ev.AnoEscolar != "" {
		e.AnoEscolarMedio = &ev.AnoEscolar
	}
	if ev.CursoID != uuid.Nil {
		e.CursoMedioID = &ev.CursoID
	}
	return nil
}

func (e *Estudante) applyMedioInativo(DomainEvent) error {
	e.StatusEscolarMedio = "inativo"
	return nil
}
func (e *Estudante) applyMedioFinalizado(DomainEvent) error {
	e.StatusEscolarMedio = "finalizado"
	return nil
}

func (e *Estudante) applySuperiorEmAndamento(event DomainEvent) error {
	data, _ := json.Marshal(event.GetPayload())
	var ev struct {
		CursoID       uuid.UUID
		AnoSuperior   string
		SemestreAtual int
	}
	_ = json.Unmarshal(data, &ev)
	e.StatusSuperior = "em_andamento"
	if event.GetEventType() == "MatriculaSuperiorReativada" {
		if ev.CursoID != uuid.Nil && e.CursoSuperiorID != nil && *e.CursoSuperiorID == ev.CursoID {
			return nil
		}
		if ev.CursoID != uuid.Nil {
			ano := "1_ano_superior"
			semestre := 1
			e.CursoSuperiorID = &ev.CursoID
			e.AnoSuperior = &ano
			e.SemestreAtual = &semestre
			return nil
		}
	}
	if ev.CursoID != uuid.Nil {
		e.CursoSuperiorID = &ev.CursoID
	}
	if ev.AnoSuperior != "" {
		e.AnoSuperior = &ev.AnoSuperior
	}
	if ev.SemestreAtual > 0 {
		e.SemestreAtual = &ev.SemestreAtual
	}
	return nil
}

func (e *Estudante) applySuperiorInativo(DomainEvent) error { e.StatusSuperior = "inativo"; return nil }

func (e *Estudante) applyEstudanteDesvinculadoDaAcademia(DomainEvent) error {
	e.Status = "inativo"
	return nil
}

func (e *Estudante) applyEstudanteDeletado(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyEstudanteDeletado: marshal error: %w", err)
	}
	var ev EstudanteDeletadoEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyEstudanteDeletado: unmarshal error: %w", err)
	}
	e.Status = "deletado"
	e.DeletadoPor = ev.DeletadoPor
	e.DeletedAt = ev.DeletedAt
	return nil
}

func (e *Estudante) applyEstudanteReintegrado(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyEstudanteReintegrado: marshal error: %w", err)
	}
	var ev EstudanteReintegradoEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyEstudanteReintegrado: unmarshal error: %w", err)
	}
	e.Status = "ativo"
	e.CodigoAcademia = &ev.CodigoAcademia
	switch ev.TipoEnsino {
	case "fundamental":
		e.StatusEscolarFundamental = "em_andamento"
		e.AnoEscolar = ev.AnoEscolar
	case "medio":
		e.StatusEscolarMedio = "em_andamento"
		e.AnoEscolarMedio = ev.AnoEscolarMedio
		e.CursoMedioID = ev.CursoMedioID
	case "superior":
		e.StatusSuperior = "em_andamento"
		e.AnoSuperior = ev.AnoSuperior
		e.SemestreAtual = ev.SemestreAtual
		e.CursoSuperiorID = ev.CursoSuperiorID
	}
	return nil
}

func (e *Estudante) applyCursoAlterado(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyCursoAlterado: marshal error: %w", err)
	}
	var ev CursoAlteradoEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyCursoAlterado: unmarshal error: %w", err)
	}
	if ev.TipoEnsino == "medio" {
		e.CursoMedioID = &ev.CursoID
		inicio := "1_ano_medio"
		e.AnoEscolarMedio = &inicio
	} else {
		e.CursoSuperiorID = &ev.CursoID
		ano := "1_ano_superior"
		semestre := 1
		e.AnoSuperior = &ano
		e.SemestreAtual = &semestre
	}
	return nil
}

func (e *Estudante) applyDadosPessoaisAtualizados(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyDadosPessoaisAtualizados: marshal error: %w", err)
	}
	var ev DadosPessoaisAtualizadosEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyDadosPessoaisAtualizados: unmarshal error: %w", err)
	}
	if ev.Nome != nil {
		e.Nome = *ev.Nome
	}
	// 2B-5: o contato (e-mail, telefones) deixou de ser estado do ledger: os
	// eventos antigos que o levam (DadosPessoaisAtualizados e
	// TelefoneEncarregadoAlterado, convertidos) são lidos, mas esses campos são
	// ignorados; o valor vigente vem de estudante_cadastro.
	// Cada pessoa tem BI ou passaporte: definir um retira o outro.
	if ev.BilheteIdentidade != nil {
		e.BilheteIdentidade = ev.BilheteIdentidade
		e.Passaporte = nil
		delete(e.Documentos, CampoArquivoPassaporteEstudante)
	}
	if ev.Passaporte != nil {
		e.Passaporte = ev.Passaporte
		e.BilheteIdentidade = nil
		delete(e.Documentos, CampoArquivoBIEstudante)
	}
	if ev.DataNascimento != nil {
		e.DataNascimento = *ev.DataNascimento
	}
	// Tarefa 98: o documento da solicitação substitui o documento oficial.
	for campo, doc := range map[string]*DocumentoMatricula{CampoArquivoBIEstudante: ev.DocumentoBI, CampoArquivoPassaporteEstudante: ev.DocumentoPassaporte} {
		if doc == nil {
			continue
		}
		if e.Documentos == nil {
			e.Documentos = map[string]DocumentoMatricula{}
		}
		e.Documentos[campo] = *doc
	}
	return nil
}

func temDocumentoDeEncarregado(documentos map[string]DocumentoMatricula) bool {
	_, bi := documentos[CampoArquivoBIEncarregado]
	_, pass := documentos[CampoArquivoPassaporteEncarregado]
	return bi || pass
}

func (e *Estudante) applyDadosAcademicosAtualizados(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("applyDadosAcademicosAtualizados: marshal error: %w", err)
	}
	var ev DadosAcademicosAtualizadosEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("applyDadosAcademicosAtualizados: unmarshal error: %w", err)
	}
	if ev.AnoEscolar != nil {
		e.AnoEscolar = ev.AnoEscolar
	}
	if ev.AnoEscolarMedio != nil {
		e.AnoEscolarMedio = ev.AnoEscolarMedio
	}
	if ev.AnoSuperior != nil {
		e.AnoSuperior = ev.AnoSuperior
	}
	if ev.CursoMedioID != nil {
		e.CursoMedioID = ev.CursoMedioID
	}
	if ev.CursoSuperiorID != nil {
		e.CursoSuperiorID = ev.CursoSuperiorID
	}
	return nil
}

func (e *Estudante) CompletarDocumentosPendentes(documentos map[string]DocumentoMatricula, efetuadoPor uuid.UUID) error {
	if e.Status != "pendente_documentos" {
		return fmt.Errorf("estudante não está pendente de documentos")
	}
	if e.CodigoAcademia == nil || e.CodigoEstudante == "" {
		return fmt.Errorf("estudante inválido")
	}
	if temDocumentoDeEncarregado(documentos) {
		return fmt.Errorf("os documentos do encarregado pertencem à conta do encarregado, não ao estudante")
	}
	documentosCompletos := map[string]DocumentoMatricula{}
	for k, v := range e.Documentos {
		documentosCompletos[k] = v
	}
	for k, v := range documentos {
		documentosCompletos[k] = v
	}
	if err := ValidarDocumentosMatricula(e.BilheteIdentidade, e.Passaporte, e.AnoEscolar, e.AnoEscolarMedio, e.AnoSuperior, documentosCompletos); err != nil {
		faltantes := DocumentosMatriculaFaltantes(e.BilheteIdentidade, e.Passaporte, e.AnoEscolar, e.AnoEscolarMedio, e.AnoSuperior, documentosCompletos)
		if len(faltantes) > 0 {
			return fmt.Errorf("documentos pendentes incompletos: %s (%w)", strings.Join(faltantes, ", "), err)
		}
		return err
	}
	event := &EstudanteDocumentosCompletadosEvent{BaseEvent: BaseEvent{EventType: "EstudanteDocumentosCompletados", AggregateID: e.ID}, CodigoEstudante: e.CodigoEstudante, CodigoAcademia: *e.CodigoAcademia, Documentos: documentos, CompletedAt: time.Now()}
	e.RaiseEvent(event)
	return e.Apply(event)
}

func (e *Estudante) applyEstudanteDocumentosCompletados(event DomainEvent) error {
	data, err := json.Marshal(event.GetPayload())
	if err != nil {
		return err
	}
	var ev EstudanteDocumentosCompletadosEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return err
	}
	if e.Documentos == nil {
		e.Documentos = map[string]DocumentoMatricula{}
	}
	for k, v := range ev.Documentos {
		if k == CampoArquivoBIEncarregado {
			continue
		}
		e.Documentos[k] = v
	}
	e.Status = "ativo"
	return nil
}

func (e *Estudante) AlterarNomePorSolicitacao(novo, codigoSolicitacao, decididoPor string) error {
	v := strings.TrimSpace(novo)
	if err := utils.ValidateNomeEstudante(v); err != nil {
		return err
	}
	ev := &NomeEstudanteAlteradoPorSolicitacaoEvent{BaseEvent: BaseEvent{EventType: "NomeEstudanteAlteradoPorSolicitacao", AggregateID: e.ID}, Nome: &v, CodigoSolicitacao: codigoSolicitacao, DecididoPor: decididoPor, UpdatedAt: time.Now()}
	e.RaiseEvent(ev)
	return e.Apply(ev)
}

// AlterarBilheteIdentidadePorSolicitacao altera o BI do estudante após
// aprovação da academia. documento é opcional (pode ser nil): quando
// presente (Tarefa 98), é o documento anexado à solicitação de edição, que
// passa a ser o documento oficial do BI do estudante
// (Estudante.Documentos["bi_estudante"]) — substituindo o anterior, mesmo
// que não houvesse nenhum documento registrado ainda. Quem monta esse
// DocumentoMatricula (promovendo o arquivo temporário da solicitação para o
// caminho definitivo no storage) é o handler
// (handlers.aplicarEdicaoAprovada), não este método — o aggregate só grava o
// que recebe.
func (e *Estudante) AlterarBilheteIdentidadePorSolicitacao(novo, codigoSolicitacao, decididoPor string, documento *DocumentoMatricula) error {
	v := strings.TrimSpace(novo)
	if v == "" {
		return fmt.Errorf("bilhete_identidade é obrigatório")
	}
	if !isNilOrBlank(e.Passaporte) && (documento == nil || !documento.TemReferenciaArquivo()) {
		return fmt.Errorf("para trocar o passaporte pelo bilhete de identidade é obrigatório o documento em PDF")
	}
	ev := &BilheteIdentidadeEstudanteAlteradoPorSolicitacaoEvent{BaseEvent: BaseEvent{EventType: "BilheteIdentidadeEstudanteAlteradoPorSolicitacao", AggregateID: e.ID}, BilheteIdentidade: &v, CodigoSolicitacao: codigoSolicitacao, DecididoPor: decididoPor, UpdatedAt: time.Now(), DocumentoBI: documento}
	e.RaiseEvent(ev)
	return e.Apply(ev)
}

// AlterarPassaportePorSolicitacao troca o documento do estudante pelo passaporte
// (ou atualiza o número) depois da aprovação da academia. O PDF é obrigatório.
func (e *Estudante) AlterarPassaportePorSolicitacao(novo, codigoSolicitacao, decididoPor string, documento *DocumentoMatricula) error {
	v, err := NormalizarNumeroDocumento(TipoDocumentoPassaporte, novo)
	if err != nil {
		return err
	}
	if documento == nil || !documento.TemReferenciaArquivo() {
		return fmt.Errorf("o documento do passaporte em PDF é obrigatório")
	}
	ev := &PassaporteEstudanteAlteradoPorSolicitacaoEvent{BaseEvent: BaseEvent{EventType: "PassaporteEstudanteAlteradoPorSolicitacao", AggregateID: e.ID}, Passaporte: &v, CodigoSolicitacao: codigoSolicitacao, DecididoPor: decididoPor, UpdatedAt: time.Now(), DocumentoPassaporte: documento}
	e.RaiseEvent(ev)
	return e.Apply(ev)
}

// AlterarPassaporteSemAcademia: autoatualização do estudante desvinculado.
func (e *Estudante) AlterarPassaporteSemAcademia(novo string, documento *DocumentoMatricula) error {
	v, err := NormalizarNumeroDocumento(TipoDocumentoPassaporte, novo)
	if err != nil {
		return err
	}
	if documento == nil || !documento.TemReferenciaArquivo() {
		return fmt.Errorf("o documento do passaporte em PDF é obrigatório")
	}
	ev := &PassaporteEstudanteAlteradoDiretamenteEvent{BaseEvent: BaseEvent{EventType: "PassaporteEstudanteAlteradoDiretamente", AggregateID: e.ID}, Passaporte: &v, UpdatedAt: time.Now(), DocumentoPassaporte: documento}
	e.RaiseEvent(ev)
	return e.Apply(ev)
}

type PassaporteEstudanteAlteradoPorSolicitacaoEvent struct {
	BaseEvent
	Passaporte                     *string
	CodigoSolicitacao, DecididoPor string
	UpdatedAt                      time.Time
	DocumentoPassaporte            *DocumentoMatricula
}

func (e *PassaporteEstudanteAlteradoPorSolicitacaoEvent) GetPayload() interface{} { return e }
func (e *PassaporteEstudanteAlteradoPorSolicitacaoEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

type PassaporteEstudanteAlteradoDiretamenteEvent struct {
	BaseEvent
	Passaporte          *string
	UpdatedAt           time.Time
	DocumentoPassaporte *DocumentoMatricula
}

func (e *PassaporteEstudanteAlteradoDiretamenteEvent) GetPayload() interface{} { return e }
func (e *PassaporteEstudanteAlteradoDiretamenteEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

func (e *Estudante) AlterarDataNascimentoPorSolicitacao(nova time.Time, codigoSolicitacao, decididoPor string) error {
	if err := validarDataNascimento(nova); err != nil {
		return err
	}
	ev := &DataNascimentoEstudanteAlteradaPorSolicitacaoEvent{BaseEvent: BaseEvent{EventType: "DataNascimentoEstudanteAlteradaPorSolicitacao", AggregateID: e.ID}, DataNascimento: &nova, CodigoSolicitacao: codigoSolicitacao, DecididoPor: decididoPor, UpdatedAt: time.Now()}
	e.RaiseEvent(ev)
	return e.Apply(ev)
}
func (e *Estudante) AlterarTelefoneEncarregado(telefone string) error {
	v := strings.TrimSpace(telefone)
	if err := utils.ValidatePhone(v); err != nil {
		return err
	}
	alterado := e.TelefoneEncarregado == nil || *e.TelefoneEncarregado != v
	// 2B-5: telefone não é dado crítico; vai para estudante_cadastro, sem evento.
	e.levantarCadastro(CadastroOp{Tipo: CadOpContato, TelefoneEncarregado: &v, TelefoneEncAlterado: alterado})
	e.aplicarContato(nil, nil, &v, false, alterado)
	return nil
}

type NomeEstudanteAlteradoPorSolicitacaoEvent struct {
	BaseEvent
	Nome                           *string
	CodigoSolicitacao, DecididoPor string
	UpdatedAt                      time.Time
}

func (e *NomeEstudanteAlteradoPorSolicitacaoEvent) GetPayload() interface{} { return e }
func (e *NomeEstudanteAlteradoPorSolicitacaoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

// AlterarBilheteIdentidadeSemAcademia altera o BI diretamente, sem
// solicitação/aprovação. Só deve ser chamado pelo handler quando o estudante
// NÃO está vinculado a nenhuma academia no momento — o que significa
// e.Status != "ativo" && e.Status != "pendente_documentos" (NUNCA
// e.CodigoAcademia == nil: esse campo permanece preenchido para sempre após
// o primeiro vínculo, mesmo depois de desvinculado — ver comentário em
// Estudante.Deletar). Quando o estudante está vinculado, o único caminho é
// AlterarBilheteIdentidadePorSolicitacao, que exige aprovação da academia.
// A checagem de status é responsabilidade do handler
// (PUT /estudante/bilhete-identidade), não deste método.
func (e *Estudante) AlterarBilheteIdentidadeSemAcademia(novo string, documento ...*DocumentoMatricula) error {
	v := strings.TrimSpace(novo)
	if v == "" {
		return fmt.Errorf("bilhete_identidade é obrigatório")
	}
	var doc *DocumentoMatricula
	if len(documento) > 0 {
		doc = documento[0]
	}
	if !isNilOrBlank(e.Passaporte) && (doc == nil || !doc.TemReferenciaArquivo()) {
		return fmt.Errorf("para trocar o passaporte pelo bilhete de identidade é obrigatório o documento em PDF")
	}
	ev := &BilheteIdentidadeEstudanteAlteradoDiretamenteEvent{
		BaseEvent:         BaseEvent{EventType: "BilheteIdentidadeEstudanteAlteradoDiretamente", AggregateID: e.ID},
		BilheteIdentidade: &v,
		UpdatedAt:         time.Now(),
		DocumentoBI:       doc,
	}
	e.RaiseEvent(ev)
	return e.Apply(ev)
}

type BilheteIdentidadeEstudanteAlteradoDiretamenteEvent struct {
	BaseEvent
	BilheteIdentidade *string
	UpdatedAt         time.Time
	DocumentoBI       *DocumentoMatricula
}

func (e *BilheteIdentidadeEstudanteAlteradoDiretamenteEvent) GetPayload() interface{} { return e }
func (e *BilheteIdentidadeEstudanteAlteradoDiretamenteEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

type BilheteIdentidadeEstudanteAlteradoPorSolicitacaoEvent struct {
	BaseEvent
	BilheteIdentidade              *string
	CodigoSolicitacao, DecididoPor string
	UpdatedAt                      time.Time
	// DocumentoBI é opcional (Tarefa 98): quando presente, substitui
	// Estudante.Documentos["bi_estudante"] pelo documento anexado à
	// solicitação de edição aprovada — mesmo que não houvesse nenhum
	// documento registrado ainda. Ver applyDadosPessoaisAtualizados.
	DocumentoBI *DocumentoMatricula
}

func (e *BilheteIdentidadeEstudanteAlteradoPorSolicitacaoEvent) GetPayload() interface{} { return e }
func (e *BilheteIdentidadeEstudanteAlteradoPorSolicitacaoEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

type DataNascimentoEstudanteAlteradaPorSolicitacaoEvent struct {
	BaseEvent
	DataNascimento                 *time.Time
	CodigoSolicitacao, DecididoPor string
	UpdatedAt                      time.Time
}

func (e *DataNascimentoEstudanteAlteradaPorSolicitacaoEvent) GetPayload() interface{} { return e }
func (e *DataNascimentoEstudanteAlteradaPorSolicitacaoEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

type TelefoneEncarregadoAlteradoEvent struct {
	BaseEvent
	TelefoneEncarregado *string
	TelefoneEncAlterado bool
	UpdatedAt           time.Time
}

func (e *TelefoneEncarregadoAlteradoEvent) GetPayload() interface{} { return e }
func (e *TelefoneEncarregadoAlteradoEvent) ToJSON() ([]byte, error) { return json.Marshal(e) }

func ValidarDataNascimentoPublic(data time.Time) error { return validarDataNascimento(data) }

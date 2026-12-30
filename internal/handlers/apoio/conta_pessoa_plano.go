package apoio

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"spuri/internal/db"
	"spuri/internal/domain/aggregates"
	"spuri/internal/projections"
	"spuri/internal/services"
	"spuri/internal/utils"
)

// Plano de Atualizações, Partes 4 e 5 — preparo de contas novas (secretário,
// professor, encarregado) e planejamento do encarregado no cadastro do
// estudante. Vive em apoio porque os pacotes de módulo só podem importar apoio
// (regra da Parte 2, protegida por TestPacotesDeModuloNaoSeImportam) e o
// cadastro do estudante e as rotas do encarregado compartilham esta lógica.

type PedidoConta struct {
	Nome           string  `json:"nome"`
	Genero         string  `json:"genero"`
	DataNascimento string  `json:"data_nascimento"`
	Telefone       string  `json:"telefone"`
	Email          *string `json:"email"`
}

// ContaPreparada é o resultado de PrepararConta: nada foi gravado ainda.
type ContaPreparada struct {
	Dados aggregates.DadosContaPessoa
	Senha string
	SMS   string // telefone normalizado 9XXXXXXXX
}

// PrepararConta valida o pedido e gera código e senha temporária. Nada é gravado.
func PrepararConta(c *gin.Context, tipo, quem string, p PedidoConta) (*ContaPreparada, bool) {
	// Os erros dizem de QUAL pessoa são ("encarregado: ..."): no cadastro do
	// estudante há duas pessoas no mesmo formulário.
	rotulo := map[string]string{"secretario": "secretário", "professor": "professor", "encarregado": "encarregado"}[tipo]
	falhar := func(err error) { utils.RespondWithValidationError(c, fmt.Errorf("%s: %w", rotulo, err)) }
	dn, err := ParseDataNascimento(p.DataNascimento)
	if err != nil {
		falhar(err)
		return nil, false
	}
	sms, err := TelefoneDestinoCredenciaisConta(p.Telefone, quem)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return nil, false
	}
	var email *string
	if p.Email != nil && strings.TrimSpace(*p.Email) != "" {
		e := strings.TrimSpace(*p.Email)
		if err := utils.ValidateEmail(e); err != nil {
			falhar(err)
			return nil, false
		}
		if EmailEmUso(c, e, "") {
			utils.RespondWithConflictError(c, "email já cadastrado no sistema")
			return nil, false
		}
		email = &e
	}
	codigo, err := GerarCodigoConta(c, tipo)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	senha, err := services.GenerateTempPassword()
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	d := aggregates.DadosContaPessoa{
		Codigo: codigo, Nome: p.Nome, Genero: p.Genero, DataNascimento: dn,
		Email: email, Telefone: sms, SenhaHash: string(hash),
	}
	// Valida já, para devolver 400 antes de qualquer escrita.
	if err := aggregates.ValidarDadosContaPessoa(d); err != nil {
		falhar(err)
		return nil, false
	}
	return &ContaPreparada{Dados: d, Senha: senha, SMS: sms}, true
}

// PlanoEncarregado é o resultado de PlanejarEncarregado: nada foi gravado ainda.
type PlanoEncarregado struct {
	// Existente != nil: o encarregado já tem conta e apenas ganha mais um educando.
	Existente *projections.ContaDTO
	// Novo != nil: conta a criar (com senha temporária em prep).
	Novo *aggregates.Encarregado
	prep *ContaPreparada
	// guard impede duas contas novas para o mesmo telefone ao mesmo tempo
	// (a projeção é assíncrona: a consulta por telefone pode ainda não ver a anterior).
	guard         *db.UniqueGuardReservation
	guardConsumed bool

	relacao, relacaoOutro *string

	// Parte 9 — documento da CONTA do encarregado.
	docTipo, docNumero string       // documento efetivo (guardado ou a gravar)
	gravarDocumento    bool         // há algo a gravar na conta
	arquivo            *UploadedPDF // PDF a armazenar (nil no modo pendente)
	arquivoArmazenado  string       // caminho já gravado, para descartar em falha
}

// OpcoesPlanoEncarregado descreve o contexto do planejamento (Parte 9).
type OpcoesPlanoEncarregado struct {
	CodigoAcademia string
	// Arquivos recebidos: bi_encarregado e/ou passaporte_encarregado.
	Arquivos map[string]UploadedPDF
	// ExigirDocumento é falso só no cadastro "pendente de documentos".
	ExigirDocumento bool
}

// Documento devolve o tipo e o número do documento deste encarregado.
func (p *PlanoEncarregado) Documento() (tipo, numero string) { return p.docTipo, p.docNumero }

// GravarDocumento armazena o PDF e prepara o comando na conta. Deve ser chamado
// com o agregado devolvido por Agregado, antes de salvar.
func (p *PlanoEncarregado) GravarDocumento(c *gin.Context, enc *aggregates.Encarregado, por *uuid.UUID) error {
	if !p.gravarDocumento {
		return nil
	}
	if p.arquivo == nil {
		return enc.RegistrarNumeroSemArquivo(p.docTipo, p.docNumero, por)
	}
	provider, err := StorageDaRequisicao(c)
	if err != nil {
		return err
	}
	doc, err := ArmazenarDocumentoEncarregado(provider, p.Codigo(), p.docTipo, *p.arquivo)
	if err != nil {
		return fmt.Errorf("falha ao guardar o documento do encarregado: %w", err)
	}
	p.arquivoArmazenado = doc.Path
	return enc.DefinirDocumento(p.docTipo, p.docNumero, doc, por)
}

// DescartarDocumento apaga o PDF armazenado quando o cadastro falha.
func (p *PlanoEncarregado) DescartarDocumento(c *gin.Context) {
	if p == nil || p.arquivoArmazenado == "" {
		return
	}
	if provider, err := StorageDaRequisicao(c); err == nil {
		_ = provider.Delete(p.arquivoArmazenado)
	}
	p.arquivoArmazenado = ""
}

// documentoInformado lê o BI OU o passaporte do bloco e o PDF correspondente.
func documentoInformado(b BlocoEncarregado, arquivos map[string]UploadedPDF) (tipo, numero string, pdf *UploadedPDF, err error) {
	bi, pass := strings.TrimSpace(b.BilheteIdentidade), strings.TrimSpace(b.Passaporte)
	if bi != "" && pass != "" {
		return "", "", nil, fmt.Errorf("informe o bilhete de identidade OU o passaporte do encarregado, nunca os dois")
	}
	arqBI, temBI := arquivos[aggregates.CampoArquivoBIEncarregado]
	arqPass, temPass := arquivos[aggregates.CampoArquivoPassaporteEncarregado]
	if temBI && bi == "" {
		return "", "", nil, fmt.Errorf("bi_encarregado foi enviado sem o número: informe o bilhete de identidade do encarregado")
	}
	if temPass && pass == "" {
		return "", "", nil, fmt.Errorf("passaporte_encarregado foi enviado sem o número: informe o passaporte do encarregado")
	}
	switch {
	case bi != "":
		tipo, numero = aggregates.TipoDocumentoBI, bi
		if temBI {
			pdf = &arqBI
		}
	case pass != "":
		tipo, numero = aggregates.TipoDocumentoPassaporte, pass
		if temPass {
			pdf = &arqPass
		}
	default:
		return "", "", nil, nil
	}
	numero, err = aggregates.NormalizarNumeroDocumento(tipo, numero)
	if err != nil {
		return "", "", nil, fmt.Errorf("encarregado: %w", err)
	}
	return tipo, numero, pdf, nil
}

// validarDocumentoNovo confere o que só importa quando o documento vai ser
// GRAVADO na conta: passaporte aceito e não ser o documento de um educando.
func validarDocumentoNovo(c *gin.Context, codigoAcademia, tipo, numero string) bool {
	if tipo == aggregates.TipoDocumentoPassaporte {
		aceita, err := AcademiaAceitaPassaporte(c.Request.Context(), GetDbClient(c), codigoAcademia)
		if err != nil {
			utils.RespondWithInternalError(c, err)
			return false
		}
		if !aceita {
			utils.RespondWithValidationError(c, errors.New(MensagemPassaporteDesativado))
			return false
		}
	}
	doAluno, err := GetEstudanteProjection(c).DocumentoPrincipalDeEstudanteEscolar(tipo, numero)
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return false
	}
	if doAluno {
		utils.RespondWithValidationError(c, fmt.Errorf("o documento do encarregado não pode ser o documento principal de um estudante escolar"))
		return false
	}
	return true
}

// Telefone devolve o telefone (normalizado) do encarregado do plano.
func (p *PlanoEncarregado) Telefone() string {
	if p.Existente != nil {
		return p.Existente.Telefone
	}
	return p.prep.SMS
}

// Nome devolve o nome do encarregado do plano.
func (p *PlanoEncarregado) Nome() string {
	if p.Existente != nil {
		return p.Existente.Nome
	}
	return p.prep.Dados.Nome
}

// ContaNova diz se o plano cria uma conta (e, portanto, envia credenciais).
func (p *PlanoEncarregado) ContaNova() bool { return p.Novo != nil }

// PlanejarEncarregado valida o bloco e decide entre reutilizar e criar. Em caso
// de erro já respondeu à requisição (ok=false). criadoPor é quem cadastra.
//
// O encarregado que já existe é achado pelo BI ou passaporte (Parte 9), pelo
// telefone ou pelo e-mail. Os documentos dele são reaproveitados: um número
// diferente do guardado é recusado, nunca sobrescrito.
func PlanejarEncarregado(c *gin.Context, b BlocoEncarregado, criadoPor *uuid.UUID, op OpcoesPlanoEncarregado) (*PlanoEncarregado, bool) {
	rel, relOutro, err := aggregates.ValidarRelacao(b.Relacao, b.RelacaoOutro)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return nil, false
	}
	docTipo, docNumero, docPDF, err := documentoInformado(b, op.Arquivos)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return nil, false
	}
	email := ""
	if b.Email != nil {
		email = strings.TrimSpace(*b.Email)
	}
	proj := GetContasProjection(c)
	var porDocumento, porTelefone, porEmail *projections.ContaDTO
	if docNumero != "" {
		if porDocumento, err = proj.GetEncarregadoPorDocumento(docTipo, docNumero); err != nil {
			utils.RespondWithInternalError(c, err)
			return nil, false
		}
	}
	// O telefone é obrigatório para criar a conta; para achar pelo documento, não.
	tel := ""
	if strings.TrimSpace(b.Telefone) != "" || porDocumento == nil {
		if tel, err = TelefoneDestinoCredenciaisConta(b.Telefone, "do encarregado"); err != nil {
			utils.RespondWithValidationError(c, err)
			return nil, false
		}
		if porTelefone, err = proj.GetEncarregadoPorContato(tel, ""); err != nil {
			utils.RespondWithInternalError(c, err)
			return nil, false
		}
	}
	if email != "" {
		if porEmail, err = proj.GetEncarregadoPorContato("", email); err != nil {
			utils.RespondWithInternalError(c, err)
			return nil, false
		}
	}
	var existente *projections.ContaDTO
	for _, achado := range []*projections.ContaDTO{porDocumento, porTelefone, porEmail} {
		if achado == nil {
			continue
		}
		if existente != nil && existente.ID != achado.ID {
			utils.RespondWithConflictError(c, "o documento, o telefone e o e-mail informados pertencem a encarregados diferentes")
			return nil, false
		}
		existente = achado
	}
	if existente != nil {
		return planoParaExistente(c, existente, rel, relOutro, docTipo, docNumero, docPDF, op)
	}
	if op.ExigirDocumento {
		if docNumero == "" {
			utils.RespondWithValidationError(c, fmt.Errorf("o documento do encarregado é obrigatório para estudante escolar: informe o bilhete de identidade ou o passaporte, com o PDF"))
			return nil, false
		}
		if docPDF == nil {
			utils.RespondWithValidationError(c, fmt.Errorf("o PDF do documento do encarregado é obrigatório junto do número"))
			return nil, false
		}
	}
	if docNumero != "" && !validarDocumentoNovo(c, op.CodigoAcademia, docTipo, docNumero) {
		return nil, false
	}
	prep, ok := PrepararConta(c, aggregates.TipoContaEncarregado, "do encarregado", PedidoConta{
		Nome: b.Nome, Genero: b.Genero, DataNascimento: b.DataNascimento, Telefone: tel, Email: b.Email,
	})
	if !ok {
		return nil, false
	}
	novo := aggregates.NewEncarregado()
	if err := novo.Criar(prep.Dados, criadoPor); err != nil {
		utils.RespondWithValidationError(c, err)
		return nil, false
	}
	if err := novo.DefinirSenhaTemporaria(); err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	guardOpts := db.UniqueGuardOptions{UserType: "encarregado"}
	if criadoPor != nil {
		guardOpts.UserID = criadoPor.String()
	}
	guard, err := db.NewUniqueOperationGuard(GetDbClient(c)).WithContext(c.Request.Context()).Reserve("encarregado:telefone", prep.SMS, guardOpts)
	if errors.Is(err, db.ErrUniqueOperationInProgress) {
		// O telefone já foi usado para criar uma conta cuja projeção pode ainda não
		// estar pronta (irmãos cadastrados em sequência, sobretudo em lote): em vez
		// de falhar, recupera o encarregado pelo próprio ledger, via a reserva consumida.
		if dto, achou := encarregadoPelaReservaDoTelefone(c, prep.SMS); achou {
			if dto.Status != aggregates.StatusContaAtivo {
				utils.RespondWithConflictError(c, "o encarregado identificado está desativado")
				return nil, false
			}
			return planoParaExistente(c, dto, rel, relOutro, docTipo, docNumero, docPDF, op)
		}
		utils.RespondWithConflictError(c, "já existe um cadastro de encarregado em andamento com este telefone; aguarde alguns instantes e tente de novo")
		return nil, false
	}
	if err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	}
	return &PlanoEncarregado{Novo: novo, prep: prep, guard: guard, relacao: rel, relacaoOutro: relOutro,
		docTipo: docTipo, docNumero: docNumero, gravarDocumento: docNumero != "", arquivo: docPDF}, true
}

// PlanejarDocumentoDaConta completa o documento de uma conta já conhecida (ex.:
// ao completar os documentos de um estudante pendente).
func PlanejarDocumentoDaConta(c *gin.Context, conta *projections.ContaDTO, b BlocoEncarregado, op OpcoesPlanoEncarregado) (*PlanoEncarregado, bool) {
	tipo, numero, pdf, err := documentoInformado(b, op.Arquivos)
	if err != nil {
		utils.RespondWithValidationError(c, err)
		return nil, false
	}
	if numero == "" {
		utils.RespondWithValidationError(c, fmt.Errorf("informe o número do documento do encarregado"))
		return nil, false
	}
	if outra, err := GetContasProjection(c).GetEncarregadoPorDocumento(tipo, numero); err != nil {
		utils.RespondWithInternalError(c, err)
		return nil, false
	} else if outra != nil && outra.ID != conta.ID {
		utils.RespondWithConflictError(c, "este documento já pertence a outro encarregado")
		return nil, false
	}
	return planoParaExistente(c, conta, nil, nil, tipo, numero, pdf, op)
}

// planoParaExistente reaproveita a conta (e o documento) de quem já existe.
func planoParaExistente(c *gin.Context, existente *projections.ContaDTO, rel, relOutro *string, docTipo, docNumero string, docPDF *UploadedPDF, op OpcoesPlanoEncarregado) (*PlanoEncarregado, bool) {
	if existente.Status != aggregates.StatusContaAtivo {
		utils.RespondWithConflictError(c, "o encarregado identificado está desativado")
		return nil, false
	}
	plano := &PlanoEncarregado{Existente: existente, relacao: rel, relacaoOutro: relOutro}
	guardado := existente.Documento
	if guardado != nil {
		if docNumero != "" && (docTipo != guardado.Tipo || !strings.EqualFold(docNumero, guardado.Numero)) {
			utils.RespondWithConflictError(c, "o documento informado é diferente do guardado na conta deste encarregado: só o próprio encarregado pode alterá-lo, na conta dele")
			return nil, false
		}
		plano.docTipo, plano.docNumero = guardado.Tipo, guardado.Numero
		if guardado.Completo() {
			return plano, true // nada é pedido nem guardado de novo
		}
	} else {
		plano.docTipo, plano.docNumero = docTipo, docNumero
	}
	// A conta ainda não tem o documento completo: completa com o que veio.
	if docPDF == nil && op.ExigirDocumento {
		utils.RespondWithValidationError(c, fmt.Errorf("o encarregado ainda não tem o documento na conta: informe o número e o PDF do bilhete de identidade ou do passaporte"))
		return nil, false
	}
	if docPDF != nil || (guardado == nil && docNumero != "") {
		if !validarDocumentoNovo(c, op.CodigoAcademia, plano.docTipo, plano.docNumero) {
			return nil, false
		}
		plano.gravarDocumento, plano.arquivo = true, docPDF
	}
	return plano, true
}

// encarregadoPelaReservaDoTelefone devolve o encarregado criado com este telefone
// lendo o agregado do ledger (não da projeção), para o caso de a projeção ainda
// não ter processado a criação.
func encarregadoPelaReservaDoTelefone(c *gin.Context, telefone string) (*projections.ContaDTO, bool) {
	var idStr string
	err := GetDbClient(c).DB().QueryRow(`
		SELECT aggregate_id::text FROM unique_operation_guards
		 WHERE scope = 'encarregado:telefone' AND key = $1 AND status = 'consumed' AND aggregate_id IS NOT NULL
		 ORDER BY consumed_at DESC LIMIT 1`, telefone).Scan(&idStr)
	if err != nil {
		return nil, false
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, false
	}
	agg, err := GetRepository(c).Load(id, aggregates.AggregateEncarregado)
	if err != nil {
		return nil, false
	}
	enc, ok := agg.(*aggregates.Encarregado)
	if !ok || enc.Status == "" {
		return nil, false
	}
	return &projections.ContaDTO{
		ID: enc.ID, Tipo: aggregates.TipoContaEncarregado, Codigo: enc.Codigo, Nome: enc.Nome, Telefone: enc.Telefone,
		Email: enc.Email, Status: enc.Status, EmailVerificado: enc.EmailVerificado,
		DataNascimento: enc.DataNascimento.Format("2006-01-02"), Documento: enc.Documento,
	}, true
}

// Concluir encerra o plano: sucesso consome a reserva do telefone; falha a
// libera. Deve ser chamado (com defer) por quem chamou PlanejarEncarregado.
func (p *PlanoEncarregado) Concluir(sucesso bool) {
	if p == nil || p.guard == nil || p.guardConsumed {
		return
	}
	if sucesso {
		if err := p.guard.Consume(p.Novo.ID); err == nil {
			p.guardConsumed = true
		}
		return
	}
	_ = p.guard.Release()
}

// Agregado devolve o agregado do encarregado do plano pronto para receber o
// vínculo (carrega o existente do ledger).
func (p *PlanoEncarregado) Agregado(c *gin.Context) (*aggregates.Encarregado, error) {
	if p.Novo != nil {
		return p.Novo, nil
	}
	agg, err := GetRepository(c).Load(p.Existente.ID, aggregates.AggregateEncarregado)
	if err != nil {
		return nil, err
	}
	enc, ok := agg.(*aggregates.Encarregado)
	if !ok {
		return nil, fmt.Errorf("tipo de aggregate inesperado")
	}
	return enc, nil
}

// Vincular liga o encarregado do plano ao estudante.
func (p *PlanoEncarregado) Vincular(enc *aggregates.Encarregado, estudanteID uuid.UUID, codigoEstudante string, por *uuid.UUID) error {
	return enc.VincularEducando(estudanteID, codigoEstudante, p.relacao, p.relacaoOutro, por)
}

// EnviarCredenciais envia o SMS da conta NOVA (nada para encarregado existente).
func (p *PlanoEncarregado) EnviarCredenciais(c *gin.Context, ator AtorComunicacao, audit db.AuditContext) *ResultadoCredenciais {
	if p.Novo == nil {
		return nil
	}
	r := EnviarCredenciaisSMS(c.Request.Context(), c, ator, audit, p.prep.SMS, p.prep.Dados.Nome, p.prep.Dados.Codigo, p.prep.Senha, false)
	if ator.Tipo == "academia" {
		AcompanharEntregaCredenciais(context.WithoutCancel(c.Request.Context()), GetDbClient(c), audit, ator.ID, ator.CodigoAcademia,
			PendenteTipoEncarregado, p.ID(), p.Codigo(), p.Nome(), r)
	}
	return &r
}

// Codigo devolve o código de login do encarregado (conta nova ou existente).
func (p *PlanoEncarregado) Codigo() string {
	if p.Existente != nil {
		return p.Existente.Codigo
	}
	return p.prep.Dados.Codigo
}

// ID devolve o id do encarregado (conta nova ou existente).
func (p *PlanoEncarregado) ID() uuid.UUID {
	if p.Existente != nil {
		return p.Existente.ID
	}
	return p.Novo.ID
}

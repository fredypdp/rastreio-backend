package notificacoes

// Notificações de segurança e conta (Plano 1, Parte 22). São do sistema: não
// dependem de módulo, saem por e-mail e o SMS só na lista fechada. Nenhuma leva
// segredo, código nem o novo contacto.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"spuri/internal/services"
	"spuri/internal/utils"
)

// Conta é o que um aviso precisa de saber sobre quem o recebe.
type Conta struct {
	ID                 uuid.UUID
	Tipo               string
	Nome               string
	Email              string
	EmailVerificado    bool
	Telefone           string
	TelefoneVerificado bool
	CodigoAcademia     string // só na conta de academia
}

// CarregarConta lê os contactos PRÓPRIOS da conta (mesmo desativada ou eliminada).
func (s *Servico) CarregarConta(ctx context.Context, tipo string, id uuid.UUID) (Conta, error) {
	c := Conta{ID: id, Tipo: tipo}
	var query string
	args := []any{id}
	cred := func(tabela string) string {
		return `COALESCE((SELECT cr.email_verificado FROM credenciais_conta cr WHERE cr.conta_tipo = '` + tabela + `' AND cr.conta_id = x.id), FALSE)`
	}
	switch tipo {
	case "admin":
		query = `SELECT x.nome, x.email, ` + cred("admin") + `, x.telefone, COALESCE(x.telefone_verificado, FALSE), '' FROM projection_admins x WHERE x.id = $1`
	case "academia":
		query = `SELECT x.nome, x.email, ` + cred("academia") + `, x.telefone, COALESCE(x.telefone_verificado, FALSE), x.codigo_academia FROM projection_academias x WHERE x.id = $1`
	case "estudante":
		query = `SELECT x.nome, cad.email, ` + cred("estudante") + `, cad.telefone, COALESCE(cad.telefone_verificado, FALSE), ''
			FROM projection_estudantes x LEFT JOIN estudante_cadastro cad ON cad.estudante_id = x.id WHERE x.id = $1`
	case "secretario", "professor", "encarregado":
		query = `SELECT x.nome, x.email, COALESCE((SELECT cr.email_verificado FROM credenciais_conta cr WHERE cr.conta_tipo = x.tipo AND cr.conta_id = x.id), FALSE),
			x.telefone, COALESCE(x.telefone_verificado, FALSE), '' FROM projection_contas_pessoa x WHERE x.id = $1 AND x.tipo = $2`
		args = append(args, tipo)
	default:
		return c, fmt.Errorf("notificacoes: tipo de conta inválido %q", tipo)
	}
	var nome, email, telefone, codigo sql.NullString
	if err := s.dbx().QueryRowContext(ctx, query, args...).Scan(&nome, &email, &c.EmailVerificado, &telefone, &c.TelefoneVerificado, &codigo); err != nil {
		return c, fmt.Errorf("notificacoes: carregar conta %s: %w", tipo, err)
	}
	c.Nome, c.Email, c.CodigoAcademia = nome.String, strings.TrimSpace(email.String), codigo.String
	if n, err := utils.NormalizarTelefoneNacional(telefone.String); err == nil {
		c.Telefone = n
	}
	return c, nil
}

// ContaDeAviso é para onde vão os avisos da conta: no estudante aplica a regra
// única de contacto (nível escolar → encarregado, sem queda para o estudante).
func (s *Servico) ContaDeAviso(ctx context.Context, tipo string, id uuid.UUID) (Conta, error) {
	c, err := s.CarregarConta(ctx, tipo, id)
	if err != nil || tipo != "estudante" {
		return c, err
	}
	r, err := services.ResolverContatoDoEstudante(s.dbx(), id)
	if err != nil {
		return c, err
	}
	c.Telefone, c.Email, c.EmailVerificado = r.Telefone, "", r.EmailVerificado
	if r.Email != nil {
		c.Email = strings.TrimSpace(*r.Email)
	}
	return c, nil
}

type aviso struct {
	evento         Evento
	assunto, texto string
	sms            string // vazio = sem SMS
}

func (s *Servico) enviarAviso(ctx context.Context, c Conta, a aviso, comEmail bool) error {
	ocorrencia := uuid.NewString()
	base := Mensagem{Evento: a.evento, Nome: c.Nome, Assunto: a.assunto, UsuarioID: c.ID, UsuarioTipo: c.Tipo,
		CodigoAcademia: c.CodigoAcademia, Ocorrencia: ocorrencia}
	var msgs []Mensagem
	if comEmail && c.Email != "" {
		m := base
		m.Canal, m.Destinatario, m.Texto = CanalEmail, c.Email, a.texto
		msgs = append(msgs, m)
	}
	if a.sms != "" && c.Telefone != "" {
		m := base
		m.Canal, m.Destinatario, m.Texto = CanalSMS, c.Telefone, a.sms
		msgs = append(msgs, m)
	}
	if len(msgs) == 0 {
		return nil
	}
	return s.Enfileirar(ctx, msgs...)
}

const naoFoi = " Se não foi você, contacte o suporte e altere a sua senha."

// AvisarSenhaAlterada (evento 6): SMS só quando não há e-mail verificado.
func (s *Servico) AvisarSenhaAlterada(ctx context.Context, tipo string, id uuid.UUID) error {
	c, err := s.ContaDeAviso(ctx, tipo, id)
	if err != nil {
		return err
	}
	a := aviso{evento: EvSenhaAlterada, assunto: "A sua senha foi alterada - Spuri",
		texto: "A senha da sua conta no Spuri foi alterada." + naoFoi}
	if c.Email == "" || !c.EmailVerificado {
		a.sms = "Spuri: a senha da sua conta foi alterada. Se nao foi voce, contacte o suporte."
	}
	return s.enviarAviso(ctx, c, a, true)
}

// AvisarDoisFatores (eventos 3 e 4): a desativação avisa sempre também por SMS.
func (s *Servico) AvisarDoisFatores(ctx context.Context, tipo string, id uuid.UUID, ativado bool) error {
	c, err := s.ContaDeAviso(ctx, tipo, id)
	if err != nil {
		return err
	}
	a := aviso{evento: EvDoisFatoresAtivado, assunto: "Verificação em duas etapas ativada - Spuri",
		texto: "A verificação em duas etapas foi ativada na sua conta." + naoFoi}
	if !ativado {
		a = aviso{evento: EvDoisFatoresDesativo, assunto: "Verificação em duas etapas desativada - Spuri",
			texto: "A verificação em duas etapas foi desativada na sua conta." + naoFoi,
			sms:   "Spuri: a verificacao em duas etapas da sua conta foi desativada. Se nao foi voce, contacte o suporte."}
	}
	return s.enviarAviso(ctx, c, a, true)
}

// AvisarContatoAlterado (eventos 7 e 8). antes traz os contactos ANTERIORES: é
// para eles que o aviso vai. O novo valor não é revelado.
func (s *Servico) AvisarContatoAlterado(ctx context.Context, campo string, antes Conta) error {
	a := aviso{evento: EvEmailAlterado, assunto: "O e-mail da sua conta foi alterado - Spuri",
		texto: "O e-mail da sua conta no Spuri foi alterado. Este é o endereço anterior." + naoFoi,
		sms:   "Spuri: o e-mail da sua conta foi alterado. Se nao foi voce, contacte o suporte."}
	if campo == "telefone" {
		a = aviso{evento: EvTelefoneAlterado, assunto: "O telefone da sua conta foi alterado - Spuri",
			texto: "O número de telefone da sua conta no Spuri foi alterado." + naoFoi,
			sms:   "Spuri: o telefone da sua conta foi alterado. Se nao foi voce, contacte o suporte."}
	}
	return s.enviarAviso(ctx, antes, a, true)
}

// AcaoContaAdmin são as ações sobre um administrador que o avisam (evento 11).
type AcaoContaAdmin string

const (
	AdminRoleAlterada AcaoContaAdmin = "role"
	AdminDesativado   AcaoContaAdmin = "desativado"
	AdminDeletado     AcaoContaAdmin = "deletado"
)

// AvisarContaAdmin avisa o administrador por e-mail.
func (s *Servico) AvisarContaAdmin(ctx context.Context, id uuid.UUID, acao AcaoContaAdmin, detalhe string) error {
	c, err := s.CarregarConta(ctx, "admin", id)
	if err != nil {
		return err
	}
	a := aviso{evento: EvContaAdmin}
	switch acao {
	case AdminRoleAlterada:
		a.assunto, a.texto = "O seu nível de administrador mudou - Spuri", "O seu nível de administrador no Spuri passou a ser "+detalhe+"."
	case AdminDesativado:
		a.assunto, a.texto = "A sua conta de administrador foi desativada - Spuri", "A sua conta de administrador foi desativada. Motivo: "+detalhe
	case AdminDeletado:
		a.assunto, a.texto = "A sua conta de administrador foi eliminada - Spuri", "A sua conta de administrador foi eliminada. Motivo: "+detalhe
	default:
		return fmt.Errorf("notificacoes: ação de administrador inválida %q", acao)
	}
	return s.enviarAviso(ctx, c, a, true)
}

// AvisarAcademiaAprovada (evento 12) manda só o SMS: o e-mail da aprovação do
// cadastro já é enviado pelo próprio fluxo.
func (s *Servico) AvisarAcademiaAprovada(ctx context.Context, id uuid.UUID) error {
	return s.avisarEstadoAcademia(ctx, id, true, "", false)
}

// AvisarEstadoAcademia (eventos 12 e 13): e-mail e SMS, sempre.
func (s *Servico) AvisarEstadoAcademia(ctx context.Context, id uuid.UUID, ativada bool, motivo string) error {
	return s.avisarEstadoAcademia(ctx, id, ativada, motivo, true)
}

func (s *Servico) avisarEstadoAcademia(ctx context.Context, id uuid.UUID, ativada bool, motivo string, comEmail bool) error {
	c, err := s.CarregarConta(ctx, "academia", id)
	if err != nil {
		return err
	}
	a := aviso{evento: EvAcademiaAtivada, assunto: "A sua instituição foi ativada - Spuri",
		texto: "A instituição " + c.Nome + " foi ativada no Spuri. Já pode utilizar o sistema.",
		sms:   "Spuri: a sua instituicao foi ativada. Ja pode utilizar o sistema."}
	if !ativada {
		a = aviso{evento: EvAcademiaDesativada, assunto: "A sua instituição foi desativada - Spuri",
			texto: "A instituição " + c.Nome + " foi desativada no Spuri. Motivo: " + motivo,
			sms:   "Spuri: a sua instituicao foi desativada. Motivo: " + motivo}
	}
	return s.enviarAviso(ctx, c, a, comEmail)
}

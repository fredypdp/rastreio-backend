package services

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"spuri/internal/cadastros"
	"spuri/internal/db"
	"spuri/internal/projections"
	"spuri/internal/sysconfig"
)

// MascaraSegredo é tudo o que a API mostra de um segredo. Nenhum pedaço do
// valor (nem os últimos caracteres) sai em resposta ou em log.
const MascaraSegredo = "********"

// ErrConfiguracaoSemValorNoBanco: tentativa de remover o que não está gravado.
var ErrConfiguracaoSemValorNoBanco = errors.New("não há valor gravado no banco para esta configuração")

// ConfiguracaoSistemaView é uma configuração como a tela de administração a vê.
// Valor é o valor efetivo e fica nil para segredo (que só tem Mascara).
type ConfiguracaoSistemaView struct {
	Chave             string     `json:"chave"`
	Grupo             string     `json:"grupo"`
	Descricao         string     `json:"descricao"`
	Tipo              string     `json:"tipo"`
	Aplicacao         string     `json:"aplicacao"`
	Observacao        string     `json:"observacao,omitempty"`
	Exemplo           string     `json:"exemplo,omitempty"`
	Opcoes            []string   `json:"opcoes,omitempty"`
	Inteiro           bool       `json:"inteiro,omitempty"`
	Min               *float64   `json:"min,omitempty"`
	Max               *float64   `json:"max,omitempty"`
	Segredo           bool       `json:"segredo"`
	Origem            string     `json:"origem"`
	DefinidaNoBanco   bool       `json:"definida_no_banco"`
	Valor             *string    `json:"valor"`
	Mascara           string     `json:"mascara,omitempty"`
	AtualizadoEm      *time.Time `json:"atualizado_em,omitempty"`
	AtualizadoPorID   *uuid.UUID `json:"atualizado_por_id,omitempty"`
	AtualizadoPorNome *string    `json:"atualizado_por_nome,omitempty"`
}

// ConfiguracaoSistemaService grava e lista as configurações do sistema. Desde
// a Tarefa 139 (Parte 2B, entrega 2B-1) a gravação é CRUD: o valor (ou o
// cifrado do cofre), a linha da configuração e a auditoria entram na mesma
// transação (cadastros.ConfiguracaoSistemaRepo).
type ConfiguracaoSistemaService struct {
	client *db.Client
	repo   *cadastros.ConfiguracaoSistemaRepo
	proj   *projections.ConfiguracaoSistemaProjection
}

func NovaConfiguracaoSistemaService(client *db.Client) *ConfiguracaoSistemaService {
	return &ConfiguracaoSistemaService{
		client: client, repo: cadastros.NovoConfiguracaoSistemaRepo(client),
		proj: projections.NewConfiguracaoSistemaProjection(client),
	}
}

// Listar devolve todas as configurações aprovadas, na ordem da lista, com o
// valor efetivo (banco → ambiente) e a origem. Antes de montar, relê o banco
// para refletir alterações feitas por outra instância.
func (s *ConfiguracaoSistemaService) Listar(ctx context.Context) ([]ConfiguracaoSistemaView, error) {
	if err := sysconfig.Recarregar(ctx); err != nil {
		log.Printf("[sysconfig] listar: não foi possível reler o banco: %v", err)
	}
	linhas, err := s.proj.Listar()
	if err != nil {
		return nil, err
	}
	defs := sysconfig.Definicoes()
	out := make([]ConfiguracaoSistemaView, 0, len(defs))
	for _, d := range defs {
		out = append(out, montarView(d, linhas[d.Chave]))
	}
	return out, nil
}

func montarView(d sysconfig.Definicao, l projections.ConfiguracaoSistemaLinha) ConfiguracaoSistemaView {
	efetivo, origem := sysconfig.Valor(d.Chave)
	v := ConfiguracaoSistemaView{
		Chave: d.Chave, Grupo: d.Grupo, Descricao: d.Descricao, Tipo: string(d.Tipo),
		Aplicacao: string(d.Aplicacao), Observacao: d.Observacao, Exemplo: d.Exemplo,
		Opcoes: d.Opcoes, Inteiro: d.Inteiro, Min: d.Min, Max: d.Max,
		Segredo: d.Segredo(), Origem: string(origem), DefinidaNoBanco: origem == sysconfig.OrigemBanco,
	}
	if d.Segredo() {
		if origem != sysconfig.OrigemNaoDefinida {
			v.Mascara = MascaraSegredo
		}
	} else if origem != sysconfig.OrigemNaoDefinida {
		v.Valor = &efetivo
	}
	if l.Chave != "" {
		t := l.AtualizadoEm
		v.AtualizadoEm, v.AtualizadoPorID, v.AtualizadoPorNome = &t, l.PorID, l.PorNome
	}
	return v
}

// Definir valida e grava o valor da chave. Devolve a configuração já com o
// novo valor efetivo. Erros esperados: sysconfig.ErrNaoAprovada e
// *sysconfig.ErroValidacao. O valor de um segredo é cifrado aqui e só o cifrado
// chega ao banco; ele nunca entra na auditoria.
func (s *ConfiguracaoSistemaService) Definir(ctx context.Context, chave, valor string, admin uuid.UUID, ip string) (ConfiguracaoSistemaView, error) {
	def, ok := sysconfig.Buscar(chave)
	if !ok {
		return ConfiguracaoSistemaView{}, sysconfig.ErrNaoAprovada
	}
	norm, err := def.Validar(valor)
	if err != nil {
		return ConfiguracaoSistemaView{}, err
	}
	audit := db.AuditContext{UserID: admin.String(), UserType: "admin", IP: ip}

	var textoGravado, cifrado string
	if def.Segredo() {
		cifrado, err = sysconfig.Cifrar(def.Chave, norm)
		if err != nil {
			return ConfiguracaoSistemaView{}, err
		}
	} else {
		textoGravado = norm
	}
	if err := s.repo.Definir(ctx, audit, def.Chave, string(def.Tipo), def.Segredo(), textoGravado, cifrado, admin); err != nil {
		return ConfiguracaoSistemaView{}, err
	}
	return s.depoisDeGravar(ctx, def)
}

// Remover tira o valor do banco; a chave volta a ser lida do ambiente.
func (s *ConfiguracaoSistemaService) Remover(ctx context.Context, chave string, admin uuid.UUID, ip string) (ConfiguracaoSistemaView, error) {
	def, ok := sysconfig.Buscar(chave)
	if !ok {
		return ConfiguracaoSistemaView{}, sysconfig.ErrNaoAprovada
	}
	audit := db.AuditContext{UserID: admin.String(), UserType: "admin", IP: ip}
	if err := s.repo.Remover(ctx, audit, def.Chave, admin); err != nil {
		if errors.Is(err, cadastros.ErrConfiguracaoSemValor) {
			return ConfiguracaoSistemaView{}, ErrConfiguracaoSemValorNoBanco
		}
		return ConfiguracaoSistemaView{}, err
	}
	return s.depoisDeGravar(ctx, def)
}

// depoisDeGravar recarrega o cache desta instância (as outras o renovam no
// próximo vencimento) e devolve a configuração atualizada. A tabela já tem o
// dado novo: não há mais projeção para esperar.
func (s *ConfiguracaoSistemaService) depoisDeGravar(ctx context.Context, def sysconfig.Definicao) (ConfiguracaoSistemaView, error) {
	if err := sysconfig.Recarregar(ctx); err != nil {
		log.Printf("[sysconfig] %s: cache não recarregado (renova no próximo vencimento): %v", def.Chave, err)
	}
	linhas, err := s.proj.Listar()
	if err != nil {
		return ConfiguracaoSistemaView{}, err
	}
	return montarView(def, linhas[def.Chave]), nil
}

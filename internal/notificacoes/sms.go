package notificacoes

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"
	"spuri/internal/db"
	"spuri/internal/projections"
	"spuri/internal/services"
)

const (
	ProvedorGoSMS = "GOSMS"
	ProvedorZiett = "ZIETT"
)

// ErrProvedorPadraoNaoConfigurado — nenhum provedor padrão foi definido ainda.
var ErrProvedorPadraoNaoConfigurado = errors.New("nenhum provedor padrão foi configurado ainda — um administrador FPP precisa de definir o provedor padrão antes de enviar mensagens")

// Tentativa é o resultado de uma tentativa num provedor.
type Tentativa struct {
	Provedor          string `json:"provedor"`
	Sucesso           bool   `json:"sucesso"`
	MensagemExternaID string `json:"mensagem_externa_id,omitempty"`
	ErroCodigo        string `json:"erro_codigo,omitempty"`
	ErroMensagem      string `json:"erro_mensagem,omitempty"`
}

// ResultadoSMS resume o envio (provedor padrão e, se falhar, o outro).
type ResultadoSMS struct {
	ProvedorPadrao, ProvedorTentado2, ProvedorUtilizado, ExternalID string
	Detalhes                                                        []Tentativa
}

// Enviada diz se algum provedor aceitou a mensagem.
func (r ResultadoSMS) Enviada() bool { return r.ProvedorUtilizado != "" }

var envioSMSDeTeste func(ctx context.Context, provedor, destinatario, conteudo string) (string, error)

// SubstituirEnvioSMSParaTeste troca o envio efetivo ao provedor. Sem uma
// consulta de saldo de teste definida, o provedor simulado tem saldo de sobra.
// Só para testes.
func SubstituirEnvioSMSParaTeste(fn func(ctx context.Context, provedor, destinatario, conteudo string) (string, error)) (restaurar func()) {
	anterior := envioSMSDeTeste
	envioSMSDeTeste = fn
	restaurarSaldo := func() {}
	if fn != nil && consultaSaldoDeTeste == nil {
		restaurarSaldo = SubstituirSaldoSMSParaTeste(func(context.Context) (SaldoNoProvedor, error) {
			return SaldoNoProvedor{Disponivel: 1_000_000_000}, nil
		})
	}
	return func() { restaurarSaldo(); envioSMSDeTeste = anterior }
}

// Pagamento diz quem paga o SMS. CodigoAcademia só conta quando paga a
// academia (a cota dela já foi descontada por quem chama).
type Pagamento struct {
	Pagador, CodigoAcademia string
}

func (p Pagamento) dono() string {
	if p.Pagador == PagadorAcademia {
		return p.CodigoAcademia
	}
	return cotasms.DonoSpuri
}

// EnviarSMS é o ÚNICO caminho até ao provedor de SMS. O destinatário chega já no
// formato nacional (9XXXXXXXX). Reserva uma unidade do saldo antes de enviar e
// devolve ErrSemSaldoSMS quando não há. Não regista a mensagem: quem chama
// regista. Só a GoSMS tem rota de saldo: não há provedor alternativo.
func EnviarSMS(ctx context.Context, client *db.Client, quem Pagamento, destinatario, conteudo string) (ResultadoSMS, error) {
	res := ResultadoSMS{ProvedorPadrao: ProvedorGoSMS, Detalhes: []Tentativa{}}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cred, token, err := credencialGoSMS(client)
	if err != nil {
		res.Detalhes = append(res.Detalhes, Tentativa{Provedor: ProvedorGoSMS, ErroMensagem: "falha ao consultar remetente configurado"})
		return res, nil
	}
	if cred == nil {
		res.Detalhes = append(res.Detalhes, Tentativa{Provedor: ProvedorGoSMS, ErroMensagem: "nenhum remetente configurado para este provedor"})
		return res, nil
	}
	atualizarSaldo(ctx, client, token, quem.dono())
	var reserva uuid.UUID
	var ok bool
	if err := emTransacao(ctx, client, func(tx *sqlx.Tx) (e error) {
		reserva, ok, e = cotasms.Reservar(ctx, tx, quem.dono())
		return e
	}); err != nil {
		return res, err
	}
	if !ok {
		return res, ErrSemSaldoSMS
	}
	id, err := enviarNoProvedor(ctx, cred, destinatario, conteudo)
	// Sem resposta não se sabe se saiu: conta como gasto até à próxima leitura.
	var rede *services.ComunicacaoGoSMSNetworkError
	saiu := err == nil || errors.As(err, &rede)
	semCancelar := context.WithoutCancel(ctx)
	if e := emTransacao(semCancelar, client, func(tx *sqlx.Tx) error { return cotasms.Encerrar(semCancelar, tx, reserva, saiu) }); e != nil {
		log.Printf("[sms] reserva de saldo não encerrada: %v", e)
	}
	if err != nil {
		res.Detalhes = append(res.Detalhes, Tentativa{Provedor: ProvedorGoSMS, ErroMensagem: err.Error()})
		return res, nil
	}
	res.Detalhes = append(res.Detalhes, Tentativa{Provedor: ProvedorGoSMS, Sucesso: true, MensagemExternaID: id})
	res.ProvedorUtilizado, res.ExternalID = ProvedorGoSMS, id
	return res, nil
}

func enviarNoProvedor(ctx context.Context, cred *projections.RemetenteComunicacaoCredenciais, destinatario, conteudo string) (string, error) {
	if envioSMSDeTeste != nil {
		return envioSMSDeTeste(ctx, ProvedorGoSMS, destinatario, conteudo)
	}
	token, err := services.DecryptComunicacaoSegredo(cred.TokenAPICifrado)
	if err != nil {
		return "", fmt.Errorf("falha ao decifrar o token do provedor: %w", err)
	}
	return services.NewComunicacaoGoSMSClient(token).EnviarSMS(ctx, cred.Identificador, destinatario, conteudo)
}

package notificacoes

// Consulta do saldo no provedor (Parte 23). Todo SMS pago pelo Spuri exige
// saldo: a reserva é feita em EnviarSMS, o único caminho até ao provedor.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"
	"spuri/internal/db"
	"spuri/internal/projections"
	"spuri/internal/services"
)

// ErrSemSaldoSMS: não há saldo para este envio. O texto é interno; o cliente
// recebe só que o SMS não foi enviado.
var ErrSemSaldoSMS = errors.New("sem saldo de SMS para enviar")

// SaldoNoProvedor é o que o provedor respondeu.
type SaldoNoProvedor struct {
	Disponivel    int64
	Postpaid      bool
	Carregamentos []json.RawMessage
}

var consultaSaldoDeTeste func(ctx context.Context) (SaldoNoProvedor, error)

// validadeLeitura é quanto tempo uma leitura positiva serve sem nova consulta
// (os envios feitos entretanto são descontados).
var validadeLeitura = time.Minute

// SubstituirSaldoSMSParaTeste troca a consulta do saldo no provedor. Só para testes.
func SubstituirSaldoSMSParaTeste(fn func(ctx context.Context) (SaldoNoProvedor, error)) (restaurar func()) {
	anterior, validade := consultaSaldoDeTeste, validadeLeitura
	consultaSaldoDeTeste, validadeLeitura = fn, 0
	return func() { consultaSaldoDeTeste, validadeLeitura = anterior, validade }
}

func credencialGoSMS(client *db.Client) (*projections.RemetenteComunicacaoCredenciais, string, error) {
	cred, err := projections.NewRemetenteComunicacaoProjection(client).GetCredenciaisByProvedor(ProvedorGoSMS)
	if err != nil || cred == nil {
		return nil, "", err
	}
	if envioSMSDeTeste != nil || consultaSaldoDeTeste != nil {
		return cred, "", nil
	}
	token, err := services.DecryptComunicacaoSegredo(cred.TokenAPICifrado)
	if err != nil {
		return nil, "", fmt.Errorf("falha ao decifrar o token da GoSMS: %w", err)
	}
	return cred, token, nil
}

func consultarProvedor(ctx context.Context, token string, comCarregamentos bool) (SaldoNoProvedor, error) {
	if consultaSaldoDeTeste != nil {
		return consultaSaldoDeTeste(ctx)
	}
	cli := services.NewComunicacaoGoSMSClient(token)
	c, err := cli.Creditos(ctx)
	if err != nil {
		return SaldoNoProvedor{}, err
	}
	s := SaldoNoProvedor{Postpaid: c.Postpaid}
	if c.Disponivel != nil {
		s.Disponivel = *c.Disponivel
	}
	if comCarregamentos {
		// O histórico é informativo: a falha dele não invalida o saldo.
		if itens, err := cli.Carregamentos(ctx); err == nil {
			s.Carregamentos = itens
		} else {
			log.Printf("[sms] histórico de carregamentos não lido: %v", err)
		}
	}
	return s, nil
}

// lerSaldo consulta o provedor e guarda a leitura.
func lerSaldo(ctx context.Context, client *db.Client, token string, comCarregamentos bool) error {
	marca, err := cotasms.MarcaDeEnvios(ctx, client.DB())
	if err != nil {
		return err
	}
	iniciada := time.Now().UTC()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	s, err := consultarProvedor(ctx, token, comCarregamentos)
	if err != nil {
		return err
	}
	if err = emTransacao(context.WithoutCancel(ctx), client, func(tx *sqlx.Tx) error {
		return cotasms.GuardarLeitura(ctx, tx, marca, iniciada, s.Disponivel, s.Postpaid)
	}); err != nil {
		return err
	}
	if s.Carregamentos != nil {
		return cotasms.GuardarCarregamentos(ctx, client.DB(), s.Carregamentos)
	}
	return nil
}

// atualizarSaldo consulta só quando a leitura guardada já não serve. Se a
// consulta falhar, fica a última leitura (menos os envios feitos depois dela).
func atualizarSaldo(ctx context.Context, client *db.Client, token, dono string) {
	r, _, err := cotasms.Resumo(ctx, client.DB())
	if err == nil && r.TemLeitura && r.LidoEm != nil && time.Since(*r.LidoEm) < validadeLeitura {
		livre := r.SaldoProvedor
		if dono == cotasms.DonoSpuri {
			livre = r.Disponivel
		}
		if livre > 0 {
			return
		}
	}
	if err := lerSaldo(ctx, client, token, false); err != nil {
		log.Printf("[sms] saldo no provedor não consultado, usa-se a última leitura: %v", err)
	}
}

// SituacaoDoSaldo consulta o provedor agora e devolve o resumo para o FPP.
// falhou=true: os números são os da última leitura.
func SituacaoDoSaldo(ctx context.Context, client *db.Client) (r cotasms.ResumoProvedor, carregamentos []json.RawMessage, falhou bool, err error) {
	cred, token, err := credencialGoSMS(client)
	if err != nil {
		return r, nil, false, err
	}
	falhou = cred == nil
	if cred != nil {
		if e := lerSaldo(ctx, client, token, true); e != nil {
			log.Printf("[sms] saldo no provedor não consultado: %v", e)
			falhou = true
		}
	}
	r, carregamentos, err = cotasms.Resumo(ctx, client.DB())
	return r, carregamentos, falhou, err
}

// HaSaldoDoSpuri diz se o Spuri pode pagar um SMS agora. Não depende de conta
// nenhuma: as rotas públicas podem usá-la sem revelar se uma conta existe.
func HaSaldoDoSpuri(ctx context.Context, client *db.Client) bool {
	cred, token, err := credencialGoSMS(client)
	if err != nil || cred == nil {
		return false
	}
	atualizarSaldo(ctx, client, token, cotasms.DonoSpuri)
	r, _, err := cotasms.Resumo(ctx, client.DB())
	return err == nil && r.TemLeitura && !r.Postpaid && r.Disponivel > 0
}

func emTransacao(ctx context.Context, client *db.Client, fn func(tx *sqlx.Tx) error) error {
	tx, err := client.DB().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

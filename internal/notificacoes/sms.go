package notificacoes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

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

// SubstituirEnvioSMSParaTeste troca o envio efetivo ao provedor. Só para testes.
func SubstituirEnvioSMSParaTeste(fn func(ctx context.Context, provedor, destinatario, conteudo string) (string, error)) (restaurar func()) {
	anterior := envioSMSDeTeste
	envioSMSDeTeste = fn
	return func() { envioSMSDeTeste = anterior }
}

// EnviarSMS é o ÚNICO caminho até aos provedores de SMS. O destinatário chega já
// no formato nacional (9XXXXXXXX). Não regista nada: quem chama regista.
func EnviarSMS(ctx context.Context, client *db.Client, destinatario, conteudo string) (ResultadoSMS, error) {
	var res ResultadoSMS
	var padrao sql.NullString
	if err := client.DB().QueryRow(`SELECT provedor_padrao FROM projection_comunicacao_config WHERE id = 1`).Scan(&padrao); err != nil {
		return res, err
	}
	if !padrao.Valid || padrao.String == "" {
		return res, ErrProvedorPadraoNaoConfigurado
	}
	res.ProvedorPadrao = padrao.String
	res.Detalhes = []Tentativa{}
	outro := ProvedorGoSMS
	if padrao.String == ProvedorGoSMS {
		outro = ProvedorZiett
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	remetentes := projections.NewRemetenteComunicacaoProjection(client)

	for i, provedor := range []string{padrao.String, outro} {
		if i == 1 {
			res.ProvedorTentado2 = provedor
		}
		cred, err := remetentes.GetCredenciaisByProvedor(provedor)
		if err != nil {
			res.Detalhes = append(res.Detalhes, Tentativa{Provedor: provedor, ErroMensagem: "falha ao consultar remetente configurado"})
			continue
		}
		if cred == nil {
			res.Detalhes = append(res.Detalhes, Tentativa{Provedor: provedor, ErroMensagem: "nenhum remetente configurado para este provedor"})
			continue
		}
		id, err := enviarNoProvedor(ctx, provedor, cred, destinatario, conteudo)
		if err != nil {
			res.Detalhes = append(res.Detalhes, Tentativa{Provedor: provedor, ErroMensagem: err.Error()})
			continue
		}
		res.Detalhes = append(res.Detalhes, Tentativa{Provedor: provedor, Sucesso: true, MensagemExternaID: id})
		res.ProvedorUtilizado, res.ExternalID = provedor, id
		break
	}
	return res, nil
}

func enviarNoProvedor(ctx context.Context, provedor string, cred *projections.RemetenteComunicacaoCredenciais, destinatario, conteudo string) (string, error) {
	if envioSMSDeTeste != nil {
		return envioSMSDeTeste(ctx, provedor, destinatario, conteudo)
	}
	token, err := services.DecryptComunicacaoSegredo(cred.TokenAPICifrado)
	if err != nil {
		return "", fmt.Errorf("falha ao decifrar o token do provedor %s: %w", provedor, err)
	}
	switch provedor {
	case ProvedorGoSMS:
		return services.NewComunicacaoGoSMSClient(token).EnviarSMS(ctx, cred.Identificador, destinatario, conteudo)
	case ProvedorZiett:
		return services.NewComunicacaoZiettClient(token).EnviarSMS(ctx, cred.Identificador, destinatario, conteudo)
	}
	return "", fmt.Errorf("provedor desconhecido: %s", provedor)
}

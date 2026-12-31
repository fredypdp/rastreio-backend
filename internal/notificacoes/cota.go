package notificacoes

// Cota de SMS (Parte 23): o consumo do SMS Academia, o acerto depois do envio e
// o evento 14 (cota baixa ou esgotada, só e-mail).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"spuri/internal/cotasms"
)

// EvCotaSMS é o evento 14 do Anexo A.
const EvCotaSMS Evento = 14

// ErrSemCotaSMS: não há cota para este envio.
var ErrSemCotaSMS = errors.New("não há cota de SMS suficiente: compre um pacote de SMS")

type cotaPadrao struct{}

func (cotaPadrao) Consumir(ctx context.Context, tx *sqlx.Tx, codigo string, ref string) (bool, error) {
	return cotasms.Consumir(ctx, tx, codigo, 1, ref)
}

// acertarCota corre depois do envio: o SMS da academia que não saiu devolve a
// cota. O do Spuri desconta-se do saldo no provedor dentro de EnviarSMS.
func (s *Servico) acertarCota(ctx context.Context, pagador, codigoAcademia, ref string, enviada bool) error {
	if pagador != PagadorAcademia || enviada {
		return nil
	}
	if err := emTransacao(ctx, s.client, func(tx *sqlx.Tx) error {
		return cotasms.Devolver(ctx, tx, codigoAcademia, ref)
	}); err != nil {
		return err
	}
	s.Acordar()
	return nil
}

type destinoAviso struct {
	Nome  string `db:"nome"`
	Email string `db:"email"`
}

func executarAvisoCota(ctx context.Context, tx *sqlx.Tx, chave string, raw json.RawMessage) error {
	var a cotasms.Aviso
	if err := json.Unmarshal(raw, &a); err != nil {
		return err
	}
	var destinos []destinoAviso
	var err error
	if a.Dono == cotasms.DonoSpuri {
		err = tx.SelectContext(ctx, &destinos, `SELECT x.nome, x.email FROM projection_admins x
			JOIN credenciais_conta cr ON cr.conta_tipo = 'admin' AND cr.conta_id = x.id
			WHERE x.status = 'ativo' AND x.role = 'fpp' AND cr.email_verificado AND COALESCE(x.email, '') <> ''`)
	} else {
		err = tx.SelectContext(ctx, &destinos, `SELECT nome, email FROM projection_academias
			WHERE codigo_academia = $1 AND COALESCE(email, '') <> ''`, a.Dono)
	}
	if err != nil {
		return err
	}
	assunto, texto := textoDoAviso(a)
	codigo := ""
	if a.Dono != cotasms.DonoSpuri {
		codigo = a.Dono
	}
	for _, d := range destinos {
		if err := enfileirar(ctx, tx, Mensagem{Evento: EvCotaSMS, Canal: CanalEmail, Destinatario: d.Email, Nome: d.Nome,
			Assunto: assunto, Texto: texto, CodigoAcademia: codigo, Ocorrencia: chave + "|" + uuid.NewSHA1(uuid.NameSpaceURL, []byte(d.Email)).String()}); err != nil {
			return err
		}
	}
	return nil
}

func textoDoAviso(a cotasms.Aviso) (assunto, texto string) {
	if a.Dono != cotasms.DonoSpuri {
		if a.Zerada {
			return "Cota de SMS esgotada - Spuri", "A cota de SMS acabou e o envio de mensagens ficou parado. Compre um novo pacote para voltar a enviar."
		}
		return "Cota de SMS baixa - Spuri", fmt.Sprintf("Restam %d mensagens na cota de SMS. Compre um novo pacote para não interromper os envios.", a.Saldo)
	}
	switch {
	case a.Postpaid:
		return "Conta de SMS passou a pós-paga - Spuri", "A conta no provedor de SMS respondeu como pós-paga. O Spuri parou de enviar SMS até ser decidido como tratar o saldo nesse caso."
	case a.Cobertura:
		return "Instituições com mais SMS do que o saldo no provedor - Spuri", fmt.Sprintf("As instituições têm %d SMS por usar e o provedor só tem %d. Carregue a conta no provedor.", a.Academias, a.Saldo)
	case a.Zerada:
		return "Saldo de SMS do Spuri esgotado", "O saldo de SMS disponível para o Spuri acabou. Nenhum SMS pago pelo Spuri sai até a conta no provedor ser carregada."
	}
	return "Saldo de SMS do Spuri baixo", fmt.Sprintf("Restam %d SMS disponíveis para o Spuri (10%% ou menos do que havia depois do último carregamento). Carregue a conta no provedor.", a.Saldo)
}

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

func (cotaPadrao) Consumir(ctx context.Context, tx *sqlx.Tx, codigo string, segmentos int, ref string) (bool, error) {
	return cotasms.Consumir(ctx, tx, codigo, segmentos, ref)
}

// acertarCota corre depois do envio: o SMS da academia que não saiu devolve a
// cota; o SMS do Spuri (segurança e credenciais) que saiu consome a do Spuri,
// sem nunca ser bloqueado.
func (s *Servico) acertarCota(ctx context.Context, pagador, codigoAcademia, ref string, segmentos int, enviada bool) error {
	if (pagador == PagadorAcademia) == enviada {
		return nil
	}
	tx, err := s.dbx().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if pagador == PagadorAcademia {
		err = cotasms.Devolver(ctx, tx, codigoAcademia, ref)
	} else {
		err = cotasms.ConsumirSemBloqueio(ctx, tx, cotasms.DonoSpuri, segmentos, ref)
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.Acordar() // o consumo pode ter criado o aviso de cota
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
	assunto := "Cota de SMS baixa - Spuri"
	texto := fmt.Sprintf("Restam %d mensagens na cota de SMS. Compre um novo pacote para não interromper os envios.", a.Saldo)
	if a.Zerada {
		assunto = "Cota de SMS esgotada - Spuri"
		texto = "A cota de SMS acabou e o envio de mensagens ficou parado. Compre um novo pacote para voltar a enviar."
		if a.Dono == cotasms.DonoSpuri {
			texto = "A cota de SMS do Spuri acabou. As mensagens manuais ficam paradas; os SMS de segurança e credenciais continuam a sair e são contados como excedente. Registe um novo pacote."
		}
	}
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

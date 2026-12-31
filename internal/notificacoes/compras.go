package notificacoes

// Plano 2, Parte 25 — evento 44: "Academia pagou ou comprou algo do Spuri".
// Vai por e-mail a TODOS os administradores ativos com e-mail verificado.
//
// O gatilho é o facto do ledger que CONFIRMA o pagamento (caixa de saída,
// db/outbox.go), nunca a criação da cobrança. Assim cobrem-se todos os caminhos
// (webhook, consulta, reconciliação e o pagamento manual do FPP, que não passa
// pelo gancho dos handlers) e uma queda não perde o aviso. A chave é a cobrança:
// uma notificação por cobrança e destinatário.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"spuri/internal/modulos"
)

// EvCompraAcademia é o evento 44 (Anexo A do Plano 1).
const EvCompraAcademia Evento = 44

type pedidoComprado struct {
	Tipo    string         `db:"tipo"`
	Modulo  sql.NullString `db:"modulo"`
	Plano   sql.NullString `db:"plano"`
	Limite  sql.NullInt64  `db:"limite"`
	Cotacao []byte         `db:"cotacao"`
}

// compraDaAcademia avisa os administradores de uma cobrança do Spuri paga.
func (f *facto) compraDaAcademia() error {
	codigo := f.texto("academia_pagadora")
	// Pagamento divergente não quita; "pago em duplicidade" é a mesma compra.
	divergente, _ := f.dados["pagamento_divergente"].(bool)
	duplicado, _ := f.dados["pago_em_duplicidade"].(bool)
	if codigo == "" || divergente || duplicado {
		return nil
	}
	a, err := f.academia(codigo)
	if err != nil || a == nil {
		return err
	}
	comprado, err := f.oQueFoiComprado()
	if err != nil {
		return err
	}

	manual, _ := f.dados["pagamento_externo"].(bool)
	metodo := nomeDoMetodo(f.texto("payment_method"), f.texto("qr_code_type"))
	data := ""
	registadoPor := ""
	if manual {
		metodo = "Registado fora do sistema"
		if forma := nomeDaForma(f.texto("pagamento_manual_forma")); forma != "" {
			metodo += " (" + forma + ")"
		}
		data = dia(f.texto("pagamento_manual_data"))
		if registadoPor, err = f.escalar(`SELECT nome FROM projection_admins WHERE id::text = $1`, f.texto("pagamento_externo_por")); err != nil {
			return err
		}
		if registadoPor == "" {
			registadoPor = "administrador não identificado"
		}
	}
	if data == "" {
		var quando time.Time
		if err := f.tx.QueryRowContext(f.ctx, `SELECT occurred_at FROM spuri_ledger WHERE event_id = $1`, f.id).Scan(&quando); err != nil {
			return err
		}
		data = quando.In(fusoLuanda).Format("02/01/2006")
	}
	numero := f.texto("merchant_transaction_id", "charge_id")
	valor, _ := f.dados["amount"].(float64)

	linhas := []string{
		fmt.Sprintf("A instituição %s (%s) pagou ao Spuri.", a.Nome, codigo),
		"",
		"Comprado: " + comprado,
		"Valor: " + kz(valor),
		"Método: " + metodo,
		"Data do pagamento: " + data,
		"Número da cobrança: " + numero,
	}
	if registadoPor != "" {
		linhas = append(linhas, "Registado por: "+registadoPor)
	}

	var admins []struct {
		ID    uuid.UUID `db:"id"`
		Nome  string    `db:"nome"`
		Email string    `db:"email"`
		Role  string    `db:"role"`
	}
	if err := f.tx.SelectContext(f.ctx, &admins, `SELECT x.id, x.nome, x.email, x.role FROM projection_admins x
		JOIN credenciais_conta cr ON cr.conta_tipo = 'admin' AND cr.conta_id = x.id
		WHERE x.status = 'ativo' AND cr.email_verificado AND COALESCE(x.email, '') <> ''`); err != nil {
		return err
	}
	base := strings.TrimRight(os.Getenv("FRONTEND_URL"), "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	for _, adm := range admins {
		// Os pedidos de qualquer academia vêem-se na tela do FPP.
		pagina := "/modulos"
		if adm.Role == "fpp" {
			pagina = "/modulos/pagamentos-manuais"
		}
		if err := enfileirar(f.ctx, f.tx, Mensagem{Evento: EvCompraAcademia, Canal: CanalEmail, Destinatario: adm.Email, Nome: adm.Nome,
			UsuarioID: adm.ID, UsuarioTipo: "admin", Assunto: "Compra de uma instituição - Spuri", Texto: strings.Join(linhas, "\n"),
			BotaoRotulo: "Abrir no painel", BotaoURL: base + pagina,
			Ocorrencia: "compra|" + f.texto("charge_id")}); err != nil {
			return err
		}
	}
	return nil
}

// oQueFoiComprado descreve o pedido pago: módulo e plano, limite, excedente ou pacote.
func (f *facto) oQueFoiComprado() (string, error) {
	var p pedidoComprado
	err := f.tx.GetContext(f.ctx, &p, `SELECT tipo, modulo, plano, limite, cotacao FROM modulos_pedidos WHERE id::text = $1`,
		f.texto("modulo_pedido_id"))
	if errors.Is(err, sql.ErrNoRows) {
		return f.texto("description"), nil
	}
	if err != nil {
		return "", err
	}
	if p.Tipo == modulos.PedidoExcedente {
		var c modulos.CotacaoExcedente
		if err := json.Unmarshal(p.Cotacao, &c); err != nil {
			return "", err
		}
		return descreverExcedente(c), nil
	}
	var c modulos.Cotacao
	if err := json.Unmarshal(p.Cotacao, &c); err != nil {
		return "", err
	}
	if p.Modulo.String == modulos.Comunicacao {
		if pacote, ok := modulos.BuscarPacoteSMS(p.Plano.String); ok {
			return fmt.Sprintf("Pacote %s (%d SMS)", pacote.Nome, c.SMS), nil
		}
	}
	texto := "Módulo " + nomeDoModulo(p.Modulo.String) + ", plano " + p.Plano.String
	if p.Limite.Valid && p.Limite.Int64 > 0 {
		texto += fmt.Sprintf(", limite de %d estudantes", p.Limite.Int64)
	}
	for _, d := range c.Diferencas {
		texto += "; inclui " + descreverDiferenca(d)
	}
	return texto, nil
}

func descreverExcedente(c modulos.CotacaoExcedente) string {
	texto := fmt.Sprintf("Excedente de %d estudante(s): o limite passa de %d para %d", c.Quantidade, c.LimiteAtual, c.LimiteNovo)
	gestoes := 0
	for _, l := range c.Linhas {
		if l.Modulo == modulos.GestaoAcademica {
			gestoes++
		}
	}
	// Parte 41: o excedente vale também para as renovações já pagas.
	if gestoes > 1 {
		texto += ", também nas renovações já pagas"
	}
	return texto
}

// descreverDiferenca diz a cobertura acrescentada a um módulo e, quando não é o
// período inteiro, o intervalo: o mesmo módulo pode vir em mais de uma linha.
func descreverDiferenca(d modulos.LinhaExcedente) string {
	texto := fmt.Sprintf("+%d estudante(s) em %s", d.Quantidade, nomeDoModulo(d.Modulo))
	if d.ValeDesde != nil {
		texto += " a partir de " + d.ValeDesde.In(fusoLuanda).Format("02/01/2006")
	}
	if d.ValeAte != nil {
		texto += " até " + d.ValeAte.In(fusoLuanda).Format("02/01/2006")
	}
	return texto
}

func nomeDoModulo(id string) string {
	if m, ok := modulos.BuscarModulo(id); ok {
		return m.Nome
	}
	return id
}

func nomeDoMetodo(metodo, qr string) string {
	switch {
	case qr != "":
		return "QR do Multicaixa Express"
	case strings.EqualFold(metodo, "REF"):
		return "Referência"
	case strings.EqualFold(metodo, "GPO"):
		return "Multicaixa Express"
	}
	return metodo
}

func nomeDaForma(forma string) string {
	switch forma {
	case "deposito":
		return "depósito"
	case "transferencia":
		return "transferência"
	}
	return forma
}

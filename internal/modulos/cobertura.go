package modulos

import (
	"context"
	"errors"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
)

// Gestão Acadêmica como base dos outros módulos (Plano 2, Partes 39, 41 e 47).
//
//   - Nenhum outro módulo se contrata, renova ou atribui sem um período PAGO de
//     Gestão Acadêmica em curso (a demonstração não conta).
//   - O limite de estudantes só se informa na Gestão Acadêmica; os módulos
//     cobrados por estudante herdam-no.
//   - Nenhum período complementar fica a cobrir menos estudantes do que o limite
//     da Gestão Acadêmica em vigor na mesma data: quando o limite sobe, a mesma
//     cobrança leva uma linha de diferença por período complementar.

var (
	ErrGestaoObrigatoria        = errors.New("contrate primeiro a Gestão Acadêmica: os outros módulos dependem dela")
	ErrLimiteNaoSeInforma       = errors.New("o limite de estudantes é o da Gestão Acadêmica: não envie limite para este módulo")
	ErrLimiteMudou              = errors.New("o limite de estudantes mudou: atualize a página e confira os valores")
	ErrLimiteAtualObrigatorio   = errors.New("envie limite_atual para aumentar o limite sem cobrança")
	ErrExcedenteSemCobranca     = errors.New("este aumento não tem valor a pagar")
	ErrPedidoAbertoIncompativel = errors.New("há um pedido em aberto que muda o limite de estudantes: pague-o ou cancele-o antes de fazer outro")
)

// chaveAssinatura é a trava da academia para as operações que dependem do limite
// (pedidos, atribuição manual e aumento sem cobrança).
func chaveAssinatura(codigo string) string { return "assinatura|" + codigo }

// EhComplementar: módulo cobrado por estudante que herda o limite da Gestão.
func EhComplementar(moduloID string) bool {
	m, ok := BuscarModulo(moduloID)
	return ok && m.CobraPorEstudante && moduloID != GestaoAcademica
}

func maisTarde(datas ...time.Time) time.Time {
	out := datas[0]
	for _, d := range datas[1:] {
		if d.After(out) {
			out = d
		}
	}
	return out
}

// DiferencasDeCobertura calcula o que falta cobrar a cada período complementar
// para cobrir as janelas da Gestão Acadêmica que o alcançam. Divide o período em
// intervalos e, em cada um, cobra só o que a cobertura já paga (contratada mais
// acréscimos com data) não alcança. Os meses de um intervalo são os meses que
// faltam desde o início dele menos os que faltam desde o fim dele. Usa o preço
// unitário CONGELADO no período. Períodos sem preço por estudante (a Facturação
// antiga, de preço fixo) e a demonstração não entram. Limite menor ou igual não
// gera linha: não há devolução.
func DiferencasDeCobertura(gestao, complementares []PeriodoEmCurso, agora time.Time) []LinhaExcedente {
	linhas := []LinhaExcedente{}
	for _, m := range Catalogo {
		if !EhComplementar(m.ID) {
			continue
		}
		for _, q := range complementares {
			if q.Modulo != m.ID || q.Origem == OrigemDemonstracao || q.PrecoUnitario <= 0 || q.Limite <= 0 || !q.Fim.After(agora) {
				continue
			}
			linhas = append(linhas, diferencasDoPeriodo(gestao, q, agora)...)
		}
	}
	return linhas
}

// necessarioEm é o limite que um complementar tem de cobrir em t: o da janela da
// Gestão que vale em t; depois de todas terminarem, o da última.
func necessarioEm(gestao []PeriodoEmCurso, t time.Time) int {
	limite, ultimo, ultimoFim := 0, 0, time.Time{}
	for _, g := range gestao {
		if g.Inicio.After(t) {
			continue
		}
		if g.Fim.After(t) {
			limite = max(limite, g.Limite)
		} else if g.Fim.After(ultimoFim) {
			ultimo, ultimoFim = g.Limite, g.Fim
		}
	}
	if limite > 0 {
		return limite
	}
	return ultimo
}

func diferencasDoPeriodo(gestao []PeriodoEmCurso, q PeriodoEmCurso, agora time.Time) []LinhaExcedente {
	comeco := maisTarde(q.Inicio, agora)
	// Instantes em que o necessário ou o já coberto pode mudar.
	marcas := []time.Time{comeco, q.Fim}
	marcar := func(t time.Time) {
		if t.After(comeco) && t.Before(q.Fim) {
			marcas = append(marcas, t)
		}
	}
	for _, g := range gestao {
		marcar(g.Inicio)
		marcar(g.Fim)
	}
	for _, a := range q.Acrescimos {
		if a.Desde != nil {
			marcar(*a.Desde)
		}
		if a.Ate != nil {
			marcar(*a.Ate)
		}
	}
	sort.Slice(marcas, func(i, j int) bool { return marcas[i].Before(marcas[j]) })

	type trecho struct {
		desde, ate time.Time
		falta      int
	}
	trechos := []trecho{}
	for i := 0; i+1 < len(marcas); i++ {
		desde, ate := marcas[i], marcas[i+1]
		if !ate.After(desde) {
			continue
		}
		falta := necessarioEm(gestao, desde) - q.LimiteEm(desde)
		if falta <= 0 {
			continue
		}
		if n := len(trechos); n > 0 && trechos[n-1].falta == falta && trechos[n-1].ate.Equal(desde) {
			trechos[n-1].ate = ate
			continue
		}
		trechos = append(trechos, trecho{desde, ate, falta})
	}

	out := make([]LinhaExcedente, 0, len(trechos))
	for _, t := range trechos {
		meses := MesesRestantes(t.desde, q.Fim) - MesesRestantes(t.ate, q.Fim)
		l := LinhaExcedente{Modulo: q.Modulo, Plano: q.Plano, PrecoUnitario: q.PrecoUnitario, Quantidade: t.falta,
			QuantidadeCobrada: t.falta, MesesRestantes: meses, Valor: arredondar(q.PrecoUnitario * float64(t.falta) * float64(meses))}
		if q.ID == uuid.Nil {
			l.PeriodoNovo = true
		} else {
			l.PeriodoID = q.ID.String()
		}
		inicio, fim := q.Inicio, q.Fim
		l.PeriodoInicio, l.PeriodoFim = &inicio, &fim
		// Desde agora (ou desde o início do período) não precisa de data.
		if t.desde.After(comeco) || q.Inicio.After(agora) && t.desde.After(q.Inicio) {
			desde := t.desde
			l.ValeDesde = &desde
		}
		if t.ate.Before(q.Fim) {
			ate := t.ate
			l.ValeAte = &ate
		}
		out = append(out, l)
	}
	return out
}

// limiteDaGestaoEm é o limite da Gestão Acadêmica paga que vale em t; sem
// período para essa data, o último contratado.
func limiteDaGestaoEm(gestao []PeriodoEmCurso, t time.Time) int {
	limite, ultimoFim := 0, time.Time{}
	for _, g := range gestao {
		if !g.Inicio.After(t) && g.Fim.After(t) {
			return g.Limite
		}
		if g.Fim.After(ultimoFim) {
			limite, ultimoFim = g.Limite, g.Fim
		}
	}
	return limite
}

func doModulo(ps []PeriodoEmCurso, moduloID string) []PeriodoEmCurso {
	out := []PeriodoEmCurso{}
	for _, p := range ps {
		if p.Modulo == moduloID {
			out = append(out, p)
		}
	}
	return out
}

// GestaoContratada diz se há período PAGO (plataforma ou manual) de Gestão
// Acadêmica em curso e não cancelado. A demonstração e o pedido por pagar não
// contam. Lê o banco (sem o cache de estado).
func (s *Servico) GestaoContratada(ctx context.Context, codigo string) (bool, error) {
	var n int
	agora := s.agora()
	err := s.dbx().GetContext(ctx, &n, `SELECT COUNT(*) FROM modulos_periodos
		WHERE codigo_academia = $1 AND modulo = $2 AND cancelado_em IS NULL AND origem <> 'demonstracao' AND inicio <= $3 AND fim > $3`,
		codigo, GestaoAcademica, agora)
	return n > 0, err
}

// CotarContratacao é a ÚNICA cotação de um plano para uma academia (tela,
// pedido e atribuição manual): exige a Gestão Acadêmica nos outros módulos, dá
// a cada um o limite dela e acrescenta as diferenças de cobertura. inicio é a
// data combinada numa atribuição manual (nil = agora ou o fim do período atual).
func (s *Servico) CotarContratacao(ctx context.Context, codigo, moduloID, planoID string, limite int, inicio *time.Time) (Cotacao, error) {
	mod, ok := BuscarModulo(moduloID)
	if !ok {
		return Cotacao{}, ErrModuloDesconhecido
	}
	if moduloID == Comunicacao {
		return s.cotarPacoteSMS(ctx, codigo, planoID, limite)
	}
	pl, ok := mod.BuscarPlano(planoID)
	if !ok {
		return Cotacao{}, ErrPlanoDesconhecido
	}
	if pl.Gratuito {
		return Cotacao{}, ErrPlanoGratuito
	}
	if moduloID == GestaoAcademica {
		if err := s.ValidarLimiteNovo(ctx, codigo, limite); err != nil {
			return Cotacao{}, err
		}
	} else {
		if limite != 0 {
			return Cotacao{}, ErrLimiteNaoSeInforma
		}
		if contratada, err := s.GestaoContratada(ctx, codigo); err != nil {
			return Cotacao{}, err
		} else if !contratada {
			return Cotacao{}, ErrGestaoObrigatoria
		}
	}
	precos, err := s.precosParaCotar(ctx)
	if err != nil {
		return Cotacao{}, err
	}
	pagos, err := s.PeriodosPagos(ctx, codigo)
	if err != nil {
		return Cotacao{}, err
	}
	agora := s.agora()
	comeca := agora
	for _, p := range doModulo(pagos, moduloID) {
		comeca = maisTarde(comeca, p.Fim)
	}
	if inicio != nil && comeca.Equal(agora) && !inicio.After(agora) {
		comeca = *inicio
	}
	termina := comeca.Add(time.Duration(pl.Dias) * 24 * time.Hour)
	gestao := doModulo(pagos, GestaoAcademica)
	if EhComplementar(moduloID) {
		limite = limiteDaGestaoEm(gestao, comeca)
	}
	cot, err := CotarPlano(moduloID, planoID, limite, precos)
	if err != nil {
		return Cotacao{}, err
	}
	var diferencas []LinhaExcedente
	switch {
	case moduloID == GestaoAcademica:
		diferencas = DiferencasDeCobertura([]PeriodoEmCurso{{Modulo: GestaoAcademica, Inicio: comeca, Fim: termina, Limite: limite}}, pagos, agora)
	case EhComplementar(moduloID) && cot.PrecoUnitario != nil:
		diferencas = DiferencasDeCobertura(gestao, []PeriodoEmCurso{{Modulo: moduloID, Plano: planoID, Inicio: comeca, Fim: termina,
			Limite: limite, PrecoUnitario: *cot.PrecoUnitario}}, agora)
	}
	for _, d := range diferencas {
		cot.Diferencas = append(cot.Diferencas, d)
		cot.TotalAPagar = arredondar(cot.TotalAPagar + d.Valor)
	}
	return cot, nil
}

func (s *Servico) precosParaCotar(ctx context.Context) (Precos, error) {
	precos, err := s.PrecosVigentes(ctx)
	if err != nil {
		return nil, err
	}
	// Carrega as chaves que ainda não existem (por exemplo, uma chave nova).
	for _, k := range ChavesDePreco() {
		if _, ok := precos[k]; !ok {
			if err := s.GarantirPrecosIniciais(ctx); err != nil {
				return nil, err
			}
			return s.PrecosVigentes(ctx)
		}
	}
	return precos, nil
}

// ─────────────────────────── pedidos que se atravessam ───────────────────────

// limiteDoPedido é o limite que o pedido deixa em vigor (0 = sem limite, como a
// Facturação antiga). eleva diz se ele mexe no limite da Gestão Acadêmica.
func limiteDoPedido(p Pedido) (limite int, eleva bool) {
	if p.Tipo == PedidoExcedente {
		var c CotacaoExcedente
		if unmarshalCotacao(p.Cotacao, &c) != nil || c.LimiteNovo <= 0 {
			return math.MaxInt32, true // pedido antigo: na dúvida, conflita
		}
		return c.LimiteNovo, true
	}
	var c Cotacao
	_ = unmarshalCotacao(p.Cotacao, &c)
	limite = c.Limite
	for _, d := range c.Diferencas {
		if d.PeriodoNovo {
			limite = max(limite, c.Limite+d.Quantidade)
		}
	}
	return limite, p.Modulo.String == GestaoAcademica
}

// pedidosQueSeAtravessam devolve os pedidos em aberto que, pagos, deixariam um
// módulo complementar a cobrir menos do que o limite da Gestão Acadêmica.
func (s *Servico) pedidosQueSeAtravessam(ctx context.Context, novo Pedido, exceto uuid.UUID) ([]Pedido, error) {
	limiteNovo, novoEleva := limiteDoPedido(novo)
	novoComplementar := novo.Tipo == PedidoContratacao && EhComplementar(novo.Modulo.String)
	novoGestao := novo.Tipo == PedidoContratacao && novo.Modulo.String == GestaoAcademica
	if !novoEleva && !novoComplementar {
		return nil, nil
	}
	var abertos []Pedido
	if err := s.dbx().SelectContext(ctx, &abertos, `SELECT `+colunasPedido+` FROM modulos_pedidos
		WHERE codigo_academia = $1 AND id <> $2 AND aplicado_em IS NULL AND cancelado_em IS NULL AND encerrado_em IS NULL
		ORDER BY criado_em`, novo.CodigoAcademia, exceto); err != nil {
		return nil, err
	}
	out := []Pedido{}
	for _, a := range abertos {
		limiteAberto, abertoEleva := limiteDoPedido(a)
		abertoComplementar := a.Tipo == PedidoContratacao && EhComplementar(a.Modulo.String)
		abertoGestao := a.Tipo == PedidoContratacao && a.Modulo.String == GestaoAcademica
		switch {
		// Parte 41: uma renovação da Gestão por pagar e um excedente não
		// coexistem (o excedente vale também para as renovações já pagas).
		case novo.Tipo == PedidoExcedente && abertoGestao, novoGestao && a.Tipo == PedidoExcedente:
			out = append(out, a)
		case novoEleva && abertoComplementar && limiteAberto > 0 && limiteAberto < limiteNovo:
			out = append(out, a)
		case novoComplementar && abertoEleva && limiteNovo > 0 && limiteAberto > limiteNovo:
			out = append(out, a)
		}
	}
	return out, nil
}

// ─────────────────────────── aumento sem cobrança ────────────────────────────

// ExpandirSemCobranca aumenta o limite quando a cotação do excedente dá 0 Kz
// (só Gestão Acadêmica, sem passar de 1.000): não há pedido nem cobrança. O
// evento do ledger regista quem pediu. LimiteAtual é obrigatório e tem de
// conferir, para que repetir o envio não some duas vezes.
func (s *Servico) ExpandirSemCobranca(ctx context.Context, fin Financeiro, in EntradaExcedente) (CotacaoExcedente, error) {
	var cot CotacaoExcedente
	if in.LimiteAtual == nil {
		return cot, ErrLimiteAtualObrigatorio
	}
	err := s.comTrava(ctx, chaveAssinatura(in.CodigoAcademia), func() error {
		var e error
		if cot, e = s.CotarExcedenteDaAcademia(ctx, in.CodigoAcademia, in.Quantidade); e != nil {
			return e
		}
		if *in.LimiteAtual != cot.LimiteAtual || cot.Total > 0 {
			return ErrLimiteMudou
		}
		cotJSON, e := marshalCotacao(cot)
		if e != nil {
			return e
		}
		abertos, e := s.pedidosQueSeAtravessam(ctx, Pedido{Tipo: PedidoExcedente, CodigoAcademia: in.CodigoAcademia, Cotacao: cotJSON}, uuid.Nil)
		if e != nil {
			return e
		}
		var excedentes []Pedido
		if e = s.dbx().SelectContext(ctx, &excedentes, `SELECT `+colunasPedido+` FROM modulos_pedidos
			WHERE codigo_academia = $1 AND tipo = $2 AND aplicado_em IS NULL AND cancelado_em IS NULL AND encerrado_em IS NULL`,
			in.CodigoAcademia, PedidoExcedente); e != nil {
			return e
		}
		for _, a := range append(abertos, excedentes...) {
			livre, v, e := s.resolverPedidoAberto(ctx, fin, a, in.IP)
			if e != nil {
				return e
			}
			if !livre {
				return &ErrPedidoPendente{Pedido: v}
			}
		}
		_, e = s.AplicarExcedente(ctx, in.CodigoAcademia, "sem-cobranca|"+uuid.NewString(), nil, cot, in.AcademiaID.String(), "academia", in.IP)
		return e
	})
	return cot, err
}

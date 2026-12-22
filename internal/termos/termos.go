// Package termos aplica o glossário do sistema aos textos que a API devolve
// (Plano de Atualizações 2, Parte 12).
//
//	"Matéria disciplinar" (e "matéria") → "Disciplina" para escolas e estudantes
//	do nível escolar, "Cadeira" para o ensino superior.
//	"Plataforma de gestão" → "sistema de gestão".
//
// É só EXIBIÇÃO: nomes de campo, rotas e identificadores (materia_id,
// /academia/materia, "MateriaDisciplinar") nunca mudam, e o código continua a
// interpretá-los como antes. O termo vem do NÍVEL DA ACADEMIA, nunca fixo.
// Onde não há academia no contexto (administradores), usa "Disciplina/Cadeira".
package termos

import (
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// Níveis de academia: o valor da coluna nivel de projection_academias é
// "escola" ou "superior" ("escolar" também é aceito, por ser como o sistema
// chama o nível de ensino).
const (
	NivelEscola   = "escola"
	NivelEscolar  = "escolar"
	NivelSuperior = "superior"
)

// Termos de exibição.
const (
	Disciplina        = "Disciplina"
	Cadeira           = "Cadeira"
	DisciplinaCadeira = "Disciplina/Cadeira"
)

// DaDisciplina devolve o termo (singular, capitalizado) do nível. Nível vazio
// ou desconhecido = "Disciplina/Cadeira".
func DaDisciplina(nivel string) string {
	switch strings.ToLower(strings.TrimSpace(nivel)) {
	case NivelEscola, NivelEscolar:
		return Disciplina
	case NivelSuperior:
		return Cadeira
	}
	return DisciplinaCadeira
}

// Plural devolve o plural do termo ("Disciplinas", "Cadeiras", "Disciplinas/Cadeiras").
func Plural(termo string) string {
	partes := strings.Split(termo, "/")
	for i, p := range partes {
		partes[i] = p + "s"
	}
	return strings.Join(partes, "/")
}

// ocorrencia casa "matéria"/"materia", no singular ou plural, com a cauda
// opcional "disciplinar(es)" ("matéria disciplinar" é a mesma coisa).
var ocorrencia = regexp.MustCompile(`(?i)mat[eé]ria(s?)(?:\s+disciplinar(?:es)?)?`)

func ehParteDeIdentificador(r rune) bool {
	return r == '_' || r == '/' || r == '.' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// Aplicar troca "matéria(s)" por "disciplina(s)" ou "cadeira(s)", conforme o
// nível, preservando a caixa da primeira letra. Não toca identificadores
// (materia_id, materias_aplicaveis, /academia/materia, MateriaDisciplinar) nem
// palavras que apenas contêm o radical (material).
func Aplicar(nivel, texto string) string {
	if texto == "" || !ocorrencia.MatchString(texto) {
		return texto
	}
	termo := DaDisciplina(nivel)
	locs := ocorrencia.FindAllStringSubmatchIndex(texto, -1)
	var b strings.Builder
	ultimo := 0
	for _, l := range locs {
		ini, fim := l[0], l[1]
		if ini > 0 {
			if r, _ := utf8.DecodeLastRuneInString(texto[:ini]); ehParteDeIdentificador(r) {
				continue
			}
		}
		if fim < len(texto) {
			if r, _ := utf8.DecodeRuneInString(texto[fim:]); r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
				continue
			}
		}
		plural := l[3] > l[2] // grupo (s?)
		novo := termo
		if plural {
			novo = Plural(termo)
		}
		primeira, _ := utf8.DecodeRuneInString(texto[ini:])
		if !unicode.IsUpper(primeira) {
			novo = strings.ToLower(novo)
		}
		b.WriteString(texto[ultimo:ini])
		b.WriteString(novo)
		ultimo = fim
	}
	if ultimo == 0 {
		return texto
	}
	b.WriteString(texto[ultimo:])
	return b.String()
}

// ── Nível da academia da requisição ─────────────────────────────────────────

// Resolvedor devolve o nível ("escola" ou "superior") de uma academia pelo código.
type Resolvedor func(codigoAcademia string) (string, error)

var (
	mu         sync.RWMutex
	resolvedor Resolvedor
	cache      = map[string]entradaCache{}
)

type entradaCache struct {
	nivel    string
	validade time.Time
}

// duracaoCache: o nível de uma academia não muda; cinco minutos bastam para não
// consultar o banco a cada mensagem.
const duracaoCache = 5 * time.Minute

// RegistrarResolvedor define como achar o nível pelo código da academia
// (chamado na inicialização do servidor). Limpa o cache.
func RegistrarResolvedor(r Resolvedor) {
	mu.Lock()
	defer mu.Unlock()
	resolvedor = r
	cache = map[string]entradaCache{}
}

func nivelDaAcademia(codigo string) string {
	codigo = strings.TrimSpace(codigo)
	if codigo == "" {
		return ""
	}
	mu.RLock()
	e, ok := cache[codigo]
	r := resolvedor
	mu.RUnlock()
	if ok && time.Now().Before(e.validade) {
		return e.nivel
	}
	if r == nil {
		return ""
	}
	nivel, err := r(codigo)
	if err != nil {
		return "" // sem nível conhecido: "Disciplina/Cadeira"
	}
	mu.Lock()
	cache[codigo] = entradaCache{nivel: nivel, validade: time.Now().Add(duracaoCache)}
	mu.Unlock()
	return nivel
}

// NivelDaRequisicao devolve o nível da academia da requisição ("" quando não há
// academia no contexto, como nos administradores).
func NivelDaRequisicao(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get("codigo_academia"); ok {
		if codigo, _ := v.(string); codigo != "" {
			return nivelDaAcademia(codigo)
		}
	}
	return ""
}

// Para aplica o glossário a um texto, pelo nível da academia da requisição.
// Só consulta o nível quando o texto tem o termo (o caso comum não custa nada).
func Para(c *gin.Context, texto string) string {
	if texto == "" || !ocorrencia.MatchString(texto) {
		return texto
	}
	return Aplicar(NivelDaRequisicao(c), texto)
}

package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimiter guarda um balde por endereço de origem. Usado nas rotas públicas,
// com uma instância por rota. É em memória (por processo). Atenção: o endereço
// vem de ClientIP e pode ser forjado atrás de um proxy; por isso o que protege
// um destinatário são os limites por conta, que não dependem do IP (Parte 21).
type RateLimiter struct {
	mu      sync.Mutex
	limit   rate.Limit
	burst   int
	clients map[string]*rate.Limiter
}

const maxOrigensLimitador = 10000

func NewRateLimiter(limit rate.Limit, burst int, _ time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, burst: burst, clients: map[string]*rate.Limiter{}}
}

func (l *RateLimiter) permitir(chave string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	bucket := l.clients[chave]
	if bucket == nil {
		// O mapa não cresce sem limite: saem os baldes já cheios (sem estado).
		if len(l.clients) >= maxOrigensLimitador {
			for k, b := range l.clients {
				if b.Tokens() >= float64(l.burst) {
					delete(l.clients, k)
				}
			}
		}
		bucket = rate.NewLimiter(l.limit, l.burst)
		l.clients[chave] = bucket
	}
	return bucket.Allow()
}

func RateLimitMiddleware(l *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if l == nil || l.permitir(c.ClientIP()) {
			c.Next()
			return
		}
		espera := 1
		if l.limit > 0 {
			espera = int(1/float64(l.limit)) + 1
		}
		c.Header("Retry-After", strconv.Itoa(espera))
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
			"error":   "TOO_MANY_REQUESTS",
			"message": "Demasiados pedidos. Aguarde um pouco e tente novamente.",
		})
	}
}

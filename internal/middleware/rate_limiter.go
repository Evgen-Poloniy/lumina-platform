package middleware

import (
	"lumina-platform/internal/config"
	errs "lumina-platform/pkg/errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	clients     = make(map[string]*client)
	mu          sync.Mutex
	cleanupOnce sync.Once
)

// Rate limiter middleware
func RateLimit(config *config.RateLimiterConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := getClient(ip, config)

		if !limiter.Allow() {
			c.Error(errs.ErrRatelimit)
			c.Set("status_code", http.StatusTooManyRequests)
			c.Set("code", "RATE_LIMIT")
		}

		c.Next()
	}
}

func getClient(ip string, config *config.RateLimiterConfig) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	c, exists := clients[ip]
	if !exists {
		limiter := rate.NewLimiter(config.RequestsPerSecond, config.BurstSize)
		clients[ip] = &client{
			limiter:  limiter,
			lastSeen: time.Now(),
		}
		return limiter
	}

	c.lastSeen = time.Now()
	return c.limiter
}

func cleanupClients(config *config.RateLimiterConfig) {
	for {
		mu.Lock()
		for ip, c := range clients {
			if time.Since(c.lastSeen) > config.ClientTTL {
				delete(clients, ip)
			}
		}
		mu.Unlock()

		time.Sleep(config.CleanupInterval)
	}
}

func StartRateLimiterCleanup(config *config.RateLimiterConfig) {
	cleanupOnce.Do(func() {
		go cleanupClients(config)
	})
}

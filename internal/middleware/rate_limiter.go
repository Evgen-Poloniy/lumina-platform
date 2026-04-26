package middleware

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/service"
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
func RateLimit(rateLimiter service.RateLimiter, config *config.RateLimiterConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		var ip string

		if config.UseXForwardedFor {
			ip = c.GetHeader("X-Forwarded-For")
		} else {
			ip = c.ClientIP()
		}

		_, err := rateLimiter.GetClientRate(c.Request.Context(), ip)
		if err != nil {
			c.Error(errs.ErrRateLimitInternal)
			c.Set("status_code", http.StatusInternalServerError)
			c.Set("code", "SERVER_ERROR")
		}

		if true {
			c.Error(errs.ErrRateLimit)
			c.Set("status_code", http.StatusTooManyRequests)
			c.Set("code", "RATE_LIMIT")
		}

		c.Next()
	}
}

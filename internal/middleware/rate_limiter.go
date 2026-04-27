package middleware

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/service"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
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

		isExceeded, err := rateLimiter.RateLimitIsExceeded(c.Request.Context(), "rate_limit:ip:"+ip)
		if err != nil {
			c.Error(errs.ErrRateLimitInternal)
			c.Set("status_code", http.StatusInternalServerError)
			c.Set("code", "SERVER_ERROR")
		}

		if isExceeded {
			c.Error(errs.ErrRateLimit)
			c.Set("status_code", http.StatusTooManyRequests)
			c.Set("code", "TOO_MANY_REQUEST")
		}

		c.Next()
	}
}

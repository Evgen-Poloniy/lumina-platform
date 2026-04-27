package middleware

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/service"
	"lumina-platform/pkg/logger"
)

// Middleware for rate limit, security headers, logger, CORS, error handler
type Middleware struct {
	rateLimiter       service.RateLimiter
	rateLimiterConfig *config.RateLimiterConfig
	corsConfig        *config.CORSConfig
	logger            logger.Logger
}

func NewMiddleware(
	rateLimiter service.RateLimiter,
	rateLimiterConfig *config.RateLimiterConfig,
	corsConfig *config.CORSConfig,
	logger logger.Logger,
) *Middleware {
	return &Middleware{
		rateLimiter:       rateLimiter,
		rateLimiterConfig: rateLimiterConfig,
		corsConfig:        corsConfig,
		logger:            logger,
	}
}

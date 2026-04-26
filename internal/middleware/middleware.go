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

type AuthMiddleware struct {
	jwtSecret  string
	apiKeyHash []byte
	logger     logger.Logger
}

func NewMiddleware(
	rateLimiter service.RateLimiter,
	rateLimiterConfig *config.RateLimiterConfig,
	corsConfig *config.CORSConfig,
	jwtSecret string,
	apiKeyHash []byte,
	logger logger.Logger,
) *Middleware {
	return &Middleware{
		rateLimiter:       rateLimiter,
		rateLimiterConfig: rateLimiterConfig,
		corsConfig:        corsConfig,
		logger:            logger,
	}
}

func NewAuthMiddleware(jwtSecret string, apiKeyHash []byte, logger logger.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret:  jwtSecret,
		apiKeyHash: apiKeyHash,
	}
}

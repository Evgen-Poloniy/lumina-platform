package middleware

import (
	"context"
	"lumina-platform/internal/config"
	"lumina-platform/internal/service"
	"lumina-platform/pkg/logger"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Middleware for rate limit, security headers, logger, CORS, error handler
type Middleware struct {
	rateLimiter       service.RateLimiter
	rateLimiterConfig *config.RateLimiterConfig
	corsConfig        *config.CORSConfig
	logger            logger.Logger
}

type OIDCAuthMiddleware struct {
	jwtSecret string
	clientID  string
	verifier  *oidc.IDTokenVerifier
	logger    logger.Logger
}

type ApiKeyAuthMiddleware struct {
	apiKeyHash []byte
	logger     logger.Logger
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

func NewOIDCAuthMiddleware(
	jwtSecret string,
	issuer string,
	clientID string,
	logger logger.Logger,
) (*OIDCAuthMiddleware, error) {
	provider, err := oidc.NewProvider(context.Background(), issuer)
	if err != nil {
		return nil, err
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: clientID,
	})

	return &OIDCAuthMiddleware{
		jwtSecret: jwtSecret,
		clientID:  clientID,
		verifier:  verifier,
		logger:    logger,
	}, nil
}

func NewApiKeyAuthMiddleware(apiKeyHash []byte, logger logger.Logger) *ApiKeyAuthMiddleware {
	return &ApiKeyAuthMiddleware{
		apiKeyHash: apiKeyHash,
		logger:     logger,
	}
}

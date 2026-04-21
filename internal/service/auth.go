package service

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/gateway"
	"lumina-platform/pkg/logger"
)

// Authentication service
type AuthService struct {
	auth   gateway.Auth
	logger logger.Logger
}

func NewAuthService(auth gateway.Auth, logger logger.Logger) *AuthService {
	return &AuthService{
		auth:   auth,
		logger: logger,
	}
}

// ExchangeCodeForToken provide ability for exchange
// temporal code from external IdP on internal application token
func (a *AuthService) ExchangeCodeForToken(code string, config *config.AuthConfig) (map[string]any, error) {
	return a.auth.ExchangeCodeForToken(code, config)
}

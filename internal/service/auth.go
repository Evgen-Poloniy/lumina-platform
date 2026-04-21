package service

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/dto"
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

// ExchangeCodeForToken provide ability to exchange
// temporal code from external IdP on internal application token
func (a *AuthService) ExchangeCodeForToken(code string, config *config.AuthConfig) (map[string]any, error) {
	return a.auth.ExchangeCodeForToken(code, config)
}

// RefreshToken provide ability to refresh access token
func (a *AuthService) RefreshToken(refreshToken string, config *config.AuthConfig) (*dto.TokenResponse, error) {
	return a.auth.RefreshToken(refreshToken, config)
}

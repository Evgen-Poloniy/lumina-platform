package service

import (
	"context"
	"lumina-platform/internal/dto"
	"lumina-platform/internal/gateway"
	"lumina-platform/pkg/logger"

	"golang.org/x/oauth2"
)

// Authentication service
type AuthService struct {
	auth       gateway.OAuth2
	authConfig *oauth2.Config
	logger     logger.Logger
}

func NewAuthService(auth gateway.OAuth2, authConfig *oauth2.Config, logger logger.Logger) *AuthService {
	return &AuthService{
		auth:       auth,
		authConfig: authConfig,
		logger:     logger,
	}
}

// ExchangeCodeForToken provide ability to exchange
// temporal code from external IdP on internal application token
func (a *AuthService) ExchangeCodeForToken(ctx context.Context, code string, verifire string) (*dto.OAuth2Token, error) {
	token, err := a.auth.ExchangeCodeForToken(ctx, code, oauth2.VerifierOption(verifire))

	return &dto.OAuth2Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
		ExpiresIn:    token.ExpiresIn,
	}, err
}

// RefreshToken provide ability to refresh access token
func (a *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*dto.OAuth2Token, error) {
	token, err := a.auth.RefreshToken(ctx, refreshToken)

	return &dto.OAuth2Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
		ExpiresIn:    token.ExpiresIn,
	}, err
}

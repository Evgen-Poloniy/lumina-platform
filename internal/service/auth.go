package service

import (
	"context"
	"lumina-platform/internal/cache"
	"lumina-platform/internal/dto"
	"lumina-platform/internal/gateway"
	"lumina-platform/pkg/logger"
	"time"

	"golang.org/x/oauth2"
)

// Authentication service
type AuthService struct {
	auth       gateway.OAuth2
	cache      cache.Cacher
	authConfig *oauth2.Config
	logger     logger.Logger
}

func NewAuthService(auth gateway.OAuth2, cache cache.Cacher, authConfig *oauth2.Config, logger logger.Logger) *AuthService {
	return &AuthService{
		auth:       auth,
		cache:      cache,
		authConfig: authConfig,
		logger:     logger,
	}
}

// ExchangeCodeForToken provide ability to exchange
// temporal code from external IdP on internal application token
func (a *AuthService) ExchangeCodeForToken(ctx context.Context, code string, verifier string) (*dto.OAuth2Token, error) {
	token, err := a.auth.ExchangeCodeForToken(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, err
	}

	return &dto.OAuth2Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
		ExpiresIn:    token.ExpiresIn,
	}, nil
}

// RefreshToken provide ability to refresh access token
func (a *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*dto.OAuth2Token, error) {
	token, err := a.auth.RefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	return &dto.OAuth2Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
		ExpiresIn:    token.ExpiresIn,
	}, err
}

// SaveVerifier is used for save verifier at endpoint /login and
// transmit verifier to endpoint /callback
func (a *AuthService) SaveVerifier(ctx context.Context, state string, verifier string) error {
	return a.cache.Write(ctx, state, verifier, time.Second*300)
}

// GetVerifier is used for get verifier from cache into endpoint /callback
func (a *AuthService) GetVerifier(ctx context.Context, state string) (string, error) {
	return a.cache.Read(ctx, state)
}

package gateway

import (
	"context"
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/logger"
	"net/http"

	"golang.org/x/oauth2"
)

// KeycloakGateway is the implementation for interface Auth for Authentication IdP
type KeycloakOAuth2Gateway struct {
	authConfig *oauth2.Config
	client     *http.Client
	logger     logger.Logger
}

func NewKeycloakGateway(authConfig *oauth2.Config, logger logger.Logger) *KeycloakOAuth2Gateway {
	return &KeycloakOAuth2Gateway{
		authConfig: authConfig,
		client:     &http.Client{},
		logger:     logger,
	}
}

func (kc *KeycloakOAuth2Gateway) ExchangeCodeForToken(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	token, err := kc.authConfig.Exchange(ctx, code, opts...)
	if err != nil {
		return nil, &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "FAILED_TO_EXCHANGE_TOKEN",
			Message:    errs.ErrFailedToExchangeToken.Error(),
		}
	}

	return token, nil
}

func (kc *KeycloakOAuth2Gateway) RefreshToken(ctx context.Context, refreshToken string) (*oauth2.Token, error) {
	source := kc.authConfig.TokenSource(ctx, &oauth2.Token{
		RefreshToken: refreshToken,
	})

	token, err := source.Token()
	if err != nil {
		return nil, &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "FAILED_TO_REFRESH_TOKEN",
			Message:    errs.ErrFailedToRefreshToken.Error(),
		}
	}

	return token, nil
}

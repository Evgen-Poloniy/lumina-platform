package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"lumina-platform/internal/config"
	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/logger"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
)

// KeycloakGateway is the implementation for interface Auth for Authentication IdP
type KeycloakGateway struct {
	oauthConfig *oauth2.Config
	client      *http.Client
	logger      logger.Logger
}

func NewKeycloakGateway(oauthConfig *oauth2.Config, logger logger.Logger) *KeycloakGateway {
	return &KeycloakGateway{
		oauthConfig: oauthConfig,
		client:      &http.Client{},
		logger:      logger,
	}
}

func (kc *KeycloakGateway) ExchangeCodeForToken(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	token, err := kc.oauthConfig.Exchange(ctx, code, opts...)
	if err != nil {
		return nil, &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    errs.ErrFailedToExchangeToken.Error(),
		}
	}

	return token, nil
}

func (kc *KeycloakGateway) RefreshToken(refreshToken string, config *config.AuthConfig) (*dto.TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", config.ClientID)
	data.Set("client_secret", config.ClientSecret)
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequest(
		"POST",
		fmt.Sprintf(
			"%s/realms/%s/protocol/%s/token",
			config.BaseUrl,
			config.Realm,
			config.Protocol,
		),
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return nil, &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    fmt.Sprintf("failed to create request: %v", err),
		}
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := kc.client.Do(req)
	if err != nil {
		return nil, &errs.AppError{
			StatusCode: http.StatusServiceUnavailable,
			Code:       "SERVICE_UNAVAILABLE",
			Message:    fmt.Sprintf("cannot reach external service: %v", err),
		}
	}
	defer resp.Body.Close()

	var result dto.TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "DESERIALIZATION_ERROR",
			Message:    fmt.Sprintf("decode error: %v", err),
		}
	}

	return &result, nil
}

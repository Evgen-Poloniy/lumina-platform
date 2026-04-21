package gateway

import (
	"encoding/json"
	"fmt"
	"lumina-platform/internal/config"
	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/logger"
	"net/http"
	"net/url"
	"strings"
)

// KeycloakGateway is the implementation for interface Auth for Authentication IdP
type KeycloakGateway struct {
	client *http.Client
	logger logger.Logger
}

func NewKeycloakGateway(logger logger.Logger) *KeycloakGateway {
	return &KeycloakGateway{
		client: &http.Client{},
		logger: logger,
	}
}

func (kc *KeycloakGateway) ExchangeCodeForToken(code string, config *config.AuthConfig) (map[string]any, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", config.ClientID)
	data.Set("client_secret", config.ClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", config.RedirectUrl)

	req, err := http.NewRequest(
		"POST",
		config.RedirectUrl+"/token",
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

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, &errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "DESERIALIZATION_ERROR",
			Message:    fmt.Sprintf("decode error: %v", err),
		}
	}

	return result, nil
}

func (kc *KeycloakGateway) RefreshToken(refreshToken string, config *config.AuthConfig) (*dto.TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", config.ClientID)
	data.Set("client_secret", config.ClientSecret)
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequest(
		"POST",
		config.IdpUrl+"/token",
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

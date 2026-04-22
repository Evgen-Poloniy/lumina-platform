package gateway

import (
	"context"
	"lumina-platform/internal/config"
	"lumina-platform/internal/dto"
	"lumina-platform/pkg/logger"

	"github.com/nexula-rg/go-lumina"
	"golang.org/x/oauth2"
)

// LLM is the interface for making API LLM request
type LLM interface {
	Ping() error
	MakeRequest(req *dto.Question) (string, error)

	PingCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error)
}

// Auth is the interface for interact with identity provider service
type Auth interface {
	ExchangeCodeForToken(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error)
	RefreshToken(refreshToken string, config *config.AuthConfig) (*dto.TokenResponse, error)
}

// Gateway to API LLM and IdP
type Gateway struct {
	LLM
	Auth
}

// NewGateway is the constructor for Gateway
func NewGateway(client *lumina.Client, authConfig *oauth2.Config, logger logger.Logger) *Gateway {
	return &Gateway{
		LLM:  NewLLMGateway(client, logger),
		Auth: NewKeycloakGateway(authConfig, logger),
	}
}

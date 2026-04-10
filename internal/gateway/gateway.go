package gateway

import (
	"context"
	"lumina-platform/internal/dto"
	"lumina-platform/pkg/logger"
	"net/http"

	"github.com/nexula-rg/go-lumina"
)

// LLM is the interface for making API LLM request
type LLM interface {
	Ping() error
	MakeRequest(req *dto.Question) (string, error)

	PingCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error)
}

// IdentityProvider is the interface for making request on external authentication service
type IdentityProvider interface {
}

// TokenManager is the interface for exchange token of external authentication service on
// internal application token
type TokenManager interface {
}

// Gateway to API LLM
type Gateway struct {
	LLM
	IdentityProvider
	TokenManager
}

// NewGateway is the constructor for Gateway
func NewGateway(llm *lumina.Client, yandexAuth *http.Client, keyclock *http.Client, logger logger.Logger) *Gateway {
	return &Gateway{
		LLM:              NewLLMGateway(llm, logger),
		IdentityProvider: NewYandexAuthGateway(yandexAuth),
		TokenManager:     NewKeyCloakGateway(keyclock),
	}
}

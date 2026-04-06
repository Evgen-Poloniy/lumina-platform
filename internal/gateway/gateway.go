package gateway

import (
	"context"
	"lumina-platform/internal/dto"
	"lumina-platform/pkg/logger"

	"github.com/nexula-rg/go-lumina"
)

// Model is the interface for making API LLM request
type LLM interface {
	Ping() error
	MakeRequest(req *dto.Question) (string, error)

	PingCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error)
}

// Gateway to API LLM
type Gateway struct {
	LLM
}

// NewGateway is the constructor for Gateway
func NewGateway(client *lumina.Client, logger logger.Logger) *Gateway {
	return &Gateway{
		LLM: NewLLMGateway(client, logger),
	}
}

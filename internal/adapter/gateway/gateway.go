package gateway

import (
	"context"
	"lumina-platform/internal/entity"

	"github.com/nexula-rg/go-lumina"
)

// Model is the interface for making API LLM request
type LLM interface {
	Ping() error
	MakeRequest(req *entity.Question) (string, error)

	PingCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *entity.Question) (string, error)
}

// Gateway to API LLM
type Gateway struct {
	LLM
}

// NewGateway is the constructor for Gateway
func NewGateway(client *lumina.Client) *Gateway {
	return &Gateway{
		LLM: NewLLMGateway(client),
	}
}

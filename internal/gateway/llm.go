package gateway

import (
	"context"
	"lumina-platform/internal/dto"
	"lumina-platform/pkg/logger"

	"github.com/nexula-rg/go-lumina"
)

// LLMGateway is the implementation for interface LLM
type LLMGateway struct {
	client *lumina.Client
	logger logger.Logger
}

func NewLLMGateway(client *lumina.Client, logger logger.Logger) *LLMGateway {
	return &LLMGateway{
		client: client,
		logger: logger,
	}
}

func (llm *LLMGateway) Ping() error {
	return llm.client.Ping()
}

func (llm *LLMGateway) MakeRequest(req *dto.Question) (string, error) {
	return llm.client.MakeRequest(req.Question)
}

func (llm *LLMGateway) PingCtx(ctx context.Context) error {
	return llm.client.PingCtx(ctx)
}

func (llm *LLMGateway) MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error) {
	return llm.client.MakeRequest(req.Question)
}

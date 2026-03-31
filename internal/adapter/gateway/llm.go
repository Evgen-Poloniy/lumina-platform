package gateway

import (
	"context"
	"lumina-platform/internal/entity"

	"github.com/nexula-rg/go-lumina"
)

type LLMGateway struct {
	client *lumina.Client
}

func NewLLMGateway(client *lumina.Client) *LLMGateway {
	return &LLMGateway{
		client: client,
	}
}

func (llm *LLMGateway) Ping() error {
	return llm.client.Ping()
}

func (llm *LLMGateway) MakeRequest(req *entity.Question) (string, error) {
	return llm.client.MakeRequest(req.Question)
}

func (llm *LLMGateway) PingCtx(ctx context.Context) error {
	return llm.client.PingCtx(ctx)
}

func (llm *LLMGateway) MakeRequestCtx(ctx context.Context, req *entity.Question) (string, error) {
	return llm.client.MakeRequest(req.Question)
}

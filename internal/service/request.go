package service

import (
	"context"
	"lumina-platform/internal/adapter/gateway"
	"lumina-platform/internal/entity"
)

// Service (business logic)
type LLMService struct {
	gateway gateway.LLM
}

// Constructor for service layer
func NewLLMService(gateway gateway.LLM) *LLMService {
	return &LLMService{
		gateway: gateway,
	}
}

// Check health condition of API LLM
func (s *LLMService) CheckHealth() error {
	return s.gateway.Ping()
}

// Make request to API LLM
func (s *LLMService) MakeRequest(req *entity.Question) (string, error) {
	return s.gateway.MakeRequest(req)
}

// Check health condition of API LLM
func (s *LLMService) CheckHealthCtx(ctx context.Context) error {
	return s.gateway.PingCtx(ctx)
}

// Make request to API LLM
func (s *LLMService) MakeRequestCtx(ctx context.Context, req *entity.Question) (string, error) {
	return s.gateway.MakeRequestCtx(ctx, req)
}

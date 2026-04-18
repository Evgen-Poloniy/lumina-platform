package service

import (
	"context"
	"lumina-platform/internal/dto"
	"lumina-platform/internal/gateway"
	"lumina-platform/pkg/logger"
)

// Service (business logic)
type LLMService struct {
	gateway gateway.LLM
	logger  logger.Logger
}

// Constructor for service layer
func NewLLMService(gateway gateway.LLM, logger logger.Logger) *LLMService {
	return &LLMService{
		gateway: gateway,
		logger:  logger,
	}
}

// Check health condition of API LLM
func (s *LLMService) CheckHealth() error {
	return s.gateway.Ping()
}

// Make request to API LLM
func (s *LLMService) MakeRequest(req *dto.Question) (string, error) {
	return s.gateway.MakeRequest(req)
}

// Check health condition of API LLM
func (s *LLMService) CheckHealthCtx(ctx context.Context) error {
	return s.gateway.PingCtx(ctx)
}

// Make request to API LLM
func (s *LLMService) MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error) {
	return s.gateway.MakeRequestCtx(ctx, req)
}

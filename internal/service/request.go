package service

import (
	"context"
	"lumina-platform/internal/dto"
	"lumina-platform/internal/gateway"
	"lumina-platform/pkg/logger"
)

// Service (business logic)
type LLMService struct {
	llm gateway.LLM
	logger  logger.Logger
}

// Constructor for service layer
func NewLLMService(llm gateway.LLM, logger logger.Logger) *LLMService {
	return &LLMService{
		llm: llm,
		logger:  logger,
	}
}

// Check health condition of API LLM
func (s *LLMService) CheckHealth() error {
	return s.llm.Ping()
}

// Make request to API LLM
func (s *LLMService) MakeRequest(req *dto.Question) (string, error) {
	return s.llm.MakeRequest(req)
}

// Check health condition of API LLM
func (s *LLMService) CheckHealthCtx(ctx context.Context) error {
	return s.llm.PingCtx(ctx)
}

// Make request to API LLM
func (s *LLMService) MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error) {
	return s.llm.MakeRequestCtx(ctx, req)
}

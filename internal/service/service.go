package service

import (
	"context"
	"lumina-platform/internal/dto"
	"lumina-platform/internal/gateway"
	"lumina-platform/pkg/logger"
)

// LLL is the interface for interact with external LLM service
type LLM interface {
	CheckHealth() error
	MakeRequest(req *dto.Question) (string, error)

	CheckHealthCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error)
}

// Authentication is the interface for interact with authentication services
type Authentication interface {
}

type Service struct {
	LLM
	Authentication
}

func NewService(gateway gateway.LLM, logger logger.Logger) *Service {
	return &Service{
		LLM: NewLLMService(gateway, logger),
	}
}

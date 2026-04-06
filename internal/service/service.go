package service

import (
	"context"
	"lumina-platform/internal/dto"
	"lumina-platform/internal/gateway"
	"lumina-platform/pkg/logger"
)

type LLM interface {
	CheckHealth() error
	MakeRequest(req *dto.Question) (string, error)

	CheckHealthCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error)
}

type Service struct {
	LLM
}

func NewService(gateway gateway.LLM, logger logger.Logger) *Service {
	return &Service{
		LLM: NewLLMService(gateway, logger),
	}
}

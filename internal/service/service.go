package service

import (
	"context"
	"lumina-platform/internal/adapter/gateway"
	"lumina-platform/internal/entity"
)

type Model interface {
	CheckHealth() error
	MakeRequest(req *entity.Question) (string, error)

	CheckHealthCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *entity.Question) (string, error)
}

type Service struct {
	Model
}

func NewService(gateway gateway.LLM) *Service {
	return &Service{
		Model: NewLLMService(gateway),
	}
}

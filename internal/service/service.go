package service

import (
	"context"
	"lumina-platform/internal/entity"
	"lumina-platform/internal/gateway"
)

type LLM interface {
	CheckHealth() error
	MakeRequest(req *entity.Question) (string, error)

	CheckHealthCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *entity.Question) (string, error)
}

type Service struct {
	LLM
}

func NewService(gateway gateway.LLM) *Service {
	return &Service{
		LLM: NewLLMService(gateway),
	}
}

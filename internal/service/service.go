package service

import (
	"context"
	"lumina-platform/internal/config"
	"lumina-platform/internal/dto"
	"lumina-platform/internal/gateway"
	"lumina-platform/pkg/logger"

	"golang.org/x/oauth2"
)

// LLL is the interface for interact with external LLM service
type LLM interface {
	CheckHealth() error
	MakeRequest(req *dto.Question) (string, error)

	CheckHealthCtx(ctx context.Context) error
	MakeRequestCtx(ctx context.Context, req *dto.Question) (string, error)
}

// Auth is the interface for interact with identity provider service
type Auth interface {
	ExchangeCodeForToken(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error)
	RefreshToken(refreshToken string, config *config.AuthConfig) (*dto.TokenResponse, error)
}

type Service struct {
	LLM
	Auth
}

func NewService(llm gateway.LLM, auth gateway.Auth, logger logger.Logger) *Service {
	return &Service{
		LLM:  NewLLMService(llm, logger),
		Auth: NewAuthService(auth, logger),
	}
}

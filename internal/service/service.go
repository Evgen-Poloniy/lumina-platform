package service

import (
	"context"
	"lumina-platform/internal/cache"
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
type OAuth2 interface {
	ExchangeCodeForToken(ctx context.Context, code string, verifier string) (*dto.OAuth2Token, error)
	RefreshToken(ctx context.Context, refreshToken string) (*dto.OAuth2Token, error)
	SaveVerifier(ctx context.Context, state string, verifier string) error
	GetVerifier(ctx context.Context, state string) (string, error)
}

// RateLimiter is used for checking rate limiter
type RateLimiter interface {
	GetClientRate(ctx context.Context, ip string) (int, error)
	SetClientRate(ctx context.Context, ip string, rate int) error
}

type Service struct {
	LLM
	OAuth2
}

func NewService(llm gateway.LLM, auth gateway.OAuth2, cache cache.Cacher, authConfig *oauth2.Config, logger logger.Logger) *Service {
	return &Service{
		LLM:    NewLLMService(llm, logger),
		OAuth2: NewAuthService(auth, cache, authConfig, logger),
	}
}

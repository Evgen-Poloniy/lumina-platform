package v1

import (
	"lumina-platform/internal/service"
	"lumina-platform/pkg/logger"

	"golang.org/x/oauth2"
)

// Handler
type Handler struct {
	llm         service.LLM
	auth        service.OAuth2
	oauthConfig *oauth2.Config
	logger      logger.Logger
}

// NewHandler creates a new Handler with the given service
func NewHandler(llm service.LLM, auth service.OAuth2, authConfig *oauth2.Config, logger logger.Logger) *Handler {
	return &Handler{
		llm:         llm,
		auth:        auth,
		oauthConfig: authConfig,
		logger:      logger,
	}
}

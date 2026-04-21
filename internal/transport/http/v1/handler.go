package v1

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/service"
)

// Handler
type Handler struct {
	llm    service.LLM
	auth   service.Auth
	config *config.AuthConfig
}

// NewHandler creates a new Handler with the given service
func NewHandler(llm service.LLM, auth service.Auth, config *config.AuthConfig) *Handler {
	return &Handler{
		llm:    llm,
		auth:   auth,
		config: config,
	}
}

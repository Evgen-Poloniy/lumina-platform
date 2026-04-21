package v1

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/service"
)

// Handler
type Handler struct {
	llm service.LLM
	config  *config.AuthConfig
}

// NewHandler creates a new Handler with the given service
func NewHandler(service service.LLM, config *config.AuthConfig) *Handler {
	return &Handler{
		llm: service,
		config:  config,
	}
}

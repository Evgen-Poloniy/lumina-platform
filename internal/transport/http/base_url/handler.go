package baseurl

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/service"
)

// Handler
type Handler struct {
	llm    service.LLM
	config *config.Config
}

// NewHandler creates a new Handler with the given service
func NewHandler(llm service.LLM, config *config.Config) *Handler {
	return &Handler{
		llm:    llm,
		config: config,
	}
}

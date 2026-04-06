package baseurl

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/service"
)

// Handler
type Handler struct {
	service service.LLM
	config  *config.APIInfo
}

// NewHandler creates a new Handler with the given service
func NewHandler(service service.LLM, config *config.APIInfo) *Handler {
	return &Handler{
		service: service,
		config:  config,
	}
}

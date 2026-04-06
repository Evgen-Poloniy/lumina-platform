package v1

import (
	"lumina-platform/internal/service"
)

// Handler
type Handler struct {
	service service.LLM
}

// NewHandler creates a new Handler with the given service
func NewHandler(service service.LLM) *Handler {
	return &Handler{
		service: service,
	}
}

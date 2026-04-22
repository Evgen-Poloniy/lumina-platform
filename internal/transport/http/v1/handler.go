package v1

import (
	"lumina-platform/internal/service"

	"golang.org/x/oauth2"
)

// Handler
type Handler struct {
	llm         service.LLM
	auth        service.Auth
	oauthConfig *oauth2.Config
}

// NewHandler creates a new Handler with the given service
func NewHandler(llm service.LLM, auth service.Auth, authConfig *oauth2.Config) *Handler {
	return &Handler{
		llm:         llm,
		auth:        auth,
		oauthConfig: authConfig,
	}
}

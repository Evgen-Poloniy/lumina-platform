package v1

import (
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/pkce"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

// login godoc
// @Summary      OAuth2 login redirect
// @Description  Initiates OAuth2 authorization flow (PKCE). Generates state + code verifier and redirects user to Identity Provider login page
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      302  "Redirect to Identity Provider login page"
// @Failure      500  {object}  dto.ResponseError  "Internal server error"
// @Router       /api/v1/auth/login [get]
func (h *Handler) login(c *gin.Context) {
	// Generate state for defense from CSRF attacks
	state, err := pkce.GenerateVerifier()
	if err != nil {
		c.Error(&errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    err.Error(),
		})
		return
	}

	// Generate verifier for prove ownership
	verifier, err := pkce.GenerateVerifier()
	if err != nil {
		c.Error(&errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    err.Error(),
		})
		return
	}

	// Generate challenge for link verifier to user
	challenge := pkce.GenerateChallenge(verifier)

	// Save verifier into cache
	if err := h.auth.SaveVerifier(c.Request.Context(), "oauth:state:"+state, verifier); err != nil {
		c.Error(err)
		return
	}

	// Redirect to Keycloak
	redirectUrl := h.oauthConfig.AuthCodeURL(
		state,
		oauth2.SetAuthURLParam("code_challenge", challenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
	)
	c.Redirect(http.StatusFound, redirectUrl)
}

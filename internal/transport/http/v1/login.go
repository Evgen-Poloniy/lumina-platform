package v1

import (
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/pkce"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

func (h *Handler) login(c *gin.Context) {
	state, err := pkce.GenerateVerifier()
	if err != nil {
		c.Error(&errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    err.Error(),
		})
		return
	}

	verifire, err := pkce.GenerateVerifier()
	if err != nil {
		c.Error(&errs.AppError{
			StatusCode: http.StatusInternalServerError,
			Code:       "SERVER_ERROR",
			Message:    err.Error(),
		})
		return
	}

	challenge := pkce.GenerateChallenge(verifire)

	c.SetCookie("oauth_state", state, 300, "/", "", false, true)
	c.SetCookie("pkce_verifier", verifire, 300, "/", "", false, true)

	redirectUrl := h.oauthConfig.AuthCodeURL(
		state,
		oauth2.SetAuthURLParam("code_challenge", challenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
	)
	c.Redirect(http.StatusFound, redirectUrl)
}

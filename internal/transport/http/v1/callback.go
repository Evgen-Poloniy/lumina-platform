package v1

import (
	// "lumina-platform/internal/dto"

	"errors"
	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// callback godoc
// @Summary      OAuth2 callback
// @Description  Handles OAuth2 authorization callback from Identity Provider. Exchanges authorization code for access token using PKCE verifier
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        code   query     string  true  "Authorization code received from IdP redirect"
// @Param        state  query     string  true  "OAuth2 state parameter for CSRF protection"
// @Success      200    {object}  dto.ResponseData{data=dto.OAuth2Token}  "Access token response"
// @Failure      400    {object}  dto.ResponseError  "Missing or invalid query parameters"
// @Failure      500    {object}  dto.ResponseError  "Internal server error (cache miss, token exchange failure)"
// @Router       /api/v1/auth/callback [get]
func (h *Handler) callback(c *gin.Context) {
	if c.Request.URL.Path == "path=/favicon.ico" {
		return
	}

	// Read temporal code for exchange it for token at the next step
	code := c.Query("code")
	if code == "" {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    errs.ErrQueryCode.Error(),
		})
		return
	}

	// Read state from external IdP
	state := c.Query("state")
	if state == "" {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    errs.ErrQueryState.Error(),
		})
		return
	}

	// Read verifier from cache by state
	verifier, err := h.auth.GetVerifier(c.Request.Context(), "oauth:state:"+state)
	if err != nil {
		if errors.Is(err, errs.ErrCacheMiss) {
			c.Error(&errs.AppError{
				StatusCode: http.StatusInternalServerError,
				Code:       "SERVER_ERROR",
				Message:    "cache does not contain required value",
			})
			return
		}

		c.Error(err)
		return
	}

	// Exchange temporal code for token
	token, err := h.auth.ExchangeCodeForToken(c.Request.Context(), code, verifier)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.ResponseData{
		Data: token,
	})
}

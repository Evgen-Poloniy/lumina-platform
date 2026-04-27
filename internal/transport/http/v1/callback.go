package v1

import (
	// "lumina-platform/internal/dto"

	"errors"
	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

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

	c.JSON(http.StatusOK, dto.DataResponse{
		Data: token,
	})
}

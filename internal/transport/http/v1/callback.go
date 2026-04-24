package v1

import (
	// "lumina-platform/internal/dto"

	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) callback(c *gin.Context) {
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
	verifier, err := h.auth.GetVerifier(c.Request.Context(), state)
	if err != nil {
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

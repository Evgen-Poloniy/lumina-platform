package v1

import (
	// "lumina-platform/internal/dto"

	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) callback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    errs.ErrQueryCode.Error(),
		})
		return
	}

	qyeryState := c.Query("state")
	if qyeryState == "" {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    errs.ErrQueryState.Error(),
		})
		return
	}

	state, errState := c.Cookie("oauth_state")
	verifire, errVerifire := c.Cookie("pkce_verifier")

	if errState != nil || errVerifire != nil {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    errs.ErrMissingSessionCookie.Error(),
		})
		return
	}

	if qyeryState != state {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    errs.ErrStateMismatch.Error(),
		})
		return
	}

	c.SetCookie("oauth_state", state, 300, "-", "", false, true)
	c.SetCookie("pkce_verifier", verifire, 300, "-1", "", false, true)

	token, err := h.auth.ExchangeCodeForToken(c.Request.Context(), code, verifire)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.DataResponse{
		Data: token,
	})
}

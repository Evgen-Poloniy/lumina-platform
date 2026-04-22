package v1

import (
	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) refreshToken(c *gin.Context) {
	var refreshToken dto.RefreshToken
	if err := c.ShouldBindJSON(&refreshToken); err != nil {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    err.Error(),
		})
		return
	}

	token, err := h.auth.RefreshToken(c.Request.Context(), refreshToken.RefreshToken)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.DataResponse{
		Data: token,
	})
}

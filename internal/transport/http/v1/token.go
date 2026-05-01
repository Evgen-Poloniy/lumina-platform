package v1

import (
	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// token godoc
// @Summary      Refresh access token
// @Description  Exchanges refresh token for a new access token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.RefreshToken  true  "Refresh token payload"
// @Success      200      {object}  dto.ResponseData{data=dto.OAuth2Token}  "New access token response"
// @Failure      400      {object}  dto.ResponseError  "Invalid request body or missing refresh token"
// @Failure      401      {object}  dto.ResponseError  "Invalid or expired refresh token"
// @Failure      500      {object}  dto.ResponseError  "Internal server error"
// @Router       /api/v1/auth/refresh [post]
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

	c.JSON(http.StatusOK, dto.ResponseData{
		Data: token,
	})
}

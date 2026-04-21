package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) callback(c *gin.Context) {
	code := c.Query("code")

	tokenResp, err := h.auth.ExchangeCodeForToken(code, h.config)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, tokenResp)
}

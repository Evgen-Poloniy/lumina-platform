package v1

import (
	"lumina-platform/internal/dto"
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

	c.JSON(http.StatusOK, dto.DataResponse{
		Data: dto.TokenResponse{
			AccessToken:      tokenResp["access_token"].(string),
			ExpiresIn:        int(tokenResp["expires_in"].(float64)),
			RefreshExpiresIn: int(tokenResp["refresh_expires_in"].(float64)),
			RefreshToken:     tokenResp["refresh_token"].(string),
			TokenType:        tokenResp["token_type"].(string),
			IDToken:          tokenResp["id_token"].(string),
			NotBeforePolicy:  int(tokenResp["not-before-policy"].(float64)),
			SessionState:     tokenResp["session_state"].(string),
			Scope:            tokenResp["scope"].(string),
		},
	})
}

package v1

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) login(c *gin.Context) {
	redirectUrl := fmt.Sprintf(
		"%s/auth?client_id=%s&response_type=code&scope=openid&redirect_uri=%s",
		h.config.IdpUrl,
		h.config.ClientID,
		h.config.RedirectUrl,
	)

	c.Redirect(http.StatusFound, redirectUrl)
}

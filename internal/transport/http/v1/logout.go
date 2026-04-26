package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) logout(c *gin.Context) {
	// Redirect to Keycloak
	redirectUrl := h.config.Auth.IdpBaseUrl +
		"/realms/" + h.config.Auth.Realm +
		"/protocol/" + h.config.Auth.Protocol +
		"/logout"
	c.Redirect(http.StatusFound, redirectUrl)
}

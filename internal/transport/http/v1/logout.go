package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// logout godoc
// @Summary      Logout user
// @Description  Redirects user to Identity Provider logout endpoint to terminate session
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      302  "Redirect to Identity Provider logout page"
// @Router       /api/v1/auth/logout [get]
func (h *Handler) logout(c *gin.Context) {
	// Redirect to Keycloak
	redirectUrl := h.config.Auth.IdpBaseUrl +
		"/realms/" + h.config.Auth.Realm +
		"/protocol/" + h.config.Auth.Protocol +
		"/logout"
	c.Redirect(http.StatusFound, redirectUrl)
}

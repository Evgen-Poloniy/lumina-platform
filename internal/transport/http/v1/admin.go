package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// admin is the handler function for redirect to IdP admin-panel
func (h *Handler) admin(c *gin.Context) {
	redirectUrl := h.config.Auth.IdpBaseUrl + "/admin/" + h.config.Auth.Realm + "/console/"
	c.Redirect(http.StatusFound, redirectUrl)
}

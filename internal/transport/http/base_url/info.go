package baseurl

import (
	"lumina-platform/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// health godoc
// @Summary      Information
// @Description  Get information about service
// @Tags         info
// @Produce      json
// @Success      200  {object}  dto.Health  "API status ok"
// @Router       / [get]
func (h *Handler) info(c *gin.Context) {
	c.JSON(http.StatusOK, dto.Info{
		ServiceName: h.config.ServiceName,
		Version:     h.config.Version,
		Description: h.config.Description,
		ApiDocsPath: h.config.APIDocsPath,
		Status:      "running",
	})
}

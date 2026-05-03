package baseurl

import (
	"lumina-platform/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// health godoc
// @Summary      Service information
// @Description  Returns runtime metadata about the service (name, version, description, docs path, status)
// @Tags         info
// @Produce      json
// @Success      200  {object}  dto.ResponseData{data=dto.Info}  "Service information"
// @Router       / [get]
func (h *Handler) info(c *gin.Context) {
	c.JSON(http.StatusOK, dto.Info{
		ServiceName: h.config.Info.ServiceName,
		Version:     h.config.Info.Version,
		Description: h.config.Info.Description,
		ApiDocsPath: h.config.Info.APIDocsPath,
		Status:      "running",
	})
}

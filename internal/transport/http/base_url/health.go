package baseurl

import (
	"lumina-platform/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// health godoc
// @Summary      Check API Gateway health
// @Description  Checks availability of API Gateway
// @Tags         health
// @Produce      json
// @Success      200  {object}  dto.ResponseData{data=dto.Health}  "API status ok"
// @Router       /health [get]
func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, dto.Health{
		Status: "ok",
	})
}

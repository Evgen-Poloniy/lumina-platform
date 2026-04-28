package baseurl

import (
	"lumina-platform/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// health godoc
// @Summary      Check API LLM health
// @Description  Checks availability of API LLM
// @Tags         health
// @Produce      json
// @Success      200  {object}  dto.Health  "API status ok"
// @Failure      500  {object}  dto.ErrorResponse{error=dto.Error}  "Internal server error"
// @Router       /health [get]
func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, dto.Health{
		Status: "ok",
	})
}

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
// @Failure      503  {object}  dto.ErrorResponse{error=dto.Error}  "LLM service unavailable"
// @Failure      504  {object}  dto.ErrorResponse{error=dto.Error}  "Gateway timeout"
// @Router       /health [get]
func (h *Handler) health(c *gin.Context) {
	ctx := c.Request.Context()

	if err := h.service.CheckHealthCtx(ctx); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dto.Health{
		Status: "ok",
	})
}

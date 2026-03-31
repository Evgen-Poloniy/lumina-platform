package handler

import (
	"lumina-platform/internal/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

// health godoc
// @Summary      Check API LLM health
// @Description  Checks availability of API LLM
// @Tags         health
// @Produce      json
// @Success      200  {object}  entity.Health  "API status ok"
// @Failure      500  {object}  entity.ErrorResponse{error=entity.Error}  "Internal server error"
// @Failure      503  {object}  entity.ErrorResponse{error=entity.Error}  "LLM service unavailable"
// @Failure      504  {object}  entity.ErrorResponse{error=entity.Error}  "Gateway timeout"
// @Router       /health [get]
func (h *Handler) health(c *gin.Context) {
	ctx := c.Request.Context()

	if err := h.service.CheckHealthCtx(ctx); err != nil {
		errLLMHandle(c, err)
		return
	}

	c.JSON(http.StatusOK, entity.Health{
		Status: "ok",
	})
}

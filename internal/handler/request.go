package handler

import (
	"lumina-platform/internal/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

// makeRequest godoc
// @Summary      Send request to LLM and get answer
// @Description  Sends user prompt to LLM service and returns generated response when ready
// @Tags         llm
// @Accept       json
// @Produce      json
// @Param        request  body      entity.Question  true  "LLM request payload"
// @Success      200      {object}  entity.DataResponse{data=entity.Answer} "Generated answer"
// @Failure      400      {object}  entity.ErrorResponse{error=entity.Error}  "Invalid request body"
// @Failure      401      {object}  entity.ErrorResponse{error=entity.Error}  "Unauthorized – missing or invalid API key"
// @Failure      403      {object}  entity.ErrorResponse{error=entity.Error}  "Forbidden – insufficient permissions"
// @Failure      500      {object}  entity.ErrorResponse{error=entity.Error}  "Internal server error"
// @Failure      502      {object}  entity.ErrorResponse{error=entity.Error}  "Bad gateway"
// @Failure      503      {object}  entity.ErrorResponse{error=entity.Error}  "LLM service unavailable"
// @Failure      504      {object}  entity.ErrorResponse{error=entity.Error}  "Gateway timeout"
// @Security     ApiKeyAuth
// @Router       /api/v1/chat [post]
func (h *Handler) makeRequest(c *gin.Context) {
	ctx := c.Request.Context()

	var req entity.Question
	if err := c.ShouldBindJSON(&req); err != nil {
		errHandle(c, http.StatusBadRequest, err)
		return
	}

	answer, err := h.service.MakeRequestCtx(ctx, &req)
	if err != nil {
		errLLMHandle(c, err)
		return
	}
	response := entity.Answer{Answer: answer}

	c.JSON(http.StatusOK, entity.DataResponse{Data: response})
}

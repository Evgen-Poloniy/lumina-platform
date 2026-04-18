package v1

import (
	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// chat godoc
// @Summary      Send request to LLM and get answer
// @Description  Sends user prompt to LLM service and returns generated response when ready
// @Tags         llm
// @Accept       json
// @Produce      json
// @Param        request  body      dto.Question  true  "LLM request payload"
// @Success      200      {object}  dto.DataResponse{data=dto.Answer}   "Generated answer"
// @Failure      400      {object}  dto.ErrorResponse{error=dto.Error}  "Invalid request body"
// @Failure      401      {object}  dto.ErrorResponse{error=dto.Error}  "Unauthorized – missing or invalid API key"
// @Failure      403      {object}  dto.ErrorResponse{error=dto.Error}  "Forbidden – insufficient permissions"
// @Failure      500      {object}  dto.ErrorResponse{error=dto.Error}  "Internal server error"
// @Failure      502      {object}  dto.ErrorResponse{error=dto.Error}  "Bad gateway"
// @Failure      503      {object}  dto.ErrorResponse{error=dto.Error}  "LLM service unavailable"
// @Failure      504      {object}  dto.ErrorResponse{error=dto.Error}  "Gateway timeout"
// @Security     ApiKeyAuth
// @Router       /api/v1/chat [post]
func (h *Handler) chat(c *gin.Context) {
	ctx := c.Request.Context()

	var req dto.Question
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    err.Error(),
		})
		return
	}

	answer, err := h.service.MakeRequestCtx(ctx, &req)
	if err != nil {
		c.Error(err)
		return
	}
	response := dto.Answer{Answer: answer}

	c.JSON(http.StatusOK, dto.DataResponse{Data: response})
}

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
// @Security     BearerAuth
// @Param        request  body      dto.Question  true  "LLM request payload"
// @Success      200      {object}  dto.ResponseData{data=dto.Answer}   "Generated answer"
// @Failure      400      {object}  dto.ResponseError  "Invalid request body"
// @Failure      401      {object}  dto.ResponseError  "Unauthorized – missing or invalid access token"
// @Failure      403      {object}  dto.ResponseError  "Forbidden – insufficient permissions"
// @Failure      500      {object}  dto.ResponseError  "Internal server error"
// @Failure      503      {object}  dto.ResponseError  "LLM service unavailable"
// @Failure      504      {object}  dto.ResponseError  "Gateway timeout"
// @Router       /api/v1/chat [post]
func (h *Handler) chat(c *gin.Context) {
	var req dto.Question
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(&errs.AppError{
			StatusCode: http.StatusBadRequest,
			Code:       "BAD_REQUEST",
			Message:    err.Error(),
		})
		return
	}

	answer, err := h.llm.MakeRequestCtx(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}
	response := dto.Answer{Answer: answer}

	c.JSON(http.StatusOK, dto.ResponseData{Data: response})
}

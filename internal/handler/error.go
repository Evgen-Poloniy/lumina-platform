package handler

import (
	"errors"
	"lumina-platform/internal/entity"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nexula-rg/go-lumina"
)

// errHandle is used for handle error
func errHandle(c *gin.Context, statusCode int, err error) {
	var code string

	if statusCode >= 400 && statusCode < 500 {
		switch statusCode {
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
			code = "VALIDATION_ERROR"
		case http.StatusUnauthorized:
			code = "UNAUTHORIZED"
		case http.StatusForbidden:
			code = "FORBIDDEN"
		default:
			code = "CLIENT_ERROR"
		}
	} else if statusCode >= 500 && statusCode < 600 {
		switch statusCode {
		case http.StatusInternalServerError:
			code = "SERVER_ERROR"
		case http.StatusBadGateway:
			code = "BAD_GATEWAY"
		case http.StatusServiceUnavailable:
			code = "SERVICE_UNAVAILABLE"
		case http.StatusGatewayTimeout:
			code = "GATEWAY_TIMEOUT"
		default:
			code = "SERVER_ERROR"
		}
	} else {
		code = "UNKNOWN_ERROR"
	}

	c.Error(err).SetMeta(map[string]interface{}{
		"code":    code,
		"message": err.Error(),
	})

	response := entity.Error{
		Code:    code,
		Message: err.Error(),
	}

	c.JSON(statusCode, entity.ErrorResponse{Error: response})
}

// errLLMHandle can handle errors only for LLM Client and nothing else
func errLLMHandle(c *gin.Context, err error) {
	var errResp *lumina.ErrorResponse
	if errors.As(err, &errResp) {
		c.Error(err).SetMeta(map[string]interface{}{
			"code":    errResp.Details.Code,
			"message": errResp.Error(),
		})

		c.JSON(errResp.StatusCode, entity.ErrorResponse{
			Error: entity.Error{
				Code:    errResp.Details.Code,
				Message: err.Error(),
			},
		})
		return
	}

	code := "SERVER_ERROR"

	c.Error(err).SetMeta(map[string]interface{}{
		"code":    code,
		"message": err.Error(),
	})

	c.JSON(http.StatusInternalServerError, entity.ErrorResponse{
		Error: entity.Error{
			Code:    code,
			Message: err.Error(),
		},
	})

}

package middleware

import (
	"errors"
	"lumina-platform/internal/dto"
	errs "lumina-platform/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nexula-rg/go-lumina"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			statusCode := c.MustGet("status_code").(int)
			code := c.MustGet("code").(string)

			c.AbortWithStatusJSON(statusCode, dto.ErrorResponse{
				Error: dto.Error{
					Code:    code,
					Message: err.Error(),
				},
			})

			return
		}

		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		var statusCode int
		var code string
		err := c.Errors.Last().Err

		// Error mapping
		if luminaError, ok := errors.AsType[*lumina.ErrorResponse](err); ok {
			statusCode = luminaError.StatusCode
			code = luminaError.Details.Code

			if luminaError.StatusCode == http.StatusServiceUnavailable {
				err = errors.New("cannot reach external service: no connection could be made because the target machine actively refused it")
			}
		} else if appError, ok := errors.AsType[*errs.AppError](err); ok {
			statusCode = appError.StatusCode
			code = appError.Code
		} else if errors.Is(err, errs.ErrMissingAuthHeader) {
			statusCode = http.StatusUnauthorized
			code = "MISSING_AUTH_HEADER"
		} else if errors.Is(err, errs.ErrWrongAuthHeader) {
			statusCode = http.StatusUnauthorized
			code = "WRONG_AUTH_HEADER"
		} else if errors.Is(err, errs.ErrInvalidAPIKey) {
			statusCode = http.StatusUnauthorized
			code = "INVALID_API_KEY"
		} else if c.Writer.Status() == http.StatusNotFound {
			statusCode = http.StatusNotFound
			code = "NOT_FOUND"
		} else if c.Writer.Status() == http.StatusMethodNotAllowed {
			statusCode = http.StatusMethodNotAllowed
			code = "METHOD_NOT_ALLOWED"
		} else {
			statusCode = http.StatusInternalServerError
			code = "UNKNOWN_ERROR"
			c.Error(errors.New("unknown error"))
		}

		c.Set("status_code", statusCode)
		c.Set("code", code)

		c.JSON(statusCode, dto.ErrorResponse{
			Error: dto.Error{
				Code:    code,
				Message: err.Error(),
			},
		})
	}
}

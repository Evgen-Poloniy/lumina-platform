package middleware

import (
	errs "lumina-platform/pkg/errors"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func APIKeyAuth(apiKeyHash []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
        if apiKey == "" {
            c.Error(errs.ErrMissingAPIKey)
            c.Abort()
            return
        }

		if bcrypt.CompareHashAndPassword(apiKeyHash, []byte(apiKey)) != nil {
			c.Error(errs.ErrInvalidAPIKey)
			c.Abort()
			return
		}

		c.Next()
	}
}

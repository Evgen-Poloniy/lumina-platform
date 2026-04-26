package middleware

import (
	"fmt"
	errs "lumina-platform/pkg/errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func (a *OIDCAuthMiddleware) AccessTokenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "MISSING_AUTH_HEADER",
				Message:    errs.ErrMissingAuthHeader.Error(),
			})
			c.Abort()
			return
		}

		accessToken := strings.TrimPrefix(authHeader, "Bearer ")

		idToken, err := a.verifier.Verify(c.Request.Context(), accessToken)
		if err != nil {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "INVALID_TOKEN",
				Message:    errs.ErrInvalidToken.Error(),
			})
			c.Abort()
			return
		}

		var claims map[string]interface{}
		if err := idToken.Claims(&claims); err != nil {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "INVALID_TOKEN_CLAIMS",
				Message:    errs.ErrInvalidTokenClaims.Error(),
			})
			c.Abort()
			return
		}

		a.logger.Debug(claims)

		if sub, ok := claims["sub"].(string); ok {
			c.Set("user_id", sub)
		} else {
			c.Error(fmt.Errorf("%v: user_id", errs.ErrInvalidTokenClaims))
			c.Abort()
			return
		}

		if email, ok := claims["email"].(string); ok {
			c.Set("email", email)
		} else {
			c.Error(fmt.Errorf("%v: email", errs.ErrInvalidTokenClaims))
			c.Abort()
			return
		}

		c.Set("claims", claims)

		c.Next()
	}
}

func (a *ApiKeyAuthMiddleware) APIKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "MISSING_API_KEY",
				Message:    errs.ErrMissingAPIKey.Error(),
			})
			c.Abort()
			return
		}

		if bcrypt.CompareHashAndPassword(a.apiKeyHash, []byte(apiKey)) != nil {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "INVALID_API_KEY",
				Message:    errs.ErrInvalidAPIKey.Error(),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

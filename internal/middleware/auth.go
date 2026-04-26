package middleware

import (
	errs "lumina-platform/pkg/errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func (a *AuthMiddleware) AccessTokenAuth() gin.HandlerFunc {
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

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "WRONG_AUTH_HEADER_FORMAT",
				Message:    errs.ErrWrongAuthHeaderFormat.Error(),
			})
			c.Abort()
			return
		}

		accessToken := parts[1]

		// token, err := jwt.ParseWithClaims(accessToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// 	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		// 		return nil, c.Error(&errs.AppError{
		// 			StatusCode: http.StatusUnauthorized,
		// 			Code:       "SIGNATURE_INVALID",
		// 			Message:    jwt.ErrSignatureInvalid.Error(),
		// 		})
		// 	}
		// 	return m.jwtSecret, nil
		// })
		token, err := jwt.Parse(accessToken, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, c.Error(&errs.AppError{
					StatusCode: http.StatusUnauthorized,
					Code:       "INVALID_TOKEN_SIGNATURE",
					Message:    jwt.ErrSignatureInvalid.Error(),
				})
			}
			return a.jwtSecret, nil
		})
		if err != nil {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "TOKEN_PARSE_ERROR",
				Message:    errs.ErrWrongAuthHeaderFormat.Error(),
			})
			c.Abort()
			return
		}

		a.logger.Debug(token)

		if !token.Valid {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "INVALID_TOKEN",
				Message:    errs.ErrInvalidToken.Error(),
			})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(*Claims); ok {
			c.Set("user_id", claims.UserID)
			c.Set("email", claims.Email)
			c.Set("role", claims.Role)
		} else {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "INVALID_TOKEN_CLAIMS",
				Message:    errs.ErrInvalidTokenClaims.Error(),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (a *AuthMiddleware) APIKeyAuth() gin.HandlerFunc {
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

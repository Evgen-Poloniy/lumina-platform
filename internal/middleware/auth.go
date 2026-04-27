package middleware

import (
	"context"
	errs "lumina-platform/pkg/errors"
	"lumina-platform/pkg/logger"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Claims is used for parse JWT token
type Claims struct {
	Sub            string                 `json:"sub"`
	Azp            string                 `json:"azp"`
	ResourceAccess map[string]ClientRoles `json:"resource_access"`
}

// ClientRoles includes user roles
type ClientRoles struct {
	Roles []string `json:"roles"`
}

// OIDCAuthMiddleware for OIDC authentication
type OIDCAuthMiddleware struct {
	jwtSecret string
	clientID  string
	verifier  *oidc.IDTokenVerifier
	logger    logger.Logger
}

// ApiKeyAuthMiddleware for API-KEY authentication
type ApiKeyAuthMiddleware struct {
	apiKeyHash []byte
	logger     logger.Logger
}

func NewApiKeyAuthMiddleware(apiKeyHash []byte, logger logger.Logger) *ApiKeyAuthMiddleware {
	return &ApiKeyAuthMiddleware{
		apiKeyHash: apiKeyHash,
		logger:     logger,
	}
}

func NewOIDCAuthMiddleware(
	jwtSecret string,
	issuer string,
	clientID string,
	logger logger.Logger,
) (*OIDCAuthMiddleware, error) {
	provider, err := oidc.NewProvider(context.Background(), issuer)
	if err != nil {
		return nil, err
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: clientID,
	})

	return &OIDCAuthMiddleware{
		jwtSecret: jwtSecret,
		clientID:  clientID,
		verifier:  verifier,
		logger:    logger,
	}, nil
}

// AccessTokenAuth is used for validation of access token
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

		// Verify access token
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

		// Get claims from access token
		var claims Claims
		if err := idToken.Claims(&claims); err != nil {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "INVALID_TOKEN_CLAIMS",
				Message:    errs.ErrInvalidTokenClaims.Error(),
			})
			c.Abort()
			return
		}

		// Get client roles from JWT token claims
		cr, ok := claims.ResourceAccess[a.clientID]
		if !ok {
			c.Error(&errs.AppError{
				StatusCode: http.StatusUnauthorized,
				Code:       "INVALID_TOKEN_CLAIMS",
				Message:    errs.ErrInvalidTokenClaims.Error(),
			})
			c.Abort()
			return
		}

		c.Set("user_id", claims.Sub)
		c.Set("azp", claims.Azp)
		c.Set("roles", cr.Roles)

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

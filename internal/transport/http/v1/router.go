package v1

import (
	"lumina-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(router *gin.Engine, handler *Handler) {
	middleware := middleware.NewAuthMiddleware(
		handler.config.Auth.JwtSecret,
		[]byte(handler.config.Auth.APIKey),
		handler.logger,
	)

	v1 := router.Group("/api/v1")
	v1.Use(
		// middleware.APIKeyAuth(apiKeyHash),
		middleware.AccessTokenAuth(),
	)
	{
		v1.POST("/chat", handler.chat)
		auth := v1.Group("/auth")
		{
			auth.GET("/login", handler.login)
			auth.GET("/callback", handler.callback)
			auth.POST("/token", handler.refreshToken)
		}
	}
}

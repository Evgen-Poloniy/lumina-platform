package v1

import (
	"lumina-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(router *gin.Engine, handler *Handler) {
	// apiKeyMiddeware := middleware.NewApiKeyAuthMiddleware(
	// 	handler.config.Auth.APIKeyHash,
	// 	handler.logger,
	// )

	oidcAuthMiddleware, err := middleware.OIDCAuthMiddleware(
		handler.config.Auth.JwtSecret,
		handler.config.Auth.ClientID,
		handler.config.Auth.IdpBaseUrl+"/realms/"+handler.config.Auth.Realm,
	)
	if err != nil {
		handler.logger.Fatal(err)
	}

	casbinAuthzMiddleware, err := middleware.CasbinAuthzMiddleware(
		handler.config.Authz.ConfigPath,
		handler.config.Authz.PolicyPath,
	)
	if err != nil {
		handler.logger.Fatal(err)
	}

	v1 := router.Group("/api/v1")
	// v1.Use(middleware.APIKeyAuth(handler.config.Auth.APIKeyHash))
	{
		auth := v1.Group("/auth")
		{
			auth.GET("/login", handler.login)
			auth.GET("/logout", handler.logout)
			auth.GET("/callback", handler.callback)
			auth.POST("/token", handler.refreshToken)
		}
	}

	chat := v1.Group("/chat")
	chat.Use(oidcAuthMiddleware)
	chat.Use(casbinAuthzMiddleware)
	{
		chat.POST("", handler.chat)
	}
}

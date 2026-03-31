package handler

import (
	"lumina-platform/internal/config"
	"lumina-platform/internal/middleware"
	"lumina-platform/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Handler
type Handler struct {
	service service.Model
}

// NewHandler creates a new Handler with the given service
func NewHandler(service service.Model) *Handler {
	return &Handler{
		service: service,
	}
}

// InitHandlers initializes the HTTP handlers, routes, and middleware.
func (h *Handler) InitHandlers(loggerConfig *config.LoggerConfig, apiKeyHash []byte) *gin.Engine {
	// Enable/Disable output on screen gin debug information by config settings
	if (loggerConfig.Level != config.TraceLevel) && (loggerConfig.Level != config.DebugLevel) {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Is used logger in middleware
	router.Use(middleware.InitLoggingMiddleware(loggerConfig))
	router.Use(gin.Recovery())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/health", h.health)

	v1 := router.Group("/api/v1")
	v1.Use(middleware.APIKeyAuth(apiKeyHash))
	{
		v1.POST("/chat", h.makeRequest)
	}

	return router
}

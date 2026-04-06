package baseurl

import (
	"lumina-platform/internal/middleware"
	"lumina-platform/pkg/logger"

	_ "lumina-platform/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter returns gin Engine for routing endpoints and launch server
func NewRouter(handler *Handler, logger logger.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.HandleMethodNotAllowed = true

	router.Use(
		middleware.Logger(logger),
		middleware.SecureHeaders(),
		middleware.CORS(),
		gin.Recovery(),
		middleware.ErrorHandler(),
	)

	router.GET("/", handler.info)
	router.GET("/health", handler.health)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}

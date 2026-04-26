package baseurl

import (
	"fmt"
	"lumina-platform/internal/middleware"
	"lumina-platform/pkg/logger"

	_ "lumina-platform/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter returns gin Engine for routing endpoints and launch server
func NewRouter(
	handler *Handler,
	logger logger.Logger,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.HandleMethodNotAllowed = true

	if err := router.SetTrustedProxies(handler.config.TrustedProxies); err != nil {
		logger.Errorf("error while set trusted proxies: %v", err)
	}

	middleware := middleware.NewMiddleware(
		handler.rateLimiter,
		&handler.config.RateLimiter,
		&handler.config.CORS,
		handler.config.Auth.JwtSecret,
		[]byte(handler.config.Auth.APIKey),
		logger,
	)

	router.Use(
		gin.Recovery(),
		middleware.CORS(),
		middleware.SecureHeaders(),
		// middleware.RateLimit(rateLimiterConfig),
		middleware.Logger(),
		middleware.ErrorHandler(),
	)

	router.GET("/", handler.info)
	router.GET("/health", handler.health)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.NoRoute(func(c *gin.Context) {
		c.Error(fmt.Errorf("endpoint with URL %s not found", c.Request.URL.Path))
		c.Abort()
	})

	router.NoMethod(func(c *gin.Context) {
		c.Error(fmt.Errorf("method %s for URL %s not allowed", c.Request.Method, c.Request.URL.Path))
		c.Abort()
	})

	return router
}

package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"lumina-platform/internal/cache"
	"lumina-platform/internal/config"
	"lumina-platform/internal/gateway"
	httpserver "lumina-platform/internal/server/http"
	"lumina-platform/internal/service"
	baseurl "lumina-platform/internal/transport/http/base_url"
	v1 "lumina-platform/internal/transport/http/v1"
	"lumina-platform/pkg/database"
	"lumina-platform/pkg/logger"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nexula-rg/go-lumina"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"

	_ "lumina-platform/docs"
)

// @title           Lumina Platform API
// @version         1.0
// @description     API service for interacting with LLM.
// @description     Provides health check and request execution endpoints.
// @host            localhost:8080
// @BasePath        /
// @schemes         https
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func Run() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatalln("error when loading env CONFIG_PATH")
	}

	config, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("error when loading config: %v", err)
	}

	apiKeyHash, err := bcrypt.GenerateFromPassword([]byte(config.Auth.APIKey), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("error when generation API_KEY hash: %v", err)
	}

	config.Auth.APIKeyHash = apiKeyHash

	loggerConfig := logger.Config{
		Level:  config.Logger.Level,
		Format: config.Logger.Format,
		Output: config.Logger.Output,
		Files:  config.Logger.Files,
	}

	logger, err := logger.NewLogrusLogger(&loggerConfig)
	if err != nil {
		log.Fatalf("error when loading the logger: %v", err)
	}
	defer func() {
		if err := logger.Close(); err != nil {
			logger.Errorf("error when closing the logger: %v", err)
		}
	}()

	rdb, err := database.NewRedisClient(&config.Cache)
	if err != nil {
		logger.Fatalf("error: %v", err)
	}
	defer func() {
		err := rdb.Close()
		if err != nil {
			logger.Errorf("error when closing cache: %v", err)
		}

		logger.Info("cache database successful closed")
	}()

	lumina, err := lumina.NewClient(config.Auth.LuminaAPIKey)
	if err != nil {
		logger.Fatalf("error: %v", err)
	}

	authConfig := &oauth2.Config{
		ClientID:     config.Auth.ClientID,
		ClientSecret: config.Auth.ClientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:   config.Auth.IdpBaseUrl + "/realms/" + config.Auth.Realm + "/protocol/" + config.Auth.Protocol + "/auth",
			TokenURL:  config.Auth.IdpBaseUrl + "/realms/" + config.Auth.Realm + "/protocol/" + config.Auth.Protocol + "/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		RedirectURL: config.Auth.RedirectUrl,
		Scopes:      []string{"openid", "profile", "email"},
	}

	// Initialize all layers: model, service, handler
	cache := cache.NewCache(rdb, logger)
	gateway := gateway.NewGateway(lumina, authConfig, logger)
	llm := service.NewLLMService(gateway.LLM, logger)
	auth := service.NewAuthService(gateway.OAuth2, cache.Cacher, authConfig, logger)
	rate := service.NewRateLimitService(cache, config.RateLimiter.RequestsPerSecond, logger)
	baseHandler := baseurl.NewHandler(llm, rate, &config)
	v1Handler := v1.NewHandler(llm, auth, authConfig, &config, logger)

	router := baseurl.NewRouter(baseHandler, logger)
	v1.NewRouter(router, v1Handler)

	// Initialize server
	server := httpserver.NewServer(&config.HttpServer, router)

	// Launching server in goroutine
	go func() {
		logger.Infof("server is running on %s:%s", config.HttpServer.Host, config.HttpServer.Port)
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Errorf("server error: %v", err)
		}
	}()

	// Wait signal of interrupt (graceful shutdown)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutting down server
	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal(fmt.Sprintf("server forced to shutdown: %v", err))
	}

	logger.Info("server stop")
}

package app

import (
	"context"
	"errors"
	"fmt"
	"lumina-platform/internal/config"
	"lumina-platform/internal/gateway"
	httpserver "lumina-platform/internal/server/http"
	"lumina-platform/internal/service"
	baseurl "lumina-platform/internal/transport/http/base_url"
	v1 "lumina-platform/internal/transport/http/v1"
	"lumina-platform/pkg/logger"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nexula-rg/go-lumina"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"

	_ "lumina-platform/docs"
)

// @title           Lumina Platform API
// @version         1.0
// @description     API service for interacting with LLM.
// @description     Provides health check and request execution endpoints.
// @host            localhost:3500
// @BasePath        /
// @schemes         http
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func Run() {
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		logrus.Fatalln("error when loading env API_KEY")
	}

	apiKeyHash, err := bcrypt.GenerateFromPassword([]byte(apiKey), bcrypt.DefaultCost)
	if err != nil {
		logrus.Fatalf("error when generation API_KEY hash: %v", err)
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		logrus.Fatalln("error when loading env CONFIG_PATH")
	}

	config, err := config.LoadConfig(configPath)
	if err != nil {
		logrus.Fatalf("error when loading config: %v", err)
	}

	loggerConfig := logger.Config{
		Level:  config.Logger.Level,
		Format: config.Logger.Format,
		Output: config.Logger.Output,
		Files:  config.Logger.Files,
	}

	logger, err := logger.NewLogrusLogger(&loggerConfig)
	if err != nil {
		logrus.Fatalf("error when loading the logger: %v", err)
	}
	defer func() {
		if err := logger.Close(); err != nil {
			logger.Errorf("error when closing the logger: %v", err)
		}
	}()

	client, err := lumina.NewClient(apiKey)
	if err != nil {
		logger.Fatal(err.Error())
	}

	if err := client.Ping(); err != nil {
		logger.Fatal(err.Error())
	}

	// Initialize all layers: model, service, handler
	gateway := gateway.NewGateway(client, nil, nil, logger)
	service := service.NewLLMService(gateway, logger)
	baseHandler := baseurl.NewHandler(service, &config.Info)
	v1Handler := v1.NewHandler(service)

	router := baseurl.NewRouter(baseHandler, logger, &config.RateLimiter)
	v1.NewRouter(router, v1Handler, apiKeyHash)

	// Initialize server
	server := httpserver.NewServer(&config.Server, router)

	// Launching server in goroutine
	go func() {
		logger.Infof("server is running on %s:%s", config.Server.Host, config.Server.Port)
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

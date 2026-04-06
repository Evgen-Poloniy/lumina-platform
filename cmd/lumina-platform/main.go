package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"lumina-platform/internal/adapter/gateway"
	"lumina-platform/internal/config"
	"lumina-platform/internal/handler"
	"lumina-platform/internal/logutil"
	"lumina-platform/internal/server"
	"lumina-platform/internal/service"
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
func main() {
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatalln("error when loading env API_KEY")
	}

	apiKeyHash, err := bcrypt.GenerateFromPassword([]byte(apiKey), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("error when generation API_KEY hash: %v", err)
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatalln("error when loading env CONFIG_PATH")
	}

	config, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("error when loading config: %v", err)
	}

	logger := logrus.New()
	logger.SetOutput(os.Stdout)
	logutil.SetLevel(logger, &config.Logger)
	logutil.SetFormatter(logger, &config.Logger)

	client, err := lumina.NewClient(apiKey)
	if err != nil {
		logger.Fatal(err.Error())
	}

	if err := client.Ping(); err != nil {
		logger.Fatal(err.Error())
	}

	// Initialize all layers: model, service, handler
	gateway := gateway.NewGateway(client)
	service := service.NewLLMService(gateway)
	handler := handler.NewHandler(service)

	// Initialize server
	server := server.NewServer(&config.Server, handler.InitHandlers(&config.Logger, apiKeyHash))

	// Launching server in goroutine
	go func() {
		logger.Printf("server is running on %s:%s", config.Server.Host, config.Server.Port)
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

	logger.Info("server exited properly")
}

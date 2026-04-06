package httpserver

import (
	"context"
	"lumina-platform/internal/config"
	"net/http"
)

// Wrapper for http server
type Server struct {
	httpServer *http.Server
}

// Create new http server
func NewServer(config *config.ServerConfig, handler http.Handler) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:           config.Host + ":" + config.Port,
			MaxHeaderBytes: config.MaxHeaderBytes,
			Handler:        handler,
			ReadTimeout:    config.ReadTimeout,
			WriteTimeout:   config.WriteTimeout,
		},
	}
}

// Launch http server
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown http server with context
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

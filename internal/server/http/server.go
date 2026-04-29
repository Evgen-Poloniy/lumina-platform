package httpserver

import (
	"context"
	"lumina-platform/internal/config"
	"net/http"
)

// Wrapper for http server
type Server struct {
	httpServer  *http.Server
	certFile    string
	keyFile     string
	isUsedHttps bool
}

// Create new http server
func NewServer(config *config.HttpServerConfig, handler http.Handler) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:           config.Host + ":" + config.Port,
			MaxHeaderBytes: config.MaxHeaderBytes,
			Handler:        handler,
			ReadTimeout:    config.ReadTimeout,
			WriteTimeout:   config.WriteTimeout,
		},
		certFile:    config.CertFile,
		keyFile:     config.KeyFile,
		isUsedHttps: config.IsUsedHttps,
	}
}

// Launch http server
func (s *Server) Start() error {
	if s.isUsedHttps {
		return s.httpServer.ListenAndServeTLS(s.certFile, s.keyFile)
	}

	return s.httpServer.ListenAndServe()
}

// Shutdown http server with context
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

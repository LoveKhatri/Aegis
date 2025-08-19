package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/LoveKhatri/aegis/internal/server/middleware"
	"github.com/LoveKhatri/aegis/internal/server/routes"
	"github.com/LoveKhatri/aegis/internal/services/redis"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Server represents the HTTP server
type Server struct {
	router     *gin.Engine
	httpServer *http.Server
}

// New creates a new server instance
func New() *Server {
	// Set gin mode
	gin.SetMode(gin.ReleaseMode)

	// Create router
	router := gin.New()

	// Setup middleware
	middleware.Setup(router, redis.Client)

	// Setup routes with session manager
	routes.Setup(router)

	return &Server{
		router: router,
	}
}

// Start begins listening for requests
func (s *Server) Start(port uint) error {
	s.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: s.router,
	}

	logger.Info("Server starting", zap.Uint("port", port))
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the server
func (s *Server) Shutdown(ctx context.Context) error {
	logger.Info("Server shutting down")
	return s.httpServer.Shutdown(ctx)
}

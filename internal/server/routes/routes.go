package routes

import (
	"github.com/gin-gonic/gin"
)

// Setup configures all routes for the application
func Setup(router *gin.Engine) {
	// Health check - no auth required
	router.GET("/health", handleHealth())

	// Setup route groups
	setupAuthRoutes(router) // Authentication routes

	setupAPIRoutes(router) // API routes with session manager
}

// handleHealth returns a simple health check response
func handleHealth() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	}
}

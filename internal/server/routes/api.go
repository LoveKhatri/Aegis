package routes

import (
	"github.com/gin-gonic/gin"
)

// setupAPIRoutes configures all API routes
func setupAPIRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			// Approach 1: Separate public routes group
			// These routes will never have auth middleware
			{
				v1.GET("/status", handleStatus())   // Public endpoint
				v1.GET("/version", handleVersion()) // Public endpoint
			}

			// Approach 2: Protected group with specific exemptions
			protected := v1.Group("")

			{
				protected.GET("/ping", handlePing())
				protected.GET("/metrics", handleMetrics())  // This will be exempt from auth
				protected.POST("/webhook", handleWebhook()) // This will be exempt from auth
				// Add other protected API routes here
			}
		}
	}
}

// handlePing returns a simple ping response
func handlePing() gin.HandlerFunc {
	return func(c *gin.Context) {
		// We can now access user information from the context
		userID, _ := c.Get("user_id")

		c.JSON(200, gin.H{
			"message": "pong",
			"user_id": userID,
		})
	}
}

// handleStatus returns API status information
func handleStatus() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "operational",
		})
	}
}

// handleVersion returns API version information
func handleVersion() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{
			"version": "1.0.0",
		})
	}
}

// handleMetrics returns API metrics (exempt from auth)
func handleMetrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{
			"metrics": "some metrics data",
		})
	}
}

// handleWebhook handles webhook calls (exempt from auth)
func handleWebhook() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "webhook received",
		})
	}
}

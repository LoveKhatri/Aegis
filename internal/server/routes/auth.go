package routes

import (
	"time"

	"github.com/LoveKhatri/aegis/internal/auth"
	"github.com/LoveKhatri/aegis/internal/server/middleware"
	"github.com/LoveKhatri/aegis/pkg/ratelimit"
	"github.com/LoveKhatri/aegis/types/dto"
	"github.com/gin-gonic/gin"
)

// setupAuthRoutes configures all authentication related routes
func setupAuthRoutes(r *gin.Engine) {
	auth.SetExemptPaths(
		"/auth/login",
		"/auth/signup",
		"/auth/oauth/*",
		"/auth/oauth/*/callback",
		"/health",
		"/metrics",
	)

	auth := r.Group("/auth")

	// Setup routes with handlers
	{
		auth.POST("/signup", middleware.Validate[dto.SignUpRequestBody](), handleSignUp())
		auth.POST("/login", middleware.Validate[dto.LoginRequestBody](), handleLogin())
		auth.GET("/me", handleMe())

		auth.GET("/oauth/:provider", handleOAuthLogin())
		auth.GET("/oauth/:provider/callback", handleOAuthCallback())
	}

	// Configure rate limits for auth routes
	ratelimit.AddRule("/auth/signup", ratelimit.RuleOptions{
		Limit:    5,
		Period:   15 * time.Minute,
		Strategy: ratelimit.StrategyIP,
	})

	ratelimit.AddRule("/auth/login",
		ratelimit.RuleOptions{
			Limit:    50,
			Period:   15 * time.Minute,
			Strategy: ratelimit.StrategyIP,
		},
		ratelimit.RuleOptions{
			Limit:    200,
			Period:   time.Hour,
			Strategy: ratelimit.StrategyIP,
		},
	)

	// Rate limit for OAuth attempts
	ratelimit.AddRule("/auth/:provider", ratelimit.RuleOptions{
		Limit:    1000,
		Period:   15 * time.Minute,
		Strategy: ratelimit.StrategyIP,
	})
}

// handleSignUp handles user registration
func handleSignUp() gin.HandlerFunc {
	return func(c *gin.Context) {
		body := c.MustGet("validatedBody").(dto.SignUpRequestBody)

		auth.SignUpWithPassword(c, body)
	}
}

// handleLogin handles user authentication
func handleLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		body := c.MustGet("validatedBody").(dto.LoginRequestBody)
		auth.LoginWithPassword(c, body)
	}
}

// handleOAuthLogin initiates OAuth flow
func handleOAuthLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		// If provider is not supported, return 404
		// only supported providers are google, discord and facebook
		provider := c.Param("provider")
		if provider != "google" && provider != "discord" && provider != "facebook" {
			c.JSON(404, gin.H{"error": "Provider not supported"})
			return
		}

		auth.BeginOAuthLogin(c)
	}
}

// handleOAuthCallback processes OAuth callback
func handleOAuthCallback() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth.HandleOAuthCallback(c)
	}
}

func handleMe() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth.GetAuthSession(c)
	}
}

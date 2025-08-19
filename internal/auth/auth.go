package auth

import (
	"net/http"
	"time"

	"github.com/LoveKhatri/aegis/internal/services/postgres"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/LoveKhatri/aegis/pkg/ratelimit"
	"github.com/LoveKhatri/aegis/pkg/utils"
	"github.com/LoveKhatri/aegis/types/common"
	"github.com/LoveKhatri/aegis/types/constants"
	"github.com/LoveKhatri/aegis/types/dto"
	"github.com/LoveKhatri/aegis/types/models"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth/gothic"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var (
	log *logger.Logger
)

// Initialize sets up the auth package
func Initialize() {
	log = logger.GetLogger().WithType("auth")

	startCleanupJobs()

	InitializeOAuthProviders()
}

func SignUpWithPassword(c *gin.Context, body dto.SignUpRequestBody) {
	// Check existing user
	var existingUser models.User
	if result := postgres.Client.Where("email = ?", body.Email).First(&existingUser); result.Error == nil {
		c.AbortWithStatusJSON(http.StatusConflict, gin.H{
			"code":  "120",
			"error": "Email already registered",
		})
		return
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("Failed to hash password", zap.Error(err))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"code":  "121",
			"error": "Internal server error",
		})
		return
	}

	// Create user
	user := models.User{
		// FirstName: body.FirstName,
		// LastName:  body.LastName,
		UserName: GenerateUserName(body.Email),
		Email:    body.Email,
		Password: string(hash),
	}

	if result := postgres.Client.Create(&user); result.Error != nil {
		log.Error("Failed to create user", zap.Error(result.Error))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"code":  "122",
			"error": "Failed to create user",
		})
		return
	}

	log.Info("User created successfully",
		zap.Uint("user_id", user.ID),
		zap.String("email", user.Email),
	)

	// Create session for auto-login
	sessionInput := dto.SessionCreate{
		UserID: user.ID,
		DeviceInfo: common.DeviceInfo{
			UserAgent:      c.Request.UserAgent(),
			ClientIP:       c.ClientIP(),
			DeviceID:       c.GetHeader("X-Device-ID"),
			AcceptLanguage: c.GetHeader("Accept-Language"),
			LastActive:     time.Now(),
		},
	}

	details, err := createSession(sessionInput)

	if err != nil {
		log.Error("Failed to create session after signup",
			zap.Error(err),
			zap.Uint("user_id", user.ID),
		)
		// Don't fail the signup if session creation fails
		c.JSON(http.StatusCreated, gin.H{
			"message": "User created successfully",
			"userId":  user.ID,
		})
		return
	}

	// Set session cookies
	SetSecureCookie(c, "_auth", details.Session.Token, int(constants.SessionDuration.Seconds()))
	SetSecureCookie(c, "_refresh", details.RefreshToken, int(constants.RefreshDuration.Seconds()))

	// Return success with session details
	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"userId":  user.ID,
		"session": details,
	})
}

func LoginWithPassword(c *gin.Context, body dto.LoginRequestBody) {
	var err error
	var user *models.User

	ip := c.ClientIP()
	path := c.FullPath()

	// Get rate limit result
	result, err := ratelimit.CheckLimit(path, ip)
	if err != nil || !result.Allowed {
		retryAfter := ""
		if result != nil && result.RetryAfter != nil {
			retryAfter = result.RetryAfter.String()
		}

		c.Header("Retry-After", retryAfter)
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
			"code":        "123",
			"error":       "Too many login attempts",
			"retry_after": retryAfter,
		})
		return
	}

	selectColumns := []string{"id", "email", "password", "email_verified", "last_login", "login_attempts"}

	if utils.IsValidEmail(body.Email) {
		user, err = postgres.GetUserByEmail(body.Email, &common.QueryOptions{
			Select:   selectColumns,
			WithAuth: true,
		})
	} else {
		user, err = postgres.GetUserByUsername(body.Email, &common.QueryOptions{
			Select:   selectColumns,
			WithAuth: true,
		})
	}

	if err != nil || user == nil {
		log.Error("Failed to fetch user", zap.Error(err))
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"code":  "124",
			"error": "Invalid credentials",
		})
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		// Increment login attempts
		user.LoginAttempts++
		postgres.Client.Save(user)

		// If max attempts reached, block IP with path context
		if user.LoginAttempts >= constants.MaxLoginAttempts {
			ratelimit.Block(path, ip, constants.LoginAttemptsTimeout)
		}

		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"code":  "125",
			"error": "Invalid credentials",
		})
		return
	}

	// Reset login attempts on successful login
	user.LoginAttempts = 0
	user.LastLogin = time.Now()
	postgres.Client.Save(user)

	// Create session
	sessionInput := dto.SessionCreate{
		UserID: user.ID,
		DeviceInfo: common.DeviceInfo{
			UserAgent:      c.Request.UserAgent(),
			ClientIP:       c.ClientIP(),
			DeviceID:       c.GetHeader("X-Device-ID"),
			AcceptLanguage: c.GetHeader("Accept-Language"),
			LastActive:     time.Now(),
		},
	}

	details, err := createSession(sessionInput)
	if err != nil {
		log.Error("Failed to create session", zap.Error(err))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"code":  "101",
			"error": "Failed to create session",
		})
		return
	}

	// Set secure cookies
	SetSecureCookie(c, "_auth", details.Session.Token, int(constants.SessionDuration.Seconds()))
	SetSecureCookie(c, "_refresh", details.RefreshToken, int(constants.RefreshDuration.Seconds()))

	c.JSON(http.StatusOK, details)
}

func GetAuthSession(c *gin.Context) {
	session, exists := c.Get("session")
	if !exists {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"code":  "102",
			"error": "Unauthorized",
		})
		return
	}

	c.JSON(http.StatusOK, session)
}

func RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie("_refresh")
	if err != nil {
		log.Warn("No refresh token cookie found")
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"code":  "127",
			"error": "Missing refresh token",
		})
		return
	}

	deviceInfo := common.DeviceInfo{
		UserAgent:      c.Request.UserAgent(),
		ClientIP:       c.ClientIP(),
		DeviceID:       c.GetHeader("X-Device-ID"),
		AcceptLanguage: c.GetHeader("Accept-Language"),
		LastActive:     time.Now(),
	}

	details, err := refreshSession(refreshToken, deviceInfo)
	if err != nil {
		log.Error("Failed to refresh session",
			zap.Error(err),
			zap.String("ip", deviceInfo.ClientIP),
		)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"code":  "128",
			"error": "Invalid refresh token",
		})
		return
	}

	// Set new secure cookies
	SetSecureCookie(c, "_auth", details.Session.Token, int(constants.SessionDuration.Seconds()))
	SetSecureCookie(c, "_refresh", details.RefreshToken, int(constants.RefreshDuration.Seconds()))

	log.Info("Session refreshed successfully",
		zap.Uint("user_id", details.Session.ID),
		zap.String("device_id", deviceInfo.DeviceID),
	)

	c.JSON(http.StatusOK, details)
}

func OAuthCallback(c *gin.Context) {
	_, err := gothic.CompleteUserAuth(c.Writer, c.Request)
	if err != nil {
		log.Error("Failed to complete OAuth authentication", zap.Error(err))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"code":  "129",
			"error": "Failed to complete OAuth authentication",
		})
		return
	}
}

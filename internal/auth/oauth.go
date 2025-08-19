package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/internal/services/postgres"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/LoveKhatri/aegis/types/common"
	"github.com/LoveKhatri/aegis/types/constants"
	"github.com/LoveKhatri/aegis/types/dto"
	"github.com/LoveKhatri/aegis/types/models"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/discord"
	"github.com/markbates/goth/providers/github"
	"github.com/markbates/goth/providers/google"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// InitializeOAuthProviders sets up all OAuth providers
func InitializeOAuthProviders() {
	cfg := config.Config.Auth

	providers := []goth.Provider{
		google.New(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleCallbackURL, "email", "profile"),
		github.New(cfg.GithubClientID, cfg.GithubClientSecret, cfg.GithubCallbackURL, "user:email", "read:user"),
		discord.New(cfg.DiscordClientID, cfg.DiscordClientSecret, cfg.DiscordCallbackURL, "identify", "email"),
	}

	goth.UseProviders(providers...)
	logger.Info("OAuth providers initialized", zap.Int("provider_count", len(providers)))
}

// BeginOAuthLogin initiates the OAuth flow for a specific provider
func BeginOAuthLogin(c *gin.Context) {
	provider := c.Param("provider")
	if !isValidProvider(provider) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid provider"})
		return
	}

	// Set provider in session for callback
	gothic.BeginAuthHandler(c.Writer, c.Request)
}

// HandleOAuthCallback processes OAuth callback and creates/updates user account
func HandleOAuthCallback(c *gin.Context) {
	logger.Debug("Processing OAuth callback")

	gothUser, err := gothic.CompleteUserAuth(c.Writer, c.Request)
	if err != nil {
		logger.Error("Failed to complete OAuth authentication", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Authentication failed"})
		return
	}

	// Start transaction
	tx := postgres.Client.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Try to find existing account
	var account models.Account
	err = tx.Where("provider = ? AND provider_account_id = ?",
		gothUser.Provider, gothUser.UserID).First(&account).Error

	var user *models.User
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Try to find user by email
			user, err = findOrCreateUser(tx, &gothUser)
			if err != nil {
				tx.Rollback()
				logger.Error("Failed to find/create user", zap.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process authentication"})
				return
			}

			// Create new account
			account = models.Account{
				UserID:            user.ID,
				Provider:          gothUser.Provider,
				ProviderAccountId: gothUser.UserID,
				AccessToken:       &gothUser.AccessToken,
				RefreshToken:      &gothUser.RefreshToken,
				ExpiresAt:         &gothUser.ExpiresAt,
				IdToken:           &gothUser.IDToken,
				AvatarURL:         &gothUser.AvatarURL,
				Metadata: &map[string]interface{}{
					"name":     gothUser.Name,
					"nickname": gothUser.NickName,
					"location": gothUser.Location,
					"raw_data": gothUser.RawData,
				},
			}

			if err := tx.Create(&account).Error; err != nil {
				tx.Rollback()
				logger.Error("Failed to create account", zap.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
				return
			}
		} else {
			tx.Rollback()
			logger.Error("Database error", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
	} else {
		// Update existing account
		user = &models.User{}
		if err := tx.First(user, account.UserID).Error; err != nil {
			tx.Rollback()
			logger.Error("Failed to find user for existing account", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
			return
		}

		account.AccessToken = &gothUser.AccessToken
		account.RefreshToken = &gothUser.RefreshToken
		account.ExpiresAt = &gothUser.ExpiresAt
		account.IdToken = &gothUser.IDToken

		if err := tx.Save(&account).Error; err != nil {
			tx.Rollback()
			logger.Error("Failed to update account", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update account"})
			return
		}
	}

	// Create session
	deviceInfo := common.DeviceInfo{
		UserAgent:      c.Request.UserAgent(),
		ClientIP:       c.ClientIP(),
		DeviceID:       c.GetHeader("X-Device-ID"),
		AcceptLanguage: c.GetHeader("Accept-Language"),
		LastActive:     time.Now(),
	}

	sessionDetails, err := createSession(dto.SessionCreate{
		UserID:     user.ID,
		DeviceInfo: deviceInfo,
	})

	if err != nil {
		tx.Rollback()
		logger.Error("Failed to create session", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		logger.Error("Failed to commit transaction", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to complete authentication"})
		return
	}

	// Set session cookies
	SetSecureCookie(c, "_auth", sessionDetails.Session.Token, int(constants.SessionDuration.Seconds()))
	SetSecureCookie(c, "_refresh", sessionDetails.RefreshToken, int(constants.RefreshDuration.Seconds()))

	c.JSON(http.StatusOK, sessionDetails)
}

// findOrCreateUser attempts to find a user by email or creates a new one
func findOrCreateUser(tx *gorm.DB, gothUser *goth.User) (*models.User, error) {
	var user models.User

	// Try to find by email
	err := tx.Where("email = ?", gothUser.Email).First(&user).Error
	if err == nil {
		return &user, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Create new user
	now := time.Now()
	user = models.User{
		FirstName:     gothUser.FirstName,
		LastName:      &gothUser.LastName,
		UserName:      GenerateUserName(gothUser.Email),
		Email:         gothUser.Email,
		EmailVerified: &now,
		ImageURL:      &gothUser.AvatarURL,
		LastLogin:     time.Now(),
	}

	if err := tx.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// isValidProvider checks if the provider is supported
func isValidProvider(provider string) bool {
	switch provider {
	case "google", "github", "discord":
		return true
	default:
		return false
	}
}

package config

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	// Save current environment and restore it after test
	oldEnv := os.Environ()
	defer func() {
		os.Clearenv()
		for _, env := range oldEnv {
			key := env[:strings.Index(env, "=")]
			value := env[strings.Index(env, "=")+1:]
			os.Setenv(key, value)
		}
	}()

	// Ensure we're in the correct directory for config files
	wd, err := os.Getwd()
	require.NoError(t, err)
	if !strings.HasSuffix(wd, "config") {
		t.Skip("Test must be run from config directory")
	}

	tests := []struct {
		name     string
		env      string
		envVars  map[string]string
		validate func(*testing.T, AppConfig)
	}{
		{
			name: "Development configuration",
			env:  "development",
			envVars: map[string]string{
				"POSTGRES_HOST":     "localhost",
				"POSTGRES_USER":     "testuser",
				"POSTGRES_PASSWORD": "testpass",
				"MONGO_HOST":        "localhost",
				"MONGO_USERNAME":    "testuser",
				"MONGO_PASSWORD":    "testpass",
				"REDIS_HOST":        "localhost",
				"AUTH_SECRET":       "test-secret",
			},
			validate: func(t *testing.T, cfg AppConfig) {
				// Base config values
				assert.Equal(t, "aegis", cfg.App.Name)
				assert.Equal(t, "1.0.0", cfg.App.Version)

				// Development config values
				assert.Equal(t, "localhost", cfg.Postgres.Host)
				assert.Equal(t, "testuser", cfg.Postgres.User)
				assert.Equal(t, 5432, cfg.Postgres.Port)
				assert.Equal(t, "localhost", cfg.Mongo.Host)
				assert.Equal(t, "testuser", cfg.Mongo.User)
				assert.Equal(t, 27017, cfg.Mongo.Port)
				assert.Equal(t, "localhost", cfg.Redis.Host)
				assert.Equal(t, "test-secret", cfg.Auth.Secret)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			os.Clearenv()

			// Set test environment variables
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}

			// Load configuration
			LoadConfig(tt.env)

			// Validate configuration
			tt.validate(t, Config)
		})
	}
}

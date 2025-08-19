package config

import (
	"strings"

	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type RateLimitPreset struct {
	Limit  int    `mapstructure:"limit"`
	Period string `mapstructure:"period"`
}

type RateLimitConfig struct {
	Enabled         bool                         `mapstructure:"enabled"`
	DefaultStrategy string                       `mapstructure:"default_strategy"`
	Storage         string                       `mapstructure:"storage"`
	WindowType      string                       `mapstructure:"window_type"`
	BlockDuration   string                       `mapstructure:"block_duration"`
	Presets         map[string][]RateLimitPreset `mapstructure:"presets"`
}

type AppConfig struct {
	App struct {
		Name        string `mapstructure:"name"`
		Version     string `mapstructure:"version"`
		LogLevel    string `mapstructure:"logLevel"`
		Port        int    `mapstructure:"port"`
		Domain      string `mapstructure:"domain"`
		Environment string `mapstructure:"environment"`
	} `mapstructure:"app"`

	Postgres struct {
		User     string `mapstructure:"username"`
		Password string `mapstructure:"password"`

		Host           string `mapstructure:"host"`
		Port           int    `mapstructure:"port"`
		SSLMode        string `mapstructure:"sslmode"`
		MaxConnections int    `mapstructure:"maxConnections"`

		Type         string `mapstructure:"type"`
		DatabaseName string `mapstructure:"database"`
	} `mapstructure:"postgres"`

	Redis struct {
		Host         string `mapstructure:"host"`
		Port         int    `mapstructure:"port"`
		SkipInsecure bool   `mapstructure:"skip_insecure"`
		UseTLS       bool   `mapstructure:"use_tls"`

		Username string `mapstructure:"username"`
		Password string `mapstructure:"password"`

		DB int `mapstructure:"db"`
	} `mapstructure:"redis"`

	Mongo struct {
		User     string `mapstructure:"username"`
		Password string `mapstructure:"password"`

		Host string `mapstructure:"host"`
		Port int    `mapstructure:"port"`

		Database string `mapstructure:"database"`
	} `mapstructure:"mongo"`

	Kafka struct {
		Broker string `mapstructure:"broker"`
		Topic  string `mapstructure:"topic"`
	} `mapstructure:"kafka"`

	Auth struct {
		Secret string `mapstructure:"secret"`

		GoogleClientID     string `mapstructure:"google_client_id"`
		GoogleClientSecret string `mapstructure:"google_client_secret"`
		GoogleCallbackURL  string `mapstructure:"google_callback_url"`

		GithubClientID     string `mapstructure:"github_client_id"`
		GithubClientSecret string `mapstructure:"github_client_secret"`
		GithubCallbackURL  string `mapstructure:"github_callback_url"`

		DiscordClientID     string `mapstructure:"discord_client_id"`
		DiscordClientSecret string `mapstructure:"discord_client_secret"`
		DiscordCallbackURL  string `mapstructure:"discord_callback_url"`
	} `mapstructure:"auth"`

	Security struct {
		CSRFSecret string `mapstructure:"csrf_secret"`
	}

	RateLimit RateLimitConfig `mapstructure:"ratelimit"`
}

// Global variable to hold the loaded configuration
var Config AppConfig

// Global variable to hold the raw configuration
var RawConfig map[string]interface{}

// LoadConfig loads and merges configurations from YAML files and environment variables
func LoadConfig(env string) {
	// Initialize Viper
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config/")

	// Load base config
	viper.SetConfigName("base")
	if err := viper.ReadInConfig(); err != nil {
		logger.Error("Failed to read base config", zap.Error(err))
		return
	}

	// Load environment-specific config
	viper.SetConfigName(env)
	if err := viper.MergeInConfig(); err != nil {
		logger.Error("Failed to merge %s config", zap.Error(err))
		return
	}

	// Automatically override values with environment variables
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Unmarshal configuration into the strongly-typed struct
	if err := viper.Unmarshal(&Config); err != nil {
		logger.Error("Failed to unmarshal config", zap.Error(err))
		return
	}

	// Raw untyped config
	RawConfig = viper.AllSettings()
}

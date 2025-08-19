package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/internal/auth"
	"github.com/LoveKhatri/aegis/internal/server"
	"github.com/LoveKhatri/aegis/internal/services/mongo"
	"github.com/LoveKhatri/aegis/internal/services/postgres"
	"github.com/LoveKhatri/aegis/internal/services/redis"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/LoveKhatri/aegis/pkg/ratelimit"
	"go.uber.org/zap"
)

func main() {
	env := "development"
	if e := os.Getenv("APP_ENV"); e != "" {
		env = e
	}

	config.LoadConfig(env)

	cfg := logger.LogConfig{
		Environment: env,
		ServiceName: "aegis",
		LogLevel:    "debug",
		Console: logger.ConsoleConfig{
			Enabled: true,
			Format:  "text",
			Colors:  true,
		},
		File: logger.FileConfig{
			Enabled:    true,
			Directory:  "logs",
			MaxSize:    100,
			MaxAge:     7,
			MaxBackups: 5,
			Compress:   true,
		},
		FileOutputs: map[string]logger.FileConfig{
			"auth": {
				Enabled:    true,
				Directory:  "logs",
				MaxSize:    100,
				MaxAge:     7,
				MaxBackups: 5,
				Compress:   true,
			},
			"ratelimit": {
				Enabled:    true,
				Directory:  "logs",
				MaxSize:    100,
				MaxAge:     7,
				MaxBackups: 5,
				Compress:   true,
			},
			"requests": {
				Enabled:    true,
				Directory:  "logs",
				MaxSize:    100,
				MaxAge:     7,
				MaxBackups: 5,
				Compress:   true,
			},
		},
	}

	if err := logger.Initialize(cfg); err != nil {
		panic(err)
	}

	log := logger.GetLogger()
	defer log.Cleanup()

	redis.Connect()
	postgres.Connect()
	postgres.Migrate()
	mongo.Connect()

	ratelimit.Initialize()

	auth.Initialize()

	// Create and start server with config
	srv := server.New()

	// Start server in a goroutine
	go func() {
		if err := srv.Start(8080); err != nil {
			log.Error("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Graceful shutdown
	log.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited properly")
}

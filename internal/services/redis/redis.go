package redis

import (
	"context"
	"crypto/tls"
	"fmt"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var (
	Client *redis.Client
	ctx    = context.Background()
)

func Connect() {
	redisConfig := config.Config.Redis

	options := &redis.Options{
		Addr:     fmt.Sprintf("%s:%d", redisConfig.Host, redisConfig.Port),
		Username: redisConfig.Username,
		Password: redisConfig.Password,
		DB:       redisConfig.DB,
	}

	if redisConfig.UseTLS {
		options.TLSConfig = &tls.Config{
			InsecureSkipVerify: redisConfig.SkipInsecure,
		}
	}

	Client = redis.NewClient(options)
	_, err := Client.Ping(ctx).Result()
	if err != nil {
		logger.Error("Failed to connect to Redis", zap.Error(err))
		return
	}

	logger.Info("Connected to Redis")
}

// Disconnect closes the Redis connection
func Disconnect() error {
	if Client != nil {
		return Client.Close()
	}
	return nil
}

package redis

import (
	"context"
	"testing"
	"time"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedisConnection(t *testing.T) {
	ctx := context.Background()

	// Start Redis container
	container, err := testutils.StartRedisContainer(ctx)
	require.NoError(t, err)
	defer func() {
		if err := container.Container.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate container: %s", err)
		}
	}()

	// Update config with test container details
	hostIP, err := container.Container.Host(ctx)
	require.NoError(t, err)

	config.Config.Redis.Host = hostIP
	config.Config.Redis.Port = container.Port
	config.Config.Redis.DB = 0

	// Test connection
	t.Run("Successfully connects to Redis", func(t *testing.T) {
		Connect()
		assert.NotNil(t, Client)

		// Test ping
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := Client.Ping(ctx).Result()
		assert.NoError(t, err)

		// Test disconnect
		err = Disconnect()
		assert.NoError(t, err)
	})

	t.Run("Can set and get values", func(t *testing.T) {
		Connect()
		defer Disconnect()

		ctx := context.Background()
		key := "test_key"
		value := "test_value"

		// Set value
		err := Client.Set(ctx, key, value, time.Minute).Err()
		assert.NoError(t, err)

		// Get value
		result, err := Client.Get(ctx, key).Result()
		assert.NoError(t, err)
		assert.Equal(t, value, result)
	})
}

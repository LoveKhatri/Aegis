package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMongoConnection(t *testing.T) {
	ctx := context.Background()

	// Start MongoDB container
	container, err := testutils.StartMongoContainer(ctx)
	require.NoError(t, err)
	defer func() {
		if err := container.Container.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate container: %s", err)
		}
	}()

	// Update config with test container details
	hostIP, err := container.Container.Host(ctx)
	require.NoError(t, err)

	config.Config.Mongo.Host = hostIP
	config.Config.Mongo.Port = container.Port
	config.Config.Mongo.User = "testuser"
	config.Config.Mongo.Password = "testpass"
	config.Config.Mongo.Database = "testdb"

	// Test connection
	t.Run("Successfully connects to MongoDB", func(t *testing.T) {
		Connect()
		assert.NotNil(t, Client)

		// Test ping
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := Client.Ping(ctx, nil)
		assert.NoError(t, err)

		// Test disconnect
		err = Disconnect()
		assert.NoError(t, err)
	})
}

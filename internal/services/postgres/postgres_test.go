package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTable is a simple model for testing
type TestTable struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"not null"`
}

func TestPostgresConnection(t *testing.T) {
	ctx := context.Background()

	// Start Postgres container
	container, err := testutils.StartPostgresContainer(ctx)
	require.NoError(t, err)
	defer func() {
		if err := container.Container.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate container: %s", err)
		}
	}()

	// Wait for container to be ready
	time.Sleep(2 * time.Second)

	// Get host and port
	hostIP, err := container.Container.Host(ctx)
	require.NoError(t, err)

	// Update config with test container details
	config.Config.Postgres.Host = hostIP // Use container's host instead of localhost
	config.Config.Postgres.Port = container.Port
	config.Config.Postgres.User = "testuser"
	config.Config.Postgres.Password = "testpass"
	config.Config.Postgres.DatabaseName = "testdb"
	config.Config.Postgres.SSLMode = "disable"

	fmt.Printf("Connecting to Postgres at %s:%d\n", hostIP, container.Port)

	// Test connection
	t.Run("Successfully connects to Postgres", func(t *testing.T) {
		Connect()
		assert.NotNil(t, Client)

		// Test ping
		sqlDB, err := Client.DB()
		assert.NoError(t, err)
		err = sqlDB.Ping()
		assert.NoError(t, err)

		// Test disconnect
		err = Disconnect()
		assert.NoError(t, err)
	})

	t.Run("Can perform CRUD operations", func(t *testing.T) {
		Connect()
		defer Disconnect()

		// Auto migrate the test table
		err := Client.AutoMigrate(&TestTable{})
		assert.NoError(t, err)

		// Create
		testRecord := &TestTable{Name: "test_name"}
		result := Client.Create(testRecord)
		assert.NoError(t, result.Error)
		assert.NotZero(t, testRecord.ID)

		// Read
		var retrieved TestTable
		result = Client.First(&retrieved, testRecord.ID)
		assert.NoError(t, result.Error)
		assert.Equal(t, testRecord.Name, retrieved.Name)

		// Update
		retrieved.Name = "updated_name"
		result = Client.Save(&retrieved)
		assert.NoError(t, result.Error)

		// Verify Update
		var updated TestTable
		result = Client.First(&updated, testRecord.ID)
		assert.NoError(t, result.Error)
		assert.Equal(t, "updated_name", updated.Name)

		// Delete
		result = Client.Delete(&updated)
		assert.NoError(t, result.Error)

		// Verify Delete
		var deleted TestTable
		result = Client.First(&deleted, testRecord.ID)
		assert.Error(t, result.Error) // Should return error as record is deleted
	})
}

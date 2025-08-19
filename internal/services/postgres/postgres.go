package postgres

import (
	"fmt"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/LoveKhatri/aegis/types/models"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Client *gorm.DB

func Connect() {
	dbConfig := config.Config.Postgres

	// Construct the DSN (Data Source Name)
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Password, dbConfig.DatabaseName, dbConfig.SSLMode,
	)

	// Connect using GORM with QueryFields enabled
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		QueryFields: true, // Enable query fields mode
	})
	if err != nil {
		logger.Error("Failed to connect to PostgreSQL", zap.Error(err))
		return
	}

	Client = db
	logger.Info("Connected to PostgreSQL successfully")
}

// Disconnect closes the database connection
func Disconnect() error {
	if Client != nil {
		sqlDB, err := Client.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

var modelStructs = []interface{}{
	&models.User{},
	&models.Account{},
	&models.Session{},
	&models.RefreshToken{},
	&models.SessionEvent{},
	&models.SecurityEvent{},
}

func Migrate() {
	if Client == nil {
		logger.Error("Database connection is not initialized")
		return
	}

	// Check if tables exist before running AutoMigrate
	for _, model := range modelStructs {
		if !Client.Migrator().HasTable(model) {
			logger.Info("Table does not exist, running AutoMigrate", zap.String("table", Client.Migrator().CurrentDatabase()))
			if err := Client.AutoMigrate(model); err != nil {
				logger.Error("Failed to migrate model", zap.Error(err))
				return
			}
		}
	}

	logger.Info("Database migration completed successfully")
}

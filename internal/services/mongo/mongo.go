package mongo

import (
	"context"
	"fmt"
	"time"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

var Client *mongo.Client

func Connect() {
	mongoConfig := config.Config.Mongo

	// Construct the URI programmatically with authSource
	var uri string
	if config.Config.App.Environment == "development" {
		// Local development connection string
		if mongoConfig.User != "" && mongoConfig.Password != "" {
			// With authentication
			uri = fmt.Sprintf("mongodb://%s:%s@%s:%d/%s?authSource=admin",
				mongoConfig.User,
				mongoConfig.Password,
				mongoConfig.Host,
				mongoConfig.Port,
				mongoConfig.Database)
		} else {
			// Without authentication for local development
			logger.Warn("Using MongoDB without authentication (development mode)")
			uri = fmt.Sprintf("mongodb://%s:%d/%s",
				mongoConfig.Host,
				mongoConfig.Port,
				mongoConfig.Database)
		}
	} else {
		// Production connection string (MongoDB Atlas style)
		uri = fmt.Sprintf("mongodb+srv://%s:%s@%s/?retryWrites=true&w=majority&appName=aegis",
			mongoConfig.User,
			mongoConfig.Password,
			mongoConfig.Host)
	}

	logger.Info("Connecting to MongoDB")

	// Follow the official MongoDB approach using ServerAPI
	// This is especially important for MongoDB Atlas connections
	opts := options.Client().ApplyURI(uri)

	// Apply ServerAPI options for MongoDB Atlas
	if config.Config.App.Environment != "development" {
		serverAPI := options.ServerAPI(options.ServerAPIVersion1)
		opts.SetServerAPIOptions(serverAPI)
	} else {
		// For local development connections
		opts.SetDirect(true)
	}

	// Set timeouts
	opts.SetConnectTimeout(30 * time.Second)
	opts.SetServerSelectionTimeout(15 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Connect using the official approach
	var err error
	Client, err = mongo.Connect(ctx, opts)
	if err != nil {
		logger.Error("Failed to connect to MongoDB", zap.Error(err))
		return
	}

	// Verify connection using the official ping approach
	if err := Client.Database("admin").RunCommand(ctx, bson.D{{Key: "ping", Value: 1}}).Err(); err != nil {
		logger.Error("Failed to ping MongoDB",
			zap.Error(err))
		return
	}

	logger.Info("Successfully connected to MongoDB")
}

// Disconnect safely disconnects from MongoDB
func Disconnect() error {
	if Client == nil {
		logger.Warn("Attempting to disconnect a nil MongoDB client")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Info("Disconnecting from MongoDB")

	return Client.Disconnect(ctx)
}

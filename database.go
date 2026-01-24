package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client
var Collection *mongo.Collection
var UsersCollection *mongo.Collection

// InitDatabase initializes the MongoDB connection
func InitDatabase() error {
	// Load .env file
	loadErr := godotenv.Load()
	if loadErr != nil {
		log.Println("Warning: Could not load .env file")
	}

	// Load environment variables
	dbURL := os.Getenv("DBURL")
	if dbURL == "" {
		log.Fatal("DBURL environment variable is required")
	}

	// MongoDB connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(dbURL)

	var err error
	Client, err = mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	err = Client.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	Collection = Client.Database("note-app-notion").Collection("notes")
	UsersCollection = Client.Database("note-app-notion").Collection("users")
	fmt.Println("Connected to MongoDB!")

	return nil
}

// CloseDatabase closes the MongoDB connection
func CloseDatabase() {
	if Client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		Client.Disconnect(ctx)
	}
}

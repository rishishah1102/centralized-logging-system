package main

import (
	"centralized-logging/services/log-server/app"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	// Get database connection details from environment variables
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "admin"
	}
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		dbPassword = "password"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "logsdb"
	}

	// Create connection string
	connString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	// Initialize storage with retry logic
	var storage app.Storage
	var err error
	maxRetries := 5
	retryDelay := 2 * time.Second

	for i := 0; i < maxRetries; i++ {
		storage, err = app.NewPostgresStorage(connString)
		if err == nil {
			break
		}

		log.Printf("Failed to connect to database (attempt %d/%d): %v", i+1, maxRetries, err)
		if i < maxRetries-1 {
			log.Printf("Retrying in %v...", retryDelay)
			time.Sleep(retryDelay)
			retryDelay *= 2 // Exponential backoff
		}
	}

	if err != nil {
		log.Fatalf("Failed to initialize storage after %d attempts: %v", maxRetries, err)
	}
	defer storage.Close()

	// Create service and handler
	service := app.NewLogService(storage)
	handler := app.NewHandler(service)

	// Start server with graceful shutdown
	log.Printf("Server starting on :8080")
	if err := app.AddGracefulShutdown(handler, ":8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}

	log.Println("Server exited gracefully")
}

package main

import (
	"centralized-logging/services/log-collector/app"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Get log server URL from environment variable
	logServerURL := os.Getenv("LOG_SERVER_URL")
	if logServerURL == "" {
		logServerURL = "http://127.0.0.1:8080" // default for Docker
	}

	// Create and start the TCP server
	server := app.NewTCPServer(":3000", logServerURL)

	// Handle interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Start the server in a goroutine so we can listen for signals
	go func() {
		if err := server.Start(); err != nil {
			log.Fatalf("Failed to start TCP server: %v", err)
		}
	}()

	// Wait for interrupt
	<-sigCh
	log.Println("Received interrupt signal, shutting down...")
	server.Stop()
}

package main

import (
	"centralized-logging/services/client-linux-logout/app"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Get collector address from environment variable
	collectorAddr := os.Getenv("COLLECTOR_URL")
	if collectorAddr == "" {
		collectorAddr = "127.0.0.1:3000" // default for Docker
	}

	// Create context that cancels on interrupt signal
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("Received interrupt signal, shutting down...")
		cancel()
	}()

	service := app.NewLinuxLogService(collectorAddr)
	service.GenerateAndSendLogs(ctx)
}

package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

// TCPServer handles TCP connections and log processing
type TCPServer struct {
	address          string
	logServerURL     string
	listener         net.Listener
	shutdown         chan struct{}
	wg               sync.WaitGroup
	blacklistedIPs   []string
	blacklistedUsers []string
	connections      map[net.Conn]bool
	connMutex        sync.RWMutex
	httpClient       *http.Client
}

// NewTCPServer creates a new TCP server instance
func NewTCPServer(address, logServerURL string) *TCPServer {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	return &TCPServer{
		address:          address,
		logServerURL:     logServerURL,
		shutdown:         make(chan struct{}),
		blacklistedIPs:   []string{"192.168.1.100", "10.0.0.5"},
		blacklistedUsers: []string{"hacker", "attacker", "unauthorized"},
		connections:      make(map[net.Conn]bool),
		httpClient:       client,
	}
}

// Start begins listening for TCP connections with graceful shutdown
func (s *TCPServer) Start() error {
	var err error
	s.listener, err = net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %v", s.address, err)
	}

	log.Printf("TCP server listening on %s", s.address)

	// Set up signal handling for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Start a goroutine to handle shutdown signals
	go func() {
		sig := <-sigCh
		log.Printf("Received signal %s, initiating graceful shutdown...", sig)
		s.Stop()
	}()

	// Accept connections in a loop
	for {
		select {
		case <-s.shutdown:
			return nil
		default:
			// Set a deadline for Accept to allow periodic shutdown checks
			err := s.listener.(*net.TCPListener).SetDeadline(time.Now().Add(1 * time.Second))
			if err != nil {
				select {
				case <-s.shutdown:
					return nil
				default:
					log.Printf("Error setting deadline: %v", err)
					continue
				}
			}

			conn, err := s.listener.Accept()
			if err != nil {
				// Check if the error is due to timeout or shutdown
				if opErr, ok := err.(*net.OpError); ok && opErr.Timeout() {
					continue
				}

				select {
				case <-s.shutdown:
					return nil
				default:
					log.Printf("Error accepting connection: %v", err)
					continue
				}
			}

			// Track the connection
			s.connMutex.Lock()
			s.connections[conn] = true
			s.connMutex.Unlock()

			// Handle each connection in a separate goroutine
			s.wg.Add(1)
			go s.handleConnection(conn)
		}
	}
}

// Stop gracefully shuts down the server
func (s *TCPServer) Stop() {
	// Close all active connections
	s.connMutex.Lock()
	for conn := range s.connections {
		conn.Close()
		delete(s.connections, conn)
	}
	s.connMutex.Unlock()

	// Close the listener
	if s.listener != nil {
		s.listener.Close()
	}

	// Wait for all connections to finish
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	// Wait with timeout
	select {
	case <-done:
		log.Println("All connections closed gracefully")
	case <-time.After(10 * time.Second):
		log.Println("Timeout waiting for connections to close")
	}
}

// handleConnection processes a single client connection
func (s *TCPServer) handleConnection(conn net.Conn) {
	defer s.wg.Done()
	defer func() {
		conn.Close()
		s.connMutex.Lock()
		delete(s.connections, conn)
		s.connMutex.Unlock()
	}()

	// Set read deadline to detect client disconnections
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		// Reset read deadline
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))

		line := scanner.Text()
		if line == "" {
			continue
		}

		// Process the log line
		select {
		case <-s.shutdown:
			return
		default:
			s.processLogLine(line, conn.RemoteAddr().String())
		}
	}

	if err := scanner.Err(); err != nil {
		if opErr, ok := err.(*net.OpError); ok && opErr.Timeout() {
			log.Printf("Connection timeout from %s", conn.RemoteAddr().String())
		} else {
			log.Printf("Error reading from connection: %v", err)
		}
	}
}

// processLogLine processes a single log line with context for graceful shutdown
func (s *TCPServer) processLogLine(line, remoteAddr string) {
	// Create a context with timeout for processing
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Use a channel to handle processing with timeout
	done := make(chan struct{})

	go func() {
		defer close(done)

		// Parse the JSON message
		var logData map[string]string
		if err := json.Unmarshal([]byte(line), &logData); err != nil {
			log.Printf("Error parsing JSON: %v, data: %s", err, line)
			return
		}

		message, ok := logData["message"]
		if !ok {
			log.Printf("No message field in log data: %v", logData)
			return
		}

		// Parse the log message
		parsedLog, err := s.parseLogMessage(message)
		if err != nil {
			log.Printf("Error parsing log message: %v", err)
			return
		}

		// Enrich with blacklist information
		s.enrichLog(parsedLog, remoteAddr)

		// Forward to the central logging service
		if err := s.forwardLog(parsedLog); err != nil {
			log.Printf("Error forwarding log: %v", err)
			return
		}

		log.Printf("Processed and forwarded log: %s", message)
	}()

	select {
	case <-ctx.Done():
		log.Printf("Timeout processing log line: %s", line)
	case <-done:
		log.Println("Processing finished")
	}
}

// parseLogMessage extracts fields from the raw log message
func (s *TCPServer) parseLogMessage(message string) (map[string]interface{}, error) {
	// Extract severity (number between < and >)
	severity := "INFO"
	if len(message) >= 4 && message[0] == '<' {
		end := strings.Index(message, ">")
		if end > 0 {
			severity = message[1:end]
			message = message[end+1:]
		}
	}

	// Extract hostname (first word after severity)
	parts := strings.Fields(message)
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid log format: %s", message)
	}
	hostname := parts[0]

	// Determine event category based on message content
	eventCategory := "unknown"
	eventSourceType := "unknown"
	username := "unknown"

	if strings.Contains(message, "sshd") {
		eventCategory = "login.audit"
		eventSourceType = "linux"
		// Extract username from sshd messages
		if strings.Contains(message, "for") {
			userParts := strings.Split(message, "for")
			if len(userParts) > 1 {
				userField := strings.Fields(userParts[1])
				if len(userField) > 0 {
					username = userField[0]
				}
			}
		}
	} else if strings.Contains(message, "sudo") {
		eventCategory = "privilege.escalation"
		eventSourceType = "linux"
		// Extract username from sudo messages
		if strings.Contains(message, "user") {
			userParts := strings.Split(message, "user")
			if len(userParts) > 1 {
				userField := strings.Fields(userParts[1])
				if len(userField) > 0 {
					username = userField[0]
				}
			}
		}
	}

	return map[string]interface{}{
		"timestamp":         nil, // Will be set by the central service
		"hostname":          hostname,
		"event.source.type": eventSourceType,
		"event.category":    eventCategory,
		"severity":          severity,
		"username":          username,
		"raw.message":       message,
		"is.blacklisted":    false,
	}, nil
}

// enrichLog adds blacklist information to the log
func (s *TCPServer) enrichLog(logData map[string]interface{}, remoteAddr string) {
	// Check if IP is blacklisted
	ip := strings.Split(remoteAddr, ":")[0] // Remove port
	for _, blacklistedIP := range s.blacklistedIPs {
		if ip == blacklistedIP {
			logData["is.blacklisted"] = true
			break
		}
	}

	// Check if username is blacklisted
	if username, ok := logData["username"].(string); ok {
		for _, blacklistedUser := range s.blacklistedUsers {
			if username == blacklistedUser {
				logData["is.blacklisted"] = true
				break
			}
		}
	}
}

// forwardLog sends the log to the central logging service with retry mechanism
func (s *TCPServer) forwardLog(logData map[string]interface{}) error {
	// Convert the log data to JSON
	jsonData, err := json.Marshal(logData)
	if err != nil {
		return fmt.Errorf("failed to marshal log data: %v", err)
	}

	// Create the request
	url := fmt.Sprintf("%s/ingest", s.logServerURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Retry mechanism with exponential backoff
	maxRetries := 3
	backoff := 1 * time.Second

	for attempt := 1; attempt <= maxRetries; attempt++ {
		// Check if we're shutting down
		select {
		case <-s.shutdown:
			return fmt.Errorf("shutdown in progress, aborting forward")
		default:
			// Continue with request
		}

		// Execute the request
		resp, err := s.httpClient.Do(req)
		if err != nil {
			log.Printf("Attempt %d: Failed to send log to central service: %v", attempt, err)

			// If this is the last attempt, return the error
			if attempt == maxRetries {
				return fmt.Errorf("failed after %d attempts: %v", maxRetries, err)
			}

			// Wait before retrying
			time.Sleep(backoff)
			backoff *= 2 // Exponential backoff
			continue
		}

		// Check response status
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			resp.Body.Close()
			log.Printf("Successfully stored in db")
			return nil
		}

		// Read response body for error details
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err != nil {
			log.Printf("Attempt %d: Failed to read response body: %v", attempt, err)
		} else {
			log.Printf("Attempt %d: Server returned error: %s, body: %s", attempt, resp.Status, string(body))
		}

		// If this is the last attempt, return the error
		if attempt == maxRetries {
			return fmt.Errorf("server returned error status: %s", resp.Status)
		}

		// Wait before retrying
		time.Sleep(backoff)
		backoff *= 2 // Exponential backoff
	}

	return fmt.Errorf("unexpected error in forwardLog")
}

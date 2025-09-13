package app

import (
	"context"
	"fmt"
	"log"
	"time"

	"centralized-logging/pkg/models"

	"github.com/jackc/pgx/v4/pgxpool"
)

type Storage interface {
	InsertLog(log models.LogIngestRequest) error
	QueryLogs(params models.QueryParams) ([]models.Log, error)
	GetMetrics() (map[string]interface{}, error)
	Close()
}

type PostgresStorage struct {
	pool *pgxpool.Pool
}

func NewPostgresStorage(connString string) (*PostgresStorage, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse connection string: %v", err)
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.HealthCheckPeriod = 1 * time.Minute
	config.MaxConnLifetime = 1 * time.Hour

	pool, err := pgxpool.ConnectConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// Test the connection
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	// Create table if not exists
	_, err = pool.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS logs (
			id SERIAL PRIMARY KEY,
			timestamp TIMESTAMP NOT NULL,
			hostname VARCHAR(255),
			event_source_type VARCHAR(255),
			event_category VARCHAR(255),
			severity VARCHAR(50),
			username VARCHAR(255),
			message TEXT,
			is_blacklisted BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %v", err)
	}

	// Create indexes for better query performance
	_, err = pool.Exec(context.Background(), `
		CREATE INDEX IF NOT EXISTS idx_logs_timestamp ON logs(timestamp);
		CREATE INDEX IF NOT EXISTS idx_logs_event_category ON logs(event_category);
		CREATE INDEX IF NOT EXISTS idx_logs_severity ON logs(severity);
		CREATE INDEX IF NOT EXISTS idx_logs_username ON logs(username);
		CREATE INDEX IF NOT EXISTS idx_logs_is_blacklisted ON logs(is_blacklisted);
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create indexes: %v", err)
	}

	log.Printf("Successfully connected to db")

	return &PostgresStorage{pool: pool}, nil
}

func (s *PostgresStorage) InsertLog(log models.LogIngestRequest) error {
	// Use current time if timestamp is not provided
	timestamp := log.Timestamp
	if timestamp.IsZero() {
		timestamp = time.Now()
	}

	fmt.Println("log: ", log)

	_, err := s.pool.Exec(context.Background(), `
		INSERT INTO logs (timestamp, hostname, event_source_type, event_category, severity, username, message, is_blacklisted)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, timestamp, log.Hostname, log.EventSourceType, log.EventCategory, log.Severity, log.Username, log.Message, log.IsBlacklisted)

	return err
}

func (s *PostgresStorage) QueryLogs(params models.QueryParams) ([]models.Log, error) {
	query := `
		SELECT id, timestamp, hostname, event_source_type, event_category, severity, username, message, is_blacklisted
		FROM logs
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 1

	if params.Service != "" {
		query += fmt.Sprintf(" AND event_category = $%d", argCount)
		args = append(args, params.Service)
		argCount++
	}

	if params.Level != "" {
		query += fmt.Sprintf(" AND severity = $%d", argCount)
		args = append(args, params.Level)
		argCount++
	}

	if params.Username != "" {
		query += fmt.Sprintf(" AND username = $%d", argCount)
		args = append(args, params.Username)
		argCount++
	}

	if params.IsBlacklisted {
		query += fmt.Sprintf(" AND is_blacklisted = $%d", argCount)
		args = append(args, true)
		argCount++
	}

	if params.Sort != "" {
		query += fmt.Sprintf(" ORDER BY %s", params.Sort)
	} else {
		query += " ORDER BY timestamp DESC"
	}

	if params.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, params.Limit)
	}

	rows, err := s.pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.Log
	for rows.Next() {
		var l models.Log
		err := rows.Scan(&l.ID, &l.Timestamp, &l.Hostname, &l.EventSourceType, &l.EventCategory, &l.Severity, &l.Username, &l.Message, &l.IsBlacklisted)
		if err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}

	return logs, nil
}

func (s *PostgresStorage) GetMetrics() (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Total logs count
	var total int
	err := s.pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM logs").Scan(&total)
	if err != nil {
		return nil, err
	}
	metrics["total_logs"] = total

	// Logs by category
	rows, err := s.pool.Query(context.Background(), `
		SELECT event_category, COUNT(*) 
		FROM logs 
		GROUP BY event_category
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categoryCounts := make(map[string]int)
	for rows.Next() {
		var category string
		var count int
		err := rows.Scan(&category, &count)
		if err != nil {
			return nil, err
		}
		categoryCounts[category] = count
	}
	metrics["by_category"] = categoryCounts

	// Logs by severity
	rows, err = s.pool.Query(context.Background(), `
		SELECT severity, COUNT(*) 
		FROM logs 
		GROUP BY severity
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	severityCounts := make(map[string]int)
	for rows.Next() {
		var severity string
		var count int
		err := rows.Scan(&severity, &count)
		if err != nil {
			return nil, err
		}
		severityCounts[severity] = count
	}
	metrics["by_severity"] = severityCounts

	return metrics, nil
}

func (s *PostgresStorage) Close() {
	s.pool.Close()
}

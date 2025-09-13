package models

import (
	"time"
)

type Log struct {
	ID              int       `json:"id"`
	Timestamp       time.Time `json:"timestamp"`
	Hostname        string    `json:"hostname"`
	EventSourceType string    `json:"event.source.type"`
	EventCategory   string    `json:"event.category"`
	Severity        string    `json:"severity"`
	Username        string    `json:"username"`
	Message         string    `json:"message"`
	IsBlacklisted   bool      `json:"is.blacklisted"`
}

type LogIngestRequest struct {
	Timestamp       time.Time `json:"timestamp"`
	Hostname        string    `json:"hostname"`
	EventSourceType string    `json:"event.source.type"`
	EventCategory   string    `json:"event.category"`
	Severity        string    `json:"severity"`
	Username        string    `json:"username"`
	Message         string    `json:"raw.message"`
	IsBlacklisted   bool      `json:"is.blacklisted"`
}

type QueryParams struct {
	Service       string `json:"service"`
	Level         string `json:"level"`
	Username      string `json:"username"`
	IsBlacklisted bool   `json:"is.blacklisted"`
	Limit         int    `json:"limit"`
	Sort          string `json:"sort"`
}

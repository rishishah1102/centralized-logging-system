package app

import (
	"testing"
)

func TestParseLogMessage(t *testing.T) {
	tests := []struct {
		name      string
		message   string
		wantError bool
		check     func(t *testing.T, got map[string]interface{})
	}{
		{
			name:    "valid sshd log with username",
			message: "<34> host1 sshd: Failed password for user1 from 192.168.1.10 port 22 ssh2",
			check: func(t *testing.T, got map[string]interface{}) {
				if got["hostname"] != "host1" {
					t.Errorf("hostname = %v, want host1", got["hostname"])
				}
				if got["event.category"] != "login.audit" {
					t.Errorf("event.category = %v, want login.audit", got["event.category"])
				}
				if got["event.source.type"] != "linux" {
					t.Errorf("event.source.type = %v, want linux", got["event.source.type"])
				}
				if got["severity"] != "34" {
					t.Errorf("severity = %v, want 34", got["severity"])
				}
				if got["username"] != "user1" {
					t.Errorf("username = %v, want user1", got["username"])
				}
			},
		},
		{
			name:    "valid sudo log with username",
			message: "<13> host2 sudo: pam_unix(sudo:session): session opened for user admin",
			check: func(t *testing.T, got map[string]interface{}) {
				if got["hostname"] != "host2" {
					t.Errorf("hostname = %v, want host2", got["hostname"])
				}
				if got["event.category"] != "privilege.escalation" {
					t.Errorf("event.category = %v, want privilege.escalation", got["event.category"])
				}
				if got["username"] != "admin" {
					t.Errorf("username = %v, want admin", got["username"])
				}
			},
		},
		{
			name:    "log with no severity tag",
			message: "host3 app: something happened",
			check: func(t *testing.T, got map[string]interface{}) {
				if got["severity"] != "INFO" {
					t.Errorf("severity = %v, want INFO", got["severity"])
				}
				if got["hostname"] != "host3" {
					t.Errorf("hostname = %v, want host3", got["hostname"])
				}
				if got["username"] != "unknown" {
					t.Errorf("username = %v, want unknown", got["username"])
				}
			},
		},
		{
			name:      "invalid log format",
			message:   "<11> onlyseverity",
			wantError: true,
		},
		{
			name:    "sshd log without username",
			message: "<45> host4 sshd: Connection closed by 10.0.0.2 port 22",
			check: func(t *testing.T, got map[string]interface{}) {
				if got["hostname"] != "host4" {
					t.Errorf("hostname = %v, want host4", got["hostname"])
				}
				if got["event.category"] != "login.audit" {
					t.Errorf("event.category = %v, want login.audit", got["event.category"])
				}
				if got["username"] != "unknown" {
					t.Errorf("username = %v, want unknown", got["username"])
				}
			},
		},
	}

	server := NewTCPServer(":0", "http://localhost:8080")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotLog, err := server.parseLogMessage(tt.message)

			if (err != nil) != tt.wantError {
				t.Fatalf("error = %v, wantError %v", err, tt.wantError)
			}

			if !tt.wantError && tt.check != nil {
				tt.check(t, gotLog)
			}
		})
	}
}

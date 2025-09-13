package app

import (
	"centralized-logging/pkg/utils"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

type LinuxLogService struct {
	collectorAddr string
}

func NewLinuxLogService(collectorAddr string) *LinuxLogService {
	return &LinuxLogService{collectorAddr: collectorAddr}
}

func (s *LinuxLogService) GenerateAndSendLogs(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Shutting down log generation for login service")
			return
		case <-ticker.C:
			logMessage := s.generateLoginAuditLog()

			msg := map[string]string{"message": logMessage}
			jsonData, err := json.Marshal(msg)
			if err != nil {
				fmt.Printf("Error marshaling log message: %v\n", err)
				continue
			}

			if err := utils.SendToCollector(jsonData, s.collectorAddr); err != nil {
				fmt.Printf("Error sending to collector: %v\n", err)
			} else {
				fmt.Printf("Sent log: %s\n", logMessage)
			}
		}
	}
}

func (s *LinuxLogService) generateLoginAuditLog() string {
	templates := []string{
		"<%d> %s sshd[%d]: Accepted password for %s from %s port %d ssh2",
		"<%d> %s sshd[%d]: Failed password for invalid user %s from %s port %d ssh2",
	}

	hostnames := []string{"aiops9242", "server-01", "linux-prod-1", "ubuntu-server"}
	usernames := []string{"root", "admin", "ubuntu", "user01", "deploy"}
	blacklistedUsers := []string{"hacker", "attacker", "unauthorized"}

	template := templates[rand.Intn(len(templates))]
	severity := 80 + rand.Intn(8) // Severity between 80-87
	hostname := hostnames[rand.Intn(len(hostnames))]
	pid := 1000 + rand.Intn(9000)
	username := usernames[rand.Intn(len(usernames))]

	// Occasionally use blacklisted user (2 in 10 chance)
	if rand.Intn(10) == 0 || rand.Intn(10) == 5 {
		username = blacklistedUsers[rand.Intn(len(blacklistedUsers))]
	}

	ip := fmt.Sprintf("192.168.%d.%d", rand.Intn(255), rand.Intn(255))
	port := 3000 + rand.Intn(60000)
	uid := 1000 + rand.Intn(1000)

	return fmt.Sprintf(template, severity, hostname, pid, username, ip, port, username, uid, username, uid)
}

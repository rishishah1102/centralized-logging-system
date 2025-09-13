# Centralized Logging System – Golang Microservices

## 📌 Overview
This project implements a **Centralized Logging System** using **Golang microservices**, containerized with **Docker** and orchestrated via **docker-compose**.  

It simulates multiple client services (log generators) sending logs to a **Log Collector**, which parses and enriches them, then forwards them to a **Central Logging Server** for storage and querying.  

---

## 🏗 Architecture

### 1. **Client Microservices (Log Generators)**
- Simulate Linux or Windows logs (login, logout, syslog, etc.).  
- Generate logs every 1–2 seconds.  
- Send logs to the **Log Collector** over **TCP** in JSON format.  

Example log generated:
```json
{
  "message": "<86> aiops9242 sudo: pam_unix(sudo:session): session opened for user root(uid=0) by motadata(uid=1000)"
}
```

---

### 2. **Log Collector**
- Accepts logs from clients via **TCP**.  
- Parses raw messages into structured fields:  
  - `timestamp`, `event.category`, `event.source.type`, `username`, `hostname`, `severity`.  
- Enriches logs (adds `is.blacklisted: true` if username/IP matches blacklist).  
- Forwards enriched logs to **Central Logging Service** (`POST /ingest`).  
- Handles concurrency with goroutines/channels.  

---

### 3. **Central Logging Service (Log Server)**
- Receives logs at **`POST /ingest`**.  
- Stores logs in a local file/DB.  
- Provides query API at **`GET /logs`** with filtering, sorting, and pagination.  
- Exposes metrics at **`/metrics`**.  

---

## 🚀 Running the Project

### 1. Clone the repository
```bash
git clone <your_repo_url>
cd centralized-logging
```

### 2. Start all services using Docker Compose
```bash
docker-compose -f deploy/docker-compose.yml --env-file .env up -d
```

This will start:
- `client-linux` (log generator)
- `client-windows` (log generator)
- `log-collector`
- `log-server`

All services communicate inside the same Docker network.

---

## 📡 API Endpoints

### Central Logging Service

#### 1. Ingest Logs
```
POST /ingest
Content-Type: application/json
```
Example request:
```json
{
  "timestamp": "2025-07-29T12:35:24Z",
  "event.category": "login.audit",
  "username": "root",
  "hostname": "aiops9242",
  "severity": "INFO",
  "raw.message": "<86> aiops9242 sudo: pam_unix(sudo:session): session opened for user root(uid=0)",
  "is.blacklisted": false
}
```

#### 2. Query Logs
```
GET /logs
```

Supported query parameters:
- `service` → e.g., `?service=linux_login`  
- `level` → e.g., `?level=error`  
- `username` → e.g., `?username=root`  
- `is.blacklisted` → e.g., `?is.blacklisted=true`  
- `limit` → e.g., `?limit=10`  
- `sort` → e.g., `?sort=timestamp` 

Example:
```bash
curl "http://localhost:8080/logs?username=root&is.blacklisted=true&limit=5&sort=timestamp"
```

#### 3. Metrics
```
GET /metrics
```
Example:
```bash
curl "curl --location 'http://localhost:8080/logs?hostname=linux-prod-1'"
```

Example response:
```json
{
    "by_category": {
        "login.audit": 2880
    },
    "by_severity": {
        "80": 373,
        "81": 344,
        "82": 356,
        "83": 370,
        "84": 351,
        "85": 333,
        "86": 351,
        "87": 402
    },
    "total_logs": 2880
}
```

---

## 🧪 Testing
Run unit tests:
```bash
go test ./...
```

---

## 📂 Project Structure
```
.
├── deploy/
│   └── docker-compose.yml
├── services/
│   ├── client-linux/
│   ├── client-windows/
│   ├── log-collector/
│   └── log-server/
├── pkg/
│   ├── models/
│   └── utils/
└── README.md
```

---

## ✨ Key Features
- Realistic Linux/Windows log simulation  
- TCP-based log forwarding  
- Structured parsing & enrichment  
- Centralized storage with query API  
- Metrics for monitoring  

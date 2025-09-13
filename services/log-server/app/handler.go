package app

import (
	"centralized-logging/pkg/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Handler struct {
	service *LogService
	router  *mux.Router
}

func NewHandler(service *LogService) *Handler {
	h := &Handler{
		service: service,
		router:  mux.NewRouter(),
	}

	h.setupRoutes()
	return h
}

func (h *Handler) setupRoutes() {
	h.router.HandleFunc("/ingest", h.ingestLog).Methods("POST")
	h.router.HandleFunc("/logs", h.queryLogs).Methods("GET")
	h.router.HandleFunc("/metrics", h.getMetrics).Methods("GET")
	h.router.HandleFunc("/health", h.healthCheck).Methods("GET")
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.router.ServeHTTP(w, r)
}

func (h *Handler) ingestLog(w http.ResponseWriter, r *http.Request) {
	var logReq models.LogIngestRequest
	if err := json.NewDecoder(r.Body).Decode(&logReq); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	if err := h.service.IngestLog(logReq); err != nil {
		http.Error(w, fmt.Sprintf("Failed to ingest log: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *Handler) queryLogs(w http.ResponseWriter, r *http.Request) {
	queryParams := models.QueryParams{}

	// Parse query parameters
	if service := r.URL.Query().Get("service"); service != "" {
		queryParams.Service = service
	}

	if level := r.URL.Query().Get("level"); level != "" {
		queryParams.Level = level
	}

	if username := r.URL.Query().Get("username"); username != "" {
		queryParams.Username = username
	}

	if blacklisted := r.URL.Query().Get("is.blacklisted"); blacklisted != "" {
		queryParams.IsBlacklisted = blacklisted == "true"
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			queryParams.Limit = limit
		}
	}

	if sort := r.URL.Query().Get("sort"); sort != "" {
		queryParams.Sort = sort
	}

	logs, err := h.service.QueryLogs(queryParams)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query logs: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

func (h *Handler) getMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.service.GetMetrics()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get metrics: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (h *Handler) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

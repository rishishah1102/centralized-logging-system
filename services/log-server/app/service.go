package app

import (
	"centralized-logging/pkg/models"
)

type LogService struct {
	storage Storage
}

func NewLogService(storage Storage) *LogService {
	return &LogService{
		storage: storage,
	}
}

func (s *LogService) IngestLog(log models.LogIngestRequest) error {
	return s.storage.InsertLog(log)
}

func (s *LogService) QueryLogs(params models.QueryParams) ([]models.Log, error) {
	return s.storage.QueryLogs(params)
}

func (s *LogService) GetMetrics() (map[string]interface{}, error) {
	return s.storage.GetMetrics()
}

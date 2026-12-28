package analyzer

import (
	"time"

	"smartcleaner/backend/domain/file"
)

// Rules defines configurable thresholds for file analysis.
type Rules struct {
	MinLargeFileBytes    int64 `json:"minLargeFileBytes"`
	OldFileThresholdDays int   `json:"oldFileThresholdDays"`
}

// DefaultRules returns safe default analysis thresholds (100 MB, 180 days).
func DefaultRules() Rules {
	return Rules{
		MinLargeFileBytes:    100 * 1024 * 1024,
		OldFileThresholdDays: 180,
	}
}

// Service classifies and filters scanned files using configurable rules.
type Service struct {
	fileRepo file.Repository
}

func NewService(fileRepo file.Repository) *Service {
	return &Service{fileRepo: fileRepo}
}

func (s *Service) FindLargeFiles(scanID int64, minSizeBytes int64, limit int) ([]file.FileEntry, error) {
	if minSizeBytes <= 0 {
		minSizeBytes = DefaultRules().MinLargeFileBytes
	}
	return s.fileRepo.FindLargeFiles(scanID, minSizeBytes, limit)
}

func (s *Service) FindOldFiles(scanID int64, thresholdDays int, limit int) ([]file.FileEntry, error) {
	if thresholdDays <= 0 {
		thresholdDays = DefaultRules().OldFileThresholdDays
	}
	cutoff := time.Now().AddDate(0, 0, -thresholdDays)
	return s.fileRepo.FindOldFiles(scanID, cutoff, limit)
}

package analyzer

import (
	"path/filepath"
	"strings"
	"time"

	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/infrastructure/windows"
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

func isStandaloneExecutableOutsideDownloads(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".msi", ".bat", ".cmd", ".ps1", ".vbs", ".com", ".appx", ".msix":
		return !windows.IsDownloadOrTempPath(path)
	default:
		return false
	}
}

func (s *Service) FindLargeFiles(scanID int64, minSizeBytes int64, limit int) ([]file.FileEntry, error) {
	if minSizeBytes <= 0 {
		minSizeBytes = DefaultRules().MinLargeFileBytes
	}
	if limit <= 0 {
		limit = 100
	}
	entries, err := s.fileRepo.FindLargeFiles(scanID, minSizeBytes, limit)
	if err != nil {
		return nil, err
	}
	protected := windows.AllProtectedPaths()
	var filtered []file.FileEntry
	for _, f := range entries {
		if windows.IsProtectedFile(f.Path, protected) || isStandaloneExecutableOutsideDownloads(f.Path) {
			continue
		}
		filtered = append(filtered, f)
		if len(filtered) >= limit {
			break
		}
	}
	return filtered, nil
}

func (s *Service) FindOldFiles(scanID int64, thresholdDays int, limit int) ([]file.FileEntry, error) {
	if thresholdDays <= 0 {
		thresholdDays = DefaultRules().OldFileThresholdDays
	}
	if limit <= 0 {
		limit = 100
	}
	cutoff := time.Now().AddDate(0, 0, -thresholdDays)
	entries, err := s.fileRepo.FindOldFiles(scanID, cutoff, limit)
	if err != nil {
		return nil, err
	}
	protected := windows.AllProtectedPaths()
	var filtered []file.FileEntry
	for _, f := range entries {
		// Skip bogus/epoch timestamps (e.g. 1970-01-01, 1979-12-31, 1980-01-01) written by installers/apps.
		if f.ModifiedAt.IsZero() || f.ModifiedAt.Year() < 2000 {
			continue
		}
		if windows.IsProtectedFile(f.Path, protected) || isStandaloneExecutableOutsideDownloads(f.Path) {
			continue
		}
		filtered = append(filtered, f)
		if len(filtered) >= limit {
			break
		}
	}
	return filtered, nil
}

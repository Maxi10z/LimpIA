package scan

import (
	"context"
	"time"

	"smartcleaner/backend/domain/file"
)

// Status represents the lifecycle state of a scan session.
type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusCancelled Status = "cancelled"
	StatusFailed    Status = "failed"
)

// Options configures a storage scan request.
type Options struct {
	RootPaths            []string `json:"rootPaths"`
	ExcludePaths         []string `json:"excludePaths"`
	FollowSymlinks       bool     `json:"followSymlinks"` // Must default to false for safety.
	ComputeDuplicates    bool     `json:"computeDuplicates"`
	MinLargeFileBytes    int64    `json:"minLargeFileBytes"`
	OldFileThresholdDays int      `json:"oldFileThresholdDays"`
}

// Progress reports real-time progress during a scan.
type Progress struct {
	ScanID            int64   `json:"scanId"`
	Status            Status  `json:"status"`
	CurrentPath       string  `json:"currentPath"`
	FilesScanned      int64   `json:"filesScanned"`
	DirsScanned       int64   `json:"dirsScanned"`
	InaccessibleCount int64   `json:"inaccessibleCount"`
	BytesScanned      int64   `json:"bytesScanned"`
	PercentEstimate   float64 `json:"percentEstimate"`
	ElapsedMs         int64   `json:"elapsedMs"`
}

// History records a completed, cancelled, or failed scan session.
type History struct {
	ID                int64      `json:"id"`
	Status            Status     `json:"status"`
	RootPaths         []string   `json:"rootPaths"`
	StartedAt         time.Time  `json:"startedAt"`
	CompletedAt       *time.Time `json:"completedAt,omitempty"`
	FilesFound        int64      `json:"filesFound"`
	DirsScanned       int64      `json:"dirsScanned"`
	InaccessibleCount int64      `json:"inaccessibleCount"`
	TotalBytes        int64      `json:"totalBytes"`
	DuplicatesFound   int64      `json:"duplicatesFound"`
	RecoverableBytes  int64      `json:"recoverableBytes"`
	ErrorMessage      string     `json:"errorMessage,omitempty"`
}

// Repository defines persistence operations for scan history.
type Repository interface {
	Create(h *History) (int64, error)
	Update(h *History) error
	GetByID(id int64) (*History, error)
	ListRecent(limit int) ([]History, error)
	GetLatest() (*History, error)
}

// Walker traverses storage locations and emits file metadata without modifying files.
type Walker interface {
	Walk(
		ctx context.Context,
		scanID int64,
		opts Options,
		onProgress func(Progress),
		onFile func(file.FileEntry),
	) (Progress, error)
}

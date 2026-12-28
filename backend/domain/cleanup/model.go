package cleanup

import "time"

// Action defines how a cleanup operation handles target files.
type Action string

const (
	ActionQuarantine Action = "quarantine"
	ActionRecycleBin Action = "recycle_bin"
	ActionPermanent  Action = "permanent"
)

// Status represents the outcome of a cleanup operation.
type Status string

const (
	StatusPreview   Status = "preview"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusRestored  Status = "restored"
)

// Request specifies files proposed for cleanup. Execution always requires Authorized == true.
type Request struct {
	ScanID     int64    `json:"scanId"`
	Paths      []string `json:"paths"`
	Action     Action   `json:"action"`
	Authorized bool     `json:"authorized"`
}

// PreviewItem describes a file evaluated before cleanup.
type PreviewItem struct {
	Path      string `json:"path"`
	SizeBytes int64  `json:"sizeBytes"`
	Allowed   bool   `json:"allowed"`
	Reason    string `json:"reason,omitempty"`
}

// Preview summarises what a cleanup operation would affect.
type Preview struct {
	Items            []PreviewItem `json:"items"`
	TotalBytes       int64         `json:"totalBytes"`
	BlockedCount     int           `json:"blockedCount"`
	RequiresApproval bool          `json:"requiresApproval"`
}

// History records an executed or restored cleanup operation.
type History struct {
	ID            int64     `json:"id"`
	ScanID        int64     `json:"scanId,omitempty"`
	Action        Action    `json:"action"`
	Status        Status    `json:"status"`
	FileCount     int       `json:"fileCount"`
	BytesAffected int64     `json:"bytesAffected"`
	TargetPaths   []string  `json:"targetPaths"`
	QuarantineDir string    `json:"quarantineDir,omitempty"`
	ErrorMessage  string    `json:"errorMessage,omitempty"`
	ExecutedAt    time.Time `json:"executedAt"`
}

// ProtectedDirectory defines a directory excluded from destructive operations.
type ProtectedDirectory struct {
	ID        int64     `json:"id"`
	Path      string    `json:"path"`
	Reason    string    `json:"reason"`
	IsSystem  bool      `json:"isSystem"`
	CreatedAt time.Time `json:"createdAt"`
}

// UserSettings stores application preferences persisted in SQLite.
type UserSettings struct {
	ID                   int64     `json:"id"`
	Theme                string    `json:"theme"`
	MinLargeFileBytes    int64     `json:"minLargeFileBytes"`
	OldFileThresholdDays int       `json:"oldFileThresholdDays"`
	DefaultAction        Action    `json:"defaultAction"`
	QuarantinePath       string    `json:"quarantinePath"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

// Repository defines persistence for cleanup history, protected directories, and settings.
type Repository interface {
	RecordCleanup(h *History) (int64, error)
	ListCleanupHistory(limit int) ([]History, error)
	ListProtectedDirs() ([]ProtectedDirectory, error)
	AddProtectedDir(dir *ProtectedDirectory) error
	GetSettings() (*UserSettings, error)
	SaveSettings(s *UserSettings) error
}

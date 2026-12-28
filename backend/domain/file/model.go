package file

import "time"

// Category classifies a file for analysis and UI presentation.
type Category string

const (
	CategoryDocument   Category = "document"
	CategoryImage      Category = "image"
	CategoryVideo      Category = "video"
	CategoryAudio      Category = "audio"
	CategoryArchive    Category = "archive"
	CategoryInstaller  Category = "installer"
	CategoryTemporary  Category = "temporary"
	CategoryCache      Category = "cache"
	CategoryExecutable Category = "executable"
	CategoryCode       Category = "code"
	CategoryOther      Category = "other"
)

// FileEntry holds metadata about a scanned file. File contents are never stored.
type FileEntry struct {
	ID             int64     `json:"id"`
	ScanID         int64     `json:"scanId"`
	Name           string    `json:"name"`
	Path           string    `json:"path"`
	Extension      string    `json:"extension"`
	SizeBytes      int64     `json:"sizeBytes"`
	CreatedAt      time.Time `json:"createdAt"`
	ModifiedAt     time.Time `json:"modifiedAt"`
	AccessedAt     time.Time `json:"accessedAt,omitempty"`
	IsDir          bool      `json:"isDir"`
	IsInaccessible bool      `json:"isInaccessible"`
	IsSymlink      bool      `json:"isSymlink"`
	SHA256         string    `json:"sha256,omitempty"`
	Category       Category  `json:"category"`
	RecordedAt     time.Time `json:"recordedAt"`
}

// EmptyFolder represents an empty directory detected during analysis.
type EmptyFolder struct {
	Path       string    `json:"path"`
	ModifiedAt time.Time `json:"modifiedAt"`
}

// Repository defines persistence operations for scanned file metadata.
type Repository interface {
	SaveBatch(files []FileEntry) error
	ListByScan(scanID int64, limit, offset int) ([]FileEntry, error)
	FindLargeFiles(scanID int64, minSizeBytes int64, limit int) ([]FileEntry, error)
	FindOldFiles(scanID int64, olderThan time.Time, limit int) ([]FileEntry, error)
}

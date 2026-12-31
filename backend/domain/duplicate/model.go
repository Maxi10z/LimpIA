package duplicate

import "time"

// Group represents a set of files sharing identical content (same size + SHA-256).
type Group struct {
	ID               int64     `json:"id"`
	ScanID           int64     `json:"scanId"`
	SHA256           string    `json:"sha256"`
	SizeBytes        int64     `json:"sizeBytes"`
	FileCount        int       `json:"fileCount"`
	RecoverableBytes int64     `json:"recoverableBytes"`
	FilePaths        []string  `json:"filePaths"`
	CreatedAt        time.Time `json:"createdAt"`
}

// Repository defines persistence operations for duplicate groups.
type Repository interface {
	SaveGroups(groups []Group) error
	ListByScan(scanID int64) ([]Group, error)
}

// Hasher computes cryptographic digests for file contents.
type Hasher interface {
	SHA256File(path string) (string, error)
}

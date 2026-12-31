package analyzer

import (
	"testing"
	"time"

	"smartcleaner/backend/domain/file"
)

type stubFileRepo struct {
	lastMinSize int64
	lastCutoff  time.Time
	lastLimit   int
}

func (s *stubFileRepo) SaveBatch(_ []file.FileEntry) error                     { return nil }
func (s *stubFileRepo) ListByScan(_ int64, _, _ int) ([]file.FileEntry, error) { return nil, nil }
func (s *stubFileRepo) FindLargeFiles(_ int64, minSizeBytes int64, limit int) ([]file.FileEntry, error) {
	s.lastMinSize = minSizeBytes
	s.lastLimit = limit
	return nil, nil
}
func (s *stubFileRepo) FindOldFiles(_ int64, olderThan time.Time, limit int) ([]file.FileEntry, error) {
	s.lastCutoff = olderThan
	s.lastLimit = limit
	return nil, nil
}
func (s *stubFileRepo) GetCategoryBreakdown(_ int64) ([]file.CategoryStat, error) {
	return nil, nil
}

func TestAnalyzerUsesDefaultsWhenZero(t *testing.T) {
	repo := &stubFileRepo{}
	svc := NewService(repo, nil)

	if _, err := svc.FindLargeFiles(1, 0, 50); err != nil {
		t.Fatalf("FindLargeFiles error: %v", err)
	}
	if repo.lastMinSize != DefaultRules().MinLargeFileBytes {
		t.Fatalf("expected default min size %d, got %d", DefaultRules().MinLargeFileBytes, repo.lastMinSize)
	}
	if repo.lastLimit != 50 {
		t.Fatalf("expected limit 50, got %d", repo.lastLimit)
	}

	if _, err := svc.FindOldFiles(1, 0, 25); err != nil {
		t.Fatalf("FindOldFiles error: %v", err)
	}
	if repo.lastCutoff.IsZero() {
		t.Fatalf("expected non-zero cutoff time")
	}
	if repo.lastLimit != 25 {
		t.Fatalf("expected limit 25, got %d", repo.lastLimit)
	}
}

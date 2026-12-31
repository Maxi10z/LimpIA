package duplicate_detector

import (
	"os"
	"path/filepath"
	"testing"

	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/infrastructure/hashing"
)

func TestDetectDuplicates(t *testing.T) {
	tmp := t.TempDir()

	contentA := []byte("identical-content-for-duplicate-test")
	contentB := []byte("unique-content-for-different-file-xyz")

	file1 := filepath.Join(tmp, "copy1.txt")
	file2 := filepath.Join(tmp, "copy2.txt")
	file3 := filepath.Join(tmp, "unique.txt")

	for p, data := range map[string][]byte{
		file1: contentA,
		file2: contentA,
		file3: contentB,
	} {
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	entries := []file.FileEntry{
		{Path: file1, SizeBytes: int64(len(contentA))},
		{Path: file2, SizeBytes: int64(len(contentA))},
		{Path: file3, SizeBytes: int64(len(contentB))},
	}

	svc := NewService(hashing.NewSHA256Hasher(), nil, nil)
	groups, err := svc.Detect(1, entries)
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 duplicate group, got %d", len(groups))
	}
	if groups[0].FileCount != 2 {
		t.Fatalf("expected 2 files in group, got %d", groups[0].FileCount)
	}
	if groups[0].RecoverableBytes != int64(len(contentA)) {
		t.Fatalf("expected recoverable %d, got %d", len(contentA), groups[0].RecoverableBytes)
	}
}

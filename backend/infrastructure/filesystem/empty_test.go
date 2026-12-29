package filesystem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindEmptyFolders(t *testing.T) {
	tmp := t.TempDir()
	emptyDir := filepath.Join(tmp, "empty")
	nonEmptyDir := filepath.Join(tmp, "nonempty")

	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatalf("mkdir empty: %v", err)
	}
	if err := os.MkdirAll(nonEmptyDir, 0o755); err != nil {
		t.Fatalf("mkdir nonempty: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nonEmptyDir, "file.txt"), []byte("x"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	got := FindEmptyFolders([]string{tmp}, nil)
	if len(got) != 1 || got[0].Path != emptyDir {
		t.Fatalf("expected only %s, got %+v", emptyDir, got)
	}
}

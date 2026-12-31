package cleanup_manager

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"smartcleaner/backend/domain/cleanup"
	"smartcleaner/backend/infrastructure/windows"
	"smartcleaner/backend/shared"
)

type stubRecycleBin struct {
	moved []string
}

func (s *stubRecycleBin) MoveBatch(paths []string) error {
	for _, p := range paths {
		if err := os.Remove(p); err != nil {
			return err
		}
		s.moved = append(s.moved, p)
	}
	return nil
}

func (s *stubRecycleBin) Move(path string) error {
	return s.MoveBatch([]string{path})
}

func TestExecuteRequiresAuthorization(t *testing.T) {
	svc := NewService(nil, windows.NewProtectionAdapter(), &stubRecycleBin{})
	_, err := svc.Execute(cleanup.Request{
		Paths:      []string{"some/file.txt"},
		Action:     cleanup.ActionRecycleBin,
		Authorized: false,
	})
	if !errors.Is(err, shared.ErrUnauthorizedOp) {
		t.Fatalf("expected ErrUnauthorizedOp, got %v", err)
	}
}

func TestBuildPreviewBlocksProtectedAndMissingPaths(t *testing.T) {
	tmp := t.TempDir()
	validFile := filepath.Join(tmp, "temp.txt")
	if err := os.WriteFile(validFile, []byte("hello"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	svc := NewService(nil, windows.NewProtectionAdapter(), &stubRecycleBin{})
	preview, err := svc.BuildPreview(cleanup.Request{
		Paths:  []string{validFile, `C:\Windows\System32\kernel32.dll`, filepath.Join(tmp, "missing.txt")},
		Action: cleanup.ActionRecycleBin,
	})
	if err != nil {
		t.Fatalf("BuildPreview error: %v", err)
	}
	if !preview.RequiresApproval {
		t.Fatalf("expected RequiresApproval to be true")
	}
	if preview.BlockedCount != 2 {
		t.Fatalf("expected 2 blocked items, got %d", preview.BlockedCount)
	}
}

func TestExecuteMovesToRecycleBinAndSkipsProtected(t *testing.T) {
	tmp := t.TempDir()
	srcFile := filepath.Join(tmp, "sample.tmp")
	if err := os.WriteFile(srcFile, []byte("trash-me"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	bin := &stubRecycleBin{}
	svc := NewService(nil, windows.NewProtectionAdapter(), bin)
	res, err := svc.Execute(cleanup.Request{
		Paths:      []string{srcFile, `C:\Windows\System32\kernel32.dll`},
		Action:     cleanup.ActionRecycleBin,
		Authorized: true,
	})
	if err != nil {
		t.Fatalf("Execute recycle bin failed: %v", err)
	}
	if res.FileCount != 1 {
		t.Fatalf("expected 1 moved file, got %d", res.FileCount)
	}
	if _, err := os.Stat(srcFile); !os.IsNotExist(err) {
		t.Fatalf("expected original file to be moved away")
	}
}

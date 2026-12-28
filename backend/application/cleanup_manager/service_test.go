package cleanup_manager

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"smartcleaner/backend/domain/cleanup"
	"smartcleaner/backend/shared"
)

func TestExecuteRequiresAuthorization(t *testing.T) {
	svc := NewService(nil)
	_, err := svc.Execute(cleanup.Request{
		Paths:      []string{"some/file.txt"},
		Action:     cleanup.ActionQuarantine,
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

	svc := NewService(nil)
	preview, err := svc.BuildPreview(cleanup.Request{
		Paths:  []string{validFile, `C:\Windows\System32\kernel32.dll`, filepath.Join(tmp, "missing.txt")},
		Action: cleanup.ActionQuarantine,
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

func TestQuarantineAndRestore(t *testing.T) {
	tmp := t.TempDir()
	srcFile := filepath.Join(tmp, "sample.tmp")
	content := []byte("quarantine-me")
	if err := os.WriteFile(srcFile, content, 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	svc := NewService(nil)
	history, err := svc.Execute(cleanup.Request{
		Paths:      []string{srcFile},
		Action:     cleanup.ActionQuarantine,
		Authorized: true,
	})
	if err != nil {
		t.Fatalf("Execute quarantine failed: %v", err)
	}
	if history.FileCount != 1 {
		t.Fatalf("expected 1 moved file, got %d", history.FileCount)
	}
	if _, err := os.Stat(srcFile); !os.IsNotExist(err) {
		t.Fatalf("expected original file to be moved away")
	}

	restored, err := svc.Restore(*history)
	if err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if restored != 1 {
		t.Fatalf("expected 1 restored file, got %d", restored)
	}
	got, err := os.ReadFile(srcFile)
	if err != nil || string(got) != string(content) {
		t.Fatalf("restored content mismatch: %v %q", err, string(got))
	}
}

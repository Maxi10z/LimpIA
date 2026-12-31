package scanner

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"smartcleaner/backend/application/duplicate_detector"
	"smartcleaner/backend/domain/scan"
	"smartcleaner/backend/infrastructure/database"
	"smartcleaner/backend/infrastructure/filesystem"
	"smartcleaner/backend/infrastructure/hashing"
	"smartcleaner/backend/infrastructure/windows"
)

func TestScannerDetectsDuplicatesAndUpdatesHistory(t *testing.T) {
	tmp := t.TempDir()
	db, err := database.Open(filepath.Join(tmp, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	scanDir := filepath.Join(tmp, "scan")
	if err := os.MkdirAll(scanDir, 0o755); err != nil {
		t.Fatalf("mkdir scan: %v", err)
	}
	content := []byte("duplicate-scanner-payload")
	if err := os.WriteFile(filepath.Join(scanDir, "a.txt"), content, 0o600); err != nil {
		t.Fatalf("write a.txt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(scanDir, "b.txt"), content, 0o600); err != nil {
		t.Fatalf("write b.txt: %v", err)
	}

	scanRepo := database.NewScanRepository(db)
	fileRepo := database.NewFileRepository(db)
	dupRepo := database.NewDuplicateRepository(db)
	safety := windows.NewProtectionAdapter()
	walker := filesystem.NewWalker()
	dupSvc := duplicate_detector.NewService(hashing.NewSHA256Hasher(), dupRepo, safety)
	svc := NewService(walker, walker, walker, safety, scanRepo, fileRepo, dupSvc, slog.Default())

	done := make(chan scan.Progress, 1)
	scanID, err := svc.Start(scan.Options{
		RootPaths:         []string{scanDir},
		ComputeDuplicates: true,
	}, func(p scan.Progress) {
		if p.Status == scan.StatusCompleted || p.Status == scan.StatusFailed || p.Status == scan.StatusCancelled {
			select {
			case done <- p:
			default:
			}
		}
	})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	select {
	case p := <-done:
		if p.Status != scan.StatusCompleted {
			t.Fatalf("expected completed, got %s", p.Status)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for scan completion")
	}

	var history *scan.History
	var lastStatus scan.Status
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		h, err := scanRepo.GetByID(scanID)
		if err != nil {
			t.Fatalf("GetByID failed: %v", err)
		}
		lastStatus = h.Status
		if h.Status == scan.StatusCompleted {
			history = h
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if history == nil {
		t.Fatalf("timed out waiting for scan history to reach completed status (lastStatus=%q)", lastStatus)
	}
	if history.DuplicatesFound != 1 {
		t.Fatalf("expected 1 duplicate, got %d", history.DuplicatesFound)
	}
	if history.RecoverableBytes != int64(len(content)) {
		t.Fatalf("expected recoverable %d, got %d", len(content), history.RecoverableBytes)
	}
}

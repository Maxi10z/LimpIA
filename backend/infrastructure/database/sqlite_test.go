package database

import (
	"testing"
	"time"

	"smartcleaner/backend/domain/scan"
)

func TestOpenAndMigrateInMemory(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
	}
	defer db.Close()

	scanRepo := NewScanRepository(db)
	id, err := scanRepo.Create(&scan.History{
		Status:    scan.StatusRunning,
		RootPaths: []string{`C:\Users\Demo`},
		StartedAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("Create scan history failed: %v", err)
	}

	got, err := scanRepo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if got.Status != scan.StatusRunning {
		t.Fatalf("expected status running, got %s", got.Status)
	}

	cleanupRepo := NewCleanupRepository(db)
	settings, err := cleanupRepo.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}
	if settings.Theme != "dark" {
		t.Fatalf("expected default theme dark, got %s", settings.Theme)
	}
}

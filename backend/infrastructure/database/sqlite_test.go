package database

import (
	"testing"
	"time"

	"smartcleaner/backend/domain/file"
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

	fileRepo := NewFileRepository(db)
	err = fileRepo.SaveBatch([]file.FileEntry{
		{
			ScanID:     id,
			Name:       "epoch.bin",
			Path:       `D:\epoch.bin`,
			SizeBytes:  1024,
			ModifiedAt: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC),
			Category:   file.CategoryOther,
		},
		{
			ScanID:     id,
			Name:       "old.zip",
			Path:       `D:\old.zip`,
			SizeBytes:  2048,
			ModifiedAt: time.Date(2020, 6, 1, 0, 0, 0, 0, time.UTC),
			Category:   file.CategoryArchive,
		},
	})
	if err != nil {
		t.Fatalf("SaveBatch failed: %v", err)
	}

	oldFiles, err := fileRepo.FindOldFiles(id, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 1)
	if err != nil {
		t.Fatalf("FindOldFiles failed: %v", err)
	}
	if len(oldFiles) != 1 || oldFiles[0].Name != "old.zip" {
		t.Fatalf("expected epoch file to be excluded before LIMIT, got %+v", oldFiles)
	}

	breakdown, err := fileRepo.GetCategoryBreakdown(id)
	if err != nil {
		t.Fatalf("GetCategoryBreakdown failed: %v", err)
	}
	if len(breakdown) != 2 {
		t.Fatalf("expected 2 category stats, got %d", len(breakdown))
	}
}

package recommender

import (
	"testing"
	"time"

	"smartcleaner/backend/domain/duplicate"
	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/domain/recommendation"
	"smartcleaner/backend/infrastructure/windows"
)

func TestGenerateRecommendations(t *testing.T) {
	svc := NewService()
	files := []file.FileEntry{
		{
			Name:       "setup.msi",
			Path:       `C:\Users\Demo\Downloads\setup.msi`,
			Extension:  ".msi",
			SizeBytes:  50 * 1024 * 1024,
			Category:   file.CategoryInstaller,
			ModifiedAt: time.Now(),
		},
		{
			Name:       "movie_4k.mp4",
			Path:       `D:\Videos\movie_4k.mp4`,
			Extension:  ".mp4",
			SizeBytes:  800 * 1024 * 1024,
			Category:   file.CategoryVideo,
			ModifiedAt: time.Now(),
		},
		{
			Name:       "dump.tmp",
			Path:       `C:\Temp\dump.tmp`,
			Extension:  ".tmp",
			SizeBytes:  10 * 1024 * 1024,
			Category:   file.CategoryTemporary,
			ModifiedAt: time.Now(),
		},
	}
	dups := []duplicate.Group{
		{
			SHA256:           "abc",
			FileCount:        2,
			RecoverableBytes: 100 * 1024 * 1024,
			FilePaths:        []string{`D:\a.zip`, `D:\b.zip`},
		},
	}
	apps := []windows.InstalledApp{
		{
			DisplayName:     "Big Game",
			InstallLocation: `C:\Games\BigGame`,
			EstimatedSizeKB: 20 * 1024 * 1024, // 20 GB
		},
	}

	items := svc.Generate(files, dups, apps)
	if len(items) != 5 {
		t.Fatalf("expected 5 recommendations, got %d", len(items))
	}
	if items[0].Kind != recommendation.KindUnusedApp {
		t.Fatalf("expected largest item (app) first, got %s", items[0].Kind)
	}
}

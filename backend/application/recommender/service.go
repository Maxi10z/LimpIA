package recommender

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"smartcleaner/backend/domain/duplicate"
	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/domain/recommendation"
	"smartcleaner/backend/infrastructure/windows"
)

const (
	DefaultLargeVideoBytes = 500 * 1024 * 1024 // 500 MB
	DefaultInstallerBytes  = 20 * 1024 * 1024  // 20 MB
	DefaultOldLargeBytes   = 100 * 1024 * 1024 // 100 MB
	DefaultOldDays         = 180
)

// Service generates safe, read-only cleanup recommendations from scan data and installed apps.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

// Generate builds a prioritized list of recommendations sorted by potential space saved.
func (s *Service) Generate(
	files []file.FileEntry,
	dups []duplicate.Group,
	apps []windows.InstalledApp,
) []recommendation.Item {
	var items []recommendation.Item
	cutoff := time.Now().AddDate(0, 0, -DefaultOldDays)

	for _, f := range files {
		if f.IsDir || f.IsInaccessible || f.SizeBytes <= 0 || windows.IsProtectedExtension(f.Path) {
			continue
		}
		ext := strings.ToLower(f.Extension)
		lowerPath := strings.ToLower(f.Path)

		switch {
		case f.Category == file.CategoryTemporary || f.Category == file.CategoryCache:
			items = append(items, recommendation.Item{
				ID:        fmt.Sprintf("tmp:%s", f.Path),
				Kind:      recommendation.KindTemporary,
				Title:     f.Name,
				Path:      f.Path,
				SizeBytes: f.SizeBytes,
				Risk:      recommendation.RiskLow,
				Reason:    "Archivo temporal o caché que suele poder eliminarse de forma segura.",
				Category:  "Temporales",
			})
		case (f.Category == file.CategoryInstaller || ext == ".iso") &&
			(strings.Contains(lowerPath, "downloads") || strings.Contains(lowerPath, "descargas") || f.SizeBytes >= DefaultInstallerBytes):
			items = append(items, recommendation.Item{
				ID:        fmt.Sprintf("inst:%s", f.Path),
				Kind:      recommendation.KindInstaller,
				Title:     f.Name,
				Path:      f.Path,
				SizeBytes: f.SizeBytes,
				Risk:      recommendation.RiskLow,
				Reason:    "Instalador o imagen ISO que probablemente ya no necesitas tras instalar.",
				Category:  "Instaladores",
			})
		case f.Category == file.CategoryVideo && f.SizeBytes >= DefaultLargeVideoBytes:
			items = append(items, recommendation.Item{
				ID:        fmt.Sprintf("vid:%s", f.Path),
				Kind:      recommendation.KindLargeVideo,
				Title:     f.Name,
				Path:      f.Path,
				SizeBytes: f.SizeBytes,
				Risk:      recommendation.RiskMedium,
				Reason:    "Video muy pesado (≥ 500 MB); revisa si deseas archivarlo o moverlo.",
				Category:  "Videos pesados",
			})
		case f.SizeBytes >= DefaultOldLargeBytes && !f.ModifiedAt.IsZero() && f.ModifiedAt.Before(cutoff):
			items = append(items, recommendation.Item{
				ID:        fmt.Sprintf("old:%s", f.Path),
				Kind:      recommendation.KindOldLargeFile,
				Title:     f.Name,
				Path:      f.Path,
				SizeBytes: f.SizeBytes,
				Risk:      recommendation.RiskMedium,
				Reason:    fmt.Sprintf("Archivo grande sin cambios en más de %d días.", DefaultOldDays),
				Category:  "Archivos antiguos grandes",
			})
		}
	}

	for _, g := range dups {
		if g.RecoverableBytes <= 0 || len(g.FilePaths) < 2 {
			continue
		}
		items = append(items, recommendation.Item{
			ID:        fmt.Sprintf("dup:%s", g.SHA256),
			Kind:      recommendation.KindDuplicate,
			Title:     filepath.Base(g.FilePaths[0]),
			Path:      g.FilePaths[0],
			SizeBytes: g.RecoverableBytes,
			Risk:      recommendation.RiskLow,
			Reason:    fmt.Sprintf("%d copias idénticas verificadas con SHA-256.", g.FileCount),
			Category:  "Duplicados",
		})
	}

	for _, app := range apps {
		sizeBytes := app.EstimatedSizeKB * 1024
		if sizeBytes < 500*1024*1024 { // Only suggest large apps/games >= 500 MB
			continue
		}
		items = append(items, recommendation.Item{
			ID:        fmt.Sprintf("app:%s", app.DisplayName),
			Kind:      recommendation.KindUnusedApp,
			Title:     app.DisplayName,
			Path:      app.InstallLocation,
			SizeBytes: sizeBytes,
			Risk:      recommendation.RiskHigh,
			Reason:    "Aplicación o juego pesado; desinstala desde Configuración de Windows si no lo usas.",
			Category:  "Apps / Juegos pesados",
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].SizeBytes > items[j].SizeBytes
	})
	return items
}

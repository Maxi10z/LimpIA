package cleanup_manager

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"smartcleaner/backend/domain/cleanup"
	"smartcleaner/backend/infrastructure/windows"
	"smartcleaner/backend/shared"
)

// Service manages safe cleanup previews, quarantine moves, and restores.
type Service struct {
	repo cleanup.Repository
}

func NewService(repo cleanup.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) protectedDirs() []string {
	protected := windows.CriticalSystemPaths()
	if s.repo != nil {
		if userDirs, err := s.repo.ListProtectedDirs(); err == nil {
			for _, d := range userDirs {
				protected = append(protected, d.Path)
			}
		}
	}
	return protected
}

func (s *Service) quarantineRoot() string {
	if s.repo != nil {
		if settings, err := s.repo.GetSettings(); err == nil && settings.QuarantinePath != "" {
			return settings.QuarantinePath
		}
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	return filepath.Join(configDir, "SmartCleaner", "quarantine")
}

// BuildPreview evaluates target paths against protection rules and file accessibility.
func (s *Service) BuildPreview(req cleanup.Request) (*cleanup.Preview, error) {
	protectedDirs := s.protectedDirs()
	preview := &cleanup.Preview{
		RequiresApproval: true,
	}

	for _, p := range req.Paths {
		if windows.IsProtectedPath(p, protectedDirs) {
			preview.BlockedCount++
			preview.Items = append(preview.Items, cleanup.PreviewItem{
				Path:    p,
				Allowed: false,
				Reason:  shared.ErrProtectedPath.Error(),
			})
			continue
		}

		info, err := os.Lstat(p)
		if err != nil {
			preview.BlockedCount++
			preview.Items = append(preview.Items, cleanup.PreviewItem{
				Path:    p,
				Allowed: false,
				Reason:  shared.ErrInaccessiblePath.Error(),
			})
			continue
		}

		preview.TotalBytes += info.Size()
		preview.Items = append(preview.Items, cleanup.PreviewItem{
			Path:      p,
			SizeBytes: info.Size(),
			Allowed:   true,
		})
	}

	return preview, nil
}

// Execute enforces explicit authorization and supports quarantine or Windows Recycle Bin.
// Permanent deletion remains intentionally disabled for safety.
func (s *Service) Execute(req cleanup.Request) (*cleanup.History, error) {
	if !req.Authorized {
		return nil, shared.ErrUnauthorizedOp
	}

	if req.Action != cleanup.ActionQuarantine && req.Action != cleanup.ActionRecycleBin {
		return nil, shared.ErrNotImplemented
	}

	protectedDirs := s.protectedDirs()
	var qDir string
	if req.Action == cleanup.ActionQuarantine {
		qDir = filepath.Join(s.quarantineRoot(), time.Now().UTC().Format("20060102T150405Z"))
		if err := os.MkdirAll(qDir, 0o700); err != nil {
			return nil, fmt.Errorf("create quarantine directory: %w", err)
		}
	}

	var movedPaths []string
	var bytesMoved int64

	if req.Action == cleanup.ActionRecycleBin {
		var validPaths []string
		sizeByPath := make(map[string]int64)
		for _, p := range req.Paths {
			if windows.IsProtectedPath(p, protectedDirs) {
				continue
			}
			info, err := os.Lstat(p)
			if err != nil || info.IsDir() {
				continue
			}
			validPaths = append(validPaths, p)
			sizeByPath[p] = info.Size()
		}
		if len(validPaths) > 0 {
			if err := windows.MoveToRecycleBinBatch(validPaths); err == nil {
				for _, p := range validPaths {
					if _, statErr := os.Lstat(p); os.IsNotExist(statErr) {
						movedPaths = append(movedPaths, p)
						bytesMoved += sizeByPath[p]
					}
				}
			} else {
				// Fallback: try files individually via native SHFileOperationW (still silent, no PowerShell).
				for _, p := range validPaths {
					if err := windows.MoveToRecycleBin(p); err == nil {
						movedPaths = append(movedPaths, p)
						bytesMoved += sizeByPath[p]
					}
				}
			}
		}
	} else {
		for _, p := range req.Paths {
			if windows.IsProtectedPath(p, protectedDirs) {
				continue
			}
			info, err := os.Lstat(p)
			if err != nil || info.IsDir() {
				continue
			}
			dst := filepath.Join(qDir, filepath.Base(p))
			if err := os.Rename(p, dst); err != nil {
				continue
			}
			movedPaths = append(movedPaths, p)
			bytesMoved += info.Size()
		}
	}

	history := &cleanup.History{
		ScanID:        req.ScanID,
		Action:        req.Action,
		Status:        cleanup.StatusCompleted,
		FileCount:     len(movedPaths),
		BytesAffected: bytesMoved,
		TargetPaths:   movedPaths,
		QuarantineDir: qDir,
		ExecutedAt:    time.Now().UTC(),
	}

	if s.repo != nil {
		if id, err := s.repo.RecordCleanup(history); err == nil {
			history.ID = id
		}
	}

	return history, nil
}

// Restore moves quarantined files back to their original paths when the target does not already exist.
func (s *Service) Restore(history cleanup.History) (int, error) {
	if history.QuarantineDir == "" || len(history.TargetPaths) == 0 {
		return 0, shared.ErrInvalidArgument
	}

	restored := 0
	for _, origPath := range history.TargetPaths {
		src := filepath.Join(history.QuarantineDir, filepath.Base(origPath))
		if _, err := os.Stat(src); err != nil {
			continue
		}
		if _, err := os.Stat(origPath); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(origPath), 0o755); err != nil {
			continue
		}
		if err := os.Rename(src, origPath); err != nil {
			continue
		}
		restored++
	}
	return restored, nil
}

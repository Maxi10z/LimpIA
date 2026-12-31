package cleanup_manager

import (
	"os"
	"time"

	"smartcleaner/backend/domain/cleanup"
	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/shared"
)

// Service manages safe cleanup previews and moving allowed files to the Windows Recycle Bin.
type Service struct {
	repo       cleanup.Repository
	safety     file.SafetyChecker
	recycleBin cleanup.RecycleBin
}

func NewService(repo cleanup.Repository, safety file.SafetyChecker, recycleBin cleanup.RecycleBin) *Service {
	return &Service{
		repo:       repo,
		safety:     safety,
		recycleBin: recycleBin,
	}
}

func (s *Service) protectedDirs() []string {
	var protected []string
	if s.safety != nil {
		protected = s.safety.AllProtectedPaths()
	}
	if s.repo != nil {
		if userDirs, err := s.repo.ListProtectedDirs(); err == nil {
			for _, d := range userDirs {
				protected = append(protected, d.Path)
			}
		}
	}
	return protected
}

func (s *Service) isProtected(path string, protectedDirs []string) bool {
	if s.safety == nil {
		return false
	}
	return s.safety.IsProtectedFile(path, protectedDirs)
}

// BuildPreview evaluates target paths against protection rules and file accessibility.
func (s *Service) BuildPreview(req cleanup.Request) (*cleanup.Preview, error) {
	protectedDirs := s.protectedDirs()
	preview := &cleanup.Preview{
		RequiresApproval: true,
	}

	for _, p := range req.Paths {
		if s.isProtected(p, protectedDirs) {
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

// Execute enforces explicit authorization and moves allowed files to the OS Recycle Bin.
// Permanent deletion remains intentionally disabled for safety.
func (s *Service) Execute(req cleanup.Request) (*cleanup.Result, error) {
	if !req.Authorized {
		return nil, shared.ErrUnauthorizedOp
	}

	if req.Action != "" && req.Action != cleanup.ActionRecycleBin {
		return nil, shared.ErrNotImplemented
	}

	if s.recycleBin == nil {
		return nil, shared.ErrNotImplemented
	}

	protectedDirs := s.protectedDirs()
	var validPaths []string
	sizeByPath := make(map[string]int64)
	for _, p := range req.Paths {
		if s.isProtected(p, protectedDirs) {
			continue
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
		validPaths = append(validPaths, p)
		sizeByPath[p] = info.Size()
	}

	var movedPaths []string
	var bytesMoved int64

	if len(validPaths) > 0 {
		if err := s.recycleBin.MoveBatch(validPaths); err == nil {
			for _, p := range validPaths {
				if _, statErr := os.Lstat(p); os.IsNotExist(statErr) {
					movedPaths = append(movedPaths, p)
					bytesMoved += sizeByPath[p]
				}
			}
		} else {
			for _, p := range validPaths {
				if err := s.recycleBin.Move(p); err == nil {
					movedPaths = append(movedPaths, p)
					bytesMoved += sizeByPath[p]
				}
			}
		}
	}

	return &cleanup.Result{
		ScanID:        req.ScanID,
		Action:        cleanup.ActionRecycleBin,
		Status:        cleanup.StatusCompleted,
		FileCount:     len(movedPaths),
		BytesAffected: bytesMoved,
		TargetPaths:   movedPaths,
		ExecutedAt:    time.Now().UTC(),
	}, nil
}

func (s *Service) GetSettings() (*cleanup.UserSettings, error) {
	return s.repo.GetSettings()
}

func (s *Service) SaveSettings(settings *cleanup.UserSettings) error {
	return s.repo.SaveSettings(settings)
}

func (s *Service) ListProtectedDirs() ([]cleanup.ProtectedDirectory, error) {
	return s.repo.ListProtectedDirs()
}

package filesystem

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/domain/scan"
	"smartcleaner/backend/infrastructure/windows"
)

// Walker traverses directories safely without modifying or deleting any file.
type Walker struct{}

func NewWalker() *Walker {
	return &Walker{}
}

// Walk traverses rootPaths, respecting context cancellation and protected exclusions.
// It never follows symlinks outside authorized locations and never deletes files.
func (w *Walker) Walk(
	ctx context.Context,
	scanID int64,
	opts scan.Options,
	onProgress func(scan.Progress),
	onFile func(file.FileEntry),
) (scan.Progress, error) {
	start := time.Now()
	progress := scan.Progress{
		ScanID: scanID,
		Status: scan.StatusRunning,
	}

	excluded := append(windows.CriticalSystemPaths(), opts.ExcludePaths...)

	for _, root := range opts.RootPaths {
		if len(root) == 2 && root[1] == ':' {
			root = root + string(os.PathSeparator)
		}
		if ctx.Err() != nil {
			progress.Status = scan.StatusCancelled
			progress.ElapsedMs = time.Since(start).Milliseconds()
			return progress, ctx.Err()
		}

		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			if walkErr != nil {
				progress.InaccessibleCount++
				if onFile != nil {
					onFile(file.FileEntry{
						ScanID:         scanID,
						Name:           filepath.Base(path),
						Path:           path,
						IsInaccessible: true,
						Category:       file.CategoryOther,
						RecordedAt:     time.Now(),
					})
				}
				return nil
			}

			if windows.IsProtectedPath(path, excluded) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.IsDir() && (windows.IsProtectedExtension(path) || windows.IsProtectedFileName(path) || windows.IsAppDataInternalPath(path)) {
				return nil
			}

			isSymlink := d.Type()&os.ModeSymlink != 0
			if isSymlink && !opts.FollowSymlinks {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}

			info, statErr := d.Info()
			if statErr != nil {
				progress.InaccessibleCount++
				return nil
			}

			progress.CurrentPath = path
			if d.IsDir() {
				progress.DirsScanned++
			} else {
				progress.FilesScanned++
				progress.BytesScanned += info.Size()
			}

			if onFile != nil {
				onFile(file.FileEntry{
					ScanID:     scanID,
					Name:       d.Name(),
					Path:       path,
					Extension:  strings.ToLower(filepath.Ext(d.Name())),
					SizeBytes:  info.Size(),
					ModifiedAt: info.ModTime(),
					IsDir:      d.IsDir(),
					IsSymlink:  isSymlink,
					Category:   classifyFile(d.Name(), path),
					RecordedAt: time.Now(),
				})
			}

			if onProgress != nil && (progress.FilesScanned+progress.DirsScanned)%200 == 0 {
				progress.ElapsedMs = time.Since(start).Milliseconds()
				onProgress(progress)
			}

			return nil
		})

		if err != nil {
			if ctx.Err() != nil {
				progress.Status = scan.StatusCancelled
				progress.ElapsedMs = time.Since(start).Milliseconds()
				return progress, ctx.Err()
			}
			progress.Status = scan.StatusFailed
			progress.ElapsedMs = time.Since(start).Milliseconds()
			return progress, err
		}
	}

	progress.Status = scan.StatusCompleted
	progress.PercentEstimate = 100
	progress.ElapsedMs = time.Since(start).Milliseconds()
	if onProgress != nil {
		onProgress(progress)
	}
	return progress, nil
}

func classifyFile(name, fullPath string) file.Category {
	if windows.IsProtectedExtension(name) {
		return file.CategoryExecutable
	}
	lowerPath := strings.ToLower(filepath.Clean(fullPath))
	switch {
	case strings.Contains(lowerPath, `\windows\temp\`) ||
		strings.Contains(lowerPath, `\appdata\local\temp\`) ||
		strings.Contains(lowerPath, `\crashdumps\`) ||
		strings.HasSuffix(lowerPath, `\windows\temp`) ||
		strings.HasSuffix(lowerPath, `\appdata\local\temp`):
		return file.CategoryTemporary
	case strings.Contains(lowerPath, `\windows\prefetch\`) ||
		strings.Contains(lowerPath, `\softwaredistribution\download\`) ||
		strings.Contains(lowerPath, `\inetcache\`) ||
		strings.HasSuffix(lowerPath, `\windows\prefetch`) ||
		strings.HasSuffix(lowerPath, `\softwaredistribution\download`):
		return file.CategoryCache
	}
	return classifyByExtension(name)
}

func classifyByExtension(name string) file.Category {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt", ".md":
		return file.CategoryDocument
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".ico":
		return file.CategoryImage
	case ".mp4", ".mkv", ".avi", ".mov", ".wmv", ".webm":
		return file.CategoryVideo
	case ".mp3", ".wav", ".flac", ".aac", ".ogg", ".m4a":
		return file.CategoryAudio
	case ".zip", ".rar", ".7z", ".tar", ".gz":
		return file.CategoryArchive
	case ".msi", ".dmg", ".pkg", ".deb":
		return file.CategoryInstaller
	case ".tmp", ".temp", ".bak", ".old", ".dmp", ".log":
		return file.CategoryTemporary
	case ".cache", ".pf":
		return file.CategoryCache
	case ".exe", ".dll", ".sys":
		return file.CategoryExecutable
	case ".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".rs", ".java", ".cs", ".cpp", ".json", ".yaml", ".yml":
		return file.CategoryCode
	default:
		return file.CategoryOther
	}
}

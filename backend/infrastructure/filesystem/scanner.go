package filesystem

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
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

	excluded := append(windows.AllProtectedPaths(), opts.ExcludePaths...)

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

			if d.IsDir() {
				if windows.IsProtectedDirForWalk(path, excluded) {
					return filepath.SkipDir
				}
			} else if windows.IsProtectedFile(path, excluded) {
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
					Category:   windows.ClassifyFile(d.Name(), path),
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

// FindEmptyFolders implements file.EmptyFolderScanner via the filesystem adapter.
func (w *Walker) FindEmptyFolders(rootPaths, excludePaths []string) []file.EmptyFolder {
	return FindEmptyFolders(rootPaths, excludePaths)
}

// ScanTempFiles implements file.TempFileScanner by reading known Windows temp roots safely.
func (w *Walker) ScanTempFiles(roots []string, limit int) []file.FileEntry {
	var results []file.FileEntry
	seen := make(map[string]bool)

	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() {
				return nil
			}
			if windows.IsProtectedExtension(path) ||
				windows.IsProtectedFileName(path) ||
				windows.IsProtectedDotOrToolDir(path, false) {
				return nil
			}
			key := strings.ToLower(filepath.Clean(path))
			if seen[key] {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			seen[key] = true
			results = append(results, file.FileEntry{
				Name:       d.Name(),
				Path:       path,
				Extension:  strings.ToLower(filepath.Ext(d.Name())),
				SizeBytes:  info.Size(),
				ModifiedAt: info.ModTime(),
				Category:   windows.ClassifyFile(d.Name(), path),
				RecordedAt: time.Now(),
			})
			return nil
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].SizeBytes > results[j].SizeBytes
	})
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results
}

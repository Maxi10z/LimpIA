package filesystem

import (
	"os"
	"path/filepath"

	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/infrastructure/windows"
)

// FindEmptyFolders returns directories under rootPaths that contain no entries.
// Protected system paths and excludePaths are skipped. Never modifies any directory.
func FindEmptyFolders(rootPaths, excludePaths []string) []file.EmptyFolder {
	excluded := append(windows.CriticalSystemPaths(), excludePaths...)
	var empty []file.EmptyFolder

	for _, root := range rootPaths {
		if len(root) == 2 && root[1] == ':' {
			root = root + string(os.PathSeparator)
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return nil
			}
			if windows.IsProtectedPath(path, excluded) {
				return filepath.SkipDir
			}
			entries, readErr := os.ReadDir(path)
			if readErr != nil {
				return nil
			}
			if len(entries) == 0 && path != root {
				info, statErr := d.Info()
				if statErr == nil {
					empty = append(empty, file.EmptyFolder{
						Path:       path,
						ModifiedAt: info.ModTime(),
					})
				}
			}
			return nil
		})
	}

	return empty
}

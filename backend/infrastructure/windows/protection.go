package windows

import (
	"os"
	"path/filepath"
	"strings"
)

// CriticalSystemPaths returns default Windows directories that must never be deleted or modified.
func CriticalSystemPaths() []string {
	systemDrive := os.Getenv("SystemDrive")
	if systemDrive == "" {
		systemDrive = "C:"
	}
	paths := []string{
		filepath.Join(systemDrive, `\`, "Windows"),
		filepath.Join(systemDrive, `\`, "Program Files"),
		filepath.Join(systemDrive, `\`, "Program Files (x86)"),
		filepath.Join(systemDrive, `\`, "ProgramData"),
		filepath.Join(systemDrive, `\`, "System Volume Information"),
		filepath.Join(systemDrive, `\`, "$Recycle.Bin"),
		filepath.Join(systemDrive, `\`, "Recovery"),
		filepath.Join(systemDrive, `\`, "Boot"),
	}
	return paths
}

// IsProtectedPath checks whether targetPath is equal to or inside any protected directory.
func IsProtectedPath(targetPath string, protectedDirs []string) bool {
	cleanedTarget := strings.ToLower(filepath.Clean(targetPath))
	for _, dir := range protectedDirs {
		if dir == "" {
			continue
		}
		cleanedDir := strings.ToLower(filepath.Clean(dir))
		if cleanedTarget == cleanedDir {
			return true
		}
		if strings.HasPrefix(cleanedTarget, cleanedDir+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

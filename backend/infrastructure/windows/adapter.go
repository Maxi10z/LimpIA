package windows

import "smartcleaner/backend/domain/file"

// ProtectionAdapter adapts Windows path/extension protection rules to domain ports.
type ProtectionAdapter struct{}

func NewProtectionAdapter() *ProtectionAdapter {
	return &ProtectionAdapter{}
}

func (a *ProtectionAdapter) AllProtectedPaths() []string {
	return AllProtectedPaths()
}

func (a *ProtectionAdapter) IsProtectedFile(targetPath string, protectedDirs []string) bool {
	return IsProtectedFile(targetPath, protectedDirs)
}

func (a *ProtectionAdapter) IsProtectedPath(targetPath string, protectedDirs []string) bool {
	return IsProtectedPath(targetPath, protectedDirs)
}

func (a *ProtectionAdapter) IsProtectedDirForWalk(dirPath string, protectedDirs []string) bool {
	return IsProtectedDirForWalk(dirPath, protectedDirs)
}

func (a *ProtectionAdapter) IsAllowedTempPath(targetPath string) bool {
	return IsAllowedTempPath(targetPath)
}

func (a *ProtectionAdapter) IsUserTempPath(targetPath string) bool {
	return IsUserTempPath(targetPath)
}

func (a *ProtectionAdapter) IsDownloadOrTempPath(targetPath string) bool {
	return IsDownloadOrTempPath(targetPath)
}

func (a *ProtectionAdapter) TempLocations() []string {
	return TempLocations()
}

// RecycleBinAdapter adapts OS recycle bin operations to the cleanup.RecycleBin port.
type RecycleBinAdapter struct{}

func NewRecycleBinAdapter() *RecycleBinAdapter {
	return &RecycleBinAdapter{}
}

func (a *RecycleBinAdapter) MoveBatch(paths []string) error {
	return MoveToRecycleBinBatch(paths)
}

func (a *RecycleBinAdapter) Move(path string) error {
	return MoveToRecycleBin(path)
}

var _ file.SafetyChecker = (*ProtectionAdapter)(nil)

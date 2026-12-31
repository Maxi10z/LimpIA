package windows

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"smartcleaner/backend/domain/file"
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
		filepath.Join(systemDrive, `\`, "MSOCache"),
		filepath.Join(systemDrive, `\`, "PerfLogs"),
		filepath.Join(systemDrive, `\`, "Riot Games"),
		filepath.Join(systemDrive, `\`, "XboxGames"),
		filepath.Join(systemDrive, `\`, "SteamLibrary"),
		filepath.Join(systemDrive, `\`, "Epic Games"),
		filepath.Join(systemDrive, `\`, "GOG Games"),
		filepath.Join(systemDrive, `\`, "Battle.net"),
		filepath.Join(systemDrive, `\`, "EA Games"),
		filepath.Join(systemDrive, `\`, "Ubisoft Game Launcher"),
	}
	return paths
}

var (
	installedAppsOnce  sync.Once
	cachedAppLocations []string
)

// InstalledAppPaths returns validated install locations of applications registered
// in Windows Uninstall keys (cached once per process).
func InstalledAppPaths() []string {
	installedAppsOnce.Do(func() {
		apps := ListInstalledApps()
		seen := make(map[string]bool)
		userHome, _ := os.UserHomeDir()
		cleanHome := strings.ToLower(filepath.Clean(userHome))

		for _, app := range apps {
			loc := strings.TrimSpace(strings.Trim(app.InstallLocation, `"`))
			if loc == "" {
				continue
			}
			cleaned := filepath.Clean(loc)
			if !filepath.IsAbs(cleaned) {
				continue
			}
			lower := strings.ToLower(cleaned)
			// Never block drive roots (e.g. C:\), C:\Users, or user's top-level personal folders.
			if len(lower) <= 3 || lower == cleanHome {
				continue
			}
			if cleanHome != "" && (lower == filepath.Join(cleanHome, "desktop") ||
				lower == filepath.Join(cleanHome, "documents") ||
				lower == filepath.Join(cleanHome, "downloads") ||
				lower == filepath.Join(cleanHome, "onedrive")) {
				continue
			}
			if !seen[lower] {
				seen[lower] = true
				cachedAppLocations = append(cachedAppLocations, cleaned)
			}
		}
	})
	return append([]string(nil), cachedAppLocations...)
}

// AllProtectedPaths combines static system/game directories with installed application paths.
func AllProtectedPaths() []string {
	paths := CriticalSystemPaths()
	paths = append(paths, InstalledAppPaths()...)
	return paths
}

// SafeWindowsTempPaths returns well-known Windows temporary and cache directories
// that are safe to scan and clean even though they reside inside protected system roots.
func SafeWindowsTempPaths() []string {
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		systemDrive := os.Getenv("SystemDrive")
		if systemDrive == "" {
			systemDrive = "C:"
		}
		systemRoot = filepath.Join(systemDrive, `\`, "Windows")
	}

	return []string{
		filepath.Join(systemRoot, "Temp"),
		filepath.Join(systemRoot, "Prefetch"),
		filepath.Join(systemRoot, "SoftwareDistribution", "Download"),
	}
}

// TempLocations returns existing temporary and cache folders on the current system,
// including %TEMP%, C:\Windows\Temp, Prefetch, SoftwareDistribution\Download, and CrashDumps.
func TempLocations() []string {
	candidates := []string{os.TempDir()}
	candidates = append(candidates, SafeWindowsTempPaths()...)

	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		candidates = append(candidates,
			filepath.Join(localAppData, "Temp"),
			filepath.Join(localAppData, "CrashDumps"),
			filepath.Join(localAppData, "Microsoft", "Windows", "INetCache"),
		)
	}

	seen := make(map[string]bool)
	var result []string
	for _, c := range candidates {
		if c == "" {
			continue
		}
		cleaned := filepath.Clean(c)
		key := strings.ToLower(cleaned)
		if seen[key] {
			continue
		}
		if info, err := os.Stat(cleaned); err == nil && info.IsDir() {
			seen[key] = true
			result = append(result, cleaned)
		}
	}
	return result
}

// IsAllowedTempPath reports whether targetPath is equal to or inside one of the
// explicitly allowed Windows temporary/cache directories.
func IsAllowedTempPath(targetPath string) bool {
	cleanedTarget := strings.ToLower(filepath.Clean(targetPath))
	for _, dir := range SafeWindowsTempPaths() {
		cleanedDir := strings.ToLower(filepath.Clean(dir))
		if cleanedTarget == cleanedDir || strings.HasPrefix(cleanedTarget, cleanedDir+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

// CriticalFileExtensions lists file extensions that can corrupt Windows or
// installed applications if deleted or moved.
var CriticalFileExtensions = map[string]bool{
	".dll":      true, // Dynamic link libraries
	".sys":      true, // Windows drivers / kernel modules
	".drv":      true, // Legacy/system drivers
	".ocx":      true, // ActiveX controls
	".cpl":      true, // Control Panel applets
	".efi":      true, // UEFI bootloaders
	".mui":      true, // Multilingual user interface resources
	".msc":      true, // Management Console snap-ins
	".scr":      true, // Screensaver executables
	".cat":      true, // Security catalog files
	".inf":      true, // Driver setup information files
	".ini":      true, // Configuration files used by Windows/apps
	".reg":      true, // Registry files
	".manifest": true, // Application/side-by-side manifests
	".config":   true, // Application runtime configs
	".sig":      true, // Digital signatures (e.g. widevinecdm.dll.sig)
	".node":     true, // Native Node/Electron addon binaries
	".pyd":      true, // Python extension modules
	".winmd":    true, // Windows Runtime metadata
	".tlb":      true, // COM type libraries
	".olb":      true, // Object libraries
	".asar":     true, // Electron application bundles
	".pak":      true, // Chromium/app/game resource packs
	".ucas":     true, // Unreal Engine game asset container
	".utoc":     true, // Unreal Engine asset table of contents
	".vpk":      true, // Valve/Source game asset archive
	".rpf":      true, // Rockstar game asset archive
	".bsa":      true, // Bethesda game archive
	".ba2":      true, // Bethesda game archive
}

// CriticalFileNames lists exact filenames (lowercase) that belong to Windows
// or installed applications and must not be suggested for deletion.
var CriticalFileNames = map[string]bool{
	"manifest.json":  true,
	"desktop.ini":    true,
	"ntuser.dat":     true,
	"usrclass.dat":   true,
	"package.json":   true,
	"version.json":   true,
	"checksums.json": true,
	"iconcache.db":   true,
}

// IsProtectedExtension reports whether targetPath has a critical extension
// (such as .dll, .sys, .drv, .sig, etc.) that must never be deleted by cleanup.
func IsProtectedExtension(targetPath string) bool {
	ext := strings.ToLower(filepath.Ext(targetPath))
	return CriticalFileExtensions[ext]
}

// IsProtectedFileName reports whether targetPath has a critical exact filename
// (such as manifest.json or desktop.ini) used by Windows or installed apps.
func IsProtectedFileName(targetPath string) bool {
	name := strings.ToLower(filepath.Base(targetPath))
	return CriticalFileNames[name]
}

// ProtectedToolDirNames lists directory names (lowercase) belonging to dev tools,
// package managers, and version control that must never be cleaned automatically.
var ProtectedToolDirNames = map[string]bool{
	"node_modules": true,
	"__pycache__":  true,
	"venv":         true,
}

// IsProtectedDotOrToolDir reports whether targetPath is (when isDir=true) or resides
// inside (when isDir=false) a hidden dot-directory (like .git, .gemini, .docker,
// .gradle, .vscode, .ssh) or a protected dev/tool directory like node_modules.
func IsProtectedDotOrToolDir(targetPath string, isDir bool) bool {
	cleaned := filepath.Clean(targetPath)
	checkPath := cleaned
	if !isDir {
		checkPath = filepath.Dir(cleaned)
	}
	parts := strings.Split(checkPath, string(os.PathSeparator))
	for _, seg := range parts {
		if seg == "" || seg == "." || seg == ".." {
			continue
		}
		// Skip drive letter (e.g. "C:")
		if len(seg) == 2 && seg[1] == ':' {
			continue
		}
		lower := strings.ToLower(seg)
		if strings.HasPrefix(lower, ".") || ProtectedToolDirNames[lower] {
			return true
		}
	}
	return false
}

// IsAppDataInternalPath reports whether targetPath is inside a user AppData
// directory (Local, Roaming, LocalLow) excluding explicitly safe temp/cache folders.
func IsAppDataInternalPath(targetPath string) bool {
	cleaned := strings.ToLower(filepath.Clean(targetPath))
	if strings.Contains(cleaned, `\appdata\local\temp`) ||
		strings.Contains(cleaned, `\appdata\local\crashdumps`) ||
		strings.Contains(cleaned, `\appdata\local\microsoft\windows\inetcache`) {
		return false
	}
	return strings.Contains(cleaned, `\appdata\local\`) ||
		strings.Contains(cleaned, `\appdata\roaming\`) ||
		strings.Contains(cleaned, `\appdata\locallow\`)
}

// IsProtectedDirForWalk reports whether a directory should be skipped completely
// during filesystem traversal (Scan / FindEmptyFolders).
// It allows descending into AppData and AppData\Local only to reach Temp, CrashDumps,
// and INetCache, while skipping all other AppData app folders, dot-folders, and system roots.
func IsProtectedDirForWalk(dirPath string, protectedDirs []string) bool {
	if IsAllowedTempPath(dirPath) {
		return false
	}
	if IsProtectedDotOrToolDir(dirPath, true) {
		return true
	}
	cleaned := strings.ToLower(filepath.Clean(dirPath))
	if strings.HasSuffix(cleaned, `\appdata\roaming`) ||
		strings.HasSuffix(cleaned, `\appdata\locallow`) ||
		strings.Contains(cleaned, `\appdata\roaming\`) ||
		strings.Contains(cleaned, `\appdata\locallow\`) {
		return true
	}
	if idx := strings.Index(cleaned, `\appdata\local\`); idx >= 0 {
		rel := cleaned[idx+len(`\appdata\local\`):]
		allowed := rel == "temp" || strings.HasPrefix(rel, `temp\`) ||
			rel == "crashdumps" || strings.HasPrefix(rel, `crashdumps\`) ||
			rel == "microsoft" || rel == `microsoft\windows` ||
			rel == `microsoft\windows\inetcache` || strings.HasPrefix(rel, `microsoft\windows\inetcache\`)
		if !allowed {
			return true
		}
	}
	return IsProtectedPath(dirPath, protectedDirs)
}

// IsDownloadOrTempPath reports whether targetPath lives inside a Downloads or Temp directory.
func IsDownloadOrTempPath(targetPath string) bool {
	lower := strings.ToLower(filepath.Clean(targetPath))
	return strings.Contains(lower, `\downloads\`) ||
		strings.Contains(lower, `\descargas\`) ||
		strings.Contains(lower, `\temp\`) ||
		strings.Contains(lower, `\inetcache\`)
}

// IsUserTempPath reports whether targetPath belongs to %TEMP%, CrashDumps, or INetCache.
func IsUserTempPath(targetPath string) bool {
	lowerPath := strings.ToLower(filepath.Clean(targetPath))
	if strings.Contains(lowerPath, `\appdata\local\temp`) ||
		strings.Contains(lowerPath, `\crashdumps`) ||
		strings.Contains(lowerPath, `\inetcache`) {
		return true
	}
	if tmp := os.TempDir(); tmp != "" {
		cleaned := strings.ToLower(filepath.Clean(tmp))
		return lowerPath == cleaned || strings.HasPrefix(lowerPath, cleaned+string(os.PathSeparator))
	}
	return false
}

// ClassifyFile assigns a domain Category using shared path and extension rules.
func ClassifyFile(name, fullPath string) file.Category {
	if IsProtectedExtension(name) {
		return file.CategoryExecutable
	}
	lowerPath := strings.ToLower(filepath.Clean(fullPath))
	switch {
	case strings.Contains(lowerPath, `\windows\prefetch\`) ||
		strings.Contains(lowerPath, `\softwaredistribution\download\`) ||
		strings.Contains(lowerPath, `\inetcache\`) ||
		strings.HasSuffix(lowerPath, `\windows\prefetch`) ||
		strings.HasSuffix(lowerPath, `\softwaredistribution\download`) ||
		strings.ToLower(filepath.Ext(name)) == ".pf":
		return file.CategoryCache
	case strings.Contains(lowerPath, `\windows\temp\`) ||
		strings.Contains(lowerPath, `\appdata\local\temp\`) ||
		strings.Contains(lowerPath, `\crashdumps\`) ||
		strings.HasSuffix(lowerPath, `\windows\temp`) ||
		strings.HasSuffix(lowerPath, `\appdata\local\temp`):
		return file.CategoryTemporary
	}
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
	case ".cache":
		return file.CategoryCache
	case ".exe", ".dll", ".sys":
		return file.CategoryExecutable
	case ".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".rs", ".java", ".cs", ".cpp", ".json", ".yaml", ".yml":
		return file.CategoryCode
	default:
		return file.CategoryOther
	}
}

// IsProtectedFile reports whether targetPath should be blocked from cleanup
// because it has a critical extension, critical filename, resides in internal
// AppData, resides in a dot/tool folder, or resides in a protected directory.
func IsProtectedFile(targetPath string, protectedDirs []string) bool {
	if IsProtectedExtension(targetPath) ||
		IsProtectedFileName(targetPath) ||
		IsAppDataInternalPath(targetPath) ||
		IsProtectedDotOrToolDir(targetPath, false) {
		return true
	}
	return IsProtectedPath(targetPath, protectedDirs)
}

// IsProtectedPath checks whether targetPath is equal to or inside any protected directory.
// Explicitly allowed Windows temporary/cache folders (Temp, Prefetch, SoftwareDistribution\Download)
// are exempted so they can be scanned and cleaned safely.
func IsProtectedPath(targetPath string, protectedDirs []string) bool {
	if IsAllowedTempPath(targetPath) {
		return false
	}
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

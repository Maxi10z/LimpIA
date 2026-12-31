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
		filepath.Join(systemDrive, `\`, "Riot Games"),
		filepath.Join(systemDrive, `\`, "XboxGames"),
		filepath.Join(systemDrive, `\`, "SteamLibrary"),
		filepath.Join(systemDrive, `\`, "Epic Games"),
		filepath.Join(systemDrive, `\`, "GOG Games"),
		filepath.Join(systemDrive, `\`, "Battle.net"),
		filepath.Join(systemDrive, `\`, "EA Games"),
	}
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

// IsProtectedFile reports whether targetPath should be blocked from cleanup
// because it has a critical extension, critical filename, resides in internal
// AppData, or resides in a protected system directory.
func IsProtectedFile(targetPath string, protectedDirs []string) bool {
	if IsProtectedExtension(targetPath) || IsProtectedFileName(targetPath) || IsAppDataInternalPath(targetPath) {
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

package desktop

import (
	"context"
	"io/fs"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"smartcleaner/backend/application/analyzer"
	"smartcleaner/backend/application/assistant"
	"smartcleaner/backend/application/cleanup_manager"
	"smartcleaner/backend/application/duplicate_detector"
	"smartcleaner/backend/application/recommender"
	"smartcleaner/backend/application/scanner"
	"smartcleaner/backend/application/system_info"
	"smartcleaner/backend/domain/cleanup"
	"smartcleaner/backend/domain/duplicate"
	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/domain/recommendation"
	"smartcleaner/backend/domain/scan"
	"smartcleaner/backend/infrastructure/database"
	"smartcleaner/backend/infrastructure/filesystem"
	"smartcleaner/backend/infrastructure/windows"
)

// SmartCleanerService is the Wails v3 bound service exposed to the React frontend.
// All filesystem access goes strictly through this backend boundary.
type SmartCleanerService struct {
	app         *application.App
	logger      *slog.Logger
	scannerSvc  *scanner.Service
	analyzerSvc *analyzer.Service
	dupSvc      *duplicate_detector.Service
	cleanupSvc  *cleanup_manager.Service
	sysInfoSvc  *system_info.Service
	scanRepo    *database.ScanRepository
	fileRepo    *database.FileRepository
	dupRepo     *database.DuplicateRepository
	cleanupRepo *database.CleanupRepository
}

func NewSmartCleanerService(
	logger *slog.Logger,
	scannerSvc *scanner.Service,
	analyzerSvc *analyzer.Service,
	dupSvc *duplicate_detector.Service,
	cleanupSvc *cleanup_manager.Service,
	sysInfoSvc *system_info.Service,
	scanRepo *database.ScanRepository,
	fileRepo *database.FileRepository,
	dupRepo *database.DuplicateRepository,
	cleanupRepo *database.CleanupRepository,
) *SmartCleanerService {
	return &SmartCleanerService{
		logger:      logger,
		scannerSvc:  scannerSvc,
		analyzerSvc: analyzerSvc,
		dupSvc:      dupSvc,
		cleanupSvc:  cleanupSvc,
		sysInfoSvc:  sysInfoSvc,
		scanRepo:    scanRepo,
		fileRepo:    fileRepo,
		dupRepo:     dupRepo,
		cleanupRepo: cleanupRepo,
	}
}

// AttachApp links the Wails application instance so events can be emitted safely.
func (s *SmartCleanerService) AttachApp(app *application.App) {
	s.app = app
}

// StartScan initiates an asynchronous read-only storage scan and emits scan:progress events.
func (s *SmartCleanerService) StartScan(opts scan.Options) (int64, error) {
	s.logger.Info("starting scan", "roots", opts.RootPaths)
	return s.scannerSvc.Start(opts, func(p scan.Progress) {
		if s.app != nil {
			s.app.Event.Emit("scan:progress", p)
		}
	})
}

// CancelScan requests graceful cancellation of the currently running scan.
func (s *SmartCleanerService) CancelScan() error {
	s.logger.Info("cancelling scan")
	return s.scannerSvc.Cancel()
}

// GetScanProgress returns the latest known progress of the current scan.
func (s *SmartCleanerService) GetScanProgress() scan.Progress {
	return s.scannerSvc.GetProgress()
}

// GetScanHistory returns recent scan sessions from SQLite.
func (s *SmartCleanerService) GetScanHistory(limit int) ([]scan.History, error) {
	return s.scanRepo.ListRecent(limit)
}

// GetScanFiles returns paginated file metadata for a given scan.
func (s *SmartCleanerService) GetScanFiles(scanID int64, limit, offset int) ([]file.FileEntry, error) {
	return s.fileRepo.ListByScan(scanID, limit, offset)
}

// FindLargeFiles returns files exceeding minSizeBytes for a scan.
func (s *SmartCleanerService) FindLargeFiles(scanID int64, minSizeBytes int64, limit int) ([]file.FileEntry, error) {
	return s.analyzerSvc.FindLargeFiles(scanID, minSizeBytes, limit)
}

// FindOldFiles returns files older than thresholdDays for a scan.
func (s *SmartCleanerService) FindOldFiles(scanID int64, thresholdDays int, limit int) ([]file.FileEntry, error) {
	return s.analyzerSvc.FindOldFiles(scanID, thresholdDays, limit)
}

// GetDuplicates returns detected duplicate groups for a scan, filtering out protected paths.
func (s *SmartCleanerService) GetDuplicates(scanID int64) ([]duplicate.Group, error) {
	groups, err := s.dupRepo.ListByScan(scanID)
	if err != nil {
		return nil, err
	}
	protected := windows.AllProtectedPaths()
	var filtered []duplicate.Group
	for _, g := range groups {
		var safePaths []string
		for _, p := range g.FilePaths {
			if !windows.IsProtectedFile(p, protected) {
				safePaths = append(safePaths, p)
			}
		}
		if len(safePaths) < 2 {
			continue
		}
		g.FilePaths = safePaths
		g.FileCount = len(safePaths)
		g.RecoverableBytes = g.SizeBytes * int64(len(safePaths)-1)
		filtered = append(filtered, g)
	}
	return filtered, nil
}

// FindEmptyFolders scans rootPaths for empty directories without modifying anything.
func (s *SmartCleanerService) FindEmptyFolders(rootPaths []string) []file.EmptyFolder {
	return filesystem.FindEmptyFolders(rootPaths, nil)
}

// GetInstalledApps returns large installed Windows applications and games (read-only).
func (s *SmartCleanerService) GetInstalledApps() []windows.InstalledApp {
	return windows.ListInstalledApps()
}

// GetRecommendations builds prioritized cleanup suggestions from scan data and installed apps.
func (s *SmartCleanerService) GetRecommendations(scanID int64) []recommendation.Item {
	var files []file.FileEntry
	var dups []duplicate.Group
	if scanID > 0 {
		if f, err := s.fileRepo.ListByScan(scanID, 5000, 0); err == nil {
			files = f
		}
		if d, err := s.dupRepo.ListByScan(scanID); err == nil {
			dups = d
		}
	}
	apps := windows.ListInstalledApps()
	return recommender.NewService().Generate(files, dups, apps)
}

// GetSystemInfo returns real-time host and drive capacity information via gopsutil.
func (s *SmartCleanerService) GetSystemInfo() (*system_info.SystemSummary, error) {
	return s.sysInfoSvc.GetSummary()
}

// SelectFolder opens a native OS folder picker dialog and returns the selected path.
func (s *SmartCleanerService) SelectFolder() (string, error) {
	if s.app == nil {
		return "", nil
	}
	return s.app.Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		SetTitle("Seleccionar carpeta para escanear").
		PromptForSingleSelection()
}

// PreviewCleanup validates candidate paths and returns a non-destructive preview.
func (s *SmartCleanerService) PreviewCleanup(req cleanup.Request) (*cleanup.Preview, error) {
	return s.cleanupSvc.BuildPreview(req)
}

// RequestCleanup enforces explicit authorization and safety checks.
func (s *SmartCleanerService) RequestCleanup(req cleanup.Request) (*cleanup.History, error) {
	return s.cleanupSvc.Execute(req)
}

// RestoreCleanup restores quarantined files from a previous cleanup history entry.
func (s *SmartCleanerService) RestoreCleanup(history cleanup.History) (int, error) {
	return s.cleanupSvc.Restore(history)
}

// GetCleanupHistory returns recent cleanup operations.
func (s *SmartCleanerService) GetCleanupHistory(limit int) ([]cleanup.History, error) {
	return s.cleanupRepo.ListCleanupHistory(limit)
}

// GetSettings returns user settings stored in SQLite.
func (s *SmartCleanerService) GetSettings() (*cleanup.UserSettings, error) {
	return s.cleanupRepo.GetSettings()
}

// SaveSettings updates user settings in SQLite.
func (s *SmartCleanerService) SaveSettings(settings cleanup.UserSettings) error {
	return s.cleanupRepo.SaveSettings(&settings)
}

// GetTempLocations returns existing Windows temporary and cache folders (%TEMP%, Temp, Prefetch, etc.).
func (s *SmartCleanerService) GetTempLocations() []string {
	return windows.TempLocations()
}

// ScanTempFiles scans all known Windows temporary and cache folders directly (read-only)
// and returns the discovered files sorted by size descending.
// Pass limit <= 0 to return all discovered files without capping.
func (s *SmartCleanerService) ScanTempFiles(limit int) []file.FileEntry {
	roots := windows.TempLocations()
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
			category := file.CategoryTemporary
			lowerPath := strings.ToLower(path)
			if strings.Contains(lowerPath, `\windows\prefetch`) ||
				strings.Contains(lowerPath, `\softwaredistribution\download`) ||
				strings.Contains(lowerPath, `\inetcache`) ||
				strings.ToLower(filepath.Ext(d.Name())) == ".pf" {
				category = file.CategoryCache
			}
			results = append(results, file.FileEntry{
				Name:       d.Name(),
				Path:       path,
				Extension:  strings.ToLower(filepath.Ext(d.Name())),
				SizeBytes:  info.Size(),
				ModifiedAt: info.ModTime(),
				Category:   category,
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

// AskAboutFile evaluates whether a file path is safe to delete and answers the user's question.
func (s *SmartCleanerService) AskAboutFile(question string, targetPath string) assistant.Reply {
	return assistant.NewService().Ask(question, targetPath, nil)
}

// AskGemini connects to Google Gemini to answer whether files or paths are safe to delete.
func (s *SmartCleanerService) AskGemini(
	apiKey string,
	model string,
	question string,
	targetPath string,
	history []assistant.ChatMessage,
) (assistant.Reply, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	return assistant.NewService().AskGemini(ctx, apiKey, model, question, targetPath, history)
}

// GetProtectedDirectories returns configured protected directories.
func (s *SmartCleanerService) GetProtectedDirectories() ([]cleanup.ProtectedDirectory, error) {
	return s.cleanupRepo.ListProtectedDirs()
}

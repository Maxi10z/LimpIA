package scanner

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"smartcleaner/backend/application/duplicate_detector"
	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/domain/scan"
	"smartcleaner/backend/shared"
)

// Service orchestrates read-only storage scans with cancellation and progress reporting.
type Service struct {
	walker      scan.Walker
	emptyFinder file.EmptyFolderScanner
	tempScanner file.TempFileScanner
	safety      file.SafetyChecker
	scanRepo    scan.Repository
	fileRepo    file.Repository
	dupSvc      *duplicate_detector.Service
	logger      *slog.Logger

	mu         sync.Mutex
	running    bool
	cancelFunc context.CancelFunc
	progress   scan.Progress
}

func NewService(
	walker scan.Walker,
	emptyFinder file.EmptyFolderScanner,
	tempScanner file.TempFileScanner,
	safety file.SafetyChecker,
	scanRepo scan.Repository,
	fileRepo file.Repository,
	dupSvc *duplicate_detector.Service,
	logger *slog.Logger,
) *Service {
	return &Service{
		walker:      walker,
		emptyFinder: emptyFinder,
		tempScanner: tempScanner,
		safety:      safety,
		scanRepo:    scanRepo,
		fileRepo:    fileRepo,
		dupSvc:      dupSvc,
		logger:      logger,
	}
}

func (s *Service) Start(opts scan.Options, emitProgress func(scan.Progress)) (int64, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return 0, shared.ErrScanInProgress
	}

	if len(opts.RootPaths) == 0 {
		s.mu.Unlock()
		return 0, shared.ErrInvalidArgument
	}

	history := &scan.History{
		Status:    scan.StatusRunning,
		RootPaths: opts.RootPaths,
		StartedAt: time.Now(),
	}
	scanID, err := s.scanRepo.Create(history)
	if err != nil {
		s.mu.Unlock()
		return 0, err
	}
	history.ID = scanID

	ctx, cancel := context.WithCancel(context.Background())
	s.running = true
	s.cancelFunc = cancel
	s.progress = scan.Progress{
		ScanID: scanID,
		Status: scan.StatusRunning,
	}
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.running = false
			s.cancelFunc = nil
			s.mu.Unlock()
		}()

		const batchSize = 200
		batch := make([]file.FileEntry, 0, batchSize)
		var allFiles []file.FileEntry

		flush := func() {
			if len(batch) == 0 {
				return
			}
			if err := s.fileRepo.SaveBatch(batch); err != nil {
				s.logger.Error("failed to save scanned file batch", "scanId", scanID, "error", err)
			}
			batch = batch[:0]
		}

		finalProgress, walkErr := s.walker.Walk(
			ctx,
			scanID,
			opts,
			func(p scan.Progress) {
				s.mu.Lock()
				s.progress = p
				s.mu.Unlock()
				if emitProgress != nil {
					emitProgress(p)
				}
			},
			func(entry file.FileEntry) {
				batch = append(batch, entry)
				if opts.ComputeDuplicates && !entry.IsDir && !entry.IsInaccessible {
					allFiles = append(allFiles, entry)
				}
				if len(batch) >= batchSize {
					flush()
				}
			},
		)
		flush()

		if opts.ComputeDuplicates && s.dupSvc != nil && finalProgress.Status == scan.StatusCompleted {
			groups, err := s.dupSvc.Detect(scanID, allFiles)
			if err != nil {
				s.logger.Error("failed to detect duplicates", "scanId", scanID, "error", err)
			} else {
				var dupCount, recoverable int64
				for _, g := range groups {
					dupCount += int64(g.FileCount - 1)
					recoverable += g.RecoverableBytes
				}
				history.DuplicatesFound = dupCount
				history.RecoverableBytes = recoverable
			}
		}

		completed := time.Now()
		history.CompletedAt = &completed
		history.Status = finalProgress.Status
		history.FilesFound = finalProgress.FilesScanned
		history.DirsScanned = finalProgress.DirsScanned
		history.InaccessibleCount = finalProgress.InaccessibleCount
		history.TotalBytes = finalProgress.BytesScanned
		if walkErr != nil && finalProgress.Status != scan.StatusCancelled {
			history.ErrorMessage = walkErr.Error()
		}

		if err := s.scanRepo.Update(history); err != nil {
			s.logger.Error("failed to update scan history", "scanId", scanID, "error", err)
		}

		s.mu.Lock()
		s.progress = finalProgress
		s.mu.Unlock()
		if emitProgress != nil {
			emitProgress(finalProgress)
		}
	}()

	return scanID, nil
}

func (s *Service) Cancel() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running || s.cancelFunc == nil {
		return shared.ErrScanNotRunning
	}
	s.cancelFunc()
	return nil
}

func (s *Service) GetProgress() scan.Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.progress
}

func (s *Service) ListRecent(limit int) ([]scan.History, error) {
	return s.scanRepo.ListRecent(limit)
}

func (s *Service) ListFiles(scanID int64, limit, offset int) ([]file.FileEntry, error) {
	return s.fileRepo.ListByScan(scanID, limit, offset)
}

func (s *Service) FindEmptyFolders(rootPaths []string) []file.EmptyFolder {
	if s.emptyFinder == nil {
		return nil
	}
	return s.emptyFinder.FindEmptyFolders(rootPaths, nil)
}

func (s *Service) GetTempLocations() []string {
	if s.safety == nil {
		return nil
	}
	return s.safety.TempLocations()
}

func (s *Service) ScanTempFiles(limit int) []file.FileEntry {
	if s.tempScanner == nil || s.safety == nil {
		return nil
	}
	return s.tempScanner.ScanTempFiles(s.safety.TempLocations(), limit)
}

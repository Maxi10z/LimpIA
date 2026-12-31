package duplicate_detector

import (
	"smartcleaner/backend/domain/duplicate"
	"smartcleaner/backend/domain/file"
)

// Service identifies duplicate files by grouping by size first, then computing SHA-256.
type Service struct {
	hasher  duplicate.Hasher
	dupRepo duplicate.Repository
	safety  file.SafetyChecker
}

func NewService(hasher duplicate.Hasher, dupRepo duplicate.Repository, safety file.SafetyChecker) *Service {
	return &Service{
		hasher:  hasher,
		dupRepo: dupRepo,
		safety:  safety,
	}
}

// Detect finds duplicate groups within a list of scanned file entries.
func (s *Service) Detect(scanID int64, entries []file.FileEntry) ([]duplicate.Group, error) {
	var protected []string
	if s.safety != nil {
		protected = s.safety.AllProtectedPaths()
	}
	bySize := make(map[int64][]file.FileEntry)
	for _, e := range entries {
		if e.IsDir || e.IsInaccessible || e.SizeBytes == 0 {
			continue
		}
		if s.safety != nil && s.safety.IsProtectedFile(e.Path, protected) {
			continue
		}
		bySize[e.SizeBytes] = append(bySize[e.SizeBytes], e)
	}

	var groups []duplicate.Group
	for size, candidates := range bySize {
		if len(candidates) < 2 {
			continue
		}
		byHash := make(map[string][]string)
		for _, c := range candidates {
			hash, err := s.hasher.SHA256File(c.Path)
			if err != nil {
				continue
			}
			byHash[hash] = append(byHash[hash], c.Path)
		}
		for hash, paths := range byHash {
			if len(paths) < 2 {
				continue
			}
			groups = append(groups, duplicate.Group{
				ScanID:           scanID,
				SHA256:           hash,
				SizeBytes:        size,
				FileCount:        len(paths),
				RecoverableBytes: size * int64(len(paths)-1),
				FilePaths:        paths,
			})
		}
	}

	if s.dupRepo != nil && len(groups) > 0 {
		if err := s.dupRepo.SaveGroups(groups); err != nil {
			return groups, err
		}
	}
	return groups, nil
}

// ListFiltered returns stored duplicate groups for a scan, excluding protected paths.
func (s *Service) ListFiltered(scanID int64) ([]duplicate.Group, error) {
	groups, err := s.dupRepo.ListByScan(scanID)
	if err != nil {
		return nil, err
	}
	if s.safety == nil {
		return groups, nil
	}
	protected := s.safety.AllProtectedPaths()
	var filtered []duplicate.Group
	for _, g := range groups {
		var safePaths []string
		for _, p := range g.FilePaths {
			if !s.safety.IsProtectedFile(p, protected) {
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

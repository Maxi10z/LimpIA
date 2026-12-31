package duplicate_detector

import (
	"smartcleaner/backend/domain/duplicate"
	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/infrastructure/hashing"
	"smartcleaner/backend/infrastructure/windows"
)

// Service identifies duplicate files by grouping by size first, then computing SHA-256.
type Service struct {
	hasher  hashing.Hasher
	dupRepo duplicate.Repository
}

func NewService(hasher hashing.Hasher, dupRepo duplicate.Repository) *Service {
	return &Service{
		hasher:  hasher,
		dupRepo: dupRepo,
	}
}

// Detect finds duplicate groups within a list of scanned file entries.
func (s *Service) Detect(scanID int64, entries []file.FileEntry) ([]duplicate.Group, error) {
	bySize := make(map[int64][]file.FileEntry)
	for _, e := range entries {
		if e.IsDir || e.IsInaccessible || e.SizeBytes == 0 || windows.IsProtectedExtension(e.Path) || windows.IsProtectedFileName(e.Path) || windows.IsAppDataInternalPath(e.Path) {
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

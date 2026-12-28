package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"smartcleaner/backend/domain/cleanup"
	"smartcleaner/backend/domain/duplicate"
	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/domain/scan"
	"smartcleaner/backend/shared"
)

// ScanRepository implements scan.Repository using SQLite.
type ScanRepository struct {
	db *DB
}

func NewScanRepository(db *DB) *ScanRepository {
	return &ScanRepository{db: db}
}

func (r *ScanRepository) Create(h *scan.History) (int64, error) {
	roots, err := json.Marshal(h.RootPaths)
	if err != nil {
		return 0, err
	}
	res, err := r.db.Conn.Exec(`
		INSERT INTO ScanHistory (status, root_paths, started_at)
		VALUES (?, ?, ?)`,
		string(h.Status), string(roots), h.StartedAt.UTC(),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ScanRepository) Update(h *scan.History) error {
	roots, err := json.Marshal(h.RootPaths)
	if err != nil {
		return err
	}
	var completedAt any
	if h.CompletedAt != nil {
		completedAt = h.CompletedAt.UTC()
	}
	_, err = r.db.Conn.Exec(`
		UPDATE ScanHistory
		SET status = ?, root_paths = ?, completed_at = ?, files_found = ?, dirs_scanned = ?,
		    inaccessible_count = ?, total_bytes = ?, duplicates_found = ?, recoverable_bytes = ?, error_message = ?
		WHERE id = ?`,
		string(h.Status), string(roots), completedAt, h.FilesFound, h.DirsScanned,
		h.InaccessibleCount, h.TotalBytes, h.DuplicatesFound, h.RecoverableBytes, h.ErrorMessage, h.ID,
	)
	return err
}

func (r *ScanRepository) GetByID(id int64) (*scan.History, error) {
	row := r.db.Conn.QueryRow(`
		SELECT id, status, root_paths, started_at, completed_at, files_found, dirs_scanned,
		       inaccessible_count, total_bytes, duplicates_found, recoverable_bytes, error_message
		FROM ScanHistory WHERE id = ?`, id)
	return scanHistoryRow(row)
}

func (r *ScanRepository) GetLatest() (*scan.History, error) {
	row := r.db.Conn.QueryRow(`
		SELECT id, status, root_paths, started_at, completed_at, files_found, dirs_scanned,
		       inaccessible_count, total_bytes, duplicates_found, recoverable_bytes, error_message
		FROM ScanHistory ORDER BY started_at DESC LIMIT 1`)
	return scanHistoryRow(row)
}

func (r *ScanRepository) ListRecent(limit int) ([]scan.History, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.db.Conn.Query(`
		SELECT id, status, root_paths, started_at, completed_at, files_found, dirs_scanned,
		       inaccessible_count, total_bytes, duplicates_found, recoverable_bytes, error_message
		FROM ScanHistory ORDER BY started_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []scan.History
	for rows.Next() {
		h, err := scanHistoryRows(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *h)
	}
	return result, rows.Err()
}

func scanHistoryRow(row *sql.Row) (*scan.History, error) {
	var h scan.History
	var status, rootsJSON string
	var completed sql.NullTime
	err := row.Scan(&h.ID, &status, &rootsJSON, &h.StartedAt, &completed, &h.FilesFound, &h.DirsScanned,
		&h.InaccessibleCount, &h.TotalBytes, &h.DuplicatesFound, &h.RecoverableBytes, &h.ErrorMessage)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	h.Status = scan.Status(status)
	_ = json.Unmarshal([]byte(rootsJSON), &h.RootPaths)
	if completed.Valid {
		t := completed.Time
		h.CompletedAt = &t
	}
	return &h, nil
}

func scanHistoryRows(rows *sql.Rows) (*scan.History, error) {
	var h scan.History
	var status, rootsJSON string
	var completed sql.NullTime
	err := rows.Scan(&h.ID, &status, &rootsJSON, &h.StartedAt, &completed, &h.FilesFound, &h.DirsScanned,
		&h.InaccessibleCount, &h.TotalBytes, &h.DuplicatesFound, &h.RecoverableBytes, &h.ErrorMessage)
	if err != nil {
		return nil, err
	}
	h.Status = scan.Status(status)
	_ = json.Unmarshal([]byte(rootsJSON), &h.RootPaths)
	if completed.Valid {
		t := completed.Time
		h.CompletedAt = &t
	}
	return &h, nil
}

// FileRepository implements file.Repository using SQLite.
type FileRepository struct {
	db *DB
}

func NewFileRepository(db *DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) SaveBatch(files []file.FileEntry) error {
	if len(files) == 0 {
		return nil
	}
	tx, err := r.db.Conn.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO ScannedFile
			(scan_id, name, path, extension, size_bytes, created_at, modified_at, accessed_at, is_dir, is_inaccessible, is_symlink, sha256, category, recorded_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, f := range files {
		if _, err := stmt.Exec(
			f.ScanID, f.Name, f.Path, f.Extension, f.SizeBytes,
			f.CreatedAt.UTC(), f.ModifiedAt.UTC(), f.AccessedAt.UTC(),
			boolToInt(f.IsDir), boolToInt(f.IsInaccessible), boolToInt(f.IsSymlink),
			f.SHA256, string(f.Category), time.Now().UTC(),
		); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *FileRepository) ListByScan(scanID int64, limit, offset int) ([]file.FileEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Conn.Query(`
		SELECT id, scan_id, name, path, extension, size_bytes, modified_at, is_dir, is_inaccessible, is_symlink, sha256, category, recorded_at
		FROM ScannedFile WHERE scan_id = ? ORDER BY id ASC LIMIT ? OFFSET ?`, scanID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFileRows(rows)
}

func (r *FileRepository) FindLargeFiles(scanID int64, minSizeBytes int64, limit int) ([]file.FileEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Conn.Query(`
		SELECT id, scan_id, name, path, extension, size_bytes, modified_at, is_dir, is_inaccessible, is_symlink, sha256, category, recorded_at
		FROM ScannedFile WHERE scan_id = ? AND is_dir = 0 AND size_bytes >= ? ORDER BY size_bytes DESC LIMIT ?`, scanID, minSizeBytes, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFileRows(rows)
}

func (r *FileRepository) FindOldFiles(scanID int64, olderThan time.Time, limit int) ([]file.FileEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Conn.Query(`
		SELECT id, scan_id, name, path, extension, size_bytes, modified_at, is_dir, is_inaccessible, is_symlink, sha256, category, recorded_at
		FROM ScannedFile WHERE scan_id = ? AND is_dir = 0 AND modified_at < ? ORDER BY modified_at ASC LIMIT ?`, scanID, olderThan.UTC(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFileRows(rows)
}

func scanFileRows(rows *sql.Rows) ([]file.FileEntry, error) {
	var out []file.FileEntry
	for rows.Next() {
		var f file.FileEntry
		var isDir, isInacc, isSym int
		var cat string
		if err := rows.Scan(&f.ID, &f.ScanID, &f.Name, &f.Path, &f.Extension, &f.SizeBytes, &f.ModifiedAt,
			&isDir, &isInacc, &isSym, &f.SHA256, &cat, &f.RecordedAt); err != nil {
			return nil, err
		}
		f.IsDir = isDir == 1
		f.IsInaccessible = isInacc == 1
		f.IsSymlink = isSym == 1
		f.Category = file.Category(cat)
		out = append(out, f)
	}
	return out, rows.Err()
}

// DuplicateRepository implements duplicate.Repository using SQLite.
type DuplicateRepository struct {
	db *DB
}

func NewDuplicateRepository(db *DB) *DuplicateRepository {
	return &DuplicateRepository{db: db}
}

func (r *DuplicateRepository) SaveGroups(groups []duplicate.Group) error {
	if len(groups) == 0 {
		return nil
	}
	tx, err := r.db.Conn.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO DuplicateGroup (scan_id, sha256, size_bytes, file_count, recoverable_bytes, file_paths)
		VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, g := range groups {
		pathsJSON, err := json.Marshal(g.FilePaths)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
		if _, err := stmt.Exec(g.ScanID, g.SHA256, g.SizeBytes, g.FileCount, g.RecoverableBytes, string(pathsJSON)); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *DuplicateRepository) ListByScan(scanID int64) ([]duplicate.Group, error) {
	rows, err := r.db.Conn.Query(`
		SELECT id, scan_id, sha256, size_bytes, file_count, recoverable_bytes, file_paths, created_at
		FROM DuplicateGroup WHERE scan_id = ? ORDER BY recoverable_bytes DESC`, scanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []duplicate.Group
	for rows.Next() {
		var g duplicate.Group
		var pathsJSON string
		if err := rows.Scan(&g.ID, &g.ScanID, &g.SHA256, &g.SizeBytes, &g.FileCount, &g.RecoverableBytes, &pathsJSON, &g.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(pathsJSON), &g.FilePaths)
		out = append(out, g)
	}
	return out, rows.Err()
}

// CleanupRepository implements cleanup.Repository using SQLite.
type CleanupRepository struct {
	db *DB
}

func NewCleanupRepository(db *DB) *CleanupRepository {
	return &CleanupRepository{db: db}
}

func (r *CleanupRepository) RecordCleanup(h *cleanup.History) (int64, error) {
	pathsJSON, err := json.Marshal(h.TargetPaths)
	if err != nil {
		return 0, err
	}
	var scanID any
	if h.ScanID > 0 {
		scanID = h.ScanID
	}
	res, err := r.db.Conn.Exec(`
		INSERT INTO CleanupHistory (scan_id, action, status, file_count, bytes_affected, target_paths, quarantine_dir, error_message, executed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		scanID, string(h.Action), string(h.Status), h.FileCount, h.BytesAffected, string(pathsJSON),
		h.QuarantineDir, h.ErrorMessage, h.ExecutedAt.UTC(),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *CleanupRepository) ListCleanupHistory(limit int) ([]cleanup.History, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.db.Conn.Query(`
		SELECT id, COALESCE(scan_id, 0), action, status, file_count, bytes_affected, target_paths, quarantine_dir, error_message, executed_at
		FROM CleanupHistory ORDER BY executed_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []cleanup.History
	for rows.Next() {
		var h cleanup.History
		var action, status, pathsJSON string
		if err := rows.Scan(&h.ID, &h.ScanID, &action, &status, &h.FileCount, &h.BytesAffected, &pathsJSON, &h.QuarantineDir, &h.ErrorMessage, &h.ExecutedAt); err != nil {
			return nil, err
		}
		h.Action = cleanup.Action(action)
		h.Status = cleanup.Status(status)
		_ = json.Unmarshal([]byte(pathsJSON), &h.TargetPaths)
		out = append(out, h)
	}
	return out, rows.Err()
}

func (r *CleanupRepository) ListProtectedDirs() ([]cleanup.ProtectedDirectory, error) {
	rows, err := r.db.Conn.Query(`SELECT id, path, reason, is_system, created_at FROM ProtectedDirectory ORDER BY is_system DESC, path ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []cleanup.ProtectedDirectory
	for rows.Next() {
		var d cleanup.ProtectedDirectory
		var isSys int
		if err := rows.Scan(&d.ID, &d.Path, &d.Reason, &isSys, &d.CreatedAt); err != nil {
			return nil, err
		}
		d.IsSystem = isSys == 1
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *CleanupRepository) AddProtectedDir(dir *cleanup.ProtectedDirectory) error {
	_, err := r.db.Conn.Exec(`
		INSERT OR IGNORE INTO ProtectedDirectory (path, reason, is_system)
		VALUES (?, ?, ?)`,
		dir.Path, dir.Reason, boolToInt(dir.IsSystem),
	)
	return err
}

func (r *CleanupRepository) GetSettings() (*cleanup.UserSettings, error) {
	var s cleanup.UserSettings
	var action string
	err := r.db.Conn.QueryRow(`
		SELECT id, theme, min_large_file_bytes, old_file_threshold_days, default_action, quarantine_path, updated_at
		FROM UserSettings WHERE id = 1`).Scan(
		&s.ID, &s.Theme, &s.MinLargeFileBytes, &s.OldFileThresholdDays, &action, &s.QuarantinePath, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	s.DefaultAction = cleanup.Action(action)
	return &s, nil
}

func (r *CleanupRepository) SaveSettings(s *cleanup.UserSettings) error {
	_, err := r.db.Conn.Exec(`
		UPDATE UserSettings
		SET theme = ?, min_large_file_bytes = ?, old_file_threshold_days = ?, default_action = ?, quarantine_path = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = 1`,
		s.Theme, s.MinLargeFileBytes, s.OldFileThresholdDays, string(s.DefaultAction), s.QuarantinePath,
	)
	return err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

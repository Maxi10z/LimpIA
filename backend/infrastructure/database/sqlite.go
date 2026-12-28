package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB wraps the SQLite database connection.
type DB struct {
	Conn *sql.DB
}

// Open opens (or creates) a SQLite database at dbPath and runs schema migrations.
func Open(dbPath string) (*DB, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if _, err := conn.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL;`); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("configure sqlite pragmas: %w", err)
	}

	db := &DB{Conn: conn}
	if err := db.Migrate(); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return db, nil
}

// Close closes the underlying SQLite connection.
func (db *DB) Close() error {
	return db.Conn.Close()
}

// Migrate creates all required tables, relations, and indexes if they do not exist.
func (db *DB) Migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS ScanHistory (
	id                 INTEGER PRIMARY KEY AUTOINCREMENT,
	status             TEXT NOT NULL,
	root_paths         TEXT NOT NULL,
	started_at         DATETIME NOT NULL,
	completed_at       DATETIME,
	files_found        INTEGER NOT NULL DEFAULT 0,
	dirs_scanned       INTEGER NOT NULL DEFAULT 0,
	inaccessible_count INTEGER NOT NULL DEFAULT 0,
	total_bytes        INTEGER NOT NULL DEFAULT 0,
	duplicates_found   INTEGER NOT NULL DEFAULT 0,
	recoverable_bytes  INTEGER NOT NULL DEFAULT 0,
	error_message      TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS ScannedFile (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	scan_id         INTEGER NOT NULL,
	name            TEXT NOT NULL,
	path            TEXT NOT NULL,
	extension       TEXT NOT NULL DEFAULT '',
	size_bytes      INTEGER NOT NULL DEFAULT 0,
	created_at      DATETIME,
	modified_at     DATETIME NOT NULL,
	accessed_at     DATETIME,
	is_dir          INTEGER NOT NULL DEFAULT 0,
	is_inaccessible INTEGER NOT NULL DEFAULT 0,
	is_symlink      INTEGER NOT NULL DEFAULT 0,
	sha256          TEXT NOT NULL DEFAULT '',
	category        TEXT NOT NULL DEFAULT 'other',
	recorded_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (scan_id) REFERENCES ScanHistory(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_scanned_file_scan_id ON ScannedFile(scan_id);
CREATE INDEX IF NOT EXISTS idx_scanned_file_size ON ScannedFile(size_bytes);
CREATE INDEX IF NOT EXISTS idx_scanned_file_sha256 ON ScannedFile(sha256);
CREATE INDEX IF NOT EXISTS idx_scanned_file_extension ON ScannedFile(extension);

CREATE TABLE IF NOT EXISTS DuplicateGroup (
	id                INTEGER PRIMARY KEY AUTOINCREMENT,
	scan_id           INTEGER NOT NULL,
	sha256            TEXT NOT NULL,
	size_bytes        INTEGER NOT NULL,
	file_count        INTEGER NOT NULL,
	recoverable_bytes INTEGER NOT NULL,
	file_paths        TEXT NOT NULL,
	created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (scan_id) REFERENCES ScanHistory(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_duplicate_group_scan_id ON DuplicateGroup(scan_id);

CREATE TABLE IF NOT EXISTS CleanupHistory (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	scan_id        INTEGER,
	action         TEXT NOT NULL,
	status         TEXT NOT NULL,
	file_count     INTEGER NOT NULL DEFAULT 0,
	bytes_affected INTEGER NOT NULL DEFAULT 0,
	target_paths   TEXT NOT NULL,
	quarantine_dir TEXT NOT NULL DEFAULT '',
	error_message  TEXT NOT NULL DEFAULT '',
	executed_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (scan_id) REFERENCES ScanHistory(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS ProtectedDirectory (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	path       TEXT NOT NULL UNIQUE,
	reason     TEXT NOT NULL DEFAULT '',
	is_system  INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS UserSettings (
	id                      INTEGER PRIMARY KEY CHECK (id = 1),
	theme                   TEXT NOT NULL DEFAULT 'dark',
	min_large_file_bytes    INTEGER NOT NULL DEFAULT 104857600,
	old_file_threshold_days INTEGER NOT NULL DEFAULT 180,
	default_action          TEXT NOT NULL DEFAULT 'quarantine',
	quarantine_path         TEXT NOT NULL DEFAULT '',
	updated_at              DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT OR IGNORE INTO UserSettings (id, theme, min_large_file_bytes, old_file_threshold_days, default_action)
VALUES (1, 'dark', 104857600, 180, 'quarantine');
`
	if _, err := db.Conn.Exec(schema); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

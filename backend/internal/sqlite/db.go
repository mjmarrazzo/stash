package sqlite

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Open(ctx context.Context, path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.ExecContext(ctx, `PRAGMA journal_mode=WAL;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys=ON;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS entries (
			id TEXT PRIMARY KEY,
			kind TEXT NOT NULL CHECK (kind IN ('text', 'url', 'image', 'file')),
			title TEXT NOT NULL,
			text_body TEXT,
			url TEXT,
			filename TEXT,
			mime_type TEXT NOT NULL,
			size_bytes INTEGER NOT NULL DEFAULT 0,
			blob_key TEXT,
			thumbnail_key TEXT,
			created_at TEXT NOT NULL,
			expires_at TEXT NOT NULL,
			share_enabled INTEGER NOT NULL DEFAULT 0,
			share_token_hash TEXT,
			created_ip TEXT,
			user_agent TEXT
		);`,
		`CREATE INDEX IF NOT EXISTS idx_entries_created_at ON entries(created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_entries_expires_at ON entries(expires_at);`,
		`CREATE INDEX IF NOT EXISTS idx_entries_kind ON entries(kind);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_entries_share_token_hash ON entries(share_token_hash) WHERE share_token_hash IS NOT NULL;`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS entries_fts USING fts5(
			id UNINDEXED,
			title,
			text_body,
			url,
			filename,
			mime_type
		);`,
		`CREATE TABLE IF NOT EXISTS app_state (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/app"
	"github.com/mjmarrazzo/stash/backend/internal/domain"
)

var ErrNotFound = app.ErrNotFound

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateEntry(ctx context.Context, entry app.Entry) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)

	if _, err := tx.ExecContext(ctx, `INSERT INTO entries (
		id, kind, title, text_body, url, filename, mime_type, size_bytes,
		blob_key, thumbnail_key, created_at, expires_at, share_enabled,
		share_token_hash, created_ip, user_agent
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.ID, string(entry.Kind), entry.Title, nullString(entry.Body), nullString(entry.URL),
		nullString(entry.Filename), entry.MIMEType, entry.SizeBytes, nullString(entry.BlobKey),
		nullString(entry.ThumbnailKey), formatTime(entry.CreatedAt), formatTime(entry.ExpiresAt),
		boolInt(entry.ShareEnabled), nullString(entry.ShareTokenHash), nullString(entry.CreatedIP),
		nullString(entry.UserAgent),
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO entries_fts (id, title, text_body, url, filename, mime_type) VALUES (?, ?, ?, ?, ?, ?)`,
		entry.ID, entry.Title, entry.Body, entry.URL, entry.Filename, entry.MIMEType,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) GetEntry(ctx context.Context, id string, now time.Time) (app.Entry, error) {
	row := r.db.QueryRowContext(ctx, selectEntrySQL()+` WHERE id = ? AND expires_at > ?`, id, formatTime(now))
	return scanEntry(row)
}

func (r *Repository) GetEntryByShareTokenHash(ctx context.Context, hash string, now time.Time) (app.Entry, error) {
	row := r.db.QueryRowContext(ctx, selectEntrySQL()+` WHERE share_token_hash = ? AND share_enabled = 1 AND expires_at > ?`, hash, formatTime(now))
	return scanEntry(row)
}

func (r *Repository) ListEntries(ctx context.Context, query app.ListEntriesQuery) ([]app.Entry, error) {
	now := query.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	limit := query.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	offset := query.Offset
	if offset < 0 {
		offset = 0
	}

	args := []any{formatTime(now)}
	where := []string{"expires_at > ?"}
	if query.Kind != "" {
		where = append(where, "kind = ?")
		args = append(args, string(query.Kind))
	}
	if strings.TrimSpace(query.Query) != "" {
		where = append(where, "id IN (SELECT id FROM entries_fts WHERE entries_fts MATCH ?)")
		args = append(args, ftsQuery(query.Query))
	}

	order := "created_at DESC"
	if query.Sort == "created_asc" {
		order = "created_at ASC"
	}

	sqlText := selectEntrySQL() + ` WHERE ` + strings.Join(where, " AND ") + ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []app.Entry
	for rows.Next() {
		entry, err := scanEntryRows(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *Repository) NextExpiry(ctx context.Context, now time.Time) (time.Time, error) {
	var expiry sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT MIN(expires_at) FROM entries WHERE expires_at > ?`, formatTime(now)).Scan(&expiry)
	if err != nil || !expiry.Valid {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339Nano, expiry.String)
}

func (r *Repository) ExpiredEntries(ctx context.Context, now time.Time, limit int) ([]app.Entry, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, selectEntrySQL()+` WHERE expires_at <= ? ORDER BY expires_at ASC LIMIT ?`, formatTime(now), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []app.Entry
	for rows.Next() {
		entry, err := scanEntryRows(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func (r *Repository) UpdateShare(ctx context.Context, id string, enabled bool, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE entries SET share_enabled = ?, share_token_hash = ? WHERE id = ?`, boolInt(enabled), nullString(tokenHash), id)
	return err
}

func (r *Repository) DeleteEntry(ctx context.Context, id string) error {
	return r.DeleteEntries(ctx, []string{id})
}

func (r *Repository) DeleteEntries(ctx context.Context, ids []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `DELETE FROM entries_fts WHERE id = ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM entries WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *Repository) ClearEntries(ctx context.Context, now time.Time) ([]app.Entry, error) {
	entries, err := r.ListEntries(ctx, app.ListEntriesQuery{Limit: 1000, Now: now})
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.ID)
	}
	return entries, r.DeleteEntries(ctx, ids)
}

func (r *Repository) ActiveEntryCount(ctx context.Context, now time.Time) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries WHERE expires_at > ?`, formatTime(now)).Scan(&count)
	return count, err
}

func (r *Repository) SetAppState(ctx context.Context, key string, value string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO app_state (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func (r *Repository) GetAppState(ctx context.Context, key string) (string, error) {
	var value string
	if err := r.db.QueryRowContext(ctx, `SELECT value FROM app_state WHERE key = ?`, key).Scan(&value); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	return value, nil
}

func selectEntrySQL() string {
	return `SELECT id, kind, title, text_body, url, filename, mime_type, size_bytes,
		blob_key, thumbnail_key, created_at, expires_at, share_enabled, share_token_hash,
		created_ip, user_agent FROM entries`
}

type scanner interface {
	Scan(dest ...any) error
}

func scanEntry(row scanner) (app.Entry, error) {
	entry, err := scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return app.Entry{}, ErrNotFound
	}
	return entry, err
}

func scanEntryRows(row scanner) (app.Entry, error) {
	return scan(row)
}

func scan(row scanner) (app.Entry, error) {
	var entry app.Entry
	var kind string
	var body, rawURL, filename, blobKey, thumbnailKey, tokenHash, createdIP, userAgent sql.NullString
	var createdAt, expiresAt string
	var shareEnabled int
	err := row.Scan(
		&entry.ID,
		&kind,
		&entry.Title,
		&body,
		&rawURL,
		&filename,
		&entry.MIMEType,
		&entry.SizeBytes,
		&blobKey,
		&thumbnailKey,
		&createdAt,
		&expiresAt,
		&shareEnabled,
		&tokenHash,
		&createdIP,
		&userAgent,
	)
	if err != nil {
		return app.Entry{}, err
	}
	entry.Kind = domain.EntryKind(kind)
	entry.Body = body.String
	entry.URL = rawURL.String
	entry.Filename = filename.String
	entry.BlobKey = blobKey.String
	entry.ThumbnailKey = thumbnailKey.String
	entry.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return app.Entry{}, err
	}
	entry.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiresAt)
	if err != nil {
		return app.Entry{}, err
	}
	entry.ShareEnabled = shareEnabled == 1
	entry.ShareTokenHash = tokenHash.String
	entry.CreatedIP = createdIP.String
	entry.UserAgent = userAgent.String
	return entry, nil
}

func nullString(value string) sql.NullString {
	value = strings.TrimSpace(value)
	return sql.NullString{String: value, Valid: value != ""}
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func ftsQuery(value string) string {
	terms := strings.Fields(value)
	if len(terms) == 0 {
		return `""`
	}
	return strings.Join(terms, " ")
}

func rollback(tx *sql.Tx) {
	_ = tx.Rollback()
}

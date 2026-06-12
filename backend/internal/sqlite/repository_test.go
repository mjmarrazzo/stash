package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/app"
	"github.com/mjmarrazzo/stash/backend/internal/domain"
	"github.com/mjmarrazzo/stash/backend/internal/sqlite"
)

func TestRepositoryEntryLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepository(t)
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)

	entry := app.Entry{
		ID:             "01JTESTTEXT",
		Kind:           domain.EntryKindText,
		Title:          "hello",
		Body:           "hello world",
		MIMEType:       "text/plain; charset=utf-8",
		SizeBytes:      11,
		CreatedAt:      now,
		ExpiresAt:      now.Add(time.Hour),
		ShareEnabled:   true,
		ShareTokenHash: "hash-1",
	}

	if err := repo.CreateEntry(ctx, entry); err != nil {
		t.Fatalf("CreateEntry() error = %v", err)
	}

	got, err := repo.GetEntry(ctx, entry.ID, now)
	if err != nil {
		t.Fatalf("GetEntry() error = %v", err)
	}
	if got.ID != entry.ID || got.Body != entry.Body {
		t.Fatalf("GetEntry() = %#v", got)
	}

	list, err := repo.ListEntries(ctx, app.ListEntriesQuery{Limit: 10, Now: now})
	if err != nil {
		t.Fatalf("ListEntries() error = %v", err)
	}
	if len(list) != 1 || list[0].ID != entry.ID {
		t.Fatalf("ListEntries() = %#v", list)
	}

	search, err := repo.ListEntries(ctx, app.ListEntriesQuery{Query: "world", Limit: 10, Now: now})
	if err != nil {
		t.Fatalf("ListEntries(search) error = %v", err)
	}
	if len(search) != 1 || search[0].ID != entry.ID {
		t.Fatalf("ListEntries(search) = %#v", search)
	}

	byShare, err := repo.GetEntryByShareTokenHash(ctx, "hash-1", now)
	if err != nil {
		t.Fatalf("GetEntryByShareTokenHash() error = %v", err)
	}
	if byShare.ID != entry.ID {
		t.Fatalf("GetEntryByShareTokenHash() = %#v", byShare)
	}

	if _, err := repo.GetEntry(ctx, entry.ID, now.Add(2*time.Hour)); err == nil {
		t.Fatal("GetEntry() returned expired entry")
	}

	if err := repo.DeleteEntry(ctx, entry.ID); err != nil {
		t.Fatalf("DeleteEntry() error = %v", err)
	}
	if _, err := repo.GetEntry(ctx, entry.ID, now); err == nil {
		t.Fatal("GetEntry() returned deleted entry")
	}
}

func TestRepositoryCleanupAndStatus(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepository(t)
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)

	active := app.Entry{ID: "01JACTIVE", Kind: domain.EntryKindText, Title: "active", Body: "active", MIMEType: "text/plain", CreatedAt: now, ExpiresAt: now.Add(time.Hour)}
	expired := app.Entry{ID: "01JEXPIRED", Kind: domain.EntryKindText, Title: "expired", Body: "expired", MIMEType: "text/plain", CreatedAt: now.Add(-2 * time.Hour), ExpiresAt: now.Add(-time.Hour)}

	if err := repo.CreateEntry(ctx, active); err != nil {
		t.Fatalf("CreateEntry(active) error = %v", err)
	}
	if err := repo.CreateEntry(ctx, expired); err != nil {
		t.Fatalf("CreateEntry(expired) error = %v", err)
	}

	candidates, err := repo.ExpiredEntries(ctx, now, 10)
	if err != nil {
		t.Fatalf("ExpiredEntries() error = %v", err)
	}
	if len(candidates) != 1 || candidates[0].ID != expired.ID {
		t.Fatalf("ExpiredEntries() = %#v", candidates)
	}

	if err := repo.DeleteEntries(ctx, []string{expired.ID}); err != nil {
		t.Fatalf("DeleteEntries() error = %v", err)
	}
	if err := repo.SetAppState(ctx, "cleanup.deleted", "1"); err != nil {
		t.Fatalf("SetAppState() error = %v", err)
	}
	got, err := repo.GetAppState(ctx, "cleanup.deleted")
	if err != nil {
		t.Fatalf("GetAppState() error = %v", err)
	}
	if got != "1" {
		t.Fatalf("GetAppState() = %q", got)
	}

	count, err := repo.ActiveEntryCount(ctx, now)
	if err != nil {
		t.Fatalf("ActiveEntryCount() error = %v", err)
	}
	if count != 1 {
		t.Fatalf("ActiveEntryCount() = %d", count)
	}
}

func newTestRepository(t *testing.T) *sqlite.Repository {
	t.Helper()
	db, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "stash.db"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return sqlite.NewRepository(db)
}

package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/domain"
)

func TestServiceCreateTextEntry(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	repo := newFakeRepo()
	svc := NewService(testServiceConfig(), repo, newFakeBlobStore(), fakeThumbnailer{}, fixedClock{now: now}, sequenceTokens{values: []string{"entry1", "share1"}})

	entry, err := svc.CreateTextEntry(ctx, CreateTextInput{Body: " https://example.com/a ", Retention: time.Hour, Share: true})
	if err != nil {
		t.Fatalf("CreateTextEntry() error = %v", err)
	}
	if entry.ID != "entry1" {
		t.Fatalf("ID = %q", entry.ID)
	}
	if entry.Kind != domain.EntryKindURL {
		t.Fatalf("Kind = %q", entry.Kind)
	}
	if entry.URL != "https://example.com/a" {
		t.Fatalf("URL = %q", entry.URL)
	}
	if !entry.ShareEnabled || entry.ShareTokenHash == "" {
		t.Fatalf("share not enabled: %#v", entry)
	}
	if !entry.ExpiresAt.Equal(now.Add(time.Hour)) {
		t.Fatalf("ExpiresAt = %s", entry.ExpiresAt)
	}

	list, err := svc.ListEntries(ctx, ListEntriesQuery{Now: now})
	if err != nil {
		t.Fatalf("ListEntries() error = %v", err)
	}
	if len(list) != 1 || list[0].ID != entry.ID {
		t.Fatalf("ListEntries() = %#v", list)
	}
}

func TestServiceCreateUploadEntry(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	blobs := newFakeBlobStore()
	svc := NewService(testServiceConfig(), newFakeRepo(), blobs, fakeThumbnailer{data: []byte("thumb"), mime: "image/png"}, fixedClock{now: now}, sequenceTokens{values: []string{"entry1"}})

	entry, err := svc.CreateUploadEntry(ctx, CreateUploadInput{
		Filename:  "screen.png",
		MIMEType:  "image/png",
		SizeBytes: 4,
		Reader:    strings.NewReader("data"),
		Retention: time.Hour,
	})
	if err != nil {
		t.Fatalf("CreateUploadEntry() error = %v", err)
	}
	if entry.Kind != domain.EntryKindImage {
		t.Fatalf("Kind = %q", entry.Kind)
	}
	if entry.BlobKey == "" || entry.ThumbnailKey == "" {
		t.Fatalf("blob keys missing: %#v", entry)
	}
	if got := blobs.contents[entry.BlobKey]; string(got) != "data" {
		t.Fatalf("original blob = %q", got)
	}
	if got := blobs.contents[entry.ThumbnailKey]; string(got) != "thumb" {
		t.Fatalf("thumbnail blob = %q", got)
	}
}

func TestServiceRejectsOversizedUpload(t *testing.T) {
	svc := NewService(testServiceConfig(), newFakeRepo(), newFakeBlobStore(), fakeThumbnailer{}, fixedClock{now: time.Now()}, sequenceTokens{values: []string{"entry1"}})
	_, err := svc.CreateUploadEntry(context.Background(), CreateUploadInput{
		Filename:  "huge.bin",
		MIMEType:  "application/octet-stream",
		SizeBytes: 26 * 1024 * 1024,
		Reader:    strings.NewReader(""),
	})
	if !errors.Is(err, domain.ErrUploadTooLarge) {
		t.Fatalf("error = %v, want upload too large", err)
	}
}

func TestServiceShareAndCleanup(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	repo := newFakeRepo()
	blobs := newFakeBlobStore()
	svc := NewService(testServiceConfig(), repo, blobs, fakeThumbnailer{}, fixedClock{now: now}, sequenceTokens{values: []string{"entry1", "share1"}})

	entry := Entry{
		ID:           "expired",
		Kind:         domain.EntryKindFile,
		Title:        "expired",
		MIMEType:     "application/octet-stream",
		BlobKey:      "originals/expired",
		ThumbnailKey: "thumbnails/expired",
		CreatedAt:    now.Add(-2 * time.Hour),
		ExpiresAt:    now.Add(-time.Hour),
	}
	repo.entries[entry.ID] = entry
	blobs.contents[entry.BlobKey] = []byte("original")
	blobs.contents[entry.ThumbnailKey] = []byte("thumbnail")

	active, err := svc.CreateTextEntry(ctx, CreateTextInput{Body: "hello", Retention: time.Hour})
	if err != nil {
		t.Fatalf("CreateTextEntry() error = %v", err)
	}
	token, err := svc.CreateShare(ctx, active.ID)
	if err != nil {
		t.Fatalf("CreateShare() error = %v", err)
	}
	shared, err := svc.GetSharedEntry(ctx, token)
	if err != nil {
		t.Fatalf("GetSharedEntry() error = %v", err)
	}
	if shared.ID != active.ID {
		t.Fatalf("shared entry = %#v", shared)
	}

	result, err := svc.RunCleanup(ctx, 10)
	if err != nil {
		t.Fatalf("RunCleanup() error = %v", err)
	}
	if result.Deleted != 1 {
		t.Fatalf("Deleted = %d", result.Deleted)
	}
	if _, ok := blobs.contents[entry.BlobKey]; ok {
		t.Fatal("original blob not deleted")
	}
	if _, ok := blobs.contents[entry.ThumbnailKey]; ok {
		t.Fatal("thumbnail blob not deleted")
	}
}

func testServiceConfig() ServiceConfig {
	return ServiceConfig{
		Retention: domain.RetentionConfig{
			Default: 24 * time.Hour,
			Max:     30 * 24 * time.Hour,
			Presets: []time.Duration{
				10 * time.Minute,
				time.Hour,
				24 * time.Hour,
				7 * 24 * time.Hour,
			},
		},
		Upload:                domain.UploadConfig{MaxBytes: 25 * 1024 * 1024},
		PublicURL:             "https://stash.test",
		ShareLinksEnabled:     true,
		ThumbnailMaxDimension: 512,
	}
}

type fakeRepo struct {
	entries map[string]Entry
	state   map[string]string
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{entries: map[string]Entry{}, state: map[string]string{}}
}

func (r *fakeRepo) CreateEntry(_ context.Context, entry Entry) error {
	r.entries[entry.ID] = entry
	return nil
}

func (r *fakeRepo) GetEntry(_ context.Context, id string, now time.Time) (Entry, error) {
	entry, ok := r.entries[id]
	if !ok || domain.IsExpired(entry.ExpiresAt, now) {
		return Entry{}, ErrNotFound
	}
	return entry, nil
}

func (r *fakeRepo) GetEntryByShareTokenHash(_ context.Context, hash string, now time.Time) (Entry, error) {
	for _, entry := range r.entries {
		if entry.ShareEnabled && entry.ShareTokenHash == hash && !domain.IsExpired(entry.ExpiresAt, now) {
			return entry, nil
		}
	}
	return Entry{}, ErrNotFound
}

func (r *fakeRepo) ListEntries(_ context.Context, query ListEntriesQuery) ([]Entry, error) {
	var entries []Entry
	for _, entry := range r.entries {
		if !domain.IsExpired(entry.ExpiresAt, query.Now) {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func (r *fakeRepo) ExpiredEntries(_ context.Context, now time.Time, _ int) ([]Entry, error) {
	var entries []Entry
	for _, entry := range r.entries {
		if domain.IsExpired(entry.ExpiresAt, now) {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func (r *fakeRepo) UpdateShare(_ context.Context, id string, enabled bool, hash string) error {
	entry := r.entries[id]
	entry.ShareEnabled = enabled
	entry.ShareTokenHash = hash
	r.entries[id] = entry
	return nil
}

func (r *fakeRepo) DeleteEntry(_ context.Context, id string) error {
	delete(r.entries, id)
	return nil
}

func (r *fakeRepo) DeleteEntries(_ context.Context, ids []string) error {
	for _, id := range ids {
		delete(r.entries, id)
	}
	return nil
}

func (r *fakeRepo) ClearEntries(_ context.Context, now time.Time) ([]Entry, error) {
	var entries []Entry
	for id, entry := range r.entries {
		if !domain.IsExpired(entry.ExpiresAt, now) {
			entries = append(entries, entry)
			delete(r.entries, id)
		}
	}
	return entries, nil
}

func (r *fakeRepo) ActiveEntryCount(_ context.Context, now time.Time) (int, error) {
	count := 0
	for _, entry := range r.entries {
		if !domain.IsExpired(entry.ExpiresAt, now) {
			count++
		}
	}
	return count, nil
}

func (r *fakeRepo) SetAppState(_ context.Context, key string, value string) error {
	r.state[key] = value
	return nil
}

func (r *fakeRepo) GetAppState(_ context.Context, key string) (string, error) {
	value, ok := r.state[key]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

type fakeBlobStore struct {
	contents map[string][]byte
}

func newFakeBlobStore() *fakeBlobStore {
	return &fakeBlobStore{contents: map[string][]byte{}}
}

func (s *fakeBlobStore) Write(_ context.Context, entryID string, bucket string, src io.Reader, _ string) (string, error) {
	body, err := io.ReadAll(src)
	if err != nil {
		return "", err
	}
	key := bucket + "/" + entryID
	s.contents[key] = body
	return key, nil
}

func (s *fakeBlobStore) Open(_ context.Context, key string) (io.ReadCloser, BlobInfo, error) {
	body, ok := s.contents[key]
	if !ok {
		return nil, BlobInfo{}, ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(body)), BlobInfo{Key: key, SizeBytes: int64(len(body))}, nil
}

func (s *fakeBlobStore) Delete(_ context.Context, key string) error {
	delete(s.contents, key)
	return nil
}

type fakeThumbnailer struct {
	data []byte
	mime string
	err  error
}

func (t fakeThumbnailer) Generate(_ context.Context, _ string, _ string, _ []byte, _ int) ([]byte, string, error) {
	if t.err != nil {
		return nil, "", t.err
	}
	if t.data == nil {
		return nil, "", ErrThumbnailUnavailable
	}
	return t.data, t.mime, nil
}

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

type sequenceTokens struct {
	values []string
	index  int
}

func (g sequenceTokens) NewToken() (string, error) {
	if g.index >= len(g.values) {
		return "fallback", nil
	}
	return g.values[g.index], nil
}

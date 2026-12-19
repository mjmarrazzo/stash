package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/domain"
)

var (
	ErrNotFound             = errors.New("not found")
	ErrShareLinksDisabled   = errors.New("share links disabled")
	ErrThumbnailUnavailable = errors.New("thumbnail unavailable")
	ErrInvalidInput         = errors.New("invalid input")
)

type Repository interface {
	CreateEntry(context.Context, Entry) error
	GetEntry(context.Context, string, time.Time) (Entry, error)
	GetEntryByShareTokenHash(context.Context, string, time.Time) (Entry, error)
	ListEntries(context.Context, ListEntriesQuery) ([]Entry, error)
	ExpiredEntries(context.Context, time.Time, int) ([]Entry, error)
	UpdateShare(context.Context, string, bool, string) error
	DeleteEntry(context.Context, string) error
	DeleteEntries(context.Context, []string) error
	ClearEntries(context.Context, time.Time) ([]Entry, error)
	ActiveEntryCount(context.Context, time.Time) (int, error)
	SetAppState(context.Context, string, string) error
	GetAppState(context.Context, string) (string, error)
}

type BlobStore interface {
	Write(context.Context, string, string, io.Reader, string) (string, error)
	Open(context.Context, string) (io.ReadCloser, BlobInfo, error)
	Delete(context.Context, string) error
}

type Thumbnailer interface {
	Generate(context.Context, string, string, []byte, int) ([]byte, string, error)
}

type Clock interface {
	Now() time.Time
}

type TokenGenerator interface {
	NewToken() (string, error)
}

type ServiceConfig struct {
	Retention             domain.RetentionConfig
	Upload                domain.UploadConfig
	PublicURL             string
	ShareLinksEnabled     bool
	ThumbnailMaxDimension int
}

type Service struct {
	cfg        ServiceConfig
	repo       Repository
	blobs      BlobStore
	thumbs     Thumbnailer
	clock      Clock
	tokens     TokenGenerator
	mu         sync.Mutex
	changed    chan struct{}
	lastResult CleanupResult
}

type CreateTextInput struct {
	Body      string
	Retention time.Duration
	Share     bool
	CreatedIP string
	UserAgent string
}

type CreateUploadInput struct {
	Filename  string
	MIMEType  string
	SizeBytes int64
	Reader    io.Reader
	Retention time.Duration
	Share     bool
	CreatedIP string
	UserAgent string
}

type ContentResult struct {
	Reader    io.ReadCloser
	MIMEType  string
	Filename  string
	SizeBytes int64
}

type CleanupResult struct {
	Deleted int       `json:"deleted"`
	RunAt   time.Time `json:"runAt"`
}

type Status struct {
	ActiveEntries          int             `json:"activeEntries"`
	MaxUploadBytes         int64           `json:"maxUploadBytes"`
	DefaultRetention       time.Duration   `json:"defaultRetention"`
	MaxRetention           time.Duration   `json:"maxRetention"`
	ShareLinksEnabled      bool            `json:"shareLinksEnabled"`
	LastCleanupRunAt       time.Time       `json:"lastCleanupRunAt,omitempty"`
	LastCleanupDeleted     int             `json:"lastCleanupDeleted"`
	ThumbnailMaxDimension  int             `json:"thumbnailMaxDimension"`
	ConfiguredRetentionSet []time.Duration `json:"configuredRetentionSet"`
}

func NewService(cfg ServiceConfig, repo Repository, blobs BlobStore, thumbs Thumbnailer, clock Clock, tokens TokenGenerator) *Service {
	return &Service{cfg: cfg, repo: repo, blobs: blobs, thumbs: thumbs, clock: clock, tokens: tokens}
}

func (s *Service) CreateTextEntry(ctx context.Context, input CreateTextInput) (Entry, error) {
	body := strings.TrimSpace(input.Body)
	if body == "" {
		return Entry{}, fmt.Errorf("%w: body required", ErrInvalidInput)
	}
	now := s.now()
	retention, err := domain.ValidateRetention(input.Retention, s.cfg.Retention)
	if err != nil {
		return Entry{}, err
	}
	id, err := s.tokens.NewToken()
	if err != nil {
		return Entry{}, err
	}

	kind := domain.ClassifyText(body)
	normalizedURL := ""
	if kind == domain.EntryKindURL {
		normalizedURL, err = domain.NormalizeURL(body)
		if err != nil {
			kind = domain.EntryKindText
		}
	}

	entry := Entry{
		ID:        id,
		Kind:      kind,
		Body:      body,
		URL:       normalizedURL,
		MIMEType:  "text/plain; charset=utf-8",
		SizeBytes: int64(len([]byte(body))),
		CreatedAt: now,
		ExpiresAt: domain.CalculateExpiry(now, retention),
		CreatedIP: input.CreatedIP,
		UserAgent: input.UserAgent,
	}
	entry.Title = domain.DeriveDisplayTitle(domain.EntryInput{Kind: entry.Kind, Body: entry.Body, URL: entry.URL})

	if input.Share && s.cfg.ShareLinksEnabled {
		token, err := s.tokens.NewToken()
		if err != nil {
			return Entry{}, err
		}
		entry.ShareEnabled = true
		entry.ShareTokenHash = HashToken(token)
	}

	if err := s.repo.CreateEntry(ctx, entry); err != nil {
		return Entry{}, err
	}
	s.notifyChange()
	return entry, nil
}

func (s *Service) CreateUploadEntry(ctx context.Context, input CreateUploadInput) (Entry, error) {
	if input.Reader == nil {
		return Entry{}, fmt.Errorf("%w: reader required", ErrInvalidInput)
	}
	kind, err := domain.ValidateUpload(domain.UploadInput{Filename: input.Filename, MIMEType: input.MIMEType, SizeBytes: input.SizeBytes}, s.cfg.Upload)
	if err != nil {
		return Entry{}, err
	}
	now := s.now()
	retention, err := domain.ValidateRetention(input.Retention, s.cfg.Retention)
	if err != nil {
		return Entry{}, err
	}
	id, err := s.tokens.NewToken()
	if err != nil {
		return Entry{}, err
	}
	body, err := io.ReadAll(input.Reader)
	if err != nil {
		return Entry{}, err
	}
	if input.SizeBytes == 0 {
		input.SizeBytes = int64(len(body))
	}
	if int64(len(body)) > s.cfg.Upload.MaxBytes {
		return Entry{}, domain.ErrUploadTooLarge
	}

	blobKey, err := s.blobs.Write(ctx, id, "originals", bytes.NewReader(body), input.Filename)
	if err != nil {
		return Entry{}, err
	}

	entry := Entry{
		ID:        id,
		Kind:      kind,
		Filename:  input.Filename,
		MIMEType:  input.MIMEType,
		SizeBytes: int64(len(body)),
		BlobKey:   blobKey,
		CreatedAt: now,
		ExpiresAt: domain.CalculateExpiry(now, retention),
		CreatedIP: input.CreatedIP,
		UserAgent: input.UserAgent,
	}
	entry.Title = domain.DeriveDisplayTitle(domain.EntryInput{Kind: entry.Kind, Filename: entry.Filename})

	if input.Share && s.cfg.ShareLinksEnabled {
		token, err := s.tokens.NewToken()
		if err != nil {
			_ = s.blobs.Delete(ctx, blobKey)
			return Entry{}, err
		}
		entry.ShareEnabled = true
		entry.ShareTokenHash = HashToken(token)
	}

	if kind == domain.EntryKindImage && s.thumbs != nil && domain.ShouldGenerateThumbnail(input.MIMEType) {
		if thumbnail, _, err := s.thumbs.Generate(ctx, id, input.MIMEType, body, s.cfg.ThumbnailMaxDimension); err == nil && len(thumbnail) > 0 {
			key, writeErr := s.blobs.Write(ctx, id, "thumbnails", bytes.NewReader(thumbnail), input.Filename)
			if writeErr == nil {
				entry.ThumbnailKey = key
			}
		}
	}

	if err := s.repo.CreateEntry(ctx, entry); err != nil {
		_ = s.blobs.Delete(ctx, entry.BlobKey)
		if entry.ThumbnailKey != "" {
			_ = s.blobs.Delete(ctx, entry.ThumbnailKey)
		}
		return Entry{}, err
	}
	s.notifyChange()
	return entry, nil
}

func (s *Service) ListEntries(ctx context.Context, query ListEntriesQuery) ([]Entry, error) {
	if query.Now.IsZero() {
		query.Now = s.now()
	}
	return s.repo.ListEntries(ctx, query)
}

func (s *Service) GetEntry(ctx context.Context, id string) (Entry, error) {
	return s.repo.GetEntry(ctx, id, s.now())
}

func (s *Service) OpenContent(ctx context.Context, id string) (ContentResult, error) {
	entry, err := s.GetEntry(ctx, id)
	if err != nil {
		return ContentResult{}, err
	}
	if entry.Kind == domain.EntryKindText || entry.Kind == domain.EntryKindURL {
		return ContentResult{
			Reader:    io.NopCloser(strings.NewReader(entry.Body)),
			MIMEType:  entry.MIMEType,
			Filename:  entry.Filename,
			SizeBytes: entry.SizeBytes,
		}, nil
	}
	return s.openBlob(ctx, entry, entry.BlobKey)
}

func (s *Service) OpenThumbnail(ctx context.Context, id string) (ContentResult, error) {
	entry, err := s.GetEntry(ctx, id)
	if err != nil {
		return ContentResult{}, err
	}
	if entry.ThumbnailKey == "" {
		return ContentResult{}, ErrNotFound
	}
	result, err := s.openBlob(ctx, entry, entry.ThumbnailKey)
	if err != nil {
		return ContentResult{}, err
	}
	result.MIMEType = "image/png"
	return result, nil
}

func (s *Service) DeleteEntry(ctx context.Context, id string) error {
	entry, err := s.GetEntry(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	s.deleteBlobs(ctx, entry)
	if err := s.repo.DeleteEntry(ctx, id); err != nil {
		return err
	}
	s.notifyChange()
	return nil
}

func (s *Service) ClearEntries(ctx context.Context) (int, error) {
	entries, err := s.repo.ClearEntries(ctx, s.now())
	if err != nil {
		return 0, err
	}
	for _, entry := range entries {
		s.deleteBlobs(ctx, entry)
	}
	if len(entries) > 0 {
		s.notifyChange()
	}
	return len(entries), nil
}

func (s *Service) CreateShare(ctx context.Context, id string) (string, error) {
	if !s.cfg.ShareLinksEnabled {
		return "", ErrShareLinksDisabled
	}
	if _, err := s.GetEntry(ctx, id); err != nil {
		return "", err
	}
	token, err := s.tokens.NewToken()
	if err != nil {
		return "", err
	}
	if err := s.repo.UpdateShare(ctx, id, true, HashToken(token)); err != nil {
		return "", err
	}
	s.notifyChange()
	return token, nil
}

func (s *Service) RevokeShare(ctx context.Context, id string) error {
	if err := s.repo.UpdateShare(ctx, id, false, ""); err != nil {
		return err
	}
	s.notifyChange()
	return nil
}

func (s *Service) GetSharedEntry(ctx context.Context, token string) (Entry, error) {
	if !s.cfg.ShareLinksEnabled {
		return Entry{}, ErrShareLinksDisabled
	}
	return s.repo.GetEntryByShareTokenHash(ctx, HashToken(token), s.now())
}

func (s *Service) OpenSharedContent(ctx context.Context, token string) (ContentResult, error) {
	entry, err := s.GetSharedEntry(ctx, token)
	if err != nil {
		return ContentResult{}, err
	}
	if entry.Kind == domain.EntryKindText || entry.Kind == domain.EntryKindURL {
		return ContentResult{Reader: io.NopCloser(strings.NewReader(entry.Body)), MIMEType: entry.MIMEType, SizeBytes: entry.SizeBytes}, nil
	}
	return s.openBlob(ctx, entry, entry.BlobKey)
}

func (s *Service) RunCleanup(ctx context.Context, batchSize int) (CleanupResult, error) {
	now := s.now()
	entries, err := s.repo.ExpiredEntries(ctx, now, batchSize)
	if err != nil {
		return CleanupResult{}, err
	}
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		s.deleteBlobs(ctx, entry)
		ids = append(ids, entry.ID)
	}
	if err := s.repo.DeleteEntries(ctx, ids); err != nil {
		return CleanupResult{}, err
	}
	result := CleanupResult{Deleted: len(ids), RunAt: now}
	s.mu.Lock()
	s.lastResult = result
	s.mu.Unlock()
	if result.Deleted > 0 {
		s.notifyChange()
	}
	_ = s.repo.SetAppState(ctx, "cleanup.last_run_at", now.Format(time.RFC3339Nano))
	_ = s.repo.SetAppState(ctx, "cleanup.deleted", strconv.Itoa(result.Deleted))
	return result, nil
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	now := s.now()
	count, err := s.repo.ActiveEntryCount(ctx, now)
	if err != nil {
		return Status{}, err
	}
	s.mu.Lock()
	last := s.lastResult
	s.mu.Unlock()
	return Status{
		ActiveEntries:          count,
		MaxUploadBytes:         s.cfg.Upload.MaxBytes,
		DefaultRetention:       s.cfg.Retention.Default,
		MaxRetention:           s.cfg.Retention.Max,
		ShareLinksEnabled:      s.cfg.ShareLinksEnabled,
		LastCleanupRunAt:       last.RunAt,
		LastCleanupDeleted:     last.Deleted,
		ThumbnailMaxDimension:  s.cfg.ThumbnailMaxDimension,
		ConfiguredRetentionSet: append([]time.Duration(nil), s.cfg.Retention.Presets...),
	}, nil
}

func (s *Service) openBlob(ctx context.Context, entry Entry, key string) (ContentResult, error) {
	if key == "" {
		return ContentResult{}, ErrNotFound
	}
	reader, info, err := s.blobs.Open(ctx, key)
	if err != nil {
		return ContentResult{}, err
	}
	return ContentResult{
		Reader:    reader,
		MIMEType:  entry.MIMEType,
		Filename:  entry.Filename,
		SizeBytes: info.SizeBytes,
	}, nil
}

func (s *Service) deleteBlobs(ctx context.Context, entry Entry) {
	if entry.BlobKey != "" {
		_ = s.blobs.Delete(ctx, entry.BlobKey)
	}
	if entry.ThumbnailKey != "" {
		_ = s.blobs.Delete(ctx, entry.ThumbnailKey)
	}
}

func (s *Service) now() time.Time {
	if s.clock == nil {
		return time.Now().UTC()
	}
	return s.clock.Now().UTC()
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

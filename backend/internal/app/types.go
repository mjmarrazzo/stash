package app

import (
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/domain"
)

type Entry struct {
	ID             string           `json:"id"`
	Kind           domain.EntryKind `json:"type"`
	Title          string           `json:"title"`
	Body           string           `json:"body,omitempty"`
	URL            string           `json:"url,omitempty"`
	Filename       string           `json:"filename,omitempty"`
	MIMEType       string           `json:"mimeType"`
	SizeBytes      int64            `json:"sizeBytes"`
	BlobKey        string           `json:"-"`
	ThumbnailKey   string           `json:"-"`
	CreatedAt      time.Time        `json:"createdAt"`
	ExpiresAt      time.Time        `json:"expiresAt"`
	ShareEnabled   bool             `json:"shareEnabled"`
	ShareTokenHash string           `json:"-"`
	CreatedIP      string           `json:"-"`
	UserAgent      string           `json:"-"`
}

func (e Entry) Expiration() time.Time {
	return e.ExpiresAt
}

type ListEntriesQuery struct {
	Kind   domain.EntryKind
	Query  string
	Sort   string
	Limit  int
	Offset int
	Now    time.Time
}

type BlobInfo struct {
	Key       string
	SizeBytes int64
}

type TokenGeneratorFunc func() (string, error)

func (f TokenGeneratorFunc) NewToken() (string, error) {
	return f()
}

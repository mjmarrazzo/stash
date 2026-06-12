package domain

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"
)

type EntryKind string

const (
	EntryKindText  EntryKind = "text"
	EntryKindURL   EntryKind = "url"
	EntryKindImage EntryKind = "image"
	EntryKindFile  EntryKind = "file"
)

var (
	ErrInvalidURL       = errors.New("invalid url")
	ErrInvalidRetention = errors.New("invalid retention")
	ErrUploadTooLarge   = errors.New("upload too large")
	ErrInvalidUpload    = errors.New("invalid upload")
	ErrQRUnavailable    = errors.New("qr payload unavailable")
)

type RetentionConfig struct {
	Default time.Duration
	Max     time.Duration
	Presets []time.Duration
}

type UploadConfig struct {
	MaxBytes int64
}

type UploadInput struct {
	Filename  string
	MIMEType  string
	SizeBytes int64
}

type EntryInput struct {
	Kind     EntryKind
	Body     string
	URL      string
	Filename string
}

type EntrySummary struct {
	ID           string
	Kind         EntryKind
	Body         string
	URL          string
	ShareToken   string
	ShareEnabled bool
}

type QRMode string

const (
	QRModeURL    QRMode = "url"
	QRModeDirect QRMode = "direct"
)

type QROptions struct {
	BaseURL        string
	Direct         bool
	DirectMaxBytes int
}

type QRDecision struct {
	Mode    QRMode
	Payload string
}

func ClassifyText(input string) EntryKind {
	_, err := NormalizeURL(input)
	if err == nil {
		return EntryKindURL
	}
	return EntryKindText
}

func NormalizeURL(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", ErrInvalidURL
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", ErrInvalidURL
	}
	if parsed.Host == "" {
		return "", ErrInvalidURL
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	return parsed.String(), nil
}

func ValidateRetention(requested time.Duration, cfg RetentionConfig) (time.Duration, error) {
	if cfg.Default <= 0 || cfg.Max <= 0 || cfg.Default > cfg.Max {
		return 0, fmt.Errorf("%w: invalid retention configuration", ErrInvalidRetention)
	}

	retention := requested
	if retention == 0 {
		retention = cfg.Default
	}
	if retention <= 0 {
		return 0, fmt.Errorf("%w: retention must be positive", ErrInvalidRetention)
	}
	if retention > cfg.Max {
		return 0, fmt.Errorf("%w: retention above max", ErrInvalidRetention)
	}

	if len(cfg.Presets) == 0 {
		return retention, nil
	}
	for _, preset := range cfg.Presets {
		if retention == preset {
			return retention, nil
		}
	}
	if retention == cfg.Default {
		return retention, nil
	}
	return 0, fmt.Errorf("%w: retention is not an allowed preset", ErrInvalidRetention)
}

func CalculateExpiry(createdAt time.Time, retention time.Duration) time.Time {
	return createdAt.Add(retention).UTC()
}

func IsExpired(expiresAt time.Time, now time.Time) bool {
	return !now.Before(expiresAt)
}

func ValidateUpload(input UploadInput, cfg UploadConfig) (EntryKind, error) {
	if cfg.MaxBytes <= 0 {
		return "", fmt.Errorf("%w: invalid upload configuration", ErrInvalidUpload)
	}
	if strings.TrimSpace(input.Filename) == "" {
		return "", fmt.Errorf("%w: filename required", ErrInvalidUpload)
	}
	if input.SizeBytes < 0 {
		return "", fmt.Errorf("%w: size must be non-negative", ErrInvalidUpload)
	}
	if input.SizeBytes > cfg.MaxBytes {
		return "", ErrUploadTooLarge
	}
	mimeType := strings.ToLower(strings.TrimSpace(input.MIMEType))
	if strings.HasPrefix(mimeType, "image/") && isSupportedImageMIME(mimeType) {
		return EntryKindImage, nil
	}
	return EntryKindFile, nil
}

func DeriveDisplayTitle(input EntryInput) string {
	switch input.Kind {
	case EntryKindURL:
		if strings.TrimSpace(input.URL) != "" {
			return truncateTitle(strings.TrimSpace(input.URL))
		}
	case EntryKindImage, EntryKindFile:
		if strings.TrimSpace(input.Filename) != "" {
			return truncateTitle(path.Base(strings.TrimSpace(input.Filename)))
		}
	case EntryKindText:
		fallthrough
	default:
		collapsed := strings.Join(strings.Fields(input.Body), " ")
		if collapsed != "" {
			return truncateTitle(collapsed)
		}
		return "Untitled text"
	}
	return "Untitled entry"
}

func ChooseQRPayload(entry EntrySummary, opts QROptions) (QRDecision, error) {
	if opts.Direct {
		payload, ok := directPayload(entry)
		if !ok {
			return QRDecision{}, ErrQRUnavailable
		}
		maxBytes := opts.DirectMaxBytes
		if maxBytes <= 0 {
			maxBytes = 512
		}
		if len([]byte(payload)) > maxBytes {
			return QRDecision{}, fmt.Errorf("%w: direct payload too large", ErrQRUnavailable)
		}
		return QRDecision{Mode: QRModeDirect, Payload: payload}, nil
	}

	if !entry.ShareEnabled || strings.TrimSpace(entry.ShareToken) == "" {
		return QRDecision{}, fmt.Errorf("%w: share link required", ErrQRUnavailable)
	}
	base := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	if base == "" {
		base = "/"
	}
	if base == "/" {
		return QRDecision{Mode: QRModeURL, Payload: "/s/" + url.PathEscape(entry.ShareToken)}, nil
	}
	return QRDecision{Mode: QRModeURL, Payload: base + "/s/" + url.PathEscape(entry.ShareToken)}, nil
}

func ShouldGenerateThumbnail(mimeType string) bool {
	return isSupportedImageMIME(strings.ToLower(strings.TrimSpace(mimeType)))
}

func CleanupCandidates[T interface{ Expiration() time.Time }](entries []T, now time.Time) []T {
	out := make([]T, 0, len(entries))
	for _, entry := range entries {
		if IsExpired(entry.Expiration(), now) {
			out = append(out, entry)
		}
	}
	return out
}

func isSupportedImageMIME(mimeType string) bool {
	switch mimeType {
	case "image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp":
		return true
	default:
		return false
	}
}

func directPayload(entry EntrySummary) (string, bool) {
	switch entry.Kind {
	case EntryKindText:
		return entry.Body, entry.Body != ""
	case EntryKindURL:
		if entry.URL != "" {
			return entry.URL, true
		}
		return entry.Body, entry.Body != ""
	default:
		return "", false
	}
}

func truncateTitle(input string) string {
	const maxRunes = 80
	if utf8.RuneCountInString(input) <= maxRunes {
		return input
	}
	runes := []rune(input)
	return string(runes[:maxRunes-1]) + "…"
}

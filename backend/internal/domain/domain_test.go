package domain

import (
	"strings"
	"testing"
	"time"
)

func TestClassifyText(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  EntryKind
	}{
		{name: "plain text", input: "hello world", want: EntryKindText},
		{name: "https url", input: "https://example.com/a?q=1", want: EntryKindURL},
		{name: "http url with spaces", input: "  http://example.com  ", want: EntryKindURL},
		{name: "domain without scheme stays text", input: "example.com", want: EntryKindText},
		{name: "javascript rejected", input: "javascript:alert(1)", want: EntryKindText},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClassifyText(tt.input); got != tt.want {
				t.Fatalf("ClassifyText() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeURL(t *testing.T) {
	got, err := NormalizeURL(" HTTPS://Example.com/a path?q=1 ")
	if err != nil {
		t.Fatalf("NormalizeURL() error = %v", err)
	}
	if got != "https://Example.com/a%20path?q=1" {
		t.Fatalf("NormalizeURL() = %q", got)
	}

	if _, err := NormalizeURL("ftp://example.com/file"); err == nil {
		t.Fatal("NormalizeURL() accepted unsupported scheme")
	}
}

func TestValidateRetention(t *testing.T) {
	cfg := RetentionConfig{
		Default: 24 * time.Hour,
		Max:     30 * 24 * time.Hour,
		Presets: []time.Duration{
			10 * time.Minute,
			time.Hour,
			24 * time.Hour,
			7 * 24 * time.Hour,
		},
	}

	got, err := ValidateRetention(0, cfg)
	if err != nil {
		t.Fatalf("ValidateRetention(default) error = %v", err)
	}
	if got != 24*time.Hour {
		t.Fatalf("ValidateRetention(default) = %v", got)
	}

	got, err = ValidateRetention(time.Hour, cfg)
	if err != nil {
		t.Fatalf("ValidateRetention(preset) error = %v", err)
	}
	if got != time.Hour {
		t.Fatalf("ValidateRetention(preset) = %v", got)
	}

	if _, err := ValidateRetention(90*time.Minute, cfg); err == nil {
		t.Fatal("ValidateRetention accepted non-preset duration")
	}

	if _, err := ValidateRetention(31*24*time.Hour, cfg); err == nil {
		t.Fatal("ValidateRetention accepted duration above max")
	}
}

func TestCalculateExpiryAndExpiration(t *testing.T) {
	created := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	expires := CalculateExpiry(created, time.Hour)
	if want := created.Add(time.Hour); !expires.Equal(want) {
		t.Fatalf("CalculateExpiry() = %s, want %s", expires, want)
	}
	if IsExpired(expires, expires.Add(-time.Nanosecond)) {
		t.Fatal("entry expired before expires_at")
	}
	if !IsExpired(expires, expires) {
		t.Fatal("entry not expired at expires_at")
	}
}

func TestValidateUpload(t *testing.T) {
	cfg := UploadConfig{MaxBytes: 25 * 1024 * 1024}

	tests := []struct {
		name string
		in   UploadInput
		want EntryKind
	}{
		{name: "png image", in: UploadInput{Filename: "screen.png", MIMEType: "image/png", SizeBytes: 1024}, want: EntryKindImage},
		{name: "generic file", in: UploadInput{Filename: "notes.pdf", MIMEType: "application/pdf", SizeBytes: 2048}, want: EntryKindFile},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateUpload(tt.in, cfg)
			if err != nil {
				t.Fatalf("ValidateUpload() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("ValidateUpload() = %q, want %q", got, tt.want)
			}
		})
	}

	if _, err := ValidateUpload(UploadInput{Filename: "huge.bin", MIMEType: "application/octet-stream", SizeBytes: cfg.MaxBytes + 1}, cfg); err == nil {
		t.Fatal("ValidateUpload accepted oversized upload")
	}
	if _, err := ValidateUpload(UploadInput{Filename: "", MIMEType: "application/octet-stream", SizeBytes: 1}, cfg); err == nil {
		t.Fatal("ValidateUpload accepted empty filename")
	}
}

func TestDeriveDisplayTitle(t *testing.T) {
	tests := []struct {
		name string
		in   EntryInput
		want string
	}{
		{name: "text trims and collapses", in: EntryInput{Kind: EntryKindText, Body: "  hello\nworld  "}, want: "hello world"},
		{name: "url uses url", in: EntryInput{Kind: EntryKindURL, URL: "https://example.com/path"}, want: "https://example.com/path"},
		{name: "file uses filename", in: EntryInput{Kind: EntryKindFile, Filename: "report.pdf"}, want: "report.pdf"},
		{name: "empty text fallback", in: EntryInput{Kind: EntryKindText, Body: "   "}, want: "Untitled text"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DeriveDisplayTitle(tt.in); got != tt.want {
				t.Fatalf("DeriveDisplayTitle() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestChooseQRPayload(t *testing.T) {
	entry := EntrySummary{ID: "01JTEST", Kind: EntryKindText, Body: "hello", ShareToken: "token123", ShareEnabled: true}

	got, err := ChooseQRPayload(entry, QROptions{BaseURL: "https://stash.test", Direct: false, DirectMaxBytes: 128})
	if err != nil {
		t.Fatalf("ChooseQRPayload(url) error = %v", err)
	}
	if got.Mode != QRModeURL || got.Payload != "https://stash.test/s/token123" {
		t.Fatalf("ChooseQRPayload(url) = %#v", got)
	}

	got, err = ChooseQRPayload(entry, QROptions{BaseURL: "https://stash.test", Direct: true, DirectMaxBytes: 128})
	if err != nil {
		t.Fatalf("ChooseQRPayload(direct) error = %v", err)
	}
	if got.Mode != QRModeDirect || got.Payload != "hello" {
		t.Fatalf("ChooseQRPayload(direct) = %#v", got)
	}

	longEntry := entry
	longEntry.Body = strings.Repeat("x", 129)
	if _, err := ChooseQRPayload(longEntry, QROptions{BaseURL: "https://stash.test", Direct: true, DirectMaxBytes: 128}); err == nil {
		t.Fatal("ChooseQRPayload accepted oversized direct payload")
	}
}

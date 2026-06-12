package httpapi_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/mjmarrazzo/stash/backend/internal/app"
	"github.com/mjmarrazzo/stash/backend/internal/blob"
	"github.com/mjmarrazzo/stash/backend/internal/domain"
	httpapi "github.com/mjmarrazzo/stash/backend/internal/http"
	"github.com/mjmarrazzo/stash/backend/internal/sqlite"
	"github.com/mjmarrazzo/stash/backend/internal/thumb"
)

func TestAnonymousTextEntryLifecycle(t *testing.T) {
	e, cleanup := newTestServer(t, false)
	defer cleanup()

	res := doJSON(t, e, http.MethodPost, "/api/entries/text", map[string]any{
		"body":      "hello world",
		"retention": "1h",
	}, nil)
	if res.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", res.Code, res.Body.String())
	}
	var created map[string]any
	decodeJSON(t, res.Body, &created)
	id := created["id"].(string)

	res = doJSON(t, e, http.MethodGet, "/api/entries", nil, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("list status = %d body=%s", res.Code, res.Body.String())
	}
	var list struct {
		Entries []map[string]any `json:"entries"`
	}
	decodeJSON(t, res.Body, &list)
	if len(list.Entries) != 1 || list.Entries[0]["id"] != id {
		t.Fatalf("list = %#v", list)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/entries/"+id+"/content", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "hello world" {
		t.Fatalf("content status=%d body=%q", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/entries/"+id, nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuthRequiredSession(t *testing.T) {
	e, cleanup := newTestServer(t, true)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/entries", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth status = %d", rec.Code)
	}

	login := doJSON(t, e, http.MethodPost, "/api/session", map[string]any{"secret": "secret"}, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("login returned no cookies")
	}

	req = httptest.NewRequest(http.MethodGet, "/api/entries", nil)
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated list status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestUploadShareHealthAndStatus(t *testing.T) {
	e, cleanup := newTestServer(t, false)
	defer cleanup()

	var img bytes.Buffer
	png.Encode(&img, solidImage())
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("retention", "1h")
	part, err := writer.CreateFormFile("file", "screen.png")
	if err != nil {
		t.Fatalf("CreateFormFile() error = %v", err)
	}
	if _, err := io.Copy(part, bytes.NewReader(img.Bytes())); err != nil {
		t.Fatalf("copy multipart error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/entries/upload", &body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	decodeJSON(t, rec.Body, &created)
	id := created["id"].(string)
	if created["type"] != "image" {
		t.Fatalf("type = %v", created["type"])
	}

	share := doJSON(t, e, http.MethodPost, "/api/entries/"+id+"/share", nil, nil)
	if share.Code != http.StatusOK {
		t.Fatalf("share status=%d body=%s", share.Code, share.Body.String())
	}
	var shareBody map[string]string
	decodeJSON(t, share.Body, &shareBody)
	if shareBody["token"] == "" || !strings.Contains(shareBody["shareUrl"], "/s/") {
		t.Fatalf("share body = %#v", shareBody)
	}

	req = httptest.NewRequest(http.MethodGet, "/s/"+shareBody["token"], nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("shared entry status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/entries/"+id+"/thumbnail", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("thumbnail status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status=%d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "activeEntries") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func newTestServer(t *testing.T, authRequired bool) (*echo.Echo, func()) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sqlite.Open(ctx, filepath.Join(dir, "stash.db"))
	if err != nil {
		t.Fatalf("sqlite.Open() error = %v", err)
	}
	repo := sqlite.NewRepository(db)
	svc := app.NewService(app.ServiceConfig{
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
		PublicURL:             "http://stash.test",
		ShareLinksEnabled:     true,
		ThumbnailMaxDimension: 128,
	}, repo, blob.NewStore(filepath.Join(dir, "blobs")), thumb.Generator{}, fixedClock{now: time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)}, sequenceTokens{})

	server := httpapi.NewServer(svc, httpapi.Config{
		AuthRequired:      authRequired,
		AuthSecret:        "secret",
		PublicURL:         "http://stash.test",
		MaxUploadBytes:    25 * 1024 * 1024,
		ShareLinksEnabled: true,
	})
	return server, func() { _ = db.Close() }
}

func doJSON(t *testing.T, e *echo.Echo, method string, path string, body any, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		var buf bytes.Buffer
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("Encode() error = %v", err)
		}
		reader = &buf
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func decodeJSON(t *testing.T, reader io.Reader, out any) {
	t.Helper()
	if err := json.NewDecoder(reader).Decode(out); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
}

func solidImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{G: 255, A: 255})
		}
	}
	return img
}

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

type sequenceTokens struct {
	next int
}

func (s sequenceTokens) NewToken() (string, error) {
	s.next++
	return "tokentest", nil
}

var _ = sql.ErrNoRows

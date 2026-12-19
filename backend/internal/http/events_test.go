package httpapi_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/app"
	"github.com/mjmarrazzo/stash/backend/internal/blob"
	"github.com/mjmarrazzo/stash/backend/internal/domain"
	httpapi "github.com/mjmarrazzo/stash/backend/internal/http"
	"github.com/mjmarrazzo/stash/backend/internal/sqlite"
	"github.com/mjmarrazzo/stash/backend/internal/thumb"
)

func TestEntryEvents(t *testing.T) {
	dir := t.TempDir()
	db, err := sqlite.Open(t.Context(), filepath.Join(dir, "stash.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := sqlite.NewRepository(db)
	svc := app.NewService(app.ServiceConfig{
		Retention:         domain.RetentionConfig{Default: time.Hour, Max: time.Hour},
		ShareLinksEnabled: true,
	}, repo, blob.NewStore(dir), thumb.Generator{}, app.SystemClock{}, app.CryptoTokenGenerator{})
	server := httptest.NewServer(httpapi.NewServer(svc, httpapi.Config{AuthRequired: true, APIToken: "test"}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	var jobs sync.WaitGroup
	jobs.Go(func() { svc.WatchExpirations(ctx, repo.NextExpiry) })
	defer func() {
		cancel()
		jobs.Wait()
	}()

	request := func(method, path, body string, auth bool, want int) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.Header.Set("Authorization", "Bearer test")
		}
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != want {
			resp.Body.Close()
			t.Fatalf("%s %s: got %d, want %d", method, path, resp.StatusCode, want)
		}
		return resp
	}
	request("GET", "/api/events", "", false, 401).Body.Close()

	var readers []*bufio.Reader
	for range 2 {
		resp := request("GET", "/api/events", "", true, 200)
		defer resp.Body.Close()
		if resp.Header.Get("Content-Type") != "text/event-stream" || resp.Header.Get("X-Accel-Buffering") != "no" {
			t.Fatalf("unexpected stream headers %v", resp.Header)
		}
		readers = append(readers, bufio.NewReader(resp.Body))
	}
	expectEvent := func(event string) {
		t.Helper()
		for _, reader := range readers {
			for _, want := range []string{"data: " + event + "\n", "\n"} {
				got, err := reader.ReadString('\n')
				if err != nil || got != want {
					t.Fatalf("want %q, got %q: %v", want, got, err)
				}
			}
		}
	}
	expectEvent("ready")
	request("POST", "/api/entries/text", `{"body":""}`, true, 400).Body.Close()
	res := request("POST", "/api/entries/text", `{"body":"private text"}`, true, 201)
	var entry app.Entry
	if err := json.NewDecoder(res.Body).Decode(&entry); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	expectEvent("changed")
	path := "/api/entries/" + entry.ID
	request("POST", path+"/share", "", true, 200).Body.Close()
	expectEvent("changed")
	request("DELETE", path+"/share", "", true, 204).Body.Close()
	expectEvent("changed")
	request("DELETE", path, "", true, 204).Body.Close()
	expectEvent("changed")

	// No cleanup job runs here. The stream must wake at logical expiry.
	short := request("POST", "/api/entries/text", `{"body":"brief","retention":"300ms"}`, true, 201)
	if err := json.NewDecoder(short.Body).Decode(&entry); err != nil {
		t.Fatal(err)
	}
	short.Body.Close()
	expectEvent("changed")
	expectEvent("changed")
	request("GET", "/api/entries/"+entry.ID, "", true, 404).Body.Close()
}

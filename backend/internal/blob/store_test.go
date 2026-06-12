package blob_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/mjmarrazzo/stash/backend/internal/blob"
)

func TestStoreWriteReadDelete(t *testing.T) {
	ctx := context.Background()
	store := blob.NewStore(t.TempDir())

	key, err := store.Write(ctx, "01JTESTBLOB", "originals", strings.NewReader("hello"), "unsafe/name.txt")
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if strings.Contains(key, "unsafe") || strings.Contains(key, "name.txt") {
		t.Fatalf("blob key used original filename: %q", key)
	}

	rc, info, err := store.Open(ctx, key)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer rc.Close()
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if string(body) != "hello" {
		t.Fatalf("body = %q", body)
	}
	if info.SizeBytes != 5 {
		t.Fatalf("SizeBytes = %d", info.SizeBytes)
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, _, err := store.Open(ctx, key); err == nil {
		t.Fatal("Open() returned deleted blob")
	}
}

func TestStoreDeleteMissingIsIdempotent(t *testing.T) {
	store := blob.NewStore(t.TempDir())
	if err := store.Delete(context.Background(), "originals/01/01Jmissing"); err != nil {
		t.Fatalf("Delete(missing) error = %v", err)
	}
}

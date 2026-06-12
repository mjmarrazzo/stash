package blob

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mjmarrazzo/stash/backend/internal/app"
)

type Store struct {
	root string
}

func NewStore(root string) *Store {
	return &Store{root: root}
}

func (s *Store) Write(ctx context.Context, entryID string, bucket string, src io.Reader, _ string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	entryID = sanitizeSegment(entryID)
	bucket = sanitizeSegment(bucket)
	if entryID == "" || bucket == "" {
		return "", fmt.Errorf("invalid blob key inputs")
	}
	prefix := entryID
	if len(prefix) > 4 {
		prefix = prefix[:4]
	}
	key := filepath.ToSlash(filepath.Join(bucket, prefix[:2], prefix, entryID))
	finalPath, err := s.pathForKey(key)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(finalPath), ".tmp-*")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := io.Copy(tmp, src); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return "", err
	}
	return key, nil
}

func (s *Store) Open(ctx context.Context, key string) (io.ReadCloser, app.BlobInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, app.BlobInfo{}, err
	}
	path, err := s.pathForKey(key)
	if err != nil {
		return nil, app.BlobInfo{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, app.BlobInfo{}, err
	}
	stat, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, app.BlobInfo{}, err
	}
	return file, app.BlobInfo{Key: key, SizeBytes: stat.Size()}, nil
}

func (s *Store) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := s.pathForKey(key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *Store) pathForKey(key string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(key))
	if clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", fmt.Errorf("invalid blob key")
	}
	return filepath.Join(s.root, clean), nil
}

func sanitizeSegment(input string) string {
	input = strings.TrimSpace(input)
	var b strings.Builder
	for _, r := range input {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune(r)
		}
	}
	return b.String()
}

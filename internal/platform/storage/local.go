package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// LocalStore persists blobs on the local filesystem.
type LocalStore struct {
	baseDir string
}

func NewLocalStore(baseDir string) *LocalStore {
	if baseDir == "" {
		baseDir = "data/uploads"
	}
	return &LocalStore{baseDir: baseDir}
}

func (s *LocalStore) absPath(key string) (string, error) {
	key, err := normalizeKey(key)
	if err != nil {
		return "", err
	}
	return filepath.Join(s.baseDir, filepath.FromSlash(key)), nil
}

func (s *LocalStore) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_ = ctx
	abs, err := s.absPath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return fmt.Errorf("mkdir storage: %w", err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read upload: %w", err)
	}
	if err := os.WriteFile(abs, data, 0o600); err != nil {
		return fmt.Errorf("write storage: %w", err)
	}
	return nil
}

func (s *LocalStore) Get(ctx context.Context, key string) (*StoredObject, error) {
	_ = ctx
	abs, err := s.absPath(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	return &StoredObject{
		Reader: f,
		Info: ObjectInfo{
			Size:    info.Size(),
			ModTime: info.ModTime().UTC(),
		},
	}, nil
}

func (s *LocalStore) Delete(ctx context.Context, key string) error {
	_ = ctx
	abs, err := s.absPath(key)
	if err != nil {
		return err
	}
	err = os.Remove(abs)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *LocalStore) LocalPath(ctx context.Context, key string) (string, func(), error) {
	_ = ctx
	abs, err := s.absPath(key)
	if err != nil {
		return "", nil, err
	}
	if _, err := os.Stat(abs); err != nil {
		if os.IsNotExist(err) {
			return "", nil, ErrNotFound
		}
		return "", nil, err
	}
	return abs, func() {}, nil
}

// memorySeeker wraps bytes for R2 and small in-memory reads.
type memorySeeker struct {
	*bytes.Reader
	closer io.Closer
}

func (m *memorySeeker) Close() error {
	if m.closer != nil {
		return m.closer.Close()
	}
	return nil
}

func newMemoryObject(data []byte, info ObjectInfo, closer io.Closer) *StoredObject {
	return &StoredObject{
		Reader: &memorySeeker{Reader: bytes.NewReader(data), closer: closer},
		Info:   info,
	}
}

func modTimeOrNow(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now().UTC()
	}
	return t.UTC()
}

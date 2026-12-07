package storage

import (
	"context"
	"io"
	"time"
)

// ObjectInfo describes a stored blob.
type ObjectInfo struct {
	Size        int64
	ContentType string
	ModTime     time.Time
}

// StoredObject is a seekable blob for HTTP serving and PDF embedding.
type StoredObject struct {
	Reader io.ReadSeekCloser
	Info   ObjectInfo
}

// BlobStore persists user-uploaded files. Keys are logical paths without env prefix
// (e.g. orgs/{orgID}/subjects/{uuid}); the driver adds STORAGE_R2_KEY_PREFIX in R2.
type BlobStore interface {
	Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (*StoredObject, error)
	Delete(ctx context.Context, key string) error
	// LocalPath returns a filesystem path for libraries that require one (gofpdf).
	// cleanup must be called when done; it may be a no-op for local storage.
	LocalPath(ctx context.Context, key string) (path string, cleanup func(), err error)
}

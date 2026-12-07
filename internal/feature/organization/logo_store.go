package organization

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
	"github.com/google/uuid"
)

const (
	orgLogoMaxBytes  = 2 << 20 // 2 MiB
	orgLogoNamespace = "org-logos"
)

var (
	ErrInvalidOrgLogo  = errors.New("invalid org logo file")
	ErrOrgLogoTooLarge = errors.New("org logo file too large")
	ErrNoOrgLogo       = errors.New("no org logo")
)

var allowedOrgLogoMIME = map[string]struct{}{
	"image/png":  {},
	"image/jpeg": {},
}

// OrgLogoStore persists organization logos under orgs/{orgID}/org-logos/{uuid}.
type OrgLogoStore struct {
	blobs storage.BlobStore
}

func NewOrgLogoStore(blobs storage.BlobStore) *OrgLogoStore {
	return &OrgLogoStore{blobs: blobs}
}

func (s *OrgLogoStore) Save(ctx context.Context, orgID string, content io.Reader, size int64) (key string, err error) {
	if s.blobs == nil {
		return "", errors.New("logo store not configured")
	}
	if size > orgLogoMaxBytes {
		return "", ErrOrgLogoTooLarge
	}
	limited := io.LimitReader(content, orgLogoMaxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("read org logo: %w", err)
	}
	if int64(len(data)) > orgLogoMaxBytes {
		return "", ErrOrgLogoTooLarge
	}
	mime := http.DetectContentType(data)
	if _, ok := allowedOrgLogoMIME[mime]; !ok {
		return "", ErrInvalidOrgLogo
	}
	if !validOrgLogoMagic(data, mime) {
		return "", ErrInvalidOrgLogo
	}

	key = storage.OrgObjectKey(orgID, orgLogoNamespace, uuid.NewString())
	if err := s.blobs.Put(ctx, key, bytes.NewReader(data), int64(len(data)), mime); err != nil {
		return "", fmt.Errorf("store org logo: %w", err)
	}
	return key, nil
}

func (s *OrgLogoStore) Open(ctx context.Context, orgID, key string) (*storage.StoredObject, error) {
	if key == "" {
		return nil, ErrNoOrgLogo
	}
	if err := storage.ValidateOrgKey(key, orgID); err != nil {
		return nil, ErrInvalidOrgLogo
	}
	obj, err := s.blobs.Get(ctx, key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrNoOrgLogo
		}
		return nil, err
	}
	return obj, nil
}

func (s *OrgLogoStore) Remove(ctx context.Context, orgID, key string) error {
	if key == "" {
		return nil
	}
	if err := storage.ValidateOrgKey(key, orgID); err != nil {
		return err
	}
	return s.blobs.Delete(ctx, key)
}

// LocalPath resolves a stored key to a filesystem path for gofpdf.
func (s *OrgLogoStore) LocalPath(ctx context.Context, orgID, key string) (string, func(), error) {
	if strings.TrimSpace(key) == "" || s.blobs == nil {
		return "", nil, ErrNoOrgLogo
	}
	if err := storage.ValidateOrgKey(key, orgID); err != nil {
		return "", nil, err
	}
	return s.blobs.LocalPath(ctx, key)
}

func validOrgLogoMagic(data []byte, mime string) bool {
	switch mime {
	case "image/png":
		return len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a})
	case "image/jpeg":
		return len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff
	default:
		return false
	}
}

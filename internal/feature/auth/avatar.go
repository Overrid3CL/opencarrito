package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
	"github.com/google/uuid"
)

const (
	avatarMaxBytes     = 5 << 20 // 5 MiB
	avatarNamespace    = "avatars"
)

var (
	ErrInvalidAvatar  = errors.New("invalid avatar file")
	ErrAvatarTooLarge = errors.New("avatar file too large")
	ErrNoAvatar       = errors.New("no avatar")
)

var allowedAvatarMIME = map[string]struct{}{
	"image/png":  {},
	"image/jpeg": {},
	"image/webp": {},
}

// AvatarStore persists user avatars under users/{userID}/avatars/{uuid}.
type AvatarStore struct {
	blobs storage.BlobStore
}

func NewAvatarStore(blobs storage.BlobStore) *AvatarStore {
	return &AvatarStore{blobs: blobs}
}

func (s *AvatarStore) Save(ctx context.Context, userID string, content io.Reader, size int64) (key string, err error) {
	if s.blobs == nil {
		return "", errors.New("avatar store not configured")
	}
	if size > avatarMaxBytes {
		return "", ErrAvatarTooLarge
	}
	limited := io.LimitReader(content, avatarMaxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("read avatar: %w", err)
	}
	if int64(len(data)) > avatarMaxBytes {
		return "", ErrAvatarTooLarge
	}
	mime := http.DetectContentType(data)
	if _, ok := allowedAvatarMIME[mime]; !ok {
		return "", ErrInvalidAvatar
	}
	if !validImageMagic(data, mime) {
		return "", ErrInvalidAvatar
	}

	key = storage.UserObjectKey(userID, avatarNamespace, uuid.NewString())
	if err := s.blobs.Put(ctx, key, bytes.NewReader(data), int64(len(data)), mime); err != nil {
		return "", fmt.Errorf("store avatar: %w", err)
	}
	return key, nil
}

func (s *AvatarStore) Open(ctx context.Context, userID, key string) (*storage.StoredObject, error) {
	if key == "" {
		return nil, ErrNoAvatar
	}
	if err := storage.ValidateUserKey(key, userID); err != nil {
		return nil, ErrInvalidAvatar
	}
	obj, err := s.blobs.Get(ctx, key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrNoAvatar
		}
		return nil, err
	}
	return obj, nil
}

func (s *AvatarStore) Remove(ctx context.Context, userID, key string) error {
	if key == "" {
		return nil
	}
	if err := storage.ValidateUserKey(key, userID); err != nil {
		return err
	}
	return s.blobs.Delete(ctx, key)
}

func validImageMagic(data []byte, mime string) bool {
	switch mime {
	case "image/png":
		return len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a})
	case "image/jpeg":
		return len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff
	case "image/webp":
		return len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP"))
	default:
		return false
	}
}

func allowedAvatarExtension(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
		return true
	default:
		return false
	}
}

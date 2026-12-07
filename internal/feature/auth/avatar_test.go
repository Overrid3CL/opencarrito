package auth

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
)

func minimalPNG() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
		0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
		0x42, 0x60, 0x82,
	}
}

func TestAvatarStore_SaveAndOpen(t *testing.T) {
	store := NewAvatarStore(storage.NewLocalStore(t.TempDir()))
	ctx := context.Background()
	userID := "user-1"

	key, err := store.Save(ctx, userID, bytes.NewReader(minimalPNG()), int64(len(minimalPNG())))
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if !strings.HasPrefix(key, "users/user-1/avatars/") {
		t.Fatalf("key: %q", key)
	}

	obj, err := store.Open(ctx, userID, key)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	obj.Reader.Close()

	if err := store.Remove(ctx, userID, key); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := store.Open(ctx, userID, key); err != ErrNoAvatar {
		t.Fatalf("expected ErrNoAvatar, got %v", err)
	}
}

func TestAvatarStore_RejectsOversize(t *testing.T) {
	store := NewAvatarStore(storage.NewLocalStore(t.TempDir()))
	big := bytes.Repeat([]byte{0}, avatarMaxBytes+1)
	_, err := store.Save(context.Background(), "user-1", bytes.NewReader(big), int64(len(big)))
	if err != ErrAvatarTooLarge {
		t.Fatalf("expected ErrAvatarTooLarge, got %v", err)
	}
}

func TestAvatarStore_RejectsInvalidType(t *testing.T) {
	store := NewAvatarStore(storage.NewLocalStore(t.TempDir()))
	_, err := store.Save(context.Background(), "user-1", strings.NewReader("not an image"), 12)
	if err != ErrInvalidAvatar {
		t.Fatalf("expected ErrInvalidAvatar, got %v", err)
	}
}

func TestAllowedAvatarExtension(t *testing.T) {
	if !allowedAvatarExtension("photo.PNG") {
		t.Fatal("expected png allowed")
	}
	if allowedAvatarExtension("doc.pdf") {
		t.Fatal("expected pdf rejected")
	}
}

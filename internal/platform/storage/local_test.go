package storage

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

func TestLocalStore_PutGetDelete(t *testing.T) {
	store := NewLocalStore(t.TempDir())
	ctx := context.Background()
	key := OrgObjectKey("org-1", "subjects", "file-1")

	if err := store.Put(ctx, key, strings.NewReader("hello"), 5, "text/plain"); err != nil {
		t.Fatalf("put: %v", err)
	}
	obj, err := store.Get(ctx, key)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	data, err := ioReadAll(obj.Reader)
	// Cerrar antes de Delete: en Windows no se puede borrar un archivo abierto.
	if cerr := obj.Reader.Close(); cerr != nil {
		t.Fatalf("close: %v", cerr)
	}
	if err != nil || string(data) != "hello" {
		t.Fatalf("read: %q err=%v", data, err)
	}
	path, cleanup, err := store.LocalPath(ctx, key)
	if err != nil {
		t.Fatalf("local path: %v", err)
	}
	cleanup()
	if path == "" {
		t.Fatal("expected local path")
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Get(ctx, key); err == nil {
		t.Fatal("expected missing object")
	}
}

func TestValidateOrgKey(t *testing.T) {
	key := OrgObjectKey("org-1", "work", "abc")
	if err := ValidateOrgKey(key, "org-1"); err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if err := ValidateOrgKey(key, "org-2"); err == nil {
		t.Fatal("expected org mismatch error")
	}
	if err := ValidateOrgKey("../etc/passwd", "org-1"); err == nil {
		t.Fatal("expected traversal rejection")
	}
}

func TestValidateUserKey(t *testing.T) {
	key := UserObjectKey("user-1", "avatars", "abc")
	if err := ValidateUserKey(key, "user-1"); err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if err := ValidateUserKey(key, "user-2"); err == nil {
		t.Fatal("expected user mismatch error")
	}
}

func ioReadAll(r io.Reader) ([]byte, error) {
	var buf bytes.Buffer
	_, err := buf.ReadFrom(r)
	return buf.Bytes(), err
}

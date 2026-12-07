package auth

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/security"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
)

func TestHandler_UploadAvatar_Success(t *testing.T) {
	repo := newMockRepo()
	dir := t.TempDir()
	cfg := testConfig()
	svc := NewServiceWithAvatar(repo, nil, nil, nil, cfg, NewAvatarStore(storage.NewLocalStore(dir)))
	sess := session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test", TTL: time.Hour}}, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, &WorkOSAuthenticator{})

	u, _ := svc.Register(nil, "user@test.com", "password1")
	body, contentType := multipartAvatar(t, "avatar.png", minimalPNG())

	req := httptest.NewRequest(http.MethodPost, "/account/avatar", body)
	req.Header.Set("Content-Type", contentType)
	req = req.WithContext(security.ContextWithToken(authctx.WithUser(req.Context(), authctx.User{ID: u.ID, Email: u.Email}), "csrf"))
	rec := httptest.NewRecorder()

	h.UploadAvatar(rec, req)

	if rec.Code != http.StatusFound && rec.Code != http.StatusOK {
		t.Fatalf("status: got %d", rec.Code)
	}
	if !svc.HasAvatar(nil, u.ID) {
		t.Fatal("expected avatar saved")
	}
}

func TestHandler_UploadAvatar_RejectsLargeFile(t *testing.T) {
	repo := newMockRepo()
	dir := t.TempDir()
	cfg := testConfig()
	svc := NewServiceWithAvatar(repo, nil, nil, nil, cfg, NewAvatarStore(storage.NewLocalStore(dir)))
	sess := session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test"}}, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, &WorkOSAuthenticator{})

	u, _ := svc.Register(nil, "user@test.com", "password1")
	big := bytes.Repeat([]byte{'a'}, avatarMaxBytes+10)
	body, contentType := multipartAvatar(t, "big.png", big)

	req := httptest.NewRequest(http.MethodPost, "/account/avatar", body)
	req.Header.Set("Content-Type", contentType)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: u.ID}))
	rec := httptest.NewRecorder()

	h.UploadAvatar(rec, req)

	loc := rec.Header().Get("Location")
	if rec.Code != http.StatusFound && rec.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d", rec.Code)
	}
	if rec.Code == http.StatusFound && !bytes.Contains([]byte(loc), []byte("avatar_size")) {
		t.Fatalf("location: %q", loc)
	}
}

func TestHandler_ServeAvatar_RequiresAuth(t *testing.T) {
	repo := newMockRepo()
	cfg := testConfig()
	svc := NewServiceWithAvatar(repo, nil, nil, nil, cfg, NewAvatarStore(storage.NewLocalStore(t.TempDir())))
	sess := session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test"}}, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, &WorkOSAuthenticator{})

	req := httptest.NewRequest(http.MethodGet, "/account/avatar", nil)
	rec := httptest.NewRecorder()
	h.ServeAvatar(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("expected redirect to login, got %d", rec.Code)
	}
}

func TestHandler_ServeAvatar_Ownership(t *testing.T) {
	repo := newMockRepo()
	dir := t.TempDir()
	cfg := testConfig()
	svc := NewServiceWithAvatar(repo, nil, nil, nil, cfg, NewAvatarStore(storage.NewLocalStore(dir)))
	sess := session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test"}}, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, &WorkOSAuthenticator{})

	u, _ := svc.Register(nil, "user@test.com", "password1")
	if err := svc.SaveAvatar(nil, u.ID, bytes.NewReader(minimalPNG()), int64(len(minimalPNG()))); err != nil {
		t.Fatalf("save avatar: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/account/avatar", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: u.ID}))
	rec := httptest.NewRecorder()
	h.ServeAvatar(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct == "" || ct == "text/plain; charset=utf-8" {
		t.Fatalf("content-type: %q", ct)
	}
}

func multipartAvatar(t *testing.T, filename string, data []byte) (io.Reader, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("avatar", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, w.FormDataContentType()
}

package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestStore_SetGetRoundTrip(t *testing.T) {
	backend := NewMemoryBackend()
	store := NewStore(config.Config{
		Session: config.SessionConfig{
			Secret: "test-session-secret-key-32bytes!",
			TTL:    time.Hour,
		},
	}, backend)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	store.Set(rec, req, "user-123")

	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}

	rec = httptest.NewRecorder()
	got, ok := store.Get(req)
	if !ok {
		t.Fatal("expected valid session")
	}
	if got.UserID != "user-123" {
		t.Fatalf("user id: got %q", got.UserID)
	}
}

func TestStore_Get_InvalidCookie(t *testing.T) {
	store := NewStore(config.Config{Session: config.SessionConfig{Secret: "test-secret"}}, NewMemoryBackend())
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: CookieName(), Value: "invalid.token.here"})
	if _, ok := store.Get(req); ok {
		t.Fatal("expected invalid session")
	}
}

func TestStore_ClearRevokesSession(t *testing.T) {
	backend := NewMemoryBackend()
	store := NewStore(config.Config{Session: config.SessionConfig{Secret: "test-secret", TTL: time.Hour}}, backend)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	store.Set(rec, req, "user-1")
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}

	rec = httptest.NewRecorder()
	store.Clear(rec, req)

	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range rec.Result().Cookies() {
		req2.AddCookie(c)
	}
	req2.AddCookie(&http.Cookie{Name: CookieName(), Value: ""})
	if _, ok := store.Get(req); ok {
		t.Fatal("expected session revoked after clear")
	}
}

type ipCaptureBackend struct {
	Backend
	ip string
}

func (b *ipCaptureBackend) Create(ctx context.Context, userID, tokenHash, ip, ua string, expiresAt time.Time) (Record, error) {
	b.ip = ip
	return b.Backend.Create(ctx, userID, tokenHash, ip, ua, expiresAt)
}

func TestStore_Set_UsesClientIPNotForwardedFor(t *testing.T) {
	backend := &ipCaptureBackend{Backend: NewMemoryBackend()}
	store := NewStore(config.Config{Session: config.SessionConfig{Secret: "test-secret", TTL: time.Hour}}, backend)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.5:4321"
	req.Header.Set("X-Forwarded-For", "9.9.9.9")
	store.Set(httptest.NewRecorder(), req, "user-1")
	if backend.ip != "10.0.0.5" {
		t.Fatalf("ip=%q, want RemoteAddr host (X-Forwarded-For debe ignorarse)", backend.ip)
	}

	req.Header.Set("CF-Connecting-IP", "203.0.113.7")
	store.Set(httptest.NewRecorder(), req, "user-1")
	if backend.ip != "203.0.113.7" {
		t.Fatalf("ip=%q, want CF-Connecting-IP", backend.ip)
	}
}

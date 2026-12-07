package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestStore_Login_RotatesSession(t *testing.T) {
	backend := NewMemoryBackend()
	store := NewStore(config.Config{
		Session: config.SessionConfig{
			Secret: "test-session-secret-key-32bytes!",
			TTL:    time.Hour,
		},
	}, backend)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	store.Set(rec, req, "user-1")
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	old, ok := store.Get(req)
	if !ok {
		t.Fatal("expected first session")
	}

	rec = httptest.NewRecorder()
	store.Login(rec, req, "user-1")
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range rec.Result().Cookies() {
		req2.AddCookie(c)
	}
	newRec, ok := store.Get(req2)
	if !ok {
		t.Fatal("expected new session")
	}
	if newRec.ID == old.ID {
		t.Fatal("expected new session id after Login rotation")
	}
}

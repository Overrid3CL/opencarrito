package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

// jar mimics a browser cookie jar: last Set-Cookie wins, MaxAge<0 deletes.
type jar map[string]*http.Cookie

func (j jar) absorb(rec *httptest.ResponseRecorder) {
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(j, c.Name)
			continue
		}
		j[c.Name] = c
	}
}

func (j jar) request(method, path string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	for _, c := range j {
		req.AddCookie(c)
	}
	return req
}

func newStore(ttl time.Duration) (*Store, *MemoryBackend) {
	b := NewMemoryBackend()
	return NewStore(config.Config{Session: config.SessionConfig{Secret: "test-session-secret-key-32bytes!", TTL: ttl}}, b), b
}

func loginAs(t *testing.T, s *Store, j jar, userID string) Record {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Set(rec, httptest.NewRequest(http.MethodGet, "/", nil), userID)
	j.absorb(rec)
	got, ok := s.Get(j.request(http.MethodGet, "/"))
	if !ok {
		t.Fatal("expected session after Set")
	}
	return got
}

func TestStartImpersonation_NewSessionAndOriginalKept(t *testing.T) {
	s, _ := newStore(24 * time.Hour)
	j := jar{}
	admin := loginAs(t, s, j, "admin-1")
	origCookie := j[cookieName].Value

	rec := httptest.NewRecorder()
	imp, err := s.StartImpersonation(rec, j.request(http.MethodPost, "/"), admin, "user-9", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	j.absorb(rec)

	if imp.ID == admin.ID || imp.UserID != "user-9" || imp.ImpersonatorID != "admin-1" {
		t.Fatalf("unexpected impersonation record: %+v", imp)
	}
	cur, ok := s.Get(j.request(http.MethodGet, "/"))
	if !ok || cur.ID != imp.ID || cur.ImpersonatorID != "admin-1" {
		t.Fatalf("browser should now carry the support session, got %+v ok=%v", cur, ok)
	}
	if j[returnCookieName] == nil || j[returnCookieName].Value != origCookie {
		t.Fatal("the admin's original cookie must be stashed in the return cookie")
	}
	if d := time.Until(imp.ExpiresAt); d > time.Hour || d < 59*time.Minute {
		t.Fatalf("support session should last ~1h, got %v", d)
	}
}

func TestImpersonation_NeverRenews(t *testing.T) {
	// ttl 1h with updateAge 0.5: a normal session would renew after 30 minutes.
	s, b := newStore(time.Hour)
	j := jar{}
	admin := loginAs(t, s, j, "admin-1")
	rec := httptest.NewRecorder()
	imp, err := s.StartImpersonation(rec, j.request(http.MethodPost, "/"), admin, "user-9", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	j.absorb(rec)

	// Pretend the session is 45 minutes old (15 minutes left).
	before := time.Now().Add(15 * time.Minute)
	b.mu.Lock()
	ms := b.sessions[imp.ID]
	ms.record.ExpiresAt = before
	b.sessions[imp.ID] = ms
	b.mu.Unlock()

	req := j.request(http.MethodGet, "/")
	cur, ok := s.Get(req)
	if !ok {
		t.Fatal("support session should still be valid")
	}
	w := httptest.NewRecorder()
	s.Touch(w, req, cur)
	if len(w.Result().Cookies()) != 0 {
		t.Fatal("Touch must not rewrite the cookie of a support session")
	}
	after, _ := s.Get(j.request(http.MethodGet, "/"))
	if !after.ExpiresAt.Equal(before) {
		t.Fatalf("support session expiry must not slide: %v -> %v", before, after.ExpiresAt)
	}
}

func TestImpersonation_Expires(t *testing.T) {
	s, _ := newStore(24 * time.Hour)
	j := jar{}
	admin := loginAs(t, s, j, "admin-1")
	rec := httptest.NewRecorder()
	if _, err := s.StartImpersonation(rec, j.request(http.MethodPost, "/"), admin, "user-9", -time.Second); err != nil {
		t.Fatal(err)
	}
	j.absorb(rec)
	if _, ok := s.Get(j.request(http.MethodGet, "/")); ok {
		t.Fatal("an expired support session must not authenticate")
	}
}

func TestStopImpersonation_RestoresAdminSession(t *testing.T) {
	s, _ := newStore(24 * time.Hour)
	j := jar{}
	admin := loginAs(t, s, j, "admin-1")
	rec := httptest.NewRecorder()
	imp, _ := s.StartImpersonation(rec, j.request(http.MethodPost, "/"), admin, "user-9", time.Hour)
	j.absorb(rec)
	supportCookie := j[cookieName]

	rec = httptest.NewRecorder()
	ended, restored, err := s.StopImpersonation(rec, j.request(http.MethodPost, "/impersonation/stop"))
	if err != nil || !restored || ended.ID != imp.ID {
		t.Fatalf("stop: ended=%+v restored=%v err=%v", ended, restored, err)
	}
	j.absorb(rec)

	back, ok := s.Get(j.request(http.MethodGet, "/"))
	if !ok || back.ID != admin.ID || back.UserID != "admin-1" || back.ImpersonatorID != "" {
		t.Fatalf("expected the original admin session back, got %+v ok=%v", back, ok)
	}
	if j[returnCookieName] != nil {
		t.Fatal("return cookie must be cleared")
	}
	// The support session is revoked: replaying its cookie no longer works.
	replay := httptest.NewRequest(http.MethodGet, "/", nil)
	replay.AddCookie(supportCookie)
	if _, ok := s.Get(replay); ok {
		t.Fatal("support session must be revoked after stopping")
	}
}

func TestStopImpersonation_AdminSessionGone(t *testing.T) {
	s, _ := newStore(24 * time.Hour)
	j := jar{}
	admin := loginAs(t, s, j, "admin-1")
	rec := httptest.NewRecorder()
	if _, err := s.StartImpersonation(rec, j.request(http.MethodPost, "/"), admin, "user-9", time.Hour); err != nil {
		t.Fatal(err)
	}
	j.absorb(rec)
	s.RevokeSession(context.Background(), admin.ID) // e.g. admin logged out elsewhere

	rec = httptest.NewRecorder()
	_, restored, err := s.StopImpersonation(rec, j.request(http.MethodPost, "/impersonation/stop"))
	if err != nil || restored {
		t.Fatalf("restored=%v err=%v; want not restored", restored, err)
	}
	j.absorb(rec)
	if _, ok := s.Get(j.request(http.MethodGet, "/")); ok {
		t.Fatal("no session should remain")
	}
}

func TestStopImpersonation_RejectsForeignReturnCookie(t *testing.T) {
	s, _ := newStore(24 * time.Hour)
	// Another user's valid session cookie planted as the return cookie.
	other := jar{}
	loginAs(t, s, other, "someone-else")

	j := jar{}
	admin := loginAs(t, s, j, "admin-1")
	rec := httptest.NewRecorder()
	if _, err := s.StartImpersonation(rec, j.request(http.MethodPost, "/"), admin, "user-9", time.Hour); err != nil {
		t.Fatal(err)
	}
	j.absorb(rec)
	j[returnCookieName] = other[cookieName]

	rec = httptest.NewRecorder()
	_, restored, _ := s.StopImpersonation(rec, j.request(http.MethodPost, "/impersonation/stop"))
	if restored {
		t.Fatal("a return cookie of a different user must not be restored")
	}
}

func TestStopImpersonation_NotImpersonating(t *testing.T) {
	s, _ := newStore(time.Hour)
	j := jar{}
	loginAs(t, s, j, "user-1")
	if _, _, err := s.StopImpersonation(httptest.NewRecorder(), j.request(http.MethodPost, "/")); err == nil {
		t.Fatal("stopping without a support session must fail")
	}
}

func TestStartImpersonation_NotFromSupportSession(t *testing.T) {
	s, _ := newStore(time.Hour)
	j := jar{}
	admin := loginAs(t, s, j, "admin-1")
	rec := httptest.NewRecorder()
	imp, _ := s.StartImpersonation(rec, j.request(http.MethodPost, "/"), admin, "user-9", time.Hour)
	j.absorb(rec)
	if _, err := s.StartImpersonation(httptest.NewRecorder(), j.request(http.MethodPost, "/"), imp, "user-10", time.Hour); err == nil {
		t.Fatal("chaining impersonations must fail")
	}
}

func TestClear_RemovesReturnCookie(t *testing.T) {
	s, _ := newStore(time.Hour)
	j := jar{}
	admin := loginAs(t, s, j, "admin-1")
	rec := httptest.NewRecorder()
	_, _ = s.StartImpersonation(rec, j.request(http.MethodPost, "/"), admin, "user-9", time.Hour)
	j.absorb(rec)
	rec = httptest.NewRecorder()
	s.Clear(rec, j.request(http.MethodPost, "/logout"))
	j.absorb(rec)
	if len(j) != 0 {
		t.Fatalf("logout must clear every session cookie, left: %v", j)
	}
}

package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func serveKeyed(mw func(http.Handler) http.Handler, ip, key string) *httptest.ResponseRecorder {
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = ip + ":1234"
	if key != "" {
		req.Header.Set("X-Test-Key", key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func keyHeader(r *http.Request) string { return r.Header.Get("X-Test-Key") }

func custom429(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte(`{"error":{"code":"rate_limited"}}`))
}

func assertKeyedBehaviour(t *testing.T, mw func(http.Handler) http.Handler) {
	t.Helper()
	ip := "10.1.1.1"
	a, b := "key-a-"+uuid.NewString(), "key-b-"+uuid.NewString()
	for i := 0; i < 2; i++ {
		if rec := serveKeyed(mw, ip, a); rec.Code != http.StatusOK {
			t.Fatalf("key a request %d: %d", i+1, rec.Code)
		}
	}
	rec := serveKeyed(mw, ip, a)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third request of key a must be limited, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" || rec.Body.String() != `{"error":{"code":"rate_limited"}}` {
		t.Fatalf("custom limit handler not used: %q %q", ct, rec.Body.String())
	}
	// Same IP, other key: independent bucket.
	if rec := serveKeyed(mw, ip, b); rec.Code != http.StatusOK {
		t.Fatalf("key b shares key a's bucket: %d", rec.Code)
	}
	// Requests without a key fall back to the IP bucket (never unlimited).
	for i := 0; i < 2; i++ {
		if rec := serveKeyed(mw, "10.1.1.2", ""); rec.Code != http.StatusOK {
			t.Fatalf("no-key request %d: %d", i+1, rec.Code)
		}
	}
	if rec := serveKeyed(mw, "10.1.1.2", ""); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("keyless requests must be limited per IP, got %d", rec.Code)
	}
}

func TestMemory_LimitBy(t *testing.T) {
	assertKeyedBehaviour(t, NewMemory().LimitBy(2, time.Hour, keyHeader, custom429))
}

func TestMemory_LimitBy_DefaultHandlerIsInertiaPage(t *testing.T) {
	mw := NewMemory().LimitBy(1, time.Hour, keyHeader, nil)
	serveKeyed(mw, "10.2.2.2", "k")
	if rec := serveKeyed(mw, "10.2.2.2", "k"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestPostgres_LimitBy(t *testing.T) {
	d := openDB(t)
	// The keyless requests of assertKeyedBehaviour land in a per-IP bucket that
	// lives for the whole window (1h): remove it before and after, so the test can
	// be re-run against the same database.
	purge := func() {
		_, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE '%key-%' OR key LIKE '%10.1.1.2%'`)
	}
	purge()
	t.Cleanup(purge)
	assertKeyedBehaviour(t, NewPostgres(d).LimitBy(2, time.Hour, keyHeader, custom429))
}

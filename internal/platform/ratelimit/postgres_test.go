package ratelimit

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	d := db.OpenTest(t)
	if err := d.Ping(); err != nil {
		t.Skipf("database unavailable: %v", err)
	}
	db.Migrate(t, d, Migrations())
	return d
}

func serve(mw func(http.Handler) http.Handler, ip string) *httptest.ResponseRecorder {
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = ip + ":1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPostgres_SharedAcrossInstances(t *testing.T) {
	d := openDB(t)
	// Long window so the test cannot straddle a window boundary.
	const window = time.Hour
	a := NewPostgres(d).Limit(3, window)
	b := NewPostgres(d).Limit(3, window) // same scope: both are the first Limit() call
	ip := "10.9.8.7"
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE '%' || $1 || '%'`, ip) })
	_, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE '%' || $1 || '%'`, ip)

	var codes []int
	for i := 0; i < 5; i++ {
		mw := a
		if i%2 == 1 {
			mw = b
		}
		codes = append(codes, serve(mw, ip).Code)
	}
	want := []int{200, 200, 200, 429, 429}
	for i := range want {
		if codes[i] != want[i] {
			t.Fatalf("codes = %v, want %v", codes, want)
		}
	}
	// A different IP is unaffected.
	if rec := serve(a, "10.9.8.8"); rec.Code != http.StatusOK {
		t.Fatalf("other ip got %d", rec.Code)
	}
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE '%10.9.8.8%'`) })
}

func TestPostgres_ScopesAreIndependent(t *testing.T) {
	d := openDB(t)
	p := NewPostgres(d)
	first := p.Limit(1, time.Hour)
	second := p.Limit(1, time.Hour)
	ip := "10.9.7.1"
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE '%' || $1 || '%'`, ip) })
	_, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE '%' || $1 || '%'`, ip)

	if serve(first, ip).Code != http.StatusOK || serve(second, ip).Code != http.StatusOK {
		t.Fatal("separate Limit() scopes must not share a bucket")
	}
	if serve(first, ip).Code != http.StatusTooManyRequests {
		t.Fatal("first scope should be limited")
	}
}

func TestPostgres_WindowExpiry(t *testing.T) {
	d := openDB(t)
	c := &pgCounter{p: NewPostgres(d), scope: "test-expiry-" + uuid.NewString()}
	c.Config(10, time.Minute)
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE $1`, c.scope+"|%") })

	cur := time.Now().UTC().Truncate(time.Minute)
	prev := cur.Add(-time.Minute)
	old := cur.Add(-5 * time.Minute)
	if err := c.IncrementBy("k", cur, 4); err != nil {
		t.Fatal(err)
	}
	if err := c.IncrementBy("k", prev, 2); err != nil {
		t.Fatal(err)
	}
	if err := c.IncrementBy("k", old, 9); err != nil {
		t.Fatal(err)
	}
	gotCur, gotPrev, err := c.Get("k", cur, prev)
	if err != nil || gotCur != 4 || gotPrev != 2 {
		t.Fatalf("Get = %d,%d,%v want 4,2,nil", gotCur, gotPrev, err)
	}
	// Next window: the old current becomes previous, the 5-minute-old row is ignored.
	next := cur.Add(time.Minute)
	gotCur, gotPrev, err = c.Get("k", next, cur)
	if err != nil || gotCur != 0 || gotPrev != 4 {
		t.Fatalf("Get(next) = %d,%d,%v want 0,4,nil", gotCur, gotPrev, err)
	}
}

func TestPostgres_FallbackWhenDatabaseFails(t *testing.T) {
	d := openDB(t)
	broken := NewPostgres(d, WithBackoff(time.Hour))
	mw := broken.Limit(2, time.Hour)
	if err := d.Close(); err != nil { // every query now fails
		t.Fatal(err)
	}
	ip := "10.9.6.1"
	codes := []int{serve(mw, ip).Code, serve(mw, ip).Code, serve(mw, ip).Code}
	want := []int{200, 200, 429}
	for i := range want {
		if codes[i] != want[i] {
			t.Fatalf("degraded codes = %v, want %v (memory fallback must still limit)", codes, want)
		}
	}
}

func TestPostgres_RecoversAfterBackoff(t *testing.T) {
	d := openDB(t)
	c := &pgCounter{p: NewPostgres(d, WithBackoff(0)), scope: "test-recover-" + uuid.NewString()}
	c.Config(10, time.Hour)
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE $1`, c.scope+"|%") })
	c.markDown(context.DeadlineExceeded)
	time.Sleep(time.Millisecond)
	if c.dbDown() {
		t.Fatal("backoff 0 should not keep the DB marked down")
	}
	cur := time.Now().UTC().Truncate(time.Hour)
	if err := c.IncrementBy("k", cur, 1); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := d.QueryRow(`SELECT count FROM rate_limit_counters WHERE key = $1`, c.dbKey("k")).Scan(&n); err != nil || n != 1 {
		t.Fatalf("row count = %d, err %v; want 1 persisted", n, err)
	}
}

func TestCleanup_DeletesOnlyExpired(t *testing.T) {
	d := openDB(t)
	scope := "test-cleanup-" + uuid.NewString()
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM rate_limit_counters WHERE key LIKE $1`, scope+"|%") })
	now := time.Now().UTC()
	ins := func(key string, exp time.Time) {
		t.Helper()
		if _, err := d.Exec(`INSERT INTO rate_limit_counters (key, window_start, count, expires_at) VALUES ($1,$2,1,$3)`,
			scope+"|"+key, exp.Add(-2*time.Minute), exp); err != nil {
			t.Fatal(err)
		}
	}
	ins("expired", now.Add(-time.Minute))
	ins("live", now.Add(time.Minute))

	if _, err := Cleanup(context.Background(), d, now); err != nil {
		t.Fatal(err)
	}
	var keys []string
	rows, err := d.Query(`SELECT key FROM rate_limit_counters WHERE key LIKE $1`, scope+"|%")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		keys = append(keys, k)
	}
	if len(keys) != 1 || keys[0] != scope+"|live" {
		t.Fatalf("remaining = %v, want only live", keys)
	}
}

func TestCleanupJobs(t *testing.T) {
	js := CleanupJobs(nil)
	if len(js) != 1 || js[0].Name != "ratelimit.cleanup" || js[0].Interval <= 0 || js[0].RunRows == nil {
		t.Fatalf("unexpected jobs: %+v", js)
	}
}

func TestMemoryLimiter(t *testing.T) {
	mw := NewMemory().Limit(1, time.Hour)
	if serve(mw, "10.1.1.1").Code != http.StatusOK || serve(mw, "10.1.1.1").Code != http.StatusTooManyRequests {
		t.Fatal("memory limiter should allow 1 then limit")
	}
}

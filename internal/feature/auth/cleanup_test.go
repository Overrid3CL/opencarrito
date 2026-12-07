package auth

import (
	"context"
	"database/sql"
	"testing"
	"time"

	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

func rfc(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func rowExists(t *testing.T, db *sql.DB, table, id string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(1) FROM `+table+` WHERE id = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n > 0
}

func seedCleanupUser(t *testing.T, db *sql.DB) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := db.Exec(
		`INSERT INTO users (id, email, password_hash, role, created_at, workos_user_id) VALUES ($1, $2, '', 'user', $3, NULL)`,
		id, id+"@cleanup.test", rfc(time.Now()),
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	// Cascades to sessions, tokens and trusted devices.
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id = $1`, id) })
	return id
}

func TestRunCleanup(t *testing.T) {
	db := testdb.OpenTest(t)
	if _, err := OpenRepository(db); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	now := time.Now().UTC()
	day := 24 * time.Hour
	uid := seedCleanupUser(t, db)

	type row struct {
		table string
		id    string
		keep  bool
	}
	var rows []row
	ago := func(d time.Duration) *time.Time { v := now.Add(-d); return &v }
	opt := func(p *time.Time) any {
		if p == nil {
			return nil
		}
		return rfc(*p)
	}

	addSession := func(expires time.Time, revoked *time.Time, keep bool) {
		id := uuid.NewString()
		if _, err := db.Exec(
			`INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_seen_at, revoked_at)
			 VALUES ($1, $2, $3, $4, $5, $5, $6)`,
			id, uid, id, rfc(expires), rfc(now.Add(-90*day)), opt(revoked),
		); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row{"sessions", id, keep})
	}
	addSession(now.Add(day), nil, true)            // active
	addSession(now.Add(day), ago(time.Hour), true) // revoked recently
	addSession(*ago(2 * day), nil, false)          // expired beyond grace
	addSession(*ago(time.Hour), nil, true)         // expired within grace
	addSession(now.Add(day), ago(40*day), false)   // revoked long ago

	// auth_events must never be touched, however old.
	evID := uuid.NewString()
	if _, err := db.Exec(`INSERT INTO auth_events (id, event_type, created_at) VALUES ($1, 'login', $2)`, evID, rfc(*ago(900 * day))); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM auth_events WHERE id = $1`, evID) })

	deleted, err := RunCleanup(ctx, db, now)
	if err != nil {
		t.Fatal(err)
	}
	var wantMin int64
	for _, r := range rows {
		if !r.keep {
			wantMin++
		}
		if got := rowExists(t, db, r.table, r.id); got != r.keep {
			t.Errorf("%s %s: exists=%v, want %v", r.table, r.id, got, r.keep)
		}
	}
	if deleted < wantMin {
		t.Errorf("reported %d deleted, expected at least %d", deleted, wantMin)
	}
	if !rowExists(t, db, "auth_events", evID) {
		t.Error("auth_events row was deleted")
	}

	// A second run must keep everything that is still valid.
	if _, err := RunCleanup(ctx, db, now); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.keep && !rowExists(t, db, r.table, r.id) {
			t.Errorf("%s %s disappeared on second run", r.table, r.id)
		}
	}
}

func TestCleanupJobs(t *testing.T) {
	js := CleanupJobs(nil)
	if len(js) != 1 || js[0].Name != "auth.cleanup" || js[0].Interval <= 0 || js[0].RunRows == nil {
		t.Fatalf("unexpected jobs: %+v", js)
	}
}

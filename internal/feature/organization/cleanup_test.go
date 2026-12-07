package organization

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCleanupInvitations(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, userID := makeOrg(t, r, db, ctx)
	now := time.Now().UTC()
	day := 24 * time.Hour
	f := func(d time.Time) string { return d.UTC().Format(time.RFC3339) }

	type inv struct {
		id   string
		keep bool
	}
	var invs []inv
	add := func(expires time.Time, accepted *time.Time, keep bool) {
		id := uuid.NewString()
		var acc any
		if accepted != nil {
			acc = f(*accepted)
		}
		if _, err := db.Exec(
			`INSERT INTO organization_invitations (id, organization_id, email, role, invited_by, token_hash, expires_at, accepted_at, created_at)
			 VALUES ($1, $2, $3, 'member', $4, $5, $6, $7, $8)`,
			id, org.ID, id+"@inv.test", userID, id, f(expires), acc, f(now.Add(-90*day)),
		); err != nil {
			t.Fatal(err)
		}
		invs = append(invs, inv{id, keep})
	}
	at := func(d time.Duration) *time.Time { v := now.Add(-d); return &v }

	add(now.Add(2*day), nil, true)         // pending, valid
	add(now.Add(-2*day), nil, true)        // expired recently
	add(now.Add(-60*day), nil, false)      // expired long ago
	add(now.Add(2*day), at(day), true)     // accepted recently
	add(now.Add(2*day), at(60*day), false) // accepted long ago

	if _, err := CleanupInvitations(context.Background(), db, now); err != nil {
		t.Fatal(err)
	}
	for _, i := range invs {
		var n int
		if err := db.QueryRow(`SELECT COUNT(1) FROM organization_invitations WHERE id = $1`, i.id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if (n > 0) != i.keep {
			t.Errorf("invitation %s: exists=%v, want %v", i.id, n > 0, i.keep)
		}
	}
}

func TestCleanupJobs(t *testing.T) {
	js := CleanupJobs(nil)
	if len(js) != 1 || js[0].Name != "organization.cleanup_invitations" || js[0].RunRows == nil {
		t.Fatalf("unexpected jobs: %+v", js)
	}
}

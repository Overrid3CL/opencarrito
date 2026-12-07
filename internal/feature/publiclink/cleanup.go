package publiclink

import (
	"context"
	"database/sql"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
)

const (
	// cleanupInterval: retention is measured in days, so a few runs per day is plenty.
	cleanupInterval = 6 * time.Hour

	// Expired links are already dead; keep them a month so support can still
	// answer "when did this link stop working?" from the audit trail, then drop.
	expiredRetention = 30 * 24 * time.Hour
	// Revoked links are dead from the moment of revocation; same grace.
	revokedRetention = 30 * 24 * time.Hour
)

// CleanupJobs returns the periodic maintenance jobs of the publiclink feature.
func CleanupJobs(db *sql.DB) []jobs.Job {
	return []jobs.Job{{
		Name:     "publiclink.cleanup",
		Interval: cleanupInterval,
		RunRows: func(ctx context.Context) (int64, error) {
			return RunCleanup(ctx, db, time.Now())
		},
	}}
}

// RunCleanup deletes links expired or revoked for longer than their retention,
// relative to now. A live link is never deleted.
func RunCleanup(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	n := now.UTC()
	return jobs.DeleteBatched(ctx, db, "public_links",
		`expires_at < $1 OR (revoked_at IS NOT NULL AND revoked_at < $2)`,
		n.Add(-expiredRetention), n.Add(-revokedRetention))
}

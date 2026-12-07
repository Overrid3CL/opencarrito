package auth

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
)

// Retention periods for the auth cleanup job. Nothing still valid (active
// sessions, unexpired unused tokens) is ever deleted, and auth_events is
// untouched because the account security UI reads it.
const (
	// cleanupInterval: retention is measured in days, so a few runs per day is plenty.
	cleanupInterval = 6 * time.Hour

	// Expired sessions are already unusable; the grace only avoids racing with
	// the sliding-expiry update done on each request.
	sessionExpiredRetention = 24 * time.Hour
	// Revoked sessions are hidden from the sessions list (revoked_at IS NULL
	// filter); keep them briefly for forensics, then drop.
	sessionRevokedRetention = 30 * 24 * time.Hour
)

// CleanupJobs returns the periodic maintenance jobs owned by the auth feature.
func CleanupJobs(db *sql.DB) []jobs.Job {
	return []jobs.Job{{
		Name:     "auth.cleanup",
		Interval: cleanupInterval,
		RunRows: func(ctx context.Context) (int64, error) {
			return RunCleanup(ctx, db, time.Now())
		},
	}}
}

// RunCleanup deletes stale auth rows relative to now and returns the total
// deleted. Every step is attempted even if an earlier one fails; errors are joined.
func RunCleanup(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	var total int64
	var errs []error
	step := func(name string, n int64, err error) {
		total += n
		if err != nil {
			errs = append(errs, err)
		}
		if n > 0 {
			slog.InfoContext(ctx, "auth cleanup", "target", name, "deleted", n)
		}
	}

	n, err := CleanupSessions(ctx, db, now)
	step("sessions", n, err)
	return total, errors.Join(errs...)
}

func cutoff(now time.Time, retention time.Duration) time.Time {
	return now.UTC().Add(-retention)
}

// CleanupSessions removes sessions expired for longer than sessionExpiredRetention
// or revoked for longer than sessionRevokedRetention.
func CleanupSessions(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	return jobs.DeleteBatched(ctx, db, "sessions",
		`expires_at < $1 OR (revoked_at IS NOT NULL AND revoked_at < $2)`,
		cutoff(now, sessionExpiredRetention), cutoff(now, sessionRevokedRetention))
}

package organization

import (
	"context"
	"database/sql"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
)

const (
	// invitationsCleanupInterval: retention is in days, a daily run is enough.
	invitationsCleanupInterval = 24 * time.Hour

	// Pending invitations are listed only while expires_at is in the future and
	// cannot be accepted after it. Keep expired ones 30 days so admins can still
	// see/resend a recent one before it disappears.
	invitationExpiredRetention = 30 * 24 * time.Hour
	// Accepted invitations are history only; the membership row is the source of truth.
	invitationAcceptedRetention = 30 * 24 * time.Hour
)

// CleanupJobs returns the periodic maintenance jobs owned by the organization feature.
func CleanupJobs(db *sql.DB) []jobs.Job {
	return []jobs.Job{{
		Name:     "organization.cleanup_invitations",
		Interval: invitationsCleanupInterval,
		RunRows: func(ctx context.Context) (int64, error) {
			return CleanupInvitations(ctx, db, time.Now())
		},
	}}
}

// CleanupInvitations removes invitations that expired (unaccepted) or were
// accepted longer ago than the retention periods above.
func CleanupInvitations(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	expired := now.UTC().Add(-invitationExpiredRetention)
	accepted := now.UTC().Add(-invitationAcceptedRetention)
	return jobs.DeleteBatched(ctx, db, "organization_invitations",
		`(accepted_at IS NULL AND expires_at < $1) OR (accepted_at IS NOT NULL AND accepted_at < $2)`,
		expired, accepted)
}

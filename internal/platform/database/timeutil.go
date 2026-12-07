package database

import (
	"database/sql"
	"time"
)

// Timestamp convention: every date/time column is TIMESTAMPTZ (or DATE for pure
// calendar days). Repositories pass time.Time values in UTC as query parameters and
// scan into time.Time / sql.NullTime, normalised to UTC with the helpers below
// (the driver otherwise returns them in the session/local zone).

// NullTimePtr converts a scanned sql.NullTime into a *time.Time in UTC (nil when NULL).
func NullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time.UTC()
	return &t
}

// TimeParam returns t in UTC as a query argument, or nil (SQL NULL) when t is nil.
func TimeParam(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC()
}

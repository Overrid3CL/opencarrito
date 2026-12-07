package jobs

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"hash/fnv"
	"time"
)

// Locker serializes executions of a job across processes/replicas.
type Locker interface {
	// TryLock returns ok=false (and no error) when another holder owns the key.
	// When ok=true the caller must invoke release exactly once.
	TryLock(ctx context.Context, key int64) (release func(), ok bool, err error)
}

// lockKey derives a stable advisory-lock key from a job name. The "jobs:"
// prefix keeps it apart from other advisory-lock users (e.g. migrations).
func lockKey(name string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte("jobs:" + name))
	// Wrapping into the signed range is intentional: any 64-bit value is a valid advisory-lock key.
	return int64(h.Sum64()) //nolint:gosec // G115: intentional uint64->int64 wraparound of a hash
}

// PGLocker takes a session-level pg_try_advisory_lock on a dedicated connection
// checked out of the pool for the duration of the job.
type PGLocker struct {
	db *sql.DB
}

func NewPGLocker(db *sql.DB) *PGLocker { return &PGLocker{db: db} }

func (l *PGLocker) TryLock(ctx context.Context, key int64) (func(), bool, error) {
	conn, err := l.db.Conn(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("lock conn: %w", err)
	}
	var got bool
	if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, key).Scan(&got); err != nil {
		_ = conn.Close()
		return nil, false, fmt.Errorf("try advisory lock: %w", err)
	}
	if !got {
		_ = conn.Close()
		return nil, false, nil
	}
	release := func() {
		// The job context may already be cancelled, so unlock with its own deadline.
		uctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var unlocked bool
		if err := conn.QueryRowContext(uctx, `SELECT pg_advisory_unlock($1)`, key).Scan(&unlocked); err != nil || !unlocked {
			// Could not confirm the unlock: discard the connection so the
			// server drops the session (and the lock) instead of pooling it.
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
		_ = conn.Close()
	}
	return release, true, nil
}

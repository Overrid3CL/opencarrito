package ratelimit

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/clientip"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/go-chi/httprate"
)

//go:embed migrations/170_rate_limit_counters.sql
var migration170 string

// Migrations returns the schema for the Postgres-backed limiter.
func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "170", Name: "rate_limit_counters", SQL: migration170},
	}
}

const (
	// defaultQueryTimeout bounds every limiter query: the limiter sits on the
	// hot path of each request and must never stall it on a slow database.
	defaultQueryTimeout = 300 * time.Millisecond
	// defaultBackoff is how long a limiter skips the database after a failure,
	// serving from the in-memory fallback so that an outage does not add a
	// query timeout to every request.
	defaultBackoff = 5 * time.Second
	// errLogEvery throttles the "database failed" log line.
	errLogEvery = 30 * time.Second

	cleanupInterval  = 10 * time.Minute
	cleanupBatchSize = 5000
)

// PostgresOption configures a Postgres limiter.
type PostgresOption func(*Postgres)

// WithQueryTimeout overrides the per-query timeout.
func WithQueryTimeout(d time.Duration) PostgresOption {
	return func(p *Postgres) {
		if d > 0 {
			p.queryTimeout = d
		}
	}
}

// WithBackoff overrides how long the database is skipped after a failure.
func WithBackoff(d time.Duration) PostgresOption {
	return func(p *Postgres) {
		if d >= 0 {
			p.backoff = d
		}
	}
}

// Postgres is a Limiter whose counters live in the rate_limit_counters table,
// so the limit holds across replicas and restarts. If the database fails the
// limiter fails open in a controlled way: the error is logged and counting
// continues in process memory (per replica) until the database recovers.
type Postgres struct {
	db           *sql.DB
	queryTimeout time.Duration
	backoff      time.Duration

	mu  sync.Mutex
	seq int
}

func NewPostgres(db *sql.DB, opts ...PostgresOption) *Postgres {
	p := &Postgres{db: db, queryTimeout: defaultQueryTimeout, backoff: defaultBackoff}
	for _, o := range opts {
		o(p)
	}
	return p
}

// Limit implements Limiter. Each call gets its own counter scope (registration
// order is deterministic, so replicas agree on it) so that, e.g., the global
// limit and the login limit never share buckets.
func (p *Postgres) Limit(perMin int, window time.Duration) func(http.Handler) http.Handler {
	p.mu.Lock()
	p.seq++
	scope := fmt.Sprintf("%d:%d:%s", p.seq, perMin, window)
	p.mu.Unlock()

	return httprate.Limit(perMin, window,
		httprate.WithLimitHandler(appmw.RateLimitHandler),
		httprate.WithKeyFuncs(func(r *http.Request) (string, error) {
			return clientip.From(r), nil
		}),
		httprate.WithLimitCounter(&pgCounter{p: p, scope: scope}),
	)
}

// LimitBy implements Limiter with a caller-defined key; it gets its own counter
// scope like Limit.
func (p *Postgres) LimitBy(perMin int, window time.Duration, key KeyFunc, onLimit http.HandlerFunc) func(http.Handler) http.Handler {
	p.mu.Lock()
	p.seq++
	scope := fmt.Sprintf("%d:%d:%s", p.seq, perMin, window)
	p.mu.Unlock()

	opts := append(keyedOptions(key, onLimit), httprate.WithLimitCounter(&pgCounter{p: p, scope: scope}))
	return httprate.Limit(perMin, window, opts...)
}

// pgCounter implements httprate.LimitCounter on top of Postgres.
type pgCounter struct {
	p     *Postgres
	scope string

	windowLength time.Duration
	fallback     httprate.LimitCounter

	downUntil   atomic.Int64 // unix nanos; DB is skipped until then
	lastErrorAt atomic.Int64 // unix nanos; throttles error logs
}

var _ httprate.LimitCounter = (*pgCounter)(nil)

func (c *pgCounter) Config(_ int, windowLength time.Duration) {
	c.windowLength = windowLength
	c.fallback = httprate.NewLocalLimitCounter(windowLength)
}

func (c *pgCounter) Increment(key string, currentWindow time.Time) error {
	return c.IncrementBy(key, currentWindow, 1)
}

func (c *pgCounter) IncrementBy(key string, currentWindow time.Time, amount int) error {
	if c.dbDown() {
		return c.fallback.IncrementBy(key, currentWindow, amount)
	}
	ctx, cancel := context.WithTimeout(context.Background(), c.p.queryTimeout)
	defer cancel()
	currentWindow = currentWindow.UTC()
	_, err := c.p.db.ExecContext(ctx, `
INSERT INTO rate_limit_counters (key, window_start, count, expires_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (key, window_start)
DO UPDATE SET count = rate_limit_counters.count + EXCLUDED.count`,
		c.dbKey(key), currentWindow, amount, currentWindow.Add(2*c.windowLength))
	if err != nil {
		c.markDown(err)
		return c.fallback.IncrementBy(key, currentWindow, amount)
	}
	return nil
}

func (c *pgCounter) Get(key string, currentWindow, previousWindow time.Time) (int, int, error) {
	if c.dbDown() {
		return c.fallback.Get(key, currentWindow, previousWindow)
	}
	ctx, cancel := context.WithTimeout(context.Background(), c.p.queryTimeout)
	defer cancel()
	currentWindow, previousWindow = currentWindow.UTC(), previousWindow.UTC()
	rows, err := c.p.db.QueryContext(ctx,
		`SELECT window_start, count FROM rate_limit_counters WHERE key = $1 AND window_start IN ($2, $3)`,
		c.dbKey(key), currentWindow, previousWindow)
	if err != nil {
		c.markDown(err)
		return c.fallback.Get(key, currentWindow, previousWindow)
	}
	defer rows.Close()
	var curr, prev int
	for rows.Next() {
		var ws time.Time
		var n int64
		if err := rows.Scan(&ws, &n); err != nil {
			c.markDown(err)
			return c.fallback.Get(key, currentWindow, previousWindow)
		}
		switch {
		case ws.Equal(currentWindow):
			curr = int(n)
		case ws.Equal(previousWindow):
			prev = int(n)
		}
	}
	if err := rows.Err(); err != nil {
		c.markDown(err)
		return c.fallback.Get(key, currentWindow, previousWindow)
	}
	return curr, prev, nil
}

func (c *pgCounter) dbKey(key string) string { return c.scope + "|" + key }

func (c *pgCounter) dbDown() bool {
	return time.Now().UnixNano() < c.downUntil.Load()
}

// markDown logs (throttled) and makes the counter use memory for the backoff period.
func (c *pgCounter) markDown(err error) {
	now := time.Now()
	c.downUntil.Store(now.Add(c.p.backoff).UnixNano())
	last := c.lastErrorAt.Load()
	if now.UnixNano()-last >= int64(errLogEvery) && c.lastErrorAt.CompareAndSwap(last, now.UnixNano()) {
		slog.Error("rate limit: postgres counter failed, degrading to in-memory counter",
			"err", err, "scope", c.scope, "backoff", c.p.backoff)
	}
}

// Cleanup deletes counter rows whose windows can no longer influence any
// limit (expires_at < now) and returns the number deleted.
func Cleanup(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		res, err := db.ExecContext(ctx, `
DELETE FROM rate_limit_counters WHERE ctid IN (
    SELECT ctid FROM rate_limit_counters WHERE expires_at < $1 LIMIT $2)`,
			now.UTC(), cleanupBatchSize)
		if err != nil {
			return total, fmt.Errorf("rate limit cleanup: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += n
		if n < cleanupBatchSize {
			return total, nil
		}
	}
}

// CleanupJobs returns the maintenance job for the Postgres limiter table.
func CleanupJobs(db *sql.DB) []jobs.Job {
	return []jobs.Job{{
		Name:     "ratelimit.cleanup",
		Interval: cleanupInterval,
		RunRows: func(ctx context.Context) (int64, error) {
			return Cleanup(ctx, db, time.Now())
		},
	}}
}

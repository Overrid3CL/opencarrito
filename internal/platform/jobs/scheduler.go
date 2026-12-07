// Package jobs is a minimal in-process scheduler for periodic background jobs.
//
// Every execution takes a Postgres advisory lock (see Locker) so that, with
// several API replicas, a job runs on at most one of them at a time; the others
// skip that tick. There is no persistence: the schedule is "every Interval from
// process start (plus jitter)", which is enough for idempotent maintenance work.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"runtime/debug"
	"sync"
	"time"
)

const (
	// defaultInitialDelay / defaultInitialJitter: first run happens shortly after
	// boot, spread randomly so replicas and jobs do not all fire at once.
	defaultInitialDelay  = 15 * time.Second
	defaultInitialJitter = 30 * time.Second
	// defaultTimeout bounds a single execution when Job.Timeout is zero.
	defaultTimeout = 5 * time.Minute
)

// Job is a periodic task. Set exactly one of Run or RunRows.
type Job struct {
	Name     string
	Interval time.Duration
	// Timeout bounds one execution (default 5m).
	Timeout time.Duration
	// Run executes the job.
	Run func(ctx context.Context) error
	// RunRows is like Run but also reports affected rows for the logs.
	RunRows func(ctx context.Context) (rows int64, err error)
}

// Option configures a Scheduler.
type Option func(*Scheduler)

// WithLogger overrides the default slog logger.
func WithLogger(l *slog.Logger) Option { return func(s *Scheduler) { s.log = l } }

// WithInitialDelay sets the first-run delay: base plus a random value in [0, jitter).
// The delay is also capped to each job's interval.
func WithInitialDelay(base, jitter time.Duration) Option {
	return func(s *Scheduler) { s.initialDelay, s.initialJitter = base, jitter }
}

// Scheduler runs registered jobs periodically.
type Scheduler struct {
	locker        Locker
	log           *slog.Logger
	initialDelay  time.Duration
	initialJitter time.Duration

	mu      sync.Mutex
	jobs    []Job
	names   map[string]struct{}
	started bool
	stopped bool

	stopCh    chan struct{}
	runCtx    context.Context
	cancelRun context.CancelFunc
	wg        sync.WaitGroup
}

func New(locker Locker, opts ...Option) *Scheduler {
	s := &Scheduler{
		locker:        locker,
		log:           slog.Default(),
		initialDelay:  defaultInitialDelay,
		initialJitter: defaultInitialJitter,
		names:         map[string]struct{}{},
		stopCh:        make(chan struct{}),
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Register adds a job. It must be called before Start.
func (s *Scheduler) Register(j Job) error {
	if j.Name == "" {
		return errors.New("jobs: job name is required")
	}
	if j.Interval <= 0 {
		return fmt.Errorf("jobs: %s: interval must be > 0", j.Name)
	}
	if (j.Run == nil) == (j.RunRows == nil) {
		return fmt.Errorf("jobs: %s: set exactly one of Run or RunRows", j.Name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started {
		return errors.New("jobs: cannot register after Start")
	}
	if _, dup := s.names[j.Name]; dup {
		return fmt.Errorf("jobs: duplicate job %q", j.Name)
	}
	s.names[j.Name] = struct{}{}
	s.jobs = append(s.jobs, j)
	return nil
}

// RegisterAll registers several jobs, stopping at the first error.
func (s *Scheduler) RegisterAll(js ...Job) error {
	for _, j := range js {
		if err := s.Register(j); err != nil {
			return err
		}
	}
	return nil
}

// Start launches one goroutine per job and returns immediately. Cancelling ctx
// also cancels in-flight executions; use Stop for a graceful shutdown.
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started {
		return errors.New("jobs: already started")
	}
	s.started = true
	s.runCtx, s.cancelRun = context.WithCancel(ctx)
	for _, j := range s.jobs {
		s.wg.Add(1)
		go s.loop(j)
	}
	s.log.Info("jobs scheduler started", "jobs", len(s.jobs))
	return nil
}

// Stop stops scheduling new executions and waits for in-flight ones to finish.
// If ctx expires first, running jobs are cancelled and ctx.Err() is returned
// once they unwind. Safe to call multiple times or without Start.
func (s *Scheduler) Stop(ctx context.Context) error {
	s.mu.Lock()
	if !s.started {
		s.mu.Unlock()
		return nil
	}
	if !s.stopped {
		s.stopped = true
		close(s.stopCh)
	}
	s.mu.Unlock()

	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()

	select {
	case <-done:
		s.cancelRun()
		s.log.Info("jobs scheduler stopped")
		return nil
	case <-ctx.Done():
		s.cancelRun()
		<-done
		s.log.Warn("jobs scheduler stopped with jobs cancelled", "err", ctx.Err())
		return ctx.Err()
	}
}

func (s *Scheduler) firstDelay(j Job) time.Duration {
	d := s.initialDelay
	if s.initialJitter > 0 {
		// Startup jitter only spreads replicas apart; it is not security-sensitive.
		d += rand.N(s.initialJitter) //nolint:gosec // G404: non-cryptographic scheduling jitter
	}
	if d > j.Interval {
		d = j.Interval
	}
	return d
}

func (s *Scheduler) loop(j Job) {
	defer s.wg.Done()
	timer := time.NewTimer(s.firstDelay(j))
	defer timer.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-s.runCtx.Done():
			return
		case <-timer.C:
		}
		s.runOnce(j)
		timer.Reset(j.Interval)
	}
}

// runOnce executes a job under the advisory lock. It never panics.
func (s *Scheduler) runOnce(j Job) {
	log := s.log.With("job", j.Name)
	ctx := s.runCtx

	release, ok, err := s.locker.TryLock(ctx, lockKey(j.Name))
	if err != nil {
		log.Error("job lock failed", "err", err)
		return
	}
	if !ok {
		log.Debug("job skipped, lock held by another replica")
		return
	}
	defer release()

	timeout := j.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	rows, err := s.invoke(ctx, j)
	attrs := []any{"duration", time.Since(start).Round(time.Millisecond).String()}
	if j.RunRows != nil {
		attrs = append(attrs, "rows", rows)
	}
	if err != nil {
		log.Error("job failed", append(attrs, "err", err)...)
		return
	}
	log.Info("job finished", attrs...)
}

func (s *Scheduler) invoke(ctx context.Context, j Job) (rows int64, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	if j.RunRows != nil {
		return j.RunRows(ctx)
	}
	return 0, j.Run(ctx)
}

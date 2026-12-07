package jobs

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// memLocker is an in-memory Locker; sharing one between schedulers simulates replicas.
type memLocker struct {
	mu   sync.Mutex
	held map[int64]bool
}

func newMemLocker() *memLocker { return &memLocker{held: map[int64]bool{}} }

func (l *memLocker) TryLock(_ context.Context, key int64) (func(), bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held[key] {
		return nil, false, nil
	}
	l.held[key] = true
	return func() {
		l.mu.Lock()
		delete(l.held, key)
		l.mu.Unlock()
	}, true, nil
}

type errLocker struct{}

func (errLocker) TryLock(context.Context, int64) (func(), bool, error) {
	return nil, false, errors.New("boom")
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func fast(l Locker, buf *syncBuf) *Scheduler {
	return New(l,
		WithInitialDelay(time.Millisecond, 0),
		WithLogger(slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))),
	)
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("condition not met in time")
}

func stop(t *testing.T, s *Scheduler) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := s.Stop(ctx); err != nil {
		t.Fatalf("stop: %v", err)
	}
}

func TestRegister_Validation(t *testing.T) {
	s := New(newMemLocker())
	ok := func(context.Context) error { return nil }
	cases := map[string]Job{
		"no name":     {Interval: time.Second, Run: ok},
		"no interval": {Name: "a", Run: ok},
		"no func":     {Name: "a", Interval: time.Second},
		"both funcs": {Name: "a", Interval: time.Second, Run: ok,
			RunRows: func(context.Context) (int64, error) { return 0, nil }},
	}
	for name, j := range cases {
		if err := s.Register(j); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if err := s.Register(Job{Name: "a", Interval: time.Second, Run: ok}); err != nil {
		t.Fatal(err)
	}
	if err := s.Register(Job{Name: "a", Interval: time.Second, Run: ok}); err == nil {
		t.Error("duplicate name should fail")
	}
}

func TestScheduler_RunsPeriodically(t *testing.T) {
	var n atomic.Int32
	buf := &syncBuf{}
	s := fast(newMemLocker(), buf)
	_ = s.Register(Job{Name: "tick", Interval: 10 * time.Millisecond, RunRows: func(context.Context) (int64, error) {
		n.Add(1)
		return 7, nil
	}})
	if err := s.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return n.Load() >= 3 })
	stop(t, s)

	after := n.Load()
	time.Sleep(40 * time.Millisecond)
	if n.Load() != after {
		t.Error("job kept running after Stop")
	}
	if out := buf.String(); !strings.Contains(out, "job finished") || !strings.Contains(out, "rows=7") {
		t.Errorf("expected finish log with rows, got:\n%s", out)
	}
	if err := s.Start(context.Background()); err == nil {
		t.Error("second Start should fail")
	}
}

func TestScheduler_LockHeldSkipsRun(t *testing.T) {
	lk := newMemLocker()
	var a, b atomic.Int32
	slow := make(chan struct{})

	s1 := fast(lk, &syncBuf{})
	_ = s1.Register(Job{Name: "shared", Interval: time.Hour, Run: func(context.Context) error {
		a.Add(1)
		<-slow
		return nil
	}})
	buf2 := &syncBuf{}
	s2 := fast(lk, buf2)
	_ = s2.Register(Job{Name: "shared", Interval: time.Hour, Run: func(context.Context) error {
		b.Add(1)
		return nil
	}})

	_ = s1.Start(context.Background())
	waitFor(t, func() bool { return a.Load() == 1 })
	_ = s2.Start(context.Background())
	waitFor(t, func() bool { return strings.Contains(buf2.String(), "lock held") })
	if b.Load() != 0 {
		t.Error("second replica ran the job while the lock was held")
	}
	close(slow)
	stop(t, s1)
	stop(t, s2)
}

func TestScheduler_LockErrorDoesNotRun(t *testing.T) {
	var n atomic.Int32
	buf := &syncBuf{}
	s := fast(errLocker{}, buf)
	_ = s.Register(Job{Name: "x", Interval: time.Hour, Run: func(context.Context) error { n.Add(1); return nil }})
	_ = s.Start(context.Background())
	waitFor(t, func() bool { return strings.Contains(buf.String(), "job lock failed") })
	stop(t, s)
	if n.Load() != 0 {
		t.Error("job ran despite lock error")
	}
}

func TestScheduler_PanicRecoveredAndKeepsRunning(t *testing.T) {
	var n atomic.Int32
	buf := &syncBuf{}
	s := fast(newMemLocker(), buf)
	_ = s.Register(Job{Name: "panicky", Interval: 10 * time.Millisecond, Run: func(context.Context) error {
		n.Add(1)
		panic("kaboom")
	}})
	_ = s.Start(context.Background())
	waitFor(t, func() bool { return n.Load() >= 2 })
	stop(t, s)
	if out := buf.String(); !strings.Contains(out, "job failed") || !strings.Contains(out, "kaboom") {
		t.Errorf("expected panic logged as failure, got:\n%s", out)
	}
}

func TestScheduler_ErrorLogged(t *testing.T) {
	buf := &syncBuf{}
	var n atomic.Int32
	s := fast(newMemLocker(), buf)
	_ = s.Register(Job{Name: "bad", Interval: time.Hour, Run: func(context.Context) error {
		n.Add(1)
		return errors.New("db down")
	}})
	_ = s.Start(context.Background())
	waitFor(t, func() bool { return n.Load() == 1 })
	stop(t, s)
	if !strings.Contains(buf.String(), "db down") {
		t.Errorf("error not logged:\n%s", buf.String())
	}
}

func TestScheduler_StopWaitsForInFlight(t *testing.T) {
	started := make(chan struct{})
	var finished atomic.Bool
	s := fast(newMemLocker(), &syncBuf{})
	_ = s.Register(Job{Name: "slow", Interval: time.Hour, Run: func(context.Context) error {
		close(started)
		time.Sleep(80 * time.Millisecond)
		finished.Store(true)
		return nil
	}})
	_ = s.Start(context.Background())
	<-started
	stop(t, s)
	if !finished.Load() {
		t.Error("Stop returned before the in-flight job finished")
	}
}

func TestScheduler_StopTimeoutCancelsJobs(t *testing.T) {
	started := make(chan struct{})
	var cancelled atomic.Bool
	s := fast(newMemLocker(), &syncBuf{})
	_ = s.Register(Job{Name: "stuck", Interval: time.Hour, Run: func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		cancelled.Store(true)
		return ctx.Err()
	}})
	_ = s.Start(context.Background())
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := s.Stop(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
	if !cancelled.Load() {
		t.Error("job context was not cancelled")
	}
}

func TestScheduler_JobTimeout(t *testing.T) {
	var timedOut atomic.Bool
	s := fast(newMemLocker(), &syncBuf{})
	_ = s.Register(Job{Name: "t", Interval: time.Hour, Timeout: 20 * time.Millisecond, Run: func(ctx context.Context) error {
		<-ctx.Done()
		timedOut.Store(true)
		return ctx.Err()
	}})
	_ = s.Start(context.Background())
	waitFor(t, timedOut.Load)
	stop(t, s)
}

func TestScheduler_StopWithoutStart(t *testing.T) {
	s := New(newMemLocker())
	stop(t, s)
}

func TestLockKey_StableAndDistinct(t *testing.T) {
	first, second := lockKey("a"), lockKey("a")
	if first != second {
		t.Error("key not stable")
	}
	if first == lockKey("b") {
		t.Error("keys collide")
	}
}

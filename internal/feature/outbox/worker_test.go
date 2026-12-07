package outbox_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
)

func newWorker(e env, reg *outbox.Registry, clk *fakeClock, opts outbox.WorkerOptions) *outbox.Worker {
	opts.Clock = clk.Now
	return outbox.NewWorker(e.repo, reg, opts)
}

func TestWorker_SendsPendingMessage(t *testing.T) {
	e := setup(t)
	id := e.enqueue(t, "test")
	s := newRecSender(nil)
	w := newWorker(e, registry(t, "test", s), newClock(), outbox.WorkerOptions{})

	st, err := w.RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.Sent < 1 {
		t.Fatalf("stats = %+v", st)
	}
	rec := e.get(t, id)
	if rec.Status != outbox.StatusSent || rec.Attempts != 1 || rec.SentAt == nil || rec.ProviderMessageID != "prov-"+id || rec.LockedAt != nil {
		t.Fatalf("record = %+v", rec)
	}
	// Una segunda pasada no reenvía lo ya enviado.
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.count(id) != 1 {
		t.Fatalf("sender called %d times, want 1", s.count(id))
	}
}

func TestWorker_NotDueMessageIsSkipped(t *testing.T) {
	e := setup(t)
	clk := newClock()
	id, _, err := outbox.Enqueue(context.Background(), e.db, outbox.Message{
		OrgID: e.orgID, Channel: "test", Recipient: "a@x.cl", IdempotencyKey: "later",
		NotBefore: clk.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	s := newRecSender(nil)
	w := newWorker(e, registry(t, "test", s), clk, outbox.WorkerOptions{})
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.count(id) != 0 || e.get(t, id).Status != outbox.StatusPending {
		t.Fatal("message scheduled for later must wait")
	}
	clk.Advance(time.Hour + time.Second)
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.count(id) != 1 {
		t.Fatalf("sender called %d times after due, want 1", s.count(id))
	}
}

func TestWorker_TwoConcurrentWorkersNeverSendTwice(t *testing.T) {
	e := setup(t)
	const n = 60
	ids := make([]string, n)
	for i := range ids {
		ids[i] = e.enqueue(t, "test")
	}
	own := map[string]bool{}
	for _, id := range ids {
		own[id] = true
	}
	s := newRecSender(func(outbox.SendMessage) error {
		time.Sleep(2 * time.Millisecond) // fuerza el solape entre los dos workers
		return nil
	})
	reg := registry(t, "test", s)
	clk := newClock()
	w1 := newWorker(e, reg, clk, outbox.WorkerOptions{BatchSize: 4})
	w2 := newWorker(e, reg, clk, outbox.WorkerOptions{BatchSize: 4})

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, w := range []*outbox.Worker{w1, w2} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := w.RunOnce(context.Background())
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ids {
		if c := s.count(id); c != 1 {
			t.Fatalf("message %s sent %d times, want exactly 1", id, c)
		}
		if st := e.get(t, id).Status; st != outbox.StatusSent {
			t.Fatalf("message %s status %s", id, st)
		}
	}
}

func TestWorker_BackoffThenDead(t *testing.T) {
	e := setup(t)
	id := e.enqueue(t, "test")
	boom := errors.New("smtp timeout")
	s := newRecSender(func(outbox.SendMessage) error { return outbox.RetryableError(boom) })
	clk := newClock()
	base := 10 * time.Second
	w := newWorker(e, registry(t, "test", s), clk, outbox.WorkerOptions{MaxAttempts: 3, BaseBackoff: base})
	ctx := context.Background()

	// Intento 1: vuelve a pending con base de espera.
	if _, err := w.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	rec := e.get(t, id)
	if rec.Status != outbox.StatusPending || rec.Attempts != 1 || !strings.Contains(rec.LastError, "smtp timeout") {
		t.Fatalf("after 1st failure: %+v", rec)
	}
	if want := clk.Now().Add(base); !rec.NextAttemptAt.Equal(want) {
		t.Fatalf("next attempt = %s, want %s", rec.NextAttemptAt, want)
	}
	// Aún no vence: no se reintenta.
	if _, err := w.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if s.count(id) != 1 {
		t.Fatalf("retried before backoff elapsed (%d calls)", s.count(id))
	}

	// Intento 2: la espera se duplica.
	clk.Advance(base)
	if _, err := w.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	rec = e.get(t, id)
	if rec.Status != outbox.StatusPending || rec.Attempts != 2 {
		t.Fatalf("after 2nd failure: %+v", rec)
	}
	if want := clk.Now().Add(2 * base); !rec.NextAttemptAt.Equal(want) {
		t.Fatalf("next attempt = %s, want %s", rec.NextAttemptAt, want)
	}

	// Intento 3 = tope: pasa a dead y no se vuelve a intentar.
	clk.Advance(2 * base)
	st, err := w.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Dead < 1 {
		t.Fatalf("stats = %+v", st)
	}
	rec = e.get(t, id)
	if rec.Status != outbox.StatusDead || rec.Attempts != 3 {
		t.Fatalf("after 3rd failure: %+v", rec)
	}
	clk.Advance(24 * time.Hour)
	if _, err := w.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if s.count(id) != 3 {
		t.Fatalf("dead message was retried (%d calls)", s.count(id))
	}
}

func TestWorker_PermanentErrorIsNotRetried(t *testing.T) {
	e := setup(t)
	id := e.enqueue(t, "test")
	s := newRecSender(func(outbox.SendMessage) error { return outbox.PermanentError(errors.New("bad address")) })
	clk := newClock()
	w := newWorker(e, registry(t, "test", s), clk, outbox.WorkerOptions{MaxAttempts: 5})

	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	rec := e.get(t, id)
	if rec.Status != outbox.StatusFailed || rec.Attempts != 1 || rec.LastError != "bad address" {
		t.Fatalf("record = %+v", rec)
	}
	clk.Advance(48 * time.Hour)
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.count(id) != 1 {
		t.Fatalf("permanent failure was retried (%d calls)", s.count(id))
	}
}

func TestWorker_UnknownChannelFailsPermanently(t *testing.T) {
	e := setup(t)
	id := e.enqueue(t, "whatsapp")
	w := newWorker(e, outbox.NewRegistry(), newClock(), outbox.WorkerOptions{})
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	rec := e.get(t, id)
	if rec.Status != outbox.StatusFailed || !strings.Contains(rec.LastError, "no sender registered") {
		t.Fatalf("record = %+v", rec)
	}
}

func TestWorker_PanickingSenderDoesNotBreakTheRun(t *testing.T) {
	e := setup(t)
	id := e.enqueue(t, "test")
	s := newRecSender(func(outbox.SendMessage) error { panic("driver bug") })
	w := newWorker(e, registry(t, "test", s), newClock(), outbox.WorkerOptions{})
	if _, err := w.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	rec := e.get(t, id)
	if rec.Status != outbox.StatusPending || !strings.Contains(rec.LastError, "panic") {
		t.Fatalf("record = %+v", rec)
	}
}

// markSending simula un worker que reclamó el mensaje y murió.
func (e env) markSending(t *testing.T, id string, attempts int, lockedAgo time.Duration) {
	t.Helper()
	if _, err := e.db.Exec(
		`UPDATE outbound_messages SET status='sending', attempts=$2, locked_at=now() - make_interval(secs => $3) WHERE id=$1`,
		id, attempts, lockedAgo.Seconds()); err != nil {
		t.Fatal(err)
	}
}

func TestWorker_RecoversStuckSending(t *testing.T) {
	e := setup(t)
	stuck := e.enqueue(t, "test")
	fresh := e.enqueue(t, "test")
	exhausted := e.enqueue(t, "test")
	e.markSending(t, stuck, 1, time.Hour)
	e.markSending(t, fresh, 1, time.Second) // un envío legítimamente en curso
	e.markSending(t, exhausted, 3, time.Hour)

	s := newRecSender(nil)
	// Reloj real: el locked_at de arriba usa now() de la BD.
	w := outbox.NewWorker(e.repo, registry(t, "test", s), outbox.WorkerOptions{MaxAttempts: 3, StaleAfter: 10 * time.Minute})
	st, err := w.RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.Recovered < 2 {
		t.Fatalf("stats = %+v", st)
	}

	if rec := e.get(t, stuck); rec.Status != outbox.StatusSent || rec.Attempts != 2 || s.count(stuck) != 1 {
		t.Fatalf("stuck message not recovered and resent: %+v (calls %d)", rec, s.count(stuck))
	}
	if rec := e.get(t, fresh); rec.Status != outbox.StatusSending || s.count(fresh) != 0 {
		t.Fatalf("in-flight message must be left alone: %+v", rec)
	}
	rec := e.get(t, exhausted)
	if rec.Status != outbox.StatusDead || s.count(exhausted) != 0 || !strings.Contains(rec.LastError, "interrupted") {
		t.Fatalf("exhausted stuck message must go dead without sending: %+v", rec)
	}
}

func TestRepository_FencingRejectsStaleWorker(t *testing.T) {
	e := setup(t)
	id := e.enqueue(t, "test")
	e.markSending(t, id, 2, time.Second) // el segundo intento es el vigente
	ctx := context.Background()
	now := time.Now().UTC()

	if ok, err := e.repo.MarkSent(ctx, id, 1, "late", now); err != nil || ok {
		t.Fatalf("stale worker MarkSent: ok=%v err=%v, want rejected", ok, err)
	}
	if ok, err := e.repo.MarkFailure(ctx, id, 1, outbox.StatusFailed, now, "late", now); err != nil || ok {
		t.Fatalf("stale worker MarkFailure: ok=%v err=%v, want rejected", ok, err)
	}
	if got := e.get(t, id); got.Status != outbox.StatusSending {
		t.Fatalf("state was overwritten: %+v", got)
	}
	if ok, err := e.repo.MarkSent(ctx, id, 2, "ok", now); err != nil || !ok {
		t.Fatalf("current worker MarkSent: ok=%v err=%v", ok, err)
	}
}

func TestRepository_ReleaseDoesNotSpendAttempt(t *testing.T) {
	e := setup(t)
	id := e.enqueue(t, "test")
	e.markSending(t, id, 1, time.Second)
	if err := e.repo.Release(context.Background(), id, 1, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if rec := e.get(t, id); rec.Status != outbox.StatusPending || rec.Attempts != 0 || rec.LockedAt != nil {
		t.Fatalf("record = %+v", rec)
	}
}

func TestWorker_CancelledContextReleasesClaimedMessages(t *testing.T) {
	e := setup(t)
	ids := []string{e.enqueue(t, "test"), e.enqueue(t, "test"), e.enqueue(t, "test")}
	ctx, cancel := context.WithCancel(context.Background())
	s := newRecSender(func(outbox.SendMessage) error {
		cancel() // el apagado llega durante el primer envío del lote
		return nil
	})
	w := outbox.NewWorker(e.repo, registry(t, "test", s), outbox.WorkerOptions{BatchSize: 100})
	_, err := w.RunOnce(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	// Ningún propio queda atascado en "sending".
	for _, id := range ids {
		if st := e.get(t, id).Status; st == outbox.StatusSending {
			t.Fatalf("message %s left in sending after shutdown", id)
		}
	}
}

func TestJobs_DispatchRunsAndCleanupPurgesOldSent(t *testing.T) {
	e := setup(t)
	id := e.enqueue(t, "test")
	s := newRecSender(nil)
	w := outbox.NewWorker(e.repo, registry(t, "test", s), outbox.WorkerOptions{})
	js := outbox.Jobs(w, time.Minute, 30)
	if len(js) != 2 || js[0].Name != "outbox.dispatch" || js[1].Name != "outbox.cleanup" {
		t.Fatalf("jobs = %+v", js)
	}
	if err := js[0].Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.get(t, id).Status != outbox.StatusSent {
		t.Fatal("dispatch job did not send")
	}

	old := e.enqueue(t, "test")
	recent := e.enqueue(t, "test")
	pending := e.enqueue(t, "test")
	for id, ago := range map[string]string{old: "40 days", recent: "1 day"} {
		if _, err := e.db.Exec(`UPDATE outbound_messages SET status='sent', sent_at = now() - $2::interval WHERE id=$1`, id, ago); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := js[1].RunRows(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.Get(context.Background(), old); !errors.Is(err, outbox.ErrNotFound) {
		t.Fatalf("old sent message must be purged, err=%v", err)
	}
	for _, keep := range []string{recent, pending} {
		if _, err := e.repo.Get(context.Background(), keep); err != nil {
			t.Fatalf("message %s must be kept: %v", keep, err)
		}
	}
}

func TestJobs_NoCleanupWhenRetentionIsZero(t *testing.T) {
	w := outbox.NewWorker(nil, outbox.NewRegistry(), outbox.WorkerOptions{})
	js := outbox.Jobs(w, 0, 0)
	if len(js) != 1 || js[0].Name != "outbox.dispatch" || js[0].Interval <= 0 {
		t.Fatalf("jobs = %+v", js)
	}
}

func TestBackoff(t *testing.T) {
	base := 10 * time.Second
	for attempts, want := range map[int]time.Duration{0: base, 1: base, 2: 2 * base, 3: 4 * base, 4: 8 * base} {
		if got := outbox.Backoff(base, attempts); got != want {
			t.Errorf("Backoff(%d) = %s, want %s", attempts, got, want)
		}
	}
	if got := outbox.Backoff(base, 200); got != 6*time.Hour {
		t.Errorf("Backoff must be capped at 6h, got %s", got)
	}
}

func TestRepository_RetryOnlyFailedOrDead(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	dead := e.enqueue(t, "test")
	sent := e.enqueue(t, "test")
	if _, err := e.db.Exec(`UPDATE outbound_messages SET status='dead', attempts=5, last_error='x' WHERE id=$1`, dead); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`UPDATE outbound_messages SET status='sent' WHERE id=$1`, sent); err != nil {
		t.Fatal(err)
	}

	prev, err := e.repo.Retry(ctx, dead, time.Now().UTC())
	if err != nil || prev.Status != outbox.StatusDead || prev.Attempts != 5 {
		t.Fatalf("retry dead: prev=%+v err=%v", prev, err)
	}
	if rec := e.get(t, dead); rec.Status != outbox.StatusPending || rec.Attempts != 0 {
		t.Fatalf("after retry: %+v", rec)
	}
	if _, err := e.repo.Retry(ctx, sent, time.Now().UTC()); !errors.Is(err, outbox.ErrNotRetryable) {
		t.Fatalf("retry sent: err=%v, want ErrNotRetryable", err)
	}
	if _, err := e.repo.Retry(ctx, "missing", time.Now().UTC()); !errors.Is(err, outbox.ErrNotFound) {
		t.Fatalf("retry missing: err=%v, want ErrNotFound", err)
	}
}

func TestRepository_ListFiltersAndPaginates(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		e.enqueue(t, "test")
	}
	dead := e.enqueue(t, "test")
	if _, err := e.db.Exec(`UPDATE outbound_messages SET status='dead' WHERE id=$1`, dead); err != nil {
		t.Fatal(err)
	}
	items, total, err := e.repo.List(ctx, outbox.ListFilter{Status: "dead", Page: 1, PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range items {
		if it.Status != outbox.StatusDead {
			t.Fatalf("filter leaked status %s", it.Status)
		}
		if it.ID == dead {
			found = true
			if it.OrgName == "" {
				t.Fatal("org name must be joined")
			}
		}
	}
	if !found || total < 1 {
		t.Fatalf("dead message missing: total=%d", total)
	}
	page, _, err := e.repo.List(ctx, outbox.ListFilter{Page: 1, PageSize: 2, Sort: "attempts", SortDir: "asc"})
	if err != nil || len(page) != 2 {
		t.Fatalf("page size: len=%d err=%v", len(page), err)
	}
	// Una clave de orden desconocida no entra al SQL.
	if _, _, err := e.repo.List(ctx, outbox.ListFilter{Page: 1, PageSize: 5, Sort: "id; DROP TABLE users", SortDir: "asc"}); err != nil {
		t.Fatalf("unknown sort must fall back to the default: %v", err)
	}
}

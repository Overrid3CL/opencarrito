package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const (
	// maxBackoff acota el crecimiento exponencial de la espera entre intentos.
	maxBackoff = 6 * time.Hour
	// sendTimeout acota un envío individual: mientras tanto el mensaje está en
	// "sending" y no puede considerarse atascado (StaleAfter es bastante mayor).
	sendTimeout = 30 * time.Second
	// maxBatchesPerRun evita que una pasada monopolice el job si hay una cola
	// enorme; el resto sale en la siguiente ejecución.
	maxBatchesPerRun = 20
	// cleanupInterval: la retención se mide en días, una vez al día basta.
	cleanupInterval = 24 * time.Hour
)

var processedTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "outbox_messages_processed_total",
		Help: "Outbox messages processed by the worker, by channel and result (sent, retry, failed, dead).",
	},
	[]string{"channel", "result"},
)

// WorkerOptions configura el worker. Los valores no positivos toman el default.
type WorkerOptions struct {
	BatchSize   int
	MaxAttempts int
	BaseBackoff time.Duration
	StaleAfter  time.Duration
	Clock       func() time.Time
}

// OptionsFromConfig traduce OUTBOX_* a WorkerOptions.
func OptionsFromConfig(c config.OutboxConfig) WorkerOptions {
	return WorkerOptions{BatchSize: c.BatchSize, MaxAttempts: c.MaxAttempts, BaseBackoff: c.BaseBackoff, StaleAfter: c.StaleAfter}
}

// Worker reclama mensajes vencidos y los entrega con el Sender de su canal.
type Worker struct {
	repo        *Repository
	senders     *Registry
	batchSize   int
	maxAttempts int
	baseBackoff time.Duration
	staleAfter  time.Duration
	clock       func() time.Time
}

func NewWorker(repo *Repository, senders *Registry, opts WorkerOptions) *Worker {
	if opts.BatchSize <= 0 {
		opts.BatchSize = config.DefaultOutboxBatchSize
	}
	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = config.DefaultOutboxMaxAttempts
	}
	if opts.BaseBackoff <= 0 {
		opts.BaseBackoff = config.DefaultOutboxBaseBackoff
	}
	if opts.StaleAfter <= 0 {
		opts.StaleAfter = config.DefaultOutboxStaleAfter
	}
	if opts.Clock == nil {
		opts.Clock = func() time.Time { return time.Now().UTC() }
	}
	return &Worker{
		repo: repo, senders: senders, batchSize: opts.BatchSize, maxAttempts: opts.MaxAttempts,
		baseBackoff: opts.BaseBackoff, staleAfter: opts.StaleAfter, clock: opts.Clock,
	}
}

// Stats resume una pasada del worker; se loguea como log estructurado.
type Stats struct {
	Recovered int64 // mensajes atascados devueltos a la cola
	Claimed   int
	Sent      int
	Retried   int // fallo transitorio, reprogramado con backoff
	Failed    int // error permanente
	Dead      int // intentos agotados (incluye los recuperados sin intentos)
}

func (s Stats) idle() bool { return s == Stats{} }

// Backoff devuelve la espera tras el intento número attempts (1 = primero):
// base, 2*base, 4*base... con tope de maxBackoff.
func Backoff(base time.Duration, attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	d := base
	for i := 1; i < attempts; i++ {
		d *= 2
		if d >= maxBackoff || d <= 0 {
			return maxBackoff
		}
	}
	if d > maxBackoff {
		return maxBackoff
	}
	return d
}

// RunOnce ejecuta una pasada: recupera atascados y procesa lotes hasta vaciar
// lo vencido (o agotar maxBatchesPerRun). Los errores de BD abortan la pasada;
// los de envío se registran en cada mensaje.
func (w *Worker) RunOnce(ctx context.Context) (Stats, error) {
	var st Stats
	now := w.clock()
	requeued, dead, err := w.repo.RecoverStuck(ctx, now, now.Add(-w.staleAfter), w.maxAttempts)
	if err != nil {
		return st, err
	}
	st.Recovered = requeued + dead
	st.Dead += int(dead)

	for i := 0; i < maxBatchesPerRun && ctx.Err() == nil; i++ {
		batch, err := w.repo.Claim(ctx, w.clock(), w.batchSize)
		if err != nil {
			return st, err
		}
		st.Claimed += len(batch)
		for j, rec := range batch {
			if ctx.Err() != nil {
				// Apagado: lo reclamado y no intentado vuelve a la cola sin gastar intento.
				w.release(batch[j:])
				return st, ctx.Err()
			}
			w.deliver(ctx, rec, &st)
		}
		if len(batch) < w.batchSize {
			break
		}
	}
	return st, ctx.Err()
}

func (w *Worker) release(rest []Record) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, rec := range rest {
		if err := w.repo.Release(ctx, rec.ID, rec.Attempts, w.clock()); err != nil {
			slog.Error("outbox: release unprocessed message failed", "id", rec.ID, "err", err)
		}
	}
}

func (w *Worker) deliver(ctx context.Context, rec Record, st *Stats) {
	res, err := w.send(ctx, rec)
	// El resultado debe persistir aunque el contexto del job se cancele justo
	// ahora: perder la marca "sent" provocaría un reenvío.
	pctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	now := w.clock()

	if err == nil {
		ok, uerr := w.repo.MarkSent(pctx, rec.ID, rec.Attempts, res.ProviderMessageID, now)
		switch {
		case uerr != nil:
			slog.Error("outbox: mark sent failed (message may be resent)", "id", rec.ID, "err", uerr)
		case !ok:
			slog.Warn("outbox: lost the lock before marking sent (stale recovery raced a slow send)", "id", rec.ID)
		default:
			st.Sent++
			processedTotal.WithLabelValues(rec.Channel, "sent").Inc()
		}
		return
	}

	status, result := StatusPending, "retry"
	switch {
	case !IsRetryable(err):
		status, result = StatusFailed, "failed"
	case rec.Attempts >= w.maxAttempts:
		status, result = StatusDead, "dead"
	}
	next := now
	if status == StatusPending {
		next = now.Add(Backoff(w.baseBackoff, rec.Attempts))
	}
	ok, uerr := w.repo.MarkFailure(pctx, rec.ID, rec.Attempts, status, next, err.Error(), now)
	if uerr != nil {
		slog.Error("outbox: mark failure failed", "id", rec.ID, "err", uerr)
		return
	}
	if !ok {
		slog.Warn("outbox: lost the lock before marking failure", "id", rec.ID)
		return
	}
	processedTotal.WithLabelValues(rec.Channel, result).Inc()
	switch status {
	case StatusPending:
		st.Retried++
	case StatusFailed:
		st.Failed++
	case StatusDead:
		st.Dead++
	}
	slog.Warn("outbox: send failed",
		"id", rec.ID, "org_id", rec.OrgID, "channel", rec.Channel, "attempt", rec.Attempts,
		"outcome", result, "err", err)
}

var errNoSender = errors.New("no sender registered for channel")

// send invoca al Sender del canal con timeout y protección contra pánicos: un
// driver defectuoso no puede tumbar el job ni dejar el mensaje en "sending".
func (w *Worker) send(ctx context.Context, rec Record) (res SendResult, err error) {
	sender, ok := w.senders.Get(rec.Channel)
	if !ok {
		return SendResult{}, PermanentError(fmt.Errorf("%w %q", errNoSender, rec.Channel))
	}
	data := map[string]any{}
	if len(rec.Data) > 0 {
		_ = json.Unmarshal(rec.Data, &data)
	}
	sctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	defer func() {
		if r := recover(); r != nil {
			res, err = SendResult{}, RetryableError(fmt.Errorf("sender panic: %v", r))
		}
	}()
	return sender.Send(sctx, SendMessage{
		ID: rec.ID, OrgID: rec.OrgID, Channel: rec.Channel, Recipient: rec.Recipient,
		Subject: rec.Subject, Body: rec.Body, Template: rec.Template, Data: data,
		IdempotencyKey: rec.IdempotencyKey, Attempt: rec.Attempts,
	})
}

// Jobs devuelve los jobs del scheduler: envío (cada pollInterval) y limpieza de
// enviados antiguos (diaria; vacía con retentionDays <= 0).
func Jobs(w *Worker, pollInterval time.Duration, retentionDays int) []jobs.Job {
	if pollInterval <= 0 {
		pollInterval = config.DefaultOutboxPollInterval
	}
	out := []jobs.Job{{
		Name:     "outbox.dispatch",
		Interval: pollInterval,
		Timeout:  2 * time.Minute,
		Run: func(ctx context.Context) error {
			st, err := w.RunOnce(ctx)
			if !st.idle() {
				slog.InfoContext(ctx, "outbox dispatch",
					"claimed", st.Claimed, "sent", st.Sent, "retried", st.Retried,
					"failed", st.Failed, "dead", st.Dead, "recovered", st.Recovered)
			}
			return err
		},
	}}
	if retentionDays > 0 {
		out = append(out, jobs.Job{
			Name:     "outbox.cleanup",
			Interval: cleanupInterval,
			RunRows: func(ctx context.Context) (int64, error) {
				cutoff := w.clock().AddDate(0, 0, -retentionDays)
				return w.repo.PurgeSent(ctx, cutoff)
			},
		})
	}
	return out
}

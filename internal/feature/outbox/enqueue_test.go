package outbox_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
)

func countFor(t *testing.T, e env, key string) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM outbound_messages WHERE org_id = $1 AND idempotency_key = $2`,
		e.orgID, key).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEnqueue_IdempotentByKey(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	m := outbox.Message{OrgID: e.orgID, Channel: outbox.ChannelLog, Recipient: "a@x.cl", Subject: "s", IdempotencyKey: "same"}

	id1, created1, err := outbox.Enqueue(ctx, e.db, m)
	if err != nil || !created1 {
		t.Fatalf("first: created=%v err=%v", created1, err)
	}
	m.Subject = "otro asunto: la clave manda, no el contenido"
	id2, created2, err := outbox.Enqueue(ctx, e.db, m)
	if err != nil || created2 {
		t.Fatalf("second: created=%v err=%v", created2, err)
	}
	if id1 != id2 {
		t.Fatalf("duplicate returned a different id: %s vs %s", id1, id2)
	}
	if n := countFor(t, e, "same"); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if got := e.get(t, id1).Subject; got != "s" {
		t.Fatalf("original must be untouched, subject = %q", got)
	}
}

func TestEnqueue_SameKeyDifferentOrgsAreIndependent(t *testing.T) {
	a := setup(t)
	b := setup(t)
	ctx := context.Background()
	for _, e := range []env{a, b} {
		_, created, err := outbox.Enqueue(ctx, e.db, outbox.Message{
			OrgID: e.orgID, Channel: outbox.ChannelLog, Recipient: "a@x.cl", IdempotencyKey: "shared-key",
		})
		if err != nil || !created {
			t.Fatalf("org %s: created=%v err=%v", e.orgID, created, err)
		}
	}
}

func TestEnqueue_ConcurrentSameKeyCreatesOne(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	const n = 8
	results := make(chan bool, n)
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		go func() {
			_, created, err := outbox.Enqueue(ctx, e.db, outbox.Message{
				OrgID: e.orgID, Channel: outbox.ChannelLog, Recipient: "a@x.cl", IdempotencyKey: "race",
			})
			results <- created
			errs <- err
		}()
	}
	created := 0
	for i := 0; i < n; i++ {
		if <-results {
			created++
		}
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if created != 1 || countFor(t, e, "race") != 1 {
		t.Fatalf("created=%d rows=%d, want exactly 1", created, countFor(t, e, "race"))
	}
}

func TestEnqueue_RollbackLeavesNoMessage(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, created, err := outbox.Enqueue(ctx, tx, outbox.Message{
		OrgID: e.orgID, Channel: outbox.ChannelLog, Recipient: "a@x.cl", IdempotencyKey: "tx-rollback",
	})
	if err != nil || !created {
		t.Fatalf("enqueue in tx: created=%v err=%v", created, err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if n := countFor(t, e, "tx-rollback"); n != 0 {
		t.Fatalf("rollback left %d message(s)", n)
	}
	// Tras el rollback la clave vuelve a estar libre.
	if _, created, err := outbox.Enqueue(ctx, e.db, outbox.Message{
		OrgID: e.orgID, Channel: outbox.ChannelLog, Recipient: "a@x.cl", IdempotencyKey: "tx-rollback",
	}); err != nil || !created {
		t.Fatalf("re-enqueue after rollback: created=%v err=%v", created, err)
	}
}

func TestEnqueue_CommitPersists(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := outbox.Enqueue(ctx, tx, outbox.Message{
		OrgID: e.orgID, Channel: outbox.ChannelLog, Recipient: "a@x.cl", IdempotencyKey: "tx-commit",
	}); err != nil {
		t.Fatal(err)
	}
	// Dentro de la transacción un duplicado también se detecta.
	if _, created, err := outbox.Enqueue(ctx, tx, outbox.Message{
		OrgID: e.orgID, Channel: outbox.ChannelLog, Recipient: "a@x.cl", IdempotencyKey: "tx-commit",
	}); err != nil || created {
		t.Fatalf("dup in tx: created=%v err=%v", created, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if n := countFor(t, e, "tx-commit"); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
}

func TestEnqueue_Validation(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	ok := outbox.Message{OrgID: e.orgID, Channel: outbox.ChannelLog, Recipient: "a@x.cl", IdempotencyKey: "k"}
	cases := map[string]func(m *outbox.Message){
		"no org":        func(m *outbox.Message) { m.OrgID = "" },
		"bad channel":   func(m *outbox.Message) { m.Channel = "Email!" },
		"empty channel": func(m *outbox.Message) { m.Channel = "" },
		"no recipient":  func(m *outbox.Message) { m.Recipient = "  " },
		"no key":        func(m *outbox.Message) { m.IdempotencyKey = "" },
		"data not json": func(m *outbox.Message) { m.Data = map[string]any{"f": func() {}} },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			m := ok
			mut(&m)
			if _, _, err := outbox.Enqueue(ctx, e.db, m); !errors.Is(err, outbox.ErrInvalidMessage) {
				t.Fatalf("err = %v, want ErrInvalidMessage", err)
			}
		})
	}
}

func TestEnqueue_UnknownOrgRejectedByForeignKey(t *testing.T) {
	e := setup(t)
	_, _, err := outbox.Enqueue(context.Background(), e.db, outbox.Message{
		OrgID: "no-such-org", Channel: outbox.ChannelLog, Recipient: "a@x.cl", IdempotencyKey: "k",
	})
	if err == nil {
		t.Fatal("expected FK violation for unknown org")
	}
}

func TestService_EnqueueEmail(t *testing.T) {
	e := setup(t)
	svc := outbox.NewService(e.db, e.repo, nil)
	created, err := svc.EnqueueEmail(context.Background(), e.orgID, "svc-key", "ana@x.cl", "Asunto", "Cuerpo")
	if err != nil || !created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	created, err = svc.EnqueueEmail(context.Background(), e.orgID, "svc-key", "ana@x.cl", "Asunto", "Cuerpo")
	if err != nil || created {
		t.Fatalf("duplicate: created=%v err=%v", created, err)
	}
	var channel string
	if err := e.db.QueryRow(`SELECT channel FROM outbound_messages WHERE org_id=$1 AND idempotency_key='svc-key'`, e.orgID).Scan(&channel); err != nil || channel != outbox.ChannelEmail {
		t.Fatalf("channel=%q err=%v", channel, err)
	}
}

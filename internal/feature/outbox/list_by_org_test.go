package outbox_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/google/uuid"
)

func TestListByOrg_ListaDeEntregas(t *testing.T) {
	a := setup(t)
	b := setup(t)
	svc := outbox.NewService(a.db, a.repo, nil)
	idA1 := a.enqueueChannel(t, "webhook")
	idA2 := a.enqueueChannel(t, "webhook")
	_ = b.enqueueChannel(t, "webhook")
	_ = a.enqueueChannel(t, "email")

	got, err := svc.ListByOrg(context.Background(), a.orgID, "webhook", 25)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("A debería ver 2 webhooks, got %d", len(got))
	}
	if got[0].ID != idA2 && got[0].ID != idA1 {
		t.Fatalf("ids inesperados %#v", got)
	}
	for _, rec := range got {
		if rec.OrgID != a.orgID || rec.Channel != "webhook" {
			t.Fatalf("filtrado roto: %#v", rec)
		}
	}
}

func TestListByOrg_CorreosNoAparecen(t *testing.T) {
	e := setup(t)
	svc := outbox.NewService(e.db, e.repo, nil)
	_ = e.enqueueChannel(t, "email")
	got, err := svc.ListByOrg(context.Background(), e.orgID, "webhook", 25)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("los correos no deben aparecer: %#v", got)
	}
}

func TestRetryByOrg_EntregaDeOtraOrganizacion(t *testing.T) {
	a := setup(t)
	b := setup(t)
	svc := outbox.NewService(a.db, a.repo, nil)
	idB := b.enqueueChannel(t, "webhook")
	forceStatus(t, b, idB, outbox.StatusFailed)
	err := svc.RetryByOrg(context.Background(), a.orgID, "webhook", idB)
	if !errors.Is(err, outbox.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if b.get(t, idB).Status != outbox.StatusFailed {
		t.Fatal("la entrega de B no debió cambiar")
	}
}

func TestRetryByOrg_EntregaYaHecha(t *testing.T) {
	e := setup(t)
	svc := outbox.NewService(e.db, e.repo, nil)
	id := e.enqueueChannel(t, "webhook")
	forceStatus(t, e, id, outbox.StatusSent)
	err := svc.RetryByOrg(context.Background(), e.orgID, "webhook", id)
	if !errors.Is(err, outbox.ErrNotRetryable) {
		t.Fatalf("err = %v, want ErrNotRetryable", err)
	}
	if e.get(t, id).Status != outbox.StatusSent {
		t.Fatal("no debió reenviarse una entrega ya hecha")
	}
}

func (e env) enqueueChannel(t *testing.T, channel string) string {
	t.Helper()
	id, created, err := outbox.Enqueue(context.Background(), e.db, outbox.Message{
		OrgID: e.orgID, Channel: channel, Recipient: "https://example.com",
		Subject: "order.paid", Body: `{"ok":true}`,
		IdempotencyKey: "k-" + uuid.NewString(),
		Data:           map[string]any{"event_id": "evt_x", "livemode": false},
	})
	if err != nil || !created {
		t.Fatalf("enqueue: created=%v err=%v", created, err)
	}
	return id
}

func forceStatus(t *testing.T, e env, id string, st outbox.Status) {
	t.Helper()
	if _, err := e.db.Exec(`UPDATE outbound_messages SET status = $2 WHERE id = $1`, id, string(st)); err != nil {
		t.Fatal(err)
	}
}

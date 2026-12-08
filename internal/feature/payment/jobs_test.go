package payment_test

import (
	"context"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/google/uuid"
)

func TestNotificacionPerdida(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	later := time.Now().Add(2 * time.Minute)
	f.pay.SetClock(func() time.Time { return later })
	f.onlyThisDue(t, p.ID)
	if _, err := f.pay.ReconcileDue(context.Background(), later); err != nil {
		t.Fatal(err)
	}
	status, _ := f.paymentStatus(t, p.ID)
	orderStatus, _, _, _ := f.orderState(t, o.ID)
	if status != payment.StatusPaid || orderStatus != "paid" {
		t.Fatalf("pago %s pedido %s", status, orderStatus)
	}
}

func TestPagoAbandonado(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	later := time.Now().Add(31 * time.Minute)
	f.pay.SetClock(func() time.Time { return later })
	f.onlyThisDue(t, p.ID)
	if _, err := f.pay.ReconcileDue(context.Background(), later); err != nil {
		t.Fatal(err)
	}
	status, _ := f.paymentStatus(t, p.ID)
	if status != payment.StatusExpired {
		t.Fatalf("pago %s", status)
	}
}

func TestCobroQueNuncaSeCreo(t *testing.T) {
	f := newFix(t)
	o, _ := f.placeOrder(t, false)
	id := uuid.NewString()
	created := time.Now().Add(-31 * time.Minute).UTC()
	expires := time.Now().Add(-time.Minute).UTC()
	if _, err := f.db.Exec(`
		INSERT INTO payments (
			id, org_id, order_id, livemode, attempt, gateway, status, amount, currency,
			redirect_url, return_url, failure_reason, created_at, updated_at, expires_at
		) VALUES ($1,$2,$3,false,1,'fake','created',29970,'CLP','','http://localhost/gracias','',$4,$4,$5)`,
		id, f.orgID, o.ID, created, expires); err != nil {
		t.Fatal(err)
	}
	f.onlyThisDue(t, id)
	if _, err := f.pay.ReconcileDue(context.Background(), time.Now()); err != nil {
		t.Fatal(err)
	}
	status, reason := f.paymentStatus(t, id)
	if status != payment.StatusFailed || reason != payment.ReasonCreateAbandoned {
		t.Fatalf("pago %s %s", status, reason)
	}
}

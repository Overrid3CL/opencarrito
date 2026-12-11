package payment_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

func TestPagoAprobado(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	paidAt := time.Now().UTC()
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP", PaidAt: &paidAt})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceReturn); err != nil {
		t.Fatal(err)
	}
	status, _ := f.paymentStatus(t, p.ID)
	orderStatus, paid, _, _ := f.orderState(t, o.ID)
	if status != payment.StatusPaid || orderStatus != "paid" || !paid.Valid {
		t.Fatalf("pago %s pedido %s paid_at %v", status, orderStatus, paid.Valid)
	}
	ev := f.events(t, p.ID)
	var saw bool
	for _, e := range ev {
		if e.From == payment.StatusPending && e.To == payment.StatusPaid {
			saw = true
		}
	}
	if !saw {
		t.Fatalf("eventos %#v", ev)
	}
}

func TestPagoRechazado(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderFailed, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceWebhook); err != nil {
		t.Fatal(err)
	}
	status, _ := f.paymentStatus(t, p.ID)
	orderStatus, _, _, _ := f.orderState(t, o.ID)
	if status != payment.StatusFailed || orderStatus != "pending_payment" {
		t.Fatalf("pago %s pedido %s", status, orderStatus)
	}
}

func TestLaPasarelaAunNoSabe(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	var status string
	var checked sql.NullTime
	var updated time.Time
	if err := f.db.QueryRow(`SELECT status, last_checked_at, updated_at FROM payments WHERE id = $1`, p.ID).Scan(&status, &checked, &updated); err != nil {
		t.Fatal(err)
	}
	if status != payment.StatusPending || !checked.Valid {
		t.Fatalf("status %s checked %v", status, checked.Valid)
	}
}

func TestTransicionNoPermitida(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderFailed, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceWebhook); err != nil {
		t.Fatal(err)
	}
	status, _ := f.paymentStatus(t, p.ID)
	orderStatus, _, _, _ := f.orderState(t, o.ID)
	if status != payment.StatusPaid || orderStatus != "paid" {
		t.Fatalf("pago %s pedido %s", status, orderStatus)
	}
}

func TestPagoQueLlegaDespuesDeVencer(t *testing.T) {
	f := newFix(t)
	// El pedido y el pago nacen tres horas atrás: ExpireDue recorre toda la base y,
	// con una fecha futura, vencería pedidos vigentes de otros paquetes que corren a la vez.
	later := time.Now()
	created := later.Add(-3 * time.Hour)
	f.pay.SetClock(func() time.Time { return created })
	f.orders.SetClock(func() time.Time { return created })
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.pay.SetClock(func() time.Time { return later })
	f.orders.SetClock(func() time.Time { return later })
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	if _, err := f.orders.ExpireDue(context.Background(), later); err != nil {
		t.Fatal(err)
	}
	payStatus, _ := f.paymentStatus(t, p.ID)
	orderStatus, _, _, _ := f.orderState(t, o.ID)
	if payStatus != payment.StatusExpired || orderStatus != "expired" {
		t.Fatalf("antes pago %s pedido %s", payStatus, orderStatus)
	}
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	payStatus, _ = f.paymentStatus(t, p.ID)
	orderStatus, paid, _, _ := f.orderState(t, o.ID)
	if payStatus != payment.StatusPaid || orderStatus != "paid" || !paid.Valid {
		t.Fatalf("después pago %s pedido %s", payStatus, orderStatus)
	}
}

func TestMontoDistinto(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	var hooks int
	f.pay.OnPaid(func(context.Context, *sql.Tx, order.Order, payment.Payment) error {
		hooks++
		return nil
	})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 1000, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceReturn); err != nil {
		t.Fatal(err)
	}
	status, _ := f.paymentStatus(t, p.ID)
	orderStatus, _, review, reason := f.orderState(t, o.ID)
	if status != payment.StatusPaid || orderStatus != "pending_payment" || !review || reason != payment.ReasonAmountMismatch || hooks != 0 {
		t.Fatalf("pago %s pedido %s review %v %s hooks %d", status, orderStatus, review, reason, hooks)
	}
}

func TestSegundoCobroDelMismoPedido(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	first, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(first.ProviderRef, payment.ProviderState{Status: payment.ProviderFailed, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), first.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	second, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(second.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), second.ID, payment.SourceReturn); err != nil {
		t.Fatal(err)
	}
	_, paidAt, _, _ := f.orderState(t, o.ID)
	if !paidAt.Valid {
		t.Fatal("el pedido no quedó pagado")
	}
	f.gw.SetState(first.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), first.ID, payment.SourceWebhook); err != nil {
		t.Fatal(err)
	}
	status, _ := f.paymentStatus(t, first.ID)
	_, paidAt2, review, reason := f.orderState(t, o.ID)
	if status != payment.StatusPaid || !review || reason != payment.ReasonDuplicatePayment || !paidAt2.Time.Equal(paidAt.Time) {
		t.Fatalf("intento1 %s review %v %s paid_at %s vs %s", status, review, reason, paidAt2.Time, paidAt.Time)
	}
}

func TestUnaAccionFalla(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	calls := 0
	f.pay.OnPaid(func(context.Context, *sql.Tx, order.Order, payment.Payment) error {
		calls++
		if calls == 1 {
			return errors.New("outbox")
		}
		return nil
	})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err == nil {
		t.Fatal("la acción fallida no se propagó")
	}
	status, _ := f.paymentStatus(t, p.ID)
	orderStatus, _, _, _ := f.orderState(t, o.ID)
	if status != payment.StatusPending || orderStatus != "pending_payment" {
		t.Fatalf("tras el fallo pago %s pedido %s", status, orderStatus)
	}
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	status, _ = f.paymentStatus(t, p.ID)
	orderStatus, _, _, _ = f.orderState(t, o.ID)
	if status != payment.StatusPaid || orderStatus != "paid" || calls != 2 {
		t.Fatalf("después pago %s pedido %s calls %d", status, orderStatus, calls)
	}
}

func TestHistoriaDeUnPagoAprobado(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnRef})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	rec := do(f.router(), "GET", "/api/public/v1/orders/"+token+"/payments/"+p.ID+"/return", "", "", "")
	if rec.Code != 303 {
		t.Fatalf("retorno %d %s", rec.Code, rec.Body.String())
	}
	ev := f.events(t, p.ID)
	if len(ev) != 3 {
		t.Fatalf("eventos %#v", ev)
	}
	if ev[0].Kind != "created" || ev[0].Source != payment.SourceCreate {
		t.Fatalf("creación %#v", ev[0])
	}
	if ev[1].From != payment.StatusCreated || ev[1].To != payment.StatusPending || ev[1].Source != payment.SourceCreate {
		t.Fatalf("pending %#v", ev[1])
	}
	if ev[2].From != payment.StatusPending || ev[2].To != payment.StatusPaid || ev[2].Source != payment.SourceReturn {
		t.Fatalf("paid %#v", ev[2])
	}
}

func TestBitacoraSinCredenciales(t *testing.T) {
	f := newFix(t)
	marker := "valor-que-no-debe-persistir"
	gw := echoGateway{
		id:    "echo",
		creds: map[string]string{"clave": marker},
		state: payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"},
		detail: map[string]any{
			"clave": marker,
			"note":  "cobro confirmado",
			"echo":  marker,
		},
	}
	if err := f.reg.Register(payment.Registration{Gateway: gw, Config: gw}); err != nil {
		t.Fatal(err)
	}
	_, token := f.placeOrder(t, false)
	p, created, err := f.pay.Start(context.Background(), f.principal(false), token, payment.StartInput{Gateway: "echo", ReturnURL: returnURL})
	if err != nil || !created {
		t.Fatal(err, created)
	}
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceWebhook); err != nil {
		t.Fatal(err)
	}
	for _, e := range f.events(t, p.ID) {
		if strings.Contains(e.Detail, marker) || strings.Contains(e.Detail, "clave") {
			t.Fatalf("el evento guarda credenciales: %s", e.Detail)
		}
	}
}

func TestMontoDistinto_Moneda(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: amount.Minor(29970), Currency: "USD"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	_, _, review, reason := f.orderState(t, p.OrderID)
	if !review || reason != payment.ReasonAmountMismatch {
		t.Fatalf("review %v %s", review, reason)
	}
}

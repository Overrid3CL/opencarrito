package payment_test

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

func (f *fix) orderActor() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: f.userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: f.orgID, UserID: f.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: f.orgID, UserID: f.userID}
}

func TestLaCancelacionNoMueveDinero_PagosIntactos(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	createsBefore := f.gw.CreateCalls()
	ctx, sc := f.orderActor()
	if _, err := f.orders.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: order.StatusPaid}); err != nil {
		t.Fatal(err)
	}
	status, _ := f.paymentStatus(t, p.ID)
	if status != payment.StatusPaid {
		t.Fatalf("pago %s", status)
	}
	if f.gw.CreateCalls() != createsBefore {
		t.Fatalf("la cancelación llamó a la pasarela: antes %d después %d", createsBefore, f.gw.CreateCalls())
	}
}

func TestPagoQueLlegaAUnPedidoCancelado_CancelacionYPagoCasiALaVez(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	var hooks int
	f.pay.OnPaid(func(context.Context, *sql.Tx, order.Order, payment.Payment) error {
		hooks++
		return nil
	})
	ctx, sc := f.orderActor()
	if _, err := f.orders.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: order.StatusPendingPayment}); err != nil {
		t.Fatal(err)
	}
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	orderStatus, _, review, reason := f.orderState(t, o.ID)
	payStatus, _ := f.paymentStatus(t, p.ID)
	if orderStatus != order.StatusCancelled || !review || reason != payment.ReasonOrderNotPayable {
		t.Fatalf("pedido %s review %v %s", orderStatus, review, reason)
	}
	if payStatus != payment.StatusPaid {
		t.Fatalf("pago %s", payStatus)
	}
	if hooks != 0 {
		t.Fatalf("se envió el correo de pagado (%d hooks)", hooks)
	}
}

func TestPagoQueLlegaAUnPedidoCancelado_PedidoCanceladoNoAdmitePagosNuevos(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	ctx, sc := f.orderActor()
	if _, err := f.orders.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: order.StatusPendingPayment}); err != nil {
		t.Fatal(err)
	}
	_, _, err := f.pay.Start(context.Background(), f.principal(false), token, payment.StartInput{
		Gateway: "fake", ReturnURL: returnURL,
	})
	if !errors.Is(err, payment.ErrOrderNotPayable) {
		t.Fatalf("err %v", err)
	}
	if f.countPayments(t, o.ID) != 0 {
		t.Fatalf("se creó un pago")
	}
}

func TestCancelYReconcileConcurrentes(t *testing.T) {
	const rounds = 50
	for i := 0; i < rounds; i++ {
		f := newFix(t)
		o, token := f.placeOrder(t, false)
		p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
		f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})

		var cancelErr, reconcileErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			ctx, sc := f.orderActor()
			_, cancelErr = f.orders.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: order.StatusPendingPayment})
		}()
		go func() {
			defer wg.Done()
			reconcileErr = f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob)
		}()
		wg.Wait()
		if reconcileErr != nil {
			t.Fatalf("ronda %d reconcile: %v", i, reconcileErr)
		}

		orderStatus, _, review, reason := f.orderState(t, o.ID)
		payStatus, _ := f.paymentStatus(t, p.ID)

		switch {
		case orderStatus == order.StatusPaid && errors.Is(cancelErr, order.ErrStale):
			if payStatus != payment.StatusPaid {
				t.Fatalf("ronda %d: pedido paid con pago %s", i, payStatus)
			}
		case orderStatus == order.StatusCancelled && cancelErr == nil:
			if payStatus != payment.StatusPaid || !review || reason != payment.ReasonOrderNotPayable {
				t.Fatalf("ronda %d: cancelado sin revisión (pago %s review %v %s)", i, payStatus, review, reason)
			}
		default:
			t.Fatalf("ronda %d: resultado inválido pedido=%s cancelErr=%v pago=%s review=%v %s",
				i, orderStatus, cancelErr, payStatus, review, reason)
		}
	}
}

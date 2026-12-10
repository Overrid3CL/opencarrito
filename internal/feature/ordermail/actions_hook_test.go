package ordermail_test

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

func (e *env) orderActor() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: e.userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: e.orgID, UserID: e.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: e.orgID, UserID: e.userID}
}

func (e *env) markPaid(t *testing.T, id string) {
	t.Helper()
	tx, err := e.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	o, err := e.orders.GetByID(context.Background(), e.orgID, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.orders.MarkPaid(context.Background(), tx, e.orgID, id, o.CreatedAt); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestCorreoDePedidoDespachado_SinAviso(t *testing.T) {
	e := newEnv(t, "")
	e.orders.OnFulfilled(e.mails.FulfilledHook)
	o := e.place(t)
	e.markPaid(t, o.ID)
	ctx, sc := e.orderActor()
	if _, err := e.orders.Fulfill(ctx, sc, o.ID, order.FulfillInput{NotifyBuyer: false}); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, o.ID); n != 0 {
		t.Fatalf("correos %d", n)
	}
}

func TestCorreoDePedidoDespachado_RetiroEnTienda(t *testing.T) {
	e := newEnv(t, "")
	e.orders.OnFulfilled(e.mails.FulfilledHook)
	o, _, err := e.orders.Create(context.Background(), publicapi.Principal{OrgID: e.orgID, Livemode: false}, order.CreateInput{
		Items:          []pricing.Line{{ProductID: "polera-negra", Quantity: 2}},
		Customer:       order.Customer{Email: "ana@example.com", Name: "Ana"},
		ShippingMethod: "pickup",
		ExpectedTotal:  25980,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.markPaid(t, o.ID)
	ctx, sc := e.orderActor()
	if _, err := e.orders.Fulfill(ctx, sc, o.ID, order.FulfillInput{NotifyBuyer: true}); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, o.ID); n != 0 {
		t.Fatalf("correos %d", n)
	}
}

func TestCorreoDePedidoDespachado_DosVeces(t *testing.T) {
	e := newEnv(t, "")
	e.orders.OnFulfilled(e.mails.FulfilledHook)
	o := e.place(t)
	e.markPaid(t, o.ID)
	ctx, sc := e.orderActor()
	got, err := e.orders.Fulfill(ctx, sc, o.ID, order.FulfillInput{
		NotifyBuyer: true,
		Tracking:    order.Tracking{Number: "123"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if e.count(t, o.ID) != 1 {
		t.Fatalf("claves %v", e.keys(t, o.ID))
	}
	tx, err := e.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := e.mails.FulfilledHook(context.Background(), tx, order.ActionEvent{
		Order: got, NotifyBuyer: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	keys := e.keys(t, o.ID)
	if len(keys) != 1 || keys[0] != "order:"+o.ID+":fulfilled:buyer" {
		t.Fatalf("claves %v", keys)
	}
}

func TestCorreoDePedidoCancelado_SinAviso(t *testing.T) {
	e := newEnv(t, "")
	e.orders.OnCancelled(e.mails.CancelledHook)
	o := e.place(t)
	ctx, sc := e.orderActor()
	if _, err := e.orders.Cancel(ctx, sc, o.ID, order.CancelInput{
		ExpectedStatus: order.StatusPendingPayment, NotifyBuyer: false,
	}); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, o.ID); n != 0 {
		t.Fatalf("correos %d", n)
	}
}

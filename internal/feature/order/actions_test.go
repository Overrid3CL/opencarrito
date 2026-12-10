package order_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

func (f fixture) withAudit() {
	f.svc.SetAudit(audit.NewRecorder(f.db))
}

func (f fixture) markPaid(t *testing.T, id string) {
	t.Helper()
	tx, err := f.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := f.svc.MarkPaid(context.Background(), tx, f.orgID, id, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) actorCtx() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: f.userID, Email: "owner@example.com"})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: f.orgID, UserID: f.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: f.orgID, UserID: f.userID}
}

func TestCancelarUnPedido_PedidoSinPagar(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	ctx, sc := f.actorCtx()
	got, err := f.svc.Cancel(ctx, sc, o.ID, order.CancelInput{
		ExpectedStatus: order.StatusPendingPayment, Reason: "Sin stock",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != order.StatusCancelled || got.CancelReason != "Sin stock" || got.CancelledAt == nil {
		t.Fatalf("cancelación %#v", got)
	}
}

func TestCancelarUnPedido_PedidoPagadoSinEntregar(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	got, err := f.svc.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: order.StatusPaid})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != order.StatusCancelled {
		t.Fatalf("status %s", got.Status)
	}
}

func TestCancelarUnPedido_PedidoYaEntregado(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	if _, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{}); err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: order.StatusPaid})
	if !errors.Is(err, order.ErrNotCancellable) {
		t.Fatalf("err %v", err)
	}
	got, err := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if err != nil || got.Status != order.StatusPaid {
		t.Fatalf("pedido %#v err %v", got, err)
	}
}

func TestCancelarUnPedido_PedidoVencidoOYaCancelado(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	ctx, sc := f.actorCtx()
	for _, status := range []string{order.StatusExpired, order.StatusCancelled} {
		o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.db.Exec(`UPDATE orders SET status = $1 WHERE id = $2 AND org_id = $3`, status, o.ID, f.orgID); err != nil {
			t.Fatal(err)
		}
		_, err = f.svc.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: status})
		if !errors.Is(err, order.ErrNotCancellable) {
			t.Fatalf("%s: err %v", status, err)
		}
		var n int
		if err := f.db.QueryRow(`SELECT count(*) FROM audit_log WHERE entity_id = $1 AND action = $2`, o.ID, audit.ActionOrderCancelled).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s registró %d cancelaciones", status, n)
		}
	}
}

func TestCancelarUnPedido_MotivoDemasiadoLargo(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	ctx, sc := f.actorCtx()
	_, err = f.svc.Cancel(ctx, sc, o.ID, order.CancelInput{
		ExpectedStatus: order.StatusPendingPayment,
		Reason:         strings.Repeat("x", 501),
	})
	var invalid *order.ValidationError
	if !errors.As(err, &invalid) || invalid.Fields["reason"] == "" {
		t.Fatalf("err %#v", err)
	}
	got, _ := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if got.Status != order.StatusPendingPayment {
		t.Fatalf("status %s", got.Status)
	}
}

func TestCancelarExigeHaberVistoElEstadoActual_ElPagoLlegoMientrasElDialogoEstabaAbierto(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	_, err = f.svc.Cancel(ctx, sc, o.ID, order.CancelInput{ExpectedStatus: order.StatusPendingPayment})
	if !errors.Is(err, order.ErrStale) {
		t.Fatalf("err %v", err)
	}
	got, _ := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if got.Status != order.StatusPaid {
		t.Fatalf("status %s", got.Status)
	}
}

func TestMarcarLaEntrega_PedidoPagadoConDespacho(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	got, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != order.StatusPaid || got.FulfillmentStatus != order.FulfillmentFulfilled || got.FulfilledAt == nil {
		t.Fatalf("%#v", got)
	}
}

func TestMarcarLaEntrega_PedidoPagadoConRetiro(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	f.configureStore(t, true, "3990", true)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "pickup", 25980))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	got, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{
		Tracking: order.Tracking{Carrier: "Ignorado", Number: "X", URL: "https://example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.FulfillmentStatus != order.FulfillmentFulfilled || got.TrackingCarrier != "" || got.TrackingNumber != "" {
		t.Fatalf("%#v", got)
	}
}

func TestMarcarLaEntrega_PedidoSinPagar(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	ctx, sc := f.actorCtx()
	for _, status := range []string{order.StatusPendingPayment, order.StatusExpired, order.StatusCancelled} {
		o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
		if err != nil {
			t.Fatal(err)
		}
		if status != order.StatusPendingPayment {
			if _, err := f.db.Exec(`UPDATE orders SET status = $1 WHERE id = $2`, status, o.ID); err != nil {
				t.Fatal(err)
			}
		}
		_, err = f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{})
		if !errors.Is(err, order.ErrNotFulfillable) {
			t.Fatalf("%s: %v", status, err)
		}
	}
}

func TestMarcarLaEntrega_DosVeces(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	first, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{NotifyBuyer: true})
	if err != nil {
		t.Fatal(err)
	}
	var hooks int
	f.svc.OnFulfilled(func(context.Context, *sql.Tx, order.ActionEvent) error {
		hooks++
		return nil
	})
	_, err = f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{NotifyBuyer: true})
	if !errors.Is(err, order.ErrNotFulfillable) {
		t.Fatalf("err %v", err)
	}
	got, _ := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if got.FulfilledAt == nil || hooks != 0 {
		t.Fatalf("fecha %#v hooks %d", got.FulfilledAt, hooks)
	}
	if !got.FulfilledAt.Truncate(time.Microsecond).Equal(first.FulfilledAt.Truncate(time.Microsecond)) {
		t.Fatalf("fecha cambió: got %v first %v", got.FulfilledAt, first.FulfilledAt)
	}
}

func TestDatosDeSeguimiento_ConSeguimiento(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	got, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{
		Tracking: order.Tracking{
			Carrier: "Starken",
			Number:  "123456",
			URL:     "https://www.starken.cl/seguimiento?codigo=123456",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.TrackingCarrier != "Starken" || got.TrackingNumber != "123456" ||
		got.TrackingURL != "https://www.starken.cl/seguimiento?codigo=123456" {
		t.Fatalf("%#v", got)
	}
}

func TestDatosDeSeguimiento_SinSeguimiento(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	got, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{})
	if err != nil {
		t.Fatal(err)
	}
	if got.FulfillmentStatus != order.FulfillmentFulfilled || got.TrackingCarrier != "" || got.TrackingNumber != "" || got.TrackingURL != "" {
		t.Fatalf("%#v", got)
	}
}

func TestDatosDeSeguimiento_EnlaceQueNoEsWeb(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	for _, raw := range []string{"javascript:alert(1)", "starken.cl/123"} {
		_, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{
			Tracking: order.Tracking{URL: raw},
		})
		var invalid *order.ValidationError
		if !errors.As(err, &invalid) || invalid.Fields["tracking_url"] == "" {
			t.Fatalf("%s: %#v", raw, err)
		}
	}
	got, _ := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if got.FulfillmentStatus != order.FulfillmentUnfulfilled {
		t.Fatalf("status %s", got.FulfillmentStatus)
	}
}

func TestCorregirElSeguimiento_NumeroMalEscrito(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	if _, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{
		Tracking: order.Tracking{Number: "111"},
	}); err != nil {
		t.Fatal(err)
	}
	var hooks int
	f.svc.OnFulfilled(func(context.Context, *sql.Tx, order.ActionEvent) error {
		hooks++
		return nil
	})
	got, err := f.svc.UpdateTracking(ctx, sc, o.ID, order.Tracking{Number: "222"})
	if err != nil {
		t.Fatal(err)
	}
	if got.TrackingNumber != "222" || hooks != 0 {
		t.Fatalf("%#v hooks %d", got, hooks)
	}
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM outbound_messages WHERE reference_id = $1`, o.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("correos %d", n)
	}
}

func TestCorregirElSeguimiento_PedidoNoDespachado(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	_, err = f.svc.UpdateTracking(ctx, sc, o.ID, order.Tracking{Number: "1"})
	if !errors.Is(err, order.ErrNoTracking) {
		t.Fatalf("err %v", err)
	}
}

func TestRegistroDeAuditoria_CancelacionRegistrada(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	if _, err := f.svc.Cancel(ctx, sc, o.ID, order.CancelInput{
		ExpectedStatus: order.StatusPaid, Reason: "Sin stock",
	}); err != nil {
		t.Fatal(err)
	}
	var action, actorID, meta string
	err = f.db.QueryRow(`
		SELECT action, actor_id, metadata::text FROM audit_log
		WHERE org_id = $1 AND entity_id = $2 AND action = $3`,
		f.orgID, o.ID, audit.ActionOrderCancelled,
	).Scan(&action, &actorID, &meta)
	if err != nil {
		t.Fatal(err)
	}
	if actorID != f.userID {
		t.Fatalf("actor %s", actorID)
	}
	if !strings.Contains(meta, `"was_paid": true`) || strings.Contains(meta, "ana@example.com") || strings.Contains(meta, "Sin stock") {
		t.Fatalf("metadata %s", meta)
	}
}

func TestSiElCorreoNoSePuedeEncolar_LaEntregaNoQuedaMarcada(t *testing.T) {
	f := newFixture(t)
	f.withAudit()
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	boom := errors.New("outbox down")
	f.svc.OnFulfilled(func(context.Context, *sql.Tx, order.ActionEvent) error {
		return boom
	})
	ctx, sc := f.actorCtx()
	_, err = f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{NotifyBuyer: true})
	if !errors.Is(err, boom) {
		t.Fatalf("err %v", err)
	}
	got, _ := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if got.FulfillmentStatus != order.FulfillmentUnfulfilled || got.FulfilledAt != nil {
		t.Fatalf("%#v", got)
	}
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM audit_log WHERE entity_id = $1 AND action = $2`, o.ID, audit.ActionOrderFulfilled).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("auditoría %d", n)
	}
}

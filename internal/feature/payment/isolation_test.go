package payment_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestPagarElPedidoDeOtraTienda(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	orgB, userB := testdb.SeedOrg(t, f.db)
	ctxB := authctx.WithUser(context.Background(), authctx.User{ID: userB})
	ctxB = orgctx.WithOrgMember(ctxB, orgctx.OrgMember{OrgID: orgB, UserID: userB, Role: orgctx.RoleOwner})
	scB := scope.Scope{OrgID: orgB, UserID: userB}
	if _, err := f.stores.Ensure(ctxB, scB); err != nil {
		t.Fatal(err)
	}
	if _, err := f.stores.Update(ctxB, scB, store.UpdateInput{
		PublicName: "Otra", DeliveryEnabled: true, ShippingFlatCost: "0",
	}); err != nil {
		t.Fatal(err)
	}
	keyB, _, err := f.stores.ActiveKeys(ctxB, orgB)
	if err != nil {
		t.Fatal(err)
	}
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", keyB, payBody("fake", returnURL, 0), "")
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestAislamientoEntreOrganizaciones_PedidoDeOtraOrganizacion(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	orgB, _ := testdb.SeedOrg(t, f.db)
	rows, err := f.pay.ListByOrder(context.Background(), orgB, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("B vio %d pagos de A", len(rows))
	}
	panel, err := f.pay.ListForPanel(context.Background(), orgB, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(panel) != 0 {
		t.Fatalf("el panel de B recibió %d pagos", len(panel))
	}
	own, err := f.pay.ListByOrder(context.Background(), f.orgID, o.ID)
	if err != nil || len(own) != 1 || own[0].ID != p.ID {
		t.Fatalf("A no vio su pago: %v %+v", err, own)
	}
}

func TestAislamientoEntreOrganizaciones_Listado(t *testing.T) {
	a := newFix(t)
	_, tokenA := a.placeOrder(t, false)
	payA, _ := a.start(t, tokenA, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})

	b := newFix(t)
	_, tokenB := b.placeOrder(t, false)
	payB, _ := b.start(t, tokenB, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})

	rows, err := a.pay.ListByOrder(context.Background(), a.orgID, payA.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ID != payA.ID {
		t.Fatalf("listado de A: %+v", rows)
	}
	for _, row := range rows {
		if row.ID == payB.ID || row.OrgID == b.orgID {
			t.Fatal("el listado de pagos de A incluye un pago de B")
		}
	}
}

func TestLastStatus_NoCruzaOrganizaciones(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderFailed, Amount: 29970, Currency: "CLP"})
	if err := f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	orgB, _ := testdb.SeedOrg(t, f.db)
	status, ok, err := f.pay.LastStatus(context.Background(), orgB, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ok || status != "" {
		t.Fatalf("B vio %q ok %v", status, ok)
	}
	status, ok, err = f.pay.LastStatus(context.Background(), f.orgID, o.ID)
	if err != nil || !ok || status != payment.StatusFailed {
		t.Fatalf("A status %q ok %v err %v", status, ok, err)
	}
}

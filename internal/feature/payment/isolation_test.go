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

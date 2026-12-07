package store_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
)

func TestAislamiento_EliminarUnDominioAjeno(t *testing.T) {
	db := setupDB(t)
	orgA, userA := seedNamedOrg(t, db, "Tienda A")
	orgB, userB := seedNamedOrg(t, db, "Tienda B")
	svc := newService(db)
	ctxA := ownerCtx(orgA, userA)
	ctxB := ownerCtx(orgB, userB)
	if _, err := svc.Ensure(ctxA, ownerScope(orgA, userA)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Ensure(ctxB, ownerScope(orgB, userB)); err != nil {
		t.Fatal(err)
	}
	domainB, err := svc.AddDomain(ctxB, ownerScope(orgB, userB), "tienda-b.cl")
	if err != nil {
		t.Fatal(err)
	}

	h := settingsRouter(svc, "owner", userA)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/domains/"+domainB.ID+"/delete", orgA, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, quiero 404; body %s", rec.Code, rec.Body.String())
	}
	listB, err := svc.ListDomains(ctxB, ownerScope(orgB, userB))
	if err != nil || len(listB) != 1 || listB[0].ID != domainB.ID || listB[0].Host != "tienda-b.cl" {
		t.Fatalf("el dominio de B no sobrevivió: %+v err=%v", listB, err)
	}
}

func TestAislamiento_GetListDomainsYActiveKeysNoCruzanOrganizaciones(t *testing.T) {
	db := setupDB(t)
	orgA, userA := seedNamedOrg(t, db, "Tienda A")
	orgB, userB := seedNamedOrg(t, db, "Tienda B")
	svc := newService(db)
	ctxA := ownerCtx(orgA, userA)
	ctxB := ownerCtx(orgB, userB)
	if _, err := svc.Ensure(ctxA, ownerScope(orgA, userA)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Ensure(ctxB, ownerScope(orgB, userB)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Update(ctxB, ownerScope(orgB, userB), store.UpdateInput{
		PublicName: "Secreto B", NotificationEmail: "secreto@b.cl", DeliveryEnabled: true, ShippingFlatCost: "500",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddDomain(ctxB, ownerScope(orgB, userB), "secreto-b.cl"); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Get(ctxA, orgA)
	if err != nil {
		t.Fatal(err)
	}
	if got.PublicName == "Secreto B" || got.NotificationEmail == "secreto@b.cl" || got.OrgID != orgA {
		t.Fatalf("Get(A) filtró mal: %+v", got)
	}
	domains, err := svc.ListDomains(ctxA, ownerScope(orgA, userA))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range domains {
		if d.Host == "secreto-b.cl" || d.OrgID != orgA {
			t.Fatalf("ListDomains(A) devolvió datos de B: %+v", d)
		}
	}
	testA, liveA, err := svc.ActiveKeys(ctxA, orgA)
	if err != nil {
		t.Fatal(err)
	}
	testB, liveB, err := svc.ActiveKeys(ctxB, orgB)
	if err != nil {
		t.Fatal(err)
	}
	if testA == testB || liveA == liveB || testA == "" || liveA == "" {
		t.Fatalf("ActiveKeys cruzó organizaciones: A=(%s,%s) B=(%s,%s)", testA, liveA, testB, liveB)
	}
}

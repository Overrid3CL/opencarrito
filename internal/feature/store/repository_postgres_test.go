package store_test

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/google/uuid"
)

func TestRepository_FiltraPorOrgID(t *testing.T) {
	db := setupDB(t)
	orgA, userA := seedNamedOrg(t, db, "Tienda A")
	orgB, userB := seedNamedOrg(t, db, "Tienda B")
	repo := store.NewPostgresRepository(db)
	svc := store.NewService(repo)
	ctxA := ownerCtx(orgA, userA)
	ctxB := ownerCtx(orgB, userB)
	if _, err := svc.Ensure(ctxA, ownerScope(orgA, userA)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Ensure(ctxB, ownerScope(orgB, userB)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Update(ctxB, ownerScope(orgB, userB), store.UpdateInput{
		PublicName: "Solo B", DeliveryEnabled: true, ShippingFlatCost: "10",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddDomain(ctxB, ownerScope(orgB, userB), "solo-b.cl"); err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(ctxA, orgA)
	if err != nil {
		t.Fatal(err)
	}
	if got.OrgID != orgA || got.PublicName == "Solo B" {
		t.Fatalf("Get(A) = %+v", got)
	}
	domains, err := repo.ListDomains(ctxA, orgA)
	if err != nil {
		t.Fatal(err)
	}
	if len(domains) != 0 {
		t.Fatalf("ListDomains(A) = %+v", domains)
	}
	testA, liveA, err := repo.ActiveKeys(ctxA, orgA)
	if err != nil {
		t.Fatal(err)
	}
	testB, liveB, err := repo.ActiveKeys(ctxB, orgB)
	if err != nil {
		t.Fatal(err)
	}
	if testA == "" || liveA == "" || testA == testB || liveA == liveB {
		t.Fatalf("claves A=(%s,%s) B=(%s,%s)", testA, liveA, testB, liveB)
	}
	if _, err := repo.RemoveDomain(ctxA, orgA, uuid.NewString()); err == nil {
		t.Fatal("borrar un id inexistente de A no falló")
	}
}

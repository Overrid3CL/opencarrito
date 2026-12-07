package catalog_test

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestAislamiento_MismoIdentificadorEnDosOrganizaciones(t *testing.T) {
	db := setupDB(t)
	orgA, userA := testdb.SeedOrg(t, db)
	orgB, userB := testdb.SeedOrg(t, db)
	svc := newService(db)
	if _, err := svc.Sync(ownerCtx(orgA, userA), scope.Scope{OrgID: orgA, UserID: userA}, []catalog.Product{
		product("polera-negra", "De A", 1000),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Sync(ownerCtx(orgB, userB), scope.Scope{OrgID: orgB, UserID: userB}, []catalog.Product{
		product("polera-negra", "De B", 2000),
	}); err != nil {
		t.Fatal(err)
	}
	listA, err := svc.List(ownerCtx(orgA, userA), orgA, true)
	if err != nil || len(listA) != 1 || listA[0].Price != 1000 {
		t.Fatalf("A ve %+v %v", listA, err)
	}
	listB, err := svc.List(ownerCtx(orgB, userB), orgB, true)
	if err != nil || len(listB) != 1 || listB[0].Price != 2000 {
		t.Fatalf("B ve %+v %v", listB, err)
	}
	if _, err := svc.Sync(ownerCtx(orgA, userA), scope.Scope{OrgID: orgA, UserID: userA}, []catalog.Product{
		product("otro", "Otro", 3000),
	}); err != nil {
		t.Fatal(err)
	}
	still, err := svc.FindActive(ownerCtx(orgB, userB), orgB, []string{"polera-negra"})
	if err != nil || still["polera-negra"].Price != 2000 {
		t.Fatalf("la sincronización de A tocó a B: %+v %v", still, err)
	}
}

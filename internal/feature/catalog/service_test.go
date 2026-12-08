package catalog_test

import (
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestSincronizacionCompleta_PrimeraSincronizacion(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	got, err := svc.Sync(ownerCtx(orgID, userID), ownerScope(orgID, userID), []catalog.Product{
		product("polera-negra", "Polera negra", 12990),
		product("polera-blanca", "Polera blanca", 11990),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != (catalog.SyncResult{Created: 2, Total: 2}) {
		t.Fatalf("resultado = %+v", got)
	}
}

func TestSincronizacionCompleta_CambioDePrecioYProductoRetirado(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	sc := ownerScope(orgID, userID)
	ctx := ownerCtx(orgID, userID)
	if _, err := svc.Sync(ctx, sc, []catalog.Product{
		product("polera-negra", "Polera negra", 12990),
		product("polera-blanca", "Polera blanca", 11990),
	}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Sync(ctx, sc, []catalog.Product{product("polera-negra", "Polera negra", 13990)})
	if err != nil {
		t.Fatal(err)
	}
	if got != (catalog.SyncResult{Updated: 1, Archived: 1, Total: 1}) {
		t.Fatalf("resultado = %+v", got)
	}
	active, err := svc.FindActive(ctx, orgID, []string{"polera-negra", "polera-blanca"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := active["polera-blanca"]; ok {
		t.Fatal("polera-blanca quedó vendible")
	}
	if active["polera-negra"].Price != 13990 {
		t.Fatalf("precio = %d", active["polera-negra"].Price)
	}
}

func TestSincronizacionCompleta_Idempotencia(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	sc := ownerScope(orgID, userID)
	ctx := ownerCtx(orgID, userID)
	items := []catalog.Product{product("polera-negra", "Polera negra", 12990)}
	if _, err := svc.Sync(ctx, sc, items); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Sync(ctx, sc, items)
	if err != nil {
		t.Fatal(err)
	}
	if got.Created != 0 || got.Updated != 0 || got.Archived != 0 || got.Unchanged != 1 || got.Total != 1 {
		t.Fatalf("segunda respuesta = %+v", got)
	}
}

func TestSincronizacionCompleta_ProductoQueVuelve(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	sc := ownerScope(orgID, userID)
	ctx := ownerCtx(orgID, userID)
	gone := product("polera-blanca", "Polera blanca", 11990)
	if _, err := svc.Sync(ctx, sc, []catalog.Product{gone}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Sync(ctx, sc, []catalog.Product{product("polera-negra", "Polera negra", 12990)}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Sync(ctx, sc, []catalog.Product{gone})
	if err != nil {
		t.Fatal(err)
	}
	if got.Updated != 1 || got.Archived != 1 || got.Total != 1 {
		t.Fatalf("resultado = %+v", got)
	}
	active, err := svc.FindActive(ctx, orgID, []string{"polera-blanca"})
	if err != nil || active["polera-blanca"].Name == "" {
		t.Fatalf("no volvió a estar activo: %+v %v", active, err)
	}
}

func TestSync_NoTocaUpdatedAtSiNoHayCambios(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	sc := ownerScope(orgID, userID)
	ctx := ownerCtx(orgID, userID)
	item := product("polera-negra", "Polera negra", 12990)
	if _, err := svc.Sync(ctx, sc, []catalog.Product{item}); err != nil {
		t.Fatal(err)
	}
	var first time.Time
	if err := db.QueryRow(`SELECT updated_at FROM catalog_products WHERE org_id = $1 AND product_id = $2`, orgID, item.ID).Scan(&first); err != nil {
		t.Fatal(err)
	}
	svc.SetClock(func() time.Time { return time.Now().Add(2 * time.Hour) })
	if _, err := svc.Sync(ctx, sc, []catalog.Product{item}); err != nil {
		t.Fatal(err)
	}
	var second time.Time
	if err := db.QueryRow(`SELECT updated_at FROM catalog_products WHERE org_id = $1 AND product_id = $2`, orgID, item.ID).Scan(&second); err != nil {
		t.Fatal(err)
	}
	if !first.Equal(second) {
		t.Fatalf("updated_at cambió de %s a %s", first, second)
	}
}

func TestSincronizacionesConcurrentes_DosSincronizacionesSimultaneas(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	sc := ownerScope(orgID, userID)
	a := make([]catalog.Product, 200)
	b := make([]catalog.Product, 200)
	for i := 0; i < 200; i++ {
		a[i] = product("a-"+itoa(i), "A", 1000)
		b[i] = product("b-"+itoa(i), "B", 2000)
	}
	var wg sync.WaitGroup
	errCh := make(chan error, 2)
	run := func(items []catalog.Product) {
		defer wg.Done()
		_, err := svc.Sync(ownerCtx(orgID, userID), sc, items)
		errCh <- err
	}
	wg.Add(2)
	go run(a)
	go run(b)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.List(ownerCtx(orgID, userID), orgID, false)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, p := range got {
		ids[p.ID] = true
	}
	if !sameIDs(ids, a) && !sameIDs(ids, b) {
		t.Fatalf("el catálogo activo mezcla las dos listas (%d productos)", len(ids))
	}
}

func sameIDs(got map[string]bool, want []catalog.Product) bool {
	if len(got) != len(want) {
		return false
	}
	for _, p := range want {
		if !got[p.ID] {
			return false
		}
	}
	return true
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

package catalog_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func withOptions(id string, price int64, opts ...catalog.Option) catalog.Product {
	p := product(id, "Polerón gris", price)
	p.Options = opts
	return p
}

func talla(values ...catalog.OptionValue) catalog.Option {
	return catalog.Option{Name: "Talla", Values: values}
}

func TestOpciones_SeGuardanYSeLeenConSuOrden(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	want := []catalog.Option{
		talla(catalog.OptionValue{Name: "XL", PriceDelta: 2000}, catalog.OptionValue{Name: "S"}, catalog.OptionValue{Name: "XS", PriceDelta: -1000}),
		{Name: "Estampado", Values: []catalog.OptionValue{{Name: "Sin"}, {Name: "Con", PriceDelta: 3000}}},
	}
	if _, err := svc.Sync(ownerCtx(orgID, userID), ownerScope(orgID, userID), []catalog.Product{
		withOptions("poleron-gris", 24990, want...), product("polera-negra", "Polera negra", 12990),
	}); err != nil {
		t.Fatal(err)
	}
	list, err := svc.List(ownerCtx(orgID, userID), orgID, false)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]catalog.Product{}
	for _, p := range list {
		byID[p.ID] = p
	}
	if !reflect.DeepEqual(byID["poleron-gris"].Options, want) {
		t.Fatalf("opciones %+v", byID["poleron-gris"].Options)
	}
	if byID["polera-negra"].Options == nil || len(byID["polera-negra"].Options) != 0 {
		t.Fatalf("un producto sin opciones se lee con arreglo vacío, no nil: %#v", byID["polera-negra"].Options)
	}
	found, err := svc.FindActive(ownerCtx(orgID, userID), orgID, []string{"poleron-gris"})
	if err != nil || !reflect.DeepEqual(found["poleron-gris"].Options, want) {
		t.Fatalf("FindActive %+v %v", found, err)
	}
}

func TestOpciones_ClasificacionDeLaSincronizacion(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	sync := func(p catalog.Product) catalog.SyncResult {
		t.Helper()
		res, err := svc.Sync(ownerCtx(orgID, userID), ownerScope(orgID, userID), []catalog.Product{p})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	base := withOptions("p", 1000, talla(catalog.OptionValue{Name: "S"}, catalog.OptionValue{Name: "XL", PriceDelta: 2000}))
	if r := sync(base); r.Created != 1 {
		t.Fatalf("%+v", r)
	}
	if r := sync(base); r.Unchanged != 1 {
		t.Fatalf("igual: %+v", r)
	}
	cases := []struct {
		name string
		p    catalog.Product
	}{
		{"otro modificador", withOptions("p", 1000, talla(catalog.OptionValue{Name: "S"}, catalog.OptionValue{Name: "XL", PriceDelta: 2500}))},
		{"valores reordenados", withOptions("p", 1000, talla(catalog.OptionValue{Name: "XL", PriceDelta: 2500}, catalog.OptionValue{Name: "S"}))},
		{"otro nombre de valor", withOptions("p", 1000, talla(catalog.OptionValue{Name: "XL", PriceDelta: 2500}, catalog.OptionValue{Name: "M"}))},
		{"otro nombre de opción", withOptions("p", 1000, catalog.Option{Name: "Tamaño", Values: []catalog.OptionValue{{Name: "XL", PriceDelta: 2500}, {Name: "M"}}})},
		{"opción agregada", withOptions("p", 1000, catalog.Option{Name: "Tamaño", Values: []catalog.OptionValue{{Name: "XL", PriceDelta: 2500}, {Name: "M"}}}, talla(catalog.OptionValue{Name: "S"}))},
		{"sin opciones", product("p", "Polerón gris", 1000)},
	}
	for _, c := range cases {
		if r := sync(c.p); r.Updated != 1 {
			t.Fatalf("%s: %+v", c.name, r)
		}
	}
	// nil y vacío son lo mismo.
	empty := product("p", "Polerón gris", 1000)
	empty.Options = []catalog.Option{}
	if r := sync(empty); r.Unchanged != 1 {
		t.Fatalf("nil y [] son lo mismo: %+v", r)
	}
}

func TestOpciones_AislamientoEntreOrganizaciones(t *testing.T) {
	db := setupDB(t)
	orgA, userA := testdb.SeedOrg(t, db)
	orgB, userB := testdb.SeedOrg(t, db)
	svc := newService(db)
	if _, err := svc.Sync(ownerCtx(orgA, userA), ownerScope(orgA, userA), []catalog.Product{
		withOptions("poleron", 1000, talla(catalog.OptionValue{Name: "XL", PriceDelta: 2000})),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Sync(ownerCtx(orgB, userB), ownerScope(orgB, userB), []catalog.Product{product("poleron", "Polerón", 5000)}); err != nil {
		t.Fatal(err)
	}
	a, _ := svc.FindActive(ownerCtx(orgA, userA), orgA, []string{"poleron"})
	b, _ := svc.FindActive(ownerCtx(orgB, userB), orgB, []string{"poleron"})
	if len(a["poleron"].Options) != 1 || len(b["poleron"].Options) != 0 {
		t.Fatalf("A=%+v B=%+v", a["poleron"].Options, b["poleron"].Options)
	}
}

func TestPriceRange(t *testing.T) {
	lo, hi := catalog.PriceRange(1000, []catalog.Option{
		talla(catalog.OptionValue{Name: "a", PriceDelta: -500}, catalog.OptionValue{Name: "b", PriceDelta: 200}),
		{Name: "C", Values: []catalog.OptionValue{{Name: "x", PriceDelta: 300}, {Name: "y", PriceDelta: 900}}},
	})
	if lo != 800 || hi != 2100 {
		t.Fatalf("lo=%d hi=%d", lo, hi)
	}
	if lo, hi = catalog.PriceRange(1000, nil); lo != 1000 || hi != 1000 {
		t.Fatalf("sin opciones: %d %d", lo, hi)
	}
}

// Escenario «Opciones en el panel»: la página Catálogo recibe las opciones.
func TestPanel_TraeLasOpciones(t *testing.T) {
	db := setupDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	svc := newService(db)
	if _, err := svc.Sync(ownerCtx(orgID, userID), ownerScope(orgID, userID), []catalog.Product{
		withOptions("poleron-gris", 24990, talla(catalog.OptionValue{Name: "S"}, catalog.OptionValue{Name: "M"}, catalog.OptionValue{Name: "XL", PriceDelta: 2000})),
	}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	panelRouter(svc, orgctx.RoleMember, userID, nil).ServeHTTP(rec, panelGet("/catalog", orgID))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{`"options":[{"name":"Talla"`, `{"name":"XL","priceDelta":2000}`, `{"name":"S","priceDelta":0}`} {
		if !strings.Contains(body, want) {
			t.Fatalf("falta %s en %s", want, body)
		}
	}
}

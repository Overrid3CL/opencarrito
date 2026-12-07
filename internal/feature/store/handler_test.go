package store_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

func TestHandler_PrimeraVisita(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	h := settingsRouter(svc, "owner", userID)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodGet, "/settings/store/", orgID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Poleras Ñuñoa") {
		t.Fatalf("la página no muestra el nombre: %s", body)
	}
	if !regexp.MustCompile(`pk_test_[A-Za-z0-9]{24}`).MatchString(body) || !regexp.MustCompile(`pk_live_[A-Za-z0-9]{24}`).MatchString(body) {
		t.Fatalf("la página no muestra las dos claves: %s", body)
	}
	st, err := svc.Get(ownerCtx(orgID, userID), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Currency != "CLP" || !st.DeliveryEnabled || st.ShippingFlatCost != 0 || st.PickupEnabled {
		t.Fatalf("tienda creada = %+v", st)
	}
}

func TestHandler_SegundaVisita(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	h := settingsRouter(svc, "owner", userID)
	req := func() {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(http.MethodGet, "/settings/store/", orgID, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d", rec.Code)
		}
	}
	req()
	test1, live1, err := svc.ActiveKeys(ownerCtx(orgID, userID), orgID)
	if err != nil {
		t.Fatal(err)
	}
	req()
	test2, live2, err := svc.ActiveKeys(ownerCtx(orgID, userID), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if test1 != test2 || live1 != live2 {
		t.Fatal("la segunda visita creó otras claves")
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM stores WHERE org_id = $1`, orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("stores = %d", n)
	}
}

func TestHandler_MiembroSinPermiso(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	h := settingsRouter(svc, "member", userID)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodGet, "/settings/store/", orgID, nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d, quiero 403", rec.Code)
	}
	if _, err := svc.Get(ownerCtx(orgID, userID), orgID); err == nil {
		t.Fatal("un miembro sin permiso creó la tienda")
	}
}

func TestHandler_RotarUnaClave(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	h := settingsRouter(svc, "admin", userID)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodGet, "/settings/store/", orgID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("show %d", rec.Code)
	}
	oldTest, oldLive, err := svc.ActiveKeys(ownerCtx(orgID, userID), orgID)
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/keys/test/rotate", orgID, nil))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("rotar %d body %s", rec.Code, rec.Body.String())
	}
	newTest, newLive, err := svc.ActiveKeys(ownerCtx(orgID, userID), orgID)
	if err != nil {
		t.Fatal(err)
	}
	if newTest == oldTest || newLive != oldLive {
		t.Fatalf("test %s→%s live %s→%s", oldTest, newTest, oldLive, newLive)
	}
	if _, err := svc.ResolveKey(ownerCtx(orgID, userID), oldTest); err == nil {
		t.Fatal("la clave anterior sigue siendo válida")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/keys/otro/rotate", orgID, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("modo inválido: %d", rec.Code)
	}
}

func TestHandler_CostoDeEnvioConFormatoInvalido(t *testing.T) {
	for _, cost := range []string{"3.990", "-1"} {
		t.Run(cost, func(t *testing.T) {
			db := setupDB(t)
			orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
			svc := newService(db)
			h := settingsRouter(svc, "owner", userID)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/", orgID, url.Values{
				"public_name": {"Poleras Ñuñoa"}, "delivery_enabled": {"1"}, "shipping_flat_cost": {cost},
			}))
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), "shipping_flat_cost") {
				t.Fatalf("no marcó el campo: %s", rec.Body.String())
			}
			got, err := svc.Get(ownerCtx(orgID, userID), orgID)
			if err != nil {
				t.Fatal(err)
			}
			if got.ShippingFlatCost != 0 {
				t.Fatalf("se guardó %d", got.ShippingFlatCost)
			}
		})
	}
}

func TestHandler_NingunMetodoDeEntrega(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	h := settingsRouter(svc, "owner", userID)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/", orgID, url.Values{
		"public_name": {"Poleras Ñuñoa"}, "shipping_flat_cost": {"0"},
		"delivery_enabled": {"0"}, "pickup_enabled": {"0"},
	}))
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "al menos un método") {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestHandler_CorreoInvalido(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	h := settingsRouter(svc, "owner", userID)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/", orgID, url.Values{
		"public_name": {"Poleras Ñuñoa"}, "notification_email": {"ventas@"},
		"delivery_enabled": {"1"}, "shipping_flat_cost": {"0"},
	}))
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "notification_email") {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestHandler_EntradaQueNoEsUnDominio(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	h := settingsRouter(svc, "owner", userID)
	for _, raw := range []string{"no es un dominio", "http://", ""} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/domains", orgID, url.Values{"host": {raw}}))
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "host") {
			t.Fatalf("%q: status %d body %s", raw, rec.Code, rec.Body.String())
		}
	}
}

func TestHandler_DominioRepetido(t *testing.T) {
	db := setupDB(t)
	orgID, userID := seedNamedOrg(t, db, "Poleras Ñuñoa")
	svc := newService(db)
	ctx := ownerCtx(orgID, userID)
	sc := ownerScope(orgID, userID)
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddDomain(ctx, sc, "polerasnunoa.cl"); err != nil {
		t.Fatal(err)
	}
	h := settingsRouter(svc, "owner", userID)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/store/domains", orgID, url.Values{"host": {"www.polerasnunoa.cl"}}))
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "ya está") {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestPermisoStoreManageRegistrado(t *testing.T) {
	var found bool
	for _, def := range permission.All() {
		if def.Key != store.PermManage {
			continue
		}
		found = true
		if def.Label != "Configurar la tienda" || def.Group != "store" || def.GroupLabel != "Tienda" {
			t.Fatalf("definición = %+v", def)
		}
	}
	if !found {
		t.Fatal("store.manage no está en el registro")
	}
}

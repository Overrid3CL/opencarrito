package shipping_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

var panelSecret = []byte("test-secret-test-secret-test-secret")

type roleResolver struct{ role string }

func (r roleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role}, nil
}

func (e env) router(role string) http.Handler {
	h := shipping.NewPanelHandler(e.svc, e.stores, config.Config{})
	r := chi.NewRouter()
	r.Use(httpx.FormMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: e.userID, Email: "ana@example.com"})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	shipping.RegisterSettingsRoutes(r, h, roleResolver{role: role}, panelSecret, false)
	return r
}

func (e env) request(h http.Handler, method, path string, form url.Values) *httptest.ResponseRecorder {
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.Header.Set("X-Inertia", "true")
	cookies := httptest.NewRecorder()
	orgcookie.Set(cookies, e.orgID, panelSecret, false)
	for _, c := range cookies.Result().Cookies() {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type page struct {
	Component string         `json:"component"`
	URL       string         `json:"url"`
	Props     map[string]any `json:"props"`
}

func pageOf(t *testing.T, rec *httptest.ResponseRecorder) page {
	t.Helper()
	var p page
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("json: %v body %s", err, rec.Body.String())
	}
	return p
}

func errorsOf(p page) map[string]any {
	errs, _ := p.Props["errors"].(map[string]any)
	return errs
}

func zoneForm(name string) url.Values {
	return url.Values{
		"name": {name}, "region": {"RM"}, "comuna": {},
		"rate_max_weight_grams": {"1000", ""}, "rate_price": {"2990", "9990"},
	}
}

func TestIndexMuestraModoYZonas(t *testing.T) {
	e := newEnv(t)
	e.create(t, input("Santiago", []string{"RM"}, nil, "1000", "2990", "", "9990"))
	e.create(t, input("Valpo", nil, []string{"05109", "05101"}, "", "5990"))
	rec := e.request(e.router(orgctx.RoleAdmin), http.MethodGet, "/settings/shipping", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	p := pageOf(t, rec)
	zones, _ := p.Props["zones"].([]any)
	if p.Component != "Settings/Shipping/Index" || p.Props["mode"] != "flat" || len(zones) != 2 {
		t.Fatalf("página %+v", p)
	}
	valpo := zones[1].(map[string]any)
	area := valpo["areas"].([]any)[0].(map[string]any)
	if area["whole"] != false || area["comunaCount"] != float64(2) {
		t.Fatalf("resumen de áreas %+v", area)
	}
}

func TestFormularioNuevoYEditar(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("Santiago", []string{"RM"}, []string{}, "1000", "2990"))
	h := e.router(orgctx.RoleOwner)
	rec := e.request(h, http.MethodGet, "/settings/shipping/zones/new", nil)
	p := pageOf(t, rec)
	if rec.Code != http.StatusOK || p.Component != "Settings/Shipping/Zone" || p.Props["zone"] != nil {
		t.Fatalf("nuevo: %d %+v", rec.Code, p)
	}
	if comunas, _ := p.Props["comunas"].([]any); len(comunas) < 300 {
		t.Fatalf("comunas %d", len(comunas))
	}
	rec = e.request(h, http.MethodGet, "/settings/shipping/zones/"+z.ID+"/edit", nil)
	zone, _ := pageOf(t, rec).Props["zone"].(map[string]any)
	if rec.Code != http.StatusOK || zone["name"] != "Santiago" {
		t.Fatalf("editar: %d %s", rec.Code, rec.Body.String())
	}
}

func TestCrearZonaDesdeElPanel(t *testing.T) {
	e := newEnv(t)
	rec := e.request(e.router(orgctx.RoleOwner), http.MethodPost, "/settings/shipping/zones", zoneForm("Santiago"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/settings/shipping" {
		t.Fatalf("status %d loc %q %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	ctx, sc := e.ctx()
	zs, _ := e.svc.List(ctx, sc)
	if len(zs) != 1 || len(zs[0].Rates) != 2 || zs[0].Rates[1].MaxWeightGrams != nil || zs[0].Rates[1].Price != 9990 {
		t.Fatalf("zonas %+v", zs)
	}
}

func TestCrearZonaConErroresDevuelve422ConLaUrlDelFormulario(t *testing.T) {
	e := newEnv(t)
	e.create(t, input("Santiago", []string{"RM"}, nil, "", "1"))
	form := zoneForm("Otra")
	rec := e.request(e.router(orgctx.RoleOwner), http.MethodPost, "/settings/shipping/zones", form)
	p := pageOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || p.Component != "Settings/Shipping/Zone" || p.URL != "/settings/shipping/zones/new" {
		t.Fatalf("status %d %+v", rec.Code, p)
	}
	if msg, _ := errorsOf(p)["areas"].(string); !strings.Contains(msg, "ya está en la zona Santiago") {
		t.Fatalf("errores %v", errorsOf(p))
	}
}

func TestEditarYEliminarDesdeElPanel(t *testing.T) {
	e := newEnv(t)
	a := e.create(t, input("A", []string{"RM"}, nil, "", "1"))
	e.create(t, input("B", []string{"VS"}, nil, "", "1"))
	h := e.router(orgctx.RoleOwner)
	rec := e.request(h, http.MethodPost, "/settings/shipping/zones/"+a.ID, zoneForm("A2"))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("editar %d %s", rec.Code, rec.Body.String())
	}
	bad := zoneForm("A2")
	bad.Set("rate_price", "x")
	rec = e.request(h, http.MethodPost, "/settings/shipping/zones/"+a.ID, bad)
	p := pageOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || p.URL != "/settings/shipping/zones/"+a.ID+"/edit" || errorsOf(p)["rates.0.price"] == nil {
		t.Fatalf("editar inválido %d %+v", rec.Code, p)
	}
	rec = e.request(h, http.MethodPost, "/settings/shipping/zones/"+a.ID+"/delete", url.Values{})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("eliminar %d %s", rec.Code, rec.Body.String())
	}
	rec = e.request(h, http.MethodGet, "/settings/shipping/zones/"+a.ID+"/edit", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("zona eliminada: %d", rec.Code)
	}
}

func TestCambiarModoDesdeElPanel(t *testing.T) {
	e := newEnv(t)
	h := e.router(orgctx.RoleOwner)
	rec := e.request(h, http.MethodPost, "/settings/shipping/mode", url.Values{"mode": {"zones"}})
	p := pageOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || p.Component != "Settings/Shipping/Index" ||
		errorsOf(p)["mode"] != "Crea al menos una zona antes de activar el despacho por zonas" {
		t.Fatalf("sin zonas: %d %s", rec.Code, rec.Body.String())
	}
	e.create(t, input("A", []string{"RM"}, nil, "", "1"))
	rec = e.request(h, http.MethodPost, "/settings/shipping/mode", url.Values{"mode": {"zones"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("activar %d %s", rec.Code, rec.Body.String())
	}
	rec = e.request(h, http.MethodGet, "/settings/shipping", nil)
	if pageOf(t, rec).Props["mode"] != "zones" {
		t.Fatal("el modo no cambió")
	}
	rec = e.request(h, http.MethodPost, "/settings/shipping/mode", url.Values{"mode": {"nada"}})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("modo inválido %d", rec.Code)
	}
}

func TestEliminarLaUltimaZonaMuestraElError(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("A", []string{"RM"}, nil, "", "1"))
	h := e.router(orgctx.RoleOwner)
	if rec := e.request(h, http.MethodPost, "/settings/shipping/mode", url.Values{"mode": {"zones"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("activar %d", rec.Code)
	}
	rec := e.request(h, http.MethodPost, "/settings/shipping/zones/"+z.ID+"/delete", url.Values{})
	p := pageOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || errorsOf(p)["zone"] == nil {
		t.Fatalf("status %d %+v", rec.Code, p)
	}
}

func TestAceptaCuerpoJSON(t *testing.T) {
	e := newEnv(t)
	body := `{"name":"Santiago","region":["RM"],"comuna":[],"rate_max_weight_grams":["1000",""],"rate_price":["2990","9990"]}`
	req := httptest.NewRequest(http.MethodPost, "/settings/shipping/zones", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Inertia", "true")
	cookies := httptest.NewRecorder()
	orgcookie.Set(cookies, e.orgID, panelSecret, false)
	for _, c := range cookies.Result().Cookies() {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.router(orgctx.RoleOwner).ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	ctx, sc := e.ctx()
	if zs, _ := e.svc.List(ctx, sc); len(zs) != 1 || len(zs[0].Rates) != 2 {
		t.Fatalf("zonas %+v", zs)
	}
}

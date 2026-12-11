package coupon_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

func init() { _ = inertia.Init(config.Config{}) }

var panelSecret = []byte("test-secret-test-secret-test-secret")

type roleResolver struct{ role string }

func (r roleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role}, nil
}

func (e env) router(role string) http.Handler {
	h := coupon.NewPanelHandler(e.svc, config.Config{})
	r := chi.NewRouter()
	r.Use(httpx.FormMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: e.userID, Email: "ana@example.com"})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	r.Use(appmw.RequireOrgMember(roleResolver{role: role}, panelSecret, false))
	coupon.RegisterRoutes(r, h)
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

func couponsOf(t *testing.T, rec *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	raw, _ := pageOf(t, rec).Props["coupons"].([]any)
	out := make([]map[string]any, len(raw))
	for i, r := range raw {
		out[i] = r.(map[string]any)
	}
	return out
}

func newForm(code, kind, value string) url.Values {
	return url.Values{"code": {code}, "kind": {kind}, "value": {value}, "min_subtotal": {""}, "max_uses": {""}, "starts_at": {""}, "ends_at": {""}}
}

func TestSinPermiso(t *testing.T) {
	e := newEnv(t)
	for _, path := range []string{"/coupons", "/coupons/new"} {
		rec := e.request(e.router(orgctx.RoleMember), http.MethodGet, path, nil)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s: status %d, quería 403", path, rec.Code)
		}
	}
	rec := e.request(e.router(orgctx.RoleMember), http.MethodPost, "/coupons", newForm("VERANO10", "percent", "10"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST: status %d, quería 403", rec.Code)
	}
	ctx, _ := e.ctx()
	if items, _ := e.svc.List(ctx, e.orgID); len(items) != 0 {
		t.Fatal("un miembro sin permiso creó un cupón")
	}
}

func TestAdministradorVeLaLista(t *testing.T) {
	e := newEnv(t)
	e.create(t, percentInput("VERANO10", 10))
	rec := e.request(e.router(orgctx.RoleAdmin), http.MethodGet, "/coupons", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	p := pageOf(t, rec)
	list := couponsOf(t, rec)
	if p.Component != "Coupons/Index" || len(list) != 1 || list[0]["code"] != "VERANO10" ||
		list[0]["kind"] != "percent" || list[0]["value"] != float64(10) || list[0]["status"] != "active" {
		t.Fatalf("página %+v", p)
	}
}

func TestCrearCuponDesdeElPanel(t *testing.T) {
	e := newEnv(t)
	h := e.router(orgctx.RoleAdmin)
	rec := e.request(h, http.MethodPost, "/coupons", newForm("verano10", "percent", "10"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/coupons" {
		t.Fatalf("status %d loc %q %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	list := couponsOf(t, e.request(h, http.MethodGet, "/coupons", nil))
	if len(list) != 1 || list[0]["code"] != "VERANO10" || list[0]["enabled"] != true || list[0]["status"] != "active" {
		t.Fatalf("lista %+v", list)
	}
}

func TestErroresPorCampo(t *testing.T) {
	e := newEnv(t)
	e.create(t, percentInput("VERANO10", 10))
	h := e.router(orgctx.RoleAdmin)
	mod := func(f url.Values, k, v string) url.Values { f.Set(k, v); return f }
	cases := []struct {
		name  string
		form  url.Values
		field string
		msg   string
	}{
		{"código repetido", newForm("verano10", "percent", "10"), "code", "Ya existe un cupón con ese código"},
		{"porcentaje 0", newForm("NUEVO", "percent", "0"), "value", ""},
		{"porcentaje 101", newForm("NUEVO", "percent", "101"), "value", ""},
		{"valor ilegible", newForm("NUEVO", "fixed", "mucho"), "value", ""},
		{"código con caracteres no permitidos", newForm("10% off", "percent", "10"), "code", ""},
		{"tipo vacío", newForm("NUEVO", "", "10"), "kind", ""},
		{"compra mínima ilegible", mod(newForm("NUEVO", "percent", "10"), "min_subtotal", "x"), "min_subtotal", ""},
		{"tope ilegible", mod(newForm("NUEVO", "percent", "10"), "max_uses", "0"), "max_uses", ""},
		{"fecha ilegible", mod(newForm("NUEVO", "percent", "10"), "starts_at", "mañana"), "starts_at", "La fecha no es válida."},
		{
			"fechas invertidas",
			mod(mod(newForm("NUEVO", "percent", "10"), "starts_at", "2026-12-24T10:00"), "ends_at", "2026-12-20T10:00"),
			"ends_at", "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := e.request(h, http.MethodPost, "/coupons", tc.form)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status %d %s", rec.Code, rec.Body.String())
			}
			p := pageOf(t, rec)
			msg, _ := errorsOf(p)[tc.field].(string)
			if msg == "" || (tc.msg != "" && msg != tc.msg) {
				t.Fatalf("campo %q: %q (errores %v)", tc.field, msg, errorsOf(p))
			}
			if p.Component != "Coupons/Form" || p.URL != "/coupons/new" {
				t.Fatalf("componente %q url %q", p.Component, p.URL)
			}
		})
	}
	ctx, _ := e.ctx()
	if items, _ := e.svc.List(ctx, e.orgID); len(items) != 1 {
		t.Fatalf("se guardó algo con errores: %d cupones", len(items))
	}
}

func TestFechasEnLaZonaDelPanel(t *testing.T) {
	// 24 de diciembre es horario de verano en Chile (UTC−3); 24 de junio, de invierno (UTC−4).
	e := newEnv(t)
	h := e.router(orgctx.RoleAdmin)
	form := newForm("NAVIDAD", "percent", "10")
	form.Set("starts_at", "2026-12-24T10:00")
	form.Set("ends_at", "2026-06-24T10:00") // inválido a propósito: no se guarda
	if rec := e.request(h, http.MethodPost, "/coupons", form); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", rec.Code)
	}
	form.Set("starts_at", "2026-06-24T10:00")
	form.Set("ends_at", "2026-12-24T10:00")
	if rec := e.request(h, http.MethodPost, "/coupons", form); rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	ctx, _ := e.ctx()
	c, err := e.svc.FindByCode(ctx, e.orgID, "NAVIDAD")
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 6, 24, 14, 0, 0, 0, time.UTC); !c.StartsAt.Equal(want) {
		t.Fatalf("inicio %v, quería %v", c.StartsAt, want)
	}
	if want := time.Date(2026, 12, 24, 13, 0, 0, 0, time.UTC); !c.EndsAt.Equal(want) {
		t.Fatalf("término %v, quería %v", c.EndsAt, want)
	}
	// El formulario de edición devuelve la hora local que se ingresó.
	rec := e.request(h, http.MethodGet, "/coupons/"+c.ID+"/edit", nil)
	dto, _ := pageOf(t, rec).Props["coupon"].(map[string]any)
	if dto["startsAtInput"] != "2026-06-24T10:00" || dto["endsAtInput"] != "2026-12-24T10:00" {
		t.Fatalf("edición %+v", dto)
	}
}

func TestEditarYCambiarElEstado(t *testing.T) {
	e := newEnv(t)
	h := e.router(orgctx.RoleAdmin)
	c := e.create(t, percentInput("VERANO10", 10))

	form := newForm("IGNORADO", "fixed", "5000")
	form.Set("min_subtotal", "20000")
	form.Set("max_uses", "100")
	if rec := e.request(h, http.MethodPost, "/coupons/"+c.ID, form); rec.Code != http.StatusSeeOther {
		t.Fatalf("editar: status %d %s", rec.Code, rec.Body.String())
	}
	ctx, _ := e.ctx()
	got, err := e.svc.Get(ctx, e.orgID, c.ID)
	if err != nil || got.Code != "VERANO10" || got.Kind != "fixed" || got.Value != 5000 || got.MinSubtotal != 20000 || got.MaxUses == nil || *got.MaxUses != 100 {
		t.Fatalf("cupón %+v %v", got, err)
	}

	// Un error de validación vuelve al formulario de edición con el cupón.
	bad := e.request(h, http.MethodPost, "/coupons/"+c.ID, newForm("", "percent", "101"))
	p := pageOf(t, bad)
	if bad.Code != http.StatusUnprocessableEntity || p.Component != "Coupons/Form" || p.URL != "/coupons/"+c.ID+"/edit" || errorsOf(p)["value"] == nil {
		t.Fatalf("status %d página %+v", bad.Code, p)
	}

	if rec := e.request(h, http.MethodPost, "/coupons/"+c.ID+"/disable", url.Values{}); rec.Code != http.StatusSeeOther {
		t.Fatalf("deshabilitar: status %d", rec.Code)
	}
	list := couponsOf(t, e.request(h, http.MethodGet, "/coupons", nil))
	if list[0]["status"] != "disabled" || list[0]["enabled"] != false {
		t.Fatalf("lista %+v", list)
	}
	if rec := e.request(h, http.MethodPost, "/coupons/"+c.ID+"/enable", url.Values{}); rec.Code != http.StatusSeeOther {
		t.Fatalf("habilitar: status %d", rec.Code)
	}
	list = couponsOf(t, e.request(h, http.MethodGet, "/coupons", nil))
	if list[0]["status"] != "active" || list[0]["uses"] != float64(0) || list[0]["maxUses"] != float64(100) {
		t.Fatalf("lista %+v", list)
	}
}

func TestListaMuestraLosUsos(t *testing.T) {
	e := newEnv(t)
	hundred := 100
	c := e.create(t, coupon.Input{Code: "VERANO10", Kind: coupon.KindPercent, Value: 10, MaxUses: &hundred})
	for i := 0; i < 3; i++ {
		e.seedUse(t, c.ID, true, "paid", time.Now())
	}
	e.seedUse(t, c.ID, false, "paid", time.Now())
	list := couponsOf(t, e.request(e.router(orgctx.RoleAdmin), http.MethodGet, "/coupons", nil))
	if list[0]["uses"] != float64(3) || list[0]["maxUses"] != float64(100) || list[0]["testUses"] != float64(1) {
		t.Fatalf("lista %+v", list[0])
	}
}

func TestEditarElCuponDeOtraOrganizacion(t *testing.T) {
	a := newEnv(t)
	b := newEnv(t)
	c := a.create(t, percentInput("VERANO10", 10))
	h := b.router(orgctx.RoleAdmin)
	for _, tc := range []struct {
		method, path string
		form         url.Values
	}{
		{http.MethodPost, "/coupons/" + c.ID, newForm("", "percent", "99")},
		{http.MethodGet, "/coupons/" + c.ID + "/edit", nil},
		{http.MethodPost, "/coupons/" + c.ID + "/disable", url.Values{}},
	} {
		rec := b.request(h, tc.method, tc.path, tc.form)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s: status %d, quería 404", tc.method, tc.path, rec.Code)
		}
	}
	ctx, _ := a.ctx()
	got, err := a.svc.Get(ctx, a.orgID, c.ID)
	if err != nil || got.Value != 10 || !got.Enabled {
		t.Fatalf("el cupón de A cambió: %+v %v", got, err)
	}
	if list := couponsOf(t, b.request(h, http.MethodGet, "/coupons", nil)); len(list) != 0 {
		t.Fatalf("la lista de B trae %+v", list)
	}
}

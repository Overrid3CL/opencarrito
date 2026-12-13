package shipping_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// Escenario «Sin permiso», por rol del sistema: solo dueño y administrador.
func TestPermisoPorRol(t *testing.T) {
	for role, want := range map[string]int{
		orgctx.RoleOwner: http.StatusOK, orgctx.RoleAdmin: http.StatusOK, orgctx.RoleMember: http.StatusForbidden,
	} {
		e := newEnv(t)
		rec := e.request(e.router(role), http.MethodGet, "/settings/shipping", nil)
		if rec.Code != want {
			t.Errorf("rol %s: GET %d, quería %d", role, rec.Code, want)
		}
	}
}

func TestSinPermisoNingunaRutaHaceNada(t *testing.T) {
	e := newEnv(t)
	z := e.create(t, input("A", []string{"RM"}, nil, "", "1"))
	h := e.router(orgctx.RoleMember)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/settings/shipping"},
		{http.MethodGet, "/settings/shipping/zones/new"},
		{http.MethodGet, "/settings/shipping/zones/" + z.ID + "/edit"},
		{http.MethodPost, "/settings/shipping/mode"},
		{http.MethodPost, "/settings/shipping/zones"},
		{http.MethodPost, "/settings/shipping/zones/" + z.ID},
		{http.MethodPost, "/settings/shipping/zones/" + z.ID + "/delete"},
	} {
		var form url.Values
		if c.method == http.MethodPost {
			form = zoneForm("X")
			form.Set("mode", "zones")
		}
		if rec := e.request(h, c.method, c.path, form); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: %d, quería 403", c.method, c.path, rec.Code)
		}
	}
	ctx, sc := e.ctx()
	zs, _ := e.svc.List(ctx, sc)
	if len(zs) != 1 || zs[0].Name != "A" {
		t.Fatalf("un miembro sin permiso cambió las zonas: %+v", zs)
	}
}
